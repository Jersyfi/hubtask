// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package timekeeping

import (
	"context"

	trail "github.com/Jersyfi/hubtask/core/application/service/audit"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/timekeeping"
)

// ListTimeRecordHistoryName is the use case's name.
const ListTimeRecordHistoryName = "ListTimeRecordHistory"

// ListTimeRecordHistory reads a time record's history from the trail, for whoever reads the record:
// its person, and whoever approves time at its place where the workspace shows more than sums.
type ListTimeRecordHistory struct {
	Keeper  Keeper
	History trail.ObjectHistory
}

// Execute reads one page; a record the caller may not read is not found (T-04).
func (h ListTimeRecordHistory) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID, cursor string, size int) (trail.Page, error) {
	k := h.Keeper
	if err := person(actor); err != nil {
		return trail.Page{}, err
	}
	if id.IsZero() {
		return trail.Page{}, invalid("/record_id", "time.record_required")
	}
	var r domain.Record
	at := place{}
	if err := k.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if r, err = k.Store.FindRecord(ctx, id); err != nil || r.AccountID == actor.AccountID || r.EntryID.IsZero() {
			return err
		}
		summaries, err := k.References.Entries(ctx, []shared.ID{r.EntryID})
		if len(summaries) > 0 {
			at = place{hub: summaries[0].HubID, collection: summaries[0].CollectionID}
		}
		return err
	}); err != nil {
		return trail.Page{}, err
	}
	if r.AccountID != actor.AccountID {
		if err := h.approver(ctx, actor, at); err != nil {
			return trail.Page{}, err
		}
	}
	var page trail.Page
	err := k.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		page, err = h.History.Read(ctx, trail.HistoryQuery{TargetType: recordTarget, TargetID: r.ID, Cursor: cursor, Size: size})
		return err
	})
	return page, err
}

// approver lets another person's record be read where the reader approves time at its place and
// the workspace shows records rather than sums; otherwise the record is not found.
func (h ListTimeRecordHistory) approver(ctx context.Context, actor appshared.ActorContext, at place) error {
	policy, err := h.Keeper.policy(ctx, actor)
	if err != nil {
		return err
	}
	allowed, err := h.Keeper.approves(ctx, actor, []place{at}, RecordsReadAction, itemsRead)
	if err != nil {
		return err
	}
	if policy.Visibility == domain.VisibilityAggregated || len(allowed) == 0 || !allowed[0] {
		return shared.ErrNotFound.WithDetail("time.record_not_found")
	}
	return nil
}

// Descriptor is the catalogue entry.
func (h ListTimeRecordHistory) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListTimeRecordHistoryName,
		Summary: "A time record's history, newest first: who logged, changed, corrected, trashed or restored it, " +
			"and when. Read from the audit trail without the request's context; a value only as the entry holds " +
			"it. Readable by the record's person and by whoever approves time at its place where the workspace " +
			"shows more than sums; to anybody else it is not found.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead, ReadOnly: true,
		JudgedAtWorkspace: "names a time record, which the gate does not locate: judged at the workspace.",
		Input:             trail.HistoryFields(usecase.Field{Name: "record_id", Kind: usecase.KindID, Required: true, Description: "The time record."}),
		Audit:             usecase.AuditDeclaration{Action: RecordsReadAction},
		Handler:           trail.HistoryHandler("record_id", h.Execute),
	}, recordTarget)
}
