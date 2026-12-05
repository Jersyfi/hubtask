// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

var (
	epicID      = shared.MustParseID("0192f000-0000-7000-8000-000000000701")
	storyTaskID = shared.MustParseID("0192f000-0000-7000-8000-000000000702")
)

// itemLevels is the level port over the items fake: the children's levels read off the stored
// entries, a write checked against the version.
type itemLevels struct {
	items *items
	set   []domain.WorkItem
	// shapesRead counts the walks below an entry.
	shapesRead int
}

func (l *itemLevels) SetLevel(_ context.Context, item domain.WorkItem, expectedVersion int) error {
	if l.items.stored[item.ID].Version != expectedVersion {
		return shared.ErrVersionConflict
	}
	item.Version = expectedVersion + 1
	l.items.stored[item.ID] = item
	l.set = append(l.set, item)
	return nil
}

func (l *itemLevels) ChildLevels(_ context.Context, parentID shared.ID) ([]string, error) {
	var levels []string
	for _, item := range l.items.stored {
		if item.ParentID == parentID {
			levels = append(levels, item.EffectiveLevel())
		}
	}
	return levels, nil
}

func (l *itemLevels) PartLevels(_ context.Context, id shared.ID) (string, []string, error) {
	var (
		partOf string
		parts  []string
	)
	if item := l.items.stored[id]; !item.PartOf.IsZero() {
		partOf = l.items.stored[item.PartOf].EffectiveLevel()
	}
	for _, item := range l.items.stored {
		if item.PartOf == id {
			parts = append(parts, item.EffectiveLevel())
		}
	}
	return partOf, parts, nil
}

func (l *itemLevels) SubtreeShape(_ context.Context, item domain.WorkItem, level string) (domain.Subtree, error) {
	l.shapesRead++
	var below []domain.WorkItem
	for _, entry := range l.items.stored {
		if entry.ID != item.ID && strings.HasPrefix(entry.Path, item.Path) {
			below = append(below, entry)
		}
	}
	return domain.SubtreeOf(item, level, below), nil
}

// levelLadder is the collection's ladder of the level tests: an epic of the workspace's own above
// the task, a story beside it that holds nothing, and the two system levels below. The workspace
// also knows a chore, which this ladder leaves out.
func levelLadder() ([]domain.Level, []domain.LevelDefinition) {
	ladder := []domain.Level{
		{Type: domain.ItemTask, Key: "epic", Children: []string{"task"}, Standalone: true},
		{Type: domain.ItemTask, Key: "story", Children: []string{}, Standalone: true},
		{Type: domain.ItemTask, Key: "task", Children: []string{"work_package", "activity"}, Standalone: true, Board: true},
		{Type: domain.ItemWorkPackage, Key: "work_package", Children: []string{"activity"}},
		{Type: domain.ItemActivity, Key: "activity", Children: []string{}},
	}
	definitions := append(domain.SystemLevels(),
		domain.LevelDefinition{Key: "epic", Shape: domain.ItemTask, Rank: "Z0", Children: []string{"task"}, Standalone: true},
		domain.LevelDefinition{Key: "story", Shape: domain.ItemTask, Rank: "Z5", Standalone: true},
		domain.LevelDefinition{Key: "chore", Shape: domain.ItemTask, Rank: "Z6", Standalone: true},
	)
	return ladder, definitions
}

// levelHarness is the placement harness with the collection on levelLadder, an epic holding a
// task, and the release gate open.
type levelHarness struct {
	*placementHarness
	levels  *itemLevels
	handler ChangeEntryLevel
}

