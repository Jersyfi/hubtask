// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The select tool (`specification-client.md` §2.5, §5.3): a press on an object chooses it (Shift
 * adds or takes it out) and drags the choice. A drag on the empty board, or on a frame's empty
 * body, draws the selection box (W-11); a frame is taken by its name or its edge band. A finger
 * moves the board instead, and a long press starts the box or, on an object, opens its menu. The
 * corner handle sizes the chosen object.
 */

import { align, bounds, box, connectorPoints, snap, type Box, type Element, type Point } from '@hubtask/whiteboard';

import { GRID } from '../store/placing.ts';
import { panFrom } from './hand.ts';
import { command, type Effect, type Gesture, type Grip, type PointerInfo, type Step, type World } from './types.ts';

/** How near another object's edge or centre a moved choice lines up with it, in screen pixels. */
const ALIGN_REACH = 6;
/** The least side a handle or a key sizes an object to, in board units. */
export const LEAST_SIDE = 24;
/** A finger held this still this long arms a move (design-system.md §11.9); longer, a long press. */
export const HOLD_MS = 300;
export const LONG_PRESS_MS = 500;
/** How far a finger moves before a press is a drag, in screen pixels. */
export const STILL_REACH = 4;
/** A frame is taken by the band along its edge this wide, in screen pixels. */
const FRAME_EDGE = 8;
/** The band above a frame where its name stands, in board units: the name's baseline is 8 above it. */
export const FRAME_NAME = 26;

/** Whether a point takes a frame: its name above it or the band along its edge; its body is the empty board. */
export function takesFrame(frame: Element, at: Point, zoom: number): boolean {
  const b = box(frame);
  const edge = FRAME_EDGE / zoom;
  const across = at.x >= b.left && at.x <= b.right;
  if (across && at.y >= b.top - FRAME_NAME && at.y < b.top) return true;
  const within = across && at.y >= b.top && at.y <= b.bottom;
  return within && (at.x - b.left < edge || b.right - at.x < edge || at.y - b.top < edge || b.bottom - at.y < edge);
}

/** The frame whose name or edge band lies under a point, the topmost first. */
export function frameAt(world: World, at: Point): Element | undefined {
  for (let i = world.shown.length - 1; i >= 0; i -= 1) {
    const e = world.shown[i];
    if (e?.kind === 'FRAME' && takesFrame(e, at, world.view.zoom)) return e;
  }
  return undefined;
}

export function down(pointer: PointerInfo, world: World, hitTarget: Element | undefined): Step<Gesture | undefined> {
  const { selected } = world;
  const target = hitTarget?.kind === 'FRAME' ? frameAt(world, pointer.at) : hitTarget ?? frameAt(world, pointer.at);
  if (target && pointer.type === 'touch') {
    // A tap chooses; whether the finger then moves the board or the choice waits for the hold.
    const effects = selected.includes(target.id) ? [] : [command('select.choose', { ids: [target.id] })];
    return { state: { kind: 'press', target: target.id, startX: pointer.client.x, startY: pointer.client.y, at: pointer.at, isArmed: false }, effects };
  }
  if (target) {
    const effects: Effect[] = [];
    if (pointer.shift) effects.push(command('select.choose', { ids: selected.includes(target.id) ? selected.filter((id) => id !== target.id) : [...selected, target.id] }));
    else if (!selected.includes(target.id)) effects.push(command('select.choose', { ids: [target.id] }));
    // A connector follows the objects it joins: chosen, it is changed from the bar, not dragged.
    const moves = world.isWritable && target.kind !== 'CONNECTOR';
    const copies = pointer.alt && !target.locked ? { copies: true as const } : {};
    return {
      // Still until the pointer has gone more than 4 screen px: a click that jitters moves nothing (§2.5).
      state: moves ? { kind: 'move', startX: pointer.at.x, startY: pointer.at.y, anchor: target.id, originX: target.x, originY: target.y, guides: [], isStill: true, ...copies } : undefined,
      effects,
    };
  }
  if (pointer.type === 'touch') return { state: { ...panFrom(pointer, world.view), still: { at: pointer.at } }, effects: [] };
  return boxFrom(pointer.at, pointer.shift, world);
}

