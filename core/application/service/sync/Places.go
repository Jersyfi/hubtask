// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package sync

import (
	"context"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/sync"
)

// PAGE_MOVE, WHITEBOARD_MOVE and CONTAINER_REORDER (offline-sync.md §4.2's hierarchy row): a page
// or a board placed under another page, a hub or a collection ranked among its siblings. Each is
// the online move, called as the pushing person, so the online use case asks its own right
// (rule 2). The latest move wins on the place's own clock, which only the online
// move stamps; the state answered is always the subject's read through the catalogue as that
// person, so it never shows what the person may not read.

// place is one of the three kinds: the read that answers the subject, the move, and the field
// whose clock decides.
type place struct {
	read, move, subject string
	// entity is the change log's name of the subject, under which its clocks are kept.
	entity, field string
	// body maps each payload field the online body names to the use case's input.
	body map[string]string
	// private names what the read answers beside the subject that is the reader's own.
	private []string
}

var places = map[domain.MutationKind]place{
	domain.PageMove: {
		read: "ReadPage", move: "MovePage", subject: "page_id", entity: "page", field: "parent_id",
		body:    map[string]string{"parent_id": "parent_id", "after_id": "after_id"},
		private: []string{"drafts", "draft"},
	},
	domain.WhiteboardMove: {
		read: "ReadWhiteboard", move: "MoveWhiteboard", subject: "whiteboard_id", entity: "whiteboard",
		field: "parent_page_id",
		body:  map[string]string{"parent_page_id": "parent_page_id", "after_id": "after_id"},
	},
	domain.ContainerReorder: {
		read: "GetContainer", move: "ReorderContainer", subject: "container_id", entity: "container",
		field: "order_key",
		body:  map[string]string{"before_container_id": "before_container_id"},
	},
}

// placeMove applies a move of a place.
func (p PushChanges) placeMove(ctx context.Context, actor appshared.ActorContext, m Mutation) (Result, error) {
	kind := places[m.Kind]
	if m.EntityID.IsZero() {
		return Result{}, shared.ErrValidation.
			WithDetail("sync.entity_required").
			WithFields(shared.FieldError{Path: "/entity_id", Code: "sync.entity_required"})
	}
	reading, err := shared.ParseHLC(m.HLC)
	if err != nil {
		return Result{}, err
	}
	in := usecase.Input{kind.subject: m.EntityID.String()}
	for field, value := range m.Payload {
		name, known := kind.body[field]
		if !known {
			return Result{}, shared.ErrValidation.
				WithDetail("sync.field_unknown").
				WithParams(map[string]string{"field": field}).
				WithFields(shared.FieldError{Path: "/payload/" + field, Code: "sync.field_unknown"})
		}
		in[name] = stringOf(value)
	}

	before, err := p.placeRead(ctx, actor, m)
	if err != nil {
		return Result{}, err
	}
	clocks, err := p.entityClocks(ctx, actor, kind.entity, m.EntityID)
	if err != nil {
		return Result{}, err
	}
	if stored, stamped := clocks[kind.field]; stamped && !reading.After(stored) {
		return Result{OpID: m.OpID, Result: domain.Merged, EntityID: m.EntityID, ServerState: before}, nil
	}

	applied := appshared.ContextWithReadings(ctx, map[string]shared.HLC{kind.field: reading})
	if _, err := p.Catalogue.Invoke(applied, kind.move, actor, in); err != nil {
		return Result{}, err
	}
	after, err := p.placeRead(ctx, actor, m)
	if err != nil {
		return Result{}, err
	}
	return Result{OpID: m.OpID, Result: domain.Applied, EntityID: m.EntityID, ServerState: after}, nil
}

// placeRead is the subject as the pushing person reads it, without what is the reader's own.
func (p PushChanges) placeRead(ctx context.Context, actor appshared.ActorContext, m Mutation) (usecase.Output, error) {
	kind := places[m.Kind]
	out, err := p.Catalogue.Invoke(ctx, kind.read, actor, usecase.Input{kind.subject: m.EntityID.String()})
	if err != nil {
		return nil, err
	}
	for _, name := range kind.private {
		delete(out, name)
	}
	return out, nil
}

// refusedPlace adds to a refused move the subject as the person still reads it, so that the
// device's copy returns to where it stands (offline-sync.md §4.2); a read refused too answers no
// state.
func (p PushChanges) refusedPlace(ctx context.Context, actor appshared.ActorContext, m Mutation, result Result) (Result, error) {
	if _, moves := places[m.Kind]; !moves || m.EntityID.IsZero() {
		return result, nil
	}
	state, err := p.placeRead(ctx, actor, m)
	if err != nil {
		if refusal(err) {
			return result, nil
		}
		return Result{}, err
	}
	result.ServerState = state
	return result, nil
}

// entityClocks is the server's clock per field of one subject.
func (p PushChanges) entityClocks(
	ctx context.Context, actor appshared.ActorContext, entity string, id shared.ID,
) (map[string]shared.HLC, error) {
	if p.Clocks == nil {
		return nil, nil
	}
	var clocks map[string]shared.HLC
	err := p.Stream.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		clocks, err = p.Clocks.Of(ctx, entity, id)
		return err
	})
	return clocks, err
}
