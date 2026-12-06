// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"strconv"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/i18n"
	"github.com/Jersyfi/hubtask/core/port/queue"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	AddColumnsName = "AddColumns"

	// ColumnsAddedAction is the audit code of a list given columns.
	ColumnsAddedAction audit.Action = "board.columns_added"
)

// AddColumns gives a list columns (application.md §2.7, domain-model.md §3.5a): an open and a done
// column, the board level's completed entries in the done one and the open ones in the other. It
// never touches a view: what a collection shows is its views', and columns are its structure.
type AddColumns struct {
	Columns  BucketWriter
	Workflow WorkflowGate
	// Workspaces and Renderer name the two columns in the acting account's language, else the
	// workspace's, as a new collection's starting columns are named.
	Workspaces WorkspaceReader
	Renderer   i18n.Renderer
	// Placement's job places the entries above its InlineUpTo, as a change of the board's level
	// does; without a queue the request places them all.
	Placement BoardPlacement
}

// columnsAdded is what an addition did: the columns made, the entries placed - in the request or
// by the job - and whether the job places them, with its id.
type columnsAdded struct {
	created, placed int
	queued          bool
	job             shared.ID
}

// Execute gives the collection its two columns and answers the collection.
func (h AddColumns) Execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID) (domain.Container, error) {
	collection, _, err := h.execute(ctx, actor, collectionID)
	return collection, err
}

// execute gives the collection its two columns and answers it with the job placing its entries,
// zero where the request placed them.
func (h AddColumns) execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID) (domain.Container, shared.ID, error) {
	var job shared.ID
	collection, err := h.Columns.changeColumns(ctx, actor, collectionID, ColumnsAddedAction, h.Workflow,
		func(ctx context.Context, collection domain.Container, board domain.Board, now time.Time) error {
			if len(board.Columns) > 0 {
				return shared.ErrConflict.WithDetail("board.columns_exist")
			}
			added, err := h.add(ctx, actor, collection, now)
			if err != nil {
				return err
			}
			job = added.job
			placing := "INLINE"
			if added.queued {
				placing = "QUEUED"
			}
			return recordColumnsAudit(ctx, h.Columns, actor, ColumnsAddedAction, collection.ID, now,
				audit.Change{Field: "columns_created", Classification: audit.Open, To: strconv.Itoa(added.created)},
				audit.Change{Field: "entries_placed", Classification: audit.Open, To: strconv.Itoa(added.placed)},
				audit.Change{Field: "board_placement", Classification: audit.Open, To: placing},
			)
		})
	if err != nil {
		return domain.Container{}, job, err
	}
	return collection, job, nil
}

// add makes the open and the done column and places the board level's entries in them, or queues
// the board placement where they are more than the request places itself.
func (h AddColumns) add(ctx context.Context, actor appshared.ActorContext, collection domain.Container, now time.Time) (columnsAdded, error) {
	w := h.Columns
	locale := ""
	if h.Workspaces != nil {
		workspace, err := h.Workspaces.Find(ctx)
		if err != nil {
			return columnsAdded{}, err
		}
		locale = workspace.DefaultLocale
	}
	locale = actor.NamingLocale(locale)
	name := func(code string) string {
		if h.Renderer == nil {
			return code
		}
		return h.Renderer.Render(locale, code, nil)
	}
	var added columnsAdded
	orderKey := ""
	var columns []domain.Bucket
	for _, start := range []domain.StartingColumn{
		{NameCode: "seed.bucket.open", ColorToken: "slate"},
		{NameCode: "seed.bucket.done", ColorToken: "green", IsDoneBucket: true},
	} {
		var err error
		if orderKey, err = service.OrderKeyAfter(orderKey); err != nil {
			return columnsAdded{}, err
		}
		column, err := w.addColumn(ctx, actor, collection, domain.NewBucketInput{
			Name: name(start.NameCode), OrderKey: orderKey, IsDoneBucket: start.IsDoneBucket, ColorToken: start.ColorToken,
			Text: w.Text,
		}, now)
		if err != nil {
			return columnsAdded{}, err
		}
		columns = append(columns, column)
		added.created++
	}
	open, done := columns[0].ID, columns[1].ID
	level, err := w.Boards.Level(ctx, collection.ID)
	if err != nil {
		return columnsAdded{}, err
	}
	if h.Placement.Jobs != nil {
		cells, err := w.Boards.Statuses.Cells(ctx, collection.ID, level)
		if err != nil {
			return columnsAdded{}, err
		}
		reached := 0
		for _, cell := range cells {
			reached += cell.Count
		}
		if reached > h.Placement.inlineUpTo() {
			job, err := h.Placement.Jobs.Enqueue(ctx, queue.BoardPlacement(actor.TenantID, collection.ID, []shared.ID{collection.ID}))
			if err != nil {
				return columnsAdded{}, err
			}
			added.placed, added.queued, added.job = reached, true, job
			return added, nil
		}
	}
	completed, err := w.Boards.Statuses.PlaceUnplaced(ctx, collection.ID, level, true, done, now)
	if err != nil {
		return columnsAdded{}, err
	}
	opened, err := w.Boards.Statuses.PlaceUnplaced(ctx, collection.ID, level, false, open, now)
	if err != nil {
		return columnsAdded{}, err
	}
	added.placed = len(completed) + len(opened)
	if err := w.recordEntries(ctx, actor, collection.ID, completed, domain.FieldBucketID, done.String()); err != nil {
		return columnsAdded{}, err
	}
	return added, w.recordEntries(ctx, actor, collection.ID, opened, domain.FieldBucketID, open.String())
}

