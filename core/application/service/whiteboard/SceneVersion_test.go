// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// asSent is a value as a door hands it to the use case: encoded as JSON and decoded again.
func asSent(t *testing.T, value any) any {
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

// secondScene is a scene holding version 2: a note at a larger size and a table.
func secondScene() []any {
	return append(sent(),
		map[string]any{"id": "n2", "kind": "STICKY", "width": 160.0, "height": 160.0, "text": "Big", "text_size": 24.0},
		map[string]any{"id": "t1", "kind": "TABLE", "y": 900.0, "width": 320.0, "height": 80.0, "rows": 1.0, "cols": 2.0,
			"cells": []any{[]any{"Risk", "Owner"}}},
	)
}

func versionRegistry(t *testing.T, s Studio) *usecase.Registry {
	t.Helper()
	registry, err := usecase.NewRegistry(nil, CreateWhiteboard{Studio: s}.Descriptor(), UpdateWhiteboard{Studio: s}.Descriptor(),
		ReadWhiteboard{Studio: s}.Descriptor(), ExportWhiteboard{Studio: s}.Descriptor())
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

// UC-CNV-01 check 27 (D-10): a save that does not name version 2 over a board whose saved scene
// holds version 2 is refused 409 and stores nothing; a rename, and a save that names version 2,
// are accepted.
func TestAVersionOneSaveIsRefusedOnAVersionTwoBoard(t *testing.T) {
	s, boards, sink := studio(gate{})
	registry, ctx := versionRegistry(t, s), context.Background()
	made, err := registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{
		"hub_id": hub.String(), "title": "Plan", "elements": secondScene(), "scene_version": 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if made["scene_version"] != 2 {
		t.Fatalf("the board made answers scene_version %v, want 2", made["scene_version"])
	}
	id := shared.ID(made["id"].(string))
	before, entries := boards.boards[id], len(sink.entries)
	for _, version := range []any{nil, 1} {
		in := usecase.Input{"whiteboard_id": id.String(), "elements": sent()}
		if version != nil {
			in["scene_version"] = version
		}
		_, err = registry.Invoke(ctx, UpdateWhiteboardName, actor(anna), in)
		coded := shared.AsError(err)
		if !errors.Is(err, shared.ErrConflict) || coded.DetailCode != "whiteboards.scene_version_old" || coded.Params["version"] != "2" {
			t.Fatalf("a save naming version %v answered %v, want whiteboards.scene_version_old 409", version, err)
		}
	}
	after := boards.boards[id]
	if !after.Scene.Equal(before.Scene) || after.Version != before.Version || len(sink.entries) != entries {
		t.Fatalf("a refused save wrote: version %d -> %d, %d audit entries more", before.Version, after.Version, len(sink.entries)-entries)
	}
	if _, err := registry.Invoke(ctx, UpdateWhiteboardName, actor(anna), usecase.Input{"whiteboard_id": id.String(), "title": "Plan B"}); err != nil {
		t.Fatalf("a rename was refused: %v", err)
	}
	saved, err := registry.Invoke(ctx, UpdateWhiteboardName, actor(anna), usecase.Input{
		"whiteboard_id": id.String(), "elements": sent(), "scene_version": 2,
	})
	if err != nil || saved["scene_version"] != 1 {
		t.Fatalf("a save naming version 2 answered %v (scene_version %v), want it stored as version 1", err, saved["scene_version"])
	}
	// The board holds nothing of version 2 any more: the old save is accepted again.
	if _, err := registry.Invoke(ctx, UpdateWhiteboardName, actor(anna), usecase.Input{"whiteboard_id": id.String(), "elements": sent()}); err != nil {
		t.Fatalf("a save of version 1 over a board of version 1 was refused: %v", err)
	}
}

// UC-CNV-01 check 27: over a board whose saved scene holds only version 1, a save that names no
// version is accepted as before, and may itself store version 2 only when it names it - which a
// make does not need, since nothing is stored yet.
func TestAVersionOneSaveIsAcceptedOnAVersionOneBoard(t *testing.T) {
	s, boards, _ := studio(gate{})
	registry, ctx := versionRegistry(t, s), context.Background()
	made, err := registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Plan", "elements": sent()})
	if err != nil || made["scene_version"] != 1 {
		t.Fatalf("made %v (scene_version %v)", err, made["scene_version"])
	}
	id := made["id"].(string)
	saved, err := registry.Invoke(ctx, UpdateWhiteboardName, actor(bert), usecase.Input{"whiteboard_id": id, "elements": sent()[:2]})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(boards.boards[shared.ID(id)].Scene.Elements); n != 2 || saved["scene_version"] != 1 {
		t.Fatalf("the save stored %d objects, scene_version %v", n, saved["scene_version"])
	}
	if _, err := registry.Invoke(ctx, UpdateWhiteboardName, actor(bert), usecase.Input{"whiteboard_id": id, "elements": sent(), "scene_version": 3}); detail(err) != "usecase.field_not_in_enum" {
		t.Fatalf("scene_version 3 answered %v", err)
	}
}

// A version-1 scene reads and saves unchanged: written back as it was read, with or without
// naming version 2, the stored scene is the same, still of version 1.
func TestAVersionOneSceneReadsAndSavesUnchanged(t *testing.T) {
	s, boards, _ := studio(gate{})
	registry, ctx := versionRegistry(t, s), context.Background()
	made, err := registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Plan", "elements": sent()})
	if err != nil {
		t.Fatal(err)
	}
	id := shared.ID(made["id"].(string))
	stored := boards.boards[id].Scene
	for _, version := range []any{nil, 2} {
		read, err := registry.Invoke(ctx, ReadWhiteboardName, actor(anna), usecase.Input{"whiteboard_id": id.String()})
		if err != nil {
			t.Fatal(err)
		}
		in := usecase.Input{"whiteboard_id": id.String(), "elements": asSent(t, read["elements"])}
		if version != nil {
			in["scene_version"] = version
		}
		if _, err := registry.Invoke(ctx, UpdateWhiteboardName, actor(anna), in); err != nil {
			t.Fatalf("writing back what was read (version %v): %v", version, err)
		}
		if got := boards.boards[id].Scene; !got.Equal(stored) || got.Version() != 1 {
			t.Fatalf("written back with version %v, the scene became %+v (version %d), want %+v", version, got, got.Version(), stored)
		}
	}
}

// specification.md §2.10: a client of the previous release reads a board of version 2, projects each object onto
// the members it knows (packages/whiteboard/src/scene.ts before this release) and saves. The save
// is refused and the stored scene keeps everything: by the version's rule, or - where the board
// holds a table, which the projection strips of its grid - by the table's own rule, which judges
// the scene before the board is read.
func TestASaveFromThePreviousReleaseLosesNothing(t *testing.T) {
	newer := []any{
		map[string]any{"id": "k2", "kind": "CARD", "width": 240.0, "height": 120.0, "target": map[string]any{"kind": "PAGE", "id": entry.String()}},
		map[string]any{"id": "x1", "kind": "SHAPE", "shape": "CYLINDER", "width": 80.0, "height": 80.0, "rotation": 15.0, "fill": "NONE"},
	}
	t.Run("without a table", func(t *testing.T) {
		savedByThePreviousRelease(t, append(sent(), newer...), "whiteboards.scene_version_old")
	})
	t.Run("with a table", func(t *testing.T) {
		savedByThePreviousRelease(t, append(secondScene(), newer...), "whiteboards.table_shape_invalid")
	})
}

func savedByThePreviousRelease(t *testing.T, scene []any, want string) {
	s, boards, _ := studio(gate{})
	registry, ctx := versionRegistry(t, s), context.Background()
	made, err := registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Plan", "elements": scene, "scene_version": 2})
	if err != nil {
		t.Fatal(err)
	}
	id := shared.ID(made["id"].(string))
	stored := boards.boards[id].Scene
	known := []string{"id", "kind", "x", "y", "width", "height", "text", "color_token", "shape", "from", "to", "route",
		"start", "end", "locked", "points", "pen", "url", "group", "media_id"}
	var projected []any
	for _, element := range asSent(t, made["elements"]).([]any) {
		fields := element.(map[string]any)
		out := map[string]any{}
		for _, key := range known {
			if value, ok := fields[key]; ok {
				out[key] = value
			}
		}
		if target, ok := fields["target"].(map[string]any); ok {
			// The previous client forces a card's target to an entry.
			out["target"] = map[string]any{"kind": "ENTRY", "id": target["id"]}
		}
		projected = append(projected, out)
	}
	_, err = registry.Invoke(ctx, UpdateWhiteboardName, actor(bert), usecase.Input{"whiteboard_id": id.String(), "elements": projected})
	if detail(err) != want {
		t.Fatalf("the previous release's save answered %v, want %s", err, want)
	}
	if got := boards.boards[id].Scene; !got.Equal(stored) {
		t.Fatalf("the stored scene changed to %+v", got)
	}
}

// Specification §2.10: a board whose only content of version 2 is a table refuses an older save -
// one that leaves the table out by the version's rule (409), one that carries the table stripped of
// its grid by the table's own rule (422) - and stores nothing either way.
func TestABoardHoldingATableRefusesASaveWithoutVersionTwo(t *testing.T) {
	table := map[string]any{"id": "t1", "kind": "TABLE", "y": 900.0, "width": 320.0, "height": 80.0, "rows": 2.0, "cols": 2.0,
		"cells": []any{[]any{"Risk", "Owner"}, []any{"Late", "Jana"}}}
	stripped := map[string]any{"id": "t1", "kind": "TABLE", "y": 900.0, "width": 320.0, "height": 80.0}
	for _, c := range []struct {
		name     string
		elements []any
		want     string
	}{
		{"the table left out", sent(), "whiteboards.scene_version_old"},
		{"the table without its grid", append(sent(), stripped), "whiteboards.table_shape_invalid"},
		{"the table as it is", append(sent(), table), "whiteboards.scene_version_old"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, boards, sink := studio(gate{})
			registry, ctx := versionRegistry(t, s), context.Background()
			made, err := registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{
				"hub_id": hub.String(), "title": "Plan", "elements": append(sent(), table), "scene_version": 2,
			})
			if err != nil || made["scene_version"] != 2 {
				t.Fatalf("the board with a table was made as %v (%v), want scene_version 2", made["scene_version"], err)
			}
			id := shared.ID(made["id"].(string))
			before, entries := boards.boards[id], len(sink.entries)
			_, err = registry.Invoke(ctx, UpdateWhiteboardName, actor(bert), usecase.Input{"whiteboard_id": id.String(), "elements": c.elements})
			if detail(err) != c.want {
				t.Fatalf("the save answered %v, want %s", err, c.want)
			}
			after := boards.boards[id]
			if !after.Scene.Equal(before.Scene) || after.Version != before.Version || len(sink.entries) != entries {
				t.Fatalf("a refused save wrote: version %d -> %d, %d audit entries more", before.Version, after.Version, len(sink.entries)-entries)
			}
		})
	}
}

// UC-CNV-01 check 18: a table of 21 columns is refused through the registry, at its path.
func TestATableOfTwentyOneColumnsIsRefused(t *testing.T) {
	s, _, _ := studio(gate{})
	registry, ctx := versionRegistry(t, s), context.Background()
	cells := make([]any, 21)
	for i := range cells {
		cells[i] = ""
	}
	_, err := registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Grid", "scene_version": 2,
		"elements": []any{map[string]any{"id": "t", "kind": "TABLE", "width": 2000.0, "height": 40.0, "rows": 1.0, "cols": 21.0, "cells": []any{cells}}}})
	coded := shared.AsError(err)
	if detail(err) != "whiteboards.table_shape_invalid" || coded.Params["max_cols"] != "20" || coded.Fields[0].Path != "/elements/0/cols" {
		t.Fatalf("a table of 21 columns answered %v", err)
	}
	_, err = registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Grid",
		"elements": []any{map[string]any{"id": "n", "kind": "STICKY", "text_size": 14.5}}})
	if detail(err) != "whiteboards.element_text_size_invalid" || shared.AsError(err).Fields[0].Path != "/elements/0/text_size" {
		t.Fatalf("a text size of 14.5 answered %v", err)
	}
}

