// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"fmt"
	"slices"
	"time"

	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	SetContainerStructureName = "SetContainerStructure"

	// structureFanOutCeiling bounds the change log rows one structure write records for the
	// containers that inherit it. Past it the workspace's synchronisation epoch advances instead and
	// every device takes a fresh snapshot, as after a restore (offline-sync.md §8): a workspace with
	// thousands of collections changes its structure rarely, and a transaction writing thousands of
	// rows for it would hold every one of them.
	structureFanOutCeiling = 1000
)

// ContainerStructureUpdatedAction is the audit code of a change to a hub's or a collection's own
// structure.
const ContainerStructureUpdatedAction audit.Action = "container.structure_updated"

// SetContainerStructure changes how much structure a hub or a collection has (UC-WRK-23 checks 2,
// 5, 8): a preset chosen, settings changed one by one, settings reset to the layer above.
//
// Not destructive, and declared so: a structure says what is offered, never what is kept - every
// value an entry holds stays stored, and comes back when the setting does (domain-model.md §2, "Narrowing hides, it never deletes").
type SetContainerStructure struct {
	Writer    ContainerWriter
	Structure StructureResolver
	// Epochs is advanced instead of a fan-out past structureFanOutCeiling.
	Epochs changelog.Epochs
	// Labels answers whether a category the write names is a label of the collection.
	Labels repository.Labels
	// Flatten moves what a change hides by level to the top level, where the caller asks for it.
	Flatten StructureFlattener
	// Ladders holds a ladder to what the container may use.
	Ladders LadderGate
	// Placement places the entries of a board whose level the write moves.
	Placement BoardPlacement
	// Apply hides or moves the entries of a level the write's ladder leaves out.
	Apply ApplyLadderChange
}

// SetContainerStructureCommand is the input, typed.
type SetContainerStructureCommand struct {
	ContainerID shared.ID
	// Preset is the preset to copy into the container's own layer, replacing its own values; empty
	// for none.
	Preset domain.PresetKey
	// Settings are set on top, each on its own; only the ones decided here change.
	Settings domain.StructureValues
	// Reset are the settings that go back to the layer above.
	Reset []domain.StructureSetting
	// ExpectedVersion is from If-Match; zero accepts whatever is stored.
	ExpectedVersion int
	// Narrowing is what happens to the entries the change hides by their level; empty is HIDE.
	Narrowing Narrowing
	// RemovedLevels is, per level the new ladder leaves out, HIDE or the level its entries move to;
	// a level not named is hidden (L-8).
	RemovedLevels map[string]string
	// Planned are levels a preview takes as made; the change itself takes none.
	Planned []PlannedLevel
}

// StructureResult is a structure write's answer: the container, its structure in force, and the
// locks that kept a value a chosen preset would have changed.
type StructureResult struct {
	Container  domain.Container
	Structure  domain.EffectiveStructure
	KeptByLock []domain.LockKey
	// Job is the job placing the boards whose level the write moved, or moving the entries of the
	// levels it left out and then placing those boards; zero where the write did it all itself.
	Job shared.ID
}

// clippedByLevels names the settings whose value in force differs from what the layers say because
// of the levels in force: what counts, where PROGRESS meets one level (domain-model.md §2).
func clippedByLevels(effective domain.EffectiveStructure) []domain.StructureSetting {
	if effective.CountsClipped == nil {
		return nil
	}
	return []domain.StructureSetting{domain.SettingCounts}
}

// Execute changes the container's own layer and returns it with the structure in force.
func (h SetContainerStructure) Execute(
	ctx context.Context, actor appshared.ActorContext, cmd SetContainerStructureCommand,
) (StructureResult, error) {
	w := h.Writer
	if cmd.ContainerID.IsZero() {
		return StructureResult{}, containerIDRequired()
	}
	current, err := w.read(ctx, actor, cmd.ContainerID)
	if err != nil {
		return StructureResult{}, err
	}
	// Before the transaction: a refusal writes an audit entry that must outlive the refusal.
	if err := w.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionStructure,
		Path:       containerPath(current),
		Action:     ContainerStructureUpdatedAction,
		TokenScope: containersWrite,
		TargetType: containerTarget,
		TargetID:   cmd.ContainerID,
	}); err != nil {
		return StructureResult{}, err
	}
	if !h.Structure.Wired() {
		return StructureResult{}, shared.ErrInternal.WithDetail("containers.structure_unwired")
	}

	var result StructureResult
	err = w.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		written, err := h.write(ctx, actor, cmd)
		result = written
		return err
	})
	if err != nil {
		return StructureResult{}, err
	}
	return result, nil
}

