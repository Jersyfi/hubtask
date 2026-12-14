// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { isSameScene, saveKey, sceneKey } from './scene.ts';

const shape = { id: 'a', kind: 'SHAPE', height: 70, locked: false, shape: 'ELLIPSE', text: 'Start', width: 160, x: 0, y: 0, color_token: null };
const line = { id: 'e', kind: 'CONNECTOR', from: 'a', to: 'b', text: '', x: 0, y: 0, width: 0, height: 0 };
const saved = [shape, line];

test('the scene the server holds and the same scene drawn again have one key, whatever the order of fields and the defaults', () => {
  const drawn = [
    { id: 'a', kind: 'SHAPE', x: 0, y: 0, width: 160, height: 70, text: 'Start', shape: 'ELLIPSE' },
    { id: 'e', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0, from: 'a', to: 'b' },
  ];
  assert.equal(sceneKey(drawn), sceneKey(saved));
});

test('a change of any kind changes the key: a moved, recoloured, locked, reordered or removed element', () => {
  const base = sceneKey(saved);
  for (const changed of [
    [{ ...shape, x: 10 }, line],
    [{ ...shape, color_token: 'red' }, line],
    [{ ...shape, locked: true }, line],
    [line, shape],
    [shape],
  ]) assert.notEqual(sceneKey(changed), base, JSON.stringify(changed));
});

/**
 * Each kind as the server answers it since scene version 2 (`ElementsOutput`): every member the
 * kind carries written, at its default, beside the bare object a live document of before holds.
 */
const answered: Record<string, [Record<string, unknown>, Record<string, unknown>]> = {
  STICKY: [{ rotation: 0, text_size: 14, text_align: 'LEFT' }, {}],
  SHAPE: [{ shape: 'RECTANGLE', stroke_token: null, fill: 'SOLID', rotation: 0, text_size: 14, text_align: 'CENTER', stroke_width: 'THIN', stroke_style: 'SOLID' }, {}],
  TEXT: [{ rotation: 0, text_size: 14, text_align: 'LEFT' }, {}],
  CONNECTOR: [{ from: null, to: null, route: 'STRAIGHT', start: 'NONE', end: 'ARROW', text_size: 14, stroke_width: 'MEDIUM', stroke_style: 'SOLID' }, {}],
  FRAME: [{ text_size: 14, stroke_width: 'THIN', stroke_style: 'SOLID' }, {}],
  CARD: [{}, { target: { kind: 'ENTRY', id: 'e1' } }],
  STROKE: [{ pen: 'PEN', stroke_width: 'MEDIUM', stroke_style: 'SOLID' }, { points: [0, 0, 1, 1] }],
  LINK: [{}, { url: 'https://example.org/' }],
  IMAGE: [{ rotation: 0 }, { media_id: 'm1' }],
  FILE: [{}, { media_id: 'm1' }],
  TABLE: [{ text_size: 14, text_align: 'LEFT', head: true }, { rows: 1, cols: 1, cells: [['Risk']] }],
};

test('per kind, an answer with every default of version 2 written and the bare object drawn from a live document have one key', () => {
  for (const [kind, [defaults, own]] of Object.entries(answered)) {
    const bare = { id: 'o', kind, x: 1, y: 2, width: 30, height: 40, ...own };
    const answer = { ...bare, text: '', color_token: null, locked: false, ...defaults };
    assert.equal(sceneKey([answer]), sceneKey([bare]), kind);
  }
});

test('a member away from its kind\'s default, a member no kind knows and a kind this client does not know still differ', () => {
  const differences: [Record<string, unknown>, Record<string, unknown>][] = [
    [{ kind: 'STICKY', text_size: 18 }, { kind: 'STICKY' }],
    [{ kind: 'STICKY', text_align: 'CENTER' }, { kind: 'STICKY' }],
    [{ kind: 'SHAPE', text_align: 'LEFT' }, { kind: 'SHAPE' }],
    [{ kind: 'SHAPE', fill: 'NONE' }, { kind: 'SHAPE' }],
    [{ kind: 'CONNECTOR', stroke_width: 'THIN' }, { kind: 'CONNECTOR' }],
    [{ kind: 'FRAME', stroke_width: 'MEDIUM' }, { kind: 'FRAME' }],
    [{ kind: 'TABLE', head: false }, { kind: 'TABLE' }],
    [{ kind: 'IMAGE', rotation: 90 }, { kind: 'IMAGE' }],
    [{ kind: 'STICKY', glow: 0 }, { kind: 'STICKY' }],
    [{ kind: 'STICKY', glow: false }, { kind: 'STICKY' }],
    [{ kind: 'HEXGRID', text_size: 14 }, { kind: 'HEXGRID' }],
    [{ kind: 'HEXGRID', text: '' }, { kind: 'HEXGRID' }],
  ];
  for (const [one, other] of differences) {
    assert.notEqual(sceneKey([{ id: 'o', ...one }]), sceneKey([{ id: 'o', ...other }]), JSON.stringify(one));
  }
});

