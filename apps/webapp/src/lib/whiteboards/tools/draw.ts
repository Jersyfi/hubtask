// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** The pens draw a stroke along the pointer's way; the eraser takes off the strokes it touches. */

import { touches, type Point } from '@hubtask/whiteboard';

import { command, type Effect, type Gesture, type PointerInfo, type Step, type World } from './types.ts';

/** How near a stroke the eraser takes it, in screen pixels. */
const ERASER_REACH = 8;

/** `penDraws`: a pen on a tablet draws whatever tool is chosen (§7). */
export function down(pointer: PointerInfo, world: World, penDraws: boolean): Step<Gesture | undefined> | undefined {
  if (!world.isWritable) return undefined;
  if (world.tool === 'STROKE' || world.tool === 'HIGHLIGHTER' || penDraws) return { state: { kind: 'draw', points: [pointer.at] }, effects: [] };
  if (world.tool === 'ERASER') return { state: { kind: 'erase' }, effects: erase(pointer.at, world) };
  return undefined;
}

/** The unlocked strokes in view the eraser touches at a board point. */
export function erase(at: Point, world: World): readonly Effect[] {
  const gone = world.shown.filter((e) => e.kind === 'STROKE' && !e.locked && touches(e, at, ERASER_REACH / world.view.zoom)).map((e) => e.id);
  return gone.length > 0 ? [command('strokes.erase', { ids: gone })] : [];
}

export function drawn(g: Extract<Gesture, { kind: 'draw' }>, at: Point): Gesture {
  return { kind: 'draw', points: [...g.points, at] };
}
