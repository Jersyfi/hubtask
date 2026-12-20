// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * An object brought to the form the server stores (`specification.md` §2, the server's
 * `CheckScene`): a member its kind does not carry cleared, a side whose end is free cleared, a
 * connector's vector within the largest size the server takes. Every write of the live document
 * passes through it, so the scene a board draws is the one the server answers and an opening finds
 * nothing to save. A default written or left out is one object to the comparison (`sceneKey`).
 */

import { columnWidth, gridOf, tableShape } from './table.ts';
import { storedText } from './text.ts';

/** The largest width or height an object may have (`whiteboards.element_size_invalid`). */
export const MAX_SIZE = 100_000;

/** The kinds the server knows; an object of another kind is a newer client's and kept as it stands. */
const SERVER_KINDS: ReadonlySet<string> = new Set(['STICKY', 'SHAPE', 'TEXT', 'CONNECTOR', 'FRAME', 'CARD', 'STROKE', 'LINK', 'IMAGE', 'FILE', 'TABLE']);

/** The kinds that carry a member; every other kind's is cleared. */
const CARRIED: Readonly<Record<string, readonly string[]>> = {
  shape: ['SHAPE'],
  from: ['CONNECTOR'], to: ['CONNECTOR'], route: ['CONNECTOR'], start: ['CONNECTOR'], end: ['CONNECTOR'],
  from_side: ['CONNECTOR'], to_side: ['CONNECTOR'],
  points: ['STROKE'], pen: ['STROKE'],
  url: ['LINK'],
  media_id: ['IMAGE', 'FILE'],
  target: ['CARD'],
  rotation: ['STICKY', 'SHAPE', 'TEXT', 'IMAGE'],
  text_size: ['STICKY', 'SHAPE', 'TEXT', 'CONNECTOR', 'FRAME', 'TABLE'],
  text_align: ['STICKY', 'SHAPE', 'TEXT', 'TABLE'],
  stroke_width: ['SHAPE', 'CONNECTOR', 'STROKE', 'FRAME'], stroke_style: ['SHAPE', 'CONNECTOR', 'STROKE', 'FRAME'],
  stroke_token: ['SHAPE'], fill: ['SHAPE'],
  rows: ['TABLE'], cols: ['TABLE'], cells: ['TABLE'], col_widths: ['TABLE'], head: ['TABLE'],
  slide: ['FRAME'],
};

/** What an object's members are read and written through: a live document's map, or a plain object. */
export interface Members {
  get(key: string): unknown;
  set(key: string, value: unknown): void;
  delete(key: string): void;
  has(key: string): boolean;
}

const within = (v: unknown) => (typeof v === 'number' && Number.isFinite(v) ? Math.max(-MAX_SIZE, Math.min(MAX_SIZE, v)) : 0);

/**
 * Brings an object's members to their stored form in place. `liveGrid`: a table's rows, columns,
 * cells and widths are a live document's ordered ids (`specification-client.md` §3.2), brought to
 * their stored form as a plain table before they are written there, so they are left alone here.
 */
export function normaliseMembers(m: Members, liveGrid = false): void {
  const kind = m.get('kind');
  if (typeof kind !== 'string' || !SERVER_KINDS.has(kind)) return;
  for (const [member, kinds] of Object.entries(CARRIED)) {
    if (!kinds.includes(kind) && m.has(member)) m.delete(member);
  }
  if ((kind === 'STROKE' || kind === 'TABLE') && m.has('text')) m.delete('text');
  if (kind === 'CARD') {
    const target = m.get('target') as { kind?: unknown; anchor?: unknown } | undefined;
    if (target && target.anchor !== undefined && target.kind !== 'WHITEBOARD') {
      const { anchor: _, ...rest } = target;
      m.set('target', rest);
    }
  }
  if (kind === 'TABLE') {
    if (liveGrid) { if (m.get('head') === true) m.delete('head'); } else normaliseTable(m);
    return;
  }
  if (kind !== 'CONNECTOR') return;
  for (const [end, side] of [['from', 'from_side'], ['to', 'to_side']] as const) {
    const at = m.get(end);
    if ((typeof at !== 'string' || at === '') && m.has(side)) m.delete(side);
  }
  for (const size of ['width', 'height'] as const) {
    const value = m.get(size);
    if (value !== undefined && within(value) !== value) m.set(size, within(value));
  }
}

/**
 * A table as `checkTable` takes it (`specification.md` §2.1): its rows and columns whole and within
 * the bounds, its cells exactly that grid in the stored form of words, its widths one per column within 24 and 100,000 or
 * none, its head row written only where it is off.
 */
function normaliseTable(m: Members): void {
  const { rows, cols } = tableShape({ rows: m.get('rows') as number, cols: m.get('cols') as number });
  if (m.get('rows') !== rows) m.set('rows', rows);
  if (m.get('cols') !== cols) m.set('cols', cols);
  const cells = m.get('cells');
  if (Array.isArray(cells)) {
    const grid = gridOf({ rows, cols, cells: cells as string[][] }).map((row) => row.map(storedText));
    if (JSON.stringify(grid) !== JSON.stringify(cells)) m.set('cells', grid);
  }
  const widths = m.get('col_widths');
  if (widths !== undefined && widths !== null) {
    const kept = Array.isArray(widths) && widths.length === cols ? widths.map((w) => columnWidth(Number(w))) : undefined;
    if (!kept) m.delete('col_widths');
    else if (kept.some((w, i) => w !== (widths as unknown[])[i])) m.set('col_widths', kept);
  }
  if (m.get('head') === true) m.delete('head');
}

/** An object in its stored form, as a copy. */
export function normalised<T extends object>(element: T): T {
  const out = { ...element } as Record<string, unknown>;
  normaliseMembers({
    get: (key) => out[key],
    set: (key, value) => { out[key] = value; },
    delete: (key) => { delete out[key]; },
    has: (key) => Object.hasOwn(out, key) && out[key] !== undefined,
  });
  return out as T;
}
