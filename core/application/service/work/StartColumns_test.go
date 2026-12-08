// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

type startedColumns struct {
	inserted []domain.Bucket
	err      error
}

func (b *startedColumns) Insert(_ context.Context, bucket domain.Bucket) error {
	if b.err != nil {
		return b.err
	}
	b.inserted = append(b.inserted, bucket)
	return nil
}

type workspaces struct {
	locale string
	err    error
}

func (w workspaces) Find(context.Context) (identity.Workspace, error) {
	return identity.Workspace{Tenant: identity.Tenant{ID: tenantID, DefaultLocale: w.locale}}, w.err
}

// Answers the locale and the code it was asked for, so a test reads which catalogue a name came from.
type echoRenderer struct{}

func (echoRenderer) Render(locale, code string, _ map[string]string) string {
	return locale + ":" + code
}

func boardOn(defaultView domain.ViewLayout) domain.StructureValues {
	return domain.StructureValues{Views: &domain.Views{
		Offered: []domain.ViewLayout{domain.ViewListCollapsed, domain.ViewKanban}, Default: defaultView,
	}}
}

func collectionUnder() domain.Container {
	return domain.Container{ID: "01a1699d-0000-7000-8000-00000000c011", TenantID: tenantID,
		Type: domain.ContainerCollection, ParentID: hubID}
}

// A board offered beside a list that is the default view starts as a list: no columns until
// someone shows it as a board (domain-model.md §3.5a).
func TestABoardThatIsNotTheDefaultViewStartsWithoutColumns(t *testing.T) {
	h := newHarness()
	store := &startedColumns{}
	h.handler.Buckets, h.handler.Workspaces, h.handler.Renderer = store, workspaces{locale: "de"}, echoRenderer{}
	if err := h.handler.startColumns(context.Background(), collectionUnder(), actor(), structured(boardOn(domain.ViewListCollapsed)), now); err != nil {
		t.Fatalf("starting the columns failed: %v", err)
	}
	if len(store.inserted) != 0 {
		t.Errorf("%d columns, want none", len(store.inserted))
	}
}

func TestANewCollectionStartsWithItsColumnsInTheWorkspacesLanguage(t *testing.T) {
	tests := []struct {
		name      string
		values    domain.StructureValues
		wantLimit int
	}{
		{"the board as the default view limits the work in progress", boardOn(domain.ViewKanban), domain.StartingWipLimit},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness()
			store := &startedColumns{}
			h.handler.Buckets, h.handler.Workspaces, h.handler.Renderer = store, workspaces{locale: "de"}, echoRenderer{}

			if err := h.handler.startColumns(context.Background(), collectionUnder(), actor(), structured(tc.values), now); err != nil {
				t.Fatalf("starting the columns failed: %v", err)
			}

			if len(store.inserted) != 3 {
				t.Fatalf("%d columns, want to do, in progress and done", len(store.inserted))
			}
			if got := store.inserted[0].Name; got != "de:seed.bucket.todo" {
				t.Errorf("the first column is named %q, want the workspace's words for to do", got)
			}
			// No limit is stored as none, never as a limit of zero.
			doing := store.inserted[1]
			if tc.wantLimit == 0 && doing.WipLimit != nil || tc.wantLimit > 0 && (doing.WipLimit == nil || *doing.WipLimit != tc.wantLimit) {
				t.Errorf("in progress carries the limit %v, want %d", doing.WipLimit, tc.wantLimit)
			}
			if !store.inserted[2].IsDoneBucket {
				t.Error("the last column does not complete what enters it")
			}
			if store.inserted[0].OrderKey >= store.inserted[1].OrderKey || store.inserted[1].OrderKey >= store.inserted[2].OrderKey {
				t.Errorf("the columns are not ranked in order: %q %q %q",
					store.inserted[0].OrderKey, store.inserted[1].OrderKey, store.inserted[2].OrderKey)
			}
			if len(h.events.appended) != 3 || h.events.appended[0].Type != event.BucketCreated {
				t.Errorf("%d events, want one BucketCreated per column", len(h.events.appended))
			}
			if len(h.changes.recorded) != 3 || h.changes.recorded[0].ContainerID != collectionUnder().ID {
				t.Errorf("%d change entries, want one per column under the collection", len(h.changes.recorded))
			}
		})
	}
}

