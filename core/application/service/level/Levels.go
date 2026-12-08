// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package level holds the use cases of a workspace's levels (UC-WRK-47): reading them in their
// rank order, and making, changing and deleting the workspace's and its hubs' own. A level of the
// workspace's own is a write an older binary cannot read right, so it waits for the release gate
// (levels.release_incomplete).
package level

import (
	"context"
	"errors"
	"slices"
	"time"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/text"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	ListLevelsName  = "ListLevels"
	CreateLevelName = "CreateLevel"
	ChangeLevelName = "ChangeLevel"
	DeleteLevelName = "DeleteLevel"

	PreviewLevelChangeName = "PreviewLevelChange"

	// Target is the entity name of the audit trail and the change log.
	Target = "level"

	// Stable audit codes: an auditor filters on them (audit.md §2).
	CreatedAction  audit.Action = "level.created"
	ChangedAction  audit.Action = "level.changed"
	ArchivedAction audit.Action = "level.archived"
	DeletedAction  audit.Action = "level.deleted"
	ReadAction     audit.Action = "level.read"

	// A level is the workspace's shape, as an entry type is: the same scopes.
	levelsWrite = "workspace:manage"
	levelsRead  = "items:read"
)

// Authorizer is the one authorisation question this package asks.
type Authorizer interface {
	Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error
}

// Visibility answers, per path, whether the caller may read it, without auditing a row left out.
type Visibility interface {
	Permitted(ctx context.Context, actor appshared.ActorContext, request access.Request, paths [][]identity.Scope) ([]bool, error)
}

// Options asks whether an option is in use where a level is defined, which the gate cannot read
// from an input naming the level by its key.
type Options interface {
	RequireOption(ctx context.Context, actor appshared.ActorContext, hubID, collectionID shared.ID, ref module.OptionRef) error
}

// HubFinder reads a container.
type HubFinder interface {
	Find(ctx context.Context, id shared.ID) (domain.Container, error)
}

// Registry is what every level use case shares.
type Registry struct {
	Levels     repository.Levels
	Authorizer Authorizer
	Visibility Visibility
	Hubs       HubFinder
	Changes    changelog.ChangeLog
	Audit      audit.Sink
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
	HLC        clock.HLCSource
	Text       text.Normalizer
	// Options answers Own levels at a level's hub; nil refuses every level of the workspace's own.
	Options Options
	// Floor and GateMigration are the release gate: a level of the workspace's own is written
	// only once the compatibility floor has reached GateMigration (db.LevelsMigration). A nil
	// Floor keeps the gate closed.
	Floor         persistence.CompatibilityFloor
	GateMigration int64
	// Settings answers the installation's and the plan's bound on levels in use
	// (structure.max_levels); nil leaves MaxWorkspaceLevels.
	Settings settingrepo.Settings
}

// bound reads the bound on levels in use in the caller's transaction.
func (r Registry) bound(ctx context.Context) (int, error) {
	if r.Settings == nil {
		return domain.MaxWorkspaceLevels, nil
	}
	instance, plan, err := r.Settings.Above(ctx, string(domain.MaxLevelsKey))
	if err != nil {
		return 0, err
	}
	return domain.MaxLevels(instance, plan), nil
}

// proposed applies a change to a level and the rank order it stands in, checked as a write would
// be, writing nothing: the level after, what changed, and the order after.
func (r Registry) proposed(
	ctx context.Context, order domain.RankOrder, current domain.LevelDefinition, change domain.LevelChange, now time.Time,
) (domain.LevelDefinition, []domain.FieldChange, domain.RankOrder, error) {
	next, changes, err := current.Changed(change, now, r.Text)
	if err != nil {
		return domain.LevelDefinition{}, nil, domain.RankOrder{}, err
	}
	if change.Position != nil {
		sees := writerSees(current.HubID)
		moved, err := order.Move(current.Key, order.Seen(*change.Position, current.Key, sees), service.OrderKeyBetween)
		if err != nil {
			return domain.LevelDefinition{}, nil, domain.RankOrder{}, conceal(err, order, current.Key, sees)
		}
		if moved.Rank != current.Rank {
			next.Rank = moved.Rank
			changes = append(changes, domain.FieldChange{Field: "rank"})
		}
	}
	levels := order.Levels()
	for i := range levels {
		if levels[i].Key == next.Key {
			levels[i] = next
		}
	}
	after := domain.NewRankOrder(levels)
	if err := r.checkPlacement(ctx, order, after, current, next, change); err != nil {
		return domain.LevelDefinition{}, nil, domain.RankOrder{}, err
	}
	return next, changes, after, nil
}

