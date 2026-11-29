// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * One board's state and its commands (`specification-client.md` §2.3): the live document and its
 * connection, the save beside it, what is chosen, and the commands that put, choose, remove, undo
 * and redo. The canvas draws what this holds and calls its commands; nothing here draws.
 *
 * **One client saves** (A-4, §3.5): among the writers connected, the one with the lowest client
 * identifier (`isSaver`); the others save only when they leave with a change of their own made in
 * the last ten seconds. A disconnected client is not a saver: its changes reach the saver when it
 * reconnects.
 */

import { LiveDocument, type LiveSocket, type LiveStatus } from '@hubtask/editor';
import type { WhiteboardRead } from '@hubtask/sync-engine';
import {
  FAILURES_BEFORE_SILENCE, LEAVE_SAVE_MS, WRITES, WRITES_FIELD, isSaver, withGroups, type Element, type ElementKind, type Point, type Shape, type Viewport,
} from '@hubtask/whiteboard';

import { announcer } from '../../announce.svelte.ts';
import { actor } from '../../data/account.svelte.ts';
import { unsentDocuments } from '../../data/unsentdocs.ts';
import { liveKeeper } from '../../data/unsentkeeper.ts';
import { whiteboards } from '../../data/whiteboards.svelte.ts';
import { toast } from '../../frame/toasts.svelte.ts';
import { messages, t } from '../../i18n/i18n.svelte.ts';
import { renderProblem } from '../../problem.ts';
import { sceneKey } from '../scene.ts';
import type { Tool } from '../tools/types.ts';
import { placed } from './commands.ts';
import { LiveScene } from './livescene.ts';

/** A pause in the drawing before the scene is saved beside the live document. */
const SAVE_AFTER = 1200;

/** The one pane open beside the board at a time; `links` is *Pointing here*. */
export type Pane = 'session' | 'comments' | 'history' | 'links' | 'frames' | 'export';

export interface BoardStoreOptions {
  /** The words an object is announced by when it is chosen. */
  wordsOf: (e: Element) => string;
}

export class BoardStore {
  readonly board: WhiteboardRead;
  readonly writable: boolean;
  readonly scene: LiveScene;
  readonly #wordsOf: (e: Element) => string;

  /** The objects in drawing order: a new array per change, unchanged objects keep their identity. */
  elements = $state.raw<readonly Element[]>([]);
  /** Bumped by every change taken in. */
  version = $state(0);
  /** Who put each note on the board, by account, as the live document knows it (`Board.makerOf`). */
  makers = $state.raw<ReadonlyMap<string, string>>(new Map());
  selected = $state<string[]>([]);
  status = $state<LiveStatus | 'reading'>('connecting');
  failedAttempts = $state(0);
  /** Local changes the server has not had yet, kept on the device meanwhile (unsentdocs.ts). */
  unsent = $state(0);
  isLive = $state(false);
  canUndo = $state(false);
  canRedo = $state(false);

  /** What part of the board the screen shows, and how large; set by the stage's measure and every pan and zoom. */
  view = $state<Viewport>({ x: -80, y: -80, zoom: 1, width: 1, height: 1 });
  tool = $state<Tool>('select');
  shape = $state<Shape>('RECTANGLE');
  /** A double click on a tool holds it; otherwise it springs back to select after one use (W-3). */
  held = $state(false);
  /** The held space bar is the hand for as long as it is down. */
  spaceHeld = $state(false);
  /** The surface or the same board as a list, for the keyboard and screen readers (§3). */
  mode = $state<'surface' | 'list'>('surface');
  pane = $state<Pane | undefined>(undefined);
  isGridOn = $state(false);
  /** The small map comes on request (W-1). */
  isMapShown = $state(false);
  /** The object whose words stand in the editing field, and the words as typed so far. */
  editing = $state<string | undefined>(undefined);
  draft = $state('');

