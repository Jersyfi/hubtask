// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package query

import (
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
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
	b.write(`CASE WHEN `, partHop, ` THEN (SELECT a.id FROM work_item p CROSS JOIN LATERAL `, pathAncestors(`p`), ` AND `)
	b.ancestorLevel(ref)
	b.write(` WHERE p.tenant_id = current_tenant_id() AND p.id = wi.part_of_id AND p.collection_id = ANY(`)
	b.param(identifiers(readable))
	b.write(`::uuid[]) ORDER BY a.depth DESC LIMIT 1) ELSE (SELECT a.id FROM `)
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
	b.write(`(NOT EXISTS (SELECT 1 FROM `)
	b.treeAncestor(ref)
	b.write(`) AND (NOT (`, partHop, `) OR (EXISTS (SELECT 1 FROM work_item p WHERE `,
		`p.tenant_id = current_tenant_id() AND p.id = wi.part_of_id AND p.collection_id = ANY(`)
	b.param(identifiers(readable))
	b.write(`::uuid[])) AND NOT EXISTS (SELECT 1 FROM work_item p CROSS JOIN LATERAL `, pathAncestors(`p`), ` AND `)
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

// treeAncestor is an ancestor a on the entry's own path, the entry itself excluded: the FROM
// clause and its condition.
func (b *builder) treeAncestor(ref view.LevelRef) {
	b.write(pathAncestors(`wi`), ` WHERE a.id <> wi.id AND `)
	b.ancestorLevel(ref)
}

// pathAncestors joins the entries a on the path of the entry of alias, itself included, each by
// its key. Not `a.id = ANY(work_item_path_ids(path))`: under row-level security a function that is
// not leakproof over another row's column is no index condition, so each entry asked read every
// entry on the level (known-traps.md, "A function under row-level security").
func pathAncestors(alias string) string {
	return `unnest(work_item_path_ids(` + alias + `.path)) AS pa(id) JOIN work_item a ON ` +
		`a.tenant_id = current_tenant_id() AND a.id = pa.id`
}

// ancestorLevel is a stands on ref, spelled as wi_by_level_idx keys it (known-traps.md: a CASE,
// never a COALESCE, in a condition), and live.
func (b *builder) ancestorLevel(ref view.LevelRef) { b.levelOf(`a`, ref) }

// levelOf is the entry of alias stands on ref, as ancestorLevel says.
func (b *builder) levelOf(alias string, ref view.LevelRef) {
	b.write(alias, `.type = `)
	b.param(string(ref.Shape))
	b.write(`::item_type AND CASE WHEN `, alias, `.level IS NULL THEN '' ELSE `, alias, `.level END = `)
	b.param(ref.Stored)
	b.write(`::text AND `, alias, `.deleted_at IS NULL`)
}

// ancestorHeads opens the paged grouping by ancestor with its first phase (data.md §8.3): the
// heads are the entries on the level in the scope's collections and the nearest ancestors of its
// parts, each kept only where its group holds a row, so that an empty head takes no place on a
// page. Each head carries its path and the top of its path range (e), computed here: in a
// condition, left() and || would be no index condition (known-traps.md).
func (b *builder) ancestorHeads(search repository.ItemSearch, ref view.LevelRef, known bool, readable []shared.ID,
	after shared.ID) {
	b.write(`WITH k AS MATERIALIZED (SELECT h.g, h.p, h.e, row_number() OVER (ORDER BY h.collection_id, `,
		`h.order_key COLLATE "C", h.g) AS pos FROM (SELECT h.id AS g, h.path AS p, concat(rtrim(h.path, chr(47)), '0') AS e, `,
		`h.collection_id, h.order_key FROM work_item h WHERE h.tenant_id = current_tenant_id() AND `)
	if !known {
		b.write(`false) h`)
	} else {
		b.headRegion(search.Anchor)
		b.write(` AND `)
		b.levelOf(`h`, ref)
		b.write(` UNION SELECT h.id, h.path, concat(rtrim(h.path, chr(47)), '0'), h.collection_id, h.order_key FROM work_item h `,
			`WHERE h.tenant_id = current_tenant_id() AND h.id IN (SELECT `)
		b.ancestorKey(ref, known, readable)
		b.write(` FROM work_item wi WHERE `)
		b.predicates(search)
		b.write(` AND `, partHop, `)) h WHERE EXISTS (`)
		b.ancestorRows(search, ref, readable, `h`, `wi.id`)
		b.write(`)`)
	}
	if !after.IsZero() {
		b.write(` AND (h.collection_id, h.order_key COLLATE "C", h.g) > (SELECT c.collection_id, `,
			`c.order_key COLLATE "C", c.id FROM work_item c WHERE c.tenant_id = current_tenant_id() AND c.id = `)
		b.uuid(after)
		b.write(`)`)
	}
	b.write(` ORDER BY h.collection_id, h.order_key COLLATE "C", h.g LIMIT `)
	b.param(int64(view.MaxGroups + 1))
}

// headRegion bounds the heads to the collections the scope's entries lie in, where their tree
// ancestors lie too: a superset, which ancestorRows narrows to the heads with a row.
func (b *builder) headRegion(anchor repository.Anchor) {
	switch anchor.Kind {
	case repository.AnchorCollection, repository.AnchorItem:
		b.write(`h.collection_id = `)
		b.uuid(anchor.CollectionID)
	case repository.AnchorTenant:
		b.write(`true`)
	case repository.AnchorCollections:
		b.write(`(h.collection_id = ANY(`)
		b.param(identifiers(anchor.CollectionIDs))
		b.write(`::uuid[]) OR h.collection_id IN (SELECT s.collection_id FROM work_item s WHERE `,
			`s.tenant_id = current_tenant_id() AND s.id = ANY(`)
		b.param(identifiers(anchor.ItemIDs))
		b.write(`::uuid[])))`)
	case repository.AnchorHub:
		b.write(`h.collection_id IN (SELECT c.id FROM container c WHERE c.parent_id = `)
		b.uuid(anchor.HubID)
		b.write(` AND c.deleted_at IS NULL)`)
	default:
		b.fail(shared.ErrInternal.WithDetail("query.anchor_unknown"))
	}
}

// ancestorRows is the second phase, a group's rows below the head of alias at: the entries the
// filter keeps in the head's subtree, read by its path range, with no entry on the level between
// them and the head; and the parts the filter keeps whose parent in a readable collection lies in
// that subtree, or is the head, with the head as their nearest ancestor.
//
// Each read is fenced by OFFSET 0 and the filter applied above it: unfenced, the planner ANDed the
// filter's collection index to the path range and read every entry of the collection per group.
// The entries between head and row are asked only where the subtree holds another entry on the
// level, a question of the head alone and so asked once a group. columns is what each branch
// answers: the id for a head's EXISTS, the whole row (wi.*) for a group's page, which then
// orders the rows it read instead of reading each again by its key.
func (b *builder) ancestorRows(search repository.ItemSearch, ref view.LevelRef, readable []shared.ID, at, columns string) {
	subtree := func(alias string) {
		b.write(alias, `.tenant_id = current_tenant_id() AND `, alias, `.path ~>=~ `, at, `.p AND `, alias,
			`.path ~<~ `, at, `.e`)
	}
	b.write(`SELECT `, columns, ` FROM (SELECT s.* FROM work_item s WHERE `)
	subtree(`s`)
	b.write(` AND s.id <> `, at, `.g OFFSET 0) wi WHERE `)
	b.predicates(search)
	b.write(` AND (NOT EXISTS (SELECT 1 FROM work_item n WHERE `)
	subtree(`n`)
	b.write(` AND n.id <> `, at, `.g AND `)
	b.levelOf(`n`, ref)
	b.write(`) OR NOT EXISTS (SELECT 1 FROM unnest(work_item_path_ids(substr(wi.path, length(`, at, `.p)))) AS pa(id) `,
		`JOIN work_item a ON a.tenant_id = current_tenant_id() AND a.id = pa.id WHERE a.id <> wi.id AND `)
	b.ancestorLevel(ref)
	b.write(`)) UNION ALL SELECT `, columns, ` FROM (SELECT d.id FROM work_item d WHERE `)
	subtree(`d`)
	b.write(` AND d.collection_id = ANY(`)
	b.param(identifiers(readable))
	b.write(`::uuid[]) OFFSET 0) d CROSS JOIN LATERAL (SELECT s.* FROM work_item s WHERE s.tenant_id = current_tenant_id() `,
		`AND s.part_of_id = d.id AND s.parent_id IS NULL OFFSET 0) wi WHERE `)
	b.predicates(search)
	b.write(` AND (`)
	b.ancestorKey(ref, true, readable)
	b.write(`) = `, at, `.g`)
}
