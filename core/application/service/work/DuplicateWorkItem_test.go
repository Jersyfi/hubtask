// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

// What a copy carries, what it leaves behind, and what it says about the difference.

var (
	copiedTaskID       = shared.MustParseID("0192f000-0000-7000-8000-0000000c1101")
	copiedPackID       = shared.MustParseID("0192f000-0000-7000-8000-0000000c1102")
	copiedActivityID   = shared.MustParseID("0192f000-0000-7000-8000-0000000c1103")
	farCollectionID    = shared.MustParseID("0192f000-0000-7000-8000-0000000c1104")
	homeLabelID        = shared.MustParseID("0192f000-0000-7000-8000-0000000c1105")
	homeBucketID       = shared.MustParseID("0192f000-0000-7000-8000-0000000c1106")
	colleagueAccountID = shared.MustParseID("0192f000-0000-7000-8000-0000000c1107")
	attachedFileID     = shared.MustParseID("0192f000-0000-7000-8000-0000000c1108")
)

type duplicateHarness struct {
	handler     DuplicateWorkItem
	items       *items
	containers  *containers
	labels      *labels
	buckets     *buckets
	itemLabels  *itemLabels
	itemMembers *itemMembers
	fields      *customFieldStore
	attachments *attachments
	media       *mediaObjects
	visibility  *visibility
	ownership   *authorizer
	events      *events
	changes     *changes
	audit       *sink
	history     *journal
}

// copyProfiles is the system topology with everything a copy can carry switched on for a task and a
// work package, and an activity left as it is: the type that carries an assignee and no member list
// is what makes the capability half of this testable at all (domain-model.md §2).
func copyProfiles() []domain.CapabilityProfile {
	rows := systemProfiles()
	for i, row := range rows {
		if row.Type == domain.ItemActivity {
			continue
		}
		rows[i].Capabilities = append(row.Capabilities,
			domain.CapabilityLabels, domain.CapabilityMembers, domain.CapabilityAssignment,
			domain.CapabilityAttachments, domain.CapabilityCover, domain.CapabilityCustomFields)
	}
	return rows
}

func newDuplicateHarness(t *testing.T) *duplicateHarness {
	t.Helper()

	h := &duplicateHarness{
		items:       &items{stored: map[shared.ID]domain.WorkItem{}, lastKey: "a0"},
		containers:  &containers{stored: map[shared.ID]domain.Container{}},
		labels:      &labels{stored: map[shared.ID]domain.Label{}},
		buckets:     &buckets{stored: map[shared.ID]domain.Bucket{}},
		itemLabels:  newItemLabels(),
		itemMembers: newItemMembers(),
		fields:      newCustomFieldStore(),
		attachments: newAttachments(),
		media:       newMediaObjects(),
		visibility:  newVisibility(accountID, colleagueAccountID),
		ownership:   &authorizer{},
		events:      &events{}, changes: &changes{}, audit: &sink{}, history: &journal{},
	}

	h.handler = DuplicateWorkItem{
		Items: h.items, ItemLabels: h.itemLabels, ItemMembers: h.itemMembers, Labels: h.labels,
		Buckets: h.buckets, Fields: h.fields, Containers: h.containers,
		Attachments: h.attachments, Media: h.media, Profiles: &profiles{rows: copyProfiles()},
		Authorizer: &authorizer{}, Ownership: h.ownership, Visibility: h.visibility,
		Events: h.events, Changes: h.changes, Audit: h.audit,
		Activity:   ActivityJournal{Entries: h.history, IDs: &ids{}},
		UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now), IDs: &ids{}, HLC: &hlcSource{},
	}

	h.containers.stored[hubID] = domain.Container{
		ID: hubID, TenantID: tenantID, Type: domain.ContainerHub, Name: "Private",
		OrderKey: "a0", CreatedBy: accountID, CreatedAt: now, Version: 1,
	}
	for _, id := range []shared.ID{collectionID, farCollectionID} {
		h.containers.stored[id] = domain.Container{
			ID: id, TenantID: tenantID, Type: domain.ContainerCollection, ParentID: hubID,
			Name: "Shopping", OrderKey: "a0", CreatedBy: accountID, CreatedAt: now, Version: 1,
		}
	}
	return h
}

