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
  return a === b || readOf(a) === readOf(b);
}

/**
 * Whether the offer still stands, given the object under its id now: it goes once the object is
 * back - another person's undo - with the words typed, since nothing is owed then.
 */
export function isOwed(offer: Offer, back: Element | undefined): boolean {
  return !back || !readAlike(offer.text, back.text ?? '');
}

/** Where the object written in stands now: gone, back as it left, or back with other words. */
export type OfferState = 'gone' | 'back' | 'changed';

/**
 * What the warning says: the object is gone, back as it left (or emptied), or back with words
 * someone wrote meanwhile; nothing once it reads the words typed.
 */
export function offerState(offer: Offer, back: Element | undefined): OfferState | undefined {
  if (!back) return 'gone';
  if (!isOwed(offer, back)) return undefined;
  const present = back.text ?? '';
  return present.trim() === '' || readAlike(present, offer.kept.text ?? '') ? 'back' : 'changed';
}

/** The warning's words for an object that is back as it left, by what the person calls it. */
export function backCode(kind: string): string {
  return `app.whiteboards.editing_back_${WORD_KINDS[kind]}`;
}

/** The warning's words for an object that is back with other words, by what the person calls it. */
export function changedCode(kind: string): string {
  return `app.whiteboards.editing_changed_${WORD_KINDS[kind]}`;
}

/** What the board says once the words stand in a new object beside the other's, by its kind. */
export function besideCode(kind: string): string {
  return `app.whiteboards.editing_beside_${WORD_KINDS[kind]}`;
}

/**
 * The kinds whose words are their content, by the name the person calls them: only their words are
 * offered back. Another kind's field holds a name or a label, and putting back the whole object
 * for it - a frame over objects placed since - would change more than the words.
 */
const WORD_KINDS: Readonly<Record<string, string>> = { STICKY: 'note', SHAPE: 'shape', TEXT: 'text' };

/** Whether an object's words are its content, so they are offered back when it leaves. */
export const isWordKind = (kind: string): boolean => kind in WORD_KINDS;

/** What the board says where another kind's words are not offered back: a frame's name, else the words. */
export function unkeptCode(kind: string): string {
  return kind === 'FRAME' ? 'app.whiteboards.editing_gone_frame' : 'app.whiteboards.editing_gone_unkept';
}

/**
 * What the warning's act does, with the person's whole field and no surgery on anyone's words:
 * gone, the object comes back as it was under a fresh id (`add`); back as it left or emptied, the
 * field is written into it (`write`); back with words someone wrote meanwhile, the field stands in
 * a new object of the same kind `beside` it. Nothing where it reads the words typed already. Words
 * past the server's bound and longer than those they replace are `tooLong`, as every other write
 * of words: the server would refuse each save of the board.
 */
export function putBackOf(offer: Offer, back: Element | undefined, newId: () => string):
  | { add: Element }
  | { write: { id: string; text: string } }
  | { beside: { of: string; add: Element } }
  | { tooLong: true }
  | undefined {
  const state = offerState(offer, back);
  if (!state) return undefined;
  if (state === 'gone') return isTooLong(offer.text, offer.kept.text ?? '') ? { tooLong: true } : { add: { ...offer.kept, id: newId(), text: offer.text } };
  if (!back) return undefined;
  if (state === 'back') return isTooLong(offer.text, back.text ?? '') ? { tooLong: true } : { write: { id: back.id, text: offer.text } };
  return isTooLong(offer.text, '') ? { tooLong: true } : { beside: { of: back.id, add: { ...offer.kept, id: newId(), text: offer.text } } };
}

const readOf = (stored: string): string => textOfDoc(docOfText(stored));

/** Words past the server's bound that are longer than those they replace (§4.5). */
function isTooLong(text: string, was: string): boolean {
  return runeCount(text) > MAX_TEXT_RUNES && runeCount(text) > runeCount(was);
}
