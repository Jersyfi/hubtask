// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"slices"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

// levelRows answers the workspace's levels; nothing else of the port is read here.
type levelRows struct {
	repository.Levels
	rows []domain.LevelDefinition
}

func (l levelRows) List(context.Context) ([]domain.LevelDefinition, error) { return l.rows, nil }

type ladderOptions struct {
	off   bool
	asked []shared.ID
}

func (o *ladderOptions) RequireOption(_ context.Context, _ appshared.ActorContext, hub, _ shared.ID, ref module.OptionRef) error {
	o.asked = append(o.asked, hub)
	if o.off {
		return module.OptionRefusal(ref, module.OptionOffCode)
	}
	return nil
}

type ladderFloor struct{ reached bool }

func (f ladderFloor) Reached(context.Context, int64) (bool, error) { return f.reached, nil }

// ladderHarness is the structure harness with a workspace holding an epic of its own above the task
// and a hub's own phase.
func ladderHarness(t *testing.T, gate LadderGate) (*structureHarness, *usecase.Registry) {
	t.Helper()
	h := newStructureHarness(t)
	levels := append(domain.SystemLevels(),
		domain.LevelDefinition{Key: "epic", Shape: domain.ItemTask, Rank: "Z0", Children: []string{"task"}, Standalone: true, Board: true},
		domain.LevelDefinition{Key: "phase", Shape: domain.ItemWorkPackage, HubID: hubID, Rank: "a2"},
	)
	resolver := h.set.Structure
	resolver.Levels = levelRows{rows: levels}
	container := h.set
	container.Structure, container.Ladders = resolver, gate
	workspace := SetWorkspaceStructure{
		Structure: resolver, Authorizer: h.authorizer, Changes: h.changes, Epochs: h.epochs,
		Audit: h.audit, UnitOfWork: h.uow, Clock: clock.Fixed(now), HLC: &hlcSource{}, Ladders: gate,
	}
	registry, err := usecase.NewRegistry(nil, workspace.Descriptor(), container.Descriptor())
	if err != nil {
		t.Fatalf("the catalogue refused the entries: %v", err)
	}
	return h, registry
}

var epicLadder = []any{
	map[string]any{"key": "epic", "shape": "TASK", "children": []any{"task"}, "board": true},
	map[string]any{"key": "task", "shape": "TASK"},
}

func ladderRefused(t *testing.T, err error, code string) {
	t.Helper()
	refusal := shared.AsError(err)
	if refusal == nil || refusal.DetailCode != code {
		t.Fatalf("answered %v, want %s", err, code)
	}
}

// UC-WRK-47 check 2 (server half): a ladder over the system levels needs neither the option nor the
// release, and is answered as the ladder and in the old member alike (C-3).
func TestALadderOfSystemLevelsIsUngated(t *testing.T) {
	_, registry := ladderHarness(t, LadderGate{})
	out, err := registry.Invoke(context.Background(), SetWorkspaceStructureName, actor(), usecase.Input{
		"settings": map[string]any{"ladder": []any{
			map[string]any{"key": "task", "shape": "TASK", "board": true, "children": []any{"activity"}},
			map[string]any{"key": "activity", "shape": "ACTIVITY"},
		}},
	})
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	settings, _ := out["settings"].(map[string]any)
	ladder, _ := settings["ladder"].([]any)
	levels, _ := settings["levels"].([]any)
	if len(ladder) != 2 || len(levels) != 2 {
		t.Fatalf("answered ladder %v and levels %v", ladder, levels)
	}
	if first, _ := ladder[0].(map[string]any); first["key"] != "task" || first["standalone"] != true {
		t.Errorf("the first rung reads %v", first)
	}
}

// C-3: the ladder and an old member together say the levels twice.
func TestALadderBesideTheOldMembersIsRefused(t *testing.T) {
	_, registry := ladderHarness(t, LadderGate{})
	_, err := registry.Invoke(context.Background(), SetWorkspaceStructureName, actor(), usecase.Input{
		"settings": map[string]any{"ladder": epicLadder, "levels": []any{map[string]any{"type": "TASK"}}},
	})
	ladderRefused(t, err, "structure.ladder_required")
}

