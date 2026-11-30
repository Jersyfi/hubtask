// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A chosen connector's handles (`specification-client.md` §6.5): an end dragged re-attaches -
 * within 24 screen px of an object it is ringed and the end attaches on release, within 12 of a
 * side's middle the side is set (§6.1), elsewhere and with Ctrl/⌘ held it stays free. The label's
 * handle opens the label's field when pressed, and drags a line whose two ends are free. What
 * looks for a target serves the line tool and a quick handle's drag too (§5.8).
 */

import { MAX_SIZE, SIDES, endsOf, freeVector, localBox, nearestSide, toLocal, type Element, type Point, type Side } from '@hubtask/whiteboard';

import { moved, takesFrame, STILL_REACH } from './select.ts';
import { command, type Effect, type Gesture, type PointerInfo, type Side as HandleSide, type Step, type World } from './types.ts';

/** How near an object an end is ringed and attaches, in screen pixels. */
export const RING_REACH = 24;
/** How near a side's middle an end keeps that side, in screen pixels. */
export const SIDE_REACH = 12;

/** A quick handle's side as the side of its object the line leaves from. */
export const HANDLE_SIDE: Readonly<Record<HandleSide, Side>> = { n: 'TOP', e: 'RIGHT', s: 'BOTTOM', w: 'LEFT' };

/** The board's side an object's own side faces most once turned: its turn in quarters, rounded (§5.1). */
export function boardSide(side: Side, turn: number): Side {
  const quarters = Math.round(turn / 90);
  return SIDES[(((SIDES.indexOf(side) + quarters) % 4) + 4) % 4] ?? side;
}

/** What an end would attach to at a point: the object's id, the side it keeps, and whether a lock holds it. */
export interface Target { target?: string; side?: Side; isLocked?: true }

/** How far a point lies outside an object's own box, turned into its frame; inside is 0. */
function distanceTo(e: Element, at: Point): number {
  const p = toLocal(e, at);
  const b = localBox(e);
  return Math.hypot(Math.max(0, b.left - p.x, p.x - b.right), Math.max(0, b.top - p.y, p.y - b.bottom));
}

/**
 * The object an end lands on: the topmost that holds the point, else the nearest within the ring's
 * reach; a frame by its name or edge band only, since its body is the board (§5.3). With Ctrl/⌘
 * held, none. `leaveOut`: the connector itself and its other end's object.
 */
export function targetAt(world: World, at: Point, ctrl: boolean, leaveOut: readonly string[]): Target {
  if (ctrl) return {};
  const reach = RING_REACH / world.view.zoom;
  let best: { e: Element; distance: number } | undefined;
  for (let i = world.shown.length - 1; i >= 0; i -= 1) {
    const e = world.shown[i];
    if (!e || e.kind === 'CONNECTOR' || e.kind === 'STROKE' || leaveOut.includes(e.id)) continue;
    if (e.kind === 'FRAME' && !takesFrame(e, at, world.view.zoom)) continue;
    const distance = distanceTo(e, at);
    if (distance > reach) continue;
    if (!best || distance < best.distance) best = { e, distance };
    if (distance === 0) break;
  }
  if (!best) return {};
  const near = nearestSide(best.e, at);
  const side = near.distance * world.view.zoom <= SIDE_REACH ? near.side : undefined;
  return { target: best.e.id, side, ...(best.e.locked ? { isLocked: true as const } : {}) };
}

type EndGesture = Extract<Gesture, { kind: 'end' }>;
type LabelGesture = Extract<Gesture, { kind: 'label' }>;

/** An end's handle pressed; a locked connector has none to press (W-10). */
export function endDown(pointer: PointerInfo, c: Element, end: 'from' | 'to'): Gesture | undefined {
  if (c.locked) return undefined;
  return { kind: 'end', id: c.id, end, at: pointer.at, startX: pointer.client.x, startY: pointer.client.y };
}

/** The end follows the pointer; the object it would attach to and the side are looked up anew. */
export function endMoved(g: EndGesture, pointer: PointerInfo, world: World): EndGesture {
  const c = world.get(g.id);
  const other = c ? (g.end === 'from' ? c.to : c.from) : undefined;
  const found = targetAt(world, pointer.at, pointer.ctrl, [g.id, ...(other ? [other] : [])]);
  return { ...g, at: pointer.at, target: found.target, side: found.side, isLocked: found.isLocked, isMoved: true };
}

/** The end let go: attached where a target was found, free elsewhere; a lock refuses. */
export function endUp(g: EndGesture, world: World): readonly Effect[] {
  if (!g.isMoved) return [];
  if (g.isLocked || world.get(g.id)?.locked) return [command('locked.refused', {})];
  return [command('connector.end', { id: g.id, end: g.end, to: g.target ?? null, side: g.side ?? null, at: g.at })];
}