// withTask stores one task, filled in with everything a copy can carry.
func (h *duplicateHarness) withTask() domain.WorkItem {
	task := domain.WorkItem{
		ID: copiedTaskID, TenantID: tenantID, CollectionID: collectionID, Type: domain.ItemTask,
		Path: domain.RootPath(copiedTaskID), Depth: 1, Title: "Plan the move", Notes: "Boxes first",
		OrderKey: "a0", BucketID: homeBucketID, AssigneeID: colleagueAccountID,
		Cover:        &domain.Cover{Kind: domain.CoverColor, ColorToken: "blue"},
		CustomFields: map[string]any{"priority": "high"},
		CreatedBy:    accountID, CreatedAt: now, UpdatedAt: now, Version: 3,
	}
	h.items.stored[task.ID] = task
	h.itemLabels.carried[task.ID] = []shared.ID{homeLabelID}
	h.itemMembers.carried[task.ID] = []shared.ID{colleagueAccountID}
	h.attachments.carried[task.ID] = []shared.ID{attachedFileID}

	h.labels.stored[homeLabelID] = domain.Label{
		ID: homeLabelID, TenantID: tenantID, CollectionID: collectionID, Name: "Home",
		ColorToken: "blue", Version: 1,
	}
	h.buckets.stored[homeBucketID] = domain.Bucket{
		ID: homeBucketID, TenantID: tenantID, CollectionID: collectionID, Name: "Doing",
		OrderKey: "a0", Version: 1,
	}
	h.withField(collectionID, "priority")
	return task
}

// withField defines one text field in a collection's scope.
func (h *duplicateHarness) withField(collection shared.ID, key string) domain.CustomFieldDefinition {
	definition, err := domain.NewCustomFieldDefinition(domain.NewCustomFieldInput{
		ID:       shared.MustParseID("0192f000-0000-7000-8000-0000000c11" + collectionKey(collection)),
		TenantID: tenantID, CollectionID: collection, Key: key, Kind: domain.CustomFieldText,
		AppliesTo: []domain.ItemType{domain.ItemTask, domain.ItemWorkPackage}, Now: now,
	})
	if err != nil {
		panic(err)
	}
	h.fields.stored[definition.ID] = definition
	return definition
}

// collectionKey keeps the two definitions of one key apart by the collection they belong to, which
// is the whole point of the pair: the same key, two definitions, one per collection.
func collectionKey(collection shared.ID) string {
	if collection == collectionID {
		return "10"
	}
	return "11"
}

// withSubtree hangs a work package and an activity under the task, three levels deep.
func (h *duplicateHarness) withSubtree(task domain.WorkItem) (pack, act domain.WorkItem) {
	pack = domain.WorkItem{
		ID: copiedPackID, TenantID: tenantID, CollectionID: collectionID,
		Type: domain.ItemWorkPackage, ParentID: task.ID, Path: task.ChildPath(copiedPackID),
		Depth: 2, Title: "Pack the kitchen", OrderKey: "a0",
		CreatedBy: accountID, CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	act = domain.WorkItem{
		ID: copiedActivityID, TenantID: tenantID, CollectionID: collectionID,
		Type: domain.ItemActivity, ParentID: pack.ID, Path: pack.ChildPath(copiedActivityID),
		Depth: 3, Title: "Wrap the glasses", OrderKey: "a0",
		CreatedBy: accountID, CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	h.items.stored[pack.ID], h.items.stored[act.ID] = pack, act
	return pack, act
}

// One copy owes four things per entry, and this is the test that says so.
func TestACopyWritesTheRowTheEventTheChangeAndTheHistory(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
		ItemID: original.ID,
	})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}

	if result.Copied != 1 || len(h.items.copies) != 1 {
		t.Fatalf("the copy is %d entries and %d rows", result.Copied, len(h.items.copies))
	}
	copied := h.items.copies[0].Item
	if copied.ID == original.ID {
		t.Error("the copy carries the original's identifier")
	}
	if copied.Version != 1 || copied.CreatedAt != now {
		t.Errorf("the copy was born at version %d, %v", copied.Version, copied.CreatedAt)
	}
	if copied.Title != original.Title || copied.Notes != original.Notes {
		t.Errorf("the copy reads %q / %q", copied.Title, copied.Notes)
	}
	// A fresh rank at the end of the level, rather than the one the original holds: two entries
	// with one rank are two entries in one place.
	if copied.OrderKey == original.OrderKey || copied.OrderKey == "" {
		t.Errorf("the copy is ranked %q, the original %q", copied.OrderKey, original.OrderKey)
	}

	// One event and one change record for the entry, and one more record per element of its three
	// sets: a set lives beside the row, so the row's snapshot does not carry it.
	if len(h.events.appended) != 1 || len(h.changes.recorded) != 4 {
		t.Errorf("%d events and %d change records", len(h.events.appended), len(h.changes.recorded))
	}
	if len(h.history.entries) != 1 || h.history.entries[0].Verb != activity.ItemDuplicated {
		t.Errorf("the history is %+v", h.history.entries)
	}
	// One act, one audit entry - whatever the copy turned out to consist of (audit.md §2).
	if len(h.audit.entries) != 1 || h.audit.entries[0].Action != ItemDuplicatedAction {
		t.Errorf("the trail is %+v", h.audit.entries)
	}
}

