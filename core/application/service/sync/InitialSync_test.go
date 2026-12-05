// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package sync

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	identityrepo "github.com/Jersyfi/hubtask/core/application/repository/identity"

	repository "github.com/Jersyfi/hubtask/core/application/repository/sync"
	workservice "github.com/Jersyfi/hubtask/core/application/service/work"
	"github.com/Jersyfi/hubtask/core/domain/model/agent"
	"github.com/Jersyfi/hubtask/core/domain/model/cmdb"
	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/planning"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/timekeeping"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// snapshotStore is the current state, in memory, paged the way the port pages it: by identifier,
// after a key. Every kind is sorted at construction so that a page after a key is deterministic.
type snapshotStore struct {
	releases    []planning.Release
	releaseOf   []repository.ReleaseEntryOf
	schedules   []repository.ScheduleOf
	containers  []work.Container
	buckets     []work.Bucket
	labels      []work.Label
	items       []work.WorkItem
	elements    []repository.ItemSetElement
	comments    []repository.InCollection[work.Comment]
	reminders   []repository.InCollection[work.Reminder]
	recurrences []repository.InCollection[work.RecurrenceRule]
	templates   []work.Template
	workflows   []work.Workflow
	entryTypes  []work.EntryType
	levels      []work.LevelDefinition
	schemes     []work.WorkflowScheme
	linkTypes   []work.LinkType
	links       []repository.LinkBetween
	roles       []identityrepo.CustomRoleRow
	pages       []knowledge.Page
	boards      []whiteboard.Board
	boardNotes  []repository.BoardComment
	cis         []cmdb.CI
	ciRelations []cmdb.Relation
	ciAffected  []repository.AffectedRow
	ciGroups    []cmdb.Group
	ciAssets    []cmdb.Asset
	ciClasses   []cmdb.Class
	grants      []identityrepo.CustomGrantRow
	periods     []goal.Period
	goals       []goal.Goal
	checkIns    []repository.GoalCheckIn
	dashboards  []goal.Dashboard
	sprints     []planning.Sprint
	members     []repository.SprintEntryOf
	estimates   []repository.EstimateOf
	approvals   []repository.ApprovalOf
	slas        []repository.EntrySLAOf
	ratings     []repository.RatingOf
	codeLinks   []repository.CodeLinkOf
	fileLinks   []repository.FileLinkOf
	fields      []work.CustomFieldDefinition
	timeRecords []timekeeping.Record
	timers      []timekeeping.Timer
	workTypes   []timekeeping.WorkType
	sheets      []timekeeping.Timesheet
	capacities  []timekeeping.Capacity
	absences    []timekeeping.Absence
	rates       []timekeeping.CostRate
	budgets     []timekeeping.Budget
	portfolios  []goal.Portfolio
	models      []agent.Model
	agents      []agent.Agent
	held        []repository.HeldActOf
	cases       []agent.Case
	runs        []repository.RunOf
	// groups are the groups the reader is in.
	groups map[shared.ID]bool
	// reads counts the pages asked for, so a test can say how much of the store a walk touched.
	reads int
	// labelsFail is the error a read of the labels answers, for a kind whose read breaks.
	labelsFail error
}

func pageAfter[T any](rows []T, idOf func(T) string, after string, batch int) []T {
	var out []T
	for _, row := range rows {
		if idOf(row) > after {
			out = append(out, row)
		}
		if len(out) == batch {
			break
		}
	}
	return out
}

func (s *snapshotStore) Containers(_ context.Context, after shared.ID, batch int) ([]work.Container, error) {
	s.reads++
	return pageAfter(s.containers, func(c work.Container) string { return c.ID.String() }, after.String(), batch), nil
}

func (s *snapshotStore) Buckets(_ context.Context, after shared.ID, batch int) ([]work.Bucket, error) {
	s.reads++
	return pageAfter(s.buckets, func(b work.Bucket) string { return b.ID.String() }, after.String(), batch), nil
}

