// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	knowledgeservice "github.com/Jersyfi/hubtask/core/application/service/knowledge"
	mediaservice "github.com/Jersyfi/hubtask/core/application/service/media"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/storage"
)

// UC-MED-03 and UC-DOC-16: setting a page's image cover places its file on the page as attaching a
// picture does - held by the page and claimed in the same transaction - and a file marked for
// deletion, one of another workspace, or one the writer neither uploaded nor reads through a page
// is refused with media.not_found at /cover/key.

// coverPage seeds a page of authorA's in a hub of tenantA, without a cover.
func coverPage(ctx context.Context, t *testing.T) shared.ID {
	t.Helper()
	hub, _ := hubWithCollection(ctx, t, tenantA, authorA)
	page := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at, updated_by, updated_at)
		VALUES ($1, $2, $3, 'Cover', 'a', $4, now(), $4, now())`,
		page.String(), tenantA.String(), hub.String(), authorA.String()); err != nil {
		t.Fatal(err)
	}
	return page
}

// coverSpace is the pages' service over the database, every page open to its writer.
func coverSpace(ctx context.Context, t *testing.T) knowledgeservice.Space {
	t.Helper()
	return knowledgeservice.Space{
		Pages: postgres.NewPageRepository(), Containers: containerRepo(), Authorizer: openGate{}, Reader: openGate{},
		Audit: discardAudit{}, UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)), Clock: clock.Fixed(raceAt),
		IDs: clockadapter.NewUUIDv7(clockadapter.System{}), Media: mediaRepo(),
	}
}

// setCover asks UpdatePage, as its door does, for an image cover naming the file.
func setCover(ctx context.Context, t *testing.T, actor appshared.ActorContext, page, file shared.ID) error {
	t.Helper()
	_, err := knowledgeservice.UpdatePage{Space: coverSpace(ctx, t)}.Descriptor().Handler.Invoke(ctx, actor, usecase.Input{
		"page_id": page.String(),
		"cover":   map[string]any{"source": "IMAGE", "key": file.String(), "position": 40},
	})
	return err
}

func coverActor(tenant, account shared.ID) appshared.ActorContext {
	return actorIn(tenant, account, "items:read", "items:write")
}

func isCoverFileRefusal(err error) bool {
	e := shared.AsError(err)
	if e == nil || e.DetailCode != "media.not_found" {
		return false
	}
	for _, field := range e.Fields {
		if field.Path == "/cover/key" && field.Code == "media.not_found" {
			return true
		}
	}
	return false
}

func pageCoverKey(ctx context.Context, t *testing.T, page shared.ID) string {
	t.Helper()
	var key *string
	if err := adminPool(ctx, t).QueryRow(ctx,
		`SELECT cover->>'key' FROM page WHERE id = $1`, page.String()).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if key == nil {
		return ""
	}
	return *key
}

func TestAnImageCoverPlacesAnUnheldFileOnItsPage(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, time.Time{})
	page := coverPage(ctx, t)

	if err := setCover(ctx, t, coverActor(tenantA, authorA), page, file); err != nil {
		t.Fatalf("setting the cover: %v", err)
	}
	if held := countIn(ctx, t, `SELECT count(*) FROM page_media WHERE page_id = $1 AND media_id = $2`,
		page.String(), file.String()); held != 1 {
		t.Errorf("the page holds its cover's file %d times, want 1", held)
	}
	if stored := findMedia(ctx, t, tenantA, file); stored.RefCount != 1 {
		t.Errorf("the cover's file counts %d, want 1", stored.RefCount)
	}
}

// A file a person deleted, marked after the moment every server counts, is refused as a cover, and
// so a revival never brings it back against the person's Delete.
func TestAnImageCoverOfAMarkedFileIsRefusedAndTheFileStaysMarked(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	moment := time.Date(2001, 1, 2, 0, 0, 0, 0, time.UTC)
	for _, record := range []struct {
		release string
		at      time.Time
	}{{"0.10.0-counting", moment.Add(-24 * time.Hour)}, {"0.11.0-everywhere", moment}} {
		if _, err := adminPool(ctx, t).Exec(ctx, `
			INSERT INTO instance_event (id, occurred_at, action, details)
			SELECT $1, $2, 'media.references_counted', jsonb_build_object('release', $3::text)
			WHERE NOT EXISTS (SELECT 1 FROM instance_event
			                  WHERE action = 'media.references_counted' AND details->>'release' = $3::text)`,
			freshID(t).String(), record.at, record.release); err != nil {
			t.Fatal(err)
		}
	}
	file, key := raceFile(ctx, t, store, time.Time{})
	markAt(ctx, t, file, raceAt.Add(-time.Hour))
	page := coverPage(ctx, t)

	if err := setCover(ctx, t, coverActor(tenantA, authorA), page, file); !isCoverFileRefusal(err) {
		t.Errorf("a cover of a marked file: %v, want media.not_found at /cover/key", err)
	}
	if got := pageCoverKey(ctx, t, page); got != "" {
		t.Errorf("the page's cover names %q, want none", got)
	}
	pass := racePass(ctx, t, store, raceAt)
	pass.Counting = &mediaservice.Counting{
		Census: mediaRepo(), IDs: clockadapter.NewUUIDv7(clockadapter.System{}), Release: "0.11.0-everywhere",
	}
	if _, err := pass.Execute(ctx, raceActor()); err != nil {
		t.Fatalf("the pass: %v", err)
	}
	if present, marked := rowOf(ctx, t, file); present && !marked {
		t.Errorf("the deleted file came back; bytes kept %v", bytesKept(ctx, t, store, key))
	}
}

// Another workspace's file is no cover: row level security finds no such object (T-04).
func TestAnImageCoverOfAnotherWorkspacesFileIsRefused(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	foreign := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage,
		  status, created_by, created_at)
		VALUES ($1, $2, $3, 'image/png', 9, $4, 'ATTACHMENT', 'READY', $5, $6)`,
		foreign.String(), tenantB.String(), "media/"+tenantB.String()+"/"+foreign.String(),
		"sha-"+foreign.String(), authorB.String(), raceAt.Add(-24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	page := coverPage(ctx, t)

	if err := setCover(ctx, t, coverActor(tenantA, authorA), page, foreign); !isCoverFileRefusal(err) {
		t.Errorf("a cover of another workspace's file: %v, want media.not_found at /cover/key", err)
	}
	if got := pageCoverKey(ctx, t, page); got != "" {
		t.Errorf("the page's cover names %q, want none", got)
	}
	if held := countIn(ctx, t, `SELECT count(*) FROM page_media WHERE media_id = $1`, foreign.String()); held != 0 {
		t.Errorf("%d holdings of another workspace's file, want none", held)
	}
}

