// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** What the board store's commands build before they write it: pure, so a test reads it without a screen. */

import { DEFAULT_SIZE, elementId, snap, type Box, type Element, type ElementKind, type Point, type Shape, type Viewport } from '@hubtask/whiteboard';

/** The step objects land on while the grid is on, in board units. */
export const GRID = 20;

/**
 * A new object of a kind centred at a board point, at its kind's size: a note amber and empty, a
 * shape of the shape chosen, a frame named; on the grid's step when the grid is on.
 */
export function placed(
  kind: ElementKind, at: Point, how: { shape: Shape; isGridOn: boolean; frameName: string }, extra: Partial<Element> = {}, id = elementId(),
): Element {
  const size = DEFAULT_SIZE[kind];
  const left = Math.round(at.x - size.width / 2);
  const top = Math.round(at.y - size.height / 2);
  return {
    id, kind, x: how.isGridOn ? snap(left, GRID) : left, y: how.isGridOn ? snap(top, GRID) : top, ...size,
    ...(kind === 'STICKY' ? { color_token: 'amber', text: '' } : {}),
    ...(kind === 'SHAPE' ? { shape: how.shape, text: '' } : {}),
    ...(kind === 'TEXT' ? { text: '' } : {}),
    ...(kind === 'FRAME' ? { text: how.frameName } : {}),
    ...extra,
  };
}

/** The gap a placed thing keeps from what it would stand on, in board units. */
export const PLACE_GAP = 24;
/** How often a placed thing steps aside before it stays where the last step put it. */
const PLACE_STEPS = 50;

/**
 * Where a thing put without a press lands (`specification-client.md` §8.1): at the last board
 * point the person pressed or hovered while it lies in view, else at the view's centre.
 */
export function landingPoint(view: Viewport, last: Point | undefined): Point {
  const w = view.width / view.zoom;
  const h = view.height / view.zoom;
  if (last && last.x >= view.x && last.x <= view.x + w && last.y >= view.y && last.y <= view.y + h) return last;
  return { x: view.x + w / 2, y: view.y + h / 2 };
}

const overlaps = (a: Box, b: Box) => a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;

/**
 * How far a box moves to the right so that it stands on none of the others (§5.6's collision
 * rule): each step its own width and the gap, at most fifty, then it stays where the last put it.
 */
export function clearOf(placing: Box, others: readonly Box[]): number {
  const step = placing.right - placing.left + PLACE_GAP;
  let dx = 0;
  for (let i = 0; i < PLACE_STEPS; i += 1) {
    const moved = { ...placing, left: placing.left + dx, right: placing.right + dx };
    if (!others.some((other) => overlaps(moved, other))) return dx;
    dx += step;
  }
  return dx;
}
