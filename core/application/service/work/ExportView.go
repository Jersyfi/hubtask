// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	viewrepo "github.com/Jersyfi/hubtask/core/application/repository/view"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/i18n"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	ExportViewName = "ExportView"

	// ViewExportedAction is the audit code. An export is a bulk read of somebody's work, which is
	// exactly the act an auditor asks about after the fact (audit.md §2).
	ViewExportedAction audit.Action = "view.exported"
)

// ExportView renders a saved view's result whole.
//
// The rows are selected here and rendered by whichever channel asked: a wire format is an
// adapter's business (project-structure.md §3), and the backend composes no document text of its
// own (rule 8). What this use case owes is the selection, the cap, and the honest statement that
// the cap was reached.
//
// The query executes under the **caller's** authorisation, exactly as reading the view does: two
// people exporting one shared view export two different files, and neither gets a row their role
// hides (T-04, T-05).
type ExportView struct {
	Views      viewrepo.SavedViews
	Containers repository.Containers
	Permits    Permitting
	// Query is the same use case an ad-hoc query goes through. Held rather than reimplemented:
	// an export that selected rows its own way would be a second answer to "what does this view
	// contain", and the two would drift.
	Query      QueryItems
	ItemLabels repository.ItemLabels
	Audit      audit.Sink
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	// Renderer words a system level nobody named in the rows' level name (UC-WRK-47 check 7); nil
	// writes its key.
	Renderer i18n.Renderer
	// Structure reads the ladder in force of each row's place, whose rung names the level name
	// prefers; unwired, the workspace's names alone.
	Structure StructureResolver
}

// ExportedView is what an export answers.
type ExportedView struct {
	View  view.SavedView
	Items []domain.WorkItem
	// Labels is the label identifiers per entry, so that a rendering that shows them does not
	// have to ask again.
	Labels map[shared.ID][]shared.ID
	// Truncated says the result reached view.MaxExportRows and there was more behind it.
	Truncated bool
	// PartOf is, per entry, its parent in another place where the reader may read that parent; an
	// entry whose parent is out of reach is absent (UC-WRK-48 check 2). Filled by a feed alone.
	PartOf map[shared.ID]shared.ID
	// TimeZone is the zone the selection ran under - the caller's own, or the feed owner's. It
	// decides nothing about which rows came back and everything about which day an all-day entry
	// falls on when one is rendered (i18n-l10n.md §4).
	TimeZone    string
	GeneratedAt time.Time
}

// Execute selects the rows.
//
// It walks the query's own pages rather than asking for one large one: the page size the whole
// product shares is 200, the statements are written and indexed for that, and an export is the
// one caller that wants all of them - so it asks repeatedly and stops at the cap. One page beyond
// the cap is what tells it there was more, which is why the walk stops on the first page that
// crosses it rather than on an exact count nobody asked the database for.
func (h ExportView) Execute(
	ctx context.Context, actor appshared.ActorContext, viewID shared.ID,
) (ExportedView, error) {
	if err := actor.RequireScope(viewsRead); err != nil {
		return ExportedView{}, err
	}
	if viewID.IsZero() {
		return ExportedView{}, shared.ErrValidation.
			WithDetail("views.view_id_required").
			WithFields(shared.FieldError{Path: "/view_id", Code: "views.view_id_required"})
	}

	var saved view.SavedView
	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := h.Views.Find(ctx, viewID)
		saved = found
		return err
	})
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return ExportedView{}, viewNotFound(viewID)
		}
		return ExportedView{}, err
	}

	exported, err := h.rows(ctx, actor, saved)
	if err != nil {
		return ExportedView{}, err
	}

	// In a transaction of its own, because that is what the audit sink needs and there is no
	// other one to join: the selection reads through the query's own read-only transactions, one
	// per page, and by the time the export is decided they have all closed.
	if err := h.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		return h.record(
			ctx, actor, saved, len(exported.Items), exported.Truncated, exported.GeneratedAt)
	}); err != nil {
		return ExportedView{}, err
	}
	return exported, nil
}