// Specification §2.3: a whole number of version 2 is judged only on a kind that carries it; on
// any other kind it is cleared, as the domain clears every member a kind does not carry.
func TestAWholeNumberIsJudgedOnlyWhereTheKindCarriesIt(t *testing.T) {
	s, _, _ := studio(gate{})
	registry, ctx := versionRegistry(t, s), context.Background()
	create := func(element map[string]any) error {
		_, err := registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Grid",
			"scene_version": 2, "elements": []any{element}})
		return err
	}
	for _, cleared := range []map[string]any{
		{"id": "c", "kind": "CARD", "width": 260.0, "height": 112.0, "target": map[string]any{"kind": "ENTRY", "id": hub.String()}, "text_size": 14.5},
		{"id": "n", "kind": "STICKY", "width": 160.0, "height": 160.0, "slide": 0.0, "rows": 1.5, "cols": 0.0},
		{"id": "l", "kind": "LINK", "width": 280.0, "height": 72.0, "url": "https://example.org", "text_size": 0.5},
	} {
		if err := create(cleared); err != nil {
			t.Errorf("%v on a kind that does not carry it answered %v", cleared, err)
		}
	}
	for _, refused := range []struct {
		element map[string]any
		detail  string
		path    string
	}{
		{map[string]any{"id": "n", "kind": "STICKY", "width": 160.0, "height": 160.0, "text_size": 14.5}, "whiteboards.element_text_size_invalid", "/elements/0/text_size"},
		{map[string]any{"id": "f", "kind": "FRAME", "width": 800.0, "height": 560.0, "slide": 1.5}, "whiteboards.frame_slide_invalid", "/elements/0/slide"},
		{map[string]any{"id": "t", "kind": "TABLE", "width": 320.0, "height": 80.0, "rows": 0.0, "cols": 2.0, "cells": []any{}}, "whiteboards.table_shape_invalid", "/elements/0/rows"},
		{map[string]any{"id": "t", "kind": "TABLE", "width": 320.0, "height": 80.0, "rows": 1.0, "cols": 2.5, "cells": []any{[]any{"a", "b"}}}, "whiteboards.table_shape_invalid", "/elements/0/cols"},
	} {
		err := create(refused.element)
		if detail(err) != refused.detail || shared.AsError(err).Fields[0].Path != refused.path {
			t.Errorf("%v answered %v, want %s at %s", refused.element, err, refused.detail, refused.path)
		}
	}
}