func (s *snapshotStore) Labels(_ context.Context, after shared.ID, batch int) ([]work.Label, error) {
	s.reads++
	if s.labelsFail != nil {
		return nil, s.labelsFail
	}
	return pageAfter(s.labels, func(l work.Label) string { return l.ID.String() }, after.String(), batch), nil
}

func (s *snapshotStore) Items(_ context.Context, after shared.ID, batch int) ([]work.WorkItem, error) {
	s.reads++
	return pageAfter(s.items, func(i work.WorkItem) string { return i.ID.String() }, after.String(), batch), nil
}

func (s *snapshotStore) PartOfCollections(_ context.Context, parents []shared.ID) (map[shared.ID]shared.ID, error) {
	out := map[shared.ID]shared.ID{}
	for _, parent := range parents {
		for _, item := range s.items {
			if item.ID == parent {
				out[parent] = item.CollectionID
			}
		}
	}
	return out, nil
}

func (s *snapshotStore) SetElements(
	_ context.Context, after repository.SetElementKey, batch int,
) ([]repository.ItemSetElement, error) {
	s.reads++
	keyOf := func(e repository.ItemSetElement) string {
		return e.ItemID.String() + "|" + string(e.Set) + "|" + e.Element.ElementID.String()
	}
	afterKey := ""
	if !after.ItemID.IsZero() {
		afterKey = after.ItemID.String() + "|" + string(after.Set) + "|" + after.ElementID.String()
	}
	return pageAfter(s.elements, keyOf, afterKey, batch), nil
}

func (s *snapshotStore) Comments(
	_ context.Context, after shared.ID, batch int,
) ([]repository.InCollection[work.Comment], error) {
	s.reads++
	return pageAfter(s.comments,
		func(c repository.InCollection[work.Comment]) string { return c.Value.ID.String() },
		after.String(), batch), nil
}

func (s *snapshotStore) Reminders(
	_ context.Context, after shared.ID, batch int,
) ([]repository.InCollection[work.Reminder], error) {
	s.reads++
	return pageAfter(s.reminders,
		func(r repository.InCollection[work.Reminder]) string { return r.Value.ID.String() },
		after.String(), batch), nil
}

func (s *snapshotStore) Recurrences(
	_ context.Context, after shared.ID, batch int,
) ([]repository.InCollection[work.RecurrenceRule], error) {
	s.reads++
	return pageAfter(s.recurrences,
		func(r repository.InCollection[work.RecurrenceRule]) string { return r.Value.ID.String() },
		after.String(), batch), nil
}

func (s *snapshotStore) Levels(_ context.Context, after shared.ID, batch int) ([]work.LevelDefinition, error) {
	return pageAfter(s.levels, func(l work.LevelDefinition) string { return l.ID.String() }, after.String(), batch), nil
}

func (s *snapshotStore) EntryTypes(_ context.Context, after shared.ID, batch int) ([]work.EntryType, error) {
	return pageAfter(s.entryTypes, func(t work.EntryType) string { return t.ID.String() }, after.String(), batch), nil
}

func (s *snapshotStore) Templates(_ context.Context, after shared.ID, batch int) ([]work.Template, error) {
	s.reads++
	return pageAfter(s.templates, func(t work.Template) string { return t.ID.String() }, after.String(), batch), nil
}

// idAt mints a sortable identifier for the fixture: the kind's letter and a number, so that the
// order within a kind is the order of the numbers.
func idAt(kind byte, n int) shared.ID {
	return shared.MustParseID("01936f2a-7c1e-7000-8000-" + strings.Repeat(string(kind), 4) + pad(int64(n))[4:])
}

