// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	mediaservice "github.com/Jersyfi/hubtask/core/application/service/media"
	quotaservice "github.com/Jersyfi/hubtask/core/application/service/quota"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/port/storage"
)

var (
	annasImport = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c301")
	bertsImport = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c302")
	annasPhoto  = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c303")
	annasHeld   = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c304")
)

// convertUploads holds Anna's import, her photo staged as an attachment and a picture of hers the
// scanner holds, Bert's import, and what uploads holds besides.
type convertUploads struct{ uploads }

func (u convertUploads) Find(ctx context.Context, id shared.ID) (media.Object, error) {
	switch id {
	case annasImport:
		return media.Object{ID: id, Status: media.StatusReady, Usage: media.UsageImport, CreatedBy: anna, StorageKey: "k/import", ContentType: "text/plain", FileName: "notes.txt"}, nil
	case bertsImport:
		return media.Object{ID: id, Status: media.StatusReady, Usage: media.UsageImport, CreatedBy: bert, StorageKey: "k/bert"}, nil
	case annasPhoto:
		return media.Object{ID: id, Status: media.StatusReady, Usage: media.UsageAttachment, CreatedBy: anna, StorageKey: "k/photo"}, nil
	case annasHeld:
		return media.Object{ID: id, Status: media.StatusPendingScan, Usage: media.UsageAttachment, CreatedBy: anna}, nil
	}
	return u.uploads.Find(ctx, id)
}

func (u convertUploads) FindMany(ctx context.Context, ids []shared.ID) ([]media.Object, error) {
	var out []media.Object
	for _, id := range ids {
		if object, err := u.Find(ctx, id); err == nil {
			out = append(out, object)
		}
	}
	return out, nil
}

type bucket map[string]string

func (b bucket) Put(context.Context, storage.Upload) error { return nil }
func (b bucket) Delete(context.Context, string) error      { return nil }
func (b bucket) Get(_ context.Context, key string) (storage.Object, error) {
	return storage.Object{Content: io.NopCloser(strings.NewReader(b[key]))}, nil
}

// converter answers what it is set to, or waits for the deadline.
type converter struct {
	converted repository.Converted
	err       error
	wait      bool
	seen      []repository.ConvertSource
}

func (c *converter) Convert(ctx context.Context, source repository.ConvertSource) (repository.Converted, error) {
	c.seen = append(c.seen, source)
	if c.wait {
		<-ctx.Done()
		return repository.Converted{}, ctx.Err()
	}
	converted := c.converted
	converted.Scene.Elements = slices.Clone(converted.Scene.Elements)
	return converted, c.err
}

// ingest records what it stores; refuse answers a file by its name.
type ingest struct {
	mu     sync.Mutex
	stored []mediaservice.IngestedFile
	refuse map[string]error
	held   map[string]bool
}

func (i *ingest) IngestOne(_ context.Context, _ shared.ID, file mediaservice.IngestedFile) (mediaservice.Stored, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.refuse[file.FileName]; err != nil {
		return mediaservice.Stored{}, err
	}
	i.stored = append(i.stored, file)
	return mediaservice.Stored{ID: file.ID, Held: i.held[file.FileName]}, nil
}

func converting(g gate, c *converter) (ConvertWhiteboardFile, *store, *trail, *ingest) {
	s, boards, sink := studio(g)
	s.Media, s.Reader = convertUploads{}, reader{gate: g}
	stored := &ingest{}
	return ConvertWhiteboardFile{
		Studio: s, Converter: c, Store: bucket{"k/import": "one\ntwo", "k/photo": "png", "k/bert": "x"}, Ingest: stored,
		MaxUploadBytes: 1 << 20, Slots: NewConvertSlots(),
	}, boards, sink, stored
}

func notes(n int) repository.Converted {
	elements := make([]domain.Element, n)
	for i := range elements {
		elements[i] = domain.Element{ID: "n" + string(rune('a'+i%26)) + strings.Repeat("x", i/26), Kind: domain.KindSticky, X: float64(i * 180), Width: 160, Height: 160, Text: "note"}
	}
	return repository.Converted{Format: domain.FormatPlainText, Scene: domain.Scene{Elements: elements}}
}

func inline(words string) *string { return &words }

