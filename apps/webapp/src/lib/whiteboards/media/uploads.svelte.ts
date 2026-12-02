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
 */

import { DEFAULT_SIZE, elementId, type Element, type Point } from '@hubtask/whiteboard';
import type { PDFDocumentProxy } from 'pdfjs-dist';

import { media } from '../../data/media.svelte.ts';
import { whiteboards } from '../../data/whiteboards.svelte.ts';
import { drawPage, openPdf } from '../../files/pdf.ts';
import { messages, t } from '../../i18n/i18n.svelte.ts';
import { renderProblem } from '../../problem.ts';
import { naturalSize } from './natural.ts';
import { placeAll, uploadPages } from './run.ts';
import { PDF_PAGES_MOST, PDF_PAGE_WIDTH, PICTURE_TYPES, gridOf, kindOfFile, pageFileName, pagesRow, pictureBox } from './place.ts';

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
}

/** A PDF waiting for its small menu: as its card or as its pages (§8.4). */
export interface PdfAsked {
  readonly name: string;
  readonly pages: number;
  readonly client: Point;
}

/** What the board lends the uploads: its id and the one step that puts objects. */
export interface UploadHost {
  readonly boardId: string;
  /** Puts objects in one step, choosing them and saying `said`; they step aside from what they would stand on. */
  put(elements: Element[], said: string): void;
}

interface Waiting {
  readonly file: File;
  readonly doc: PDFDocumentProxy;
  readonly centre: Point;
  readonly client: Point;
}

/** A file up, its object made, and the placeholder that stands for it until the object is put. */
interface Up {
  readonly element: Element;
  readonly name: string;
  readonly placeholderId: string;
}

/** One act's files that are not PDFs: how many are still on their way, and what is up. */
class Act {
  #open: number;
  readonly #up: Up[] = [];
  readonly #put: (up: readonly Up[]) => void;

  constructor(count: number, put: (up: readonly Up[]) => void) {
    this.#open = count;
    this.#put = put;
  }

  /** One upload ended: up with its object, or failed or cancelled without one. */
  ended(up?: Up): void {
    if (up) this.#up.push(up);
    this.#open -= 1;
    if (this.#open === 0 && this.#up.length > 0) this.#put(this.#up);
  }
}

/** A failure's reason on its placeholder: the sentence without the reference a support thread needs. */
function reasonOf(error: unknown): string {
  const rendered = renderProblem(error as never, messages);
  return rendered.sentence ?? rendered.message;
}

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

  constructor(host: UploadHost) {
    this.#host = host;
  }