// workspace is a small, complete workspace: one hub with two collections, and one of everything
// under the first collection, plus an entry under the second. The second collection is what a
// partial-access test hides.
func workspace() *snapshotStore {
	first, second := collectionA, collectionB
	itemA, itemB := idAt('a', 1), idAt('a', 2)
	labelID := idAt('b', 1)
	removed := idAt('b', 2)
	added, _ := shared.NewHLC(now.Add(-time.Hour), 1, "dev-a")
	taken, _ := shared.NewHLC(now.Add(-time.Minute), 1, "dev-b")

	return &snapshotStore{
		containers: []work.Container{
			{ID: hub, TenantID: tenant, Type: work.ContainerHub, Name: "Home"},
			{ID: first, TenantID: tenant, Type: work.ContainerCollection, ParentID: hub, Name: "Kitchen"},
			{ID: second, TenantID: tenant, Type: work.ContainerCollection, ParentID: hub, Name: "Garage"},
		},
		buckets: []work.Bucket{{ID: idAt('c', 1), TenantID: tenant, CollectionID: first, Name: "Todo"}},
		labels:  []work.Label{{ID: labelID, TenantID: tenant, CollectionID: first, Name: "urgent"}},
		items: []work.WorkItem{
			{ID: itemA, TenantID: tenant, CollectionID: first, Type: work.ItemTask, Title: "Fix the tap"},
			{ID: itemB, TenantID: tenant, CollectionID: second, Type: work.ItemTask, Title: "Oil the door"},
		},
		elements: []repository.ItemSetElement{
			{ItemID: itemA, CollectionID: first, Set: work.SetLabels,
				Element: work.SetElement{ElementID: labelID, AddedAt: added}},
			{ItemID: itemA, CollectionID: first, Set: work.SetLabels,
				Element: work.SetElement{ElementID: removed, AddedAt: added, RemovedAt: taken}},
		},
		comments: []repository.InCollection[work.Comment]{{
			Value:        work.Comment{ID: idAt('d', 1), TenantID: tenant, ItemID: itemA, AuthorID: account, Body: "Done?"},
			CollectionID: first,
		}},
		reminders: []repository.InCollection[work.Reminder]{{
			Value:        work.Reminder{ID: idAt('e', 1), TenantID: tenant, ItemID: itemA},
			CollectionID: first,
		}},
		recurrences: []repository.InCollection[work.RecurrenceRule]{{
			Value:        work.RecurrenceRule{ID: idAt('f', 1), TenantID: tenant, ItemID: itemA, RRULE: "FREQ=DAILY"},
			CollectionID: first,
		}},
		templates: []work.Template{{ID: idAt('0', 1), TenantID: tenant, Scope: work.TemplateScopeCollection, ScopeID: first, Name: "Move"}},
	}
}

func walking(t *testing.T, entries ...repository.Recorded) (PullChanges, fixture, *snapshotStore) {
	t.Helper()
	pull, f := pulling(t, entries...)
	store := workspace()
	pull.Snapshot = store
	return pull, f, store
}

// wholeWalk pulls from nothing to the delta cursor and returns every record in order, and the
// cursor the walk ended on.
func wholeWalk(t *testing.T, pull PullChanges, limit int, scopes ...Scope) ([]Record, Position) {
	t.Helper()
	var records []Record
	request := PullRequest{DeviceID: device, Limit: limit, Scopes: scopes}
	for pages := 0; ; pages++ {
		page, err := pull.Pull(t.Context(), actor(), request)
		if err != nil {
			t.Fatalf("pulling page %d: %v", pages, err)
		}
		records = append(records, page.Records...)
		if !page.More {
			if page.Cursor.Walking() {
				t.Fatalf("the walk ended on a walk cursor: %+v", page.Cursor)
			}
			return records, page.Cursor
		}
		if !page.Cursor.Walking() {
			t.Fatalf("a page with more ended on a delta cursor: %+v", page.Cursor)
		}
		request.Cursor = pull.Encode(page.Cursor)
		if pages > 50 {
			t.Fatalf("the walk does not end")
		}
	}
}

func entities(records []Record) []string {
	out := make([]string, 0, len(records))
	for _, record := range records {
		out = append(out, record.Entity)
	}
	return out
}

