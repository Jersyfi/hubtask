// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package cmdb

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/cmdb"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
)

func exportedNames(t *testing.T, out usecase.Output) []string {
	t.Helper()
	var names []string
	for _, row := range out["rows"].([]usecase.Output) {
		names = append(names, row.String("name"))
	}
	slices.Sort(names)
	return names
}

func ciAt(f fixture, n int, at shared.ID, class, name string, stage domain.Stage) shared.ID {
	id := shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8000-%012d", 900000+n))
	f.m.cis[id] = domain.CI{ID: id, HubID: at, Class: class, Name: name, Stage: stage, Status: domain.StatusOK, Version: 1}
	return id
}

// A hub's objects leave as one file: every live one of the hub, the object type and its
// descendants when one is named, the retired and disposed ones only when asked, never a merged
// duplicate; the export is recorded, and a reader without READ at the hub is not told it exists.
func TestAHubsObjectsAreExportedAsTheyAreListed(t *testing.T) {
	f := newFixture()
	survivor := ciAt(f, 1, hub, "server", "web1", domain.StageInUse)
	ciAt(f, 2, hub, "network_device", "switch1", domain.StageInUse)
	ciAt(f, 3, hub, "server", "old1", domain.StageRetired)
	ciAt(f, 4, hub, "server", "gone1", domain.StageDisposed)
	merged := ciAt(f, 5, hub, "server", "web1-dup", domain.StageInUse)
	dup := f.m.cis[merged]
	dup.MergedInto, dup.Status = survivor, domain.StatusMerged
	f.m.cis[merged] = dup
	ciAt(f, 6, private, "server", "secret1", domain.StageInUse)
	export := ExportCis{f.inv}.Descriptor()

	all, err := call(t, export, as(anna), usecase.Input{"hub_id": hub.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := exportedNames(t, all); !slices.Equal(got, []string{"switch1", "web1"}) || all.Int("count") != 2 || all["truncated"] != false {
		t.Errorf("exported %v (count %d, truncated %v), want the hub's two live objects", got, all.Int("count"), all["truncated"])
	}
	narrowed, err := call(t, export, as(anna), usecase.Input{"hub_id": hub.String(), "class_key": "computer", "include_retired": true})
	if err != nil {
		t.Fatal(err)
	}
	if got := exportedNames(t, narrowed); !slices.Equal(got, []string{"gone1", "old1", "web1"}) {
		t.Errorf("exported %v, want the computers with the retired and disposed ones", got)
	}
	if _, err := call(t, export, as(anna), usecase.Input{"hub_id": hub.String(), "class_key": "spaceship"}); code(err) != "cmdb.class_unknown" {
		t.Errorf("an unknown object type answered %v", err)
	}
	entries := f.inv.Audit.(*trail).entries
	if len(entries) != 2 || entries[0].Action != CIsExportedAction || entries[0].TargetID != hub || entries[0].TargetType != containerTarget {
		t.Fatalf("the audit entries = %+v, want one export of the hub per file", entries)
	}

	if _, err := call(t, export, as(bert), usecase.Input{"hub_id": private.String()}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("Bert exported the private hub's objects: %v", err)
	}
	if len(f.inv.Audit.(*trail).entries) != 2 {
		t.Error("a refused export was recorded as an export")
	}
}

// An export stops at max_export_rows and says so.
func TestAnExportPastTheCapIsCutAndSaysSo(t *testing.T) {
	f := newFixture()
	for n := range view.MaxExportRows + 1 {
		ciAt(f, n, hub, "server", fmt.Sprintf("web%d", n), domain.StageInUse)
	}
	out, err := call(t, ExportCis{f.inv}.Descriptor(), as(anna), usecase.Input{"hub_id": hub.String()})
	if err != nil {
		t.Fatal(err)
	}
	if out.Int("count") != view.MaxExportRows || len(out["rows"].([]usecase.Output)) != view.MaxExportRows || out["truncated"] != true {
		t.Errorf("count %d, truncated %v, want the cap and true", out.Int("count"), out["truncated"])
	}
}
