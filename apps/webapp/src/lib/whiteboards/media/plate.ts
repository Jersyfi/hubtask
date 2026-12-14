// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The plate behind a picture that would vanish (D-76, UC-CNV-08 check 9): a picture with
 * see-through areas whose drawn pixels, averaged, stand under 3:1 against the board a person sees
 * stands, for that person, on a plate in the other light. Pure, so the rule has a test without a
 * browser; `plates.svelte.ts` reads the pixels.
 */

import { HARD_BELOW, luminanceOfHex, paintedLuminance, ratioOf } from '../../workspace/branding.ts';

/** What the rule needs of a picture: the luminance of what it paints, and whether any of it is see-through. */
export interface Sample {
  readonly luminance: number;
  readonly isSeeThrough: boolean;
}

/** What a picture stands on in each light, as `#rrggbb`. */
export interface Bases {
  readonly light: string;
  readonly dark: string;
}

/** Whether a picture stands on a plate in each light. */
export interface Plates {
  readonly light: boolean;
  readonly dark: boolean;
}

/** The uploads that can have a see-through area; a JPEG has none and is never read (FC-3). */
export const SEE_THROUGH_TYPES: ReadonlySet<string> = new Set(['image/png', 'image/gif', 'image/webp', 'image/svg+xml']);

const OPAQUE = 255;

/** A picture's RGBA pixels as the rule reads them; undefined for a picture that paints nothing. */
export function sampleOf(pixels: ArrayLike<number>): Sample | undefined {
  const luminance = paintedLuminance(pixels);
  if (luminance === undefined) return undefined;
  let isSeeThrough = false;
  for (let at = 3; at < pixels.length; at += 4) {
    if ((pixels[at] ?? 0) < OPAQUE) {
      isSeeThrough = true;
      break;
    }
  }
  return { luminance, isSeeThrough };
}

/** Whether a picture needs a plate on a base: see-through, and under 3:1 against it. */
export function needsPlate(sample: Sample, baseHex: string): boolean {
  const base = luminanceOfHex(baseHex);
  if (base === undefined || !sample.isSeeThrough) return false;
  return ratioOf(sample.luminance, base) < HARD_BELOW;
}

/** Whether a picture needs a plate on each light's base; none for a picture not read. */
export function platesOf(sample: Sample | undefined, bases: Bases): Plates {
  if (!sample) return { light: false, dark: false };
  return { light: needsPlate(sample, bases.light), dark: needsPlate(sample, bases.dark) };
}
