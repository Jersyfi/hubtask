// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Files dropped, pasted or chosen on a board (`specification-client.md` §8.2–§8.4): each lands at
 * its place in one act's grid, a placeholder stands there while it uploads - its name, how much is
 * sent, *Cancel* - and the act's objects are put in one step once each of its uploads has ended, so
 * one undo takes the act back. A failure stays on its placeholder with the reason, *Try again* and
 * *Remove*; it holds nothing else back, and what is tried again is put on its own.
 * A PDF first asks how it lands: as its card, or as its pages, each a picture in a frame.
 * Placeholders are this screen's own: they never enter the live document.
 *
 * Every act runs in one order (`specification-client.md` §8.4): the board's room is asked before
 * anything is staged, then the files go up, then they are placed on the board - which the server
 * keeps - only when the act is about to be put and still fits, then the act is put. A cancel, a
 * refusal or the board being left places nothing further; a placing that fails keeps what is up,
 * and *Try again* places it, never uploading it again.
 */

import { DEFAULT_SIZE, elementId, type Element, type Point } from '@hubtask/whiteboard';
import type { PDFDocumentProxy } from 'pdfjs-dist';

import { media } from '../../data/media.svelte.ts';
import { drawPage, openPdf } from '../../files/pdf.ts';
import { formatFileSize } from '../../i18n/bytes.ts';
import { messages, t } from '../../i18n/i18n.svelte.ts';
import { renderProblem } from '../../problem.ts';
import { toast } from '../../frame/toasts.svelte.ts';
import { SIZES_AT_ONCE, fewAtATime, naturalSize } from './natural.ts';
import { Placing, uploadPages, type PageUp } from './run.ts';
import { PDF_PAGES_MOST, PDF_PAGE_WIDTH, PICTURE_TYPES, kindOfFile, pageFileName, pagesRow, pictureBox, shortOf, type Room } from './place.ts';

/** One file on its way: where it stands on the board, how far it is, and why it failed. */
export interface Placeholder {
  readonly id: string;
  readonly name: string;
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
  sent: number;
  total: number;
  /** A PDF put as its pages: how many of them are up. */
  readonly isPages: boolean;
  problem: string | undefined;
  /** Whether trying again can succeed: not for a refusal no try passes, such as a file too large or a board full of files. */
  canRetry: boolean;
}

/** A PDF waiting for its small menu: as its card or as its pages (§8.4). */
export interface PdfAsked {
  readonly name: string;
  readonly pages: number;
  readonly client: Point;
}

/** What the board lends the uploads. */
export interface UploadHost {
  /** Puts objects in one step, choosing them and saying `said`; they step aside from what they would stand on. */
  put(elements: Element[], said: string): void;
  /** Lays out one act's boxes where it lands, stepped aside, and shows them; answers their centres (§8.1). */
  lay(sizes: readonly { width: number; height: number }[], at: Point): Point[];
  /** The largest file the installation takes, where it says. */
  fileLimit(): number | undefined;
  /** What the board has room for now, and its limits. */
  room(): Room;
  /** Says that an act does not fit, in the board's own words. */
  refuse(text: string): void;
  /** Makes an upload one of the board's files; the server keeps the placement. */
  place(mediaId: string): Promise<unknown>;
}

interface Waiting {
  readonly file: File;
  readonly doc: PDFDocumentProxy;
  readonly centre: Point;
  readonly client: Point;
}

/** A file up, its object made, and the placeholder that stands for it until the object is put. */
interface Up {
  readonly element: Element & { media_id: string };
  readonly name: string;
  readonly placeholderId: string;
}

/** One act's files that are not PDFs: how many are still on their way, and what is up. */
class Act {
  #open: number;
  readonly #up: Up[] = [];
  readonly #done: (up: readonly Up[]) => void;

  constructor(count: number, done: (up: readonly Up[]) => void) {
    this.#open = count;
    this.#done = done;
  }