// UC-CNV-03 check 1: the native export is version 2 and names the files its objects draw, and
// only those - a frame's export leaves out a picture outside it.
func TestTheNativeExportNamesItsFiles(t *testing.T) {
	s, boards, _ := studio(gate{})
	registry, ctx := versionRegistry(t, s), context.Background()
	inside, outside := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000d001"), shared.MustParseID("01936f2a-7c1e-7000-8000-00000000d002")
	made, err := registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Plan", "elements": append(sent(),
		map[string]any{"id": "i1", "kind": "IMAGE", "x": 10.0, "y": 300.0, "width": 100.0, "height": 100.0, "media_id": inside.String()},
		map[string]any{"id": "i2", "kind": "IMAGE", "x": 5000.0, "width": 100.0, "height": 100.0, "media_id": outside.String()})})
	if err != nil {
		t.Fatal(err)
	}
	id := shared.ID(made["id"].(string))
	boards.media = map[shared.ID][]shared.ID{id: {inside, outside}}
	whole, err := registry.Invoke(ctx, ExportWhiteboardName, actor(anna), usecase.Input{"whiteboard_id": id.String()})
	if err != nil || whole["version"] != 2 {
		t.Fatalf("export %v, version %v", err, whole["version"])
	}
	if files := whole["files"].([]usecase.Output); len(files) != 2 || files[0]["content_type"] != "image/png" {
		t.Fatalf("the whole board's files: %+v", files)
	}
	framed, err := registry.Invoke(ctx, ExportWhiteboardName, actor(anna), usecase.Input{"whiteboard_id": id.String(), "frame": "f1"})
	if err != nil {
		t.Fatal(err)
	}
	if files := framed["files"].([]usecase.Output); len(files) != 1 || files[0]["media_id"] != inside.String() {
		t.Fatalf("the frame's files: %+v", files)
	}
}