// UC-WRK-47 check 1 (server half): a ladder naming a level of the workspace's own needs Own levels
// where it is used and the release gate open; once written, the old member is refused there.
func TestALadderWithAnOwnLevelNeedsTheOptionAndTheRelease(t *testing.T) {
	ladderAt := usecase.Input{"container_id": collectionID.String(), "settings": map[string]any{"ladder": epicLadder}}

	off := &ladderOptions{off: true}
	_, registry := ladderHarness(t, LadderGate{Options: off, Floor: ladderFloor{reached: true}, GateMigration: 451})
	_, err := registry.Invoke(context.Background(), SetContainerStructureName, actor(), ladderAt)
	ladderRefused(t, err, module.OptionOffCode)
	if len(off.asked) != 1 || off.asked[0] != hubID {
		t.Errorf("the option was asked at %v, want the collection's hub", off.asked)
	}

	_, registry = ladderHarness(t, LadderGate{Options: &ladderOptions{}, Floor: ladderFloor{}, GateMigration: 451})
	_, err = registry.Invoke(context.Background(), SetContainerStructureName, actor(), ladderAt)
	ladderRefused(t, err, "levels.release_incomplete")

	h, registry := ladderHarness(t, LadderGate{Options: &ladderOptions{}, Floor: ladderFloor{reached: true}, GateMigration: 451})
	if _, err := registry.Invoke(context.Background(), SetContainerStructureName, actor(), ladderAt); err != nil {
		t.Fatalf("refused: %v", err)
	}
	stored := h.containers.stored[collectionID].Structure.Values.Levels
	if len(stored) != 2 || stored[0].Key != "epic" || !stored[0].Board {
		t.Fatalf("stored %+v", stored)
	}
	_, err = registry.Invoke(context.Background(), SetContainerStructureName, actor(), usecase.Input{
		"container_id": collectionID.String(),
		"settings":     map[string]any{"levels": []any{map[string]any{"type": "TASK", "name": "Story"}}},
	})
	ladderRefused(t, err, "structure.ladder_required")
}

// A hub's own level belongs to that hub: the workspace's ladder cannot name it, the hub's can.
func TestAHubsLevelStaysInItsHub(t *testing.T) {
	phase := []any{
		map[string]any{"key": "task", "shape": "TASK", "board": true, "children": []any{"phase"}},
		map[string]any{"key": "phase", "shape": "WORK_PACKAGE"},
	}
	gate := LadderGate{Options: &ladderOptions{}, Floor: ladderFloor{reached: true}, GateMigration: 451}
	_, registry := ladderHarness(t, gate)
	_, err := registry.Invoke(context.Background(), SetWorkspaceStructureName, actor(), usecase.Input{
		"settings": map[string]any{"ladder": phase},
	})
	ladderRefused(t, err, "levels.unknown")
	if _, err := registry.Invoke(context.Background(), SetContainerStructureName, actor(), usecase.Input{
		"container_id": hubID.String(), "settings": map[string]any{"ladder": phase},
	}); err != nil {
		t.Errorf("the hub's own ladder was refused: %v", err)
	}
	// Outside its hub the level does not exist, whatever shape the rung gives it: the refusal tells
	// no shape or rank of another hub's level (security-performance §3).
	wrongShape := []any{
		map[string]any{"key": "task", "shape": "TASK", "board": true, "children": []any{"phase"}},
		map[string]any{"key": "phase", "shape": "TASK"},
	}
	_, err = registry.Invoke(context.Background(), SetWorkspaceStructureName, actor(), usecase.Input{
		"settings": map[string]any{"ladder": wrongShape},
	})
	ladderRefused(t, err, "levels.unknown")
}

// The hierarchy factory reads the collection's ladder in force and the workspace's rank: an epic
// of the workspace's own carries the board and takes an old client's type=TASK (UC-WRK-47 check 10,
// the domain half); without a collection it answers the profiles alone.
func TestTheFactoryReadsTheCollectionsLadder(t *testing.T) {
	h, _ := ladderHarness(t, LadderGate{})
	resolver := h.set.Structure
	resolver.Levels = levelRows{rows: append(domain.SystemLevels(),
		domain.LevelDefinition{Key: "epic", Shape: domain.ItemTask, Rank: "Z0", Children: []string{"task"}, Standalone: true, Board: true})}
	collection := h.containers.stored[collectionID]
	collection.Structure.Values.Levels = []domain.Level{
		{Type: domain.ItemTask, Key: "epic", Children: []string{"task"}, Standalone: true, Board: true},
		{Type: domain.ItemTask, Key: "task", Children: []string{}},
	}
	h.containers.stored[collectionID] = collection

	ladders := Ladders{Profiles: &profiles{rows: seededProfiles()}, Structure: resolver}
	hierarchy, err := ladders.For(context.Background(), collection)
	if err != nil {
		t.Fatalf("the factory failed: %v", err)
	}
	if hierarchy.BoardLevel() != "epic" {
		t.Errorf("the board stands on %s", hierarchy.BoardLevel())
	}
	if _, level, err := hierarchy.PlaceOn(nil, "", domain.ItemTask, 0); err != nil || level != "epic" {
		t.Errorf("type=TASK landed on %s: %v", level, err)
	}
	plain, err := ladders.For(context.Background(), domain.Container{})
	if err != nil || len(plain.Ladder()) != 3 || plain.BoardLevel() != "task" {
		t.Errorf("without a collection the factory read %v, not the system levels: %v", plain.Ladder(), err)
	}
}

