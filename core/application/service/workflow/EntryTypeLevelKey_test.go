// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package workflow_test

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/workflow"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// levelKeys is the workspace's levels as a type's create reads them.
type levelKeys struct {
	levels map[string]work.LevelDefinition
	locked int
}

func (l *levelKeys) LockVocabulary(context.Context) error { l.locked++; return nil }

func (l *levelKeys) KeyTaken(_ context.Context, key string) (bool, error) {
	_, taken := l.levels[key]
	return taken, nil
}

func (l *levelKeys) Find(_ context.Context, key string) (work.LevelDefinition, error) {
	level, found := l.levels[key]
	if !found {
		return work.LevelDefinition{}, shared.ErrNotFound.WithDetail("levels.not_found")
	}
	return level, nil
}

// UC-WRK-47, UC-FLW-01 check 1 at the server (contract §2, §3.2): a type's key is never a level's, and a type sits
// on one level of its own shape, of the workspace or of its own hub, or on every level of it.
func TestATypeSitsOnALevelOfItsShapeAndNeverTakesALevelsKey(t *testing.T) {
	otherHub := shared.MustParseID("018f0000-0000-7000-8000-00000000a0b1")
	for _, tc := range []struct {
		name, key, levelKey string
		level               work.ItemType
		want                string
	}{
		{"a type on every level of its shape", "bug", "", work.ItemTask, ""},
		{"a type on an epic level of its shape", "bug", "epic", work.ItemTask, ""},
		{"a key a level holds", "epic", "", work.ItemTask, "entry_types.key_taken"},
		{"a level of another shape", "check", "epic", work.ItemActivity, "entry_types.level_key_shape"},
		{"a level nobody made", "bug", "saga", work.ItemTask, "levels.unknown"},
		{"another hub's level", "bug", "theme", work.ItemTask, "levels.unknown"},
		{"a system level's key", "bug", "task", work.ItemTask, "levels.unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture()
			keys := &levelKeys{levels: map[string]work.LevelDefinition{
				"epic":  {Key: "epic", Shape: work.ItemTask},
				"theme": {Key: "theme", Shape: work.ItemTask, HubID: otherHub},
			}}
			f.registry.Levels = keys
			created, err := workflow.CreateEntryType{Registry: f.registry}.Execute(context.Background(), actor(),
				workflow.CreateEntryTypeCommand{
					Key: tc.key, Level: tc.level, Name: "x", Icon: "bug", ColorToken: "red", LevelKey: tc.levelKey,
					Behaviours: work.EntryBehaviours{Completable: true},
				})
			if got := detail(err); got != tc.want {
				t.Fatalf("refused %q (%v), want %q", got, err, tc.want)
			}
			if tc.want != "" {
				return
			}
			if created.LevelKey != tc.levelKey || f.types.rows[tc.key].LevelKey != tc.levelKey {
				t.Errorf("stored level_key %q, want %q", f.types.rows[tc.key].LevelKey, tc.levelKey)
			}
			if out := workflow.EntryTypeOutput(created); tc.levelKey != "" && out["level_key"] != tc.levelKey {
				t.Errorf("answered level_key %v", out["level_key"])
			}
			if keys.locked != 1 {
				t.Errorf("the vocabulary lock was taken %d times", keys.locked)
			}
		})
	}
}
