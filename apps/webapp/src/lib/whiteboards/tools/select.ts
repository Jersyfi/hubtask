// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The select tool (`specification-client.md` §2.5, §5.3): a press on an object chooses it (Shift
 * adds or takes it out) and drags the choice. A drag on the empty board, or on a frame's empty
 * body, draws the selection box (W-11); a frame is taken by its name or its edge band. A finger
 * moves the board instead, and a long press starts the box or, on an object, opens its menu. The
 * corner handle sizes the chosen object.
 */

import {
  LEAST_BOX, SIZED_KINDS, TURNING, TURN_STEP, align, bounds, box, connectorPoints, equalGaps, localBox, normalTurn, scaledSize, snap, textSizeOf, turnOf, turned, type Box, type Element, type Point,
} from '@hubtask/whiteboard';

import { GRID } from '../store/placing.ts';
import { isFreeLine } from './ends.ts';
import { panFrom } from './hand.ts';
import { command, type Effect, type Gesture, type Grip, type Placed, type PointerInfo, type Step, type Turning, type World } from './types.ts';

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

/** What a press with select takes: the object under it; a frame only by its name or its edge band. */
export function pressedAt(at: Point, world: World, hitTarget: Element | undefined = world.hitAt(at)): Element | undefined {
  return hitTarget?.kind === 'FRAME' ? frameAt(world, at) : hitTarget ?? frameAt(world, at);
}

/**
 * Whether a drag would move the object on a board that takes changes: never a locked one, and a
 * connector only where both its ends are free, as it follows the objects it joins (§6.5).
 */
export function wouldMove(target: Element, world: World): boolean {
  return !target.locked && (target.kind !== 'CONNECTOR' || isFreeLine(target, world));
}

