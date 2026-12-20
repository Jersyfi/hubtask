// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Laying several objects out (`specification-client.md` §5.7): align them to one edge or centre
 * of their common box, distribute them with equal gaps across an axis, tidy them in a grid, and
 * the equal gaps a moving object snaps to between its neighbours. Each answers how far each
 * object moves; the caller moves it, so a locked object is the caller's to leave out.
 */

import type { Box, Point } from './geometry.ts';

/** An object by its world box. */
export interface Item { id: string; box: Box }

export type Align = 'left' | 'center' | 'right' | 'top' | 'middle' | 'bottom';
export const ALIGNS: readonly Align[] = ['left', 'center', 'right', 'top', 'middle', 'bottom'];

/** A gap drawn while moving: along an axis from one edge to the next, at a place across it. */
export interface Gap { axis: 'x' | 'y'; from: number; to: number; at: number }

export interface GapSnap { dx: number; dy: number; gaps: Gap[] }

/** How far each object moves, by its identifier; one that stays is not named. */
export type Moves = Map<string, Point>;

function moved(out: Moves, id: string, dx: number, dy: number): void {
  if (dx !== 0 || dy !== 0) out.set(id, { x: dx, y: dy });
}

/** Each box moved to the common box's left, centre, right, top, middle or bottom. */
export function alignBoxes(items: readonly Item[], how: Align): Moves {
  const out: Moves = new Map();
  if (items.length < 2) return out;
  const left = Math.min(...items.map((e) => e.box.left));
  const right = Math.max(...items.map((e) => e.box.right));
  const top = Math.min(...items.map((e) => e.box.top));
  const bottom = Math.max(...items.map((e) => e.box.bottom));
  for (const { id, box: b } of items) {
    const w = b.right - b.left;
    const h = b.bottom - b.top;
    if (how === 'left') moved(out, id, left - b.left, 0);
    else if (how === 'right') moved(out, id, right - b.right, 0);
    else if (how === 'center') moved(out, id, (left + right) / 2 - (b.left + w / 2), 0);
    else if (how === 'top') moved(out, id, 0, top - b.top);
    else if (how === 'bottom') moved(out, id, 0, bottom - b.bottom);
    else moved(out, id, 0, (top + bottom) / 2 - (b.top + h / 2));
  }
  return out;
}

/**
 * The boxes across an axis with equal gaps: sorted by their start, the first and the last stay,
 * the gap is the span less the sizes over one fewer than the boxes.
 */
export function distribute(items: readonly Item[], axis: 'x' | 'y'): Moves {
  const out: Moves = new Map();
  if (items.length < 3) return out;
  const start = (b: Box) => (axis === 'x' ? b.left : b.top);
  const end = (b: Box) => (axis === 'x' ? b.right : b.bottom);
  const sorted = [...items].sort((a, b) => start(a.box) - start(b.box) || (a.id < b.id ? -1 : 1));
  const first = sorted[0] as Item;
  const last = sorted.at(-1) as Item;
  const sizes = sorted.reduce((sum, e) => sum + end(e.box) - start(e.box), 0);
  const gap = (end(last.box) - start(first.box) - sizes) / (sorted.length - 1);
  let at = end(first.box) + gap;
  for (const e of sorted.slice(1, -1)) {
    const d = at - start(e.box);
    moved(out, e.id, axis === 'x' ? d : 0, axis === 'y' ? d : 0);
    at += end(e.box) - start(e.box) + gap;
  }
  return out;
}

/**
 * The boxes in a grid of `ceil(√n)` columns, in the order given (reading order), from the common
 * box's top start corner; each cell as large as the largest box, a gap between.
 */
export function tidyGrid(items: readonly Item[], gap: number): Moves {
  const out: Moves = new Map();
  if (items.length < 2) return out;
  const columns = Math.ceil(Math.sqrt(items.length));
  const left = Math.min(...items.map((e) => e.box.left));
  const top = Math.min(...items.map((e) => e.box.top));
  const w = Math.max(...items.map((e) => e.box.right - e.box.left)) + gap;
  const h = Math.max(...items.map((e) => e.box.bottom - e.box.top)) + gap;
  items.forEach(({ id, box: b }, i) => moved(out, id, left + (i % columns) * w - b.left, top + Math.floor(i / columns) * h - b.top));
  return out;
}

