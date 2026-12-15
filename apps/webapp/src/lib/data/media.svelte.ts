// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The bytes: staging an upload, sending them, sealing the object, and what an entry then carries.
 *
 * **Three steps, and the middle one does not go to the API.** `POST /media` stages the object and
 * answers where to put the bytes; the bytes go there through the seam's `transfer`, with no bearer
 * and no cookie, because the URL is its own credential; `POST /media/{id}:confirm` reads them back,
 * judges them and seals the object. Nothing may use an object before that judgement (T-11),
 * so this store never hands a PENDING object to a caller as if it were usable.
 *
 * **A cancelled upload leaves a PENDING object behind, and that is by design.** The reconciliation
 * job takes an unconfirmed staging after its grace period. The client says so rather than deleting
 * anything: `DELETE /media/{id}` is for an object that exists and is unreferenced, and calling it
 * on a staging whose bytes may or may not have landed would be this client guessing at a state the
 * server has not looked at yet.
 *
 * **The record cache mints no target per row.** `GET /items/{id}/attachments` lists media records
 * and no download URLs; a URL comes from `GET /media/{id}` and expires. A download therefore asks
 * when it is clicked, and a cover asks once and asks again when what it holds has expired. A board
 * is the exception: its list, `GET /whiteboards/{id}/media`, carries each file's target, so its
 * pictures read no record of their own (`BoardLists`).
 */

import { TransportError, type CiAttachments, type CoverInput, type ItemAttachments, type MediaObject, type MediaPage, type WorkItem } from '@hubtask/sync-engine';

import { fewAtATime } from '../whiteboards/media/natural.ts';
import { BoardLists, LONGEST_REST_MS, PictureQueue, ReadPace, boardHolders, isPictureType, type ListAnswer, type Probe } from '../whiteboards/media/pictures.ts';

import { engine } from './engine.ts';
import { etagFor } from './etag.ts';
import { pollDelay } from './jobs.ts';
import { downloadUrlOf, transferTimeoutFor } from './media.ts';
import { touchesOf } from './touches.ts';

/** The entry's attachments — a page of media records, and the only path a write here touches. */
export const attachmentsPath = (itemId: string) => `/items/${itemId}/attachments`;

/** An inventory object's files (UC-AST-01 check 12): a page of media records, written online only. */
export const ciFilesPath = (ciId: string) => `/cis/${ciId}/attachments`;

/** One media record. Where a usable transfer target comes from, besides a board's list. */
const mediaPath = (mediaId: string) => `/media/${mediaId}`;

/** A page of a board's files with their targets, the most a page holds. */
const boardFilesPath = (boardId: string, cursor: string | undefined) =>
  `/whiteboards/${boardId}/media?size=200${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ''}`;

/** What an upload needs to know from its caller, beyond the file itself. */
export interface UploadOptions {
  /** The intent's key. A retry of the same upload is the same key, so the caller mints it. */
  readonly idempotencyKey: string;
  /** Bytes as they leave, and once more at the end. */
  readonly onProgress?: (sent: number, total: number) => void;
  /** How the person abandons it: each of the three steps, a wait to send one again included. */
  readonly signal?: AbortSignal;
  /** Told the staged object as soon as there is one, so a cancel can say what it left behind. */
  readonly onStaged?: (object: MediaObject) => void;
  /** Told the staged object once its bytes were accepted, so a retry can confirm it alone (`confirm`). */
  readonly onSent?: (object: MediaObject) => void;
  /**
   * The type to claim instead of the file's own. An import claims the kind's type: what
   * a browser guesses for a `.csv` differs by platform, and the server judges the bytes anyway.
   */
  readonly contentType?: string;
  /**
   * What the staging and the confirmation make stale. Left out, every resource a screen watches
   * is read again, twice per file; a board putting fifty pages names none.
   */
  readonly invalidates?: readonly string[];
}

/**
 * How many records are read at once. A board may hold five hundred pictures, and five hundred
 * reads at once spend the reader's whole request budget: the rest, and the page's other reads
 * with them, were refused 429.
 */
export const READS_AT_ONCE = 4;

/**
 * How often a record refused 429 is asked in a row. Then it rests a minute, its picture says it
 * cannot be shown, and it is asked again when something draws it after that minute.
 */
