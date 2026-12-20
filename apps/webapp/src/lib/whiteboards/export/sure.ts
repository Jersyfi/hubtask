// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The choice an export is made with, and the one the device keeps (`specification-client.md` §9.3).
 * Pure: the export pane asks.
 */

import type { Choice, Format, What } from './exports.ts';

/**
 * Made: the part as chosen, or the whole board where it has gone; the format as chosen, or a
 * picture where it cannot be made now (a version looked at). Kept: the person's own choice - a
 * fallback forced by the moment is never what they chose for next time.
 */
export function sureChoice(
  choice: Choice, partsUnavailable: Readonly<Record<What, string | undefined>>, formatsUnavailable: Readonly<Partial<Record<Format, string>>>,
): { made: Choice; kept: Choice } {
  const part = partsUnavailable[choice.what] ? { ...choice, what: 'board' as const } : choice;
  return { made: formatsUnavailable[part.format] ? { ...part, format: 'png' } : part, kept: choice };
}
