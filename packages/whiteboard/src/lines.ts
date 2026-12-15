// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * How a line's style is drawn at the width it is drawn: the board, the export and every picture of
 * a board ask here, so they cannot draw a line two ways.
 */

import { lineLook, type Element } from './scene.ts';

const n1 = (value: number) => Math.round(value * 10) / 10;

/**
 * A line's dashes at its drawn width, undefined for a solid one. Ratios of the width, so a gap
 * stays open at every width and zoom: a dot is an empty dash with a round cap, one dot every
 * three widths; a dash is four widths with three between as seen - on a stroke, whose caps are
 * round, a cap adds half a width at each end, so the dash is drawn a width shorter. A marker is
 * solid (`lineLook`).
 */
export function dashOf(e: Pick<Element, 'kind' | 'pen' | 'stroke_width' | 'stroke_style'>, width: number): { dasharray: string; linecap: 'round' | 'butt' } | undefined {
  const { style } = lineLook(e);
  if (style === 'DOTTED') return { dasharray: `0 ${n1(3 * width)}`, linecap: 'round' };
  if (style !== 'DASHED') return undefined;
  return e.kind === 'STROKE'
    ? { dasharray: `${n1(3 * width)} ${n1(4 * width)}`, linecap: 'round' }
    : { dasharray: `${n1(4 * width)} ${n1(3 * width)}`, linecap: 'butt' };
}
