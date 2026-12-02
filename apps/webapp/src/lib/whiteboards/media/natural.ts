// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A picture's natural size, read from the file before it uploads (`specification-client.md` §8.3):
 * through an image on a `blob:` address of the file, whose size is known once its head is read -
 * the browser decodes its pixels only to draw it, which nothing here does. Undefined where it gives
 * none; the box is then 320 × 200 (`pictureBox`).
 */
export function naturalSize(file: File): Promise<{ width: number; height: number } | undefined> {
  const address = URL.createObjectURL(file);
  return new Promise((done) => {
    const image = new Image();
    const end = (size: { width: number; height: number } | undefined) => { URL.revokeObjectURL(address); done(size); };
    image.onload = () => end(image.naturalWidth > 0 && image.naturalHeight > 0 ? { width: image.naturalWidth, height: image.naturalHeight } : undefined);
    image.onerror = () => end(undefined);
    image.src = address;
  });
}

/** How many pictures' sizes are read at once: a phone's thirty photos are not opened together. */
export const SIZES_AT_ONCE = 4;

/** `read` over `items`, at most `most` at a time, the answers in the items' order. */
export async function fewAtATime<T, R>(items: readonly T[], most: number, read: (item: T) => Promise<R>): Promise<R[]> {
  const answers: R[] = new Array(items.length);
  let next = 0;
  const worker = async () => {
    while (next < items.length) {
      const i = next;
      next += 1;
      answers[i] = await read(items[i]!);
    }
  };
  await Promise.all(Array.from({ length: Math.min(most, items.length) }, worker));
  return answers;
}
