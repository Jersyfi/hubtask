// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	quotarepo "github.com/Jersyfi/hubtask/core/application/repository/quota"
	mediaservice "github.com/Jersyfi/hubtask/core/application/service/media"
	quotaservice "github.com/Jersyfi/hubtask/core/application/service/quota"
	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	storageport "github.com/Jersyfi/hubtask/core/port/storage"
	"github.com/Jersyfi/hubtask/infrastructure/automation"
	"github.com/Jersyfi/hubtask/infrastructure/boardfile"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/storage"
	textadapter "github.com/Jersyfi/hubtask/infrastructure/text"
	"github.com/Jersyfi/hubtask/presentation/mcp"
	"github.com/Jersyfi/hubtask/presentation/rest"
)

// The conversion (UC-CNV-11, UC-CNV-03 check 10) against PostgreSQL, the production audit sink, a
// local object store and the real readers: what a converted file becomes, whose its pictures are,
// what becomes of them unused, and that every door answers alike.

const convertUploadLimit = 64 << 20

// convertWorld is the conversion as the server wires it, against the database and a local store.
type convertWorld struct {
	store    storage.LocalStorage
	registry *usecase.Registry
}

func newConvertWorld(ctx context.Context, t *testing.T) convertWorld {
	t.Helper()
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	studio := boardStudio(ctx, t)
	studio.Media = mediaRepo()
	studio.Sizer = postgres.WhiteboardSceneSizer{}
	studio.Text = textadapter.Forms{}
	store := storage.NewLocalStorage(t.TempDir())
	var config env.Config
	config.Request.MaxUploadBytes = convertUploadLimit
	convert := whiteboardservice.ConvertWhiteboardFile{
		Studio: studio, Converter: boardfile.New(), Store: store, MaxUploadBytes: convertUploadLimit,
		Slots: whiteboardservice.NewConvertSlots(),
		Quota: quotaservice.Guard{
			Store: postgres.NewQuotaRepository(), Usage: postgres.NewQuotaRepository(), Meter: postgres.NewQuotaRepository(),
			Tenancy: env.TenancyMulti,
		},
		Ingest: mediaservice.IngestMedia{
			Objects: mediaRepo(), Store: store, Guard: storage.NewUploadGuard(),
			UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)), Clock: clockadapter.System{}, IDs: ids,
			Config: config, Text: textadapter.Forms{},
		},
	}
	registry, err := usecase.NewRegistry(nil,
		convert.Descriptor(),
		whiteboardservice.CreateWhiteboard{Studio: studio}.Descriptor(),
		whiteboardservice.ReadWhiteboard{Studio: studio}.Descriptor(),
		whiteboardservice.ExportWhiteboard{Studio: studio}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return convertWorld{store: store, registry: registry}
}

