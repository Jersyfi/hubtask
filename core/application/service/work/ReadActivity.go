// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"

	activityrepo "github.com/Jersyfi/hubtask/core/application/repository/activity"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

const (
	ListActivityName = "ListActivity"

	// ActivityReadAction is the audit code of an attempted read, declared for the reason
	// ItemReadAction is: an ordinary read writes no entry, a refused one does. Its own code rather
	// than the entry's, because "who tried to read the history of this" is a question an auditor
	// asks separately from "who tried to read this" (audit.md §4).
	ActivityReadAction audit.Action = "item.activity_read"
)

// ListActivity reads one entry's history, newest first.
//
// The right to read the entry is the right to read what happened to it. There is no narrower
// permission and there should not be: the history says who moved a thing somebody can already see,
// and a separate right would be one more thing to get wrong for no protection gained
// (domain-model.md §3.2).
//
// Read-only throughout, which is not a detail: the transaction may be served by a read replica
// (multi-tenancy.md §7), and a read that opened a write transaction would pin it to the primary.
type ListActivity struct {
	History    activityrepo.History
	Items      repository.Items
	Containers repository.Containers
	Authorizer Authorizer
	UnitOfWork persistence.UnitOfWork
	// Sight takes a hidden field's values out of the history (UC-ID-27 check 3): a step that set
	// it names it with what it held. Optional, as the entry gate's is.
	Sight FieldSight
}

// ListActivityQuery is the input, typed.
type ListActivityQuery struct {
	ItemID shared.ID
	Cursor string
	Size   int
}

// Execute returns one page of the entry's history.
//
// Two transactions, and the permission question between them. It has to be between them: a refusal
// writes an audit entry, and an entry written inside a read-only transaction cannot be written at
// all - which would turn "you may not read this" into "the database is unavailable" (audit.md §7).
func (h ListActivity) Execute(
	ctx context.Context, actor appshared.ActorContext, query ListActivityQuery,
) (activityrepo.EntryPage, error) {
	if query.ItemID.IsZero() {
		return activityrepo.EntryPage{}, itemIDRequired()
	}

	subject, collection, err := h.collectionOf(ctx, actor, query.ItemID)
	if err != nil {
		return activityrepo.EntryPage{}, err
	}

	if err := h.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionRead,
		Path:       containerPath(collection),
		Action:     ActivityReadAction,
		TokenScope: itemsRead,
		TargetType: itemTarget,
		TargetID:   query.ItemID,
		On:         reading(subject),
	}); err != nil {
		return activityrepo.EntryPage{}, err
	}

	var page activityrepo.EntryPage
	err = h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		page, err = h.History.List(ctx, query.ItemID, activityrepo.Page{
			Cursor: query.Cursor, Size: PageSize(query.Size),
		})
		return err
	})
	if err != nil {
		return activityrepo.EntryPage{}, err
	}
	return h.narrowed(ctx, actor, collection, page)
}

// narrowed leaves out of each step the changes of a field hidden from the reader.
func (h ListActivity) narrowed(
	ctx context.Context, actor appshared.ActorContext, collection domain.Container, page activityrepo.EntryPage,
) (activityrepo.EntryPage, error) {
	if !h.Sight.Wired() || len(page.Entries) == 0 {
		return page, nil
	}
	lens, err := h.Sight.Lens(ctx, h.UnitOfWork, actor)
	if err != nil {
		return activityrepo.EntryPage{}, err
	}
	keys, err := lens.HiddenIn(ctx, collection)
	if err != nil || len(keys) == 0 {
		return page, err
	}
	entries := make([]activity.Entry, len(page.Entries))
	for i, entry := range page.Entries {
		entry.ChangeSet = PayloadWithout(entry.ChangeSet, keys)
		entries[i] = entry
	}
	page.Entries = entries
	return page, nil
}

// collectionOf reads the collection the entry lives in, which is what the permission question is
// asked against.
//
// Both reads rather than one: the entry names its collection and the collection names its hub, and
// a membership held at either applies downwards - a path that stopped at the collection would
// refuse somebody who holds the right above it (domain-model.md §3.2).
func (h ListActivity) collectionOf(
	ctx context.Context, actor appshared.ActorContext, itemID shared.ID,
) (domain.WorkItem, domain.Container, error) {
	return readItemScope(ctx, h.UnitOfWork, h.Items, h.Containers, actor, itemID)
}

// Descriptor is the catalogue entry.
func (h ListActivity) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ListActivityName,
		Permission: service.PermissionRead,
		Summary: "Reads what has happened to an entry on any level: who did what, and " +
			"when, newest first. This is the product's history rather than the audit trail - it is " +
			"readable by whoever may read the entry, and it goes when the entry does. Each step " +
			"carries a message code and the fields that moved, never a finished sentence. Where the " +
			"entry's type keeps no notes, labels, comments or fields, as a step's does, the history is " +
			"compact: the code, the actor and the time, without the fields.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{
				Name: "item_id", Kind: usecase.KindID, Required: true,
				Description: "The entry whose history is wanted.",
			},
			{
				Name: "cursor", Kind: usecase.KindString,
				Description: "The opaque cursor of the previous page. Omitted starts at the newest step.",
			},
			{
				Name: "size", Kind: usecase.KindInt,
				Description: "How many steps to return. Clamped to the contract's maximum.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: ActivityReadAction, TargetType: itemTarget,
			Severity: audit.SeverityInfo, Required: false,
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h ListActivity) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	itemID, err := in.ID("item_id")
	if err != nil {
		return nil, err
	}

	page, err := h.Execute(ctx, actor, ListActivityQuery{
		ItemID: itemID, Cursor: in.String("cursor"), Size: in.Int("size"),
	})
	if err != nil {
		return nil, err
	}

	steps := make([]usecase.Output, 0, len(page.Entries))
	for _, entry := range page.Entries {
		steps = append(steps, activityOutput(entry))
	}
	return pageOutput(steps, repository.PageInfo{NextCursor: page.Info.NextCursor, HasMore: page.Info.HasMore}), nil
}

// activityOutput is the projection as every channel renders it.
//
// The code rather than the verb: a client renders `activity.item_completed` out of the catalogue,
// and the stored verb is this system's own spelling of the same thing (ADR-0011, i18n-l10n.md §1).
// No actor label - the account is one request away, and a copy of somebody's name in a record that
// is deleted with its entry would have nothing to outlive.
func activityOutput(entry activity.Entry) usecase.Output {
	changeSet := entry.ChangeSet
	if changeSet == nil {
		// An empty object rather than null. A compact step and a step that moved no field both have
		// one, and a client should not have to tell them from a missing member.
		changeSet = map[string]any{}
	}

	return usecase.Output{
		"id":      entry.ID.String(),
		"item_id": entry.ItemID.String(),
		"code":    entry.Verb.MessageCode(),
		"actor": map[string]any{
			"type": string(entry.Actor.Kind),
			"id":   idOrNil(entry.Actor.ID),
		},
		"occurred_at": entry.OccurredAt,
		"change_set":  changeSet,
	}
}
