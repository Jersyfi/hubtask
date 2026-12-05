// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// StateModes answers a collection's level per entry type it offers - a list, columns or a
// workflow (domain-model.md §3.5a) - derived from its board and the schemes, never stored.
type StateModes struct {
	Boards   Boards
	Workflow WorkflowGate
	// EntryTypes adds the workspace's own types to the levels' system types. Optional.
	EntryTypes repository.EntryTypes
	// Entries narrows the types to those the collection's structure offers. Optional.
	Entries EntryGate
}

// Wired reports whether the build reads boards; one without answers no level.
func (s StateModes) Wired() bool { return s.Boards.Wired() }

// Of answers the tasks' level and the level of every type the collection offers, inside the
// caller's transaction. The tasks' level is the system task type's, or - where the collection
// does not offer it - its first offered task type's by key.
func (s StateModes) Of(ctx context.Context, collection domain.Container) (domain.StateMode, map[string]domain.StateMode, error) {
	board, err := s.Boards.Of(ctx, collection.ID)
	if err != nil {
		return "", nil, err
	}
	types, err := s.offered(ctx, collection)
	if err != nil {
		return "", nil, err
	}
	var schemes []domain.WorkflowScheme
	var workflows domain.Workflows
	if s.Workflow.Wired() {
		if schemes, err = s.Workflow.Workflows.Schemes(ctx); err != nil {
			return "", nil, err
		}
		rows, err := s.Workflow.Workflows.List(ctx)
		if err != nil {
			return "", nil, err
		}
		workflows = domain.NewWorkflows(rows)
	}
	modes := make(map[string]domain.StateMode, len(types))
	for _, placed := range types {
		entryType := placed.EntryType
		key, runs := domain.ResolveWorkflow(schemes, collection.ID, collection.ParentID, entryType.Key)
		if runs {
			_, runs = workflows.Find(key)
		}
		mode := domain.StateModeOf(entryType.Level, runs, len(board.Columns))
		if placed.levels != nil {
			mode = board.TypeModeOf(entryType.Level, placed.levels, runs)
		}
		modes[entryType.Key] = mode
	}
	task := tasksLevel(types, modes)
	if task == "" {
		task = domain.StateModeOf(domain.ItemTask, false, len(board.Columns))
	}
	return task, modes, nil
}

// tasksLevel is the system task type's level among types, else - the collection does not offer it
// - that of its task type first by key, so it does not follow the order the types are read in;
// empty without a task type.
func tasksLevel(types []placedType, modes map[string]domain.StateMode) domain.StateMode {
	chosen := ""
	for _, placed := range types {
		if placed.Level != domain.ItemTask {
			continue
		}
		if placed.Key == domain.SystemEntryTypeKey(domain.ItemTask) {
			return modes[placed.Key]
		}
		if chosen == "" || placed.Key < chosen {
			chosen = placed.Key
		}
	}
	if chosen == "" {
		return ""
	}
	return modes[chosen]
}

// placedType is an offered type and the ladder levels it may stand on; nil where the build reads
// no structure, and every level of its shape offers it.
type placedType struct {
	domain.EntryType
	levels []string
}

// offered is the live types usable in the collection's hub that its structure offers on any level
// of their shape - a level of the workspace's own as much as the system level; a level the
// structure leaves open offers every one.
func (s StateModes) offered(ctx context.Context, collection domain.Container) ([]placedType, error) {
	var rows []domain.EntryType
	if s.EntryTypes != nil {
		var err error
		if rows, err = s.EntryTypes.List(ctx); err != nil {
			return nil, err
		}
	}
	all := domain.NewEntryTypes(rows).Within(collection.ParentID)
	var offered *domain.Offered
	if s.Entries.Wired() {
		read, err := s.Entries.offeredIn(ctx, collection)
		if err != nil {
			return nil, err
		}
		offered = &read
	}
	var types []placedType
	for _, entryType := range all {
		if entryType.IsArchived() {
			continue
		}
		placed := placedType{EntryType: entryType}
		if offered != nil {
			if placed.levels = offered.LevelsOfType(entryType.Level, entryType.Key); len(placed.levels) == 0 {
				continue
			}
		}
		types = append(types, placed)
	}
	return types, nil
}
