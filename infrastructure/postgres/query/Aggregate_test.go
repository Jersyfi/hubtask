// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package query

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

func aggregationOf(t *testing.T, raw map[string]any, shapes map[string]view.CustomShape) view.Aggregation {
	t.Helper()
	aggregation, err := view.ParseAggregation(raw, "/aggregate")
	if err != nil {
		t.Fatalf("the grammar refused the aggregation: %v", err)
	}
	aggregation, err = aggregation.Shaped(shapes)
	if err != nil {
		t.Fatalf("the shape refused the aggregation: %v", err)
	}
	return aggregation
}

func TestAnAggregationCompilesToOneGroupedStatement(t *testing.T) {
	number := view.CustomShape{Resolved: true, Defined: true, Column: view.CustomNumber}
	date := view.CustomShape{Resolved: true, Defined: true, Column: view.CustomInstant}

	tests := []struct {
		name   string
		raw    map[string]any
		shapes map[string]view.CustomShape
		want   []string
	}{
		{"a count", map[string]any{"function": "COUNT"}, nil,
			[]string{`SELECT NULL::text, NULL::text, count(*)::bigint, NULL::numeric FROM work_item wi WHERE `}},
		{"a total is not grouped", map[string]any{"function": "SUM", "field": "custom_fields.none"}, nil,
			[]string{`::numeric FROM work_item wi WHERE `}},
		{"a count per status", map[string]any{"function": "COUNT", "group_by": "status"}, nil,
			[]string{`SELECT wi.status::text, NULL::text,`, ` GROUP BY 1, 2 ORDER BY 1 ASC NULLS LAST`}},
		{"a sum per week of completion", map[string]any{"function": "SUM", "field": "custom_fields.hours",
			"bucket": map[string]any{"field": "completed_at", "period": "week"}},
			map[string]view.CustomShape{"hours": number},
			[]string{`date_trunc('week', (wi.completed_at) AT TIME ZONE $`, `sum((SELECT efv.num FROM `}},
		{"a Sunday week", map[string]any{"function": "COUNT",
			"bucket": map[string]any{"field": "created_at", "period": "week", "week_start": "sunday"}}, nil,
			[]string{`date_bin(interval '7 days', (wi.created_at) AT TIME ZONE $`,
				`::text, make_timestamp(2000, 1, 2, 0, 0, 0))::date::text`}},
		{"a lead time", map[string]any{"function": "AVG", "field": "lead_time"}, nil,
			[]string{`avg(div(extract(epoch FROM timestamptz_mi(wi.completed_at, wi.created_at)), 60))::numeric`}},
		{"a scheduled span", map[string]any{"function": "MAX", "field": "scheduled_span"}, nil,
			[]string{`max(div(extract(epoch FROM timestamptz_mi(wi.due_at, wi.start_at)), 60))::numeric`}},
		{"the most days slipped", map[string]any{"function": "MAX", "field": "slip_days"}, nil,
			[]string{`max((SELECT (wi.due_at::date - pbe.due_at::date)::bigint FROM plan_baseline_entry pbe `}},
		// UC-GOL-04 check 12: one constant fraction per percentile.
		{"a lead time's median", map[string]any{"function": "P50", "field": "lead_time"}, nil,
			[]string{`(percentile_cont(0.5) WITHIN GROUP (ORDER BY (div(extract(epoch FROM timestamptz_mi(wi.completed_at, wi.created_at)), 60))::float8))::numeric`}},
		{"a 95th percentile of a custom number", map[string]any{"function": "P95", "field": "custom_fields.hours"},
			map[string]view.CustomShape{"hours": number},
			[]string{`(percentile_cont(0.95) WITHIN GROUP (ORDER BY ((SELECT efv.num FROM `}},
		{"an undefined measure sums to nothing", map[string]any{"function": "AVG", "field": "custom_fields.none"},
			nil, []string{`avg(NULL::numeric)::numeric`}},
		{"a monthly bucket over a custom date", map[string]any{"function": "MAX", "field": "custom_fields.cost",
			"group_by": "custom_fields.team",
			"bucket":   map[string]any{"field": "custom_fields.review", "period": "month"}},
			map[string]view.CustomShape{"cost": number, "review": date,
				"team": {Resolved: true, Defined: true, Column: view.CustomText}},
			[]string{`date_trunc('month', ((SELECT efv.ts FROM `, `max((SELECT efv.num FROM `, `((SELECT efv.text FROM `}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			search := searchOf(t, map[string]any{"field": "is_completed", "op": "EQ", "value": true}, view.Spec{})
			statement, err := Aggregate(search, aggregationOf(t, test.raw, test.shapes), "Europe/Berlin", 5001)
			if err != nil {
				t.Fatalf("compilation failed: %v", err)
			}
			for _, fragment := range test.want {
				if !strings.Contains(statement.SQL, fragment) {
					t.Errorf("missing %q in\n%s", fragment, statement.SQL)
				}
			}
			grouped := strings.Contains(statement.SQL, "GROUP BY")
			if wants := test.raw["group_by"] != nil || test.raw["bucket"] != nil; grouped != wants {
				t.Errorf("grouped %v, want %v:\n%s", grouped, wants, statement.SQL)
			}
			if strings.Count(statement.SQL, "$") != len(statement.Args) {
				t.Errorf("placeholders and arguments disagree:\n%s", statement.SQL)
			}
			if strings.Contains(statement.SQL, "Europe") || strings.Contains(statement.SQL, "hours") {
				t.Errorf("a value reached the text:\n%s", statement.SQL)
			}
			if last := statement.Args[len(statement.Args)-1]; last != int64(5001) {
				t.Errorf("the limit is not the probe: %v", last)
			}
		})
	}
}

