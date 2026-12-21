// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The import dialog's states and what moves between them (`specification-client.md` §9.1):
 * a file chosen, uploaded once and read by the server, its objects and report shown before
 * anything is made, then put on this board or made a board of. Pictures and a PDF leave for the
 * board's own placing (§8.2–§8.4). Pure, so every state and refusal is tested without a browser;
 * the dialog draws `ImportFlow.state` and the host does the requests.
 */

import { paste, type Element, type Point } from '@hubtask/whiteboard';
import type { WhiteboardConversion, WhiteboardReportRow } from '@hubtask/sync-engine';

import { placeCarried } from '../../data/whiteboards.ts';
import { PICTURE_TYPES } from '../media/place.ts';
import type { RenderedProblem } from '../../problem.ts';

export type Step = 'source' | 'file' | 'converting' | 'preview' | 'failed';
export type ValuesAs = 'TABLE' | 'NOTE_PER_ROW' | 'NOTE_PER_CELL';
/** Where the objects go: on the board the dialog was opened from, or on a new board of its hub. */
export type Target = 'this' | 'new';
/** The first step's tiles for the files Hubtask reads (scene import), each with the endings it carries. */
export const FORMAT_TILES = {
  native: ['.json'],
  excalidraw: ['.excalidraw'],
  drawio: ['.drawio', '.xml'],
  tldraw: ['.tldr'],
  canvas: ['.canvas'],
  outline: ['.opml', '.mm'],
} as const satisfies Record<string, readonly string[]>;
/** The tiles for a tool without an open format, each with the way out of it. */
export const TOOL_TILES = ['whiteboard', 'notes', 'table'] as const;
export type Tile = keyof typeof FORMAT_TILES | (typeof TOOL_TILES)[number];

/**
 * Pictures drawn by themselves and a PDF are the board's to place. An SVG is read by the server:
 * Hubtask's own carries its board (§9.5), and any other comes back as a picture.
 */
export function placesItself(type: string): boolean {
  return (PICTURE_TYPES.has(type) && type !== 'image/svg+xml') || type === 'application/pdf';
}

/** Whether the file's kind asks how its values arrive (*a table*, *one note per row*, *one note per cell*). */
export const isValues = (format: string | undefined) => format === 'CSV' || format === 'TSV';

/**
 * A failure as the dialog says it; `tooMany` where the file makes more objects than a board holds,
 * `asNotes` where its values make a table past a table's bounds and can be read as notes instead.
 * `problem` is the server's refusal rendered, whose reference folds behind *Details for support*
 * (user-experience.md §5.8); the flow's own refusals are `text` alone.
 */
export interface Failure {
  text: string;
  canRetry: boolean;
  tooMany?: { found: number; room: number };
  asNotes?: boolean;
  /** The server still works on the first attempt under this key: no refusal, an answer to wait for. */
  isWorking?: boolean;
  problem?: Pick<RenderedProblem, 'message' | 'sentence' | 'code' | 'reference' | 'requestId'>;
}

/** Whether a refusal is of values past a table's bounds, which one note per row reads (`specification.md` §6.4.8). */
export const isTableTooLarge = (error: unknown) => (error as { detailCode?: string } | undefined)?.detailCode === 'whiteboards.convert_table_too_large';

/**
 * The refusals that pass besides the engine's own: a busy server, a reading cut short, and a first
 * attempt under the same key the server still works on, whose answer a repeat gets once it ends.
 */
const PASSING = new Set(['whiteboards.convert_busy', 'whiteboards.convert_timeout', 'idempotency.in_progress']);

/**
 * Whether trying again can pass: the engine's own answer (`TransportError.isRetryable`: a 429, a
 * server fault, no answer) or a reading refused for now. The engine sends a write again by itself
 * only after the limiter's short refusal, up to six times; what passes and reaches the dialog is the
 * person's to try again.
 */
export function passes(error: unknown): boolean {
  const failure = error as { detailCode?: string; isRetryable?: boolean } | undefined;
  return failure?.isRetryable === true || PASSING.has(failure?.detailCode ?? '');
}

/** Whether a refusal is of the caller's own upload the installation's scanner still holds. */
const isHeld = (error: unknown) => (error as { detailCode?: string } | undefined)?.detailCode === 'whiteboards.convert_file_held';

/** Whether the server still works on an earlier attempt under the same key. */
const isWorking = (error: unknown) => (error as { detailCode?: string } | undefined)?.detailCode === 'idempotency.in_progress';

