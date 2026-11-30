// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the bar's and the field's text controls show: the glyph of each alignment, and whether every
 * word of a text carries a mark (the toggle is pressed). Pure, so it is tested without a screen.
 */

import type { DocNode } from '@hubtask/editor';
import type { TextAlign } from '@hubtask/whiteboard';

export const ALIGN_GLYPHS = { LEFT: 'text-align-start', CENTER: 'text-align-center', RIGHT: 'text-align-end' } as const satisfies Record<TextAlign, string>;

/** Whether every word of a document carries a mark; a document without words carries none. */
export function marked(doc: DocNode, mark: string): boolean {
  const words: DocNode[] = [];
  const walk = (node: DocNode) => (node.type === 'text' ? words.push(node) : node.content?.forEach(walk));
  walk(doc);
  return words.length > 0 && words.every((node) => (node.marks ?? []).some((each) => each.type === mark));
}