// A file of the same workspace that the writer did not upload and that no page holds is no cover:
// refused as not found, as AttachPageMedia refuses it as a picture.
func TestAnImageCoverOfAColleaguesUnheldFileIsRefused(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	seedContainerTenants(ctx, t)
	colleague := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx,
		`INSERT INTO account (id, tenant_id, display_name) VALUES ($1, $2, 'Colleague')`,
		colleague.String(), tenantA.String()); err != nil {
		t.Fatal(err)
	}
	file, _ := raceFileIn(ctx, t, store, tenantA, colleague, time.Time{})
	page := coverPage(ctx, t)

	if err := setCover(ctx, t, coverActor(tenantA, authorA), page, file); !isCoverFileRefusal(err) {
		t.Errorf("a cover of a colleague's file no page holds: %v, want media.not_found at /cover/key", err)
	}
	if got := pageCoverKey(ctx, t, page); got != "" {
		t.Errorf("the page's cover names %q, want none", got)
	}
	if held := countIn(ctx, t, `SELECT count(*) FROM page_media WHERE media_id = $1`, file.String()); held != 0 {
		t.Errorf("%d holdings of the colleague's file, want none", held)
	}
	if stored := findMedia(ctx, t, tenantA, file); stored.RefCount != 0 {
		t.Errorf("the colleague's file counts %d, want 0", stored.RefCount)
	}
}

