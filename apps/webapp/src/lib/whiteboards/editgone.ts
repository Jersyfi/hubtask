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

/** What the board says where the words stand beside the object in one of their own, by its kind. */
export function besideCode(kind: string): string {
  return BESIDE_CODES[kind] ?? 'app.whiteboards.editing_beside';
}
const BESIDE_CODES: Readonly<Record<string, string>> = { STICKY: 'app.whiteboards.editing_beside_note', SHAPE: 'app.whiteboards.editing_beside_shape', TEXT: 'app.whiteboards.editing_beside_text' };

/**
 * What the warning's act does: the object under a fresh id while it is gone. Once it is back, the
 * words typed are written into it where it holds the words it left with; where someone changed
 * them meanwhile, they are kept and what was typed beyond the words the field opened with goes
 * after them (`isAfter`, `typedBeyond`), never over them. Nothing where it reads the words typed
 * already, or where only whitespace was typed beyond. Words that would pass the server's bound
 * after the others stand `beside` it instead, in an object of their own: refused, they would be
 * lost. Words past the bound by themselves, and longer than the object held, are `tooLong`, as
 * every other write of words: the server would refuse each save of the board.
 */
export function putBackOf(offer: Offer, back: Element | undefined, newId: () => string):
  | { add: Element }
  | { write: { id: string; text: string; isAfter: boolean } }
  | { beside: { of: string; add: Element } }
  | { tooLong: { isAfter: boolean } }
  | undefined {
  const held = offer.kept.text ?? '';
  const isOwnTooLong = isTooLong(offer.text, held);
  if (!back) return isOwnTooLong ? { tooLong: { isAfter: false } } : { add: { ...offer.kept, id: newId(), text: offer.text } };
  if (!isOwed(offer, back)) return undefined;
  const present = back.text ?? '';
  const isAfter = present !== '' && !readAlike(present, held);
  const typed = isAfter ? typedBeyond(offer.text, held, present) : offer.text;
  if (isAfter && typed === '') return undefined;
  const text = isAfter ? `${present}\n\n${typed}` : offer.text;
  if (!isTooLong(text, present)) return { write: { id: back.id, text, isAfter } };
  if (!isAfter || isOwnTooLong) return { tooLong: { isAfter } };
  return { beside: { of: back.id, add: { ...offer.kept, id: newId(), text: offer.text } } };
}

/**
 * What the field holds beyond the words it opened with, in the form the server stores: only where
 * those words still stand in the object (`present`) and the rest starts at a word's or a line's
 * boundary. Otherwise the whole field - a rest cut inside a word ("plan" → "planning") or after
 * words another person replaced would read as nonsense on its own.
 */
function typedBeyond(typed: string, held: string, present: string): string {
  const cut = openingEnd(typed, held);
  if (cut === undefined) return typed;
  const rest = typed.slice(cut);
  const isBoundary = cut === 0 || rest === '' || /\s/u.test(typed.charAt(cut - 1)) || /^\s/u.test(rest);
  const stands = present.includes(held) || readOf(present).includes(readOf(held));
  return isBoundary && stands ? rest.trim() : typed;
}

/**
 * Where the words the field opened with end in it, as stored: where it starts with them as
 * stored, or the first boundary whose words before read as they do (an escaped mark stores them
 * apart). Nothing where the field does not start with them.
 */
function openingEnd(typed: string, held: string): number | undefined {
  if (typed.startsWith(held)) return held.length;
  const heldRead = readOf(held);
  if (!readOf(typed).startsWith(heldRead)) return undefined;
  for (let at = heldRead.length; at <= typed.length; at += 1) {
    const isEdge = at === typed.length || /\s/u.test(typed.charAt(at)) || /\s/u.test(typed.charAt(at - 1));
    if (isEdge && readOf(typed.slice(0, at)) === heldRead) return at;
  }
  return undefined;
}

const readOf = (stored: string): string => textOfDoc(docOfText(stored));

/** Words past the server's bound that are longer than those they replace (§4.5). */
function isTooLong(text: string, was: string): boolean {
  return runeCount(text) > MAX_TEXT_RUNES && runeCount(text) > runeCount(was);
}