// changeColumns runs a change of a collection's columns: STRUCTURE at the collection asked with
// the action, then in one transaction a writable collection, no workflow running for its tasks,
// and write with the collection and its board. It answers the collection.
func (w BucketWriter) changeColumns(
	ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, action audit.Action, gate WorkflowGate,
	write func(ctx context.Context, collection domain.Container, board domain.Board, now time.Time) error,
) (domain.Container, error) {
	var collection domain.Container
	if err := w.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		collection, err = w.Containers.Find(ctx, collectionID)
		return err
	}); err != nil {
		return domain.Container{}, err
	}
	if err := w.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionStructure, Path: containerPath(collection),
		Action: action, TokenScope: bucketsWrite, TargetType: containerTarget, TargetID: collectionID,
	}); err != nil {
		return domain.Container{}, err
	}
	err := w.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if collection, err = w.Containers.Find(ctx, collectionID); err != nil {
			return err
		}
		if err := collection.EnsureEditable(); err != nil {
			return err
		}
		if collection.Type != domain.ContainerCollection {
			return shared.ErrValidation.WithDetail("board.no_columns")
		}
		_, runs, err := gate.InForce(ctx, collection, domain.EntryTypeKeyOf(domain.WorkItem{Type: domain.ItemTask}))
		if err != nil {
			return err
		}
		if runs {
			return shared.ErrConflict.WithDetail("board.workflow_runs")
		}
		board, err := w.Boards.Of(ctx, collectionID)
		if err != nil {
			return err
		}
		return write(ctx, collection, board, w.Clock.Now())
	})
	if err != nil {
		return domain.Container{}, err
	}
	return collection, nil
}

// addColumn puts a new column on a board with what creating one owes: the event and the change for
// offline clients.
func (w BucketWriter) addColumn(
	ctx context.Context, actor appshared.ActorContext, collection domain.Container, input domain.NewBucketInput, now time.Time,
) (domain.Bucket, error) {
	input.ID, input.TenantID, input.CollectionID, input.Text = w.IDs.NewID(), actor.TenantID, collection.ID, w.Text
	column, err := domain.NewBucket(input)
	if err != nil {
		return domain.Bucket{}, err
	}
	if err := w.Buckets.Insert(ctx, column); err != nil {
		return domain.Bucket{}, err
	}
	announcement, err := event.NewBucketCreated(w.IDs.NewID(), column, event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now, event.Cause{})
	if err != nil {
		return domain.Bucket{}, err
	}
	if err := w.Events.Append(ctx, announcement); err != nil {
		return domain.Bucket{}, err
	}
	return column, (CreateBucket{Changes: w.Changes, HLC: w.HLC, Text: w.Text}).recordChange(ctx, column, collection, actor, announcement.Payload)
}

// recordColumnsAudit writes a change of the columns' evidence: counts and levels, nothing a person
// typed (rule 10).
func recordColumnsAudit(
	ctx context.Context, w BucketWriter, actor appshared.ActorContext, action audit.Action, collectionID shared.ID,
	now time.Time, changes ...audit.Change,
) error {
	return w.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: now,
		Action: action, Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: containerTarget, TargetID: collectionID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(changes...),
	})
}

// Descriptor is the catalogue entry.
func (h AddColumns) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       AddColumnsName,
		Permission: service.PermissionStructure,
		Summary: "Gives a list columns: an open and a done column, the completed entries of the " +
			"board's level in the done one and the open ones in the other - in the request up to " +
			"limits.max_relevel_sync entries, more by a job, answered as board_placement_queued with its job_id. The collection's views and saved views " +
			"stay as they are. Refused while a workflow runs for tasks there (board.workflow_runs) " +
			"and where the collection has columns (board.columns_exist).",
		SideEffects: "Creates the two columns, places the entries, announces each column's creation, " +
			"records them for offline clients and writes an audit entry with the counts.",
		TokenScope: bucketsWrite,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection."},
		},
		Audit: usecase.AuditDeclaration{
			Action: ColumnsAddedAction, TargetType: containerTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "a collection's columns are its structure; an entry placed in a column keeps its " +
				"completion, and its change is recorded for offline clients.",
		},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			collectionID, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			collection, job, err := h.execute(ctx, actor, collectionID)
			if err != nil {
				return nil, err
			}
			out := containerOutput(collection)
			boardJobOutput(out, job)
			return out, nil
		}),
	}
}
