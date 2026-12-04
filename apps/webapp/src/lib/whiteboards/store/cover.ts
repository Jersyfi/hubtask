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

/** Which objects are covered, and who made each: the live document (`Board`), or a saved scene (`savedCovers`). */
export interface Covers {
  isCovered(id: string): boolean;
  makerOf(id: string): string | undefined;
  /** Whether any object may be covered at all: false lets a board without private mode skip every object. */
  readonly mayCover: boolean;
}

/** No object covered, one set for every board without a cover, so what reads it is not drawn again. */
const NONE: ReadonlySet<string> = new Set();

/**
 * The covers a saved scene carries (`covered_by`), for whatever draws it before the live document
 * holds the board - the board's opening, the embed, a socket that never connects.
 */
export function savedCovers(elements: readonly Pick<Element, 'id' | 'covered_by'>[]): Covers {
  const makers = new Map<string, string>();
  for (const e of elements) if (typeof e.covered_by === 'string' && e.covered_by !== '') makers.set(e.id, e.covered_by);
  return { isCovered: (id) => makers.has(id), makerOf: (id) => makers.get(id), mayCover: makers.size > 0 };
}

/**
 * The covers while a writer's own changes stand before the live document has arrived: the saved
 * scene's, and a copy of a covered object put since, covered by its original's maker. This
 * document does not know private mode yet, so its own `isCovered` covers nothing.
 */
export function beforeLive(saved: Covers, board: Pick<Covers, 'makerOf'> & { carriesCover(id: string): boolean }): Covers {
  return {
    isCovered: (id) => saved.isCovered(id) || board.carriesCover(id),
    makerOf: (id) => saved.makerOf(id) ?? board.makerOf(id),
    mayCover: saved.mayCover,
  };
}

/**
 * The objects whose words this person does not see: covered, and made by someone else. Before the
 * person's account is known every covered object is, so no words show at opening.
 */
export function coveredFor(elements: readonly Pick<Element, 'id'>[], board: Covers, me: string | undefined): ReadonlySet<string> {
  if (!board.mayCover) return NONE;
  return new Set(elements.filter((e) => board.isCovered(e.id) && (me === undefined || board.makerOf(e.id) !== me)).map((e) => e.id));
}

/**
 * The words of one saved object that this person may read, as a line outside the board names it:
 * none where it has none or where it is covered for them.
 */
export function shownWords(object: Pick<Element, 'id' | 'text' | 'covered_by'> | undefined, me: string | undefined): string | undefined {
  if (!object?.text) return undefined;
  return coveredFor([object], savedCovers([object]), me).size > 0 ? undefined : object.text;
}

/**
 * What leaves the board as objects - the clipboard's words, a package, an SVG's carried board, a
 * CSV: the objects covered for this person left out with the connectors attached to them, and no
 * object's cover, so no block ever becomes another board's words.
 */
export function leftOut<T extends Pick<Element, 'id' | 'kind' | 'from' | 'to' | 'covered_by'>>(elements: readonly T[], covered: ReadonlySet<string>): T[] {
  return elements.filter((e) => !isLeftOut(e, covered)).map((e) => {
    if (e.covered_by === undefined) return e;
    const kept = { ...e };
    delete kept.covered_by;
    return kept;
  });
}

/** Whether an object leaves the board without being covered for this person, or attached to one that is. */
function isLeftOut(e: Pick<Element, 'id' | 'kind' | 'from' | 'to'>, covered: ReadonlySet<string>): boolean {
  return covered.has(e.id) || (e.kind === 'CONNECTOR' && (covered.has(e.from ?? '') || covered.has(e.to ?? '')));
}

/** How many chosen objects a copy carries, those `leftOut` drops not counted: what the copy announces. */
export function copiedCount(chosen: readonly Pick<Element, 'id' | 'kind' | 'from' | 'to'>[], covered: ReadonlySet<string>): number {
  return chosen.filter((e) => !isLeftOut(e, covered)).length;
}

/** The objects with the covered ones' words as blocks, for a picture drawn as the screen draws them. */
export function coveredOut<T extends Pick<Element, 'id' | 'text'>>(elements: readonly T[], covered: ReadonlySet<string>): T[] {
  return elements.map((e) => (covered.has(e.id) && e.text ? { ...e, text: coverWords(e.text) } : e));
}