// Select is the selection without the audit entry, for a caller that polls: the CalDAV calendar
// fetches a view every quarter of an hour as its owner, exactly as the ICS feed does, and an audit
// row per poll would bury the entries somebody actually looks for (audit.md §2). The same
// visibility rule, the same walk, the same cap - only the record differs, which is why this is a
// method on the export rather than a second selection.
func (h ExportView) Select(
	ctx context.Context, actor appshared.ActorContext, viewID shared.ID,
) (ExportedView, error) {
	if err := actor.RequireScope(viewsRead); err != nil {
		return ExportedView{}, err
	}
	if viewID.IsZero() {
		return ExportedView{}, viewNotFound(viewID)
	}
	var saved view.SavedView
	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := h.Views.Find(ctx, viewID)
		saved = found
		return err
	})
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return ExportedView{}, viewNotFound(viewID)
		}
		return ExportedView{}, err
	}
	exported, err := h.rows(ctx, actor, saved)
	if err != nil {
		return ExportedView{}, err
	}
	return h.shown(ctx, actor, exported)
}

// shown is a selection as a calendar shows it: without the entries of a level their collection
// hides, and without a due date it hides - so an entry whose date is hidden is no member of the
// calendar, and a client's write that leaves DUE out clears nothing (domain-model.md §2). A
// calendar has no place for the mark a read carries; leaving out is what it can say. The export
// itself keeps everything: it is a copy of what is stored.
func (h ExportView) shown(
	ctx context.Context, actor appshared.ActorContext, exported ExportedView,
) (ExportedView, error) {
	marks, err := h.Query.Gate.marksOf(ctx, h.UnitOfWork, actor, exported.Items)
	if err != nil {
		return ExportedView{}, err
	}
	kept := make([]domain.WorkItem, 0, len(exported.Items))
	for _, item := range exported.Items {
		mark := marks[item.ID]
		if mark.Level {
			continue
		}
		kept = append(kept, shownInCalendar(item, mark))
	}
	exported.Items = kept
	return exported, nil
}

// shownInCalendar is an entry without the due date its collection hides.
func shownInCalendar(item domain.WorkItem, mark domain.EntryHidden) domain.WorkItem {
	if slices.Contains(mark.Capabilities, domain.CapabilityDueDate) {
		item.Due = nil
	}
	return item
}

// rows is the selection without the audit entry: the visibility question, the walk, and the
// labels. Shared with the calendar feed, which performs the same selection as its owner and
// records nothing per fetch - a subscription polls every quarter of an hour, and an audit row per
// poll would bury the entries somebody actually looks for (audit.md §2).
func (h ExportView) rows(
	ctx context.Context, actor appshared.ActorContext, saved view.SavedView,
) (ExportedView, error) {
	visible, err := viewVisibleTo(ctx, h.UnitOfWork, h.Containers, h.Permits, actor, saved)
	if err != nil {
		return ExportedView{}, err
	}
	if !visible {
		return ExportedView{}, viewNotFound(saved.ID)
	}

	items, truncated, err := h.walk(ctx, actor, saved)
	if err != nil {
		return ExportedView{}, err
	}

	// The labels every rendering may show, read once for the whole export rather than per page.
	carried, err := labelsOf(ctx, h.UnitOfWork, h.ItemLabels, actor, true, items)
	if err != nil {
		return ExportedView{}, err
	}

	return ExportedView{
		View: saved, Items: items, Labels: carried, Truncated: truncated,
		TimeZone: actor.TimeZone, GeneratedAt: h.Clock.Now(),
	}, nil
}

// walk runs the stored query page by page until the cap or the end.
func (h ExportView) walk(
	ctx context.Context, actor appshared.ActorContext, saved view.SavedView,
) ([]domain.WorkItem, bool, error) {
	// A summary over the whole workspace has no rows to export: refused by name here, since the
	// row query below would answer query.scope_required for a field the caller never sent.
	if workspace, _ := saved.Query["scope_workspace"].(bool); workspace {
		return nil, false, shared.ErrValidation.
			WithDetail("views.summary_not_exportable").
			WithFields(shared.FieldError{
				Path: "/query/scope_workspace", Code: "views.summary_not_exportable",
			})
	}
	spec, err := specOf(usecase.Input(saved.Query))
	if err != nil {
		// A stored query that no longer parses is a broken bookmark. It answers the grammar's own
		// code, which is what a client needs in order to say which field is the problem.
		return nil, false, err
	}
	return walkToCap(ctx, h.Query, actor, spec)
}