/**
 * What the server answers for an object, read off `core/domain/model/whiteboard/Scene.go` kind by
 * kind, to hold the client's normal form against: `checkElement` keeps `shape` on a SHAPE only
 * (RECTANGLE when absent); `from`, `to`, `route`, `start`, `end` on a CONNECTOR only (STRAIGHT, NONE,
 * ARROW when absent); `points` and `pen` on a STROKE only, whose text it clears; `url` on a LINK;
 * `media_id` on an IMAGE or a FILE; `target` on a CARD, its anchor on a board's only. `checkSecond`
 * keeps `rotation` on STICKY, SHAPE, TEXT, IMAGE; `text_size` on STICKY, SHAPE, TEXT, CONNECTOR,
 * FRAME, TABLE; `text_align` on STICKY, SHAPE, TEXT, TABLE; `stroke_width` and `stroke_style` on
 * SHAPE, CONNECTOR, STROKE, FRAME; `stroke_token` and `fill` on SHAPE; `from_side` and `to_side` on
 * a CONNECTOR whose end is attached; `slide` on a FRAME. `checkTable` keeps the grid on a TABLE and
 * clears its text. `checkElement` refuses a width or height past 100,000. The answer
 * (`ElementsOutput`) writes every member the kind carries, at its default where absent.
 */
function serverAnswer(e: Record<string, unknown>): Record<string, unknown> {
  const kind = e.kind as string;
  const of = (...kinds: string[]) => kinds.includes(kind);
  assert.ok(Math.abs(e.width as number) <= 100_000 && Math.abs(e.height as number) <= 100_000, `the server refuses ${JSON.stringify(e)}`);
  const out: Record<string, unknown> = {
    id: e.id, kind, x: e.x, y: e.y, width: e.width, height: e.height, text: of('STROKE', 'TABLE') ? '' : e.text ?? '',
    color_token: e.color_token ?? null, locked: e.locked ?? false, ...(e.group ? { group: e.group } : {}),
  };
  const keep = (member: string, fallback: unknown, ...kinds: string[]) => {
    if (of(...kinds)) out[member] = e[member] ?? fallback;
  };
  keep('shape', 'RECTANGLE', 'SHAPE');
  for (const [member, fallback] of [['from', null], ['to', null], ['route', 'STRAIGHT'], ['start', 'NONE'], ['end', 'ARROW']] as const) keep(member, fallback, 'CONNECTOR');
  keep('points', undefined, 'STROKE');
  keep('pen', 'PEN', 'STROKE');
  keep('url', undefined, 'LINK');
  keep('media_id', undefined, 'IMAGE', 'FILE');
  if (of('CARD')) {
    const target = e.target as { kind: string; id: string; anchor?: string };
    out.target = target.kind === 'WHITEBOARD' || target.anchor === undefined ? target : { kind: target.kind, id: target.id };
  }
  keep('rotation', 0, 'STICKY', 'SHAPE', 'TEXT', 'IMAGE');
  keep('text_size', 14, 'STICKY', 'SHAPE', 'TEXT', 'CONNECTOR', 'FRAME', 'TABLE');
  keep('text_align', kind === 'SHAPE' ? 'CENTER' : 'LEFT', 'STICKY', 'SHAPE', 'TEXT', 'TABLE');
  keep('stroke_width', of('CONNECTOR', 'STROKE') ? 'MEDIUM' : 'THIN', 'SHAPE', 'CONNECTOR', 'STROKE', 'FRAME');
  keep('stroke_style', 'SOLID', 'SHAPE', 'CONNECTOR', 'STROKE', 'FRAME');
  keep('stroke_token', null, 'SHAPE');
  keep('fill', 'SOLID', 'SHAPE');
  if (of('CONNECTOR')) {
    out.from_side = e.from ? e.from_side ?? null : null;
    out.to_side = e.to ? e.to_side ?? null : null;
  }
  for (const member of ['rows', 'cols', 'cells']) keep(member, undefined, 'TABLE');
  keep('head', true, 'TABLE');
  keep('col_widths', null, 'TABLE');
  keep('slide', null, 'FRAME');
  return out;
}