func (h SetContainerStructure) write(
	ctx context.Context, actor appshared.ActorContext, cmd SetContainerStructureCommand,
) (StructureResult, error) {
	w := h.Writer
	now := w.Clock.Now()

	// The workspace's row and the hub's are held before the layers are read, so a change to either
	// waits for this one and its fan-out finds this layer (domain-model.md §2).
	reading := h.Structure.within(repository.LayerShared)
	if _, _, err := reading.Workspace(ctx); err != nil {
		return StructureResult{}, err
	}
	container, err := findContainer(ctx, w.Containers, cmd.ContainerID)
	if err != nil {
		return StructureResult{}, err
	}
	if err := ensureContainerVersion(container, cmd.ExpectedVersion); err != nil {
		return StructureResult{}, err
	}
	if err := container.EnsureEditable(); err != nil {
		return StructureResult{}, err
	}

	layer, kept, err := h.decide(ctx, reading, actor, container, cmd)
	if err != nil {
		return StructureResult{}, err
	}
	before, err := reading.Of(ctx, container)
	if err != nil {
		return StructureResult{}, err
	}
	ownMoved := container.Structure.Values.Moved(layer.Values)
	if len(ownMoved) == 0 && container.Structure.Preset == layer.Preset {
		// Writing what is stored writes nothing and announces nothing.
		return StructureResult{Container: container, Structure: before, KeptByLock: kept}, nil
	}

	boardsFrom, boards, err := h.Placement.boardsBefore(ctx, reading, container, ownMoved)
	if err != nil {
		return StructureResult{}, err
	}
	var laddersBefore map[shared.ID]domain.EffectiveStructure
	if slices.Contains(ownMoved, domain.SettingLevels) || len(cmd.RemovedLevels) > 0 {
		if _, laddersBefore, err = h.afterByCollection(ctx, reading, container, before); err != nil {
			return StructureResult{}, err
		}
	}

	updated := container
	updated.Structure = layer
	updated.UpdatedAt = now
	if updated.Type == domain.ContainerCollection {
		updated.CompletionPolicy = layer.Values.Completion.OrDefault()
	}
	if updated.Type == domain.ContainerHub {
		reading.hubs[updated.ID] = updated
	}
	boardMove, err := h.Placement.changed(ctx, reading, boards, boardsFrom, updated)
	if err != nil {
		return StructureResult{}, err
	}
	// Judged before the write, so the mark can ride it and a refusal writes nothing.
	planned, err := reading.Of(ctx, updated)
	if err != nil {
		return StructureResult{}, err
	}
	plan, err := h.ladderPlan(ctx, reading, updated, laddersBefore, planned, cmd.RemovedLevels)
	if err != nil {
		return StructureResult{}, err
	}
	// The mark rides the ladder of the layer written; a layer that leaves its ladder to the one
	// above is placed without it.
	if (boardMove.queued || plan.placesBoards()) && updated.Structure.Values.Levels != nil {
		updated.Structure.Values.BoardPlacing = true
	}
	if err := h.Structure.Structures.SetContainerStructure(ctx, updated, container.Version); err != nil {
		return StructureResult{}, err
	}
	updated.Version = container.Version + 1
	if updated.Type == domain.ContainerHub {
		reading.hubs[updated.ID] = updated
	}

	after, err := reading.Of(ctx, updated)
	if err != nil {
		return StructureResult{}, err
	}
	moved := structureChangeSet(before, after, ownMoved, container.Structure.Preset, layer.Preset)
	announcement, err := event.NewContainerStructureChanged(
		w.IDs.NewID(), updated, moved, event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now, event.Cause{})
	if err != nil {
		return StructureResult{}, err
	}
	if err := w.Events.Append(ctx, announcement); err != nil {
		return StructureResult{}, err
	}
	if err := recordStructure(ctx, w.Changes, w.HLC, updated, actor, after); err != nil {
		return StructureResult{}, err
	}
	if updated.Type == domain.ContainerHub {
		if err := fanOut(ctx, h.Structure, h.Epochs, w.Changes, w.HLC, reading, actor, updated.ID); err != nil {
			return StructureResult{}, err
		}
	}
	extra := []audit.Change{}
	if cmd.Narrowing == NarrowingFlatten {
		flattened, err := h.flatten(ctx, actor, reading, updated, after, now)
		if err != nil {
			return StructureResult{}, err
		}
		extra = append(extra, audit.Change{
			Field: "flattened", Classification: audit.Open, From: 0, To: flattened,
		})
	}
	boardMove = plan.placeInline(boardMove, h.Placement)
	job, err := h.Apply.settle(ctx, actor, updated.ID, plan, boardMove, h.Placement, now)
	if err != nil {
		return StructureResult{}, err
	}
	extra = append(extra, boardMoveAudit(boardMove)...)
	extra = append(extra, ladderAudit(plan)...)
	if err := recordStructureAudit(ctx, w.Audit, ContainerStructureUpdatedAction, actor, updated.ID,
		container.Structure, layer, ownMoved, now, extra...); err != nil {
		return StructureResult{}, err
	}
	return StructureResult{
		Container: updated, Structure: after, KeptByLock: kept, Job: job,
	}, nil
}