// walkToCap runs a query page by page until the cap or the end - the one walk both exports share,
// so that a saved view and the same question asked without saving it cannot export differently.
func walkToCap(
	ctx context.Context, query QueryItems, actor appshared.ActorContext, spec view.Spec,
) ([]domain.WorkItem, bool, error) {
	// The grouping a client draws with is not an export's business: a file is rows, and a query
	// asked to group answers groups instead of a page.
	spec.GroupBy = view.GroupBy{}
	spec.Size = MaxPageSize
	spec.Count = view.CountNone

	var items []domain.WorkItem
	for {
		result, err := query.Execute(ctx, actor, spec)
		if err != nil {
			return nil, false, err
		}
		items = append(items, result.Items...)

		if len(items) >= view.MaxExportRows {
			// The cap. Anything past it is dropped, and the caller is told - a truncation
			// somebody knows about is honest, and a silent one reads as "that is everything".
			return items[:view.MaxExportRows], true, nil
		}
		if !result.Info.HasMore {
			return items, false, nil
		}
		spec.Cursor = result.Info.NextCursor
	}
}

// record writes the audit entry. An export is a bulk read, so what it records is how much was
// read rather than what was in it: the rows are content and the count is not (rule 10).
func (h ExportView) record(
	ctx context.Context, actor appshared.ActorContext, saved view.SavedView,
	rows int, truncated bool, at time.Time,
) error {
	return h.Audit.Append(ctx, audit.Entry{
		TenantID:   saved.TenantID,
		OccurredAt: at,
		Action:     ViewExportedAction,
		Outcome:    audit.OutcomeSuccess,
		Severity:   audit.SeverityInfo,
		ActorKind:  actor.Kind,
		ActorID:    actor.AccountID,
		ActorLabel: actor.AccountName,
		TargetType: viewTarget,
		TargetID:   saved.ID,
		Context:    audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(
			audit.Change{Field: "rows", Classification: audit.Open, To: strconv.Itoa(rows)},
			audit.Change{Field: "truncated", Classification: audit.Open, To: boolText(truncated)},
		),
	})
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

// Descriptor is the catalogue entry.
func (h ExportView) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name: ExportViewName,
		Summary: "A saved view's result, whole, under the caller's own authorisation - two " +
			"people exporting one shared view export two different files. Synchronous and " +
			"bounded: at most max_export_rows entries, and a result that reached the cap says " +
			"so rather than pretending to be everything. The rows come back as entries; which " +
			"file they become is the channel's business, and REST offers CSV, JSON and ICS.",
		SideEffects: "Writes an audit entry, because an export is a bulk read of somebody's " +
			"work. Changes nothing.",
		TokenScope: viewsRead,
		ReadOnly:   true,
		Input: []usecase.Field{
			{
				Name: "view_id", Kind: usecase.KindID, Required: true,
				Description: "The saved view to export. One the caller may read - a view they " +
					"cannot see answers not found, exactly as reading it would.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: ViewExportedAction, TargetType: viewTarget,
			Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "Reading is not a change to an entry, and the item history is what changed.",
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h ExportView) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	viewID, err := in.ID("view_id")
	if err != nil {
		return nil, err
	}

	exported, err := h.Execute(ctx, actor, viewID)
	if err != nil {
		return nil, err
	}
	names, err := levelNames(ctx, actor, h.UnitOfWork, h.Query.Levels, h.Renderer)
	if err != nil {
		return nil, err
	}
	places, err := placeLevelNames(ctx, actor, h.UnitOfWork, h.Structure, exported.Items)
	if err != nil {
		return nil, err
	}
	return usecase.Output{
		"view_id": exported.View.ID.String(),
		// The view's own name, so that a calendar client can label the subscription and a
		// spreadsheet can be called something. Content, and answered only to somebody who may
		// already read the view.
		"view_name":    exported.View.Name,
		"generated_at": exported.GeneratedAt.UTC(),
		"count":        len(exported.Items),
		"truncated":    exported.Truncated,
		"rows":         withLevelNames(rowsOf(exported.Items, exported.Labels, nil), exported.Items, names, places),
	}, nil
}
