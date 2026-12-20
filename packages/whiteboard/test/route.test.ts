// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import {
  HEADS, MAX_SIZE, OUTLINES, SIDES, anchorOf, outline, autoSides, connectorPoints, hit, placeOfEnds, nearestSide, outlinePath, pointAlong, polygonOf, routeOf,
  type Element, type End, type Point, type Side,
} from '../src/index.ts';
import { elbowPoints, tidied } from '../src/route.ts';

const shape = (id: string, x: number, y: number, extra: Partial<Element> = {}): Element => ({ id, kind: 'SHAPE', x, y, width: 100, height: 60, ...extra });
const line = (extra: Partial<Element> = {}): Element => ({ id: 'c', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0, ...extra });
const byId = (...es: Element[]) => new Map(es.map((e) => [e.id, e]));
const end = (at: Point, normal: Point, box = { left: at.x, top: at.y, right: at.x, bottom: at.y }): End => ({ at, normal, box });

test('a side is the middle of its edge, turned with its object, facing out (§6.1)', () => {
  const a = shape('a', 0, 0);
  assert.deepEqual(anchorOf(a, 'TOP'), { at: { x: 50, y: 0 }, normal: { x: 0, y: -1 } });
  assert.deepEqual(anchorOf(a, 'RIGHT').at, { x: 100, y: 30 });
  const turned = anchorOf({ ...a, rotation: 90 }, 'RIGHT');
  assert.ok(Math.abs(turned.at.x - 50) < 1e-9 && Math.abs(turned.at.y - 80) < 1e-9, JSON.stringify(turned));
  assert.ok(Math.abs(turned.normal.x) < 1e-9 && Math.abs(turned.normal.y - 1) < 1e-9);
  // A diamond's side point is its corner; a star's right side lies inside its box.
  assert.deepEqual(anchorOf({ ...a, shape: 'DIAMOND' }, 'RIGHT').at, { x: 100, y: 30 });
  assert.ok(anchorOf({ ...a, shape: 'STAR' }, 'RIGHT').at.x < 100);
});

test('the automatic sides face each other across the larger distance; the nearest side is found', () => {
  assert.deepEqual(autoSides(shape('a', 0, 0), shape('b', 300, 40)), ['RIGHT', 'LEFT']);
  assert.deepEqual(autoSides(shape('a', 0, 300), shape('b', 40, 0)), ['TOP', 'BOTTOM']);
  assert.deepEqual(autoSides(shape('a', 300, 0), shape('b', 0, 0)), ['LEFT', 'RIGHT']);
  assert.equal(nearestSide(shape('a', 0, 0), { x: 52, y: 70 }).side, 'BOTTOM');
});