// ladderPlan judges what the write owes the levels its ladder leaves out, over every collection it
// reaches, each with its ladder before (as read before the write) and after.
func (h SetContainerStructure) ladderPlan(
	ctx context.Context, reading *layerReading, container domain.Container,
	before map[shared.ID]domain.EffectiveStructure, after domain.EffectiveStructure, removed map[string]string,
) (ladderPlan, error) {
	if before == nil {
		return ladderPlan{}, nil
	}
	_, afters, err := h.afterByCollection(ctx, reading, container, after)
	if err != nil {
		return ladderPlan{}, err
	}
	bound, err := reading.Bound(ctx)
	if err != nil {
		return ladderPlan{}, err
	}
	steps := make([]ladderStep, 0, len(afters))
	for id, effective := range afters {
		steps = append(steps, ladderStep{collection: id, before: before[id].Values.Levels, after: effective.Values.Levels})
	}
	return h.Apply.plan(ctx, bound.Rank(), steps, removed)
}

// decide is the container's new own layer: a preset chosen replaces it, held to the locks; the
// settings sent are set on top, refused against a lock; the settings reset go to the layer above.
func (h SetContainerStructure) decide(
	ctx context.Context, reading *layerReading, actor appshared.ActorContext, container domain.Container,
	cmd SetContainerStructureCommand,
) (domain.StructureLayer, []domain.LockKey, error) {
	layer := container.Structure
	var kept []domain.LockKey
	if cmd.Preset != "" {
		chosen, keptBy, err := choosePreset(ctx, reading, actor, container, cmd.Preset)
		if err != nil {
			return domain.StructureLayer{}, nil, err
		}
		layer, kept = chosen, keptBy
	}
	if len(cmd.Settings.Decided()) > 0 {
		bound, err := reading.Bound(ctx)
		if err != nil {
			return domain.StructureLayer{}, nil, err
		}
		hub, collection := container.ID, shared.ID("")
		if container.Type == domain.ContainerCollection {
			hub, collection = hubOf(container), container.ID
		}
		// Another hub's level is unknown here before any check reads its shape or rank.
		if err := bound.LevelsAt(cmd.Settings, hub); err != nil {
			return domain.StructureLayer{}, nil, err
		}
		validated, err := bound.Validate(cmd.Settings, h.Writer.Text)
		if err != nil {
			return domain.StructureLayer{}, nil, err
		}
		above, err := reading.Above(ctx, container)
		if err != nil {
			return domain.StructureLayer{}, nil, err
		}
		inForce, err := reading.Of(ctx, container)
		if err != nil {
			return domain.StructureLayer{}, nil, err
		}
		if err := h.Ladders.check(ctx, actor, bound, cmd.Settings, validated,
			inForce.Values.Levels, hub, collection); err != nil {
			return domain.StructureLayer{}, nil, err
		}
		if broken := domain.LockedAgainst(bound, above, validated); len(broken) > 0 {
			return domain.StructureLayer{}, nil, domain.ErrSettingLocked(broken[0], above.Locks[broken[0]])
		}
		if err := ensureCategories(ctx, h.Labels, container, validated); err != nil {
			return domain.StructureLayer{}, nil, err
		}
		layer.Values = layer.Values.Overlay(validated)
	}
	for _, setting := range cmd.Reset {
		layer.Values = layer.Values.Without(setting)
	}
	// Only a PROGRESS typed here is refused; one a preset, a reset or a narrowing brings together
	// with a single level is clipped to OPEN and reported (clipped_by_levels). Judged against the
	// levels in force after this write, under the reading that holds the layers above.
	if cmd.Settings.SetsProgress() {
		effective, err := reading.with(ctx, container, layer)
		if err != nil {
			return domain.StructureLayer{}, nil, err
		}
		if effective.CountsClipped != nil {
			return domain.StructureLayer{}, nil, domain.ErrFigureNotOffered()
		}
	}
	return layer, kept, nil
}

