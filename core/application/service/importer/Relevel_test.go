// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package importer_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/archive"
	"github.com/Jersyfi/hubtask/core/application/service/importer"
	domain "github.com/Jersyfi/hubtask/core/domain/model/importer"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

func relevelRank() work.RankOrder {
	return work.NewRankOrder(append(work.SystemLevels(),
		work.LevelDefinition{Key: "epic", Shape: work.ItemTask, Rank: "Z0"}))
}

func ladderOf(t *testing.T, rungs ...work.Level) service.Hierarchy {
	t.Helper()
	profiles := []work.CapabilityProfile{
		{Type: work.ItemTask, AllowedChildTypes: []work.ItemType{work.ItemWorkPackage, work.ItemActivity}, MaxDepth: 3},
		{Type: work.ItemWorkPackage, AllowedChildTypes: []work.ItemType{work.ItemActivity}, MaxDepth: 2},
		{Type: work.ItemActivity, MaxDepth: 1},
	}
	h, err := service.NewHierarchy(profiles, profiles)
	if err != nil {
		t.Fatal(err)
	}
	return h.WithLadder(rungs, relevelRank())
}

func entryID(n int) string { return fmt.Sprintf("0192f000-0000-7000-8000-%012d", n) }

// entryRecord is an entry as a converter writes it: the parent's path and depth before its own.
func entryRecord(n int, collection string, parent map[string]any, shape work.ItemType, level string) archive.Record {
	id := entryID(n)
	data := map[string]any{"id": id, "collection_id": collection, "type": string(shape), "level": nil,
		"parent_id": nil, "path": "/" + id + "/", "depth": 1, "part_of_id": nil}
	if level != "" {
		data["level"] = level
	}
	if parent != nil {
		data["parent_id"], data["path"], data["depth"] = parent["id"], parent["path"].(string)+id+"/", parent["depth"].(int)+1
	}
	return archive.Record{ID: id, Data: data}
}

func onlyLadder(h service.Hierarchy) func(string) (service.Hierarchy, error) {
	return func(string) (service.Hierarchy, error) { return h, nil }
}

// application.md §5: a row deeper than twelve stands beside its parent under the parent's own
// parent - at the twelfth step - on the default level there, and the report names it.
func TestAnImportOfRowsDeeperThanTwelveIsRelevelled(t *testing.T) {
	ladder := ladderOf(t,
		work.Level{Type: work.ItemTask, Key: "task", Children: []string{"activity"}, Standalone: true, Nests: work.MaxLevelNests, Board: true},
		work.Level{Type: work.ItemActivity, Key: "activity"},
	)
	collection := entryID(999)
	var records []archive.Record
	rows := map[string]int{}
	var parent map[string]any
	for n := 1; n <= 14; n++ {
		record := entryRecord(n, collection, parent, work.ItemTask, "")
		records = append(records, record)
		rows[record.ID] = n
		parent = record.Data
	}

	refused, dropped, err := importer.Relevel(records, rows, onlyLadder(ladder))
	if err != nil {
		t.Fatal(err)
	}
	if len(dropped) != 0 {
		t.Errorf("dropped %v, want nothing", dropped)
	}
	twelfth := records[10].Data
	for _, n := range []int{13, 14} {
		row := records[n-1].Data
		if row["parent_id"] != twelfth["id"] || !strings.HasPrefix(row["path"].(string), twelfth["path"].(string)) ||
			row["depth"] != twelfth["depth"].(int)+1 || row["depth"] != service.MaxDepth {
			t.Errorf("row %d stands under %v at %v depth %v, want under row 11", n, row["parent_id"], row["path"], row["depth"])
		}
	}
	if records[11].Data["parent_id"] != records[10].Data["id"] {
		t.Errorf("row 12 moved to %v, want it where it stood", records[11].Data["parent_id"])
	}
	if len(refused) != 2 || refused[0].Row != 13 || refused[1].Row != 14 ||
		refused[0].Code != domain.CodeRowRelevelled || len(refused[0].Fields) != 1 || refused[0].Fields[0] != "task" {
		t.Errorf("the report names %+v, want rows 13 and 14 on the task", refused)
	}
}

