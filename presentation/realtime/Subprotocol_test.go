// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// The longest name a client could offer for what its document holds.
var stated = "hubtask.generation." + strconv.FormatInt(1<<53-1, 10)

// A name the server does not serve, offered beside its own and the bearer in any order, neither
// takes the answer's place nor refuses the upgrade; the handler can read it from the request.
func TestAnotherOfferedSubprotocolLeavesTheAnswerAsItIs(t *testing.T) {
	bearer := BearerPrefix + "hbt_pat_abc"
	for _, offered := range [][]string{
		{Subprotocol, stated, bearer},
		{stated, bearer, Subprotocol},
		{Subprotocol, bearer, "hubtask.generation.none"},
		{"hubtask.generation.legacy", Subprotocol},
	} {
		server, seen := offering(t)
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		conn, response, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"),
			&websocket.DialOptions{Subprotocols: offered})
		cancel()
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		if err != nil {
			t.Fatalf("offering %v: %v", offered, err)
		}
		if got := conn.Subprotocol(); got != Subprotocol {
			t.Errorf("offering %v was answered %q", offered, got)
		}
		if got := <-seen; !slices.Equal(got, offered) {
			t.Errorf("the handler read %v, offered were %v", got, offered)
		}
		if got := next(t, conn); len(got) == 0 || got[0] != messageSync {
			t.Errorf("the hand-out starts with %v", got)
		}
		_ = conn.CloseNow()
	}
}

// offering serves a document and tells which subprotocols each upgrade offered.
func offering(t *testing.T) (*httptest.Server, <-chan []string) {
	t.Helper()
	seen := make(chan []string, 8)
	handler := Handler{Documents: &documents{writable: true}, Relay: NewRelay()}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- offeredIn(r)
		actor := appshared.ActorContext{TenantID: tenant, Kind: shared.ActorUser}
		if err := handler.Serve(w, r, actor, doc, nil, Credential{}); err != nil {
			http.Error(w, "refused", http.StatusForbidden)
		}
	}))
	t.Cleanup(server.Close)
	return server, seen
}

func offeredIn(r *http.Request) []string {
	var out []string
	for _, line := range r.Header.Values("Sec-WebSocket-Protocol") {
		for _, name := range strings.Split(line, ",") {
			out = append(out, strings.TrimSpace(name))
		}
	}
	return out
}

// browserVariable names a browser to run the trial below with. Unset, it is skipped: a unit test
// asks for no browser.
//
//	HUBTASK_TRIAL_BROWSER=<path of a headless Chromium> \
//	  go test ./presentation/realtime -run TestABrowserOffersAnotherSubprotocol -v
const browserVariable = "HUBTASK_TRIAL_BROWSER"

// A browser sends the name beside its bearer and accepts the answer this handler gives.
func TestABrowserOffersAnotherSubprotocol(t *testing.T) {
	browser := os.Getenv(browserVariable)
	if browser == "" {
		t.Skipf("%s names no browser", browserVariable)
	}
	type outcome struct {
		Protocol string `json:"protocol"`
		Bytes    int    `json:"bytes"`
	}
	offered := []string{Subprotocol, stated, BearerPrefix + "hbt_pat_" + strings.Repeat("a", 64)}
	names, err := json.Marshal(offered)
	if err != nil {
		t.Fatal(err)
	}
	page := `<!doctype html><script>
const socket = new WebSocket(location.href.replace('http', 'ws') + 'live', ` + string(names) + `);
socket.binaryType = 'arraybuffer';
const tell = (bytes) => fetch('/told', { method: 'POST', body: JSON.stringify({ protocol: socket.protocol, bytes }) });
socket.onmessage = (event) => { socket.onmessage = socket.onclose = null; tell(event.data.byteLength); };
socket.onclose = () => tell(-1);
</script>`

	served, seen := offering(t)
	told := make(chan outcome, 1)
	mux := http.NewServeMux()
	mux.Handle("/live", served.Config.Handler)
	mux.HandleFunc("POST /told", func(_ http.ResponseWriter, r *http.Request) {
		var got outcome
		if err := json.NewDecoder(r.Body).Decode(&got); err == nil {
			told <- got
		}
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(page))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	//nolint:gosec // G204: the browser the person running the trial names
	run := exec.CommandContext(ctx, browser, "--headless", "--no-first-run", "--remote-debugging-port=0",
		"--user-data-dir="+t.TempDir(), server.URL+"/")
	if err := run.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); _ = run.Wait() }()

	select {
	case got := <-told:
		if got.Protocol != Subprotocol || got.Bytes <= 0 {
			t.Errorf("the browser opened with %q and read %d bytes", got.Protocol, got.Bytes)
		}
	case <-ctx.Done():
		t.Fatal("the browser told nothing")
	}
	if got := <-seen; !slices.Equal(got, offered) {
		t.Errorf("the browser offered %v, want %v", got, offered)
	}
}
