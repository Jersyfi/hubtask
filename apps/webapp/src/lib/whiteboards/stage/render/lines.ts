// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * How wide the board draws a line and how it dashes it: a stroke at its pen's width, every other
 * line at its `layout.line.*` token, dashed by the package's `dashOf`, which the export asks too.
 */

import { tokenLength } from '@hubtask/design-system/components';
import { dashOf, lineLook, strokeWidthOf, type Element, type StrokeWidth } from '@hubtask/whiteboard';

let read: Readonly<Record<StrokeWidth, number>> | undefined;

/** The three widths of a line in board units (`layout.line.*`), read from the page's tokens once they are there. */
export function lineWidths(): Readonly<Record<StrokeWidth, number>> {
  if (read) return read;
  const widths = { THIN: tokenLength('--layout-line-thin'), MEDIUM: tokenLength('--layout-line-medium'), THICK: tokenLength('--layout-line-thick') };
  if (widths.MEDIUM > 0) read = widths;
  return widths;
}

/** An object's line's dashes as the board draws them; undefined for a solid line. */
export function dashedOf(e: Element): ReturnType<typeof dashOf> {
  return dashOf(e, e.kind === 'STROKE' ? strokeWidthOf(e) : lineWidths()[lineLook(e).width]);
}
