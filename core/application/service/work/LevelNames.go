// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/i18n"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// systemLevelWords are the codes of the system levels' own words, for a system level nobody named.
var systemLevelWords = map[string]string{
	"task": "level.system.task", "work_package": "level.system.work_package", "activity": "level.system.activity",
}

// levelNames answers the name of each of the workspace's levels in the reader's language, keyed by
// the level's key (UC-WRK-47 check 7): read once for an export, the workspace's own rows over the
// system levels'. A system level nobody named is its word from the catalogue.
func levelNames(
	ctx context.Context, actor appshared.ActorContext, uow persistence.UnitOfWork, levels repository.Levels, renderer i18n.Renderer,
) (map[string]string, error) {
	rows := domain.SystemLevels()
	if levels != nil {
		if err := uow.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			listed, err := levels.List(ctx)
			rows = append(rows, listed...)
			return err
		}); err != nil {
			return nil, err
		}
	}
	names := make(map[string]string, len(rows))
	for _, level := range rows {
		name := level.NameIn(actor.Locale)
		if word, system := systemLevelWords[level.Key]; name == "" && system {
			name = level.Key
			if renderer != nil {
				name = renderer.Render(actor.Locale, word, nil)
			}
		}
		names[level.Key] = name
	}
	return names, nil
}

// placeLevelNames answers, for each collection of the rows, the names its ladder in force gives its
// rungs (concept §5, UC-WRK-47 check 5): Scrum calls the system level task *Story*, and the export
// reads what the place reads. Unwired, no place names a rung.
func placeLevelNames(
	ctx context.Context, actor appshared.ActorContext, uow persistence.UnitOfWork, structure StructureResolver, items []domain.WorkItem,
) (map[shared.ID]map[string]string, error) {
	if !structure.Wired() || len(items) == 0 {
		return nil, nil
	}
	named := map[shared.ID]map[string]string{}
	err := uow.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		reading := structure.within(repository.LayerRead)
		for _, item := range items {
			if _, seen := named[item.CollectionID]; seen {
				continue
			}
			collection, err := structure.Containers.Find(ctx, item.CollectionID)
			if err != nil {
				return err
			}
			effective, err := reading.Of(ctx, collection)
			if err != nil {
				return err
			}
			rungs := map[string]string{}
			for _, rung := range effective.Values.Levels {
				if rung.Name != "" {
					rungs[rung.LevelKey()] = rung.Name
				}
			}
			named[item.CollectionID] = rungs
		}
		return nil
	})
	return named, err
}

// withLevelNames puts each row's level name beside it, the export's column: the rung's name in
// the row's place, else the level's.
func withLevelNames(rows []usecase.Output, items []domain.WorkItem, names map[string]string, places map[shared.ID]map[string]string) []usecase.Output {
	for i, item := range items {
		level := item.EffectiveLevel()
		if name, named := places[item.CollectionID][level]; named {
			rows[i]["level_name"] = name
			continue
		}
		rows[i]["level_name"] = names[level]
	}
	return rows
}
