// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Where dropped, pasted and chosen files land and how large (`specification-client.md` §8.1–§8.4):
 * pure, so the rules are tested without a browser.
 */

import { DEFAULT_SIZE, type Box, type Element, type Point, type Viewport } from '@hubtask/whiteboard';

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
export function gridOf(sizes: readonly { width: number; height: number }[], at: Point, most = Math.ceil(Math.sqrt(sizes.length))): Point[] {
  const n = sizes.length;
  if (n === 0) return [];
  const cols = Math.max(1, Math.min(most, Math.ceil(Math.sqrt(n))));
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

/** The box round boxes of the given sizes centred at the points. */
function areaOf(sizes: readonly { width: number; height: number }[], centres: readonly Point[]): Box {
  const lefts = centres.map((c, i) => c.x - sizes[i]!.width / 2);
  const tops = centres.map((c, i) => c.y - sizes[i]!.height / 2);
  return {
    left: Math.min(...lefts), top: Math.min(...tops),
    right: Math.max(...centres.map((c, i) => c.x + sizes[i]!.width / 2)), bottom: Math.max(...centres.map((c, i) => c.y + sizes[i]!.height / 2)),
  };
}

/**
 * Where a placeholder stands on the board: centred on its box, at least its least size (`least`,
 * screen pixels) at the zoom - what the next act steps aside from while it uploads.
 */
export function standing(box: { x: number; y: number; width: number; height: number }, least: { width: number; height: number }, zoom: number): Box {
  const width = Math.max(box.width, least.width / zoom);
  const height = Math.max(box.height, least.height / zoom);
  const cx = box.x + box.width / 2;
  const cy = box.y + box.height / 2;
  return { left: cx - width / 2, top: cy - height / 2, right: cx + width / 2, bottom: cy + height / 2 };
}

/** The room's margin round an act the view pans to show, in screen pixels. */
export const SHOW_MARGIN = GRID_GAP;

/**
 * The view panned as little as shows `area` (board units) in the room the islands leave (`room`,
 * stage pixels), at its zoom: undefined where it shows already. Along a side where the area is
 * larger than the room, its start is shown, and the view stays where the start shows.
 */
export function panToShow(area: Box, view: Viewport, room: Box): Viewport | undefined {
  const z = view.zoom;
  const along = (start: number, end: number, from: number, to: number) => {
    const a = start * z;
    const b = end * z;
    if (b - a > to - from - 2 * SHOW_MARGIN) return a >= from && a <= to - SHOW_MARGIN ? 0 : a - (from + SHOW_MARGIN);
    if (a >= from && b <= to) return 0;
    return a < from ? a - (from + SHOW_MARGIN) : b - (to - SHOW_MARGIN);
  };
  const dx = along(area.left - view.x, area.right - view.x, room.left, room.right);
  const dy = along(area.top - view.y, area.bottom - view.y, room.top, room.bottom);
  if (dx === 0 && dy === 0) return undefined;
  return { ...view, x: view.x + dx / z, y: view.y + dy / z };
}

/**
 * The view once an act is put where its placeholders stood (§8.1): panned as little as shows it
 * while any of it is in the room - a PDF's first page past the room's edge - and left alone where
 * the person panned away from it while it uploaded. Undefined where the view stays.
 */
export function viewAfterPut(area: Box, view: Viewport, room: Box): Viewport | undefined {
  const z = view.zoom;
  const isSeen = (area.right - view.x) * z > room.left && (area.left - view.x) * z < room.right && (area.bottom - view.y) * z > room.top && (area.top - view.y) * z < room.bottom;
  return isSeen ? panToShow(area, view, room) : undefined;
}

/**
 * One act's boxes laid out where it lands (`specification-client.md` §8.1), at the board's zoom - a drop
 * never zooms. Each box takes a cell at least a placeholder's least size (`least`, screen pixels)
 * at this zoom, so the placeholders, centred on their boxes, never stand on each other. The grid
 * keeps `ceil(√n)` columns where it fits the room the islands leave (`room`, stage pixels), else
 * the fewer columns that show the most placeholders whole; it steps aside from what it would stand on (`aside`), and the view
 * pans as little as shows it (`panToShow`) only where it does not show as it lands.
 */
export function actLayout(
  sizes: readonly { width: number; height: number }[], at: Point,
  options: { view: Viewport; room: Box; least: { width: number; height: number }; aside: (area: Box) => { dx: number; dy: number } },
): { centres: Point[]; view: Viewport | undefined } {
  const { view, room, least } = options;
  if (sizes.length === 0) return { centres: [], view: undefined };
  const z = view.zoom;
  const cells = sizes.map((s) => ({ width: Math.max(s.width, least.width / z), height: Math.max(s.height, least.height / z) }));
  // The column count that shows the most placeholders whole - as wide as their box, at least the
  // least size and at most the room - once the view shows the act's start; between equals, the one that passes the
  // room's width the least, then the more columns, nearer §8.1's grid.
  const widest = room.right - room.left - 2 * SHOW_MARGIN;
  const inRoom = (c: Point, i: number, v: Viewport) => (c.x - cells[i]!.width / 2 - v.x) * z >= room.left && (c.x - cells[i]!.width / 2 - v.x) * z + Math.min(cells[i]!.width * z, widest) <= room.right
    && (c.y - v.y) * z - least.height / 2 >= room.top && (c.y - v.y) * z + least.height / 2 <= room.bottom;
  let chosen = 1;
  let best = -1;
  let bestPast = Number.POSITIVE_INFINITY;
  for (let cols = Math.ceil(Math.sqrt(sizes.length)); cols >= 1; cols -= 1) {
    const centres = gridOf(cells, at, cols);
    const area = areaOf(cells, centres);
    const shown = panToShow(area, view, room) ?? view;
    const count = centres.filter((c, i) => inRoom(c, i, shown)).length;
    const past = Math.max(0, (area.right - area.left) * z - (room.right - room.left));
    if (count > best || (count === best && past < bestPast)) { best = count; bestPast = past; chosen = cols; }
    if (count === sizes.length) break;
  }
  let centres = gridOf(cells, at, chosen);
  const { dx, dy } = options.aside(areaOf(cells, centres));
  centres = centres.map((c) => ({ x: c.x + dx, y: c.y + dy }));
  return { centres, view: panToShow(areaOf(cells, centres), view, room) };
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

/** A page's file name: the PDF's name without its ending, a dash and the page's number (§8.4); without a name, the page's own. */
export function pageFileName(pdfName: string, n: number, pageName: (n: number) => string): string {
  const base = pdfName.replace(/\.pdf$/iu, '');
  return base ? `${base} – ${n}.jpg` : `${pageName(n)}.jpg`;
}

/** The lines of a plain-text paste, each a note (§8.2): empty lines are none. */
export function linesOf(plain: string, most: number): string[] {
  const lines: string[] = [];
  for (const line of plain.split(/\r\n|\r|\n/u)) {
    if (line.trim() === '') continue;
    lines.push(line.trim());
    if (lines.length > most) break;
  }
  return lines;
}