// pictures gives the page as many pictures of authorA's as asked, each held and counted.
func pictures(ctx context.Context, t *testing.T, page shared.ID, many int) {
	t.Helper()
	if _, err := adminPool(ctx, t).Exec(ctx, `
		WITH made AS (
		  INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage,
		    status, created_by, created_at, ref_count)
		  SELECT gen_random_uuid(), $1::uuid, 'media/' || $1 || '/' || gen_random_uuid(), 'image/png', 9,
		    'sha-' || gen_random_uuid(), 'ATTACHMENT', 'READY', $2, $3, 1
		  FROM generate_series(1, $4::int)
		  RETURNING id)
		INSERT INTO page_media (tenant_id, page_id, media_id) SELECT $1::uuid, $5, id FROM made`,
		tenantA.String(), authorA.String(), raceAt.Add(-24*time.Hour), many, page.String()); err != nil {
		t.Fatalf("seeding the pictures: %v", err)
	}
}

// The cover's own holding never counts against the page's pictures: a page that holds as many
// pictures as it may still takes an image cover, and the cover's file is held and counted.
func TestAFullPageStillTakesAnImageCover(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, time.Time{})
	page := coverPage(ctx, t)
	pictures(ctx, t, page, knowledgeservice.MaxMediaPerPage)

	if err := setCover(ctx, t, coverActor(tenantA, authorA), page, file); err != nil {
		t.Fatalf("a cover on a full page: %v", err)
	}
	if got := pageCoverKey(ctx, t, page); got != file.String() {
		t.Errorf("the page's cover names %q, want the file", got)
	}
	if stored := findMedia(ctx, t, tenantA, file); stored.RefCount != 1 {
		t.Errorf("the cover's file counts %d, want 1", stored.RefCount)
	}
}

// The limit on the pictures in a page's body stays as it was beside a cover: a page with a cover
// and one picture short of the limit takes one more picture, and then no more.
func TestAPagesCoverLeavesItsPictureLimitAsItWas(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	cover, _ := raceFile(ctx, t, store, time.Time{})
	last, _ := raceFile(ctx, t, store, time.Time{})
	beyond, _ := raceFile(ctx, t, store, time.Time{})
	page := coverPage(ctx, t)
	if err := setCover(ctx, t, coverActor(tenantA, authorA), page, cover); err != nil {
		t.Fatalf("the cover: %v", err)
	}
	pictures(ctx, t, page, knowledgeservice.MaxMediaPerPage-1)

	attach := knowledgeservice.AttachPageMedia{Space: coverSpace(ctx, t)}
	if _, err := attach.Execute(ctx, coverActor(tenantA, authorA), page, last); err != nil {
		t.Fatalf("the last picture the page may hold: %v", err)
	}
	_, err := attach.Execute(ctx, coverActor(tenantA, authorA), page, beyond)
	if e := shared.AsError(err); e == nil || e.DetailCode != "pages.media_full" {
		t.Errorf("a picture beyond the limit: %v, want pages.media_full", err)
	}
}

// erasingMedia is the media repository that erases the file, as an erasure would, once the cover
// has been judged and before the write places it.
type erasingMedia struct {
	postgres.MediaRepository
	erase func()
	asked *int
}

func (e erasingMedia) ReferencingPages(ctx context.Context, id shared.ID) ([]shared.ID, error) {
	*e.asked++
	if *e.asked == 2 {
		e.erase()
	}
	return e.MediaRepository.ReferencingPages(ctx, id)
}

// A file erased between the cover's judgement and its placement is not found at the cover's key,
// not a failure of the store.
func TestAnImageCoverOfAFileErasedMeanwhileIsNotFound(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, time.Time{})
	page := coverPage(ctx, t)
	asked := 0
	space := coverSpace(ctx, t)
	space.Media = erasingMedia{MediaRepository: mediaRepo(), asked: &asked, erase: func() {
		if _, err := adminPool(ctx, t).Exec(ctx, `DELETE FROM media_object WHERE id = $1`, file.String()); err != nil {
			t.Errorf("erasing the file: %v", err)
		}
	}}

	_, err := knowledgeservice.UpdatePage{Space: space}.Descriptor().Handler.Invoke(ctx, coverActor(tenantA, authorA),
		usecase.Input{"page_id": page.String(), "cover": map[string]any{"source": "IMAGE", "key": file.String()}})
	if asked < 2 {
		t.Fatalf("the file was not erased between the judgement and the placement (asked %d times)", asked)
	}
	if !isCoverFileRefusal(err) {
		t.Errorf("a cover of a file erased meanwhile: %v, want media.not_found at /cover/key", err)
	}
	if got := pageCoverKey(ctx, t, page); got != "" {
		t.Errorf("the page's cover names %q, want none", got)
	}
}
