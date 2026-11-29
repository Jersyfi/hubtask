// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"maps"
	"slices"
	"testing"

	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
)

// The gate locates a module's own object only by the map the composition root wires: a field it
// declares and the root leaves out would let an operation naming only that object pass as the
// workspace's (T-35).
func TestTheGateResolvesEveryObjectItDeclares(t *testing.T) {
	wired := slices.Collect(maps.Keys(moduleObjects(nil)))
	declared := settingservice.GateObjectFields()
	slices.Sort(wired)
	slices.Sort(declared)
	if !slices.Equal(wired, declared) {
		t.Fatalf("wired %v, declared %v", wired, declared)
	}
}

// A restore or a history the gate cannot find in the trash is refused where its option is asked,
// and judged at the workspace where only its product is.
func TestTheGateFindsEveryTrashedObjectItDeclares(t *testing.T) {
	wired := slices.Collect(maps.Keys(trashedObjects()))
	declared := settingservice.GateTrashFields()
	slices.Sort(wired)
	slices.Sort(declared)
	if !slices.Equal(wired, declared) {
		t.Fatalf("wired %v, declared %v", wired, declared)
	}
}