  /** One upload ended: up with its object, or failed or cancelled without one. */
  ended(up?: Up): void {
    if (up) this.#up.push(up);
    this.#open -= 1;
    if (this.#open === 0) this.#done(this.#up);
  }
}

/**
 * Refusals that the same file meets again however often it is tried: of its upload, and of its
 * placing (a board full of files, an upload it may not place, one staged for another use).
 */
const FINAL = new Set([
  'media.too_large', 'media.size_required', 'media.content_required', 'media.type_mismatch', 'media.file_name_too_long', 'media.file_name_invalid', 'media.infected', 'media.too_large_to_scan',
  'whiteboards.media_full', 'whiteboards.media_not_found', 'media.usage_mismatch',
]);

/** Refusals whose server sentence speaks to a developer: the placeholder's own words instead. */
const OWN_WORDS: Readonly<Record<string, string>> = {
  'media.size_required': 'app.whiteboards.upload_empty',
  'media.content_required': 'app.whiteboards.upload_empty',
  'media.type_mismatch': 'app.whiteboards.upload_type_mismatch',
  'media.size_mismatch': 'app.whiteboards.upload_changed',
};

/** A failure's reason on its placeholder, without the reference a support thread needs, and whether it can pass. */
function reasonOf(error: unknown): { text: string; isFinal: boolean } {
  const named = error as { detailCode?: string; code?: string } | undefined;
  // The specific code, or the category where it already names one (`media.…`).
  const code = named?.detailCode ?? (named?.code?.includes('.') ? named.code : undefined);
  const own = code ? OWN_WORDS[code] : undefined;
  const isFinal = !!code && FINAL.has(code);
  if (own) return { text: t(own, (error as { params?: Record<string, string> }).params ?? {}), isFinal };
  const rendered = renderProblem(error as never, messages);
  return { text: rendered.sentence ?? rendered.message, isFinal };
}

/** The middle of a placeholder's box: where its file stands again when it is tried again. */
const centreOf = (box: { x: number; y: number; width: number; height: number }): Point => ({ x: box.x + box.width / 2, y: box.y + box.height / 2 });

export class Uploads {
  /** Every placeholder on the board now, in the order they were put. */
  placeholders = $state<Placeholder[]>([]);
  /** The PDF whose small menu is open; the others wait their turn. */
  asking = $state.raw<PdfAsked | undefined>(undefined);

  readonly #host: UploadHost;
  readonly #aborts = new Map<string, AbortController>();
  readonly #retries = new Map<string, () => void>();
  /** How a placeholder's upload tells its act it ended, when it is cancelled. */
  readonly #ends = new Map<string, () => void>();
  readonly #pdfs: Waiting[] = [];
  /** What the acts under way will put, held against the board's room so two acts cannot both take it. */
  #held = { objects: 0, files: 0 };
  #isGone = false;

  constructor(host: UploadHost) {
    this.#host = host;
  }

