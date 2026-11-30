// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import * as Y from 'yjs';

import {
  Board, MAX_COLS, MAX_ROWS, cellAt, cellKey, cellOf, filled, gridOfRows, htmlTableOf, insertCol, insertRow, leastRowHeight, newTable, nextCell, readTsv, tableInBox, removeCol, removeRow, stepCell,
  tableLayout, tsvOf, valuesAs, valuesCount, withWidth, wordsOfValue, cellLayout, type Element, type Measurer,
} from '../src/index.ts';

/** Every character half a size wide: wrapping by count. */
const fixed: Measurer = { epoch: 0, width: (text, font) => [...text].length * font.size * 0.5 };

/** `checkTable` (`core/domain/model/whiteboard/Scene.go`), the oracle: what the server stores. */
function serverTakes(t: Partial<Element>): boolean {
  const { rows = 0, cols = 0, cells, col_widths: widths } = t;
  if (!Number.isInteger(rows) || rows < 1 || rows > 100 || !Number.isInteger(cols) || cols < 1 || cols > 20) return false;
  if (!Array.isArray(cells) || cells.length !== rows || cells.some((row) => !Array.isArray(row) || row.length !== cols)) return false;
  if (widths !== undefined && widths !== null && (widths.length !== cols || widths.some((w) => Number.isNaN(w) || w < 24 || w > 100_000))) return false;
  return cells.every((row) => row.every((cell) => typeof cell === 'string' && [...cell.normalize('NFC')].length <= 2000 && !cell.includes('\u0000')));
}

const table = (rows: number, cols: number): Element => ({ ...newTable('t', { x: 0, y: 0 }), rows, cols, cells: Array.from({ length: rows }, (_, r) => Array.from({ length: cols }, (__, c) => `${r}.${c}`)), col_widths: Array.from({ length: cols }, () => 100), width: 100 * cols });

function pair(): [Board, Board] {
  const a = new Y.Doc();
  const b = new Y.Doc();
  a.on('update', (update: Uint8Array) => Y.applyUpdate(b, update, 'remote'));
  b.on('update', (update: Uint8Array, origin: unknown) => { if (origin !== 'remote') Y.applyUpdate(a, update, 'remote'); });
  return [new Board(a), new Board(b)];
}

test('a cell is addressed as row:col, and only a key of that form names one', () => {
  assert.equal(cellKey({ row: 12, col: 3 }), '12:3');
  assert.deepEqual(cellOf('12:3'), { row: 12, col: 3 });
  for (const wrong of ['', '1', '1:', 'a:b', '1:2:3', ' 1:2', undefined]) assert.equal(cellOf(wrong), undefined, String(wrong));
});

test('rows and columns put in and taken out at either end and in the middle keep every other cell, and the server takes each table', () => {
  const t = table(3, 3);
  const below = insertRow(t, 1);
  assert.deepEqual(below?.cells, [['0.0', '0.1', '0.2'], ['', '', ''], ['1.0', '1.1', '1.2'], ['2.0', '2.1', '2.2']]);
  assert.deepEqual(insertRow(t, 3)?.cells.at(-1), ['', '', '']);
  assert.deepEqual(insertCol(t, 0)?.cells[0], ['', '0.0', '0.1', '0.2']);
  assert.deepEqual(insertCol(t, 2)?.col_widths, [100, 100, 100, 100]);
  assert.deepEqual(removeRow(t, 0)?.cells, [['1.0', '1.1', '1.2'], ['2.0', '2.1', '2.2']]);
  assert.deepEqual(removeCol(t, 1)?.cells, [['0.0', '0.2'], ['1.0', '1.2'], ['2.0', '2.2']]);
  assert.equal(removeCol(t, 1)?.width, 200);
  for (const changed of [below, insertRow(t, 0), insertCol(t, 3), removeRow(t, 2), removeCol(t, 0)]) assert.ok(changed && serverTakes({ ...t, ...changed }));
  // A table keeps at least one row and one column, and no more than 100 and 20.
  assert.equal(removeRow(table(1, 2), 0), undefined);
  assert.equal(removeCol(table(2, 1), 0), undefined);
  assert.equal(insertRow(table(MAX_ROWS, 1), 0), undefined);
  assert.equal(insertCol(table(1, MAX_COLS), 0), undefined);
});

