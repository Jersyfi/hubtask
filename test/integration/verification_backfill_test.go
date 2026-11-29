// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"regexp"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jersyfi/hubtask/db"
	"github.com/Jersyfi/hubtask/test/dbtest"
)

const beforeTheVerificationBackfill = 462

// 0463 writes the Wiki's *Verification* ON where the Wiki is stored on, at every level and with the
// Wiki's hold, as 0460 wrote the Wiki's other options, and at every hub that stores *Drafts* true,
// so a hub that held the joined option keeps both (data §6.1). The drafts flag stays as stored. It
// runs as the owner, neither superuser nor BYPASSRLS, and a rerun writes nothing.
func TestTheVerificationBackfillKeepsWhatEveryHubHas(t *testing.T) {
	ctx := context.Background()
	const name = "verification_backfill"
	ownerDSN, _ := managedDatabase(ctx, t, name)
	if err := dbtest.MigrateTo(ctx, ownerDSN, beforeTheVerificationBackfill); err != nil {
		t.Fatalf("migrating to %d: %v", beforeTheVerificationBackfill, err)
	}
	adminDSN := regexp.MustCompile(`/[^/?]+(\?|$)`).ReplaceAllString(dbtest.Start(t).AdminDSN, "/"+name+"$1")
	admin, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	defer admin.Close()

	one, other := freshID(t).String(), freshID(t).String()
	drafting, wiki, bare, closed := freshID(t).String(), freshID(t).String(), freshID(t).String(), freshID(t).String()
	plan := freshID(t).String()
	var version int64
	if err := admin.QueryRow(ctx, `SELECT value::text::bigint FROM instance_setting WHERE key = 'level.version'`).Scan(&version); err != nil {
		t.Fatalf("reading the installation level's version: %v", err)
	}
	for i, step := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, 'verification-a', 'A'), ($2, 'verification-b', 'B')`, []any{one, other}},
		{`INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by, policies) VALUES
		    ($1, $5, 'HUB', NULL, 'Drafting', 'a', gen_random_uuid(), '{}'),
		    ($2, $5, 'HUB', NULL, 'Wiki', 'b', gen_random_uuid(), '{}'),
		    ($3, $5, 'HUB', NULL, 'Bare', 'c', gen_random_uuid(), '{}'),
		    ($4, $6, 'HUB', NULL, 'Closed', 'd', gen_random_uuid(), '{}')`,
			[]any{drafting, wiki, bare, closed, one, other}},
		{`INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, updated_at) VALUES
		    (gen_random_uuid(), $1, 'HUB', $3, 'knowledge.drafts', 'true', 'SET', now()),
		    (gen_random_uuid(), $1, 'HUB', $4, 'module.knowledge', 'true', 'SET', now()),
		    (gen_random_uuid(), $1, 'HUB', $5, 'knowledge.drafts', 'false', 'SET', now()),
		    (gen_random_uuid(), $2, 'WORKSPACE', $2, 'module.knowledge', 'true', 'LOCK', now()),
		    (gen_random_uuid(), $2, 'HUB', $6, 'module.knowledge', 'false', 'SET', now()),
		    (gen_random_uuid(), $2, 'HUB', $6, 'module.knowledge.verification', '"OFF"', 'SET', now())`,
			[]any{one, other, drafting, wiki, bare, closed}},
		{`INSERT INTO plan (id, name, display_name, created_at, updated_at) VALUES ($1, 'verification-plan', 'Plan', now(), now())`, []any{plan}},
		{`INSERT INTO plan_setting (plan_id, key, value, locked) VALUES ($1, 'module.knowledge', 'true', true)`, []any{plan}},
	} {
		if _, err := admin.Exec(ctx, step.sql, step.args...); err != nil {
			t.Fatalf("seeding step %d: %v", i, err)
		}
	}

	if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
		t.Fatalf("migrating: %v", err)
	}

	read := func(sql string, args ...any) string {
		t.Helper()
		var value string
		if err := admin.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
			t.Fatalf("reading %q %v: %v", sql, args, err)
		}
		return value
	}
	stored := `SELECT coalesce((SELECT value::text || ' ' || hold FROM setting_value
	             WHERE tenant_id = $1 AND scope_id = $2 AND key = $3), 'none')`
	for _, row := range []struct{ tenant, scope, key, want string }{
		{one, drafting, "module.knowledge.verification", `"ON" SET`}, // drafts on: both kept
		{one, drafting, "knowledge.drafts", "true SET"},
		{one, wiki, "module.knowledge.verification", `"ON" SET`},
		{one, bare, "module.knowledge.verification", "none"}, // drafts stored off, the Wiki not stored
		{one, one, "module.knowledge.verification", "none"},
		{other, other, "module.knowledge.verification", `"ON" LOCK`},
		{other, closed, "module.knowledge.verification", `"OFF" SET`}, // stored before: kept
	} {
		if got := read(stored, row.tenant, row.scope, row.key); got != row.want {
			t.Errorf("%s at %s: %s, want %s", row.key, row.scope, got, row.want)
		}
	}
	if got := read(`SELECT coalesce((SELECT value::text || ' ' || locked::text FROM plan_setting
	                 WHERE plan_id = $1 AND key = 'module.knowledge.verification'), 'none')`, plan); got != `"ON" true` {
		t.Errorf("the plan's verification: %s, want ON locked", got)
	}
	if got := read(`SELECT value::text FROM instance_setting WHERE key = 'level.version'`); got != strconv.FormatInt(version+1, 10) {
		t.Errorf("the installation level's version is %s, want %d", got, version+1)
	}
	if got := read(`SELECT count(*)::text FROM pg_policies WHERE policyname = 'verification_backfill'`); got != "0" {
		t.Errorf("the migration left %s of its own policies behind", got)
	}

	rows := `SELECT ((SELECT count(*) FROM setting_value WHERE key = 'module.knowledge.verification') +
	                (SELECT count(*) FROM plan_setting WHERE key = 'module.knowledge.verification') +
	                (SELECT count(*) FROM instance_setting WHERE key = 'module.knowledge.verification'))::text`
	before := read(rows)
	source, err := db.Migrations.ReadFile("migrations/0463_verification_option_backfill.sql")
	if err != nil {
		t.Fatalf("reading 0463: %v", err)
	}
	block := regexp.MustCompile(`(?s)-- \+goose StatementBegin\n(.*?)-- \+goose StatementEnd`).FindStringSubmatch(string(source))
	if block == nil {
		t.Fatal("0463 holds no statement block")
	}
	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	defer owner.Close()
	if _, err := owner.Exec(ctx, block[1]); err != nil {
		t.Fatalf("running 0463 again: %v", err)
	}
	if after := read(rows); after != before {
		t.Errorf("a rerun changed the verification rows from %s to %s", before, after)
	}
}