// The completion is the one piece of state a copy deliberately does not take over: it names a
// person and a moment, and the copy was never completed by anybody.
// UC-WRK-07 check 6.
func TestACopyOfACompletedEntryIsOpen(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	completed := original
	stamp := now
	completed.Completion = domain.Completion{IsCompleted: true, CompletedAt: &stamp, CompletedBy: accountID}
	h.items.stored[original.ID] = completed

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}
	if result.Item.Completion.IsCompleted || !result.Item.Completion.CompletedBy.IsZero() {
		t.Errorf("the copy claims a completion nobody performed: %+v", result.Item.Completion)
	}
}

// A copy stands where the workflow in force at its destination puts an open entry: a copy of a
// done entry is open, so it re-enters at the start rather than sitting in a done column; a status
// the destination's workflow knows is kept; and where no workflow runs it carries none - a board
// by status otherwise draws it in the wrong column or in none (UC-FLW-03, UC-FLW-05 check 6).
func TestACopyStandsWhereTheDestinationsWorkflowPutsAnOpenEntry(t *testing.T) {
	cases := []struct {
		name      string
		status    string
		completed bool
		into      shared.ID
		want      string
	}{
		{"a done entry's copy re-enters", "done", true, collectionID, "todo"},
		{"an open status the workflow knows is kept", "review", false, collectionID, "review"},
		{"a status the workflow does not know enters", "triage", false, collectionID, "todo"},
		{"no workflow at the destination, no status", "review", false, farCollectionID, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newDuplicateHarness(t)
			h.handler.Workflow = WorkflowGate{Workflows: &workflowStore{
				rows:    []domain.Workflow{reviewWorkflow()},
				schemes: []domain.WorkflowScheme{{ContainerID: collectionID, WorkflowKey: "review"}},
			}}
			original := h.withTask()
			original.Status = c.status
			if c.completed {
				stamp := now
				original.Completion = domain.Completion{IsCompleted: true, CompletedAt: &stamp, CompletedBy: accountID}
			}
			h.items.stored[original.ID] = original

			result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
				ItemID: original.ID, TargetCollectionID: c.into,
			})
			if err != nil {
				t.Fatalf("the copy was refused: %v", err)
			}
			if result.Item.Status != c.want {
				t.Errorf("the copy stands in %q, want %q", result.Item.Status, c.want)
			}
			if stored := h.items.stored[result.Item.ID]; stored.Status != c.want {
				t.Errorf("the stored copy stands in %q, want %q", stored.Status, c.want)
			}
		})
	}
}

// The sets travel: the labels, the members and the files, each written with a tag of its own so
// that the addition survives a merge (offline-sync.md §4.2).
func TestACopyCarriesTheLabelsTheMembersAndTheFiles(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}

	copyID := result.Item.ID
	if labels := h.itemLabels.carried[copyID]; len(labels) != 1 || labels[0] != homeLabelID {
		t.Errorf("the copy carries the labels %v", labels)
	}
	if members := h.itemMembers.carried[copyID]; len(members) != 1 || members[0] != colleagueAccountID {
		t.Errorf("the copy carries the members %v", members)
	}
	if files := h.attachments.carried[copyID]; len(files) != 1 || files[0] != attachedFileID {
		t.Errorf("the copy carries the files %v", files)
	}
	// The bytes are shared rather than copied: the counter is what says how many entries point at
	// them.
	if h.media.deltas[attachedFileID] != 1 {
		t.Errorf("the file's reference count moved by %d", h.media.deltas[attachedFileID])
	}
	if result.Item.AssigneeID != colleagueAccountID {
		t.Errorf("the copy is on %s", result.Item.AssigneeID)
	}
	if result.Item.CustomFields["priority"] != "high" {
		t.Errorf("the copy reads the custom fields as %v", result.Item.CustomFields)
	}
	if len(result.DroppedReferences) != 0 {
		t.Errorf("a copy inside one collection lost %+v", result.DroppedReferences)
	}

	// And an offline client is told about each of them: the entry's own record is a snapshot of the
	// row, and a set lives beside the row, so a client that received only the entry would have a
	// copy with no labels, no members and no files.
	sets := map[string]string{}
	for _, change := range h.changes.recorded {
		if set, carried := change.Payload["set"].(string); carried {
			sets[set], _ = change.Payload["element_id"].(string)
		}
	}
	for set, wanted := range map[string]string{
		string(domain.SetLabels):      homeLabelID.String(),
		string(domain.SetMembers):     colleagueAccountID.String(),
		string(domain.SetAttachments): attachedFileID.String(),
	} {
		if sets[set] != wanted {
			t.Errorf("the change log records %s as %q, want %q", set, sets[set], wanted)
		}
	}
}

