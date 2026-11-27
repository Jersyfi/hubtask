// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/db"
	"github.com/Jersyfi/hubtask/test/dbtest"
)

const (
	beforeTheViewsBackfill = 458
	theViewsBackfill       = 459
	oldListViews           = `{"offered": ["LIST_COLLAPSED"], "default": "LIST_COLLAPSED"}`
	oldTasksViews          = `{"offered": ["LIST_COLLAPSED", "LIST_EXPANDED"], "default": "LIST_COLLAPSED"}`
	reorderedTasksViews    = `{"offered": ["LIST_EXPANDED", "LIST_COLLAPSED"], "default": "LIST_COLLAPSED"}`
	chosenViews            = `{"offered": ["KANBAN"], "default": "KANBAN"}`
	everyLayoutViews       = `{"offered": ["LIST_COLLAPSED", "LIST_EXPANDED", "KANBAN", "TIMELINE", "CALENDAR"], "default": "LIST_COLLAPSED"}`
)

// 0459 gives exactly the old List and Tasks views every layout, in the four places a layer or a
// preset is stored, and leaves a reordered or chosen value alone. It runs as the owner, neither
// superuser nor BYPASSRLS, so the forced row security on container, tenant and structure_preset
// applies to it; a walk stopped in its second batch resumes after the first.
func TestTheViewsBackfillRewritesExactlyTheOldListAndTasks(t *testing.T) {
	ctx := context.Background()
	const name = "structure_views_backfill"
	ownerDSN, _ := managedDatabase(ctx, t, name)
	if err := dbtest.MigrateTo(ctx, ownerDSN, beforeTheViewsBackfill); err != nil {
		t.Fatalf("migrating to %d: %v", beforeTheViewsBackfill, err)
	}
	adminDSN := regexp.MustCompile(`/[^/?]+(\?|$)`).ReplaceAllString(dbtest.Start(t).AdminDSN, "/"+name+"$1")
	admin, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	defer admin.Close()

	layer := func(views string) string {
		return `{"structure": {"preset": "list", "settings": {"views": ` + views + `}}}`
	}
	one, other := freshID(t).String(), freshID(t).String()
	for _, step := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name, settings) VALUES ($1, 'views-one', 'Views one', $2::jsonb)`,
			[]any{one, layer(oldListViews)}},
		{`INSERT INTO tenant (id, slug, display_name, settings) VALUES ($1, 'views-other', 'Views other', $2::jsonb)`,
			[]any{other, layer(reorderedTasksViews)}},
		// 600 hubs, oldest first: 520 old List, 40 old Tasks between them, then a reordered and a
		// chosen value, so the walk takes two batches and leaves 40 alone.
		{`INSERT INTO container (id, tenant_id, type, name, order_key, created_by, created_at, policies)
		  SELECT gen_random_uuid(), $1::uuid, 'HUB', 'Hub ' || g, 'a' || g, gen_random_uuid(),
		         now() - make_interval(secs => 1000 - g),
		         CASE WHEN g <= 520 THEN $2::jsonb WHEN g <= 560 THEN $3::jsonb
		              WHEN g <= 580 THEN $4::jsonb ELSE $5::jsonb END
		  FROM generate_series(1, 600) g`,
			[]any{one, layer(oldListViews), layer(oldTasksViews), layer(reorderedTasksViews), layer(chosenViews)}},
		{`INSERT INTO structure_preset (tenant_id, id, origin, name, settings, created_at)
		  VALUES ($1, gen_random_uuid(), 'WORKSPACE', 'Old tasks', jsonb_build_object('views', $2::jsonb), now()),
		         ($1, gen_random_uuid(), 'WORKSPACE', 'Chosen', jsonb_build_object('views', $3::jsonb), now())`,
			[]any{other, oldTasksViews, chosenViews}},
		{`INSERT INTO installation_preset (id, name, settings, created_at, updated_at)
		  VALUES (gen_random_uuid(), 'Old list', jsonb_build_object('views', $1::jsonb), now(), now()),
		         (gen_random_uuid(), 'Reordered', jsonb_build_object('views', $2::jsonb), now(), now())`,
			[]any{oldListViews, reorderedTasksViews}},
	} {
		if _, err := admin.Exec(ctx, step.sql, step.args...); err != nil {
			t.Fatalf("seeding: %v\n%s", err, step.sql)
		}
	}

	// The 501st hub the walk rewrites refuses its update, as a killed process would stop the walk.
	var stop string
	if err := admin.QueryRow(ctx, `SELECT id::text FROM container ORDER BY created_at, id OFFSET 500 LIMIT 1`).Scan(&stop); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`CREATE FUNCTION stop_the_walk() RETURNS trigger LANGUAGE plpgsql AS $$
		 BEGIN
		   IF NEW.id = '` + stop + `' THEN RAISE EXCEPTION 'the walk is stopped here'; END IF;
		   RETURN NEW;
		 END $$`,
		`CREATE TRIGGER stop_the_walk BEFORE UPDATE ON container FOR EACH ROW EXECUTE FUNCTION stop_the_walk()`,
	} {
		if _, err := admin.Exec(ctx, statement); err != nil {
			t.Fatalf("stopping the walk: %v", err)
		}
	}
	if err := dbtest.MigrateTo(ctx, ownerDSN, theViewsBackfill); err == nil {
		t.Fatal("the stopped walk reported success")
	}
	if rewritten := countViews(ctx, t, admin, `SELECT count(*) FROM container WHERE policies #> '{structure,settings,views}' = $1::jsonb`, everyLayoutViews); rewritten != 500 {
		t.Fatalf("the first batch rewrote %d hubs, want 500", rewritten)
	}
	var position string
	if err := admin.QueryRow(ctx, `SELECT position FROM migration_cursor WHERE name = '0459_views_containers'`).Scan(&position); err != nil {
		t.Fatalf("the stopped walk left no position: %v", err)
	}
	for _, statement := range []string{`DROP TRIGGER stop_the_walk ON container`, `DROP FUNCTION stop_the_walk()`} {
		if _, err := admin.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	if err := dbtest.MigrateTo(ctx, ownerDSN, theViewsBackfill); err != nil {
		t.Fatalf("the second run failed: %v", err)
	}

	for _, check := range []struct {
		what  string
		sql   string
		views string
		want  int
	}{
		{"hubs with every layout", `SELECT count(*) FROM container WHERE policies #> '{structure,settings,views}' = $1::jsonb`, everyLayoutViews, 560},
		{"hubs whose rewrite raised the version", `SELECT count(*) FROM container WHERE policies #> '{structure,settings,views}' = $1::jsonb AND version = 2`, everyLayoutViews, 560},
		{"hubs keeping the reordered value", `SELECT count(*) FROM container WHERE policies #> '{structure,settings,views}' = $1::jsonb AND version = 1`, reorderedTasksViews, 20},
		{"hubs keeping the chosen value", `SELECT count(*) FROM container WHERE policies #> '{structure,settings,views}' = $1::jsonb AND version = 1`, chosenViews, 20},
		{"the workspace with every layout", `SELECT count(*) FROM tenant WHERE settings #> '{structure,settings,views}' = $1::jsonb AND version = 2`, everyLayoutViews, 1},
		{"the workspace keeping the reordered value", `SELECT count(*) FROM tenant WHERE settings #> '{structure,settings,views}' = $1::jsonb AND version = 1`, reorderedTasksViews, 1},
		{"the saved preset with every layout", `SELECT count(*) FROM structure_preset WHERE settings -> 'views' = $1::jsonb AND version = 2`, everyLayoutViews, 1},
		{"the saved preset keeping its choice", `SELECT count(*) FROM structure_preset WHERE settings -> 'views' = $1::jsonb AND version = 1`, chosenViews, 1},
		{"the installation's preset with every layout", `SELECT count(*) FROM installation_preset WHERE settings -> 'views' = $1::jsonb AND version = 2`, everyLayoutViews, 1},
		{"the installation's preset keeping the reordered value", `SELECT count(*) FROM installation_preset WHERE settings -> 'views' = $1::jsonb AND version = 1`, reorderedTasksViews, 1},
	} {
		if got := countViews(ctx, t, admin, check.sql, check.views); got != check.want {
			t.Errorf("%s: %d, want %d", check.what, got, check.want)
		}
	}
	var left, policies int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM migration_cursor`).Scan(&left); err != nil || left != 0 {
		t.Errorf("the finished walk left %d ledger rows (%v)", left, err)
	}
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM pg_policies WHERE policyname = 'views_backfill'`).Scan(&policies); err != nil || policies != 0 {
		t.Errorf("the finished walk left %d backfill policies (%v)", policies, err)
	}
}

