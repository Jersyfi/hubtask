// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** What the board store's commands build before they write it: pure, so a test reads it without a screen. */

import { DEFAULT_SIZE, bounds, elementId, snap, type Box, type Element, type ElementKind, type Point, type Shape, type Viewport } from '@hubtask/whiteboard';

import { SHOW_MARGIN, panToShow } from '../media/place.ts';

/** The step objects land on while the grid is on, in board units. */
export const GRID = 20;

/**
 * A new object of a kind centred at a board point, at its kind's size: a note amber and empty, a
 * shape of the shape chosen, a frame named; on the grid's step when the grid is on.
 */
export function placed(
  kind: ElementKind, at: Point, how: { shape: Shape; isSnapOn: boolean; frameName: string }, extra: Partial<Element> = {}, id = elementId(),
): Element {
  const size = DEFAULT_SIZE[kind];
  const left = Math.round(at.x - size.width / 2);
  const top = Math.round(at.y - size.height / 2);
  return {
    id, kind, x: how.isSnapOn ? snap(left, GRID) : left, y: how.isSnapOn ? snap(top, GRID) : top, ...size,
    ...(kind === 'STICKY' ? { color_token: 'amber', text: '' } : {}),
    ...(kind === 'SHAPE' ? { shape: how.shape, text: '' } : {}),
    ...(kind === 'TEXT' ? { text: '' } : {}),
    ...(kind === 'FRAME' ? { text: how.frameName } : {}),
    ...extra,
  };
}

/** The gap a placed thing keeps from what it would stand on, in board units. */
export const PLACE_GAP = 24;
/** How often a placed thing steps aside before it stays where the last step put it. */
const PLACE_STEPS = 50;

/** The room the islands and the dock leave (`room`, stage pixels) in board units; the whole view without one. */
export function boardRoom(view: Viewport, room?: Box): Box {
  const r = room ?? { left: 0, top: 0, right: view.width, bottom: view.height };
  return { left: view.x + r.left / view.zoom, top: view.y + r.top / view.zoom, right: view.x + r.right / view.zoom, bottom: view.y + r.bottom / view.zoom };
}

/**
 * Where a thing put without a press lands (`specification-client.md` §8.1): at the last board
 * point the person pressed or hovered while it lies in the visible room, else at its centre.
 */
export function landingPoint(view: Viewport, last: Point | undefined, room?: Box): Point {
  const r = boardRoom(view, room);
  if (last && last.x >= r.left && last.x <= r.right && last.y >= r.top && last.y <= r.bottom) return last;
  return { x: (r.left + r.right) / 2, y: (r.top + r.bottom) / 2 };
}

const overlaps = (a: Box, b: Box) => a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;

/** Steps of a ring round the start, nearest first: right, below, left, above, then the corners. */
function* steps(): Generator<[number, number]> {
  yield [0, 0];
  for (let r = 1; ; r += 1) {
    const ring: [number, number][] = [];
    for (let i = -r; i <= r; i += 1) for (let j = -r; j <= r; j += 1) if (Math.max(Math.abs(i), Math.abs(j)) === r) ring.push([i, j]);
    const angle = ([i, j]: [number, number]) => (Math.atan2(j, i) + 2 * Math.PI) % (2 * Math.PI);
    ring.sort((a, b) => Math.abs(a[0]) + Math.abs(a[1]) - Math.abs(b[0]) - Math.abs(b[1]) || angle(a) - angle(b));
    yield* ring;
  }
}

/**
 * How far a placed box moves so that it stands on none of the others (§5.6's collision rule): by
 * its own size and the gap, the nearest place first, at most fifty tries. With a `room` (board
 * units, the visible room) it is first moved inside it and only tries places inside it, so a thing
 * put by an act never lands out of view (§8.1); where none is free there, the nearest free place on
 * the whole board, and where the board has none either it stays inside, where it was put.
 * A box larger than the room (a PDF's row of pages) ignores it.
 */
