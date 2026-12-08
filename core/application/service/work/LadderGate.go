// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// LadderOptions answers whether an option is in use at a place.
type LadderOptions interface {
	RequireOption(ctx context.Context, actor appshared.ActorContext, hubID, collectionID shared.ID, ref module.OptionRef) error
}

// LadderGate holds a structure write's ladder to what its place may use (contract.md §4): only the
// workspace's levels and the place's hub's own; a level of the workspace's own only where Own levels
// is in use; and what an older binary cannot read right only once the release gate is open. System
// levels and presets stay ungated. A zero gate refuses every ladder that needs the option or the
// release, as a build without them cannot tell.
type LadderGate struct {
	Options LadderOptions
	// Floor and GateMigration are the release gate (levels.release_incomplete), as for the levels.
	Floor         persistence.CompatibilityFloor
	GateMigration int64
}

// check judges a write at a place: sent is what the request sent, validated what the domain made
// of it, inForce the place's ladder before the write.
func (g LadderGate) check(
	ctx context.Context, actor appshared.ActorContext, bound domain.StructureBound,
	sent, validated domain.StructureValues, inForce []domain.Level, hub, collection shared.ID,
) error {
	if !domain.IsLadder(sent.Levels) {
		// The old members are accepted while the place works with the system levels alone (C-3).
		if (sent.Levels != nil || sent.Fields != nil || sent.EntryTypes != nil) && domain.OwnLevels(inForce) {
			return ladderRequired()
		}
		return nil
	}
	if err := bound.LevelsAt(validated, hub); err != nil {
		return err
	}
	if domain.OwnLevels(validated.Levels) {
		if g.Options == nil {
			return module.OptionRefusal(module.OwnLevels, module.OptionOffCode)
		}
		if err := g.Options.RequireOption(ctx, actor, hub, collection, module.OwnLevels); err != nil {
			return err
		}
	}
	if needsRelease(validated.Levels) {
		return g.requireRelease(ctx)
	}
	return nil
}

// needsRelease reports what an older binary cannot read right (application.md §2.2): a level of
// the workspace's own, a TASK level under a TASK level, a standalone WORK_PACKAGE level.
func needsRelease(ladder []domain.Level) bool {
	shapes := make(map[string]domain.ItemType, len(ladder))
	for _, rung := range ladder {
		shapes[rung.LevelKey()] = rung.Type
	}
	for _, rung := range ladder {
		if !domain.IsSystemLevelKey(rung.LevelKey()) || (rung.Type == domain.ItemWorkPackage && rung.Standalone) ||
			(rung.Type == domain.ItemTask && rung.Nests > 0) {
			return true
		}
		for _, child := range rung.Children {
			if rung.Type == domain.ItemTask && shapes[child] == domain.ItemTask {
				return true
			}
		}
	}
	return false
}

func (g LadderGate) requireRelease(ctx context.Context) error {
	incomplete := shared.ErrConflict.WithDetail("levels.release_incomplete")
	if g.Floor == nil || g.GateMigration == 0 {
		return incomplete
	}
	reached, err := g.Floor.Reached(ctx, g.GateMigration)
	if err != nil {
		return err
	}
	if !reached {
		return incomplete
	}
	return nil
}
