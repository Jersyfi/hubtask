// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"reflect"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// twoEpics answers two live epics in every collection, nothing linked.
type twoEpics struct{}

func (twoEpics) CountLevelInCollection(context.Context, shared.ID) ([]repository.LevelCount, error) {
	return []repository.LevelCount{{Shape: domain.ItemTask, Level: "epic", Entries: 2}}, nil
}

func (twoEpics) LevelLinksInCollection(context.Context, shared.ID, domain.ItemType, string) (domain.LevelLinks, error) {
	return domain.LevelLinks{}, nil
}

func (twoEpics) LevelRunInCollection(context.Context, shared.ID, domain.ItemType, []string, []string) (int, error) {
	return 0, nil
}

func (twoEpics) MoveLevelEntries(context.Context, shared.ID, domain.ItemType, string, string, int, time.Time) ([]shared.ID, error) {
	return nil, nil
}

// A preview's relevel counts only the collections its caller reads (T-36), while every collection
// is still judged: a collection the caller cannot read adds nothing to the line.
func TestARelevelCountsOnlyTheCollectionsItsCallerReads(t *testing.T) {
	ladder, _ := levelLadder()
	after := ladder[1:]
	apply := ApplyLadderChange{Ladders: Ladders{Profiles: &profiles{rows: seededProfiles()}}, Levels: twoEpics{}}
	plan, err := apply.plan(context.Background(), domain.NewRankOrder(nil), []ladderStep{
		{collection: collectionID, before: ladder, after: after},
		{collection: otherCollectionID, before: ladder, after: after, uncounted: true},
	}, map[string]string{"epic": RemovedLevelHide})
	if err != nil {
		t.Fatalf("the plan failed: %v", err)
	}
	if want := []Relevel{{From: "epic", Entries: 2}}; !reflect.DeepEqual(plan.relevel, want) {
		t.Errorf("relevel = %+v, want %+v", plan.relevel, want)
	}
}

// A hub's preview counts what a change stops showing only in the collections its caller reads,
// and names only those as keeping their own value: Hardware, unread, adds nothing.
func TestAPreviewOfAHubCountsOnlyWhatItsCallerReads(t *testing.T) {
	h, _ := newPreviewHarness(t)
	preview := PreviewContainerStructure{Set: h.set, Shapes: summerPartyShapes(),
		Reader: &reader{permit: map[shared.ID]bool{collectionID: true}}}
	registry, err := usecase.NewRegistry(nil, preview.Descriptor())
	if err != nil {
		t.Fatalf("the catalogue refused the entry: %v", err)
	}
	out, err := registry.Invoke(context.Background(), PreviewContainerStructureName, actor(),
		usecase.Input{"container_id": hubID.String(), "preset": "LIST"})
	if err != nil {
		t.Fatalf("the preview failed: %v", err)
	}
	wantLevels := []any{
		map[string]any{"type": "WORK_PACKAGE", "entries": 1},
		map[string]any{"type": "ACTIVITY", "entries": 1},
	}
	if !reflect.DeepEqual(out["levels"], wantLevels) {
		t.Errorf("levels = %v", out["levels"])
	}
	if keeping, _ := out["keeping"].([]any); len(keeping) != 0 {
		t.Errorf("keeping = %v, want no collection the caller does not read", out["keeping"])
	}
}

// The workspace's preview likewise: a collection its caller does not read adds nothing.
func TestAPreviewOfTheWorkspaceCountsOnlyWhatItsCallerReads(t *testing.T) {
	_, registry := newWorkspacePreviewHarnessReading(t, &reader{permit: map[shared.ID]bool{collectionID: true}})
	out, err := registry.Invoke(context.Background(), PreviewWorkspaceStructureName, actor(),
		usecase.Input{"preset": "LIST"})
	if err != nil {
		t.Fatalf("the preview failed: %v", err)
	}
	wantLevels := []any{
		map[string]any{"type": "WORK_PACKAGE", "entries": 1},
		map[string]any{"type": "ACTIVITY", "entries": 1},
	}
	if !reflect.DeepEqual(out["levels"], wantLevels) {
		t.Errorf("levels = %v", out["levels"])
	}
}
