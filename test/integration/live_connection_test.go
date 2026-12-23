// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/shared/concurrency"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	realtimeadapter "github.com/Jersyfi/hubtask/presentation/realtime"
)

// Two writers of one page over the socket and PostgreSQL: the first one's seed is stored once and
// rings to the second, whose own seed is refused; a restore ends both, and an opening afterwards is
// asked for the seed of the new generation and handed nothing of the one before.
func TestAGenerationIsSeededOnceOverTheSocket(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()
	seedContainerTenants(ctx, t)
	listener := postgres.NewChangeListener(appPool(ctx, t))
	concurrency.Go(ctx, "test.change_listener", listener.Run)
	waitFor(t, 5*time.Second, "the listener to connect", listener.Connected)
	docs, work, actor := liveService(ctx, t, postgres.NewRealtimeRepository(), "The page")
	ref := realtime.Ref{Kind: "page", ID: freshID(t)}
	handler := realtimeadapter.Handler{
		Documents: docs, Relay: realtimeadapter.NewRelay(), Wakeups: listener, DocumentWakeups: listener,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := handler.Serve(w, r, actor, ref, nil, realtimeadapter.Credential{}); err != nil {
			t.Errorf("opening: %v", err)
		}
	}))
	defer server.Close()

	// open answers the connection once its hand-out has ended, and the generation's flags.
	open := func(stated string) (*websocket.Conn, byte) {
		conn, response, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"),
			&websocket.DialOptions{Subprotocols: []string{realtimeadapter.Subprotocol, stated}})
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.CloseNow() })
		first := frame(ctx, t, conn)
		if first[0] != 103 {
			t.Fatalf("the connection begins with %v, want its generation", first)
		}
		at := 1
		for first[at]&0x80 != 0 {
			at++
		}
		for ended := false; !ended; {
			ended = frame(ctx, t, conn)[0] == 102
		}
		frame(ctx, t, conn) // step one
		return conn, first[at+1]
	}
	send := func(conn *websocket.Conn, message []byte) {
		if err := conn.Write(ctx, websocket.MessageBinary, message); err != nil {
			t.Fatal(err)
		}
	}
	seed := append([]byte{104, byte(len(typedLetter))}, typedLetter...)

	first, flags := open("hubtask.generation.none")
	second, _ := open("hubtask.generation.none")
	if flags != 3 {
		t.Fatalf("the first writer was told %d, want an owed seed and its text", flags)
	}
	send(first, seed)
	if got := frame(ctx, t, first); got[0] != 105 {
		t.Fatalf("the seed was answered %v", got)
	}
	if got := frame(ctx, t, second); string(got) != string(realtimeadapter.SyncStep2(typedLetter)) {
		t.Fatalf("the second writer received %v, want the stored seed", got)
	}
	third, flags := open("hubtask.generation.none")
	if flags != 0 {
		t.Errorf("a writer after the seed was told %d", flags)
	}
	send(third, seed)
	if code, reason := ended(ctx, t, third); code != 4409 || reason != "realtime.generation_moved:" {
		t.Errorf("a second seed closed with %d %q", code, reason)
	}

	if err := work.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		return docs.Reset(ctx, ref, realtime.CauseRestore)
	}); err != nil {
		t.Fatal(err)
	}
	for _, conn := range []*websocket.Conn{first, second} {
		if code, reason := ended(ctx, t, conn); code != 4409 || reason != "realtime.generation_moved:restore" {
			t.Errorf("a restore closed with %d %q", code, reason)
		}
	}
	if _, flags := open("hubtask.generation.none"); flags != 3 {
		t.Errorf("after the restore a writer was told %d, want an owed seed and its text", flags)
	}
	if n := countIn(ctx, t, `SELECT (SELECT count(*) FROM realtime_snapshot WHERE document_id = $1)
		+ (SELECT count(*) FROM realtime_update WHERE document_id = $1)`, ref.ID.String()); n != 1 {
		t.Errorf("%d rows are stored, want the one seed", n)
	}
}

func frame(ctx context.Context, t *testing.T, conn *websocket.Conn) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, data, err := conn.Read(ctx)
	if err != nil || len(data) == 0 {
		t.Fatalf("reading: %v, %v", data, err)
	}
	return data
}

func ended(ctx context.Context, t *testing.T, conn *websocket.Conn) (websocket.StatusCode, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, data, err := conn.Read(ctx)
	var end websocket.CloseError
	if !errors.As(err, &end) {
		t.Fatalf("read %v, %v; want the connection's end", data, err)
	}
	return end.Code, end.Reason
}
