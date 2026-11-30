// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The sides of an object a connector's end keeps (`specification-client.md` §6.1): where each
 * side's middle meets the outline, turned with the object, the way it faces, the pair chosen when
 * no side is set, and the side nearest a point.
 */

import { center, outline, type Point } from './geometry.ts';
import { toWorld, turnOf, turned } from './rotation.ts';
import type { Element } from './scene.ts';

export type Side = 'TOP' | 'RIGHT' | 'BOTTOM' | 'LEFT';

export const SIDES: readonly Side[] = ['TOP', 'RIGHT', 'BOTTOM', 'LEFT'];

/** The way each side faces, unturned, on a board whose y grows downwards. */
const NORMALS: Record<Side, Point> = { TOP: { x: 0, y: -1 }, RIGHT: { x: 1, y: 0 }, BOTTOM: { x: 0, y: 1 }, LEFT: { x: -1, y: 0 } };

/** Whether a value is one of the four sides. */
export function isSide(value: unknown): value is Side {
  return typeof value === 'string' && (SIDES as readonly string[]).includes(value);
}

/**
 * A side's point on the board and the way it faces: where the side's axis meets the outline drawn
 * (the box, an ellipse, a straight-edged or a curved outline's edge), turned with the object.
 */
export function anchorOf(e: Element, side: Side): { at: Point; normal: Point } {
  const c = center(e);
  const facing = NORMALS[side];
  const middle = { x: c.x + (facing.x * Math.abs(e.width)) / 2, y: c.y + (facing.y * Math.abs(e.height)) / 2 };
  const flat = { ...e, rotation: 0 };
  const at = outline(flat, middle);
  const r = turnOf(e);
  return { at: toWorld(e, at), normal: r === 0 ? facing : turned(facing, r) };
}

/** The pair of sides two objects face each other by: across where they lie more apart across than down. */
export function autoSides(a: Element, b: Element): [Side, Side] {
  return facingSides(center(a), center(b));
}

/** The sides from a point toward another, and back. */
export function facingSides(from: Point, to: Point): [Side, Side] {
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  if (Math.abs(dx) >= Math.abs(dy)) return dx >= 0 ? ['RIGHT', 'LEFT'] : ['LEFT', 'RIGHT'];
  return dy >= 0 ? ['BOTTOM', 'TOP'] : ['TOP', 'BOTTOM'];
}

/** The side whose point lies nearest a board point, and how far. */
export function nearestSide(e: Element, p: Point): { side: Side; distance: number } {
  let best: { side: Side; distance: number } = { side: 'TOP', distance: Infinity };
  for (const side of SIDES) {
    const { at } = anchorOf(e, side);
    const distance = Math.hypot(at.x - p.x, at.y - p.y);
    if (distance < best.distance) best = { side, distance };
  }
  return best;
}