/** Every member a client may write, each with a value the server takes. */
const MEMBERS: Record<string, (r: () => number) => unknown> = {
  text: (r) => (r() < 0.5 ? '' : 'Angebot'),
  color_token: (r) => (r() < 0.5 ? null : 'amber'),
  locked: (r) => r() < 0.5,
  group: () => 'g1',
  shape: (r) => (r() < 0.5 ? 'RECTANGLE' : 'STAR'),
  from: (r) => (r() < 0.5 ? null : 'a'),
  to: (r) => (r() < 0.5 ? null : 'b'),
  route: (r) => (r() < 0.5 ? 'ELBOW' : 'STRAIGHT'),
  start: (r) => (r() < 0.5 ? 'NONE' : 'CIRCLE'),
  end: (r) => (r() < 0.5 ? 'ARROW' : 'BAR'),
  from_side: (r) => (r() < 0.5 ? null : 'TOP'),
  to_side: (r) => (r() < 0.5 ? null : 'LEFT'),
  stroke_token: (r) => (r() < 0.5 ? null : 'red'),
  stroke_width: (r) => (r() < 0.5 ? 'THIN' : 'THICK'),
  stroke_style: (r) => (r() < 0.5 ? 'SOLID' : 'DASHED'),
  fill: (r) => (r() < 0.5 ? 'SOLID' : 'NONE'),
  rotation: (r) => (r() < 0.5 ? 0 : 45),
  text_size: (r) => (r() < 0.5 ? 14 : 24),
  text_align: (r) => (r() < 0.5 ? 'LEFT' : 'RIGHT'),
  slide: (r) => (r() < 0.5 ? null : 2),
  points: () => [0, 0, 10, 10],
  pen: (r) => (r() < 0.5 ? 'PEN' : 'HIGHLIGHTER'),
  url: () => 'https://example.org/',
  media_id: () => 'm1',
  target: (r) => (r() < 0.5 ? { kind: 'ENTRY', id: 'e1', anchor: 'f1' } : { kind: 'WHITEBOARD', id: 'w1', anchor: 'f1' }),
  head: (r) => r() < 0.5,
};

/**
 * `checkTable` (`core/domain/model/whiteboard/Scene.go`) as the oracle: 1–100 rows, 1–20 columns,
 * the cells exactly that grid of strings, each NFC within 2,000 characters and without NUL, the
 * widths absent or one per column within 24 and 100,000.
 */
function tableTaken(e: Record<string, unknown>): boolean {
  const rows = e.rows as number;
  const cols = e.cols as number;
  const cells = e.cells as unknown[];
  const widths = e.col_widths as unknown;
  if (!Number.isInteger(rows) || rows < 1 || rows > 100 || !Number.isInteger(cols) || cols < 1 || cols > 20) return false;
  if (!Array.isArray(cells) || cells.length !== rows || cells.some((row) => !Array.isArray(row) || row.length !== cols)) return false;
  if (widths !== undefined && widths !== null && (!Array.isArray(widths) || widths.length !== cols || widths.some((w) => typeof w !== 'number' || Number.isNaN(w) || w < 24 || w > 100_000))) return false;
  return (cells as string[][]).every((row) => row.every((cell) => typeof cell === 'string' && cell === cell.normalize('NFC') && [...cell].length <= 2000 && !cell.includes('\u0000')));
}

/** A table's grid as any client might write it, the shapes and widths the server refuses among them. */
function anyTable(r: () => number): Record<string, unknown> {
  const rows = Math.floor(r() * 104) - 2;
  const cols = Math.floor(r() * 24) - 2;
  const cellRows = r() < 0.7 ? rows : Math.floor(r() * 5);
  const cells = Array.from({ length: Math.max(0, cellRows) }, () => Array.from({ length: Math.max(0, r() < 0.8 ? cols : 3) }, () => (r() < 0.5 ? '' : r() < 0.5 ? 'Cafe\u0301' : '**Ana**')));
  const widths = r() < 0.3 ? undefined : Array.from({ length: Math.max(0, r() < 0.8 ? cols : 2) }, () => Math.round(r() * 300) - 50);
  return { rows, cols, cells, ...(widths ? { col_widths: widths } : {}) };
}

