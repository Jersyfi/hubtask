// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Which tool a pointer event goes to (`specification-client.md` §2.5): a second finger down at
 * once is a two-finger tap, which undoes when both lift still; the hand and the held space bar
 * move the board; a pen on a tablet draws with select or the hand; otherwise the tools are asked
 * in turn - connector, pens and eraser, comment, the placing tools - and select takes what none
 * of them takes.
 */

import type { Element, Point } from '@hubtask/whiteboard';

import * as comment from './comment.ts';
import * as connect from './connect.ts';
import * as draw from './draw.ts';
import { panFrom, panned } from './hand.ts';
import * as place from './place.ts';
import * as select from './select.ts';
import { command, type Effect, type Gesture, type PointerInfo, type Step, type World } from './types.ts';

/** Two touches that lift within this way and time of their press are a tap. */
const TAP_REACH = 12;
const TAP_TIME = 400;

export interface RouterState {
  gesture: Gesture | undefined;
  /** The touches down, where and when each was pressed. */
  touches: ReadonlyMap<number, { x: number; y: number; at: number }>;
  twoFinger: boolean;
}

export const IDLE: RouterState = { gesture: undefined, touches: new Map(), twoFinger: false };

export function pointerDown(s: RouterState, pointer: PointerInfo, world: World): Step<RouterState> {
  let { touches } = s;
  if (pointer.type === 'touch') {
    touches = new Map(touches).set(pointer.id, { x: pointer.client.x, y: pointer.client.y, at: pointer.time });
    if (touches.size === 2) return { state: { gesture: undefined, touches, twoFinger: true }, effects: [] };
  }
  const target = world.hitAt(pointer.at);
  // A pointer that has already ended cannot be captured; the gesture goes on without it.
  const capture: Effect = { kind: 'capture', pointer: pointer.id, isTried: true };
  const penDraws = pointer.type === 'pen' && (world.tool === 'select' || world.tool === 'HAND');
  const step: Step<Gesture | undefined> = (world.tool === 'HAND' && !penDraws) || world.spaceHeld
    ? { state: panFrom(pointer, world.view), effects: [] }
    : connect.down(pointer, world, target)
      ?? draw.down(pointer, world, penDraws)
      ?? comment.down(pointer, world, target)
      ?? place.down(pointer, world)
      ?? select.down(pointer, world, target);
  return { state: { ...s, touches, gesture: step.state }, effects: [capture, ...step.effects] };
}

export function pointerMove(s: RouterState, pointer: PointerInfo, world: World): Step<RouterState> {
  const g = s.gesture;
  if (!g) return { state: s, effects: [] };
  const at: Point = pointer.at;
  switch (g.kind) {
    case 'pan':
      return { state: s, effects: [{ kind: 'view', view: panned(g, pointer, world.view) }] };
    case 'move': {
      const step = select.moved(g, at, world);
      return { state: step.state === g ? s : { ...s, gesture: step.state }, effects: step.effects };
    }
    case 'resize':
      return { state: s, effects: select.resized(g, at, world) };
    case 'draw':
      return { state: { ...s, gesture: draw.drawn(g, at) }, effects: [] };
    case 'erase':
      return { state: s, effects: draw.erase(at, world) };
    case 'connect':
      return { state: { ...s, gesture: { ...g, endX: at.x, endY: at.y } }, effects: [] };
  }
}

export function pointerUp(s: RouterState, pointer: PointerInfo, world: World): Step<RouterState> {
  const touch = s.touches.get(pointer.id);
  const touches = new Map(s.touches);
  touches.delete(pointer.id);
  if (s.twoFinger) {
    const still = !!touch && Math.hypot(pointer.client.x - touch.x, pointer.client.y - touch.y) < TAP_REACH && pointer.time - touch.at < TAP_TIME;
    if (touches.size > 0) return { state: { ...s, touches }, effects: [] };
    return { state: { ...s, touches, twoFinger: false }, effects: still && world.isWritable ? [command('history.undo', {})] : [] };
  }
  const g = s.gesture;
  const effects: Effect[] = [{ kind: 'release', pointer: pointer.id, isTried: true }];
  if (g?.kind === 'draw') effects.push(command('strokes.add', { points: g.points }));
  else if (g?.kind === 'connect') effects.push(...connect.up(g, world.hitAt(pointer.at)));
  return { state: { ...s, touches, gesture: undefined }, effects };
}

/** A press on one of the chosen object's handles: the corner sizes it, an edge's dot draws a connector. */
export function handleDown(s: RouterState, pointer: PointerInfo, handle: 'connect' | 'resize', e: Element): Step<RouterState> {
  const gesture = handle === 'connect' ? connect.fromHandle(pointer, e) : select.resizeFrom(e);
  return { state: { ...s, gesture }, effects: [{ kind: 'capture', pointer: pointer.id, isTried: false }] };
}