test('random changes of shape always leave a table the server takes', () => {
  let seed = 3;
  const r = () => ((seed = (seed * 1103515245 + 12345) % 2 ** 31) / 2 ** 31);
  let t = table(2, 2);
  for (let n = 0; n < 3000; n++) {
    const at = (most: number) => Math.floor(r() * (most + 1));
    const pick = r();
    const next = pick < 0.3 ? insertRow(t, at(t.rows ?? 1)) : pick < 0.5 ? insertCol(t, at(t.cols ?? 1)) : pick < 0.7 ? removeRow(t, at((t.rows ?? 1) - 1)) : pick < 0.85 ? removeCol(t, at((t.cols ?? 1) - 1))
      : { ...withWidth(t, at((t.cols ?? 1) - 1), r() * 400 - 100), rows: t.rows ?? 1, cols: t.cols ?? 1, cells: t.cells ?? [] };
    if (next) t = { ...t, ...next };
    assert.ok(serverTakes(t), JSON.stringify({ n, rows: t.rows, cols: t.cols }));
    assert.equal(t.width, (t.col_widths ?? []).reduce((a, b) => a + b, 0));
  }
});

test('a column dragged narrower stops at 48, a stored one at 24 is kept; widths within the server\'s bound', () => {
  const t = table(1, 2);
  assert.deepEqual(withWidth(t, 0, 10).col_widths, [48, 100]);
  assert.deepEqual(withWidth(t, 1, 1e9).col_widths, [100, 100_000]);
  assert.deepEqual(withWidth(t, 0, 30, 24).col_widths, [30, 100]);
});

test('a row is as tall as its tallest cell and at least one line; the table as tall as its rows', () => {
  const t: Element = { ...table(2, 2), cells: [['Kurz', 'ein sehr langer Satz, der umbrechen muss'], ['', '']], col_widths: [100, 100], width: 200 };
  const layout = tableLayout(t, (text, width, isHead) => cellLayout(t, text, width, isHead, fixed));
  assert.equal(layout.heights[1], leastRowHeight(14));
  assert.ok((layout.heights[0] ?? 0) > leastRowHeight(14), 'the long cell grows its row');
  assert.equal(layout.height, (layout.heights[0] ?? 0) + (layout.heights[1] ?? 0));
  assert.deepEqual(layout.lefts, [0, 100, 200]);
  // The head row's words are drawn bold.
  assert.ok(layout.cells[0]?.[0]?.lines[0]?.runs.every((run) => run.run.bold));
  assert.ok(!layout.cells[1]?.[0]?.lines.some((line) => line.runs.some((run) => run.run.bold)));
  assert.deepEqual(cellAt({ x: 0, y: 0 }, layout, { x: 150, y: (layout.heights[0] ?? 0) + 1 }), { row: 1, col: 1 });
  assert.equal(cellAt({ x: 0, y: 0 }, layout, { x: 201, y: 1 }), undefined);
});

test('Tab walks the cells in reading order and ends past the last; the arrows stay inside', () => {
  const t = table(2, 2);
  assert.deepEqual(nextCell(t, { row: 0, col: 1 }), { row: 1, col: 0 });
  assert.equal(nextCell(t, { row: 1, col: 1 }), undefined);
  assert.deepEqual(nextCell(t, { row: 1, col: 0 }, true), { row: 0, col: 1 });
  assert.equal(nextCell(t, { row: 0, col: 0 }, true), undefined);
  assert.deepEqual(stepCell(t, { row: 0, col: 0 }, -1, 5), { row: 0, col: 1 });
});

test('tab-separated values: quotes, a doubled quote, tabs and line breaks in a cell, empty cells, CR LF, a last empty line', () => {
  assert.deepEqual(readTsv('a\tb\r\n"x\ty"\t"say ""hi"""\r\n\t\n'), [['a', 'b'], ['x\ty', 'say "hi"'], ['', '']]);
  assert.deepEqual(readTsv('"two\nlines"\tz\n'), [['two\nlines', 'z']]);
  assert.deepEqual(readTsv('a "quote" inside\tb'), [['a "quote" inside', 'b']]);
  assert.deepEqual(readTsv('one\ntwo\tthree'), [['one', ''], ['two', 'three']]);
  const values = [['a\tb', 'say "hi"'], ['two\nlines', '']];
  assert.deepEqual(readTsv(tsvOf(values)), values, 'what is copied out reads back the same');
});