func newLevelHarness() *levelHarness {
	h := newPlacementHarness()
	ladder, definitions := levelLadder()
	collection := h.containers.stored[collectionID]
	collection.Structure.Values.Levels = ladder
	h.containers.stored[collectionID] = collection
	resolver := StructureResolver{
		Containers: h.containers, Structures: newStructureStore(h.containers),
		Profiles: &profiles{rows: seededProfiles()}, Levels: levelRows{rows: definitions},
	}
	h.writer.Gate.Structure = resolver
	h.writer.Gate.Release = LadderGate{Floor: ladderFloor{reached: true}, GateMigration: 451}

	epic := placedItem(epicID, domain.ItemTask, "", domain.RootPath(epicID), 1)
	epic.Level = "epic"
	story := placedItem(storyTaskID, domain.ItemTask, epicID, epic.ChildPath(storyTaskID), 2)
	h.items.stored[epicID], h.items.stored[storyTaskID] = epic, story

	levels := &itemLevels{items: h.items}
	h.writer.Levels = levels
	return &levelHarness{placementHarness: h, levels: levels, handler: ChangeEntryLevel{
		Items: h.items, Levels: levels, Containers: h.containers, Profiles: &profiles{rows: systemProfiles()},
		Gate: h.writer.Gate, Authorizer: h.authorizer, Events: h.events, Changes: h.changes, Audit: h.audit,
		Activity: ActivityJournal{Entries: h.history, IDs: &ids{}}, UnitOfWork: h.uow,
		Clock: clock.Fixed(now), IDs: &ids{}, HLC: &hlcSource{},
	}}
}

func (h *levelHarness) change(id shared.ID, level string) (domain.WorkItem, error) {
	return h.handler.Execute(context.Background(), placementActor(), ChangeEntryLevelCommand{ItemID: id, Level: level})
}

// UC-WRK-47 check 7 at the server (D-7): each refusal of a change of level names its reason and
// writes nothing - a level of another shape, one the ladder leaves out, one the parent does not
// allow, its own level nested past its bound, and one that does not allow a child's level.
func TestAChangeOfLevelIsRefusedWithItsReason(t *testing.T) {
	for _, tc := range []struct {
		name  string
		item  shared.ID
		level string
		code  string
	}{
		{"another shape", movedPackID, "task", "items.level_shape_differs"},
		{"a level the ladder leaves out", targetTaskID, "chore", "items.level_not_offered"},
		{"a level the workspace does not hold", targetTaskID, "saga", "items.level_unknown"},
		{"a level the parent does not allow", storyTaskID, "story", "items.parent_type_invalid"},
		{"its parent's level, which does not nest", storyTaskID, "epic", "items.nesting_too_deep"},
		{"a level that refuses the children", sourceTaskID, "story", "items.level_refuses_children"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newLevelHarness()
			before := h.items.stored[tc.item]
			_, err := h.change(tc.item, tc.level)
			ladderRefused(t, err, tc.code)
			if after := h.items.stored[tc.item]; after.Level != before.Level || after.Version != before.Version ||
				len(h.events.appended)+len(h.changes.recorded)+len(h.history.entries)+len(h.levels.set) != 0 {
				t.Errorf("the refused change wrote: level %q version %d", after.Level, after.Version)
			}
		})
	}
}

// The same level again is a repeat of a PUT: it answers the entry and writes nothing.
func TestTheSameLevelWritesNothing(t *testing.T) {
	h := newLevelHarness()
	item, err := h.change(epicID, "epic")
	if err != nil || item.Version != 1 || item.Level != "epic" {
		t.Fatalf("answered %+v, %v", item, err)
	}
	if len(h.levels.set)+len(h.events.appended)+len(h.changes.recorded)+len(h.audit.entries)+len(h.history.entries) != 0 {
		t.Error("the same level wrote something")
	}
}