// upload seeds a confirmed upload of a person's own with its bytes in the store.
func (w convertWorld) upload(ctx context.Context, t *testing.T, tenant, by shared.ID, usage, mime string, content []byte) shared.ID {
	t.Helper()
	id := freshID(t)
	key := "media/" + id.String()
	if err := w.store.Put(ctx, storageport.Upload{Key: key, Content: bytes.NewReader(content), Size: int64(len(content)), ContentType: mime}); err != nil {
		t.Fatalf("storing the upload: %v", err)
	}
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage, status, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'READY', $8)`,
		id.String(), tenant.String(), key, mime, len(content), "sha-"+id.String(), usage, by.String()); err != nil {
		t.Fatalf("seeding the upload: %v", err)
	}
	return id
}

// stored reads the bytes a media object holds in the store.
func (w convertWorld) stored(ctx context.Context, t *testing.T, tenant, id shared.ID) []byte {
	t.Helper()
	object := findMedia(ctx, t, tenant, id)
	got, err := w.store.Get(ctx, object.StorageKey)
	if err != nil {
		t.Fatalf("reading %s from the store: %v", id, err)
	}
	defer func() { _ = got.Content.Close() }()
	content, err := io.ReadAll(got.Content)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

// hubIn seeds a hub of a workspace.
func hubIn(ctx context.Context, t *testing.T, tenant, by shared.ID) shared.ID {
	t.Helper()
	seedContainerTenants(ctx, t)
	hub := freshID(t)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		_, err := containerRepo().Insert(ctx, containerIn(tenant, by, hub, freshName(t), "a0"))
		return err
	}); err != nil {
		t.Fatalf("seeding the hub: %v", err)
	}
	return hub
}

// picturePNG is a real PNG of a size and a colour, so two pictures differ by their bytes.
func picturePNG(t *testing.T, width, height int, shade uint8) []byte {
	t.Helper()
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := range width {
		for y := range height {
			canvas.Set(x, y, color.RGBA{R: shade, G: uint8(x), B: uint8(y), A: 255})
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, canvas); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// packageOf writes a native package as specification.md §2.9 describes it: the board's document,
// whose files name their entries by hash, and an entry per file.
func packageOf(t *testing.T, document map[string]any, files map[string][]byte) []byte {
	t.Helper()
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	listed, _ := document["files"].([]any)
	for _, each := range listed {
		file := each.(map[string]any)
		content := files[file["media_id"].(string)]
		sum := sha256.Sum256(content)
		file["sha256"] = hex.EncodeToString(sum[:])
		file["path"] = "files/" + file["sha256"].(string)
		entry, err := archive.CreateHeader(&zip.FileHeader{Name: file["path"].(string), Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	board, err := archive.Create("hubtask-board.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewEncoder(board).Encode(document); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// plain answers a use case's output as the JSON a door sends, read back.
func plain(t *testing.T, value any) any {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func (w convertWorld) invoke(ctx context.Context, t *testing.T, name string, actor appshared.ActorContext, in usecase.Input) usecase.Output {
	t.Helper()
	out, err := w.registry.Invoke(ctx, name, actor, in)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return out
}

// retro is a native file of version 2: a note, a shape joined to it, and a picture it carries.
func retro(picture shared.ID) map[string]any {
	return map[string]any{
		"format": "hubtask.whiteboard", "version": 2, "title": "Retro",
		"elements": []any{
			map[string]any{"id": "n1", "kind": "STICKY", "x": 0, "y": 0, "width": 160, "height": 160, "text": "Went well", "color_token": "amber"},
			map[string]any{"id": "s1", "kind": "SHAPE", "shape": "ROUNDED", "x": 400, "y": 0, "width": 220, "height": 56, "text": "Next"},
			map[string]any{"id": "l1", "kind": "CONNECTOR", "from": "n1", "to": "s1", "route": "CURVED", "end": "ARROW"},
			map[string]any{"id": "p1", "kind": "IMAGE", "x": 0, "y": 300, "width": 64, "height": 48, "media_id": picture.String()},
		},
		"files": []any{map[string]any{"media_id": picture.String(), "name": "week.png", "content_type": "image/png", "byte_size": 0}},
	}
}

// pictureOf answers the IMAGE objects of an answer's elements.
func pictureOf(t *testing.T, elements any) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, each := range plain(t, elements).([]any) {
		if element := each.(map[string]any); element["kind"] == "IMAGE" {
			out = append(out, element)
		}
	}
	return out
}

// UC-CNV-11 check 3: a converted package makes a board whose objects are those answered, read back
// equal, its connector attached and its picture placed - and converted for an open board, the
// picture is placed there.
func TestAConvertedFileMakesABoard(t *testing.T) {
	ctx := context.Background()
	world := newConvertWorld(ctx, t)
	hub := hubIn(ctx, t, tenantA, authorA)
	actor := writer(tenantA, authorA)
	week := picturePNG(t, 64, 48, 10)
	original := freshID(t)
	file := packageOf(t, retro(original), map[string][]byte{original.String(): week})
	source := world.upload(ctx, t, tenantA, authorA, "IMPORT", "application/zip", file)

	converted := world.invoke(ctx, t, whiteboardservice.ConvertWhiteboardFileName, actor,
		usecase.Input{"hub_id": hub.String(), "media_id": source.String()})
	if converted["format"] != "NATIVE_PACKAGE" || converted["title"] != "Retro" {
		t.Fatalf("converted as %v %v", converted["format"], converted["title"])
	}
	elements := plain(t, converted["elements"]).([]any)
	made := world.invoke(ctx, t, whiteboardservice.CreateWhiteboardName, actor, usecase.Input{
		"hub_id": hub.String(), "title": "Retro", "elements": elements, "scene_version": 2,
	})
	read := world.invoke(ctx, t, whiteboardservice.ReadWhiteboardName, actor, usecase.Input{"whiteboard_id": made["id"]})
	if got := plain(t, read["elements"]); !reflect.DeepEqual(got, plain(t, elements)) {
		t.Errorf("the board reads\n%v\nwant the objects converted\n%v", got, elements)
	}
	if read["file_count"] != 1 {
		t.Errorf("file_count %v, want the picture placed", read["file_count"])
	}
	pictures := pictureOf(t, read["elements"])
	if len(pictures) != 1 || pictures[0]["media_id"] == original.String() {
		t.Fatalf("pictures %v, want one drawing a picture of its own", pictures)
	}
	placed := shared.MustParseID(pictures[0]["media_id"].(string))
	if !bytes.Equal(world.stored(ctx, t, tenantA, placed), week) {
		t.Error("the placed picture does not hold the file's bytes")
	}
	for _, each := range plain(t, read["elements"]).([]any) {
		if element := each.(map[string]any); element["kind"] == "CONNECTOR" && (element["from"] != "n1" || element["to"] != "s1") {
			t.Errorf("the connector runs from %v to %v, want n1 to s1", element["from"], element["to"])
		}
	}

	open := made["id"].(string)
	again := world.invoke(ctx, t, whiteboardservice.ConvertWhiteboardFileName, actor,
		usecase.Input{"hub_id": hub.String(), "media_id": source.String(), "whiteboard_id": open, "at": map[string]any{"x": 2000.0, "y": 0.0}})
	files := plain(t, again["files"]).([]any)
	if len(files) != 1 || files[0].(map[string]any)["placed"] != true {
		t.Fatalf("files %v, want the picture placed on the open board", files)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard_media WHERE whiteboard_id = $1`, open); rows != 2 {
		t.Errorf("%d files on the open board, want its own and the one converted for it", rows)
	}
}