// The acceptance criterion: a subtree of depth 3 produces a subtree of depth 3, with new
// identifiers and fresh ranks.
// UC-WRK-07 check 4.
func TestACopyOfASubtreeKeepsItsShapeAndTakesNewIdentifiers(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	pack, act := h.withSubtree(original)

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
		ItemID: original.ID, IncludeSubtree: true,
	})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}

	if result.Copied != 3 || len(h.items.copies) != 3 {
		t.Fatalf("the copy is %d entries and %d rows", result.Copied, len(h.items.copies))
	}

	root, copiedPack, copiedActivity := h.items.copies[0].Item, h.items.copies[1].Item, h.items.copies[2].Item
	for _, pair := range [][2]shared.ID{
		{root.ID, original.ID}, {copiedPack.ID, pack.ID}, {copiedActivity.ID, act.ID},
	} {
		if pair[0] == pair[1] {
			t.Errorf("%s was copied onto itself", pair[1])
		}
	}
	// The shape: each copy hangs from the copy of its own parent, and the paths and depths follow.
	if copiedPack.ParentID != root.ID || copiedActivity.ParentID != copiedPack.ID {
		t.Errorf("the copies hang from %s and %s", copiedPack.ParentID, copiedActivity.ParentID)
	}
	if copiedPack.Depth != 2 || copiedActivity.Depth != 3 {
		t.Errorf("the copies sit at depth %d and %d", copiedPack.Depth, copiedActivity.Depth)
	}
	if copiedPack.Path != root.ChildPath(copiedPack.ID) ||
		copiedActivity.Path != copiedPack.ChildPath(copiedActivity.ID) {
		t.Errorf("the paths are %q and %q", copiedPack.Path, copiedActivity.Path)
	}
	// Every entry of the copy is announced: a client that heard only about the root would have a
	// subtree whose children it has never been told about.
	if len(h.events.appended) != 3 || len(h.history.entries) != 3 {
		t.Errorf("%d events, %d history entries", len(h.events.appended), len(h.history.entries))
	}
	// Three entry records, and one per element of the root's three sets - a set lives beside the
	// row, so the row's snapshot does not carry it (offline-sync.md §4.2).
	if len(h.changes.recorded) != 6 {
		t.Errorf("%d change records, want three entries and three set elements",
			len(h.changes.recorded))
	}
	if len(h.audit.entries) != 1 {
		t.Errorf("one copy wrote %d audit entries", len(h.audit.entries))
	}
}

// Without the subtree the entry is copied alone, and its children stay where they are.
// UC-WRK-07 check 4.
func TestACopyWithoutTheSubtreeCopiesTheEntryAlone(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	h.withSubtree(original)

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}
	if result.Copied != 1 {
		t.Errorf("the copy is %d entries", result.Copied)
	}
}

// A title given replaces the original's; one omitted keeps it, because the server writes no display
// text of its own (ADR-0011).
func TestATitleGivenIsTheCopysAndOnlyTheRootTakesIt(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	pack, _ := h.withSubtree(original)

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
		ItemID: original.ID, IncludeSubtree: true, Title: "Plan the second move",
	})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}
	if result.Item.Title != "Plan the second move" {
		t.Errorf("the copy is called %q", result.Item.Title)
	}
	if below := h.items.copies[1].Item; below.Title != pack.Title {
		t.Errorf("the copied work package is called %q", below.Title)
	}
}

// I-W6 through a copy: what the destination collection cannot resolve is reported rather than
// dropped in silence.
func TestACopyIntoAnotherCollectionReportsWhatItCouldNotResolve(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	// The destination defines neither the label nor the column, and knows the key `priority` as a
	// definition of its own - so the value travels and the two references do not.
	h.withField(farCollectionID, "priority")
	// And the colleague cannot see the destination, so neither the assignment nor the membership
	// travels: an entry is only ever on somebody who can see it.
	h.visibility.reachable[colleagueAccountID] = false

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
		ItemID: original.ID, TargetCollectionID: farCollectionID, ParentGiven: true,
	})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}

	if result.Item.CollectionID != farCollectionID {
		t.Fatalf("the copy landed in %s", result.Item.CollectionID)
	}
	if result.Item.CustomFields["priority"] != "high" {
		t.Errorf("the value did not travel: %v", result.Item.CustomFields)
	}

	lost := map[domain.ReferenceKind]string{}
	for _, reference := range result.DroppedReferences {
		lost[reference.Kind] = reference.ID
	}
	for kind, wanted := range map[domain.ReferenceKind]string{
		domain.ReferenceLabel:    homeLabelID.String(),
		domain.ReferenceBucket:   homeBucketID.String(),
		domain.ReferenceMember:   colleagueAccountID.String(),
		domain.ReferenceAssignee: colleagueAccountID.String(),
	} {
		if lost[kind] != wanted {
			t.Errorf("the losses report %s as %q, want %q", kind, lost[kind], wanted)
		}
	}
	if !result.Item.BucketID.IsZero() || !result.Item.AssigneeID.IsZero() {
		t.Errorf("the copy kept what it reported as lost: %+v", result.Item)
	}
	if len(h.itemLabels.carried[result.Item.ID]) != 0 {
		t.Error("the copy carries a label of the collection it left")
	}
}

