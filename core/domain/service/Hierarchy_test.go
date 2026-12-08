// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package service

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// someTime is any moment; these tests care that a timestamp is set, never what it says.
var someTime = time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)

var (
	hierarchyTask     = shared.MustParseID("0192f000-0000-7000-8000-000000000101")
	hierarchyPackage  = shared.MustParseID("0192f000-0000-7000-8000-000000000102")
	hierarchyActivity = shared.MustParseID("0192f000-0000-7000-8000-000000000103")
)

// systemProfiles is the matrix of domain-model.md §2, as db/migrations/0002 and 0185 seed it.
// The capabilities are left out: this service asks only about children and depth.
func systemProfiles() []work.CapabilityProfile {
	return []work.CapabilityProfile{
		{Type: work.ItemTask, AllowedChildTypes: []work.ItemType{work.ItemWorkPackage, work.ItemActivity}, MaxDepth: 3},
		{Type: work.ItemWorkPackage, AllowedChildTypes: []work.ItemType{work.ItemActivity}, MaxDepth: 2},
		{Type: work.ItemActivity, MaxDepth: 1},
	}
}

// hierarchyOf builds a hierarchy from one set, used as both the profiles in force and the system
// topology - the case of a tenant that has narrowed nothing. Where the two differ, the tests say
// so explicitly.
func hierarchyOf(t *testing.T, profiles []work.CapabilityProfile) Hierarchy {
	t.Helper()

	h, err := NewHierarchy(profiles, profiles)
	if err != nil {
		t.Fatalf("the profiles are not usable: %v", err)
	}
	return h
}

func itemAt(id shared.ID, itemType work.ItemType, path string, depth int) *work.WorkItem {
	return &work.WorkItem{ID: id, Type: itemType, Path: path, Depth: depth}
}

func taskItem() *work.WorkItem {
	return itemAt(hierarchyTask, work.ItemTask, work.RootPath(hierarchyTask), 1)
}

func packageItem() *work.WorkItem {
	return itemAt(hierarchyPackage, work.ItemWorkPackage,
		taskItem().ChildPath(hierarchyPackage), 2)
}

// The placement rule read forwards on the system levels: the four permitted placements all
// succeed, and each lands at the depth and on the path the level implies.
func TestTheFourPermittedPlacementsSucceed(t *testing.T) {
	h := hierarchyOf(t, systemProfiles())

	cases := []struct {
		name      string
		parent    *work.WorkItem
		childType work.ItemType
		newID     shared.ID
		wantDepth int
		wantPath  string
	}{
		{
			name: "a task under a collection", parent: nil, childType: work.ItemTask,
			newID: hierarchyTask, wantDepth: 1,
			wantPath: "/" + hierarchyTask.String() + "/",
		},
		{
			name: "a work package under a task", parent: taskItem(), childType: work.ItemWorkPackage,
			newID: hierarchyPackage, wantDepth: 2,
			wantPath: "/" + hierarchyTask.String() + "/" + hierarchyPackage.String() + "/",
		},
		{
			name: "an activity under a work package", parent: packageItem(), childType: work.ItemActivity,
			newID: hierarchyActivity, wantDepth: 3,
			wantPath: "/" + hierarchyTask.String() + "/" + hierarchyPackage.String() + "/" +
				hierarchyActivity.String() + "/",
		},
		{
			// Beside the work packages, not instead of them (domain-model.md §2, ADR-0087 §3).
			name: "an activity directly under a task", parent: taskItem(), childType: work.ItemActivity,
			newID: hierarchyActivity, wantDepth: 2,
			wantPath: "/" + hierarchyTask.String() + "/" + hierarchyActivity.String() + "/",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			placement, _, err := h.PlaceOn(c.parent, "", c.childType, 0)
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if placement.Depth != c.wantDepth {
				t.Errorf("depth = %d, want %d", placement.Depth, c.wantDepth)
			}
			if got := placement.PathOf(c.newID); got != c.wantPath {
				t.Errorf("path = %q, want %q", got, c.wantPath)
			}
			if c.parent == nil && !placement.ParentID.IsZero() {
				t.Errorf("parent = %q, want none", placement.ParentID)
			}
			if c.parent != nil && placement.ParentID != c.parent.ID {
				t.Errorf("parent = %q, want %q", placement.ParentID, c.parent.ID)
			}
		})
	}
}

