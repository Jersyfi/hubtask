// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Where dropped, pasted and chosen files land and how large (`specification-client.md` §8.1–§8.4):
 * pure, so the rules are tested without a browser.
 */

import { DEFAULT_SIZE, type Element, type Point } from '@hubtask/whiteboard';

/** The file types drawn as themselves (§8.2); every other file is its card, a HEIC photo included. */
export const PICTURE_TYPES: ReadonlySet<string> = new Set(['image/png', 'image/jpeg', 'image/gif', 'image/webp', 'image/svg+xml']);

export type FileKind = 'picture' | 'pdf' | 'file';

/** What a file becomes by its type: a picture, a PDF (which asks how), or a card. */
export function kindOfFile(type: string): FileKind {
  if (PICTURE_TYPES.has(type)) return 'picture';
  return type === 'application/pdf' ? 'pdf' : 'file';
}

/** A picture's longer side at most, and its least side (§8.3). */
export const PICTURE_LONGEST = 480;
export const PICTURE_LEAST = 48;

/**
 * A picture's box from its natural size: the proportion kept, its longer side `min(480, natural)`,
 * each side at least 48. Without a natural size (an SVG that gives none) 320 × 200.
 */
export function pictureBox(natural: { width: number; height: number } | undefined): { width: number; height: number } {
  if (!natural || !(natural.width > 0) || !(natural.height > 0)) return { ...DEFAULT_SIZE.IMAGE };
  const longer = Math.max(natural.width, natural.height);
  const scale = Math.min(PICTURE_LONGEST, longer) / longer;
  return {
    width: Math.max(PICTURE_LEAST, Math.round(natural.width * scale)),
    height: Math.max(PICTURE_LEAST, Math.round(natural.height * scale)),
  };
}

/** The gap between things one act puts (§8.1). */
export const GRID_GAP = 24;

/**
 * Several boxes put in one act, as a grid centred at the point: `ceil(√n)` columns in the order
 * given, each column as wide as its widest box and each row as tall as its tallest, 24 apart.
 * Answers each box's centre.
 */
export function gridOf(sizes: readonly { width: number; height: number }[], at: Point): Point[] {
  const n = sizes.length;
  if (n === 0) return [];
  const cols = Math.ceil(Math.sqrt(n));
  const rows = Math.ceil(n / cols);
  const widths = Array.from({ length: cols }, (_, c) => Math.max(0, ...sizes.filter((_, i) => i % cols === c).map((s) => s.width)));
  const heights = Array.from({ length: rows }, (_, r) => Math.max(0, ...sizes.slice(r * cols, r * cols + cols).map((s) => s.height)));
  const total = (list: number[]) => list.reduce((sum, v) => sum + v, 0) + GRID_GAP * (list.length - 1);
  const left = at.x - total(widths) / 2;
  const top = at.y - total(heights) / 2;
  const startOf = (list: number[], i: number) => list.slice(0, i).reduce((sum, v) => sum + v + GRID_GAP, 0);
  return sizes.map((_, i) => {
    const c = i % cols;
    const r = Math.floor(i / cols);
    return { x: Math.round(left + startOf(widths, c) + widths[c]! / 2), y: Math.round(top + startOf(heights, r) + heights[r]! / 2) };
  });
}

/**
 * What a board has room for: objects and files left, and its limits as the board says them. Infinity
 * where a limit is not known; the server then decides.
 */
export interface Room {
  readonly objects: number;
  readonly files: number;
  readonly mostObjects: string;
  readonly mostFiles: string;
}

/** Which of the board's limits an act would pass - its objects first - or none. */
export function shortOf(room: Room, need: { objects: number; files: number }): 'objects' | 'files' | undefined {
  if (need.objects > room.objects) return 'objects';
  if (need.files > room.files) return 'files';
  return undefined;
}

/** How many of a PDF's pages are put as pages at most (§8.4). */
export const PDF_PAGES_MOST = 50;
/** The width a PDF's page is drawn at, in pixels, at a device ratio of 1 (§8.4). */
export const PDF_PAGE_WIDTH = 1200;
/** A page's frame stands this far round its picture, and the frames this far apart (§8.4). */
export const PAGE_FRAME_PAD = 24;
export const PAGE_FRAME_GAP = 40;

/**
 * A PDF's pages as one frame each, in a row from the point (its first frame's top left), each frame
 * the picture's box and 24 round it, named by `name`, the picture inside. Frames come first, so
 * each lies under its picture (§3.3).
 */
export function pagesRow(
  pages: readonly { mediaId: string; width: number; height: number }[], at: Point, name: (n: number) => string, newId: () => string,
): Element[] {
  const frames: Element[] = [];
  const pictures: Element[] = [];
  let x = Math.round(at.x);
  const y = Math.round(at.y);
  pages.forEach((page, i) => {
    const box = pictureBox(page);
    frames.push({ id: newId(), kind: 'FRAME', x, y, width: box.width + 2 * PAGE_FRAME_PAD, height: box.height + 2 * PAGE_FRAME_PAD, text: name(i + 1) });
    pictures.push({ id: newId(), kind: 'IMAGE', x: x + PAGE_FRAME_PAD, y: y + PAGE_FRAME_PAD, width: box.width, height: box.height, media_id: page.mediaId });
    x += box.width + 2 * PAGE_FRAME_PAD + PAGE_FRAME_GAP;
  });
  return [...frames, ...pictures];
}

/** A page's file name: the PDF's name without its ending, a dash and the page's number (§8.4). */
export function pageFileName(pdfName: string, n: number): string {
  const base = pdfName.replace(/\.pdf$/iu, '') || 'page';
  return `${base} – ${n}.jpg`;
}

/** The lines of a plain-text paste, each a note (§8.2): empty lines are none. */
export function linesOf(plain: string, most: number): string[] {
  const lines: string[] = [];
  for (const line of plain.split(/\r?\n/u)) {
    if (line.trim() === '') continue;
    lines.push(line.trim());
    if (lines.length > most) break;
  }
  return lines;
}