  /**
   * Files put in one act at a board point: their boxes as a grid centred there, in the order given
   * (§8.1). `client` is where a PDF's small menu opens.
   */
  async putFiles(files: readonly File[], at: Point, client: Point): Promise<void> {
    if (files.length === 0) return;
    const sizes = await Promise.all(files.map(async (file) => (kindOfFile(file.type) === 'picture' ? pictureBox(await naturalSize(file)) : { ...DEFAULT_SIZE.FILE })));
    const centres = gridOf(sizes, at);
    const pdfs: Promise<void>[] = [];
    const act = new Act(files.filter((file) => kindOfFile(file.type) !== 'pdf').length, (up) => this.#putUp(up));
    files.forEach((file, i) => {
      const centre = centres[i]!;
      const size = sizes[i]!;
      if (kindOfFile(file.type) === 'pdf') pdfs.push(this.#askPdf(file, centre, client));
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

  /** The open PDF's small menu chose: its card, its pages (the first 50 of a longer one), or nothing. */
  choosePdf(how: 'card' | 'pages' | 'none'): void {
    const waiting = this.#pdfs.shift();
    this.asking = undefined;
    if (waiting) {
      if (how === 'card') {
        void waiting.doc.destroy();
        void this.#upload(waiting.file, waiting.centre, { ...DEFAULT_SIZE.FILE });
      } else if (how === 'pages') void this.#putPages(waiting);
      else void waiting.doc.destroy();
    }
    this.#askNext();
  }

  #forget(id: string): void {
    this.#aborts.delete(id);
    this.#retries.delete(id);
    this.#ends.delete(id);
    this.placeholders = this.placeholders.filter((each) => each.id !== id);
  }

  #placeholder(name: string, centre: Point, size: { width: number; height: number }, isPages = false): Placeholder {
    const placeholder: Placeholder = {
      id: elementId(), name, x: Math.round(centre.x - size.width / 2), y: Math.round(centre.y - size.height / 2), width: size.width, height: size.height,
      sent: 0, total: 0, isPages, problem: undefined,
    };
    this.placeholders = [...this.placeholders, placeholder];
    // The state's own proxy, so progress written to it is drawn.
    return this.placeholders.at(-1)!;
  }

  /** What one act brought up, put in one step and said. */
  #putUp(all: readonly Up[]): void {
    // A placeholder taken away while its act waited (Cancel on a finished file) puts nothing.
    const up = all.filter((each) => this.placeholders.some((p) => p.id === each.placeholderId));
    for (const each of up) this.#forget(each.placeholderId);
    if (up.length === 0) return;
    this.#host.put(
      up.map((each) => each.element),
      up.length === 1 ? t('app.whiteboards.file_put', { name: up[0]!.name }) : t('app.whiteboards.files_put', { count: up.length }),
    );
  }

  /**
   * One file up: a picture as itself, anything else as its card (by the type the server judged),
   * handed to its act, or put alone where it has none (tried again, a PDF as its card).
   */
  async #upload(file: File, centre: Point, size: { width: number; height: number }, act?: Act): Promise<void> {
    const placeholder = this.#placeholder(file.name, centre, size);
    // Known before a byte leaves, so the bar starts at nothing sent rather than at "not knowable".
    placeholder.total = file.size;
    const controller = new AbortController();
    const key = crypto.randomUUID();
    let isEnded = false;
    const end = (up?: Up) => {
      if (isEnded) return;
      isEnded = true;
      if (act) act.ended(up);
      else if (up) this.#putUp([up]);
    };
    this.#aborts.set(placeholder.id, controller);
    this.#ends.set(placeholder.id, () => end());
    this.#retries.set(placeholder.id, () => void this.#upload(file, centre, size));
    try {
      const object = await media.upload(file, 'ATTACHMENT', {
        idempotencyKey: key,
        signal: controller.signal,
        invalidates: [],
        onProgress: (sent, total) => { placeholder.sent = sent; placeholder.total = total; },
      });
      await whiteboards.placeMedia(this.#host.boardId, object.id);
      if (controller.signal.aborted || !this.#aborts.has(placeholder.id)) return;
      const isPicture = PICTURE_TYPES.has(object.content_type ?? '');
      const box = isPicture ? size : DEFAULT_SIZE.FILE;
      // The placeholder stands, all sent, until its act is put.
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
      placeholder.problem = reasonOf(error);
      end();
    }
  }

  /** A PDF read from the file itself for its pages' count, then asked about (§8.4); one that cannot be read is its card. */
  async #askPdf(file: File, centre: Point, client: Point): Promise<void> {
    let doc: PDFDocumentProxy;
    try {
      doc = await openPdf(await file.arrayBuffer());
    } catch {
      void this.#upload(file, centre, { ...DEFAULT_SIZE.FILE });
      return;
    }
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
   * fails stops the act with its own reason; *Try again* runs the whole act again.
   */
  async #putPages(waiting: Waiting): Promise<void> {
    const { file, doc } = waiting;
    const count = Math.min(doc.numPages, PDF_PAGES_MOST);
    const placeholder = this.#placeholder(file.name, waiting.centre, { ...DEFAULT_SIZE.FILE }, true);
    placeholder.total = count;
    const controller = new AbortController();
    this.#aborts.set(placeholder.id, controller);
    const canvas = document.createElement('canvas');
    const failed = (error: unknown) => {
      if (controller.signal.aborted || !this.#aborts.has(placeholder.id)) return;
      this.#retries.set(placeholder.id, () => void this.#pagesAgain(file, waiting));
      placeholder.problem = reasonOf(error);
    };
    try {
      const drawn = await uploadPages(
        count,
        async (n) => {
          await drawPage(doc, n, canvas, PDF_PAGE_WIDTH, { ratio: 1, isFreed: true });
          const size = { width: canvas.width, height: canvas.height };
          const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/jpeg', 0.85));
          if (!blob) throw new Error('whiteboard: a page could not be drawn');
          return { ...size, file: new File([blob], pageFileName(file.name, n), { type: 'image/jpeg' }) };
        },
        (page, _n, signal) => media.upload(page.file, 'ATTACHMENT', { idempotencyKey: crypto.randomUUID(), signal, invalidates: [] }).then((object) => object.id),
        controller.signal,
        () => { placeholder.sent += 1; },
      );
      if ('cancelled' in drawn) return;
      if ('failed' in drawn) { failed(drawn.failed); return; }
      const pages = drawn.done;
      const placed = await placeAll(pages.map((page) => page.mediaId), (id) => whiteboards.placeMedia(this.#host.boardId, id), controller.signal);
      if ('cancelled' in placed) return;
      if ('failed' in placed) { failed(placed.failed); return; }
      if (!this.#aborts.has(placeholder.id)) return;
      this.#forget(placeholder.id);
      const topLeft = { x: placeholder.x, y: placeholder.y };
      this.#host.put(pagesRow(pages, topLeft, (n) => t('app.whiteboards.pdf_page', { n: String(n) }), () => elementId()), t('app.whiteboards.pdf_pages_put', { count: String(pages.length) }));
    } catch (error) {
      failed(error);
    } finally {
      canvas.width = 0;
      canvas.height = 0;
      void doc.destroy();
    }
  }

  /** A PDF's pages tried again: read once more and run as pages, without asking again. */
  async #pagesAgain(file: File, waiting: Waiting): Promise<void> {
    let doc: PDFDocumentProxy;
    try {
      doc = await openPdf(await file.arrayBuffer());
    } catch {
      void this.#upload(file, waiting.centre, { ...DEFAULT_SIZE.FILE });
      return;
    }
    await this.#putPages({ ...waiting, doc });
  }
}
