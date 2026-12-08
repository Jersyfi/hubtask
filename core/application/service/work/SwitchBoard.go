// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"strconv"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/i18n"
)

const (
	SwitchBoardName = "SwitchBoard"

	// BoardSwitchedAction is the audit code of a list becoming a board or a board a list again.
	BoardSwitchedAction audit.Action = "board.switched"
)

// errDryRun rolls a dry run's transaction back once it has counted.
var errDryRun = errors.New("board switch: dry run")

// SwitchBoard moves a collection's tasks between a list and a board without a workflow (L0 ↔ L1,
// domain-model.md §3.5a), deprecated for AddColumns and RemoveColumns, which it maps to; it sets no
// layout. A dry run answers the counts and writes nothing.
type SwitchBoard struct {
	Columns  BucketWriter
	Workflow WorkflowGate
	// Workspaces and Renderer name the two columns in the switching account's language, else the
	// workspace's, as a new collection's starting columns are named.
	Workspaces WorkspaceReader
	Renderer   i18n.Renderer
	// Placement queues the placing of a large list's entries, as AddColumns does.
	Placement BoardPlacement
}

// BoardSwitch is what a switch did, or would do.
type BoardSwitch struct {
	DryRun                  bool
	Before, After           domain.StateMode
	Created, Removed, Moved int
}

// Execute switches the collection's tasks to the level to: COLUMNS adds columns as AddColumns does,
// NONE removes them as RemoveColumns does. Neither touches a view.
func (h SwitchBoard) Execute(
	ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, to domain.StateMode, dryRun bool,
) (BoardSwitch, error) {
	if to != domain.StateModeNone && to != domain.StateModeColumns {
		return BoardSwitch{}, shared.ErrValidation.WithDetail("board.level_unknown").
			WithFields(shared.FieldError{Path: "/to", Code: "board.level_unknown"})
	}
	var report BoardSwitch
	_, err := h.Columns.changeColumns(ctx, actor, collectionID, BoardSwitchedAction, h.Workflow,
		func(ctx context.Context, collection domain.Container, board domain.Board, now time.Time) error {
			report = BoardSwitch{DryRun: dryRun, Before: domain.StateModeOf(domain.ItemTask, false, len(board.Columns)), After: to}
			if report.Before == to {
				return shared.ErrConflict.WithDetail("board.level_unchanged")
			}
			if to == domain.StateModeColumns {
				added, err := AddColumns{
					Columns: h.Columns, Workspaces: h.Workspaces, Renderer: h.Renderer, Placement: h.Placement,
				}.add(ctx, actor, collection, now)
				if err != nil {
					return err
				}
				report.Created, report.Moved = added.created, added.placed
			} else {
				removed, moved, err := RemoveColumns{Columns: h.Columns}.remove(ctx, actor, collection, board, now)
				if err != nil {
					return err
				}
				report.Removed, report.Moved = removed, moved
			}
			if dryRun {
				return errDryRun
			}
			return h.recordAudit(ctx, actor, collectionID, report, now)
		})
	if err != nil && !errors.Is(err, errDryRun) {
		return BoardSwitch{}, err
	}
	return report, nil
}

// recordAudit writes the switch's evidence: the levels and counts, nothing a person typed.
func (h SwitchBoard) recordAudit(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, report BoardSwitch, now time.Time) error {
	return recordColumnsAudit(ctx, h.Columns, actor, BoardSwitchedAction, collectionID, now,
		audit.Change{Field: "state_mode", Classification: audit.Open, From: string(report.Before), To: string(report.After)},
		audit.Change{Field: "columns_created", Classification: audit.Open, To: strconv.Itoa(report.Created)},
		audit.Change{Field: "columns_removed", Classification: audit.Open, To: strconv.Itoa(report.Removed)},
		audit.Change{Field: "entries_placed", Classification: audit.Open, To: strconv.Itoa(report.Moved)},
	)
}

// Descriptor is the catalogue entry.
func (h SwitchBoard) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       SwitchBoardName,
		Permission: service.PermissionStructure,
		Summary: "Deprecated: use AddColumns and RemoveColumns; it sets no layout. " +
			"Shows a collection's tasks as a board without a workflow, or as a list again. To " +
			"COLUMNS: an open and a done column, the completed entries in the done one and the open " +
			"ones in the other. To NONE: the columns are taken off, the done column last, and every " +
			"entry keeps its completion. Refused while a workflow runs for tasks there " +
			"(board.workflow_runs) and where the tasks already stand that way (board.level_unchanged). " +
			"A dry run counts and writes nothing.",
		SideEffects: "Creates or deletes the columns, places the entries, announces each column's " +
			"creation or deletion, records them for offline clients and writes an audit entry with the counts.",
		TokenScope: bucketsWrite,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection."},
			{Name: "to", Kind: usecase.KindString, Required: true, Description: "NONE for a list, COLUMNS for a board."},
			{Name: "dry_run", Kind: usecase.KindBool, Description: "Count only; write nothing."},
		},
		Audit: usecase.AuditDeclaration{
			Action: BoardSwitchedAction, TargetType: containerTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "a collection's board is its configuration; an entry placed in a column or out of one " +
				"keeps its completion, and its change is recorded for offline clients.",
		},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			collectionID, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			report, err := h.Execute(ctx, actor, collectionID, domain.StateMode(in.String("to")), in.Bool("dry_run"))
			if err != nil {
				return nil, err
			}
			return usecase.Output{
				"dry_run": report.DryRun, "level_before": string(report.Before), "level_after": string(report.After),
				"columns_created": report.Created, "columns_removed": report.Removed, "entries_placed": report.Moved,
			}, nil
		}),
	}
}