func countViews(ctx context.Context, t *testing.T, pool *pgxpool.Pool, sql, views string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, sql, views).Scan(&n); err != nil {
		t.Fatalf("counting: %v\n%s", err, sql)
	}
	return n
}

// The literals 0459 matches and writes are the two values work.ViewsUpgrade changes and the one it
// answers: the domain and the migration say the same thing about which views a layer had.
func TestTheViewsBackfillMatchesViewsUpgrade(t *testing.T) {
	source, err := db.Migrations.ReadFile("migrations/0459_structure_views_backfill.sql")
	if err != nil {
		t.Fatalf("reading 0459: %v", err)
	}
	literal := regexp.MustCompile(`(old_list|old_tasks|every_layout)\s+constant jsonb := '([^']+)'`)
	found := map[string]work.Views{}
	for _, match := range literal.FindAllStringSubmatch(string(source), -1) {
		var document struct {
			Offered []string `json:"offered"`
			Default string   `json:"default"`
		}
		if err := json.Unmarshal([]byte(match[2]), &document); err != nil {
			t.Fatalf("%s is no views value: %v", match[1], err)
		}
		views := work.Views{Default: work.ViewLayout(document.Default)}
		for _, layout := range document.Offered {
			views.Offered = append(views.Offered, work.ViewLayout(layout))
		}
		found[match[1]] = views
	}
	if len(found) != 3 {
		t.Fatalf("0459 declares %d of its three literals", len(found))
	}
	want := found["every_layout"]
	for _, old := range []string{"old_list", "old_tasks"} {
		upgraded, changed := work.ViewsUpgrade(found[old])
		if !changed || upgraded.Default != want.Default || !slices.Equal(upgraded.Offered, want.Offered) {
			t.Errorf("ViewsUpgrade(%s) = %v, %v; 0459 writes %v", old, upgraded, changed, want)
		}
	}
	if _, changed := work.ViewsUpgrade(work.Views{Offered: slices.Clone(want.Offered), Default: want.Default}); changed {
		t.Error("ViewsUpgrade changes what 0459 writes")
	}
}
