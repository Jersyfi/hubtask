// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A picture's pixels, small: what `contrastOf` and the board's plate judge. The picture is drawn
 * into a canvas no longer than `SIDE` on its long edge - an average needs no more - and read back
 * as RGBA. Nothing where the browser cannot decode the file or read the canvas back.
 */

const SIDE = 64;

/** The bytes as something a canvas draws, with their size; undefined where nothing decodes them. */
type Drawable = { source: CanvasImageSource; width: number; height: number; done: () => void };

/**
 * Chromium's `createImageBitmap` refuses an SVG's bytes; an image element loaded from an object
 * address of the same bytes draws them, and the page's own bytes never taint the canvas (FP-3).
 */
async function drawableOf(blob: Blob): Promise<Drawable | undefined> {
  try {
    const bitmap = await createImageBitmap(blob);
    return { source: bitmap, width: bitmap.width, height: bitmap.height, done: () => bitmap.close() };
  } catch {
    const url = URL.createObjectURL(blob);
    try {
      const image = new Image();
      await new Promise<void>((resolve, reject) => {
        image.onload = () => resolve();
        image.onerror = () => reject(new Error('picture'));
        image.src = url;
      });
      return { source: image, width: image.naturalWidth, height: image.naturalHeight, done: () => URL.revokeObjectURL(url) };
    } catch {
      URL.revokeObjectURL(url);
      return undefined;
    }
  }
}

export async function pixelsOf(blob: Blob): Promise<Uint8ClampedArray | undefined> {
  const drawable = await drawableOf(blob);
  if (!drawable) return undefined;
  try {
    const scale = Math.min(1, SIDE / Math.max(drawable.width, drawable.height, 1));
    const width = Math.max(1, Math.round(drawable.width * scale));
    const height = Math.max(1, Math.round(drawable.height * scale));
    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const context = canvas.getContext('2d');
    if (!context) return undefined;
    context.drawImage(drawable.source, 0, 0, width, height);
    return context.getImageData(0, 0, width, height).data;
  } catch {
    return undefined;
  } finally {
    drawable.done();
  }
}
