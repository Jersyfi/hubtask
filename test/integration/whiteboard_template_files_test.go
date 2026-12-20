// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	mediaservice "github.com/Jersyfi/hubtask/core/application/service/media"
	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/clock"
	storageport "github.com/Jersyfi/hubtask/core/port/storage"
	"github.com/Jersyfi/hubtask/core/shared/secret"
	"github.com/Jersyfi/hubtask/infrastructure/documentserver"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/security"
	"github.com/Jersyfi/hubtask/infrastructure/storage"
)

// specification §7.1 and UC-MED-06 check 2: a template's office file is a copy of its own - the
// same bytes, a ready attachment of the person who kept the template, held by the template - and
// nobody may edit it, though it stands on a board the person writes, while the writer of the entry
// holding the original still edits that one; another workspace copies nothing of this one's. Put
// on boards of two hubs, it becomes each board's own copy, so once the template is gone a writer
// of the one hub cannot change what the other hub's board shows.
func TestATemplatesOfficeFileIsItsOwnCopyThatNobodyEdits(t *testing.T) {
	ctx := context.Background()
	template := seedBoardTemplate(ctx, t, "Offer "+freshID(t).String())
	_, board, _ := seedBoard(ctx, t)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	task := seedTask(ctx, t, tenantA, authorA, collection)

	store := storage.NewLocalStorage(t.TempDir())
	object, err := media.NewPendingObject(media.NewObjectInput{
		ID: freshID(t), TenantID: tenantA, FileName: "offer.docx",
		ClaimedType:  "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		DeclaredSize: int64(len(docx)), SizeLimit: 1 << 20, Usage: media.UsageAttachment,
		CreatedBy: authorB, Now: created,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, storageport.Upload{Key: object.StorageKey, Content: bytes.NewReader(docx), Size: int64(len(docx)), ContentType: "application/zip"}); err != nil {
		t.Fatal(err)
	}
	sealed, _ := object.Sealed(object.ContentType, int64(len(docx)))
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := mediaRepo().Insert(ctx, object); err != nil {
			return err
		}
		if err := mediaRepo().Seal(ctx, sealed); err != nil {
			return err
		}
		_, err := mediaRepo().Add(ctx, task, object.ID, shared.HLC{})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	uow := postgres.NewUnitOfWork(appPool(ctx, t))
	copier := mediaservice.CopyFiles{Objects: mediaRepo(), Store: store, UnitOfWork: uow, Clock: clock.Fixed(now), IDs: generator{t}}

	// Another workspace names A's file: nothing is found.
	if _, err := copier.CopyOfficeFiles(ctx, mediaActor(tenantB, authorB), []shared.ID{object.ID}); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("workspace B copied A's file: %v", err)
	}

	keeper := mediaActor(tenantA, authorA)
	copies, err := copier.CopyOfficeFiles(ctx, keeper, []shared.ID{object.ID})
	if err != nil {
		t.Fatal(err)
	}
	copyID := copies[object.ID]
	var copied media.Object
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := boardTemplateRepo().AttachMedia(ctx, template.ID, copyID); err != nil {
			return err
		}
		// Standing on a board the keeper writes too: the template alone is what refuses the edit.
		if err := postgres.NewWhiteboardRepository().AttachMedia(ctx, board, copyID); err != nil {
			return err
		}
		copied, err = mediaRepo().Find(ctx, copyID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if copied.Status != media.StatusReady || copied.Usage != media.UsageAttachment || copied.CreatedBy != authorA || copied.StorageKey == sealed.StorageKey {
		t.Fatalf("the copy %+v", copied)
	}
	held, err := store.Get(ctx, copied.StorageKey)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(held.Content)
	_ = held.Content.Close()
	if !bytes.Equal(got, docx) {
		t.Fatalf("the copy holds %d other bytes", len(got))
	}

	office := stubDocumentServer(t)
	choice, err := media.NewDocumentServerChoice(media.DocumentServerCollabora, office.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return postgres.WopiRepository{}.SetDocumentServer(ctx, choice, authorA, created)
	}); err != nil {
		t.Fatal(err)
	}
	host := mediaservice.WopiHost{
		Read: mediaservice.GetMedia{
			Objects: mediaRepo(), Containers: containerRepo(), Reader: writesOnly{writer: authorA},
			UnitOfWork: uow, Clock: clock.Fixed(now),
		},
		Placements: mediaRepo(), Wopi: postgres.WopiRepository{}, Store: store, Guard: storage.NewUploadGuard(), UnitOfWork: uow,
		Clock: clock.Fixed(now), IDs: generator{t}, SizeLimit: 1 << 20, Files: "https://hub.example/api/v1/wopi/files/",
		Tokens: security.NewWopiTokenIssuer(secret.New("an installation secret of decent length")),
		Server: documentserver.Server{Client: stubClient{office.Client()}},
	}
	if _, err := host.StartEditing(ctx, keeper, copyID, ""); err == nil {
		t.Fatal("the template's copy was opened for editing")
	} else if e := shared.AsError(err); e == nil || e.DetailCode != "media.edit_forbidden" {
		t.Fatalf("editing the template's copy: %v, want media.edit_forbidden", err)
	}
	if _, err := host.StartEditing(ctx, keeper, object.ID, ""); err != nil {
		t.Fatalf("the writer of the entry's file was refused: %v", err)
	}

	hubOne, boardOne, _ := seedBoard(ctx, t)
	_, boardTwo, _ := seedBoard(ctx, t)
	studio := boardStudio(ctx, t)
	studio.Media, studio.Copier = mediaRepo(), copier
	place := whiteboardservice.AttachWhiteboardMedia{Studio: studio}
	one, err := place.Execute(ctx, writer(tenantA, authorA), boardOne, copyID)
	if err != nil {
		t.Fatalf("putting the template on the first board: %v", err)
	}
	two, err := place.Execute(ctx, writer(tenantA, authorA), boardTwo, copyID)
	if err != nil {
		t.Fatalf("putting the template on the second board: %v", err)
	}
	if one == copyID || two == copyID || one == two {
		t.Fatalf("the boards hold %v and %v, the template %v", one, two, copyID)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard_media WHERE media_id = $1`, copyID.String()); rows != 1 {
		t.Errorf("the template's copy stands on %d boards, want only the one it was attached to", rows)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return boardTemplateRepo().Remove(ctx, template.ID, template.Version)
	}); err != nil {
		t.Fatal(err)
	}
	host.Read.Reader = writesAt{hub: hubOne, writer: authorA}
	if _, err := host.StartEditing(ctx, keeper, one, ""); err != nil {
		t.Fatalf("the writer of the first hub was refused its board's file: %v", err)
	}
	if _, err := host.StartEditing(ctx, keeper, two, ""); err == nil {
		t.Fatal("the writer of the first hub opened the second board's file")
	} else if e := shared.AsError(err); e == nil || e.DetailCode != "media.edit_forbidden" {
		t.Fatalf("editing the second board's file: %v, want media.edit_forbidden", err)
	}
}

// writesAt reads everything and lets one account write within one hub only.
type writesAt struct{ hub, writer shared.ID }

func (w writesAt) Permitted(_ context.Context, actor appshared.ActorContext, request access.Request, paths [][]identity.Scope) ([]bool, error) {
	out := make([]bool, len(paths))
	for i, path := range paths {
		out[i] = request.Permission == service.PermissionRead ||
			(actor.AccountID == w.writer && slices.Contains(path, identity.HubScope(w.hub)))
	}
	return out, nil
}