func TestAnUnshapedMeasureIsADefect(t *testing.T) {
	aggregation, err := view.ParseAggregation(map[string]any{"function": "SUM", "field": "custom_fields.k"}, "/a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Aggregate(searchOf(t, nil, view.Spec{}), aggregation, "UTC", 10); err == nil {
		t.Fatal("an unshaped measure compiled")
	}
}

func TestAWorkspaceSummaryReadsTheBoundCollections(t *testing.T) {
	aggregation := aggregationOf(t, map[string]any{"function": "COUNT"}, nil)
	search := searchOf(t, nil, view.Spec{})

	search.Anchor = repository.Anchor{Kind: repository.AnchorCollections, CollectionIDs: []shared.ID{collection}}
	statement, err := Aggregate(search, aggregation, "UTC", 10)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(statement.SQL, `(wi.collection_id = ANY($1::uuid[]) OR wi.id = ANY($2::uuid[]))`) ||
		strings.Contains(statement.SQL, collection.String()) {
		t.Fatalf("the collections are not one bound array:\n%s", statement.SQL)
	}

	// An entry shared with the actor alone is a second bound array, never statement text.
	entry := shared.ID("0192f000-0000-7000-8000-0000000000aa")
	search.Anchor.ItemIDs = []shared.ID{entry}
	statement, err = Aggregate(search, aggregation, "UTC", 10)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(statement.SQL, entry.String()) {
		t.Fatalf("the shared entry is statement text:\n%s", statement.SQL)
	}
	search.Anchor.ItemIDs = nil

	search.Anchor.CollectionIDs = nil
	statement, err = Aggregate(search, aggregation, "UTC", 10)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(statement.SQL, `WHERE false`) {
		t.Fatalf("no collection reads something:\n%s", statement.SQL)
	}
}

func TestTheSetAndPrefixOperatorsCompileOverACustomField(t *testing.T) {
	set := view.CustomShape{Resolved: true, Defined: true, Column: view.CustomText, Set: true}
	text := view.CustomShape{Resolved: true, Defined: true, Column: view.CustomText}
	tests := []struct {
		filter map[string]any
		shape  view.CustomShape
		want   []string
	}{
		{map[string]any{"field": "custom_fields.k", "op": "CONTAINS_ANY", "value": []any{"a", "b"}}, set,
			[]string{`jsonb_build_array(to_jsonb(normalize($`, `)) OR wi.custom_fields @> `}},
		{map[string]any{"field": "custom_fields.k", "op": "CONTAINS_ALL", "value": []any{"a", "b"}}, set,
			[]string{`)) AND wi.custom_fields @> `}},
		{map[string]any{"field": "custom_fields.k", "op": "STARTS_WITH", "value": "INV"}, text,
			[]string{`(starts_with(lower(jsonb_extract_path_text(wi.custom_fields, $`}},
	}
	for _, test := range tests {
		search := searchOf(t, test.filter, view.Spec{})
		spec, err := search.Spec.Shaped(map[string]view.CustomShape{"k": test.shape})
		if err != nil {
			t.Fatalf("refused: %v", err)
		}
		search.Spec = spec
		statement, err := Rows(search, Boundary{}, 51)
		if err != nil {
			t.Fatalf("%v: %v", test.filter, err)
		}
		for _, fragment := range append(test.want, `EXISTS (SELECT 1 FROM custom_field_definition`) {
			if !strings.Contains(statement.SQL, fragment) {
				t.Errorf("missing %q in\n%s", fragment, statement.SQL)
			}
		}
		if strings.Contains(statement.SQL, "INV") {
			t.Errorf("a value reached the text:\n%s", statement.SQL)
		}
	}
}

