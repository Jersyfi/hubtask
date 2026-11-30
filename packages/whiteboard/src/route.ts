// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The path a connector runs (`specification-client.md` §6.2): straight, angled or curved between
 * its two ends, each end on a side of its object or free; the points it passes, its length, the
 * point half way along where its label stands, and its heads (§6.3).
 */

import { box, center, outline, type Box, type Point } from './geometry.ts';
import { anchorOf, autoSides, facingSides, type Side } from './sides.ts';
import { MAX_SIZE } from './normal.ts';
import type { Element, Head } from './scene.ts';

/** A connector's end as the route takes it: its point, the way it leaves, and the box of what it is attached to. */
export interface End { at: Point; normal: Point; box: Box }

export interface Path {
  /** The SVG path. */
  d: string;
  /** The points it passes: an angled route's corners, a curve sampled. */
  points: Point[];
  length: number;
}

/** How far an angled route runs straight out of a side before it turns (`L`). */
export const STUB = 24;

/** The samples of a curve, for hitting it and for its label's place. */
const CURVE_SAMPLES = 16;

const pointBox = (p: Point): Box => ({ left: p.x, top: p.y, right: p.x, bottom: p.y });

/** The way from one point toward another along the axis they lie more apart on. */
function toward(from: Point, to: Point): Point {
  const [side] = facingSides(from, to);
  return side === 'RIGHT' ? { x: 1, y: 0 } : side === 'LEFT' ? { x: -1, y: 0 } : side === 'BOTTOM' ? { x: 0, y: 1 } : { x: 0, y: -1 };
}

/**
 * A connector's two ends. A side set is kept; an attached end without one takes the automatic
 * pair (§6.1), except on a straight line, which leaves from its outline toward the other end as
 * boards have always drawn it. A free end stands at its point and faces the other end.
 */
export function endsOf(c: Element, byId: ReadonlyMap<string, Element>): [End, End] {
  const from = c.from ? byId.get(c.from) : undefined;
  const to = c.to ? byId.get(c.to) : undefined;
  const freeStart = { x: c.x, y: c.y };
  const freeEnd = { x: c.x + c.width, y: c.y + c.height };
  const straight = (c.route ?? 'STRAIGHT') === 'STRAIGHT';
  const set = (e: Element | undefined, side: unknown): Side | undefined => (e && typeof side === 'string' ? side as Side : undefined);
  let fromSide = set(from, c.from_side);
  let toSide = set(to, c.to_side);
  if (!straight) {
    const [a, b] = from && to ? autoSides(from, to) : [undefined, undefined];
    fromSide ??= from ? a ?? facingSides(center(from), to ? center(to) : freeEnd)[0] : undefined;
    toSide ??= to ? b ?? facingSides(center(to), from ? center(from) : freeStart)[0] : undefined;
  }
  // Where each end stands: a side's point, or on the outline toward the other end, or free.
  const fixed = (e: Element | undefined, side: Side | undefined) => (e && side ? anchorOf(e, side) : undefined);
  const start = fixed(from, fromSide);
  const end = fixed(to, toSide);
  const startAt = start?.at ?? (from ? outline(from, end?.at ?? (to ? center(to) : freeEnd)) : freeStart);
  const endAt = end?.at ?? (to ? outline(to, start?.at ?? (from ? center(from) : freeStart)) : freeEnd);
  return [
    { at: startAt, normal: start?.normal ?? toward(startAt, endAt), box: from ? box(from) : pointBox(startAt) },
    { at: endAt, normal: end?.normal ?? toward(endAt, startAt), box: to ? box(to) : pointBox(endAt) },
  ];
}

/** A vector snapped to the axis it lies nearest. */
function axis(v: Point): Point {
  return Math.abs(v.x) >= Math.abs(v.y) ? { x: v.x >= 0 ? 1 : -1, y: 0 } : { x: 0, y: v.y >= 0 ? 1 : -1 };
}

const dot = (a: Point, b: Point) => a.x * b.x + a.y * b.y;
const plus = (a: Point, v: Point, k: number): Point => ({ x: a.x + v.x * k, y: a.y + v.y * k });

