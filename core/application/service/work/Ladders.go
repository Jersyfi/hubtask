// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"

	metarepo "github.com/Jersyfi/hubtask/core/application/repository/meta"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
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
