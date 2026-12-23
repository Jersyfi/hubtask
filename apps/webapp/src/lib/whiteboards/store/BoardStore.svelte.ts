// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * One board's state and its commands (`specification-client.md` §2.3): the live document and its
 * connection, the save beside it, what is chosen, and the commands that put, choose, remove, undo
 * and redo. The canvas draws what this holds and calls its commands; nothing here draws.
 *
 * **One client saves** (§3.5): among the writers connected of the highest scene version, the
 * one with the lowest client identifier (`isSaver`); the others save only when they leave with a change of their own made in
 * the last ten seconds. A disconnected client is not a saver: its changes reach the saver when it
 * reconnects.
 */

import { tick, untrack } from 'svelte';
import { tokenLength } from '@hubtask/design-system/components';
import { AWARENESS_TIMEOUT_MS, LiveDocument, type LiveRefusal, type LiveSocket, type LiveStatus } from '@hubtask/editor';
import type {
  ReferenceTarget, WhiteboardBacklinkList, WhiteboardComment, WhiteboardRead, WhiteboardVersion,
} from '@hubtask/sync-engine';
import {
  CLIPBOARD_FORMAT, zoomAt, ends, FAILURES_BEFORE_SILENCE, LEAVE_SAVE_MS, SAVES_FIELD, TURNING, WRITES, WRITES_FIELD, alignBoxes, bounds, box, copy, distribute, elementId, FIT_MARGIN, fit, isKnownKind, nestedFrameZ,
  isSaver, isSeed, newerSaver, normalTurn, owesSave, seedLeft, paste, tidyGrid, tidyTree, treeSides, turnOf, waitFor, template, withGroups,
  MAX_TEXT_RUNES, SIZED_KINDS, docOfText, grownHeight, layoutOf, plainOf, runeCount, storedText, textOfDoc, wholeSize,
  CONNECTOR_REACH, CONNECTOR_REACH_COARSE, placeOfEnds,
  MAX_COLS, MAX_ROWS, WIDTH_STEP, cellLayout, columnWidth, filled, gridOf, insertCol, insertRow, newTable, nextCell, tableInBox, rangeOf, removeCol, removeRow, stepCell, tableLayout, tableShape, valuesAs,
  isPastReading, valuesCount, valuesFit, widthsOf, withWidth, wordsOfValue, MAX_ELEMENTS, tableText,
  backgroundColorIn, backgroundIn, drawnBackground, drawnBackgroundColor, observeBackground, setBackground, setBackgroundColor, type Background, type BackgroundColor,
  type Cell, type Copied, type HistoryStep, type Reshaped, type ValuesAs,
  type Align, type Box, type Chip, type Element, type ElementKind, type Measurer, type Moves, type Order, type Point, type Shape, type Side, type TemplateName, type TextAlign, type TextLayout, type TreeDirection, type Viewport,
} from '@hubtask/whiteboard';

import { announcer } from '../../announce.svelte.ts';
import { actor } from '../../data/account.svelte.ts';
import { accounts } from '../../data/accounts.svelte.ts';
import { items } from '../../data/items.svelte.ts';
import { live as stream } from '../../data/live.svelte.ts';
import { isLiveUnreachable } from '../../data/liveunreachable.ts';
import { links, resolveAll } from '../../data/links.svelte.ts';
import { holds, roleOrder } from '../../data/capability.svelte.ts';
import { people } from '../../data/people.svelte.ts';
import { containers } from '../../data/containers.svelte.ts';
import { engine } from '../../data/engine.ts';
import { media } from '../../data/media.svelte.ts';
import { unsentDocuments } from '../../data/unsentdocs.ts';
import { liveKeeper } from '../../data/unsentkeeper.ts';
import { manifest } from '../../data/capabilities.svelte.ts';
import { BOARD_COLOURS, boardCommentsPath, chipEntries, chipLabel, entryOfNote, linkAddress, pinOf, threadsOf, whiteboards } from '../../data/whiteboards.svelte.ts';
import type { WhiteboardConversion } from '@hubtask/sync-engine';
import { toast, type ToastHandle } from '../../frame/toasts.svelte.ts';
import { hasMark, withMark } from './marks.ts';
import { viewport } from '../../frame/viewport.svelte.ts';
import { firstPageOf, type FirstPage } from '../../files/firstPage.ts';
import { viewer } from '../../files/viewer.svelte.ts';
import { viewOf as fileViewOf } from '../../files/viewing.ts';
import { formatFileSize } from '../../i18n/bytes.ts';
import { formatDateTime, formatDateTimeAmong } from '../../i18n/datetime.ts';
import { messages, t } from '../../i18n/i18n.svelte.ts';
import { formatCount } from '../../i18n/number.ts';
import { renderProblem, type RenderedProblem } from '../../problem.ts';
import { keyboardTool } from '../keys.ts';
import { frameOrder, readingOrder } from '../list.ts';
import { afterUse, opensOptions } from '../dock.ts';
import { OPPOSITE_SIDE, childPlace, siblingPlace, treeSide } from '../growing.ts';
import { restoredVersion } from '../peers.ts';
import { isMarkUnknown, keepThenReplace, shownName, versionWords } from '../restore.ts';
import type { RestoredVersion } from './presence.svelte.ts';
import { backCode, besideCode, changedCode, isWordKind, offerState, putBackOf, unkeptCode, wordsLeft, type Offer, type OfferState } from '../editgone.ts';
import { kindCode } from '../bars.ts';
import { AskedReferences, UnresolvedCards, CARD_SIZES, cardKind, cardPath, cardReferences, dependencyRowState, entryPath, joinedEntries, visibleFirst, type CardTarget } from '../cards.ts';
import { isOpenable } from '../openacts.ts';
import { device } from '../../device.svelte.ts';
import { isSameScene, saveKey } from '../scene.ts';
import type { Start } from '../starts.ts';
import { scaledPoints, sizedByKey } from '../tools/select.ts';
import { withEnd } from '../tools/ends.ts';
import type { Gesture, Tool } from '../tools/types.ts';
import { copiesToName, landAside, landingPoint, placed, steppedAside } from './placing.ts';
import { beforeLive, coveredFor, coveredForOthers, savedCovers, type Covers } from './cover.ts';
import { fitShown, revealed } from './reveal.ts';
import { findOnBoard, type FindHit } from '../find.ts';
import { heldByNewer } from './heldbynewer.ts';
import { OneSave } from './onesave.ts';
import { WaitSign } from './waitsign.ts';
import { SceneSize, fullnessOf, limitsOf } from './size.ts';
import { LiveScene } from './livescene.ts';
import { shortWords } from './votes.ts';
import { uploadLimitOf } from '../../data/media.ts';
import { actLayout, gridOf as actGrid, panToShow, standing, viewAfterPut } from '../media/place.ts';
import { Uploads } from '../media/uploads.svelte.ts';
import { bringIn, placedAt, reportOf, titleOf, type Target } from '../import/flow.ts';
import { forgetHanded, handTo, handedTo, type Imported } from '../import/imported.ts';
import { platform } from '../../platform/index.ts';
import { linesOf } from '../media/place.ts';

/** An emoji put alone from *Insert* stands at this text size (§4.5), in a box that holds one at it. */
const EMOJI_SIZE = 48;
const EMOJI_BOX = 80;

/** The one-time hint (scene `wbfiles`): what happens to a dropped file, once per device. */
const FILE_HINT = 'hubtask.board.file-hint';

/** How many characters of a chosen cell's words the live region says. */
const SAID_RUNES = 120;

/** How many characters of an object's words a thread's head in the comments pane shows (scene comments). */
const THREAD_WORDS = 28;

/** An upload's placeholder's least size in screen pixels, which an act's boxes are laid apart by (§8.1). */
const placeholderLeast = () => ({ width: tokenLength('--layout-upload-least'), height: tokenLength('--layout-upload-least-block') });

/** A table's cell by its row's and its column's ids in the live document (§3.2). */
export interface CellRef { row: string; col: string }

/** An entry type a note is made an entry of. */
type EntryKind = Parameters<typeof entryOfNote>[2];

/** The one pane open beside the board at a time; `links` is *Pointing here*, `import` the last import's report. */
export type Pane = 'session' | 'comments' | 'history' | 'links' | 'frames' | 'export' | 'import';

/**
 * The account a new board's report is kept under, and the maker of what this person puts. At a page
 * load the board may stand before the account is read; until then the account last signed in on
 * this device stands for it.
 */
const handing = () => actor.account?.id ?? platform.lastAccount();

export class BoardStore {
  readonly board: WhiteboardRead;
  /** The board's name as it stands now: a rename changes it, the read the store was made from keeps the old. */
  title = $state('');
  /** Whether this person may write the board: what its live document, its saver and its seed go by. */
  readonly mayWrite: boolean;
  /**
   * Whether the screen offers what changes the board: never while a version is looked at, which
   * nothing changes (UC-CNV-06 check 6), so the board is drawn as a reader's.
   */
  get writable(): boolean {
    return this.mayWrite && this.looking === undefined;
  }
  readonly scene: LiveScene;
  readonly #navigate: (path: string) => void;

