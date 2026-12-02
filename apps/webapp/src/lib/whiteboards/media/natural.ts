// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A picture's natural size, read from the file before it uploads (`specification-client.md` §8.3):
 * the bitmap's width and height, an SVG's through an image on a `blob:` address of the file. Undefined
 * where neither gives one; the box is then 320 × 200 (`pictureBox`).
 */
export async function naturalSize(file: File): Promise<{ width: number; height: number } | undefined> {
  if (file.type === 'image/svg+xml') return svgSize(file);
  try {
    const bitmap = await createImageBitmap(file);
    const size = { width: bitmap.width, height: bitmap.height };
    bitmap.close();
    return size;
  } catch {
    return undefined;
  }
}

function svgSize(file: File): Promise<{ width: number; height: number } | undefined> {
  const address = URL.createObjectURL(file);
  return new Promise((done) => {
    const image = new Image();
    const end = (size: { width: number; height: number } | undefined) => { URL.revokeObjectURL(address); done(size); };
    image.onload = () => end(image.naturalWidth > 0 && image.naturalHeight > 0 ? { width: image.naturalWidth, height: image.naturalHeight } : undefined);
    image.onerror = () => end(undefined);
    image.src = address;
  });
}