test('an HTML table\'s grid: a cell spanning columns or rows repeats its words, an empty cell stays empty', () => {
  const grid = gridOfRows([
    [{ text: 'Head', colspan: 2 }, { text: 'C' }],
    [{ text: 'Tall', rowspan: 2 }, { text: '' }, { text: 'x' }],
    [{ text: 'y' }, { text: 'z' }],
  ]);
  assert.deepEqual(grid, [['Head', 'Head', 'C'], ['Tall', '', 'x'], ['Tall', 'y', 'z']]);
  assert.equal(htmlTableOf([['a<b', 'x\ny']]), '<table><tr><td>a&lt;b</td><td>x<br>y</td></tr></table>');
});

test('values land in three ways: a table with its head row, a note per row of its filled cells, a note per filled cell as the grid', () => {
  const values = [['Was', 'Wer', ''], ['Review', 'Jana', '2. Dez.'], ['', '', '']];
  let n = 0;
  const id = () => `v${n++}`;
  const [grid] = valuesAs('TABLE', values, { x: 0, y: 0 }, id);
  assert.equal(grid?.kind, 'TABLE');
  assert.equal(grid?.head, undefined, 'the head row is on');
  assert.deepEqual([grid?.rows, grid?.cols], [3, 3]);
  assert.ok(grid && serverTakes(grid));
  const rows = valuesAs('NOTE_PER_ROW', values, { x: 0, y: 0 }, id);
  // `2. Dez.` at a line's start would read as a numbered item: escaped, it is drawn as written.
  assert.deepEqual(rows.map((e) => e.text), ['Was\nWer', 'Review\nJana\n2\\. Dez.']);
  const cells = valuesAs('NOTE_PER_CELL', values, { x: 0, y: 0 }, id);
  assert.equal(cells.length, 5);
  // Laid out as the grid: the second row's notes under the first row's, the columns kept.
  const at = (text: string) => cells.find((e) => e.text === text);
  assert.equal(at('Review')?.x, at('Was')?.x);
  assert.ok((at('Review')?.y ?? 0) > (at('Was')?.y ?? 0));
  assert.equal(at('Jana')?.x, at('Wer')?.x);
  assert.deepEqual(valuesCount(values), { rows: 3, cols: 3, rowNotes: 2, cellNotes: 5, fitsTable: true });
  assert.equal(valuesCount(Array.from({ length: 140 }, () => ['a'])).fitsTable, false);
});

test('a value is written as the words it is: a mark\'s character escaped, a list\'s start kept a plain line', () => {
  assert.equal(wordsOfValue('a*b*c'), 'a\\*b\\*c');
  assert.equal(wordsOfValue('- not a list'), '\\- not a list');
  assert.equal(wordsOfValue('snake_case'), 'snake_case');
});

test('values pasted into a cell fill from there and grow the table, never past its bounds', () => {
  const t = table(2, 2);
  const grown = filled(t, { row: 1, col: 1 }, [['a', 'b'], ['c', 'd']]);
  assert.deepEqual(grown?.cells, [['0.0', '0.1', ''], ['1.0', 'a', 'b'], ['', 'c', 'd']]);
  assert.ok(grown && serverTakes({ ...t, ...grown }));
  assert.equal(filled(t, { row: 0, col: 0 }, [Array.from({ length: 21 }, () => 'x')]), undefined);
});

