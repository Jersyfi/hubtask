// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A line as the pointer draws it (`specification-client.md` §17.1): smoothed while drawing, each
 * point the mean of the last three the pointer gave, and ended where the pointer was let go; with
 * Shift, straight from the stroke's first point in steps of 15°.
 */

import type { Point } from './geometry.ts';

/** How many of the pointer's last points one drawn point is the mean of. */
const SMOOTHED_OVER = 3;
/** The step a straight line's angle is rounded to, in degrees. */
const ANGLE_STEP = 15;

/** The pointer's own points and the line drawn from them. */
export interface Capture { raw: readonly Point[]; points: readonly Point[] }

export function captureStart(at: Point): Capture {
  return { raw: [at], points: [at] };
}

export function captureMove(c: Capture, at: Point): Capture {
  const raw = [...c.raw.slice(1 - SMOOTHED_OVER), at];
  const mean = { x: raw.reduce((sum, p) => sum + p.x, 0) / raw.length, y: raw.reduce((sum, p) => sum + p.y, 0) / raw.length };
  return { raw, points: [...c.points, mean] };
}

/** The line at the press's end: the smoothed points, then the pointer's last one. */
export function captureEnd(c: Capture): Point[] {
  const last = c.raw.at(-1);
  const end = c.points.at(-1);
  return last && end && (last.x !== end.x || last.y !== end.y) ? [...c.points, last] : [...c.points];
}

/** The point at `at`'s distance from `start`, its angle rounded to the step. */
export function straightTo(start: Point, at: Point): Point {
  const length = Math.hypot(at.x - start.x, at.y - start.y);
  const step = (ANGLE_STEP * Math.PI) / 180;
  const angle = Math.round(Math.atan2(at.y - start.y, at.x - start.x) / step) * step;
  return { x: start.x + length * Math.cos(angle), y: start.y + length * Math.sin(angle) };
}