export function down(pointer: PointerInfo, world: World, hitTarget: Element | undefined): Step<Gesture | undefined> {
  const { selected } = world;
  const target = pressedAt(pointer.at, world, hitTarget);
  if (target && pointer.type === 'touch') {
    // A tap chooses; whether the finger then moves the board or the choice waits for the hold.
    const effects = selected.includes(target.id) ? [] : [command('select.choose', { ids: [target.id] })];
    return { state: { kind: 'press', target: target.id, startX: pointer.client.x, startY: pointer.client.y, at: pointer.at, isArmed: false }, effects };
  }
  if (target) {
    const effects: Effect[] = [];
    if (pointer.shift) effects.push(command('select.choose', { ids: selected.includes(target.id) ? selected.filter((id) => id !== target.id) : [...selected, target.id] }));
    else if (!selected.includes(target.id)) effects.push(command('select.choose', { ids: [target.id] }));
    // A connector follows the objects it joins: chosen, it is changed from the bar and its handles;
    // a line whose two ends are free is dragged by its middle (§6.5).
    const moves = world.isWritable && (target.kind !== 'CONNECTOR' || isFreeLine(target, world));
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
 * on, otherwise aligned to an edge or centre of an object near it, its guide drawn. The move is
 * the pointer's distance since the press less what was already sent, never read from a live
 * place: a locked object or a peer's change would hold that place still and the rest would run.
 */
export function moved(g: Extract<Gesture, { kind: 'move' }>, at: Point, world: World): Step<Gesture> {
  const ids = g.ids ?? world.selected;
  const sent = g.sent ?? { x: 0, y: 0 };
  let x = Math.round(g.originX + at.x - g.startX);
  let y = Math.round(g.originY + at.y - g.startY);
  let { guides, gaps } = g;
  if (world.isSnapOn) {
    x = snap(x, GRID);
    y = snap(y, GRID);
    guides = [];
    gaps = undefined;
  } else {
    const moving = new Set(ids);
    // The choice's box as it stands, what stays put left out: what a frame carries lies inside it.
    const all = world.selected.map((id) => world.get(id)).filter((e): e is Element => !!e && e.kind !== 'CONNECTOR' && !e.locked);
    const area = bounds(all);
    if (area) {
      const dx = x - g.originX - sent.x;
      const dy = y - g.originY - sent.y;
      const reach = ALIGN_REACH / world.view.zoom;
      const others = world.shown.filter((e) => !moving.has(e.id) && e.kind !== 'FRAME' && e.kind !== 'STROKE' && e.kind !== 'CONNECTOR');
      // design-system-lint-ignore: a box on the board, not a side of the page.
      const shifted = (by: Point): Box => ({ left: area.left + by.x, top: area.top + by.y, right: area.right + by.x, bottom: area.bottom + by.y });
      const aligned = align(shifted({ x: dx, y: dy }), others, reach);
      // Equal gaps between three objects win over an edge's guide on their axis (§5.7).
      const spaced = equalGaps(shifted({ x: dx + aligned.dx, y: dy + aligned.dy }), others.map((e) => box(e)), reach);
      const acrossX = spaced.gaps.some((each) => each.axis === 'x');
      const acrossY = spaced.gaps.some((each) => each.axis === 'y');
      x += Math.round(aligned.dx + spaced.dx);
      y += Math.round(aligned.dy + spaced.dy);
      guides = aligned.guides.filter((each) => !(each.axis === 'x' && acrossX) && !(each.axis === 'y' && acrossY));
      gaps = spaced.gaps.length > 0 ? spaced.gaps : undefined;
    }
  }
  const dx = x - g.originX - sent.x;
  const dy = y - g.originY - sent.y;
  if (dx === 0 && dy === 0) return { state: guides === g.guides && gaps === g.gaps ? g : { ...g, guides, gaps }, effects: [] };
  return { state: { ...g, guides, gaps, sent: { x: sent.x + dx, y: sent.y + dy } }, effects: [command('move.by', { ids, dx, dy })] };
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

/**
 * A grip pressed on the chosen objects: their boxes and their common box are held for the drag. One
 * turned object is sized in its own frame: its box unturned is held, and its turn (§5.1).
 */
export function resizeFrom(grip: Grip, chosen: readonly Element[]): Gesture | undefined {
  const sized = chosen.filter((e) => e.kind !== 'CONNECTOR' && !e.locked);
  const items = sized.map((e) => ({
    id: e.id, x: e.x, y: e.y, width: e.width, height: e.height, ...(e.kind === 'STROKE' && e.points ? { points: e.points } : {}), ...(turnOf(e) !== 0 ? { isTurned: true as const } : {}),
    ...(SIZED_KINDS.has(e.kind) ? { text_size: textSizeOf(e) } : {}),
  }));
  const [one] = sized;
  // One object stops at its kind's least box (§4.4); several scale together.
  const least = one && sized.length === 1 ? LEAST_BOX[one.kind] : undefined;
  // A picture alone keeps its proportion by a corner; Shift frees it (§8.3).
  const ratio = one && sized.length === 1 && one.kind === 'IMAGE' ? { keepsRatio: true as const } : {};
  if (one && sized.length === 1 && turnOf(one) !== 0) return { kind: 'resize', grip, area: localBox(one), items, turn: turnOf(one), ...(least ? { least } : {}), ...ratio };
  const area = bounds(sized);
  return area ? { kind: 'resize', grip, area, items, ...(least ? { least } : {}), ...ratio } : undefined;
}

/**
 * A turned object sized by a grip (§5.1): the pointer is turned into the object's frame, the new
 * box there keeps the opposite side, and its centre is turned back onto the board.
 */
function resizedTurned(g: Extract<Gesture, { kind: 'resize' }>, at: Point, free: boolean): readonly Effect[] {
  const [e] = g.items;
  if (!e || g.turn === undefined) return [];
  const { area, grip } = g;
  const c = { x: (area.left + area.right) / 2, y: (area.top + area.bottom) / 2 };
  const p = turned({ x: at.x - c.x, y: at.y - c.y }, -g.turn);
  let left = area.left - c.x;
  let right = area.right - c.x;
  let top = area.top - c.y;
  let bottom = area.bottom - c.y;
  const leastW = Math.max(LEAST_SIDE, g.least?.width ?? 0);
  const leastH = Math.max(LEAST_SIDE, g.least?.height ?? 0);
  if (grip.includes('e')) right = Math.max(left + leastW, p.x);
  if (grip.includes('w')) left = Math.min(right - leastW, p.x);
  if (grip.includes('s')) bottom = Math.max(top + leastH, p.y);
  if (grip.includes('n')) top = Math.min(bottom - leastH, p.y);
  // A corner scales the object and its words by one factor (§4.4), held where the size stops.
  const words = grip.length === 2 && e.text_size !== undefined ? scaledSize(e.text_size, Math.max((right - left) / (area.right - area.left), (bottom - top) / (area.bottom - area.top))) : undefined;
  const even = grip.length === 2 && g.keepsRatio && !free ? Math.max((right - left) / (area.right - area.left), (bottom - top) / (area.bottom - area.top)) : undefined;
  const factor = words?.factor ?? even;
  if (factor !== undefined) {
    const w = (area.right - area.left) * factor;
    const h = (area.bottom - area.top) * factor;
    if (grip.includes('w')) left = right - w; else right = left + w;
    if (grip.includes('n')) top = bottom - h; else bottom = top + h;
  }
  const width = Math.round(right - left);
  const height = Math.round(bottom - top);
  const middle = turned({ x: (left + right) / 2, y: (top + bottom) / 2 }, g.turn);
  const tenth = (v: number) => Math.round(v * 10) / 10 + 0;
  return [command('resize.boxes', { boxes: [{ id: e.id, x: tenth(c.x + middle.x - width / 2), y: tenth(c.y + middle.y - height / 2), width, height, ...(words ? { text_size: words.size } : {}) }] })];
}

/**
 * An object sized by Alt and an arrow, the grips' keyboard way (§11.4, WCAG 2.5.7): the side that
 * faces the arrow's axis on the screen moves by the step, and the opposite side stays. A turned
 * object grows along its own axis nearest the arrow's, so it grows where the arrow points and its
 * centre moves only by half of what it grew.
 */
export function sizedByKey(e: Element, dw: number, dh: number): { x: number; y: number; width: number; height: number } {
  const r = (turnOf(e) * Math.PI) / 180;
  const cos = Math.cos(r);
  const sin = Math.sin(r);
  // The local axis nearest the screen's across, and its sign; the other one is nearest down.
  const acrossIsWidth = Math.abs(cos) >= Math.abs(sin);
  const acrossSign = acrossIsWidth ? Math.sign(cos) : Math.sign(-sin);
  const downSign = acrossIsWidth ? Math.sign(cos) : Math.sign(sin);
  const growW = acrossIsWidth ? dw : dh;
  const growH = acrossIsWidth ? dh : dw;
  const signW = acrossIsWidth ? acrossSign : downSign;
  const signH = acrossIsWidth ? downSign : acrossSign;
  const width = Math.max(LEAST_SIDE, e.width + growW);
  const height = Math.max(LEAST_SIDE, e.height + growH);
  const shift = turned({ x: (signW * (width - e.width)) / 2, y: (signH * (height - e.height)) / 2 }, turnOf(e));
  const tenth = (v: number) => Math.round(v * 10) / 10 + 0;
  const cx = e.x + e.width / 2 + shift.x;
  const cy = e.y + e.height / 2 + shift.y;
  return { x: tenth(cx - width / 2), y: tenth(cy - height / 2), width, height };
}

/**
 * The turn pressed (§5.1, §5.2): one object turns about its centre; several turn about their
 * common box's centre, each one that turns turned with them, the others only carried round.
 */
export function rotateFrom(chosen: readonly Element[], at: Point): Gesture | undefined {
  const all = chosen.filter((e) => e.kind !== 'CONNECTOR' && !e.locked);
  const area = all.length === 1 && all[0] ? box(all[0]) : bounds(all);
  if (!area || !all.some((e) => TURNING.has(e.kind))) return undefined;
  const centre = { x: (area.left + area.right) / 2, y: (area.top + area.bottom) / 2 };
  const items: Turning[] = all.map((e) => ({
    id: e.id, cx: e.x + e.width / 2, cy: e.y + e.height / 2, width: e.width, height: e.height, rotation: turnOf(e), turns: TURNING.has(e.kind),
  }));
  return { kind: 'rotate', centre, start: angleOf(centre, at), items };
}

const angleOf = (centre: Point, at: Point) => (Math.atan2(at.y - centre.y, at.x - centre.x) * 180) / Math.PI;

/** The turn dragged: the angle the pointer went round the centre since the press, with Shift in steps of 15°. */
export function rotated(g: Extract<Gesture, { kind: 'rotate' }>, at: Point, shift: boolean): readonly Effect[] {
  const by = angleOf(g.centre, at) - g.start;
  const [one] = g.items;
  const single = g.items.length === 1 && one;
  // One object snaps its own turn to the step; several snap the turn they share.
  const delta = shift ? (single ? Math.round((one.rotation + by) / TURN_STEP) * TURN_STEP - one.rotation : Math.round(by / TURN_STEP) * TURN_STEP) : by;
  const tenth = (v: number) => Math.round(v * 10) / 10 + 0;
  const boxes = g.items.map((e) => {
    const c = turned({ x: e.cx - g.centre.x, y: e.cy - g.centre.y }, delta);
    const place = { id: e.id, x: tenth(g.centre.x + c.x - e.width / 2), y: tenth(g.centre.y + c.y - e.height / 2) };
    return e.turns ? { ...place, rotation: normalTurn(e.rotation + delta) } : place;
  });
  return [command('rotate.to', { boxes })];
}

/**
 * The grip's side follows the pointer, on the grid's step when it is on, and the opposite side
 * stays (§5.2): each box is scaled from it by the same factor, so several keep their places
 * within their common box. No side falls under a handle's side.
 */
export function resized(g: Extract<Gesture, { kind: 'resize' }>, at: Point, world: World, free = false): readonly Effect[] {
  if (g.turn !== undefined) return resizedTurned(g, at, free);
  const { area, grip } = g;
  const step = (v: number) => (world.isSnapOn ? snap(v, GRID) : v);
  const least = world.isSnapOn ? Math.max(GRID, LEAST_SIDE) : LEAST_SIDE;
  let { left, top, right, bottom } = area;
  const leastW = Math.max(least, g.least?.width ?? 0);
  const leastH = Math.max(least, g.least?.height ?? 0);
  if (grip.includes('e')) right = Math.max(left + leastW, step(at.x));
  if (grip.includes('w')) left = Math.min(right - leastW, step(at.x));
  if (grip.includes('s')) bottom = Math.max(top + leastH, step(at.y));
  if (grip.includes('n')) top = Math.min(bottom - leastH, step(at.y));
  let sx = (right - left) / Math.max(1, area.right - area.left);
  let sy = (bottom - top) / Math.max(1, area.bottom - area.top);
  // A corner scales words with their boxes (§4.4, W-9): one object by one factor, the larger of
  // the two, held where its size stops; several by the smaller, each box from the common corner.
  const isCorner = grip.length === 2;
  const [only] = g.items;
  if (isCorner && g.items.length === 1 && (only?.text_size !== undefined || (g.keepsRatio && !free))) {
    const factor = only?.text_size !== undefined ? scaledSize(only.text_size, Math.max(sx, sy)).factor : Math.max(sx, sy);
    sx = factor;
    sy = factor;
    const w = (area.right - area.left) * factor;
    const h = (area.bottom - area.top) * factor;
    if (grip.includes('w')) left = right - w; else right = left + w;
    if (grip.includes('n')) top = bottom - h; else bottom = top + h;
  }
  const wordsBy = isCorner ? Math.min(sx, sy) : 1;
  const sizeOf = (e: Placed) => (e.text_size !== undefined && isCorner ? { text_size: scaledSize(e.text_size, g.items.length === 1 ? sx : wordsBy).size } : {});
  const holdX = grip.includes('w') ? area.right : area.left;
  const holdY = grip.includes('n') ? area.bottom : area.top;
  const fromX = grip.includes('w') ? right : left;
  const fromY = grip.includes('n') ? bottom : top;
  const boxes = g.items.map((e) => {
    if (e.isTurned) {
      // A turned box pulled unevenly would stop being its rectangle: its centre keeps its share of
      // the common box, and it scales evenly by the smaller factor, so it stays inside the box.
      const even = Math.min(sx, sy);
      const width = Math.max(1, Math.round(e.width * even));
      const height = Math.max(1, Math.round(e.height * even));
      const cx = fromX + (e.x + e.width / 2 - holdX) * sx;
      const cy = fromY + (e.y + e.height / 2 - holdY) * sy;
      return { id: e.id, x: Math.round(cx - width / 2), y: Math.round(cy - height / 2), width, height, ...sizeOf(e) };
    }
    // Scaled from the held side: the far edge of each box keeps its share of the common box.
    const x = Math.round(fromX + (e.x - holdX) * sx);
    const y = Math.round(fromY + (e.y - holdY) * sy);
    const box = { id: e.id, x, y, width: Math.max(1, Math.round(e.width * sx)), height: Math.max(1, Math.round(e.height * sy)), ...sizeOf(e) };
    // A stroke's points stand relative to its box: they scale as it does.
    return e.points ? { ...box, points: scaledPoints(e.points, e, box) } : box;
  });
  return [command('resize.boxes', { boxes })];
}