func TestTheWalkDeliversEveryKindInOrderAndEndsOnTheDeltaCursor(t *testing.T) {
	pull, _, _ := walking(t, entry(1, collectionA), entry(2, collectionA))

	records, cursor := wholeWalk(t, pull, 4)

	want := []string{
		"container", "container", "container", "bucket", "label", "item", "item",
		"item", "item", // the two set elements, as records of their entry
		"comment", "reminder", "recurrence_rule", "template",
		"workflow_scheme", // the workspace's, which every member reads
	}
	if got := entities(records); !slices.Equal(got, want) {
		t.Errorf("the walk delivered %v, want %v", got, want)
	}
	for _, record := range records {
		if record.Op != repository.Upsert || record.Payload == nil {
			t.Errorf("a walk record is not an UPSERT with a payload: %+v", record)
		}
	}
	// The cursor is the log's position *before* the first page: seq 2 was the head when the walk
	// began, and the delta resumes from there.
	if cursor.Seq != 2 || !cursor.IssuedAt.Equal(now) {
		t.Errorf("the walk ended on %+v, want the position taken at its start", cursor)
	}
}

// The acceptance criterion: a change that lands mid-walk is on the first delta, not lost between
// two pages.
func TestAChangeLandingMidWalkIsOnTheFirstDelta(t *testing.T) {
	pull, f, _ := walking(t, entry(1, collectionA))

	first, err := pull.Pull(t.Context(), actor(), PullRequest{DeviceID: device, Limit: 3})
	if err != nil {
		t.Fatalf("pulling the first page: %v", err)
	}
	if !first.More {
		t.Fatalf("the workspace fit in one page; the test needs a walk")
	}
	// Somebody edits while the device is still walking.
	f.changes.entries = append(f.changes.entries, entry(2, collectionA))

	cursor := first.Cursor
	for cursor.Walking() {
		page, err := pull.Pull(t.Context(), actor(),
			PullRequest{DeviceID: device, Limit: 3, Cursor: pull.Encode(cursor)})
		if err != nil {
			t.Fatalf("continuing the walk: %v", err)
		}
		cursor = page.Cursor
	}
	delta, err := pull.Pull(t.Context(), actor(), PullRequest{DeviceID: device, Cursor: pull.Encode(cursor)})
	if err != nil {
		t.Fatalf("pulling the delta: %v", err)
	}
	if !sameSeqs(seqs(delta.Records), []int64{2}) {
		t.Errorf("the first delta carries %v, want the change that landed mid-walk", seqs(delta.Records))
	}
}

// A member who may read one of two collections is told about that one and about nothing under
// the other - checked per record, by the container each row belongs to.
func TestAMemberWithPartialAccessGetsExactlyWhatTheyMayRead(t *testing.T) {
	pull, f, _ := walking(t)
	f.auth.allowed[collectionB] = false

	records, _ := wholeWalk(t, pull, 100)

	for _, record := range records {
		if record.ContainerID == collectionB {
			t.Errorf("a record under the hidden collection was delivered: %+v", record)
		}
	}
	items := 0
	for _, record := range records {
		if record.Entity == "item" && record.Payload["title"] != nil {
			items++
		}
	}
	if items != 1 {
		t.Errorf("%d entries delivered, want the one in the readable collection", items)
	}
}

// UC-WRK-48 check 4 on the walk: the initial sync sends a parent in another place's id to a reader
// of the parent's collection only; any other reader gets `part_of: {available: false}`.
func TestTheWalkSendsAParentInAnotherPlaceOnlyToItsReaders(t *testing.T) {
	for _, tc := range []struct {
		name     string
		readable bool
	}{{"a reader of the parent", true}, {"a reader without the parent's collection", false}} {
		t.Run(tc.name, func(t *testing.T) {
			pull, f, store := walking(t)
			parent := store.items[1].ID
			store.items[0].PartOf = parent
			f.auth.allowed[collectionB] = tc.readable

			records, _ := wholeWalk(t, pull, 100)

			var entry *Record
			for i := range records {
				if records[i].Entity == "item" && records[i].EntityID == store.items[0].ID && records[i].Payload["title"] != nil {
					entry = &records[i]
				}
			}
			if entry == nil {
				t.Fatalf("the entry naming the parent was not delivered")
			}
			if _, leaked := entry.Payload[workservice.PartOfCollectionKey]; leaked {
				t.Errorf("the parent's collection key travelled: %v", entry.Payload)
			}
			got, named := entry.Payload[work.FieldPartOfID]
			if tc.readable && got != parent.String() {
				t.Errorf("part_of_id = %v, want %s", got, parent)
			}
			if !tc.readable {
				if named {
					t.Errorf("part_of_id reached a reader without the parent's collection: %v", got)
				}
				if ref, _ := entry.Payload["part_of"].(map[string]any); ref["available"] != false {
					t.Errorf("part_of = %v, want available false", entry.Payload["part_of"])
				}
			}
		})
	}
}

