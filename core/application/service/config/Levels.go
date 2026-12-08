// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"maps"
	"reflect"
	"slices"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/config"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// sectionLevels is the workspace's levels (UC-WRK-47), and in a hub's document the hub's own.
// It comes before the types and the structure, which name its keys.
const sectionLevels = "levels"

// levelsAttributes are what a level's block keeps; position is its rank among the levels in use.
// archived is held only where true, so a level in use exports as before it was listed.
var levelsAttributes = []string{
	"shape", "name", "plural_name", "translations", "icon", "position", "children", "standalone", "nests", "board",
	"archived",
}

// levelsSection is the levels a document holds: the workspace's own and the three system levels
// (changed, never removed) in the workspace's document, a hub's own in the hub's. The level use
// cases judge every block, the option Own levels and the release gate included.
func levelsSection(hub shared.ID) section {
	s := section{
		name: sectionLevels, list: "ListLevels", key: "key", system: "system",
		listInput:  usecase.Input{"limit": 100, "include_archived": true},
		attributes: levelsAttributes,
		fixed:      []string{"shape"},
		create:     "CreateLevel", change: "ChangeLevel", remove: "DeleteLevel", locate: "key", locateFrom: "key",
		changeable: []string{"name", "plural_name", "translations", "icon", "position", "children", "standalone", "nests", "board", "archived"},
		hides:      removing,
		block:      levelBlock,
		rowsOf: func(answer map[string]any) []any {
			rows, _ := answer["data"].([]any)
			var out []any
			for _, raw := range rows {
				row, _ := raw.(map[string]any)
				if row != nil && text(row["hub_id"]) == hubText(hub) {
					out = append(out, row)
				}
			}
			return out
		},
	}
	if !hub.IsZero() {
		// Only a create names the hub: a level's key is the workspace's, so change and remove find it.
		s.listInput = usecase.Input{"limit": 100, "hub_id": hub.String(), "include_archived": true}
		s.createScope = usecase.Input{"hub_id": hub.String()}
	}
	return s
}

func hubText(hub shared.ID) string {
	if hub.IsZero() {
		return ""
	}
	return hub.String()
}

// levelBlock is a level's row as the document keeps it: the declared attributes, its rank as its
// position.
func levelBlock(row map[string]any) (string, domain.Block) {
	block := domain.Block{}
	for _, attribute := range levelsAttributes {
		value, held := row[attribute]
		if !held || value == nil || attribute == "archived" && value != true {
			continue
		}
		block[attribute] = value
	}
	if rank, held := row["rank"]; held && rank != nil {
		block["position"] = rank
	}
	return text(row["key"]), block
}

// structureLadder is the structure section's block for the levels setting as a ladder (contract
// §4). It stands in place of the levels, fields and entry_types blocks where the ladder says more
// than the old members can: a level of the workspace's own, a rung's own children, nesting or
// board. A ladder the old members say whole keeps its old blocks, so a document stays as it was.
const structureLadder = "ladder"

// removedLevelsAttribute is what a ladder block says of the levels it leaves out, as the structure
// write's removed_levels takes it (contract §10): per level HIDE or the level its entries move to.
// It is an instruction for the write, never a value in force, so the export holds none.
const removedLevelsAttribute = "removed_levels"

// withLadder rewrites the rows of a place's structure: where its own levels setting is a ladder,
// one ladder row replaces the levels, fields and entry_types rows.
func withLadder(rows []any, values map[string]any) []any {
	ladder, _ := values[structureLadder].([]any)
	if len(ladder) == 0 {
		return rows
	}
	var levelsRow map[string]any
	for _, raw := range rows {
		if row, _ := raw.(map[string]any); text(row["setting"]) == string(work.SettingLevels) {
			levelsRow = row
		}
	}
	if levelsRow == nil || text(levelsRow["source"]) == "" || saidByOldMembers(values) {
		return rows
	}
	out := make([]any, 0, len(rows))
	for _, raw := range rows {
		row, _ := raw.(map[string]any)
		switch text(row["setting"]) {
		case string(work.SettingLevels):
			out = append(out, map[string]any{"setting": structureLadder, "source": row["source"], settingValueField: ladder})
		case string(work.SettingFields), string(work.SettingEntryTypes):
		default:
			out = append(out, raw)
		}
	}
	return out
}

// saidByOldMembers reports whether the old levels member reads back as the same ladder: the
// system levels alone, as an old write stores them.
func saidByOldMembers(values map[string]any) bool {
	old, _ := values[string(work.SettingLevels)].([]any)
	ladder, _ := values[structureLadder].([]any)
	if len(old) != len(ladder) {
		return false
	}
	rungs := make([]work.Level, 0, len(old))
	for _, raw := range old {
		entry, _ := raw.(map[string]any)
		rungs = append(rungs, work.Level{
			Type: work.ItemType(text(entry["type"])), Name: text(entry["name"]), DoneName: text(entry["done_name"]),
		})
	}
	for i, rung := range work.ReadLadder(rungs) {
		read, _ := ladder[i].(map[string]any)
		children, _ := normalise(rung.Children)
		nests, _ := read["nests"].(float64)
		if text(read["key"]) != rung.Key || text(read["shape"]) != string(rung.Type) ||
			!reflect.DeepEqual(read["children"], children) || read["standalone"] != rung.Standalone ||
			int(nests) != rung.Nests || read["board"] != rung.Board {
			return false
		}
	}
	return true
}