  connection: LiveDocument | undefined;
  #timer: ReturnType<typeof setTimeout> | undefined;
  /** The scene the server holds: a save of the same again is not sent, so opening and leaving a board write nothing. */
  #held: string;
  readonly #saved: readonly Element[];
  /** When this device's person last changed the board, for the save on leaving. */
  #ownAt = Number.NEGATIVE_INFINITY;
  /** Saves that failed in a row; at `FAILURES_BEFORE_SILENCE` this writer stops announcing that it writes. */
  #failures = 0;

  constructor(board: WhiteboardRead, options: BoardStoreOptions) {
    this.board = board;
    this.writable = board.writable;
    this.#saved = (board.elements ?? []) as Element[];
    this.#held = sceneKey(this.#saved);
    this.#wordsOf = options.wordsOf;
    this.scene = new LiveScene(this.#saved, !this.writable);
    this.elements = this.scene.elements;
  }

  get model() {
    return this.scene.model;
  }

  get history() {
    return this.scene.history;
  }

  get session() {
    return this.scene.session;
  }

  get doc() {
    return this.scene.doc;
  }

  /** Every object by its identifier, as of the last change taken in. */
  get byId(): ReadonlyMap<string, Element> {
    void this.version;
    return this.scene.byId;
  }

  /** The objects a viewport shows, with a margin around it. */
  shown(view: Viewport, margin: number): Element[] {
    void this.version;
    return this.scene.shown(view, margin);
  }

  hitAt(point: Point): Element | undefined {
    return this.scene.hitAt(point);
  }

  /**
   * Connects the live document; answers the disconnection, which saves what is unsaved and frees
   * the document. `awareness` is this device's first state; `onSynced` runs once, when the document
   * has first arrived.
   */
  connect(options: { awareness: Record<string, unknown>; onSynced: () => void; onPeers: () => void }): () => void {
    const { board, writable, model, history } = this;
    const stop = model.observe((ids, _structural, own) => {
      if (own) this.#ownAt = Date.now();
      this.#changed(ids);
    });
    const stopHistory = history.observe(() => {
      this.canUndo = history.canUndo;
      this.canRedo = history.canRedo;
    });
    const live = new LiveDocument(this.doc, {
      open: () => whiteboards.liveSocket(board.id) as unknown as LiveSocket,
      writable,
      onStatus: (next) => {
        this.status = next;
        this.failedAttempts = this.connection?.failedAttempts ?? 0;
      },
      keep: writable ? liveKeeper('whiteboard', board.id) : undefined,
      onUnsent: (count) => {
        this.unsent = count;
        unsentDocuments.set(`whiteboard:${board.id}`, count);
      },
      onSynced: () => {
        if (this.isLive) return;
        this.isLive = true;
        // A board with a saved scene and no live document yet: the first writer seeds it.
        if (writable) model.seed(this.#saved);
        this.#changed();
        options.onSynced();
      },
    });
    this.connection = live;
    live.awareness.setLocalState(writable ? { ...options.awareness, [WRITES_FIELD]: WRITES } : options.awareness);
    live.awareness.on('change', options.onPeers);
    return () => {
      clearTimeout(this.#timer);
      if (this.isLive && writable && (this.#isSaver() || (this.#connected() && Date.now() - this.#ownAt <= LEAVE_SAVE_MS))) void this.save();
      stop();
      stopHistory();
      live.awareness.off('change', options.onPeers);
      live.destroy();
      unsentDocuments.forget(`whiteboard:${board.id}`);
      this.connection = undefined;
      this.scene.destroy();
    };
  }

  #changed(ids?: ReadonlySet<string>): void {
    const { scene, model } = this;
    scene.refresh(ids);
    this.elements = scene.elements;
    this.version += 1;
    this.makers = new Map(this.elements.flatMap((e) => {
      const by = e.kind === 'STICKY' ? model.makerOf(e.id) : undefined;
      return by ? [[e.id, by] as const] : [];
    }));
    if (!this.writable || !this.isLive || !this.#isSaver()) return;
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => {
      if (this.#isSaver()) void this.save();
    }, SAVE_AFTER);
  }

  #connected(): boolean {
    return this.status === 'connected' && this.connection !== undefined;
  }

  /** Whether this device saves now. */
  #isSaver(): boolean {
    const live = this.connection;
    if (!live || !this.writable || !this.#connected()) return false;
    return isSaver(live.awareness.getStates(), this.doc.clientID, this.#failures >= FAILURES_BEFORE_SILENCE);
  }

  /** Saves the scene beside the live document where it differs from what the server holds; a failure is said. */
  async save(): Promise<void> {
    try {
      await this.keep();
    } catch (error) {
      toast.show({ text: t('app.whiteboards.save_failed', { reason: renderProblem(error as never, messages).message }), tone: 'danger' });
    }
  }

  /** Saves the scene where it differs from what the server holds; a failure is the caller's. */
  async keep(): Promise<void> {
    const scene = this.model.scene();
    const key = sceneKey(scene);
    if (key === this.#held) return;
    try {
      await whiteboards.saveScene(this.board, scene as never);
    } catch (error) {
      this.#failures += 1;
      if (this.#failures === FAILURES_BEFORE_SILENCE) this.connection?.awareness.setLocalStateField(WRITES_FIELD, undefined);
      throw error;
    }
    if (this.#failures >= FAILURES_BEFORE_SILENCE) this.connection?.awareness.setLocalStateField(WRITES_FIELD, WRITES);
    this.#failures = 0;
    this.#held = key;
  }

  /** The board point in the middle of the view. */
  centre(): Point {
    const { view } = this;
    return { x: view.x + view.width / view.zoom / 2, y: view.y + view.height / view.zoom / 2 };
  }

  /** Puts an object at a board point, in the shape and on the grid as chosen, and chooses it; undefined where the board is full. */
  put(kind: ElementKind, at: Point, extra: Partial<Element> = {}): string | undefined {
    const frames = this.elements.filter((e) => e.kind === 'FRAME').length;
    const element = placed(kind, at, { shape: this.shape, isGridOn: this.isGridOn, frameName: t('app.whiteboards.frame_name', { n: String(frames + 1) }) }, extra);
    if (!this.model.add(element, actor.account?.id)) {
      toast.show({ text: t('whiteboards.too_many_elements', { maximum: '5000' }), tone: 'danger' });
      return undefined;
    }
    this.choose([element.id]);
    return element.id;
  }

  /** Puts several objects at once, chooses them and says `said`; nothing where the board would overflow. */
  putAll(next: Element[], said: string): void {
    if (next.length === 0) return;
    if (!this.model.addAll(next, actor.account?.id)) {
      toast.show({ text: t('whiteboards.too_many_elements', { maximum: '5000' }), tone: 'danger' });
      return;
    }
    this.selected = next.filter((e) => e.kind !== 'CONNECTOR').map((e) => e.id);
    announcer.say(said);
  }

  /** Chooses objects with the groups they belong to; one object chosen is announced. */
  choose(ids: string[]): void {
    this.selected = withGroups(this.model.elements(), ids);
    const one = ids.length === 1 ? this.model.get(ids[0] ?? '') : undefined;
    if (one) announcer.say(t('app.whiteboards.chosen', { kind: t(`app.whiteboards.kind_${one.kind.toLowerCase()}`), text: this.#wordsOf(one) }));
  }

  /** Takes the chosen objects off the board as one step, and offers the way back. */
  remove(): void {
    const { history } = this;
    history.stopCapturing();
    this.model.remove(this.selected);
    history.stopCapturing();
    this.selected = [];
    // Everyone drawing sees it gone at once, so the way back is offered where it happened.
    toast.show({ text: t('app.whiteboards.removed'), tone: 'info', undo: () => this.undo() });
  }

  /** Takes back this device's last change, for everyone drawing. */
  undo(): void {
    this.selected = [];
    announcer.say(t(this.history.undo() ? 'app.whiteboards.undone' : 'app.whiteboards.nothing_to_undo'));
  }

  redo(): void {
    this.selected = [];
    announcer.say(t(this.history.redo() ? 'app.whiteboards.redone' : 'app.whiteboards.nothing_to_redo'));
  }
}
