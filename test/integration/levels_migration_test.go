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

// The levels' migrations, 0451 to 0457, one step at a time on a database owned by a migrator that is
// neither superuser nor BYPASSRLS. The PostgreSQL major is the suite's image
// (HUBTASK_TEST_POSTGRES_IMAGE): the default runs 16, the support matrix's nightly job 15.
const (
	beforeTheLevels       = 450
	afterTheRootCheckDrop = 454
	afterTheConstraints   = 455
)

// The CHECK "a root is a task" is found by its columns and dropped; the CHECK on bucket_id stays;
// the constraints 0455 adds stand NOT VALID until 0456 and 0457 validate them, over rows written
// before - a root of every shape among them.
func TestTheLevelsMigrationsDropTheRootCheckAndValidateEachConstraint(t *testing.T) {
	ctx := context.Background()
	const name = "levels_migration"
	ownerDSN, _ := managedDatabase(ctx, t, name)
	if err := dbtest.MigrateTo(ctx, ownerDSN, beforeTheLevels); err != nil {
		t.Fatalf("migrating to %d: %v", beforeTheLevels, err)
	}
	adminDSN := regexp.MustCompile(`/[^/?]+(\?|$)`).ReplaceAllString(dbtest.Start(t).AdminDSN, "/"+name+"$1")
	admin, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	defer admin.Close()

	tenant, hub, collection, task := freshID(t).String(), freshID(t).String(), freshID(t).String(), freshID(t).String()
	for i, step := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, 'levels-migration', 'L')`, []any{tenant}},
		{`INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by)
		    VALUES ($2, $1, 'HUB', NULL, 'Hub', 'a', $1), ($3, $1, 'COLLECTION', $2, 'List', 'a', $1)`, []any{tenant, hub, collection}},
		{`INSERT INTO work_item (id, tenant_id, collection_id, type, parent_id, path, depth, title, order_key, created_by)
		    VALUES ($3, $1, $2, 'TASK', NULL, $4, 0, 'A task', 'a', $1)`, []any{tenant, collection, task, "/" + task + "/"}},
	} {
		if _, err := admin.Exec(ctx, step.sql, step.args...); err != nil {
			t.Fatalf("seeding step %d: %v", i, err)
		}
	}

	checkOver := func(columns ...string) bool {
		t.Helper()
		var found bool
		if err := admin.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM pg_constraint c
			  WHERE c.conrelid = 'work_item'::regclass AND c.contype = 'c'
			    AND (SELECT array_agg(a.attname::text ORDER BY a.attname) FROM pg_attribute a
			          WHERE a.attrelid = c.conrelid AND a.attnum = ANY (c.conkey)) = $1)`, columns).Scan(&found); err != nil {
			t.Fatalf("reading the CHECKs over %v: %v", columns, err)
		}
		return found
	}
	if !checkOver("parent_id", "type") {
		t.Fatal("before 0454 the CHECK over type and parent_id is missing, so the test proves nothing")
	}

	if err := dbtest.MigrateTo(ctx, ownerDSN, afterTheRootCheckDrop); err != nil {
		t.Fatalf("migrating to %d: %v", afterTheRootCheckDrop, err)
	}
	if checkOver("parent_id", "type") {
		t.Error("after 0454 a CHECK over exactly type and parent_id is still there")
	}
	if !checkOver("bucket_id", "type") {
		t.Error("0454 dropped the CHECK bucket_id IS NULL OR type = 'TASK', which stays")
	}
	// A work package without a parent is a row the database takes now.
	standalone := freshID(t).String()
	if _, err := admin.Exec(ctx, `INSERT INTO work_item (id, tenant_id, collection_id, type, parent_id, path, depth, title, order_key, created_by)
		VALUES ($1, $2, $3, 'WORK_PACKAGE', NULL, $4, 0, 'A standalone step group', 'b', $2)`,
		standalone, tenant, collection, "/"+standalone+"/"); err != nil {
		t.Errorf("a standalone work package is refused after 0454: %v", err)
	}

	if err := dbtest.MigrateTo(ctx, ownerDSN, afterTheConstraints); err != nil {
		t.Fatalf("migrating to %d: %v", afterTheConstraints, err)
	}
	constraints := map[string]string{
		"work_item_level_own_check":         "work_item",
		"work_item_level_fkey":              "work_item",
		"work_item_part_of_fkey":            "work_item",
		"work_item_part_of_or_parent_check": "work_item",
		"work_item_part_of_not_self_check":  "work_item",
		"entry_type_level_key_check":        "entry_type",
		"entry_type_level_fkey":             "entry_type",
	}
	validated := func(name, table string) bool {
		t.Helper()
		var v bool
		if err := admin.QueryRow(ctx, `SELECT convalidated FROM pg_constraint WHERE conname = $1 AND conrelid = $2::regclass`,
			name, table).Scan(&v); err != nil {
			t.Fatalf("reading %s on %s: %v", name, table, err)
		}
		return v
	}
	for name, table := range constraints {
		if validated(name, table) {
			t.Errorf("%s is valid right after 0455; it has to be added NOT VALID so the ALTER scans nothing", name)
		}
	}

	if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
		t.Fatalf("migrating: %v", err)
	}
	for name, table := range constraints {
		if !validated(name, table) {
			t.Errorf("%s is still NOT VALID after 0457", name)
		}
	}
	// One parent of either kind: a part beside a tree parent is refused.
	both := freshID(t).String()
	if _, err := admin.Exec(ctx, `INSERT INTO work_item (id, tenant_id, collection_id, type, parent_id, part_of_id, path, depth, title, order_key, created_by)
		VALUES ($1, $2, $3, 'WORK_PACKAGE', $4, $4, $5, 1, 'Both', 'c', $2)`,
		both, tenant, collection, task, "/"+task+"/"+both+"/"); err == nil {
		t.Error("an entry with a tree parent and a parent in another place was written")
	}
	// A system level is never stored on an entry: one spelling per level.
	if _, err := admin.Exec(ctx, `UPDATE work_item SET level = 'task' WHERE id = $1`, task); err == nil {
		t.Error("a system level's key was stored on an entry")
	}
}
