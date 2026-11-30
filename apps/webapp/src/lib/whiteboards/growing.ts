// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Where the next object of a tree stands (`specification-client.md` §5.6, §5.8): a child a
 * level's gap beyond its parent in the tree's direction, a sibling after the current object across
 * it, each moved on along the direction until it stands on nothing. Pure, so the places are tested
 * without a board.
 */

import { LEVEL_GAP, SIBLING_GAP, box, center, facingSides, type Box, type Element, type Side } from '@hubtask/whiteboard';

/** The way a step goes along each side. */
const WAY: Record<Side, { x: number; y: number }> = { TOP: { x: 0, y: -1 }, RIGHT: { x: 1, y: 0 }, BOTTOM: { x: 0, y: 1 }, LEFT: { x: -1, y: 0 } };

/** The side that faces a side: a child's toward its parent. */
export const OPPOSITE_SIDE: Readonly<Record<Side, Side>> = { TOP: 'BOTTOM', BOTTOM: 'TOP', LEFT: 'RIGHT', RIGHT: 'LEFT' };

/** How many steps the collision rule takes at most before the box stays where the last put it. */
const MOST_STEPS = 50;

type Sized = Pick<Element, 'x' | 'y' | 'width' | 'height'>;

/** The side most of a parent's children stand on; to the right where it has none. */
export function treeSide(parent: Element, children: readonly Element[]): Side {
  const count = new Map<Side, number>();
  for (const child of children) {
    const [side] = facingSides(center(parent), center(child));
    count.set(side, (count.get(side) ?? 0) + 1);
  }
  let best: Side = 'RIGHT';
  for (const [side, n] of count) if (n > (count.get(best) ?? 0)) best = side;
  return best;
}

const overlaps = (a: Box, b: Box) => a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top;

/** A box moved on along a side by its own size and a sibling's gap until it overlaps nothing (the collision rule). */
export function clearAlong(placed: Sized, side: Side, others: readonly Box[]): { x: number; y: number } {
  const way = WAY[side];
  const step = { x: way.x * (placed.width + SIBLING_GAP), y: way.y * (placed.height + SIBLING_GAP) };
  let at = { x: placed.x, y: placed.y };
  for (let k = 0; k < MOST_STEPS; k++) {
    const b = { left: at.x, top: at.y, right: at.x + placed.width, bottom: at.y + placed.height };
    if (!others.some((o) => overlaps(b, o))) break;
    at = { x: at.x + step.x, y: at.y + step.y };
  }
  return at;
}

/** Whether a side runs across: the tree grows sideways and its children stand one under another. */
const isAcross = (side: Side) => side === 'LEFT' || side === 'RIGHT';

/**
 * A child's place: a level's gap beyond the parent on its side, after the last child across, else
 * centred on the parent; then clear of the others.
 */
export function childPlace(parent: Element, children: readonly Element[], side: Side, size: Sized, others: readonly Box[]): { x: number; y: number } {
  const p = box(parent);
  const across = isAcross(side);
  const along = side === 'RIGHT' ? p.right + LEVEL_GAP : side === 'LEFT' ? p.left - LEVEL_GAP - size.width : side === 'BOTTOM' ? p.bottom + LEVEL_GAP : p.top - LEVEL_GAP - size.height;
  const onSide = children.filter((c) => facingSides(center(parent), center(c))[0] === side);
  const last = onSide.map((c) => box(c)).reduce<Box | undefined>((far, b) => (!far || (across ? b.bottom > far.bottom : b.right > far.right) ? b : far), undefined);
  const cross = last
    ? (across ? last.bottom : last.right) + SIBLING_GAP
    : (across ? (p.top + p.bottom) / 2 - size.height / 2 : (p.left + p.right) / 2 - size.width / 2);
  const at = across ? { x: along, y: cross } : { x: cross, y: along };
  return clearAlong({ ...size, ...at }, side, others);
}

/** A sibling's place: after the current object across the tree, a sibling's gap apart; then clear of the others. */
export function siblingPlace(current: Element, side: Side, size: Sized, others: readonly Box[]): { x: number; y: number } {
  const b = box(current);
  const at = isAcross(side) ? { x: b.left, y: b.bottom + SIBLING_GAP } : { x: b.right + SIBLING_GAP, y: b.top };
  return clearAlong({ ...size, ...at }, isAcross(side) ? 'BOTTOM' : 'RIGHT', others);
}
