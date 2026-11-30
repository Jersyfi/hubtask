// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * *Tidy as tree* (the concept's §5.6, `specification-client.md` §5.6): everything connected to one
 * object laid out as a tree from it - to the right, downwards, or to both sides. The root stays;
 * each child stands a level's gap beyond its parent, the children of one parent one under another
 * a sibling's gap apart, centred on their parent. An object reached twice, or through a cycle, is
 * placed once, where it was first reached. Answers how far each object moves.
 */

import { box, type Box } from './geometry.ts';
import type { Moves } from './arrange.ts';
import type { Element } from './scene.ts';

export type TreeDirection = 'RIGHT' | 'DOWN' | 'BOTH';

/** Between a parent and its children, along the tree. */
export const LEVEL_GAP = 80;
/** Between two siblings, across the tree. */
export const SIBLING_GAP = 24;

interface Node { id: string; box: Box; children: Node[] }

/** The tree reached from the root over connectors with both ends attached, each object once. */
function treeOf(root: string, elements: readonly Element[]): Node | undefined {
  const objects = new Map(elements.filter((e) => e.kind !== 'CONNECTOR').map((e) => [e.id, e]));
  const start = objects.get(root);
  if (!start) return undefined;
  const near = new Map<string, string[]>();
  for (const c of elements) {
    if (c.kind !== 'CONNECTOR' || !c.from || !c.to || !objects.has(c.from) || !objects.has(c.to) || c.from === c.to) continue;
    near.set(c.from, [...(near.get(c.from) ?? []), c.to]);
    near.set(c.to, [...(near.get(c.to) ?? []), c.from]);
  }
  const seen = new Set([root]);
  const top: Node = { id: root, box: box(start), children: [] };
  let level = [top];
  while (level.length > 0) {
    const next: Node[] = [];
    for (const node of level) {
      for (const id of near.get(node.id) ?? []) {
        if (seen.has(id)) continue;
        seen.add(id);
        const child: Node = { id, box: box(objects.get(id) as Element), children: [] };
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

/** How much room a subtree takes across the tree. */
function span(node: Node, down: boolean): number {
  const own = across(node.box, down);
  if (node.children.length === 0) return own;
  const kids = node.children.reduce((sum, child) => sum + span(child, down), 0) + SIBLING_GAP * (node.children.length - 1);
  return Math.max(own, kids);
}

/**
 * Places a parent's children beside it, `sign` +1 to the right or downwards and −1 to the left,
 * in the order they stand across the tree now, and each child's own children after it.
 */
function place(parent: Node, children: readonly Node[], at: { x: number; y: number }, down: boolean, sign: 1 | -1, out: Map<string, { x: number; y: number }>): void {
  if (children.length === 0) return;
  const crossOf = (n: Node) => (down ? n.box.left : n.box.top);
  const ordered = [...children].sort((a, b) => crossOf(a) - crossOf(b));
  const total = ordered.reduce((sum, child) => sum + span(child, down), 0) + SIBLING_GAP * (ordered.length - 1);
  const parentAlong = down ? at.y : at.x;
  const parentCross = down ? at.x : at.y;
  const centre = parentCross + across(parent.box, down) / 2;
  const level = sign > 0 ? parentAlong + along(parent.box, down) + LEVEL_GAP : parentAlong - LEVEL_GAP;
  let cursor = centre - total / 2;
  for (const child of ordered) {
    const room = span(child, down);
    const cross = cursor + (room - across(child.box, down)) / 2;
    const alongAt = sign > 0 ? level : level - along(child.box, down);
    const placed = down ? { x: cross, y: alongAt } : { x: alongAt, y: cross };
    out.set(child.id, placed);
    place(child, child.children, placed, down, sign, out);
    cursor += room + SIBLING_GAP;
  }
}

/** How far each object connected to the root moves for the tree to stand in the direction asked. */
export function tidyTree(root: string, elements: readonly Element[], direction: TreeDirection): Moves {
  const tree = treeOf(root, elements);
  const moves: Moves = new Map();
  if (!tree) return moves;
  const at = new Map<string, { x: number; y: number }>();
  const origin = { x: tree.box.left, y: tree.box.top };
  const down = direction === 'DOWN';
  if (direction === 'BOTH') {
    const half = Math.ceil(tree.children.length / 2);
    const byCross = [...tree.children].sort((a, b) => a.box.top - b.box.top);
    place(tree, byCross.slice(0, half), origin, false, 1, at);
    place(tree, byCross.slice(half), origin, false, -1, at);
  } else place(tree, tree.children, origin, down, 1, at);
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
