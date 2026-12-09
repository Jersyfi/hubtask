// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Which tool a pointer event goes to (`specification-client.md` §2.5, §5.3): two fingers pinch and
 * move the board whatever the tool, and a two-finger tap undoes when both lift still; the hand,
 * the held space bar and the middle button move the board; the secondary button chooses what it
 * presses for its menu; a pen on a tablet draws with select or the hand, its eraser end erases
 * under any tool, and while it is down a finger - the palm resting - is ignored; otherwise the tools are
 * asked in turn - connector, pens and eraser, comment, the placing tools - and select takes what
 * none of them takes. A cancelled pointer ends a pan or a move where it stands and drops a stroke,
 * a connector's draft, a box and a pinch.
 */

import { MAX_ZOOM, MIN_ZOOM, toBoard, type Element, type Point, type Viewport } from '@hubtask/whiteboard';

import * as comment from './comment.ts';
import * as connect from './connect.ts';
import * as draw from './draw.ts';
import { endDown, endMoved, endUp, labelDown, labelMoved, labelUp } from './ends.ts';
import { panFrom, panned } from './hand.ts';
import * as place from './place.ts';
import * as select from './select.ts';
import { command, type Effect, type Gesture, type Grip, type PointerInfo, type Side, type Step, type World } from './types.ts';

/** Two touches that lift within this way and time of their press are a tap. */
const TAP_REACH = 12;
const TAP_TIME = 400;

export interface RouterState {
  gesture: Gesture | undefined;
  /** The touches down: where and when each was pressed, and where it is now on the stage. */
  touches: ReadonlyMap<number, { x: number; y: number; at: number; now: Point }>;
  twoFinger: boolean;
  /** Whether the first of two fingers to lift was still: the tap undoes only when both were. */
  tapped?: boolean;
  /** The pen's pointer while it is down: a finger then is the hand resting on the screen. */
  pen?: number;
}

export const IDLE: RouterState = { gesture: undefined, touches: new Map(), twoFinger: false };

/** Two fingers' distance and midpoint on the stage. */
function span(a: Point, b: Point): { distance: number; mid: Point } {
  return { distance: Math.max(1, Math.hypot(a.x - b.x, a.y - b.y)), mid: { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 } };
}

/** A finger of the hand resting on the screen while a pen is down. */
const isPalm = (s: RouterState, pointer: PointerInfo): boolean => s.pen !== undefined && pointer.type === 'touch';

/** A pen's eraser end, by the button bit the platforms give it. */
const ERASER_END = 32;

export function pointerDown(s0: RouterState, pointer: PointerInfo, world: World): Step<RouterState> {
  if (isPalm(s0, pointer)) return { state: s0, effects: [] };
  // A finger already down when the pen lands is the palm too: forgotten, its lift and cancel are ignored.
  const s = pointer.type === 'pen' ? { ...s0, pen: pointer.id, touches: new Map(), twoFinger: false } : s0;
  let { touches } = s;
  if (pointer.type === 'touch') {
    // A third finger is ignored: the pinch keeps the two it began with.
    if (touches.size >= 2) return { state: s, effects: [] };
    touches = new Map(touches).set(pointer.id, { x: pointer.client.x, y: pointer.client.y, at: pointer.time, now: pointer.screen });
    if (touches.size === 2) {
      const [a, b] = [...touches.entries()];
      if (a && b) {
        const { distance, mid } = span(a[1].now, b[1].now);
        // The first finger's gesture gives way: a box or a stroke begun is dropped, a pan ends.
        return { state: { gesture: { kind: 'pinch', ids: [a[0], b[0]], distance, mid, view: world.view }, touches, twoFinger: true }, effects: [] };
      }
    }
  }
  const capture: Effect = { kind: 'capture', pointer: pointer.id, isTried: true };
  if (pointer.button === 1) return { state: { ...s, touches, gesture: panFrom(pointer, world.view) }, effects: [capture] };
  const target = world.hitAt(pointer.at);
  if (pointer.button === 2) {
    // The menu opens on the context-menu event; the press makes what it hit the choice it acts on.
    const effects = target && !world.selected.includes(target.id) ? [command('select.choose', { ids: [target.id] })] : [];
    return { state: { ...s, touches, gesture: undefined }, effects };
  }
  // A pointer that has already ended cannot be captured; the gesture goes on without it.
  const penDraws = pointer.type === 'pen' && (world.tool === 'select' || world.tool === 'HAND');
  const eraserEnd = pointer.type === 'pen' && (pointer.buttons & ERASER_END) !== 0 && world.isWritable;
  const step: Step<Gesture | undefined> = eraserEnd
    ? { state: draw.eraseFrom(pointer.at, world), effects: [] }
    : (world.tool === 'HAND' && !penDraws) || world.spaceHeld
    ? { state: panFrom(pointer, world.view), effects: [] }
    : connect.down(pointer, world, target)
      ?? draw.down(pointer, world, penDraws)
      ?? comment.down(pointer, world, target)
      ?? place.down(pointer, world)
      ?? select.down(pointer, world, target);
  return { state: { ...s, touches, gesture: step.state }, effects: [capture, ...step.effects] };
}

