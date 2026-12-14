// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The samples the plate is decided by (`specification-client.md` §18.1), one reading for the page:
 * a picture's bytes are read once, after it drew, through the engine as an export reads them, and
 * drawn small into a canvas. An upload's bytes never change, so a sample stays for the page's life.
 * A read that fails leaves the picture without a plate and is not tried again (FC-8).
 */

import { engine } from '../../data/engine.ts';
import { media } from '../../data/media.svelte.ts';
import { transferTimeoutFor } from '../../data/media.ts';
import { pixelsOf } from '../../workspace/pixels.ts';
import { AT_ONCE } from '../export/pictures.ts';
import { SEE_THROUGH_TYPES, sampleOf, type Sample } from './plate.ts';

class PictureSamples {
  #samples = $state<Record<string, Sample>>({});
  /** Every picture whose reading started, read or failed: none is read twice on a page. */
  readonly #started = new Set<string>();
  readonly #waiting: string[] = [];
  #running = 0;
  /** Waiting for the board's pictures to hold no place. */
  #isAsking = false;

  /** A picture's sample, once read; undefined until then and where it cannot be read. */
  sampleOf(mediaId: string | null | undefined): Sample | undefined {
    return mediaId ? this.#samples[mediaId] : undefined;
  }

  /**
   * A picture drew: its reading starts, once per page, behind at most `AT_ONCE` others and only
   * while no picture holds a place to load, so it never delays a picture. A JPEG and anything else
   * without a see-through area are never read.
   */
  drawn(mediaId: string | null | undefined): void {
    if (!mediaId || this.#started.has(mediaId)) return;
    const type = media.recordOf(mediaId)?.content_type;
    if (!type || !SEE_THROUGH_TYPES.has(type)) return;
    this.#started.add(mediaId);
    this.#waiting.push(mediaId);
    this.#next();
  }

  /** Reads only while the board's pictures hold no place, as many as they leave room for. */
  #next(): void {
    if (this.#isAsking || this.#running >= AT_ONCE || this.#waiting.length === 0) return;
    this.#isAsking = true;
    media.whenPicturesIdle((atOnce) => {
      this.#isAsking = false;
      while (this.#running < Math.min(AT_ONCE, atOnce) && this.#waiting.length > 0) {
        const id = this.#waiting.shift() as string;
        this.#running += 1;
        void this.#read(id).finally(() => {
          this.#running -= 1;
          this.#next();
        });
      }
    });
  }

  async #read(mediaId: string): Promise<void> {
    try {
      const url = await media.downloadUrl(mediaId, Date.now());
      if (!url) return;
      const record = media.recordOf(mediaId);
      const received = await engine.receive({ url, timeoutMs: transferTimeoutFor(record?.size ?? 0) });
      // The upload's own type: a storage may answer a generic one, and an SVG is drawn by its type.
      const type = record?.content_type;
      const pixels = await pixelsOf(type && type !== received.type ? new Blob([received], { type }) : received);
      const sample = pixels ? sampleOf(pixels) : undefined;
      if (sample) this.#samples[mediaId] = sample;
    } catch {
      // No answer, a storage that does not let the page read it, the download budget: no plate (FC-8).
    }
  }
}

export const plates = new PictureSamples();