// D-9: a board stands on the level its collection's ladder puts in the columns, and the statements
// that count and place its entries are asked for that level; a board without columns reads no
// ladder, and a build without ladders stands on the system task.
func TestABoardStandsOnItsLaddersBoardLevel(t *testing.T) {
	h, _ := ladderHarness(t, LadderGate{})
	collection := h.containers.stored[collectionID]
	collection.Structure.Values.Levels = []domain.Level{
		{Type: domain.ItemTask, Key: "epic", Children: []string{"task"}, Standalone: true, Board: true},
		{Type: domain.ItemTask, Key: "task", Children: []string{}},
	}
	h.containers.stored[collectionID] = collection
	columns := &buckets{stored: map[shared.ID]domain.Bucket{}}
	statuses := &mapping{}
	boards := Boards{
		Buckets: columns, Statuses: statuses, Containers: h.containers,
		Ladders: Ladders{Profiles: &profiles{rows: seededProfiles()}, Structure: h.set.Structure},
	}
	boards.Ladders.Structure.Levels = levelRows{rows: append(domain.SystemLevels(),
		domain.LevelDefinition{Key: "epic", Shape: domain.ItemTask, Rank: "Z0", Children: []string{"task"}, Standalone: true, Board: true})}

	if board, err := boards.Of(context.Background(), collectionID); err != nil || board.Level != "" {
		t.Errorf("a board without columns stands on %q: %v", board.Level, err)
	}
	threeColumnBoard(columns)
	board, err := boards.Of(context.Background(), collectionID)
	if err != nil || board.Level != "epic" {
		t.Fatalf("the board stands on %q, not the ladder's epic: %v", board.Level, err)
	}
	if !board.Carries(domain.WorkItem{Type: domain.ItemTask, Level: "epic"}) || board.Carries(domain.WorkItem{Type: domain.ItemTask}) {
		t.Error("the columns carry another level than the board's")
	}
	schemes := SchemeBoards{Columns: BucketWriter{Boards: boards}}
	if _, err := schemes.Plan(context.Background(), collectionID, nil, nil, nil); err != nil {
		t.Fatalf("planning the board: %v", err)
	}
	if !slices.Equal(statuses.levels, []string{"epic"}) {
		t.Errorf("the board's entries were counted on %v, not the epic", statuses.levels)
	}

	boards.Ladders = Ladders{}
	if board, err := boards.Of(context.Background(), collectionID); err != nil || board.Level != "" {
		t.Errorf("without ladders the board stands on %q: %v", board.Level, err)
	}
}

// D-4 through the door: each rung carries its level's fields and entry types, keyed by its level;
// the old members show the system levels alone, and once the place works with an own level they
// are refused there.
func TestALaddersRungsCarryTheirFieldsAndTypes(t *testing.T) {
	gate := LadderGate{Options: &ladderOptions{}, Floor: ladderFloor{reached: true}, GateMigration: 451}
	h, registry := ladderHarness(t, gate)
	out, err := registry.Invoke(context.Background(), SetContainerStructureName, actor(), usecase.Input{
		"container_id": collectionID.String(),
		"settings": map[string]any{"ladder": []any{
			map[string]any{"key": "epic", "shape": "TASK", "children": []any{"task"}, "board": true,
				"fields": map[string]any{"capabilities": []any{"COMPLETION", "DUE_DATE"}}, "entry_types": []any{"initiative"}},
			map[string]any{"key": "task", "shape": "TASK", "fields": map[string]any{"capabilities": []any{"COMPLETION"}}},
		}, "board_placing": true},
	})
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	stored := h.containers.stored[collectionID].Structure.Values
	if len(stored.Fields["epic"].Capabilities) != 2 || len(stored.Fields[domain.ItemTask].Capabilities) != 1 ||
		len(stored.EntryTypes["epic"]) != 1 || stored.BoardPlacing {
		t.Fatalf("stored fields %v, types %v, placing %v", stored.Fields, stored.EntryTypes, stored.BoardPlacing)
	}
	structure, _ := out["structure"].(map[string]any)
	settings, _ := structure["settings"].(map[string]any)
	if settings == nil {
		settings, _ = out["settings"].(map[string]any)
	}
	if fields, _ := settings["fields"].(map[string]any); fields["epic"] != nil {
		t.Errorf("the old member shows an own level: %v", fields)
	}
	ladder, _ := settings["ladder"].([]any)
	if len(ladder) != 2 {
		t.Fatalf("answered the ladder %v", ladder)
	}
	epic, _ := ladder[0].(map[string]any)
	epicFields, _ := epic["fields"].(map[string]any)
	if capabilities, _ := epicFields["capabilities"].([]any); len(capabilities) != 2 || epic["entry_types"] == nil {
		t.Errorf("the epic's rung reads %v", epic)
	}

	_, err = registry.Invoke(context.Background(), SetContainerStructureName, actor(), usecase.Input{
		"container_id": collectionID.String(),
		"settings":     map[string]any{"fields": map[string]any{"TASK": map[string]any{"capabilities": []any{"COMPLETION"}}}},
	})
	ladderRefused(t, err, "structure.ladder_required")
}