// checkPlacement holds the rank and the bounds after a change: children that exist and rank
// below, an archive no ladder blocks, an unarchive that fits.
func (r Registry) checkPlacement(
	ctx context.Context, order, after domain.RankOrder, current, next domain.LevelDefinition, change domain.LevelChange,
) error {
	if change.Children != nil {
		if err := after.CheckChildren(next); err != nil {
			return err
		}
	}
	if change.Archived == nil {
		return nil
	}
	switch {
	case *change.Archived && !current.Archived():
		inLadder, err := r.Levels.InLadder(ctx, next.Key)
		if err != nil {
			return err
		}
		if inLadder {
			return shared.ErrConflict.WithDetail("levels.in_ladder").WithParams(map[string]string{"level": next.Key})
		}
	case !*change.Archived && current.Archived():
		bound, err := r.bound(ctx)
		if err != nil {
			return err
		}
		return order.Unarchive(next, bound)
	}
	return nil
}

// partsBroken counts the entries whose parent in another place a change of rank would put at or
// below them (L-8): any at all, and those in collections the caller may read - the only number
// an answer names, so a change scoped to a hub counts no entry of a place its writer cannot read
// (T-36).
func (r Registry) partsBroken(ctx context.Context, actor appshared.ActorContext, before, after domain.RankOrder) (broken bool, readable int, err error) {
	pairs := before.Inverted(after)
	if len(pairs) == 0 {
		return false, 0, nil
	}
	counts, err := r.Levels.CountPartsBrokenByRank(ctx, pairs)
	if err != nil || len(counts) == 0 {
		return false, 0, err
	}
	paths := make([][]identity.Scope, 0, len(counts))
	for _, c := range counts {
		paths = append(paths, service.ContainerScopes(domain.Container{
			ID: c.CollectionID, ParentID: c.HubID, Type: domain.ContainerCollection,
		}))
	}
	allowed := make([]bool, len(paths))
	if r.Visibility != nil {
		if allowed, err = r.Visibility.Permitted(ctx, actor, access.Request{
			Permission: service.PermissionRead, Action: ReadAction, TokenScope: levelsRead, TargetType: Target,
		}, paths); err != nil {
			return false, 0, err
		}
	}
	for i, c := range counts {
		if i < len(allowed) && allowed[i] {
			readable += c.Count
		}
	}
	return true, readable, nil
}

// laddersBroken counts the stored ladders a change of rank would break, of the workspace, the
// presets and the containers the caller may read - as partsBroken, no number of a place its
// writer cannot read (T-36).
func (r Registry) laddersBroken(ctx context.Context, actor appshared.ActorContext, before, after domain.RankOrder) (int, error) {
	ladders, err := r.Levels.Ladders(ctx)
	if err != nil {
		return 0, err
	}
	var broken []domain.StoredLadder
	var paths [][]identity.Scope
	for _, ladder := range ladders {
		if !after.Breaks(ladder) || before.Breaks(ladder) {
			continue
		}
		broken = append(broken, ladder)
		if !ladder.Place.ID.IsZero() {
			paths = append(paths, service.ContainerScopes(ladder.Place))
		}
	}
	allowed := make([]bool, len(paths))
	if r.Visibility != nil && len(paths) > 0 {
		if allowed, err = r.Visibility.Permitted(ctx, actor, access.Request{
			Permission: service.PermissionRead, Action: ReadAction, TokenScope: levelsRead, TargetType: Target,
		}, paths); err != nil {
			return 0, err
		}
	}
	count, next := 0, 0
	for _, ladder := range broken {
		if ladder.Place.ID.IsZero() {
			count++
			continue
		}
		if next < len(allowed) && allowed[next] {
			count++
		}
		next++
	}
	return count, nil
}

