// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"errors"
	"slices"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

func newItemsExport(h *exportHarness) ExportItems {
	return ExportItems{
		Query: h.export.Query, ItemLabels: &itemLabels{}, Audit: h.audit,
		UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now),
	}
}

// itemsReader holds the scope an export of entries asks for.
func itemsReader() appshared.ActorContext {
	acting := actor()
	acting.Scopes = []string{itemsRead}
	return acting
}

func collectionQuery() usecase.Input {
	return usecase.Input{
		"scope_container_id": collectionID.String(),
		"filter":             map[string]any{"field": "is_completed", "op": "EQ", "value": false},
		"group_by":           map[string]any{"field": "assignee_id"},
	}
}

// A collection as it is filtered, exported without saving a view: rows, the count recorded
// against the collection, and nothing of their content in the record (rule 10).
func TestExportingAQueryAnswersItsRowsAndRecordsTheRead(t *testing.T) {
	h := newExportHarness(t)
	h.items.result = repository.ItemQueryResult{Items: exportedItems(3)}

	out, err := newItemsExport(h).Descriptor().Handler.Invoke(t.Context(), itemsReader(), collectionQuery())
	if err != nil {
		t.Fatalf("exporting failed: %v", err)
	}
	if out.Int("count") != 3 || out["truncated"] != false {
		t.Errorf("the projection is %+v", out)
	}
	if rows, ok := out["rows"].([]usecase.Output); !ok || len(rows) != 3 {
		t.Errorf("the rows came back as %+v", out["rows"])
	}

	// The query's own filter reached the walk, and its grouping did not: a file is rows.
	if len(h.items.searched) != 1 || h.items.searched[0].Spec.Filter == nil {
		t.Fatalf("the walk asked %+v", h.items.searched)
	}
	if !h.items.searched[0].Spec.GroupBy.IsZero() || h.items.searched[0].Spec.Size != MaxPageSize {
		t.Errorf("the walk asked for %+v", h.items.searched[0].Spec)
	}

	if len(h.audit.entries) != 1 || h.audit.entries[0].Action != ItemsExportedAction {
		t.Fatalf("the audit trail is %+v", h.audit.entries)
	}
	entry := h.audit.entries[0]
	if entry.TargetType != containerTarget || entry.TargetID != collectionID {
		t.Errorf("the entry names %s %s", entry.TargetType, entry.TargetID)
	}
	if recorded, _ := entry.Changes["rows"].(map[string]any); recorded["to"] != "3" {
		t.Errorf("the entry records %+v", entry.Changes)
	}
	if _, carried := entry.Changes["title"]; carried {
		t.Error("the audit entry carries a title")
	}
}

// The walk and the cap are the view export's: a query that reaches the cap says so.
func TestAQueryExportStopsAtTheCap(t *testing.T) {
	h := newExportHarness(t)
	pages := make([]repository.ItemQueryResult, 0)
	for written := 0; written < view.MaxExportRows+MaxPageSize; written += MaxPageSize {
		pages = append(pages, repository.ItemQueryResult{
			Items: exportedItems(MaxPageSize),
			Info:  repository.PageInfo{HasMore: true, NextCursor: "next"},
		})
	}
	h.items.queryPages = pages

	spec, err := specOf(collectionQuery())
	if err != nil {
		t.Fatal(err)
	}
	exported, err := newItemsExport(h).Execute(t.Context(), itemsReader(), spec)
	if err != nil {
		t.Fatalf("exporting failed: %v", err)
	}
	if len(exported.Items) != view.MaxExportRows || !exported.Truncated {
		t.Errorf("the export is %d rows (truncated=%v)", len(exported.Items), exported.Truncated)
	}
}