  /** The objects in drawing order: a new array per change, unchanged objects keep their identity. */
  elements = $state.raw<readonly Element[]>([]);
  /** Bumped by every change taken in. */
  version = $state(0);
  /** Who put each note on the board, by account, as the live document knows it (`Board.makerOf`). */
  makers = $state.raw<ReadonlyMap<string, string>>(new Map());
  /**
   * The objects private mode covers for this person: put while it was on, by someone else (§10.2);
   * while the saved scene is drawn, as it says (`covered_by`), so no word shows before the live document.
   */
  // Derived, not set with a change: the account can arrive after the board (§10.2).
  covered = $derived<ReadonlySet<string>>(coveredFor(this.elements, this.#covers, actor.account?.id));
  /** The objects private mode covers for the others that this person made: their foot says so (D-25). */
  coveredForOthers = $derived<ReadonlySet<string>>(coveredForOthers(this.elements, this.#covers, actor.account?.id));
  /** Find on the board (§12.4): whether its field is open, the words typed, and which hit is shown. */
  isFinding = $state(false);
  findWords = $state('');
  findAt = $state(0);
  /** Counts the asks to find: each one brings the focus to the field, its words chosen. */
  findAsked = $state(0);
  /** The hits for the words typed, in reading order; none while the field is closed. */
  found = $derived<readonly FindHit[]>(this.isFinding ? findOnBoard(this.elements, this.findWords, this.covered, (ref) => this.chipName(ref)) : []);
  selected = $state<string[]>([]);
  status = $state<LiveStatus | 'reading'>('connecting');
  failedAttempts = $state(0);
  /** Why the live document is `refused`, where *Try again* may get past it: a change too large to send. */
  refusedFor = $state<LiveRefusal | undefined>(undefined);
  /** Local changes the server has not had yet, kept on the device meanwhile (unsentdocs.ts). */
  unsent = $state(0);
  /** The device's store refused the words: they wait in this tab only. */
  keepFailed = $state(false);
  /** The last save failed and none has succeeded since: the title island says so, with *Try again* (§3.5). */
  saveFailed = $state(false);
  /** Why the server refused the last save, where it said; empty where it failed for no reason given. */
  saveFailedReason = $state('');
  /**
   * The save was refused for what a newer Hubtask wrote (D-29): the object it names, where it names
   * one. A quiet note says so instead of a failed save; it clears on a save that succeeds or once
   * the object is gone.
   */
  heldByNewer = $state<{ id?: string } | undefined>(undefined);
  /** While `heldByNewer`: the name of the writer of the newer version that saves, where one is present. */
  heldSaver = $state<string | undefined>(undefined);
  isLive = $state(false);

  /**
   * A writer's board whose live document has not arrived: it is read from the saved scene and
   * takes no change, so nothing the person does is lost or hides the scene (`specification-client.md`
   * §3). A board that was live and lost its connection is not: it is drawn on and merges later.
   */
  get isConnecting(): boolean {
    return this.mayWrite && !this.isLive;
  }

  /**
   * Why a change waits while connecting, a message code: the title island's sentence for the
   * connection's state. Where the title counts unsent changes instead, it is the connection's state.
   */
  get connectingReason(): string | undefined {
    if (!this.isConnecting) return undefined;
    if (this.status === 'refused') return 'app.whiteboards.status_refused';
    if (isLiveUnreachable(this.status, this.failedAttempts, stream.state)) return 'app.whiteboards.status_unreachable';
    return this.status === 'offline' ? 'app.whiteboards.status_offline' : 'app.whiteboards.status_connecting';
  }

  /** A writer's board waiting for its live document says so: at the first refused act or after 2 s (D-30). */
  waitSaid = $state(false);
  #waitSign = new WaitSign((said) => { this.waitSaid = said; });

  /** A changing act a person reached by press, key, paste or drop, refused while connecting: the note says why. */
  refuseConnecting(): void {
    if (this.isConnecting) this.#waitSign.refused();
  }

  /** *Try again* after a change too large to send: sends what is left once the person made it smaller. */
  retryLive(): void {
    this.connection?.retry();
  }

  canUndo = $state(false);
  canRedo = $state(false);

  /** What part of the board the screen shows, and how large; set by the stage's measure and every pan and zoom. */
  view = $state<Viewport>({ x: -80, y: -80, zoom: 1, width: 1, height: 1 });
  tool = $state<Tool>('select');
  shape = $state<Shape>('RECTANGLE');
  /** A double click on a tool holds it; otherwise it springs back to select after one use (W-3). */
  held = $state(false);
  /** The chosen pen's or marker's options stand open (UC-CNV-01/28). */
  isPenOpen = $state(false);
  /** The pen's options were opened by a press on the dock, not a key: no focus ring in them. */
  isPenPressed = $state(false);
  /** The board's background panel stands open: its colour and pattern (UC-CNV-01/36). */
  isBackgroundOpen = $state(false);
  /** The held space bar is the hand for as long as it is down. */
  spaceHeld = $state(false);
  /** The gesture a pointer is in on the stage, between its press and its release. */
  gesture = $state.raw<Gesture | undefined>(undefined);
  /** A popover of the bar the object's menu asks for: the bar opens it and clears this. */
  asked = $state<'shape.outline' | undefined>(undefined);
  /** The object's menu, open at a point of the window (client pixels). */
  /** The object's menu: where it opens, and whether a key opened it (its first row then wears the keyboard's ring). */
  menu = $state<{ at: Point; isByKeyboard?: boolean } | undefined>(undefined);
  /**
   * A quick handle's line let go on the empty board (§5.8): the object it leaves, its side, the
   * board point it ends at and the window point the small menu opens at. The line is drawn as a
   * draft until the menu puts an object there or leaves the end free.
   */
  dropping = $state.raw<{ from: string; fromSide: Side; at: Point; client: Point } | undefined>(undefined);
  /** The last board point pressed or hovered: where a thing put without a point lands (§8.1). */
  lastPoint = $state.raw<Point | undefined>(undefined);
  /** The surface or the same board as a list, for the keyboard and screen readers (§3). */
  mode = $state<'surface' | 'list'>('surface');
  pane = $state<Pane | undefined>(undefined);
  /** Placing, moving and sizing snap to the 20-unit step: the person's, on this device (UC-CNV-01/33). */
  get isSnapOn(): boolean {
    return device.boardSnap;
  }
  /** The background the live document holds, once it holds one (UC-CNV-01/32). */
  #liveBackground = $state<Background | undefined>(undefined);
  /** The background the board draws: the live document's, else the read's. */
  get background(): Background {
    return drawnBackground(this.#liveBackground, this.board.background);
  }

  /** Sets the board's background for everyone: a change of the live document, saved with the objects, and no undo step. */
  chooseBackground(value: Background): void {
    if (!this.writable) return;
    if (this.isConnecting) return this.refuseConnecting();
    setBackground(this.doc, value);
  }
  /** The colour the live document holds, once it holds one (UC-CNV-01/36). */
  #liveBackgroundColor = $state<BackgroundColor | undefined>(undefined);
  /** The colour the board draws: the live document's, else the read's. */
  get backgroundColor(): BackgroundColor {
    return drawnBackgroundColor(this.#liveBackgroundColor, this.board.background_color);
  }

  /** Sets the board's colour for everyone, as `chooseBackground` sets its pattern. */
  chooseBackgroundColor(value: BackgroundColor): void {
    if (!this.writable) return;
    if (this.isConnecting) return this.refuseConnecting();
    setBackgroundColor(this.doc, value);
  }
  /**
   * Whether the board's hub uses Whiteboards' option *Sessions*, votes and the timer: off until the
   * hub's options are read, as nothing an option brings is offered before (`optionGates.ts`).
   */
  hasSessions = $state(false);
  /** The small map comes on request (W-1). */
  isMapShown = $state(false);
  /** The frame a phone's pager shows (§7). */
  framePage = $state(0);
  /** On a touch screen the pen, finger and two-finger tap are said once above the dock, until first used. */
  hasTouched = $state(false);
  /** The object whose words stand in the editing field, and the words as typed so far. */
  editing = $state<string | undefined>(undefined);
  draft = $state('');
  /** Tells the others that this device brought a version back (D-28): the presence's `restored`. */
  onRestored: ((at: string, version: number) => void) | undefined;
  /** Tells the others that this device's undo took its restore back: their message of it closes. */
  onRestoreUndone: (() => void) | undefined;
  /** The step of this device's last restore while the others' message of it may stand. */
  #restoreStep: HistoryStep | undefined;
  /** The object written in, as it was when its field opened: offered back with the field's words if it leaves the board (D-28). */
  #editedKept: Element | undefined;
  /**
   * Words offered back, each field's own, with the warning that offers them and what it says: one
   * goes once its object holds them, and never takes another's words with it - not even a second
   * field's in the same object, removed again after it came back (D-28).
   */
  #wordsOffered = new Map<Offer, { said: ToastHandle; state: OfferState }>();
  /**
   * With `editing` a table: the cell whose words stand in the field (§7.3), by its row's and its
   * column's ids, so a row another person puts in or takes out meanwhile moves it with its words.
   */
  editingRef = $state.raw<CellRef | undefined>(undefined);
  /** A character typed on a chosen cell that opened its field: the field takes it first (§7.3). */
  typed = '';
  /** The chosen cells of the one chosen table by their lines' ids: the corner a range started at, and the cell the keys move (§7.3). */
  cells = $state.raw<{ id: string; anchor: CellRef; focus: CellRef } | undefined>(undefined);
  /** A row's or a column's menu, open at a point of the window (§7.4), held by the line's id. */
  tableMenu = $state.raw<{ id: string; axis: 'row' | 'col'; line: string; client: Point } | undefined>(undefined);
  /** Values pasted on the empty board, waiting for the paste's small menu to say how they land (§7.5). */
  pastingValues = $state.raw<{ values: string[][]; at: Point; client: Point } | undefined>(undefined);

  /** The new board's sheet (scene wnew): open on a board just made and still empty; the template chosen in it and in the template dialog. */
  isBeginning = $state(false);
  templateStart = $state<Start>('RETRO_START_STOP_CONTINUE');
  /** The template dialog, open; the entry picker; the web link's dialog with its address and its place. */
  isTemplating = $state(false);
  /** *Save as template* is open (UC-CNV-12). */
  isSavingTemplate = $state(false);
  /** *Who can see this* is open (C §12.5). */
  isShowingWho = $state(false);
  isPickingEntry = $state(false);
  /** *Page or whiteboard*: its dialog open (§8.7). */
  isPickingCard = $state(false);
  /** *Insert* › *Emoji*'s picker, open. */
  isPickingEmoji = $state(false);
  /** *Insert* › *Import…*'s dialog, open (§9.1). */
  isImporting = $state(false);
  /** The last import's report, kept in the import pane until it is closed (§9.1). */
  imported = $state.raw<Imported | undefined>(undefined);
  /** The toast that said the last import was put, while its *Undo* (*Take back* on a new board) still has something to take back. */
  #putSaid: ToastHandle | undefined;
  /** The toasts open whose act changes the board (`#offer`). */
  #offers: ToastHandle[] = [];
  /** The step each open toast's *Undo* takes back: it closes once that step is gone. */
  readonly #steps = new Map<ToastHandle, HistoryStep>();
  isLinking = $state(false);
  linkDraft = $state('');
  linkAt = $state<Point | undefined>(undefined);
  isLinkAside = false;
  /** On a phone the selection bar waits to be asked for; elsewhere it stands above the selection. */
  isBarAsked = $state(false);
  /** *Task from it*'s dialog, open from the bar or the object's menu. */
  isMakingTask = $state(false);
  /** The ⋯'s dialog that picks an object to connect to or add, or a link's address, and what was picked. */
  picking = $state<'connect' | 'add' | 'address' | undefined>(undefined);
  pickedId = $state('');

  /** Files on their way up, each at its place, and a PDF's small menu (§8.2–§8.4); the file hint shown; a PDF card's first page and page count, drawn once per file. */
  readonly uploads: Uploads;
  /** Files dragged over the board: how many of each kind, while the drop outline is drawn (§8.2). */
  filesOver = $state.raw<{ pictures: number; pdfs: number; files: number } | undefined>(undefined);
  isFileHintShown = $state(false);
  firstPages = $state<Record<string, FirstPage>>({});
  /** On a tablet the view's corner stands above the dock's row where the dock leaves it no room beside it. */
  isCornerRaised = $state(false);
  /** Find's button stands in the view's corner where the dock leaves it room; else find is a row of the board's menu. */
  isFindInCorner = $state(true);
  /** The top islands and the session bar as drawn: the bar stands level with the islands where it fits (W-5). */
  islands = $state<{ title: HTMLElement | null; people: HTMLElement | null; titleWidth: number; peopleWidth: number; sessionWidth: number }>({
    title: null, people: null, titleWidth: 0, peopleWidth: 0, sessionWidth: 0,
  });

  /** The scene's size in bytes as the save sends it, kept as a sum per object (§3.5). */
  sceneBytes = $state(0);
  /** How many files the server holds placed on the board: read at the opening, counted up by each placing. */
  fileCount = 0;
  /** How full the board is by its nearest limit, from four fifths on (W-14). */
  fullness = $derived(fullnessOf(limitsOf(manifest.value?.limits as Record<string, unknown> | undefined), {
    elements: this.elements.length, bytes: this.sceneBytes, files: this.elements.filter((e) => !!e.media_id).length,
  }));

  /** The one object chosen, where exactly one is. */
  chosen = $derived(this.selected.length === 1 ? this.byId.get(this.selected[0] ?? '') : undefined);
  /** The chosen cells, where their table is the one object chosen; held inside its grid. */
  chosenCells = $derived.by(() => {
    void this.version;
    const at = this.cells;
    const table = this.chosen;
    if (!at || table?.kind !== 'TABLE' || table.id !== at.id) return undefined;
    // A corner whose row or column another person took out: the range shrinks to the one left.
    const anchor = this.cellOf(at.id, at.anchor) ?? this.cellOf(at.id, at.focus);
    const focus = this.cellOf(at.id, at.focus) ?? anchor;
    if (!anchor || !focus) return undefined;
    return { id: at.id, anchor, focus, ...rangeOf(anchor, focus) };
  });

  /** The cell in the field, at its place now. */
  get editingCell(): Cell | undefined {
    void this.version;
    return this.editing && this.editingRef ? this.cellOf(this.editing, this.editingRef) : undefined;
  }

  /** The open row's or column's menu's place now; undefined where the line is gone. */
  get tableMenuIndex(): number | undefined {
    void this.version;
    const menu = this.tableMenu;
    return menu ? this.lineIndex(menu.id, menu.axis, menu.line) : undefined;
  }

  /**
   * A table's rows' and columns' ids: the live document's, or, for a scene shown before the live
   * document holds it, its places, which nothing changes meanwhile.
   */
  #linesOf(id: string): { rows: string[]; cols: string[]; allRows: string[]; allCols: string[] } | undefined {
    const lines = this.model.lines(id);
    if (lines && lines.rows.length > 0) return lines;
    const table = this.tableOf(id);
    if (!table) return undefined;
    const { rows, cols } = tableShape(table);
    const places = (n: number) => Array.from({ length: n }, (_, i) => `@${i}`);
    return { rows: places(rows), cols: places(cols), allRows: places(rows), allCols: places(cols) };
  }

  /** A cell's ids, from its place now; held inside the grid. */
  refOf(id: string, cell: Cell): CellRef | undefined {
    const lines = this.#linesOf(id);
    const table = this.tableOf(id);
    if (!lines || !table) return undefined;
    const at = stepCell(table, cell, 0, 0);
    const row = lines.rows[at.row];
    const col = lines.cols[at.col];
    return row !== undefined && col !== undefined ? { row, col } : undefined;
  }

  /** A cell's place now, from its ids; undefined where its row or column is not drawn. */
  cellOf(id: string, ref: CellRef): Cell | undefined {
    const lines = this.#linesOf(id);
    const row = lines ? lines.rows.indexOf(ref.row) : -1;
    const col = lines ? lines.cols.indexOf(ref.col) : -1;
    return row >= 0 && col >= 0 ? { row, col } : undefined;
  }

  /** A table's row's or column's place now, by its id. */
  lineIndex(id: string, axis: 'row' | 'col', line: string): number | undefined {
    const lines = this.#linesOf(id);
    const at = lines ? (axis === 'row' ? lines.rows : lines.cols).indexOf(line) : -1;
    return at >= 0 ? at : undefined;
  }

  /** The id of a table's row or column at its place now. */
  lineAt(id: string, axis: 'row' | 'col', index: number): string | undefined {
    const lines = this.#linesOf(id);
    return lines ? (axis === 'row' ? lines.rows : lines.cols)[index] : undefined;
  }
  /** The frames in the order they are presented and paged: by `slide`, then in reading order (§10.3). */
  frames = $derived(frameOrder(this.elements.filter((e) => e.kind === 'FRAME')));

  /** The entries the cards name, resolved for the reader (P-19), by lower-case identifier. */
  cards = $state<Map<string, ReferenceTarget>>(new Map());
  /** Whether the stage took its opening view: the cards in it are resolved first, so they wait for it. */
  isOpened = $state(false);
  readonly #asked = new AskedReferences();
  /** The toast that says the cards' read failed: one while any card it names waits, however many requests failed. */
  #resolveFailed: ToastHandle | undefined;
  readonly #unresolved = new UnresolvedCards();
  /** The board was left: an answer that arrives later changes nothing and says nothing. */
  #isLeft = false;
  /** Rises with each choice of a version or of *Now*: a version's late answer is dropped. */
  #looks = 0;

  /** The board's comments; the thread open in the pane; whether resolved threads are shown. */
  comments = $state<WhiteboardComment[]>([]);
  openThread = $state<string | undefined>(undefined);
  /** A thread the board's address asked for (`?comment=`), shown once its comments arrive. */
  threadAsked = $state<string | undefined>(undefined);
  /** The thread the address asked for is not among the board's comments: the pane says so. */
  isThreadGone = $state(false);
  /** Whether the board's comments have been read once. */
  hasComments = $state(false);
  /** The comments' read failed, in words: said in the pane, and a thread asked for opens the board as without it. */
  commentsFailed = $state<RenderedProblem | undefined>(undefined);
  withResolved = $state(false);
  /** Where the comment tool was pressed: the next thread stands there. */
  commentAt = $state<Point | undefined>(undefined);
  /** The object the comment tool was pressed on: the next thread is pinned to it while it stays chosen. */
  commentOn = $state<string | undefined>(undefined);
  /**
   * The new thread's pin, drawn where the comment tool was pressed while its comment is written:
   * until it is sent, Escape, or the pane closes. At a place no object is chosen; one chosen then
   * takes the pin. On an object it stands where that thread's pin will, while the object is chosen.
   */
  pendingPin = $derived.by((): { at: Point; label: string } | undefined => {
    if (this.pane !== 'comments' || !this.writable) return undefined;
    const { chosen } = this;
    if (this.commentOn !== undefined) {
      return chosen?.id === this.commentOn
        ? { at: this.pinHere(), label: t('app.whiteboards.comment_at_object', { kind: t(kindCode(chosen.kind, true)) }) }
        : undefined;
    }
    return !chosen && this.commentAt ? { at: this.commentAt, label: t('app.whiteboards.comment_at_click') } : undefined;
  });
  openThreads = $derived(threadsOf(this.comments, false).length);

  /** The board's versions, newest first, once asked for; the one being named and its name. */
  versions = $state<readonly WhiteboardVersion[] | undefined>(undefined);
  namingSeq = $state<number | undefined>(undefined);
  nameDraft = $state('');
  /**
   * The version looked at (UC-CNV-06 check 6): drawn in place of the board, read-only, its covers as
   * it saved them (§10.2), until *Back to now*, Escape or another version.
   */
  looking = $state.raw<{ version: WhiteboardVersion; scene: LiveScene; covers: Covers } | undefined>(undefined);
  // Today's comments are not pinned over a version looked at: a note of then may not have held them.
  pins = $derived(this.looking ? [] : threadsOf(this.comments, this.withResolved).map(({ thread, replies }) => ({ thread, count: 1 + replies.length, at: pinOf(thread, this.byId) })));
  /** The version a person asked to bring back, while they confirm it replaces the board for everyone. */
  restoring = $state<WhiteboardVersion | undefined>(undefined);
  isRestoreAsked = $state(false);
  /** What points at the board (UC-CNV-07), once asked for. */
  backlinks = $state<WhiteboardBacklinkList['data'] | undefined>(undefined);

  /** The elements the screen's parts are placed by or hand the focus to. */
  parts = $state<{ surface?: SVGSVGElement; tools: HTMLElement | null; zoombar: HTMLElement | null; editor?: HTMLElement; held?: HTMLElement; find: HTMLElement | null }>({ tools: null, zoombar: null, find: null });
  /** What a layout measures with: the screen's measurer, which the export shares (§4.2). */
  readonly #measure: Measurer;
  /** Rises when a chip's name may have changed: the resolved entries came. */
  namesEpoch = $state(0);

  connection: LiveDocument | undefined;
  #timer: ReturnType<typeof setTimeout> | undefined;
  /** Whether this device was the saver when the scene or the peers last changed. */
  #wasSaver = false;
  /**
   * The scene the server holds: a save of the same again is not sent, so opening and leaving a board
   * write nothing. Taken from the saved scene when a save first asks, so a reader never pays for it.
   */
  #heldKey: string | undefined;
  /** The save under way, which a second save of the same scene waits for. */
  readonly #saves = new OneSave();
  get #held(): string {
    return (this.#heldKey ??= saveKey(this.#saved, drawnBackground(undefined, this.board.background), drawnBackgroundColor(undefined, this.board.background_color)));
  }
  set #held(key: string) {
    this.#heldKey = key;
  }
  readonly #saved: readonly Element[];
  readonly #savedCovers: Covers;
  /** When this device's person last changed the board, for the save on leaving. */
  #ownAt = Number.NEGATIVE_INFINITY;
  /** Whether `canUndo` is to be read again after the remote changes of this turn. */
  #undoUnread = false;
  /** The tables whose rows or columns past the limits the toast has said (§3.2). */
  #pastLimit = new Set<string>();
  /** The row or column this device put in last that brought its table to the limit, until it is known to stand. */
  #atLimit = new Map<string, { axis: 'row' | 'col'; line: string }>();
  /** Saves that failed in a row; at `FAILURES_BEFORE_SILENCE` this writer says it saves no more, and still writes. */
  #failures = 0;
  #sized: SceneSize | undefined;
  /** The scene's size as a sum, measured when first asked: the server's measure serves the opening. */
  get #size(): SceneSize {
    return (this.#sized ??= new SceneSize(this.#saved));
  }
  /** When the first change the server has not had was taken in: no change waits more than the longest wait. */
  #firstUnsaved: number | undefined;
  /** When the live document first arrived: from `AWARENESS_TIMEOUT_MS` later this device knows who is present. */
  #syncedAt = Number.POSITIVE_INFINITY;
  /** Whether the seeder of a seed under way was seen present: its going is then known at once. */
  #seederSeen = false;

  constructor(board: WhiteboardRead, navigate: (path: string) => void, measure: Measurer) {
    this.board = board;
    this.title = board.title;
    this.#measure = measure;
    this.#navigate = navigate;
    this.mayWrite = board.writable;
    this.#saved = (board.elements ?? []) as Element[];
    this.#savedCovers = savedCovers(this.#saved);
    this.scene = new LiveScene(this.#saved, !this.mayWrite);
    this.elements = this.scene.elements;
    this.sceneBytes = typeof board.scene_bytes === 'number' ? board.scene_bytes : this.#size.bytes;
    this.fileCount = typeof board.file_count === 'number' ? board.file_count : 0;
    // The account can answer after the board stands: what this person put covered meanwhile becomes theirs.
    $effect(() => {
      const account = actor.account?.id;
      if (account) untrack(() => this.#claim(account));
    });
    this.uploads = new Uploads({
      // Where its placeholders stood: the act stepped aside as it was laid out (§8.1); a PDF's row of
      // pages, wider than its placeholder, steps aside again from what it would stand on.
      put: (laid, said) => {
        const { elements } = steppedAside(laid, this.#othersOf(false), this.view, this.room());
        const area = bounds(elements);
        if (this.putAll(elements, said) && area) {
          const view = viewAfterPut(area, this.view, this.room());
          if (view) this.view = view;
        }
        if (this.#isDropped) this.#showFileHint();
      },
      lay: (sizes, at) => {
        const { centres, view } = actLayout(sizes, at, { view: this.view, room: this.room(), least: placeholderLeast(), aside: (area) => this.#aside(area, false) });
        if (view) this.view = view;
        return centres;
      },
      fileLimit: () => uploadLimitOf(manifest.value),
      room: () => {
        const limits = limitsOf(manifest.value?.limits as Record<string, unknown> | undefined);
        const mostObjects = limits.elements ?? MAX_ELEMENTS;
        return {
          objects: mostObjects - this.elements.length,
          files: limits.files === undefined ? Number.POSITIVE_INFINITY : limits.files - this.fileCount,
          mostObjects: formatCount(mostObjects, messages.locale),
          mostFiles: limits.files === undefined ? '' : formatCount(limits.files, messages.locale),
        };
      },
      refuse: (text) => toast.show({ text, tone: 'danger' }),
      place: async (mediaId) => {
        await whiteboards.placeMedia(board.id, mediaId);
        this.fileCount += 1;
      },
    });
    // A board just made of a file opens with that import's report in its pane.
    const handed = handedTo(handing(), board.id);
    this.imported = handed;
    if (handed) this.pane = 'import';
    // Its first opening says the put, as this board's put does, but offers the pane's *Take back*, not
    // *Undo*: the objects came with the board, no step of this screen put them, and the board's undo
    // (Ctrl+Z) would not take them off.
    if (handed?.isUnsaid) {
      handTo(handing(), board.id, { ...handed, isUnsaid: false });
      if (!viewport.isCompact) this.#putSaid = this.#offer({ text: t('app.whiteboards.import_put', { count: handed.ids.length }), tone: 'success', action: { label: t('app.whiteboards.import_take_back'), run: () => this.takeBackImport() } });
    }
  }

  get model() {
    return this.scene.model;
  }

  /**
   * Objects put covered before this person's account was known, with the maker they were put with:
   * the account last signed in on this device, or none. Named theirs once it is known (§10.2) - on
   * a shared device the last account can be another person's.
   */
  readonly #unclaimed = new Map<string, string | undefined>();

  #unmade(put: readonly Element[]): void {
    if (actor.account?.id !== undefined || !this.isPrivate) return;
    const guessed = handing();
    for (const e of put) this.#unclaimed.set(e.id, guessed);
  }

  #claim(account: string): void {
    const byGuess = new Map<string | undefined, string[]>();
    for (const [id, guessed] of this.#unclaimed) byGuess.set(guessed, [...(byGuess.get(guessed) ?? []), id]);
    for (const [guessed, ids] of byGuess) this.model.claim(ids, account, guessed);
    this.#unclaimed.clear();
  }

  /**
   * Where the covers are read: the saved scene while it is drawn alone, the saved scene and the live
   * document's entries while both are drawn before the document has arrived, then the live document.
   */
  get #covers(): Covers {
    if (this.looking) return this.looking.covers;
    if (this.scene.holdsSaved) return this.#savedCovers;
    return this.isLive ? this.model : beforeLive(this.#savedCovers, this.model);
  }

  get history() {
    return this.scene.history;
  }

  /** Private mode is on: what this person puts is covered for the others (§10.2). */
  get isPrivate(): boolean {
    return this.scene.session.private !== undefined;
  }

  get session() {
    return this.scene.session;
  }

  /** Before the live document arrives, whether the saved scene says private mode is on: it holds a cover (§10.2). */
  get isSavedPrivate(): boolean {
    return this.#savedCovers.mayCover;
  }

  get doc() {
    return this.scene.doc;
  }

  /** Every object by its identifier, as of the last change taken in. */
  get byId(): ReadonlyMap<string, Element> {
    void this.version;
    return this.#drawn.byId;
  }

  /** The scene the stage draws: a version looked at, else the board's own. */
  get #drawn(): LiveScene {
    return this.looking?.scene ?? this.scene;
  }

  /** The objects a viewport shows, with a margin around it. */
  shown(view: Viewport, margin: number): Element[] {
    void this.version;
    return this.#drawn.shown(view, margin);
  }

  /** What a press hits; a connector within `CONNECTOR_REACH` screen pixels, a finger's farther (§6.5). */
  hitAt(point: Point): Element | undefined {
    const coarse = globalThis.matchMedia?.('(pointer: coarse)').matches ?? false;
    return this.#drawn.hitAt(point, (coarse ? CONNECTOR_REACH_COARSE : CONNECTOR_REACH) / this.view.zoom);
  }

  /**
   * Connects the live document; answers the disconnection, which saves what is unsaved and frees
   * the document. `awareness` is this device's first state.
   */
  connect(options: {
    awareness: Record<string, unknown>;
    onPeers: () => void;
    /** Every awareness message, renewals included. */
    onHeard?: (change: { added: number[]; updated: number[]; removed: number[] }, origin: unknown) => void;
  }): () => void {
    const { board, mayWrite: writable, model, history } = this;
    const stop = model.observe((ids, _structural, own) => {
      if (own) this.#ownAt = Date.now();
      // Another writer's change can leave this device's steps with nothing to undo, and a message's
      // Undo with nothing to take back. Read once a turn and only while one is offered.
      else if ((this.canUndo || this.#steps.size > 0) && !this.#undoUnread) {
        this.#undoUnread = true;
        queueMicrotask(() => {
          this.#undoUnread = false;
          this.#stepsGone();
          this.canUndo = history.canUndo;
        });
      }
      this.#changed(ids);
      // Another writer's change can leave a table past its limits or a cell without its row (§3.2).
      if (!own && writable) queueMicrotask(() => this.#settleTables(ids));
    });
    const stopHistory = history.observe(() => this.#historyChanged());
    // A change of background or colour alone is saved as a change of an object is (UC-CNV-01/32, 36).
    const stopBackground = observeBackground(this.doc, () => {
      this.#liveBackground = backgroundIn(this.doc);
      this.#liveBackgroundColor = backgroundColorIn(this.doc);
      if (this.mayWrite && this.isLive && this.model.seeder === undefined && this.#isSaver()) this.#schedule();
    });
    const live = new LiveDocument(this.doc, {
      open: (stated) => whiteboards.liveSocket(board.id, stated) as unknown as LiveSocket,
      writable,
      onStatus: (next) => {
        const reconnected = next === 'connected' && this.status !== 'connected';
        // What the server sends from here until its state vector is its hand-out, drawn once it has all arrived.
        if (next === 'connected' && !this.isLive) this.scene.handingOut();
        this.status = next;
        this.failedAttempts = this.connection?.failedAttempts ?? 0;
        this.refusedFor = this.connection?.refusedFor;
        this.#recheck(reconnected);
      },
      keep: writable ? liveKeeper('whiteboard', board.id) : undefined,
      unkept: isSeed,
      onUnsent: (count) => {
        this.unsent = count;
        unsentDocuments.set(`whiteboard:${board.id}`, count);
      },
      onKeepFailed: (failed) => {
        this.keepFailed = failed;
      },
      onSynced: () => {
        if (this.isLive) return;
        this.isLive = true;
        this.#waitSign.arrived();
        this.scene.arrived();
        // A board with a saved scene and no live document yet: the first writer seeds it, beside
        // what this device put before the server answered.
        if (writable && this.connection?.handedEmpty) model.seed(this.#saved, Date.now(), true);
        this.#syncedAt = Date.now();
        this.#changed();
        if (writable) seedTimer = setTimeout(() => this.#seedCheck(), AWARENESS_TIMEOUT_MS);
      },
    });
    let seedTimer: ReturnType<typeof setTimeout> | undefined;
    const stopSeeding = model.observeSeeding(() => {
      if (model.seeder !== undefined) return this.#seedCheck();
      // The seed's last part: the board is whole, and the saver saves what differs from the saved scene.
      this.#seederSeen = false;
      if (this.#wasSaver) this.#schedule();
    });
    this.connection = live;
    if (writable) this.#waitSign.start();
    live.awareness.setLocalState(writable ? { ...options.awareness, [WRITES_FIELD]: WRITES } : options.awareness);
    live.awareness.on('change', options.onPeers);
    if (options.onHeard) live.awareness.on('update', options.onHeard);
    const peersChanged = () => this.#recheck(false);
    live.awareness.on('change', peersChanged);
    return () => {
      clearTimeout(this.#timer);
      clearTimeout(seedTimer);
      this.#waitSign.stop();
      stopSeeding();
      if (this.isLive && writable && (this.#isSaver() || (this.#connected() && Date.now() - this.#ownAt <= LEAVE_SAVE_MS))) void this.save();
      stop();
      stopHistory();
      stopBackground();
      live.awareness.off('change', options.onPeers);
      if (options.onHeard) live.awareness.off('update', options.onHeard);
      live.awareness.off('change', peersChanged);
      live.destroy();
      this.uploads.leave();
      unsentDocuments.forget(`whiteboard:${board.id}`);
      this.connection = undefined;
      this.#leaveLooking();
      this.scene.destroy();
      // Words offered back belong to this board: their warnings do not outlive it.
      for (const offer of [...this.#wordsOffered.keys()]) this.#closeOffer(offer);
      this.#isLeft = true;
      this.#closeResolveFailed();
    };
  }

  /**
   * Tables another writer changed, settled (`Board.settleTable`): where rows or columns holding
   * words stand past the limits - two people added them at once - the toast says so once, since
   * they are kept but neither drawn nor saved (`specification-client.md` §3.2).
   */
  #settleTables(ids: ReadonlySet<string>): void {
    for (const id of ids) {
      const past = this.model.settleTable(id);
      this.#lostLine(id);
      if (past === 0) { this.#pastLimit.delete(id); continue; }
      if (this.#pastLimit.has(id)) continue;
      this.#pastLimit.add(id);
      toast.show({ text: t('app.whiteboards.table_past_limit', { rows: String(MAX_ROWS), cols: String(MAX_COLS) }), tone: 'warning' });
    }
  }

  /**
   * A cell or a line held by its place (`@n`, `#linesOf`) - chosen on the saved scene before the
   * live document came - held by its ids once the live document holds the table. The document
   * seeded from that scene has its rows and columns in the same order. No field opens before then.
   */
  #placesToIds(): void {
    const byPlace = (ids: readonly string[] | undefined, line: string) => (line.startsWith('@') ? ids?.[Number(line.slice(1))] ?? line : line);
    const remap = (id: string, ref: CellRef): CellRef => {
      const lines = this.model.lines(id);
      return lines && lines.rows.length > 0 ? { row: byPlace(lines.rows, ref.row), col: byPlace(lines.cols, ref.col) } : ref;
    };
    const { cells, tableMenu } = this;
    if (cells?.anchor.row.startsWith('@') || cells?.focus.row.startsWith('@')) this.cells = cells && { ...cells, anchor: remap(cells.id, cells.anchor), focus: remap(cells.id, cells.focus) };
    if (tableMenu?.line.startsWith('@')) {
      const lines = this.model.lines(tableMenu.id);
      if (lines && lines.rows.length > 0) this.tableMenu = { ...tableMenu, line: byPlace(tableMenu.axis === 'row' ? lines.rows : lines.cols, tableMenu.line) };
    }
  }

  /**
   * After a change, the cell in the field and the line of an open menu are looked for again (§3.2).
   * A field whose row or column another person took out closes, its words gone with their row; one
   * whose row only stands past the limits - two added at once - keeps its words there, unsaved until
   * it stands again, as the limit's note says. A menu whose line is gone closes.
   */
  #keepCells(): void {
    const id = this.editing;
    const ref = this.editingRef;
    const lines = id && ref ? this.#linesOf(id) : undefined;
    if (id && ref && lines && !(lines.rows.includes(ref.row) && lines.cols.includes(ref.col))) {
      const text = storedText(this.draft);
      this.editing = undefined;
      this.editingRef = undefined;
      this.cells = undefined;
      this.parts.surface?.focus();
      if (lines.allRows.includes(ref.row) && lines.allCols.includes(ref.col)) {
        // Words are kept past the limits and said here, once; an empty row or column is taken out
        // when the table is settled, and a line this device added is said lost then (`#lostLine`).
        if (text !== '') {
          queueMicrotask(() => this.#step(() => this.model.setCell(id, ref.row, ref.col, text)));
          this.#pastLimit.add(id);
          toast.show({ text: t('app.whiteboards.table_past_limit', { rows: String(MAX_ROWS), cols: String(MAX_COLS) }), tone: 'warning' });
        }
      } else toast.show({ text: t('app.whiteboards.table_cell_gone'), tone: 'warning' });
    }
    if (this.tableMenu && this.tableMenuIndex === undefined) this.tableMenu = undefined;
  }

  /**
   * The row or column this device put in to reach the limit, at the first settle after it: where
   * another person's at the same moment left it out (§3.2) - an empty one is taken out, one with
   * words kept past the limits - it is said once, so the "added" this device said is not the last
   * word. Where it stands, or was taken out since, nothing is said, then or later.
   */
  #lostLine(id: string): void {
    const own = this.#atLimit.get(id);
    const lines = own ? this.model.lines(id) : undefined;
    if (!own || !lines) return;
    this.#atLimit.delete(id);
    const [shown, all, most] = own.axis === 'row' ? [lines.rows, lines.allRows, MAX_ROWS] : [lines.cols, lines.allCols, MAX_COLS];
    if (shown.includes(own.line) || shown.length < most) return;
    // One kept past the limits is said by the limit's own note.
    if (!all.includes(own.line)) toast.show({ text: t(own.axis === 'row' ? 'app.whiteboards.table_row_lost' : 'app.whiteboards.table_col_lost', { maximum: String(most) }), tone: 'warning' });
  }

  #changed(ids?: ReadonlySet<string>): void {
    const { scene, model } = this;
    if (!scene.refresh(ids)) return;
    // A version looked at stays drawn; the board's own changes are taken in beneath it.
    if (!this.looking) this.elements = scene.elements;
    if (ids) this.#size.apply(ids, (id) => scene.byId.get(id));
    else this.#size.reset(scene.elements);
    this.sceneBytes = this.#size.bytes;
    this.version += 1;
    this.#placesToIds();
    if (this.editingRef || this.tableMenu) this.#keepCells();
    if (this.editing && !this.editingRef && !this.model.get(this.editing)) this.#editingGone();
    for (const [offer, { state }] of [...this.#wordsOffered]) {
      const now = offerState(offer, this.model.get(offer.kept.id));
      if (!now) this.#closeOffer(offer);
      else if (now !== state) this.#offerBack(offer, now);
    }
    if (this.heldByNewer?.id !== undefined && !this.model.get(this.heldByNewer.id)) { this.heldByNewer = undefined; this.heldSaver = undefined; }
    this.makers = new Map(scene.elements.flatMap((e) => {
      const by = e.kind === 'STICKY' ? model.makerOf(e.id) : undefined;
      return by ? [[e.id, by] as const] : [];
    }));
    this.#wasSaver = this.mayWrite && this.isLive && this.#isSaver();
    if (this.#wasSaver && this.model.seeder === undefined) this.#schedule();
  }

  /** The peers changed or the connection came back: a writer that is the saver only now saves what is unsaved (§3.5). */
  #recheck(reconnected: boolean): void {
    const was = this.#wasSaver;
    const now = this.mayWrite && this.isLive && this.#isSaver();
    this.#wasSaver = now;
    this.#heldSaverChanged();
    // Only a saver compares: the held scene's key is not taken for a reader.
    if (now && owesSave({ was, now, reconnected, seeding: this.model.seeder !== undefined }, () => saveKey(this.model.scene(), this.background, this.backgroundColor), this.#held)) this.#schedule();
    this.#seedCheck();
  }

  /** A seed in parts whose seeder left before its last part: the saver seeds the saved scene again (§3.5). */
  #seedCheck(): void {
    const seeder = this.model.seeder;
    if (!this.mayWrite || !this.isLive || seeder === undefined) return;
    const states = this.connection?.awareness.getStates() ?? new Map();
    if (states.has(seeder)) this.#seederSeen = true;
    if (!seedLeft(seeder, states, this.#seederSeen || Date.now() - this.#syncedAt >= AWARENESS_TIMEOUT_MS) || !this.#isSaver()) return;
    this.#seederSeen = false;
    this.model.reseed(this.#saved, Date.now());
  }

  #schedule(): void {
    clearTimeout(this.#timer);
    const now = Date.now();
    this.#firstUnsaved ??= now;
    this.#timer = setTimeout(() => {
      if (this.#isSaver()) void this.save();
    }, waitFor(this.sceneBytes, now - this.#firstUnsaved));
  }

  #connected(): boolean {
    return this.status === 'connected' && this.connection !== undefined;
  }

  /** Who of a newer version saves while the save is held by a newer object, read from the others' states. */
  #heldSaverChanged(): void {
    const states = this.heldByNewer ? this.connection?.awareness.getStates() : undefined;
    const id = states ? newerSaver(states) : undefined;
    const name = id === undefined ? undefined : (states?.get(id) as { name?: unknown } | undefined)?.name;
    const next = id === undefined ? undefined : typeof name === 'string' && name ? name : t('app.whiteboards.someone');
    if (next !== this.heldSaver) this.heldSaver = next;
  }

  /**
   * Chooses the object a newer Hubtask's content holds the save for and shows it whole, with air,
   * in the room the note leaves below it: moved the least way, it stood at the stage's edge.
   */
  showHeld(): void {
    const object = this.heldByNewer?.id === undefined ? undefined : this.byId.get(this.heldByNewer.id);
    if (!object) return;
    this.choose([object.id]);
    const room = this.room();
    const surface = this.parts.surface?.getBoundingClientRect();
    const note = this.parts.held?.getBoundingClientRect();
    if (surface && note && note.height > 0) room.top = Math.max(room.top, note.bottom - surface.top);
    this.view = fitShown(this.view, box(object), room);
  }

  /** Whether this device saves now. */
  #isSaver(): boolean {
    const live = this.connection;
    if (!live || !this.mayWrite || !this.#connected()) return false;
    return isSaver(live.awareness.getStates(), this.doc.clientID, this.#failures >= FAILURES_BEFORE_SILENCE);
  }

  /**
   * Saves the scene beside the live document where it differs from what the server holds; a
   * failure is said once, in the note below the title island, with the server's reason where it
   * refused (scene states). Answers whether the scene is saved.
   */
  async save(): Promise<boolean> {
    try {
      await this.keep();
      return true;
    } catch (error) {
      const rendered = renderProblem(error as never, messages);
      const reason = rendered.isServerFault ? '' : rendered.sentence ?? rendered.message;
      const refused = [...rendered.fields.keys()].map((path) => /elements\/(\d+)/u.exec(path)?.[1]).find((at) => at !== undefined);
      const object = refused === undefined ? undefined : this.model.scene()[Number(refused)];
      this.saveFailedReason = object && reason ? `${reason} ${t('app.whiteboards.save_failed_object', { name: this.nameOf(object) })}` : reason;
      return false;
    }
  }

  /** An object as a sentence names it: its kind, and its words where it has any. */
  nameOf(e: Element): string {
    const kind = t(kindCode(e.kind, true));
    const words = this.wordsOf(e);
    return words ? `${kind}: ${words}` : kind;
  }

  /** Saves the scene where it differs from what the server holds; a failure is the caller's. */
  async keep(): Promise<void> {
    // A seed whose parts have not all arrived is not the board: saved, it would replace the whole.
    if (this.model.seeder !== undefined) return;
    const scene = this.model.scene();
    const key = saveKey(scene, this.background, this.backgroundColor);
    if (key === this.#held) { this.#firstUnsaved = undefined; return; }
    this.#firstUnsaved = undefined;
    return this.#saves.run(key, () => this.#send(scene, key));
  }

  /** Sends the scene of `key` to the server, and takes its answer as what the server holds. */
  async #send(scene: readonly Element[], key: string): Promise<void> {
    const asked = this.version;
    let stored: { scene_bytes?: number };
    try {
      stored = await whiteboards.saveScene(this.board, scene as never, backgroundIn(this.doc), backgroundColorIn(this.doc));
    } catch (error) {
      this.#failures += 1;
      const held = heldByNewer(error as never, scene);
      if (held) {
        // Only a newer writer can save this: step aside at once, and say it quietly (D-29).
        this.heldByNewer = held;
        this.saveFailed = false;
        this.#failures = Math.max(this.#failures, FAILURES_BEFORE_SILENCE);
        this.connection?.awareness.setLocalStateField(SAVES_FIELD, false);
        this.#heldSaverChanged();
        throw error;
      }
      this.saveFailed = true;
      if (this.#failures === FAILURES_BEFORE_SILENCE) this.connection?.awareness.setLocalStateField(SAVES_FIELD, false);
      throw error;
    }
    if (this.#failures >= FAILURES_BEFORE_SILENCE) this.connection?.awareness.setLocalStateField(SAVES_FIELD, undefined);
    this.#failures = 0;
    this.saveFailed = false;
    this.saveFailedReason = '';
    this.heldByNewer = undefined;
    this.heldSaver = undefined;
    this.#held = key;
    // The server's measure, until the next change re-measures what it touched.
    if (typeof stored.scene_bytes === 'number' && this.version === asked) {
      this.#size.tell(stored.scene_bytes);
      this.sceneBytes = stored.scene_bytes;
    }
  }

  /**
   * The stage's room in its own pixels (§11.2, 2.4.11): below the top islands and the selection
   * bar's band above an object, above the dock and the view's corner, and beside an open pane — at
   * its start on a wide screen, above it where it is a sheet from the foot.
   */
  room(isToastAnEdge = false): Box {
    const surface = this.parts.surface?.getBoundingClientRect();
    // design-system-lint-ignore: a box on the stage, as getBoundingClientRect answers it.
    if (!surface) return { left: 0, top: 0, right: this.view.width, bottom: this.view.height };
    const rect = (element: HTMLElement | null | undefined) => element?.getBoundingClientRect();
    const tops = [this.islands.title, this.islands.people].map(rect).filter((r): r is DOMRect => !!r && r.height > 0);
    const feet = [this.parts.tools, this.parts.zoombar].map(rect).filter((r): r is DOMRect => !!r && r.height > 0);
    const pane = this.pane === undefined ? undefined : rect(document.querySelector<HTMLElement>('[data-board-side]'));
    // Below `medium` the pane is a sheet from the foot (`CanvasPane`); above it, it stands beside the board.
    const isSheet = !!pane && viewport.isCompact;
    if (pane && pane.height > 0 && isSheet) feet.push(pane);
    // The bar stands above the chosen object, as tall as a control with its air above and below.
    const style = getComputedStyle(document.documentElement);
    const length = (name: string) => Number.parseFloat(style.getPropertyValue(name)) || 0;
    const bar = this.writable && !viewport.isCompact ? length('--density-control-md-min') + 2 * length('--sp-100') : 0;
    const right = pane && pane.width > 0 && !isSheet ? Math.min(surface.width, pane.left - surface.left) : surface.width;
    // A message that stands across the room is its edge there, as the dock is.
    const toasts = isToastAnEdge ? rect(document.querySelector<HTMLElement>('[data-toast-stack]')) : undefined;
    if (toasts && toasts.height > 0 && toasts.left - surface.left < right && toasts.right > surface.left) feet.push(toasts);
    return {
      // design-system-lint-ignore: a box on the stage, as getBoundingClientRect answers it.
      left: 0,
      top: Math.max(0, ...tops.map((r) => r.bottom - surface.top)) + bar,
      right,
      bottom: Math.min(surface.height, ...feet.map((r) => r.top - surface.top)),
    };
  }

  /** Where a thing put without a press lands: the last point in the visible room, else its centre (§8.1). */
  landing(): Point {
    return landingPoint(this.view, this.lastPoint, this.room());
  }

  /**
   * How far a box put by an act steps aside, inside the visible room, so it stands on nothing - the
   * placeholders of uploads under way included; a frame may lie under notes, a note in a frame. With
   * the view that shows it where the room had no free place (§8.1).
   */
  #aside(placing: Box, isFrame: boolean): { dx: number; dy: number; view: Viewport | undefined } {
    return landAside(placing, this.#othersOf(isFrame), this.view, this.room());
  }

  /** What an act steps aside from: the board's objects - frames too where it puts one - and the placeholders of uploads under way. */
  #othersOf(isFrame: boolean): Box[] {
    const least = placeholderLeast();
    const placeholders = this.uploads.placeholders.map((each) => standing(each, least, this.view.zoom));
    return [...this.elements.filter((e) => e.kind !== 'CONNECTOR' && (isFrame || e.kind !== 'FRAME')).map((e) => box(e)), ...placeholders];
  }

  /**
   * The board box of a hit: its object's, or the cell's where the hit is a cell of a table that
   * stands upright.
   */
  foundBox(hit: FindHit): Box | undefined {
    const e = this.byId.get(hit.id);
    if (!e) return undefined;
    if (!hit.cell || e.kind !== 'TABLE' || (e.rotation ?? 0) % 360 !== 0) return box(e);
    const layout = this.#tableLayout(e);
    const left = e.x + (layout.lefts[hit.cell.col] ?? 0);
    const top = e.y + (layout.tops[hit.cell.row] ?? 0);
    return { left, top, right: left + (layout.widths[hit.cell.col] ?? 0), bottom: top + (layout.heights[hit.cell.row] ?? 0) };
  }

  /**
   * Shows the hit at a place in the hits, fitted in the room the islands and the find field leave
   * (§12.4), and says where it stands; with no hit it says that nothing was found.
   */
  showFound(at: number): void {
    const hits = this.found;
    if (hits.length === 0) {
      this.findAt = 0;
      if (this.findWords.trim() !== '') announcer.say(t('app.whiteboards.find_none'));
      return;
    }
    this.findAt = Math.min(Math.max(0, at), hits.length - 1);
    const hit = hits[this.findAt];
    const area = hit ? this.foundBox(hit) : undefined;
    if (!area) return;
    const room = this.room();
    const surface = this.parts.surface?.getBoundingClientRect();
    const field = this.parts.find?.getBoundingClientRect();
    if (surface && field && field.height > 0) room.top = Math.max(room.top, field.bottom - surface.top);
    this.view = fitShown(this.view, area, room);
    announcer.say(t('app.whiteboards.find_count', { at: String(this.findAt + 1), count: String(hits.length) }));
  }

  /** Opens find on the board, or brings the focus back to its field. */
  openFind(): void {
    this.mode = 'surface';
    this.isFinding = true;
    this.findAsked += 1;
  }

  /** Closes find on the board; its marks go with it. */
  closeFind(): void {
    this.isFinding = false;
    this.findAt = 0;
  }

  /** Shows the frame at a place in the frames' order, as the phone's pager does. */
  showFrame(i: number): void {
    const frame = this.frames[i];
    if (!frame) return;
    this.framePage = i;
    this.view = fit(this.view, box(frame));
  }

  /**
   * Puts an object at a board point, in the shape and on the grid as chosen, and chooses it;
   * undefined where the board is full. Put by an act rather than a press (`aside`), it steps aside
   * from what it would stand on.
   */
  put(kind: ElementKind, at: Point, extra: Partial<Element> = {}, aside = false): string | undefined {
    if (this.isConnecting) return undefined;
    const frames = this.elements.filter((e) => e.kind === 'FRAME').length;
    const element = placed(kind, at, { shape: this.shape, isSnapOn: this.isSnapOn, frameName: t('app.whiteboards.frame_name', { n: String(frames + 1) }) }, extra);
    const landed = aside ? this.#aside(box(element), kind === 'FRAME') : undefined;
    element.x += landed?.dx ?? 0;
    element.y += landed?.dy ?? 0;
    if (!this.model.add(element, handing(), this.isPrivate)) {
      toast.show({ text: this.fullText(), tone: 'danger' });
      return undefined;
    }
    this.#unmade([element]);
    if (landed?.view) this.view = landed.view;
    // A frame drawn round other frames lies under them and over the frames round it (§3.3).
    const z = kind === 'FRAME' ? nestedFrameZ(box(element), this.model.entries().filter((row) => row.element.id !== element.id)) : undefined;
    if (z !== undefined) this.model.setZ(element.id, z);
    this.choose([element.id]);
    return element.id;
  }

  /**
   * Puts several objects at once, chooses them and says `said`; nothing where the board would
   * overflow. Put by an act (`aside`), they step aside together. Answers whether they were put.
   */
  putAll(next0: Element[], said: string, aside = false, covers?: ReadonlyMap<string, string>): boolean {
    if (this.isConnecting) return false;
    const area = aside ? bounds(next0) : undefined;
    const { dx, dy, view } = area ? this.#aside(area, next0.some((e) => e.kind === 'FRAME')) : { dx: 0, dy: 0, view: undefined };
    const next = dx === 0 && dy === 0 ? next0 : next0.map((e) => ({ ...e, x: e.x + dx, y: e.y + dy }));
    if (next.length === 0) return false;
    if (!this.model.addAll(next, handing(), this.isPrivate, covers)) {
      toast.show({ text: this.fullText(), tone: 'danger' });
      return false;
    }
    this.#unmade(next.filter((e) => !covers?.has(e.id)));
    if (view) this.view = view;
    this.selected = next.filter((e) => e.kind !== 'CONNECTOR').map((e) => e.id);
    announcer.say(said);
    return true;
  }

  /** The board's own words for an act past its objects' limit, the number as the reader writes numbers. */
  fullText(): string {
    const limits = limitsOf(manifest.value?.limits as Record<string, unknown> | undefined);
    return t('whiteboards.too_many_elements', { maximum: formatCount(limits.elements ?? MAX_ELEMENTS, messages.locale) });
  }

  /** Chooses objects with the groups they belong to; one object chosen is announced. */
  choose(ids: string[]): void {
    this.selected = withGroups(this.model.elements(), ids);
    const one = ids.length === 1 ? this.model.get(ids[0] ?? '') : undefined;
    if (!one) return;
    // A shape without words is named by its outline, so the sentence never ends on nothing.
    const kind = t(kindCode(one.kind));
    if (one.kind === 'TABLE') { announcer.say(t('app.whiteboards.chosen_table', { rows: String(tableShape(one).rows), cols: String(tableShape(one).cols) })); return; }
    const words = this.wordsOf(one) || (one.kind === 'SHAPE' ? t(`app.whiteboards.outline_${(one.shape ?? 'RECTANGLE').toLowerCase()}`) : '');
    // One's own covered object says that the others do not read it (D-25).
    const text = words && this.coveredForOthers.has(one.id) ? `${words}, ${t('app.whiteboards.covered_own_label')}` : words;
    announcer.say(text ? t('app.whiteboards.chosen', { kind, text }) : t('app.whiteboards.chosen_bare', { kind }));
  }

  /** Takes the chosen objects off the board as one step, and offers the way back; a locked one stays, and the toast says how many (W-10). */
  remove(): void {
    if (this.isConnecting) return;
    const { history } = this;
    const stayed = this.selected.filter((id) => this.byId.get(id)?.locked).length;
    if (stayed > 0 && stayed === this.selected.length) { this.refuse(); return; }
    // A locked connector that loses an end object stays with that end free (§5.4), and is said.
    const going = new Set(this.selected.filter((id) => !this.byId.get(id)?.locked));
    const freed = this.elements.filter((c) => c.kind === 'CONNECTOR' && c.locked && !going.has(c.id) && (going.has(c.from ?? '') || going.has(c.to ?? ''))).length;
    history.stopCapturing();
    const before = history.size;
    this.model.remove(this.selected);
    history.stopCapturing();
    const step = history.mark(before);
    this.selected = this.selected.filter((id) => this.byId.get(id)?.locked);
    // Everyone drawing sees it gone at once, so the way back is offered where it happened.
    const removed = t('app.whiteboards.removed');
    const said = [removed, ...(stayed > 0 ? [t('app.whiteboards.locked_stayed', { count: String(stayed) })] : []), ...(freed > 0 ? [t('app.whiteboards.locked_lines_freed', { count: String(freed) })] : [])];
    this.#offer({ text: said.join(' '), tone: 'info', ...this.#undoing(step) });
  }

  /** What the person asked for leaves a locked object as it is (W-10, §5.4). */
  refuse(): void {
    toast.show({ text: t('app.whiteboards.locked_refused'), tone: 'warning' });
  }

  /** The chosen objects as drawn. */
  chosenAll(): Element[] {
    return this.selected.map((id) => this.byId.get(id)).filter((e): e is Element => !!e);
  }

  /** What moves with the given objects: a frame carries what lies in it (§5.5). */
  carried(ids: readonly string[]): string[] {
    return this.scene.carried(ids);
  }

  /** Moves the choice by a distance, as one step, a chosen frame with what it holds; a locked one stays. */
  moveChoice(dx: number, dy: number): void {
    if (this.isConnecting) return;
    if (this.selected.length > 0 && this.chosenAll().every((e) => e.locked)) { this.refuse(); return; }
    this.model.move(this.carried(this.selected), dx, dy);
  }

  /** Turns the chosen notes, shapes, texts and pictures by degrees about their centres, as one step (§5.1). */
  turnBy(degrees: number): void {
    if (this.isConnecting) return;
    const turning = this.chosenAll().filter((e) => TURNING.has(e.kind));
    if (turning.length > 0 && turning.every((e) => e.locked)) { this.refuse(); return; }
    this.#step(() => {
      for (const e of turning) {
        const r = normalTurn(turnOf(e) + degrees);
        this.model.update(e.id, { rotation: r === 0 ? undefined : r });
      }
    });
  }

  /** Orders the choice within its layer (§5.6): each in turn, so several keep their order among them. */
  order(how: Order): void {
    if (this.isConnecting) return;
    const all = this.chosenAll();
    if (all.length > 0 && all.every((e) => e.locked)) { this.refuse(); return; }
    const rank = (e: Element) => this.elements.indexOf(e);
    // The one nearest the end it goes to moves first, so the others pass it one by one.
    const up = how === 'front' || how === 'forward';
    const moving = all.filter((e) => !e.locked).sort((a, b) => (up ? rank(b) - rank(a) : rank(a) - rank(b)));
    if (how === 'front' || how === 'back') moving.reverse();
    const { history } = this;
    history.stopCapturing();
    for (const e of moving) {
      const z = this.scene.zFor(e.id, how);
      if (z !== undefined) this.model.setZ(e.id, z);
    }
    history.stopCapturing();
  }

  /** Writes as one undoable step. */
  #step(change: () => void): void {
    const { history } = this;
    history.stopCapturing();
    this.model.doc.transact(change);
    history.stopCapturing();
  }

  /** Moves objects by a layout's distances as one step, and says how many moved. */
  #arrange(moves: Moves): void {
    if (moves.size === 0) return;
    this.#step(() => { for (const [id, by] of moves) this.model.move([id], by.x, by.y); });
    announcer.say(t('app.whiteboards.arranged', { count: String(moves.size) }));
  }

  /** The chosen objects by their world boxes, connectors aside: what align and distribute lay out. */
  #items(): { id: string; box: Box; locked: boolean }[] {
    return this.chosenAll().filter((e) => e.kind !== 'CONNECTOR').map((e) => ({ id: e.id, box: box(e), locked: !!e.locked }));
  }

  /** Aligns the chosen to one edge or centre of the choice's box; a locked one stays and still counts in the box (§5.7). */
  align(how: Align): void {
    if (this.isConnecting) return;
    const items = this.#items();
    if (items.length > 0 && items.every((e) => e.locked)) { this.refuse(); return; }
    const moves = alignBoxes(items, how);
    for (const e of items) if (e.locked) moves.delete(e.id);
    this.#arrange(moves);
  }

  /** Lays the chosen out with equal gaps across or down; the first and the last stay. */
  distributeAll(axis: 'x' | 'y'): void {
    if (this.isConnecting) return;
    const items = this.#items();
    if (items.length > 0 && items.every((e) => e.locked)) { this.refuse(); return; }
    const moves = distribute(items, axis);
    for (const e of items) if (e.locked) moves.delete(e.id);
    this.#arrange(moves);
  }

  /** Lays the chosen out in a grid, in reading order, a gap of 24 between (§5.7); frames and locked ones stay. */
  tidyGrid(): void {
    if (this.isConnecting) return;
    const notes = readingOrder(this.chosenAll().filter((e) => e.kind !== 'CONNECTOR' && e.kind !== 'FRAME' && !e.locked));
    this.#arrange(tidyGrid(notes.map((e) => ({ id: e.id, box: box(e) })), 24));
  }

  /**
   * Moves a frame one place up or down in the frames' order, and writes every frame's `slide` as
   * its place, as one step (§10.3): whole numbers from 1, as the server keeps them.
   */
  moveFrame(id: string, step: -1 | 1): void {
    this.placeFrame(id, this.frames.findIndex((e) => e.id === id) + step);
  }

  /** Puts a frame at a place in the frames' order, as a dragged row does: every `slide` in one step. */
  placeFrame(id: string, to: number): void {
    if (this.isConnecting) return;
    const order = this.frames.slice();
    const at = order.findIndex((e) => e.id === id);
    const frame = order[at];
    if (!frame || to < 0 || to >= order.length || to === at) return;
    order.splice(at, 1);
    order.splice(to, 0, frame);
    this.#step(() => order.forEach((e, i) => { if (e.slide !== i + 1) this.model.update(e.id, { slide: i + 1 }); }));
    announcer.say(t('app.whiteboards.frame_moved', { name: frame.text || t('app.whiteboards.kind_frame'), at: String(to + 1), count: String(order.length) }));
  }

  /**
   * Takes back this device's last change, for everyone drawing. Never while a version is looked
   * at: the live board would change unseen beneath it.
   */
  undo(): void {
    if (this.isConnecting || this.#refuseLooking()) return;
    this.selected = [];
    const wasPrivate = this.isPrivate;
    const restoreThere = this.#restoreThere();
    announcer.say(this.#saidWith(this.history.undo(Date.now()) ? 'app.whiteboards.undone' : 'app.whiteboards.nothing_to_undo', wasPrivate));
    this.#historyChanged();
    this.#importGone();
    this.#restoreGone(restoreThere);
  }

  /**
   * Takes back the one step a toast names, wherever it stands in this device's history: later
   * changes stay. Never while a version is looked at, as `undo`.
   */
  undoStep(step: HistoryStep): void {
    if (this.isConnecting || this.#refuseLooking()) return;
    this.selected = [];
    const wasPrivate = this.isPrivate;
    const restoreThere = this.#restoreThere();
    announcer.say(this.#saidWith(this.history.undoStep(step, Date.now()) ? 'app.undo.done' : 'app.whiteboards.nothing_to_undo', wasPrivate));
    this.#historyChanged();
    this.#importGone();
    this.#restoreGone(restoreThere);
  }

  /** Whether this device's last restore is still on the undo stack, read before an undo. */
  #restoreThere(): boolean {
    return this.#restoreStep !== undefined && this.history.has(this.#restoreStep);
  }

  /**
   * A restore this device's undo took off the undo stack: the others' message that it was brought
   * back is no longer true. One whose undo would change nothing stands while another step is undone.
   */
  #restoreGone(wasThere: boolean): void {
    if (!wasThere || this.#restoreThere()) return;
    this.#restoreStep = undefined;
    this.onRestoreUndone?.();
  }

  /** What the bar offers and which toasts stay, read again: a step passed or dropped tells no listener. */
  #historyChanged(): void {
    this.#stepsGone();
    this.canUndo = this.history.canUndo;
    this.canRedo = this.history.canRedo;
  }

  /** A toast's *Undo* for its act's step, or none where the act added no step. */
  #undoing(step: HistoryStep | undefined): { undo?: () => void; step?: HistoryStep } {
    return step ? { undo: () => this.undoStep(step), step } : {};
  }

  /** Each toast whose step is no longer there to undo closes: its *Undo* would act on nothing. */
  #stepsGone(): void {
    for (const [handle, step] of this.#steps) {
      if (handle.isShown() && this.history.holds(step)) continue;
      handle.dismiss();
      this.#steps.delete(handle);
    }
  }

  redo(): void {
    if (this.isConnecting || this.#refuseLooking()) return;
    this.selected = [];
    const wasPrivate = this.isPrivate;
    announcer.say(this.#saidWith(this.history.redo(Date.now()) ? 'app.whiteboards.redone' : 'app.whiteboards.nothing_to_redo', wasPrivate));
  }

  /**
   * An undo's or a redo's sentence, and the switch's where it brought a cover back and so switched
   * private mode on (§10.2): one sentence, as the live region keeps the last of one tick. The others
   * are told by their session, as of a switch by hand (`SessionState.changed`).
   */
  #saidWith(code: string, wasPrivate: boolean): string {
    return [t(code), ...(!wasPrivate && this.isPrivate ? [t('app.whiteboards.private_started')] : [])].join(' ');
  }

  /**
   * Whether a version is looked at, said with the reason the board's changing acts give then: a
   * message seen once, none added while it stands, and heard at each refused act.
   */
  #refuseLooking(): boolean {
    if (!this.looking) return false;
    const text = t('app.whiteboards.looking_menu_reason');
    if (!toast.entries.some((each) => each.text === text)) toast.show({ text, tone: 'info' });
    else announcer.say(text);
    return true;
  }

  /** A toast whose act changes the board: closed when a version is looked at, where it cannot act. */
  #offer({ step, ...spec }: Parameters<typeof toast.show>[0] & { step?: HistoryStep }): ToastHandle {
    const handle = toast.show(spec);
    if (step) this.#steps.set(handle, step);
    // A toast closed meanwhile has nothing left to close: its handle goes.
    this.#offers = [...this.#offers.filter((each) => each.isShown()), handle];
    return handle;
  }

  /**
   * The words an object is read and announced by. `unavailable` names what is out of the reader's
   * reach; an export, read by others, says it without "to you".
   */
  wordsOf(e: Element, unavailable = t('app.whiteboards.card_unavailable')): string {
    if (this.covered.has(e.id)) return t('app.whiteboards.covered');
    // A card not resolved yet has no words: neither a title nor "not available".
    if (e.kind === 'CARD') { const target = this.cardOf(e); return target ? (target.available ? target.title ?? unavailable : unavailable) : ''; }
    if (e.kind === 'LINK') return e.url ?? '';
    if (e.kind === 'IMAGE' || e.kind === 'FILE') return e.text || media.fileNameOf(e.media_id) || '';
    if (e.kind === 'TABLE') return tableText(e, (ref) => this.chipName(ref, unavailable));
    return SIZED_KINDS.has(e.kind) ? plainOf(e.text ?? '', (ref) => this.chipName(ref, unavailable)) : e.text ?? '';
  }

  /**
   * A chip's name (§4.3): a person's, else the mention's own label; an entry's as the reader may
   * see it, else the words for one out of reach.
   */
  chipName(ref: Chip, unavailable = t('app.whiteboards.card_unavailable')): string {
    return chipLabel(ref, (id) => this.cards.get(id), (id) => accounts.nameOf(id), unavailable);
  }

  // --- Cards, resolved for the reader --------------------------------------------------------------

  cardOf(e: Element): ReferenceTarget | undefined {
    return e.target ? this.cards.get(e.target.id.toLowerCase()) : undefined;
  }

  /** What the board's cards and chips name, to be resolved: entries, pages and boards (§8.7). */
  references(): { kind: CardTarget['kind']; id: string }[] {
    return cardReferences(this.elements, chipEntries);
  }

  /**
   * Resolves the cards not asked for yet, those in the view first, a request of a hundred after the
   * other. What was resolved stays until its new answer arrives: a card that is still named never
   * reads as out of reach in between - after *Back to now* above all. A failed request is said by one
   * message, with *Try again*, until its cards resolve; its cards stay without words, never "not available".
   */
  async resolveCards(refs: readonly { kind: CardTarget['kind']; id: string }[]): Promise<void> {
    const fresh = this.#asked.take(refs);
    if (fresh.length === 0) return;
    const { view } = this;
    const seen = { left: view.x, top: view.y, right: view.x + view.width / view.zoom, bottom: view.y + view.height / view.zoom };
    await resolveAll(visibleFirst(fresh, this.elements, chipEntries, seen), (targets) => {
      if (this.#isLeft) return;
      const next = new Map(this.cards);
      for (const target of targets) next.set(target.id.toLowerCase(), target);
      this.cards = next;
      this.namesEpoch += 1;
      if (this.#unresolved.resolved(targets.map((target) => target.id))) this.#closeResolveFailed();
      accounts.resolve(targets.map((target) => target.assignee_id));
    }, undefined, (chunk, error) => {
      if (this.#isLeft) return;
      this.#asked.forget(chunk.map((each) => each.id));
      if (!this.#unresolved.failed(chunk.map((each) => each.id))) return;
      this.#resolveFailed = toast.show({
        text: t('app.whiteboards.cards_failed', { reason: renderProblem(error as never, messages).message }),
        tone: 'danger',
        action: { label: t('app.retry'), run: () => { this.#closeResolveFailed(); if (!this.#isLeft) void this.resolveCards(this.references()); } },
      });
    });
  }

  #closeResolveFailed(): void {
    this.#unresolved.reset();
    this.#resolveFailed?.dismiss();
    this.#resolveFailed = undefined;
  }

  /** The name at a note's foot: the first word of its maker's, as the board says people. */
  makerName(e: Element): string {
    return (accounts.nameOf(this.makers.get(e.id)) ?? '').trim().split(/\s+/)[0] ?? '';
  }

  /** Ticks a card's entry, or opens it again. */
  async tick(e: Element): Promise<void> {
    const target = this.cardOf(e);
    // Only an entry is done or not; a page's or a board's card has no tick.
    if (!target?.available || !e.target || cardKind(e) !== 'ENTRY') return;
    try {
      await items.setCompleted(e.target.id, !target.completed, crypto.randomUUID());
      this.#asked.forget([e.target.id]);
      await this.resolveCards(this.references());
    } catch (error) {
      toast.show({ text: t('app.whiteboards.card_failed', { reason: renderProblem(error as never, messages).message }), tone: 'danger' });
    }
  }

  // --- The pane beside the board (user-experience.md §7.2) ---------------------------------------

  /** What opened the pane where the pane has no button of its own (the board's menu, §11.1). */
  private paneOpener: HTMLElement | undefined;

  async togglePane(next: Pane, opener?: HTMLElement | null): Promise<void> {
    const was = this.pane;
    this.pane = this.pane === next ? undefined : next;
    this.paneOpener = this.pane ? opener ?? undefined : undefined;
    if (!this.pane) {
      this.#paneClosed(was);
      return;
    }
    if (this.pane === 'history' && !this.versions) this.historyRead = this.openHistory();
    if (this.pane === 'links' && !this.backlinks) void this.openBacklinks();
    await tick();
    document.getElementById('board-sheet-title')?.focus();
  }

  // --- The view, from the corner's controls (`commands.ts`) ---------------------------------------

  /** Zooms about the view's centre. */
  zoomBy(factor: number): void {
    this.view = zoomAt(this.view, { x: this.view.width / 2, y: this.view.height / 2 }, factor);
  }

  /** The board at its own size, about the view's centre. */
  zoomReset(): void {
    this.zoomBy(1 / this.view.zoom);
  }

  /** Everything the board holds in the view. */
  fitAll(): void {
    const all = bounds(this.elements);
    if (all) this.view = fit(this.view, all);
  }

  /** The chosen objects in the view, with their room around them. */
  fitChosen(): void {
    const area = bounds(this.selected.map((id) => this.byId.get(id)).filter((e): e is Element => !!e), this.byId);
    if (!area) return;
    // A writer's chosen table draws a "+" with its word past its right side and its foot (§7.4): the fit leaves them room.
    const hasEnds = this.chosen?.kind === 'TABLE' && this.writable && !this.chosen.locked && !viewport.isCompact;
    this.view = hasEnds ? fit(this.view, area, FIT_MARGIN + this.#tableEndsReach()) : fit(this.view, area);
  }

  /** How far a table's end "+" and its word reach past its side, in screen pixels: as `TableEdges` draws them. */
  #tableEndsReach(): number {
    const style = getComputedStyle(document.documentElement);
    const length = (name: string) => Number.parseFloat(style.getPropertyValue(name)) || 0;
    const words = [t('app.whiteboards.table_row_add'), t('app.whiteboards.table_col_add')];
    const word = Math.max(...words.map((text) => this.#measure.width(text, { size: length('--fs-090') })));
    return length('--sp-300') + length('--sp-200') + length('--sp-150') + word;
  }

  /** Moves the view by screen pixels. */
  panBy(dx: number, dy: number): void {
    this.view = { ...this.view, x: this.view.x + dx / this.view.zoom, y: this.view.y + dy / this.view.zoom };
  }

  /** Grows or shrinks the chosen objects that may change, as one step; at least a handle's side. */
  resizeBy(dw: number, dh: number): void {
    if (this.isConnecting) return;
    const { history, model } = this;
    history.stopCapturing();
    model.doc.transact(() => {
      if (this.chosenAll().every((e) => e.locked)) { this.refuse(); return; }
      for (const id of this.selected) {
        const e = model.get(id);
        if (!e || e.locked || e.kind === 'CONNECTOR') continue;
        const sized = sizedByKey(e, dw, dh);
        // A stroke's points scale with its box, as a grip scales them.
        const points = e.kind === 'STROKE' && e.points ? { points: scaledPoints(e.points, e, sized) } : {};
        model.update(id, { ...sized, ...points });
      }
    });
    history.stopCapturing();
  }

  toggleMap(): void {
    this.isMapShown = !this.isMapShown;
  }

  async openPane(next: Pane): Promise<void> {
    if (this.pane !== next) await this.togglePane(next);
  }

  /** Closes the pane and hands the focus back to what opened it, or to the board. */
  closePane(): void {
    const was = this.pane;
    this.pane = undefined;
    this.#paneClosed(was);
    const opener = (this.paneOpener?.isConnected ? this.paneOpener : undefined) ?? document.querySelector<HTMLElement>(`[data-board-sheet="${was}"]`);
    this.paneOpener = undefined;
    if (opener) opener.focus();
    else this.parts.surface?.focus();
  }

  /**
   * The import's report stays until its own pane is closed (§9.1): another pane opened over it
   * gives way to it again when it closes, so the report is never lost unseen.
   */
  #paneClosed(was: Pane | undefined): void {
    this.dropPendingPin();
    if (was === 'import') {
      this.imported = undefined;
      forgetHanded(handing(), this.board.id);
    } else if (this.imported) this.pane = 'import';
  }

  // --- Comments pinned to objects and places (UC-CNV-09) -----------------------------------------

  /** Reads the comments again after their read failed; the board's subscription takes the answer. */
  async readCommentsAgain(): Promise<void> {
    await engine.refresh({ path: boardCommentsPath(this.board.id) });
  }

  /**
   * The comment tool was pressed at a place or on an object: the comments open with a new thread
   * there, and what is typed next is its comment, not the board's keys.
   */
  async placeComment(at: Point | undefined, on: string | undefined): Promise<void> {
    this.commentAt = at;
    this.commentOn = on;
    this.openThread = undefined;
    await this.openPane('comments');
    await tick();
    document.querySelector<HTMLElement>('[data-board-composer] textarea')?.focus();
  }

  /** The new thread's pending pin is given up: sent, Escape, another tool, or the pane closed. */
  dropPendingPin(): void {
    this.commentAt = undefined;
    this.commentOn = undefined;
  }

  /** Escape in the new comment's field: the pending pin is given up and the board takes the keys again. */
  giveUpPin(): boolean {
    if (this.commentAt === undefined && this.commentOn === undefined) return false;
    this.dropPendingPin();
    this.parts.surface?.focus();
    return true;
  }

  /**
   * Opens the comments for a new thread, at the chosen object or the view; an object the pane now
   * covers is brought into the room beside it, as a thread shown is.
   */
  async commentHere(): Promise<void> {
    this.dropPendingPin();
    this.openThread = undefined;
    await this.openPane('comments');
    await tick();
    const { chosen } = this;
    if (chosen && revealed(this.view, box(chosen), this.room())) this.showInRoom({ x: chosen.x + chosen.width / 2, y: chosen.y + chosen.height / 2 });
  }

  /** A new thread stands at the chosen object's corner, or in the middle of the view. */
  pinHere(): { element_id?: string; x: number; y: number } {
    const { chosen } = this;
    if (chosen) {
      const at = pinOf({ id: '', parent_id: null, element_id: chosen.id, x: 0, y: 0, resolved: false, deleted: false }, this.byId);
      return { element_id: chosen.id, x: Math.round(at.x), y: Math.round(at.y) };
    }
    const at = this.commentAt ?? this.landing();
    return { x: Math.round(at.x), y: Math.round(at.y) };
  }

  /**
   * What a thread is pinned to, as its head in the pane names it: the object's kind and the start of
   * its words - none where private mode covers them for this person (§10.2) -, or nothing for a place.
   */
  threadAt(comment: Pick<WhiteboardComment, 'element_id'>): { kind: ElementKind; words: string } | undefined {
    const e = comment.element_id ? this.byId.get(comment.element_id) : undefined;
    if (!e) return undefined;
    const line = this.covered.has(e.id) ? '' : (this.wordsOf(e).split('\n').find((each) => each.trim() !== '') ?? '').trim();
    return { kind: e.kind, words: shortWords(line, THREAD_WORDS) };
  }

  /**
   * The view a board opens with: all it holds, never larger than its own size, in the room the
   * islands, the dock and a pane it opens with (an import's report) leave; a phone's on its first frame.
   */
  fitOpening(): void {
    const { elements } = this;
    const first = viewport.isCompact ? elements.find((e) => e.kind === 'FRAME') : undefined;
    if (first) { this.view = fit(this.view, box(first)); return; }
    const all = bounds(elements);
    if (!all) return;
    this.view = fitShown(this.view, all, this.room(this.pane === 'import'));
  }

  /**
   * The object an address names (`/whiteboards/<id>#<element>`, a frame's card, a page's embed),
   * fitted into the room the islands and the dock leave: a frame with nothing chosen, any other
   * object chosen (§12.4); false where it names none.
   */
  fitNamed(named: string): boolean {
    const object = named ? this.byId.get(named) : undefined;
    if (!object) return false;
    this.view = fitShown(this.view, box(object), this.room());
    if (object.kind !== 'FRAME') {
      this.choose([object.id]);
      return true;
    }
    // The phone's pager names the frame shown, not the first.
    this.framePage = Math.max(0, this.frames.findIndex((e) => e.id === object.id));
    return true;
  }

  /** Brings a thread's place into the middle of the view, its object chosen; `stopFollowing` ends a follow. */
  showThread(comment: WhiteboardComment, stopFollowing: () => void): void {
    // The object's middle where it still stands, else the pin's place.
    const object = comment.element_id ? this.byId.get(comment.element_id) : undefined;
    const at = object ? { x: object.x + object.width / 2, y: object.y + object.height / 2 } : pinOf(comment, this.byId);
    stopFollowing();
    // Shown, not chosen (scene comments): the thread is open and its object in the room.
    this.showInRoom(at);
  }

  /** A board point in the middle of the room the islands and the pane leave: on a phone above the sheet, never under it. */
  showInRoom(at: Point): void {
    const { view } = this;
    const room = this.room();
    this.view = { ...view, x: at.x - (room.left + room.right) / 2 / view.zoom, y: at.y - (room.top + room.bottom) / 2 / view.zoom };
  }

  // --- The history (UC-CNV-06) and what points here (UC-CNV-07) -----------------------------------

  /** The read of the history the pane's opening started, while it may still be on its way. */
  historyRead: Promise<void> | undefined;

  async openHistory(): Promise<void> {
    try {
      this.versions = await whiteboards.versions(this.board.id);
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    }
  }

  /**
   * The name of the version saved at `at`, read from the history, where it has one: the message that
   * another person brought it back names it (D-28). None where the history cannot be read.
   */
  async restoredVersion(restore: { at: string; version?: number }): Promise<RestoredVersion | undefined> {
    try {
      const versions = await whiteboards.versions(this.board.id);
      this.versions = versions;
      const found = restoredVersion(restore, versions);
      return found && { name: shownName(found), when: formatDateTimeAmong(found.created_at, versions.map((each) => each.created_at), messages.locale) };
    } catch {
      return undefined;
    }
  }

  /** Draws a version in place of the board, read-only; the board's own changes go on beneath it. */
  async lookAt(seq: number): Promise<void> {
    const asked = (this.#looks += 1);
    try {
      const read = await whiteboards.version(this.board.id, seq);
      // A later choice - *Now*, another version, the board left - came first: this answer is late.
      if (asked !== this.#looks) return;
      const elements = (read.elements ?? []) as Element[];
      const { elements: _drawn, ...version } = read;
      this.#leaveLooking();
      this.selected = [];
      this.editing = undefined;
      this.tool = 'select';
      this.looking = { version, scene: new LiveScene(elements, true), covers: savedCovers(elements) };
      for (const offered of this.#offers.splice(0)) offered.dismiss();
      this.elements = this.looking.scene.elements;
      this.version += 1;
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    }
  }

  /** *Back to now*: the board as it stands again. */
  backToNow(): void {
    this.#looks += 1;
    if (!this.looking) return;
    this.#leaveLooking();
    this.selected = [];
    this.elements = this.scene.elements;
    this.version += 1;
  }

  #leaveLooking(): void {
    this.#looks += 1;
    this.looking?.scene.destroy();
    this.looking = undefined;
  }

  /** *Bring this back* on the version looked at: asked first, as from the history's row. */
  bringBackLooked(): void {
    if (!this.looking || !this.mayWrite || !this.isLive) return;
    if (this.#isShown(this.looking.version, this.looking.scene.elements)) return;
    this.restoring = this.looking.version;
    this.isRestoreAsked = true;
  }

  /** *Bring back* from the history's row: asked first, unless the board shows that version already. */
  async askBringBack(version: WhiteboardVersion): Promise<void> {
    try {
      const read = await whiteboards.version(this.board.id, version.seq);
      if (this.#isShown(version, (read.elements ?? []) as Element[])) return;
    } catch {
      // Unread, the question is asked as before; bringing back reads it again and says what fails.
    }
    this.restoring = version;
    this.isRestoreAsked = true;
  }

  /** Whether the board shows a version's objects now: it says that nothing would change, and nothing is asked. */
  #isShown(version: WhiteboardVersion, elements: readonly Element[]): boolean {
    if (!isSameScene(this.model.scene(), elements)) return false;
    this.#offer({ text: t(...versionWords(shownName(version), formatDateTime(version.created_at, messages.locale), 'app.whiteboards.version_already', 'app.whiteboards.version_already_named')), tone: 'info' });
    return true;
  }

  /**
   * An older version brought back: its objects in place of the scene, for everyone drawing. What
   * stood is saved and named first, so a later save of the same drawing session cannot fold over
   * it in the history; and the change is one step to undo.
   */
  async bringBack(seq: number): Promise<void> {
    const { board, model, history } = this;
    this.isRestoreAsked = false;
    this.restoring = undefined;
    this.backToNow();
    // The band whose act opened the dialog is gone with the version: the focus goes to the board.
    void tick().then(() => this.parts.surface?.focus());
    try {
      const version = await whiteboards.version(board.id, seq);
      const when = formatDateTime(version.created_at, messages.locale);
      let step: HistoryStep | undefined;
      let startedPrivate = false;
      const restored = await keepThenReplace({
        isThere: () => isSameScene(model.scene(), version.elements ?? []),
        // Not save(), which reports and goes on: a state that could not be kept is not replaced.
        save: () => this.keep(),
        versions: () => whiteboards.versions(board.id),
        name: (kept, name) => whiteboards.nameVersion(board.id, kept, name),
        // Only where the server announces the mark (UC-CNV-06 check 3); an older one in a rolling update
        // refuses it as unknown, and the version is named alone.
        ...(manifest.value?.features?.whiteboard_restore_marker === true
          ? { mark: (kept: number, back: number, name: string) => whiteboards.markVersion(board.id, kept, back, name).then(() => true, (error: unknown) => {
            if (isMarkUnknown(error as never)) return false;
            throw error;
          }) }
          : {}),
        replace: () => {
          history.stopCapturing();
          const before = history.size;
          const wasPrivate = this.isPrivate;
          const replaced = model.replace((version.elements ?? []) as Element[], Date.now());
          startedPrivate = !wasPrivate && this.isPrivate;
          history.stopCapturing();
          step = history.mark(before);
          return replaced;
        },
        replaced: () => {
          this.onRestored?.(version.created_at, seq);
          this.#restoreStep = step;
          this.selected = [];
          // A version that names covers switches private mode on (§10.2): said as the switch says it.
          const said = [t(...versionWords(shownName(version), when, 'app.whiteboards.version_back', 'app.whiteboards.version_back_named')), ...(startedPrivate ? [t('app.whiteboards.private_started')] : [])];
          this.#offer({ text: said.join(' '), tone: 'success', ...this.#undoing(step) });
        },
      }, seq, t(...versionWords(shownName(version), when, 'app.whiteboards.before_restore', 'app.whiteboards.before_restore_named')));
      if (restored === 'already') {
        this.#offer({ text: t(...versionWords(shownName(version), when, 'app.whiteboards.version_already', 'app.whiteboards.version_already_named')), tone: 'info' });
        return;
      }
      if (restored === 'refused') return;
      await this.openHistory();
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    }
  }

  async nameVersion(seq: number): Promise<void> {
    this.namingSeq = undefined;
    try {
      await whiteboards.nameVersion(this.board.id, seq, this.nameDraft);
      await this.openHistory();
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    }
  }

  async openBacklinks(): Promise<void> {
    try {
      this.backlinks = await whiteboards.backlinks(this.board.id);
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    }
  }

  // --- Words, edited in their field ---------------------------------------------------------------

  edit(id: string): void {
    if (this.isConnecting) return;
    // The object as drawn - a reader's live document may hold it before the scene is seeded - or,
    // for a writer, the one just put, which is drawn with the next frame.
    const e = this.wordedNow(id);
    if (this.writable && e?.locked) { this.refuse(); return; }
    // A covered object's words stand in no field but its maker's (§10.2).
    if (this.covered.has(id)) return;
    // An object from a newer Hubtask is never changed here: its words may be members this client does not know.
    // A connector's words are its label, edited at its place (§6.4).
    if (!this.writable || !e || !isKnownKind(e.kind) || e.kind === 'CARD' || e.kind === 'STROKE' || e.kind === 'LINK' || e.locked) return;
    // A table's words are its cells: Enter chooses the first (§7.3).
    if (e.kind === 'TABLE') { this.chooseCell(e.id, { row: 0, col: 0 }); return; }
    this.editing = id;
    this.draft = e.text ?? '';
    this.#editedKept = { ...e };
  }

  /**
   * Writes the field's words as one step (§4.5): as the server stores them, the object grown to
   * every line (W-8). Words left as they were write nothing; a locked object refuses its words.
   */
  commitEdit(): void {
    const id = this.editing;
    const cell = this.editingRef;
    this.editing = undefined;
    this.editingRef = undefined;
    this.#editedKept = undefined;
    const e = id ? this.wordedNow(id) : undefined;
    if (!e) return;
    if (e.kind === 'TABLE') { if (cell) this.#commitCell(e, cell); return; }
    const text = storedText(this.draft);
    if (text === (e.text ?? '') || textOfDoc(docOfText(text)) === textOfDoc(docOfText(e.text ?? ''))) return;
    if (e.locked) { this.refuse(); return; }
    if (runeCount(text) > MAX_TEXT_RUNES && runeCount(text) > runeCount(e.text ?? '')) { this.refuseLength(); return; }
    this.#step(() => this.#write(e, { text }));
  }

  /**
   * Objects drawn as words whose words need more height than they store - a script's save, a long
   * list in a small note - are drawn, hit and chosen at that height; nothing is written until a
   * writer changes them, which stores the height (§4.4).
   */
  fitWords(shown: readonly Element[], layout: (e: Element) => TextLayout, tableLayoutOf: (e: Element) => { height: number }): void {
    const needs = new Map<string, number | undefined>();
    for (const drawn of shown) {
      if (drawn.kind === 'TABLE') {
        const e = this.#drawn.stored(drawn.id);
        if (!e) continue;
        const need = Math.ceil(tableLayoutOf(e).height);
        needs.set(e.id, need > e.height ? need : undefined);
        continue;
      }
      if (!SIZED_KINDS.has(drawn.kind)) continue;
      const e = this.#drawn.stored(drawn.id);
      if (!e) continue;
      const need = e.text ? grownHeight(e, layout, e.kind === 'STICKY' && !!this.makerName(e)) : e.height;
      needs.set(e.id, need > e.height ? need : undefined);
    }
    if (!this.#drawn.fit(needs)) return;
    this.elements = this.#drawn.elements;
    this.version += 1;
  }

  /**
   * The object written in left the board - a version brought back, another person's removal: its
   * field closes, and words that differ from what it stored are offered back (D-28, P-03).
   */
  #editingGone(): void {
    const kept = this.#editedKept;
    const offered = wordsLeft({ kept, draft: this.draft, isThere: false, newId: elementId });
    this.editing = undefined;
    this.#editedKept = undefined;
    if (!kept || !offered) return;
    // A frame's name or a connector's label is not worth a whole object put back over what stands there now.
    if (!isWordKind(kept.kind)) { toast.show({ text: t(unkeptCode(kept.kind)), tone: 'warning' }); return; }
    this.#offerBack({ kept, text: offered.text ?? '' }, 'gone');
  }

  /**
   * The warning as the object stands: gone, with *Put back*; back as it left, with *Add my words*;
   * back with other words, with *Put mine beside it*. It holds the only copy of the words, so it
   * lasts until it is answered, dismissed, the board is left or the object holds them. Raised again
   * beside a refusal, it is not said again: the refusal is the news.
   */
  #offerBack(offer: Offer, state: OfferState, isUnsaid = false): void {
    this.#closeOffer(offer);
    const run = () => this.#putBack(offer);
    const { kind } = offer.kept;
    const [text, label] = state === 'gone'
      ? [t('app.whiteboards.editing_gone'), t('app.whiteboards.editing_put_back')]
      : state === 'back'
        ? [t(backCode(kind)), t('app.whiteboards.editing_add_words')]
        : [t(changedCode(kind)), t('app.whiteboards.editing_put_beside')];
    // Dismissed, the words go with the warning, their only copy: said once, never silently (P-03).
    const ondismiss = () => {
      if (!this.#wordsOffered.delete(offer)) return;
      toast.show({ text: t('app.whiteboards.editing_not_kept'), tone: 'info' });
    };
    const said = toast.show({ text, tone: 'warning', isUnsaid, isLasting: true, action: { label, run }, ondismiss });
    this.#wordsOffered.set(offer, { said, state });
  }

  #closeOffer(offer: Offer): void {
    this.#wordsOffered.get(offer)?.said.dismiss();
    this.#wordsOffered.delete(offer);
  }

  /**
   * The words offered back, put as one step and chosen (`putBackOf`): the object under a fresh id
   * while it is gone, into it where it came back as it left, in a new one beside it where someone
   * wrote in it meanwhile. While the board takes no change - connecting, a version looked at - the
   * words stay offered.
   */
  #putBack(offer: Offer): void {
    if (this.#isLeft) return;
    const back = this.model.get(offer.kept.id);
    const state = offerState(offer, back);
    if (this.isConnecting || !this.writable) {
      // The toast's act closed it: it stands again, and the board says why nothing happened.
      if (!this.#refuseLooking()) this.refuseConnecting();
      if (state) this.#offerBack(offer, state, true);
      return;
    }
    const act = putBackOf(offer, back, elementId);
    this.#wordsOffered.delete(offer);
    if (!act || !state) return;
    if ('tooLong' in act) {
      // The server would refuse every save of the board: the words stay offered, and the board says
      // why. The field takes no character past the bound, so only an object that held more already
      // gets here, and there is no step to name: its field is closed.
      const maximum = formatCount(MAX_TEXT_RUNES, messages.locale);
      toast.show({ text: t('app.whiteboards.editing_too_long', { maximum }), tone: 'warning' });
      this.#offerBack(offer, state, true);
      return;
    }
    if ('write' in act) {
      const e = this.byId.get(act.write.id) ?? back;
      let written = false;
      if (e) this.#step(() => { written = this.#write(e, { text: act.write.text }); });
      // Locked meanwhile, it takes no words: they stay offered beside the refusal, which is the news.
      if (!written) { this.refuse(); this.#offerBack(offer, state, true); return; }
      this.choose([act.write.id]);
      return;
    }
    let add = 'add' in act ? act.add : act.beside.add;
    if ('beside' in act) {
      const of = this.byId.get(act.beside.of) ?? back;
      const others = this.elements.filter((e) => e.kind !== 'CONNECTOR' && e.kind !== 'FRAME').map((e) => box(e));
      const at = of ? childPlace(of, [], 'RIGHT', { x: 0, y: 0, width: add.width, height: add.height }, others) : add;
      add = { ...add, x: at.x, y: at.y };
    }
    let put = false;
    this.#step(() => { put = this.model.add(add, handing(), this.isPrivate); });
    if (!put) { this.#fullKeeps(offer, state); return; }
    this.choose([add.id]);
    // The words come back where the person may not be looking: shown, as the message says where.
    const shown = revealed(this.view, box(add), this.room());
    if (shown) this.view = shown;
    if ('beside' in act) toast.show({ text: t(besideCode(add.kind)), tone: 'info' });
  }

  /** A full board takes no object: the words stay offered, beside the reason, which is the news. */
  #fullKeeps(offer: Offer, state: OfferState): void {
    toast.show({ text: this.fullText(), tone: 'danger' });
    this.#offerBack(offer, state, true);
  }

  /** The object as drawn, or a writer's just put, which the next frame draws: its field opens at once. */
  wordedNow(id: string): Element | undefined {
    return this.byId.get(id) ?? (this.writable ? this.model.get(id) : undefined);
  }

  /**
   * Writes words, a size or an alignment, and the height that holds every line then; answers
   * whether it was written, which a locked object refuses.
   */
  #write(e: Element, patch: Pick<Partial<Element>, 'text' | 'text_size' | 'text_align' | 'width'>): boolean {
    const next = { ...e, ...patch };
    const height = SIZED_KINDS.has(e.kind) ? grownHeight(next, (at) => layoutOf(at, this.#measure, (ref) => this.chipName(ref)), e.kind === 'STICKY' && !!this.makerName(e)) : e.height;
    // Drawn taller than stored where its words need it (`fitWords`): the first change stores that height.
    const stored = this.scene.stored(e.id)?.height ?? e.height;
    return this.model.update(e.id, { ...patch, ...(height !== stored ? { height } : {}) });
  }

  /**
   * A grip's boxes, written at once (one write a frame): a corner's words at their scaled size, and
   * each worded object as tall as its lines (§4.4, W-8) - a text exactly, the others at least.
   */
  placeBoxes(boxes: readonly { id: string; x: number; y: number; width: number; height: number; points?: number[]; text_size?: number }[]): void {
    if (this.isConnecting) return;
    this.model.doc.transact(() => {
      for (const { id, text_size: size, ...placed } of boxes) {
        const e = this.byId.get(id);
        if (e?.kind === 'TABLE') { this.#placeTable(e, placed); continue; }
        const patch = { ...placed, ...(size !== undefined ? { text_size: size === 14 ? undefined : size } : {}) };
        if (!e || !SIZED_KINDS.has(e.kind) || !e.text) { this.model.update(id, patch); continue; }
        const next = { ...e, ...patch };
        const layout = (at: Element) => layoutOf(at, this.#measure, (ref) => this.chipName(ref));
        const reflows = e.kind === 'TEXT' && (placed.width !== e.width || size !== undefined);
        this.model.update(id, { ...patch, height: grownHeight(reflows ? { ...next, height: 0 } : next, layout, e.kind === 'STICKY' && !!this.makerName(e)) });
      }
    });
  }

  /** The chosen objects whose words have a size and an alignment, as drawn. */
  #worded(ids: readonly string[]): Element[] {
    return ids.map((id) => this.byId.get(id)).filter((e): e is Element => !!e && (SIZED_KINDS.has(e.kind) || e.kind === 'TABLE'));
  }

  /** Sets the words' size of objects as one step, keeping their width; each grows to its lines (§4.4). */
  sizeWords(ids: readonly string[], size: number): void {
    if (this.isConnecting) return;
    const all = this.#worded(ids);
    if (all.length > 0 && all.every((e) => e.locked)) { this.refuse(); return; }
    const whole = wholeSize(size);
    this.#step(() => {
      for (const e of all) {
        if (e.locked) continue;
        if (e.kind === 'TABLE') this.#writeTable(e, { text_size: whole === 14 ? undefined : whole });
        else this.#write(e, { text_size: whole === 14 ? undefined : whole });
      }
    });
  }

  /** Sets how the words of objects stand, as one step. */
  alignWords(ids: readonly string[], align: TextAlign): void {
    if (this.isConnecting) return;
    const all = this.#worded(ids);
    if (all.length > 0 && all.every((e) => e.locked)) { this.refuse(); return; }
    this.#step(() => { for (const e of all) if (!e.locked) this.model.update(e.id, { text_align: align === (e.kind === 'SHAPE' ? 'CENTER' : 'LEFT') ? undefined : align }); });
  }

  /**
   * The bar's bold, italic and list on a chosen object (§11.3): every word takes the mark, or loses
   * it where every word has it; every line becomes a bulleted item, or a plain line again.
   */
  markWords(ids: readonly string[], mark: 'bold' | 'italic' | 'list'): void {
    if (this.isConnecting) return;
    const all = this.#worded(ids).filter((e) => !!e.text);
    if (all.length > 0 && all.every((e) => e.locked)) { this.refuse(); return; }
    const on = !all.every((e) => hasMark(e.text ?? '', mark));
    const written = all.filter((e) => !e.locked).map((e) => ({ e, text: storedText(withMark(e.text ?? '', mark, on)) }));
    // The server refuses words past its bound, and a refused save stops every later one: refused here, and said.
    if (written.some(({ e, text }) => runeCount(text) > MAX_TEXT_RUNES && runeCount(text) > runeCount(e.text ?? ''))) { this.refuseLength(); return; }
    this.#step(() => { for (const { e, text } of written) this.#write(e, { text }); });
  }

  // --- Tables (§7) -----------------------------------------------------------------------------------

  /** A table's layout measured as the board draws it (§7.2). */
  #tableLayout(e: Element) {
    return tableLayout(e, (text, width, isHead) => cellLayout(e, text, width, isHead, this.#measure));
  }

  /** Writes a change of a table with the height its rows need then (§7.2): the saved box is the drawn one. */
  #writeTable(e: Element, patch: Partial<Omit<Element, 'id' | 'kind'>>): boolean {
    const height = Math.ceil(this.#tableLayout({ ...e, ...patch }).height);
    return this.model.update(e.id, { ...patch, ...(height !== e.height ? { height } : {}) });
  }

  /** A table's corner or side dragged (§5.2): its columns scaled together, its height its rows'. */
  #placeTable(e: Element, placed: { x: number; y: number; width: number }): void {
    const widths = widthsOf(e);
    const ratio = placed.width / Math.max(1, widths.reduce((a, b) => a + b, 0));
    const scaled = widths.map((w) => Math.round(columnWidth(w * ratio)));
    this.#writeTable(e, { x: placed.x, y: placed.y, col_widths: scaled, width: scaled.reduce((a, b) => a + b, 0) });
  }

  /** A table as drawn, or a writer's just put. */
  tableOf(id: string): Element | undefined {
    const e = this.wordedNow(id);
    return e?.kind === 'TABLE' ? e : undefined;
  }

  /**
   * Puts a new table and chooses it: three by three with its head row where things land (§8.1) or
   * at a press, or with the rows and columns of a rectangle dragged with *Insert*'s table (§2.5).
   */
  putTable(at?: Point, drawn?: { x: number; y: number; width: number; height: number }): void {
    if (this.isConnecting) return;
    const { id: _, x: __, y: ___, ...table } = drawn ? tableInBox('', drawn) : newTable('', at ?? { x: 0, y: 0 });
    const height = Math.ceil(this.#tableLayout({ id: '', x: 0, y: 0, ...table }).height);
    // Where it was pointed: the dragged rectangle's corner, or centred on the press; else where things land, aside.
    const pointed = drawn ? { x: drawn.x, y: drawn.y } : at ? { x: Math.round(at.x - (table.width ?? 0) / 2), y: Math.round(at.y - height / 2) } : {};
    const id = this.put('TABLE', at ?? this.landing(), { ...table, height, ...pointed }, !at);
    if (id) announcer.say(t('app.whiteboards.table_put', { rows: String(table.rows), cols: String(table.cols) }));
  }

  /** Chooses a cell of a table, or stretches the range to it (§7.3), and says it. */
  chooseCell(id: string, cell: Cell, extend = false): void {
    const table = this.tableOf(id);
    if (!table) return;
    if (this.selected.length !== 1 || this.selected[0] !== id) this.selected = [id];
    const at = stepCell(table, cell, 0, 0);
    const ref = this.refOf(id, at);
    if (!ref) return;
    const anchorRef = extend && this.cells?.id === id ? this.cells.anchor : ref;
    this.cells = { id, anchor: anchorRef, focus: ref };
    const anchor = this.cellOf(id, anchorRef) ?? at;
    // A cell holds up to 2,000 characters: the live region says its place and its start, never a page of words.
    const whole = [...plainOf(gridOf(table)[at.row]?.[at.col] ?? '', (ref) => this.chipName(ref), true)];
    const words = whole.length > SAID_RUNES ? `${whole.slice(0, SAID_RUNES).join('').trimEnd()}…` : whole.join('');
    const place = { row: String(at.row + 1), col: String(at.col + 1) };
    const range = rangeOf(anchor, at);
    const count = (range.to.row - range.from.row + 1) * (range.to.col - range.from.col + 1);
    announcer.say(count > 1 ? t('app.whiteboards.table_range', { count: String(count) }) : words ? t('app.whiteboards.table_cell', { ...place, text: words }) : t('app.whiteboards.table_cell_empty', place));
  }

  /** Back from the cells to the table chosen (Escape, §7.3). */
  leaveCells(): void {
    this.cells = undefined;
  }

  /** Opens a cell's words in the field; a character typed on the chosen cell comes first (§7.3). */
  editCell(id: string, cell: Cell, typed = ''): void {
    if (this.isConnecting) return;
    const table = this.tableOf(id);
    if (!this.writable || !table) return;
    if (table.locked) { this.refuse(); return; }
    const at = stepCell(table, cell, 0, 0);
    const ref = this.refOf(id, at);
    if (!ref) return;
    if (this.selected.length !== 1 || this.selected[0] !== id) this.selected = [id];
    this.cells = { id, anchor: ref, focus: ref };
    this.typed = typed;
    this.editingRef = ref;
    this.editing = id;
    this.draft = gridOf(table)[at.row]?.[at.col] ?? '';
  }

  /**
   * The field's words written into their cell as one step, by its row's and column's ids, so a row
   * another person put in meanwhile takes nothing of them; the same words write nothing (§4.5).
   */
  #commitCell(e: Element, ref: CellRef): void {
    const cell = this.cellOf(e.id, ref);
    const was = cell ? gridOf(e)[cell.row]?.[cell.col] : undefined;
    if (was === undefined) return;
    const text = storedText(this.draft);
    if (text === was || textOfDoc(docOfText(text)) === textOfDoc(docOfText(was))) return;
    if (e.locked) { this.refuse(); return; }
    if (runeCount(text) > MAX_TEXT_RUNES && runeCount(text) > runeCount(was)) { this.refuseLength(); return; }
    this.#step(() => {
      if (!this.model.setCell(e.id, ref.row, ref.col, text)) return;
      const now = this.model.get(e.id);
      if (now) this.#writeTable(now, {});
    });
  }

  /**
   * Tab in a cell, chosen or in the field (§7.3): the next cell or the one before; past the last a
   * row is added first. Answers the cell gone to, undefined where there is none.
   */
  nextCellOf(id: string, from: Cell, back: boolean): Cell | undefined {
    const table = this.tableOf(id);
    if (!table) return undefined;
    const next = nextCell(table, from, back);
    if (next || back || !this.writable) return next;
    const rows = tableShape(table).rows;
    if (!this.changeTable(id, (e) => insertRow(e, rows), 'rows')) return undefined;
    this.#noteLimit(id, 'row', rows);
    return { row: rows, col: 0 };
  }

  /**
   * A change of a table's shape, widths or cells as one step (§7.4): a locked table refuses it
   * (W-10), a change past the bounds is refused and said before anything is written.
   */
  changeTable(id: string, change: (e: Element) => Reshaped | Partial<Element> | undefined, limit: 'rows' | 'cols' | 'least' | 'none' = 'none'): boolean {
    if (this.isConnecting) return false;
    const table = this.tableOf(id);
    if (!table || !this.writable) return false;
    if (table.locked) { this.refuse(); return false; }
    const patch = change(table);
    if (!patch) {
      if (limit === 'rows') toast.show({ text: t('app.whiteboards.table_rows_full', { maximum: String(MAX_ROWS) }), tone: 'warning' });
      else if (limit === 'cols') toast.show({ text: t('app.whiteboards.table_cols_full', { maximum: String(MAX_COLS) }), tone: 'warning' });
      else if (limit === 'least') toast.show({ text: t('app.whiteboards.table_least'), tone: 'warning' });
      return false;
    }
    this.#step(() => this.#writeTable(table, patch));
    return true;
  }

  /** A row or a column put in before `at`, the chosen cell kept on its words. */
  insertLine(id: string, axis: 'row' | 'col', at: number): void {
    if (!this.changeTable(id, (e) => (axis === 'row' ? insertRow(e, at) : insertCol(e, at)), axis === 'row' ? 'rows' : 'cols')) return;
    this.#noteLimit(id, axis, at);
    announcer.say(t(axis === 'row' ? 'app.whiteboards.table_row_added' : 'app.whiteboards.table_col_added', { at: String(at + 1) }));
  }

  /** A row or a column just put in at `at` that brought its table to the limit, kept to be looked for (`#lostLine`). */
  #noteLimit(id: string, axis: 'row' | 'col', at: number): void {
    const lines = this.model.lines(id);
    const shown = lines ? (axis === 'row' ? lines.rows : lines.cols) : [];
    const line = shown[at];
    if (line && shown.length === (axis === 'row' ? MAX_ROWS : MAX_COLS)) this.#atLimit.set(id, { axis, line });
  }

  /** A row or a column taken out; the last one stays. */
  removeLine(id: string, axis: 'row' | 'col', at: number): void {
    if (!this.changeTable(id, (e) => (axis === 'row' ? removeRow(e, at) : removeCol(e, at)), 'least')) return;
    if (this.cells?.id === id) this.cells = undefined;
    announcer.say(t(axis === 'row' ? 'app.whiteboards.table_row_removed' : 'app.whiteboards.table_col_removed', { at: String(at + 1) }));
  }

  /** The bar's *Row* and *Column*: after the chosen cell's row or column, else at the end (§11.3). */
  addTableLine(id: string, axis: 'row' | 'col'): void {
    const table = this.tableOf(id);
    if (!table) return;
    const cells = this.chosenCells?.id === id ? this.chosenCells : undefined;
    const { rows, cols } = tableShape(table);
    this.insertLine(id, axis, axis === 'row' ? (cells ? cells.to.row + 1 : rows) : cells ? cells.to.col + 1 : cols);
  }

  /** The head row on or off. */
  toggleHead(id: string): void {
    const table = this.tableOf(id);
    if (!table) return;
    this.changeTable(id, () => ({ head: table.head === false ? undefined : false }));
  }

  /** A column's width while its line is dragged: written at once, one step with the drag's others (the caller ends the step). */
  dragWidth(id: string, col: number, width: number): void {
    if (this.isConnecting) return;
    const table = this.tableOf(id);
    if (!table || table.locked) return;
    this.#writeTable(table, withWidth(table, col, width));
  }

  /** Alt with ← or → on a chosen cell: its column narrower or wider by 8 (§7.4, WCAG 2.5.7). */
  widenBy(id: string, by: number): void {
    const cells = this.chosenCells;
    const table = this.tableOf(id);
    if (!cells || !table) return;
    const col = cells.focus.col;
    this.changeTable(id, (e) => withWidth(e, col, (widthsOf(e)[col] ?? 0) + by * WIDTH_STEP));
  }

  /** The chosen cells emptied as one step (Delete, §7.3). */
  clearCells(): void {
    if (this.isConnecting) return;
    const cells = this.chosenCells;
    if (!cells) return;
    const grid = gridOf(this.tableOf(cells.id) ?? { rows: 1, cols: 1 });
    let count = 0;
    for (let r = cells.from.row; r <= cells.to.row; r++) for (let c = cells.from.col; c <= cells.to.col; c++) { if (grid[r]?.[c]) count++; (grid[r] as string[])[c] = ''; }
    if (count === 0) return;
    if (this.changeTable(cells.id, () => ({ cells: grid }))) announcer.say(t('app.whiteboards.table_cleared', { count: String(count) }));
  }

  /** The chosen cells' words as values, row by row: what a copy puts on the clipboard (§7.3). */
  cellValues(): string[][] | undefined {
    const cells = this.chosenCells;
    const table = cells ? this.tableOf(cells.id) : undefined;
    if (!cells || !table) return undefined;
    const grid = gridOf(table);
    return grid.slice(cells.from.row, cells.to.row + 1).map((row) => row.slice(cells.from.col, cells.to.col + 1).map((text) => plainOf(text, (ref) => this.chipName(ref), true)));
  }

  /**
   * Values from a spreadsheet (§7.5): into the chosen cell they fill from there and the table grows
   * within its bounds; on the empty board the paste's small menu asks how they land.
   */
  pasteValues(values: string[][], at: Point, client: Point): void {
    if (this.isConnecting) return;
    if (values.length === 0) return;
    // A paste past a reading bound is offered nothing: its cells' lengths are not read.
    if (!isPastReading(values) && !valuesFit(values)) { this.refuseLength(); return; }
    const cells = this.chosenCells;
    if (cells) {
      const from = cells.from;
      if (this.changeTable(cells.id, (e) => filled(e, from, values.map((row) => row.map(wordsOfValue))), 'none')) {
        announcer.say(t('app.whiteboards.table_filled', { count: String(values.reduce((n, row) => n + row.length, 0)) }));
      } else if (!this.tableOf(cells.id)?.locked) toast.show({ text: t('app.whiteboards.table_fill_full', { rows: String(MAX_ROWS), cols: String(MAX_COLS) }), tone: 'warning' });
      return;
    }
    this.pastingValues = { values, at, client };
  }

  /** The paste's small menu chose how the values land (§7.5): a table, a note per row or a note per cell. */
  pasteValuesAs(how: ValuesAs): void {
    if (this.isConnecting) return;
    const pasting = this.pastingValues;
    this.pastingValues = undefined;
    if (!pasting) return;
    const next = valuesAs(how, pasting.values, pasting.at, () => elementId());
    // A table's height is its rows' as the board lays them out.
    const laid = next.map((e) => (e.kind === 'TABLE' ? { ...e, height: Math.ceil(this.#tableLayout(e).height) } : e));
    this.putAll(laid, t('app.whiteboards.pasted', { count: String(laid.length) }), true);
  }

  /** What the paste's small menu offers for values: what each way makes, and what the board's limits leave. */
  valuesOffer(values: readonly (readonly string[])[]) {
    const counted = valuesCount(values);
    const room = MAX_ELEMENTS - this.elements.length;
    // Values read only to a bound are not known whole: nothing is offered that would cut them (W-8).
    const isPast = isPastReading(values);
    return { ...counted, isPast, rowNotesFit: !isPast && counted.rowNotes > 0 && counted.rowNotes <= room, cellNotesFit: !isPast && counted.cellNotes > 0 && counted.cellNotes <= room };
  }

  /** Words that would pass the server's bound are not written; the toast says why (§4.5). */
  refuseLength(): void {
    toast.show({ text: t('app.whiteboards.text_full', { maximum: formatCount(MAX_TEXT_RUNES, messages.locale) }), tone: 'warning' });
  }

  /**
   * The next object of a tree from `of`, connected and its field open, as one step (§5.6, §5.8): a
   * child on the tree's side, a sibling after it under the same parent (a child where it has none),
   * or a copy beyond a side a quick handle names. The copy keeps the kind, colour, size and outline,
   * not the words; the connector is angled with an arrow at its end, its sides facing along the
   * tree (the parent's toward the child, §5.6). A locked object grows too: the
   * connector to it changes nothing it holds (§5.4).
   */
  grow(of: Element, how: 'child' | 'sibling' | Side): void {
    if (this.isConnecting) return;
    if (!this.writable) return;
    const all = this.elements;
    const childrenOf = (e: Element) => all.filter((c) => c.kind === 'CONNECTOR' && c.from === e.id && c.to).map((c) => this.byId.get(c.to ?? '')).filter((k): k is Element => !!k && k.kind !== 'CONNECTOR');
    const others = all.filter((e) => e.kind !== 'CONNECTOR' && e.kind !== 'FRAME').map((e) => box(e));
    const size = { x: 0, y: 0, width: of.width, height: of.height };
    const above = how === 'sibling' ? all.find((c) => c.kind === 'CONNECTOR' && c.to === of.id && c.from && this.byId.has(c.from)) : undefined;
    const parent = above ? this.byId.get(above.from ?? '') : undefined;
    let from = of;
    let at: Point;
    if (parent) {
      from = parent;
      at = siblingPlace(of, treeSide(parent, childrenOf(parent)), size, others);
    } else if (how === 'child' || how === 'sibling') {
      const kids = childrenOf(of);
      at = childPlace(of, kids, treeSide(of, kids), size, others);
    } else at = childPlace(of, [], how, size, others);
    const kind: ElementKind = of.kind === 'SHAPE' || of.kind === 'TEXT' ? of.kind : 'STICKY';
    const next: Element = {
      id: elementId(), kind, x: at.x, y: at.y, width: of.width, height: of.height,
      ...(of.color_token && kind !== 'TEXT' ? { color_token: of.color_token } : {}), ...(kind === 'SHAPE' && of.shape ? { shape: of.shape } : {}),
      ...(of.text_size !== undefined && kind === of.kind ? { text_size: of.text_size } : {}),
    };
    const facing = treeSide(from, childrenOf(from).filter((k) => k.id !== next.id));
    const away = how === 'child' || how === 'sibling' ? facing : how;
    const line: Element = {
      id: elementId(), kind: 'CONNECTOR', from: from.id, to: next.id, route: 'ELBOW', start: 'NONE', end: 'ARROW', from_side: away, to_side: OPPOSITE_SIDE[away],
      x: 0, y: 0, width: 0, height: 0,
    };
    const { history } = this;
    history.stopCapturing();
    const added = this.model.addAll([next, line], handing(), this.isPrivate);
    history.stopCapturing();
    if (!added) { toast.show({ text: this.fullText(), tone: 'danger' }); return; }
    this.#unmade([next, line]);
    this.choose([next.id]);
    // Put past the view's edge or under an island or the dock, it is brought into the room (2.4.11)
    // with the room's margin, as a put act is: the room's sides are the stage's own edges, where a
    // box moved the least way stands flush and its outline is cut.
    const shown = panToShow(box(next), this.view, this.room());
    if (shown) this.view = shown;
    this.edit(next.id);
  }

  /**
   * Lays out everything connected to the chosen object as a tree in a direction, as one step: a
   * locked object stays where it stands, what hangs from it is laid out from there, and the toast
   * says how many stayed; where every object that would move is locked, nothing moves (§5.4, §5.6).
   */
  tidyTree(direction: TreeDirection): void {
    if (this.isConnecting) return;
    const root = this.chosen;
    if (!root) return;
    const isLocked = (id: string) => !!this.byId.get(id)?.locked;
    const wanted = [...tidyTree(root.id, this.elements, direction).keys()];
    const stayed = wanted.filter(isLocked).length;
    if (stayed > 0 && stayed === wanted.length) { this.refuse(); return; }
    const moves = tidyTree(root.id, this.elements, direction, isLocked);
    const sides = [...treeSides(root.id, this.elements, direction)].filter(([id, side]) => {
      const line = this.byId.get(id);
      return line && !line.locked && (line.from_side !== side.from_side || line.to_side !== side.to_side);
    });
    if (moves.size === 0 && sides.length === 0) return;
    // The objects and their connectors' sides are one step, as the scene draws a tidied tree.
    this.#step(() => {
      for (const [id, by] of moves) this.model.move([id], by.x, by.y);
      for (const [id, side] of sides) this.model.update(id, side);
    });
    announcer.say(t('app.whiteboards.arranged', { count: String(moves.size) }));
    if (stayed > 0) toast.show({ text: t('app.whiteboards.locked_stayed_in_place', { count: String(stayed) }), tone: 'info' });
  }

  // --- The tools ---------------------------------------------------------------------------------

  /** The tool after one use (W-3), and the dock's word for it. */
  used(): void {
    if (this.tool === 'LINK' || this.tool === 'TABLE') { this.tool = 'select'; return; }
    this.tool = afterUse(this.tool, this.held);
    if (this.tool === 'select') this.held = false;
  }

  /**
   * Chooses a tool. Pressed with a pointer it waits for the board to be pressed; pressed from the
   * keyboard (a click with no pointer behind it) it acts at once, at the centre of the view.
   */
  pickTool(next: Tool, byKeyboard: boolean, hold = false): void {
    this.isPenPressed = false;
    if (opensOptions(this.tool, next, hold)) {
      this.isPenOpen = !this.isPenOpen;
      return;
    }
    this.isPenOpen = false;
    // Another tool gives a pending pin up: it would point at nothing the person is doing.
    if (next !== 'COMMENT') this.dropPendingPin();
    this.held = hold;
    this.tool = next;
    if (next === 'select') this.held = false;
    if (!byKeyboard) return;
    if (next === 'COMMENT') {
      this.tool = 'select';
      this.dropPendingPin();
      void this.openPane('comments');
      return;
    }
    const action = keyboardTool(next);
    if (action === 'place') {
      const id = this.put(next as ElementKind, this.landing(), {}, true);
      this.tool = 'select';
      if (id && (this.model.get(id)?.kind ?? '') !== 'FRAME') this.edit(id);
      else this.parts.surface?.focus();
    } else if (action === 'link') {
      this.askLink(this.landing(), true);
      this.tool = 'select';
    } else if (action === 'connect') {
      this.tool = 'select';
      announcer.say(t('app.whiteboards.connect_hint'));
    }
  }

  /** Opens the web link's dialog for a link at a board point; put by an act (`aside`), it steps aside. */
  askLink(at: Point, aside = false): void {
    if (this.isConnecting) return;
    this.linkAt = at;
    this.isLinkAside = aside;
    this.linkDraft = '';
    this.isLinking = true;
  }

  // --- Pictures and files (UC-CNV-08) -------------------------------------------------------------

  /**
   * Files dropped, pasted or chosen, put where things land (§8.1): as one act's grid at the board
   * point, each uploading at its place. A reader puts nothing.
   */
  putFiles(files: readonly File[], at: Point = this.landing(), isDropped = false): void {
    if (this.isConnecting) return;
    if (!this.writable || files.length === 0) return;
    // The hint on dropping files follows a drop only: files chosen or pasted were not dropped.
    this.#isDropped = isDropped;
    void this.uploads.putFiles(files, at, this.clientOf(at));
  }

  #isDropped = false;

  // --- A file brought in (UC-CNV-11, §9.1) --------------------------------------------------------

  /**
   * The converted objects put on this board as one step *Undo* takes back - new identifiers,
   * centred where things land, their pictures placed first so the board's readers read them - or
   * made a new board of in this board's hub, which then opens. The report stays in the pane.
   */
  async putImport(conversion: WhiteboardConversion, target: Target, fileName: string, placed: Set<string>): Promise<boolean> {
    if (this.isConnecting) return false;
    const elements = conversion.elements as Element[];
    const report = reportOf(conversion);
    const at = new Date().toISOString();
    if (target === 'new') {
      const made = await whiteboards.create(this.board.hub_id, { title: titleOf(conversion.title, fileName), elements: elements as never });
      const unplaced = await whiteboards.placeOnNew(made, elements);
      handTo(handing(), made.id, { name: fileName, at, target, report, ids: elements.map((e) => e.id), unplaced: unplaced.length, isUnsaid: true });
      this.#navigate(`/whiteboards/${made.id}`);
      return true;
    }
    if (!this.writable) return false;
    const next = placedAt(elements, this.landing(), () => elementId());
    const said = t('app.whiteboards.import_put', { count: next.length });
    let step: HistoryStep | undefined;
    // Each picture counted once as it is placed, as the server counts it, whether the put then stands or not.
    const { isPut, unplaced } = await bringIn(next, placed, {
      place: (id) => whiteboards.placeMedia(this.board.id, id),
      placed: () => { this.fileCount += 1; },
      put: (held) => {
        this.history.stopCapturing();
        const before = this.history.size;
        const isTaken = this.putAll(held, said, true);
        this.history.stopCapturing();
        step = this.history.mark(before);
        return isTaken;
      },
    });
    if (!isPut) return false;
    this.selected = [];
    this.imported = { name: fileName, at, target, report, ids: next.map((e) => e.id), unplaced: unplaced.length };
    // The latest report stands until its pane is closed, across a page load too: it replaces one handed before.
    handTo(handing(), this.board.id, this.imported);
    // On a phone the pane is a sheet from the foot, where a toast would cover its words; it says the
    // put and the pictures left unplaced too.
    if (!viewport.isCompact) {
      this.#putSaid = this.#offer({ text: said, tone: 'success', ...this.#undoing(step) });
      if (unplaced.length > 0) toast.show({ text: t('app.whiteboards.carried_unplaced', { count: unplaced.length }), tone: 'warning' });
    }
    // Fitted to what came in, where it stands after stepping aside, in the room the pane and the
    // message leave: everything seen, never under either.
    await this.openPane('import');
    await tick();
    const area = bounds(next.map((e) => this.byId.get(e.id) ?? e));
    if (area) this.view = fitShown(this.view, area, this.room(true));
    return true;
  }

  /**
   * Names the board's own copy in pasted objects that drew the upload it was made of: an office
   * file pasted from another board is placed as this board's copy (UC-CNV-08 check 2). An object
   * taken off meanwhile is left.
   */
  nameCopies(placed: readonly Element[]): void {
    for (const copy of copiesToName(placed, (id) => this.byId.get(id))) this.model.update(copy.id, { media_id: copy.media_id });
  }

  /** The last import's objects that still stand on the board: what *Take back* would take off. */
  importLeft(): string[] {
    return (this.imported?.ids ?? []).filter((id) => this.byId.has(id));
  }

  /** The put's toast goes once nothing of the import stands: its *Undo* would undo something else. */
  #importGone(): void {
    if (!this.#putSaid || (this.imported && this.importLeft().length > 0)) return;
    this.#putSaid.dismiss();
    this.#putSaid = undefined;
  }

  /** The import's objects that still stand taken off the board, as one step that *Undo* brings back. */
  takeBackImport(): void {
    if (this.isConnecting || this.#refuseLooking()) return;
    const ids = this.importLeft();
    if (ids.length === 0) return;
    this.history.stopCapturing();
    const before = this.history.size;
    this.model.remove(ids);
    this.history.stopCapturing();
    const step = this.history.mark(before);
    this.selected = this.selected.filter((id) => !ids.includes(id));
    this.#importGone();
    // On a phone the sheet says it ("None of these objects …"), where a toast would cover its words.
    if (!viewport.isCompact) this.#offer({ text: t('app.whiteboards.import_taken_back', { count: ids.length }), tone: 'info', ...this.#undoing(step) });
  }

  /** A board point in the window's pixels: where a small menu opens for it. */
  clientOf(at: Point): Point {
    const rect = this.parts.surface?.getBoundingClientRect();
    return { x: (rect?.x ?? 0) + (at.x - this.view.x) * this.view.zoom, y: (rect?.y ?? 0) + (at.y - this.view.y) * this.view.zoom };
  }

  /**
   * Pictures and files from the insert menu: the platform's chooser alone, no control drawn
   * (user-experience.md §5.10), several at once and of any type, so a phone offers the camera and the photos (§8.2).
   */
  chooseFile(): void {
    if (this.isConnecting) return;
    const input = document.createElement('input');
    input.type = 'file';
    input.multiple = true;
    input.onchange = () => this.putFiles([...(input.files ?? [])]);
    input.click();
  }

  /**
   * A plain text pasted: one note per line where things land (§8.2), in one step. Lines past the
   * board's room or a line past the words' bound put nothing and say so, as a table's paste does (W-8).
   */
  pasteLines(plain: string): void {
    if (this.isConnecting) return;
    const room = MAX_ELEMENTS - this.elements.length;
    const lines = linesOf(plain, room);
    if (lines.length === 0) return;
    if (lines.length > room) {
      toast.show({ text: t('app.whiteboards.paste_lines_full', { maximum: formatCount(room, messages.locale) }), tone: 'warning' });
      return;
    }
    if (!valuesFit(lines.map((line) => [line]))) {
      toast.show({ text: t('app.whiteboards.paste_line_too_long', { maximum: formatCount(MAX_TEXT_RUNES, messages.locale) }), tone: 'warning' });
      return;
    }
    // One act's notes stand as §8.1's grid, `ceil(√n)` columns, where they land.
    const made = valuesAs('NOTE_PER_ROW', lines.map((line) => [line]), this.landing(), () => elementId());
    const centres = actGrid(made, this.landing());
    const notes = made.map((note, i) => ({ ...note, x: Math.round(centres[i]!.x - note.width / 2), y: Math.round(centres[i]!.y - note.height / 2) }));
    this.putAll(notes, t('app.whiteboards.pasted', { count: String(notes.length) }), true);
  }

  #showFileHint(): void {
    let seen = false;
    try { seen = localStorage.getItem(FILE_HINT) === 'seen'; localStorage.setItem(FILE_HINT, 'seen'); } catch { /* shown this visit only */ }
    if (!seen) this.isFileHintShown = true;
  }

  /** Opens the file viewer on one of the board's files, with every other file of the board beside it (F-1). */
  openFile(mediaId: string | undefined, isRead = false): void {
    if (!mediaId) return;
    // A picture's record is read only when its turn to load comes: one not drawn yet is read now.
    if (!isRead && !media.recordOf(mediaId)) {
      void media.downloadOf(mediaId, Date.now()).then(() => this.openFile(mediaId, true));
      return;
    }
    const files = this.elements
      .filter((e) => (e.kind === 'FILE' || e.kind === 'IMAGE') && e.media_id)
      .map((e) => media.recordOf(e.media_id))
      .filter((record): record is NonNullable<typeof record> => record !== undefined);
    const index = files.findIndex((each) => each.id === mediaId);
    if (index < 0) {
      toast.show({ text: t('app.whiteboards.file_unavailable'), tone: 'danger' });
      return;
    }
    viewer.open({ files, index, owner: { title: this.title, holder: `whiteboard:${this.board.id}` } });
  }

  /** Draws the first page of every PDF card not drawn yet. */
  readFirstPages(): void {
    for (const e of this.elements) {
      const record = e.kind === 'FILE' ? media.recordOf(e.media_id) : undefined;
      if (!record || record.id in this.firstPages || fileViewOf(record) !== 'pdf') continue;
      void firstPageOf(record.id, record.size).then((page) => { if (page) this.firstPages = { ...this.firstPages, [record.id]: page }; });
    }
  }

  /** A file card's second line: pages where known, and the size. */
  fileLineOf(mediaId: string | undefined): string {
    const record = media.recordOf(mediaId);
    if (!record) return '';
    const size = formatFileSize(record.size, messages.locale, t);
    const pages = this.firstPages[record.id]?.pages;
    return pages ? `${t('app.whiteboards.file_pages', { count: String(pages) })} · ${size}` : size;
  }

  // --- What the bar and the keys do to the chosen objects (W-4) ------------------------------------

  /** Opens a web address in a new tab, as a link drawn on the board does (`noopener`); nothing but http or https. */
  openAddress(url: string): void {
    if (isOpenable(url)) window.open(url, '_blank', 'noopener,noreferrer');
  }

  /** Opens what a card names: its entry, its page, or its board on the frame it names. */
  openCard(e: Element): void {
    const path = this.cardOf(e)?.available ? cardPath(e) : undefined;
    if (path) this.#navigate(path);
  }

  /** Draws a connector between two objects, as dragging from one to the other does. */
  connectTo(from: string, to: string, announce = true): void {
    if (this.isConnecting) return;
    if (!to || to === from) return;
    // A connector may be drawn to a locked object, which does not change (§5.4).
    this.model.add({ id: elementId(), kind: 'CONNECTOR', from, to, route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 });
    if (announce) announcer.say(t('app.whiteboards.connected'));
  }

  /**
   * A line the tool or a quick handle drew (§5.8, §6.5): each end attached, with the side it was
   * let go on or none, or free at its point, a locked object among them (§5.4). Drawn with the
   * tool, the line is chosen, so its bar is at hand.
   */
  addLine(line: { from: string | null; fromSide: Side | null; fromAt: Point; to: string | null; toSide: Side | null; toAt: Point; announce: boolean }, then?: Element): string | undefined {
    if (this.isConnecting) return undefined;
    const from = line.from ? this.byId.get(line.from) : undefined;
    const to = line.to ? this.byId.get(line.to) : undefined;
    const id = elementId();
    const connector: Element = {
      id, kind: 'CONNECTOR', from: from ? from.id : null, to: to || then ? (to ?? then)?.id ?? null : null, route: 'STRAIGHT', start: 'NONE', end: 'ARROW',
      ...(from && line.fromSide ? { from_side: line.fromSide } : {}), ...(to && line.toSide ? { to_side: line.toSide } : {}),
      ...placeOfEnds(line.fromAt, line.toAt),
    };
    const { history } = this;
    history.stopCapturing();
    const added = this.model.addAll(then ? [then, connector] : [connector], handing(), this.isPrivate);
    history.stopCapturing();
    if (!added) { toast.show({ text: this.fullText(), tone: 'danger' }); return undefined; }
    this.#unmade(then ? [then, connector] : [connector]);
    if (line.announce) announcer.say(t('app.whiteboards.connected'));
    return id;
  }

  /**
   * A connector's end let go (§6.5): attached to `to` with its side, or free at `at`, the other end
   * kept where it is drawn, as one step. A locked connector refuses; a locked object takes it (W-10, §5.4).
   * Decided on the objects drawn.
   */
  reattach(id: string, end: 'from' | 'to', to: string | null, side: Side | null, at: Point): void {
    if (this.isConnecting) return;
    const c = this.byId.get(id);
    if (!c || c.kind !== 'CONNECTOR') return;
    if (c.locked) { this.refuse(); return; }
    const patch = withEnd(c, end, to && this.byId.has(to) ? to : null, side, at, this.byId);
    this.#step(() => this.model.update(id, patch));
    announcer.say(t(patch[end] ? 'app.whiteboards.reattached' : 'app.whiteboards.end_freed'));
  }

  /**
   * What the small menu of a quick handle's line puts at its end (§5.8): a note, a shape of the last
   * outline, a text or a copy of the object the line leaves, centred on the end and connected, its
   * field open, as one step with the line; or the line alone with a free end.
   */
  dropPut(what: 'STICKY' | 'SHAPE' | 'TEXT' | 'COPY' | 'LINE'): void {
    if (this.isConnecting) return;
    const drop = this.dropping;
    this.dropping = undefined;
    const of = drop ? this.byId.get(drop.from) : undefined;
    if (!drop || !of || !this.writable) return;
    const line = { from: of.id, fromSide: drop.fromSide, fromAt: drop.at, to: null, toSide: null, toAt: drop.at, announce: true };
    if (what === 'LINE') { this.addLine(line); return; }
    const kind: ElementKind = what === 'COPY' ? (of.kind === 'SHAPE' || of.kind === 'TEXT' ? of.kind : 'STICKY') : what;
    const copyOf = what === 'COPY' ? {
      width: of.width, height: of.height, ...(of.color_token && kind !== 'TEXT' ? { color_token: of.color_token } : {}), ...(kind === 'SHAPE' && of.shape ? { shape: of.shape } : {}),
      ...(of.text_size !== undefined && kind === of.kind ? { text_size: of.text_size } : {}),
    } : {};
    const size = what === 'COPY' ? { width: of.width, height: of.height } : undefined;
    const next = placed(kind, drop.at, { shape: this.shape, isSnapOn: false, frameName: '' }, copyOf);
    if (size) { next.x = Math.round(drop.at.x - size.width / 2); next.y = Math.round(drop.at.y - size.height / 2); }
    if (this.addLine(line, next) === undefined) return;
    this.choose([next.id]);
    this.edit(next.id);
  }

  /** The objects a picker offers: every one but connectors, strokes and those left out. */
  others(leaveOut: readonly string[]): { value: string; label: string }[] {
    return this.elements
      .filter((e) => e.kind !== 'CONNECTOR' && e.kind !== 'STROKE' && !leaveOut.includes(e.id))
      .map((e) => ({ value: e.id, label: `${t(kindCode(e.kind))}: ${this.wordsOf(e)}` }));
  }

  /**
   * The objects as the clipboard takes them out of the board: another person's covered objects
   * left out, and the person told once (§10.2).
   */
  copied(ids: readonly string[]): Copied {
    const elements = this.#cloneable();
    const copied = copy(elements, ids, this.covered);
    if (copy(elements, ids).elements.length > copied.elements.length) toast.show({ text: t('app.whiteboards.covered_left_out'), tone: 'info' });
    return copied;
  }

  /**
   * The objects as a copy may clone them: while the saved scene is drawn, alone or under kept
   * entries, they are the page's reactive ones, which a clone refuses, taken plain only then - never
   * at the opening.
   */
  #cloneable(): readonly Element[] {
    return this.scene.holdsLive ? this.elements : ($state.snapshot(this.elements) as Element[]);
  }

  duplicate(): void {
    if (this.isConnecting) return;
    this.#copyHere(this.selected, 24);
  }

  /** The chosen objects copied where they stand and chosen (Alt and a drag); answers each original's copy. */
  copyInPlace(ids: readonly string[]): Map<string, string> {
    if (this.isConnecting) return new Map();
    return this.#copyHere(ids, 0);
  }

  /**
   * A copy that stays on this board, `offset` from the originals: the words as they are, and a copy
   * of another person's covered object covered for the same people, made by the same person (§10.2).
   * Answers each original's copy.
   */
  #copyHere(ids: readonly string[], offset: number): Map<string, string> {
    const copied = copy(this.#cloneable(), ids);
    const area = bounds(copied.elements);
    if (!area) return new Map();
    const pasted = paste(copied, { x: (area.left + area.right) / 2 + offset, y: (area.top + area.bottom) / 2 + offset }, () => elementId());
    const covers = new Map<string, string>();
    copied.elements.forEach((e, i) => {
      const maker = this.covered.has(e.id) ? this.#covers.makerOf(e.id) : undefined;
      const made = pasted[i];
      if (maker && made) covers.set(made.id, maker);
    });
    // A duplicate stands beside its original, where the person did not point: the view pans as
    // little as shows it, never zooms (§8.1). An Alt-drag's copy stands under the pointer.
    const copyArea = bounds(pasted);
    if (this.putAll(pasted, t('app.whiteboards.pasted', { count: String(pasted.length) }), false, covers) && offset !== 0 && copyArea) {
      const shown = panToShow(copyArea, this.view, this.room());
      if (shown) this.view = shown;
    }
    return new Map(copied.elements.map((e, i) => [e.id, pasted[i]?.id ?? e.id]));
  }

  group(): void {
    if (this.isConnecting) return;
    if (this.chosenAll().every((e) => e.locked)) { this.refuse(); return; }
    this.model.group(this.selected, elementId());
    announcer.say(t('app.whiteboards.grouped', { count: String(this.selected.length) }));
  }

  ungroup(): void {
    if (this.isConnecting) return;
    this.model.group(this.selected, null);
    announcer.say(t('app.whiteboards.ungrouped'));
  }

  colourAll(chosen: readonly Element[], colour: (typeof BOARD_COLOURS)[number]): void {
    if (this.isConnecting) return;
    if (chosen.every((e) => e.locked)) { this.refuse(); return; }
    for (const e of chosen) if (!e.locked) this.model.update(e.id, { color_token: colour });
  }

  /**
   * Changes the look of the chosen objects as one step - an outline, a route, a head, a line's
   * colour, width or style, a fill, the sides: a locked one stays, and where all are locked the
   * toast says so (W-10).
   */
  restyle(patch: Partial<Omit<Element, 'id' | 'kind'>>): void {
    if (this.isConnecting) return;
    const all = this.chosenAll();
    if (all.length > 0 && all.every((e) => e.locked)) { this.refuse(); return; }
    this.#step(() => { for (const e of all) if (!e.locked) this.model.update(e.id, patch); });
  }

  /**
   * A connector's ends swapped, with their sides and free points, as one step: the line runs the
   * other way, and its heads, which belong to its start and its end, now point at the other object.
   */
  swapEnds(c: Element): void {
    if (this.isConnecting) return;
    if (c.locked) { this.refuse(); return; }
    const [a, b] = ends(c, this.byId);
    this.#step(() => this.model.update(c.id, {
      from: c.to ?? null, to: c.from ?? null, from_side: c.to_side ?? null, to_side: c.from_side ?? null, ...placeOfEnds(b, a),
    }));
  }

  lockAll(chosen: readonly Element[]): void {
    if (this.isConnecting) return;
    const locking = chosen.some((e) => !e.locked);
    for (const e of chosen) this.model.update(e.id, { locked: locking });
    announcer.say(t(locking ? 'app.whiteboards.locked' : 'app.whiteboards.unlocked'));
  }


  /** What the ⋯'s dialog picked: the object to connect to or add, or the link's address. */
  picked(): void {
    const kind = this.picking;
    const { chosen, pickedId } = this;
    this.picking = undefined;
    if (kind === 'connect' && chosen) this.connectTo(chosen.id, pickedId);
    else if (kind === 'add' && pickedId) this.choose([...this.selected, pickedId]);
    else if (kind === 'address' && chosen) {
      const url = linkAddress(pickedId);
      if (url) this.model.update(chosen.id, { url });
      else toast.show({ text: t('whiteboards.link_url_invalid'), tone: 'danger' });
    }
  }

  /** Makes each note an entry of the collection, of the type given, and the note its card (UC-CNV-02). */
  async makeEntries(notes: readonly Element[], collectionId: string, kind: EntryKind): Promise<void> {
    if (this.isConnecting) return;
    if (!collectionId) return;
    if (notes.length === 0 || notes.every((note) => !(note.text ?? '').trim())) {
      toast.show({ text: t('app.whiteboards.entry_needs_words'), tone: 'warning' });
      return;
    }
    let made = 0;
    let lastTitle = '';
    for (const note of notes) {
      const body = entryOfNote(collectionId, note.text ?? '', kind);
      if (!body) continue;
      try {
        const entry = await items.create(body as never, crypto.randomUUID());
        this.model.toCard(note.id, entry.id);
        made += 1;
        lastTitle = entry.title;
      } catch (error) {
        toast.show({ text: t('app.whiteboards.entry_failed', { reason: renderProblem(error as never, messages).message }), tone: 'danger' });
        break;
      }
    }
    if (made === 1) toast.show({ text: t('app.whiteboards.entry_made', { title: lastTitle }), tone: 'success' });
    else if (made > 1) toast.show({ text: t('app.whiteboards.entries_made', { count: String(made) }), tone: 'success' });
  }

  // --- What the dialogs put on the board ----------------------------------------------------------

  /**
   * After an act of *Insert* put something, the board takes the focus back with it chosen, so its
   * keys act on it at once; a dialog that closed gave the focus to its opener first (§13, 2.4.3).
   */
  #focusBoard(): void {
    void tick().then(() => this.parts.surface?.focus({ preventScroll: true }));
  }

  /** A template's objects where things land, in the putter's words, and the view fitted to them (research §4.3). */
  putTemplate(name: TemplateName): void {
    this.isTemplating = false;
    if (this.isConnecting) return;
    const next = template(name, { at: this.landing(), words: (word) => t(`app.whiteboards.word_${word}`), newId: () => elementId() });
    this.putAll(next, t('app.whiteboards.template_put', { name: t(`app.whiteboards.template_${name.toLowerCase()}`) }), true);
    const area = bounds(this.selected.map((id) => this.byId.get(id) ?? this.model.get(id)).filter((e): e is Element => !!e));
    // Fitted into the room the islands and the dock leave, as a board opens.
    if (area) this.view = fitShown(this.view, area, this.room());
    this.#focusBoard();
  }

  /**
   * A workspace template's objects where things land under new ids, in its own words, and the
   * view fitted to them (`specification.md` §7.1). Answers what was put, for its files to be placed.
   */
  putOwnTemplate(elements: readonly Element[], name: string): Element[] {
    this.isTemplating = false;
    if (this.isConnecting) return [];
    const next = paste({ format: CLIPBOARD_FORMAT, version: 2, elements: [...elements] }, this.landing(), () => elementId());
    if (!this.putAll(next, t('app.whiteboards.template_put', { name }), true)) return [];
    const area = bounds(this.selected.map((id) => this.byId.get(id) ?? this.model.get(id)).filter((e): e is Element => !!e));
    if (area) this.view = fitShown(this.view, area, this.room());
    this.#focusBoard();
    return next;
  }

  /** The web link the dialog was given, where it was asked for. */
  putLink(): void {
    const url = linkAddress(this.linkDraft);
    this.isLinking = false;
    if (!url) return;
    if (this.put('LINK', this.linkAt ?? this.landing(), { url }, this.isLinkAside || !this.linkAt)) this.#focusBoard();
  }

  /** Web addresses pasted alone, one web link each, as one act's grid where things land, in one step (§8.2). */
  putLinks(urls: readonly string[]): void {
    if (urls.length === 0 || this.isConnecting) return;
    const at = this.landing();
    const made = urls.map((url) => placed('LINK', at, { shape: this.shape, isSnapOn: false, frameName: '' }, { url }));
    const centres = actGrid(made, at);
    const links = made.map((link, i) => ({ ...link, x: Math.round(centres[i]!.x - link.width / 2), y: Math.round(centres[i]!.y - link.height / 2) }));
    this.putAll(links, t('app.whiteboards.links_pasted', { count: String(links.length) }), true);
  }

  /** An emoji alone from *Insert*: a text of that character at size 48 where things land (§4.5). */
  putEmoji(emoji: string): void {
    this.isPickingEmoji = false;
    if (this.put('TEXT', this.landing(), { text: emoji, text_size: EMOJI_SIZE, width: EMOJI_BOX, height: EMOJI_BOX }, true)) {
      announcer.say(t('app.whiteboards.emoji_put', { emoji }));
      this.#focusBoard();
    }
  }

  /** A card of an entry, a page or a board, put where things land (§8.1, §8.7, UC-CNV-02 checks 10, 11). */
  putCard(target: CardTarget, at: Point = this.landing()): string | undefined {
    const { width, height } = CARD_SIZES[target.kind];
    const id = this.put('CARD', { x: at.x, y: at.y }, { target: { ...target }, width, height }, true);
    if (id) {
      announcer.say(t('app.whiteboards.card_put'));
      this.#focusBoard();
    }
    return id;
  }

  /**
   * Several entries' cards at once, side by side as one act's grid where things land, never on
   * each other (§8.1, UC-CNV-02 check 12).
   */
  putEntries(entries: readonly { id: string }[]): void {
    this.isPickingEntry = false;
    if (entries.length === 0 || this.isConnecting) return;
    const at = this.landing();
    const { width, height } = CARD_SIZES.ENTRY;
    const made = entries.map((entry) => ({ id: elementId(), kind: 'CARD' as const, x: 0, y: 0, width, height, target: { kind: 'ENTRY', id: entry.id } }));
    const centres = actGrid(made, at);
    const cards = made.map((card, i) => ({ ...card, x: Math.round(centres[i]!.x - width / 2), y: Math.round(centres[i]!.y - height / 2) }));
    if (this.putAll(cards, t('app.whiteboards.entries_put', { count: String(cards.length) }), true)) this.#focusBoard();
  }

  // --- A dependency between two entry cards (§11.6, UC-CNV-02 check 13) ---------------------------

  /** The entries a chosen connector joins, resolved and available to the reader, or nothing. */
  dependencyOf(c: Element | undefined): { start: ReferenceTarget; end: ReferenceTarget } | undefined {
    const joined = c ? joinedEntries(c, this.byId) : undefined;
    const start = joined ? this.cards.get(joined.start) : undefined;
    const end = joined ? this.cards.get(joined.end) : undefined;
    return start?.available && end?.available ? { start, end } : undefined;
  }

  /** The connector whose menu drew *Make it a dependency* waiting, in which opening of it. */
  #dependencyHeld: { opening: object; id: string } | undefined;
  /** The opening of a menu that last asked the start's failed reads again. */
  #dependencyAsked: object | undefined;

  /**
   * *Make it a dependency* as a connector's menu draws it: offered to whoever writes the start's
   * entry, reads along its collection and sees the end's; waiting while that role is read;
   * unchecked where a read it needs failed, which each opening of a menu asks again. A row drawn
   * waiting or unchecked keeps its place in that opening of the menu, refused with its reason, so
   * no row moves under the pointer; the next opening leaves it out. Nothing where it does not apply.
   */
  dependencyRow(c: Element | undefined, opening: object | undefined): 'offered' | 'waiting' | 'unchecked' | 'refused' | undefined {
    if (!c || !this.writable || !this.dependencyOf(c)) return undefined;
    const path = this.#startPath(c);
    const role = path ? people.roleOf(path, actor.account?.id, roleOrder()) : undefined;
    const may = role === undefined ? undefined : holds(role ?? undefined, 'WRITE_ITEMS').status === 'permitted';
    const row = dependencyRowState(may, may === undefined && this.#startUnchecked(c), !!opening && this.#dependencyHeld?.opening === opening && this.#dependencyHeld.id === c.id);
    if (opening && (row === 'waiting' || row === 'unchecked')) this.#dependencyHeld = { opening, id: c.id };
    if (row === 'unchecked' && opening && this.#dependencyAsked !== opening) {
      this.#dependencyAsked = opening;
      // Outside the menu's drawing, which reads this: the reads' answers change what it draws.
      queueMicrotask(() => this.#askStartAgain(c));
    }
    return row;
  }

  /** Whether a read the start's role needs ended without an answer: its collection, its hub or a scope's memberships. */
  #startUnchecked(c: Element): boolean {
    const collection = this.#startCollection(c);
    if (collection && containers.isSettled(collection) && !containers.find(collection)) return true;
    const path = this.#startPath(c);
    if (!path) return false;
    return (containers.isSettled(path.hubId) && !containers.find(path.hubId)) || people.hasUnansweredAlong(path);
  }

  #askStartAgain(c: Element): void {
    const collection = this.#startCollection(c);
    if (collection) void containers.askAgain(collection);
    const path = this.#startPath(c);
    if (path) {
      void containers.askAgain(path.hubId);
      void people.askAgain(path);
    }
  }

  #startCollection(c: Element | undefined): string | undefined {
    const start = this.dependencyOf(c)?.start;
    return start && !start.hub_id ? start.collection_id ?? undefined : undefined;
  }

  /** The path along which the start's role is read, while such a connector is chosen. */
  get dependencyPath(): { hubId: string; collectionId?: string } | undefined {
    return this.#startPath(this.chosen);
  }

  /**
   * The start entry's collection, while such a connector is chosen and the client's lists do not
   * hold it: the board reads it itself, for its hub.
   */
  get dependencyCollection(): string | undefined {
    const id = this.#startCollection(this.chosen);
    return id && !containers.find(id) ? id : undefined;
  }

  #startPath(c: Element | undefined): { hubId: string; collectionId?: string } | undefined {
    const start = this.dependencyOf(c)?.start;
    return start ? entryPath(start, (id) => containers.find(id)?.parent_id ?? undefined) : undefined;
  }

  /** Links the two entries, the end waiting for the start, and says so with *Undo*; the connector stays a line. */
  async makeDependency(c: Element): Promise<void> {
    const joined = this.dependencyOf(c);
    if (!joined) return;
    const names = { start: joined.start.key ?? joined.start.title ?? '', end: joined.end.key ?? joined.end.title ?? '' };
    try {
      const link = await links.draw(joined.start.id, joined.end.id, 'blocks');
      toast.show({
        text: t('app.whiteboards.dependency_made', names), tone: 'success',
        undo: () => void links.remove(link).catch((error: unknown) => toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' })),
      });
    } catch (error) {
      toast.show({ text: t('app.whiteboards.dependency_failed', { reason: renderProblem(error as never, messages).message }), tone: 'danger' });
    }
  }
}