func TestAWalkCursorRoundTripsAndIsRefusedWhenForged(t *testing.T) {
	pull, _, _ := walking(t)

	first, err := pull.Pull(t.Context(), actor(), PullRequest{DeviceID: device, Limit: 2})
	if err != nil {
		t.Fatalf("pulling: %v", err)
	}
	if first.Cursor.Kind != "container" || first.Cursor.After == "" {
		t.Errorf("the first page's cursor is %+v, want a walk position in the containers", first.Cursor)
	}

	// The next page resumes after exactly the last row handed out.
	second, err := pull.Pull(t.Context(), actor(),
		PullRequest{DeviceID: device, Limit: 2, Cursor: pull.Encode(first.Cursor)})
	if err != nil {
		t.Fatalf("pulling the second page: %v", err)
	}
	if second.Records[0].EntityID.String() <= first.Cursor.After {
		t.Errorf("the second page starts at %s, not after %s", second.Records[0].EntityID, first.Cursor.After)
	}

	// A kind this build does not walk is not resumable.
	_, err = pull.Pull(t.Context(), actor(),
		PullRequest{DeviceID: device, Cursor: pull.Encode(Position{Seq: 0, IssuedAt: now, Kind: "sticker"})})
	if got := shared.AsError(err).DetailCode; got != "sync.cursor_invalid" {
		t.Errorf("a forged kind was refused with %q", got)
	}
}

// The stream cannot resume a walk: a device that streamed from the middle of one would believe
// itself complete with half its state missing.
func TestTheStreamRefusesAWalkCursor(t *testing.T) {
	pull, f, _ := walking(t)
	first, err := pull.Pull(t.Context(), actor(), PullRequest{DeviceID: device, Limit: 2})
	if err != nil {
		t.Fatalf("pulling: %v", err)
	}

	_, err = f.stream.Resume(t.Context(), actor(), pull.Encode(first.Cursor))
	if got := shared.AsError(err).DetailCode; got != "sync.cursor_invalid" {
		t.Errorf("the stream took a walk cursor: %v", err)
	}
}

func TestAWalkOlderThanTheWindowStartsAgain(t *testing.T) {
	pull, _, _ := walking(t)
	stale := pull.Encode(Position{Seq: 0, IssuedAt: now.Add(-window - time.Hour), Kind: "item"})

	_, err := pull.Pull(t.Context(), actor(), PullRequest{DeviceID: device, Cursor: stale})
	if got := shared.AsError(err).DetailCode; got != "sync.cursor_too_old" {
		t.Errorf("a stale walk was refused with %q", got)
	}
}

func TestSetElementsTravelAsTheDeltaSpellsThem(t *testing.T) {
	pull, _, _ := walking(t)
	records, _ := wholeWalk(t, pull, 100)

	var sets []Record
	for _, record := range records {
		if record.Entity == "item" && record.Payload["set"] != nil {
			sets = append(sets, record)
		}
	}
	if len(sets) != 2 {
		t.Fatalf("%d set records, want two", len(sets))
	}
	present, absent := sets[0], sets[1]
	if present.Payload["op"] != "add" || present.Payload["set"] != "labels" ||
		present.Payload["element_id"] != idAt('b', 1).String() || present.HLC.Device != "dev-a" {
		t.Errorf("the present element travels as %+v under %s", present.Payload, present.HLC)
	}
	// The removed element travels as a removal under its removal tag, so that a device merging a
	// later re-add has the removal to compare it against.
	if absent.Payload["op"] != "remove" || absent.HLC.Device != "dev-b" {
		t.Errorf("the removed element travels as %+v under %s", absent.Payload, absent.HLC)
	}
}