/** The numbers of a file refused for making more objects than a board holds, read from its refusal. */
export function tooManyOf(error: unknown): Failure['tooMany'] {
  const refusal = error as { detailCode?: string; params?: Readonly<Record<string, string>> } | undefined;
  if (refusal?.detailCode !== 'whiteboards.convert_too_many_elements') return undefined;
  const found = Number(refusal.params?.found ?? Number.NaN);
  const room = Number(refusal.params?.room ?? Number.NaN);
  return Number.isInteger(found) && Number.isInteger(room) ? { found, room } : undefined;
}

/** What a board still holds: objects, and pictures and files. */
export interface Room { objects: number; files: number }
/** A result past the room: nothing is cut, the import offers no *Put* (§9.1, W-8). */
export interface Overflow { kind: 'objects' | 'files'; found: number; room: number }

export function overflowOf(conversion: Pick<WhiteboardConversion, 'elements' | 'files'>, room: Room): Overflow | undefined {
  if (conversion.elements.length > room.objects) return { kind: 'objects', found: conversion.elements.length, room: Math.max(0, room.objects) };
  if (conversion.files.length > room.files) return { kind: 'files', found: conversion.files.length, room: Math.max(0, room.files) };
  return undefined;
}

/** The report as the screen groups it: what came in by kind, then what was approximated and what was left out. */
export interface Report {
  brought: number;
  counts: readonly { kind: string; count: number }[];
  approximated: readonly WhiteboardReportRow[];
  leftOut: readonly WhiteboardReportRow[];
}

/**
 * The order the counts are said in, as scene import says them: shapes, connectors, texts, frames,
 * pictures, with notes first and the rarer kinds after; a kind this build does not know comes last.
 */
const KIND_ORDER = ['STICKY', 'SHAPE', 'CONNECTOR', 'TEXT', 'FRAME', 'IMAGE', 'FILE', 'STROKE', 'TABLE', 'LINK', 'CARD'];
const rankOf = (kind: string) => (KIND_ORDER.includes(kind) ? KIND_ORDER.indexOf(kind) : KIND_ORDER.length);

export function reportOf(conversion: Pick<WhiteboardConversion, 'counts' | 'report'>): Report {
  const counts = conversion.counts.filter((each) => each.count > 0).sort((a, b) => rankOf(a.kind) - rankOf(b.kind));
  return {
    brought: counts.reduce((sum, each) => sum + each.count, 0),
    counts,
    approximated: conversion.report.approximated,
    leftOut: conversion.report.left_out,
  };
}

/** The objects as they are put: new identifiers, centred on the point things land at (§8.1). */
export function placedAt(elements: readonly Element[], at: Point, newId: () => string): Element[] {
  return paste({ format: 'hubtask.whiteboard', version: 2, elements: [...elements] }, at, newId);
}

/**
 * An import put on the open board: the pictures it carried placed first, each counted once placed,
 * as the server counts a board's files at placing; then the objects put as the board holds them,
 * an office file named by the board's own copy. A put refused afterwards leaves the placements
 * counted, since they stand on the server; `counted` holds them, so a put tried again counts none
 * twice, as the server holds a file placed twice once.
 */
export async function bringIn(
  elements: readonly Element[],
  counted: Set<string>,
  steps: { place: (mediaId: string) => Promise<{ placed_media_id?: string } | void>; placed: () => void; put: (elements: Element[]) => boolean },
): Promise<{ isPut: boolean; unplaced: string[] }> {
  const { elements: held, failed } = await placeCarried(elements, async (id) => {
    const placement = await steps.place(id);
    if (!counted.has(id)) {
      counted.add(id);
      steps.placed();
    }
    return placement ?? {};
  });
  return { isPut: steps.put(held), unplaced: failed };
}

/** A new board's name: the file's own title, else the file's name without its extension (a package's two). */
export function titleOf(title: string | null | undefined, fileName: string): string {
  const own = title?.trim();
  if (own) return own;
  const base = fileName.replace(/\.whiteboard\.zip$/iu, '').replace(/\.[^.]*$/u, '').trim();
  return base || fileName;
}

/** An upload as the flow needs it. */
export interface Uploaded { id: string; status: string }
/** How far an upload came: its object staged with an address, then its bytes accepted there. */
export type UploadStep = 'staged' | 'sent';

