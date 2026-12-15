// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The faces an exported picture carries (`specification-client.md` §4.6): the board's family,
 * Latin and Latin Extended, upright and italic, as `data:` addresses the bundler writes into this
 * module, which the export loads on first use only - the page's policy allows no font fetched at
 * run time from inside a picture, and a picture opened elsewhere has no page to fetch from.
 */

import latinItalic from '@hubtask/design-system/fonts/ibm-plex-sans-latin-wght-italic.woff2?inline';
import latin from '@hubtask/design-system/fonts/ibm-plex-sans-latin-wght-normal.woff2?inline';
import latinExtItalic from '@hubtask/design-system/fonts/ibm-plex-sans-latin-ext-wght-italic.woff2?inline';
import latinExt from '@hubtask/design-system/fonts/ibm-plex-sans-latin-ext-wght-normal.woff2?inline';

/** The family the board's words are measured in, the first of `--font-ui`. */
export const FAMILY = 'IBM Plex Sans';

/** The ranges of the two subsets, as the design system's stylesheet declares them. */
const LATIN = 'U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD';
const LATIN_EXT = 'U+0100-02BA,U+02BD-02C5,U+02C7-02CC,U+02CE-02D7,U+02DD-02FF,U+0304,U+0308,U+0329,U+1D00-1DBF,U+1E00-1E9F,U+1EF2-1EFF,U+2020,U+20A0-20AB,U+20AD-20C0,U+2113,U+2C60-2C7F,U+A720-A7FF';

const face = (source: string, style: 'normal' | 'italic', range: string) =>
  `@font-face{font-family:'${FAMILY}';font-style:${style};font-weight:100 700;src:url(${source}) format('woff2');unicode-range:${range}}`;

/** The rules for the faces a picture uses: the italic ones only where a run is italic. */
export function facesFor({ isItalic }: { isItalic: boolean }): string {
  return [
    face(latin, 'normal', LATIN), face(latinExt, 'normal', LATIN_EXT),
    ...(isItalic ? [face(latinItalic, 'italic', LATIN), face(latinExtItalic, 'italic', LATIN_EXT)] : []),
  ].join('');
}