// A links summary counts a link only where the query keeps both its ends: the target is held to
// the same predicates, every value bound again, and the type is the one grouping of its own.
func TestALinksSummaryCountsLinksWithBothEndsKept(t *testing.T) {
	search := searchOf(t, map[string]any{"field": "is_completed", "op": "EQ", "value": false}, view.Spec{})
	search.RestrictTo = []shared.ID{shared.MustParseID("0192f000-0000-7000-8000-00000000000f")}
	aggregation := aggregationOf(t, map[string]any{"source": "links", "function": "COUNT", "group_by": "link_type"}, nil)

	statement, err := Aggregate(search, aggregation, "UTC", 5001)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	for _, fragment := range []string{
		`SELECT lk.link_type, NULL::text, count(*)::bigint, NULL::numeric FROM work_item wi JOIN entry_link lk ON lk.tenant_id = wi.tenant_id AND lk.source_id = wi.id WHERE `,
		` AND lk.target_id IN (SELECT wi.id FROM work_item wi WHERE `,
		` GROUP BY 1, 2`,
	} {
		if !strings.Contains(statement.SQL, fragment) {
			t.Errorf("missing %q in\n%s", fragment, statement.SQL)
		}
	}
	if got := strings.Count(statement.SQL, "wi.id = ANY("); got != 2 {
		t.Errorf("the restriction holds %d ends, want both:\n%s", got, statement.SQL)
	}
	if strings.Count(statement.SQL, "$") != len(statement.Args) {
		t.Errorf("placeholders and arguments disagree:\n%s", statement.SQL)
	}

	entries, err := Aggregate(search, aggregationOf(t, map[string]any{"function": "COUNT"}, nil), "UTC", 5001)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	if strings.Contains(entries.SQL, "entry_link") {
		t.Errorf("an entries summary reads links:\n%s", entries.SQL)
	}
}

// UC-GOL-04 check 11: cycle time, WIP age and time in status read the status history, with the
// started statuses and the moment bound - never statement text.
func TestAFlowQuantityReadsTheStatusHistory(t *testing.T) {
	now := time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		quantity string
		want     []string
	}{
		{"cycle_time", []string{`avg(div(extract(epoch FROM timestamptz_mi(wi.completed_at, (SELECT min(sc.entered_at) FROM entry_status_change sc WHERE sc.tenant_id = wi.tenant_id AND sc.item_id = wi.id AND sc.status = ANY($`}},
		{"wip_age", []string{`CASE WHEN wi.completed_at IS NULL THEN div(extract(epoch FROM timestamptz_mi($`, `::timestamptz, (SELECT min(sc.entered_at)`}},
		{"time_in_status", []string{`(SELECT max(sc.entered_at) FROM entry_status_change sc WHERE sc.tenant_id = wi.tenant_id AND sc.item_id = wi.id AND sc.status = wi.status)`}},
	}
	for _, test := range tests {
		t.Run(test.quantity, func(t *testing.T) {
			aggregation := aggregationOf(t, map[string]any{"function": "AVG", "field": test.quantity}, nil)
			aggregation.Started, aggregation.Now = []string{"in_progress", "x'); DROP TABLE work_item; --"}, now
			statement, err := Aggregate(searchOf(t, nil, view.Spec{}), aggregation, "UTC", 10)
			if err != nil {
				t.Fatal(err)
			}
			for _, fragment := range test.want {
				if !strings.Contains(statement.SQL, fragment) {
					t.Errorf("missing %q in\n%s", fragment, statement.SQL)
				}
			}
			if strings.Contains(statement.SQL, "in_progress") || strings.Contains(statement.SQL, "DROP") {
				t.Errorf("a status reached the text:\n%s", statement.SQL)
			}
			if strings.Count(statement.SQL, "$") != len(statement.Args) {
				t.Errorf("placeholders and arguments disagree:\n%s", statement.SQL)
			}
		})
	}
}