export function pointerMove(s0: RouterState, pointer: PointerInfo, world: World): Step<RouterState> {
  if (isPalm(s0, pointer)) return { state: s0, effects: [] };
  let s = s0;
  const touch = s.touches.get(pointer.id);
  if (touch) s = { ...s, touches: new Map(s.touches).set(pointer.id, { ...touch, now: pointer.screen }) };
  const g = s.gesture;
  if (!g) return { state: s, effects: [] };
  const at: Point = pointer.at;
  const away = Math.hypot(pointer.client.x - ('startX' in g ? g.startX ?? 0 : 0), pointer.client.y - ('startY' in g ? g.startY ?? 0 : 0)) > select.STILL_REACH;
  switch (g.kind) {
    case 'pinch': {
      const a = s.touches.get(g.ids[0])?.now;
      const b = s.touches.get(g.ids[1])?.now;
      if (!a || !b) return { state: s, effects: [] };
      return { state: s, effects: [{ kind: 'view', view: pinched(g, a, b) }] };
    }
    case 'pan': {
      const next = g.still && away ? { ...s, gesture: { ...g, still: undefined } } : s;
      return { state: next, effects: [{ kind: 'view', view: panned(g, pointer, world.view) }] };
    }
    case 'press': {
      if (!away) return { state: s, effects: [] };
      const target = world.get(g.target);
      // Armed by the hold, the finger moves the choice; before it, the board.
      if (g.isArmed && target && world.isWritable && target.kind !== 'CONNECTOR') {
        if (target.locked) return { state: { ...s, gesture: undefined }, effects: [command('locked.refused', {})] };
        const moving: Gesture = { kind: 'move', startX: g.at.x, startY: g.at.y, anchor: target.id, originX: target.x, originY: target.y, guides: [], ids: world.carried(world.selected) };
        const step = select.moved(moving, at, world);
        return { state: { ...s, gesture: step.state }, effects: step.effects };
      }
      const pan = panFrom({ ...pointer, client: { x: g.startX, y: g.startY } }, world.view);
      // Held, the finger meant to move the object: where the board takes no change it says why, and moves the board.
      const refused: Effect[] = g.isArmed && target && !world.isWritable && target.kind !== 'CONNECTOR' && select.wouldMove(target, world) ? [command('waiting.refused', {})] : [];
      return { state: { ...s, gesture: pan }, effects: [...refused, { kind: 'view', view: panned(pan, pointer, world.view) }] };
    }
    case 'box':
      return { state: { ...s, gesture: { ...g, to: at } }, effects: [] };
    case 'move': {
      if (g.isStill) {
        if (Math.hypot(at.x - g.startX, at.y - g.startY) * world.view.zoom <= select.STILL_REACH) return { state: s, effects: [] };
        // A choice dragged by a locked object moves nothing: a locked frame carries nothing (§5.4).
        if (world.get(g.anchor)?.locked) return { state: { ...s, gesture: undefined }, effects: [command('locked.refused', {})] };
        const { copies, isStill: _, ...still } = g;
        // Alt held: the first drag puts the copy, which the gesture moves from here on.
        if (copies) return { state: { ...s, gesture: still }, effects: [command('choice.copy', { ids: world.selected })] };
        // What moves is taken now: the choice, and what its frames hold (§5.5).
        const moving = { ...still, ids: world.carried(world.selected) };
        const step = select.moved(moving, at, world);
        return { state: { ...s, gesture: step.state }, effects: step.effects };
      }
      const step = select.moved(g, at, world);
      return { state: step.state === g ? s : { ...s, gesture: step.state }, effects: step.effects };
    }
    case 'resize':
      return { state: s, effects: select.resized(g, at, world, pointer.shift) };
    case 'rotate':
      return { state: s, effects: select.rotated(g, at, pointer.shift) };
    case 'size':
      return { state: { ...s, gesture: { ...g, to: at } }, effects: [] };
    case 'draw':
      return { state: { ...s, gesture: draw.drawn(g, [...pointer.between ?? [], at], pointer.shift) }, effects: [] };
    case 'erase': {
      const held = draw.erased(g, [...pointer.between ?? [], at], world);
      return { state: held === g ? s : { ...s, gesture: held }, effects: [] };
    }
    case 'connect':
      return { state: { ...s, gesture: connect.moved(g, pointer, world) }, effects: [] };
    case 'end':
      return { state: { ...s, gesture: endMoved(g, pointer, world) }, effects: [] };
    case 'label': {
      const step = labelMoved(g, pointer, world);
      return { state: { ...s, gesture: step.state }, effects: step.effects };
    }
  }
}