// fanOut tells offline clients the structure in force of every container that inherits the layer
// just written: a hub's collections, or with no hub every hub and collection. Past the ceiling it
// advances the workspace's synchronisation epoch instead.
func fanOut(
	ctx context.Context, resolver StructureResolver, epochs changelog.Epochs, changes changelog.ChangeLog,
	hlc clock.HLCSource, reading *layerReading, actor appshared.ActorContext, hubID shared.ID,
) error {
	heirs, err := resolver.Structures.Heirs(ctx, hubID, structureFanOutCeiling+1)
	if err != nil {
		return err
	}
	if len(heirs) > structureFanOutCeiling {
		if epochs == nil {
			return shared.ErrInternal.WithDetail("containers.structure_unwired")
		}
		_, err := epochs.Advance(ctx)
		return err
	}
	for _, heir := range heirs {
		effective, err := reading.Of(ctx, heir)
		if err != nil {
			return err
		}
		if err := recordStructure(ctx, changes, hlc, heir, actor, effective); err != nil {
			return err
		}
	}
	return nil
}

// structureChangeSet is what the event's change set says under `structure`: each setting whose own
// value or value in force moved, with the value in force on both sides, in the contract's words
// (domain-model.md §4). Level names are among the values: the event reaches only those who may read the container,
// who read its name already; the audit trail hashes them (rule 10).
func structureChangeSet(
	before, after domain.EffectiveStructure, ownMoved []domain.StructureSetting,
	presetBefore, presetAfter domain.PresetKey,
) map[string]any {
	moved := map[string]any{}
	for _, setting := range domain.StructureSettingNames() {
		if !slices.Contains(ownMoved, setting) && before.Values.SameSetting(setting, after.Values) &&
			before.SourceOf(setting) == after.SourceOf(setting) {
			continue
		}
		moved[string(setting)] = map[string]any{
			"from": structureSettingOutput(setting, before.Values),
			"to":   structureSettingOutput(setting, after.Values),
		}
	}
	if presetBefore != presetAfter {
		moved["preset"] = map[string]any{"from": presetOrNil(presetBefore), "to": presetOrNil(presetAfter)}
	}
	return moved
}

func presetOrNil(key domain.PresetKey) any {
	if key == "" {
		return nil
	}
	return string(key)
}

// recordStructureAudit writes the evidence: which settings of the layer moved and, except the
// levels, what they now say. The levels carry names people chose, which are their content: hashed,
// never in clear (rule 10, audit.md §4).
func recordStructureAudit(
	ctx context.Context, sink audit.Sink, action audit.Action, actor appshared.ActorContext,
	targetID shared.ID, from, to domain.StructureLayer, moved []domain.StructureSetting, now time.Time,
	extra ...audit.Change,
) error {
	changes := make([]audit.Change, 0, len(moved)+1+len(extra))
	for _, setting := range moved {
		classification := audit.Open
		if setting == domain.SettingLevels {
			classification = audit.Sensitive
		}
		changes = append(changes, audit.Change{
			Field: "structure." + string(setting), Classification: classification,
			From: settingText(setting, from.Values), To: settingText(setting, to.Values),
		})
	}
	if from.Preset != to.Preset {
		changes = append(changes, audit.Change{
			Field: "preset", Classification: audit.Open,
			From: presetOrNil(from.Preset), To: presetOrNil(to.Preset),
		})
	}
	return sink.Append(ctx, audit.Entry{
		TenantID:   actor.TenantID,
		OccurredAt: now,
		Action:     action,
		Outcome:    audit.OutcomeSuccess,
		Severity:   audit.SeverityInfo,
		ActorKind:  actor.Kind,
		ActorID:    actor.AccountID,
		ActorLabel: actor.AccountName,
		TargetType: containerTarget,
		TargetID:   targetID,
		Context:    audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes:    audit.Changes(append(changes, extra...)...),
	})
}

