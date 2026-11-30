// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Drawing a line (`specification-client.md` §2.5, §5.8, §6.5): with the line tool from the object
 * pressed or from the empty board, or from one of a chosen object's quick handles, to the object
 * the pointer is let go on - ringed within 24 screen px, its side set within 12 - or to a free
 * end. A quick handle's drag let go on the empty board asks what to put there.
 */

import type { Element } from '@hubtask/whiteboard';

import { HANDLE_SIDE, targetAt } from './ends.ts';
import { command, type Effect, type Gesture, type PointerInfo, type Side, type Step, type World } from './types.ts';

type ConnectGesture = Extract<Gesture, { kind: 'connect' }>;

/** With the line tool, a press starts a line: attached to the object pressed, or free on the empty board. */
export function down(pointer: PointerInfo, world: World, target: Element | undefined): Step<Gesture | undefined> | undefined {
  if (!world.isWritable || world.tool !== 'CONNECTOR') return undefined;
  const from = target && target.kind !== 'CONNECTOR' && target.kind !== 'STROKE' && !(target.kind === 'FRAME') ? target : undefined;
  if (from?.locked) return { state: undefined, effects: [command('locked.refused', {})] };
  return { state: { kind: 'connect', from: from?.id, fromAt: pointer.at, endX: pointer.at.x, endY: pointer.at.y, startX: pointer.client.x, startY: pointer.client.y }, effects: [] };
}

export function fromHandle(pointer: PointerInfo, from: Element, side: Side): Gesture {
  return { kind: 'connect', from: from.id, fromAt: pointer.at, endX: pointer.at.x, endY: pointer.at.y, byHandle: true, side, startX: pointer.client.x, startY: pointer.client.y };
}

/** The line's end follows the pointer, and what it would attach to with it. */
export function moved(g: ConnectGesture, pointer: PointerInfo, world: World): ConnectGesture {
  const found = targetAt(world, pointer.at, pointer.ctrl, g.from ? [g.from] : []);
  return { ...g, endX: pointer.at.x, endY: pointer.at.y, target: found.target, toSide: found.side, isLocked: found.isLocked };
}

/**
 * Let go: a quick handle pressed and let go where it was puts the neighbour on its side; on an
 * object the line attaches there; on the empty board a quick handle's line asks what to put there,
 * the tool's keeps a free end. A press of the tool that never moved draws nothing. The tool is used
 * once whatever it met.
 */
export function up(g: ConnectGesture, pointer: PointerInfo, still: boolean): readonly Effect[] {
  if (g.side && still) return [command('neighbour.put', { of: g.from ?? '', side: g.side })];
  const used = g.byHandle ? [] : [command('tool.used', {})];
  if (still) return used;
  if (g.isLocked) return [command('locked.refused', {}), ...used];
  const fromSide = g.side ? HANDLE_SIDE[g.side] : null;
  const at = { x: g.endX, y: g.endY };
  if (!g.target && g.byHandle && g.from && fromSide) return [command('drop.menu', { from: g.from, fromSide, at, client: pointer.client })];
  const line = command('connector.add', { from: g.from ?? null, fromSide, fromAt: g.fromAt, to: g.target ?? null, toSide: g.toSide ?? null, toAt: at, announce: !!g.byHandle });
  return [line, ...used];
}
