// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"testing"

	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// UC-CNV-01 check 27 and UC-CNV-03 check 1, against PostgreSQL: over a board whose stored scene
// holds version 2, a save that names no version is refused and the row, its versions and its
// trail stay as they were; one that names version 2 is stored. The native export is version 2 and
// names the picture the board holds.
func TestAVersionOneSaveIsRefusedAgainstTheDatabase(t *testing.T) {
	ctx := context.Background()
	_, board, entry := seedBoard(ctx, t)
	picture := boardUpload(ctx, t, tenantA, authorA)
	studio := boardStudio(ctx, t)
	studio.Media = postgres.NewMediaRepository(pageCursors())
	studio.Sizer = postgres.WhiteboardSceneSizer{}
	save := whiteboardservice.UpdateWhiteboard{Studio: studio}.Descriptor().Handler
	actor := writer(tenantA, authorA)
	elements := asJSON(t, whiteboardservice.ElementsOutput(everyKindOn(board, entry, picture)))
	if _, err := save.Invoke(ctx, actor, usecase.Input{"whiteboard_id": board.String(), "elements": elements, "scene_version": 2}); err != nil {
		t.Fatalf("a save of version 2: %v", err)
	}
	stateOf := func() string {
		var state string
		if err := adminPool(ctx, t).QueryRow(ctx, `SELECT w.scene::text || w.version::text
			|| (SELECT count(*) FROM whiteboard_version v WHERE v.whiteboard_id = w.id)::text
			|| (SELECT count(*) FROM audit_log a WHERE a.target_id = w.id)::text FROM whiteboard w WHERE w.id = $1`, board.String()).Scan(&state); err != nil {
			t.Fatal(err)
		}
		return state
	}
	before := stateOf()
	_, err := save.Invoke(ctx, actor, usecase.Input{"whiteboard_id": board.String(), "elements": asJSON(t, []any{
		map[string]any{"id": "s1", "kind": "STICKY", "width": 160, "height": 160, "text": "Keep it"},
	})})
	if coded := shared.AsError(err); coded == nil || coded.DetailCode != "whiteboards.scene_version_old" {
		t.Fatalf("a save of version 1 over version 2 answered %v", err)
	}
	if after := stateOf(); after != before {
		t.Errorf("a refused save changed the board, its versions or its trail")
	}
	exported, err := whiteboardservice.ExportWhiteboard{Studio: studio}.Descriptor().Handler.Invoke(ctx, actor, usecase.Input{"whiteboard_id": board.String()})
	if err != nil {
		t.Fatal(err)
	}
	files, _ := exported["files"].([]usecase.Output)
	if exported["version"] != 2 || len(files) != 1 || files[0]["media_id"] != picture.String() || files[0]["content_type"] != "image/png" {
		t.Errorf("the export is version %v with files %+v, want version 2 naming the picture", exported["version"], files)
	}
}

// asJSON is a value as a door hands it to a use case: encoded and decoded.
func asJSON(t *testing.T, value any) any {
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
