// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// boardStudio is a whiteboard studio against PostgreSQL with the production audit sink, so a
// write outside the unit of work fails here as it fails in production (known-traps.md).
func boardStudio(ctx context.Context, t *testing.T) whiteboardservice.Studio {
	t.Helper()
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	return whiteboardservice.Studio{
		Boards: postgres.NewWhiteboardRepository(), Containers: containerRepo(),
		Authorizer: allowEveryone{}, Audit: postgres.NewAuditSink(ids),
		UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)), Clock: clockadapter.System{}, IDs: ids,
	}
}

// UC-CNV-03 checks 3 and 13: the native export answers the whole board and one frame of it, and
// writes one whiteboard.exported entry each into the trail - inside a transaction, which the
// production sink requires.
func TestABoardIsExportedAgainstTheDatabase(t *testing.T) {
	ctx := context.Background()
	hub, board, _ := seedBoard(ctx, t)
	framed := freshID(t)
	at := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return postgres.NewWhiteboardRepository().Insert(ctx, whiteboard.Board{
			ID: framed, HubID: hub, Title: "Plan", CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1,
			Scene: whiteboard.Scene{Elements: []whiteboard.Element{
				{ID: "f1", Kind: whiteboard.KindFrame, Width: 1000, Height: 600, Text: "Week one"},
				{ID: "s1", Kind: whiteboard.KindSticky, X: 10, Y: 10, Width: 160, Height: 160, Text: "Inside"},
				{ID: "s2", Kind: whiteboard.KindSticky, X: 2000, Width: 160, Height: 160, Text: "Outside"},
			}},
		})
	}); err != nil {
		t.Fatalf("seeding the framed board: %v", err)
	}
	export := whiteboardservice.ExportWhiteboard{Studio: boardStudio(ctx, t)}.Descriptor().Handler
	actor := writer(tenantA, authorA)

	whole, err := export.Invoke(ctx, actor, usecase.Input{"whiteboard_id": board.String()})
	if err != nil {
		t.Fatalf("exporting the board: %v", err)
	}
	if whole["format"] != whiteboardservice.ExportFormat || whole["title"] != "Retro" {
		t.Errorf("the export answered %v %v, want the native format of Retro", whole["format"], whole["title"])
	}
	if elements, _ := whole["elements"].([]usecase.Output); len(elements) != 3 {
		t.Errorf("the export holds %d objects, want the board's 3", len(elements))
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'whiteboard.exported' AND target_id = $2`,
		tenantA.String(), board.String()); rows != 1 {
		t.Errorf("%d export entries in the trail, want 1", rows)
	}

	one, err := export.Invoke(ctx, actor, usecase.Input{"whiteboard_id": framed.String(), "frame": "f1"})
	if err != nil {
		t.Fatalf("exporting one frame: %v", err)
	}
	if elements, _ := one["elements"].([]usecase.Output); len(elements) != 2 {
		t.Errorf("the frame's export holds %d objects, want the frame and the note inside it", len(elements))
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'whiteboard.exported' AND target_id = $2`,
		tenantA.String(), framed.String()); rows != 1 {
		t.Errorf("%d export entries for the frame in the trail, want 1", rows)
	}
}
