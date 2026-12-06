// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Words written into an object that left the board meanwhile - a version brought back, another
 * person's removal - are offered back, never dropped silently (P-03, D-28): the field keeps its
 * words until it is committed, and a committed field finds no object to write into.
 */

import { docOfText, storedText, textOfDoc, type Element } from '@hubtask/whiteboard';

/**
 * The object to put back with the field's words: the one written in as it was when its field
 * opened (`kept`), the field's words in place, under a fresh id. None while it is there, and none
 * where the field holds the words the object stored.
 */
export function wordsLeft({ kept, draft, isThere, newId }: { kept: Element | undefined; draft: string; isThere: boolean; newId: () => string }): Element | undefined {
  if (!kept || isThere) return undefined;
  const text = storedText(draft);
  if (text === (kept.text ?? '') || textOfDoc(docOfText(text)) === textOfDoc(docOfText(kept.text ?? ''))) return undefined;
  return { ...kept, id: newId(), text };
}
