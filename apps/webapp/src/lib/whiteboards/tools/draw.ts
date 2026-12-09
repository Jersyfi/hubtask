// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The pens draw a stroke along the pointer's way, smoothed and with Shift straight; the eraser holds
 * the strokes it crosses and takes them off when the press ends (`specification-client.md` §17.1).
 */

import { captureEnd, captureMove, captureStart, straightTo, touches, type Point } from '@hubtask/whiteboard';

import { command, type Effect, type Gesture, type PointerInfo, type Step, type World } from './types.ts';

/**
 * How near a stroke the eraser takes it, in screen pixels: a pointer's reach, as `STILL_REACH`, not a
 * drawn size, so no token. The ring round the pointer draws this reach, so the two never differ.
 */
export const ERASER_REACH = 8;

/** `penDraws`: a pen on a tablet draws whatever tool is chosen (§7). */
export function down(pointer: PointerInfo, world: World, penDraws: boolean): Step<Gesture | undefined> | undefined {
  if (!world.isWritable) return undefined;
  if (world.tool === 'STROKE' || world.tool === 'HIGHLIGHTER' || penDraws) return { state: { kind: 'draw', ...captureStart(pointer.at) }, effects: [] };
  if (world.tool === 'ERASER') return { state: eraseFrom(pointer.at, world), effects: [] };
  return undefined;
}

/** The eraser pressed at a board point: it holds what it touches there. */
export function eraseFrom(at: Point, world: World): Gesture {
  return erased({ kind: 'erase', held: [] }, [at], world);
}

/** The unlocked strokes in view the eraser touches at the points it passed, held besides those it held. */
export function erased(g: Extract<Gesture, { kind: 'erase' }>, points: readonly Point[], world: World): Extract<Gesture, { kind: 'erase' }> {
  const radius = ERASER_REACH / world.view.zoom;
  const held = new Set(g.held);
  const touched = world.shown.filter((e) => e.kind === 'STROKE' && !e.locked && !held.has(e.id) && points.some((at) => touches(e, at, radius))).map((e) => e.id);
  return touched.length > 0 ? { kind: 'erase', held: [...g.held, ...touched] } : g;
}

/** What the press's end does: the held strokes taken off in one command, and how many said. */
export function erasedAtEnd(g: Extract<Gesture, { kind: 'erase' }>): readonly Effect[] {
  if (g.held.length === 0) return [];
  return [command('strokes.erase', { ids: g.held }), { kind: 'announce', code: 'app.whiteboards.erased', params: { count: String(g.held.length) } }];
}

/** The line drawn on to the points passed; with Shift, the straight line from its first point (UC-CNV-01/30). */
export function drawn(g: Extract<Gesture, { kind: 'draw' }>, points: readonly Point[], shift: boolean): Gesture {
  const first = g.points[0];
  const last = points.at(-1);
  if (shift && first && last) {
    const end = straightTo(first, last);
    return { kind: 'draw', points: [first, end], raw: [end], isStraight: true };
  }
  let line = { points: g.points, raw: g.raw };
  for (const at of points) line = captureMove(line, at);
  return { kind: 'draw', ...line };
}

/** The line at the press's end: a straight one as drawn, a freehand one ending where the pointer did. */
export function drawnAtEnd(g: Extract<Gesture, { kind: 'draw' }>): readonly Point[] {
  return g.isStraight ? g.points : captureEnd(g);
}
