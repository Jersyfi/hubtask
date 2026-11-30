// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A board's objects in its live document. Each object is a `Y.Map` under the document's
 * `elements` map, keyed by its identifier, so two people drawing at once each keep their objects
 * and a field changed by one merges with another changed by the other. Drawing order is a number
 * per object (`z`), ties broken by identifier, so every device draws the same order.
 *
 * The projection - `scene()` - is the contract's `WhiteboardElement[]` the board saves beside the
 * live document; `seed()` writes one into an empty document, the first writer's job.
 *
 * A member or a kind this client does not know - written by a newer one - is kept as it stands:
 * `read` puts such members into `extra`, `write` and the saved scene write them back, so that
 * nothing a newer client drew is lost by this one (`specification-client.md` §3.4).
 */

import * as Y from 'yjs';

import { normalised, normaliseMembers } from './normal.ts';
import { tableShape } from './table.ts';
import { storedText } from './text.ts';
import { freedEnds } from './route.ts';
import { SceneIndex, type Ranked } from './sceneindex.ts';
import type { Side } from './sides.ts';

export type ElementKind = 'STICKY' | 'SHAPE' | 'TEXT' | 'CONNECTOR' | 'FRAME' | 'CARD' | 'STROKE' | 'LINK' | 'IMAGE' | 'FILE' | 'TABLE';

/** The kinds this client draws; any other is an object from a newer Hubtask, drawn as its place. */
export const KNOWN_KINDS: readonly ElementKind[] = ['STICKY', 'SHAPE', 'TEXT', 'CONNECTOR', 'FRAME', 'CARD', 'STROKE', 'LINK', 'IMAGE', 'FILE', 'TABLE'];

/** Whether this client knows how to draw and edit an object's kind. */
export function isKnownKind(kind: string): kind is ElementKind {
  return (KNOWN_KINDS as readonly string[]).includes(kind);
}

/** The version of the scene this client writes (`scene_version`, specification §2.10). */
export const SCENE_VERSION = 2;
export type Pen = 'PEN' | 'HIGHLIGHTER';
export type Shape =
  | 'RECTANGLE' | 'ROUNDED' | 'ELLIPSE' | 'TRIANGLE' | 'DIAMOND' | 'PENTAGON' | 'HEXAGON' | 'OCTAGON' | 'STAR' | 'CROSS' | 'ARROW_RIGHT' | 'ARROW_LEFT'
  | 'SPEECH_BUBBLE' | 'CLOUD' | 'PILL' | 'PARALLELOGRAM' | 'DOCUMENT' | 'CYLINDER' | 'TRAPEZOID' | 'SUBPROCESS';
export type Route = 'STRAIGHT' | 'ELBOW' | 'CURVED';
export type Head = 'NONE' | 'ARROW' | 'TRIANGLE' | 'CIRCLE' | 'DIAMOND' | 'BAR';
export type StrokeWidth = 'THIN' | 'MEDIUM' | 'THICK';
export type StrokeStyle = 'SOLID' | 'DASHED' | 'DOTTED';

/** One object, as the contract carries it (schema WhiteboardElement). */
export interface Element {
  id: string;
  kind: ElementKind;
  x: number;
  y: number;
  width: number;
  height: number;
  text?: string;
  color_token?: string | null;
  shape?: Shape;
  from?: string | null;
  to?: string | null;
  route?: Route;
  start?: Head;
  end?: Head;
  /** The sides an attached end keeps; absent, the route chooses (`specification-client.md` §6.1). */
  from_side?: Side | null;
  to_side?: Side | null;
  /** A shape's outline colour, a label token; absent, the ink. */
  stroke_token?: string | null;
  /** The line of a shape, a connector, a stroke and a frame; absent, the kind's own. */
  stroke_width?: StrokeWidth | null;
  stroke_style?: StrokeStyle | null;
  /** A shape's fill: its colour, or none. */
  fill?: 'SOLID' | 'NONE' | null;
  /** What a card draws; an anchor names a frame of a board. */
  target?: { kind: string; id: string; anchor?: string };
  locked?: boolean;
  /** A stroke's line: x and y after each other, relative to (x, y). */
  points?: number[];
  pen?: Pen;
  /** A web link's address; the board draws its card and never loads it. */
  url?: string;
  /** The group the object belongs to: chosen, moved and copied together. */
  group?: string | null;
  /** The upload a picture or a file draws, placed on the board first. */
  media_id?: string;
  /** Degrees clockwise about the centre, in [0, 360): a note's, a shape's, a text's or a picture's (§5.1). */
  rotation?: number;
  /** A frame's place among the slides, a whole number from 1; frames without one follow in reading order. */
  slide?: number;
  /** The words' size in board units, a whole number from 12 to 144; 14 where absent (`specification.md` §2.1). */
  text_size?: number;
  /** How the words stand in their box; the kind's own where absent. */
  text_align?: 'LEFT' | 'CENTER' | 'RIGHT';
  /** A table's grid: its rows and columns, its cells row by row, its columns' widths, and whether its first row is its head (§7). */
  rows?: number;
  cols?: number;
  cells?: string[][];
  col_widths?: number[] | null;
  head?: boolean;
  /**
   * The members this client does not know, as the live document holds them: written back as they
   * are, never changed here.
   */
  extra?: Record<string, unknown>;
}