func TestAScopeNarrowsTheWalkToo(t *testing.T) {
	pull, _, _ := walking(t)
	records, _ := wholeWalk(t, pull, 100, Scope{ContainerID: collectionB, Depth: DepthSelf})
	// The workspace's vocabulary travels in every scope; its own tests hold it.
	records = slices.DeleteFunc(records, func(r Record) bool { return r.Entity == "workflow_scheme" })

	if len(records) != 2 {
		t.Fatalf("%d records, want the collection and its one entry: %v", len(records), entities(records))
	}
	for _, record := range records {
		if record.ContainerID != collectionB {
			t.Errorf("a record outside the scope: %+v", record)
		}
	}
}

func TestThePageSizeIsHonouredAcrossKinds(t *testing.T) {
	pull, _, store := walking(t)
	records, _ := wholeWalk(t, pull, 5)
	if len(records) != 14 {
		t.Fatalf("%d records, want the whole workspace", len(records))
	}
	// Three full pages and a short last one, each filled across kind boundaries.
	page, err := pull.Pull(t.Context(), actor(), PullRequest{DeviceID: device, Limit: 5})
	if err != nil {
		t.Fatalf("pulling: %v", err)
	}
	if got := entities(page.Records); !slices.Equal(got, []string{"container", "container", "container", "bucket", "label"}) {
		t.Errorf("the first page is %v", got)
	}
	if store.reads == 0 {
		t.Errorf("the store was never read")
	}
}

func TestAnInstallationWithoutASnapshotRefusesANullCursor(t *testing.T) {
	pull, _ := pulling(t)
	_, err := pull.Pull(t.Context(), actor(), PullRequest{DeviceID: device})
	if got := shared.AsError(err).DetailCode; got != "sync.initial_sync_unavailable" {
		t.Errorf("refused with %q", got)
	}
}

func TestAWalkRecordDescribesTheWholeObject(t *testing.T) {
	pull, _, _ := walking(t)
	records, _ := wholeWalk(t, pull, 100)

	for _, record := range records {
		switch record.Entity {
		case "container":
			if record.Payload["id"] != record.EntityID.String() || record.Payload["name"] == nil {
				t.Errorf("the container record is not the whole object: %v", record.Payload)
			}
		case "item":
			if record.Payload["set"] != nil {
				continue
			}
			if record.Payload["title"] == nil || record.Payload["collection_id"] == nil ||
				record.Payload["completion"] == nil {
				t.Errorf("the entry record is not the whole object: %v", record.Payload)
			}
		case "template":
			if record.Payload["nodes"] == nil {
				t.Errorf("the template record has no tree: %v", record.Payload)
			}
		}
		if record.Seq != 0 || !record.OccurredAt.Equal(now) {
			t.Errorf("a walk record is dated %v at seq %d, want the walk's start", record.OccurredAt, record.Seq)
		}
	}
	if !strings.HasPrefix(records[0].Payload["id"].(string), "01936f2a") {
		t.Errorf("the first record is %v", records[0].Payload)
	}
}

// A run of rows the caller may not read that happens to fill a batch does not end the kind: the
// walk stays on it, past those rows, until it is genuinely exhausted. Found by the shared
// integration database, where one tenant's containers outnumber any page.
func TestAFullBatchOfWithheldRowsDoesNotEndTheKind(t *testing.T) {
	pull, f, store := walking(t)
	// Six hubs the caller may not read, sorting before the fixture's own containers (…00b1 to …00b6
	// against the fixture's …00c1 and up).
	for i := 1; i <= 6; i++ {
		id := shared.MustParseID("01936f2a-7c1e-7000-8000-0000000000b" + strconv.Itoa(i))
		store.containers = append([]work.Container{{ID: id, TenantID: tenant, Type: work.ContainerHub}}, store.containers...)
		f.auth.allowed[id] = false
	}
	slices.SortFunc(store.containers, func(a, b work.Container) int {
		return strings.Compare(a.ID.String(), b.ID.String())
	})

	records, _ := wholeWalk(t, pull, 3)
	containers := 0
	for _, record := range records {
		if record.Entity == "container" {
			containers++
		}
	}
	if containers != 3 {
		t.Errorf("%d containers delivered, want the fixture's three behind the withheld run", containers)
	}
}

