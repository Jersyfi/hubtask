// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A hub's whiteboards as the *Whiteboards* screen needs them: where a board's live document is,
 * the colours a picture of it is drawn in (the light theme's values, as an exported image is a
 * document, not a screen - rule 15), a file name for an export, and the native document read back.
 * Pure, so the shapes have tests without a browser.
 */

import { values } from '@hubtask/design-system';
import type { WhiteboardChange } from '@hubtask/sync-engine';
import { SCENE_VERSION, box, withinFrame, type BackgroundColor, type Chip, type Colours, type Element } from '@hubtask/whiteboard';

export const liveBoardPath = (boardId: string) => `/realtime/documents/whiteboard/${encodeURIComponent(boardId)}`;

/**
 * The body of a scene's save: the objects and the version of the scene this client writes, so the
 * server never takes a scene from a client that would drop what it does not know
 * (`whiteboards.scene_version_old`); the background where the live document holds one
 * (UC-CNV-01/32), and the colour likewise (UC-CNV-01/36), never otherwise, so a board nobody set
 * keeps what the API set.
 */
export function sceneChange(
  elements: NonNullable<WhiteboardChange['elements']>,
  background?: WhiteboardChange['background'],
  colour?: WhiteboardChange['background_color'],
): WhiteboardChange {
  return {
    elements, scene_version: SCENE_VERSION,
    ...(background === undefined ? {} : { background }),
    ...(colour === undefined ? {} : { background_color: colour }),
  };
}

/**
 * The version a write of the board names in `If-Match`: the newest of the one read and those its
 * own saves answered. A saved scene counts the board's version up, and the screen does not read the
 * board again after a save, so the version it read is stale after the first change.
 */
export class BoardVersions {
  readonly #seen = new Map<string, number>();