func TestACollectionWithoutABoardStartsWithNoColumn(t *testing.T) {
	h := newHarness()
	store := &startedColumns{}
	h.handler.Buckets, h.handler.Workspaces, h.handler.Renderer = store, workspaces{locale: "de"}, echoRenderer{}
	values := domain.StructureValues{Views: &domain.Views{
		Offered: []domain.ViewLayout{domain.ViewListCollapsed}, Default: domain.ViewListCollapsed,
	}}

	if err := h.handler.startColumns(context.Background(), collectionUnder(), actor(), structured(values), now); err != nil {
		t.Fatalf("a list without a board failed: %v", err)
	}
	if len(store.inserted) != 0 || len(h.events.appended) != 0 {
		t.Errorf("a list without a board got %d columns", len(store.inserted))
	}
}

// A build without the startedColumns, the workspace or the renderer creates the collection with no column
// rather than failing it.
func TestABuildWithoutTheColumnsWiringCreatesNone(t *testing.T) {
	h := newHarness()
	if err := h.handler.startColumns(context.Background(), collectionUnder(), actor(), structured(boardOn(domain.ViewKanban)), now); err != nil {
		t.Fatalf("an unwired build failed: %v", err)
	}
	if len(h.events.appended) != 0 {
		t.Errorf("an unwired build announced %d columns", len(h.events.appended))
	}
}

func TestAFailureWhileStartingTheColumnsIsReturned(t *testing.T) {
	refused := errors.New("refused")
	tests := []struct {
		name           string
		startedColumns *startedColumns
		workspaces     workspaces
	}{
		{"the workspace cannot be read", &startedColumns{}, workspaces{err: refused}},
		{"a column cannot be written", &startedColumns{err: refused}, workspaces{locale: "en"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness()
			h.handler.Buckets, h.handler.Workspaces, h.handler.Renderer = tc.startedColumns, tc.workspaces, echoRenderer{}
			err := h.handler.startColumns(context.Background(), collectionUnder(), actor(), structured(boardOn(domain.ViewKanban)), now)
			if !errors.Is(err, refused) {
				t.Errorf("got %v, want the failure returned so the transaction rolls back", err)
			}
		})
	}
}

func structured(values domain.StructureValues) *domain.EffectiveStructure {
	return &domain.EffectiveStructure{Values: values}
}

// A collection created under a workflow for its tasks starts with one column per status, each
// showing its own, whatever its default view (§3.5a).
func TestACollectionUnderAWorkflowStartsWithAColumnPerStatus(t *testing.T) {
	h := newHarness()
	store := &startedColumns{}
	shown := &mapping{}
	h.handler.Buckets, h.handler.Workspaces, h.handler.Renderer = store, workspaces{locale: "de"}, echoRenderer{}
	h.handler.Statuses = shown
	h.handler.Workflow = WorkflowGate{Workflows: &workflowStore{
		rows:    []domain.Workflow{reviewWorkflow()},
		schemes: []domain.WorkflowScheme{{ContainerID: hubID, WorkflowKey: "review"}},
	}}

	if err := h.handler.startColumns(context.Background(), collectionUnder(), actor(), structured(boardOn(domain.ViewListCollapsed)), now); err != nil {
		t.Fatalf("starting the columns: %v", err)
	}
	statuses := reviewWorkflow().Published.Statuses
	if len(store.inserted) != len(statuses) || len(shown.rows) != len(statuses) {
		t.Fatalf("%d columns and %d mapped for %d statuses", len(store.inserted), len(shown.rows), len(statuses))
	}
	marked := false
	for i, status := range statuses {
		if shown.rows[i].BucketID != store.inserted[i].ID || shown.rows[i].Status != status.Key {
			t.Errorf("column %d shows %+v, want %s", i, shown.rows[i], status.Key)
		}
		if store.inserted[i].Name != status.Name {
			t.Errorf("column %d is named %q, want %q", i, store.inserted[i].Name, status.Name)
		}
		// The first done status's column is the one marked done.
		if want := status.Category.Completes() && !marked; store.inserted[i].IsDoneBucket != want {
			t.Errorf("column %d done %v, want %v", i, store.inserted[i].IsDoneBucket, want)
		}
		marked = marked || store.inserted[i].IsDoneBucket
	}
}