/** The selection box starts at a board point: the choice is cleared unless Shift adds to it. */
export function boxFrom(at: Point, adds: boolean, world: World): Step<Gesture> {
  return {
    state: { kind: 'box', from: at, to: at, base: adds ? world.selected : [] },
    effects: adds || world.selected.length === 0 ? [] : [command('select.set', { ids: [] })],
  };
}

/** The selection box let go: it chooses what lies wholly inside it, or with Ctrl or ⌘ what it touches (§5.2). */
export function boxed(g: Extract<Gesture, { kind: 'box' }>, touching: boolean, world: World): readonly Effect[] {
  const area: Box = {
    left: Math.min(g.from.x, g.to.x), top: Math.min(g.from.y, g.to.y),
    right: Math.max(g.from.x, g.to.x), bottom: Math.max(g.from.y, g.to.y),
  };
  if (area.right - area.left < STILL_REACH / world.view.zoom && area.bottom - area.top < STILL_REACH / world.view.zoom) return [];
  const all = world.all();
  const byId = new Map(all.map((e) => [e.id, e]));
  const objects = new Set(all.filter((e) => e.kind !== 'CONNECTOR' && (touching ? overlaps(box(e), area) : holds(area, box(e)))).map((e) => e.id));
  const ends = new Set([...g.base, ...objects]);
  const lines = all.filter((e) => e.kind === 'CONNECTOR' && (
    touching ? crosses(connectorPoints(e, byId), area) : (!!e.from && ends.has(e.from) && !!e.to && ends.has(e.to))
  ));
  const ids = [...new Set([...g.base, ...objects, ...lines.map((e) => e.id)])];
  if (ids.length === 0) return [];
  return [command('select.choose', { ids }), { kind: 'announce', code: 'app.whiteboards.chose_box', params: { count: String(ids.length) } }];
}

const holds = (outer: Box, inner: Box) => inner.left >= outer.left && inner.right <= outer.right && inner.top >= outer.top && inner.bottom <= outer.bottom;
const overlaps = (a: Box, b: Box) => a.left <= b.right && b.left <= a.right && a.top <= b.bottom && b.top <= a.bottom;
const within = (p: Point, b: Box) => p.x >= b.left && p.x <= b.right && p.y >= b.top && p.y <= b.bottom;

/** Whether a line through these points passes through the box. */
function crosses(points: readonly Point[], b: Box): boolean {
  for (let i = 0; i + 1 < points.length; i += 1) {
    const p = points[i] as Point;
    const q = points[i + 1] as Point;
    if (within(p, b) || within(q, b)) return true;
    const corners: Point[] = [{ x: b.left, y: b.top }, { x: b.right, y: b.top }, { x: b.right, y: b.bottom }, { x: b.left, y: b.bottom }];
    for (let k = 0; k < 4; k += 1) if (segmentsMeet(p, q, corners[k] as Point, corners[(k + 1) % 4] as Point)) return true;
  }
  return false;
}

function segmentsMeet(a: Point, b: Point, c: Point, d: Point): boolean {
  const side = (p: Point, q: Point, r: Point) => Math.sign((q.x - p.x) * (r.y - p.y) - (q.y - p.y) * (r.x - p.x));
  return side(a, b, c) !== side(a, b, d) && side(c, d, a) !== side(c, d, b);
}

/**
 * The choice dragged with the pointer: the object under it lands on the grid when the grid is
 * on, otherwise aligned to an edge or centre of an object near it, its guide drawn.
 */
