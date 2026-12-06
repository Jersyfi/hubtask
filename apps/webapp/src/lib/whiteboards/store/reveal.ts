// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The view that shows an object in the room the islands leave (WCAG 2.4.11, `specification-client.md`
 * §13): when the focus or the choice moves to an object under an island, the bar's band, an open pane or the
 * dock, the board moves the least way that puts its box inside the room. Pure, so the rule is
 * tested without a screen.
 */

import { FIT_MARGIN, fit, type Box, type Viewport } from '@hubtask/whiteboard';

/** The view moved so the board box lies in the room (stage pixels), or `undefined` where it does already. */
export function revealed(view: Viewport, box: Box, room: Box): Viewport | undefined {
  const z = view.zoom;
  const left = (box.left - view.x) * z;
  const right = (box.right - view.x) * z;
  const top = (box.top - view.y) * z;
  const bottom = (box.bottom - view.y) * z;
  // A box wider or taller than the room shows its start, where its words begin.
  const along = (start: number, end: number, from: number, to: number) =>
    end - start > to - from || start < from ? start - from : end > to ? end - to : 0;
  const dx = along(left, right, room.left, room.right);
  const dy = along(top, bottom, room.top, room.bottom);
  if (dx === 0 && dy === 0) return undefined;
  return { ...view, x: view.x + dx / z, y: view.y + dy / z };
}

/** The view that shows a board box whole and centred in the room (stage pixels), as `fit` shows it in the whole stage. */
export function fitInRoom(view: Viewport, area: Box, room: Box, margin = FIT_MARGIN): Viewport {
  const inner = fit({ ...view, width: Math.max(1, room.right - room.left), height: Math.max(1, room.bottom - room.top) }, area, margin);
  return { ...view, zoom: inner.zoom, x: inner.x - room.left / inner.zoom, y: inner.y - room.top / inner.zoom };
}

/**
 * The view that shows what a board opens with or what an import brought: whole and centred in the
 * room, never larger than its own size. Beside a pane it stands in the room the pane leaves however
 * small that makes it, never under the pane; a sheet from the foot keeps the room above it. The
 * margin shrinks with a low room, which two full margins would leave no height.
 */
export function fitShown(view: Viewport, area: Box, room: Box): Viewport {
  const marginOf = (box: Box) => Math.min(FIT_MARGIN, Math.min(box.right - box.left, box.bottom - box.top) / 4);
  const fitted = fitInRoom(view, area, room, marginOf(room));
  if (fitted.zoom <= 1) return fitted;
  // At its own size, its middle at the room's middle.
  return { ...view, zoom: 1, x: (area.left + area.right) / 2 - (room.left + room.right) / 2, y: (area.top + area.bottom) / 2 - (room.top + room.bottom) / 2 };
}