// The scope's own permission decides, once: a refusal is a refusal, nothing is read and nothing
// recorded (T-04).
func TestAQueryExportTheCallerMayNotReadIsRefused(t *testing.T) {
	h := newExportHarness(t)
	h.authorizer.err = shared.ErrForbidden
	h.items.result = repository.ItemQueryResult{Items: exportedItems(3)}

	_, err := newItemsExport(h).Descriptor().Handler.Invoke(t.Context(), itemsReader(), collectionQuery())
	if !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("refused as %v", err)
	}
	if len(h.items.searched) != 0 || len(h.audit.entries) != 0 {
		t.Errorf("a refused export read %d times and recorded %d entries",
			len(h.items.searched), len(h.audit.entries))
	}

	// A token without the scope exports nothing.
	h.authorizer.err = nil
	if _, err := newItemsExport(h).Descriptor().Handler.Invoke(t.Context(), feedActor(),
		collectionQuery()); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("a token without items:read answered %v", err)
	}

	// An unanchored query is refused by the grammar before anything is asked.
	if _, err := newItemsExport(h).Descriptor().Handler.Invoke(t.Context(), itemsReader(),
		usecase.Input{}); shared.AsError(err) == nil {
		t.Errorf("an export without a scope answered %v", err)
	}
}

// UC-WRK-47 check 7: each exported row carries the name of the level it stands on, from the
// workspace's levels in the reader's language - an own level's name, a system level's word where
// nobody named it - read once for the export.
func TestAnExportsRowsNameTheirLevel(t *testing.T) {
	h := newExportHarness(t)
	rows := exportedItems(3)
	rows[0].Level = "epic"
	rows[2].Type = domain.ItemWorkPackage
	h.items.result = repository.ItemQueryResult{Items: rows}
	levels := &listedLevels{rows: append(domain.SystemLevels(),
		domain.LevelDefinition{Key: "epic", Shape: domain.ItemTask, Rank: "Z0", Name: "Epic",
			Translations: map[string]domain.LevelText{"de": {Name: "Vorhaben"}}})}
	export := newItemsExport(h)
	export.Query.Levels, export.Renderer = levels, echoRenderer{}
	reader := itemsReader()
	reader.Locale = "de"

	out, err := export.Descriptor().Handler.Invoke(t.Context(), reader, collectionQuery())
	if err != nil {
		t.Fatalf("exporting failed: %v", err)
	}
	var names []any
	for _, row := range out["rows"].([]usecase.Output) {
		names = append(names, row["level_name"])
	}
	want := []any{"Vorhaben", "de:level.system.task", "de:level.system.work_package"}
	if !slices.Equal(names, want) {
		t.Errorf("level names %v, want %v", names, want)
	}
	if levels.lists != 1 {
		t.Errorf("the levels were read %d times, want once", levels.lists)
	}
}

// Concept §5 and UC-WRK-47 check 5: a row's level is named as its place names the rung - Scrum's
// *Story* for the system level task - and by the workspace's name only where the place gives none.
func TestAnExportsRowsNameTheLevelAsTheirPlaceDoes(t *testing.T) {
	h := newExportHarness(t)
	rows := exportedItems(2)
	rows[1].Type = domain.ItemWorkPackage
	h.items.result = repository.ItemQueryResult{Items: rows}
	h.containers.stored[hubID] = domain.Container{ID: hubID, TenantID: tenantID, Type: domain.ContainerHub, Name: "Team", OrderKey: "a0", Version: 1}
	h.containers.stored[collectionID] = domain.Container{
		ID: collectionID, TenantID: tenantID, Type: domain.ContainerCollection, ParentID: hubID, Name: "Backlog", OrderKey: "a0", Version: 1,
		Structure: domain.StructureLayer{Values: domain.StructureValues{Levels: []domain.Level{
			{Type: domain.ItemTask, Key: "task", Name: "Story", PluralName: "Stories", Children: []string{"work_package"}, Standalone: true},
			{Type: domain.ItemWorkPackage, Key: "work_package"},
		}}},
	}
	export := newItemsExport(h)
	export.Query.Levels, export.Renderer = &listedLevels{rows: domain.SystemLevels()}, echoRenderer{}
	export.Structure = StructureResolver{Containers: h.containers, Structures: newStructureStore(h.containers), Profiles: &profiles{rows: seededProfiles()}}

	reader := itemsReader()
	reader.Locale = "en"
	out, err := export.Descriptor().Handler.Invoke(t.Context(), reader, collectionQuery())
	if err != nil {
		t.Fatalf("exporting failed: %v", err)
	}
	var names []any
	for _, row := range out["rows"].([]usecase.Output) {
		names = append(names, row["level_name"])
	}
	if want := []any{"Story", "en:level.system.work_package"}; !slices.Equal(names, want) {
		t.Errorf("level names %v, want %v", names, want)
	}
}