// The snapshot is the page sequence with the pages joined (SY-C): the same records in the
// same order, and the same cursor at the end.
func TestTheSnapshotAnswersWhatThePageSequenceAnswers(t *testing.T) {
	pull, _, _ := walking(t, entry(1, collectionA), entry(2, collectionA))

	paged, pagedCursor := wholeWalk(t, pull, 4)
	var streamed []Record
	cursor, err := pull.WalkAll(t.Context(), actor(), SnapshotRequest{DeviceID: device}, func(record Record) error {
		streamed = append(streamed, record)
		return nil
	})
	if err != nil {
		t.Fatalf("the snapshot: %v", err)
	}
	if !slices.Equal(entities(streamed), entities(paged)) {
		t.Errorf("the snapshot delivered %v, the pages %v", entities(streamed), entities(paged))
	}
	for i := range streamed {
		if streamed[i].EntityID != paged[i].EntityID || streamed[i].Entity != paged[i].Entity {
			t.Errorf("record %d: the snapshot has %s %s, the pages %s %s", i,
				streamed[i].Entity, streamed[i].EntityID, paged[i].Entity, paged[i].EntityID)
		}
	}
	if cursor.Walking() || cursor.Seq != pagedCursor.Seq || !cursor.IssuedAt.Equal(pagedCursor.IssuedAt) {
		t.Errorf("the snapshot ended on %+v, the pages on %+v", cursor, pagedCursor)
	}
}

// A member with partial access gets exactly what they may read, from the snapshot as from the
// pages; and a scope narrows the snapshot too.
func TestTheSnapshotIsNarrowedByPermissionAndByScope(t *testing.T) {
	pull, f, _ := walking(t)
	f.auth.allowed[collectionB] = false

	var records []Record
	if _, err := pull.WalkAll(t.Context(), actor(), SnapshotRequest{DeviceID: device}, func(record Record) error {
		records = append(records, record)
		return nil
	}); err != nil {
		t.Fatalf("the snapshot: %v", err)
	}
	for _, record := range records {
		if record.ContainerID == collectionB {
			t.Errorf("a record under the hidden collection was streamed: %+v", record)
		}
	}
	paged, _ := wholeWalk(t, pull, 100)
	if len(records) != len(paged) {
		t.Errorf("the snapshot streamed %d records, the pages %d", len(records), len(paged))
	}

	var scoped []Record
	if _, err := pull.WalkAll(t.Context(), actor(), SnapshotRequest{
		DeviceID: device, Scopes: []Scope{{ContainerID: collectionA, Depth: DepthSelf}},
	}, func(record Record) error {
		scoped = append(scoped, record)
		return nil
	}); err != nil {
		t.Fatalf("the scoped snapshot: %v", err)
	}
	pagedScoped, _ := wholeWalk(t, pull, 100, Scope{ContainerID: collectionA, Depth: DepthSelf})
	if len(scoped) != len(pagedScoped) || len(scoped) >= len(records) {
		t.Errorf("the scoped snapshot streamed %d records, the pages %d, everything %d", len(scoped), len(pagedScoped), len(records))
	}
}

// A sink that fails ends the walk and no cursor is answered: a snapshot nobody read whole is not
// one to resume from.
func TestASnapshotThatDiesMidWalkAnswersNoCursor(t *testing.T) {
	pull, _, _ := walking(t)

	seen := 0
	cursor, err := pull.WalkAll(t.Context(), actor(), SnapshotRequest{DeviceID: device}, func(Record) error {
		seen++
		if seen == 2 {
			return errors.New("the connection went")
		}
		return nil
	})
	if err == nil || cursor != (Position{}) {
		t.Errorf("the snapshot answered %+v, %v after the sink died", cursor, err)
	}
}