// UC-CNV-11 check 10: somebody who may only read the hub is refused, and nothing is read or kept.
func TestAReaderMayNotConvert(t *testing.T) {
	c := &converter{converted: notes(1)}
	h, _, sink, _ := converting(gate{reader: true}, c)
	_, err := h.Execute(t.Context(), actor(bert), ConvertCommand{HubID: hub, Content: inline("a")})
	if err == nil || len(c.seen) != 0 || len(sink.entries) != 0 {
		t.Fatalf("err %v, converted %d, audited %d", err, len(c.seen), len(sink.entries))
	}
	reader := actor(anna)
	reader.Scopes = []string{boardsRead}
	if _, err := h.Execute(t.Context(), reader, ConvertCommand{HubID: hub, Content: inline("a")}); err == nil {
		t.Fatal("a token without items:write converts")
	}
}

// UC-CNV-11 check 10: another person's upload, another workspace's or none is answered as not
// existing; an upload staged as an avatar is not read either.
func TestAConversionReadsNoUploadOfAnotherWorkspace(t *testing.T) {
	h, _, _, _ := converting(gate{}, &converter{converted: notes(1)})
	for _, id := range []shared.ID{bertsImport, shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c3ff"), annasAvatar} {
		_, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, MediaID: id})
		if detail(err) != "whiteboards.convert_file_not_found" {
			t.Fatalf("%s: %v", id, err)
		}
	}
	if _, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub}); detail(err) != "whiteboards.convert_source_missing" {
		t.Fatalf("no source: %v", err)
	}
	if _, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, MediaID: annasImport, Content: inline("a")}); detail(err) != "whiteboards.convert_source_missing" {
		t.Fatalf("both: %v", err)
	}
}

// oneUpload answers one upload of the given state for annasImport.
type oneUpload struct {
	convertUploads
	object media.Object
}

func (u oneUpload) Find(ctx context.Context, id shared.ID) (media.Object, error) {
	if id == annasImport {
		return u.object, nil
	}
	return u.convertUploads.Find(ctx, id)
}

// D-03: the caller's own upload is answered by its state - held by the scanner 409 held, infected
// and unscannable by the scan's own codes, staged but not sealed not found - and another person's,
// in any state, as not existing (T-04).
func TestTheCallersOwnUploadIsAnsweredByItsState(t *testing.T) {
	for _, tc := range []struct {
		status media.Status
		code   string
		is     error
	}{
		{media.StatusPendingScan, "whiteboards.convert_file_held", shared.ErrConflict},
		{media.StatusInfected, "media.infected", nil},
		{media.StatusUnscannable, "media.too_large_to_scan", nil},
		{media.StatusPending, "whiteboards.convert_file_not_found", shared.ErrNotFound},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			c := &converter{converted: notes(1)}
			h, _, _, _ := converting(gate{}, c)
			object := media.Object{ID: annasImport, Status: tc.status, Usage: media.UsageImport, CreatedBy: anna, StorageKey: "k/import"}
			h.Studio.Media = oneUpload{object: object}
			_, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, MediaID: annasImport})
			if detail(err) != tc.code || (tc.is != nil && !errors.Is(err, tc.is)) || len(c.seen) != 0 {
				t.Errorf("the owner: %v, converted %d; want %s", err, len(c.seen), tc.code)
			}
			_, err = h.Execute(t.Context(), actor(bert), ConvertCommand{HubID: hub, MediaID: annasImport})
			if detail(err) != "whiteboards.convert_file_not_found" {
				t.Errorf("another person: %v; want not found", err)
			}
		})
	}
}

func TestAConversionReadsTheCallersUploadAndAnswersItsObjects(t *testing.T) {
	c := &converter{converted: notes(2)}
	h, _, sink, _ := converting(gate{}, c)
	result, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, MediaID: annasImport, HeadRow: true, AtX: 100, AtY: -50})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(c.seen[0].Content); got != "one\ntwo" || !c.seen[0].Uploaded || c.seen[0].MaxFileBytes != 1<<20 {
		t.Fatalf("source %+v", c.seen[0])
	}
	if first := result.Scene.Elements[0]; first.X != 100 || first.Y != -50 {
		t.Fatalf("placed at %v,%v", first.X, first.Y)
	}
	entry := sink.entries[len(sink.entries)-1]
	if entry.Action != BoardConvertedAction || entry.TargetType != "hub" || entry.TargetID != hub {
		t.Fatalf("entry %+v", entry)
	}
	for field, change := range entry.Changes {
		if s, ok := change.(string); ok && strings.Contains(s, "note") {
			t.Fatalf("a word of the file reached the trail: %s %v", field, change)
		}
	}
	to := func(field string) any { return entry.Changes[field].(map[string]any)["to"] }
	if to("format") != "PLAIN_TEXT" || to("elements") != 2 || to("source") != annasImport.String() {
		t.Fatalf("changes %v", entry.Changes)
	}
}

