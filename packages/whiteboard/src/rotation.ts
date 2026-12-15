// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A turned object (`specification-client.md` §5.1): `rotation` turns it clockwise about its
 * centre, in degrees. Its own frame is its box unturned; the world's is the board's. A point is
 * hit-tested in the object's frame, and the box of its four turned corners - its world box - is
 * what the grid, the culling, a frame's holding, the guides and the selection's box use.
 */

import type { Box, Point } from './geometry.ts';
import type { Element } from './scene.ts';

/** The kinds that turn (`specification.md` §2.3): the server clears a rotation on any other. */
export const TURNING: ReadonlySet<string> = new Set(['STICKY', 'SHAPE', 'TEXT', 'IMAGE']);

/** With Shift held the turn snaps to this step, in degrees. */
export const TURN_STEP = 15;

/** The degrees an object stands turned by: none for a kind that does not turn. */
export function turnOf(e: Pick<Element, 'kind' | 'rotation'>): number {
  return TURNING.has(e.kind) && typeof e.rotation === 'number' && Number.isFinite(e.rotation) ? e.rotation : 0;
}

/**
 * An angle as the server stores it: in [0, 360), to a hundredth of a degree. Rounding after the
 * wrap could give 360, which the server refuses (`whiteboards.element_rotation_invalid`), so it
 * wraps again.
 */
export function normalTurn(degrees: number): number {
  if (!Number.isFinite(degrees)) return 0;
  const wrapped = ((degrees % 360) + 360) % 360;
  const rounded = Math.round(wrapped * 100) / 100;
  return rounded >= 360 ? 0 : rounded;
}

/** The SVG transform that draws an object turned about its centre; undefined where it stands straight. */
export function turnTransform(e: Element): string | undefined {
  const r = turnOf(e);
  return r === 0 ? undefined : `rotate(${r} ${e.x + e.width / 2} ${e.y + e.height / 2})`;
}

/** A vector turned clockwise by degrees, on a board whose y grows downwards. */
export function turned(v: Point, degrees: number): Point {
  const a = (degrees * Math.PI) / 180;
  const cos = Math.cos(a);
  const sin = Math.sin(a);
  return { x: v.x * cos - v.y * sin, y: v.x * sin + v.y * cos };
}

/** A board point in the object's own frame: where it lies on the object unturned. */
export function toLocal(e: Element, p: Point): Point {
  const r = turnOf(e);
  if (r === 0) return p;
  const cx = e.x + e.width / 2;
  const cy = e.y + e.height / 2;
  const v = turned({ x: p.x - cx, y: p.y - cy }, -r);
  return { x: cx + v.x, y: cy + v.y };
}

/** A point of the object's own frame on the board. */
export function toWorld(e: Element, p: Point): Point {
  const r = turnOf(e);
  if (r === 0) return p;
  const cx = e.x + e.width / 2;
  const cy = e.y + e.height / 2;
  const v = turned({ x: p.x - cx, y: p.y - cy }, r);
  return { x: cx + v.x, y: cy + v.y };
}

/** The object's four corners on the board, turned: top start, top end, bottom end, bottom start. */
export function cornersOf(e: Element): [Point, Point, Point, Point] {
  const { x, y, width: w, height: h } = e;
  return [toWorld(e, { x, y }), toWorld(e, { x: x + w, y }), toWorld(e, { x: x + w, y: y + h }), toWorld(e, { x, y: y + h })];
}

/** The axis-aligned box round the turned object. */
export function worldBox(e: Element): Box {
  const points = cornersOf(e);
  const xs = points.map((p) => p.x);
  const ys = points.map((p) => p.y);
  return { left: Math.min(...xs), top: Math.min(...ys), right: Math.max(...xs), bottom: Math.max(...ys) };
}