test('two people typing in two cells at once keep both; in the same cell both see one of them', () => {
  const [anna, bert] = pair();
  anna.add(table(2, 2));
  assert.deepEqual(bert.get('t')?.cells, anna.get('t')?.cells);
  // Offline at once, then merged: each writes one cell of the grid as they see it.
  const a = new Y.Doc();
  const b = new Y.Doc();
  const one = new Board(a);
  one.add(table(2, 2));
  Y.applyUpdate(b, Y.encodeStateAsUpdate(a));
  const two = new Board(b);
  const grid = (board: Board) => (board.get('t')?.cells ?? []).map((row) => row.slice());
  const mine = grid(one); (mine[0] as string[])[0] = 'Anna';
  const theirs = grid(two); (theirs[1] as string[])[1] = 'Bert';
  one.update('t', { cells: mine });
  two.update('t', { cells: theirs });
  Y.applyUpdate(b, Y.encodeStateAsUpdate(a));
  Y.applyUpdate(a, Y.encodeStateAsUpdate(b));
  assert.deepEqual(one.get('t')?.cells, [['Anna', '0.1'], ['1.0', 'Bert']]);
  assert.deepEqual(two.get('t')?.cells, one.get('t')?.cells);
  // The same cell: both devices end with the same one of the two.
  const same1 = grid(one); (same1[0] as string[])[1] = 'A';
  const same2 = grid(two); (same2[0] as string[])[1] = 'B';
  one.update('t', { cells: same1 });
  two.update('t', { cells: same2 });
  Y.applyUpdate(b, Y.encodeStateAsUpdate(a));
  Y.applyUpdate(a, Y.encodeStateAsUpdate(b));
  assert.deepEqual(one.get('t')?.cells, two.get('t')?.cells);
  assert.ok(['A', 'B'].includes(one.get('t')?.cells?.[0]?.[1] ?? ''));
  assert.equal(one.get('t')?.cells?.[1]?.[1], 'Bert');
});

test('one inserts a row while the other types below it at once: the words land at their former place, as §3.2 accepts', () => {
  // Offline at once, then merged, both orders of the two devices' ids. Rows: the head, "a", "b".
  for (const [annaId, bertId] of [[1, 2], [2, 1]] as const) {
    const a = new Y.Doc(); a.clientID = annaId;
    const b = new Y.Doc(); b.clientID = bertId;
    const anna = new Board(a);
    anna.add({ ...table(3, 2), cells: [['Was', 'Wer'], ['a', ''], ['b', '']] });
    Y.applyUpdate(b, Y.encodeStateAsUpdate(a));
    const bert = new Board(b);
    const before = anna.get('t') as Element;
    // Anna puts a row above "a"; Bert types beside "b", in a cell that was empty.
    anna.update('t', insertRow(before, 1) ?? {});
    const typed = (bert.get('t')?.cells ?? []).map((row) => row.slice());
    (typed[2] as string[])[1] = 'Bert';
    bert.update('t', { cells: typed });
    Y.applyUpdate(b, Y.encodeStateAsUpdate(a));
    Y.applyUpdate(a, Y.encodeStateAsUpdate(b));
    const merged = anna.get('t') as Element;
    assert.deepEqual(bert.get('t'), merged, 'the two devices differ');
    assert.ok(serverTakes(merged), 'the merged table is no table the server takes');
    assert.equal(merged.rows, 4);
    // "b" moved down a row with Anna's insert; Bert's words stayed at the place he typed them, now
    // beside "a" - the case §3.2 accepts and does not build against. Nothing is lost here.
    assert.deepEqual(merged.cells, [['Was', 'Wer'], ['', ''], ['a', 'Bert'], ['b', '']]);
  }
});

test('one inserts a row while the other rewrites a cell below it at once: one of the two words at that place is kept', () => {
  // Beyond §3.2's sentence: where the moved row brings words to the place the other wrote, the two
  // writes meet at one key and one of them is kept - "x" of the moved row or Bert's word, by the
  // devices' ids; the other is gone. The shape stays valid and both devices agree.
  const kept = new Set<string>();
  for (const [annaId, bertId] of [[1, 2], [2, 1]] as const) {
    const a = new Y.Doc(); a.clientID = annaId;
    const b = new Y.Doc(); b.clientID = bertId;
    const anna = new Board(a);
    anna.add({ ...table(3, 2), cells: [['Was', 'Wer'], ['a', 'x'], ['b', 'y']] });
    Y.applyUpdate(b, Y.encodeStateAsUpdate(a));
    const bert = new Board(b);
    anna.update('t', insertRow(anna.get('t') as Element, 1) ?? {});
    const typed = (bert.get('t')?.cells ?? []).map((row) => row.slice());
    (typed[2] as string[])[1] = 'Bert';
    bert.update('t', { cells: typed });
    Y.applyUpdate(b, Y.encodeStateAsUpdate(a));
    Y.applyUpdate(a, Y.encodeStateAsUpdate(b));
    const merged = anna.get('t') as Element;
    assert.deepEqual(bert.get('t'), merged);
    assert.ok(serverTakes(merged));
    assert.deepEqual(merged.cells?.map((row) => row[0]), ['Was', '', 'a', 'b']);
    const at = merged.cells?.[2]?.[1] ?? '';
    assert.ok(['x', 'Bert'].includes(at), at);
    kept.add(at);
    // "y" moved to the row below with "b", whoever's write is kept at the place above.
    assert.equal(merged.cells?.[3]?.[1], 'y');
  }
  assert.equal(kept.size, 2, 'the kept write follows the devices\' ids, so each order keeps the other');
});