/** The view while pinching: zoomed by the fingers' distance, the start midpoint's board point under their midpoint. */
export function pinched(g: Extract<Gesture, { kind: 'pinch' }>, a: Point, b: Point): Viewport {
  const { distance, mid } = span(a, b);
  const zoom = Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, g.view.zoom * distance / g.distance));
  const held = toBoard(g.view, g.mid);
  return { ...g.view, zoom, x: held.x - mid.x / zoom, y: held.y - mid.y / zoom };
}

/** A finger held still 300 ms on an object: a drag now moves the choice. */
export function held(s: RouterState): RouterState {
  return s.gesture?.kind === 'press' ? { ...s, gesture: { ...s.gesture, isArmed: true } } : s;
}

/** A finger held still 500 ms: on the empty board the box starts there, on an object its menu opens. */
export function longPressed(s: RouterState, world: World): Step<RouterState> {
  const g = s.gesture;
  if (g?.kind === 'pan' && g.still) {
    const step = select.boxFrom(g.still.at, false, world);
    return { state: { ...s, gesture: step.state }, effects: [...step.effects, { kind: 'announce', code: 'app.whiteboards.box_started' }] };
  }
  if (g?.kind === 'press') return { state: { ...s, gesture: undefined }, effects: [{ kind: 'menu', at: { x: g.startX, y: g.startY }, target: g.target }] };
  return { state: s, effects: [] };
}

/** A double click with select: on the empty board, a frame's body included, a note there; on a picture or a file the viewer, on a card what it names, on any other object its words. */
export function doubleClicked(pointer: PointerInfo, world: World): readonly Effect[] {
  if (world.tool !== 'select') return [];
  const hitTarget = world.hitAt(pointer.at);
  const target = hitTarget?.kind === 'FRAME' ? select.frameAt(world, pointer.at) : hitTarget ?? select.frameAt(world, pointer.at);
  // Decided on the object drawn: before the live document holds anything, it is the saved scene's.
  if (target?.kind === 'FILE' || target?.kind === 'IMAGE') return target.media_id ? [command('file.open', { mediaId: target.media_id })] : [];
  // A card opens what it names, as a file opens: a double tap's target is the whole card (WCAG 2.5.8).
  if (target?.kind === 'CARD') return [command('card.open', { id: target.id })];
  if (target) return [command('object.edit', { id: target.id })];
  return world.isWritable ? [command('object.put', { kind: 'STICKY', at: pointer.at })] : [];
}