/** The angled route's points (§6.2's table): it leaves and enters at right angles, around its end objects. */
export function elbowPoints(s: End, e: End): Point[] {
  const ns = axis(s.normal);
  const ne = axis(e.normal);
  const a = s.at;
  const b = e.at;
  const s1 = plus(a, ns, STUB);
  const e1 = plus(b, ne, STUB);
  const horizontal = ns.x !== 0;
  if (ns.x === -ne.x && ns.y === -ne.y) {
    if (dot({ x: b.x - a.x, y: b.y - a.y }, ns) > 2 * STUB) {
      if (horizontal) { const mx = (a.x + b.x) / 2; return [a, { x: mx, y: a.y }, { x: mx, y: b.y }, b]; }
      const my = (a.y + b.y) / 2;
      return [a, { x: a.x, y: my }, { x: b.x, y: my }, b];
    }
    // No room between them: around, half way between the two boxes across, or past the larger.
    const mid = horizontal ? across(s.box.top, s.box.bottom, e.box.top, e.box.bottom, b.y >= a.y) : across(s.box.left, s.box.right, e.box.left, e.box.right, b.x >= a.x);
    return horizontal
      ? [a, s1, { x: s1.x, y: mid }, { x: e1.x, y: mid }, e1, b]
      : [a, s1, { x: mid, y: s1.y }, { x: mid, y: e1.y }, e1, b];
  }
  if (ns.x === ne.x && ns.y === ne.y) {
    const far = Math.max(dot(s1, ns), dot(e1, ns));
    const at = (p: Point) => (horizontal ? { x: far * ns.x, y: p.y } : { x: p.x, y: far * ns.y });
    return [a, at(a), at(b), b];
  }
  const corner = horizontal ? { x: b.x, y: a.y } : { x: a.x, y: b.y };
  if (dot({ x: corner.x - a.x, y: corner.y - a.y }, ns) > 0 && dot({ x: corner.x - b.x, y: corner.y - b.y }, ne) > 0) return [a, corner, b];
  const bend = horizontal ? { x: s1.x, y: e1.y } : { x: e1.x, y: s1.y };
  return [a, s1, bend, e1, b];
}

/** Where a route runs across two boxes that leave no room between them on their own axis. */
function across(aLow: number, aHigh: number, bLow: number, bHigh: number, forward: boolean): number {
  if (aHigh <= bLow) return (aHigh + bLow) / 2;
  if (bHigh <= aLow) return (bHigh + aLow) / 2;
  return forward ? Math.max(aHigh, bHigh) + STUB : Math.min(aLow, bLow) - STUB;
}

/** Points in a row on one line merged, and steps shorter than half a unit dropped. */
export function tidied(points: readonly Point[]): Point[] {
  const out: Point[] = [];
  for (const p of points) {
    const last = out.at(-1);
    if (last && Math.hypot(p.x - last.x, p.y - last.y) < 0.5) continue;
    const before = out.at(-2);
    if (last && before && Math.abs((last.x - before.x) * (p.y - before.y) - (last.y - before.y) * (p.x - before.x)) < 1e-6) out.pop();
    out.push(p);
  }
  if (out.length === 1 && points.length > 1) out.push(points.at(-1) as Point);
  return out;
}

const r1 = (value: number) => Math.round(value * 10) / 10;

function lengthOf(points: readonly Point[]): number {
  let total = 0;
  for (let k = 1; k < points.length; k++) total += Math.hypot((points[k] as Point).x - (points[k - 1] as Point).x, (points[k] as Point).y - (points[k - 1] as Point).y);
  return total;
}

/**
 * The paths worked out, by connector, with the end objects they were worked out for: the culling,
 * the hit test and the drawing ask for the same path, and a connector whose ends did not change
 * keeps its path, so a move routes only the connectors of what moved (§5.9). The objects are
 * replaced, never changed, when they change.
 */
const routes = new WeakMap<Element, { from: Element | undefined; to: Element | undefined; path: Path }>();

/** The path a connector runs along between its ends, by its route. */
export function routeOf(c: Element, byId: ReadonlyMap<string, Element>): Path {
  const from = c.from ? byId.get(c.from) : undefined;
  const to = c.to ? byId.get(c.to) : undefined;
  const known = routes.get(c);
  if (known && known.from === from && known.to === to) return known.path;
  const path = routed(c, byId);
  routes.set(c, { from, to, path });
  return path;
}

function routed(c: Element, byId: ReadonlyMap<string, Element>): Path {
  const [s, e] = endsOf(c, byId);
  switch (c.route) {
    case 'ELBOW': {
      const points = tidied(elbowPoints(s, e));
      return { d: `M ${points.map((p) => `${r1(p.x)} ${r1(p.y)}`).join(' L ')}`, points, length: lengthOf(points) };
    }
    case 'CURVED': {
      const k = Math.max(40, Math.hypot(e.at.x - s.at.x, e.at.y - s.at.y) / 2);
      const c1 = plus(s.at, s.normal, k);
      const c2 = plus(e.at, e.normal, k);
      const points = Array.from({ length: CURVE_SAMPLES + 1 }, (_, i) => {
        const t = i / CURVE_SAMPLES;
        const u = 1 - t;
        return {
          x: u ** 3 * s.at.x + 3 * u * u * t * c1.x + 3 * u * t * t * c2.x + t ** 3 * e.at.x,
          y: u ** 3 * s.at.y + 3 * u * u * t * c1.y + 3 * u * t * t * c2.y + t ** 3 * e.at.y,
        };
      });
      const d = `M ${r1(s.at.x)} ${r1(s.at.y)} C ${r1(c1.x)} ${r1(c1.y)} ${r1(c2.x)} ${r1(c2.y)} ${r1(e.at.x)} ${r1(e.at.y)}`;
      return { d, points, length: lengthOf(points) };
    }
    default: {
      const points = [s.at, e.at];
      return { d: `M ${r1(s.at.x)} ${r1(s.at.y)} L ${r1(e.at.x)} ${r1(e.at.y)}`, points, length: lengthOf(points) };
    }
  }
}