// A key the destination does not define at all is a loss of its own, and the value stays behind.
func TestACopyReportsACustomFieldTheDestinationDoesNotDefine(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
		ItemID: original.ID, TargetCollectionID: farCollectionID, ParentGiven: true,
	})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}
	if len(result.Item.CustomFields) != 0 {
		t.Errorf("the copy carries %v", result.Item.CustomFields)
	}

	var reported bool
	for _, reference := range result.DroppedReferences {
		if reference.Kind == domain.ReferenceCustomField && reference.ID == "priority" &&
			reference.Code == "fields.not_in_collection" {
			reported = true
		}
	}
	if !reported {
		t.Errorf("the losses are %+v, want the custom field among them", result.DroppedReferences)
	}
}

// A copy takes only what the type's profile allows, and says what the profile took away: a
// workspace that has narrowed a type since the entry was written is the case this is for.
func TestACopyLeavesBehindWhatTheProfileNoLongerAllows(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	h.handler.Profiles = &profiles{rows: systemProfiles(), system: systemProfiles()}

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}

	if !result.Item.AssigneeID.IsZero() || result.Item.Cover != nil || len(result.Item.CustomFields) != 0 {
		t.Errorf("the copy carries what the profile does not allow: %+v", result.Item)
	}
	if len(h.itemLabels.carried[result.Item.ID]) != 0 || len(h.attachments.carried[result.Item.ID]) != 0 {
		t.Error("the copy carries a set the profile does not allow")
	}
	for _, reference := range result.DroppedReferences {
		if reference.Code != "items.capability_not_supported" {
			t.Errorf("unexpected loss: %+v", reference)
		}
	}
	if len(result.DroppedReferences) < 4 {
		t.Errorf("the losses are %+v, want one per reference the profile took away",
			result.DroppedReferences)
	}
}

// A trashed entry would put back what somebody deleted, and an archived one would take back out
// what somebody put away. Both are the answer I-W4 gives every other write.
func TestACopyOfATrashedOrArchivedEntryIsRefused(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		stamp  func(*domain.WorkItem)
		detail string
	}{
		{"trashed", func(item *domain.WorkItem) { stamp := now; item.DeletedAt = &stamp }, "items.trashed"},
		{"archived", func(item *domain.WorkItem) { stamp := now; item.ArchivedAt = &stamp }, "items.archived"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			h := newDuplicateHarness(t)
			original := h.withTask()
			stamped := original
			testCase.stamp(&stamped)
			h.items.stored[original.ID] = stamped

			_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
			if !errors.Is(err, shared.ErrConflict) ||
				shared.AsError(err).DetailCode != testCase.detail {
				t.Fatalf("copying a %s entry answered %v", testCase.name, err)
			}
			if len(h.items.copies) != 0 {
				t.Error("something was copied all the same")
			}
		})
	}
}

// A subtree over the bound is refused rather than copied halfway: one copy is one transaction, and
// its length is not decided by how much somebody happens to have below an entry.
func TestASubtreeOverTheBoundIsRefused(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()

	for i := range maxCopiedEntries {
		id := shared.MustParseID("0192f000-0000-7000-8000-" + strconv.Itoa(700000000000+i))
		h.items.stored[id] = domain.WorkItem{
			ID: id, TenantID: tenantID, CollectionID: collectionID, Type: domain.ItemWorkPackage,
			ParentID: original.ID, Path: original.ChildPath(id), Depth: 2, Title: "Below",
			OrderKey: "a" + strconv.Itoa(i), CreatedBy: accountID, CreatedAt: now, Version: 1,
		}
	}

	_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
		ItemID: original.ID, IncludeSubtree: true,
	})
	if !errors.Is(err, shared.ErrValidation) ||
		shared.AsError(err).DetailCode != "items.subtree_too_large" {
		t.Fatalf("a subtree over the bound answered %v", err)
	}
	if len(h.items.copies) != 0 {
		t.Error("something was copied all the same")
	}
}

// The entry that does not exist is a plain not-found, in the same words every other operation on an
// entry uses: two spellings would be an oracle for which identifiers exist (T-04).
func TestCopyingAnEntryThatIsNotThereIsNotFound(t *testing.T) {
	h := newDuplicateHarness(t)

	_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: copiedTaskID})
	if !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("copying a missing entry answered %v", err)
	}
}

// The command with no entry named is the caller's mistake, and says which field it is about.
func TestCopyingWithoutAnEntryIsRefused(t *testing.T) {
	h := newDuplicateHarness(t)

	_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{})
	if !errors.Is(err, shared.ErrValidation) ||
		shared.AsError(err).DetailCode != "items.item_id_required" {
		t.Fatalf("a copy of nothing answered %v", err)
	}
}