/**
 * Equal gaps while moving: among the boxes that share the moving box's band across an axis, its
 * nearest neighbour on each side and the gap between that neighbour and the next one standing.
 * Where the moving box's gap to a neighbour comes within the tolerance of that standing gap, or
 * its two gaps either side come within it of each other, it snaps to make them equal, and both
 * gaps are drawn.
 */
export function equalGaps(moving: Box, others: readonly Box[], tolerance: number): GapSnap {
  const x = along(moving, others, tolerance, 'x');
  const y = along(moving, others, tolerance, 'y');
  return { dx: x?.d ?? 0, dy: y?.d ?? 0, gaps: [...(x?.gaps ?? []), ...(y?.gaps ?? [])] };
}

function along(m: Box, others: readonly Box[], tolerance: number, axis: 'x' | 'y'): { d: number; gaps: Gap[] } | undefined {
  const lo = (b: Box) => (axis === 'x' ? b.left : b.top);
  const hi = (b: Box) => (axis === 'x' ? b.right : b.bottom);
  const crossLo = (b: Box) => (axis === 'x' ? b.top : b.left);
  const crossHi = (b: Box) => (axis === 'x' ? b.bottom : b.right);
  const band = (to: Box) => others.filter((b) => crossLo(b) < crossHi(to) && crossHi(b) > crossLo(to));
  /** The nearest box before (or after) one, in its band. */
  const before = (of: Box) => band(of).filter((b) => hi(b) <= lo(of)).reduce<Box | undefined>((best, b) => (!best || hi(b) > hi(best) ? b : best), undefined);
  const after = (of: Box) => band(of).filter((b) => lo(b) >= hi(of)).reduce<Box | undefined>((best, b) => (!best || lo(b) < lo(best) ? b : best), undefined);
  const mid = (a: Box, b: Box) => (Math.max(crossLo(a), crossLo(b)) + Math.min(crossHi(a), crossHi(b))) / 2;
  const gap = (a: Box, b: Box, d = 0): Gap => ({ axis, from: hi(a), to: lo(b), at: mid(a, b) + d });
  const shifted = (b: Box, d: number): Box => (axis === 'x' ? { ...b, left: b.left + d, right: b.right + d } : { ...b, top: b.top + d, bottom: b.bottom + d });
  // A neighbour stands just over the tolerance inside the moving box's reach.
  const reach = { ...m, ...(axis === 'x' ? { left: m.left + tolerance, right: m.right - tolerance } : { top: m.top + tolerance, bottom: m.bottom - tolerance }) };
  const prev = before(reach);
  const next = after(reach);
  const found: { d: number; gaps: (d: number) => Gap[] }[] = [];
  if (prev && next) {
    const d = (lo(next) - hi(m) - (lo(m) - hi(prev))) / 2;
    if (Math.abs(2 * d) <= tolerance) found.push({ d, gaps: (k) => [gap(prev, shifted(m, k)), gap(shifted(m, k), next)] });
  }
  const prev2 = prev && before(prev);
  if (prev && prev2) {
    const d = lo(prev) - hi(prev2) - (lo(m) - hi(prev));
    if (Math.abs(d) <= tolerance) found.push({ d, gaps: (k) => [gap(prev2, prev), gap(prev, shifted(m, k))] });
  }
  const next2 = next && after(next);
  if (next && next2) {
    const d = lo(next) - hi(m) - (lo(next2) - hi(next));
    if (Math.abs(d) <= tolerance) found.push({ d, gaps: (k) => [gap(shifted(m, k), next), gap(next, next2)] });
  }
  const best = found.sort((a, b) => Math.abs(a.d) - Math.abs(b.d))[0];
  return best && { d: best.d, gaps: best.gaps(best.d) };
}