// afterByCollection answers the collections a structure write reaches and the structure in force
// of each after it: the collection itself, or every collection that follows the hub.
func (h SetContainerStructure) afterByCollection(
	ctx context.Context, reading *layerReading, container domain.Container, after domain.EffectiveStructure,
) (map[shared.ID]domain.Container, map[shared.ID]domain.EffectiveStructure, error) {
	collections := map[shared.ID]domain.Container{}
	structures := map[shared.ID]domain.EffectiveStructure{}
	if container.Type == domain.ContainerCollection {
		collections[container.ID], structures[container.ID] = container, after
		return collections, structures, nil
	}
	heirs, err := h.Structure.Structures.Heirs(ctx, container.ID, structureFanOutCeiling)
	if err != nil {
		return nil, nil, err
	}
	for _, heir := range heirs {
		if heir.Type != domain.ContainerCollection {
			continue
		}
		effective, err := reading.Of(ctx, heir)
		if err != nil {
			return nil, nil, err
		}
		collections[heir.ID], structures[heir.ID] = heir, effective
	}
	return collections, structures, nil
}

// flatten moves what the written structure hides by level to the top level (UC-WRK-24 check 6).
func (h SetContainerStructure) flatten(
	ctx context.Context, actor appshared.ActorContext, reading *layerReading, container domain.Container,
	after domain.EffectiveStructure, now time.Time,
) (int, error) {
	bound, err := reading.Bound(ctx)
	if err != nil {
		return 0, err
	}
	collections, structures, err := h.afterByCollection(ctx, reading, container, after)
	if err != nil {
		return 0, err
	}
	return h.Flatten.flatten(ctx, actor, bound, collections, structures, now)
}

// settingText is one setting's own value as the trail records it, nil where the layer leaves it to
// the one above.
func settingText(setting domain.StructureSetting, values domain.StructureValues) any {
	if !values.Has(setting) {
		return nil
	}
	return fmt.Sprint(structureSettingOutput(setting, values))
}