// A copy asks two permission questions, and they are deliberately different: reading the entry it
// copies, and writing where the copy lands. Somebody who may only read a collection can therefore
// copy out of it into one they may write - and both questions carry the write scope, because a
// scope is the credential's licence for the operation and the operation is a write.
func TestACopyAsksToReadTheSourceAndToWriteTheDestination(t *testing.T) {
	h := newDuplicateHarness(t)
	permission := &authorizer{}
	h.handler.Authorizer = permission
	original := h.withTask()

	if _, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
		ItemID: original.ID, TargetCollectionID: farCollectionID, ParentGiven: true,
	}); err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}

	if len(permission.requests) != 2 {
		t.Fatalf("the copy asked %d permission questions", len(permission.requests))
	}
	source, destination := permission.requests[0], permission.requests[1]
	if source.Permission != service.PermissionRead ||
		destination.Permission != service.PermissionWriteItems {
		t.Errorf("the questions were %s and %s", source.Permission, destination.Permission)
	}
	for _, request := range permission.requests {
		if request.TokenScope != itemsWrite {
			t.Errorf("a question asked for the scope %q", request.TokenScope)
		}
		if request.Action != ItemDuplicatedAction {
			t.Errorf("a refusal would be recorded as %q", request.Action)
		}
	}
}

// UC-WRK-07 check 7: whoever may read the entry but not create entries in the destination is
// refused, and nothing is written - no row, no event, no change, no history.
func TestACopyWithoutTheRightToCreateThereWritesNothing(t *testing.T) {
	h := newDuplicateHarness(t)
	permission := &authorizer{}
	h.handler.Authorizer = writeRefused{permission}
	original := h.withTask()

	_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
		ItemID: original.ID, TargetCollectionID: farCollectionID, ParentGiven: true,
	})
	if !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("the copy answered %v, want forbidden", err)
	}
	if len(h.items.copies) != 0 || len(h.events.appended) != 0 || len(h.changes.recorded) != 0 || len(h.history.entries) != 0 {
		t.Errorf("a refused copy wrote %d rows, %d events, %d changes, %d history steps",
			len(h.items.copies), len(h.events.appended), len(h.changes.recorded), len(h.history.entries))
	}
}

// writeRefused permits every question but writing entries.
type writeRefused struct{ *authorizer }

func (w writeRefused) Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error {
	if request.Permission == service.PermissionWriteItems {
		return shared.ErrForbidden
	}
	return w.authorizer.Authorize(ctx, actor, request)
}

// A role that writes only what is assigned to it copies onto itself: the entries the copy produces
// would otherwise be out of its reach the moment they existed, which is the decision the
// create path takes for the same reason.
func TestACopyByAnAssignedOnlyRoleLandsOnTheActor(t *testing.T) {
	h := newDuplicateHarness(t)
	h.ownership.onlyOwn = true
	original := h.withTask()

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}

	if result.Item.AssigneeID != accountID {
		t.Errorf("the copy is on %s, want the person who made it", result.Item.AssigneeID)
	}
	// Reported rather than silently replaced: somebody who copies an entry that was on a colleague
	// should be able to see that the copy is on them instead.
	var reported bool
	for _, reference := range result.DroppedReferences {
		if reference.Kind == domain.ReferenceAssignee &&
			reference.Code == "items.assignee_must_be_the_creator" &&
			reference.ID == colleagueAccountID.String() {
			reported = true
		}
	}
	if !reported {
		t.Errorf("the losses are %+v, want the assignee among them", result.DroppedReferences)
	}
}

// And a type that cannot be owned cannot be copied by such a role at all: the copy would exist and
// be out of its reach.
func TestACopyByAnAssignedOnlyRoleIsRefusedForATypeThatCannotBeOwned(t *testing.T) {
	h := newDuplicateHarness(t)
	h.ownership.onlyOwn = true
	h.handler.Profiles = &profiles{rows: systemProfiles(), system: systemProfiles()}
	original := h.withTask()

	_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	if !errors.Is(err, shared.ErrForbidden) ||
		shared.AsError(err).DetailCode != "items.assignee_must_be_the_creator" {
		t.Fatalf("the copy answered %v", err)
	}
	if len(h.items.copies) != 0 {
		t.Error("something was copied all the same")
	}
}

// A copy's title is a title like any other: one line, at most 500 code points, trimmed. The MCP
// and CLI doors bring it in without the REST schema's bounds, so the use case holds them.
func TestACopysTitleIsCheckedAsAnyTitleIs(t *testing.T) {
	for _, testCase := range []struct{ title, detail string }{
		{"two\nlines", "items.title_malformed"},
		{strings.Repeat("x", 501), "items.title_too_long"},
	} {
		h := newDuplicateHarness(t)
		original := h.withTask()
		_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID, Title: testCase.title})
		if !errors.Is(err, shared.ErrValidation) || shared.AsError(err).DetailCode != testCase.detail {
			t.Errorf("a copy titled %.20q answered %v, want %s", testCase.title, err, testCase.detail)
		}
		if len(h.items.copies) != 0 {
			t.Error("something was copied all the same")
		}
	}
	h := newDuplicateHarness(t)
	original := h.withTask()
	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID, Title: "  Plan again  "})
	if err != nil || result.Item.Title != "Plan again" {
		t.Errorf("a padded title gave %q, %v; want it trimmed", result.Item.Title, err)
	}
}

