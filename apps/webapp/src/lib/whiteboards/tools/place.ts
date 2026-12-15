// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The placing tools: a press puts a note, a shape or words where it lands, or asks a web link's
 * address there; a frame or a table is drawn by dragging, or put at its own size by a press (§2.5,
 * §5.5, L-6). The tool springs back after one use unless it is held (W-3).
 */

import { DEFAULT_SIZE, type Element, type ElementKind } from '@hubtask/whiteboard';

import { STILL_REACH } from './select.ts';
import { command, type Effect, type Gesture, type PointerInfo, type Step, type World } from './types.ts';

const PLACING: ReadonlySet<string> = new Set<ElementKind>(['STICKY', 'SHAPE', 'TEXT', 'FRAME', 'TABLE']);

export function down(pointer: PointerInfo, world: World): Step<Gesture | undefined> | undefined {
  if (!world.isWritable) return undefined;
  // The press keeps the focus where it was: the board, taking it, would take it from the dialog's field.
  if (world.tool === 'LINK') return { state: undefined, effects: [{ kind: 'keep-focus' }, command('link.ask', { at: pointer.at }), command('tool.used', {})] };
  if (!PLACING.has(world.tool)) return undefined;
  if (world.tool === 'FRAME' || world.tool === 'TABLE') {
    const size = { kind: 'size' as const, from: pointer.at, to: pointer.at, startX: pointer.client.x, startY: pointer.client.y };
    return { state: world.tool === 'TABLE' ? { ...size, isTable: true } : size, effects: [] };
  }
  return {
    state: undefined,
    effects: [{ kind: 'keep-focus' }, command('object.put', { kind: world.tool as Element['kind'], at: pointer.at }), command('tool.used', {})],
  };
}

/**
 * A frame's or a table's drag let go: the frame as drawn, at least as large as a handle's reach,
 * the table with the rows and columns its rectangle holds; a press that did not move puts the
 * default frame or table there.
 */
export function sized(g: Extract<Gesture, { kind: 'size' }>, pointer: PointerInfo): readonly Effect[] {
  const moved = Math.hypot(pointer.client.x - g.startX, pointer.client.y - g.startY) > STILL_REACH;
  const left = Math.round(Math.min(g.from.x, pointer.at.x));
  const top = Math.round(Math.min(g.from.y, pointer.at.y));
  const width = Math.round(Math.abs(pointer.at.x - g.from.x));
  const height = Math.round(Math.abs(pointer.at.y - g.from.y));
  if (g.isTable) return [command('table.put', { at: g.from, ...(moved ? { box: { x: left, y: top, width, height } } : {}) }), command('tool.used', {})];
  const least = DEFAULT_SIZE.STICKY.width / 2;
  const drawn = moved ? { box: { x: left, y: top, width: Math.max(least, width), height: Math.max(least, height) } } : {};
  return [command('object.put', { kind: 'FRAME', at: g.from, ...drawn }), command('tool.used', {})];
}
