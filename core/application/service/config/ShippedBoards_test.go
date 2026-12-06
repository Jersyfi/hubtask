// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import "testing"

// Scrum's *Board by epic* and scaled agile's *Programme board by feature* (#s5, UC-WRK-49 check 8)
// lane by the level above and column by status: `grouping.field` is a board's columns, `lanes_by`
// its lanes. Columns by the epic showed no state, and no card stood in one.
func TestTheMethodBoardsLaneByTheLevelAboveAndColumnByStatus(t *testing.T) {
	templates, err := newestBundled()
	if err != nil {
		t.Fatalf("reading the shipped templates: %v", err)
	}
	want := map[string]map[string]string{
		"scrum_team":   {"board_by_epic": "ancestor.epics"},
		"scaled_agile": {"programme_board": "ancestor.features"},
	}
	seen := 0
	for _, template := range templates {
		for key, lanes := range want[template.Key] {
			view, held := template.Hub[sectionViews][key]
			if !held {
				t.Errorf("%s brings no view %s", template.Key, key)
				continue
			}
			seen++
			grouping, _ := view["grouping"].(map[string]any)
			if text(grouping["field"]) != "status" || text(grouping["lanes_by"]) != lanes {
				t.Errorf("%s's %s groups %v, want the columns status and the lanes %s", template.Key, key, grouping, lanes)
			}
		}
	}
	if seen != 2 {
		t.Errorf("%d of the two boards found", seen)
	}
}