// UC-FLW-01 check 9: a copy is a create, so a copy placed under a parent whose type leaves the
// entry's type out of its allowed children is refused by name and writes nothing.
func TestACopyUnderAParentThatDoesNotAllowTheTypeIsRefused(t *testing.T) {
	h := newDuplicateHarness(t)
	task := h.withTask()
	pack, _ := h.withSubtree(task)
	h.handler.Gate.EntryTypes = &entryTypes{rows: []domain.EntryType{
		{Key: "change", Level: domain.ItemTask, AllowedChildren: []string{"risk"}},
		{Key: "risk", Level: domain.ItemWorkPackage},
	}}
	task.EntryType = "change"
	h.items.stored[task.ID] = task

	_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
		ItemID: pack.ID, TargetParentID: task.ID, ParentGiven: true,
	})
	refusal := shared.AsError(err)
	if refusal == nil || refusal.DetailCode != "entry_types.not_allowed_here" ||
		refusal.Params["item_id"] != pack.ID.String() {
		t.Fatalf("a work package was copied under a change allowing only risks: %v", err)
	}
	if len(h.items.copies) != 0 || len(h.events.appended) != 0 {
		t.Error("a refused copy wrote something")
	}
}

// L-3 by the subtree on a copy: a work package holding an activity copied under a task at depth
// eleven puts the activity's copy at thirteen, refused items.depth_exceeded with nothing written;
// under a task at depth ten it lands at twelve.
func TestACopiedSubtreeStaysWithinTheDepth(t *testing.T) {
	for _, tc := range []struct {
		name  string
		depth int
		code  string
	}{
		{"the deepest copy at twelve", 10, ""},
		{"the deepest copy at thirteen", 11, "items.depth_exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newDuplicateHarness(t)
			task := h.withTask()
			pack, _ := h.withSubtree(task)
			deep := task
			deep.ID, deep.Depth = deepParentID, tc.depth
			deep.Path = domain.RootPath(deepParentID)
			h.items.stored[deep.ID] = deep

			_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
				ItemID: pack.ID, TargetParentID: deep.ID, ParentGiven: true, IncludeSubtree: true,
			})
			if tc.code == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				if last := h.items.copies[len(h.items.copies)-1].Item; last.Depth != 12 {
					t.Errorf("the activity's copy stands at %d", last.Depth)
				}
				return
			}
			ladderRefused(t, err, tc.code)
			if len(h.items.copies) != 0 || len(h.events.appended) != 0 {
				t.Error("a refused copy wrote something")
			}
		})
	}
}

// A copy of an entry whose file is marked for deletion but still attached is refused as a single
// placement is, naming the file by where the source holds it.
func TestACopyOfAnEntryWithAMarkedFileNamesTheFile(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	h.media.marked = map[shared.ID]bool{attachedFileID: true}

	_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	e := shared.AsError(err)
	if e == nil || e.DetailCode != "media.not_found" || len(e.Fields) != 1 || e.Fields[0].Path != "/attachments/0" {
		t.Fatalf("the copy answered %+v, want media.not_found naming /attachments/0", e)
	}
}

// A copy with its subtree claims every file of every copied entry in one ascending order, in its
// one transaction (mediarepo.ClaimInOrder): two transactions claiming in opposite orders deadlock,
// and so does one that claims per entry beside the clean-up's batch (UC-MED-03).
func TestACopyWithItsSubtreeClaimsEveryFileInOneAscendingOrder(t *testing.T) {
	h := newDuplicateHarness(t)
	task := h.withTask()
	pack, _ := h.withSubtree(task)
	lower := shared.MustParseID("0192f000-0000-7000-8000-000000000001")
	h.attachments.carried[pack.ID] = []shared.ID{lower}

	if _, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{
		ItemID: task.ID, IncludeSubtree: true,
	}); err != nil {
		t.Fatal(err)
	}
	if want := []shared.ID{lower, attachedFileID}; !slices.Equal(h.media.order, want) {
		t.Errorf("claimed %v, want every file of the copy in one ascending order %v", h.media.order, want)
	}
}

// A copy holds what the placing answers for each file, as an attach would: a reader who may write
// the destination copies an office file as their own, so the copy's writers edit no file the
// source's writers share (UC-MED-06).
func TestAReaderOnlyCopyHoldsItsOwnCopyOfAFile(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	ownCopy := shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")
	h.media.stored[ownCopy] = readyAttachment(ownCopy)
	places := &placer{answer: ownCopy}
	h.handler.Placing = places

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}
	if !slices.Equal(places.asked, []shared.ID{attachedFileID}) {
		t.Errorf("the placing was asked about %v", places.asked)
	}
	if files := h.attachments.carried[result.Item.ID]; !slices.Equal(files, []shared.ID{ownCopy}) {
		t.Errorf("the copy holds %v, want its own copy", files)
	}
	if h.media.deltas[ownCopy] != 1 || h.media.deltas[attachedFileID] != 0 {
		t.Errorf("the counts moved %v", h.media.deltas)
	}
	if files := h.attachments.carried[original.ID]; !slices.Equal(files, []shared.ID{attachedFileID}) {
		t.Errorf("the original holds %v", files)
	}
}