// A change of level writes the level and owes four records (UC-WRK-47 check 7): item.updated with
// the level's change, the change for offline clients, the history's level_changed and the audit
// entry item.level_changed. Back to the system level stores none.
func TestAChangeOfLevelWritesTheLevelAndItsRecords(t *testing.T) {
	h := newLevelHarness()
	item, err := h.change(targetTaskID, "epic")
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	if item.Level != "epic" || item.Version != 2 || h.items.stored[targetTaskID].Level != "epic" {
		t.Fatalf("answered level %q version %d", item.Level, item.Version)
	}
	if len(h.events.appended) != 1 || h.events.appended[0].Type != event.ItemUpdated {
		t.Fatalf("announced %v", h.events.appended)
	}
	if len(h.changes.recorded) != 1 || h.changes.recorded[0].Field != "level" ||
		h.changes.recorded[0].Payload["level"] != "epic" {
		t.Errorf("recorded %+v", h.changes.recorded)
	}
	// The history line keeps both levels by key; the client names them (UC-WRK-47 check 7).
	entry := h.history.only(t)
	if entry.Verb != activity.ItemLevelChanged {
		t.Errorf("the history wrote %s", entry.Verb)
	}
	if moved, _ := entry.ChangeSet["level"].(map[string]any); moved["from"] != "task" || moved["to"] != "epic" {
		t.Errorf("the history kept the level as %+v, want from task to epic", entry.ChangeSet)
	}
	if len(h.audit.entries) != 1 || h.audit.entries[0].Action != ItemLevelChangedAction {
		t.Errorf("audited %+v", h.audit.entries)
	}

	back, err := h.change(targetTaskID, "task")
	if err != nil || back.Level != "" || back.EffectiveLevel() != "task" || back.Version != 3 {
		t.Errorf("back to the task: level %q version %d, %v", back.Level, back.Version, err)
	}
}

// A refused permission writes nothing, and a stale version is a conflict.
func TestAChangeOfLevelAsksAndHoldsTheVersion(t *testing.T) {
	h := newLevelHarness()
	_, err := h.handler.Execute(context.Background(), placementActor(), ChangeEntryLevelCommand{
		ItemID: targetTaskID, Level: "epic", ExpectedVersion: 7,
	})
	if !errors.Is(err, shared.ErrVersionConflict) {
		t.Errorf("a stale version answered %v", err)
	}
	h.authorizer.err = shared.ErrForbidden
	if _, err := h.change(targetTaskID, "epic"); !errors.Is(err, shared.ErrForbidden) || len(h.levels.set) != 0 {
		t.Errorf("a refused permission answered %v and wrote %d", err, len(h.levels.set))
	}
}

// UC-WRK-47 check 16: before every server runs this release, a change or a move to a level of the
// workspace's own is refused levels.release_incomplete and writes nothing; to a system level and
// a move that keeps the level work.
func TestALevelOfTheWorkspacesOwnWaitsForTheRelease(t *testing.T) {
	h := newLevelHarness()
	closed := LadderGate{Floor: ladderFloor{reached: false}, GateMigration: 451}
	h.handler.Gate.Release, h.writer.Gate.Release = closed, closed

	_, err := h.change(targetTaskID, "epic")
	ladderRefused(t, err, "levels.release_incomplete")
	move := MoveWorkItem{Placement: h.writer}
	_, err = move.Execute(context.Background(), placementActor(), MoveWorkItemCommand{
		ItemID: targetTaskID, TargetCollectionID: collectionID, ParentGiven: true, TargetLevel: "epic",
	})
	ladderRefused(t, err, "levels.release_incomplete")
	if len(h.levels.set)+len(h.events.appended) != 0 || h.items.stored[targetTaskID].Level != "" {
		t.Error("a refused write wrote")
	}

	delete(h.items.stored, storyTaskID)
	if _, err := h.change(epicID, "task"); err != nil {
		t.Errorf("a change to the system level was refused: %v", err)
	}
	if _, err := move.Execute(context.Background(), placementActor(), MoveWorkItemCommand{
		ItemID: epicID, TargetCollectionID: collectionID, ParentGiven: true, TargetLevel: "task",
	}); err != nil {
		t.Errorf("a move keeping the level was refused: %v", err)
	}
}

