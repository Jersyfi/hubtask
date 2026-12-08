// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jersyfi/hubtask/test/dbtest"
)

// beforeTheObjectsTrash is the last version without migration 0461.
const beforeTheObjectsTrash = 460

// Migration 0461 gives goals, dashboards, sprints, releases and time records a trash (specification
// "levels", application §4): a nullable deleted_at and a valid partial index each, a row written
// before it reading as live, and a second run changing nothing. Run as the owner, neither superuser
// nor BYPASSRLS, as a managed database runs it.
func TestTheObjectsTrashArrivesWithoutTouchingARow(t *testing.T) {
	ctx := context.Background()
	const name = "trash_columns_migration"
	ownerDSN, _ := managedDatabase(ctx, t, name)
	if err := dbtest.MigrateTo(ctx, ownerDSN, beforeTheObjectsTrash); err != nil {
		t.Fatalf("migrating to %d: %v", beforeTheObjectsTrash, err)
	}
	adminDSN := regexp.MustCompile(`/[^/?]+(\?|$)`).ReplaceAllString(dbtest.Start(t).AdminDSN, "/"+name+"$1")
	admin, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	defer admin.Close()

	tenant, period, goal := freshID(t).String(), freshID(t).String(), freshID(t).String()
	for i, step := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, 'trash-cols', 'T')`, []any{tenant}},
		{`INSERT INTO goal_period (id, tenant_id, name, start_on, end_on, state, created_at, updated_at)
		   VALUES ($2, $1, 'Q1', '2026-01-01', '2026-03-31', 'OPEN', now(), now())`, []any{tenant, period}},
		{`INSERT INTO goal (id, tenant_id, period_id, title, status, created_at, updated_at)
		   VALUES ($3, $1, $2, 'Before', 'NONE', now(), now())`, []any{tenant, period, goal}},
	} {
		if _, err := admin.Exec(ctx, step.sql, step.args...); err != nil {
			t.Fatalf("seeding step %d: %v", i, err)
		}
	}

	for run := 1; run <= 2; run++ {
		if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
			t.Fatalf("migrating, run %d: %v", run, err)
		}
	}

	var trashed bool
	if err := admin.QueryRow(ctx, `SELECT deleted_at IS NOT NULL FROM goal WHERE id = $1`, goal).Scan(&trashed); err != nil {
		t.Fatalf("reading the goal: %v", err)
	}
	if trashed {
		t.Error("a goal written before the migration reads as trashed")
	}
	for _, table := range []string{"goal", "dashboard", "sprint", "release", "time_record"} {
		var nullable string
		if err := admin.QueryRow(ctx, `SELECT is_nullable FROM information_schema.columns
		    WHERE table_name = $1 AND column_name = 'deleted_at'`, table).Scan(&nullable); err != nil {
			t.Errorf("%s.deleted_at: %v", table, err)
			continue
		}
		if nullable != "YES" {
			t.Errorf("%s.deleted_at is not nullable", table)
		}
		var valid bool
		if err := admin.QueryRow(ctx, `SELECT i.indisvalid FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
		    WHERE c.relname = $1`, table+"_trashed_idx").Scan(&valid); err != nil || !valid {
			t.Errorf("%s_trashed_idx: valid %v, %v", table, valid, err)
		}
	}
}
