// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package catalogue_test

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/application/catalogue"
	"github.com/Jersyfi/hubtask/core/application/usecase"
)

// An object's history is refused where its product or option is off exactly as the object's read
// is: the module gate decides by the entry's Module and Option, so each history carries its read's.
func TestEachHistoryIsGatedAsItsObjectsRead(t *testing.T) {
	byName := map[string]usecase.Descriptor{}
	for _, d := range catalogue.Descriptors() {
		byName[d.Name] = d
	}
	for history, read := range map[string]string{
		"ListGoalHistory": "ReadGoal", "ListDashboardHistory": "ReadDashboard",
		"ListSprintHistory": "ReadSprint", "ListReleaseHistory": "ReadRelease",
		"ListTimeRecordHistory": "ListTimeRecords", "ListPostHistory": "ReadPost",
	} {
		h, held := byName[history]
		r, readHeld := byName[read]
		if !held || !readHeld {
			t.Errorf("%s or %s is not in the catalogue", history, read)
			continue
		}
		if h.Module == "" || h.Module != r.Module || h.Option != r.Option {
			t.Errorf("%s is gated by %q/%v, its read %s by %q/%v", history, h.Module, h.Option, read, r.Module, r.Option)
		}
	}
}