/** What the flow asks of the screen: the requests and the board's own acts. */
export interface FlowHost {
  /** The installation's largest upload, where it names one. */
  fileLimit(): number | undefined;
  /** What the target can still take. */
  room(target: Target): Room;
  /**
   * Stages, sends and confirms, telling `passed` each step done. `key` is the upload's idempotency
   * key: a staging sent again under it is answered from its record, with no second object.
   */
  upload(file: File, key: string, signal: AbortSignal, progress: (sent: number, total: number) => void, passed: (step: UploadStep, mediaId: string) => void): Promise<Uploaded>;
  /** The confirmation of bytes already sent, asked again under a key of its own; `signal` stops it. */
  confirm(mediaId: string, key: string, signal: AbortSignal): Promise<Uploaded>;
  convert(mediaId: string, valuesAs: ValuesAs | undefined, signal: AbortSignal): Promise<WhiteboardConversion>;
  /** Pictures and a PDF handed to the board's placing. */
  place(files: File[]): void;
  /**
   * The objects put on this board, or made a board of; answers whether it was done. `placed` holds
   * the pictures already placed on this board by an earlier put of this dialog.
   */
  put(conversion: WhiteboardConversion, target: Target, fileName: string, placed: Set<string>): Promise<boolean>;
  /** A failure in the reader's words, and whether trying again can pass. */
  failure(error: unknown): Failure;
  /** The flow's own refusals before a byte leaves. */
  words: { empty: string; tooLarge: (limit: number) => string; held: string; stillWorking: string };
  changed(): void;
}

export interface FlowState {
  step: Step;
  /** The tile chosen in the first step, if any: the file step says its way. */
  tile: Tile | undefined;
  file?: File;
  phase: 'upload' | 'read';
  sent: number;
  total: number;
  conversion?: WhiteboardConversion;
  valuesAs: ValuesAs;
  target: Target;
  failure?: Failure;
  isPutting: boolean;
  isClosed: boolean;
}

export class ImportFlow {
  readonly state: FlowState;
  readonly #host: FlowHost;
  #upload: Uploaded | undefined;
  /**
   * The chosen file's upload key, new with each file chosen, with bytes sent again and with a
   * confirmation asked again.
   */
  #key = '';
  /** How far the upload under `#key` came, where a step was done. */
  #passed: { step: UploadStep; mediaId: string } | undefined;
  #controller: AbortController | undefined;
  /** The run under way; an answer of an earlier run is let fall. */
  #run = 0;
  /** The preview a values re-read replaces; a refused re-read shows it again. */
  #before: Pick<FlowState, 'conversion' | 'valuesAs'> | undefined;
  /** The pictures placed on this board by a put that was then refused. */
  readonly #placed = new Set<string>();

  constructor(host: FlowHost, target: Target = 'this') {
    this.#host = host;
    this.state = { step: 'source', tile: undefined, phase: 'upload', sent: 0, total: 0, valuesAs: 'TABLE', target, isPutting: false, isClosed: false };
  }