// The placement rule read backwards: every forbidden placement is refused, and each with the code
// that says which of the reasons it was. Never silently ignored, and never the same answer for
// three different problems - the fix differs per reason. An entry under an entry of its own level
// is the nesting the level does not allow (L-5), the system levels nesting none.
// UC-WRK-06 check 3: a move inside or out is refused where the ladder does not permit the level.
func TestEveryForbiddenPlacementIsRefusedWithItsOwnReason(t *testing.T) {
	h := hierarchyOf(t, systemProfiles())

	cases := []struct {
		name       string
		parent     *work.WorkItem
		childType  work.ItemType
		level      string
		wantDetail string
		wantIs     error
	}{
		{
			name: "a work package under a work package", parent: packageItem(), childType: work.ItemWorkPackage,
			level: "work_package", wantDetail: "items.nesting_too_deep", wantIs: shared.ErrValidation,
		},
		{
			name: "a task under a task", parent: taskItem(), childType: work.ItemTask,
			level: "task", wantDetail: "items.nesting_too_deep", wantIs: shared.ErrValidation,
		},
		{
			name:       "an activity under an activity, which ends the hierarchy",
			parent:     itemAt(hierarchyActivity, work.ItemActivity, work.RootPath(hierarchyActivity), 3),
			childType:  work.ItemActivity,
			level:      "activity",
			wantDetail: "items.nesting_too_deep", wantIs: shared.ErrValidation,
		},
		{
			name:       "a work package under an activity",
			parent:     itemAt(hierarchyActivity, work.ItemActivity, work.RootPath(hierarchyActivity), 3),
			childType:  work.ItemWorkPackage,
			level:      "work_package",
			wantDetail: "items.parent_type_invalid", wantIs: shared.ErrValidation,
		},
		{
			name:   "a work package with no parent item at all",
			parent: nil, childType: work.ItemWorkPackage, level: "work_package",
			wantDetail: "items.parent_item_required", wantIs: shared.ErrValidation,
		},
		{
			name:   "an activity with no parent item at all",
			parent: nil, childType: work.ItemActivity, level: "activity",
			wantDetail: "items.parent_item_required", wantIs: shared.ErrValidation,
		},
		{
			name:   "a type this installation has no profile for",
			parent: taskItem(), childType: work.ItemType("MILESTONE"),
			wantDetail: "items.type_unsupported", wantIs: shared.ErrValidation,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			placement, _, err := h.PlaceOn(c.parent, c.level, c.childType, 0)
			if err == nil {
				t.Fatalf("no error, and the placement was accepted: %+v", placement)
			}
			if !errors.Is(err, c.wantIs) {
				t.Errorf("error = %v, want %v", err, c.wantIs)
			}
			if got := shared.AsError(err).DetailCode; got != c.wantDetail {
				t.Errorf("detail code = %s, want %s", got, c.wantDetail)
			}
		})
	}
}

