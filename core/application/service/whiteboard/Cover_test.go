// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Private mode's cover (UC-CNV-05 check 3): a note's `covered_by` is stored and read back as it was
// sent, a kind private mode does not cover loses it, a save without it takes it off, and one that
// names no account is refused at its path.
func TestACoverIsStoredReadBackAndTakenOff(t *testing.T) {
	s, _, _ := studio(gate{})
	registry, ctx := versionRegistry(t, s), context.Background()
	covered := []any{
		map[string]any{"id": "n", "kind": "STICKY", "width": 160.0, "height": 160.0, "text": "Idea", "covered_by": anna.String()},
		map[string]any{"id": "f", "kind": "FRAME", "width": 800.0, "height": 560.0, "text": "Retro", "covered_by": anna.String()},
	}
	made, err := registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Retro", "elements": covered})
	if err != nil {
		t.Fatal(err)
	}
	id := made["id"].(string)
	coverOf := func() map[string]any {
		read, err := registry.Invoke(ctx, ReadWhiteboardName, actor(anna), usecase.Input{"whiteboard_id": id})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]any{}
		for _, e := range asSent(t, read["elements"]).([]any) {
			element := e.(map[string]any)
			out[element["id"].(string)] = element["covered_by"]
		}
		return out
	}
	if got := coverOf(); got["n"] != anna.String() || got["f"] != nil {
		t.Fatalf("read back covers %v, want the note's alone", got)
	}
	revealed := []any{map[string]any{"id": "n", "kind": "STICKY", "width": 160.0, "height": 160.0, "text": "Idea"}}
	if _, err := registry.Invoke(ctx, UpdateWhiteboardName, actor(anna), usecase.Input{"whiteboard_id": id, "elements": revealed}); err != nil {
		t.Fatal(err)
	}
	if got := coverOf(); got["n"] != nil {
		t.Errorf("a save without the cover kept it: %v", got)
	}
	bad := []any{map[string]any{"id": "n", "kind": "STICKY", "width": 160.0, "height": 160.0, "covered_by": "Amelia"}}
	_, err = registry.Invoke(ctx, UpdateWhiteboardName, actor(anna), usecase.Input{"whiteboard_id": id, "elements": bad})
	if shared.AsError(err) == nil || shared.AsError(err).Fields[0].Path != "/elements/0/covered_by" {
		t.Errorf("a cover that names no account answered %v", err)
	}
}