/** The first release's hard limit of one board (`whiteboards.too_many_elements`). */
export const MAX_ELEMENTS = 5000;

export { MAX_SIZE } from './normal.ts';

export { OUTLINES as SHAPES } from './shapes.ts';
export const ROUTES: readonly Route[] = ['STRAIGHT', 'ELBOW', 'CURVED'];

/** The size an object takes when it is put on the board, in board units. */
export const DEFAULT_SIZE: Record<ElementKind, { width: number; height: number }> = {
  STICKY: { width: 160, height: 160 },
  SHAPE: { width: 160, height: 100 },
  TEXT: { width: 240, height: 48 },
  CONNECTOR: { width: 0, height: 0 },
  FRAME: { width: 800, height: 560 },
  CARD: { width: 260, height: 112 },
  STROKE: { width: 0, height: 0 },
  LINK: { width: 280, height: 72 },
  IMAGE: { width: 320, height: 200 },
  FILE: { width: 240, height: 184 },
  TABLE: { width: 480, height: 96 },
};

/** What every kind holds when it says nothing: no words, the kind's own colour, not locked. */
const COMMON_DEFAULTS = { text: '', color_token: null, locked: false } as const;

/**
 * The value each member stands at when an object does not carry it, per kind, as the scene of
 * version 2 sets them (`specification.md` §2.1, §2.3): a member absent and a member at its default
 * mean the same object. The server writes them in its answer; a live document leaves them out.
 */
export const MEMBER_DEFAULTS: Readonly<Record<string, Readonly<Record<string, unknown>>>> = {
  STICKY: { ...COMMON_DEFAULTS, rotation: 0, text_size: 14, text_align: 'LEFT' },
  SHAPE: {
    ...COMMON_DEFAULTS, shape: 'RECTANGLE', stroke_token: null, stroke_width: 'THIN', stroke_style: 'SOLID', fill: 'SOLID', rotation: 0, text_size: 14,
    text_align: 'CENTER',
  },
  TEXT: { ...COMMON_DEFAULTS, rotation: 0, text_size: 14, text_align: 'LEFT' },
  CONNECTOR: {
    ...COMMON_DEFAULTS, from: null, to: null, route: 'STRAIGHT', start: 'NONE', end: 'ARROW', text_size: 14, stroke_width: 'MEDIUM', stroke_style: 'SOLID',
    from_side: null, to_side: null,
  },
  FRAME: { ...COMMON_DEFAULTS, text_size: 14, stroke_width: 'THIN', stroke_style: 'SOLID', slide: null },
  CARD: COMMON_DEFAULTS,
  STROKE: { ...COMMON_DEFAULTS, pen: 'PEN', stroke_width: 'MEDIUM', stroke_style: 'SOLID' },
  LINK: COMMON_DEFAULTS,
  IMAGE: { ...COMMON_DEFAULTS, rotation: 0 },
  FILE: COMMON_DEFAULTS,
  TABLE: { ...COMMON_DEFAULTS, text_size: 14, text_align: 'LEFT', head: true, col_widths: null },
};