// UC-CNV-11 check 5: more objects than the board has room for are refused with both numbers;
// nothing is cut.
func TestAConversionPastTheBoardsRoomIsRefusedWithTheNumber(t *testing.T) {
	h, boards, _, _ := converting(gate{}, &converter{converted: notes(20)})
	full := notes(domain.MaxElements - 10).Scene
	board := domain.Board{ID: shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c310"), TenantID: tenant, HubID: hub, Scene: full}
	boards.boards[board.ID] = board
	_, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, Content: inline("x"), WhiteboardID: board.ID})
	refusal := shared.AsError(err)
	if refusal.DetailCode != "whiteboards.convert_too_many_elements" || refusal.Params["found"] != "20" || refusal.Params["room"] != "10" {
		t.Fatalf("got %v %v", err, refusal.Params)
	}
	other := domain.Board{ID: shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c311"), TenantID: tenant, HubID: private}
	boards.boards[other.ID] = other
	if _, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, Content: inline("x"), WhiteboardID: other.ID}); detail(err) != "whiteboards.not_found" {
		t.Fatalf("a board of another hub: %v", err)
	}
}

func pictured() repository.Converted {
	return repository.Converted{
		Format: domain.FormatNativePackage, Title: "Moved",
		Scene: domain.Scene{Elements: []domain.Element{
			{ID: "a", Kind: domain.KindImage, Width: 4, Height: 3, Media: "file1"},
			{ID: "b", Kind: domain.KindFile, X: 10, Width: 4, Height: 3, Media: "file2"},
			{ID: "c", Kind: domain.KindConnector, From: "a", To: "b"},
			{ID: "d", Kind: domain.KindImage, X: 20, Width: 4, Height: 3, Media: annasPicture},
			{ID: "e", Kind: domain.KindImage, X: 30, Width: 4, Height: 3, Media: privatePic},
		}},
		Pictures: []repository.Picture{
			{Ref: "file1", Bytes: []byte("png"), ClaimedType: "image/png", Name: "week.png"},
			{Ref: "file2", Bytes: []byte("virus"), Name: "bad.pdf"},
		},
	}
}

// UC-CNV-11 check 8: the pictures a file carried become the caller's uploads under the
// identifiers their objects name and are placed on the board named; an infected one is taken out
// with its objects; a file of another hub's board the caller may not read is kept and reported.
func TestAConversionStoresItsPicturesAndPlacesThem(t *testing.T) {
	h, boards, sink, stored := converting(gate{}, &converter{converted: pictured()})
	stored.refuse = map[string]error{"bad.pdf": media.Infected()}
	board := domain.Board{ID: shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c320"), TenantID: tenant, HubID: hub}
	boards.boards[board.ID] = board
	result, err := h.Execute(t.Context(), actor(bert), ConvertCommand{HubID: hub, Content: inline("x"), WhiteboardID: board.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.stored) != 1 || stored.stored[0].UploadedBy != bert || stored.stored[0].ClaimedType != "image/png" {
		t.Fatalf("stored %+v", stored.stored)
	}
	at := map[string]domain.Element{}
	for _, e := range result.Scene.Elements {
		at[e.ID] = e
	}
	if at["a"].Media != stored.stored[0].ID {
		t.Fatalf("the picture's object names its new upload: %+v", at["a"])
	}
	if _, kept := at["b"]; kept || at["c"].To != "" {
		t.Fatalf("the infected file's object is out, its connector free: %+v", result.Scene.Elements)
	}
	if !slicesEqual(boards.media[board.ID], []shared.ID{annasPicture, at["a"].Media}) {
		t.Fatalf("placed %v", boards.media[board.ID])
	}
	rows := map[domain.ReportCode]domain.ReportRow{}
	for _, row := range append(result.Report.Approximated(), result.Report.LeftOut()...) {
		rows[row.Code] = row
	}
	if rows[domain.ReportPictureInfected].Count != 1 || rows[domain.ReportFileNotCarried].ElementIDs[0] != "e" {
		t.Fatalf("report %+v", rows)
	}
	actions := []string{}
	for _, entry := range sink.entries {
		actions = append(actions, string(entry.Action))
	}
	if strings.Join(actions, ",") != "whiteboard.media_placed,whiteboard.converted" {
		t.Fatalf("audit %v", actions)
	}
}

func slicesEqual(a, b []shared.ID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// A dry run answers the objects and the report and stores, places and records nothing; its
// pictures' objects carry no media_id.
func TestADryRunStoresNothing(t *testing.T) {
	h, _, sink, stored := converting(gate{}, &converter{converted: pictured()})
	result, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, Content: inline("x"), DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.stored) != 0 || len(sink.entries) != 0 {
		t.Fatalf("stored %d, audited %d", len(stored.stored), len(sink.entries))
	}
	out := ConversionOutput(result, true)
	elements := out["elements"].([]usecase.Output)
	if elements[0]["media_id"] != nil || elements[3]["media_id"] != annasPicture.String() {
		t.Fatalf("elements %v / %v", elements[0], elements[3])
	}
	files := out["files"].([]usecase.Output)
	if len(files) != 4 || files[0]["media_id"] != annasPicture.String() || files[2]["media_id"] != nil || files[3]["media_id"] != nil {
		t.Fatalf("files %v", files)
	}
}

// A picture uploaded as an attachment is drawn itself; one uploaded as an import is stored again
// as an attachment, for an import attaches to nothing.
func TestAPictureUploadIsDrawnByItself(t *testing.T) {
	picture := repository.Converted{Format: domain.FormatPicture, Scene: domain.Scene{Elements: []domain.Element{
		{ID: "p", Kind: domain.KindImage, Width: 320, Height: 200, Media: repository.SourceRef},
	}}}
	h, _, _, stored := converting(gate{}, &converter{converted: picture})
	result, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, MediaID: annasPhoto})
	if err != nil || result.Scene.Elements[0].Media != annasPhoto || len(stored.stored) != 0 {
		t.Fatalf("err %v, %+v, stored %d", err, result.Scene.Elements, len(stored.stored))
	}
	result, err = h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, MediaID: annasImport})
	if err != nil || len(stored.stored) != 1 || result.Scene.Elements[0].Media != stored.stored[0].ID || stored.stored[0].FileName != "notes.txt" {
		t.Fatalf("err %v, %+v, stored %+v", err, result.Scene.Elements, stored.stored)
	}
}

