// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view_test

import (
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

func rollupEntry(function, field string) map[string]any {
	return map[string]any{"function": function, "field": field}
}

// Contract §5: at most four figures; SUM, MIN and MAX of a custom field, MIN and MAX of the two
// dates; anything else refused query.rollup_field_invalid at the entry that cannot be added up.
func TestParseRollupsHoldsTheFunctionsToTheirFields(t *testing.T) {
	cases := []struct {
		name     string
		raw      any
		want     []view.Rollup
		wantPath string
	}{
		{name: "absent", raw: nil},
		{name: "empty", raw: []any{}},
		{name: "a sum of a custom field", raw: []any{rollupEntry("SUM", "custom_fields.estimate")},
			want: []view.Rollup{{Function: view.RollupSum, Field: "custom_fields.estimate"}}},
		{name: "the earliest start and the latest due date", raw: []any{rollupEntry("MIN", "start_at"), rollupEntry("MAX", "due_at")},
			want: []view.Rollup{{Function: view.RollupMin, Field: "start_at"}, {Function: view.RollupMax, Field: "due_at"}}},
		{name: "four", raw: []any{
			rollupEntry("SUM", "custom_fields.a"), rollupEntry("MIN", "custom_fields.a"),
			rollupEntry("MAX", "custom_fields.b"), rollupEntry("MIN", "due_at"),
		}, want: []view.Rollup{
			{Function: view.RollupSum, Field: "custom_fields.a"}, {Function: view.RollupMin, Field: "custom_fields.a"},
			{Function: view.RollupMax, Field: "custom_fields.b"}, {Function: view.RollupMin, Field: "due_at"},
		}},
		{name: "five", raw: []any{
			rollupEntry("SUM", "custom_fields.a"), rollupEntry("MIN", "custom_fields.a"),
			rollupEntry("MAX", "custom_fields.b"), rollupEntry("MIN", "due_at"), rollupEntry("MAX", "due_at"),
		}, wantPath: "/rollup/4"},
		{name: "a sum of a date", raw: []any{rollupEntry("SUM", "due_at")}, wantPath: "/rollup/0/field"},
		{name: "a field that is neither", raw: []any{rollupEntry("MAX", "priority")}, wantPath: "/rollup/0/field"},
		{name: "a malformed key", raw: []any{rollupEntry("SUM", "custom_fields.Bad")}, wantPath: "/rollup/0/field"},
		{name: "an unknown function", raw: []any{rollupEntry("AVG", "start_at")}, wantPath: "/rollup/0/function"},
		{name: "not a list", raw: map[string]any{}, wantPath: "/rollup"},
		{name: "an entry not an object", raw: []any{"SUM"}, wantPath: "/rollup/0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := view.ParseRollups(tc.raw, "/rollup")
			if tc.wantPath != "" {
				failure := shared.AsError(err)
				if failure == nil || failure.DetailCode != "query.rollup_field_invalid" {
					t.Fatalf("err %v, want query.rollup_field_invalid", err)
				}
				if len(failure.Fields) != 1 || failure.Fields[0].Path != tc.wantPath {
					t.Errorf("fields %v, want the path %s", failure.Fields, tc.wantPath)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// Each figure answers under its own name, and the custom keys are named once each.
func TestARollupNamesItsFigureAndItsKeys(t *testing.T) {
	rollups := []view.Rollup{
		{Function: view.RollupSum, Field: "custom_fields.estimate"}, {Function: view.RollupMax, Field: "custom_fields.estimate"},
		{Function: view.RollupMin, Field: "start_at"}, {Function: view.RollupSum, Field: "custom_fields.cost"},
	}
	if got := rollups[0].Name(); got != "SUM:custom_fields.estimate" {
		t.Errorf("the name %q", got)
	}
	if got := view.RollupKeys(rollups); !slices.Equal(got, []string{"estimate", "cost"}) {
		t.Errorf("the keys %v", got)
	}
}

// A custom field is added up only where every definition under its key holds a number, an amount
// or a duration; a key nothing defines is refused alike.
func TestARollupTakesOnlyAFigureKind(t *testing.T) {
	rollups := []view.Rollup{{Function: view.RollupMin, Field: "due_at"}, {Function: view.RollupSum, Field: "custom_fields.k"}}
	cases := []struct {
		name  string
		kinds []work.CustomFieldKind
		ok    bool
	}{
		{name: "a number", kinds: []work.CustomFieldKind{work.CustomFieldNumber}, ok: true},
		{name: "an amount", kinds: []work.CustomFieldKind{work.CustomFieldMoney}, ok: true},
		{name: "a duration", kinds: []work.CustomFieldKind{work.CustomFieldDuration}, ok: true},
		{name: "a number and a duration", kinds: []work.CustomFieldKind{work.CustomFieldNumber, work.CustomFieldDuration}, ok: true},
		{name: "a text", kinds: []work.CustomFieldKind{work.CustomFieldText}},
		{name: "a number beside a date", kinds: []work.CustomFieldKind{work.CustomFieldNumber, work.CustomFieldDate}},
		{name: "nothing defines it"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := view.CheckRollupKinds(rollups, map[string][]work.CustomFieldKind{"k": tc.kinds}, "/rollup")
			if tc.ok {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			failure := shared.AsError(err)
			if failure == nil || failure.DetailCode != "query.rollup_field_invalid" ||
				len(failure.Fields) != 1 || failure.Fields[0].Path != "/rollup/1/field" {
				t.Errorf("err %v, want query.rollup_field_invalid at /rollup/1/field", err)
			}
		})
	}
}