/**
 * A line's width and style as drawn: the object's own, else its kind's default (`MEMBER_DEFAULTS`),
 * so the screen, the bar, the export, the thumbnail and the embed read one default per kind.
 */
export function lineLook(e: Pick<Element, 'kind' | 'stroke_width' | 'stroke_style'>): { width: StrokeWidth; style: StrokeStyle } {
  const defaults = Object.hasOwn(MEMBER_DEFAULTS, e.kind) ? MEMBER_DEFAULTS[e.kind] : undefined;
  return {
    width: e.stroke_width ?? (defaults?.stroke_width as StrokeWidth | undefined) ?? 'MEDIUM',
    style: e.stroke_style ?? (defaults?.stroke_style as StrokeStyle | undefined) ?? 'SOLID',
  };
}

/** Whether a member of an object holds its kind's default; a kind or a member not in the table never does. */
export function isDefaultMember(kind: string, member: string, value: unknown): boolean {
  const defaults = Object.hasOwn(MEMBER_DEFAULTS, kind) ? MEMBER_DEFAULTS[kind] : undefined;
  return defaults !== undefined && Object.hasOwn(defaults, member) && defaults[member] === value;
}

const FIELDS = ['kind', 'x', 'y', 'width', 'height', 'text', 'color_token', 'shape', 'from', 'to', 'route', 'start', 'end', 'target', 'locked', 'points', 'pen', 'url', 'group', 'media_id', 'rotation', 'slide', 'text_size', 'text_align',
  'from_side', 'to_side', 'stroke_token', 'stroke_width', 'stroke_style', 'fill', 'rows', 'cols', 'col_widths', 'head'] as const;

/** A table's cells: a nested map keyed by each cell's place, so two people typing in two cells keep both (§3.2). */
const CELLS = 'cells';
/** A table's members: on an object of another kind, which a newer client wrote, kept as they are. */
const TABLE_MEMBERS: ReadonlySet<string> = new Set(['rows', 'cols', 'col_widths', 'head', CELLS]);

/** The keys of the live document alone, never in the saved scene: order, maker, private mode's cover. */
const LIVE_ONLY: ReadonlySet<string> = new Set(['z', 'by', 'covered']);

const KNOWN: ReadonlySet<string> = new Set(['id', 'extra', ...FIELDS]);

type Stored = Y.Map<unknown>;

/** The origin of a seed's change: not the person's, so not theirs to undo. */
const SEEDED = Symbol('seeded');

/**
 * The JSON of one seed's update at most. Measured, an update is about 1.45 times its objects' JSON
 * (`test/fullness.test.ts`), so a part of 256 KiB stays near 0.4 MiB, under half the 1 MiB bound.
 */
const SEED_PART_BYTES = 256 * 1024;

/**
 * Who put an object on the board: the account's identifier, beside `z` in the object's own map and
 * never in the saved scene - the contract has no author per object, so the board says it from the
 * live document alone. An object seeded from a saved scene has none.
 */
const MAKER = 'by';

/** Changes this close together are one step to undo: a drag or a typed word, not every frame of it. */
const CAPTURE_MS = 500;

/** Undo and redo of one device's changes to a board. */
export class BoardHistory {
  readonly #manager: Y.UndoManager;

  constructor(manager: Y.UndoManager) {
    this.#manager = manager;
  }

  get canUndo(): boolean {
    return this.#manager.canUndo();
  }

  get canRedo(): boolean {
    return this.#manager.canRedo();
  }

  /** Answers whether there was a step to undo. */
  undo(): boolean {
    return this.#manager.undo() !== null;
  }

  redo(): boolean {
    return this.#manager.redo() !== null;
  }

  /** Ends the step being captured, so the next change is a step of its own. */
  stopCapturing(): void {
    this.#manager.stopCapturing();
  }

  /** Calls back whenever what can be undone or redone changes; answers the unsubscription. */
  observe(changed: () => void): () => void {
    const events = ['stack-item-added', 'stack-item-popped', 'stack-cleared'] as const;
    for (const event of events) this.#manager.on(event, changed);
    return () => {
      for (const event of events) this.#manager.off(event, changed);
    };
  }

  destroy(): void {
    this.#manager.destroy();
  }
}

