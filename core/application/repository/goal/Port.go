// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package goal is the storage port of the goals and insight module (M8): periods, goals with
// their linked entries and check-ins, portfolios with their updates, and dashboards. Every method
// runs inside the caller's unit of work, which names the tenant (rule 3).
package goal

import (
	"context"
	"time"

	domain "github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/integration"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// GoalFilter narrows a list of goals; a zero field narrows nothing.
type GoalFilter struct {
	PeriodID shared.ID
	ParentID shared.ID
	OwnerID  shared.ID
	IDs      []shared.ID
	Max      int
}

// Store keeps the module's rows. A write held to a version answers a version conflict when the
// row moved on, and not found when it is gone.
type Store interface {
	Periods(ctx context.Context, limit int) ([]domain.Period, error)
	Period(ctx context.Context, id shared.ID) (domain.Period, error)
	// LockPeriod reads a period and holds it until the transaction ends.
	LockPeriod(ctx context.Context, id shared.ID) (domain.Period, error)
	InsertPeriod(ctx context.Context, p domain.Period, by shared.ID, at time.Time) error
	UpdatePeriod(ctx context.Context, p domain.Period, expected int, at time.Time) error
	// ClosePeriod closes an open period and grades every goal it names, once.
	ClosePeriod(ctx context.Context, id shared.ID, expected int, grades map[shared.ID]float64, by shared.ID, at time.Time) error

	Goals(ctx context.Context, filter GoalFilter) ([]domain.Goal, error)
	// CountGoals counts the workspace's goals and holds their ceiling to the end of the
	// transaction, so two creates count in turn.
	CountGoals(ctx context.Context) (int, error)
	// LockTree holds the workspace's goals - the lock CountGoals takes - to the end of the
	// transaction, so two moves check their parents in turn.
	LockTree(ctx context.Context) error
	Goal(ctx context.Context, id shared.ID) (domain.Goal, error)
	InsertGoal(ctx context.Context, g domain.Goal, by shared.ID, at time.Time) error
	UpdateGoal(ctx context.Context, g domain.Goal, expected int, by shared.ID, at time.Time) error
	// TrashGoal puts a goal in the trash with its links and check-ins, and hands the goals under it
	// to its parent.
	TrashGoal(ctx context.Context, g domain.Goal, expected int, by shared.ID, kind shared.ActorKind, at time.Time) error
	// TrashedGoal reads a goal in the trash; one outside it is shared.ErrNotFound.
	TrashedGoal(ctx context.Context, id shared.ID) (domain.Goal, error)
	// RestoreGoal brings a trashed goal back under its parent, or at the top where the parent is
	// trashed or gone; a goal outside the trash is shared.ErrNotFound.
	RestoreGoal(ctx context.Context, id shared.ID, at time.Time) error

	// LinkedEntries answers the entries linked to each goal.
	LinkedEntries(ctx context.Context, goals []shared.ID) (map[shared.ID][]shared.ID, error)
	GoalsOfEntry(ctx context.Context, entry shared.ID, limit int) ([]shared.ID, error)
	LinkEntries(ctx context.Context, goal shared.ID, entries []shared.ID, by shared.ID, at time.Time) error
	UnlinkEntry(ctx context.Context, goal, entry shared.ID) (bool, error)

	AddCheckIn(ctx context.Context, c domain.CheckIn) error
	CheckIns(ctx context.Context, goal shared.ID, limit int) ([]domain.CheckIn, error)

	Portfolios(ctx context.Context, limit int) ([]domain.Portfolio, error)
	Portfolio(ctx context.Context, id shared.ID) (domain.Portfolio, error)
	InsertPortfolio(ctx context.Context, p domain.Portfolio, by shared.ID, at time.Time) error
	// UpdatePortfolio writes the portfolio and replaces its projects.
	UpdatePortfolio(ctx context.Context, p domain.Portfolio, expected int, by shared.ID, at time.Time) error
	// DeletePortfolio removes a portfolio and its updates and hands its portfolios to its parent.
	DeletePortfolio(ctx context.Context, p domain.Portfolio, expected int) error
	AddStatusUpdate(ctx context.Context, u domain.StatusUpdate) error
	StatusUpdates(ctx context.Context, portfolio shared.ID, limit int) ([]domain.StatusUpdate, error)

	Dashboards(ctx context.Context, limit int) ([]domain.Dashboard, error)
	Dashboard(ctx context.Context, id shared.ID) (domain.Dashboard, error)
	InsertDashboard(ctx context.Context, d domain.Dashboard, at time.Time) error
	UpdateDashboard(ctx context.Context, d domain.Dashboard, expected int, by shared.ID, at time.Time) error
	// TrashDashboard puts a dashboard in the trash, by whom, held to the version read.
	TrashDashboard(ctx context.Context, id shared.ID, expected int, by shared.ID, kind shared.ActorKind, at time.Time) error
	// TrashedDashboard reads a dashboard in the trash; one outside it is shared.ErrNotFound.
	TrashedDashboard(ctx context.Context, id shared.ID) (domain.Dashboard, error)
	// RestoreDashboard brings a trashed dashboard back; one outside the trash is
	// shared.ErrNotFound.
	RestoreDashboard(ctx context.Context, id shared.ID, at time.Time) error

	// Digest answers one person's digest of a dashboard; DigestByID one by its identifier.
	Digest(ctx context.Context, dashboard, account shared.ID) (domain.Digest, error)
	DigestByID(ctx context.Context, id shared.ID) (domain.Digest, error)
	// PutDigest writes a person's digest of a dashboard, replacing theirs; it answers the
	// identifier the row keeps.
	PutDigest(ctx context.Context, d domain.Digest, at time.Time) (shared.ID, error)
	DeleteDigest(ctx context.Context, dashboard, account shared.ID) (bool, error)
	// DigestSent records a digest sent (or skipped, sent nil) and the next moment it is owed.
	DigestSent(ctx context.Context, id shared.ID, sent *time.Time, next time.Time) error
}

// RoadmapLinks stores a portfolio roadmap's public link by its token's hash (migration 0329); the
// hashing is the adapter's, whose pepper it is.
type RoadmapLinks interface {
	// Put writes the link, replacing the portfolio's previous one.
	Put(ctx context.Context, link domain.RoadmapLink, token integration.RoadmapLinkToken) error
	// Find answers the portfolio's link, and false where it has none.
	Find(ctx context.Context, portfolio shared.ID) (domain.RoadmapLink, bool, error)
	// FindByToken answers the link a token names, not found for any other.
	FindByToken(ctx context.Context, token integration.RoadmapLinkToken) (domain.RoadmapLink, error)
	// Delete takes the portfolio's link away and answers whether there was one.
	Delete(ctx context.Context, portfolio shared.ID) (bool, error)
}
