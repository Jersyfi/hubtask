// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"reflect"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/config"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// sectionLevels is the workspace's levels (UC-WRK-47), and in a hub's document the hub's own.
// It comes before the types and the structure, which name its keys.
const sectionLevels = "levels"

// levelsAttributes are what a level's block keeps; position is its rank among the levels in use.
var levelsAttributes = []string{
	"shape", "name", "plural_name", "translations", "icon", "position", "children", "standalone", "nests", "board",
}

// levelsSection is the levels a document holds: the workspace's own and the three system levels
// (changed, never removed) in the workspace's document, a hub's own in the hub's. The level use
// cases judge every block, the option Own levels and the release gate included.
func levelsSection(hub shared.ID) section {
	s := section{
		name: sectionLevels, list: "ListLevels", key: "key", system: "system",
		listInput:  usecase.Input{"limit": 100},
		attributes: levelsAttributes,
		fixed:      []string{"shape"},
		create:     "CreateLevel", change: "ChangeLevel", remove: "DeleteLevel", locate: "key", locateFrom: "key",
		changeable: []string{"name", "plural_name", "translations", "icon", "position", "children", "standalone", "nests", "board"},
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
		s.listInput = usecase.Input{"limit": 100, "hub_id": hub.String()}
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
		if value, held := row[attribute]; held && value != nil {
			block[attribute] = value
		}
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
