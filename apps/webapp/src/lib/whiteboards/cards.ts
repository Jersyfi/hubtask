// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Cards of an entry, a page or a board (the concept's §5.9, `specification.md` §2.5): what a pasted
 * address becomes, the size each kind is put at, where a card leads, and which connector joins two
 * entry cards (*Make it a dependency*, `specification-client.md` §11.6). Pure: the store asks.
 */

import { parseAddress } from '@hubtask/editor';
import { box, MAX_ELEMENTS, type Box, type Element, type FontKey, type Measurer } from '@hubtask/whiteboard';

export type CardKind = 'ENTRY' | 'PAGE' | 'WHITEBOARD';

/** What a card names; only a board's card carries an anchor, a frame of it (`specification.md` §2.5). */
export interface CardTarget {
  kind: CardKind;
  id: string;
  anchor?: string;
}

const UUID = '([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})';
const PATHS: readonly [RegExp, CardKind][] = [
  [new RegExp(`^/items/${UUID}/?$`, 'u'), 'ENTRY'],
  [new RegExp(`^/pages/${UUID}/?$`, 'u'), 'PAGE'],
  [new RegExp(`^/whiteboards/${UUID}/?$`, 'u'), 'WHITEBOARD'],
];
const SCHEMES: Readonly<Record<string, CardKind>> = { entry: 'ENTRY', page: 'PAGE', whiteboard: 'WHITEBOARD' };
const FRAME = /^[A-Za-z0-9_-]{1,64}$/u;

const target = (kind: CardKind, id: string, anchor: string | null | undefined): CardTarget =>
  kind === 'WHITEBOARD' && anchor ? { kind, id: id.toLowerCase(), anchor } : { kind, id: id.toLowerCase() };

/**
 * The card a pasted text becomes, where it is only one address (`specification-client.md` §8.7):
 * `hubtask:<entry|page|whiteboard>/<id>(#frame)` or this installation's own link to an entry, a
 * page or a board. Anything else - words around it, another origin, another kind - is no card.
 */
export function cardOfPaste(text: string, origin: string): CardTarget | undefined {
  const words = text.trim();
  if (words === '' || /\s/u.test(words)) return undefined;
  if (words.startsWith('hubtask:')) {
    const ref = parseAddress(words);
    const kind = ref ? SCHEMES[ref.kind] : undefined;
    return ref && kind ? target(kind, ref.id, ref.anchor) : undefined;
  }
  let url: URL;
  try { url = new URL(words); } catch { return undefined; }
  if (url.origin !== origin) return undefined;
  for (const [path, kind] of PATHS) {
    const id = path.exec(url.pathname)?.[1];
    if (!id) continue;
    const frame = url.hash.slice(1);
    return target(kind, id, FRAME.test(frame) ? frame : undefined);
  }
  return undefined;
}

/** The longest address a web link holds, the server's `MaxURLLength`. */
const MAX_WEB_ADDRESS = 2048;

/**
 * The web links a pasted text becomes, where it is only web addresses, one per line
 * (`specification-client.md` §8.2): each written with http or https, a host and no space, at most
 * as long as a link holds and as many as a board holds. Stricter than typing an address, so a word
 * like `notes.txt` stays a note. Nothing where one line is anything else.
 */
