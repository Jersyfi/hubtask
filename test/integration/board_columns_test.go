// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// columnsCatalogue wires columns:add and columns:remove to the real adapters, with a board
// placement that places up to inline entries in the request.
func columnsCatalogue(ctx context.Context, t *testing.T, inline int) (*usecase.Registry, work.BoardPlacement) {
	t.Helper()
	_, placement := boardLevelCatalogue(ctx, t, inline, 10)
	columns := boardColumns(ctx, t)
	gate := work.WorkflowGate{Workflows: postgres.NewWorkflowRepository()}
	registry, err := usecase.NewRegistry(nil,
		work.AddColumns{Columns: columns, Workflow: gate, Placement: placement}.Descriptor(),
		work.RemoveColumns{Columns: columns, Workflow: gate}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry, placement
}

// Columns as the list's structure through REST on a real database (contract.md §6.2): adding
// gives an open and a done column holding the entries by completion and answers the collection;
// adding again is a conflict; removing takes them off and keeps completion; removing again is a
// conflict; another workspace's collection is not found either way.
func TestColumnsAreAddedAndRemovedThroughREST(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	registry, _ := columnsCatalogue(ctx, t, 0)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	open := seedOnBoard(ctx, t, tenantA, authorA, collection, "", false, "")
	done := seedOnBoard(ctx, t, tenantA, authorA, collection, "", true, "")
	as := administrator(tenantA, authorA)
	path := "/containers/" + collection.String() + "/columns:"

	stranger := administrator(tenantB, authorA)
	if answer := overRESTAs(ctx, t, registry, stranger, http.MethodPost, path+"add", ""); answer.Code != http.StatusNotFound {
		t.Errorf("another workspace added columns: %d %s", answer.Code, answer.Body)
	}
	if len(liveColumns(ctx, t, tenantA, collection)) != 0 {
		t.Fatal("another workspace's request made columns")
	}

	answer := overRESTAs(ctx, t, registry, as, http.MethodPost, path+"add", "")
	if answer.Code != http.StatusOK {
		t.Fatalf("adding answered %d: %s", answer.Code, answer.Body)
	}
	var container struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}
	if err := json.Unmarshal(answer.Body.Bytes(), &container); err != nil || container.ID != collection.String() {
		t.Fatalf("answered %s (%v), want the collection", answer.Body, err)
	}
	board := liveColumns(ctx, t, tenantA, collection)
	if len(board) != 2 || board[0].IsDoneBucket || !board[1].IsDoneBucket {
		t.Fatalf("columns %+v, want open then done", board)
	}
	if entry := readEntry(ctx, t, tenantA, open); entry.BucketID != board[0].ID {
		t.Errorf("the open entry stands in %s", entry.BucketID)
	}
	if entry := readEntry(ctx, t, tenantA, done); entry.BucketID != board[1].ID {
		t.Errorf("the completed entry stands in %s", entry.BucketID)
	}
	if again := overRESTAs(ctx, t, registry, as, http.MethodPost, path+"add", ""); again.Code != http.StatusConflict ||
		!strings.Contains(again.Body.String(), "board.columns_exist") {
		t.Errorf("adding again answered %d: %s", again.Code, again.Body)
	}

	if answer := overRESTAs(ctx, t, registry, stranger, http.MethodPost, path+"remove", ""); answer.Code != http.StatusNotFound {
		t.Errorf("another workspace removed columns: %d %s", answer.Code, answer.Body)
	}
	if answer := overRESTAs(ctx, t, registry, as, http.MethodPost, path+"remove", ""); answer.Code != http.StatusOK {
		t.Fatalf("removing answered %d: %s", answer.Code, answer.Body)
	}
	if len(liveColumns(ctx, t, tenantA, collection)) != 0 {
		t.Error("the columns stayed")
	}
	for id, completed := range map[shared.ID]bool{open: false, done: true} {
		if entry := readEntry(ctx, t, tenantA, id); !entry.BucketID.IsZero() || entry.Completion.IsCompleted != completed {
			t.Errorf("entry %s in %s, done %v", id, entry.BucketID, entry.Completion.IsCompleted)
		}
	}
	if again := overRESTAs(ctx, t, registry, as, http.MethodPost, path+"remove", ""); again.Code != http.StatusConflict ||
		!strings.Contains(again.Body.String(), "board.no_columns") {
		t.Errorf("removing again answered %d: %s", again.Code, again.Body)
	}
}

// Above the limit the request makes the columns and queues the board placement S1's level change
// uses; its run places the entries by completion.
func TestAddingColumnsToALargeListQueuesTheBoardPlacement(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	registry, placement := columnsCatalogue(ctx, t, 1)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	open := seedOnBoard(ctx, t, tenantA, authorA, collection, "", false, "")
	done := seedOnBoard(ctx, t, tenantA, authorA, collection, "", true, "")

	answer := overRESTAs(ctx, t, registry, administrator(tenantA, authorA), http.MethodPost,
		"/containers/"+collection.String()+"/columns:add", "")
	if answer.Code != http.StatusAccepted {
		t.Fatalf("adding answered %d: %s", answer.Code, answer.Body)
	}
	var job struct {
		JobID  string `json:"job_id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(answer.Body.Bytes(), &job); err != nil || job.JobID == "" || job.Status != "QUEUED" {
		t.Fatalf("answer %s (%v), want the queued job", answer.Body, err)
	}
	board := liveColumns(ctx, t, tenantA, collection)
	if len(board) != 2 {
		t.Fatalf("columns %+v, want two", board)
	}
	for _, id := range []shared.ID{open, done} {
		if entry := readEntry(ctx, t, tenantA, id); !entry.BucketID.IsZero() {
			t.Fatalf("entry %s stands in %s before the job ran", id, entry.BucketID)
		}
	}
	var queued int
	if err := adminPool(ctx, t).QueryRow(ctx,
		`SELECT count(*) FROM job WHERE kind = 'structure.board_placement' AND tenant_id = $1 AND payload->>'layer' = $2`,
		tenantA, collection.String()).Scan(&queued); err != nil || queued != 1 {
		t.Fatalf("%d placement jobs queued (%v), want one", queued, err)
	}
	var finished bool
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		finished, err = placement.Run(ctx, administrator(tenantA, authorA),
			work.BoardPlacementCommand{Layer: collection, Collections: []shared.ID{collection}}, created)
		return err
	}); err != nil || !finished {
		t.Fatalf("the run: %v, finished %v", err, finished)
	}
	if entry := readEntry(ctx, t, tenantA, open); entry.BucketID != board[0].ID {
		t.Errorf("the open entry stands in %s", entry.BucketID)
	}
	if entry := readEntry(ctx, t, tenantA, done); entry.BucketID != board[1].ID {
		t.Errorf("the completed entry stands in %s", entry.BucketID)
	}
}
