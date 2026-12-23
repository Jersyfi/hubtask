// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	syncrepo "github.com/Jersyfi/hubtask/core/application/repository/sync"
	wbrepo "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

func seedBoard(ctx context.Context, t *testing.T) (hub, board, entry shared.ID) {
	t.Helper()
	seedContainerTenants(ctx, t)
	hub, board, entry = freshID(t), freshID(t), freshID(t)
	at := time.Date(2026, 10, 29, 9, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if _, err := containerRepo().Insert(ctx, containerIn(tenantA, authorA, hub, freshName(t), "a0")); err != nil {
			return err
		}
		return postgres.NewWhiteboardRepository().Insert(ctx, whiteboard.Board{
			ID: board, HubID: hub, Title: "Retro", Background: whiteboard.BackgroundDots, CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1,
			Scene: whiteboard.Scene{Elements: []whiteboard.Element{
				{ID: "s1", Kind: whiteboard.KindSticky, Width: 160, Height: 160, Text: "Keep it", Colour: shared.LabelTokenAmber},
				{ID: "c1", Kind: whiteboard.KindCard, X: 300, Width: 240, Height: 120,
					Target: reference.Reference{Kind: reference.KindEntry, ID: entry}},
				{ID: "l1", Kind: whiteboard.KindConnector, From: "s1", To: "c1", Route: whiteboard.RouteElbow,
					Start: whiteboard.HeadNone, End: whiteboard.HeadArrow},
			}},
		})
	}); err != nil {
		t.Fatal(err)
	}
	return hub, board, entry
}

