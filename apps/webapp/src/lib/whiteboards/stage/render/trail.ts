// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The presenter's pointer trail as it is drawn (§10.5): a solid line from old to new, thin where
 * old, wide where new, and a point where the pointer is; under reduced motion the point alone. Age
 * is shown by width, not by fading: a faded label colour turns grey on the dark canvas (D-26).
 */

export interface TrailSegment { x1: number; y1: number; x2: number; y2: number; width: number }

export interface TrailDrawing {
  /** How many positions the trail holds. */
  count: number;
  segments: TrailSegment[];
  /** The newest position, drawn as a point of radius `wide`. */
  point?: { x: number; y: number; r: number };
}

/**
 * `points`: x and y pairs, oldest first. `wide` and `narrow`: the newest and the oldest segment's
 * width in screen pixels, divided by `zoom` so the trail keeps its size on the screen.
 */
export function trailDrawing(points: readonly number[], zoom: number, wide: number, narrow: number, isStill: boolean): TrailDrawing {
  const pairs = Array.from({ length: points.length / 2 }, (_, i) => ({ x: points[2 * i] ?? 0, y: points[2 * i + 1] ?? 0 }));
  const segments: TrailSegment[] = [];
  if (!isStill) {
    for (let i = 0; i + 1 < pairs.length; i += 1) {
      const [from, to] = [pairs[i], pairs[i + 1]];
      if (!from || !to) continue;
      const fresh = pairs.length > 2 ? i / (pairs.length - 2) : 1;
      segments.push({ x1: from.x, y1: from.y, x2: to.x, y2: to.y, width: (narrow + (wide - narrow) * fresh) / zoom });
    }
  }
  const last = pairs[pairs.length - 1];
  return { count: pairs.length, segments, ...(last ? { point: { x: last.x, y: last.y, r: wide / zoom } } : {}) };
}
