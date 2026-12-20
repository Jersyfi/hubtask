// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** The hand: the board moves under a pointer held down, and with the wheel. */

import { zoomAt, type Point, type Viewport } from '@hubtask/whiteboard';

import type { Gesture, PointerInfo } from './types.ts';

/** The step one notch of the wheel zooms by, with Ctrl or ⌘ held. */
const WHEEL_ZOOM = 1.1;

export function panFrom(pointer: Pick<PointerInfo, 'client'>, view: Viewport): Extract<Gesture, { kind: 'pan' }> {
  return { kind: 'pan', startX: pointer.client.x, startY: pointer.client.y, viewX: view.x, viewY: view.y };
}

/** The view while panning: moved by the pointer's way since the press, divided by the zoom. */
export function panned(g: Extract<Gesture, { kind: 'pan' }>, pointer: PointerInfo, view: Viewport): Viewport {
  return { ...view, x: g.viewX - (pointer.client.x - g.startX) / view.zoom, y: g.viewY - (pointer.client.y - g.startY) / view.zoom };
}

/** The view after a turn of the wheel at a screen point: zoomed there with Ctrl or ⌘, else moved. */
export function wheeled(view: Viewport, screen: Point, wheel: { deltaX: number; deltaY: number; zooms: boolean }): Viewport {
  if (wheel.zooms) return zoomAt(view, screen, wheel.deltaY < 0 ? WHEEL_ZOOM : 1 / WHEEL_ZOOM);
  return { ...view, x: view.x + wheel.deltaX / view.zoom, y: view.y + wheel.deltaY / view.zoom };
}
