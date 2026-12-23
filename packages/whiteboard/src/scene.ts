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
import { MAX_COLS, MAX_ROWS, NEW_COL_WIDTH, TABLE_EDIT, columnWidth, gridOf, tableShape, type TableEdit } from './table.ts';
import { Facilitation, isPrivateOn } from './facilitation.ts';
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
   * The account that put a covered note, shape or text, in the saved scene only (`Board.scene`):
   * what draws the saved scene before the live document covers it as the live document does.
   */
  covered_by?: string;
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
 * so the screen, the bar, the export, the thumbnail and the embed read one default per kind. A
 * marker has no line style: it is solid whatever an older client or a file stored.
 */
export function lineLook(e: Pick<Element, 'kind' | 'pen' | 'stroke_width' | 'stroke_style'>): { width: StrokeWidth; style: StrokeStyle } {
  const defaults = Object.hasOwn(MEMBER_DEFAULTS, e.kind) ? MEMBER_DEFAULTS[e.kind] : undefined;
  const isMarker = e.kind === 'STROKE' && e.pen === 'HIGHLIGHTER';
  return {
    width: e.stroke_width ?? (defaults?.stroke_width as StrokeWidth | undefined) ?? 'MEDIUM',
    style: isMarker ? 'SOLID' : e.stroke_style ?? (defaults?.stroke_style as StrokeStyle | undefined) ?? 'SOLID',
  };
}

/** Whether a member of an object holds its kind's default; a kind or a member not in the table never does. */
export function isDefaultMember(kind: string, member: string, value: unknown): boolean {
  const defaults = Object.hasOwn(MEMBER_DEFAULTS, kind) ? MEMBER_DEFAULTS[kind] : undefined;
  return defaults !== undefined && Object.hasOwn(defaults, member) && defaults[member] === value;
}

const FIELDS = ['kind', 'x', 'y', 'width', 'height', 'text', 'color_token', 'shape', 'from', 'to', 'route', 'start', 'end', 'target', 'locked', 'points', 'pen', 'url', 'group', 'media_id', 'rotation', 'slide', 'text_size', 'text_align',
  'from_side', 'to_side', 'stroke_token', 'stroke_width', 'stroke_style', 'fill', 'rows', 'cols', 'col_widths', 'head'] as const;

/**
 * A table in the live document (`specification-client.md` §3.2): its rows' and its columns' ids in
 * order, its cells in a nested map keyed `<row id>:<column id>` and its columns' widths in one keyed
 * by column id. A row put in moves no cell's key, so words written by another person at the same
 * moment stay with their row. The ids never reach the saved scene, which `read` projects.
 */
const ROW_IDS = 'row_ids';
const COL_IDS = 'col_ids';
const CELLS = 'cells';
const WIDTHS = 'col_widths';
/** A table's members the live document holds as its ids, never as the wire's values. */
const GRID: ReadonlySet<string> = new Set(['rows', 'cols', CELLS, WIDTHS]);
/** A table's keys of the live document alone. */
const TABLE_LIVE: ReadonlySet<string> = new Set([ROW_IDS, COL_IDS]);
/** A table's members: on an object of another kind, which a newer client wrote, kept as they are. */
const TABLE_MEMBERS: ReadonlySet<string> = new Set(['rows', 'cols', 'col_widths', 'head', CELLS]);

/** The keys of the live document alone, never in the saved scene: order, maker, private mode's cover. */
const LIVE_ONLY: ReadonlySet<string> = new Set(['z', 'by', 'covered']);

/**
 * Private mode's cover as the saved scene carries it (`Board.scene`): the live document holds it as
 * `covered` and `by`, so a scene's or a paste's `covered_by` is never written into an object.
 */
const COVERED_BY = 'covered_by';

const KNOWN: ReadonlySet<string> = new Set(['id', 'extra', COVERED_BY, ...FIELDS]);

type Stored = Y.Map<unknown>;

/** The origin of a seed's change: not the person's, so not theirs to undo. */
const SEEDED = Symbol('seeded');

/** Whether a live change is a seed's: not the person's to keep or count (`LiveDocument`, `unkept`). */
export function isSeed(origin: unknown): boolean {
  return origin === SEEDED;
}
/** The origin of a table settled after another writer's change (`Board.settleTable`): nobody's to undo. */
const SETTLED = Symbol('settled');
/** The origin of a maker named after the putting (`Board.claim`): nobody's to undo. */
const CLAIMED = Symbol('claimed');

/**
 * The JSON of one seed's update at most. Measured, an update is about 1.45 times its objects' JSON
 * (`test/fullness.test.ts`), so a part of 256 KiB stays near 0.4 MiB, under half the 1 MiB bound.
 */
const SEED_PART_BYTES = 256 * 1024;

/** The key of the `seeding` map: the client identifier of a seed whose last part has not been written. */
const SEEDER = 'by';

/**
 * Who put an object on the board: the account's identifier, beside `z` in the object's own map and
 * never in the saved scene - the contract has no author per object, so the board says it from the
 * live document alone. An object seeded from a saved scene has none.
 */
const MAKER = 'by';

/** Private mode's cover on an object, in its own map beside `by` (`Facilitation.reveal`). */
const COVER = 'covered';
/** The kinds private mode covers: the ones whose words are a person's thought (§10.2). */
const COVERED_KINDS: ReadonlySet<string> = new Set(['STICKY', 'SHAPE', 'TEXT']);