test('every row of the angled route\'s table (§6.2)', () => {
  // Facing, room between: one bend half way.
  assert.deepEqual(elbowPoints(end({ x: 0, y: 0 }, { x: 1, y: 0 }), end({ x: 200, y: 100 }, { x: -1, y: 0 })), [{ x: 0, y: 0 }, { x: 100, y: 0 }, { x: 100, y: 100 }, { x: 200, y: 100 }]);
  // Facing, no room, boxes apart across: around through the gap between them.
  const noRoom = elbowPoints(end({ x: 100, y: 30 }, { x: 1, y: 0 }, { left: 0, top: 0, right: 100, bottom: 60 }), end({ x: 110, y: 230 }, { x: -1, y: 0 }, { left: 110, top: 200, right: 210, bottom: 260 }));
  assert.deepEqual(noRoom, [{ x: 100, y: 30 }, { x: 124, y: 30 }, { x: 124, y: 130 }, { x: 86, y: 130 }, { x: 86, y: 230 }, { x: 110, y: 230 }]);
  // Facing, no room, boxes overlapping across: past the larger box's far edge.
  const past = elbowPoints(end({ x: 100, y: 30 }, { x: 1, y: 0 }, { left: 0, top: 0, right: 100, bottom: 60 }), end({ x: 90, y: 50 }, { x: -1, y: 0 }, { left: 90, top: 20, right: 190, bottom: 80 }));
  assert.equal(past[2]?.y, 80 + 24);
  // Perpendicular, direct: one corner.
  assert.deepEqual(elbowPoints(end({ x: 0, y: 0 }, { x: 1, y: 0 }), end({ x: 100, y: 100 }, { x: 0, y: 1 })).length, 5);
  assert.deepEqual(elbowPoints(end({ x: 0, y: 0 }, { x: 1, y: 0 }), end({ x: 100, y: 100 }, { x: 0, y: -1 })), [{ x: 0, y: 0 }, { x: 100, y: 0 }, { x: 100, y: 100 }]);
  // Perpendicular, round: out of each side, then one bend.
  assert.deepEqual(elbowPoints(end({ x: 0, y: 0 }, { x: 1, y: 0 }), end({ x: 100, y: 100 }, { x: 0, y: 1 })), [{ x: 0, y: 0 }, { x: 24, y: 0 }, { x: 24, y: 124 }, { x: 100, y: 124 }, { x: 100, y: 100 }]);
  // The same way: both out to the farther stub.
  assert.deepEqual(elbowPoints(end({ x: 0, y: 0 }, { x: 0, y: -1 }), end({ x: 100, y: 50 }, { x: 0, y: -1 })), [{ x: 0, y: 0 }, { x: 0, y: -24 }, { x: 100, y: -24 }, { x: 100, y: 50 }]);
});

test('today\'s angled connector keeps its route; points in a row merge, short steps drop', () => {
  const a = shape('a', 0, 0);
  const b = shape('b', 300, 100);
  assert.equal(routeOf(line({ route: 'ELBOW' }), byId(a, b)).d, 'M 100 30 L 200 30 L 200 130 L 300 130');
  assert.deepEqual(tidied([{ x: 0, y: 0 }, { x: 5, y: 0 }, { x: 10, y: 0 }, { x: 10, y: 0.2 }, { x: 10, y: 10 }]), [{ x: 0, y: 0 }, { x: 10, y: 0 }, { x: 10, y: 10 }]);
});

test('a side once set is kept, through a move and a turn of its object', () => {
  const a = shape('a', 0, 0);
  const b = shape('b', 300, 0);
  const c = line({ route: 'ELBOW', from_side: 'BOTTOM', to_side: 'TOP' });
  const [start, ...rest] = routeOf(c, byId(a, b)).points;
  assert.deepEqual(start, { x: 50, y: 60 });
  assert.deepEqual(rest.at(-1), { x: 350, y: 0 });
  const turned = routeOf(c, byId({ ...a, rotation: 90 }, b)).points[0] as Point;
  assert.ok(Math.abs(turned.x - 20) < 1e-9 && Math.abs(turned.y - 30) < 1e-9, JSON.stringify(turned));
});

test('a curve leaves along its sides; the label stands half way along the path', () => {
  const a = shape('a', 0, 0);
  const b = shape('b', 300, 0);
  const path = routeOf(line({ route: 'CURVED' }), byId(a, b));
  assert.match(path.d, /^M 100 30 C 200 30 200 30 300 30$/);
  const mid = pointAlong(path, 0.5);
  assert.ok(Math.abs(mid.x - 200) < 0.5 && Math.abs(mid.y - 30) < 0.5, JSON.stringify(mid));
  const elbow = routeOf(line({ route: 'ELBOW', from_side: 'BOTTOM', to_side: 'BOTTOM' }), byId(a, b));
  assert.equal(elbow.length, 24 + 300 + 24);
  assert.deepEqual(pointAlong(elbow, 0.5), { x: 200, y: 84 });
});

