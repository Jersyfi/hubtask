// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"testing"
	"time"

	mediarepo "github.com/Jersyfi/hubtask/core/application/repository/media"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/storage"
)

// boardFiles answers a board's files as one page: Anna's picture, READY, and an upload not yet
// confirmed; it counts the pages read.
type boardFiles struct{ reads int }

func (f *boardFiles) ListForBoard(_ context.Context, _ shared.ID, page workrepo.Page) (mediarepo.ObjectPage, error) {
	f.reads++
	return mediarepo.ObjectPage{
		Objects: []media.Object{
			{ID: annasPicture, Status: media.StatusReady, Usage: media.UsageAttachment, ContentType: "image/png", CreatedBy: anna},
			{ID: pending, Status: media.StatusPending, Usage: media.UsageAttachment, CreatedBy: bert},
		},
		Info: workrepo.PageInfo{NextCursor: "next", HasMore: page.Size == 2},
	}, nil
}

// minter mints a download target per file and counts them.
type minter struct{ minted []shared.ID }

func (m *minter) IssueUpload(context.Context, media.Object, time.Time) (storage.Transfer, error) {
	return storage.Transfer{}, nil
}

func (m *minter) IssueDownload(_ context.Context, object media.Object, expires time.Time) (storage.Transfer, error) {
	m.minted = append(m.minted, object.ID)
	return storage.Transfer{URL: "https://files.example/" + object.ID.String(), Method: "GET", ExpiresAt: expires}, nil
}

func listing(t *testing.T, hubID shared.ID) (ListWhiteboardMedia, shared.ID, *boardFiles, *minter) {
	t.Helper()
	s, _, _ := studio(gate{reader: true})
	board, _, err := CreateWhiteboard{Studio: s}.Execute(context.Background(), actor(anna), CreateWhiteboardCommand{HubID: hubID, Title: "Moodboard"})
	if err != nil {
		t.Fatal(err)
	}
	files, transfers := &boardFiles{}, &minter{}
	return ListWhiteboardMedia{Studio: s, Files: files, Transfers: transfers}, board.ID, files, transfers
}

func reading(id shared.ID) appshared.ActorContext {
	a := actor(id)
	a.Scopes = append(a.Scopes, mediaRead)
	return a
}

// A reader of the board gets its files; one who may not read it is answered as if it did not
// exist, and neither a file is read nor a download minted for them.
func TestListWhiteboardMediaNeedsTheBoardsRead(t *testing.T) {
	list, board, files, transfers := listing(t, private)
	if _, err := list.Execute(context.Background(), reading(bert), board, "", 0); detail(err) != "containers.not_found" {
		t.Fatalf("a stranger to the board got %v", err)
	}
	if files.reads != 0 || len(transfers.minted) != 0 {
		t.Fatalf("a refused read read %d pages and minted %v", files.reads, transfers.minted)
	}
	if _, err := list.Execute(context.Background(), actor(anna), board, "", 0); detail(err) != "access.insufficient_scope" {
		t.Fatalf("a token without media:read got %v", err)
	}
	page, err := list.Execute(context.Background(), reading(anna), board, "", 2)
	if err != nil || len(page.Files) != 2 || !page.Info.HasMore || page.Info.NextCursor != "next" {
		t.Fatalf("the board's reader got %+v, %v", page, err)
	}
}

// A file not yet READY comes without a download target, as GetMedia answers it; a READY one with
// one that expires after media.DownloadWindow.
func TestListWhiteboardMediaMintsNoTargetForAPendingFile(t *testing.T) {
	list, board, _, transfers := listing(t, hub)
	out, err := list.Descriptor().Handler.Invoke(context.Background(), reading(anna), usecase.Input{"whiteboard_id": board.String(), "size": 500})
	if err != nil {
		t.Fatal(err)
	}
	data := out["data"].([]usecase.Output)
	if len(data) != 2 || data[0]["download"] == nil || data[1]["download"] != nil {
		t.Fatalf("data %+v", data)
	}
	if target := data[0]["download"].(map[string]any); !target["expires_at"].(time.Time).Equal(start.Add(5 * time.Minute)) {
		t.Fatalf("the target expires %v", target["expires_at"])
	}
	if len(transfers.minted) != 1 || transfers.minted[0] != annasPicture {
		t.Fatalf("minted %v", transfers.minted)
	}
	if page := out["page"].(map[string]any); page["next_cursor"] != "next" || page["has_more"] != false {
		t.Fatalf("page %+v", page)
	}
}