/** The maker a saved scene names for a covered object (`covered_by`), where its kind may be covered. */
function coverOf(e: Element): string | undefined {
  return COVERED_KINDS.has(e.kind) && typeof e.covered_by === 'string' && e.covered_by !== '' ? e.covered_by : undefined;
}

/** Changes this close together are one step to undo: a drag or a typed word, not every frame of it. */
const CAPTURE_MS = 500;

type StackItem = Y.UndoManager['undoStack'][number];

/** One step in a board's history, as `BoardHistory.mark` hands it: opaque to its holder. */
export type HistoryStep = { readonly __step: unique symbol };

/**
 * The place of the lowest step on a stack that took an item away, Infinity for none. The steps'
 * deletions are sorted once, on the first question of a call: `canUndo` asks for items of every
 * step, and reading the stack for each would cost steps squared.
 */
export function lowestDeleting(stack: readonly StackItem[]): (id: Y.ID) => number {
  let byClient: Map<number, { clock: number; end: number; at: number; reach: number }[]> | undefined;
  const index = () => {
    const built = new Map<number, { clock: number; end: number; at: number; reach: number }[]>();
    stack.forEach((each, at) => {
      for (const [client, ranges] of each.deletions.clients) {
        const list = built.get(client) ?? [];
        built.set(client, list);
        for (const { clock, len } of ranges) list.push({ clock, end: clock + len, at, reach: 0 });
      }
    });
    for (const list of built.values()) {
      list.sort((a, b) => a.clock - b.clock);
      // `reach`: the furthest end of a range starting here or before, so the search back stops.
      let reach = 0;
      for (const range of list) range.reach = reach = Math.max(reach, range.end);
    }
    return built;
  };
  return (id) => {
    const list = (byClient ??= index()).get(id.client);
    if (!list) return Infinity;
    let after = 0;
    for (let to = list.length; after < to;) {
      const mid = (after + to) >> 1;
      if (list[mid]!.clock <= id.clock) after = mid + 1;
      else to = mid;
    }
    let lowest = Infinity;
    for (let at = after - 1; at >= 0 && list[at]!.reach > id.clock; at -= 1) {
      if (list[at]!.end > id.clock) lowest = Math.min(lowest, list[at]!.at);
    }
    return lowest;
  };
}

/** Undo and redo of one device's changes to a board. */
export class BoardHistory {
  readonly #manager: Y.UndoManager;
  readonly #observers = new Set<() => void>();
  /** True while `undoStep` runs the manager with the other steps set aside. */
  #alone = false;
  /** Whether the manager's own call threw in the last `#run`, not a listener as its change ended. */
  #threw = false;
  /** Set while `#run`'s change is open: a step popped there has no redo yet, so listeners wait. */
  #running = false;
  #toTell = false;
  readonly #after: ((transaction: Y.Transaction, now: number) => void) | undefined;

