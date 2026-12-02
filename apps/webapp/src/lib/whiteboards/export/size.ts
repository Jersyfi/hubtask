// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * How large a PNG or a PDF's page can be drawn (`specification-client.md` §9.3): a canvas past
 * these is refused by the engine and the picture comes out empty. The bounds are Chromium's, as
 * measured: a side of at most 65,535 pixels and at most 16,384 × 16,384 pixels in all. An SVG is
 * not drawn on a canvas and knows no such bound.
 */

export const CANVAS_SIDE = 65_535;
export const CANVAS_AREA = 16_384 * 16_384;

/** A picture's size in the board's units, its margin included. */
export interface Size { width: number; height: number }

/** Whether every picture can be drawn at the scale, each at its size rounded up as `toSvg` sizes it. */
export function isDrawable(sizes: readonly Size[], scale: number): boolean {
  return sizes.every(({ width, height }) => {
    const w = Math.ceil(width * scale);
    const h = Math.ceil(height * scale);
    return w <= CANVAS_SIDE && h <= CANVAS_SIDE && w * h <= CANVAS_AREA;
  });
}

/** The largest scale below the one chosen at which every picture can be drawn; none where none can. */
export function smallerScale(sizes: readonly Size[], scale: number, scales: readonly number[] = [1, 2, 4]): number | undefined {
  return [...scales].filter((each) => each < scale).sort((a, b) => b - a).find((each) => isDrawable(sizes, each));
}
