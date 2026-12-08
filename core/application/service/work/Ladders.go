// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"

	metarepo "github.com/Jersyfi/hubtask/core/application/repository/meta"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// Ladders is the one hierarchy factory (application.md §2.1): every writer that places an entry
// asks it, so create, move, duplicate, a template and the item list answer by the same rules.
//
// The profiles in force and the system's are both read: what a type may carry comes from the
// narrowed set, and read off a narrowed set alone the topology comes out wrong (NewHierarchy).
// Where Structure is wired and a collection is named, the collection's ladder in force and the
// workspace's rank are added (WithLadder), read in the caller's transaction and held nowhere else.
type Ladders struct {
	Profiles  metarepo.CapabilityProfiles
	Structure StructureResolver
}

// For answers the hierarchy of one collection; a zero collection answers the profiles' alone.
func (l Ladders) For(ctx context.Context, collection domain.Container) (service.Hierarchy, error) {
	inForce, err := l.Profiles.List(ctx)
	if err != nil {
		return service.Hierarchy{}, err
	}
	system, err := l.Profiles.ListSystem(ctx)
	if err != nil {
		return service.Hierarchy{}, err
	}
	hierarchy, err := service.NewHierarchy(inForce, system)
	if err != nil || collection.ID.IsZero() || !l.Structure.Wired() {
		return hierarchy, err
	}
	reading := l.Structure.within(repository.LayerRead)
	bound, err := reading.Bound(ctx)
	if err != nil {
		return service.Hierarchy{}, err
	}
	effective, err := reading.Of(ctx, collection)
	if err != nil {
		return service.Hierarchy{}, err
	}
	return hierarchy.WithLadder(effective.Values.Levels, bound.Rank()), nil
}

// ancestorFinder is the one read sameLevelRun needs.
type ancestorFinder interface {
	Find(ctx context.Context, id shared.ID) (domain.WorkItem, error)
}

// sameLevelRun answers how many consecutive ancestors, the parent first, stand on level: the run
// service.Hierarchy.PlaceOn holds to the rung's nests (L-5). It reads up the tree only while the
// level repeats, so at most MaxLevelNests rows, and none where the parent's level differs.
func sameLevelRun(ctx context.Context, items ancestorFinder, parent *domain.WorkItem, level string) (int, error) {
	run := 0
	for at := parent; at != nil && at.EffectiveLevel() == level; {
		run++
		if at.ParentID.IsZero() || run > domain.MaxLevelNests {
			break
		}
		above, err := items.Find(ctx, at.ParentID)
		if err != nil {
			return 0, err
		}
		at = &above
	}
	return run, nil
}

// placeOn places an entry of shape on level (empty takes the default) under parent, the run of
// same-level ancestors read first. It answers the placement and the level the entry stands on.
func placeOn(
	ctx context.Context, items ancestorFinder, hierarchy service.Hierarchy,
	parent *domain.WorkItem, level string, shape domain.ItemType,
) (service.Placement, string, error) {
	if _, err := hierarchy.Profile(shape); err != nil {
		return service.Placement{}, "", err
	}
	if level == "" {
		chosen, err := defaultLevel(hierarchy, parent, shape)
		if err != nil {
			return service.Placement{}, "", err
		}
		level = chosen
	}
	run, err := sameLevelRun(ctx, items, parent, level)
	if err != nil {
		return service.Placement{}, "", err
	}
	return hierarchy.PlaceOn(parent, level, shape, run)
}

// defaultLevel is the ladder's default (DefaultLevel); where none fits but the ladder holds the
// shape, its first level of the shape, so PlaceOn names why it cannot stand there - a work package
// without a task is items.parent_item_required, as it was before the ladder.
func defaultLevel(hierarchy service.Hierarchy, parent *domain.WorkItem, shape domain.ItemType) (string, error) {
	chosen, err := hierarchy.DefaultLevel(parent, shape)
	if err == nil {
		return chosen, nil
	}
	for _, rung := range hierarchy.Ladder() {
		if rung.Type == shape {
			return rung.Key, nil
		}
	}
	return "", err
}
