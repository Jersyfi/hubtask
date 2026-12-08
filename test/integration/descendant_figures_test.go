// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// The repository test and the cross-tenant negative for DescendantFigures (data.md §8.2): B's epic
// holds two children and a grandchild estimated 3, 5 and 2, an archived child and a trashed one
// that do not count, and a root beside it that is not below it. B adds up the three, bounded to
// one child where the collection is not whole, and the dates alone without a key. A second key,
// costed 40 on the second child alone, is added up in the same statement apart from the first;
// tenant A, naming B's epic and collection, adds up nothing.
func TestDescendantFiguresAddUpWhatLiesBelow(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	home := collectionFor(ctx, t, tenantB, authorB)
	key := "estimate_" + shortSuffix(t)
	definedField(ctx, t, tenantB, home, key, work.CustomFieldNumber)
	cost := "cost_" + shortSuffix(t)
	definedField(ctx, t, tenantB, home, cost, work.CustomFieldNumber)
	repo := itemRepo()

	epicID, firstID, secondID, grandID, archivedID, trashedID, besideID :=
		freshID(t), freshID(t), freshID(t), freshID(t), freshID(t), freshID(t), freshID(t)
	start := created.Add(time.Hour)
	early, late := created.Add(24*time.Hour), created.Add(72*time.Hour)
	epic := taskIn(tenantB, authorB, home, epicID, "Epic", "a0")
	below := func(id shared.ID, parent work.WorkItem, depth int) work.WorkItem {
		item := taskIn(tenantB, authorB, home, id, "Below", "a1")
		item.Type, item.ParentID, item.Path, item.Depth = work.ItemWorkPackage, parent.ID, parent.ChildPath(id), depth
		return item
	}
	first := below(firstID, epic, 2)
	first.StartAt = &start
	second := below(secondID, epic, 2)
	grand := below(grandID, first, 3)
	grand.Type = work.ItemActivity
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []work.WorkItem{
			epic, first, second, grand, below(archivedID, epic, 2), below(trashedID, epic, 2),
			taskIn(tenantB, authorB, home, besideID, "Beside", "a2"),
		} {
			if _, err := repo.Insert(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("writing B's entries: %v", err)
	}
	for id, value := range map[shared.ID]float64{firstID: 3, secondID: 5, grandID: 2, archivedID: 100, trashedID: 1000, besideID: 7} {
		setKey(ctx, t, tenantB, id, key, value)
	}
	setKey(ctx, t, tenantB, secondID, cost, 40)
	// The insert writes no due date; a due date is written by its own use case.
	for id, due := range map[shared.ID]time.Time{firstID: early, secondID: late} {
		if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE work_item SET due_at = $2 WHERE id = $1`, id.String(), due); err != nil {
			t.Fatalf("setting a due date: %v", err)
		}
	}
	stampColumn(ctx, t, archivedID, "archived_at")
	stampColumn(ctx, t, trashedID, "deleted_at")

	figuresOf := func(tenant shared.ID, whole, readable []shared.ID, keys ...string) map[shared.ID]repository.DescendantFigure {
		t.Helper()
		var figures map[shared.ID]repository.DescendantFigure
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			figures, err = repo.DescendantFigures(ctx, []shared.ID{epicID, besideID}, whole, readable, keys)
			return err
		}); err != nil {
			t.Fatalf("adding up: %v", err)
		}
		return figures
	}

	all := figuresOf(tenantB, []shared.ID{home}, nil, key)
	figure, held := all[epicID]
	if !held || len(all) != 1 {
		t.Fatalf("the figures %+v, want the epic's alone", all)
	}
	estimate := figure.Keys[key]
	if !equalFigure(estimate.Sum, "10") || !equalFigure(estimate.Min, "2") || !equalFigure(estimate.Max, "5") || figure.Truncated {
		t.Errorf("the epic adds up to %v, %v, %v, truncated %v; want 10, 2, 5", deref(estimate.Sum), deref(estimate.Min), deref(estimate.Max), figure.Truncated)
	}
	both := figuresOf(tenantB, []shared.ID{home}, nil, key, cost)[epicID]
	if summed, costed := both.Keys[key], both.Keys[cost]; !equalFigure(summed.Sum, "10") || !equalFigure(summed.Min, "2") ||
		!equalFigure(summed.Max, "5") || !equalFigure(costed.Sum, "40") || !equalFigure(costed.Min, "40") ||
		!equalFigure(costed.Max, "40") || len(both.Keys) != 2 {
		t.Errorf("two keys at once: %v %v %v and %v %v %v, want 10 2 5 and 40 40 40", deref(summed.Sum), deref(summed.Min),
			deref(summed.Max), deref(costed.Sum), deref(costed.Min), deref(costed.Max))
	}
	if !sameInstant(both.StartMin, start) || !sameInstant(both.DueMin, early) || !sameInstant(both.DueMax, late) || both.Truncated {
		t.Errorf("the dates beside two keys: %v %v %v, truncated %v", both.StartMin, both.DueMin, both.DueMax, both.Truncated)
	}
	if !sameInstant(figure.StartMin, start) || !sameInstant(figure.StartMax, start) ||
		!sameInstant(figure.DueMin, early) || !sameInstant(figure.DueMax, late) {
		t.Errorf("the dates %v %v %v %v", figure.StartMin, figure.StartMax, figure.DueMin, figure.DueMax)
	}

	shown := figuresOf(tenantB, nil, []shared.ID{secondID}, key)[epicID]
	if !equalFigure(shown.Keys[key].Sum, "5") || !sameInstant(shown.DueMin, late) || shown.StartMin != nil {
		t.Errorf("bounded to one child: %v, due %v, start %v", deref(shown.Keys[key].Sum), shown.DueMin, shown.StartMin)
	}
	dates := figuresOf(tenantB, []shared.ID{home}, nil)[epicID]
	if len(dates.Keys) != 0 || !sameInstant(dates.DueMax, late) {
		t.Errorf("the dates alone: keys %v, due %v", dates.Keys, dates.DueMax)
	}

	if stolen := figuresOf(tenantA, []shared.ID{home}, []shared.ID{firstID}, key, cost); len(stolen) != 0 {
		t.Errorf("tenant A added up B's entries: %+v", stolen)
	}
}

// Past 10 000 entries below, the figures cover the first 10 000 in tree order and say they were
// cut (data.md §8.2); at 10 000 they are whole. Tree order is the paths' bytes (COLLATE "C"), in
// which an entry stands before its subtree. DescendantFigures, as sqlc sends it and planned as the
// application's role with sequential scans off, reads wi_path_idx by the path range, both its ends
// in the Index Cond (known-traps.md, "A function under row-level security").
func TestDescendantFiguresStopAtTenThousand(t *testing.T) {
	ctx := context.Background()
	pool := adminPool(ctx, t)
	tenant, hub, collection, author, root := freshID(t), freshID(t), freshID(t), freshID(t), freshID(t)
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Figures')`, []any{tenant.String(), slugOf(tenant)}},
		{`INSERT INTO container (id, tenant_id, type, name, order_key, created_by) VALUES ($2, $1, 'HUB', 'Hub', 'a0', $3)`,
			[]any{tenant.String(), hub.String(), author.String()}},
		{`INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by)
		  VALUES ($3, $1, 'COLLECTION', $2, 'Below', 'a0', $4)`,
			[]any{tenant.String(), hub.String(), collection.String(), author.String()}},
		{`INSERT INTO work_item (id, tenant_id, collection_id, type, path, depth, title, notes, order_key, content_language, created_by)
		  VALUES ($3, $1, $2, 'TASK', $5, 1, 'Root', '', 'a0', 'en', $4)`,
			[]any{tenant.String(), collection.String(), root.String(), author.String(), work.RootPath(root)}},
	} {
		if _, err := pool.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding the workspace: %v", err)
		}
	}
	for from := 0; from < 10001; from += 1000 {
		if _, err := pool.Exec(ctx, `
			INSERT INTO work_item (id, tenant_id, collection_id, type, parent_id, path, depth, title, notes, order_key,
			                       content_language, created_by, due_at)
			SELECT e.id, $1, $2, 'WORK_PACKAGE', $3, $6 || e.id || '/', 2, 'Entry ' || e.g, '', 'a' || e.g, 'en', $4,
			       now() + make_interval(mins => e.g)
			FROM (SELECT gen_random_uuid() AS id, g FROM generate_series($5::int, least($5::int + 999, 10000)) g) e`,
			tenant.String(), collection.String(), root.String(), author.String(), from, work.RootPath(root)); err != nil {
			t.Fatalf("seeding the entries: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, `ANALYZE work_item`); err != nil {
		t.Fatalf("analysing: %v", err)
	}
	var want time.Time
	if err := pool.QueryRow(ctx, `SELECT max(due_at) FROM (SELECT due_at FROM work_item WHERE parent_id = $1
		ORDER BY path COLLATE "C" LIMIT 10000) d`, root.String()).Scan(&want); err != nil {
		t.Fatalf("reading the first 10 000: %v", err)
	}
	figureOf := func() repository.DescendantFigure {
		t.Helper()
		var figures map[shared.ID]repository.DescendantFigure
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			figures, err = itemRepo().DescendantFigures(ctx, []shared.ID{root}, []shared.ID{collection}, nil, nil)
			return err
		}); err != nil {
			t.Fatalf("adding up: %v", err)
		}
		return figures[root]
	}
	cut := figureOf()
	if !cut.Truncated || !sameInstant(cut.DueMax, want) {
		t.Errorf("10 001 below: truncated %v, latest due %v, want true and %v", cut.Truncated, cut.DueMax, want)
	}
	if _, err := pool.Exec(ctx, `UPDATE work_item SET deleted_at = now() WHERE id = (
		SELECT id FROM work_item WHERE parent_id = $1 ORDER BY path COLLATE "C" DESC LIMIT 1)`, root.String()); err != nil {
		t.Fatalf("trashing one: %v", err)
	}
	if whole := figureOf(); whole.Truncated || !sameInstant(whole.DueMax, want) {
		t.Errorf("10 000 below: truncated %v, latest due %v, want false and %v", whole.Truncated, whole.DueMax, want)
	}

	generated, err := os.ReadFile("../../infrastructure/postgres/sqlc/Work.sql.go")
	if err != nil {
		t.Fatalf("reading the generated statements: %v", err)
	}
	plan := genericPlan(ctx, t, appPool(ctx, t), tenant, generated, "descendantFigures")
	pathRead := regexp.MustCompile(`(?m)(Index Scan using|Index Only Scan using|Bitmap Index Scan on) ` +
		`wi_path_idx.*\n\s+Index Cond: .*path ~>=~.*path ~<~`)
	if strings.Contains(plan, "Seq Scan on work_item") || !pathRead.MatchString(plan) {
		t.Errorf("DescendantFigures reads no path range of wi_path_idx:\n%s", plan)
	}
}

func equalFigure(value *string, want string) bool { return value != nil && *value == want }

func deref(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func sameInstant(at *time.Time, want time.Time) bool { return at != nil && at.Equal(want) }
