// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * How many of a row's items stand in the row, in order, when the row has only so much room: the
 * rest fold under ⋯, whose trigger then takes its own place at the row's end. Pure, so a bar's
 * overflow is tested without a layout engine; the bar measures and hands the numbers in.
 */
export function fitting(widths: readonly number[], room: number, gap: number, trigger: number): number {
  const whole = widths.reduce((sum, width) => sum + width, 0) + gap * Math.max(0, widths.length - 1);
  if (whole <= room) return widths.length;
  let used = trigger;
  let count = 0;
  for (const width of widths) {
    if (used + gap + width > room) break;
    used += gap + width;
    count += 1;
  }
  return count;
}
