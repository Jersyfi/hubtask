// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/planning"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// EntryEstimates reads entries' estimates (UC-PLN-07); planning's sprint store answers it.
type EntryEstimates interface {
	Estimates(ctx context.Context, entryIDs []shared.ID) (map[shared.ID]planning.Estimate, error)
}

// EstimateOptions answers whether a place uses Planning's option *Estimates*.
type EstimateOptions interface {
	RequireOption(ctx context.Context, actor appshared.ActorContext, hubID, collectionID shared.ID, ref module.OptionRef) error
}

// EstimateReading answers `expand=estimate` (#s6): each entry's estimate where its place uses the
// option *Estimates*, so an estimate never shows where the option is off. The entries are the
// read's own, already authorised; unwired, no entry carries one.
type EstimateReading struct {
	Estimates  EntryEstimates
	Options    EstimateOptions
	Containers repository.Containers
	UnitOfWork persistence.UnitOfWork
}

func (r EstimateReading) wired() bool {
	return r.Estimates != nil && r.Options != nil && r.Containers != nil && r.UnitOfWork != nil
}

// of answers the estimates of items in places that use the option, by entry.
func (r EstimateReading) of(ctx context.Context, actor appshared.ActorContext, items []domain.WorkItem) (map[shared.ID]usecase.Output, error) {
	if !r.wired() || len(items) == 0 {
		return nil, nil
	}
	hubs := make(map[shared.ID]shared.ID)
	for _, item := range items {
		hubs[item.CollectionID] = ""
	}
	err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		for id := range hubs {
			collection, err := r.Containers.Find(ctx, id)
			if err != nil {
				return err
			}
			hubs[id] = collection.ParentID
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	inUse := make(map[shared.ID]bool, len(hubs))
	for collection, hub := range hubs {
		err := r.Options.RequireOption(ctx, actor, hub, collection, module.Estimates)
		if err != nil && !optionIsOff(err) {
			return nil, err
		}
		inUse[collection] = err == nil
	}
	ids := make([]shared.ID, 0, len(items))
	for _, item := range items {
		if inUse[item.CollectionID] {
			ids = append(ids, item.ID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	var estimates map[shared.ID]planning.Estimate
	err = r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		estimates, err = r.Estimates.Estimates(ctx, ids)
		return err
	})
	if err != nil {
		return nil, err
	}
	out := make(map[shared.ID]usecase.Output, len(estimates))
	for id, estimate := range estimates {
		var size any
		if estimate.Size != "" {
			size = estimate.Size
		}
		out[id] = usecase.Output{"unit": string(estimate.Unit), "value": estimate.Value, "size": size}
	}
	return out, nil
}

// optionIsOff tells a place not using the option from the question failing.
func optionIsOff(err error) bool {
	var refusal *shared.Error
	return errors.As(err, &refusal) && (refusal.DetailCode == module.OptionOffCode || refusal.DetailCode == module.OffCode)
}
