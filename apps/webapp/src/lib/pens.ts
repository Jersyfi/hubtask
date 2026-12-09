// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What each pen of a board draws with, a preference of this device (UC-CNV-01/28): the pen's
 * colour, width and style, the marker's colour and width. A marker has no style. Snap to the grid
 * is this device's too (UC-CNV-01/33).
 */

import { labelTokens, type LabelToken } from '@hubtask/design-system';
import type { StrokeStyle, StrokeWidth } from '@hubtask/whiteboard';

export const PENS_KEY = 'hubtask.board.pens';
export const SNAP_KEY = 'hubtask.board.snap';

/** Whether placing, moving and sizing snap to the grid on this device: on only where it was kept on. */
export function snapOf(raw: string | null | undefined): boolean {
  return raw === 'true';
}

/** Ink, a line's own colour, or one of the ten labels. */
export type PenColour = LabelToken | 'ink';

export interface PenChoice {
  readonly color: PenColour;
  readonly width: StrokeWidth;
  readonly style: StrokeStyle;
}

export type MarkerChoice = Omit<PenChoice, 'style'>;

export interface Pens {
  readonly PEN: PenChoice;
  readonly HIGHLIGHTER: MarkerChoice;
}

export const PEN_DEFAULTS: Pens = { PEN: { color: 'ink', width: 'MEDIUM', style: 'SOLID' }, HIGHLIGHTER: { color: 'amber', width: 'MEDIUM' } };

/** The pens as this device kept them; a member it cannot read falls back to its default alone. */
export function pensOf(raw: string | null | undefined): Pens {
  let kept: unknown;
  try {
    kept = JSON.parse(raw ?? 'null');
  } catch {
    return PEN_DEFAULTS;
  }
  const pen = memberOf(kept, 'PEN');
  const marker = memberOf(kept, 'HIGHLIGHTER');
  return {
    PEN: { color: colourOf(pen.color, PEN_DEFAULTS.PEN.color), width: widthOf(pen.width, PEN_DEFAULTS.PEN.width), style: styleOf(pen.style) },
    HIGHLIGHTER: { color: colourOf(marker.color, PEN_DEFAULTS.HIGHLIGHTER.color), width: widthOf(marker.width, PEN_DEFAULTS.HIGHLIGHTER.width) },
  };
}

const WIDTHS: readonly StrokeWidth[] = ['THIN', 'MEDIUM', 'THICK'];
const STYLES: readonly StrokeStyle[] = ['SOLID', 'DASHED', 'DOTTED'];

function memberOf(kept: unknown, name: string): Record<string, unknown> {
  const member = kept && typeof kept === 'object' && !Array.isArray(kept) ? (kept as Record<string, unknown>)[name] : undefined;
  return member && typeof member === 'object' && !Array.isArray(member) ? (member as Record<string, unknown>) : {};
}

function colourOf(value: unknown, fallback: PenColour): PenColour {
  return value === 'ink' || (labelTokens as readonly unknown[]).includes(value) ? (value as PenColour) : fallback;
}

function widthOf(value: unknown, fallback: StrokeWidth): StrokeWidth {
  return (WIDTHS as readonly unknown[]).includes(value) ? (value as StrokeWidth) : fallback;
}

function styleOf(value: unknown): StrokeStyle {
  return (STYLES as readonly unknown[]).includes(value) ? (value as StrokeStyle) : PEN_DEFAULTS.PEN.style;
}
