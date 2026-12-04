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

/**
 * Whether a key that is not presenting's own reaches anything while presenting: Tab and a press on
 * the counter's own buttons, a modifier alone and the browser's function keys; never the board's keys.
 */
export function passesWhilePresenting(key: string, isOnTheBar: boolean): boolean {
  if (key === 'Tab' || key === 'Shift' || key === 'Control' || key === 'Alt' || key === 'Meta') return true;
  if (/^F\d{1,2}$/u.test(key)) return true;
  return isOnTheBar && key === 'Enter';
}

/** Where presenting stands once the frames changed: the same place, the last frame where it was past the end, or the end where no frame is left. */
export function placeAfter(at: number, count: number): number | 'end' {
  if (count === 0) return 'end';
  return Math.min(at, count - 1);
}

/**
 * Where presenting stands once the frames changed (`ids`, in the order shown): the frame shown keeps
 * being shown at its new place, and only where it is gone does the frame in its place show.
 */
export function placeKept(at: number, shown: string | undefined, ids: readonly string[]): { at: number; isNew: boolean } | 'end' {
  const still = shown === undefined ? -1 : ids.indexOf(shown);
  if (still >= 0) return { at: still, isNew: false };
  const place = placeAfter(at, ids.length);
  return place === 'end' ? 'end' : { at: place, isNew: true };
}

/** A view between two, at `p` from 0 to 1. */
export function between(from: Viewport, to: Viewport, p: number): Viewport {
  const at = (a: number, b: number) => a + (b - a) * p;
  return { ...to, x: at(from.x, to.x), y: at(from.y, to.y), zoom: at(from.zoom, to.zoom) };
}
