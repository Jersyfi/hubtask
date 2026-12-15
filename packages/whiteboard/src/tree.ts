// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * *Tidy as tree* (the concept's §5.6, `specification-client.md` §5.6): everything connected to one
 * object laid out as a tree from it - to the right, downwards, or to both sides. The root stays;
 * each child stands a level's gap beyond its parent, the children of one parent one under another
 * a sibling's gap apart, centred on their parent. An object reached twice, or through a cycle, is
 * placed once, where it was first reached. A locked object stays where it stands, and its children
 * are laid out from there (§5.4). Answers how far each object moves.
 */

import { box, type Box } from './geometry.ts';
import type { Moves } from './arrange.ts';
import type { Element } from './scene.ts';
import type { Side } from './sides.ts';

export type TreeDirection = 'RIGHT' | 'DOWN' | 'BOTH';

/** Between a parent and its children, along the tree. */
export const LEVEL_GAP = 80;
/** Between two siblings, across the tree. */
export const SIBLING_GAP = 24;

/** An object of the tree, with the connector that reached it and whether that runs from its parent. */
interface Node { id: string; box: Box; children: Node[]; line?: { id: string; fromParent: boolean } }

/** The tree reached from the root over connectors with both ends attached, each object once. */
function treeOf(root: string, elements: readonly Element[]): Node | undefined {
  const objects = new Map(elements.filter((e) => e.kind !== 'CONNECTOR').map((e) => [e.id, e]));
  const start = objects.get(root);
  if (!start) return undefined;
  const near = new Map<string, { id: string; line: string; fromParent: boolean }[]>();
  for (const c of elements) {
    if (c.kind !== 'CONNECTOR' || !c.from || !c.to || !objects.has(c.from) || !objects.has(c.to) || c.from === c.to) continue;
    near.set(c.from, [...(near.get(c.from) ?? []), { id: c.to, line: c.id, fromParent: true }]);
    near.set(c.to, [...(near.get(c.to) ?? []), { id: c.from, line: c.id, fromParent: false }]);
  }
  const seen = new Set([root]);
  const top: Node = { id: root, box: box(start), children: [] };
  let level = [top];
  while (level.length > 0) {
    const next: Node[] = [];
    for (const node of level) {
      for (const { id, line, fromParent } of near.get(node.id) ?? []) {
        if (seen.has(id)) continue;
        seen.add(id);
        const child: Node = { id, box: box(objects.get(id) as Element), children: [], line: { id: line, fromParent } };
        node.children.push(child);
        next.push(child);
      }
    }
    level = next;
  }
  return top;
}

/** A box's extent along and across the tree. */
const along = (b: Box, down: boolean) => (down ? b.bottom - b.top : b.right - b.left);
const across = (b: Box, down: boolean) => (down ? b.right - b.left : b.bottom - b.top);

/**
 * How much room each subtree takes across the tree, worked out from the leaves up in one pass:
 * a chain thousands of objects long takes neither quadratic time nor the call stack.
 */
function spans(root: Node, down: boolean): Map<Node, number> {
  const order = [root];
  for (let i = 0; i < order.length; i++) order.push(...(order[i] as Node).children);
  const room = new Map<Node, number>();
  for (let i = order.length - 1; i >= 0; i--) {
    const node = order[i] as Node;
    const kids = node.children.reduce((sum, child) => sum + (room.get(child) ?? 0), 0) + SIBLING_GAP * Math.max(0, node.children.length - 1);
    room.set(node, Math.max(across(node.box, down), kids));
  }
  return room;
}

/** Whether two boxes come closer than a sibling's gap. */
const covers = (a: Box, b: Box) =>
  a.left < b.right + SIBLING_GAP && b.left < a.right + SIBLING_GAP && a.top < b.bottom + SIBLING_GAP && b.top < a.bottom + SIBLING_GAP;

/** What a layout carries down the tree: the direction, the subtrees' room, the locked objects. */
interface Layout { down: boolean; sign: 1 | -1; room: Map<Node, number>; isLocked: (id: string) => boolean; out: Map<string, { x: number; y: number }> }

/**
 * Places a parent's children beside it, `sign` +1 to the right or downwards and −1 to the left,
 * in the order they stand across the tree now, and each child's own children after it; a locked
 * child stays where it stands and its children follow from there.
 */
