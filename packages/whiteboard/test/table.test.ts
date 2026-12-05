// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import * as Y from 'yjs';

import {
  Board, MAX_COLS, MAX_ROWS, READ_COLS, READ_ROWS, cellAt, filled, gridOfRows, isPastReading, htmlTableOf, insertCol, insertRow, leastRowHeight, newTable, nextCell, readTsv, tableInBox, removeCol, removeRow, stepCell,
  docOfText, tableLayout, tsvOf, valuesAs, valuesCount, withWidth, wordsOfValue, cellLayout, owesSave, type Element, type Measurer,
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

/** A file's plain words and how the server stores them (`plainSamples`, `core/domain/model/whiteboard/Conversion_test.go`). */
const plainSamples: [string, string][] = [
  ['a*b*c', 'a\\*b\\*c'],
  ['2*3*4 = 24', '2\\*3\\*4 = 24'],
  ['**Budget** draft', '\\*\\*Budget\\*\\* draft'],
  ['~~old~~ new', '\\~\\~old\\~\\~ new'],
  ['[x](https://example.org)', '\\[x\\](https://example.org)'],
  ['[](hubtask:entry/0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b)', '\\[\\](hubtask:entry/0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b)'],
  ['![](hubtask:view/0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b)', '!\\[\\](hubtask:view/0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b)'],
  ['- not a list', '\\- not a list'],
  ['1. first', '1\\. first'],
  ['10. tenth', '10\\. tenth'],
  ['C:\\Users\\me', 'C:\\Users\\me'],
  ['C:\\temp\\*.log', 'C:\\temp\\\\\\*.log'],
  ['ends with \\', 'ends with \\\\'],
  ['\\\\server\\share', '\\\\\\server\\share'],
  ['snake_case_name', 'snake_case_name'],
  ['_x_', '_x_'],
  ['`code`', '\\`code\\`'],
  ['<b>bold</b>', '<b>bold</b>'],
  ['# heading', '# heading'],
  ['a\n- b\n2. c', 'a\n\\- b\n2\\. c'],
  ['price: 5 * 3 [EUR]', 'price: 5 \\* 3 \\[EUR\\]'],
  ['x (y) z', 'x (y) z'],
];

test('a file\'s plain words as the server stores them read back as written, with no mark, link, chip or list', () => {
  for (const [raw, stored] of plainSamples) {
    const doc = docOfText(stored);
    const lines = (doc.content ?? []).map((block) => {
      assert.equal(block.type, 'paragraph', `${stored}: a ${block.type}`);
      return (block.content ?? []).map((node) => {
        assert.equal(node.type, 'text', `${stored}: a ${node.type}`);
        assert.equal(node.marks?.length ?? 0, 0, `${stored}: a mark`);
        return node.text ?? '';
      }).join('');
    });
    assert.equal(lines.join('\n'), raw, stored);
  }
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

/** A table's cell written as the field commits it: the grid as the writer sees it, one cell changed. */
function type(board: Board, row: number, col: number, words: string): void {
  const grid = (board.get('t')?.cells ?? []).map((line) => line.slice());
  (grid[row] as string[])[col] = words;
  board.update('t', { cells: grid });
}

/** A change of the table's shape, as the board store writes it. */
function reshape(board: Board, change: (t: Element) => Partial<Element> | undefined): void {
  const patch = change(board.get('t') as Element);
  assert.ok(patch, 'the change is refused');
  board.update('t', patch);
}

/**
 * Two people change one table offline at once, then meet: for both orders of their devices' ids,
 * each device takes the other's update, and a third device takes both, Anna's first and then Bert's,
 * and Bert's first. Answers each run's merged table, once every device holds the same one.
 */
function concurrently(start: Element, anna: (b: Board) => void, bert: (b: Board) => void, check: (merged: Element, devices: Board[]) => void): void {
  for (const [annaId, bertId] of [[1, 2], [2, 1]] as const) {
    for (const annaFirst of [true, false]) {
      const a = new Y.Doc(); a.clientID = annaId;
      const b = new Y.Doc(); b.clientID = bertId;
      const c = new Y.Doc(); c.clientID = 3;
      const one = new Board(a);
      one.add(start);
      const common = Y.encodeStateAsUpdate(a);
      Y.applyUpdate(b, common);
      Y.applyUpdate(c, common);
      const two = new Board(b);
      const three = new Board(c);
      const was = { a: Y.encodeStateVector(a), b: Y.encodeStateVector(b) };
      anna(one);
      bert(two);
      const fromAnna = Y.encodeStateAsUpdate(a, was.a);
      const fromBert = Y.encodeStateAsUpdate(b, was.b);
      for (const [doc, update] of (annaFirst ? [[c, fromAnna], [c, fromBert]] : [[c, fromBert], [c, fromAnna]]) as [Y.Doc, Uint8Array][]) Y.applyUpdate(doc, update);
      if (annaFirst) { Y.applyUpdate(b, fromAnna); Y.applyUpdate(a, fromBert); } else { Y.applyUpdate(a, fromBert); Y.applyUpdate(b, fromAnna); }
      const devices = [one, two, three];
      const merged = one.get('t') as Element;
      for (const device of devices) assert.deepEqual(device.elements(), one.elements(), 'the devices differ');
      assert.ok(serverTakes(merged), `no table the server takes: ${JSON.stringify(merged.cells)}`);
      check(merged, devices);
    }
  }
}

test('one inserts a row above while the other types below: the words stay with their row, nothing is lost', () => {
  // Bert types beside "b", in a cell that was empty, and rewrites "y" beside "c".
  const start = { ...table(4, 2), cells: [['Was', 'Wer'], ['a', 'x'], ['b', ''], ['c', 'y']] };
  concurrently(start, (anna) => reshape(anna, (t) => insertRow(t, 1)), (bert) => { type(bert, 2, 1, 'Bert'); type(bert, 3, 1, 'Berta'); }, (merged) => {
    assert.deepEqual(merged.cells, [['Was', 'Wer'], ['', ''], ['a', 'x'], ['b', 'Bert'], ['c', 'Berta']]);
  });
});

test('one inserts a column before while the other types after it: the words stay with their column, nothing is lost', () => {
  const start = { ...table(2, 3), cells: [['a', 'b', 'c'], ['d', '', 'f']] };
  concurrently(start, (anna) => reshape(anna, (t) => insertCol(t, 0)), (bert) => { type(bert, 1, 1, 'Bert'); type(bert, 1, 2, 'F'); }, (merged) => {
    assert.deepEqual(merged.cells, [['', 'a', 'b', 'c'], ['', 'd', 'Bert', 'F']]);
    assert.equal(merged.col_widths?.length, 4);
  });
});

test('both insert a row at the same place: both rows stand, in one order on every device, no cell lost', () => {
  const start = { ...table(2, 2), cells: [['h', 'i'], ['x', 'y']] };
  concurrently(start, (anna) => { reshape(anna, (t) => insertRow(t, 1)); type(anna, 1, 0, 'Anna'); }, (bert) => { reshape(bert, (t) => insertRow(t, 1)); type(bert, 1, 1, 'Bert'); }, (merged) => {
    assert.equal(merged.rows, 4);
    assert.deepEqual([merged.cells?.[0], merged.cells?.[3]], [['h', 'i'], ['x', 'y']]);
    const middle = [merged.cells?.[1], merged.cells?.[2]];
    assert.ok(JSON.stringify(middle) === JSON.stringify([['Anna', ''], ['', 'Bert']]) || JSON.stringify(middle) === JSON.stringify([['', 'Bert'], ['Anna', '']]), JSON.stringify(middle));
  });
});

test('one removes a row while the other types in it: the row is gone on every device with the words typed there, the table valid', () => {
  const start = { ...table(3, 2), cells: [['h', 'i'], ['gone', ''], ['stay', '']] };
  concurrently(start, (anna) => reshape(anna, (t) => removeRow(t, 1)), (bert) => type(bert, 1, 1, 'Bert'), (merged, devices) => {
    assert.deepEqual(merged.cells, [['h', 'i'], ['stay', '']]);
    // The words typed in the removed row are left without their row; settling takes them out, the projection unchanged.
    for (const device of devices) {
      assert.equal(device.settleTable('t'), 0);
      assert.deepEqual(device.get('t'), merged);
      const cells = (device.doc.getMap('elements').get('t') as Y.Map<unknown>).get('cells') as Y.Map<string>;
      assert.deepEqual([...cells.values()].sort(), ['h', 'i', 'stay']);
    }
  });
});

test('one removes a row while the other types in another: the words stay with their row', () => {
  const start = { ...table(3, 2), cells: [['h', 'i'], ['gone', ''], ['stay', '']] };
  concurrently(start, (anna) => reshape(anna, (t) => removeRow(t, 1)), (bert) => type(bert, 2, 1, 'Bert'), (merged) => {
    assert.deepEqual(merged.cells, [['h', 'i'], ['stay', 'Bert']]);
  });
});

test('both write the same cell: one value on every device, the later write by the devices\' order', () => {
  const kept = new Set<string>();
  concurrently(table(2, 2), (anna) => type(anna, 1, 1, 'Anna'), (bert) => type(bert, 1, 1, 'Bert'), (merged) => {
    const at = merged.cells?.[1]?.[1] ?? '';
    assert.ok(['Anna', 'Bert'].includes(at), at);
    kept.add(at);
    assert.deepEqual(merged.cells?.[0], ['0.0', '0.1']);
  });
  assert.equal(kept.size, 2, 'which write is kept follows the devices\' ids');
});

test('one sets a column\'s width while the other inserts a column before it: the width stays with its column', () => {
  const start = { ...table(1, 2), col_widths: [100, 120], width: 220 };
  concurrently(start, (anna) => reshape(anna, (t) => withWidth(t, 1, 300)), (bert) => reshape(bert, (t) => insertCol(t, 1)), (merged) => {
    assert.deepEqual(merged.col_widths, [100, 100, 300]);
    assert.deepEqual(merged.cells, [['0.0', '', '0.1']]);
  });
});

test('both add a row at 99: the projection keeps 100 rows; an empty row past them is taken out, one with words kept unsaved and said', () => {
  const start = table(99, 1);
  // Neither writes words in the new row: whichever falls past 100 is empty, and settling takes it out.
  concurrently(start, (anna) => reshape(anna, (t) => insertRow(t, 99)), (bert) => reshape(bert, (t) => insertRow(t, 99)), (merged, devices) => {
    assert.equal(merged.rows, 100);
    for (const device of devices) assert.equal(device.settleTable('t'), 0);
    for (const device of devices) assert.equal(((device.doc.getMap('elements').get('t') as Y.Map<unknown>).get('row_ids') as Y.Array<string>).length, 100);
  });
  // Both write words in their new row: the one past 100 is kept, not drawn, not saved, and said;
  // once a row is taken out it stands again.
  concurrently(start, (anna) => { reshape(anna, (t) => insertRow(t, 99)); type(anna, 99, 0, 'Anna'); }, (bert) => { reshape(bert, (t) => insertRow(t, 99)); type(bert, 99, 0, 'Bert'); }, (merged, devices) => {
    assert.equal(merged.rows, 100);
    const shown = merged.cells?.[99]?.[0] ?? '';
    assert.ok(['Anna', 'Bert'].includes(shown), shown);
    for (const device of devices) assert.equal(device.settleTable('t'), 1, 'one row with words stands past the limit');
    const [one] = devices as [Board];
    assert.deepEqual(one.get('t'), merged, 'settling changes nothing drawn');
    reshape(one, (t) => removeRow(t, 0));
    const after = one.get('t') as Element;
    assert.equal(after.rows, 100);
    assert.deepEqual(after.cells?.slice(-2).map((row) => row[0]).sort(), ['Anna', 'Bert']);
    assert.equal(one.settleTable('t'), 0);
    assert.ok(serverTakes(after));
  });
});

test('random changes on two devices at once always leave both with one table the server takes', () => {
  let seed = 11;
  const r = () => ((seed = (seed * 1103515245 + 12345) % 2 ** 31) / 2 ** 31);
  const at = (most: number) => Math.floor(r() * (most + 1));
  const act = (board: Board) => {
    const t = board.get('t') as Element;
    const rows = t.rows ?? 1;
    const cols = t.cols ?? 1;
    const pick = r();
    const patch = pick < 0.2 ? insertRow(t, at(rows)) : pick < 0.3 ? insertCol(t, at(cols)) : pick < 0.42 ? removeRow(t, at(rows - 1)) : pick < 0.5 ? removeCol(t, at(cols - 1))
      : pick < 0.6 ? withWidth(t, at(cols - 1), r() * 400) : pick < 0.68 ? filled(t, { row: at(rows - 1), col: at(cols - 1) }, [['p', 'q'], ['r', 's']]) : undefined;
    if (patch) board.update('t', patch);
    else type(board, at(rows - 1), at(cols - 1), `w${Math.floor(r() * 1000)}`);
  };
  for (let round = 0; round < 150; round++) {
    const start = { ...table(1 + at(6), 1 + at(4)) };
    start.col_widths = Array.from({ length: start.cols ?? 1 }, () => 100);
    concurrently(start, (anna) => { for (let n = at(4); n >= 0; n--) act(anna); }, (bert) => { for (let n = at(4); n >= 0; n--) act(bert); }, (merged, devices) => {
      for (const device of devices) device.settleTable('t');
      for (const device of devices) assert.deepEqual(device.get('t'), merged, 'settling changes nothing drawn');
      assert.equal(merged.cells?.length, merged.rows);
    });
  }
});

test('a row or a column put in or taken out is one step to undo and to redo, its cells and widths restored', () => {
  const board = new Board(new Y.Doc());
  const start = { ...table(3, 3), col_widths: [100, 140, 180], width: 420 };
  board.add(start);
  const history = board.history();
  const before = board.get('t') as Element;
  for (const change of [(t: Element) => insertRow(t, 1), (t: Element) => insertCol(t, 0), (t: Element) => removeRow(t, 1), (t: Element) => removeCol(t, 1)]) {
    history.stopCapturing();
    reshape(board, change);
    history.stopCapturing();
    const after = board.get('t') as Element;
    assert.notDeepEqual(after, before);
    assert.ok(history.undo());
    assert.deepEqual(board.get('t'), before, 'undone, the table stands as before');
    assert.ok(history.redo());
    assert.deepEqual(board.get('t'), after, 'redone, the change stands again');
    assert.ok(history.undo());
  }
  // A column taken out and back brings its width and its words.
  history.stopCapturing();
  reshape(board, (t) => removeCol(t, 2));
  history.stopCapturing();
  history.undo();
  assert.deepEqual(board.get('t')?.col_widths, [100, 140, 180]);
  assert.deepEqual(board.get('t')?.cells?.map((row) => row[2]), ['0.2', '1.2', '2.2']);
});

test('a table copied, pasted or brought back gets ids of its own: a row put into one leaves the other as it was', async () => {
  const { copy, paste } = await import('../src/index.ts');
  const board = new Board(new Y.Doc());
  board.add(table(2, 2));
  let n = 0;
  const [pasted] = paste(copy(board.elements(), ['t']), { x: 0, y: 500 }, () => `p${++n}`);
  assert.ok(pasted);
  board.addAll([pasted]);
  const live = (id: string) => (board.doc.getMap('elements').get(id) as Y.Map<unknown>);
  const ids = (id: string, key: string) => (live(id).get(key) as Y.Array<string>).toArray();
  for (const key of ['row_ids', 'col_ids']) assert.equal(ids('t', key).filter((line) => ids(pasted.id, key).includes(line)).length, 0, key);
  reshape(board, (t) => insertRow(t, 0));
  assert.equal(board.get(pasted.id)?.rows, 2);
  assert.deepEqual(board.get(pasted.id)?.cells, table(2, 2).cells);
  // The saved scene carries no id of a row or a column.
  assert.equal(JSON.stringify(board.scene()).includes('row_ids'), false);
});

test('a table of a newer client keeps a member this one does not know through cells written and rows put in', () => {
  const board = new Board(new Y.Doc());
  board.seed([{ ...table(2, 2), glow: 'soft' } as unknown as Element]);
  type(board, 0, 0, 'Neu');
  reshape(board, (t) => insertRow(t, 1));
  const [saved] = board.scene() as unknown as Record<string, unknown>[];
  assert.equal(saved?.glow, 'soft');
  assert.deepEqual(saved?.cells, [['Neu', '0.1'], ['', ''], ['1.0', '1.1']]);
});

test('a board full of tables with short words seeds in updates the server takes', () => {
  const words = (r: number, c: number) => `${r}${c}`;
  const tables: Element[] = Array.from({ length: 150 }, (_, i) => ({
    ...table(MAX_ROWS, MAX_COLS), id: `t${i}`, cells: Array.from({ length: MAX_ROWS }, (__, r) => Array.from({ length: MAX_COLS }, (___, c) => words(r, c))),
  }));
  const doc = new Y.Doc();
  let largest = 0;
  doc.on('update', (update: Uint8Array) => { largest = Math.max(largest, update.byteLength); });
  assert.ok(new Board(doc).seed(tables));
  assert.ok(largest < 512 * 1024, `an update of ${largest} bytes, over half the server's 1 MiB bound`);
  const peer = new Y.Doc();
  Y.applyUpdate(peer, Y.encodeStateAsUpdate(doc));
  assert.deepEqual(new Board(peer).scene(), tables.map((t) => ({ ...t, head: undefined })).map(({ head: _, ...t }) => t));
});

test('a full table of 2,000 long cells, near the scene\'s 4 MiB, seeds in updates the server takes, its words all there (§3.2)', () => {
  const long = (r: number, c: number) => `${r}.${c} ${'Langer Text '.repeat(166)}`.slice(0, 1990);
  const full: Element = { ...table(MAX_ROWS, MAX_COLS), id: 'full', col_widths: Array(MAX_COLS).fill(200), width: 4000, cells: Array.from({ length: MAX_ROWS }, (_, r) => Array.from({ length: MAX_COLS }, (__, c) => long(r, c))) };
  const note: Element = { id: 'n', kind: 'STICKY', x: 0, y: 5000, width: 160, height: 120, text: 'after' };
  const doc = new Y.Doc();
  let largest = 0;
  doc.on('update', (update: Uint8Array) => { largest = Math.max(largest, update.byteLength); });
  const started = performance.now();
  assert.ok(new Board(doc).seed([full, note]));
  assert.ok(performance.now() - started < 3000, `seeding took ${Math.round(performance.now() - started)} ms`);
  assert.ok(largest < 512 * 1024, `an update of ${largest} bytes, over half the server's 1 MiB bound`);
  const peer = new Y.Doc();
  Y.applyUpdate(peer, Y.encodeStateAsUpdate(doc));
  const scene = new Board(peer).scene();
  assert.deepEqual(scene.map((e) => e.id), ['full', 'n']);
  assert.deepEqual(scene[0]?.cells, full.cells);
});

test('a seed cut off after some of its parts is marked as seeding, so no saver writes the half over the saved scene, and is seeded again whole (§3.5)', () => {
  const long = (r: number, c: number) => `${r}.${c} ${'x'.repeat(1990)}`;
  const full: Element = { ...table(MAX_ROWS, MAX_COLS), id: 'full', cells: Array.from({ length: MAX_ROWS }, (_, r) => Array.from({ length: MAX_COLS }, (__, c) => long(r, c))) };
  const note: Element = { id: 'n', kind: 'STICKY', x: 0, y: 5000, width: 160, height: 120, text: 'before' };
  const saved = [note, full];
  const doc = new Y.Doc();
  const updates: Uint8Array[] = [];
  doc.on('update', (update: Uint8Array) => updates.push(update));
  const seeder = new Board(doc);
  assert.ok(seeder.seed(saved));
  assert.ok(updates.length > 3);
  assert.equal(seeder.seeder, undefined, 'the last part takes the marker away');
  const key = (scene: readonly Element[]) => JSON.stringify(scene);
  const held = key(seeder.scene());
  for (const k of [1, 2, updates.length - 1]) {
    const peer = new Board(new Y.Doc());
    for (const update of updates.slice(0, k)) Y.applyUpdate(peer.doc, update);
    assert.equal(peer.seed(saved), false, 'a document holding parts is not empty');
    assert.notEqual(key(peer.scene()), held, `after ${k} parts the scene is not whole`);
    assert.equal(peer.seeder, doc.clientID, `after ${k} parts the seeder's marker stands`);
    assert.equal(owesSave({ was: false, now: true, reconnected: false, seeding: peer.seeder !== undefined }, () => key(peer.scene()), held), false);
    assert.equal(owesSave({ was: false, now: true, reconnected: false, seeding: false }, () => key(peer.scene()), held), true, 'without the marker the half would be saved');
    // The seeder is gone: the next writer seeds again from the saved scene, replacing what stands.
    assert.ok(peer.reseed(saved));
    assert.equal(peer.seeder, undefined);
    assert.equal(key(peer.scene()), held);
  }
  // The marker is no member of any object and never reaches the saved scene.
  const half = new Board(new Y.Doc());
  Y.applyUpdate(half.doc, updates[0] as Uint8Array);
  assert.ok(half.scene().every((e) => !Object.values(e).includes(doc.clientID)));
  // A seed of one part writes no marker.
  const small = new Y.Doc();
  let marked = false;
  small.getMap('seeding').observe(() => { marked = true; });
  new Board(small).seed([note]);
  assert.equal(marked, false);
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
  // Its corners rounded as the screen rounds them, the head row's top corners with them.
  assert.equal((svg.match(/<rect x="0" y="0" width="200" height="[\d.]+" rx="6"/gu) ?? []).length, 2, 'the table\'s corners are square');
  assert.match(svg, /<path d="M0 [\d.]+V6Q0 0 6 0H194Q200 0 200 6V[\d.]+Z" fill="sunken"/);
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

test('a cell written by its row\'s and column\'s ids lands in that cell after another person put a row in before it; a line past the limits takes words, a removed one none', () => {
  const [anna, bert] = pair();
  anna.add(table(3, 2));
  const lines = bert.lines('t');
  assert.ok(lines);
  const row = lines.rows[2] as string;
  const col = lines.cols[1] as string;
  anna.update('t', insertRow(anna.get('t') as Element, 1) as Partial<Element>);
  assert.equal(bert.setCell('t', row, col, 'Bert'), true);
  assert.deepEqual(anna.get('t')?.cells?.map((r) => r[1]), ['0.1', '', '1.1', 'Bert']);
  assert.equal(anna.lines('t')?.rows.indexOf(row), 3);
  // A row taken out takes no words any more; an object that is no table answers nothing.
  anna.update('t', removeRow(anna.get('t') as Element, 3) as Partial<Element>);
  assert.equal(bert.setCell('t', row, col, 'Bert'), false);
  assert.equal(anna.lines('nothing'), undefined);
});

test('pastes past the read bounds are read to them and one past, quickly, and said by their size: spans, many lines, many cells', () => {
  const timed = (what: string, read: () => string[][], budget = 1000) => {
    const started = performance.now();
    const grid = read();
    const took = performance.now() - started;
    assert.ok(took < budget, `${what} took ${Math.round(took)} ms`);
    return grid;
  };
  // A hundred rows each of a thousand cells spanning 200 columns: cut at the bound, not placed past it.
  const spanned = timed('spans', () => gridOfRows(Array.from({ length: 100 }, () => Array.from({ length: READ_COLS }, (_, c) => ({ text: `c${c}`, colspan: 200, rowspan: 3 })))));
  assert.equal(spanned.length, 100);
  assert.equal(spanned[0]?.length, READ_COLS + 1);
  assert.equal(isPastReading(spanned), true);
  // 150,000 lines of TSV: read to the bound, no stack spent on their widths.
  const lines = timed('lines', () => readTsv(Array.from({ length: 150_000 }, (_, i) => `r${i}\tx`).join('\n')));
  assert.equal(lines.length, READ_ROWS + 1);
  assert.equal(isPastReading(lines), true);
  // One line of 30,000 cells.
  const wide = timed('cells', () => readTsv(Array.from({ length: 30_000 }, (_, i) => `c${i}`).join('\t')));
  assert.equal(wide[0]?.length, READ_COLS + 1);
  assert.equal(valuesCount(wide).cols, READ_COLS + 1);
  // Past a bound no note is offered, so the five million cells read are not counted for notes.
  const row = Array<string>(READ_COLS + 1).fill('word');
  const counted = timed('count', () => [[String(JSON.stringify(valuesCount(Array.from({ length: READ_ROWS + 1 }, () => row))))]], 50);
  assert.deepEqual(JSON.parse(counted[0]?.[0] ?? '{}'), { rows: READ_ROWS + 1, cols: READ_COLS + 1, rowNotes: 0, cellNotes: 0, fitsTable: false });
  // Within the bounds nothing is cut, and nothing is said past them.
  const fits = readTsv(Array.from({ length: 140 }, (_, i) => `r${i}\tx`).join('\n'));
  assert.equal(fits.length, 140);
  assert.equal(isPastReading(fits), false);
});

test('tab-separated values: a byte order mark is no character of the first cell, one blank line at the end no row', () => {
  assert.deepEqual(readTsv('﻿a\tb\r\nc\td\r\n\r\n'), [['a', 'b'], ['c', 'd']]);
  assert.deepEqual(readTsv('a\tb\n\t\n'), [['a', 'b'], ['', '']], 'a row of empty cells was dropped');
  // A blank line where the read stops at its bound is no end: more follows, so the paste is past it.
  const cut = readTsv(`${'a\tb\n'.repeat(READ_ROWS)}\n${'more\tz\n'.repeat(100)}`);
  assert.equal(cut.length, READ_ROWS + 1);
  assert.equal(isPastReading(cut), true, 'a paste past the bound was taken as one within it');
});

test('a table put on the board reads nothing from its map before the map is in the document: Yjs warns of nothing', (t) => {
  const warned = t.mock.method(console, 'warn', () => {});
  const board = new Board(new Y.Doc());
  assert.ok(board.add(newTable('t', { x: 0, y: 0 })));
  assert.equal(warned.mock.callCount(), 0, String(warned.mock.calls[0]?.arguments[0] ?? ''));
});