// requireRelease refuses a write an older binary cannot read right while the floor has not
// reached the levels' migration.
func (r Registry) requireRelease(ctx context.Context) error {
	incomplete := shared.ErrConflict.WithDetail("levels.release_incomplete")
	if r.Floor == nil || r.GateMigration == 0 {
		return incomplete
	}
	reached, err := r.Floor.Reached(ctx, r.GateMigration)
	if err != nil {
		return err
	}
	if !reached {
		return incomplete
	}
	return nil
}

// requireOwnLevels refuses a write of an own level where Own levels is out of use at the level's
// hub, or at the workspace for one of the workspace's own.
func (r Registry) requireOwnLevels(ctx context.Context, actor appshared.ActorContext, hub shared.ID) error {
	if r.Options == nil {
		return module.OptionRefusal(module.OwnLevels, module.OptionOffCode)
	}
	return r.Options.RequireOption(ctx, actor, hub, "", module.OwnLevels)
}

// authorizeAt asks for STRUCTURE where the level is defined, before any transaction, so that a
// refusal's audit entry is not rolled back with it (audit.md §7).
func (r Registry) authorizeAt(ctx context.Context, actor appshared.ActorContext, action audit.Action, hub shared.ID) error {
	path := []identity.Scope{identity.TenantScope()}
	if !hub.IsZero() {
		path = append(path, identity.HubScope(hub))
	}
	return r.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionStructure, Path: path,
		Action: action, TokenScope: levelsWrite, TargetType: Target, TargetID: actor.TenantID,
	})
}

// order reads the workspace's rank order: its rows, or the system levels where it has none.
func (r Registry) order(ctx context.Context) (domain.RankOrder, bool, error) {
	rows, err := r.Levels.List(ctx)
	if err != nil {
		return domain.RankOrder{}, false, err
	}
	return domain.NewRankOrder(rows), len(rows) > 0, nil
}

// placeOf answers the hub a level is defined at, read before the write's transaction: a level's
// hub never changes.
func (r Registry) placeOf(ctx context.Context, actor appshared.ActorContext, key string) (shared.ID, error) {
	var hub shared.ID
	err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		current, err := r.Levels.Find(ctx, key)
		if errors.Is(err, shared.ErrNotFound) {
			return nil
		}
		hub = current.HubID
		return err
	})
	return hub, err
}

// requireHub refuses a hub that is not one of the workspace's living hubs.
func (r Registry) requireHub(ctx context.Context, hub shared.ID) error {
	unknown := shared.ErrValidation.WithDetail("levels.hub_unknown").
		WithFields(shared.FieldError{Path: "/hub_id", Code: "levels.hub_unknown"})
	if r.Hubs == nil {
		return unknown
	}
	container, err := r.Hubs.Find(ctx, hub)
	if errors.Is(err, shared.ErrNotFound) {
		return unknown
	}
	if err != nil {
		return err
	}
	if container.Type != domain.ContainerHub || container.IsTrashed() {
		return unknown
	}
	return nil
}

// writeSystemRows gives a workspace without rows its three system rows, so the rank is never half
// implicit (specification "levels", data §4.1). Answers the rows written.
func (r Registry) writeSystemRows(ctx context.Context, actor appshared.ActorContext, now time.Time) ([]domain.LevelDefinition, error) {
	rows := domain.SystemLevels()
	for i := range rows {
		rows[i].ID, rows[i].TenantID, rows[i].CreatedAt, rows[i].UpdatedAt, rows[i].Version =
			r.IDs.NewID(), actor.TenantID, now, now, 1
	}
	if err := r.Levels.InsertSystemLevels(ctx, rows, now); err != nil {
		return nil, err
	}
	return rows, nil
}