func TestATimeSummaryCountsTheRecordsTheReaderSees(t *testing.T) {
	reader := shared.ID("0192f000-0000-7000-8000-0000000000bb")
	tests := []struct {
		name     string
		raw      map[string]any
		withhold bool
		want     []string
	}{
		{"the minutes", map[string]any{"source": "time", "function": "SUM", "field": "minutes"}, false,
			[]string{` JOIN time_record tr ON tr.tenant_id = wi.tenant_id AND tr.entry_id = wi.id`,
				`sum(tr.minutes)::numeric`, `AND (tr.account_id = $`, `::uuid OR wi.collection_id = ANY($`}},
		{"per kind of work and week of the day", map[string]any{"source": "time", "function": "COUNT",
			"group_by": "work_type", "bucket": map[string]any{"field": "day", "period": "week"}}, false,
			[]string{`SELECT tr.work_type, date_trunc('week', (tr.day::timestamp))::date::text`, ` GROUP BY 1, 2 ORDER BY`}},
		{"a small group withheld", map[string]any{"source": "time", "function": "SUM", "field": "minutes",
			"group_by": "billable"}, true,
			[]string{`tr.billable::text`, ` GROUP BY 1, 2 HAVING count(DISTINCT tr.account_id) >= 3 OR bool_and(tr.account_id = $`,
				`::uuid) ORDER BY 1`}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			aggregation := aggregationOf(t, test.raw, nil)
			aggregation.Sight = view.TimeSight{Reader: reader, Shown: []shared.ID{collection}, Withhold: test.withhold}
			statement, err := Aggregate(searchOf(t, nil, view.Spec{}), aggregation, "UTC", 10)
			if err != nil {
				t.Fatalf("compilation failed: %v", err)
			}
			for _, fragment := range test.want {
				if !strings.Contains(statement.SQL, fragment) {
					t.Errorf("missing %q in\n%s", fragment, statement.SQL)
				}
			}
			if strings.Contains(statement.SQL, reader.String()) || strings.Contains(statement.SQL, collection.String()) {
				t.Errorf("the sight is statement text:\n%s", statement.SQL)
			}
			if strings.Count(statement.SQL, "$") != len(statement.Args) {
				t.Errorf("placeholders and arguments disagree:\n%s", statement.SQL)
			}
		})
	}
}

func TestAPagesSummaryCountsTheBoundSpaces(t *testing.T) {
	hub := shared.ID("0192f000-0000-7000-8000-0000000000cc")
	aggregation := aggregationOf(t, map[string]any{"source": "pages", "function": "COUNT", "group_by": "verification",
		"bucket": map[string]any{"field": "updated_at", "period": "month"}}, nil)
	aggregation.Hubs = []shared.ID{hub}
	aggregation.Reader = shared.ID("0192f000-0000-7000-8000-0000000000cd")
	aggregation.Now = time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)
	statement, err := Aggregate(searchOf(t, nil, view.Spec{}), aggregation, "UTC", 10)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	for _, fragment := range []string{
		`SELECT CASE WHEN p.verified_until IS NULL THEN 'unverified' WHEN p.verified_until > $1::timestamptz`,
		`date_trunc('month', (p.updated_at) AT TIME ZONE $`,
		` FROM page p WHERE p.hub_id = ANY($`, `AND p.deleted_at IS NULL AND (NOT p.restricted AND p.parent_id IS NULL OR page_admits(p.id, $`,
		`::uuid)) AND p.archived_at IS NULL GROUP BY 1, 2`,
	} {
		if !strings.Contains(statement.SQL, fragment) {
			t.Errorf("missing %q in\n%s", fragment, statement.SQL)
		}
	}
	if strings.Contains(statement.SQL, hub.String()) || strings.Contains(statement.SQL, aggregation.Reader.String()) || strings.Contains(statement.SQL, "work_item") {
		t.Errorf("the spaces are statement text, or the entries are read:\n%s", statement.SQL)
	}
	if strings.Count(statement.SQL, "$") != len(statement.Args) {
		t.Errorf("placeholders and arguments disagree:\n%s", statement.SQL)
	}
}

