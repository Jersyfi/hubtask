// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A PDF's first page as a picture and its page count, for a card that cannot hold a canvas - a
 * file on a whiteboard is an SVG `<image>` (F-4). Drawn once per object and kept as a `blob:` URL,
 * which the interface's policy admits for images.
 */

import { engine } from '../data/engine.ts';
import { media } from '../data/media.svelte.ts';
import { transferTimeoutFor } from '../data/media.ts';
import { drawPage, openPdf } from './pdf.ts';

/** The page as a `blob:` address to draw, its bytes for a file that carries it (an export), and the page count. */
export interface FirstPage { readonly url: string; readonly picture: Blob; readonly pages: number }

/** PDFs past this size keep their mark only: a card is not worth a large download. */
export const PREVIEWED_PDF = 15 * 1024 * 1024;

const drawn = new Map<string, Promise<FirstPage | undefined>>();

/** The pages that could not be read: the screen does not ask again, an export does. */
const failed = new Set<string>();

/**
 * The first page, drawn once and kept; none for a PDF past `PREVIEWED_PDF` or where it could not be
 * read. With `isRetry` a page that could not be read before is read again: an export never
 * answers an earlier failure (`specification-client.md` §9.2).
 */
export function firstPageOf(mediaId: string, size: number, width = 240, isRetry = false): Promise<FirstPage | undefined> {
  if (size > PREVIEWED_PDF) return Promise.resolve(undefined);
  if (isRetry && failed.has(mediaId)) drawn.delete(mediaId);
  let held = drawn.get(mediaId);
  if (!held) {
    failed.delete(mediaId);
    held = draw(mediaId, size, width).catch(() => undefined).then((page) => {
      if (!page) failed.add(mediaId);
      return page;
    });
    drawn.set(mediaId, held);
  }
  return held;
}

async function draw(mediaId: string, size: number, width: number): Promise<FirstPage | undefined> {
  const url = await media.downloadUrl(mediaId, Date.now());
  if (!url) return undefined;
  const bytes = await engine.receive({ url, timeoutMs: transferTimeoutFor(size) });
  const document = await openPdf(await bytes.arrayBuffer());
  try {
    const canvas = globalThis.document.createElement('canvas');
    await drawPage(document, 1, canvas, width);
    const picture = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/png'));
    return picture ? { url: URL.createObjectURL(picture), picture, pages: document.numPages } : undefined;
  } finally {
    void document.destroy();
  }
}
