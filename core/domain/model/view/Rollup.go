// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"slices"
	"strconv"

	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// RollupFunction is how a figure over what lies below an entry is formed.
type RollupFunction string

const (
	RollupSum RollupFunction = "SUM"
	RollupMin RollupFunction = "MIN"
	RollupMax RollupFunction = "MAX"
)

const (
	// MaxRollups bounds the figures one query asks (contract §5).
	MaxRollups = 4
	// MaxRollupDescendants bounds the entries below one entry a figure counts; past it the entry
	// answers truncated (data.md §8.2).
	MaxRollupDescendants = 10000
)

// Rollup is one figure a query answers on each entry over the entries below it in the tree: the
// sums and dates of a view's columns (concept §4.4).
type Rollup struct {
	Function RollupFunction
	// Field is start_at, due_at or custom_fields.<key>.
	Field string
}

// Name is the figure's key in an entry's answer, `FUNCTION:field`.
func (r Rollup) Name() string { return string(r.Function) + ":" + r.Field }

// ParseRollups reads the figures a query asks. A date takes MIN and MAX only, a custom field all
// three; whether the custom field holds a figure is the definitions' to say (CheckRollupKinds).
func ParseRollups(raw any, path string) ([]Rollup, error) {
	if raw == nil {
		return nil, nil
	}
	entries, ok := raw.([]any)
	if !ok {
		return nil, rollupInvalid(path, "")
	}
	rollups := make([]Rollup, 0, len(entries))
	for index, entry := range entries {
		at := path + "/" + strconv.Itoa(index)
		if index == MaxRollups {
			return nil, rollupInvalid(at, "")
		}
		document, ok := entry.(map[string]any)
		if !ok {
			return nil, rollupInvalid(at, "")
		}
		function := RollupFunction(stringOf(document["function"]))
		if !slices.Contains([]RollupFunction{RollupSum, RollupMin, RollupMax}, function) {
			return nil, rollupInvalid(at+"/function", "")
		}
		name := stringOf(document["field"])
		_, custom := CustomField(name)
		date := name == FieldStartAt || name == FieldDueAt
		if !custom && (!date || function == RollupSum) {
			return nil, rollupInvalid(at+"/field", name)
		}
		rollups = append(rollups, Rollup{Function: function, Field: name})
	}
	return rollups, nil
}

// RollupKeys answers the custom keys the figures name, each once, in the order asked.
func RollupKeys(rollups []Rollup) []string {
	var keys []string
	for _, rollup := range rollups {
		if key, ok := CustomField(rollup.Field); ok && !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

// CheckRollupKinds refuses a custom field whose key some definition in the scope holds as anything
// but a number, an amount or a duration, and a key no definition holds: there is nothing to add up.
func CheckRollupKinds(rollups []Rollup, kinds map[string][]work.CustomFieldKind, path string) error {
	figures := []work.CustomFieldKind{work.CustomFieldNumber, work.CustomFieldMoney, work.CustomFieldDuration}
	for index, rollup := range rollups {
		key, ok := CustomField(rollup.Field)
		if !ok {
			continue
		}
		held := kinds[key]
		figure := len(held) > 0
		for _, kind := range held {
			figure = figure && slices.Contains(figures, kind)
		}
		if !figure {
			return rollupInvalid(path+"/"+strconv.Itoa(index)+"/field", rollup.Field)
		}
	}
	return nil
}

func rollupInvalid(path, field string) error {
	var params map[string]string
	if field != "" {
		params = map[string]string{"field": field}
	}
	return fieldError(path, "query.rollup_field_invalid", params)
}