const READ_TRIES = 6;

/**
 * How often a record the scanner still holds is read again by itself, each after a pause that
 * grows as a job's polls do (`pollDelay`, to 15 s): about four minutes. After that only a screen
 * that draws it asks again, at most once per longest pause.
 */
const HELD_READS = 20;

/** A record whose file is still on its way: confirmed and held by the scanner, or not yet confirmed. */
const isOnItsWay = (record: MediaObject) => record.status === 'PENDING' || record.status === 'PENDING_SCAN';

class Media {
  /**
   * Records already read, by identifier. Written by key and only when the record changed, so a read
   * moves only what draws that record.
   */
  #records = $state<Record<string, MediaObject>>({});
  /** Being read or waiting to be, so two rows asking for one object make one request. */
  #asking = new Set<string>();
  /** Refused or gone: asked once, never again. */
  #unknown = new Set<string>();
  /** Refused 429 too often in a row: not asked again before this time. */
  #unreadable = new Map<string, number>();
  /** Read and still on its way: how often, and not asked again before `next`. */
  #held = new Map<string, { readonly attempt: number; readonly next: number }>();
  /** Waiting to be read: what is drawn now first, what a screen only names after it. */
  #soon = new Set<string>();
  #later = new Set<string>();
  #reading = false;
  /** When the next read leaves: every read counts against the budget the app's own reads share. */
  #pace = new ReadPace();
  /** A turn asks every board picture again: a place came free or a rest ended. */
  #turn = $state(0);
  /** What waits for the board's pictures to hold no place (`whenPicturesIdle`). */
  #idleWaiting: ((atOnce: number) => void)[] = [];
  /** Which board is drawn: a read started for one that was left does not go on. */
  #board = 0;
  #holders = boardHolders(() => this.#left());
  #pictures = new PictureQueue({
    now: () => Date.now(),
    after: (ms, run) => { setTimeout(run, ms); },
    probe: (id, url) => this.#probe(id, url),
    read: (id) => this.#readForPicture(id),
    changed: () => {
      this.#turn += 1;
      this.#whenIdle();
    },
    forget: (url) => URL.revokeObjectURL(url),
  });
  /** Asked for while a board's list was read: the queue each goes to if the list does not bring it. */
  #afterList = new Map<string, Set<string>>();
  #lists = new BoardLists<MediaObject>({
    now: () => Date.now(),
    wait: (ms) => new Promise((done) => { setTimeout(done, ms); }),
    random: Math.random,
    readPage: (boardId, cursor) => this.#readList(boardId, cursor),
    keep: (record) => this.#listed(record),
    missed: (ids) => this.#missed(ids),
  });

  /** The record, when it has been read. `undefined` means "not yet" or "not for this reader". */
  recordOf(mediaId: string | null | undefined): MediaObject | undefined {
    return mediaId ? this.#records[mediaId] : undefined;
  }

  /** The name the file arrived under, when the record has been read. */
  fileNameOf(mediaId: string | null | undefined): string | undefined {
    return mediaId ? (this.#records[mediaId]?.file_name ?? undefined) : undefined;
  }

  /**
   * Asks for the records a screen names and has not got.
   *
   * Safe on every render, like the account cache it mirrors: an identifier already held, already
   * being asked for, or already refused is skipped. A history of twenty steps about three files is
   * three reads, once.
   */
  resolve(ids: readonly (string | null | undefined)[]): void {
    for (const id of ids) {
      if (!id || id in this.#records || this.#asking.has(id) || this.#unknown.has(id)) continue;
      this.#ask(id, this.#later);
    }
  }

  /**
   * Where to draw a cover from, asking for the record if there is none or if its target expired.
   *
   * Safe on every render: an object being asked for is not asked for again, one that was refused
   * is never asked for again at all — a cover the reader may not see is a card without one, not a
   * request per frame — and one still on its way is read again after its pause, not per render.
   * `isDrawnNow` false is a picture beside the view: read after those in it.
   */
  coverUrl(mediaId: string | null | undefined, now: number, isDrawnNow = true): string | undefined {
    if (!mediaId) return undefined;
    const record = this.#records[mediaId];
    const url = downloadUrlOf(record, now);
    if (url) return url;
    if (this.#unknown.has(mediaId)) return undefined;
    if (this.#asking.has(mediaId)) {
      // Waiting for its first read: it moves to where it is drawn now.
      if (!record && isDrawnNow && this.#later.delete(mediaId)) this.#soon.add(mediaId);
      else if (!record && !isDrawnNow && this.#soon.delete(mediaId)) this.#later.add(mediaId);
      return undefined;
    }
    if (now < (this.#unreadable.get(mediaId) ?? 0) || now < (this.#held.get(mediaId)?.next ?? 0)) return undefined;
    // One read already, expired or not ready yet, is read again behind the first reads, or it starves them.
    this.#ask(mediaId, record || !isDrawnNow ? this.#later : this.#soon);
    return undefined;
  }

  /**
   * Where to draw a board's picture from, once it may load: a few at a time, those in the view
   * first (`PictureQueue`). Its record is read when its turn comes, so the address is fresh when
   * it is used, and a drawn picture keeps the address it was drawn from. Undefined is the
   * picture's place, drawn meanwhile.
   */
  pictureUrl(mediaId: string | null | undefined, now: number, isInView = true): string | undefined {
    void this.#turn;
    if (!mediaId) return undefined;
    const drawn = this.#pictures.drawnFrom(mediaId);
    if (drawn) return drawn;
    const record = this.#records[mediaId];
    if (record && isOnItsWay(record) && now >= (this.#held.get(mediaId)?.next ?? 0) && !this.#asking.has(mediaId)) this.#ask(mediaId, this.#later);
    if (this.#unknown.has(mediaId) || now < (this.#unreadable.get(mediaId) ?? 0) || (record && record.status !== 'READY')) {
      this.#pictures.idle(mediaId);
      return undefined;
    }
    return this.#pictures.ask(mediaId, downloadUrlOf(record, now), isInView);
  }

  /**
   * Whether a board's picture cannot be shown: its file is gone, refused, infected or no picture,
   * its record refused too often, or the server failing again and again. It is still tried while
   * it stays on the stage, as each says.
   */
  isPictureBroken(mediaId: string | null | undefined, now: number): boolean {
    void this.#turn;
    if (!mediaId) return false;
    const record = this.#records[mediaId];
    if (record && !isOnItsWay(record) && record.status !== 'READY') return true;
    return this.#unknown.has(mediaId) || now < (this.#unreadable.get(mediaId) ?? 0) || this.#pictures.isBroken(mediaId);
  }

  /**
   * Runs `run` once no board's picture holds a place - none loading, none whose record is read - and
   * no pause holds them back, so a read beside the pictures (a picture's plate) never adds to the
   * few the board loads at once, nor spends the budget they wait for. `atOnce` is how many such
   * reads may go: since a refusal one, and that one takes the pause's turn.
   */
  whenPicturesIdle(run: (atOnce: number) => void): void {
    this.#idleWaiting.push(run);
    this.#whenIdle();
  }

  #whenIdle(): void {
    while (this.#idleWaiting.length > 0) {
      const atOnce = this.#pictures.readsBeside;
      if (atOnce === 0) return;
      const run = this.#idleWaiting.shift() as (atOnce: number) => void;
      this.#pictures.readBeside();
      run(atOnce);
    }
  }

  /** A board's picture loaded, failed to, or left the stage; each frees its place for the next. */
  pictureLoaded(mediaId: string | null | undefined, outcome: 'loaded' | 'failed' | 'left'): void {
    if (!mediaId) return;
    if (outcome === 'loaded') this.#pictures.loaded(mediaId);
    else if (outcome === 'failed') this.#pictures.failed(mediaId);
    else this.#pictures.left(mediaId);
  }

  /**
   * A board is drawn, on its stage or in a page: its pictures share the queue and the reads until
   * every board drawn is left. Answers how this one is left.
   */
  openBoard(): () => void {
    return this.#holders();
  }

  /**
   * Reads a drawn board's files with their addresses, a page at a time, so its pictures and file
   * objects read no record of their own; call it after `openBoard`.
   */
  listBoard(boardId: string): void {
    void this.#lists.read(boardId);
  }

  /** The last board drawn was left: the reads it queued or started and its pictures' places are given up. */
  #left(): void {
    this.#board += 1;
    for (const id of [...this.#soon, ...this.#later, ...this.#afterList.keys()]) this.#asking.delete(id);
    this.#soon.clear();
    this.#later.clear();
    this.#afterList.clear();
    this.#lists.clear();
    this.#pictures.clear();
    this.#pace.reset();
  }

  /**
   * A download target, minted now.
   *
   * Always a fresh read: the list carries none, and one that has been on screen since breakfast
   * has expired. What comes back is a URL or nothing — nothing being an object that is not READY
   * or a reader who may not have it, and in both cases the caller says so rather than following a
   * link that answers a signature error.
   */
  async downloadUrl(mediaId: string, now: number): Promise<string | undefined> {
    return (await this.downloadOf(mediaId, now)).url;
  }

  /** As `downloadUrl`, and where there is no address, the failure of the read where it failed. */
  async downloadOf(mediaId: string, now: number): Promise<{ readonly url?: string; readonly failure?: TransportError }> {
    const state = await engine.refresh<MediaObject>({ path: mediaPath(mediaId) });
    if (state.status === 'failed') return { failure: state.error };
    if (state.status !== 'ready') return {};
    this.#keep(mediaId, state.data);
    return { url: downloadUrlOf(state.data, now) };
  }

  /**
   * The three steps, in order, and the object they produce.
   *
   * The deadline on the bytes is sized by the bytes; the API's own is not, and a file on a bad
   * connection would be cut off by a timeout meant for a JSON document. The claimed content type
   * is passed on as a claim — the server judges from the bytes at confirmation and answers
   * `media.type_mismatch` when the two disagree, which is a sentence the reader gets to read.
   */
  async upload(
    file: File,
    usage: 'COVER' | 'ATTACHMENT' | 'IMPORT' | 'AVATAR' | 'DESK_LOGO' | 'WORKSPACE_LOGO',
    options: UploadOptions,
  ): Promise<MediaObject> {
    const contentType = options.contentType ?? file.type;
    const staged = await engine.mutate<MediaObject>(
      'POST',
      '/media',
      {
        file_name: file.name || null,
        content_type: contentType || null,
        size: file.size,
        usage,
      },
      { idempotencyKey: options.idempotencyKey, invalidates: options.invalidates, signal: options.signal },
    );
    options.onStaged?.(staged);

    const target = staged.upload;
    if (!target?.url) {
      // The contract says the staging answer carries the target. Without one there is nowhere to
      // put the bytes, and going on would send them to `undefined`.
      throw new Error('media: the staged object carries no upload target');
    }

    await engine.transfer({
      url: target.url,
      method: 'PUT',
      body: file,
      contentType: contentType || undefined,
      timeoutMs: transferTimeoutFor(file.size),
      signal: options.signal,
      onProgress: options.onProgress,
    });
    options.onSent?.(staged);
    return this.confirm(staged.id, { idempotencyKey: options.idempotencyKey, invalidates: options.invalidates, signal: options.signal });
  }

  /**
   * The third step alone, for bytes already sent. Under the upload's key or a new one alike:
   * confirming is idempotent by the object's state — a second confirmation of a sealed object
   * answers with what is there, and two at once seal it once.
   */
  async confirm(mediaId: string, options: Pick<UploadOptions, 'idempotencyKey' | 'invalidates' | 'signal'>): Promise<MediaObject> {
    const sealed = await engine.mutate<MediaObject>(
      'POST',
      `${mediaPath(mediaId)}:confirm`,
      undefined,
      { idempotencyKey: options.idempotencyKey, invalidates: options.invalidates, signal: options.signal },
    );
    this.#keep(sealed.id, sealed);
    return sealed;
  }

  /**
   * Keeps an attachment the server could not take now in the encrypted copy (`keepsOffline`): the
   * engine uploads and attaches it when the connection returns, before anything made after it, and
   * the bar counts it as waiting meanwhile.
   */
  async keep(itemId: string, file: File): Promise<void> {
    await engine.capture({
      itemId,
      fileName: file.name || null,
      contentType: file.type || null,
      size: file.size,
      bytes: file,
      invalidates: [attachmentsPath(itemId)],
    });
  }

  /** Puts a cover on the entry. The entry's own row moves, so this carries the version. */
  async setCover(itemId: string, cover: CoverInput, version: number): Promise<WorkItem> {
    return engine.mutate<WorkItem>('PUT', `/items/${itemId}/cover`, cover, {
      ifMatch: etagFor(version),
      invalidates: touchesOf(itemId),
    });
  }

  /** Takes it off. Idempotent on the server: an entry with no cover succeeds and announces nothing. */
  async clearCover(itemId: string, version: number): Promise<WorkItem> {
    return engine.mutate<WorkItem>('DELETE', `/items/${itemId}/cover`, undefined, {
      ifMatch: etagFor(version),
      invalidates: touchesOf(itemId),
    });
  }

  /**
   * Attaches an object to the entry.
   *
   * Only the attachment list is invalidated, for the reason a comment only touches its thread:
   * attaching raises the object's reference count and does not move the entry's own row, so naming
   * `/items` would reload every list on screen for a change none of them renders.
   */
  async attach(itemId: string, mediaId: string): Promise<ItemAttachments> {
    return engine.mutate<ItemAttachments>(
      'PUT',
      `${attachmentsPath(itemId)}/${mediaId}`,
      undefined,
      { invalidates: [attachmentsPath(itemId)] },
    );
  }

  /** Drops the reference. The object stays until nothing points at it and the job comes round. */
  async detach(itemId: string, mediaId: string): Promise<ItemAttachments> {
    return engine.mutate<ItemAttachments>(
      'DELETE',
      `${attachmentsPath(itemId)}/${mediaId}`,
      undefined,
      { invalidates: [attachmentsPath(itemId)] },
    );
  }

  /** Puts an object on an inventory object; only its files are read again. */
  async attachToCi(ciId: string, mediaId: string): Promise<CiAttachments> {
    return engine.mutate<CiAttachments>('PUT', `${ciFilesPath(ciId)}/${mediaId}`, undefined, { invalidates: [ciFilesPath(ciId), `/cis/${ciId}/history`] });
  }

  /** Takes it off; the upload stays until nothing points at it. */
  async detachFromCi(ciId: string, mediaId: string): Promise<CiAttachments> {
    return engine.mutate<CiAttachments>('DELETE', `${ciFilesPath(ciId)}/${mediaId}`, undefined, { invalidates: [ciFilesPath(ciId), `/cis/${ciId}/history`] });
  }

  /** A picture's turn came and it has no address that opens: its record is read before any other. */
  #readForPicture(mediaId: string): void {
    if (!this.#asking.has(mediaId)) this.#ask(mediaId, this.#soon);
    else if (this.#later.delete(mediaId)) this.#soon.add(mediaId);
    else if (this.#afterList.has(mediaId)) this.#afterList.set(mediaId, this.#soon);
  }

  #ask(mediaId: string, queue: Set<string>): void {
    this.#asking.add(mediaId);
    if (this.#lists.wants(mediaId)) {
      // A board's list brings it, or says it did not.
      this.#afterList.set(mediaId, queue);
      return;
    }
    queue.add(mediaId);
    if (!this.#reading) void this.#readQueued();
  }

  async #readList(boardId: string, cursor: string | undefined): Promise<ListAnswer<MediaObject>> {
    // `BoardLists` paces a refusal itself, so the engine answers it at once.
    const state = await engine.refresh<MediaPage>({ path: boardFilesPath(boardId, cursor) }, { paced: true });
    if (state.status === 'ready') return { kind: 'page', records: state.data.data, next: state.data.page?.next_cursor };
    if (state.status === 'failed' && state.error.status === 429) return { kind: 'refused', retryAfterMs: state.error.retryAfterMs };
    return { kind: 'failed' };
  }

  /** A file of a board's list: kept, and a picture waiting for its address loads from it. */
  #listed(record: MediaObject): void {
    this.#keep(record.id, record);
    if (this.#afterList.delete(record.id)) this.#asking.delete(record.id);
    this.#pictures.arrived(record.id, downloadUrlOf(record, Date.now()));
  }

  /** What waited for a board's list and was not on it reads its own record. */
  #missed(ids: readonly string[]): void {
    for (const id of ids) {
      const queue = this.#afterList.get(id);
      if (!queue) continue;
      this.#afterList.delete(id);
      queue.add(id);
    }
    if (!this.#reading) void this.#readQueued();
  }

  /** Reads what waits, READS_AT_ONCE at a time, what is drawn now first. */
  async #readQueued(): Promise<void> {
    this.#reading = true;
    try {
      for (;;) {
        const queue = this.#soon.size > 0 ? this.#soon : this.#later;
        const next = [...queue].slice(0, READS_AT_ONCE);
        if (next.length === 0) return;
        for (const id of next) queue.delete(id);
        await fewAtATime(next, READS_AT_ONCE, (id) => this.#read(id));
      }
    } finally {
      this.#reading = false;
    }
  }

  async #read(mediaId: string): Promise<void> {
    const board = this.#board;
    try {
      for (let tries = 1; ; tries += 1) {
        const rest = this.#pace.wait(Date.now());
        if (rest > 0) await new Promise((done) => setTimeout(done, rest));
        // The board that asked was left meanwhile.
        if (board !== this.#board || !this.#asking.has(mediaId)) return;
        const state = await engine.refresh<MediaObject>({ path: mediaPath(mediaId) }, { paced: true });
        if (state.status === 'ready') this.#keep(mediaId, state.data);
        else if (state.status === 'failed' && state.error.status === 429) {
          // Too many at once is no answer about the object: every read rests as long as the server
          // asked, or a rest that doubles, and this one is asked again a few times.
          this.#pace.refused(Date.now(), tries, state.error.retryAfterMs);
          if (tries < READ_TRIES) continue;
          this.#unreadable.set(mediaId, Date.now() + LONGEST_REST_MS);
          setTimeout(() => { this.#turn += 1; }, LONGEST_REST_MS);
        } else this.#unknown.add(mediaId);
        return;
      }
    } catch {
      // A refusal is an answer: this reader may not have the object, and a card without a cover is
      // what that looks like. Rethrowing would put a sentence about media on a screen about work.
      this.#unknown.add(mediaId);
    } finally {
      this.#asking.delete(mediaId);
      // A picture waiting for this address loads from it now, or gives its place up.
      this.#pictures.arrived(mediaId, downloadUrlOf(this.#records[mediaId], Date.now()));
    }
  }

  /** Keeps a record read; one still on its way is read again by itself after a pause that grows. */
  #keep(mediaId: string, record: MediaObject): void {
    if (JSON.stringify(this.#records[mediaId]) !== JSON.stringify(record)) this.#records[mediaId] = record;
    this.#unreadable.delete(mediaId);
    if (!isOnItsWay(record)) {
      this.#held.delete(mediaId);
      return;
    }
    const attempt = (this.#held.get(mediaId)?.attempt ?? -1) + 1;
    const pause = pollDelay(attempt);
    this.#held.set(mediaId, { attempt, next: Date.now() + pause });
    const board = this.#board;
    if (attempt < HELD_READS) setTimeout(() => { if (board === this.#board && !this.#asking.has(mediaId)) this.#ask(mediaId, this.#later); }, pause);
  }

  /** What a picture that did not load finds when its bytes are read here, where the answer can be read. */
  async #probe(mediaId: string, url: string): Promise<Probe> {
    try {
      const bytes = await engine.receive({ url, timeoutMs: transferTimeoutFor(this.#records[mediaId]?.size ?? 0) });
      // Bytes of another type are no picture of a board's, whatever a browser would make of them.
      if (!isPictureType(bytes.type)) return { kind: 'gone' };
      return { kind: 'bytes', url: URL.createObjectURL(bytes) };
    } catch (cause) {
      if (!(cause instanceof TransportError) || cause.kind !== 'problem') return { kind: 'failed' };
      if (cause.status === 429) return { kind: 'refused', retryAfterMs: cause.retryAfterMs };
      if (cause.status === 401 || cause.status === 403 || cause.status === 404 || cause.status === 410) {
        // Its address no longer opens: the record is read again when the picture comes back.
        delete this.#records[mediaId];
        return { kind: 'gone' };
      }
      return { kind: 'failed' };
    }
  }
}

export const media = new Media();
export type { MediaObject, MediaPage };
