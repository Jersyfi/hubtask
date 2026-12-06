// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Words written into an object that left the board meanwhile - a version brought back, another
 * person's removal - are offered back, never dropped silently (P-03, D-28): the field keeps its
 * words until it is committed, and a committed field finds no object to write into.
 */

import { MAX_TEXT_RUNES, docOfText, runeCount, storedText, textOfDoc, type Element } from '@hubtask/whiteboard';

/**
 * The object to put back with the field's words: the one written in as it was when its field
 * opened (`kept`), the field's words in place, under a fresh id. None while it is there, and none
 * where the field holds the words the object stored.
 */
export function wordsLeft({ kept, draft, isThere, newId }: { kept: Element | undefined; draft: string; isThere: boolean; newId: () => string }): Element | undefined {
  if (!kept || isThere) return undefined;
  const text = storedText(draft);
  if (readAlike(text, kept.text ?? '')) return undefined;
  return { ...kept, id: newId(), text };
}

/** Words offered back: the object as its field opened, and the words typed into it. */
export interface Offer {
  kept: Element;
  text: string;
}

/** Whether two stored texts read the same, though stored apart (an escaped mark). */
function readAlike(a: string, b: string): boolean {
  return a === b || textOfDoc(docOfText(a)) === textOfDoc(docOfText(b));
}

/**
 * Whether the offer still stands, given the object under its id now: it goes once the object is
 * back - another person's undo - with the words typed, since nothing is owed then.
 */
export function isOwed(offer: Offer, back: Element | undefined): boolean {
  return !back || !readAlike(offer.text, back.text ?? '');
}

/** What the warning says: the object is gone, or back without the words typed; nothing once it reads them. */
export function offerState(offer: Offer, back: Element | undefined): 'gone' | 'back' | undefined {
  if (!back) return 'gone';
  return isOwed(offer, back) ? 'back' : undefined;
}

/** The warning's words for an object that is back, by what the person calls it. */
export function backCode(kind: string): string {
  return BACK_CODES[kind] ?? 'app.whiteboards.editing_back';
}
const BACK_CODES: Readonly<Record<string, string>> = { STICKY: 'app.whiteboards.editing_back_note', SHAPE: 'app.whiteboards.editing_back_shape', TEXT: 'app.whiteboards.editing_back_text' };

/**
 * What the warning's act does: the object under a fresh id while it is gone. Once it is back, the
 * words typed are written into it where it holds the words it left with; where someone changed
 * them meanwhile, they are kept and what was typed beyond the words the field opened with goes
 * after them (`isAfter`, `typedBeyond`), never over them. Nothing where it reads the words typed
 * already, or where only whitespace was typed beyond. Words past the server's bound, and longer
 * than the object held, are `tooLong`, as every other write of words: the server would refuse each
 * save of the board.
 */
export function putBackOf(offer: Offer, back: Element | undefined, newId: () => string): { add: Element } | { write: { id: string; text: string; isAfter: boolean } } | { tooLong: { isAfter: boolean } } | undefined {
  const held = offer.kept.text ?? '';
  if (!back) return isTooLong(offer.text, held) ? { tooLong: { isAfter: false } } : { add: { ...offer.kept, id: newId(), text: offer.text } };
  if (!isOwed(offer, back)) return undefined;
  const present = back.text ?? '';
  const isAfter = !readAlike(present, held);
  const typed = isAfter ? typedBeyond(offer.text, held) : offer.text;
  if (isAfter && typed === '') return undefined;
  const text = isAfter ? `${present}\n\n${typed}` : offer.text;
  return isTooLong(text, present) ? { tooLong: { isAfter } } : { write: { id: back.id, text, isAfter } };
}

/**
 * What the field holds beyond the words it opened with, where it starts with them, as stored or as
 * read (`readAlike`); otherwise the whole field, as words typed in the middle leave no rest to tell
 * apart. The words it opened with stand in the object already and are not written twice.
 */
function typedBeyond(typed: string, held: string): string {
  if (typed.startsWith(held)) return typed.slice(held.length).trim();
  const read = textOfDoc(docOfText(typed));
  const heldRead = textOfDoc(docOfText(held));
  return read.startsWith(heldRead) ? read.slice(heldRead.length).trim() : typed;
}

/** Words past the server's bound that are longer than those they replace (§4.5). */
function isTooLong(text: string, was: string): boolean {
  return runeCount(text) > MAX_TEXT_RUNES && runeCount(text) > runeCount(was);
}