function place(parent: Node, children: readonly Node[], at: { x: number; y: number }, layout: Layout): void {
  const { down, sign, room, isLocked, out } = layout;
  const crossOf = (n: Node) => (down ? n.box.left : n.box.top);
  const pending: [Node, readonly Node[], { x: number; y: number }][] = [[parent, children, at]];
  for (let next = pending.pop(); next; next = pending.pop()) {
    const [from, kids, fromAt] = next;
    if (kids.length === 0) continue;
    const ordered = [...kids].sort((a, b) => crossOf(a) - crossOf(b));
    const total = ordered.reduce((sum, child) => sum + (room.get(child) ?? 0), 0) + SIBLING_GAP * (ordered.length - 1);
    const parentAlong = down ? fromAt.y : fromAt.x;
    const parentCross = down ? fromAt.x : fromAt.y;
    const centre = parentCross + across(from.box, down) / 2;
    const level = sign > 0 ? parentAlong + along(from.box, down) + LEVEL_GAP : parentAlong - LEVEL_GAP;
    // A locked sibling stays; the others step past it where their place would cover it.
    const held = ordered.filter((child) => isLocked(child.id)).map((child) => child.box);
    let cursor = centre - total / 2;
    for (const child of ordered) {
      const own = room.get(child) ?? 0;
      if (isLocked(child.id)) {
        const placed = { x: child.box.left, y: child.box.top };
        out.set(child.id, placed);
        pending.push([child, child.children, placed]);
        continue;
      }
      const alongAt = sign > 0 ? level : level - along(child.box, down);
      const slot = (from: number): Box => {
        const cross = from + (own - across(child.box, down)) / 2;
        return down
          ? { left: cross, top: alongAt, right: cross + across(child.box, down), bottom: alongAt + along(child.box, down) }
          : { left: alongAt, top: cross, right: alongAt + along(child.box, down), bottom: cross + across(child.box, down) };
      };
      for (let hit = held.find((b) => covers(slot(cursor), b)); hit; hit = held.find((b) => covers(slot(cursor), b))) {
        cursor = (down ? hit.right : hit.bottom) + SIBLING_GAP;
      }
      const box = slot(cursor);
      const placed = { x: box.left, y: box.top };
      out.set(child.id, placed);
      pending.push([child, child.children, placed]);
      cursor += own + SIBLING_GAP;
    }
  }
}

/** How far each object connected to the root moves for the tree to stand in the direction asked. */
export function tidyTree(root: string, elements: readonly Element[], direction: TreeDirection, isLocked: (id: string) => boolean = () => false): Moves {
  const tree = treeOf(root, elements);
  const moves: Moves = new Map();
  if (!tree) return moves;
  const at = new Map<string, { x: number; y: number }>();
  const origin = { x: tree.box.left, y: tree.box.top };
  const layout = (down: boolean, sign: 1 | -1): Layout => ({ down, sign, room: spans(tree, down), isLocked, out: at });
  if (direction === 'BOTH') {
    const half = Math.ceil(tree.children.length / 2);
    const byCross = [...tree.children].sort((a, b) => a.box.top - b.box.top);
    place(tree, byCross.slice(0, half), origin, layout(false, 1));
    place(tree, byCross.slice(half), origin, layout(false, -1));
  } else place(tree, tree.children, origin, layout(direction === 'DOWN', 1));
  const boxes = new Map<string, Box>();
  const walk = (n: Node) => { boxes.set(n.id, n.box); n.children.forEach(walk); };
  walk(tree);
  for (const [id, p] of at) {
    const b = boxes.get(id) as Box;
    const dx = p.x - b.left;
    const dy = p.y - b.top;
    if (Math.abs(dx) > 1e-9 || Math.abs(dy) > 1e-9) moves.set(id, { x: dx, y: dy });
  }
  return moves;
}

/**
 * The sides the connectors of a tidied tree keep (§5.6, sides facing): the parent's side toward
 * its children, the child's toward its parent, in the tree's direction. By connector, its route
 * left as it is.
 */
export function treeSides(root: string, elements: readonly Element[], direction: TreeDirection): Map<string, { from_side: Side; to_side: Side }> {
  const tree = treeOf(root, elements);
  const out = new Map<string, { from_side: Side; to_side: Side }>();
  if (!tree) return out;
  const half = Math.ceil(tree.children.length / 2);
  const leftOf = new Set(direction === 'BOTH' ? [...tree.children].sort((a, b) => a.box.top - b.box.top).slice(half) : []);
  const pending: [Node, Side][] = tree.children.map((child) => [child, direction === 'DOWN' ? 'BOTTOM' : leftOf.has(child) ? 'LEFT' : 'RIGHT']);
  for (let next = pending.pop(); next; next = pending.pop()) {
    const [node, away] = next;
    const back = OPPOSITE[away];
    if (node.line) out.set(node.line.id, node.line.fromParent ? { from_side: away, to_side: back } : { from_side: back, to_side: away });
    for (const child of node.children) pending.push([child, away]);
  }
  return out;
}

const OPPOSITE: Readonly<Record<Side, Side>> = { TOP: 'BOTTOM', BOTTOM: 'TOP', LEFT: 'RIGHT', RIGHT: 'LEFT' };