  /**
   * `after`: written at the end of every undo and redo, in its change (`#run`) - where a cover comes
   * back, private mode switched on, so no device draws the covered words before it arrives (§10.2).
   */
  constructor(manager: Y.UndoManager, after?: (transaction: Y.Transaction, now: number) => void) {
    this.#manager = manager;
    this.#after = after;
    const tell = () => {
      if (this.#alone) return;
      if (this.#running) this.#toTell = true;
      else this.#tell();
    };
    // `stack-item-updated`: an own change merged into the step being captured adds no step, and
    // can leave an older one with nothing to change.
    for (const event of ['stack-item-added', 'stack-item-updated', 'stack-item-popped', 'stack-cleared'] as const) manager.on(event, tell);
  }

  #tell(): void {
    for (const changed of [...this.#observers]) changed();
  }

  /**
   * The manager's undo of the top step. One whose members were collected with a copy of their
   * object another replaced makes the manager throw once it has taken the step off (yjs 13.6,
   * `redoItem`): answered by whether an own copy was put back before, `undefined` for none. That
   * throw comes from the manager's call before it sets `currStackItem`; a listener's throw - a
   * board listener's as the change ends, a history listener's after it (`#run`) - is the caller's. The first leaves `currStackItem` set, and the manager pops no step while one is, so it
   * is cleared before the throw: the next Ctrl+Z undoes the next step.
   */
  #pop(now: number): boolean | undefined {
    const { doc, undoStack } = this.#manager;
    const steps = undoStack.length;
    const clock = Y.getState(doc.store, doc.clientID);
    try {
      return this.#run('undoing', now) !== null;
    } catch (error) {
      if (error instanceof TypeError && this.#threw && undoStack.length < steps && this.#manager.currStackItem === null) {
        return Y.getState(doc.store, doc.clientID) !== clock ? true : undefined;
      }
      this.#manager.currStackItem = null;
      throw error;
    }
  }

  /**
   * The manager's undo or redo and `#after` in one change of the manager's origin: the manager's
   * own change runs inside it (yjs 13.6, `transact` joins an open transaction), and records its
   * step from it once it ends (`afterTransactionHandler`). The manager clears `undoing` or
   * `redoing` as its call returns, before that end, so they are set again until then - the step
   * goes on the other stack as it did without the outer change.
   */
  #run(kind: 'undoing' | 'redoing', now: number): StackItem | null {
    const manager = this.#manager;
    let popped: StackItem | null = null;
    this.#threw = false;
    this.#running = true;
    this.#toTell = false;
    try {
      manager.doc.transact((transaction) => {
        try {
          popped = kind === 'undoing' ? manager.undo() : manager.redo();
        } catch (error) {
          this.#threw = true;
          throw error;
        } finally {
          manager[kind] = true;
          this.#after?.(transaction, now);
        }
      }, manager);
    } finally {
      manager[kind] = false;
      this.#running = false;
    }
    if (this.#toTell) this.#tell();
    return popped;
  }

  /** Whether a step is there whose undo changes the board: Ctrl+Z goes past those that would not. */
  get canUndo(): boolean {
    const stack = this.#manager.undoStack;
    const below = lowestDeleting(stack);
    const redo = lowestDeleting(this.#manager.redoStack);
    for (let at = stack.length - 1; at >= 0; at -= 1) {
      if (this.#changes(stack[at]!, (id) => below(id) < at || redo(id) < Infinity)) return true;
    }
    return false;
  }

  get canRedo(): boolean {
    return this.#manager.canRedo();
  }

  /**
   * Answers whether a step changed the board; one that changes nothing is passed and dropped, and
   * so is one the manager cannot undo (`#pop`); the manager tells no listener of that, so this does.
   */
  undo(now = 0): boolean {
    let dropped = false;
    for (;;) {
      const changed = this.#pop(now);
      if (changed !== undefined) {
        if (dropped) this.#tell();
        return changed;
      }
      dropped = true;
    }
  }

  redo(now = 0): boolean {
    return this.#run('redoing', now) !== null;
  }

  /** How many steps there are to undo: taken before an act, for `mark`. */
  get size(): number {
    return this.#manager.undoStack.length;
  }

  /**
   * The step an act just added, read after its closing `stopCapturing`, or nothing where the act
   * added none - `before` is `size` taken before it. Without the check a message would name an
   * older step.
   */
  mark(before: number): HistoryStep | undefined {
    const stack = this.#manager.undoStack;
    return stack.length > before ? (stack[stack.length - 1] as unknown as HistoryStep) : undefined;
  }

  /** Whether the step is still on the undo stack, whether or not its undo would change the board. */
  has(step: HistoryStep): boolean {
    return this.#manager.undoStack.includes(step as never);
  }

  /** Whether the step is still there and its undo by `undoStep` would change the board. */
  holds(step: HistoryStep): boolean {
    const redo = lowestDeleting(this.#manager.redoStack);
    return this.#manager.undoStack.includes(step as never) && this.#changes(step as unknown as StackItem, (id) => redo(id) < Infinity);
  }

  /**
   * Undoes the one step, wherever it stands, and keeps the others: the manager runs with it alone on
   * the stack, since one that changes nothing makes the manager go on to the next. Answers false
   * when it is no longer there or changed nothing, and is then dropped. Listeners hear nothing of
   * the stack set aside, and once afterwards: the step has left it either way, though a step
   * dropped fires no event.
   */
  undoStep(step: HistoryStep, now = 0): boolean {
    const stack = this.#manager.undoStack;
    const at = stack.indexOf(step as never);
    if (at < 0) return false;
    stack.splice(at, 1);
    const rest = stack.splice(0);
    stack.push(step as never);
    this.#alone = true;
    let changed: boolean;
    try {
      changed = this.#pop(now) ?? false;
    } finally {
      stack.unshift(...rest);
      this.#alone = false;
    }
    // Outside the `finally`: a listener that throws must not replace what the undo itself threw.
    this.#tell();
    return changed;
  }

  /**
   * Whether undoing the step changes the document, read without changing it, by the manager's own
   * rule (`popStackItem` and `redoItem`, yjs 13.6): one of its insertions still stands, or one of
   * its deletions can be put back - its parent stands or is put back with it, and no later value
   * on its key stands that the manager would not pass. `held` answers whether a step the manager
   * holds while it undoes this one took the item away: one under it on the undo stack for Ctrl+Z,
   * none there for `undoStep`, or one on the redo stack.
   */
  #changes(step: StackItem, held: (id: Y.ID) => boolean): boolean {
    const { doc: { store }, scope } = this.#manager;
    // An item of another map the step's change wrote - private mode beside a restore - is no undo's.
    const inScope = (item: Y.Item) => scope.some((type) => type instanceof Y.AbstractType && Y.isParentOf(type, item));
    const any = (set: typeof step.insertions, holds: (item: Y.Item) => boolean): boolean => {
      for (const [client, ranges] of set.clients) {
        const structs = store.clients.get(client);
        if (!structs) continue;
        for (const { clock, len } of ranges) {
          for (let at = Y.findIndexSS(structs, clock); at < structs.length && structs[at]!.id.clock < clock + len; at += 1) {
            const struct = structs[at];
            if (struct instanceof Y.Item && inScope(struct) && holds(struct)) return true;
          }
        }
      }
      return false;
    };
    const stands = (item: Y.Item): boolean => {
      let current: Y.Item | Y.GC = item;
      while (current instanceof Y.Item && current.redone !== null) current = Y.getItem(store, current.redone);
      return current instanceof Y.Item && !current.deleted;
    };
    // A later value the manager passes: put back already, taken away by this step, or taken away by
    // a step it still holds. One that stands was taken away by none, so the stacks are read last.
    const passes = (later: Y.Item): boolean => later.redone !== null || Y.isDeleted(step.insertions, later.id) ||
      (later.deleted && held(later.id));
    const putBack = (item: Y.Item): boolean => {
      if (item.redone !== null) return true;
      const parent = (item.parent as Y.AbstractType<unknown>)._item;
      if (parent !== null && parent.deleted && parent.redone === null &&
        (!Y.isDeleted(step.deletions, parent.id) || Y.isDeleted(step.insertions, parent.id) || !putBack(parent))) return false;
      if (item.parentSub === null) return true;
      let left = item;
      while (left.right !== null && passes(left.right)) {
        let next: Y.Item | Y.GC = left.right;
        while (next instanceof Y.Item && next.redone !== null) next = Y.getItem(store, next.redone);
        // A copy collected with its object: the manager throws there and puts nothing back (`undo`).
        if (!(next instanceof Y.Item)) return false;
        left = next;
      }
      return left.right === null;
    };
    return any(step.insertions, stands) ||
      any(step.deletions, (item) => item.deleted && !Y.isDeleted(step.insertions, item.id) && putBack(item));
  }

  /** Ends the step being captured, so the next change is a step of its own. */
  stopCapturing(): void {
    this.#manager.stopCapturing();
  }

  /** Calls back whenever what can be undone or redone changes; answers the unsubscription. */
  observe(changed: () => void): () => void {
    const own = () => changed();
    this.#observers.add(own);
    return () => this.#observers.delete(own);
  }

  destroy(): void {
    this.#manager.destroy();
  }
}

/** A board's live document, read and written as objects. */
export class Board {
  readonly doc: Y.Doc;
  readonly #map: Y.Map<Stored>;
  readonly #seeding: Y.Map<number>;

  constructor(doc: Y.Doc) {
    this.doc = doc;
    this.#map = doc.getMap<Stored>('elements');
    this.#seeding = doc.getMap<number>('seeding');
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
   * members this client does not know among them, and a covered object's maker as `covered_by`, so
   * the cover is in the same save as the words and gone in the save after *Reveal*.
   */
  scene(): Element[] {
    const isPrivate = isPrivateOn(this.doc);
    return this.elements().map((element) => {
      const by = isPrivate && this.carriesCover(element.id) ? this.makerOf(element.id) : undefined;
      return by ? { ...wire(element), [COVERED_BY]: by } : wire(element);
    });
  }

  /** Whether any object may be covered now: private mode is on. */
  get mayCover(): boolean {
    return isPrivateOn(this.doc);
  }

  /**
   * Whether private mode covers the object's words for everyone but its maker: put while it was
   * on, and it is on still - a cover that arrived after *Reveal* covers nothing.
   */
  isCovered(id: string): boolean {
    return this.carriesCover(id) && isPrivateOn(this.doc);
  }

  /** Whether the object was put covered, whether private mode is on in this document or not. */
  carriesCover(id: string): boolean {
    return this.#map.get(id)?.get(COVER) === true;
  }

  /**
   * Names `by` as the maker of those objects that have none, or whose maker is still `guessed`: put
   * before this device knew its person, so a cover counts for the others only and the save names
   * its maker (§10.2).
   */
  claim(ids: readonly string[], by: string, guessed?: string): void {
    this.doc.transact(() => {
      for (const id of ids) {
        const stored = this.#map.get(id);
        const maker = stored?.get(MAKER);
        if (stored && (maker === undefined || (guessed !== undefined && maker === guessed && maker !== by))) stored.set(MAKER, by);
      }
    }, CLAIMED);
  }

  /** Takes private mode's cover off every object that carries one. */
  uncoverAll(): void {
    this.doc.transact(() => this.#map.forEach((stored) => { if (stored.has(COVER)) stored.delete(COVER); }));
  }

  /**
   * Puts an object on top of the others, made by `by` when named, covered when private mode is on
   * and it is a note, a shape or a text. Refused past the board's limit.
   */
  add(element: Element, by?: string, covered = false): boolean {
    if (this.#map.size >= MAX_ELEMENTS || this.#map.has(element.id)) return false;
    this.doc.transact(() => {
      const stored = new Y.Map<unknown>();
      write(stored, element);
      stored.set('z', this.#top() + 1);
      if (by) stored.set(MAKER, by);
      if (covered && COVERED_KINDS.has(element.kind)) stored.set(COVER, true);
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

  /**
   * Puts several objects on top of the others in one change, in their order, as `add` puts one.
   * `covers`: copies of covered objects by their id, each with the maker of its original, covered
   * for the same people as the original (§10.2).
   */
  addAll(elements: readonly Element[], by?: string, covered = false, covers: ReadonlyMap<string, string> = new Map()): boolean {
    if (this.#map.size + elements.length > MAX_ELEMENTS || elements.some((e) => this.#map.has(e.id))) return false;
    this.doc.transact(() => {
      let z = this.#top();
      for (const element of elements) {
        const stored = new Y.Map<unknown>();
        write(stored, element);
        stored.set('z', (z += 1));
        const maker = covers.get(element.id) ?? by;
        if (maker) stored.set(MAKER, maker);
        if ((covered || covers.has(element.id)) && COVERED_KINDS.has(element.kind)) stored.set(COVER, true);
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
   * version brought back (UC-CNV-06). An object still standing keeps who made it. An object the
   * scene names covered (`covered_by`) is covered by that maker, and private mode is on again where a
   * *Reveal* ended it, as a seed of the same scene turns it on: the version's words may be ones its
   * maker changed or removed before the *Reveal*, which nobody else saw. Private mode is no part of
   * the step: its undo leaves it on, as only *Reveal* ends it. Past the board's limit nothing changes.
   */
  replace(elements: readonly Element[], now = 0): boolean {
    if (elements.length > MAX_ELEMENTS) return false;
    const firstMaker = elements.map(coverOf).find((by) => by !== undefined);
    this.doc.transact(() => {
      if (firstMaker) new Facilitation(this.doc).holdPrivate(firstMaker, now);
      const isPrivate = isPrivateOn(this.doc);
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
        const cover = isPrivate ? coverOf(element) : undefined;
        const by = cover ?? makers.get(element.id);
        if (by) stored.set(MAKER, by);
        if (cover) stored.set(COVER, true);
        this.#map.set(element.id, stored);
      });
    });
    return true;
  }

  /**
   * Writes a saved scene into an empty document - the first writer's job, which nobody undoes. It
   * is written in parts of at most `SEED_PART_BYTES` of the objects' JSON, each its own update, so
   * that no update reaches the server's 1 MiB bound (`specification.md` §2.6). An object is never
   * split; one larger than a part goes alone. `besideOwn`: the server handed out nothing, and what
   * the document holds is this device's own, put before - it stays, over the saved scene.
   */
  seed(elements: readonly Element[], now = 0, besideOwn = false): boolean {
    if ((this.#map.size > 0 && !besideOwn) || elements.length === 0) return false;
    this.#seedParts(elements, false, now);
    return true;
  }

  /**
   * The client whose seed in parts has not yet written its last part, while its marker stands in
   * the live document's `seeding` map - never in an object, never in the saved scene. While it
   * stands the board is not whole, and nobody saves it (`specification-client.md` §3.5).
   */
  get seeder(): number | undefined {
    const by = this.#seeding.get(SEEDER);
    return typeof by === 'number' ? by : undefined;
  }

  /** Calls back when a seed's marker comes or goes; answers the unsubscription. */
  observeSeeding(changed: () => void): () => void {
    this.#seeding.observe(changed);
    return () => this.#seeding.unobserve(changed);
  }

  /**
   * A seed whose seeder left before its last part: the saved scene seeded again in its place,
   * replacing the parts that arrived and whatever was written over them meanwhile.
   */
  reseed(elements: readonly Element[], now = 0): boolean {
    if (elements.length === 0) return false;
    this.#seedParts(elements, true, now);
    return true;
  }

  /**
   * The seed's parts, each its own update; where there are several, the first sets this client's
   * marker and the last takes it away, so a document that holds only some of them says so. A saved
   * scene that names covered objects (`covered_by`) seeds them covered by their makers, with private
   * mode on from the first part, before any covered object is written (§10.2).
   */
  #seedParts(elements: readonly Element[], over: boolean, now: number): void {
    const own = over ? [] : [...this.#map.values()];
    const all = elements.filter((e) => over || !this.#map.has(e.id)).slice(0, MAX_ELEMENTS - own.length);
    const firstMaker = all.map(coverOf).find((by) => by !== undefined);
    const encoder = new TextEncoder();
    const sizeOf = (value: unknown) => encoder.encode(JSON.stringify(value)).byteLength;
    const parts: (() => void)[] = [];
    let start = 0;
    while (start < all.length) {
      const first = all[start] as Element;
      // A table larger than a part on its own - 2,000 cells of long words - is seeded in parts too.
      if (first.kind === 'TABLE' && sizeOf(first) + idBytes(first) > SEED_PART_BYTES) {
        parts.push(...this.#tableParts(first, start, sizeOf));
        start++;
        continue;
      }
      let end = start;
      let bytes = 0;
      while (end < all.length) {
        const next = all[end] as Element;
        const size = sizeOf(next) + idBytes(next);
        if (end > start && (bytes + size > SEED_PART_BYTES || (next.kind === 'TABLE' && size > SEED_PART_BYTES))) break;
        bytes += size;
        end++;
      }
      const from = start;
      parts.push(() => {
        for (let index = from; index < end; index++) {
          const element = all[index] as Element;
          const stored = new Y.Map<unknown>();
          write(stored, element);
          stored.set('z', index);
          const maker = coverOf(element);
          if (maker) { stored.set(MAKER, maker); stored.set(COVER, true); }
          this.#map.set(element.id, stored);
        }
      });
      start = end;
    }
    const marked = parts.length > 1;
    parts.forEach((part, index) => {
      this.doc.transact(() => {
        if (index === 0) {
          if (over) for (const id of [...this.#map.keys()]) this.#map.delete(id);
          if (marked) this.#seeding.set(SEEDER, this.doc.clientID);
          else if (over) this.#seeding.delete(SEEDER);
          // Private mode's start takes off every cover; a copy put covered before keeps its own.
          const covered = own.filter((stored) => stored.get(COVER) === true);
          if (firstMaker && !isPrivateOn(this.doc)) new Facilitation(this.doc).startPrivate(this, firstMaker, now);
          for (const stored of covered) stored.set(COVER, true);
          for (const stored of own) stored.set('z', Number(stored.get('z') ?? 0) + all.length);
        }
        part();
        if (marked && index === parts.length - 1) this.#seeding.delete(SEEDER);
      }, SEEDED);
    });
  }

  /**
   * One table's seed in updates of a part's size at most: the table with the rows that fit, then
   * the other rows' cells by their ids. The server takes no update past 1 MiB (`realtime.update_too_large`).
   */
  #tableParts(table: Element, z: number, sizeOf: (value: unknown) => number): (() => void)[] {
    const grid = normalised(table).cells ?? [];
    const rowBytes = grid.map((row) => sizeOf(row) + 28 * row.length);
    let fit = 0;
    let bytes = sizeOf({ ...table, cells: [] }) + idBytes({ ...table, cells: [] });
    while (fit < grid.length && (fit === 0 || bytes + (rowBytes[fit] ?? 0) <= SEED_PART_BYTES)) bytes += rowBytes[fit++] ?? 0;
    const stored = new Y.Map<unknown>();
    const parts: (() => void)[] = [() => {
      write(stored, { ...table, cells: grid.map((row, r) => (r < fit ? row : row.map(() => ''))) });
      stored.set('z', z);
      this.#map.set(table.id, stored);
    }];
    let row = fit;
    while (row < grid.length) {
      const from = row;
      let part = 0;
      while (row < grid.length && (row === from || part + (rowBytes[row] ?? 0) <= SEED_PART_BYTES)) part += rowBytes[row++] ?? 0;
      const to = row;
      parts.push(() => {
        // Read when the part runs: the first part made the ids.
        const rowIds = idsOf(stored, ROW_IDS);
        const colIds = idsOf(stored, COL_IDS);
        const cells = stored.get(CELLS) as Y.Map<string>;
        for (let r = from; r < to; r++) {
          (grid[r] ?? []).forEach((value, c) => { if (value !== '' && rowIds[r] && colIds[c]) cells.set(`${rowIds[r]}:${colIds[c]}`, value); });
        }
      });
    }
    return parts;
  }

  /**
   * This device's own changes, to undo and redo. Only changes made here are tracked - another
   * participant's arrive with the connection as their origin and are never undone by this one.
   */
  history(): BoardHistory {
    return new BoardHistory(new Y.UndoManager(this.#map, { captureTimeout: CAPTURE_MS }), (transaction, now) => this.#holdCovers(transaction, now));
  }

  /**
   * Private mode switched on where an undo or a redo, running in `transaction`, put a cover back
   * while it is off: only *Reveal* takes a cover off (§10.2). The cover's maker is named as the one
   * who switched it on, as a restore names the version's.
   */
  #holdCovers(transaction: Y.Transaction, now: number): void {
    if (isPrivateOn(this.doc)) return;
    const from = transaction.beforeState.get(this.doc.clientID) ?? 0;
    for (const stored of this.#map.values()) {
      const cover = stored._map.get(COVER);
      if (!cover || cover.deleted || cover.id.client !== this.doc.clientID || cover.id.clock < from) continue;
      new Facilitation(this.doc).holdPrivate(String(stored.get(MAKER) ?? ''), now);
      return;
    }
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
      changed(ids, structural, transaction.local && transaction.origin !== SEEDED && transaction.origin !== SETTLED);
    };
    this.#map.observeDeep(handler);
    return () => this.#map.unobserveDeep(handler);
  }

  /**
   * A table after another writer's change (`specification-client.md` §3.2): a row or a column past
   * the limits that holds no words is taken out, and a cell or a width whose row or column was taken
   * out goes with it. None of it is in the saved scene, so nothing is saved for it and nobody undoes
   * it. Answers how many rows and columns past the limits hold words: kept, not drawn, not saved.
   */
  settleTable(id: string): number {
    const stored = this.#map.get(id);
    if (!stored || stored.get('kind') !== 'TABLE') return 0;
    const rowIds = idsOf(stored, ROW_IDS);
    const colIds = idsOf(stored, COL_IDS);
    const cells = stored.get(CELLS);
    const widths = stored.get(WIDTHS);
    const rowSet = new Set(rowIds);
    const colSet = new Set(colIds);
    const worded = new Set<string>();
    const orphans: string[] = [];
    if (cells instanceof Y.Map) {
      for (const key of cells.keys()) {
        const [row = '', col = ''] = key.split(':');
        if (!rowSet.has(row) || !colSet.has(col)) orphans.push(key);
        else { worded.add(row); worded.add(col); }
      }
    }
    const lonely = widths instanceof Y.Map ? [...widths.keys()].filter((key) => !colSet.has(key)) : [];
    const rowsPast = rowIds.slice(MAX_ROWS);
    const colsPast = colIds.slice(MAX_COLS);
    const emptyPast = [...rowsPast, ...colsPast].filter((line) => !worded.has(line));
    if (orphans.length > 0 || lonely.length > 0 || emptyPast.length > 0) {
      this.doc.transact(() => {
        for (const key of orphans) (cells as Y.Map<string>).delete(key);
        for (const key of lonely) (widths as Y.Map<number>).delete(key);
        for (const [key, past] of [[ROW_IDS, rowsPast], [COL_IDS, colsPast]] as const) {
          const order = stored.get(key) as Y.Array<string>;
          for (const line of past) {
            if (worded.has(line)) continue;
            const at = order.toArray().indexOf(line);
            if (at >= 0) order.delete(at, 1);
            if (key === COL_IDS && widths instanceof Y.Map) widths.delete(line);
          }
        }
      }, SETTLED);
    }
    return [...rowsPast, ...colsPast].filter((line) => worded.has(line)).length;
  }

  /**
   * A table's rows' and columns' ids in order (§3.2): `shown` the ones drawn and saved, within the
   * limits, `all` with those past them. Undefined where the object is no table of this document.
   */
  lines(id: string): { rows: string[]; cols: string[]; allRows: string[]; allCols: string[] } | undefined {
    const stored = this.#map.get(id);
    if (!stored || stored.get('kind') !== 'TABLE') return undefined;
    const allRows = idsOf(stored, ROW_IDS);
    const allCols = idsOf(stored, COL_IDS);
    return { rows: allRows.slice(0, MAX_ROWS), cols: allCols.slice(0, MAX_COLS), allRows, allCols };
  }

  /**
   * Writes one cell by its row's and column's ids (§3.2), also one past the limits, which stays
   * unsaved until it stands again. Answers whether both lines exist and the table takes words.
   */
  setCell(id: string, row: string, col: string, text: string): boolean {
    const stored = this.#map.get(id);
    if (!stored || stored.get('kind') !== 'TABLE' || stored.get('locked') === true) return false;
    if (!idsOf(stored, ROW_IDS).includes(row) || !idsOf(stored, COL_IDS).includes(col)) return false;
    this.doc.transact(() => {
      const cells = nested(stored, CELLS, () => new Y.Map<unknown>()) as Y.Map<string>;
      const value = normalised({ kind: 'TABLE', rows: 1, cols: 1, cells: [[text]] }).cells?.[0]?.[0] ?? '';
      const key = `${row}:${col}`;
      if (value === '') cells.delete(key);
      else cells.set(key, value);
    });
    return true;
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
  const isTable = (isNew ? fields.kind : stored.get('kind')) === 'TABLE';
  for (const field of FIELDS) {
    if (!(field in fields) || (isTable && GRID.has(field))) continue;
    const value = fields[field];
    if (value === null || value === undefined) stored.delete(field);
    else stored.set(field, value);
  }
  if (isTable) writeGrid(stored, fields, isNew);
  // A member this client does not know - in `extra`, or as a scene or a paste carries it - is
  // kept as it came.
  const unknown: Record<string, unknown> = { ...fields.extra };
  for (const [key, value] of Object.entries(fields)) {
    if (!KNOWN.has(key)) unknown[key] = value;
  }
  for (const [key, value] of Object.entries(unknown)) {
    if (LIVE_ONLY.has(key) || KNOWN.has(key) || (isTable && (key === CELLS || TABLE_LIVE.has(key)))) continue;
    if (value === undefined) stored.delete(key);
    else stored.set(key, value);
  }
  if (!isNew) normaliseMembers(stored, true);
}

/** A new id of a table's row or column: unique within its table, never in the saved scene. */
function lineId(): string {
  return crypto.randomUUID().replaceAll('-', '').slice(0, 12);
}

/** A table's row or column ids, in order. */
function idsOf(stored: Stored, key: string): string[] {
  const held = stored.get(key);
  return held instanceof Y.Array ? (held.toArray() as string[]) : [];
}

/** A nested type of a table's map, made where it is missing. */
function nested<T extends Y.Array<string> | Y.Map<unknown>>(stored: Stored, key: string, make: () => T): T {
  // A map not yet in a document reads nothing (and Yjs warns of the read): a new one is made.
  const held = stored.doc === null ? undefined : stored.get(key);
  if (held instanceof Y.AbstractType) return held as T;
  const made = make();
  stored.set(key, made);
  return made;
}

/** How much a table's ids add to its JSON in the live document: each row's and column's id and each written cell's key. */
function idBytes(e: Element): number {
  if (e.kind !== 'TABLE') return 0;
  const written = (e.cells ?? []).reduce((n, row) => n + (Array.isArray(row) ? row.filter((v) => v !== '').length : 0), 0);
  return 16 * ((e.rows ?? 0) + (e.cols ?? 0)) + 28 * written;
}

/** A table's grid as the live document holds it. */
interface LiveGrid { rowIds: string[]; colIds: string[]; grid: Pick<Element, 'rows' | 'cols' | 'cells' | 'col_widths'> }

/**
 * A table's projection (§3.2): the first 100 rows and 20 columns in their order, at least one of
 * each, every cell's words by its row's and column's ids, and the columns' widths where a column
 * has one - a column without one, put in by another writer at the same moment, as wide as the one
 * before it.
 */
function readGrid(stored: Stored): LiveGrid {
  const rowIds = idsOf(stored, ROW_IDS).slice(0, MAX_ROWS);
  const colIds = idsOf(stored, COL_IDS).slice(0, MAX_COLS);
  const rows = Math.max(1, rowIds.length);
  const cols = Math.max(1, colIds.length);
  const held = stored.get(CELLS);
  const cells = Array.from({ length: rows }, (_, r) => Array.from({ length: cols }, (__, c) => {
    const value = held instanceof Y.Map && rowIds[r] && colIds[c] ? held.get(`${rowIds[r]}:${colIds[c]}`) : undefined;
    return typeof value === 'string' ? value : '';
  }));
  const grid: LiveGrid['grid'] = { rows, cols, cells };
  const widths = stored.get(WIDTHS);
  const own = colIds.map((col) => (widths instanceof Y.Map ? widths.get(col) : undefined));
  if (own.some((w) => typeof w === 'number')) {
    let before = NEW_COL_WIDTH;
    grid.col_widths = Array.from({ length: cols }, (_, c) => {
      const w = own[c];
      before = typeof w === 'number' ? columnWidth(w) : before;
      return before;
    });
  }
  return { rowIds, colIds, grid };
}

/**
 * Writes a table's grid into the live document (§3.2). A new table gets an id per row and column. A
 * row or a column put in or taken out (`TABLE_EDIT`) changes the order of ids alone, its cells and
 * width with it. Any other grid is written by places as the person sees them now: only the cells and
 * widths that changed, rows and columns added or taken out at the end.
 */
function writeGrid(stored: Stored, fields: Partial<Element>, isNew: boolean): void {
  const edit = (fields as { [TABLE_EDIT]?: TableEdit })[TABLE_EDIT];
  if (!isNew && edit) { applyEdit(stored, edit); return; }
  if (!isNew && !['rows', 'cols', CELLS, WIDTHS].some((key) => key in fields)) return;
  const now = isNew ? undefined : readGrid(stored);
  const rows = fields.rows ?? (Array.isArray(fields.cells) ? fields.cells.length : now?.grid.rows);
  const cols = fields.cols ?? (Array.isArray(fields.cells?.[0]) ? fields.cells[0].length : now?.grid.cols);
  const shape = tableShape({ rows, cols });
  let widths = WIDTHS in fields ? fields.col_widths : now?.grid.col_widths;
  if (Array.isArray(widths) && widths.length !== shape.cols) widths = Array.from({ length: shape.cols }, (_, c) => widths?.[c] ?? widths?.at(-1) ?? NEW_COL_WIDTH);
  // Every value written passes the stored form, as a plain table's does.
  const target = normalised({ kind: 'TABLE', ...shape, cells: gridOf({ ...shape, cells: fields.cells ?? now?.grid.cells }), col_widths: widths ?? null });
  const rowOrder = nested(stored, ROW_IDS, () => new Y.Array<string>());
  const colOrder = nested(stored, COL_IDS, () => new Y.Array<string>());
  const cells = nested(stored, CELLS, () => new Y.Map<unknown>()) as Y.Map<string>;
  const widthsMap = nested(stored, WIDTHS, () => new Y.Map<unknown>()) as Y.Map<number>;
  const rowIds = fit(rowOrder, now?.rowIds ?? [], target.rows ?? 1, MAX_ROWS, (line) => dropCells(cells, `${line}:`, true));
  const colIds = fit(colOrder, now?.colIds ?? [], target.cols ?? 1, MAX_COLS, (line) => { dropCells(cells, `:${line}`, false); widthsMap.delete(line); });
  rowIds.forEach((row, r) => colIds.forEach((col, c) => {
    const value = target.cells?.[r]?.[c] ?? '';
    const key = `${row}:${col}`;
    if (value === '') { if (!isNew && cells.has(key)) cells.delete(key); } else if (isNew || cells.get(key) !== value) cells.set(key, value);
  }));
  const wanted = target.col_widths;
  if (Array.isArray(wanted)) colIds.forEach((col, c) => { const w = wanted[c] as number; if (isNew || widthsMap.get(col) !== w) widthsMap.set(col, w); });
  else if (!isNew) for (const key of [...widthsMap.keys()]) widthsMap.delete(key);
}

/**
 * The visible ids of an order brought to a count: ids added at the end of the visible ones, or the
 * last visible ones taken out with what they hold. Ids past the limit are left as they stand.
 */
function fit(order: Y.Array<string>, visible: readonly string[], count: number, most: number, dropped: (line: string) => void): string[] {
  const ids = visible.slice(0, most);
  while (ids.length < count) {
    const line = lineId();
    order.insert(ids.length, [line]);
    ids.push(line);
  }
  if (ids.length > count) {
    for (const line of ids.slice(count)) dropped(line);
    order.delete(count, ids.length - count);
    ids.length = count;
  }
  return ids;
}

/** Takes out the cells of a row (their keys start so) or of a column (they end so). */
function dropCells(cells: Y.Map<string>, part: string, isRow: boolean): void {
  for (const key of [...cells.keys()]) if (isRow ? key.startsWith(part) : key.endsWith(part)) cells.delete(key);
}

/** A row or a column put in or taken out by its id (§3.2): the order changes, no other cell's key. */
function applyEdit(stored: Stored, edit: TableEdit): void {
  const isRow = edit.line === 'row';
  const most = isRow ? MAX_ROWS : MAX_COLS;
  const order = nested(stored, isRow ? ROW_IDS : COL_IDS, () => new Y.Array<string>());
  const visible = order.toArray().slice(0, most);
  const cells = nested(stored, CELLS, () => new Y.Map<unknown>()) as Y.Map<string>;
  const widths = nested(stored, WIDTHS, () => new Y.Map<unknown>()) as Y.Map<number>;
  if (edit.insert) {
    if (visible.length >= most || edit.at < 0 || edit.at > visible.length) return;
    const line = lineId();
    order.insert(edit.at, [line]);
    if (!isRow && visible.some((col) => widths.has(col))) widths.set(line, columnWidth(edit.width ?? NEW_COL_WIDTH));
    return;
  }
  const line = visible[edit.at];
  if (line === undefined || visible.length <= 1) return;
  order.delete(edit.at, 1);
  dropCells(cells, isRow ? `${line}:` : `:${line}`, isRow);
  if (!isRow) widths.delete(line);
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
    Object.assign(element, readGrid(stored).grid);
    if (stored.get('head') === false) element.head = false;
  }
  let extra: Record<string, unknown> | undefined;
  stored.forEach((value, key) => {
    const isTables = TABLE_MEMBERS.has(key);
    if (LIVE_ONLY.has(key) || (element.kind === 'TABLE' ? KNOWN.has(key) || isTables || TABLE_LIVE.has(key) : KNOWN.has(key) && !isTables)) return;
    (extra ??= {})[key] = value;
  });
  if (extra) element.extra = extra;
  return element;
}

/** A new identifier for an object, shaped as a reference's anchor. */
export function elementId(random: () => string = () => crypto.randomUUID()): string {
  return random().replaceAll('-', '').slice(0, 20);
}