// The depth is bounded twice: a level nests in itself only as far as its rung allows (L-5) - a
// profile widened to accept its own type no longer makes a chain -, and no entry stands deeper
// than MaxDepth, whatever the ladder (L-3).
// UC-WRK-03 check 2.
// UC-WRK-06 check 3: the depth bound refuses with items.depth_exceeded.
func TestTheDepthBudgetCatchesWhatThePermittedChildrenCannot(t *testing.T) {
	selfNesting := []work.CapabilityProfile{
		{
			Type:              work.ItemTask,
			AllowedChildTypes: []work.ItemType{work.ItemTask, work.ItemWorkPackage},
			MaxDepth:          3,
		},
		{Type: work.ItemWorkPackage, AllowedChildTypes: []work.ItemType{work.ItemActivity}, MaxDepth: 2},
		{Type: work.ItemActivity, MaxDepth: 1},
	}
	h := hierarchyOf(t, selfNesting)

	_, _, err := h.PlaceOn(taskItem(), "task", work.ItemTask, 0)
	if got := shared.AsError(err).DetailCode; got != "items.nesting_too_deep" {
		t.Fatalf("detail code = %v, want items.nesting_too_deep", err)
	}
	if _, _, err := h.PlaceOn(taskItem(), "", work.ItemWorkPackage, 0); err != nil {
		t.Errorf("a work package under a task was refused: %v", err)
	}

	deepest := itemAt(hierarchyPackage, work.ItemWorkPackage, taskItem().ChildPath(hierarchyPackage), MaxDepth)
	_, _, err = h.PlaceOn(deepest, "", work.ItemActivity, 0)
	if got := shared.AsError(err).DetailCode; got != "items.depth_exceeded" {
		t.Fatalf("detail code = %v, want items.depth_exceeded", err)
	}
	// The refusal has to say what the limit was, or a client can only guess how far to climb.
	if params := shared.AsError(err).Params; params["maximum"] != strconv.Itoa(MaxDepth) {
		t.Errorf("maximum = %q, want %d", params["maximum"], MaxDepth)
	}
	// One level up the same placement still works: the bound refuses the level too far, not the
	// level below.
	deepest.Depth = MaxDepth - 1
	if _, _, err := h.PlaceOn(deepest, "", work.ItemActivity, 0); err != nil {
		t.Errorf("an activity at the deepest depth was refused: %v", err)
	}
}

// A trashed or archived parent is a conflict, not a validation error: the request is well formed
// and the state is what makes it impossible (I-W4).
func TestAParentThatIsNotAcceptingWorkIsAConflict(t *testing.T) {
	h := hierarchyOf(t, systemProfiles())
	cases := []struct {
		name       string
		adjust     func(*work.WorkItem)
		wantDetail string
	}{
		{"trashed", func(i *work.WorkItem) { i.DeletedAt = &someTime }, "items.parent_trashed"},
		{"archived", func(i *work.WorkItem) { i.ArchivedAt = &someTime }, "items.parent_archived"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Both kinds a task holds meet the same answer.
			for _, childType := range []work.ItemType{work.ItemWorkPackage, work.ItemActivity} {
				parent := taskItem()
				c.adjust(parent)

				_, _, err := h.PlaceOn(parent, "", childType, 0)
				if !errors.Is(err, shared.ErrConflict) {
					t.Fatalf("%s: error = %v, want a conflict", childType, err)
				}
				if got := shared.AsError(err).DetailCode; got != c.wantDetail {
					t.Errorf("%s: detail code = %s, want %s", childType, got, c.wantDetail)
				}
			}
		})
	}
}

// Which system levels stand alone is derived from the set, never named here: a type no profile
// accepts as a child stands alone, and a profile that accepts the task takes that from it. A
// level above the task is an own level of the ladder (TestALadderDecidesWhereAnEntryStands).
func TestTheRootTypesAreDerivedFromTheProfilesRatherThanNamed(t *testing.T) {
	h := hierarchyOf(t, systemProfiles())

	if !h.StandsAlone(work.ItemTask) {
		t.Error("a task does not stand alone, though nothing accepts it as a child")
	}
	for _, itemType := range []work.ItemType{work.ItemWorkPackage, work.ItemActivity} {
		if h.StandsAlone(itemType) {
			t.Errorf("%s stands alone, though something accepts it as a child", itemType)
		}
	}

	withEpic := append(systemProfiles(), work.CapabilityProfile{
		Type:              work.ItemType("EPIC"),
		AllowedChildTypes: []work.ItemType{work.ItemTask},
		MaxDepth:          4,
	})
	if hierarchyOf(t, withEpic).StandsAlone(work.ItemTask) {
		t.Error("a task still stands alone although an epic accepts it")
	}
}