test('a free end faces the other end; its vector stays within what the server keeps', () => {
  const a = shape('a', 0, 0);
  const free = line({ to: null, route: 'ELBOW', x: 0, y: 0, width: 400, height: 200 });
  const points = routeOf(free, byId(a)).points;
  assert.deepEqual(points.at(-1), { x: 400, y: 200 });
  assert.deepEqual(placeOfEnds({ x: 0, y: 0 }, { x: 250_000, y: Number.NaN }), { x: 0, y: 0, width: MAX_SIZE, height: 0 });
});

test('a connector is hit along its route, and its label point lies on it', () => {
  const a = shape('a', 0, 0);
  const b = shape('b', 300, 100);
  const c = line({ route: 'ELBOW' });
  const all = [a, b, c];
  assert.equal(hit(all, { x: 205, y: 80 })?.id, 'c', 'the vertical middle of the route');
  assert.equal(hit(all, { x: 150, y: 80 }), undefined, 'not the straight line it no longer draws');
});

/** A small seeded random, so a failing case can be found again. */
function seeded(seed: number): () => number {
  let s = seed >>> 0;
  return () => ((s = (s * 1664525 + 1013904223) >>> 0) / 2 ** 32);
}

test('the router always ends, with finite points and a bounded count, for any objects, sides and routes', () => {
  const random = seeded(7);
  const pick = <T>(list: readonly T[]): T => list[Math.floor(random() * list.length)] as T;
  const coordinate = () => (random() - 0.5) * 2 * (random() < 0.1 ? 1_000_000 : 2_000);
  const size = () => (random() < 0.05 ? 0 : random() * (random() < 0.05 ? 100_000 : 300));
  for (let k = 0; k < 5_000; k++) {
    const a = shape('a', coordinate(), coordinate(), { width: size(), height: size(), rotation: random() < 0.3 ? random() * 359 : 0, shape: pick(OUTLINES) });
    const b = random() < 0.1 ? a : shape('b', coordinate(), coordinate(), { width: size(), height: size(), rotation: random() < 0.3 ? random() * 359 : 0, shape: pick(OUTLINES) });
    const c = line({
      from: random() < 0.2 ? null : 'a', to: random() < 0.2 ? null : b.id, route: pick(['STRAIGHT', 'ELBOW', 'CURVED'] as const),
      from_side: random() < 0.5 ? pick(SIDES) as Side : null, to_side: random() < 0.5 ? pick(SIDES) as Side : null,
      x: coordinate(), y: coordinate(), width: (random() - 0.5) * 2 * MAX_SIZE, height: (random() - 0.5) * 2 * MAX_SIZE,
    });
    const path = routeOf(c, byId(a, b));
    assert.ok(path.points.length >= 2 && path.points.length <= 1025, `case ${k}: ${path.points.length} points`);
    for (const p of path.points) assert.ok(Number.isFinite(p.x) && Number.isFinite(p.y), `case ${k}: ${JSON.stringify(c)}`);
    assert.ok(Number.isFinite(path.length) && !path.d.includes('NaN') && !path.d.includes('Infinity'), `case ${k}`);
    assert.equal(connectorPoints(c, byId(a, b)).length, path.points.length);
  }
});

/** Whether a point lies inside a box by more than a unit, its edge not counted. */
const within = (b: { x: number; y: number; width: number; height: number }, p: Point) =>
  p.x > b.x + 1 && p.x < b.x + b.width - 1 && p.y > b.y + 1 && p.y < b.y + b.height - 1;

/** The points along a route's line, a unit or less apart. */
function along(points: readonly Point[]): Point[] {
  const out: Point[] = [];
  for (let k = 1; k < points.length; k++) {
    const p = points[k - 1] as Point;
    const q = points[k] as Point;
    const n = Math.max(1, Math.ceil(Math.hypot(q.x - p.x, q.y - p.y)));
    for (let i = 0; i <= n; i++) out.push({ x: p.x + ((q.x - p.x) * i) / n, y: p.y + ((q.y - p.y) * i) / n });
  }
  return out;
}