// UC-WRK-48 check 1 on every path that changes a level: a change or a move to a level that no
// longer ranks below the entry's parent in another place is refused links.part_of_level; one that
// still does is written.
func TestAChangedLevelStillRanksBelowItsParentInAnotherPlace(t *testing.T) {
	h := newLevelHarness()
	part := h.items.stored[targetTaskID]
	part.PartOf = epicID
	h.items.stored[targetTaskID] = part

	_, err := h.change(targetTaskID, "epic")
	ladderRefused(t, err, "links.part_of_level")
	move := MoveWorkItem{Placement: h.writer}
	_, err = move.Execute(context.Background(), placementActor(), MoveWorkItemCommand{
		ItemID: targetTaskID, TargetCollectionID: collectionID, ParentGiven: true, TargetLevel: "epic",
	})
	ladderRefused(t, err, "links.part_of_level")
	if _, err := h.change(targetTaskID, "story"); err != nil {
		t.Errorf("a level still below the parent was refused: %v", err)
	}
}

// Contract §3.3: an entry keeps its type on a change of level where the type sits on every level of
// its shape or on the target; a type sitting on another level is refused entry_types.not_offered
// and nothing is written, so the caller changes the type first.
func TestAChangeOfLevelKeepsOnlyATypeThatSitsOnTheTarget(t *testing.T) {
	for _, tc := range []struct {
		name, levelKey, code string
	}{
		{"a type of every level of the shape", "", ""},
		{"a type of the target level", "story", ""},
		{"a type of the level it leaves", "task", "entry_types.not_offered"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newLevelHarness()
			item := h.items.stored[targetTaskID]
			item.EntryType = "feature"
			h.items.stored[targetTaskID] = item
			h.handler.Gate.EntryTypes = &entryTypes{rows: []domain.EntryType{
				{Key: "feature", Level: domain.ItemTask, LevelKey: tc.levelKey},
			}}
			_, err := h.change(targetTaskID, "story")
			if tc.code == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			ladderRefused(t, err, tc.code)
			if len(h.levels.set) != 0 {
				t.Error("the refused change wrote the level")
			}
		})
	}
}

// §3.5a: an entry off the board level stands in no column. Moved off the board level it leaves
// its column, moved onto it it takes the column it reads as; the bucket's change rides the
// level's records.
func TestAChangeOfLevelRePlacesTheColumn(t *testing.T) {
	h := newLevelHarness()
	board := &buckets{stored: map[shared.ID]domain.Bucket{}}
	threeColumnBoard(board)
	h.handler.Boards = Boards{
		Buckets: board, Containers: h.containers,
		Ladders: Ladders{Profiles: h.handler.Profiles, Structure: h.handler.Gate.Structure},
	}
	task := h.items.stored[targetTaskID]
	task.BucketID = doingColumn
	h.items.stored[targetTaskID] = task

	off, err := h.change(targetTaskID, "epic")
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	if !off.BucketID.IsZero() || !h.items.stored[targetTaskID].BucketID.IsZero() {
		t.Errorf("off the board level it stands in %q", off.BucketID)
	}
	if got := h.changes.recorded[0].Payload[domain.FieldBucketID]; got != nil {
		t.Errorf("the change for offline clients carries the column %v", got)
	}
	if _, held := h.changes.recorded[0].Payload[domain.FieldBucketID]; !held {
		t.Errorf("the change for offline clients does not carry the column: %v", h.changes.recorded[0].Payload)
	}
	// The entry's history names the column it left by its id, beside the level (rule 10).
	left, _ := h.history.only(t).ChangeSet[domain.FieldBucketID].(map[string]any)
	if left["from"] != doingColumn.String() || left["to"] != nil {
		t.Errorf("the history kept the column as %+v, want from %s to none", h.history.only(t).ChangeSet, doingColumn)
	}
	on, err := h.change(targetTaskID, "task")
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	if on.BucketID != todoColumn || h.items.stored[targetTaskID].BucketID != todoColumn {
		t.Errorf("back on the board level it stands in %q", on.BucketID)
	}
}
