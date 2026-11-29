// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The placing tools: a press puts a note, a shape, words or a frame where it lands, or asks a web
 * link's address there, and the tool springs back after one use unless it is held (W-3).
 */

import type { Element, ElementKind } from '@hubtask/whiteboard';

import { command, type Gesture, type PointerInfo, type Step, type World } from './types.ts';

const PLACING: ReadonlySet<string> = new Set<ElementKind>(['STICKY', 'SHAPE', 'TEXT', 'FRAME']);

export function down(pointer: PointerInfo, world: World): Step<Gesture | undefined> | undefined {
  if (!world.isWritable) return undefined;
  if (world.tool === 'LINK') return { state: undefined, effects: [command('link.ask', { at: pointer.at }), command('tool.used', {})] };
  if (!PLACING.has(world.tool)) return undefined;
  return {
    state: undefined,
    effects: [{ kind: 'keep-focus' }, command('object.put', { kind: world.tool as Element['kind'], at: pointer.at }), command('tool.used', {})],
  };
}