// D-4: the old members name the three shapes only; a level of the workspace's own is written in
// its rung, and a hub's level only in its hub.
func TestTheOldMembersNameShapesOnly(t *testing.T) {
	gate := LadderGate{Options: &ladderOptions{}, Floor: ladderFloor{reached: true}, GateMigration: 451}
	_, registry := ladderHarness(t, gate)
	_, err := registry.Invoke(context.Background(), SetWorkspaceStructureName, actor(), usecase.Input{
		"settings": map[string]any{"fields": map[string]any{"epic": map[string]any{"capabilities": []any{"COMPLETION"}}}},
	})
	ladderRefused(t, err, "structure.setting_invalid")
	_, err = registry.Invoke(context.Background(), SetWorkspaceStructureName, actor(), usecase.Input{
		"settings": map[string]any{"ladder": []any{
			map[string]any{"key": "task", "shape": "TASK", "board": true, "children": []any{"phase"}},
			map[string]any{"key": "phase", "shape": "WORK_PACKAGE", "entry_types": []any{"milestone"}},
		}},
	})
	ladderRefused(t, err, "levels.unknown")
}

// A ladder naming a level the same document creates is previewed in one step - the
// previews take planned_levels as made, placed and checked as CreateLevel would, and refuse the
// ladder without them as before.
func TestAPreviewTakesTheLevelsADocumentCreatesAsMade(t *testing.T) {
	h := newStructureHarness(t)
	gate := LadderGate{Options: &ladderOptions{}, Floor: ladderFloor{reached: true}, GateMigration: 451}
	resolver := h.set.Structure
	resolver.Levels = levelRows{rows: domain.SystemLevels()}
	container := h.set
	container.Structure, container.Ladders = resolver, gate
	workspace := SetWorkspaceStructure{
		Structure: resolver, Authorizer: h.authorizer, Changes: h.changes, Epochs: h.epochs,
		Audit: h.audit, UnitOfWork: h.uow, Clock: clock.Fixed(now), HLC: &hlcSource{}, Ladders: gate,
	}
	registry, err := usecase.NewRegistry(nil,
		PreviewContainerStructure{Set: container, Shapes: entryShapes{}, Reader: &reader{}}.Descriptor(),
		PreviewWorkspaceStructure{Set: workspace, Shapes: entryShapes{}, Reader: &reader{}}.Descriptor())
	if err != nil {
		t.Fatal(err)
	}
	ladder := []any{
		map[string]any{"key": "story", "shape": "TASK", "children": []any{"task"}, "standalone": true},
		map[string]any{"key": "task", "shape": "TASK", "board": true},
	}
	story := map[string]any{"key": "story", "shape": "TASK", "position": 0, "children": []any{"task"}, "standalone": true}
	for name, at := range map[string]usecase.Input{
		PreviewContainerStructureName: {"container_id": hubID.String(), "settings": map[string]any{"ladder": ladder}},
		PreviewWorkspaceStructureName: {"settings": map[string]any{"ladder": ladder}},
	} {
		_, err := registry.Invoke(context.Background(), name, actor(), at)
		ladderRefused(t, err, "levels.unknown")
		at["planned_levels"] = []any{story}
		if _, err := registry.Invoke(context.Background(), name, actor(), at); err != nil {
			t.Errorf("%s with the story planned answered %v", name, err)
		}
		at["planned_levels"] = []any{map[string]any{"key": "task", "shape": "TASK"}}
		_, err = registry.Invoke(context.Background(), name, actor(), at)
		ladderRefused(t, err, "levels.key_reserved")
	}
}