// Descriptor is the catalogue entry.
func (h SetContainerStructure) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       SetContainerStructureName,
		Permission: service.PermissionStructure,
		Summary: "Changes how much structure a hub or a collection has: chooses a preset (its " +
			"settings are copied, replacing the container's own), sets settings one by one, or " +
			"resets them to what the hub or the workspace says. A value beyond what the " +
			"installation offers is refused as capability_not_supported; a setting the " +
			"workspace locked is refused as structure.setting_locked, except that a preset chosen " +
			"under a lock keeps the locked setting and says so in kept_by_lock. Nothing an entry " +
			"holds is changed or removed. Writing what is stored writes nothing.",
		SideEffects: "Writes the container's own structure, announces " +
			string(event.ContainerPoliciesUpdated) + " with the settings that moved, records the " +
			"structure in force for offline clients - for a hub, for each collection that follows " +
			"it too - and writes an audit entry. With narrowing FLATTEN, also moves every entry the " +
			"new structure hides by level to the top level, as a move does, with a label named " +
			"after its former parent. A ladder that puts another level in a board's columns takes " +
			"the former level's entries out of them and places the new level's by status or " +
			"completion, each announced as item.updated: in the write up to max_relevel_sync " +
			"entries, else by a job, answered as board_placement_queued with its job_id while the " +
			"structure says board_placing. A ladder that leaves out a level entries stand on hides " +
			"them, or moves them to the level removed_levels names, each announced as item.updated " +
			"and written into its history, by a job above max_relevel_sync entries.",
		TokenScope: containersWrite,
		Input: []usecase.Field{
			{
				Name: "container_id", Kind: usecase.KindID, Required: true,
				Description: "The hub or collection.",
			},
			{
				Name: "preset", Kind: usecase.KindString,
				Enum: []string{
					string(domain.PresetList), string(domain.PresetTasks),
					string(domain.PresetProject), string(domain.PresetFlow),
				},
				Description: "A preset to copy, replacing the container's own values.",
			},
			presetIDField("preset_id", "preset"),
			{
				Name: "settings", Kind: usecase.KindObject,
				Description: "Settings to set, each on its own, as StructureSettings: levels, fields, " +
					"views, counts, completion, capture, celebration, automation, entry_types. Applied " +
					"after the " +
					"preset.",
			},
			{
				Name: "reset", Kind: usecase.KindList,
				Description: "Names of settings that go back to the layer above. Applied last.",
			},
			{
				Name: "narrowing", Kind: usecase.KindString,
				Enum: []string{string(NarrowingHide), string(NarrowingFlatten)},
				Description: "What happens to the entries the change hides by their level: HIDE (the " +
					"default) keeps them where they are, FLATTEN moves each to the top level as the " +
					"top level's type, labelled with its former parent's title. FLATTEN is not undone " +
					"by switching back.",
			},
			removedLevelsField(),
			{
				Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true,
				Description: "The version last read, from the If-Match header over REST.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: ContainerStructureUpdatedAction, TargetType: containerTarget,
			Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "a container is not an item, and the history is an item's: `ActivityEntry` is " +
				"keyed on `itemId` and `/items/{id}/activity` is its only reader. A container's " +
				"own history has nowhere to be read from. A flatten writes each moved entry's own " +
				"history, as a move does, and a move to another level each moved entry's, as a " +
				"change of its level does.",
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h SetContainerStructure) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	containerID, err := in.ID("container_id")
	if err != nil {
		return nil, err
	}
	preset, err := presetFrom(in, "preset", "preset_id")
	if err != nil {
		return nil, err
	}
	cmd := SetContainerStructureCommand{
		ContainerID: containerID, Preset: preset, ExpectedVersion: in.Int("expected_version"),
		Narrowing: Narrowing(in.String("narrowing")),
	}
	if cmd.RemovedLevels, err = removedLevelsFrom(in); err != nil {
		return nil, err
	}
	if raw, held := in["settings"].(map[string]any); held {
		if cmd.Settings, err = structureValuesFrom(raw); err != nil {
			return nil, err
		}
	}
	if cmd.Reset, err = settingsResetFrom(in); err != nil {
		return nil, err
	}

	result, err := h.Execute(ctx, actor, cmd)
	if err != nil {
		return nil, err
	}
	return structureResultOutput(result), nil
}

// structureResultOutput is the container, its structure in force, and the locks that kept a value.
func structureResultOutput(result StructureResult) usecase.Output {
	out := containerOutput(result.Container)
	out["structure"] = effectiveStructureOutput(result.Structure)
	kept := make([]any, 0, len(result.KeptByLock))
	for _, key := range result.KeptByLock {
		kept = append(kept, string(key))
	}
	out["kept_by_lock"] = kept
	clipped := make([]any, 0, 1)
	for _, setting := range clippedByLevels(result.Structure) {
		clipped = append(clipped, string(setting))
	}
	out["clipped_by_levels"] = clipped
	boardJobOutput(out, result.Job)
	return out
}

// removedLevelsField is the input both structure writes and their previews take.
func removedLevelsField() usecase.Field {
	return usecase.Field{
		Name: "removed_levels", Kind: usecase.KindObject,
		Description: "Per level the new ladder leaves out where entries stand, HIDE or the key " +
			"of a level of the new ladder to move them to; a level not named is hidden. A move " +
			"to a level of another shape, or one that does not hold their children's and " +
			"parents' levels, is refused as levels.move_refuses_children.",
	}
}

// removedLevelsFrom reads removed_levels: each level's choice, HIDE or a level's key.
func removedLevelsFrom(in usecase.Input) (map[string]string, error) {
	raw, held := in["removed_levels"].(map[string]any)
	if !held {
		return nil, nil
	}
	removed := make(map[string]string, len(raw))
	for from, choice := range raw {
		to, ok := choice.(string)
		if !ok || to == "" {
			return nil, shapeInvalid("removed_levels")
		}
		removed[from] = to
	}
	return removed, nil
}