test('a table\'s change is one step to undo, its cells and its shape together', () => {
  const board = new Board(new Y.Doc());
  board.add(table(2, 2));
  const history = board.history();
  const t = board.get('t') as Element;
  history.stopCapturing();
  board.update('t', insertRow(t, 1) as Partial<Element>);
  history.stopCapturing();
  assert.equal(board.get('t')?.rows, 3);
  history.undo();
  assert.deepEqual(board.get('t')?.cells, t.cells);
  assert.equal(board.get('t')?.rows, 2);
});

test('the saved scene carries a table\'s cells as rows of strings, the head row\'s default left out', () => {
  const board = new Board(new Y.Doc());
  board.add({ ...table(1, 2), head: true });
  const [saved] = board.scene();
  assert.deepEqual(saved?.cells, [['0.0', '0.1']]);
  assert.equal(saved?.head, undefined);
  assert.equal(saved?.text, undefined);
  board.update('t', { head: false });
  assert.equal(board.scene()[0]?.head, false);
  // Seeded from the saved scene, the grid reads back the same.
  const again = new Board(new Y.Doc());
  again.seed(board.scene());
  assert.deepEqual(again.scene(), board.scene());
});

test('the export draws a table as the screen does: its head row, its lines, every cell\'s words', async () => {
  const { toSvg } = await import('../src/index.ts');
  const t: Element = { ...table(2, 2), cells: [['Was', 'Wer'], ['Review', 'Jana']], x: 0, y: 0 };
  const svg = toSvg([t], { title: 'T', widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, colours: { paper: 'paper', ink: 'ink', line: 'line', surface: 'surface', sunken: 'sunken', label: () => undefined }, unavailable: '-', margin: 0 });
  assert.match(svg, /fill="sunken"/);
  for (const words of ['Was', 'Wer', 'Review', 'Jana']) assert.match(svg, new RegExp(`>${words}<`));
  assert.match(svg, /<path d="M100 0V[\d.]+M0 [\d.]+H200"/);
});

test('a table drawn by dragging takes the rows and columns its rectangle holds, within the limits (§2.5 place, §7.1)', () => {
  const row = leastRowHeight(14);
  // 3 × 3 as a press puts, from a rectangle of that size.
  const three = tableInBox('t', { x: 10, y: 20, width: 480, height: 3 * row });
  assert.deepEqual([three.x, three.y, three.rows, three.cols, three.col_widths], [10, 20, 3, 3, [160, 160, 160]]);
  assert.equal(three.cells?.length, 3);
  assert.ok(three.cells?.every((r) => r.length === 3 && r.every((c) => c === '')));
  // A wide, low rectangle: more columns, one row; every column as wide as the rectangle shares out.
  const wide = tableInBox('t', { x: 0, y: 0, width: 700, height: row });
  assert.deepEqual([wide.rows, wide.cols], [1, 4]);
  assert.deepEqual(wide.col_widths, [175, 175, 175, 175]);
  assert.equal(wide.width, 700);
  // A tall, narrow one: one column no narrower than a drag allows, many rows.
  const tall = tableInBox('t', { x: 0, y: 0, width: 30, height: 12 * row });
  assert.deepEqual([tall.rows, tall.cols, tall.col_widths], [12, 1, [48]]);
  // Past the limits: 20 columns and 100 rows, never more.
  const huge = tableInBox('t', { x: 0, y: 0, width: 40_000, height: 400 * row });
  assert.deepEqual([huge.rows, huge.cols], [MAX_ROWS, MAX_COLS]);
  assert.equal(huge.col_widths?.length, MAX_COLS);
  // What the server takes: every drawn table passes `checkTable`.
  for (const t of [three, wide, tall, huge]) assert.ok(serverTakes(t), JSON.stringify([t.rows, t.cols]));
  // The head row is on, as on a table put by a press.
  assert.equal(three.head, newTable('t', { x: 0, y: 0 }).head);
});