// Contract §5: a summary groups by the due bucket, the parent across places and the ancestor on a
// level, one key per entry; a part whose parent is out of the reader's reach is keyed UNAVAILABLE,
// never by its parent's id, unless the reader may read that parent itself (choice 122). An
// unanswered summary is refused rather than compiled as nothing.
func TestASummaryGroupsByTheNewGroupableFields(t *testing.T) {
	readable := []shared.ID{shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")}
	shared122 := []shared.ID{shared.MustParseID("0192f000-0000-7000-8000-0000000000c2")}
	tests := []struct {
		name   string
		field  string
		answer func(view.Aggregation) view.Aggregation
		want   []string
	}{
		{"the due bucket", "due_bucket", func(a view.Aggregation) view.Aggregation {
			a.Due = dueMoments
			return a
		}, []string{`SELECT CASE WHEN wi.due_at IS NULL THEN 'NONE' WHEN wi.due_at < $`}},
		{"the parent across places", "parent", func(a view.Aggregation) view.Aggregation {
			a.Readable, a.Shared = readable, shared122
			return a
		}, []string{
			`SELECT CASE WHEN wi.parent_id IS NOT NULL THEN wi.parent_id::text WHEN wi.part_of_id = ANY($`,
			`::uuid[]) THEN wi.part_of_id::text WHEN (wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL AND NOT EXISTS (`,
			`THEN 'UNAVAILABLE' ELSE wi.part_of_id::text END, NULL::text,`,
		}},
		{"the ancestor", "ancestor.story", func(a view.Aggregation) view.Aggregation {
			a.Readable, a.Levels = readable, levelRefs[1:2]
			return a
		}, []string{
			`SELECT CASE WHEN (wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL AND NOT EXISTS (`,
			`THEN 'UNAVAILABLE' ELSE (CASE WHEN wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL THEN (SELECT a.id`,
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			aggregation := aggregationOf(t, map[string]any{"function": "COUNT", "group_by": test.field}, nil)
			search := searchOf(t, nil, view.Spec{})
			if _, err := Aggregate(search, aggregation, "UTC", 5001); !errors.Is(err, shared.ErrValidation) {
				t.Fatalf("an unanswered summary: got %v", err)
			}
			statement, err := Aggregate(search, test.answer(aggregation), "UTC", 5001)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range test.want {
				if !strings.Contains(statement.SQL, want) {
					t.Errorf("want %s in\n%s", want, statement.SQL)
				}
			}
			if !strings.Contains(statement.SQL, ` GROUP BY 1, 2`) {
				t.Errorf("not grouped:\n%s", statement.SQL)
			}
		})
	}
}

// The parents a summary by parent asks the reader about (choice 122): those of the kept parts
// whose parent stands in no readable collection, each once, at most the bound.
func TestASummaryReadsTheUnavailableParentsBounded(t *testing.T) {
	readable := []shared.ID{shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")}
	statement, err := UnavailableParents(searchOf(t, nil, view.Spec{}), readable, view.MaxGroups)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`SELECT DISTINCT wi.part_of_id FROM work_item wi WHERE `,
		` AND (wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL AND NOT EXISTS (`,
		` ORDER BY 1 LIMIT $`,
	} {
		if !strings.Contains(statement.SQL, want) {
			t.Errorf("want %s in\n%s", want, statement.SQL)
		}
	}
	if last := statement.Args[len(statement.Args)-1]; last != int64(view.MaxGroups) {
		t.Errorf("the bound is %v, want %d", last, view.MaxGroups)
	}
}

// Contract §5: a summary by labels counts an entry in the row of each of its live labels, and the
// entries without one under the null key; a deleted label is none.
func TestASummaryByLabelsCountsAnEntryInEachOfItsLabels(t *testing.T) {
	aggregation := aggregationOf(t, map[string]any{"function": "COUNT", "group_by": "labels"}, nil)
	statement, err := Aggregate(searchOf(t, nil, view.Spec{}), aggregation, "UTC", 5001)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`SELECT il.label_id::text, NULL::text, count(*)::bigint, NULL::numeric FROM work_item wi`,
		` LEFT JOIN (item_label il JOIN label l ON l.tenant_id = il.tenant_id AND l.id = il.label_id `,
		`AND l.deleted_at IS NULL) ON il.tenant_id = wi.tenant_id AND il.item_id = wi.id WHERE `,
		` GROUP BY 1, 2`,
	} {
		if !strings.Contains(statement.SQL, want) {
			t.Errorf("want %s in\n%s", want, statement.SQL)
		}
	}
}