  /**
   * Files put in one act at a board point: their boxes as a grid centred there, in the order given
   * (§8.1). `client` is where a PDF's small menu opens. An act the board has no room for stages nothing.
   */
  async putFiles(files: readonly File[], at: Point, client: Point): Promise<void> {
    const limit = this.#host.fileLimit();
    const refusal = (file: File) => (file.size === 0 ? t('app.whiteboards.upload_empty') : limit !== undefined && file.size > limit ? t('app.media.too_large', { limit_bytes: formatFileSize(limit, messages.locale, (code, params) => messages.t(code, params)) }) : undefined);
    const going = files.filter((file) => !refusal(file)).length;
    if (files.length === 0 || !this.#admits(going, going)) return;
    const others = files.filter((file) => kindOfFile(file.type) !== 'pdf' && !refusal(file)).length;
    const held = this.#hold(others, others);
    const sizes = await fewAtATime(files, SIZES_AT_ONCE, async (file) => (kindOfFile(file.type) === 'picture' && !refusal(file) ? pictureBox(await naturalSize(file)) : { ...DEFAULT_SIZE.FILE }));
    if (this.#isGone) return;
    const centres = this.#host.lay(sizes, at);
    const pdfs: Promise<void>[] = [];
    const act = new Act(others, (up) => void this.#finish(up, held));
    if (others === 0) held();
    files.forEach((file, i) => {
      const centre = centres[i]!;
      const size = sizes[i]!;
      const refused = refusal(file);
      if (refused) this.#refused(file, centre, size, refused);
      else if (kindOfFile(file.type) === 'pdf') pdfs.push(this.#askPdf(file, centre, client));
      else void this.#upload(file, centre, size, act);
    });
    await Promise.all(pdfs);
  }

  /** Cancels an upload or a PDF's pages: what was sent is left to the reconciliation (§8.4). */
  cancel(id: string): void {
    this.#aborts.get(id)?.abort();
    this.#ends.get(id)?.();
    this.#forget(id);
  }

  /** A failed upload tried again at its place. */
  retry(id: string): void {
    const again = this.#retries.get(id);
    this.#forget(id);
    again?.();
  }

  /** A failed upload taken off the board. */
  remove(id: string): void {
    this.#forget(id);
  }

  /** The board is left: every upload under way stops, and nothing more is placed or put. */
  leave(): void {
    this.#isGone = true;
    for (const controller of this.#aborts.values()) controller.abort();
    for (const end of this.#ends.values()) end();
    for (const waiting of this.#pdfs.splice(0)) void waiting.doc.destroy();
    this.#aborts.clear();
    this.#retries.clear();
    this.#ends.clear();
    this.placeholders = [];
    this.asking = undefined;
  }

  /** The open PDF's small menu chose: its card, its pages (the first 50 of a longer one), or nothing. */
  choosePdf(how: 'card' | 'pages' | 'none'): void {
    const waiting = this.#pdfs.shift();
    this.asking = undefined;
    if (waiting) {
      const pages = Math.min(waiting.doc.numPages, PDF_PAGES_MOST);
      if (how === 'card') {
        void waiting.doc.destroy();
        if (this.#admits(1, 1)) void this.#upload(waiting.file, waiting.centre, { ...DEFAULT_SIZE.FILE });
      } else if (how === 'pages' && this.#admits(2 * pages, pages)) void this.#putPages(waiting);
      else {
        void waiting.doc.destroy();
        // The menu closed without a choice: what the act leaves out is said, never dropped in silence (W-8).
        if (how === 'none') toast.show({ text: t('app.whiteboards.pdf_left_out', { name: waiting.file.name }), tone: 'info' });
      }
    }
    this.#askNext();
  }

  /** Whether the board has room for an act beside the acts under way; where not, says so. */
  #admits(objects: number, files: number): boolean {
    const room = this.#host.room();
    const short = shortOf(room, { objects: objects + this.#held.objects, files: files + this.#held.files });
    if (short) this.#host.refuse(short === 'objects' ? t('whiteboards.too_many_elements', { maximum: room.mostObjects }) : t('whiteboards.media_full', { maximum: room.mostFiles }));
    return !short;
  }

  /** Holds room for an act under way; answers how it is given back, once. */
  #hold(objects: number, files: number): () => void {
    this.#held = { objects: this.#held.objects + objects, files: this.#held.files + files };
    let isGiven = false;
    return () => {
      if (isGiven) return;
      isGiven = true;
      this.#held = { objects: this.#held.objects - objects, files: this.#held.files - files };
    };
  }

  /** A placeholder says why its file failed, and offers *Try again* only where trying again can pass. */
  #failed(placeholder: Placeholder, error: unknown, again: () => void): void {
    const reason = reasonOf(error);
    placeholder.problem = reason.text;
    placeholder.canRetry = !reason.isFinal;
    if (reason.isFinal) this.#retries.delete(placeholder.id);
    else this.#retries.set(placeholder.id, again);
  }

  /** A file refused before a byte leaves: its placeholder says why, with *Remove* alone. */
  #refused(file: File, centre: Point, size: { width: number; height: number }, reason: string): void {
    const placeholder = this.#placeholder(file.name, centre, size);
    placeholder.problem = reason;
    placeholder.canRetry = false;
  }

  #forget(id: string): void {
    this.#aborts.delete(id);
    this.#retries.delete(id);
    this.#ends.delete(id);
    this.placeholders = this.placeholders.filter((each) => each.id !== id);
  }

  #stands(id: string): boolean {
    return !this.#isGone && this.placeholders.some((p) => p.id === id);
  }

  #placeholder(name: string, centre: Point, size: { width: number; height: number }, isPages = false): Placeholder {
    const placeholder: Placeholder = {
      id: elementId(), name, x: Math.round(centre.x - size.width / 2), y: Math.round(centre.y - size.height / 2), width: size.width, height: size.height,
      sent: 0, total: 0, isPages, problem: undefined, canRetry: true,
    };
    this.placeholders = [...this.placeholders, placeholder];
    // The state's own proxy, so progress written to it is drawn.
    return this.placeholders.at(-1)!;
  }

  /**
   * What one act brought up: placed one after the other where it still fits, then put in one step
   * and said. A file cancelled before its placing is left out; one whose placing fails says why.
   */
  async #finish(all: readonly Up[], held: () => void): Promise<void> {
    held();
    // A placeholder taken away while its act waited (Cancel on a finished file) places nothing.
    const up = all.filter((each) => this.#stands(each.placeholderId));
    if (up.length === 0) return;
    if (!this.#admits(up.length, up.length)) {
      for (const each of up) this.#forget(each.placeholderId);
      return;
    }
    const giveBack = this.#hold(up.length, up.length);
    const placed: Up[] = [];
    try {
      for (const each of up) {
        if (!this.#stands(each.placeholderId)) continue;
        try {
          await this.#host.place(each.element.media_id);
        } catch (error) {
          const placeholder = this.placeholders.find((p) => p.id === each.placeholderId);
          if (placeholder) this.#failed(placeholder, error, () => this.#placeAgain(each, placeholder));
          continue;
        }
        // Cancelled while it was placed: the placement stands, the object is not put.
        if (this.#stands(each.placeholderId)) placed.push(each);
      }
    } finally {
      giveBack();
    }
    if (this.#isGone) return;
    for (const each of placed) this.#forget(each.placeholderId);
    if (placed.length === 0) return;
    this.#host.put(
      placed.map((each) => each.element),
      placed.length === 1 ? t('app.whiteboards.file_put', { name: placed[0]!.name }) : t('app.whiteboards.files_put', { count: placed.length }),
    );
  }

  /** A file up whose placing failed, placed again as it is, under a placeholder at its place, and put alone. */
  #placeAgain(up: Up, at: Placeholder): void {
    const placeholder = this.#placeholder(up.name, centreOf(at), at);
    placeholder.sent = 1;
    placeholder.total = 1;
    void this.#finish([{ ...up, placeholderId: placeholder.id }], () => {});
  }

  /**
   * One file up: a picture as itself, anything else as its card (by the type the server judged),
   * handed to its act, or put alone where it has none (tried again, a PDF as its card).
   */
  async #upload(file: File, centre: Point, size: { width: number; height: number }, act?: Act): Promise<void> {
    const held = act ? undefined : this.#hold(1, 1);
    const into = act ?? new Act(1, (up) => void this.#finish(up, held!));
    const placeholder = this.#placeholder(file.name, centre, size);
    placeholder.total = file.size;
    const controller = new AbortController();
    const key = crypto.randomUUID();
    let isEnded = false;
    const end = (up?: Up) => {
      if (isEnded) return;
      isEnded = true;
      into.ended(up);
    };
    const again = () => { if (this.#admits(1, 1)) void this.#upload(file, centre, size); };
    this.#aborts.set(placeholder.id, controller);
    this.#ends.set(placeholder.id, () => end());
    this.#retries.set(placeholder.id, again);
    try {
      const object = await media.upload(file, 'ATTACHMENT', {
        idempotencyKey: key,
        signal: controller.signal,
        invalidates: [],
        onProgress: (sent, total) => { placeholder.sent = sent; placeholder.total = total; },
      });
      if (controller.signal.aborted || !this.#aborts.has(placeholder.id)) return;
      const isPicture = PICTURE_TYPES.has(object.content_type ?? '');
      const box = isPicture ? size : DEFAULT_SIZE.FILE;
      // The placeholder stands, all sent, until its act is placed and put.
      placeholder.sent = placeholder.total;
      this.#aborts.delete(placeholder.id);
      this.#retries.delete(placeholder.id);
      end({
        placeholderId: placeholder.id,
        element: { id: elementId(), kind: isPicture ? 'IMAGE' : 'FILE', x: Math.round(centre.x - box.width / 2), y: Math.round(centre.y - box.height / 2), width: box.width, height: box.height, media_id: object.id },
        name: file.name,
      });
    } catch (error) {
      if (controller.signal.aborted || !this.#aborts.has(placeholder.id)) return;
      this.#failed(placeholder, error, again);
      end();
    }
  }

  /** A PDF read from the file itself for its pages' count, then asked about (§8.4); one that cannot be read is its card. */
  async #askPdf(file: File, centre: Point, client: Point): Promise<void> {
    let doc: PDFDocumentProxy;
    try {
      doc = await openPdf(await file.arrayBuffer());
    } catch {
      if (this.#isGone) return;
      if (this.#admits(1, 1)) void this.#upload(file, centre, { ...DEFAULT_SIZE.FILE });
      return;
    }
    if (this.#isGone) { void doc.destroy(); return; }
    this.#pdfs.push({ file, doc, centre, client });
    if (!this.asking) this.#askNext();
  }

  #askNext(): void {
    const next = this.#pdfs[0];
    this.asking = next ? { name: next.file.name, pages: next.doc.numPages, client: next.client } : undefined;
  }

  /**
   * A PDF's pages, one after the other on one canvas at 1,200 pixels and a ratio of 1, each a JPEG
   * uploaded while the next is drawn (two at most at once, `uploadPages`); every page placed and put
   * in one step once all are up, each in a frame in a row from the PDF's place (§8.4). A page that
   * fails to go up stops the act with its own reason, and *Try again* runs the whole act again; a
   * placing that fails keeps the pages, and *Try again* places those not yet placed.
   */
  async #putPages(waiting: Waiting): Promise<void> {
    const { file, doc } = waiting;
    const count = Math.min(doc.numPages, PDF_PAGES_MOST);
    const held = this.#hold(2 * count, count);
    const placeholder = this.#placeholder(file.name, waiting.centre, { ...DEFAULT_SIZE.FILE }, true);
    placeholder.total = count;
    const controller = new AbortController();
    this.#aborts.set(placeholder.id, controller);
    const canvas = document.createElement('canvas');
    const failed = (error: unknown) => {
      if (controller.signal.aborted || !this.#stands(placeholder.id)) return;
      this.#failed(placeholder, error, () => void this.#pagesAgain(file, waiting));
    };
    try {
      const drawn = await uploadPages(
        count,
        async (n) => {
          await drawPage(doc, n, canvas, PDF_PAGE_WIDTH, { ratio: 1, isFreed: true });
          const size = { width: canvas.width, height: canvas.height };
          const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/jpeg', 0.85));
          if (!blob) throw new Error('whiteboard: a page could not be drawn');
          return { ...size, file: new File([blob], pageFileName(file.name, n, (page) => t('app.whiteboards.pdf_page', { n: String(page) })), { type: 'image/jpeg' }) };
        },
        (page, _n, signal) => media.upload(page.file, 'ATTACHMENT', { idempotencyKey: crypto.randomUUID(), signal, invalidates: [] }).then((object) => object.id),
        controller.signal,
        () => { placeholder.sent += 1; },
      );
      if ('cancelled' in drawn || !this.#stands(placeholder.id)) return;
      if ('failed' in drawn) { failed(drawn.failed); return; }
      held();
      await this.#placePages(placeholder, drawn.done, new Placing(drawn.done.map((page) => page.mediaId)), controller);
    } catch (error) {
      failed(error);
    } finally {
      held();
      canvas.width = 0;
      canvas.height = 0;
      void doc.destroy();
    }
  }

  /**
   * A PDF's pages up, placed where the act still fits as it is about to be put, then put as a row
   * from the placeholder's place. A placing that fails says why, and *Try again* places the pages
   * not yet placed under a placeholder at the same place.
   */
  async #placePages(placeholder: Placeholder, pages: readonly PageUp[], placing: Placing, controller: AbortController): Promise<void> {
    const count = pages.length;
    // The pages placed before a failure are counted in the board's files already.
    if (!this.#admits(2 * count, count - placing.placed)) { this.#forget(placeholder.id); return; }
    const giveBack = this.#hold(2 * count, count - placing.placed);
    const placed = await placing.run((id) => this.#host.place(id), controller.signal).finally(giveBack);
    if ('cancelled' in placed || !this.#stands(placeholder.id)) return;
    if ('failed' in placed) {
      this.#failed(placeholder, placed.failed, () => {
        const again = this.#placeholder(placeholder.name, centreOf(placeholder), placeholder, true);
        again.sent = count;
        again.total = count;
        const stop = new AbortController();
        this.#aborts.set(again.id, stop);
        void this.#placePages(again, pages, placing, stop);
      });
      return;
    }
    this.#forget(placeholder.id);
    const topLeft = { x: placeholder.x, y: placeholder.y };
    this.#host.put(pagesRow(pages, topLeft, (n) => t('app.whiteboards.pdf_page', { n: String(n) }), () => elementId()), t('app.whiteboards.pdf_pages_put', { count: String(pages.length) }));
  }

  /** A PDF's pages tried again: read once more and run as pages, without asking again. */
  async #pagesAgain(file: File, waiting: Waiting): Promise<void> {
    let doc: PDFDocumentProxy;
    try {
      doc = await openPdf(await file.arrayBuffer());
    } catch {
      if (this.#admits(1, 1)) void this.#upload(file, waiting.centre, { ...DEFAULT_SIZE.FILE });
      return;
    }
    const count = Math.min(doc.numPages, PDF_PAGES_MOST);
    if (this.#isGone || !this.#admits(2 * count, count)) { void doc.destroy(); return; }
    await this.#putPages({ ...waiting, doc });
  }
}