/** A board's live document, read and written as objects. */
export class Board {
  readonly doc: Y.Doc;
  readonly #map: Y.Map<Stored>;

  constructor(doc: Y.Doc) {
    this.doc = doc;
    this.#map = doc.getMap<Stored>('elements');
  }

  get size(): number {
    return this.#map.size;
  }

  /** Every object in drawing order, the last on top. */
  elements(): Element[] {
    return new SceneIndex(this.entries()).ordered.slice();
  }

  /** Every object standing on the board with its place in the order, unordered. */
  entries(): Ranked[] {
    const rows: Ranked[] = [];
    this.#map.forEach((stored, id) => {
      if (this.#attached(stored)) rows.push({ z: Number(stored.get('z') ?? 0), element: read(id, stored) });
    });
    return rows;
  }

  /** One object with its place in the order; undefined where it does not stand on the board. */
  entry(id: string): Ranked | undefined {
    const stored = this.#map.get(id);
    return stored && this.#attached(stored) ? { z: Number(stored.get('z') ?? 0), element: read(id, stored) } : undefined;
  }

  /** The account that put the object on the board, when the live document knows it. */
  makerOf(id: string): string | undefined {
    const by = this.#map.get(id)?.get(MAKER);
    return typeof by === 'string' && by !== '' ? by : undefined;
  }

  get(id: string): Element | undefined {
    const stored = this.#map.get(id);
    return stored && this.#attached(stored) ? read(id, stored) : undefined;
  }

  /**
   * Whether an object stands on the board: anything but a connector one of whose ends names an
   * object that is gone. remove() takes such a connector along, but one attached on another device
   * at the same moment, or offline, arrives after the removal - drawn and saved, it would dangle,
   * and the server refuses a scene with a dangling end (`whiteboards.connector_end_unknown`).
   */
  #attached(stored: Stored): boolean {
    if (stored.get('kind') !== 'CONNECTOR') return true;
    return [stored.get('from'), stored.get('to')].every((end) => {
      if (typeof end !== 'string' || end === '') return true;
      const other = this.#map.get(end);
      return other !== undefined && other.get('kind') !== 'CONNECTOR';
    });
  }

  /**
   * The projection the board saves: the objects in drawing order, in the contract's shape, the
   * members this client does not know among them.
   */
  scene(): Element[] {
    return this.elements().map(wire);
  }

  /** Puts an object on top of the others, made by `by` when named. Refused past the board's limit. */
  add(element: Element, by?: string): boolean {
    if (this.#map.size >= MAX_ELEMENTS || this.#map.has(element.id)) return false;
    this.doc.transact(() => {
      const stored = new Y.Map<unknown>();
      write(stored, element);
      stored.set('z', this.#top() + 1);
      if (by) stored.set(MAKER, by);
      this.#map.set(element.id, stored);
    });
    return true;
  }

  /**
   * Changes some fields of an object; `null` clears one. A locked object takes nothing but its
   * lock and a frame's place among the slides, which orders the presentation and changes nothing
   * drawn (W-10): answers whether the change was written.
   */
  update(id: string, patch: Partial<Omit<Element, 'id'>>): boolean {
    const stored = this.#map.get(id);
    if (!stored) return false;
    if (stored.get('locked') === true && Object.keys(patch).some((key) => key !== 'locked' && key !== 'slide')) return false;
    this.doc.transact(() => write(stored, patch));
    return true;
  }

  /** Puts several objects on top of the others in one change, in their order, made by `by` when named. */
  addAll(elements: readonly Element[], by?: string): boolean {
    if (this.#map.size + elements.length > MAX_ELEMENTS || elements.some((e) => this.#map.has(e.id))) return false;
    this.doc.transact(() => {
      let z = this.#top();
      for (const element of elements) {
        const stored = new Y.Map<unknown>();
        write(stored, element);
        stored.set('z', (z += 1));
        if (by) stored.set(MAKER, by);
        this.#map.set(element.id, stored);
      }
    });
    return true;
  }

  /** Puts objects into one new group, or takes them out of theirs with `null`; a locked one keeps its group (W-10). */
  group(ids: readonly string[], group: string | null): void {
    this.doc.transact(() => {
      for (const id of ids) {
        const stored = this.#map.get(id);
        if (!stored || stored.get('kind') === 'CONNECTOR' || stored.get('locked') === true) continue;
        if (group) stored.set('group', group);
        else stored.delete('group');
      }
    });
  }

  /** Moves objects by a distance, together; a locked one stays. */
  move(ids: readonly string[], dx: number, dy: number): void {
    this.doc.transact(() => {
      for (const id of ids) {
        const stored = this.#map.get(id);
        if (!stored || stored.get('locked') === true) continue;
        stored.set('x', Number(stored.get('x') ?? 0) + dx);
        stored.set('y', Number(stored.get('y') ?? 0) + dy);
      }
    });
  }

  /**
   * Takes objects off the board, and every connector attached to one of them; a locked object
   * stays (W-10). A locked connector whose end goes keeps that end free at the point it last had
   * (`specification-client.md` §5.4). Answers what was removed.
   */
  remove(ids: readonly string[]): string[] {
    const gone = new Set(ids.filter((id) => this.#map.has(id) && this.#map.get(id)?.get('locked') !== true));
    this.doc.transact(() => {
      this.#map.forEach((stored, id) => {
        if (stored.get('kind') !== 'CONNECTOR' || gone.has(id)) return;
        const from = gone.has(String(stored.get('from') ?? ''));
        const to = gone.has(String(stored.get('to') ?? ''));
        if (!from && !to) return;
        if (stored.get('locked') !== true) { gone.add(id); return; }
        // Only a locked line that loses an end reads its ends: the eraser removes on every move.
        const line = this.get(id);
        if (!line) return;
        const byId = new Map([line.from, line.to].map((end) => (end ? this.get(end) : undefined)).filter((e): e is Element => !!e).map((e) => [e.id, e]));
        write(stored, freedEnds(line, byId, { from, to }));
      });
      for (const id of gone) this.#map.delete(id);
    });
    return [...gone];
  }

  /** Sets an object's place in the drawing order of its layer (`SceneIndex.zFor`). */
  setZ(id: string, z: number): void {
    this.#map.get(id)?.set('z', z);
  }

  /**
   * A sticky note or a shape becomes the card of the entry it was turned into, in its place: the
   * same identifier, so a connector attached to it stays attached to the card (UC-CNV-02).
   */
  toCard(id: string, entryId: string): boolean {
    const stored = this.#map.get(id);
    if (!stored || (stored.get('kind') !== 'STICKY' && stored.get('kind') !== 'SHAPE')) return false;
    this.doc.transact(() => {
      stored.set('kind', 'CARD');
      stored.set('target', { kind: 'ENTRY', id: entryId });
      stored.delete('text');
      stored.delete('color_token');
      stored.delete('shape');
      const size = DEFAULT_SIZE.CARD;
      stored.set('width', Math.max(Number(stored.get('width') ?? 0), size.width));
      stored.set('height', size.height);
      normaliseMembers(stored);
    });
    return true;
  }

  /**
   * Puts a whole scene in place of what stands, in one change everyone sees at once: an older
   * version brought back (UC-CNV-06). An object still standing keeps who made it. Past the board's
   * limit nothing changes.
   */
  replace(elements: readonly Element[]): boolean {
    if (elements.length > MAX_ELEMENTS) return false;
    this.doc.transact(() => {
      const makers = new Map<string, string>();
      for (const id of this.#map.keys()) {
        const by = this.makerOf(id);
        if (by) makers.set(id, by);
      }
      for (const id of [...this.#map.keys()]) this.#map.delete(id);
      elements.forEach((element, index) => {
        const stored = new Y.Map<unknown>();
        write(stored, element);
        stored.set('z', index);
        const by = makers.get(element.id);
        if (by) stored.set(MAKER, by);
        this.#map.set(element.id, stored);
      });
    });
    return true;
  }

  /**
   * Writes a saved scene into an empty document - the first writer's job, which nobody undoes. It
   * is written in parts of at most `SEED_PART_BYTES` of the objects' JSON, each its own update, so
   * that no update reaches the server's 1 MiB bound (`specification.md` §2.6). An object is never
   * split; one larger than a part goes alone.
   */
  seed(elements: readonly Element[]): boolean {
    if (this.#map.size > 0 || elements.length === 0) return false;
    const all = elements.slice(0, MAX_ELEMENTS);
    const encoder = new TextEncoder();
    let start = 0;
    while (start < all.length) {
      let end = start;
      let bytes = 0;
      while (end < all.length) {
        const size = encoder.encode(JSON.stringify(all[end])).byteLength;
        if (end > start && bytes + size > SEED_PART_BYTES) break;
        bytes += size;
        end++;
      }
      const from = start;
      this.doc.transact(() => {
        for (let index = from; index < end; index++) {
          const element = all[index] as Element;
          const stored = new Y.Map<unknown>();
          write(stored, element);
          stored.set('z', index);
          this.#map.set(element.id, stored);
        }
      }, SEEDED);
      start = end;
    }
    return true;
  }

  /**
   * This device's own changes, to undo and redo. Only changes made here are tracked - another
   * participant's arrive with the connection as their origin and are never undone by this one.
   */
  history(): BoardHistory {
    return new BoardHistory(new Y.UndoManager(this.#map, { captureTimeout: CAPTURE_MS }));
  }

  /**
   * Calls back after every change, local or another writer's, with the objects it touched;
   * `structural` where an object came or went. A connector whose end came or went is among the
   * touched, since whether it stands on the board follows its ends (`#attached`). `own` where the
   * change was made on this device by its person - not another writer's, not a seed. Answers the
   * unsubscription.
   */
  observe(changed: (ids: ReadonlySet<string>, structural: boolean, own: boolean) => void): () => void {
    const handler = (events: Y.YEvent<Y.AbstractType<unknown>>[], transaction: Y.Transaction) => {
      const ids = new Set<string>();
      let structural = false;
      for (const event of events) {
        if (event.target === this.#map) {
          structural = true;
          for (const key of event.changes.keys.keys()) ids.add(key);
        } else {
          const first = event.path[0];
          if (typeof first === 'string') ids.add(first);
        }
      }
      if (structural) {
        const came = new Set(ids);
        this.#map.forEach((stored, id) => {
          if (stored.get('kind') !== 'CONNECTOR') return;
          if (came.has(String(stored.get('from') ?? '')) || came.has(String(stored.get('to') ?? ''))) ids.add(id);
        });
      }
      changed(ids, structural, transaction.local && transaction.origin !== SEEDED);
    };
    this.#map.observeDeep(handler);
    return () => this.#map.unobserveDeep(handler);
  }

  #top(): number {
    let top = 0;
    this.#map.forEach((stored) => (top = Math.max(top, Number(stored.get('z') ?? 0))));
    return top;
  }
}

/**
 * Writes members into an object's map, brought to their stored form: a whole new object before it
 * enters the document (whose map reads nothing yet), a patch's object after.
 */
function write(stored: Stored, patch: Partial<Element>): void {
  const isNew = stored.doc === null;
  const fields = isNew ? normalised(patch) : patch;
  for (const field of FIELDS) {
    if (!(field in fields)) continue;
    const value = fields[field];
    if (value === null || value === undefined) stored.delete(field);
    else stored.set(field, value);
  }
  const isTable = (isNew ? fields.kind : stored.get('kind')) === 'TABLE';
  if (isTable && CELLS in fields) writeCells(stored, fields.cells, isNew);
  // A member this client does not know - in `extra`, or as a scene or a paste carries it - is
  // kept as it came.
  const unknown: Record<string, unknown> = { ...fields.extra };
  for (const [key, value] of Object.entries(fields)) {
    if (!KNOWN.has(key)) unknown[key] = value;
  }
  for (const [key, value] of Object.entries(unknown)) {
    if (LIVE_ONLY.has(key) || KNOWN.has(key) || (isTable && key === CELLS)) continue;
    if (value === undefined) stored.delete(key);
    else stored.set(key, value);
  }
  if (!isNew) normaliseMembers(stored);
}

/**
 * Writes a table's grid into its nested map: only the cells whose words changed, an empty cell as
 * no key, a place past the grid taken out. A change of the table's shape rewrites the keys after it
 * in the same transaction (§3.2).
 */
function writeCells(stored: Stored, cells: unknown, isNew: boolean): void {
  if (!Array.isArray(cells)) { if (cells === null) stored.delete(CELLS); return; }
  let map = stored.get(CELLS);
  if (!(map instanceof Y.Map) || isNew) {
    map = new Y.Map<string>();
    stored.set(CELLS, map);
  }
  const into = map as Y.Map<string>;
  const wanted = new Map<string, string>();
  cells.forEach((row: unknown, r) => {
    if (!Array.isArray(row)) return;
    row.forEach((value: unknown, c) => { if (typeof value === 'string' && value !== '') wanted.set(`${r}:${c}`, storedText(value)); });
  });
  for (const key of [...into.keys()]) if (!wanted.has(key)) into.delete(key);
  for (const [key, value] of wanted) if (into.get(key) !== value) into.set(key, value);
}

/** A table's cells as the live document holds them: a grid of its rows and columns, a missing cell empty. */
function readCells(stored: Stored, rows: number, cols: number): string[][] {
  const held = stored.get(CELLS);
  const at = held instanceof Y.Map
    ? (r: number, c: number) => held.get(`${r}:${c}`)
    : (r: number, c: number) => (Array.isArray(held) && Array.isArray(held[r]) ? (held[r] as unknown[])[c] : undefined);
  return Array.from({ length: rows }, (_, r) => Array.from({ length: cols }, (__, c) => { const value = at(r, c); return typeof value === 'string' ? value : ''; }));
}

/** An object as the contract carries it: the members this client does not know beside the others. */
export function wire(element: Element): Element {
  if (!element.extra) return element;
  const { extra, ...known } = element;
  return { ...extra, ...known } as Element;
}

function read(id: string, stored: Stored): Element {
  const element: Element = {
    id,
    kind: String(stored.get('kind') ?? 'STICKY') as ElementKind,
    x: Number(stored.get('x') ?? 0),
    y: Number(stored.get('y') ?? 0),
    width: Number(stored.get('width') ?? 0),
    height: Number(stored.get('height') ?? 0),
  };
  for (const field of ['text', 'color_token', 'shape', 'from', 'to', 'route', 'start', 'end', 'pen', 'url', 'group', 'media_id', 'text_align', 'from_side', 'to_side', 'stroke_token', 'stroke_width', 'stroke_style', 'fill'] as const) {
    const value = stored.get(field);
    if (typeof value === 'string') (element as unknown as Record<string, unknown>)[field] = value;
  }
  for (const field of ['rotation', 'slide', 'text_size'] as const) {
    const value = stored.get(field);
    if (typeof value === 'number' && Number.isFinite(value)) element[field] = value;
  }
  const target = stored.get('target') as { kind?: string; id?: string; anchor?: string } | undefined;
  if (target && typeof target.id === 'string') {
    element.target = { kind: typeof target.kind === 'string' ? target.kind : 'ENTRY', id: target.id };
    if (typeof target.anchor === 'string') element.target.anchor = target.anchor;
  }
  if (stored.get('locked') === true) element.locked = true;
  const points = stored.get('points');
  if (Array.isArray(points)) element.points = points.map(Number);
  if (element.kind === 'TABLE') {
    const { rows, cols } = tableShape({ rows: stored.get('rows') as number, cols: stored.get('cols') as number });
    Object.assign(element, { rows, cols, cells: readCells(stored, rows, cols) });
    const widths = stored.get('col_widths');
    if (Array.isArray(widths)) element.col_widths = widths.map(Number);
    if (stored.get('head') === false) element.head = false;
  }
  let extra: Record<string, unknown> | undefined;
  stored.forEach((value, key) => {
    const isTables = TABLE_MEMBERS.has(key);
    if (LIVE_ONLY.has(key) || (element.kind === 'TABLE' ? KNOWN.has(key) || isTables : KNOWN.has(key) && !isTables)) return;
    (extra ??= {})[key] = value;
  });
  if (extra) element.extra = extra;
  return element;
}

/** A new identifier for an object, shaped as a reference's anchor. */
export function elementId(random: () => string = () => crypto.randomUUID()): string {
  return random().replaceAll('-', '').slice(0, 20);
}
