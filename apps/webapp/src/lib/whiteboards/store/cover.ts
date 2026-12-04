// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Private mode's cover in what leaves the screen (`specification-client.md` §10.2): an export or a
 * copy by someone who did not make a covered object carries its words as blocks, one per
 * character, so the shape of the words stays and the words do not.
 */

import type { Element } from '@hubtask/whiteboard';

const BLOCK = '█';

export function coverWords(text: string): string {
  return text.replace(/\S/gu, BLOCK);
}

/** The objects with the covered ones' words as blocks; the others as they are. */
export function coveredOut<T extends Pick<Element, 'id' | 'text'>>(elements: readonly T[], covered: ReadonlySet<string>): T[] {
  return elements.map((e) => (covered.has(e.id) && e.text ? { ...e, text: coverWords(e.text) } : e));
}
