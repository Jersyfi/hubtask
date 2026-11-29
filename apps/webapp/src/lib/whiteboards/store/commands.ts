// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** What the board store's commands build before they write it: pure, so a test reads it without a screen. */

import { DEFAULT_SIZE, elementId, snap, type Element, type ElementKind, type Point, type Shape } from '@hubtask/whiteboard';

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