test('an angled or curved route never runs through its own end objects, at any gap and any sides (§6.2)', () => {
  const random = seeded(11);
  const sides: (Side | null)[] = [...SIDES, null];
  for (let k = 0; k < 6_000; k++) {
    const a = shape('a', 0, 0, { width: 40 + random() * 200, height: 40 + random() * 200 });
    // Close gaps of 5, 15 and 30 units on each side, and anywhere around.
    const gap = [5, 15, 30, random() * 400][k % 4] as number;
    const w = 40 + random() * 200;
    const h = 40 + random() * 200;
    const across = (random() - 0.5) * 300;
    const place = [
      { x: a.width + gap, y: across }, { x: -w - gap, y: across }, { x: across, y: a.height + gap }, { x: across, y: -h - gap },
    ][k % 4 === 3 ? Math.floor(random() * 4) : Math.floor(random() * 4)] as Point;
    const b = shape('b', place.x, place.y, { width: w, height: h });
    for (const route of ['ELBOW', 'CURVED'] as const) {
      const c = line({ route, from_side: sides[Math.floor(random() * 5)] ?? null, to_side: sides[Math.floor(random() * 5)] ?? null });
      const inside = along(routeOf(c, byId(a, b)).points).find((p) => within(a, p) || within(b, p));
      assert.equal(inside, undefined, `case ${k}: ${route} ${c.from_side}→${c.to_side} ${JSON.stringify([a, b])}`);
    }
  }
});

test('a long curve is hit wherever it is drawn; the reach is the screen\'s at any zoom (§6.5)', () => {
  const a = shape('a', 0, 0);
  const b = shape('b', 5_000, 1_700);
  const c = line({ route: 'CURVED', from_side: 'BOTTOM', to_side: 'TOP' });
  const all = [a, b, c];
  const path = routeOf(c, byId(a, b));
  const [s, e] = [path.points[0] as Point, path.points.at(-1) as Point];
  // The drawn cubic, from the control points §6.2 gives.
  const k = Math.max(40, Math.hypot(e.x - s.x, e.y - s.y) / 2);
  const c1 = { x: s.x, y: s.y + k };
  const c2 = { x: e.x, y: e.y - k };
  for (let i = 1; i < 100; i++) {
    const t = i / 100;
    const u = 1 - t;
    const p = { x: u ** 3 * s.x + 3 * u * u * t * c1.x + 3 * u * t * t * c2.x + t ** 3 * e.x, y: u ** 3 * s.y + 3 * u * u * t * c1.y + 3 * u * t * t * c2.y + t ** 3 * e.y };
    if (within(a, p) || within(b, p)) continue;
    assert.equal(hit(all, p)?.id, 'c', `the press at ${t} of the curve`);
  }
  // Eight screen pixels: at a tenth of the size, 80 units; at four times, 2.
  const off = { x: 300, y: 30 + 60 };
  const straight = [shape('a', 0, 0), shape('b', 600, 0), line()];
  assert.equal(hit(straight, off, undefined, 80)?.id, 'c');
  assert.equal(hit(straight, off, undefined, 2)?.id, undefined);
});

test('twenty outlines, each a closed path; the straight-edged ones have their corners', () => {
  assert.equal(OUTLINES.length, 20);
  for (const outline of OUTLINES) {
    const e = shape('s', 10, 20, { shape: outline });
    const d = outlinePath(e);
    assert.match(d, /^M [\d.]+ [\d.]+ /, outline);
    assert.ok(!d.includes('NaN'), outline);
  }
  assert.equal(polygonOf(shape('s', 0, 0, { shape: 'HEXAGON' }))?.length, 6);
  assert.equal(polygonOf(shape('s', 0, 0, { shape: 'STAR' }))?.length, 10);
  assert.equal(polygonOf(shape('s', 0, 0, { shape: 'CLOUD' })), undefined);
  // Today's parallelogram keeps its slant.
  assert.equal(outlinePath(shape('s', 0, 0, { shape: 'PARALLELOGRAM' })), 'M 25 0 L 100 0 L 75 60 L 0 60 Z');
  assert.equal(HEADS.length, 6);
});

