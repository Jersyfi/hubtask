// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The pictures of an export as their own bytes (`specification-client.md` §9.2): read
 * through the door the board reads them by and kept in their own encoding as `data:` addresses,
 * so a file stands on its own wherever it is opened and the canvas a PNG or PDF is drawn on is
 * never tainted. What cannot be read is answered by name, never dropped silently (W-8).
 */

import { TransportError } from '@hubtask/sync-engine';
import type { Element } from '@hubtask/whiteboard';

import { engine } from '../../data/engine.ts';
import { media } from '../../data/media.svelte.ts';
import { transferTimeoutFor } from '../../data/media.ts';
import { PREVIEWED_PDF, firstPageOf } from '../../files/firstPage.ts';
import { viewOf } from '../../files/viewing.ts';
import { pixelsOf } from '../../workspace/pixels.ts';
import { SEE_THROUGH_TYPES, sampleOf, type Sample } from '../media/plate.ts';

export interface Pictures {
  /** A picture's bytes by its upload. */
  hrefs: ReadonlyMap<string, string>;
  /** A PDF card's first page by its upload. */
  pages: ReadonlyMap<string, string>;
  /** The bytes themselves, for a file that carries them (the package), typed as their upload says. */
  blobs: ReadonlyMap<string, Blob>;
  /** The pictures that could not be read, by upload. */
  unread: readonly string[];
  /** The file cards drawn without a first page the screen would draw or whose record could not be read, by upload. */
  pagesUnread: readonly string[];
  /** Whether a read failed where the network stood: the storage did not let this page read it. */
  isRefusedByStorage: boolean;
  /** The samples a plate is decided by, read from the bytes here where the page had none (FC-13). */
  samples: ReadonlyMap<string, Sample>;
}

/** As many reads at once as the board's own placing runs. */
export const AT_ONCE = 4;

function dataUrlOf(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.onerror = () => reject(reader.error ?? new Error('read'));
    reader.readAsDataURL(blob);
  });
}

async function eachAtOnce<T>(items: readonly T[], each: (item: T) => Promise<void>): Promise<void> {
  let next = 0;
  await Promise.all(Array.from({ length: Math.min(AT_ONCE, items.length) }, async () => {
    while (next < items.length) await each(items[next++] as T);
  }));
}

/**
 * Reads the bytes of the pictures the objects draw and of each PDF card's first page; `withFiles`
 * reads every file's bytes instead of the first pages, which the package does not draw. A
 * see-through picture `isSampled` does not know is sampled from the bytes read here.
 */
export async function pictureBytes(elements: readonly Element[], { withFiles = false, isSampled }: { withFiles?: boolean; isSampled?: (id: string) => boolean } = {}): Promise<Pictures> {
  const hrefs = new Map<string, string>();
  const pages = new Map<string, string>();
  const blobs = new Map<string, Blob>();
  const samples = new Map<string, Sample>();
  const unread: string[] = [];
  const pagesUnread: string[] = [];
  let isRefusedByStorage = false;
  const pictures = new Set(elements.flatMap((e) => (e.kind === 'IMAGE' && e.media_id ? [e.media_id] : [])));
  const files = new Set(elements.flatMap((e) => (e.kind === 'FILE' && e.media_id ? [e.media_id] : [])));
  media.resolve([...files]);
  const read = async (id: string) => {
    try {
      const url = await media.downloadUrl(id, Date.now());
      if (!url) throw new Error('unavailable');
      const received = await engine.receive({ url, timeoutMs: transferTimeoutFor(media.recordOf(id)?.size ?? 0) });
      // The upload's own type: a storage may answer a generic one, and a `data:` address carries the type.
      const type = media.recordOf(id)?.content_type;
      const blob = type && type !== received.type ? new Blob([received], { type }) : received;
      blobs.set(id, blob);
      if (pictures.has(id)) hrefs.set(id, await dataUrlOf(blob));
      if (!withFiles && pictures.has(id) && type && SEE_THROUGH_TYPES.has(type) && !isSampled?.(id)) {
        const pixels = await pixelsOf(blob);
        const sample = pixels ? sampleOf(pixels) : undefined;
        if (sample) samples.set(id, sample);
      }
    } catch (error) {
      unread.push(id);
      // A read that never reached an answer while the device is online is the storage's refusal
      // to let this page read it (`specification-client.md` §1, the cause it names).
      if (error instanceof TransportError && error.kind === 'offline' && navigator.onLine) isRefusedByStorage = true;
    }
  };
  await eachAtOnce([...pictures, ...(withFiles ? [...files].filter((id) => !pictures.has(id)) : [])], read);
  if (withFiles) return { hrefs, pages, blobs, unread, pagesUnread, isRefusedByStorage, samples };
  await eachAtOnce([...files], async (id) => {
    const record = media.recordOf(id) ?? (await media.downloadOf(id, Date.now()).then(() => media.recordOf(id)).catch(() => undefined));
    // A file whose record cannot be read, and a page the screen would draw and the export cannot,
    // are named, as a picture is (§9.2).
    if (!record) {
      pagesUnread.push(id);
      return;
    }
    if (viewOf(record) !== 'pdf' || record.size > PREVIEWED_PDF) return;
    const page = await firstPageOf(record.id, record.size, undefined, true);
    if (page) pages.set(id, await dataUrlOf(page.picture));
    else pagesUnread.push(id);
  });
  return { hrefs, pages, blobs, unread, pagesUnread, isRefusedByStorage, samples };
}