// UC-CNV-11 check 8: a picture a file carried is an upload of the person who brought it, in their
// workspace; the workspace next door neither sees it nor converts the upload it came from.
func TestAConvertedPictureBelongsToTheCallersWorkspace(t *testing.T) {
	ctx := context.Background()
	world := newConvertWorld(ctx, t)
	hub := hubIn(ctx, t, tenantA, authorA)
	original := freshID(t)
	file := packageOf(t, retro(original), map[string][]byte{original.String(): picturePNG(t, 8, 8, 20)})
	source := world.upload(ctx, t, tenantA, authorA, "IMPORT", "application/zip", file)

	converted := world.invoke(ctx, t, whiteboardservice.ConvertWhiteboardFileName, writer(tenantA, authorA),
		usecase.Input{"hub_id": hub.String(), "media_id": source.String()})
	files := plain(t, converted["files"]).([]any)
	if len(files) != 1 {
		t.Fatalf("files %v, want the one picture", files)
	}
	picture := shared.MustParseID(files[0].(map[string]any)["media_id"].(string))
	object := findMedia(ctx, t, tenantA, picture)
	if object.TenantID != tenantA || object.CreatedBy != authorA || object.Usage != "ATTACHMENT" || object.Status != "READY" {
		t.Errorf("the picture is %+v, want a confirmed attachment of the caller's", object)
	}

	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		if _, err := mediaRepo().Find(ctx, picture); err == nil {
			t.Error("the workspace next door found the converted picture")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	nextDoor := hubIn(ctx, t, tenantB, authorA)
	_, err := world.registry.Invoke(ctx, whiteboardservice.ConvertWhiteboardFileName, writer(tenantB, authorA),
		usecase.Input{"hub_id": nextDoor.String(), "media_id": source.String()})
	if shared.AsError(err).DetailCode != "whiteboards.convert_file_not_found" {
		t.Errorf("converting the next door's upload answered %v, want convert_file_not_found", err)
	}
}

// D-03: the caller's own upload the scanner still holds is answered 409 held against PostgreSQL,
// and the same upload named by somebody else of the workspace still as not existing.
func TestTheCallersHeldUploadIsAnsweredHeld(t *testing.T) {
	ctx := context.Background()
	world := newConvertWorld(ctx, t)
	hub := hubIn(ctx, t, tenantA, authorA)
	source := world.upload(ctx, t, tenantA, authorA, "IMPORT", "text/plain", []byte("one\ntwo"))
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE media_object SET status = 'PENDING_SCAN' WHERE id = $1`, source.String()); err != nil {
		t.Fatal(err)
	}
	_, err := world.registry.Invoke(ctx, whiteboardservice.ConvertWhiteboardFileName, writer(tenantA, authorA),
		usecase.Input{"hub_id": hub.String(), "media_id": source.String()})
	if refusal := shared.AsError(err); refusal == nil || refusal.DetailCode != "whiteboards.convert_file_held" || !errors.Is(err, shared.ErrConflict) {
		t.Errorf("the owner's held upload answered %v, want 409 convert_file_held", err)
	}
	_, err = world.registry.Invoke(ctx, whiteboardservice.ConvertWhiteboardFileName, writer(tenantA, authorB),
		usecase.Input{"hub_id": hub.String(), "media_id": source.String()})
	if shared.AsError(err).DetailCode != "whiteboards.convert_file_not_found" {
		t.Errorf("another person naming it answered %v, want convert_file_not_found", err)
	}
}

// UC-CNV-11 check 8: the pictures of a conversion nobody uses are gone within a day - the
// reconciliation's passes, six hours apart with the production graces, stamp, mark and remove them.
// In a workspace of its own: a pass sweeps the whole workspace a day ahead, and in the shared one it
// reached other tests' files, marked gone yet still attached to an entry, whose removal fails on the
// attachment's foreign key.
func TestAnUnusedConvertedPictureIsReclaimed(t *testing.T) {
	ctx := context.Background()
	world := newConvertWorld(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	hub := hubIn(ctx, t, tenant, author)
	original := freshID(t)
	file := packageOf(t, retro(original), map[string][]byte{original.String(): picturePNG(t, 8, 8, 30)})
	source := world.upload(ctx, t, tenant, author, "IMPORT", "application/zip", file)
	converted := world.invoke(ctx, t, whiteboardservice.ConvertWhiteboardFileName, writer(tenant, author),
		usecase.Input{"hub_id": hub.String(), "media_id": source.String()})
	picture := shared.MustParseID(plain(t, converted["files"]).([]any)[0].(map[string]any)["media_id"].(string))
	key := findMedia(ctx, t, tenant, picture).StorageKey

	reconcile := mediaservice.ReconcileMedia{
		Objects: mediaRepo(), Store: world.store, Removals: postgres.NewLifecycleRepository(),
		UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)),
		Config: env.MediaConfig{
			StagingGrace: 24 * time.Hour, UnreferencedGrace: time.Hour, OrphanGrace: time.Hour, BatchSize: 1000,
		},
		Retention: env.RetentionConfig{TombstoneWindow: 90 * 24 * time.Hour},
	}
	system := appshared.ActorContext{Kind: appshared.ActorSystem, TenantID: tenant}
	start := time.Now()
	for pass := 1; pass <= 4; pass++ {
		reconcile.Clock = clock.Fixed(start.Add(time.Duration(pass) * 6 * time.Hour))
		if _, err := reconcile.Execute(ctx, system); err != nil {
			t.Fatalf("pass %d: %v", pass, err)
		}
	}
	if _, err := world.store.Get(ctx, key); err == nil {
		t.Error("the unused picture's bytes are still stored after a day")
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := mediaRepo().Find(ctx, picture); err == nil {
			t.Error("the unused picture's record is still there after a day")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// readingList is an outline sent as text, with a member OPML has and the board does not.
const readingList = `<?xml version="1.0"?>
<opml version="2.0"><head><title>Kirschblüte reading</title></head><body>
<outline text="Kirschblüte books" _status="open"><outline text="Novels"/><outline text="Essays"/></outline>
</body></opml>`

// throughEachDoor converts the same text through the catalogue, REST, MCP and a rule's action.
func throughEachDoor(ctx context.Context, t *testing.T, registry *usecase.Registry, hub shared.ID) map[string]any {
	t.Helper()
	actor := writer(tenantA, authorA)
	answers := map[string]any{}

	direct, err := registry.Invoke(ctx, whiteboardservice.ConvertWhiteboardFileName, actor,
		usecase.Input{"hub_id": hub.String(), "content": readingList})
	if err != nil {
		t.Fatalf("the catalogue: %v", err)
	}
	answers["catalogue"] = plain(t, direct)

	controller := rest.NewRestController()
	controller.UseCases = registry
	body, _ := json.Marshal(map[string]any{"content": readingList})
	request := httptest.NewRequestWithContext(appshared.ContextWithActor(ctx, actor), http.MethodPost,
		rest.APIBasePath+"/hubs/"+hub.String()+"/whiteboards:convert", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	controller.Routes().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("REST answered %d: %s", recorder.Code, recorder.Body)
	}
	var viaREST any
	if err := json.Unmarshal(recorder.Body.Bytes(), &viaREST); err != nil {
		t.Fatal(err)
	}
	answers["REST"] = viaREST

	arguments, _ := json.Marshal(map[string]any{"hub_id": hub.String(), "content": readingList})
	call := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"convert_whiteboard_file","arguments":` + string(arguments) + `}}`
	server := mcp.Server{Catalogue: registry, Name: "hubtask", Version: "test"}
	request = httptest.NewRequestWithContext(appshared.ContextWithActor(ctx, actor), http.MethodPost, mcp.Path, strings.NewReader(call))
	recorder = httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	var viaMCP struct {
		Result struct {
			IsError    bool `json:"isError"`
			Structured any  `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &viaMCP); err != nil || viaMCP.Result.IsError {
		t.Fatalf("MCP answered %s (%v)", recorder.Body, err)
	}
	answers["MCP"] = viaMCP.Result.Structured

	rule := actor
	rule.Kind = appshared.ActorAutomation
	out, err := automation.NewActionDispatcher(registry).Dispatch(ctx, rule, automation.Action{
		Kind: "CONVERT_WHITEBOARD_FILE", Params: map[string]any{"hub_id": hub.String(), "content": readingList},
	}, nil)
	if err != nil {
		t.Fatalf("a rule's action: %v", err)
	}
	answers["automation"] = plain(t, out)
	return answers
}

// withoutNulls drops the members that are null: an element's optional member is answered null by
// the catalogue and left out by REST, which the contract reads alike.
func withoutNulls(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := map[string]any{}
		for key, member := range v {
			if member != nil {
				out[key] = withoutNulls(member)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, member := range v {
			out[i] = withoutNulls(member)
		}
		return out
	}
	return value
}

// UC-CNV-11 checks 4 and 9: the same outline converted through the catalogue, REST, MCP and a
// rule's action answers the same tree, counts and report, and each conversion leaves one entry of
// one shape.
func TestAConversionAnswersTheSameThroughEveryDoor(t *testing.T) {
	ctx := context.Background()
	world := newConvertWorld(ctx, t)
	hub := hubIn(ctx, t, tenantA, authorA)
	answers := throughEachDoor(ctx, t, world.registry, hub)

	want := answers["catalogue"].(map[string]any)
	if want["format"] != "OPML" || len(want["elements"].([]any)) != 5 {
		t.Fatalf("the catalogue answered %v with %d objects, want an OPML tree of three nodes and two connectors",
			want["format"], len(want["elements"].([]any)))
	}
	for door, answer := range answers {
		got := answer.(map[string]any)
		for _, member := range []string{"format", "title", "elements", "counts", "report", "width", "height", "files"} {
			if !reflect.DeepEqual(withoutNulls(got[member]), withoutNulls(want[member])) {
				t.Errorf("%s answered %s\n%v\nwant\n%v", door, member, got[member], want[member])
			}
		}
	}

	rows, err := adminPool(ctx, t).Query(ctx, `
		SELECT actor_type, changes::text FROM audit_log
		WHERE tenant_id = $1 AND action = 'whiteboard.converted' AND target_id = $2`, tenantA.String(), hub.String())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	kinds, shapes := map[string]bool{}, map[string]bool{}
	for rows.Next() {
		var kind, changes string
		if err := rows.Scan(&kind, &changes); err != nil {
			t.Fatal(err)
		}
		kinds[kind] = true
		shapes[shapeOf(t, changes)] = true
	}
	if len(kinds) != 3 || len(shapes) != 1 {
		t.Errorf("entries by %v of shapes %v, want a person's, an agent's and a rule's of one shape", kinds, shapes)
	}
	if entries := countIn(ctx, t, `SELECT count(*) FROM audit_log WHERE action = 'whiteboard.converted' AND target_id = $1`, hub.String()); entries != 4 {
		t.Errorf("%d entries, want one per conversion", entries)
	}
}

// UC-CNV-11 check 9 and rule 10: the trail records a conversion's format and counts against the
// real sink, and no word of the file - neither its title nor a node's words.
func TestAConversionIsAuditedWithoutWords(t *testing.T) {
	ctx := context.Background()
	world := newConvertWorld(ctx, t)
	hub := hubIn(ctx, t, tenantA, authorA)
	world.invoke(ctx, t, whiteboardservice.ConvertWhiteboardFileName, writer(tenantA, authorA),
		usecase.Input{"hub_id": hub.String(), "content": readingList})

	var entry, changes string
	if err := adminPool(ctx, t).QueryRow(ctx, `
		SELECT row_to_json(a)::text, changes::text FROM audit_log a
		WHERE tenant_id = $1 AND action = 'whiteboard.converted' AND target_id = $2`,
		tenantA.String(), hub.String()).Scan(&entry, &changes); err != nil {
		t.Fatalf("reading the entry: %v", err)
	}
	for _, words := range []string{"Kirschbl", "reading", "Novels", "Essays", "books"} {
		if strings.Contains(entry, words) {
			t.Errorf("the entry holds the file's words %q: %s", words, entry)
		}
	}
	var recorded map[string]map[string]any
	if err := json.Unmarshal([]byte(changes), &recorded); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(changes, `"OPML"`) || recorded["elements"] == nil || recorded["left_out"] == nil {
		t.Errorf("the entry records %s, want the format and the counts", changes)
	}
}

// UC-CNV-03 check 10: a board exported in one workspace and saved as a package with its picture
// is made again, picture and all, by the conversion in another workspace.
func TestAPackageMovesABoardToAnotherWorkspace(t *testing.T) {
	ctx := context.Background()
	world := newConvertWorld(ctx, t)
	from := hubIn(ctx, t, tenantA, authorA)
	week := picturePNG(t, 64, 48, 40)
	picture := world.upload(ctx, t, tenantA, authorA, "ATTACHMENT", "image/png", week)
	here := writer(tenantA, authorA)
	document := retro(picture)
	made := world.invoke(ctx, t, whiteboardservice.CreateWhiteboardName, here, usecase.Input{
		"hub_id": from.String(), "title": "Retro", "elements": plain(t, document["elements"]), "scene_version": 2,
	})
	exported := plain(t, world.invoke(ctx, t, whiteboardservice.ExportWhiteboardName, here,
		usecase.Input{"whiteboard_id": made["id"]})).(map[string]any)
	if len(exported["files"].([]any)) != 1 {
		t.Fatalf("the export names files %v, want the picture", exported["files"])
	}
	file := packageOf(t, exported, map[string][]byte{picture.String(): world.stored(ctx, t, tenantA, picture)})

	to := hubIn(ctx, t, tenantB, authorB)
	there := writer(tenantB, authorB)
	source := world.upload(ctx, t, tenantB, authorB, "IMPORT", "application/zip", file)
	converted := world.invoke(ctx, t, whiteboardservice.ConvertWhiteboardFileName, there,
		usecase.Input{"hub_id": to.String(), "media_id": source.String()})
	if left := plain(t, converted["report"]).(map[string]any)["left_out"].([]any); len(left) != 0 {
		t.Errorf("the package left out %v", left)
	}
	moved := world.invoke(ctx, t, whiteboardservice.CreateWhiteboardName, there, usecase.Input{
		"hub_id": to.String(), "title": converted["title"], "elements": plain(t, converted["elements"]), "scene_version": 2,
	})
	read := world.invoke(ctx, t, whiteboardservice.ReadWhiteboardName, there, usecase.Input{"whiteboard_id": moved["id"]})

	before, after := plain(t, exported["elements"]).([]any), plain(t, read["elements"]).([]any)
	if len(before) != len(after) {
		t.Fatalf("%d objects arrived, want the %d exported", len(after), len(before))
	}
	for i := range before {
		a, b := before[i].(map[string]any), after[i].(map[string]any)
		if a["kind"] == "IMAGE" {
			delete(a, "media_id")
			delete(b, "media_id")
		}
		if !reflect.DeepEqual(a, b) {
			t.Errorf("object %d arrived as\n%v\nwant\n%v", i, b, a)
		}
	}
	pictures := pictureOf(t, read["elements"])
	arrived := shared.MustParseID(pictures[0]["media_id"].(string))
	if object := findMedia(ctx, t, tenantB, arrived); object.TenantID != tenantB || object.CreatedBy != authorB {
		t.Errorf("the picture arrived as %+v, want the second workspace's, of the person who brought it", object)
	}
	if !bytes.Equal(world.stored(ctx, t, tenantB, arrived), week) {
		t.Error("the picture arrived with other bytes")
	}
	if read["file_count"] != 1 || read["title"] != "Retro" {
		t.Errorf("the board arrived as %v with %v files, want Retro with its picture", read["title"], read["file_count"])
	}
}

// specification.md §11.1: a package of 500 pictures of 100 KiB is converted and stored on local
// storage in under 20 seconds.
func TestAPackageOfFiveHundredPicturesConvertsInTime(t *testing.T) {
	ctx := context.Background()
	world := newConvertWorld(ctx, t)
	hub := hubIn(ctx, t, tenantA, authorA)
	elements, listed, files := []any{}, []any{}, map[string][]byte{}
	signature := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	for i := range 500 {
		id := freshID(t)
		content := bytes.Repeat([]byte{byte(i), byte(i >> 8), 7}, 100<<10/3)
		content = append(append(append([]byte{}, signature...), content...), byte(i))
		files[id.String()] = content
		elements = append(elements, map[string]any{
			"id": "p" + id.String()[24:], "kind": "IMAGE", "x": float64(i%25) * 120, "y": float64(i/25) * 120,
			"width": 100, "height": 100, "media_id": id.String(),
		})
		listed = append(listed, map[string]any{"media_id": id.String(), "name": "p.png", "content_type": "image/png", "byte_size": len(content)})
	}
	file := packageOf(t, map[string]any{"format": "hubtask.whiteboard", "version": 2, "title": "Pictures", "elements": elements, "files": listed}, files)
	source := world.upload(ctx, t, tenantA, authorA, "IMPORT", "application/zip", file)

	began := time.Now()
	converted := world.invoke(ctx, t, whiteboardservice.ConvertWhiteboardFileName, writer(tenantA, authorA),
		usecase.Input{"hub_id": hub.String(), "media_id": source.String()})
	took := time.Since(began)
	t.Logf("500 pictures of 100 KiB converted and stored in %s", took)
	if stored := len(plain(t, converted["files"]).([]any)); stored != 500 {
		t.Fatalf("%d pictures stored, want 500", stored)
	}
	if took > 20*time.Second {
		t.Errorf("the package took %s, want under 20 s", took)
	}
}

// A conversion's pictures are judged against the workspace's media quota as an upload is: a
// workspace at its quota is refused with the upload's code, and nothing is stored.
func TestAConversionPastTheMediaQuotaStoresNothing(t *testing.T) {
	ctx := context.Background()
	world := newConvertWorld(ctx, t)
	hub := hubIn(ctx, t, tenantA, authorA)
	original := freshID(t)
	file := packageOf(t, retro(original), map[string][]byte{original.String(): picturePNG(t, 16, 16, 30)})
	source := world.upload(ctx, t, tenantA, authorA, "IMPORT", "application/zip", file)

	quotas, tenants := postgres.NewQuotaRepository(), postgres.NewAdminTenantRepository()
	uow := postgres.NewUnitOfWork(appPool(ctx, t))
	setMediaBytes := func(limit *int64) quotarepo.Overrides {
		var before quotarepo.Overrides
		inTenant(t, uow, tenantA, func(ctx context.Context) error {
			record, err := tenants.Find(ctx)
			if err != nil {
				return err
			}
			if before, err = quotas.Overrides(ctx); err != nil {
				return err
			}
			overrides := before
			overrides.MediaBytes = limit
			written, err := quotas.SetOverrides(ctx, overrides, record.Version, time.Now().UTC())
			if err == nil && !written {
				t.Fatal("the quota was not written")
			}
			return err
		})
		return before
	}
	one := int64(1)
	before := setMediaBytes(&one)
	t.Cleanup(func() { setMediaBytes(before.MediaBytes) })
	objects := func() int {
		return countIn(ctx, t, `SELECT count(*) FROM media_object WHERE tenant_id = $1`, tenantA.String())
	}
	had := objects()

	_, err := world.registry.Invoke(ctx, whiteboardservice.ConvertWhiteboardFileName, writer(tenantA, authorA),
		usecase.Input{"hub_id": hub.String(), "media_id": source.String()})
	if refusal := shared.AsError(err); refusal == nil || refusal.DetailCode != "capacity."+quotaservice.MediaBytes {
		t.Fatalf("converting at the quota answered %v, want capacity.%s", err, quotaservice.MediaBytes)
	}
	if now := objects(); now != had {
		t.Errorf("%d media objects after the refusal, want the %d before", now, had)
	}
}

// UC-CNV-11 checks 2 and 3 for a diagram format: an Excalidraw drawing read through the use case
// makes a board whose objects are those answered, read back equal, its arrow attached to the shapes
// it binds and its picture placed, a picture of the caller's own.
func TestAConvertedExcalidrawDrawingMakesABoard(t *testing.T) {
	ctx := context.Background()
	world := newConvertWorld(ctx, t)
	hub := hubIn(ctx, t, tenantA, authorA)
	actor := writer(tenantA, authorA)
	week := picturePNG(t, 64, 48, 30)
	drawing, err := json.Marshal(map[string]any{
		"type": "excalidraw", "version": 2,
		"elements": []any{
			map[string]any{"id": "box", "type": "rectangle", "x": 0, "y": 0, "width": 200, "height": 100, "backgroundColor": "#ffc9c9", "roundness": map[string]any{"type": 3}},
			map[string]any{"id": "boxText", "type": "text", "x": 10, "y": 10, "width": 180, "height": 25, "text": "Start", "containerId": "box", "fontSize": 20, "fontFamily": 5},
			map[string]any{"id": "oval", "type": "ellipse", "x": 400, "y": 0, "width": 120, "height": 80},
			map[string]any{"id": "go", "type": "arrow", "x": 200, "y": 50, "width": 200, "height": 0, "points": []any{[]any{0, 0}, []any{200, 0}},
				"startBinding": map[string]any{"elementId": "box"}, "endBinding": map[string]any{"elementId": "oval"}, "endArrowhead": "triangle"},
			map[string]any{"id": "photo", "type": "image", "x": 0, "y": 200, "width": 64, "height": 48, "fileId": "f1"},
		},
		"files": map[string]any{"f1": map[string]any{"mimeType": "image/png", "dataURL": "data:image/png;base64," + base64.StdEncoding.EncodeToString(week)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	source := world.upload(ctx, t, tenantA, authorA, "IMPORT", "application/json", drawing)

	converted := world.invoke(ctx, t, whiteboardservice.ConvertWhiteboardFileName, actor,
		usecase.Input{"hub_id": hub.String(), "media_id": source.String()})
	if converted["format"] != "EXCALIDRAW" {
		t.Fatalf("converted as %v", converted["format"])
	}
	elements := plain(t, converted["elements"]).([]any)
	made := world.invoke(ctx, t, whiteboardservice.CreateWhiteboardName, actor, usecase.Input{
		"hub_id": hub.String(), "title": "Sketch", "elements": elements, "scene_version": 2,
	})
	read := world.invoke(ctx, t, whiteboardservice.ReadWhiteboardName, actor, usecase.Input{"whiteboard_id": made["id"]})
	if got := plain(t, read["elements"]); !reflect.DeepEqual(got, plain(t, elements)) {
		t.Errorf("the board reads\n%v\nwant the objects converted\n%v", got, elements)
	}
	if read["file_count"] != 1 {
		t.Errorf("file_count %v, want the picture placed", read["file_count"])
	}
	pictures := pictureOf(t, read["elements"])
	if len(pictures) != 1 || !bytes.Equal(world.stored(ctx, t, tenantA, shared.MustParseID(pictures[0]["media_id"].(string))), week) {
		t.Fatalf("pictures %v, want one drawing the drawing's picture", pictures)
	}
	for _, each := range plain(t, read["elements"]).([]any) {
		element := each.(map[string]any)
		switch element["id"] {
		case "box":
			if element["shape"] != "ROUNDED" || element["text"] != "Start" || element["text_size"] != 20.0 {
				t.Errorf("the rectangle reads %v", element)
			}
		case "go":
			if element["from"] != "box" || element["to"] != "oval" || element["end"] != "TRIANGLE" {
				t.Errorf("the arrow reads %v", element)
			}
		}
	}
	report := plain(t, converted["report"]).(map[string]any)
	if fmt.Sprint(report["approximated"]) == "[]" {
		t.Errorf("report %v, want the font and the colour named", report)
	}
}