// readable answers which hubs' own levels the caller may read.
func (r Registry) readable(ctx context.Context, actor appshared.ActorContext, levels []domain.LevelDefinition) (map[shared.ID]bool, error) {
	var hubs []shared.ID
	for _, l := range levels {
		if !l.HubID.IsZero() && !slices.Contains(hubs, l.HubID) {
			hubs = append(hubs, l.HubID)
		}
	}
	readable := map[shared.ID]bool{}
	if len(hubs) == 0 || r.Visibility == nil {
		return readable, nil
	}
	paths := make([][]identity.Scope, 0, len(hubs))
	for _, hub := range hubs {
		paths = append(paths, []identity.Scope{identity.TenantScope(), identity.HubScope(hub)})
	}
	allowed, err := r.Visibility.Permitted(ctx, actor, access.Request{
		Permission: service.PermissionRead, Action: ReadAction, TokenScope: levelsRead, TargetType: Target,
	}, paths)
	if err != nil {
		return nil, err
	}
	for i, hub := range hubs {
		readable[hub] = i < len(allowed) && allowed[i]
	}
	return readable, nil
}

// record writes the change for offline clients and the evidence, in the write's transaction. A
// workspace's level is vocabulary and names no container; a hub's own names its hub, so only the
// hub's readers receive it (contract §16). Names go to the trail as fingerprints (rule 10).
func (r Registry) record(
	ctx context.Context, actor appshared.ActorContext, level domain.LevelDefinition, op changelog.Operation,
	action audit.Action, changes []domain.FieldChange, now time.Time,
) error {
	var payload map[string]any
	if op != changelog.Delete {
		payload = SyncRecord(level)
	}
	if err := r.Changes.Record(ctx, changelog.Change{
		TenantID: actor.TenantID, Entity: Target, EntityID: level.ID, Op: op,
		ContainerID: level.HubID, ActorID: actor.AccountID, HLC: r.HLC.Next(), Payload: payload,
	}); err != nil {
		return err
	}
	if action == "" {
		return nil
	}
	trail := make([]audit.Change, 0, len(changes)+1)
	trail = append(trail, audit.Change{Field: "key", Classification: audit.Open, To: level.Key})
	for _, change := range changes {
		classification := audit.Open
		switch change.Field {
		case "name", "plural_name", "translations":
			classification = audit.Sensitive
		}
		trail = append(trail, audit.Change{Field: change.Field, Classification: classification, To: change.To})
	}
	return r.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: now, Action: action,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: Target, TargetID: level.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(trail...),
	})
}

// SyncRecord is the level's change record (contract §16): the device orders by rank_key as the
// server does.
func SyncRecord(l domain.LevelDefinition) map[string]any {
	record := map[string]any(Output(l, -1))
	delete(record, "rank")
	record["rank_key"] = l.Rank
	return record
}

// writerSees answers which levels a write of a level of hub - zero for the workspace - counts and
// names: the system levels, the workspace's own and that hub's own, as the list answers them with
// hub_id. Another hub's own levels keep their places unseen (security-performance §3).
func writerSees(hub shared.ID) func(domain.LevelDefinition) bool {
	return func(l domain.LevelDefinition) bool { return l.HubID.IsZero() || l.HubID == hub }
}

// conceal keeps a refusal of the rank order from naming a level the writer does not see: it
// becomes levels.order_hidden, naming only the level written.
func conceal(err error, order domain.RankOrder, key string, sees func(domain.LevelDefinition) bool) error {
	refusal := shared.AsError(err)
	if refusal == nil {
		return err
	}
	for _, name := range []string{"level", "child_level"} {
		if l, ok := order.Find(refusal.Params[name]); ok && !sees(l) {
			return shared.ErrValidation.WithDetail("levels.order_hidden").WithParams(map[string]string{"level": key})
		}
	}
	return err
}
