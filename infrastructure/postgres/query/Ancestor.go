// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package query

import (
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
)

// partHop is an entry whose parent is in another place: it follows its part_of_id one hop.
const partHop = `wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL`

// ancestor compares an entry's nearest ancestor on the key's level (data.md §8.3). A key no level
// has compares no ancestor: EQ and IN match nothing, IS_NULL every entry that is not unavailable.
func (b *builder) ancestor(node view.Node) {
	key, _ := view.AncestorField(node.Field.Name)
	var (
		ref      view.LevelRef
		known    bool
		readable []shared.ID
	)
	if node.Asked != nil {
		ref, known = node.Asked.Level(key)
		readable = node.Asked.Collections
	}
	switch node.Op {
	case view.OpEq:
		b.write(`(`)
		b.ancestorKey(ref, known, readable)
		b.write(`) = `)
		b.value(node.Field, node.Values[0])
	case view.OpIn:
		b.write(`(`)
		b.ancestorKey(ref, known, readable)
		b.write(`) = ANY(`)
		b.array(node.Field, node.Values)
		b.write(`)`)
	case view.OpIsNull:
		b.withoutAncestor(ref, known, readable)
	default:
		b.fail(errOperatorNotCompilable(node.Op))
	}
}

// ancestorKey writes the id of the entry's nearest ancestor on ref - the deepest one on its path,
// so that with a nesting level the nearest decides - or, for a part, the nearest on its parent's
// path, the parent itself included, and only for a parent in a readable collection.
func (b *builder) ancestorKey(ref view.LevelRef, known bool, readable []shared.ID) {
	if !known {
		b.write(`NULL::uuid`)
		return
	}
	b.write(`CASE WHEN `, partHop, ` THEN (SELECT a.id FROM work_item p JOIN work_item a ON `,
		`a.tenant_id = current_tenant_id() AND a.id = ANY(work_item_path_ids(p.path)) AND `)
	b.ancestorLevel(ref)
	b.write(` WHERE p.tenant_id = current_tenant_id() AND p.id = wi.part_of_id AND p.collection_id = ANY(`)
	b.param(identifiers(readable))
	b.write(`::uuid[]) ORDER BY a.depth DESC LIMIT 1) ELSE (SELECT a.id FROM work_item a WHERE `)
	b.treeAncestor(ref)
	b.write(` ORDER BY a.depth DESC LIMIT 1) END`)
}

// withoutAncestor is *Without <level>*: no ancestor on that level at all, not one outside a page's
// groups. A part whose parent is out of reach is unavailable, never without.
func (b *builder) withoutAncestor(ref view.LevelRef, known bool, readable []shared.ID) {
	if !known {
		b.write(`NOT `)
		b.unavailable(readable)
		return
	}
	b.write(`(NOT EXISTS (SELECT 1 FROM work_item a WHERE `)
	b.treeAncestor(ref)
	b.write(`) AND (NOT (`, partHop, `) OR (EXISTS (SELECT 1 FROM work_item p WHERE `,
		`p.tenant_id = current_tenant_id() AND p.id = wi.part_of_id AND p.collection_id = ANY(`)
	b.param(identifiers(readable))
	b.write(`::uuid[])) AND NOT EXISTS (SELECT 1 FROM work_item p JOIN work_item a ON `,
		`a.tenant_id = current_tenant_id() AND a.id = ANY(work_item_path_ids(p.path)) AND `)
	b.ancestorLevel(ref)
	b.write(` WHERE p.tenant_id = current_tenant_id() AND p.id = wi.part_of_id))))`)
}

// unavailable is a part whose parent is in no collection the reader reads.
func (b *builder) unavailable(readable []shared.ID) {
	b.write(`(`, partHop, ` AND NOT EXISTS (SELECT 1 FROM work_item p WHERE `,
		`p.tenant_id = current_tenant_id() AND p.id = wi.part_of_id AND p.collection_id = ANY(`)
	b.param(identifiers(readable))
	b.write(`::uuid[])))`)
}

// treeAncestor is an ancestor a on the entry's own path, the entry itself excluded.
func (b *builder) treeAncestor(ref view.LevelRef) {
	b.write(`a.tenant_id = current_tenant_id() AND a.id = ANY(work_item_path_ids(wi.path)) AND a.id <> wi.id AND `)
	b.ancestorLevel(ref)
}

// ancestorLevel is a stands on ref, spelled as wi_by_level_idx keys it (known-traps.md: a CASE,
// never a COALESCE, in a condition), and live.
func (b *builder) ancestorLevel(ref view.LevelRef) {
	b.write(`a.type = `)
	b.param(string(ref.Shape))
	b.write(`::item_type AND CASE WHEN a.level IS NULL THEN '' ELSE a.level END = `)
	b.param(ref.Stored)
	b.write(`::text AND a.deleted_at IS NULL`)
}
