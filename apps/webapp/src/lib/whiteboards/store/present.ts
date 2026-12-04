// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** Presenting's keys and glide as arithmetic (`specification-client.md` §10.3), pure so a test reads them. */

import type { Viewport } from '@hubtask/whiteboard';

/** What a key does while presenting: the frame to show, or the end; undefined, nothing (§11.4). */
export function presentKey(key: string, at: number, count: number): number | 'end' | undefined {
  if (key === 'Escape') return 'end';
  if (key === 'ArrowRight' || key === ' ' || key === 'PageDown') return Math.min(count - 1, at + 1);
  if (key === 'ArrowLeft' || key === 'PageUp') return Math.max(0, at - 1);
  if (key === 'Home') return 0;
  if (key === 'End') return count - 1;
  return undefined;
}

/** A view between two, at `p` from 0 to 1. */
export function between(from: Viewport, to: Viewport, p: number): Viewport {
  const at = (a: number, b: number) => a + (b - a) * p;
  return { ...to, x: at(from.x, to.x), y: at(from.y, to.y), zoom: at(from.zoom, to.zoom) };
}
