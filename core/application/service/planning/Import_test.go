// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package planning

import (
	"context"
	"strconv"
	"strings"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/planning"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// ladders answers one hierarchy for every collection, and the collection it was asked for.
type ladders struct {
	h     service.Hierarchy
	asked []work.Container
}

func (l *ladders) For(_ context.Context, collection work.Container) (service.Hierarchy, error) {
	l.asked = append(l.asked, collection)
	return l.h, nil
}

func planProfiles() []work.CapabilityProfile {
	return []work.CapabilityProfile{
		{Type: work.ItemTask, AllowedChildTypes: []work.ItemType{work.ItemWorkPackage, work.ItemActivity}, MaxDepth: 3},
		{Type: work.ItemWorkPackage, AllowedChildTypes: []work.ItemType{work.ItemActivity}, MaxDepth: 2},
		{Type: work.ItemActivity, MaxDepth: 1},
	}
}

// systemLadders is a place that names no ladder: the three system levels.
func systemLadders(t *testing.T) *ladders {
	t.Helper()
	h, err := service.NewHierarchy(planProfiles(), planProfiles())
	if err != nil {
		t.Fatal(err)
	}
	return &ladders{h: h}
}

func ownLadders(t *testing.T, rungs ...work.Level) *ladders {
	t.Helper()
	l := systemLadders(t)
	rank := work.NewRankOrder(append(work.SystemLevels(), work.LevelDefinition{Key: "epic", Shape: work.ItemTask, Rank: "Z0"}))
	l.h = l.h.WithLadder(rungs, rank)
	return l
}

// application.md §5: the project file's depth maps to the collection's ladder - each row on the
// first level its parent's level allows under it, the top rows on the first standalone level.
func TestAProjectFileTakesTheCollectionsLadder(t *testing.T) {
	f := newFixture()
	writes := &importing{}
	f.planner.Catalogue = writes
	l := ownLadders(t,
		work.Level{Type: work.ItemTask, Key: "epic", Children: []string{"task"}, Standalone: true},
		work.Level{Type: work.ItemTask, Key: "task", Children: []string{"activity"}, Board: true},
		work.Level{Type: work.ItemActivity, Key: "activity"},
	)
	csv := "ID,Name,Outline Level\n1,Theme,1\n2,Story,2\n3,Step,3\n4,Deeper,4\n"
	cmd := ImportPlanCommand{CollectionID: collection, Format: domain.FormatCSV, Content: []byte(csv)}
	done, err := ImportPlan{Planner: f.planner, Ladders: l}.Execute(context.Background(), actor(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	if done.Tasks != 2 || done.WorkPackages != 0 || done.Activities != 2 || done.Flattened != 1 {
		t.Errorf("counted %+v, want two tasks and two activities, one flattened", done)
	}
	if len(writes.calls) != 4 {
		t.Fatalf("wrote %v", writes.names)
	}
	want := []struct{ shape, level, parent string }{
		{"TASK", "epic", ""}, {"TASK", "task", "1"}, {"ACTIVITY", "activity", "2"}, {"ACTIVITY", "activity", "2"},
	}
	for i, w := range want {
		got := writes.calls[i]
		if got["type"] != w.shape || got["level"] != w.level || (w.parent != "" && got["parent_id"] != created(done, w.parent)) {
			t.Errorf("row %d written %v, want %+v", i+1, got, w)
		}
	}
	if len(l.asked) != 1 || l.asked[0].ID != collection {
		t.Errorf("asked the ladder of %+v, want the collection's", l.asked)
	}
}

// A row deeper than twelve stands beside its parent, flattened, under the parent's own parent.
func TestAProjectFileDeeperThanTwelveIsFlattened(t *testing.T) {
	f := newFixture()
	writes := &importing{}
	f.planner.Catalogue = writes
	l := ownLadders(t, work.Level{Type: work.ItemTask, Key: "task", Standalone: true, Nests: work.MaxLevelNests, Board: true})
	var csv strings.Builder
	csv.WriteString("ID,Name,Outline Level\n")
	for n := 1; n <= 14; n++ {
		csv.WriteString(strconv.Itoa(n) + ",Row," + strconv.Itoa(n) + "\n")
	}
	cmd := ImportPlanCommand{CollectionID: collection, Format: domain.FormatCSV, Content: []byte(csv.String())}
	done, err := ImportPlan{Planner: f.planner, Ladders: l}.Execute(context.Background(), actor(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	if done.Flattened != 2 || done.Tasks != 14 {
		t.Errorf("counted %+v, want rows 13 and 14 flattened", done)
	}
	for _, n := range []int{13, 14} {
		if got := writes.calls[n-1]["parent_id"]; got != created(done, "11") {
			t.Errorf("row %d stands under %v, want row 11", n, got)
		}
	}
}

// importing answers each write as its use case would and keeps them in order, by name.
type importing struct {
	names []string
	calls []usecase.Input
}

func (c *importing) Invoke(_ context.Context, name string, _ appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	c.names, c.calls = append(c.names, name), append(c.calls, in)
	return usecase.Output{"id": "01936f2a-7c1e-7000-8000-0000000009" + pad2(len(c.calls))}, nil
}

func pad2(n int) string {
	s := strconv.Itoa(n)
	if len(s) < 2 {
		s = "0" + s
	}
	return s
}

// UC-PLN-09 checks 4 and 5: a file comes into a collection as entries at its outline's depth -
// a row below an activity flattened onto its parent -, with milestones marked and each
// predecessor a dependency with its timing, every write through its own use case; a dry run
// writes nothing.
func TestAProjectFileComesInThroughTheEntriesOwnUseCases(t *testing.T) {
	f := newFixture()
	writes := &importing{}
	f.planner.Catalogue = writes
	csv := "ID,Name,Start,Finish,Predecessors,Outline Level,Milestone\n" +
		"1,Phase,2026-11-02,2026-11-20,,1,\n" +
		"2,Design,2026-11-02,2026-11-06,,2,\n" +
		"3,Sketch,2026-11-02,2026-11-03,,3,\n" +
		"4,Detail,2026-11-04,2026-11-04,,4,\n" +
		"5,Launch,,2026-11-20,2SS+1d;3,1,yes\n"
	cmd := ImportPlanCommand{CollectionID: collection, Format: domain.FormatCSV, Content: []byte(csv), DryRun: true}
	dry, err := ImportPlan{Planner: f.planner, Ladders: systemLadders(t)}.Execute(context.Background(), actor(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	if len(writes.calls) != 0 || dry.Tasks != 2 || dry.WorkPackages != 1 || dry.Activities != 2 || dry.Flattened != 1 ||
		dry.Dependencies != 2 || dry.Milestones != 1 {
		t.Fatalf("the dry run %+v wrote %v", dry, writes.names)
	}
	if asked := f.gate.asked[len(f.gate.asked)-1]; asked.Permission != service.PermissionWriteItems || asked.TargetID != collection {
		t.Errorf("asked %+v, want WRITE_ITEMS at the collection", asked)
	}
	cmd.DryRun = false
	done, err := ImportPlan{Planner: f.planner, Ladders: systemLadders(t)}.Execute(context.Background(), actor(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		createWorkItemName, createWorkItemName, createWorkItemName, createWorkItemName, createWorkItemName,
		SetEntrySchedulingName, linkEntriesName, SetDependencyTimingName, linkEntriesName,
	}
	if len(writes.names) != len(want) {
		t.Fatalf("wrote %v, want %v", writes.names, want)
	}
	for i, name := range want {
		if writes.names[i] != name {
			t.Fatalf("wrote %v, want %v", writes.names, want)
		}
	}
	design, sketch, detail, launch := writes.calls[1], writes.calls[2], writes.calls[3], writes.calls[4]
	if design["type"] != "WORK_PACKAGE" || sketch["type"] != "ACTIVITY" || detail["type"] != "ACTIVITY" ||
		sketch["parent_id"] != created(done, "2") || detail["parent_id"] != created(done, "2") {
		t.Errorf("the tree: design %v, sketch %v, detail %v", design, sketch, detail)
	}
	if launch["start_at"] != nil || launch["due_date_only"] != true || writes.calls[5]["milestone"] != true {
		t.Errorf("the milestone %v, %v", launch, writes.calls[5])
	}
	if timing := writes.calls[7]; timing["dependency_kind"] != "SS" || timing["lag_days"] != 1 {
		t.Errorf("the timing %v", timing)
	}
	if last := f.audit.entries[len(f.audit.entries)-1]; last.Action != PlanImportedAction {
		t.Errorf("recorded %v, want the import", last.Action)
	}
}

func created(i Imported, key string) string {
	for _, row := range i.Created {
		if row["key"] == key {
			return row["item_id"].(string)
		}
	}
	return ""
}
