// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The select tool: a press on an object chooses it (Shift adds or takes it out) and drags the
 * choice; a press on a frame chooses it and moves the board, as a press on the empty board does
 * after clearing the choice. The corner handle sizes the chosen object.
 */

import { align, bounds, snap, type Element, type Point } from '@hubtask/whiteboard';

import { GRID } from '../store/commands.ts';
import { panFrom } from './hand.ts';
import { command, type Effect, type Gesture, type PointerInfo, type Step, type World } from './types.ts';

/** How near another object's edge or centre a moved choice lines up with it, in screen pixels. */
const ALIGN_REACH = 6;
/** The least side a handle sizes an object to, in board units. */
const LEAST_SIDE = 24;

export function down(pointer: PointerInfo, world: World, target: Element | undefined): Step<Gesture | undefined> {
  const { selected } = world;
  if (target && target.kind !== 'FRAME') {
    const effects: Effect[] = [];
    if (pointer.shift) effects.push(command('select.choose', { ids: selected.includes(target.id) ? selected.filter((id) => id !== target.id) : [...selected, target.id] }));
    else if (!selected.includes(target.id)) effects.push(command('select.choose', { ids: [target.id] }));
    // A connector follows the objects it joins: chosen, it is changed from the bar, not dragged.
    const moves = world.isWritable && target.kind !== 'CONNECTOR';
    return {
      state: moves ? { kind: 'move', startX: pointer.at.x, startY: pointer.at.y, anchor: target.id, originX: target.x, originY: target.y, guides: [] } : undefined,
      effects,
    };
  }
  const effects = target && !pointer.shift ? [command('select.choose', { ids: [target.id] })] : !target ? [command('select.set', { ids: [] })] : [];
  return { state: panFrom(pointer, world.view), effects };
}

/**
 * The choice dragged with the pointer: the object under it lands on the grid when the grid is
 * on, otherwise aligned to an edge or centre of an object near it, its guide drawn.
 */
export function moved(g: Extract<Gesture, { kind: 'move' }>, at: Point, world: World): Step<Gesture> {
  const anchor = world.get(g.anchor);
  if (!anchor) return { state: g, effects: [] };
  let x = Math.round(g.originX + at.x - g.startX);
  let y = Math.round(g.originY + at.y - g.startY);
  let { guides } = g;
  if (world.isGridOn) {
    x = snap(x, GRID);
    y = snap(y, GRID);
    guides = [];
  } else {
    const moving = new Set(world.selected);
    const all = world.selected.map((id) => world.get(id)).filter((e): e is Element => !!e && e.kind !== 'CONNECTOR');
    const area = bounds(all);
    if (area) {
      const dx = x - anchor.x;
      const dy = y - anchor.y;
      const aligned = align(
        // design-system-lint-ignore: a box on the board, not a side of the page.
        { left: area.left + dx, top: area.top + dy, right: area.right + dx, bottom: area.bottom + dy },
        world.shown.filter((e) => !moving.has(e.id) && e.kind !== 'FRAME' && e.kind !== 'STROKE'),
        ALIGN_REACH / world.view.zoom,
      );
      x += Math.round(aligned.dx);
      y += Math.round(aligned.dy);
      guides = aligned.guides;
    }
  }
  const effects = x !== anchor.x || y !== anchor.y ? [command('move.by', { ids: world.selected, dx: x - anchor.x, dy: y - anchor.y })] : [];
  return { state: guides === g.guides ? g : { ...g, guides }, effects };
}

export function resizeFrom(e: Element): Gesture {
  return { kind: 'resize', id: e.id, originX: e.x, originY: e.y };
}

/** The object sized to the pointer from its own corner, at least a handle's side, on the grid's step when it is on. */
export function resized(g: Extract<Gesture, { kind: 'resize' }>, at: Point, world: World): readonly Effect[] {
  const w = Math.max(LEAST_SIDE, Math.round(at.x - g.originX));
  const h = Math.max(LEAST_SIDE, Math.round(at.y - g.originY));
  return [command('resize.to', {
    id: g.id,
    width: world.isGridOn ? Math.max(GRID, snap(w, GRID)) : w,
    height: world.isGridOn ? Math.max(GRID, snap(h, GRID)) : h,
  })];
}