test('a connector keeps its path until one of its end objects changes', () => {
  const a: Element = { id: 'a', kind: 'SHAPE', x: 0, y: 0, width: 100, height: 60 };
  const b: Element = { id: 'b', kind: 'SHAPE', x: 400, y: 200, width: 100, height: 60 };
  const c: Element = { id: 'c', kind: 'CONNECTOR', from: 'a', to: 'b', route: 'ELBOW', x: 0, y: 0, width: 0, height: 0 };
  const first = routeOf(c, new Map([a, b, c].map((e) => [e.id, e])));
  assert.equal(routeOf(c, new Map([a, b, c].map((e) => [e.id, e]))), first, 'the same ends route again');
  const moved = { ...b, y: 300 };
  const again = routeOf(c, new Map([a, moved, c].map((e) => [e.id, e])));
  assert.notEqual(again, first);
  assert.deepEqual(again.points.at(-1), { x: 400, y: 330 }, 'the path does not follow the moved end');
  assert.deepEqual(routeOf({ ...c, route: 'CURVED' }, new Map([a, moved, c].map((e) => [e.id, e]))).d.includes(' C '), true, 'a changed connector routes anew');
});

test('a straight line is one segment from outline to outline, whatever the objects\' places', () => {
  const a = shape('a', 0, 0);
  const b = shape('b', 300, 200);
  const path = routeOf(line({ route: 'STRAIGHT' }), byId(a, b));
  assert.equal(path.points.length, 2);
  assert.match(path.d, /^M [\d.]+ [\d.]+ L [\d.]+ [\d.]+$/u);
  assert.equal(routeOf(line(), byId(a, b)).points.length, 2, 'a line without a route is straight');
});

test('a side of a curved outline is met on the line drawn, not on its box (§6.1)', () => {
  const at = (outline: Element['shape'], side: Side) => anchorOf(shape('s', 0, 0, { shape: outline, width: 200, height: 120 }), side).at;
  assert.ok(at('CLOUD', 'TOP').y > 0.15 * 120, `the cloud's top: ${at('CLOUD', 'TOP').y}`);
  assert.ok(Math.abs(at('SPEECH_BUBBLE', 'BOTTOM').y - 90) < 0.5, `the speech bubble's body ends at 90: ${at('SPEECH_BUBBLE', 'BOTTOM').y}`);
  assert.ok(Math.abs(at('DOCUMENT', 'BOTTOM').y - 108) < 0.5, `the document's wave at its middle: ${at('DOCUMENT', 'BOTTOM').y}`);
  assert.deepEqual(at('ROUNDED', 'RIGHT'), { x: 200, y: 60 });
  // A line toward a rounded corner ends on the curve, inside the box's corner.
  const corner = outline(shape('s', 0, 0, { shape: 'PILL', width: 200, height: 120 }), { x: 1000, y: 1000 });
  assert.ok(corner.x < 199 && corner.y < 119, JSON.stringify(corner));
});

test('facing sides closer than two stubs meet with one bend half way between them, as scene connect draws an elbow', () => {
  for (const gap of [5, 15, 30, 47]) {
    const a = shape('a', 0, 0);
    const b = shape('b', 100 + gap, 20);
    const path = routeOf(line({ route: 'ELBOW', from_side: 'RIGHT', to_side: 'LEFT' }), byId(a, b));
    const mid = 100 + gap / 2;
    assert.deepEqual(path.points, [{ x: 100, y: 30 }, { x: mid, y: 30 }, { x: mid, y: 50 }, { x: 100 + gap, y: 50 }], `gap ${gap}`);
    const below = shape('b', 0, 60 + gap);
    const down = routeOf(line({ route: 'ELBOW', from_side: 'BOTTOM', to_side: 'TOP' }), byId(a, below));
    assert.equal(down.points.length, 2, `gap ${gap} below: one straight step`);
  }
});
