// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package level_test

import (
	"context"
	"errors"
	"slices"
	"time"

	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	levelservice "github.com/Jersyfi/hubtask/core/application/service/level"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/text"
)

var (
	tenant = shared.MustParseID("018f0000-0000-7000-8000-000000000001")
	hubA   = shared.MustParseID("018f0000-0000-7000-8000-000000000002")
	hubB   = shared.MustParseID("018f0000-0000-7000-8000-000000000003")
	lena   = shared.MustParseID("018f0000-0000-7000-8000-0000000000a1")
)

// memoryLevels is the level store in memory, with the ladders and the parents in another place a
// preview reads.
type memoryLevels struct {
	rows    []domain.LevelDefinition
	inUse   map[string]bool
	ladders []domain.StoredLadder
	// parts is one pair of levels per entry with a parent in another place; partIn the
	// collection of the entry at the same index, storiesIn where it names none.
	parts  []domain.LevelPair
	partIn []shared.ID
}

var storiesIn = shared.MustParseID("018f0000-0000-7000-8000-000000000c01")

func (m *memoryLevels) List(context.Context) ([]domain.LevelDefinition, error) {
	return slices.Clone(m.rows), nil
}

func (m *memoryLevels) Find(_ context.Context, key string) (domain.LevelDefinition, error) {
	for _, row := range m.rows {
		if row.Key == key {
			return row, nil
		}
	}
	return domain.LevelDefinition{}, shared.ErrNotFound.WithDetail("levels.not_found")
}

func (m *memoryLevels) LockVocabulary(context.Context) error { return nil }

func (m *memoryLevels) KeyTaken(ctx context.Context, key string) (bool, error) {
	_, err := m.Find(ctx, key)
	return err == nil, nil
}

func (m *memoryLevels) Insert(_ context.Context, level domain.LevelDefinition) error {
	m.rows = append(m.rows, level)
	return nil
}

func (m *memoryLevels) InsertSystemLevels(_ context.Context, levels []domain.LevelDefinition, _ time.Time) error {
	m.rows = append(m.rows, levels...)
	return nil
}

func (m *memoryLevels) Update(_ context.Context, level domain.LevelDefinition, expected int) error {
	for i, row := range m.rows {
		if row.Key == level.Key {
			if row.Version != expected {
				return shared.ErrVersionConflict
			}
			level.Version = expected + 1
			m.rows[i] = level
			return nil
		}
	}
	return shared.ErrNotFound
}

func (m *memoryLevels) Delete(_ context.Context, key string) error {
	m.rows = slices.DeleteFunc(m.rows, func(l domain.LevelDefinition) bool { return l.Key == key })
	return nil
}

func (m *memoryLevels) InUse(_ context.Context, key string) (bool, error) { return m.inUse[key], nil }

func (m *memoryLevels) InLadder(context.Context, string) (bool, error) { return false, nil }
func (m *memoryLevels) OfHubInCollection(context.Context, shared.ID, shared.ID) (bool, error) {
	return false, nil
}

func (m *memoryLevels) Ladders(context.Context) ([]domain.StoredLadder, error) {
	return slices.Clone(m.ladders), nil
}

func (m *memoryLevels) CountPartsBrokenByRank(_ context.Context, pairs []domain.LevelPair) ([]domain.PartsBroken, error) {
	var counts []domain.PartsBroken
	for i, part := range m.parts {
		if !slices.Contains(pairs, part) {
			continue
		}
		in := storiesIn
		if i < len(m.partIn) {
			in = m.partIn[i]
		}
		at := slices.IndexFunc(counts, func(c domain.PartsBroken) bool { return c.CollectionID == in })
		if at < 0 {
			counts = append(counts, domain.PartsBroken{HubID: hubA, CollectionID: in})
			at = len(counts) - 1
		}
		counts[at].Count++
	}
	return counts, nil
}

type allow struct{}

func (allow) Authorize(context.Context, appshared.ActorContext, access.Request) error { return nil }

func (allow) Permitted(_ context.Context, _ appshared.ActorContext, _ access.Request, paths [][]identity.Scope) ([]bool, error) {
	out := make([]bool, len(paths))
	for i := range out {
		out[i] = true
	}
	return out, nil
}

type hubs struct{}

func (hubs) Find(_ context.Context, id shared.ID) (domain.Container, error) {
	if id == hubA || id == hubB {
		return domain.Container{ID: id, TenantID: tenant, Type: domain.ContainerHub}, nil
	}
	return domain.Container{}, shared.ErrNotFound
}

type noChanges struct{}

func (noChanges) Record(context.Context, changelog.Change) error { return nil }

type noAudit struct{}

func (noAudit) Append(context.Context, audit.Entry) error { return nil }

type direct struct{}

func (direct) Within(ctx context.Context, _ persistence.Scope, fn func(context.Context) error) error {
	return fn(ctx)
}

func (direct) WithinReadOnly(ctx context.Context, _ persistence.Scope, fn func(context.Context) error) error {
	return fn(ctx)
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC) }

type sequence struct{ next *int }

func (s sequence) NewID() shared.ID {
	*s.next++
	return shared.MustParseID("018f0000-0000-7000-8000-" + twelve(*s.next))
}

func twelve(n int) string {
	digits := "000000000000"
	value := []byte(digits)
	for i := len(value) - 1; n > 0 && i >= 0; i-- {
		value[i] = byte('0' + n%10)
		n /= 10
	}
	return string(value)
}

type hlc struct{}

func (hlc) Next() shared.HLC { return shared.HLC{} }

type open struct{}

func (open) Reached(context.Context, int64) (bool, error) { return true, nil }

// options answers Own levels by the hubs it holds off; the workspace's own with hubs[""].
type options struct{ off map[shared.ID]bool }

func (o options) RequireOption(_ context.Context, _ appshared.ActorContext, hub, _ shared.ID, ref module.OptionRef) error {
	if o.off[hub] {
		return module.OptionRefusal(ref, module.OptionOffCode)
	}
	return nil
}

func registry(store *memoryLevels, opts levelservice.Options) levelservice.Registry {
	counter := 0
	return levelservice.Registry{
		Levels: store, Authorizer: allow{}, Visibility: allow{}, Hubs: hubs{}, Changes: noChanges{},
		Audit: noAudit{}, UnitOfWork: direct{}, Clock: fixedClock{}, IDs: sequence{next: &counter},
		HLC: hlc{}, Text: text.Composing{}, Floor: open{}, GateMigration: 451, Options: opts,
	}
}

func member() appshared.ActorContext {
	return appshared.ActorContext{
		Kind: appshared.ActorUser, TenantID: tenant, AccountID: lena,
		Scopes: []string{"items:read", "workspace:manage"},
	}
}

func refused(err error, code string) bool {
	var refusal *shared.Error
	return errors.As(err, &refusal) && refusal.DetailCode == code
}