// A set in which everything is somebody's child has no root, so nothing could ever be created.
// That is a misconfigured installation, and it is one error at startup rather than a puzzle at
// every create.
func TestAProfileSetWithoutARootIsRefused(t *testing.T) {
	circular := []work.CapabilityProfile{
		{Type: work.ItemTask, AllowedChildTypes: []work.ItemType{work.ItemWorkPackage}, MaxDepth: 3},
		{Type: work.ItemWorkPackage, AllowedChildTypes: []work.ItemType{work.ItemTask}, MaxDepth: 2},
	}
	if _, err := NewHierarchy(circular, circular); !errors.Is(err, shared.ErrInternal) {
		t.Fatalf("error = %v, want an internal defect", err)
	}

	duplicated := []work.CapabilityProfile{
		{Type: work.ItemTask, MaxDepth: 3},
		{Type: work.ItemTask, MaxDepth: 2},
	}
	if _, err := NewHierarchy(duplicated, systemProfiles()); !errors.Is(err, shared.ErrInternal) {
		t.Errorf("a duplicated profile was accepted: %v", err)
	}

	// No profiles at all is not a broken set - it is an installation whose migrations have not
	// run, and every placement then refuses with the type it was asked about.
	empty, err := NewHierarchy(nil, nil)
	if err != nil {
		t.Fatalf("an empty set was refused: %v", err)
	}
	if _, _, err := empty.PlaceOn(nil, "", work.ItemTask, 0); shared.AsError(err).DetailCode != "items.type_unsupported" {
		t.Errorf("error = %v, want items.type_unsupported", err)
	}
}

// A tenant may narrow a profile and may never widen one, and the two are easier to confuse than
// they look. Taking away a task's permitted children leaves nothing in that tenant's own set
// accepting a work package - and read off that set alone, "a type nothing accepts is a root"
// makes the work package a top level type it was never allowed to be. A narrowing that widens is
// not a narrowing (domain-model.md §2).
//
// That is why the topology comes from the system defaults: they bound what narrowing can do.
func TestANarrowedProfileCannotPromoteATypeToTheTopLevel(t *testing.T) {
	narrowed := []work.CapabilityProfile{
		// The tenant has taken the task's children away, and its depth with them.
		{Type: work.ItemTask, MaxDepth: 1},
		{Type: work.ItemWorkPackage, AllowedChildTypes: []work.ItemType{work.ItemActivity}, MaxDepth: 2},
		{Type: work.ItemActivity, MaxDepth: 1},
	}

	h, err := NewHierarchy(narrowed, systemProfiles())
	if err != nil {
		t.Fatalf("the narrowed set is not usable: %v", err)
	}

	if h.StandsAlone(work.ItemWorkPackage) {
		t.Error("the narrowing promoted the work package to the top level")
	}
	if _, _, err := h.PlaceOn(nil, "work_package", work.ItemWorkPackage, 0); shared.AsError(err).DetailCode !=
		"items.parent_item_required" {
		t.Errorf("error = %v, want items.parent_item_required", err)
	}

	// And under the task it is refused too, by the narrowed profile this time - so the tenant got
	// what it asked for: no work packages at all, rather than work packages in the wrong place.
	if _, _, err := h.PlaceOn(taskItem(), "work_package", work.ItemWorkPackage, 0); shared.AsError(err).DetailCode !=
		"items.parent_type_invalid" {
		t.Errorf("error = %v, want items.parent_type_invalid", err)
	}

	// What the tenant did keep still works.
	if _, _, err := h.PlaceOn(nil, "", work.ItemTask, 0); err != nil {
		t.Errorf("a task was refused in the tenant that kept it: %v", err)
	}
}