// UC-WRK-31 check 6: a new collection's starting columns are named in the creating person's
// account language, or the workspace's default where the account sets none - whatever language
// the request asked for.
func TestTheStartingColumnsFollowTheAccountElseTheWorkspace(t *testing.T) {
	tests := []struct {
		name, accountLocale, want string
	}{
		{"no account language takes the workspace's, not the request's", "", "de:seed.bucket.todo"},
		{"the account's language wins", "fr", "fr:seed.bucket.todo"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness()
			store := &startedColumns{}
			h.handler.Buckets, h.handler.Workspaces, h.handler.Renderer = store, workspaces{locale: "de"}, echoRenderer{}
			creator := actor()
			creator.Locale, creator.AccountLocale = "en", tc.accountLocale
			if tc.accountLocale != "" {
				creator.Locale = tc.accountLocale
			}
			if err := h.handler.startColumns(context.Background(), collectionUnder(), creator, structured(boardOn(domain.ViewKanban)), now); err != nil {
				t.Fatalf("starting the columns: %v", err)
			}
			if len(store.inserted) == 0 || store.inserted[0].Name != tc.want {
				t.Fatalf("columns %+v, want the first named %q", store.inserted, tc.want)
			}
		})
	}
}

// A template maps its workflows to its own types (story, bug), not to the system task: the new
// board's columns show the statuses of the board level's types, each status once, so the stories
// stand in the columns (#s5).
func TestABoardLevelsTypesWorkflowsGiveTheNewColumnsTheirStatuses(t *testing.T) {
	h := newHarness()
	store := &startedColumns{}
	shown := &mapping{}
	h.handler.Buckets, h.handler.Workspaces, h.handler.Renderer = store, workspaces{locale: "de"}, echoRenderer{}
	h.handler.Statuses = shown
	triage := reviewWorkflow()
	triage.Key, triage.Published.Statuses = "triage", []domain.WorkflowStatus{
		{Key: "todo", Name: "To do", Category: domain.CategoryTodo},
		{Key: "fixing", Name: "Fixing", Category: domain.CategoryInProgress},
		{Key: "done", Name: "Done", Category: domain.CategoryDone},
	}
	h.handler.Workflow = WorkflowGate{Workflows: &workflowStore{
		rows: []domain.Workflow{reviewWorkflow(), triage},
		schemes: []domain.WorkflowScheme{
			{ContainerID: hubID, EntryType: "story", WorkflowKey: "review"},
			{ContainerID: hubID, EntryType: "bug", WorkflowKey: "triage"},
		},
	}}
	values := boardOn(domain.ViewKanban)
	values.Levels = []domain.Level{{Key: "epics", Type: domain.ItemTask}, {Type: domain.ItemTask, Board: true}}
	values.EntryTypes = map[domain.ItemType][]string{domain.ItemTask: {"story", "bug"}}

	if err := h.handler.startColumns(context.Background(), collectionUnder(), actor(), structured(values), now); err != nil {
		t.Fatalf("starting the columns: %v", err)
	}
	want := []string{"todo", "review", "done", "rejected", "fixing"}
	if len(shown.rows) != len(want) || len(store.inserted) != len(want) {
		t.Fatalf("%d columns and %d mapped, want one per status of %v", len(store.inserted), len(shown.rows), want)
	}
	for i, status := range want {
		if shown.rows[i].Status != status || shown.rows[i].BucketID != store.inserted[i].ID {
			t.Errorf("column %d shows %+v, want %s", i, shown.rows[i], status)
		}
	}
}