// Contract §5: a summary by a MULTI_SELECT field counts an entry in the row of each option it
// holds, the options bound as one array; the entries holding none count under the null key.
// Unanswered, it is refused.
func TestASummaryBySeveralChoicesCountsAnEntryInEachOption(t *testing.T) {
	shape := view.ShapeOf([]work.CustomFieldKind{work.CustomFieldMultiSelect})
	aggregation := aggregationOf(t, map[string]any{"function": "COUNT", "group_by": "custom_fields.tags"},
		map[string]view.CustomShape{"tags": shape})
	search := searchOf(t, nil, view.Spec{})
	if _, err := Aggregate(search, aggregation, "UTC", 5001); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("an unanswered summary: got %v", err)
	}
	aggregation.Options = []string{"red", "green"}
	statement, err := Aggregate(search, aggregation, "UTC", 5001)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`SELECT o.g, NULL::text, count(*)::bigint, NULL::numeric FROM work_item wi`,
		` LEFT JOIN LATERAL (SELECT k.g FROM unnest($`,
		`::text[]) AS k(g) WHERE EXISTS (SELECT 1 FROM entry_field_value efv JOIN custom_field_definition cfd `,
		`::text AND efv.text = k.g)) o ON true WHERE `,
		` GROUP BY 1, 2`,
	} {
		if !strings.Contains(statement.SQL, want) {
			t.Errorf("want %s in\n%s", want, statement.SQL)
		}
	}
}

// A summary's rows come in the order its grouping shows (choice 132's ORDER BY 1 replaced): the due
// buckets in the enum's order, bound as one array; the statement sorts its own columns, so the
// grouped key is not written twice.
func TestASummaryByDueBucketOrdersItsRowsByTheBuckets(t *testing.T) {
	aggregation := aggregationOf(t, map[string]any{"function": "COUNT", "group_by": "due_bucket"}, nil)
	aggregation.Due = dueMoments
	statement, err := Aggregate(searchOf(t, nil, view.Spec{}), aggregation, "UTC", 5001)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`SELECT s.g, s.p, s.n, s.v FROM (SELECT CASE WHEN wi.due_at IS NULL THEN 'NONE'`,
		` GROUP BY 1, 2) s(g, p, n, v) ORDER BY array_position($`,
		`::text[], s.g), s.p ASC NULLS LAST LIMIT $`,
	} {
		if !strings.Contains(statement.SQL, want) {
			t.Errorf("want %s in\n%s", want, statement.SQL)
		}
	}
	found := false
	for _, arg := range statement.Args {
		if buckets, ok := arg.([]string); ok && slices.Equal(buckets, view.DueBuckets()) {
			found = true
		}
	}
	if !found {
		t.Errorf("the buckets are not bound in their order: %v", statement.Args)
	}
}

// A summary by level answers its rows in the ladder's rank, the levels' keys bound in the order
// the use case answered them.
func TestASummaryByLevelOrdersItsRowsByTheLadder(t *testing.T) {
	aggregation := aggregationOf(t, map[string]any{"function": "COUNT", "group_by": "level"}, nil)
	aggregation.Levels = levelRefs
	statement, err := Aggregate(searchOf(t, nil, view.Spec{}), aggregation, "UTC", 5001)
	if err != nil {
		t.Fatal(err)
	}
	if want := `) s(g, p, n, v) ORDER BY array_position($`; !strings.Contains(statement.SQL, want) {
		t.Errorf("want %s in\n%s", want, statement.SQL)
	}
	found := false
	for _, arg := range statement.Args {
		if keys, ok := arg.([]string); ok && slices.Equal(keys, []string{"task", "story", "work_package"}) {
			found = true
		}
	}
	if !found {
		t.Errorf("the levels are not bound in their rank: %v", statement.Args)
	}
}

// A summary by the parent across places or by an ancestor answers UNAVAILABLE after every keyed
// row and the rows without one last, as the query's groups stand (contract §5).
func TestASummaryAnswersUnavailableAndNoneLast(t *testing.T) {
	readable := []shared.ID{shared.MustParseID("0192f000-0000-7000-8000-0000000000c1")}
	for _, field := range []string{"parent", "ancestor.story"} {
		aggregation := aggregationOf(t, map[string]any{"function": "COUNT", "group_by": field}, nil)
		aggregation.Readable, aggregation.Levels = readable, levelRefs[1:2]
		statement, err := Aggregate(searchOf(t, nil, view.Spec{}), aggregation, "UTC", 5001)
		if err != nil {
			t.Fatal(err)
		}
		if want := `) s(g, p, n, v) ORDER BY s.g = 'UNAVAILABLE' ASC NULLS LAST, s.g ASC NULLS LAST, s.p ASC NULLS LAST LIMIT $`; !strings.Contains(statement.SQL, want) {
			t.Errorf("%s: want %s in\n%s", field, want, statement.SQL)
		}
	}
}