/** The point a share of the way along a path; half way is where its label stands (§6.4). */
export function pointAlong(path: Pick<Path, 'points' | 'length'>, t: number): Point {
  const first = path.points[0] ?? { x: 0, y: 0 };
  let left = Math.min(1, Math.max(0, t)) * path.length;
  for (let k = 1; k < path.points.length; k++) {
    const a = path.points[k - 1] as Point;
    const b = path.points[k] as Point;
    const step = Math.hypot(b.x - a.x, b.y - a.y);
    if (step > 0 && left <= step) return { x: a.x + ((b.x - a.x) * left) / step, y: a.y + ((b.y - a.y) * left) / step };
    left -= step;
  }
  return path.points.at(-1) ?? first;
}

/** The heads an end may carry (`specification.md` §2.2). */
export const HEADS: readonly Head[] = ['NONE', 'ARROW', 'TRIANGLE', 'CIRCLE', 'DIAMOND', 'BAR'];

/**
 * A head drawn at its end, its tip at the origin pointing along +x, in board units at the medium
 * width; a marker scales it with the line's width (§6.3). `isOpen`: drawn by its line, not filled.
 */
export const HEAD_SHAPES: Readonly<Record<Exclude<Head, 'NONE'>, { d: string; isOpen: boolean }>> = {
  ARROW: { d: 'M -11 -6 L 0 0 L -11 6', isOpen: true },
  TRIANGLE: { d: 'M 0 0 L -12 -6 L -12 6 Z', isOpen: false },
  CIRCLE: { d: 'M 0 0 A 5 5 0 1 0 -10 0 A 5 5 0 1 0 0 0 Z', isOpen: false },
  DIAMOND: { d: 'M 0 0 L -7 -5.5 L -14 0 L -7 5.5 Z', isOpen: false },
  BAR: { d: 'M -1 -7 V 7', isOpen: true },
};

/** The box a head's marker draws in, around its tip (`viewBox`), and the width it was drawn for. */
export const HEAD_VIEW = { box: '-15 -8 16 16', size: 16, width: 1.75 } as const;

/** A head's marker's name, one per head kind and colour used (§6.3). */
export function headId(head: Head, colour: string): string {
  return `wb-head-${head.toLowerCase()}-${colour}`;
}

/**
 * A free end's place as the server keeps it: the vector to the other end within the largest size
 * the server takes (`whiteboards.element_size_invalid`), and finite.
 */
function freeVector(from: Point, to: Point): { width: number; height: number } {
  const clamp = (v: number) => (Number.isFinite(v) ? Math.max(-MAX_SIZE, Math.min(MAX_SIZE, v)) : 0);
  return { width: clamp(to.x - from.x), height: clamp(to.y - from.y) };
}

const tenth = (v: number) => Math.round(v * 10) / 10 + 0;

/**
 * Where a connector stands, from its two drawn ends: (x, y) the start, the vector to the end, to a
 * tenth of a unit. Every writer of a connector's place takes it from here.
 */
export function placeOfEnds(start: Point, end: Point): { x: number; y: number; width: number; height: number } {
  const vector = freeVector(start, end);
  return { x: tenth(start.x), y: tenth(start.y), width: tenth(vector.width), height: tenth(vector.height) };
}

/**
 * A connector's ends let go of their objects, each free at the point it is drawn at, the other
 * kept: what stays of a locked line whose end object is removed, and of a copied line whose end
 * was not copied (§5.4).
 */
export function freedEnds(c: Element, byId: ReadonlyMap<string, Element>, free: { from: boolean; to: boolean }): Partial<Element> {
  const [s, e] = endsOf(c, byId);
  return {
    ...(free.from ? { from: null, from_side: null } : {}),
    ...(free.to ? { to: null, to_side: null } : {}),
    ...placeOfEnds(s.at, e.at),
  };
}

/** The widest a connector's label is laid out (§6.4). */
export const LABEL_WIDTH = 240;

/** A connector as its label is laid out: centred in a box of the label's width, at its own size. */
export function labelBox(c: Element): Element {
  return { ...c, width: LABEL_WIDTH, height: 0, text_align: 'CENTER' };
}