/**
 * The connector's members after one end moved to `to` (or free at `at`), the other end kept where
 * it is drawn: a free start is (x, y) and a free end (x + width, y + height), so (x, y) is always
 * the start's point and the vector runs to the end's, within the size the server takes.
 */
export function withEnd(c: Element, end: 'from' | 'to', to: string | null, side: Side | null, at: Point, byId: ReadonlyMap<string, Element>): Partial<Element> {
  const patched: Element = end === 'from' ? { ...c, from: to, from_side: to ? side : null } : { ...c, to, to_side: to ? side : null };
  const [s0, e0] = endsOf(c, byId);
  // The moved end's point: the new object's side where it attaches, else where it was let go.
  const [s1, e1] = endsOf({ ...patched, ...(end === 'from' ? { x: at.x, y: at.y, width: e0.at.x - at.x, height: e0.at.y - at.y } : { x: s0.at.x, y: s0.at.y, width: at.x - s0.at.x, height: at.y - s0.at.y }) }, byId);
  const start = end === 'from' ? s1.at : s0.at;
  const finish = end === 'to' ? e1.at : e0.at;
  const tenth = (v: number) => Math.round(v * 10) / 10 + 0;
  const vector = freeVector(start, finish, MAX_SIZE);
  const ends = end === 'from' ? { from: to, from_side: to ? side : null } : { to, to_side: to ? side : null };
  return { ...ends, x: tenth(start.x), y: tenth(start.y), width: tenth(vector.width), height: tenth(vector.height) };
}

/** Whether neither end of a connector holds an object on the board: such a line is dragged by its middle (§6.5). */
export function isFreeLine(c: Element, world: World): boolean {
  return (!c.from || !world.get(c.from)) && (!c.to || !world.get(c.to));
}

/** The label's handle pressed. */
export function labelDown(pointer: PointerInfo, c: Element): LabelGesture {
  return { kind: 'label', id: c.id, at: pointer.at, startX: pointer.client.x, startY: pointer.client.y };
}

/** Past the still reach, a free line moves with the pointer; an attached one stays, and a lock refuses. */
export function labelMoved(g: LabelGesture, pointer: PointerInfo, world: World): Step<Gesture | undefined> {
  if (Math.hypot(pointer.client.x - g.startX, pointer.client.y - g.startY) <= STILL_REACH) return { state: g, effects: [] };
  const c = world.get(g.id);
  if (!c || !isFreeLine(c, world)) return { state: { ...g, isMoved: true }, effects: [] };
  if (c.locked) return { state: undefined, effects: [command('locked.refused', {})] };
  const step = moved({ kind: 'move', startX: g.at.x, startY: g.at.y, anchor: c.id, originX: c.x, originY: c.y, guides: [], ids: [c.id] }, pointer.at, world);
  return step;
}

/** Let go where it was pressed, the label's field opens (§6.4). */
export function labelUp(g: LabelGesture, pointer: PointerInfo): readonly Effect[] {
  if (g.isMoved || Math.hypot(pointer.client.x - g.startX, pointer.client.y - g.startY) > STILL_REACH) return [];
  return [command('object.edit', { id: g.id })];
}

/**
 * The line a gesture draws while it runs, as a connector the router draws: the line being drawn,
 * the end being dragged, or the line waiting on the small menu; with the object it would attach
 * to (a locked one is not ringed) and the side it would keep.
 */
export function draftOf(
  g: Gesture | undefined, dropping: { from: string; fromSide: Side; at: Point } | undefined, byId: ReadonlyMap<string, Element>,
): { line: Element; ring?: Element; side?: Side } | undefined {
  const at = (from: string | undefined, fromSide: Side | null, start: Point, end: Point, to?: string, toSide?: Side): Element => ({
    id: '', kind: 'CONNECTOR', route: 'STRAIGHT', start: 'NONE', end: 'ARROW', from: from ?? null, from_side: fromSide, to: to ?? null, to_side: toSide ?? null,
    x: start.x, y: start.y, width: end.x - start.x, height: end.y - start.y,
  });
  if (dropping) return { line: at(dropping.from, dropping.fromSide, dropping.at, dropping.at) };
  if (g?.kind === 'connect') {
    const to = g.isLocked ? undefined : g.target;
    const ring = to ? byId.get(to) : undefined;
    return { line: at(g.from, g.side ? HANDLE_SIDE[g.side] : null, g.fromAt, { x: g.endX, y: g.endY }, to, g.toSide), ring, side: ring ? g.toSide : undefined };
  }
  if (g?.kind === 'end' && g.isMoved) {
    const c = byId.get(g.id);
    if (!c) return undefined;
    const to = g.isLocked ? null : g.target ?? null;
    const ring = to ? byId.get(to) : undefined;
    return { line: { ...c, ...withEnd(c, g.end, to, g.side ?? null, g.at, byId) }, ring, side: ring ? g.side : undefined };
  }
  return undefined;
}