// A file the duplicator may not read at a place that holds it refuses the copy as not found.
func TestACopyOfAFileThePlacingRefusesIsRefused(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	h.handler.Placing = &placer{err: shared.ErrNotFound}

	_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	if err == nil || shared.AsError(err).DetailCode != "media.not_found" || len(h.items.stored) != 1 {
		t.Fatalf("copied %d entries, %v; want media.not_found", len(h.items.stored), err)
	}
}

// A file whose copy the destination's profile drops is not asked about: the copy will not hold it.
func TestAFileTheProfileDropsIsNotPlaced(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	h.handler.Profiles = &profiles{rows: systemProfiles(), system: systemProfiles()}
	places := &placer{err: shared.ErrNotFound}
	h.handler.Placing = places

	if _, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID}); err != nil {
		t.Fatalf("the copy was refused over a file it does not carry: %v", err)
	}
	if len(places.asked) != 0 {
		t.Errorf("the placing was asked about %v", places.asked)
	}
}

// A refusal names the file where the source holds it, as the write does.
func TestARefusedFileIsNamedByItsPlaceInTheSource(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	h.handler.Placing = &placer{err: shared.ErrNotFound}

	_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	fields := shared.AsError(err).Fields
	if len(fields) != 1 || fields[0].Path != "/attachments/0/media_id" {
		t.Fatalf("refused at %+v, %v; want /attachments/0/media_id", fields, err)
	}
}

// placingThenAttaching answers the file itself, and attaches another to the source once asked: a
// file attached between the plan and the write.
type placingThenAttaching struct {
	attachments *attachments
	source      shared.ID
	late        shared.ID
}

func (p *placingThenAttaching) Place(_ context.Context, _ appshared.ActorContext, id shared.ID) (shared.ID, error) {
	p.attachments.carried[p.source] = append(p.attachments.carried[p.source], p.late)
	return id, nil
}

func (p *placingThenAttaching) Copies(context.Context, appshared.ActorContext, shared.ID) (bool, error) {
	return false, nil
}

// A file attached to the source after the placing was asked refuses the copy at its path: nothing
// said the copy may hold it.
func TestAFileAttachedAfterThePlanRefusesTheCopy(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	late := shared.MustParseID("0192f000-0000-7000-8000-0000000000f9")
	h.media.stored[late] = readyAttachment(late)
	h.handler.Placing = &placingThenAttaching{attachments: h.attachments, source: original.ID, late: late}

	_, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	problem := shared.AsError(err)
	// Refused inside the write transaction, which the database rolls back; this double keeps rows.
	if err == nil || problem.DetailCode != "media.not_found" || len(problem.Fields) != 1 ||
		problem.Fields[0].Path != "/attachments/1/media_id" {
		t.Fatalf("%v (%+v); want media.not_found at /attachments/1/media_id", err, problem.Fields)
	}
}

// A source cover that is no picture - an office file set before covers were refused (C-52) - is
// not copied: the copy carries no cover and reports it dropped, and nothing claims the file.
func TestACoverThatIsNoPictureIsDroppedFromTheCopy(t *testing.T) {
	h := newDuplicateHarness(t)
	original := h.withTask()
	sheet := shared.MustParseID("0192f000-0000-7000-8000-0000000000d1")
	stored := readyCover(sheet)
	stored.FileName, stored.ContentType = "plan.xlsx",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	h.media.stored[sheet] = stored
	h.media.stored[attachedFileID] = readyAttachment(attachedFileID)
	original.Cover = &domain.Cover{Kind: domain.CoverImage, MediaID: sheet}
	h.items.stored[original.ID] = original

	result, err := h.handler.Execute(t.Context(), actor(), DuplicateWorkItemCommand{ItemID: original.ID})
	if err != nil {
		t.Fatalf("the copy was refused: %v", err)
	}
	if result.Item.Cover != nil || h.media.deltas[sheet] != 0 {
		t.Errorf("the copy carries %+v and the counts moved %v", result.Item.Cover, h.media.deltas)
	}
	found := false
	for _, reference := range result.DroppedReferences {
		if reference.Kind == domain.ReferenceCover && reference.ID == sheet.String() &&
			reference.Code == "media.cover_not_an_image" {
			found = true
		}
	}
	if !found {
		t.Errorf("the losses are %+v, want the cover among them", result.DroppedReferences)
	}
}
