// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
)

// A trashed time record counts in no sum (data-retention.md §3, TRASH): neither in a view's time
// logged nor in a time summary, and a trashed record's person is none of the three people a
// workspace that shows only sums waits for. Another workspace's records never count.
func TestATrashedTimeRecordCountsInNoQuery(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, otherAuthor := seedOwnTenant(ctx, t)
	collection := collectionFor(ctx, t, tenant, author)
	entry := seedTask(ctx, t, tenant, author, collection)
	colleague, gone := seedAccount(ctx, t, tenant), seedAccount(ctx, t, tenant)
	admin := adminPool(ctx, t)
	record := func(in, account shared.ID, minutes int, trashed bool) {
		t.Helper()
		if _, err := admin.Exec(ctx, `INSERT INTO time_record (id, tenant_id, account_id, entry_id, day, minutes, source,
			created_at, updated_at, deleted_at) VALUES ($1, $2, $3, $4, '2026-11-02', $5, 'MANUAL', now(), now(),
			CASE WHEN $6 THEN now() END)`,
			freshID(t).String(), in.String(), account.String(), entry.String(), minutes, trashed); err != nil {
			t.Fatalf("seeding a record: %v", err)
		}
	}
	record(tenant, author, 60, false)
	record(tenant, colleague, 30, false)
	record(tenant, colleague, 100, true)
	record(tenant, gone, 20, true)
	record(other, otherAuthor, 600, false)

	lead := view.TimeSight{Reader: author, Shown: []shared.ID{collection}}
	sumsOnly := view.TimeSight{Reader: author, Shown: []shared.ID{collection}, Withhold: true}
	for _, c := range []struct {
		name   string
		filter map[string]any
		sight  view.TimeSight
		want   []shared.ID
	}{
		{"a lead sees the live records alone", map[string]any{"field": "time_logged", "op": "EQ", "value": 90}, lead, []shared.ID{entry}},
		{"sums only withhold the two people left", map[string]any{"field": "time_logged", "op": "EQ", "value": 60}, sumsOnly, []shared.ID{entry}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := asked(ctx, t, tenant, collection, c.filter, nil, view.Asked{Sight: c.sight})
			if !sameIDs(got, c.want) {
				t.Errorf("found %v, want %v", got, c.want)
			}
		})
	}

	sum := func(in shared.ID, sight view.TimeSight) repository.ItemAggregateResult {
		t.Helper()
		aggregation, err := view.ParseAggregation(map[string]any{"source": "time", "function": "SUM", "field": "minutes"}, "/aggregate")
		if err != nil {
			t.Fatal(err)
		}
		aggregation.Sight = sight
		var result repository.ItemAggregateResult
		if err := read(ctx, t, in, func(ctx context.Context) error {
			var err error
			result, err = itemRepo().Aggregate(ctx, searchIn(t, collection, nil, view.Spec{}), aggregation, "UTC")
			return err
		}); err != nil {
			t.Fatalf("aggregating: %v", err)
		}
		return result
	}
	value := func(result repository.ItemAggregateResult) string {
		if len(result.Rows) != 1 || result.Rows[0].Value == nil {
			return ""
		}
		return *result.Rows[0].Value
	}
	if all := sum(tenant, lead); value(all) != "90" {
		t.Errorf("the time summary answered %+v, want the 90 live minutes", all)
	}
	if few := sum(tenant, sumsOnly); value(few) != "" && value(few) != "0" {
		t.Errorf("two people left answered %+v, want them withheld", few)
	}
	if foreign := sum(other, view.TimeSight{Reader: otherAuthor, Shown: []shared.ID{collection}}); value(foreign) != "" && value(foreign) != "0" {
		t.Errorf("another workspace counted %+v", foreign)
	}
}
