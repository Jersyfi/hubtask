// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package setting is the port of the settings catalogue's one storage shape: the entries a level
// stores, read for the places a resolution walks through and written one key at a time.
package setting

import (
	"context"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Place is where an entry is stored: the workspace (ScopeID is the tenant), a hub, a collection
// or a person.
type Place struct {
	Level   domain.Level
	ScopeID shared.ID
}

// Stored is one entry as it is stored.
type Stored struct {
	Place     Place
	Key       domain.Key
	Entry     domain.Entry
	UpdatedAt time.Time
}

// Settings reads and writes the entries, inside the transaction's tenant.
type Settings interface {
	// Above answers the installation's and the transaction's workspace's plan's entries under a
	// key prefix, as the two layers above the workspace.
	Above(ctx context.Context, prefix string) (instance, plan domain.Layer, err error)
	// At answers the entries under a key prefix stored at the places.
	At(ctx context.Context, places []Place, prefix string) ([]Stored, error)
	// Put stores one entry, replacing what the place stored under the key; id is used for a new
	// row.
	Put(ctx context.Context, id shared.ID, place Place, key domain.Key, entry domain.Entry, at time.Time) error
	// Remove leaves the key to the level above, and reports whether the place stored it.
	Remove(ctx context.Context, place Place, key domain.Key) (bool, error)
	// HubsWithout answers every hub of the workspace that stores nothing under the key - archived
	// and trashed hubs included.
	HubsWithout(ctx context.Context, key domain.Key) ([]shared.ID, error)
	// PinHubs writes a value as its own at each hub named that is one of the workspace's and stores
	// none under the key, and answers the hubs written. It asks no writer's question: the
	// caller decides that the hubs may hold the value.
	PinHubs(ctx context.Context, pin HubPin, at time.Time) ([]shared.ID, error)
}

// StoringCollections lists the workspace's collections by what they store as their own.
type StoringCollections interface {
	// CollectionsStoring answers the live collections that store the value under the key - trashed
	// and archived collections left out.
	CollectionsStoring(ctx context.Context, key domain.Key, value string) ([]shared.ID, error)
}

// HubCounts counts the workspace's hubs by what they store under keys.
type HubCounts interface {
	// CountHubs answers, per key, how many live hubs store true, how many false, and how many live
	// hubs the workspace has - archived and trashed hubs left out.
	CountHubs(ctx context.Context, keys []domain.Key) (map[domain.Key]HubCount, error)
}

// HubCount is the live hubs of a workspace by what they store under one key.
type HubCount struct {
	StoredOn, StoredOff, Hubs int
}

// OptionReach counts what an option holds at the workspace, a hub or a collection, per kind of
// object (CountOptionReach); an option without a count of its own holds none.
type OptionReach interface {
	CountOptionReach(ctx context.Context, option module.OptionRef, hubID, collectionID shared.ID) (map[string]int, error)
}

// HubPin is the value PinHubs writes at Hubs - a module's flag, an option's ON or OFF - except at
// a hub that stores true under one of OnWhere, which gets true.
type HubPin struct {
	Key     domain.Key
	Value   any
	OnWhere []domain.Key
	Hubs    []PinnedHub
}

// PinnedHub is a hub to write and the id of the row written there.
type PinnedHub struct {
	RowID shared.ID
	HubID shared.ID
}

// LayersOf groups stored entries into one layer per place, in the order of the places.
func LayersOf(places []Place, stored []Stored) []domain.Layer {
	layers := make([]domain.Layer, 0, len(places))
	for _, place := range places {
		layer := domain.Layer{Level: place.Level, Entries: map[domain.Key]domain.Entry{}}
		for _, entry := range stored {
			if entry.Place == place {
				layer.Entries[entry.Key] = entry.Entry
			}
		}
		layers = append(layers, layer)
	}
	return layers
}