/** A pointer the browser took back (`pointercancel`, `lostpointercapture`). */
export function pointerCancel(s: RouterState, pointerId: number): Step<RouterState> {
  if (s.pen !== undefined && pointerId !== s.pen && !s.touches.has(pointerId)) return { state: s, effects: [] };
  // A finger the pinch does not hold, a third, was ignored when it came and is when it goes.
  if (s.twoFinger && !s.touches.has(pointerId)) return { state: s, effects: [] };
  const touches = new Map(s.touches);
  touches.delete(pointerId);
  // A cancelled finger of two is no tap; the other starts nothing until it lifts. The strokes the
  // eraser held stay: they are taken off only at the press's end.
  return { state: { gesture: undefined, touches, twoFinger: s.twoFinger && touches.size > 0, tapped: s.twoFinger ? false : undefined }, effects: [] };
}

export function pointerUp(s0: RouterState, pointer: PointerInfo, world: World): Step<RouterState> {
  if (isPalm(s0, pointer)) return { state: s0, effects: [] };
  const { pen: _, ...rest } = s0;
  const s: RouterState = s0.pen === pointer.id ? rest : s0;
  const touch = s.touches.get(pointer.id);
  if (s.twoFinger && !touch) return { state: s, effects: [] };
  const touches = new Map(s.touches);
  touches.delete(pointer.id);
  if (s.twoFinger) {
    const still = !!touch && Math.hypot(pointer.client.x - touch.x, pointer.client.y - touch.y) < TAP_REACH && pointer.time - touch.at < TAP_TIME;
    // When one finger lifts, the other starts nothing until it lifts too.
    if (touches.size > 0) return { state: { ...s, touches, gesture: undefined, tapped: s.tapped !== false && still }, effects: [] };
    const tapped = s.tapped !== false && still;
    return { state: { gesture: undefined, touches, twoFinger: false }, effects: tapped && world.isWritable ? [command('history.undo', {})] : [] };
  }
  const g = s.gesture;
  const effects: Effect[] = [{ kind: 'release', pointer: pointer.id, isTried: true }];
  if (g?.kind === 'draw') effects.push(command('strokes.add', { points: draw.drawnAtEnd(g) }));
  else if (g?.kind === 'erase') effects.push(...draw.erasedAtEnd(g));
  else if (g?.kind === 'connect') {
    const still = g.startX !== undefined && Math.hypot(pointer.client.x - g.startX, pointer.client.y - (g.startY ?? 0)) <= select.STILL_REACH;
    effects.push(...connect.up(g, pointer, still));
  }
  else if (g?.kind === 'end') effects.push(...endUp(g, world));
  else if (g?.kind === 'label') effects.push(...labelUp(g, pointer));
  else if (g?.kind === 'box') effects.push(...select.boxed({ ...g, to: pointer.at }, pointer.ctrl, world));
  else if (g?.kind === 'size') effects.push(...place.sized(g, pointer));
  return { state: { ...s, touches, gesture: undefined }, effects };
}

/** A chosen connector's handles: its two ends and its label's place (§6.5). */
export type LineHandle = 'end-from' | 'end-to' | 'label';

/**
 * A press on a handle of the selection's box (`HandleSet`): a grip sizes the chosen objects, a
 * quick handle beside a side draws a connector from the one chosen, or puts its neighbour there
 * when let go without a drag. A chosen connector's end handle re-attaches that end, its label's
 * handle edits the label or drags a free line.
 */
export function handleDown(s: RouterState, pointer: PointerInfo, handle: Grip | `quick-${Side}` | 'rotate' | LineHandle, chosen: readonly Element[]): Step<RouterState> {
  const one = chosen[0];
  const gesture = handle === 'end-from' || handle === 'end-to' ? one && endDown(pointer, one, handle === 'end-from' ? 'from' : 'to')
    : handle === 'label' ? one && labelDown(pointer, one)
    : handle === 'rotate' ? select.rotateFrom(chosen, pointer.at)
    : handle.startsWith('quick-')
      ? one && connect.fromHandle(pointer, one, handle.slice(6) as Side)
      : select.resizeFrom(handle as Grip, chosen);
  if (!gesture) return { state: s, effects: [] };
  return { state: { ...s, gesture }, effects: [{ kind: 'capture', pointer: pointer.id, isTried: false }] };
}