export function moved(g: Extract<Gesture, { kind: 'move' }>, at: Point, world: World): Step<Gesture> {
  const anchor = world.get(g.anchor);
  if (!anchor) return { state: g, effects: [] };
  let x = Math.round(g.originX + at.x - g.startX);
  let y = Math.round(g.originY + at.y - g.startY);
  let { guides } = g;
  if (world.isGridOn) {
    x = snap(x, GRID);
    y = snap(y, GRID);
    guides = [];
  } else {
    const moving = new Set(world.selected);
    const all = world.selected.map((id) => world.get(id)).filter((e): e is Element => !!e && e.kind !== 'CONNECTOR');
    const area = bounds(all);
    if (area) {
      const dx = x - anchor.x;
      const dy = y - anchor.y;
      const aligned = align(
        // design-system-lint-ignore: a box on the board, not a side of the page.
        { left: area.left + dx, top: area.top + dy, right: area.right + dx, bottom: area.bottom + dy },
        world.shown.filter((e) => !moving.has(e.id) && e.kind !== 'FRAME' && e.kind !== 'STROKE'),
        ALIGN_REACH / world.view.zoom,
      );
      x += Math.round(aligned.dx);
      y += Math.round(aligned.dy);
      guides = aligned.guides;
    }
  }
  const effects = x !== anchor.x || y !== anchor.y ? [command('move.by', { ids: world.selected, dx: x - anchor.x, dy: y - anchor.y })] : [];
  return { state: guides === g.guides ? g : { ...g, guides }, effects };
}

/**
 * A stroke's points, each relative to its box, scaled from the old box to the new one. The
 * server refuses a point outside the box (`Scene.go`, `stroke_points_invalid`), so each is held
 * inside the new box after rounding.
 */
export function scaledPoints(points: readonly number[], from: Side, to: Side): number[] {
  const sx = to.width / Math.max(1, from.width);
  const sy = to.height / Math.max(1, from.height);
  return points.map((v, i) => {
    const even = i % 2 === 0;
    const scaled = Math.round((even ? v * sx : v * sy) * 10) / 10;
    return Math.min(even ? to.width : to.height, Math.max(0, scaled));
  });
}

type Side = { readonly width: number; readonly height: number };

/** A grip pressed on the chosen objects: their boxes and their common box are held for the drag. */
export function resizeFrom(grip: Grip, chosen: readonly Element[]): Gesture | undefined {
  const items = chosen.filter((e) => e.kind !== 'CONNECTOR' && !e.locked)
    .map(({ id, kind, x, y, width, height, points }) => ({ id, x, y, width, height, ...(kind === 'STROKE' && points ? { points } : {}) }));
  const area = bounds(chosen.filter((e) => items.some((each) => each.id === e.id)));
  return area ? { kind: 'resize', grip, area, items } : undefined;
}

/**
 * The grip's side follows the pointer, on the grid's step when it is on, and the opposite side
 * stays (§5.2): each box is scaled from it by the same factor, so several keep their places
 * within their common box. No side falls under a handle's side.
 */
export function resized(g: Extract<Gesture, { kind: 'resize' }>, at: Point, world: World): readonly Effect[] {
  const { area, grip } = g;
  const step = (v: number) => (world.isGridOn ? snap(v, GRID) : v);
  const least = world.isGridOn ? Math.max(GRID, LEAST_SIDE) : LEAST_SIDE;
  let { left, top, right, bottom } = area;
  if (grip.includes('e')) right = Math.max(left + least, step(at.x));
  if (grip.includes('w')) left = Math.min(right - least, step(at.x));
  if (grip.includes('s')) bottom = Math.max(top + least, step(at.y));
  if (grip.includes('n')) top = Math.min(bottom - least, step(at.y));
  const sx = (right - left) / Math.max(1, area.right - area.left);
  const sy = (bottom - top) / Math.max(1, area.bottom - area.top);
  const holdX = grip.includes('w') ? area.right : area.left;
  const holdY = grip.includes('n') ? area.bottom : area.top;
  const fromX = grip.includes('w') ? right : left;
  const fromY = grip.includes('n') ? bottom : top;
  const boxes = g.items.map((e) => {
    // Scaled from the held side: the far edge of each box keeps its share of the common box.
    const x = Math.round(fromX + (e.x - holdX) * sx);
    const y = Math.round(fromY + (e.y - holdY) * sy);
    const box = { id: e.id, x, y, width: Math.max(1, Math.round(e.width * sx)), height: Math.max(1, Math.round(e.height * sy)) };
    // A stroke's points stand relative to its box: they scale as it does.
    return e.points ? { ...box, points: scaledPoints(e.points, e, box) } : box;
  });
  return [command('resize.boxes', { boxes })];
}
