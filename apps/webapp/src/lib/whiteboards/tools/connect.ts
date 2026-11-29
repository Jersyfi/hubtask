// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Drawing a connector: with the connector tool from the object pressed, or from one of a chosen
 * object's edge handles (W-4), to the object the pointer is let go on.
 */

import type { Element } from '@hubtask/whiteboard';

import { command, type Effect, type Gesture, type PointerInfo, type Step, type World } from './types.ts';

export function down(pointer: PointerInfo, world: World, target: Element | undefined): Step<Gesture | undefined> | undefined {
  if (!world.isWritable || world.tool !== 'CONNECTOR' || !target || target.kind === 'CONNECTOR') return undefined;
  return { state: { kind: 'connect', from: target.id, endX: pointer.at.x, endY: pointer.at.y }, effects: [] };
}

export function fromHandle(pointer: PointerInfo, from: Element): Gesture {
  return { kind: 'connect', from: from.id, endX: pointer.at.x, endY: pointer.at.y, byHandle: true };
}

/**
 * Let go on `target`: a connector to it where it is another object than the start. The tool is
 * used once whatever it met; a handle's drag says that it connected.
 */
export function up(g: Extract<Gesture, { kind: 'connect' }>, target: Element | undefined): readonly Effect[] {
  const meets = !!target && target.kind !== 'CONNECTOR' && target.id !== g.from;
  const added = meets ? [command('connector.add', { from: g.from, to: target.id, announce: !!g.byHandle })] : [];
  return g.byHandle ? added : [...added, command('tool.used', {})];
}