// application.md §5: a row on a level the ladder leaves out takes the default level, named.
func TestARowOnALevelOutsideTheLadderTakesTheDefault(t *testing.T) {
	ladder := ladderOf(t,
		work.Level{Type: work.ItemTask, Key: "task", Children: []string{"activity"}, Standalone: true, Board: true},
		work.Level{Type: work.ItemActivity, Key: "activity"},
	)
	collection := entryID(999)
	root := entryRecord(1, collection, nil, work.ItemTask, "epic")
	child := entryRecord(2, collection, root.Data, work.ItemWorkPackage, "")
	child.Data["entry_type"] = "phase"
	records := []archive.Record{root, child}

	refused, dropped, err := importer.Relevel(records, map[string]int{root.ID: 1, child.ID: 2}, onlyLadder(ladder))
	if err != nil || len(dropped) != 0 {
		t.Fatalf("dropped %v: %v", dropped, err)
	}
	if root.Data["level"] != nil || root.Data["type"] != "TASK" {
		t.Errorf("the root stands on %v as %v, want the system task", root.Data["level"], root.Data["type"])
	}
	if child.Data["type"] != "ACTIVITY" || child.Data["parent_id"] != root.ID || child.Data["entry_type"] != nil {
		t.Errorf("the work package stands as %v under %v typed %v, want the activity the ladder offers there with its own type", child.Data["type"], child.Data["parent_id"], child.Data["entry_type"])
	}
	if len(refused) != 2 || refused[0].Code != domain.CodeRowRelevelled || refused[1].Fields[0] != "activity" {
		t.Errorf("the report names %+v", refused)
	}
}

// application.md §2.4: the import's re-levelling checks the rank both ways - a parent in another
// place that lands on the level of its part refuses the part; a part re-levelled below its parent
// keeps it.
func TestARelevelledRowKeepsTheRankBothWays(t *testing.T) {
	plain := ladderOf(t,
		work.Level{Type: work.ItemTask, Key: "task", Standalone: true, Board: true},
	)
	withEpic := ladderOf(t,
		work.Level{Type: work.ItemTask, Key: "epic", Children: []string{"task"}, Standalone: true},
		work.Level{Type: work.ItemTask, Key: "task", Standalone: true, Board: true},
	)
	plans, teams := entryID(901), entryID(902)
	ladders := func(collection string) (service.Hierarchy, error) {
		if collection == plans {
			return plain, nil
		}
		return withEpic, nil
	}
	t.Run("the parent falls to the part's level", func(t *testing.T) {
		epic := entryRecord(1, plans, nil, work.ItemTask, "epic")
		part := entryRecord(2, teams, nil, work.ItemTask, "")
		part.Data["part_of_id"] = epic.ID
		refused, dropped, err := importer.Relevel([]archive.Record{epic, part}, map[string]int{epic.ID: 1, part.ID: 2}, ladders)
		if err != nil {
			t.Fatal(err)
		}
		if !dropped[part.ID] || dropped[epic.ID] {
			t.Errorf("dropped %v, want the part alone", dropped)
		}
		var named bool
		for _, refusal := range refused {
			named = named || (refusal.Row == 2 && refusal.Code == domain.CodeRowLevelRefused)
		}
		if !named {
			t.Errorf("the report names %+v, want row 2 refused", refused)
		}
	})
	t.Run("the part falls below its parent", func(t *testing.T) {
		epic := entryRecord(1, teams, nil, work.ItemTask, "epic")
		part := entryRecord(2, plans, nil, work.ItemTask, "story")
		part.Data["part_of_id"] = epic.ID
		refused, dropped, err := importer.Relevel([]archive.Record{epic, part}, map[string]int{epic.ID: 1, part.ID: 2}, ladders)
		if err != nil || len(dropped) != 0 {
			t.Fatalf("dropped %v: %v", dropped, err)
		}
		if part.Data["part_of_id"] != epic.ID || len(refused) != 1 || refused[0].Row != 2 {
			t.Errorf("part of %v, report %+v, want the part re-levelled under its epic", part.Data["part_of_id"], refused)
		}
	})
}