// A board is read as it was written, its cards are where it points, and the trash takes them
// away (migration 0240): a board in the trash names no entry (UC-CNV-02 check 4).
func TestABoardIsReadAsItWasWritten(t *testing.T) {
	ctx := context.Background()
	hub, board, entry := seedBoard(ctx, t)
	repo := postgres.NewWhiteboardRepository()
	at := time.Date(2026, 10, 29, 10, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		read, err := repo.Find(ctx, board)
		if err != nil || len(read.Scene.Elements) != 3 || read.Scene.Elements[1].Target.ID != entry ||
			read.Scene.Elements[0].Colour != shared.LabelTokenAmber || read.Scene.Elements[2].Route != whiteboard.RouteElbow {
			t.Errorf("board %+v, %v", read, err)
		}
		list, err := repo.List(ctx, hub, false, "", 10)
		if err != nil || len(list) != 1 || list[0].Elements != 3 {
			t.Errorf("list %+v, %v", list, err)
		}
		pointing, err := repo.Referencing(ctx, "ENTRY", entry, 10)
		if err != nil || len(pointing) != 1 || pointing[0].ID != board || pointing[0].Strength != "CARD" {
			t.Errorf("pointing %+v, %v", pointing, err)
		}
		trashed := at
		read.DeletedAt, read.UpdatedBy, read.UpdatedAt = &trashed, authorA, at
		if err := repo.Update(ctx, read, 1); err != nil {
			t.Errorf("trash: %v", err)
		}
		if pointing, _ := repo.Referencing(ctx, "ENTRY", entry, 10); len(pointing) != 0 {
			t.Errorf("a trashed board still points at the entry: %+v", pointing)
		}
		if err := repo.Update(ctx, read, 1); err == nil {
			t.Error("a stale version wrote the board")
		}
		if n, _ := repo.Count(ctx, hub); n != 0 {
			t.Errorf("a trashed board is counted")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// Another workspace finds no board and changes nothing.
func TestABoardIsInvisibleToTheWorkspaceNextDoor(t *testing.T) {
	ctx := context.Background()
	hub, board, entry := seedBoard(ctx, t)
	repo := postgres.NewWhiteboardRepository()
	at := time.Date(2026, 10, 29, 10, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, err := repo.Find(ctx, board); err == nil {
			t.Error("the workspace next door found the board")
		}
		if _, err := repo.FindForUpdate(ctx, board); err == nil {
			t.Error("the workspace next door locked the board")
		}
		if err := repo.Update(ctx, whiteboard.Board{ID: board, Title: "x", UpdatedBy: authorB, UpdatedAt: at}, 1); err == nil {
			t.Error("the workspace next door wrote the board")
		}
		if list, _ := repo.List(ctx, hub, false, "", 10); len(list) != 0 {
			t.Error("the workspace next door listed the boards")
		}
		if n, _ := repo.Count(ctx, hub); n != 0 {
			t.Error("the workspace next door counted the boards")
		}
		if pointing, _ := repo.Referencing(ctx, "ENTRY", entry, 10); len(pointing) != 0 {
			t.Error("the workspace next door read where the board points")
		}
		if summaries, _ := repo.Summaries(ctx, []shared.ID{board}); len(summaries) != 0 {
			t.Error("the workspace next door resolved the board")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A board's history keeps its versions, folds a session's into one, names one, and another
// workspace reads, folds, names and adds none (migration 0241, UC-CNV-06 check 4).
func TestABoardsHistoryStaysInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	_, board, _ := seedBoard(ctx, t)
	repo := postgres.NewWhiteboardRepository()
	at := time.Date(2026, 10, 29, 10, 0, 0, 0, time.UTC)
	scene := whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "p1", Kind: whiteboard.KindStroke, Pen: whiteboard.PenPen, Width: 10, Height: 10, Points: []whiteboard.Point{{X: 1, Y: 2}, {X: 9, Y: 9}}},
		{ID: "w1", Kind: whiteboard.KindLink, Width: 240, Height: 72, URL: "https://example.org", Group: "g1"},
	}}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := repo.InsertVersion(ctx, whiteboard.Version{BoardID: board, Seq: 1, Title: "Retro", Scene: scene, AuthorID: authorA, CreatedAt: at}); err != nil {
			return err
		}
		if err := repo.FoldVersion(ctx, whiteboard.Version{BoardID: board, Seq: 1, Title: "Retro 2", Scene: scene, AuthorID: authorA, CreatedAt: at.Add(time.Minute)}); err != nil {
			return err
		}
		before := "Before"
		if _, err := repo.NameVersion(ctx, board, 1, wbrepo.VersionMark{Name: &before}); err != nil {
			return err
		}
		// The mark of a version kept before a restore leaves the name alone (migration 0490).
		if name, err := repo.NameVersion(ctx, board, 1, wbrepo.VersionMark{BeforeRestoreOf: 1}); err != nil || name != "Before" {
			t.Errorf("marking answered %q, %v", name, err)
		}
		last, found, err := repo.LastVersion(ctx, board)
		if err != nil || !found || last.Title != "Retro 2" || last.Name != "Before" || last.BeforeRestoreOf != 1 || !last.Scene.Equal(scene) {
			t.Errorf("last %+v, %v, %v", last, found, err)
		}
		rows, err := repo.Versions(ctx, board, 0, 10)
		if err != nil || len(rows) != 1 || rows[0].Elements != 2 || rows[0].AuthorID != authorA || rows[0].BeforeRestoreOf != 1 {
			t.Errorf("versions %+v, %v", rows, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, found, _ := repo.LastVersion(ctx, board); found {
			t.Error("the workspace next door read the board's last version")
		}
		if _, err := repo.Version(ctx, board, 1); err == nil {
			t.Error("the workspace next door read a version")
		}
		if rows, _ := repo.Versions(ctx, board, 0, 10); len(rows) != 0 {
			t.Error("the workspace next door listed the history")
		}
		x := "x"
		if _, err := repo.NameVersion(ctx, board, 1, wbrepo.VersionMark{Name: &x}); err == nil {
			t.Error("the workspace next door named a version")
		}
		if _, err := repo.NameVersion(ctx, board, 1, wbrepo.VersionMark{BeforeRestoreOf: 1}); err == nil {
			t.Error("the workspace next door marked a version")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// The refused insert aborts its transaction, so it is the transaction's answer.
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		return repo.InsertVersion(ctx, whiteboard.Version{BoardID: board, Seq: 2, Title: "x", CreatedAt: at})
	}); err == nil {
		t.Error("the workspace next door added a version")
	}
}

// A picture placed on a board is held by it and read through it, and the workspace next door
// neither places nor finds it (migration 0242, UC-CNV-08 check 4).
func TestABoardsPicturesStayInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	hub, board, _ := seedBoard(ctx, t)
	picture := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, usage, status)
		VALUES ($1, $2, $3, 'image/png', 12, 'ATTACHMENT', 'READY')`,
		picture.String(), tenantA.String(), "test/"+picture.String()); err != nil {
		t.Fatalf("the picture: %v", err)
	}
	repo := postgres.NewWhiteboardRepository()
	media := postgres.NewMediaRepository(pageCursors())
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		for range 2 {
			if err := repo.AttachMedia(ctx, board, picture); err != nil {
				return err
			}
		}
		if n, err := repo.CountMedia(ctx, board); err != nil || n != 1 {
			t.Errorf("held %d, %v", n, err)
		}
		if held, err := repo.HoldsMedia(ctx, board, picture); err != nil || !held {
			t.Errorf("holds %v, %v", held, err)
		}
		if held, err := repo.HoldsMedia(ctx, board, freshID(t)); err != nil || held {
			t.Errorf("holds an object never placed: %v, %v", held, err)
		}
		hubs, err := media.ReferencingBoards(ctx, picture)
		if err != nil || len(hubs) != 1 || hubs[0] != hub {
			t.Errorf("boards %v, %v", hubs, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// The refused attach aborts its transaction, so it is the transaction's answer.
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		return repo.AttachMedia(ctx, board, picture)
	}); err == nil {
		t.Error("the workspace next door placed a picture on the board")
	}
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		if hubs, _ := media.ReferencingBoards(ctx, picture); len(hubs) != 0 {
			t.Error("the workspace next door found the board holding the picture")
		}
		if held, _ := repo.HoldsMedia(ctx, board, picture); held {
			t.Error("the workspace next door read that the board holds the picture")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A board's comments are read as they were written, pinned where they were put, and the workspace
// next door neither finds nor writes them (migration 0273, UC-CNV-09 check 4).
func TestABoardsCommentsStayInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	_, board, _ := seedBoard(ctx, t)
	repo := postgres.NewWhiteboardRepository()
	at := time.Date(2026, 10, 30, 9, 0, 0, 0, time.UTC)
	thread := whiteboard.Comment{
		ID: freshID(t), BoardID: board, AuthorID: authorA, Body: "Why here?", Element: "s1", X: 12.5, Y: -4,
		CreatedAt: at, Version: 1,
	}
	reply := whiteboard.Comment{ID: freshID(t), BoardID: board, ParentID: thread.ID, AuthorID: authorA, Body: "Because", CreatedAt: at.Add(time.Minute), Version: 1}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := repo.InsertComment(ctx, thread); err != nil {
			return err
		}
		if err := repo.InsertComment(ctx, reply); err != nil {
			return err
		}
		resolved := thread
		resolved.ResolvedAt, resolved.ResolvedBy = &at, authorA
		if err := repo.UpdateComment(ctx, resolved, 1); err != nil {
			return err
		}
		if err := repo.UpdateComment(ctx, resolved, 1); err == nil {
			t.Error("a stale version was written")
		}
		comments, err := repo.Comments(ctx, board, 10)
		if err != nil || len(comments) != 2 {
			t.Fatalf("comments %v, %v", comments, err)
		}
		got := comments[0]
		if got.Element != "s1" || got.X != 12.5 || got.Y != -4 || got.ResolvedAt == nil || got.Version != 2 || comments[1].ParentID != thread.ID {
			t.Errorf("read back %+v", comments)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, err := repo.FindComment(ctx, thread.ID); err == nil {
			t.Error("the workspace next door found the comment")
		}
		if comments, _ := repo.Comments(ctx, board, 10); len(comments) != 0 {
			t.Error("the workspace next door listed the board's comments")
		}
		if err := repo.UpdateComment(ctx, thread, 2); err == nil {
			t.Error("the workspace next door changed the comment")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// The initial sync's board walk (offline reading, UC-CNV-01 check 9) answers a workspace's own
// boards with their scenes, and none of the workspace next door's.
func TestTheBoardWalkStaysInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	_, board, _ := seedBoard(ctx, t)
	snapshot := postgres.NewSnapshotRepository()
	seen := func(tenant shared.ID) map[shared.ID]int {
		found := map[shared.ID]int{}
		if err := write(ctx, t, tenant, func(ctx context.Context) error {
			boards, err := snapshot.Whiteboards(ctx, "", 5000)
			for _, each := range boards {
				found[each.ID] = len(each.Scene.Elements)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return found
	}
	if own := seen(tenantA); own[board] != 3 {
		t.Errorf("the workspace's walk holds %v, want the board with its three objects", own)
	}
	if _, found := seen(tenantB)[board]; found {
		t.Error("the workspace next door walked the board")
	}
}

// The initial sync's comment walk (UC-CNV-09 check 6) answers a workspace's own comments with
// their board's hub, pages them by identifier, leaves out those of a board in the trash, and
// answers none of them to the workspace next door.
func TestTheBoardCommentWalkStaysInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	hub, board, _ := seedBoard(ctx, t)
	repo := postgres.NewWhiteboardRepository()
	snapshot := postgres.NewSnapshotRepository()
	at := time.Date(2026, 11, 22, 9, 0, 0, 0, time.UTC)
	first := whiteboard.Comment{ID: freshID(t), BoardID: board, AuthorID: authorA, Body: "Why here?", Element: "s1", X: 3, Y: 4, CreatedAt: at, Version: 1}
	second := whiteboard.Comment{ID: freshID(t), BoardID: board, ParentID: first.ID, AuthorID: authorA, Body: "Because", CreatedAt: at.Add(time.Minute), Version: 1}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := repo.InsertComment(ctx, first); err != nil {
			return err
		}
		return repo.InsertComment(ctx, second)
	}); err != nil {
		t.Fatal(err)
	}
	walked := func(tenant shared.ID) map[shared.ID]syncrepo.BoardComment {
		found := map[shared.ID]syncrepo.BoardComment{}
		if err := write(ctx, t, tenant, func(ctx context.Context) error {
			// One row a page, so the paging by identifier is what finds the second.
			after := shared.ID("")
			for {
				page, err := snapshot.WhiteboardComments(ctx, after, 1)
				if err != nil || len(page) == 0 {
					return err
				}
				if page[0].Comment.ID <= after {
					t.Fatalf("the walk went back from %s to %s", after, page[0].Comment.ID)
				}
				after = page[0].Comment.ID
				found[after] = page[0]
			}
		}); err != nil {
			t.Fatal(err)
		}
		return found
	}
	own := walked(tenantA)
	if got := own[first.ID]; got.HubID != hub || got.Comment.BoardID != board || got.Comment.Body != "Why here?" ||
		got.Comment.Element != "s1" || got.Comment.X != 3 || got.Comment.Version != 1 {
		t.Errorf("the workspace's walk holds %+v for the thread", got)
	}
	if got := own[second.ID]; got.HubID != hub || got.Comment.ParentID != first.ID {
		t.Errorf("the workspace's walk holds %+v for the reply", got)
	}
	next := walked(tenantB)
	if _, found := next[first.ID]; found {
		t.Error("the workspace next door walked the comment")
	}
	if _, found := next[second.ID]; found {
		t.Error("the workspace next door walked the reply")
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		trashed, err := repo.Find(ctx, board)
		if err != nil {
			return err
		}
		gone := at.Add(time.Hour)
		trashed.DeletedAt, trashed.UpdatedAt = &gone, gone
		return repo.Update(ctx, trashed, trashed.Version)
	}); err != nil {
		t.Fatal(err)
	}
	if _, found := walked(tenantA)[first.ID]; found {
		t.Error("the walk holds a comment of a board in the trash")
	}
}

// A hub's trash is read a page at a time, the last changed first, so a board past the first page
// can still be found to restore.
func TestATrashIsReadAPageAtATime(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hub := freshID(t)
	repo := postgres.NewWhiteboardRepository()
	var boards []shared.ID
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if _, err := containerRepo().Insert(ctx, containerIn(tenantA, authorA, hub, freshName(t), "a0")); err != nil {
			return err
		}
		for i := 0; i < 3; i++ {
			at := time.Date(2026, 11, 5, 9, i, 0, 0, time.UTC)
			id := freshID(t)
			boards = append(boards, id)
			if err := repo.Insert(ctx, whiteboard.Board{
				ID: id, HubID: hub, Title: "Old", CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1,
			}); err != nil {
				return err
			}
			if err := repo.Update(ctx, whiteboard.Board{ID: id, HubID: hub, Title: "Old", UpdatedBy: authorA, UpdatedAt: at, DeletedAt: &at}, 1); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		first, err := repo.List(ctx, hub, true, "", 2)
		if err != nil || len(first) != 2 || first[0].Board.ID != boards[2] || first[1].Board.ID != boards[1] {
			t.Fatalf("the first page is %+v, %v", first, err)
		}
		rest, err := repo.List(ctx, hub, true, first[1].Board.ID, 2)
		if err != nil || len(rest) != 1 || rest[0].Board.ID != boards[0] {
			t.Fatalf("the next page is %+v, %v", rest, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// UC-CNV-01 check 32, against the database: a board's background is written and read back, a row
// an older server inserts without it reads dots (migration 0474), and the workspace next door
// neither finds the board nor changes its background.
func TestABoardKeepsItsBackground(t *testing.T) {
	ctx := context.Background()
	hub, board, _ := seedBoard(ctx, t)
	older := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `INSERT INTO whiteboard (id, tenant_id, hub_id, title, scene, created_by, created_at, updated_by, updated_at, version)
		VALUES ($1, $2, $3, 'Older', '[]', $4, now(), $4, now(), 1)`,
		older.String(), tenantA.String(), hub.String(), authorA.String()); err != nil {
		t.Fatalf("a board without its background: %v", err)
	}
	repo := postgres.NewWhiteboardRepository()
	at := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		read, err := repo.Find(ctx, board)
		if err != nil {
			return err
		}
		read.Background, read.UpdatedBy, read.UpdatedAt = whiteboard.BackgroundLines, authorA, at
		if err := repo.Update(ctx, read, read.Version); err != nil {
			return err
		}
		if again, err := repo.Find(ctx, board); err != nil || again.Background != whiteboard.BackgroundLines {
			t.Errorf("read back %q, %v, want LINES", again.Background, err)
		}
		if list, err := repo.List(ctx, hub, false, "", 10); err != nil || len(list) != 2 {
			t.Errorf("list %+v, %v", list, err)
		} else {
			for _, each := range list {
				if want := map[shared.ID]whiteboard.Background{board: whiteboard.BackgroundLines, older: whiteboard.BackgroundDots}[each.Board.ID]; each.Board.Background != want {
					t.Errorf("listed %s with %q, want %q", each.Board.Title, each.Board.Background, want)
				}
			}
		}
		if made, err := repo.Find(ctx, older); err != nil || made.Background != whiteboard.BackgroundDots {
			t.Errorf("a board an older server made reads %q, %v, want DOTS", made.Background, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, err := repo.Find(ctx, board); err == nil {
			t.Error("the workspace next door found the board")
		}
		if err := repo.Update(ctx, whiteboard.Board{ID: board, Title: "Retro", Background: whiteboard.BackgroundNone, UpdatedBy: authorB, UpdatedAt: at}, 2); err == nil {
			t.Error("the workspace next door set the background")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if read, err := repo.Find(ctx, board); err != nil || read.Background != whiteboard.BackgroundLines {
			t.Errorf("after the workspace next door the background is %q, %v", read.Background, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// UC-CNV-01 check 32 through the archive (whiteboard specification §13): the export carries a
// board's background and a restore writes it back, over a board that is there too; an archive
// written before migration 0474 carries no background and restores dots.
func TestABoardsBackgroundTravelsThroughTheArchive(t *testing.T) {
	ctx := context.Background()
	_, board, _ := seedBoard(ctx, t)
	repo := postgres.NewWhiteboardRepository()
	findBackground := func() whiteboard.Background {
		t.Helper()
		var got whiteboard.Background
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			read, err := repo.Find(ctx, board)
			got = read.Background
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return got
	}
	setBackground := func(background whiteboard.Background) {
		t.Helper()
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			read, err := repo.Find(ctx, board)
			if err != nil {
				return err
			}
			read.Background = background
			return repo.Update(ctx, read, read.Version)
		}); err != nil {
			t.Fatal(err)
		}
	}
	restore := func(row map[string]any, overwrite bool) {
		t.Helper()
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			_, err := importRepo().Write(ctx, "whiteboard", row, overwrite)
			return err
		}); err != nil {
			t.Fatalf("restoring the board: %v", err)
		}
	}
	dropBoard := func() {
		t.Helper()
		if _, err := adminPool(ctx, t).Exec(ctx,
			`DELETE FROM whiteboard WHERE tenant_id = $1 AND id = $2`, tenantA.String(), board.String()); err != nil {
			t.Fatal(err)
		}
	}

	setBackground(whiteboard.BackgroundLines)
	row := exportedRowOf(ctx, t, tenantA, "whiteboard", board)
	if row["background"] != string(whiteboard.BackgroundLines) {
		t.Fatalf("the export carries background %#v", row["background"])
	}
	dropBoard()
	restore(row, false)
	if got := findBackground(); got != whiteboard.BackgroundLines {
		t.Errorf("a restore into an empty workspace wrote %q, want LINES", got)
	}

	setBackground(whiteboard.BackgroundNone)
	restore(row, true)
	if got := findBackground(); got != whiteboard.BackgroundLines {
		t.Errorf("a restore over the board wrote %q, want LINES", got)
	}

	delete(row, "background")
	dropBoard()
	restore(row, false)
	if got := findBackground(); got != whiteboard.BackgroundDots {
		t.Errorf("an archive without the background restored %q, want DOTS", got)
	}
}

// UC-CNV-01 check 36, against the database: a board's colour is written and read back, a row an
// older server inserts without it reads DEFAULT (migration 0475), and the workspace next door
// neither finds the board nor changes its colour.
func TestABoardKeepsItsBackgroundColor(t *testing.T) {
	ctx := context.Background()
	hub, board, _ := seedBoard(ctx, t)
	older := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `INSERT INTO whiteboard (id, tenant_id, hub_id, title, scene, created_by, created_at, updated_by, updated_at, version)
		VALUES ($1, $2, $3, 'Older', '[]', $4, now(), $4, now(), 1)`,
		older.String(), tenantA.String(), hub.String(), authorA.String()); err != nil {
		t.Fatalf("a board without its colour: %v", err)
	}
	repo := postgres.NewWhiteboardRepository()
	at := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		read, err := repo.Find(ctx, board)
		if err != nil {
			return err
		}
		read.BackgroundColor, read.UpdatedBy, read.UpdatedAt = whiteboard.BackgroundColorAmber, authorA, at
		if err := repo.Update(ctx, read, read.Version); err != nil {
			return err
		}
		if again, err := repo.Find(ctx, board); err != nil || again.BackgroundColor != whiteboard.BackgroundColorAmber {
			t.Errorf("read back %q, %v, want the colour", again.BackgroundColor, err)
		}
		if list, err := repo.List(ctx, hub, false, "", 10); err != nil || len(list) != 2 {
			t.Errorf("list %+v, %v", list, err)
		} else {
			for _, each := range list {
				if want := map[shared.ID]whiteboard.BackgroundColor{board: whiteboard.BackgroundColorAmber, older: whiteboard.BackgroundColorDefault}[each.Board.ID]; each.Board.BackgroundColor != want {
					t.Errorf("listed %s with %q, want %q", each.Board.Title, each.Board.BackgroundColor, want)
				}
			}
		}
		if made, err := repo.Find(ctx, older); err != nil || made.BackgroundColor != whiteboard.BackgroundColorDefault {
			t.Errorf("a board an older server made reads %q, %v, want DEFAULT", made.BackgroundColor, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, err := repo.Find(ctx, board); err == nil {
			t.Error("the workspace next door found the board")
		}
		if err := repo.Update(ctx, whiteboard.Board{ID: board, Title: "Retro", BackgroundColor: whiteboard.BackgroundColorBlue, UpdatedBy: authorB, UpdatedAt: at}, 2); err == nil {
			t.Error("the workspace next door set the colour")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if read, err := repo.Find(ctx, board); err != nil || read.BackgroundColor != whiteboard.BackgroundColorAmber {
			t.Errorf("after the workspace next door the colour is %q, %v", read.BackgroundColor, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// UC-CNV-01 check 36 through the archive (whiteboard specification §14): the export carries a
// board's colour and a restore writes it back, over a board that is there too; an archive written
// before migration 0475 carries no colour and restores DEFAULT.
func TestABoardsBackgroundColorTravelsThroughTheArchive(t *testing.T) {
	ctx := context.Background()
	_, board, _ := seedBoard(ctx, t)
	repo := postgres.NewWhiteboardRepository()
	findColour := func() whiteboard.BackgroundColor {
		t.Helper()
		var got whiteboard.BackgroundColor
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			read, err := repo.Find(ctx, board)
			got = read.BackgroundColor
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return got
	}
	setColour := func(colour whiteboard.BackgroundColor) {
		t.Helper()
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			read, err := repo.Find(ctx, board)
			if err != nil {
				return err
			}
			read.BackgroundColor = colour
			return repo.Update(ctx, read, read.Version)
		}); err != nil {
			t.Fatal(err)
		}
	}
	restore := func(row map[string]any, overwrite bool) {
		t.Helper()
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			_, err := importRepo().Write(ctx, "whiteboard", row, overwrite)
			return err
		}); err != nil {
			t.Fatalf("restoring the board: %v", err)
		}
	}
	dropBoard := func() {
		t.Helper()
		if _, err := adminPool(ctx, t).Exec(ctx,
			`DELETE FROM whiteboard WHERE tenant_id = $1 AND id = $2`, tenantA.String(), board.String()); err != nil {
			t.Fatal(err)
		}
	}

	setColour(whiteboard.BackgroundColorGreen)
	row := exportedRowOf(ctx, t, tenantA, "whiteboard", board)
	if row["background_color"] != string(whiteboard.BackgroundColorGreen) {
		t.Fatalf("the export carries background_color %#v", row["background_color"])
	}
	dropBoard()
	restore(row, false)
	if got := findColour(); got != whiteboard.BackgroundColorGreen {
		t.Errorf("a restore into an empty workspace wrote %q, want the colour", got)
	}

	setColour(whiteboard.BackgroundColorBlue)
	restore(row, true)
	if got := findColour(); got != whiteboard.BackgroundColorGreen {
		t.Errorf("a restore over the board wrote %q, want the colour", got)
	}

	delete(row, "background_color")
	dropBoard()
	restore(row, false)
	if got := findColour(); got != whiteboard.BackgroundColorDefault {
		t.Errorf("an archive without the colour restored %q, want DEFAULT", got)
	}
}