// The conversion runs under its own deadline; one that passes is answered as such.
func TestAConversionPastItsDeadlineIsAnsweredSo(t *testing.T) {
	h, _, sink, _ := converting(gate{}, &converter{wait: true})
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	_, err := h.Execute(ctx, actor(anna), ConvertCommand{HubID: hub, Content: inline("x")})
	if refusal := shared.AsError(err); refusal.DetailCode != "whiteboards.convert_timeout" || refusal.Params["seconds"] != "25" || len(sink.entries) != 0 {
		t.Fatalf("got %v", err)
	}
}

// One conversion runs on a process at a time; a second waits five seconds and is answered busy.
func TestASecondConversionAtOnceIsAnsweredBusy(t *testing.T) {
	h, _, _, _ := converting(gate{}, &converter{converted: notes(1)})
	h.Slots <- struct{}{}
	_, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, Content: inline("x")})
	if refusal := shared.AsError(err); refusal.DetailCode != "whiteboards.convert_busy" || refusal.Params["retry_after_seconds"] != "5" {
		t.Fatalf("got %v", err)
	}
	<-h.Slots
	if _, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, Content: inline("x")}); err != nil {
		t.Fatalf("the slot is free again: %v", err)
	}
}

// The doors' input reaches the use case as sent: the text untrimmed, the head row true unless
// said, the point checked.
func TestTheConversionsInputIsReadAsSent(t *testing.T) {
	c := &converter{converted: notes(1)}
	h, _, _, _ := converting(gate{}, c)
	handler := h.Descriptor().Handler
	out, err := handler.Invoke(t.Context(), actor(anna), map[string]any{
		"hub_id": hub.String(), "content": "\ta\tb\n", "values_as": "NOTE_PER_ROW", "at": map[string]any{"x": 10.0, "y": 20.0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := c.seen[0]; string(got.Content) != "\ta\tb\n" || !got.HeadRow || got.ValuesAs != domain.ValuesAsNotePerRow {
		t.Fatalf("source %+v", got)
	}
	if out["format"] != "PLAIN_TEXT" || out["title"] != nil || out["width"] != 160.0 {
		t.Fatalf("out %v", out)
	}
	if _, err := handler.Invoke(t.Context(), actor(anna), map[string]any{
		"hub_id": hub.String(), "content": "a", "at": map[string]any{"x": 2e6, "y": 0.0},
	}); detail(err) != "whiteboards.element_out_of_bounds" {
		t.Fatalf("a point off the board: %v", err)
	}
}

// quotaAt is a workspace's media quota with this much used of the limit.
type quotaAt struct {
	used, limit int64
	asked       []int64
}

func (q *quotaAt) MediaBytes(_ context.Context, _ string, adding int64) error {
	q.asked = append(q.asked, adding)
	if q.used+adding > q.limit {
		return quotaservice.Exceeded(quotaservice.MediaBytes, q.limit, q.used)
	}
	return nil
}

// The pictures a file carries are judged against the workspace's media quota, as an upload is,
// by the sum of their bytes before any is stored: a workspace at its quota stores nothing, and a
// dry run answers the same refusal.
func TestAConversionPastTheMediaQuotaStoresNothing(t *testing.T) {
	for _, dryRun := range []bool{false, true} {
		h, _, sink, stored := converting(gate{}, &converter{converted: pictured()})
		quota := &quotaAt{used: 100, limit: 105}
		h.Quota = quota
		_, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, Content: inline("x"), DryRun: dryRun})
		if detail(err) != "capacity."+quotaservice.MediaBytes {
			t.Fatalf("dry run %v: %v", dryRun, err)
		}
		if len(stored.stored) != 0 || len(sink.entries) != 0 || !slices.Equal(quota.asked, []int64{int64(len("png") + len("virus"))}) {
			t.Fatalf("dry run %v: stored %d, audited %d, asked %v", dryRun, len(stored.stored), len(sink.entries), quota.asked)
		}
	}
	h, _, _, stored := converting(gate{}, &converter{converted: pictured()})
	h.Quota = &quotaAt{used: 100, limit: 108}
	if _, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, Content: inline("x")}); err != nil || len(stored.stored) != 2 {
		t.Fatalf("within the quota: %v, stored %d", err, len(stored.stored))
	}
}

