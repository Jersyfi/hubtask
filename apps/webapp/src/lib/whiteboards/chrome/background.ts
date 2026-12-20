// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The words and swatches of a board's background (UC-CNV-01/32 and 36): the menu row's value and
 * the panel name the same colour and pattern.
 */

import type { SwatchColour } from '@hubtask/design-system/components';
import type { Background, BackgroundColor } from '@hubtask/whiteboard';

export const BACKGROUND_LABELS: Record<Background, string> = {
  DOTS: 'app.whiteboards.background_dots', LINES: 'app.whiteboards.background_lines', NONE: 'app.whiteboards.background_none',
};

export const COLOUR_LABELS: Record<BackgroundColor, string> = {
  DEFAULT: 'app.whiteboards.colour_default', AMBER: 'app.colour.amber', BLUE: 'app.colour.blue', GREEN: 'app.colour.green', VIOLET: 'app.colour.violet',
};

/** The swatch each colour draws under `look="board"`: Default the canvas, the four their label's board paper. */
export const COLOUR_SWATCHES: Record<BackgroundColor, SwatchColour> = {
  DEFAULT: 'canvas', AMBER: 'amber', BLUE: 'blue', GREEN: 'green', VIOLET: 'violet',
};
