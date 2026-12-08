// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"slices"
	"testing"
)

// D-5: List and Tasks offer every layout and open with the list; Flow keeps opening with the board;
// every preset offered names its rungs' keys, the board's level and the one standing alone.
func TestThePresetsOfferEveryLayoutOnTheirRungs(t *testing.T) {
	bound := NewStructureBound(withTaskHoldingActivities(), withTaskHoldingActivities())
	for _, preset := range BuiltInPresets() {
		offered := preset.Offered(bound)
		views := offered.Values.Views
		switch preset.Key {
		case PresetList, PresetTasks:
			if !slices.Equal(views.Offered, ViewLayouts()) || views.Default != ViewListCollapsed {
				t.Errorf("%s offers %v, opening with %s", preset.Key, views.Offered, views.Default)
			}
		case PresetFlow:
			if views.Default != ViewKanban {
				t.Errorf("Flow opens with %s", views.Default)
			}
		}
		if !IsLadder(offered.Values.Levels) {
			t.Fatalf("%s offers rungs without keys: %+v", preset.Key, offered.Values.Levels)
		}
		boards, alone := 0, 0
		for _, rung := range offered.Values.Levels {
			if rung.Key != SystemLevelKey(rung.Type) || rung.Children == nil {
				t.Errorf("%s: rung %+v", preset.Key, rung)
			}
			if rung.Board {
				boards++
			}
			if rung.Standalone {
				alone++
			}
		}
		if boards != 1 || alone != 1 {
			t.Errorf("%s: %d board levels, %d standing alone", preset.Key, boards, alone)
		}
		if _, err := bound.Validate(offered.Values, nil); err != nil {
			t.Errorf("%s as a ladder is refused: %v", preset.Key, err)
		}
	}
}

// D-5: the rewrite changes exactly the old List and Tasks values; array order counts.
func TestViewsUpgradeChangesExactlyTheOldValues(t *testing.T) {
	cases := []struct {
		name    string
		old     Views
		changed bool
	}{
		{"the old List", Views{Offered: []ViewLayout{ViewListCollapsed}, Default: ViewListCollapsed}, true},
		{"the old Tasks", Views{Offered: []ViewLayout{ViewListCollapsed, ViewListExpanded}, Default: ViewListCollapsed}, true},
		{"the old Tasks reordered", Views{Offered: []ViewLayout{ViewListExpanded, ViewListCollapsed}, Default: ViewListCollapsed}, false},
		{"a value a person chose", Views{Offered: []ViewLayout{ViewListCollapsed, ViewKanban}, Default: ViewKanban}, false},
		{"the old List opening elsewhere", Views{Offered: []ViewLayout{ViewListCollapsed}, Default: ViewListExpanded}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, changed := ViewsUpgrade(tc.old)
			if changed != tc.changed {
				t.Fatalf("changed %v, want %v", changed, tc.changed)
			}
			want := tc.old
			if tc.changed {
				want = Views{Offered: ViewLayouts(), Default: ViewListCollapsed}
			}
			if !slices.Equal(got.Offered, want.Offered) || got.Default != want.Default {
				t.Errorf("upgraded to %+v, want %+v", got, want)
			}
		})
	}
}
