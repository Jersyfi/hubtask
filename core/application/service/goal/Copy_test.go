// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package goal

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// A goal's copy is a new goal beside it, the copier's: its key results come along with fresh
// identifiers and back at their start, its check-ins and linked entries stay with the original
// (contract §8); the copy tells the devices and leaves an audit entry naming its source.
func TestAGoalIsCopiedWithItsKeyResultsAndWithoutItsCheckIns(t *testing.T) {
	s, store, _, _ := newSteward(t)
	log := &changes{}
	s.Changes, s.HLC = log, stamps{}
	p := period(t, s)
	parent := ok(t, CreateGoal{s}.Descriptor(), ben, usecase.Input{"period_id": p, "hub_id": hubA.String(), "title": "Win"})
	source := ok(t, CreateGoal{s}.Descriptor(), ben, usecase.Input{
		"period_id": p, "hub_id": hubA.String(), "parent_id": parent.String("id"), "title": "Grow",
		"description": "Why", "key_results": []any{map[string]any{"title": "Revenue", "kind": "NUMBER", "start": 2.0, "target": 10.0}},
	})
	result := source["key_results"].([]usecase.Output)[0].String("id")
	ok(t, CheckInGoal{s}.Descriptor(), ben, usecase.Input{
		"goal_id": source.String("id"), "status": "AT_RISK", "confidence": 4,
		"values": []any{map[string]any{"key_result_id": result, "value": 6.0}},
	})
	ok(t, LinkGoalEntries{s}.Descriptor(), ben, usecase.Input{"goal_id": source.String("id"), "entry_ids": []any{entry1.String()}})

	copied := ok(t, CopyGoal{s}.Descriptor(), ana, usecase.Input{"goal_id": source.String("id")})
	id := copied.String("id")
	if id == source.String("id") || copied.String("title") != "Grow" || copied.String("description") != "Why" ||
		copied.String("hub_id") != hubA.String() || copied.String("parent_id") != parent.String("id") ||
		copied.String("period_id") != p || copied.String("owner_id") != ana.String() || copied.String("status") != "NONE" {
		t.Fatalf("copy = %v", copied)
	}
	results := copied["key_results"].([]usecase.Output)
	if len(results) != 1 || results[0].String("id") == result || results[0].String("title") != "Revenue" {
		t.Fatalf("the copy's key results = %v", results)
	}
	kept := store.goals[shared.MustParseID(id)].KeyResults[0]
	if kept.Current != 2 || kept.Start != 2 || kept.Target != 10 {
		t.Errorf("the copied key result = %+v, want it back at its start", kept)
	}
	read := ok(t, ReadGoal{s}.Descriptor(), ana, usecase.Input{"goal_id": id})
	if len(read["check_ins"].([]usecase.Output)) != 0 || len(read["linked_entries"].([]usecase.Output)) != 0 {
		t.Errorf("the copy carries check-ins %v or entries %v", read["check_ins"], read["linked_entries"])
	}
	last := log.recorded[len(log.recorded)-1]
	if last.Entity != GoalEntity || last.Op != "UPSERT" || last.EntityID.String() != id {
		t.Errorf("the last change = %+v, want the copy's upsert", last)
	}
	entries := s.Audit.(*sink).entries
	a := entries[len(entries)-1]
	from, _ := a.Changes["source"].(map[string]any)
	if a.Action != GoalCopiedAction || a.TargetID.String() != id || from["to"] != source.String("id") {
		t.Errorf("the audit entry = %+v", a)
	}

	bare := ok(t, CopyGoal{s}.Descriptor(), ana, usecase.Input{
		"goal_id": source.String("id"), "title": "Grow again", "with_key_results": false,
	})
	if bare.String("title") != "Grow again" || len(bare["key_results"].([]usecase.Output)) != 0 {
		t.Errorf("a copy without key results = %v", bare)
	}
}

// A copy needs the original's read and what a new goal needs: an open period and room under the
// ceiling.
func TestACopyIsRefusedWhereTheGoalOrANewGoalWouldBe(t *testing.T) {
	s, store, _, _ := newSteward(t)
	p := period(t, s)
	hidden := ok(t, CreateGoal{s}.Descriptor(), ana, usecase.Input{"period_id": p, "hub_id": secret.String(), "title": "Hidden"})
	before := len(store.goals)
	if _, err := call(t, CopyGoal{s}.Descriptor(), ben, usecase.Input{"goal_id": hidden.String("id")}); code(err) != "goals.not_found" {
		t.Errorf("Ben copied a goal of the secret hub: %v", err)
	}
	if _, err := call(t, CopyGoal{s}.Descriptor(), ana, usecase.Input{"goal_id": hidden.String("id"), "period_id": shared.MustParseID("01936f2a-7c1e-7000-8000-0000000009ff").String()}); code(err) != "goal_periods.not_found" {
		t.Errorf("a copy into no period: %v", err)
	}
	if len(store.goals) != before {
		t.Errorf("a refused copy wrote a goal: %d goals, want %d", len(store.goals), before)
	}
	fill(t, store, p, maxGoals)
	if _, err := call(t, CopyGoal{s}.Descriptor(), ana, usecase.Input{"goal_id": hidden.String("id")}); code(err) != "goals.limit" {
		t.Errorf("a copy past the ceiling: %v", err)
	}
}
