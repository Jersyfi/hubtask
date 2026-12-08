// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"slices"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// listedLevels answers the workspace's levels; nothing else of the port is asked by a query.
type listedLevels struct {
	repository.Levels
	rows  []domain.LevelDefinition
	lists int
}

func (l *listedLevels) List(context.Context) ([]domain.LevelDefinition, error) {
	l.lists++
	return l.rows, nil
}

func queryLevelRows() []domain.LevelDefinition {
	rows := domain.SystemLevels()
	return append(rows,
		domain.LevelDefinition{Key: "theme", Shape: domain.ItemTask, Rank: "Z0"},
		domain.LevelDefinition{Key: "feature", Shape: domain.ItemTask, Rank: "a1", HubID: hubID},
		domain.LevelDefinition{Key: "elsewhere", Shape: domain.ItemTask, Rank: "a2", HubID: otherHubID},
	)
}

func keysOf(refs []view.LevelRef) []string {
	keys := make([]string, 0, len(refs))
	for _, ref := range refs {
		keys = append(keys, ref.Key)
	}
	return keys
}

// UC-WRK-47, contract §5: a level leaf is answered with every level of the workspace in rank
// order, a system level as its shape alone; a grouping by level with the levels the collection's
// scope can hold - the workspace's and its hub's own, not another hub's.
func TestAQueryResolvesItsLevelsThroughTheWorkspacesLevels(t *testing.T) {
	store, containerStore, uow := queryFixture()
	levels := &listedLevels{rows: queryLevelRows()}
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	handler.Levels = levels

	_, err := handler.invoke(t.Context(), actorFixture(), usecase.Input{
		"scope_container_id": readCollectionID.String(),
		"filter":             map[string]any{"field": "level", "op": "IN", "value": []any{"feature", "nothing"}},
		"group_by":           map[string]any{"field": "level"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if levels.lists != 1 || len(store.searched) != 1 {
		t.Fatalf("%d reads of the levels, %d queries", levels.lists, len(store.searched))
	}
	spec := store.searched[0].Spec
	if spec.Filter == nil || spec.Filter.Asked == nil {
		t.Fatalf("the level leaf is unanswered: %+v", spec.Filter)
	}
	all := []string{"theme", "task", "feature", "elsewhere", "work_package", "activity"}
	if got := keysOf(spec.Filter.Asked.Levels); !slices.Equal(got, all) {
		t.Errorf("the leaf's levels %v, want %v", got, all)
	}
	if ref, ok := spec.Filter.Asked.Level("feature"); !ok || ref.Stored != "feature" || ref.Shape != domain.ItemTask {
		t.Errorf("feature: %+v", ref)
	}
	if ref, _ := spec.Filter.Asked.Level("task"); ref.Stored != "" {
		t.Errorf("a system level carries a stored key: %+v", ref)
	}
	grouped := []string{"theme", "task", "feature", "work_package", "activity"}
	if got := keysOf(spec.GroupBy.Levels); !slices.Equal(got, grouped) {
		t.Errorf("the grouping's levels %v, want %v", got, grouped)
	}
}

// A query without a level reads no levels; a door without the reader refuses the key rather than
// answering it as nothing.
func TestALevelIsReadOnlyWhenAskedAndRefusedWhereUnwired(t *testing.T) {
	store, containerStore, uow := queryFixture()
	levels := &listedLevels{rows: queryLevelRows()}
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	handler.Levels = levels
	if _, err := handler.invoke(t.Context(), actorFixture(), usecase.Input{
		"scope_container_id": readCollectionID.String(),
		"filter":             map[string]any{"field": "title", "op": "CONTAINS", "value": "milk"},
	}); err != nil {
		t.Fatal(err)
	}
	if levels.lists != 0 {
		t.Errorf("a query without a level read the levels %d times", levels.lists)
	}

	handler.Levels = nil
	_, err := handler.invoke(t.Context(), actorFixture(), usecase.Input{
		"scope_container_id": readCollectionID.String(),
		"filter":             map[string]any{"field": "level", "op": "EQ", "value": "task"},
	})
	if !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("got %v", err)
	}
	var problem *shared.Error
	if !errors.As(err, &problem) || problem.DetailCode != "query.key_not_here" {
		t.Fatalf("got %v", err)
	}
}
