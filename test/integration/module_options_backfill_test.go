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

const (
	beforeTheOptionsBackfill = 459
	theOptionsBackfill       = 460
)

// The flag options 0460 never writes (data §6.1): each keeps what it stores and its default.
var flagOptionKeys = []string{"knowledge.public_links", "knowledge.drafts", "servicedesk.public_forms", "goals.public_roadmaps"}

// 0460 writes every option of a product ON where the product is stored on, at every level and with
// the product's hold, so nothing a place has today disappears (UC-WRK-50 check 13); Agents'
// *Every act approved* AVAILABLE above the hubs; help articles only where the desk is on too;
// *Types and forms* where a structure layer names entry types; `module.insight` where
// `module.goals` is stored. It runs as the owner, neither superuser nor BYPASSRLS, so the forced
// row security on setting_value, tenant and container applies to it, and a rerun writes nothing.
func TestTheOptionsBackfillKeepsWhatEveryPlaceHas(t *testing.T) {
	ctx := context.Background()
	const name = "module_options_backfill"
	ownerDSN, _ := managedDatabase(ctx, t, name)
	if err := dbtest.MigrateTo(ctx, ownerDSN, beforeTheOptionsBackfill); err != nil {
		t.Fatalf("migrating to %d: %v", beforeTheOptionsBackfill, err)
	}
	adminDSN := regexp.MustCompile(`/[^/?]+(\?|$)`).ReplaceAllString(dbtest.Start(t).AdminDSN, "/"+name+"$1")
	admin, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	defer admin.Close()

	one, other := freshID(t).String(), freshID(t).String()
	desk, bare, typed, plain := freshID(t).String(), freshID(t).String(), freshID(t).String(), freshID(t).String()
	plan := freshID(t).String()
	var version int64
	if err := admin.QueryRow(ctx, `SELECT value::text::bigint FROM instance_setting WHERE key = 'level.version'`).Scan(&version); err != nil {
		t.Fatalf("reading the installation level's version: %v", err)
	}
	for i, step := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, 'options-a', 'A')`, []any{one}},
		{`INSERT INTO tenant (id, slug, display_name, settings) VALUES
		    ($1, 'options-b', 'B', '{"structure": {"settings": {"entry_types": {}}}}')`, []any{other}},
		{`INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by, policies) VALUES
		    ($1, $5, 'HUB', NULL, 'Desk', 'a', gen_random_uuid(), '{}'),
		    ($2, $5, 'HUB', NULL, 'Bare', 'b', gen_random_uuid(), '{}'),
		    ($4, $6, 'HUB', NULL, 'Plain', 'd', gen_random_uuid(), '{"structure": {"settings": {}}}'),
		    ($3, $6, 'COLLECTION', $4, 'Typed', 'c', gen_random_uuid(),
		     '{"structure": {"settings": {"entry_types": {"task": ["bug"]}}}}')`,
			[]any{desk, bare, typed, plain, one, other}},
		{`INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, updated_at) VALUES
		    (gen_random_uuid(), $1, 'WORKSPACE', $1, 'module.workflows', 'true', 'LOCK', now()),
		    (gen_random_uuid(), $1, 'WORKSPACE', $1, 'module.workflows.approvals', '"OFF"', 'SET', now()),
		    (gen_random_uuid(), $1, 'WORKSPACE', $1, 'module.planning', 'false', 'SET', now()),
		    (gen_random_uuid(), $1, 'WORKSPACE', $1, 'module.goals', 'true', 'SET', now()),
		    (gen_random_uuid(), $1, 'WORKSPACE', $1, 'knowledge.drafts', 'true', 'SET', now()),
		    (gen_random_uuid(), $1, 'HUB', $3, 'module.knowledge', 'true', 'SET', now()),
		    (gen_random_uuid(), $1, 'HUB', $3, 'module.service_desk', 'true', 'SET', now()),
		    (gen_random_uuid(), $1, 'HUB', $3, 'module.goals', 'false', 'SET', now()),
		    (gen_random_uuid(), $1, 'HUB', $3, 'module.agents', 'true', 'SET', now()),
		    (gen_random_uuid(), $1, 'HUB', $4, 'module.knowledge', 'true', 'SET', now()),
		    (gen_random_uuid(), $2, 'WORKSPACE', $2, 'module.knowledge', 'true', 'SET', now()),
		    (gen_random_uuid(), $2, 'WORKSPACE', $2, 'module.service_desk', 'true', 'SET', now())`,
			[]any{one, other, desk, bare}},
		{`INSERT INTO plan (id, name, display_name, created_at, updated_at) VALUES ($1, 'options-plan', 'Plan', now(), now())`, []any{plan}},
		{`INSERT INTO plan_setting (plan_id, key, value, locked) VALUES
		    ($1, 'module.time', 'true', true), ($1, 'module.agents', 'true', true)`, []any{plan}},
		{`INSERT INTO instance_setting (key, value, lock_origin) VALUES ('module.assets', 'true', 'INSTANCE')
		    ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, lock_origin = EXCLUDED.lock_origin`, nil},
	} {
		if _, err := admin.Exec(ctx, step.sql, step.args...); err != nil {
			t.Fatalf("seeding step %d: %v", i, err)
		}
	}

	// Up to 0460 alone: 0463 moves the installation level's version again.
	if err := dbtest.MigrateTo(ctx, ownerDSN, theOptionsBackfill); err != nil {
		t.Fatalf("migrating to %d: %v", theOptionsBackfill, err)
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
		{one, one, "module.workflows.types_forms", `"ON" LOCK`},
		{one, one, "module.workflows.own_levels", `"ON" LOCK`},
		{one, one, "module.workflows.approvals", `"OFF" SET`}, // stored before: kept
		{one, one, "module.planning.estimates", "none"},       // the product stored off
		{one, one, "module.goals.portfolios", `"ON" SET`},
		{one, one, "module.insight", "true SET"},
		{one, desk, "module.insight", "false SET"},
		{one, desk, "module.knowledge.comments", `"ON" SET`},
		{one, desk, "module.knowledge.translations", `"ON" SET`},
		{one, desk, "module.knowledge.help_articles", `"ON" SET`},
		{one, desk, "module.service_desk.promises", `"ON" SET`},
		{one, desk, "module.service_desk.organisations", `"ON" SET`},
		{one, desk, "module.agents.approve_every_act", "none"}, // never at a hub
		{one, one, "module.agents.approve_every_act", `"AVAILABLE" SET`},
		{one, bare, "module.knowledge.comments", `"ON" SET`},
		{one, bare, "module.knowledge.help_articles", "none"}, // no desk at the hub or above it
		{other, other, "module.knowledge.help_articles", `"ON" SET`},
		{other, other, "module.workflows.types_forms", `"ON" SET`},
		{other, typed, "module.workflows.types_forms", `"ON" SET`},
		{other, plain, "module.workflows.types_forms", "none"},
		{other, other, "module.agents.approve_every_act", "none"},
	} {
		if got := read(stored, row.tenant, row.scope, row.key); got != row.want {
			t.Errorf("%s at %s: %s, want %s", row.key, row.scope, got, row.want)
		}
	}
	if got := read(`SELECT level FROM setting_value WHERE scope_id = $1 AND key = 'module.workflows.types_forms'`, typed); got != "COLLECTION" {
		t.Errorf("types and forms at the collection is stored at %s", got)
	}
	planned := `SELECT coalesce((SELECT value::text || ' ' || locked::text FROM plan_setting WHERE plan_id = $1 AND key = $2), 'none')`
	for key, want := range map[string]string{
		"module.time.timesheets":          `"ON" true`,
		"module.time.rates_budgets":       `"ON" true`,
		"module.agents.approve_every_act": `"AVAILABLE" false`,
	} {
		if got := read(planned, plan, key); got != want {
			t.Errorf("the plan's %s: %s, want %s", key, got, want)
		}
	}
	installed := `SELECT coalesce((SELECT value::text || ' ' || lock_origin FROM instance_setting WHERE key = $1), 'none')`
	for key, want := range map[string]string{
		"module.assets.discovery": `"ON" INSTANCE`,
		"module.assets.software":  `"ON" INSTANCE`,
	} {
		if got := read(installed, key); got != want {
			t.Errorf("the installation's %s: %s, want %s", key, got, want)
		}
	}
	flags := `SELECT ((SELECT count(*) FROM setting_value WHERE key = ANY($1)) +
	                 (SELECT count(*) FROM plan_setting WHERE key = ANY($1)) +
	                 (SELECT count(*) FROM instance_setting WHERE key = ANY($1)))::text`
	if got := read(flags, flagOptionKeys); got != "1" {
		t.Errorf("%s flag option rows, want only the one stored before", got)
	}
	if got := read(stored, one, one, "knowledge.drafts"); got != "true SET" {
		t.Errorf("the stored drafts flag is %s, want kept", got)
	}
	if got := read(`SELECT value::text FROM instance_setting WHERE key = 'level.version'`); got != strconv.FormatInt(version+1, 10) {
		t.Errorf("the installation level's version is %s, want %d", got, version+1)
	}
	if got := read(`SELECT count(*)::text FROM pg_policies WHERE policyname = 'module_options_backfill'`); got != "0" {
		t.Errorf("the migration left %s of its own policies behind", got)
	}

	options := `SELECT ((SELECT count(*) FROM setting_value WHERE key LIKE 'module.%.%' OR key = 'module.insight') +
	                   (SELECT count(*) FROM plan_setting WHERE key LIKE 'module.%.%') +
	                   (SELECT count(*) FROM instance_setting WHERE key LIKE 'module.%.%'))::text`
	before := read(options)
	source, err := db.Migrations.ReadFile("migrations/0460_module_options_backfill.sql")
	if err != nil {
		t.Fatalf("reading 0460: %v", err)
	}
	block := regexp.MustCompile(`(?s)-- \+goose StatementBegin\n(.*?)-- \+goose StatementEnd`).FindStringSubmatch(string(source))
	if block == nil {
		t.Fatal("0460 holds no statement block")
	}
	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	defer owner.Close()
	if _, err := owner.Exec(ctx, block[1]); err != nil {
		t.Fatalf("running 0460 again: %v", err)
	}
	if after := read(options); after != before {
		t.Errorf("a rerun changed the option rows from %s to %s", before, after)
	}
}