export function clearOf(placing: Box, others: readonly Box[], within?: Box): { dx: number; dy: number } {
  const width = placing.right - placing.left;
  const height = placing.bottom - placing.top;
  // What the room cannot hold steps aside on the whole board, so it never stays on what it would stand on.
  const room = within && width <= within.right - within.left && height <= within.bottom - within.top ? within : undefined;
  const into = (start: number, size: number, from: number, to: number) => (size > to - from || start < from ? from - start : start + size > to ? to - start - size : 0);
  const x0 = room ? into(placing.left, width, room.left, room.right) : 0;
  const y0 = room ? into(placing.top, height, room.top, room.bottom) : 0;
  let tried = 0;
  for (const [i, j] of steps()) {
    const dx = x0 + i * (width + PLACE_GAP);
    const dy = y0 + j * (height + PLACE_GAP);
    const moved = { left: placing.left + dx, top: placing.top + dy, right: placing.right + dx, bottom: placing.bottom + dy };
    if (room && (moved.left < room.left || moved.right > room.right || moved.top < room.top || moved.bottom > room.bottom)) {
      // The rings have left the room on every side: nothing more inside it.
      if (Math.abs(i) * (width + PLACE_GAP) > room.right - room.left && Math.abs(j) * (height + PLACE_GAP) > room.bottom - room.top) break;
      continue;
    }
    if (!others.some((other) => overlaps(moved, other))) return { dx, dy };
    tried += 1;
    if (tried >= PLACE_STEPS) break;
  }
  // No free place in the room: the nearest on the whole board, which `landAside` shows.
  const wide = room ? clearOf(placing, others) : undefined;
  if (wide && !others.some((other) => overlaps({ left: placing.left + wide.dx, top: placing.top + wide.dy, right: placing.right + wide.dx, bottom: placing.bottom + wide.dy }, other))) return wide;
  return { dx: x0, dy: y0 };
}

/**
 * Where a box put by an act lands, and the view that shows it (§8.1): stepped aside inside the
 * visible room (`room`, stage pixels) by the margin a pan keeps, and where the room had no free
 * place, the view panned - never zoomed - as little as shows it. Undefined view where it shows already.
 */
export function landAside(placing: Box, others: readonly Box[], view: Viewport, room?: Box): { dx: number; dy: number; view: Viewport | undefined } {
  const seen = boardRoom(view, room);
  const margin = SHOW_MARGIN / view.zoom;
  const inside = { left: seen.left + margin, top: seen.top + margin, right: seen.right - margin, bottom: seen.bottom - margin };
  const { dx, dy } = clearOf(placing, others, inside);
  const moved = { left: placing.left + dx, top: placing.top + dy, right: placing.right + dx, bottom: placing.bottom + dy };
  return { dx, dy, view: panToShow(moved, view, room ?? { left: 0, top: 0, right: view.width, bottom: view.height }) };
}

/**
 * An act's objects moved as one where they would stand on others (§8.1): a PDF's pages are put from
 * their placeholder's place as a row wider than the placeholder that was laid aside.
 */
export function steppedAside(elements: readonly Element[], others: readonly Box[], view: Viewport, room?: Box): { elements: Element[]; view: Viewport | undefined } {
  const area = bounds(elements);
  // Standing on nothing, the act stays where its placeholders stood, also out of view (§8.1).
  const isOn = (other: Box) => !!area && area.left < other.right && other.left < area.right && area.top < other.bottom && other.top < area.bottom;
  if (!area || !others.some(isOn)) return { elements: [...elements], view: undefined };
  const { dx, dy, view: shown } = landAside(area, others, view, room);
  return { elements: dx === 0 && dy === 0 ? [...elements] : elements.map((e) => ({ ...e, x: e.x + dx, y: e.y + dy })), view: shown };
}

/**
 * The pasted objects whose file the placing answered as the board's own copy, with that copy: an
 * object taken off meanwhile, or one that still names the file it was pasted with, is left.
 */
export function copiesToName(
  pasted: readonly Pick<Element, 'id' | 'media_id'>[], held: (id: string) => Pick<Element, 'media_id'> | undefined,
): { id: string; media_id: string }[] {
  const named: { id: string; media_id: string }[] = [];
  for (const e of pasted) {
    const now = held(e.id);
    if (now && e.media_id && now.media_id !== e.media_id) named.push({ id: e.id, media_id: e.media_id });
  }
  return named;
}