// ladderInput is the structure write a ladder block runs: the ladder whole, or a reset of the
// three settings it stands for.
func ladderInput(change domain.BlockChange) usecase.Input {
	if change.Op == domain.OpRemove {
		return usecase.Input{"reset": []any{
			string(work.SettingLevels), string(work.SettingFields), string(work.SettingEntryTypes),
		}}
	}
	return usecase.Input{"settings": map[string]any{structureLadder: change.After[settingValueField]}}
}

// placedByLadder places the levels a template's workspace part brings: a level the
// workspace already has is reused as it stands - an archived one brought back -; a new
// one goes directly below the lowest level whose rung in the template's ladders names it as a
// child, else directly above the highest level its own rung names as a child, else directly below
// the rung before its own, which a ladder ranks above it, among the levels in use and those placed
// before it. One the ladders anchor nowhere keeps the template's position.
// Each new level's position counts the levels in use a workspace level's create counts - the
// workspace's, hubs' own left out -, so the plan, which runs them by position, inserts each where
// it was placed.
func placedByLadder(document domain.Document, now current, ladders ...domain.Document) domain.Document {
	levels := document[sectionLevels]
	if len(levels) == 0 {
		return document
	}
	held := now.Document[sectionLevels]
	// placedAt is a kept level's place among every level in use: the list's position, else its
	// rank where the list answers none.
	placedAt := func(key string) int {
		if position, given := now.Rows[sectionLevels][key]["position"]; given && position != nil {
			return number(position)
		}
		return number(held[key]["position"])
	}
	var order []string
	for key, block := range held {
		if archived, _ := block["archived"].(bool); !archived {
			order = append(order, key)
		}
	}
	slices.SortStableFunc(order, func(a, b string) int { return placedAt(a) - placedAt(b) })
	parents, children, before := map[string][]string{}, map[string][]string{}, map[string][]string{}
	for _, ladder := range ladders {
		rungs, _ := ladder[sectionStructure][structureLadder][settingValueField].([]any)
		for i, raw := range rungs {
			rung, _ := raw.(map[string]any)
			if previous, _ := rungs[max(i-1, 0)].(map[string]any); i > 0 {
				before[text(rung["key"])] = append(before[text(rung["key"])], text(previous["key"]))
			}
			named, _ := rung["children"].([]any)
			for _, child := range named {
				children[text(rung["key"])] = append(children[text(rung["key"])], text(child))
				parents[text(child)] = append(parents[text(child)], text(rung["key"]))
			}
		}
	}
	var pending []string
	for _, key := range slices.Sorted(maps.Keys(levels)) {
		if _, kept := held[key]; !kept && levels[key] != nil {
			pending = append(pending, key)
		}
	}
	for placed := true; placed; {
		placed = false
		for _, key := range pending {
			if slices.Contains(order, key) {
				continue
			}
			at := anchoredAt(order, parents[key], children[key])
			if at < 0 {
				at = anchoredAt(order, before[key], nil)
			}
			if at >= 0 {
				order, placed = slices.Insert(order, at, key), true
			}
		}
	}
	slices.SortStableFunc(pending, func(a, b string) int { return levelPosition(levels[a]) - levelPosition(levels[b]) })
	for _, key := range pending {
		if !slices.Contains(order, key) {
			order = slices.Insert(order, min(max(levelPosition(levels[key]), 0), len(order)), key)
		}
	}
	// A new level goes directly below the one before it in order, at that one's place among every
	// level in use plus those made before it; at the top where none stands before it.
	positions, next, made := map[string]float64{}, 0, 0
	for _, key := range order {
		if _, ok := held[key]; ok {
			next = placedAt(key) + made + 1
			continue
		}
		positions[key] = float64(next)
		next, made = next+1, made+1
	}
	out := maps.Clone(document)
	out[sectionLevels] = domain.Section{}
	for key, block := range levels {
		if kept, ok := held[key]; ok && block != nil {
			block = maps.Clone(kept)
			if archived, _ := block["archived"].(bool); archived {
				block["archived"] = false
			}
		} else if block != nil {
			block = maps.Clone(block)
			block["position"] = positions[key]
		}
		out[sectionLevels][key] = block
	}
	return out
}

// anchoredAt is where a new level goes in order: directly below the lowest of its parents there,
// else directly above the highest of its children; -1 where none stands in order yet.
func anchoredAt(order []string, parents, children []string) int {
	below := -1
	for _, parent := range parents {
		below = max(below, slices.Index(order, parent))
	}
	if below >= 0 {
		return below + 1
	}
	at := -1
	for _, child := range children {
		if i := slices.Index(order, child); i >= 0 && (at < 0 || i < at) {
			at = i
		}
	}
	return at
}