func TestASnapshotNeedsADeviceAndASnapshotReader(t *testing.T) {
	pull, _, _ := walking(t)
	if _, err := pull.WalkAll(t.Context(), actor(), SnapshotRequest{}, func(Record) error { return nil }); !errors.Is(err, shared.ErrValidation) {
		t.Errorf("no device: %v", err)
	}
	pull.Snapshot = nil
	if _, err := pull.WalkAll(t.Context(), actor(), SnapshotRequest{DeviceID: device}, func(Record) error { return nil }); !errors.Is(err, shared.ErrUnavailable) {
		t.Errorf("no reader: %v", err)
	}
}

type skippedSignals struct{ kinds []string }

func (s *skippedSignals) KindSkipped(_ context.Context, kind string) { s.kinds = append(s.kinds, kind) }

// One kind whose read fails does not end the first synchronisation: the walk skips it, counts it,
// ends on the delta cursor with the kind named, and the next pull walks that kind again before it
// says the device is current (offline-sync.md §3.1).
func TestAKindWhoseReadFailsIsSkippedAndWalkedAgain(t *testing.T) {
	pull, _, store := walking(t, entry(1, collectionA))
	signals := &skippedSignals{}
	pull.Signals = signals
	store.labelsFail = errors.New("the label table is unreadable")

	records, cursor := wholeWalk(t, pull, 4)

	if slices.Contains(entities(records), "label") {
		t.Fatal("a kind whose read failed delivered records")
	}
	if !slices.Contains(entities(records), "item") || !slices.Contains(entities(records), "template") {
		t.Fatalf("the kinds after the failing one were not walked: %v", entities(records))
	}
	if cursor.Skipped != "label" || cursor.Seq != 1 {
		t.Fatalf("the walk ended on %+v, want the delta position naming the skipped label", cursor)
	}
	if !slices.Equal(signals.kinds, []string{"label"}) {
		t.Errorf("counted %v, want the one skipped kind", signals.kinds)
	}
	decoded, err := pull.Stream.Cursors.Decode(pull.Encode(cursor))
	if err != nil || decoded.Skipped != "label" {
		t.Fatalf("the skipped kind did not survive the cursor: %+v, %v", decoded, err)
	}

	// Still failing: the next pull tries once, says so again, and answers no more.
	again, err := pull.Pull(t.Context(), actor(), PullRequest{DeviceID: device, Cursor: pull.Encode(cursor)})
	if err != nil || again.More || again.Cursor.Skipped != "label" || len(again.SkippedKinds) != 1 {
		t.Fatalf("a pull while the kind still fails answered %+v, %v", again, err)
	}

	// Mended: the next pull delivers the kind and the cursor names nothing skipped.
	store.labelsFail = nil
	mended, err := pull.Pull(t.Context(), actor(), PullRequest{DeviceID: device, Cursor: pull.Encode(again.Cursor)})
	if err != nil {
		t.Fatal(err)
	}
	if got := entities(mended.Records); !slices.Equal(got, []string{"label"}) {
		t.Errorf("the pull after the mend delivered %v, want the label", got)
	}
	if mended.More || mended.Cursor.Walking() || mended.Cursor.Skipped != "" || mended.Cursor.Seq != 1 {
		t.Errorf("the pull after the mend ended on %+v (more %v)", mended.Cursor, mended.More)
	}
}

// A cancelled request is not a failing kind: the walk ends with the error, as before.
func TestACancelledWalkIsNotASkip(t *testing.T) {
	pull, _, store := walking(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	store.labelsFail = context.Canceled
	if _, err := pull.Pull(ctx, actor(), PullRequest{DeviceID: device}); err == nil {
		t.Error("a cancelled walk answered a page")
	}
}