  #set(patch: Partial<FlowState>): void {
    Object.assign(this.state, patch);
    this.#host.changed();
  }

  /** *Next*, with the tile chosen if one is: the file step, with that tile's way. */
  next(tile: Tile | undefined): void {
    this.#set({ tile, step: 'file' });
  }

  /** A file chosen or dropped, in the first step or the second. */
  choose(file: File): void {
    if (placesItself(file.type)) {
      this.#host.place([file]);
      this.#set({ isClosed: true });
      return;
    }
    const limit = this.#host.fileLimit();
    const refused = file.size === 0 ? this.#host.words.empty : limit !== undefined && file.size > limit ? this.#host.words.tooLarge(limit) : undefined;
    this.#upload = undefined;
    this.#key = crypto.randomUUID();
    this.#passed = undefined;
    if (refused) {
      this.#set({ file, step: 'failed', conversion: undefined, failure: { text: refused, canRetry: false } });
      return;
    }
    this.#set({ file, step: 'converting', phase: 'upload', sent: 0, total: file.size, conversion: undefined, failure: undefined, valuesAs: 'TABLE' });
    void this.#go();
  }

  /** The upload, where it has not been made, then the conversion. */
  async #go(): Promise<void> {
    const run = ++this.#run;
    const file = this.state.file;
    if (!file) return;
    const controller = new AbortController();
    this.#controller = controller;
    try {
      if (!this.#upload) {
        const sent = this.#passed?.step === 'sent' ? this.#passed.mediaId : undefined;
        this.#upload = sent !== undefined ? await this.#host.confirm(sent, this.#key, controller.signal) : await this.#host.upload(file, this.#key, controller.signal,
          (done, total) => { if (run === this.#run) this.#set({ sent: done, total }); },
          (step, mediaId) => { if (run === this.#run) this.#passed = { step, mediaId }; });
      }
      if (run !== this.#run) return;
      this.#set({ phase: 'read' });
      const conversion = await this.#host.convert(this.#upload.id, this.state.valuesAs === 'TABLE' ? undefined : this.state.valuesAs, controller.signal);
      if (run !== this.#run) return;
      this.#before = undefined;
      this.#set({ step: 'preview', conversion, target: this.state.target, failure: undefined });
    } catch (error) {
      if (run !== this.#run || controller.signal.aborted) return;
      const before = this.#before;
      this.#before = undefined;
      // A file the installation's scanner still holds cannot be read yet: said so, and tried again.
      const refused = isHeld(error) ? { text: this.#host.words.held, canRetry: true }
        : isWorking(error) ? { text: this.#host.words.stillWorking, canRetry: true, isWorking: true }
          : this.#host.failure(error);
      // Bytes not accepted after the staging, even where the store refused its address: Try again
      // stages anew under a new key, which a lapsed address does not stop.
      const failure = this.#passed?.step === 'staged' ? { ...refused, canRetry: true } : refused;
      // Values read again and refused: the preview they replaced stands, with the refusal said there.
      if (before?.conversion) this.#set({ step: 'preview', ...before, failure });
      else this.#set({ step: 'failed', failure });
    }
  }

  /**
   * *Try again* takes up the upload where it failed. A staging refused is sent again under its key,
   * which the server answers from its record if it ran. Bytes not accepted are sent again from a
   * new staging under a new key: the record would hand back the first address, which lives 15
   * minutes. Bytes accepted are only confirmed again, under a new key: the confirmation holds by
   * the object's state, answering a sealed object as it is, while the key's record would refuse a
   * repeat as in progress for as long as it keeps a request whose process died. A busy server's
   * or a held file's conversion is asked again alone.
   */
  retry(): void {
    if (!this.state.file) return;
    if (!this.#upload && this.#passed) this.#key = crypto.randomUUID();
    if (!this.#upload && this.#passed?.step === 'staged') this.#passed = undefined;
    this.#set({ step: 'converting', phase: this.#upload ? 'read' : 'upload', failure: undefined });
    void this.#go();
  }

  /** Values read again as the person chose: a table, a note per row or a note per cell. */
  valuesAs(next: ValuesAs): void {
    if (!this.#upload || next === this.state.valuesAs) return;
    this.#before = { conversion: this.state.conversion, valuesAs: this.state.valuesAs };
    this.#set({ valuesAs: next, step: 'converting', phase: 'read', failure: undefined });
    void this.#go();
  }

  /** Values past a table's bounds read again from the same upload, as one note per row; no second upload. */
  asNotes(): void {
    if (!this.#upload || !this.state.failure?.asNotes) return;
    this.#before = undefined;
    this.#set({ valuesAs: 'NOTE_PER_ROW', step: 'converting', phase: 'read', failure: undefined });
    void this.#go();
  }

  /** *Back* from the file step: the sources again. */
  toSource(): void {
    this.cancel();
    this.#set({ step: 'source' });
  }

  target(next: Target): void {
    this.#set({ target: next });
  }

  /** What stands in the way of putting: past the target's room, nothing is put. */
  overflow(): Overflow | undefined {
    const conversion = this.state.conversion;
    return conversion ? overflowOf(conversion, this.#host.room(this.state.target)) : undefined;
  }

  /** *Bring in* or *Make the whiteboard*. */
  async put(): Promise<void> {
    const { conversion, file } = this.state;
    if (!conversion || !file || this.state.isPutting || this.overflow()) return;
    this.#set({ isPutting: true });
    try {
      if (await this.#host.put(conversion, this.state.target, file.name, this.#placed)) this.#set({ isClosed: true });
    } catch (error) {
      this.#set({ failure: this.#host.failure(error) });
    } finally {
      this.#set({ isPutting: false });
    }
  }

  /** Stops an upload or a reading under way; the file step stands again. */
  cancel(): void {
    this.#run += 1;
    this.#controller?.abort();
    this.#upload = undefined;
    this.#passed = undefined;
    this.#before = undefined;
    this.#set({ step: 'file', conversion: undefined, failure: undefined, sent: 0 });
  }

  /** *Back* from the preview, and *Choose another file*: the file step, nothing made. */
  back(): void {
    this.cancel();
  }

  /** The dialog closed: what runs stops. */
  close(): void {
    this.#run += 1;
    this.#controller?.abort();
  }
}