test('every object the client writes, of every kind with any members set, is the object the server answers', async () => {
  const { Board, Doc, normalised } = await import('@hubtask/whiteboard');
  let seed = 7;
  const r = () => ((seed = (seed * 1103515245 + 12345) % 2 ** 31) / 2 ** 31);
  const kinds = ['STICKY', 'SHAPE', 'TEXT', 'CONNECTOR', 'FRAME', 'CARD', 'STROKE', 'LINK', 'IMAGE', 'FILE', 'TABLE'];
  for (let n = 0; n < 2000; n++) {
    const kind = kinds[n % kinds.length] as string;
    const span = kind === 'CONNECTOR' ? 400_000 : 1000;
    const element: Record<string, unknown> = { id: 'o', kind, x: Math.round(r() * 1000), y: 5, width: Math.round(r() * span - (kind === 'CONNECTOR' ? span / 2 : 0)), height: 40 };
    for (const [member, value] of Object.entries(MEMBERS)) if (r() < 0.4) element[member] = value(r);
    if (kind === 'CARD') element.target ??= { kind: 'ENTRY', id: 'e1' };
    if (kind === 'STROKE') element.points ??= [0, 0, 1, 1];
    if (kind === 'LINK') element.url ??= 'https://example.org/';
    if (kind === 'IMAGE' || kind === 'FILE') element.media_id ??= 'm1';
    if (kind === 'TABLE') Object.assign(element, anyTable(r));
    const written = normalised(element);
    assert.equal(sceneKey([written]), sceneKey([serverAnswer(written)]), JSON.stringify(element));
    if (kind === 'TABLE') assert.ok(tableTaken(written), JSON.stringify(written));
    // The same through the live document, where the ends must stand on the board.
    const board = new Board(new Doc());
    board.addAll([{ id: 'a', kind: 'STICKY', x: 0, y: 0, width: 10, height: 10 }, { id: 'b', kind: 'STICKY', x: 50, y: 0, width: 10, height: 10 }]);
    board.add(element as never);
    const live = board.scene().find((e) => e.id === 'o') as unknown as Record<string, unknown>;
    assert.equal(sceneKey([live]), sceneKey([serverAnswer(live)]), JSON.stringify(element));
    if (kind === 'TABLE') assert.ok(tableTaken(live), JSON.stringify(live));
  }
});

test('a table as the server answers it, seeded into the live document by its rows\' and columns\' ids, keeps its key: opening saves nothing', async () => {
  const { Board, Doc } = await import('@hubtask/whiteboard');
  const answer = {
    id: 't', kind: 'TABLE', x: 0, y: 0, width: 320, height: 80, text: '', color_token: null, locked: false, text_size: 14, text_align: 'LEFT', head: true,
    rows: 2, cols: 2, cells: [['Risk', 'Owner'], ['', 'Jana']], col_widths: [120, 200],
  };
  const board = new Board(new Doc());
  board.seed([answer as never]);
  assert.equal(sceneKey(board.scene()), sceneKey([answer]));
  const bare = { ...answer, col_widths: null };
  const again = new Board(new Doc());
  again.seed([bare as never]);
  assert.equal(sceneKey(again.scene()), sceneKey([bare]), 'a table without widths stays without');
});

test('a scene drawn with its frames under the other objects is the scene saved with a frame after them', () => {
  const frame = { id: 'f', kind: 'FRAME', x: -20, y: -20, width: 400, height: 300, text: 'Ideas' };
  const kept = [shape, frame];
  assert.equal(isSameScene([frame, shape], kept), true, 'the order the board draws is taken for a change');
  assert.equal(isSameScene([shape], kept), false);
  assert.equal(isSameScene([{ ...shape, x: 5 }, frame], kept), false);
});

test('UC-CNV-01 check 32: a change of the background alone changes what the saver compares', () => {
  const scene = [{ id: 'a', kind: 'STICKY', x: 0, y: 0, width: 160, height: 160 }];
  assert.equal(saveKey(scene, 'DOTS', 'DEFAULT'), saveKey([...scene], 'DOTS', 'DEFAULT'));
  assert.notEqual(saveKey(scene, 'DOTS', 'DEFAULT'), saveKey(scene, 'LINES', 'DEFAULT'));
});

test('UC-CNV-01 check 36: a change of the colour alone changes what the saver compares', () => {
  const scene = [{ id: 'a', kind: 'STICKY', x: 0, y: 0, width: 160, height: 160 }];
  assert.notEqual(saveKey(scene, 'DOTS', 'DEFAULT'), saveKey(scene, 'DOTS', 'AMBER'));
});