  /** Notes the version an answer carries. */
  saw(board: { readonly id: string; readonly version: number }): void {
    if (board.version > (this.#seen.get(board.id) ?? 0)) this.#seen.set(board.id, board.version);
  }

  /** The newest version known of the board. */
  of(board: { readonly id: string; readonly version: number }): number {
    return Math.max(board.version, this.#seen.get(board.id) ?? 0);
  }
}

/**
 * A rename sent with `version`, and once more where it is refused as changed meanwhile and the
 * board read again still holds the title this screen read: another writer's save counts the
 * version up without touching the title. A title changed meanwhile keeps the refusal.
 */
export async function renameOnceMore<R>(
  title: string, version: number, send: (version: number) => Promise<R>, read: () => Promise<{ readonly title: string; readonly version: number }>,
): Promise<R> {
  try {
    return await send(version);
  } catch (error) {
    if (!(error as { isVersionConflict?: boolean }).isVersionConflict) throw error;
    const fresh = await read();
    if (fresh.title !== title) throw error;
    return send(fresh.version);
  }
}

/** The ten label colours a sticky note or shape may take, in the design system's order. */
export const BOARD_COLOURS = ['amber', 'lime', 'green', 'teal', 'blue', 'violet', 'magenta', 'red', 'orange', 'slate'] as const;

type LabelName = (typeof BOARD_COLOURS)[number];

/** The same ten as the colour popover lays them out, warm to cool and slate last (scene select). */
export const SWATCH_COLOURS: readonly LabelName[] = ['amber', 'orange', 'red', 'magenta', 'violet', 'blue', 'teal', 'green', 'lime', 'slate'];

/**
 * The paper a board's colour draws in a theme (D-63), or none for Default, which keeps each place's
 * own ground.
 */
export function boardPaper(theme: 'light' | 'dark', colour: BackgroundColor): string | undefined {
  const paper = values[theme].board.paper;
  return { DEFAULT: undefined, AMBER: paper.amber, BLUE: paper.blue, GREEN: paper.green, VIOLET: paper.violet }[colour];
}

/**
 * The colours of an exported picture, in the light theme's values or the dark's (`specification-client.md`
 * §9.3); a board's colour other than Default is its paper and its frames' field (D-71, §18.2).
 */
export function pictureColours(theme: 'light' | 'dark' = 'light', colour: BackgroundColor = 'DEFAULT'): Colours {
  const mode = values[theme];
  const paper = boardPaper(theme, colour);
  return {
    paper: paper ?? mode.bg.surface,
    ink: mode.text.primary,
    link: mode.text.brand,
    line: mode.text.secondary,
    surface: mode.bg.raised,
    sunken: mode.bg.surfaceSunken,
    canvas: paper ?? mode.bg.canvas,
    edge: mode.border.strong,
    border: mode.border.default,
    recess: mode.bg.recess,
    emphasis: mode.bg.emphasis,
    inverse: mode.text.inverse,
    subtle: mode.text.subtle,
    accent: mode.accent.primary,
    person: { surface: mode.accent.primarySubtle, ink: mode.text.brand },
    product: (kind) => (kind === 'PAGE' ? mode.product.pages : mode.product.whiteboards),
    label: (token) => (BOARD_COLOURS as readonly string[]).includes(token) ? mode.label[token as LabelName].bg : undefined,
    labelInk: (token) => (BOARD_COLOURS as readonly string[]).includes(token) ? mode.label[token as LabelName].fg : undefined,
  };
}

/** The name an export is saved under: the board's title made a file name. */
export function boardFileName(title: string, extension: 'svg' | 'png' | 'pdf' | 'json' | 'csv' | 'whiteboard.zip'): string {
  const base = title.normalize('NFKD').replace(/[^\p{L}\p{N}]+/gu, '-').replace(/^-+|-+$/gu, '').slice(0, 80) || 'whiteboard';
  return `${base}.${extension}`;
}

/**
 * What a native document holds: the title and the objects, or nothing for a file that is not one.
 * Version 1 and version 2 are read; version 2's objects keep the members this client does not know.
 */
export function readNative(text: string): { title: string; elements: Element[] } | undefined {
  try {
    const parsed = JSON.parse(text) as { format?: unknown; version?: unknown; title?: unknown; elements?: unknown };
    if (parsed.format !== 'hubtask.whiteboard' || (parsed.version !== 1 && parsed.version !== 2) || !Array.isArray(parsed.elements)) return undefined;
    return { title: typeof parsed.title === 'string' ? parsed.title : '', elements: parsed.elements as Element[] };
  } catch {
    return undefined;
  }
}

/**
 * Places the uploads that pictures and files carried onto a board draw - pasted from another board,
 * read from an export or kept by a workspace template - so the board's readers read them: a reader
 * is judged by the boards holding an upload, not by the scene (UC-CNV-08). Answers the objects as
 * the board then holds them, an office file named by the board's own copy where the server made
 * one (`placed_media_id`), and the uploads that could not be placed; those draw as a placeholder.
 */
export async function placeCarried(
  elements: readonly Element[],
  place: (mediaId: string) => Promise<{ placed_media_id?: string }>,
): Promise<{ elements: Element[]; failed: string[] }> {
  const ids = [...new Set(elements.flatMap((e) => ((e.kind === 'IMAGE' || e.kind === 'FILE') && e.media_id ? [e.media_id] : [])))];
  const outcomes = await Promise.allSettled(ids.map((id) => place(id)));
  const held = new Map<string, string>();
  const failed: string[] = [];
  ids.forEach((id, i) => {
    const outcome = outcomes[i];
    if (outcome?.status === 'fulfilled') held.set(id, outcome.value.placed_media_id ?? id);
    else failed.push(id);
  });
  return {
    elements: elements.map((e) => (e.media_id && held.has(e.media_id) && held.get(e.media_id) !== e.media_id ? { ...e, media_id: held.get(e.media_id) } : e)),
    failed,
  };
}

/** The longest web address a link keeps (`whiteboards.link_url_invalid`). */
const MAX_URL_LENGTH = 2048;

/**
 * A typed web address as a link keeps it: parsed and written back, so a space in it is encoded as
 * the server takes it; anything but http(s), without a host or too long is none. A stored address
 * the server refuses would stop every later save of the board.
 */
export function linkAddress(typed: string): string | undefined {
  const text = typed.trim();
  // A host without a scheme, `example.org/plan`, is taken as an https address; a word without a dot is no address.
  const hasScheme = /^[a-z][a-z0-9+.-]*:/iu.test(text);
  if (!hasScheme && (/\s/u.test(text) || !/^[^/]+\.[^/.]+/u.test(text))) return undefined;
  try {
    const url = new URL(hasScheme ? text : `https://${text}`);
    if ((url.protocol !== 'https:' && url.protocol !== 'http:') || !url.host) return undefined;
    return url.href.length <= MAX_URL_LENGTH ? url.href : undefined;
  } catch {
    return undefined;
  }
}

/**
 * A chip's name (`specification-client.md` §4.3): a person's, else the mention's own label; an
 * entry's key or title as the reader may see it, else the words for one out of reach. The board,
 * its read-only view and what a screen reader hears name a chip so.
 */
export function chipLabel(ref: Chip, entry: (id: string) => { available?: boolean; key?: string | null; title?: string | null } | undefined, personName: (id: string) => string | undefined, unavailable: string): string {
  if (ref.kind === 'person') {
    const name = personName(ref.id);
    if (name) return `@${name}`;
    if (ref.label?.startsWith('@')) return ref.label;
  }
  const target = entry(ref.id.toLowerCase());
  if (target?.available) return target.key ?? target.title ?? '';
  return unavailable;
}

/** A reference to an entry inside a board's words, drawn as its chip (`specification.md` §2.4). */
const ENTRY_REFERENCE = /\(hubtask:entry\/([0-9a-fA-F-]{36})(?:#[A-Za-z0-9_-]{1,64})?\)/gu;

/** The entries an object's words name as chips, lower-case. */
export function chipEntries(e: Element): string[] {
  return e.text?.includes('hubtask:entry/') ? [...e.text.matchAll(ENTRY_REFERENCE)].map((match) => (match[1] ?? '').toLowerCase()) : [];
}

/**
 * What a board says, in reading order (SC 1.1.1, 1.3.1): frame by frame, top to bottom and left
 * to right, each with the words of the objects it holds in the same order, and then what lies in
 * no frame. An object two frames hold is said in the first. Lines, connectors and empty objects
 * say nothing and are left out; `wordsOf` gives a card or link the words its picture shows.
 */
export function boardInWords(
  elements: readonly Element[],
  wordsOf: (e: Element) => string,
): { readonly frame?: string; readonly key: string; readonly words: readonly string[] }[] {
  const reading = (a: Element, b: Element) => a.y - b.y || a.x - b.x || a.id.localeCompare(b.id);
  const sayable = (e: Element) => e.kind !== 'FRAME' && e.kind !== 'CONNECTOR' && e.kind !== 'STROKE';
  const said = new Set<string>();
  const out: { frame?: string; key: string; words: string[] }[] = [];
  const take = (held: readonly Element[]) =>
    held.filter((e) => sayable(e) && !said.has(e.id)).sort(reading).flatMap((e) => {
      said.add(e.id);
      const words = wordsOf(e).trim();
      return words ? [words] : [];
    });
  for (const frame of elements.filter((e) => e.kind === 'FRAME').sort(reading)) {
    const words = take(withinFrame(elements, frame));
    if (words.length > 0 || frame.text) out.push({ frame: frame.text ?? '', key: frame.id, words });
  }
  const loose = take(elements);
  if (loose.length > 0) out.push({ key: '', words: loose });
  return out;
}

/** The colour another person's cursor is drawn in: one of the label colours, the same on every device. */
export function peerColour(clientId: number): LabelName {
  return BOARD_COLOURS[Math.abs(clientId) % BOARD_COLOURS.length] as LabelName;
}

/** The sticky notes with words lying wholly inside a frame: what a frame made entries turns (UC-CNV-02). */
export function notesInFrame(elements: readonly Element[], frame: Element): Element[] {
  const f = box(frame);
  return elements.filter((e) => {
    if (e.kind !== 'STICKY' || !(e.text ?? '').trim()) return false;
    const b = box(e);
    return b.left >= f.left && b.top >= f.top && b.right <= f.right && b.bottom <= f.bottom;
  });
}

/**
 * The key a person's votes are kept under: their account in an open session; in an anonymous one
 * a key their device minted for the session, so the board's document never names the voter.
 */
export function voterKey(anonymous: boolean, accountId: string, minted: () => string, kept?: string): string {
  return anonymous ? kept ?? minted() : accountId;
}

/**
 * What a sticky note made an entry is created with (UC-CNV-02): a task of the collection chosen,
 * the note's words its title, and the entry type chosen where it is not the level's own.
 */
export function entryOfNote(collectionId: string, words: string, kind?: { key: string; system: boolean }): {
  type: 'TASK'; collection_id: string; title: string; entry_type?: string;
} | undefined {
  const title = words.trim();
  if (!title) return undefined;
  return { type: 'TASK', collection_id: collectionId, title, ...(kind && !kind.system ? { entry_type: kind.key } : {}) };
}

/** A timer's time left as minutes and seconds, each two figures as a clock shows them (scene session). */
export function clockOf(ms: number): string {
  const seconds = Math.ceil(Math.max(0, ms) / 1000);
  return `${String(Math.floor(seconds / 60)).padStart(2, '0')}:${String(seconds % 60).padStart(2, '0')}`;
}

/** A timer's length as the pane says it, "of 5:00": the minutes without a leading zero. */
export function lengthOf(ms: number): string {
  const seconds = Math.ceil(Math.max(0, ms) / 1000);
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
}

/** Where a backlink of a board leads: its page, its entry or the other board. */
export function backlinkHref(link: { page_id: string | null; entry_id: string | null; whiteboard_id: string | null }): string {
  if (link.page_id) return `/pages/${link.page_id}`;
  if (link.whiteboard_id) return `/whiteboards/${link.whiteboard_id}`;
  return `/items/${link.entry_id}`;
}

/** A comment as the pins need it (schema WhiteboardComment). */
interface Pinned {
  id: string;
  parent_id: string | null;
  element_id: string | null;
  x: number;
  y: number;
  resolved: boolean;
  deleted: boolean;
}

/**
 * Where a thread's pin stands (UC-CNV-09): at the top corner of its object while the object stands,
 * at the place it was pinned once the object is gone.
 */
export function pinOf(comment: Pinned, byId: ReadonlyMap<string, Element>): { x: number; y: number } {
  const element = comment.element_id ? byId.get(comment.element_id) : undefined;
  if (!element) return { x: comment.x, y: comment.y };
  const at = box(element);
  return { x: at.right, y: at.top };
}

/** A board's threads with their replies, oldest first; a resolved thread only when asked for. */
export function threadsOf<C extends Pinned>(comments: readonly C[], withResolved: boolean): { thread: C; replies: C[] }[] {
  const replies = new Map<string, C[]>();
  for (const comment of comments) {
    if (!comment.parent_id) continue;
    replies.set(comment.parent_id, [...(replies.get(comment.parent_id) ?? []), comment]);
  }
  return comments
    .filter((comment) => !comment.parent_id && (withResolved || !comment.resolved))
    .filter((comment) => !comment.deleted || (replies.get(comment.id)?.length ?? 0) > 0)
    .map((thread) => ({ thread, replies: replies.get(thread.id) ?? [] }));
}

/** The address a comment names a person by, and the words it is drawn as. */
export const mentionOf = (accountId: string, name: string) => `[@${name.replace(/[[\]]/gu, '')}](hubtask:person/${accountId})`;

// The server's shape exactly (Comment.go): any other address is text, and never reaches the batch
// read of names, which refuses a whole list for one malformed identifier.
const MENTION = /\[@([^\]]*)\]\(hubtask:person\/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})\)/gu;

/** A comment's words cut into text and the people it names, so a person is drawn as their name. */
export function commentParts(body: string): ({ text: string } | { person: string; name: string })[] {
  const out: ({ text: string } | { person: string; name: string })[] = [];
  let last = 0;
  for (const match of body.matchAll(MENTION)) {
    const at = match.index ?? 0;
    if (at > last) out.push({ text: body.slice(last, at) });
    out.push({ person: (match[2] ?? '').toLowerCase(), name: match[1] ?? '' });
    last = at + match[0].length;
  }
  if (last < body.length) out.push({ text: body.slice(last) });
  return out;
}

/** A person named in a field: the word the field shows, and the name the comment stores (empty where the writer's device knew none; the shown word where not given). */
export interface Named {
  readonly person: string;
  readonly name: string;
  readonly stored?: string;
}

/** How a mention is worded for this reader: the stored name as it stands, unless the app knows better. */
export type WordFor = (person: string, stored: string) => string;

const asStored: WordFor = (_person, stored) => stored;

/**
 * How every screen words a stored mention: the reader's own name for the person first, else the
 * name the comment stores, else the reader's word for somebody unnamed.
 */
export const mentionWord = (nameOf: (person: string) => string | undefined, unnamed: string): WordFor => (person, stored) => nameOf(person) ?? (stored || unnamed);

/**
 * A comment's words as its author rewrites them in a plain field: each person it names as
 * `@<word>`, and the people so named, so `mentionsBack` writes each back as its address.
 */
export function rewritable(body: string, wordFor: WordFor = asStored): { words: string; named: Named[] } {
  const named: Named[] = [];
  const words = commentParts(body).map((part) => {
    if (!('person' in part)) return part.text;
    const known = named.find((each) => each.person === part.person);
    if (known) return `@${known.name}`;
    const shown = { person: part.person, name: wordFor(part.person, part.name), stored: part.name };
    named.push(shown);
    return `@${shown.name}`;
  }).join('');
  return { words, named };
}

const WORD_CHARACTER = /[\p{L}\p{N}_]/u;

/**
 * The rewritten words with every `@<word>` of a person the comment named as that person's address
 * again, under the name it stores - empty for a person the writer's device could not name, so each
 * reader's app words that mention itself. A word counts only whole - "@Ann Leeds" is not Ann Lee -
 * and people shown by one word are found in the order they were chosen.
 */
export function mentionsBack(words: string, named: readonly Named[]): string {
  // The longest word first, so "@Ann Lee" is not taken for "@Ann"; the sort keeps the order of choice.
  const byLength = named.filter((each) => each.name !== '').sort((a, b) => b.name.length - a.name.length);
  const used = new Map<string, number>();
  const whole = (name: string, at: number) => words.startsWith(`@${name}`, at) && !WORD_CHARACTER.test(words[at + name.length + 1] ?? '');
  let out = '';
  let at = 0;
  while (at < words.length) {
    const first = words[at] === '@' ? byLength.find((each) => whole(each.name, at)) : undefined;
    if (first) {
      const same = byLength.filter((each) => each.name === first.name);
      const nth = used.get(first.name) ?? 0;
      used.set(first.name, nth + 1);
      const found = same[Math.min(nth, same.length - 1)] ?? first;
      out += mentionOf(found.person, found.stored ?? found.name);
      at += found.name.length + 1;
    } else {
      out += words[at];
      at += 1;
    }
  }
  return out;
}

/** The people the comments name, each once: a screen asks their names with the authors', so its reader's app words a mention stored as `@` alone. */
export function peopleNamed(comments: readonly { readonly body: string }[]): string[] {
  return [...new Set(comments.flatMap((comment) => commentParts(comment.body).flatMap((part) => ('person' in part ? [part.person] : []))))];
}

/** Whether a thread names this person in one of its comments that is not taken back: the pane's "only to me". */
export function namesMe(comments: readonly { readonly body: string; readonly deleted: boolean }[], me: string): boolean {
  const mine = me.toLowerCase();
  return comments.some((comment) => !comment.deleted && commentParts(comment.body).some((part) => 'person' in part && part.person === mine));
}

/** A comment as the whiteboards' home lists it: the words that name the reader, plain. */
export interface ToYou<C> {
  readonly thread: C;
  /** The comment of the thread that names the reader last. */
  readonly said: C;
  /** Its words with every mention drawn as `@Name`. */
  readonly words: string;
}

/**
 * The open threads in which someone else names the reader (scene whome 4): unresolved, not taken
 * back, the latest naming comment of each, the newest first.
 */
export function openToYou<C extends Pinned & { readonly author_id: string | null; readonly body: string; readonly created_at: string }>(
  comments: readonly C[],
  me: string,
  wordFor: WordFor = asStored,
): ToYou<C>[] {
  const mine = me.toLowerCase();
  const names = (comment: C) =>
    !comment.deleted && (comment.author_id ?? '').toLowerCase() !== mine && commentParts(comment.body).some((part) => 'person' in part && part.person === mine);
  return threadsOf(comments, false)
    .flatMap(({ thread, replies }) => {
      const said = [thread, ...replies].filter(names).at(-1);
      return said ? [{ thread, said, words: commentParts(said.body).map((part) => ('person' in part ? `@${wordFor(part.person, part.name)}` : part.text)).join('').trim() }] : [];
    })
    .sort((a, b) => (a.said.created_at < b.said.created_at ? 1 : a.said.created_at > b.said.created_at ? -1 : 0));
}
