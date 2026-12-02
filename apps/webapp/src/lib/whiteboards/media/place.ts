// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Where dropped, pasted and chosen files land and how large (`specification-client.md` §8.1–§8.4):
 * pure, so the rules are tested without a browser.
 */

import { DEFAULT_SIZE, MIN_ZOOM, type Box, type Element, type Point, type Viewport } from '@hubtask/whiteboard';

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

/** The room's margin round an act the view moves to show, in screen pixels. */
const SHOW_MARGIN = GRID_GAP;

/**
 * One act's boxes laid out where it lands (§8.1, As E.1 built it): the grid at the point, stepped
 * aside from what it would stand on (`aside`), and the view that shows it whole in the room the
 * islands leave (`room`, stage pixels) - the same view where it shows already, else moved to the
 * act and zoomed out as far as it must be. The grid keeps `ceil(√n)` columns unless its
 * placeholders, at least `least` screen pixels wide, would then not fit beside each other: then as
 * many columns as fit, down to one.
 */
export function actLayout(
  sizes: readonly { width: number; height: number }[], at: Point,
  options: { view: Viewport; room: Box; least: number; aside: (area: Box) => { dx: number; dy: number } },
): { centres: Point[]; view: Viewport | undefined } {
  const { view, room, least } = options;
  if (sizes.length === 0) return { centres: [], view: undefined };
  const roomWidth = Math.max(1, room.right - room.left - 2 * SHOW_MARGIN);
  const roomHeight = Math.max(1, room.bottom - room.top - 2 * SHOW_MARGIN);
  const zoomFor = (area: Box) => Math.max(MIN_ZOOM, Math.min(view.zoom, roomWidth / Math.max(1, area.right - area.left), roomHeight / Math.max(1, area.bottom - area.top)));
  let centres: Point[] = [];
  for (let cols = Math.ceil(Math.sqrt(sizes.length)); cols >= 1; cols -= 1) {
    centres = gridOf(sizes, at, cols);
    const narrowest = Math.min(...Array.from({ length: cols }, (_, c) => Math.max(0, ...sizes.filter((_, i) => i % cols === c).map((s) => s.width))));
    if (cols === 1 || (narrowest + GRID_GAP) * zoomFor(areaOf(sizes, centres)) >= least) break;
  }
  const { dx, dy } = options.aside(areaOf(sizes, centres));
  centres = centres.map((c) => ({ x: c.x + dx, y: c.y + dy }));
  const area = areaOf(sizes, centres);
  const z = view.zoom;
  const shown = (b: Box, zoom: number, v: { x: number; y: number }) => {
    const left = (b.left - v.x) * zoom;
    // A placeholder is drawn at least `least` wide, from its box's left.
    const right = Math.max((b.right - v.x) * zoom, left + least);
    return left >= room.left && right <= room.right && (b.top - v.y) * zoom >= room.top && (b.bottom - v.y) * zoom <= room.bottom;
  };
  if (shown(area, z, view)) return { centres, view: undefined };
  const zoom = zoomFor(area);
  const middle = { x: (area.left + area.right) / 2, y: (area.top + area.bottom) / 2 };
  return {
    centres,
    view: { ...view, zoom, x: middle.x - ((room.left + room.right) / 2) / zoom, y: middle.y - ((room.top + room.bottom) / 2) / zoom },
  };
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