// §6.6: the result is judged (step 7) before anything is stored (step 8); a result the scene's
// bounds refuse stores nothing.
func TestAResultTheSceneRefusesStoresNothing(t *testing.T) {
	refused := pictured()
	refused.Scene.Elements = append(refused.Scene.Elements, domain.Element{ID: "a", Kind: domain.KindSticky, Width: 1, Height: 1})
	h, _, sink, stored := converting(gate{}, &converter{converted: refused})
	_, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, Content: inline("x")})
	if detail(err) != "whiteboards.convert_defect" || len(stored.stored) != 0 || len(sink.entries) != 0 {
		t.Fatalf("err %v, stored %d, audited %d", err, len(stored.stored), len(sink.entries))
	}
}

// §6.4.1, §6.6 step 8: a file the native file names that the scanner still holds is answered as
// held and reported, never placed; a carried picture the scanner holds is not placed either.
func TestAHeldFileIsReportedAndNotPlaced(t *testing.T) {
	converted := pictured()
	converted.Scene.Elements = append(converted.Scene.Elements, domain.Element{ID: "h", Kind: domain.KindImage, X: 40, Width: 4, Height: 3, Media: annasHeld})
	h, boards, _, stored := converting(gate{}, &converter{converted: converted})
	stored.held = map[string]bool{"week.png": true}
	board := domain.Board{ID: shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c321"), TenantID: tenant, HubID: hub}
	boards.boards[board.ID] = board
	result, err := h.Execute(t.Context(), actor(anna), ConvertCommand{HubID: hub, Content: inline("x"), WhiteboardID: board.ID})
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]any{}
	for _, file := range ConversionOutput(result, false)["files"].([]usecase.Output) {
		states[file["element_ids"].([]string)[0]] = file["state"]
		if file["state"] == "PENDING_SCAN" && file["placed"] != false {
			t.Fatalf("a held file was placed: %v", file)
		}
	}
	if states["h"] != "PENDING_SCAN" || states["a"] != "PENDING_SCAN" || states["d"] != "READY" {
		t.Fatalf("states %v", states)
	}
	at := map[string]domain.Element{}
	for _, e := range result.Scene.Elements {
		at[e.ID] = e
	}
	if placed := boards.media[board.ID]; slices.Contains(placed, annasHeld) || slices.Contains(placed, at["a"].Media) || len(placed) != 3 {
		t.Fatalf("placed %v", boards.media[board.ID])
	}
	if result.Report.Count(domain.ReportPictureHeldForScan) != 2 {
		t.Fatalf("report %+v", result.Report.Approximated())
	}
}