export function webLinksOfPaste(text: string): string[] | undefined {
  const links: string[] = [];
  for (const raw of text.split(/\r\n|\r|\n/u)) {
    const line = raw.trim();
    if (line === '') continue;
    if (links.length >= MAX_ELEMENTS || !/^https?:\/\//iu.test(line) || /\s/u.test(line)) return undefined;
    let url: URL;
    try { url = new URL(line); } catch { return undefined; }
    if ((url.protocol !== 'http:' && url.protocol !== 'https:') || url.hostname === '' || url.href.length > MAX_WEB_ADDRESS) return undefined;
    links.push(url.href);
  }
  return links.length > 0 ? links : undefined;
}

/** The size a card is put at: an entry's holds key, title, status and tick; a page's one line; a board's two. */
export const CARD_SIZES: Readonly<Record<CardKind, { width: number; height: number }>> = {
  ENTRY: { width: 260, height: 112 },
  PAGE: { width: 260, height: 52 },
  WHITEBOARD: { width: 260, height: 76 },
};

const graphemes = new Intl.Segmenter(undefined, { granularity: 'grapheme' });

/**
 * A card's title in the lines its kind holds, measured as the board measures words: broken between
 * words, a word wider than a line between graphemes as a note's is, the last line ended with an
 * ellipsis where the title goes on. The whole title is the card's `<title>`; nothing is drawn
 * outside the card.
 */
export function titleLines(title: string, width: number, most: number, font: FontKey, measure: Measurer): string[] {
  const fits = (text: string) => measure.width(text, font) <= width;
  const rows: string[] = [];
  let line = '';
  for (const word of title.split(/\s+/u)) {
    if (!word) continue;
    const longer = line ? `${line} ${word}` : word;
    if (fits(longer)) {
      line = longer;
      continue;
    }
    if (line) rows.push(line);
    line = '';
    for (const { segment } of graphemes.segment(word)) {
      if (line && !fits(line + segment)) {
        rows.push(line);
        line = segment;
      } else line += segment;
    }
  }
  if (line) rows.push(line);
  const kept = rows.slice(0, Math.max(1, most));
  const wide = kept.findIndex((row) => !fits(row));
  if (wide < 0 && rows.length <= kept.length) return kept;
  const last = wide < 0 ? kept.length - 1 : wide;
  const parts = [...graphemes.segment(kept[last] ?? '')].map((each) => each.segment);
  while (parts.length > 0 && !fits(`${parts.join('').trimEnd()}…`)) parts.pop();
  return [...kept.slice(0, last), `${parts.join('').trimEnd()}…`];
}

/** The kind a card names; a card saved before pages and boards could be names an entry. */
export const cardKind = (e: Element): CardKind => (e.target?.kind === 'PAGE' || e.target?.kind === 'WHITEBOARD' ? e.target.kind : 'ENTRY');

/** Where a card leads: its entry, its page, or its board on the frame it names. */
export function cardPath(e: Element): string | undefined {
  if (!e.target) return undefined;
  const kind = cardKind(e);
  if (kind === 'PAGE') return `/pages/${e.target.id}`;
  if (kind === 'WHITEBOARD') return `/whiteboards/${e.target.id}${e.target.anchor ? `#${e.target.anchor}` : ''}`;
  return `/items/${e.target.id}`;
}

/** What a board's cards and words name, once each, to be resolved for the reader (P-19). */
export function cardReferences(elements: readonly Element[], chipEntries: (e: Element) => readonly string[]): { kind: CardKind; id: string }[] {
  const seen = new Map<string, CardKind>();
  for (const e of elements) {
    if (e.kind === 'CARD' && e.target) seen.set(e.target.id.toLowerCase(), cardKind(e));
    for (const id of chipEntries(e)) if (!seen.has(id)) seen.set(id, 'ENTRY');
  }
  return [...seen].map(([id, kind]) => ({ kind, id }));
}

/**
 * What a card can say of its target: its title once resolved and the reader may see it, that it is
 * in the trash where the server told a reader of its place so, that it is out of reach once
 * resolved and not - offline, the device's copy answers so for what it does not hold - and nothing
 * in words while no answer arrived: a read under way or failed.
 */
export type CardState = 'pending' | 'unavailable' | 'trashed' | 'available';

export const cardState = (target: { available: boolean; unavailable_reason?: string } | undefined): CardState =>
  !target ? 'pending' : target.available ? 'available' : target.unavailable_reason === 'TRASHED' ? 'trashed' : 'unavailable';

/** An entry's status as its card shows it: the word, its category, and its state in the design system's `category` vocabulary, which tones it. */
export interface CardStatus {
  readonly label: string;
  readonly category: 'backlog' | 'todo' | 'in_progress' | 'done';
  readonly state: 'todo' | 'progress' | 'done';
}

/**
 * An entry's status for its card and for every place that offers the card (*Put entries*), so the
 * two never word or tone one status two ways (scene `cards`: "In Arbeit" info, "Zu erledigen"
 * neutral on both): the workflow's name, else the category's word; no category - no workflow
 * runs - says done or to do by the tick.
 */
export function cardStatus(
  status: { readonly status_name?: string | null; readonly status_category?: string | null; readonly completed?: boolean },
  t: (code: string) => string,
): CardStatus {
  const known = ['BACKLOG', 'TODO', 'IN_PROGRESS', 'DONE'];
  const category = (status.status_category && known.includes(status.status_category) ? status.status_category : status.completed ? 'DONE' : 'TODO').toLowerCase() as CardStatus['category'];
  const state = category === 'in_progress' ? 'progress' : category === 'done' ? 'done' : 'todo';
  return { label: status.status_name || t(`app.whiteboards.card_state_${category}`), category, state };
}

/**
 * The cards a failed read left without words: one message says so while any of them waits, and
 * closes once each of them was resolved.
 */
export class UnresolvedCards {
  #ids = new Set<string>();
  #isSaid = false;

  /** Notes a failed read; true where the message is to be said now. */
  failed(ids: readonly string[]): boolean {
    for (const id of ids) this.#ids.add(id.toLowerCase());
    if (this.#isSaid) return false;
    this.#isSaid = true;
    return true;
  }

  /** Notes cards resolved; true where the message is to close now. */
  resolved(ids: readonly string[]): boolean {
    for (const id of ids) this.#ids.delete(id.toLowerCase());
    if (!this.#isSaid || this.#ids.size > 0) return false;
    this.#isSaid = false;
    return true;
  }

  /** The message closed otherwise: *Try again* asks again, or the board was left. */
  reset(): void {
    this.#ids.clear();
    this.#isSaid = false;
  }
}

/**
 * Which references a board has asked for: a change of the set asks only for those not asked yet,
 * and forgets those no longer named, so one coming back is asked again.
 */
export class AskedReferences {
  readonly #ids = new Set<string>();

  /** The references not asked yet, from now on counted as asked. */
  take<T extends { id: string }>(references: readonly T[]): T[] {
    const named = new Set(references.map((each) => each.id.toLowerCase()));
    for (const id of this.#ids) if (!named.has(id)) this.#ids.delete(id);
    const fresh = references.filter((each) => !this.#ids.has(each.id.toLowerCase()));
    for (const each of fresh) this.#ids.add(each.id.toLowerCase());
    return fresh;
  }

  /** Asked again at the next change: a read that failed, or a target that changed. */
  forget(ids: readonly string[]): void {
    for (const id of ids) this.#ids.delete(id.toLowerCase());
  }
}

/**
 * The references in the order they are resolved: those named by an object in `seen` - the view -
 * first, so the cards a person looks at are read in the first request of several.
 */
export function visibleFirst<T extends { id: string }>(
  references: readonly T[], elements: readonly Element[], chipEntries: (e: Element) => readonly string[], seen: Box,
): T[] {
  const inView = (e: Element) => {
    const at = box(e);
    return at.right >= seen.left && at.left <= seen.right && at.bottom >= seen.top && at.top <= seen.bottom;
  };
  const shown = new Set(cardReferences(elements.filter(inView), chipEntries).map((each) => each.id));
  return [...references.filter((each) => shown.has(each.id)), ...references.filter((each) => !shown.has(each.id))];
}

/**
 * The path along which a person's role on an entry is read: its hub, from its collection where the
 * resolve answer names none (it names an entry's collection alone). Without its hub no role is
 * known: a private hub's own membership must count, the workspace's not (UC-ID-16).
 */
export function entryPath(
  target: { hub_id?: string | null; collection_id?: string | null }, hubOf: (collectionId: string) => string | undefined,
): { hubId: string; collectionId?: string } | undefined {
  const collectionId = target.collection_id ?? undefined;
  const hubId = target.hub_id ?? (collectionId ? hubOf(collectionId) : undefined);
  if (!hubId) return undefined;
  return collectionId ? { hubId, collectionId } : { hubId };
}

/**
 * *Make it a dependency*'s row in one opening of a menu, from whether the reader may change the
 * start entry (unknown while read), whether a read that decides it failed, and whether this opening
 * already drew the row: offered; waiting or unchecked, each held in its place; refused only where
 * this opening drew it before, so no row moves under the pointer; else nothing.
 */
export function dependencyRowState(may: boolean | undefined, unchecked: boolean, held: boolean): 'offered' | 'waiting' | 'unchecked' | 'refused' | undefined {
  if (may === true) return 'offered';
  if (may === false) return held ? 'refused' : undefined;
  return unchecked ? 'unchecked' : 'waiting';
}

/**
 * The two entries a connector joins, start and end, where both its ends are entry cards; *Make it
 * a dependency* is offered on no other connector (UC-CNV-02 check 13).
 */
export function joinedEntries(connector: Element, byId: ReadonlyMap<string, Element>): { start: string; end: string } | undefined {
  if (connector.kind !== 'CONNECTOR' || !connector.from || !connector.to) return undefined;
  const from = byId.get(connector.from);
  const to = byId.get(connector.to);
  if (from?.kind !== 'CARD' || to?.kind !== 'CARD' || !from.target || !to.target) return undefined;
  if (cardKind(from) !== 'ENTRY' || cardKind(to) !== 'ENTRY') return undefined;
  const start = from.target.id.toLowerCase();
  const end = to.target.id.toLowerCase();
  return start === end ? undefined : { start, end };
}
