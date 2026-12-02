// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A table (`specification-client.md` §7): its grid of cells, its columns' widths, its rows laid
 * out by their words, the changes of its shape, and the grids a spreadsheet puts on the clipboard.
 * Every grid this module answers has exactly `rows` × `cols` cells and every width lies within the
 * bounds, as the server's `checkTable` asks (`specification.md` §2.1).
 */

import type { Element } from './scene.ts';
import { LINE_HEIGHT, MAX_TEXT_RUNES, plainOf, runeCount, storedText, textAlignOf, textOfDoc, textSizeOf, type ChipName, type Measurer, type TextLayout, layoutText } from './text.ts';

/** A table's bounds (`whiteboards.table_shape_invalid`): the concept's §5.5. */
export const MAX_ROWS = 100;
export const MAX_COLS = 20;
/** The narrowest column the server stores; a column dragged on the screen stops at `DRAG_MIN_WIDTH` (§7.1). */
export const MIN_COL_WIDTH = 24;
export const DRAG_MIN_WIDTH = 48;
/** The widest column the server stores, its largest size. */
export const MAX_COL_WIDTH = 100_000;
/** A cell's padding round its words (§7.2). */
export const CELL_PADDING = 8;
/** How far Alt with ← or → widens or narrows a chosen cell's column (§7.4). */
export const WIDTH_STEP = 8;
/** A new table: three columns of this width, three rows, the first the head row. */
export const NEW_COL_WIDTH = 160;
/** A table's corners' radius in board units, as scene table draws it: on the screen and in an export alike. */
export const TABLE_ROUND = 6;

/** The head row's outline: its top corners rounded as the table's are. */
export function headPath(x: number, y: number, width: number, height: number): string {
  const r = Math.min(TABLE_ROUND, height / 2, width / 2);
  return `M${x} ${y + height}V${y + r}Q${x} ${y} ${x + r} ${y}H${x + width - r}Q${x + width} ${y} ${x + width} ${y + r}V${y + height}Z`;
}
export const NEW_ROWS = 3;
export const NEW_COLS = 3;

/** A cell's place: its row and column, from 0. */
export interface Cell { row: number; col: number }

const whole = (value: unknown, least: number, most: number, fallback: number) =>
  typeof value === 'number' && Number.isFinite(value) ? Math.min(most, Math.max(least, Math.round(value))) : fallback;

/** A table's number of rows and columns, within the bounds. */
export function tableShape(t: Pick<Element, 'rows' | 'cols'>): { rows: number; cols: number } {
  return { rows: whole(t.rows, 1, MAX_ROWS, 1), cols: whole(t.cols, 1, MAX_COLS, 1) };
}

/** A width the server stores for a column. */
export function columnWidth(width: number): number {
  return Number.isFinite(width) ? Math.min(MAX_COL_WIDTH, Math.max(MIN_COL_WIDTH, width)) : NEW_COL_WIDTH;
}

/** A table's columns' widths: its own, else its width shared evenly, as the server reads an absent `col_widths`. */
export function widthsOf(t: Pick<Element, 'rows' | 'cols' | 'col_widths' | 'width'>): number[] {
  const { cols } = tableShape(t);
  const own = t.col_widths;
  if (Array.isArray(own) && own.length === cols) return own.map((w) => columnWidth(Number(w)));
  return Array.from({ length: cols }, () => columnWidth(t.width / cols));
}

/** A table's cells as a grid of exactly its rows and columns, a missing cell empty. */
export function gridOf(t: Pick<Element, 'rows' | 'cols' | 'cells'>): string[][] {
  const { rows, cols } = tableShape(t);
  return Array.from({ length: rows }, (_, r) => Array.from({ length: cols }, (__, c) => {
    const value = t.cells?.[r]?.[c];
    return typeof value === 'string' ? value : '';
  }));
}

/** Whether a table's head row is on: the first row is its head unless it says otherwise. */
export function hasHead(t: Pick<Element, 'head'>): boolean {
  return t.head !== false;
}

/** The least height of a row: one line of words and the padding (§7.2). */
export function leastRowHeight(size: number): number {
  return 2 * CELL_PADDING + LINE_HEIGHT * size;
}

/** A table laid out: where each column and row starts and how large it is, and each cell's words. */
export interface TableLayout {
  /** Each column's left edge from the table's, and its width; the last entry of `lefts` is the table's width. */
  lefts: number[];
  widths: number[];
  /** Each row's top edge from the table's, and its height; the last entry of `tops` is the table's height. */
  tops: number[];
  heights: number[];
  cells: TextLayout[][];
  width: number;
  height: number;
}

/** A cell's words in a column of a width (§7.2): the table's size and alignment, a padding of 8, the head row bold. */
export function cellLayout(t: Element, text: string, width: number, isHead: boolean, measure: Measurer): TextLayout {
  const box = { width, size: textSizeOf(t), align: textAlignOf(t), padding: CELL_PADDING };
  if (!isHead) return layoutText(text, box, measure);
  // The head row's words are measured and drawn bold, whatever marks they carry.
  const laid = layoutText(text, box, { epoch: measure.epoch, width: (words, font) => measure.width(words, { ...font, bold: true }) });
  for (const line of laid.lines) for (const run of line.runs) run.run = { ...run.run, bold: true };
  return laid;
}

/**
 * A table's layout (§7.2): each cell's words in its column, each row as tall as its tallest cell
 * and at least one line; the table as wide as its columns and as tall as its rows.
 */
export function tableLayout(t: Element, layoutCell: (text: string, width: number, isHead: boolean) => TextLayout): TableLayout {
  const widths = widthsOf(t);
  const grid = gridOf(t);
  const least = leastRowHeight(textSizeOf(t));
  const head = hasHead(t);
  const lefts = [0];
  for (const w of widths) lefts.push((lefts.at(-1) ?? 0) + w);
  const tops = [0];
  const heights: number[] = [];
  const cells = grid.map((row, r) => {
    const laid = row.map((text, c) => layoutCell(text, widths[c] ?? NEW_COL_WIDTH, head && r === 0));
    const height = Math.max(least, ...laid.map((l) => l.height));
    heights.push(height);
    tops.push((tops.at(-1) ?? 0) + height);
    return laid;
  });
  return { lefts, widths, tops, heights, cells, width: lefts.at(-1) ?? 0, height: tops.at(-1) ?? 0 };
}

/** The cell at a point of the board, given the table's layout; undefined outside its grid. */
export function cellAt(t: Pick<Element, 'x' | 'y'>, layout: Pick<TableLayout, 'lefts' | 'tops'>, at: { x: number; y: number }): Cell | undefined {
  const x = at.x - t.x;
  const y = at.y - t.y;
  const col = layout.lefts.findIndex((left, i) => i + 1 < layout.lefts.length && x >= left && x < (layout.lefts[i + 1] ?? 0));
  const row = layout.tops.findIndex((top, i) => i + 1 < layout.tops.length && y >= top && y < (layout.tops[i + 1] ?? 0));
  return col < 0 || row < 0 ? undefined : { row, col };
}

/** A new table at a point (its top left corner): three columns, three rows, the head row on. */
export function newTable(id: string, at: { x: number; y: number }, size = 14): Element {
  const widths = Array.from({ length: NEW_COLS }, () => NEW_COL_WIDTH);
  return {
    id, kind: 'TABLE', x: at.x, y: at.y, width: NEW_COL_WIDTH * NEW_COLS, height: NEW_ROWS * leastRowHeight(size),
    rows: NEW_ROWS, cols: NEW_COLS, col_widths: widths, cells: Array.from({ length: NEW_ROWS }, () => Array.from({ length: NEW_COLS }, () => '')),
  };
}

/**
 * A table drawn by dragging a rectangle (§2.5 `place`): as many columns of the new width and rows
 * of the least height as the rectangle holds, at least one and at most the limits, the columns
 * sharing its width out and never narrower than a drag allows (§7.1).
 */
export function tableInBox(id: string, box: { x: number; y: number; width: number; height: number }, size = 14): Element {
  const cols = Math.min(MAX_COLS, Math.max(1, Math.round(box.width / NEW_COL_WIDTH)));
  const rows = Math.min(MAX_ROWS, Math.max(1, Math.round(box.height / leastRowHeight(size))));
  const each = Math.max(DRAG_MIN_WIDTH, Math.round(box.width / cols));
  const widths = Array.from({ length: cols }, () => each);
  return {
    ...newTable(id, box, size), width: each * cols, height: rows * leastRowHeight(size), rows, cols, col_widths: widths,
    cells: Array.from({ length: rows }, () => Array.from({ length: cols }, () => '')),
  };
}

/**
 * A row or a column put in or taken out at a place: what the live document applies to the table's
 * order of rows or columns, so that a cell another person writes at the same moment stays with its
 * row and column (`specification-client.md` §3.2). `width` is a new column's.
 */
export interface TableEdit { line: 'row' | 'col'; insert: boolean; at: number; width?: number }

/** The key under which a change of a table's shape carries its edit; a symbol, so no saved scene or copy carries it. */
export const TABLE_EDIT: unique symbol = Symbol('table edit');

/**
 * The members a change of a table's shape writes. A row or a column put in or taken out also carries
 * its edit (`TABLE_EDIT`): the live document applies the edit and takes the grid it answers as its
 * result, rather than writing the grid by places.
 */
export type Reshaped = Required<Pick<Element, 'rows' | 'cols' | 'cells' | 'col_widths' | 'width'>> & { [TABLE_EDIT]?: TableEdit };

/** A row put in before `at` (0 to rows); undefined at the limit. */
export function insertRow(t: Element, at: number): Reshaped | undefined {
  const { rows } = tableShape(t);
  if (rows >= MAX_ROWS || at < 0 || at > rows) return undefined;
  const grid = gridOf(t);
  grid.splice(at, 0, Array.from({ length: tableShape(t).cols }, () => ''));
  return { ...reshaped(grid, widthsOf(t)), [TABLE_EDIT]: { line: 'row', insert: true, at } };
}

/** A column put in before `at` (0 to cols), as wide as its neighbour; undefined at the limit. */
export function insertCol(t: Element, at: number): Reshaped | undefined {
  const { cols } = tableShape(t);
  if (cols >= MAX_COLS || at < 0 || at > cols) return undefined;
  const widths = widthsOf(t);
  const width = widths[Math.max(0, at - 1)] ?? NEW_COL_WIDTH;
  widths.splice(at, 0, width);
  const grid = gridOf(t).map((row) => { const next = row.slice(); next.splice(at, 0, ''); return next; });
  return { ...reshaped(grid, widths), [TABLE_EDIT]: { line: 'col', insert: true, at, width } };
}

/** A row taken out; undefined where it is the table's last. */
export function removeRow(t: Element, at: number): Reshaped | undefined {
  const { rows } = tableShape(t);
  if (rows <= 1 || at < 0 || at >= rows) return undefined;
  const grid = gridOf(t);
  grid.splice(at, 1);
  return { ...reshaped(grid, widthsOf(t)), [TABLE_EDIT]: { line: 'row', insert: false, at } };
}

/** A column taken out; undefined where it is the table's last. */
export function removeCol(t: Element, at: number): Reshaped | undefined {
  const { cols } = tableShape(t);
  if (cols <= 1 || at < 0 || at >= cols) return undefined;
  const widths = widthsOf(t);
  widths.splice(at, 1);
  return { ...reshaped(gridOf(t).map((row) => row.filter((_, c) => c !== at)), widths), [TABLE_EDIT]: { line: 'col', insert: false, at } };
}

/** A column's width set, within what the server stores and no narrower than `least`. */
export function withWidth(t: Element, col: number, width: number, least = DRAG_MIN_WIDTH): Pick<Reshaped, 'col_widths' | 'width'> {
  const widths = widthsOf(t);
  if (col >= 0 && col < widths.length) widths[col] = columnWidth(Math.max(least, Math.round(width)));
  return { col_widths: widths, width: widths.reduce((a, b) => a + b, 0) };
}

/**
 * Values written into a table from a cell on (§7.5): the table grows by rows and columns where
 * the values reach past it. Undefined where it would pass the bounds; nothing is cut (W-8).
 */
export function filled(t: Element, from: Cell, values: readonly (readonly string[])[]): Reshaped | undefined {
  const { rows, cols } = tableShape(t);
  const height = values.length;
  const width = widest(values);
  const needRows = Math.max(rows, from.row + height);
  const needCols = Math.max(cols, from.col + width);
  if (needRows > MAX_ROWS || needCols > MAX_COLS) return undefined;
  const grid = gridOf(t);
  while (grid.length < needRows) grid.push(Array.from({ length: cols }, () => ''));
  const widths = widthsOf(t);
  while (widths.length < needCols) widths.push(widths.at(-1) ?? NEW_COL_WIDTH);
  for (const row of grid) while (row.length < needCols) row.push('');
  values.forEach((line, r) => line.forEach((value, c) => {
    const row = grid[from.row + r];
    if (row) row[from.col + c] = value;
  }));
  return reshaped(grid, widths);
}

function reshaped(grid: string[][], widths: number[]): Reshaped {
  return { rows: grid.length, cols: widths.length, cells: grid, col_widths: widths, width: widths.reduce((a, b) => a + b, 0) };
}

/** The cells of a range, from one corner to the other, row by row. */
export function rangeOf(a: Cell, b: Cell): { from: Cell; to: Cell } {
  return { from: { row: Math.min(a.row, b.row), col: Math.min(a.col, b.col) }, to: { row: Math.max(a.row, b.row), col: Math.max(a.col, b.col) } };
}

/** The cell beside one in a direction, held inside the table. */
export function stepCell(t: Pick<Element, 'rows' | 'cols'>, at: Cell, dRow: number, dCol: number): Cell {
  const { rows, cols } = tableShape(t);
  return { row: Math.min(rows - 1, Math.max(0, at.row + dRow)), col: Math.min(cols - 1, Math.max(0, at.col + dCol)) };
}

/**
 * The next cell in reading order (Tab), or the one before (Shift+Tab); `undefined` past the last
 * cell, where Tab adds a row (§7.3), and before the first.
 */
export function nextCell(t: Pick<Element, 'rows' | 'cols'>, at: Cell, back = false): Cell | undefined {
  const { rows, cols } = tableShape(t);
  const index = at.row * cols + at.col + (back ? -1 : 1);
  if (index < 0 || index >= rows * cols) return undefined;
  return { row: Math.floor(index / cols), col: index % cols };
}

// --- Words in and out ------------------------------------------------------------------------------

/**
 * A value as a cell's words: as the server stores them, a character the board would read as a mark
 * escaped, so `a*b*` stands as written (`specification.md` §2.4).
 */
export function wordsOfValue(value: string): string {
  const lines = storedText(value).split('\n');
  return textOfDoc({ type: 'doc', content: lines.map((line) => ({ type: 'paragraph', ...(line ? { content: [{ type: 'text', text: line }] } : {}) })) });
}

/** Whether every value fits a cell's bound (`whiteboards.table_cell_too_long`). */
export function valuesFit(values: readonly (readonly string[])[]): boolean {
  return values.every((row) => row.every((value) => runeCount(value) <= MAX_TEXT_RUNES));
}

/**
 * How many rows and columns pasted values are read to at most (§7.5): a grid this large is said,
 * never cut, past a table's bounds. One more of each is read, so a grid past them is told by its
 * size (`isPastReading`) and offered nothing; the rest is not read, so no paste holds up the page.
 */
export const READ_ROWS = MAX_ROWS * 50;
export const READ_COLS = MAX_COLS * 50;

/** Whether values were read to a bound and their size is not known. */
export function isPastReading(values: readonly (readonly string[])[]): boolean {
  return values.length > READ_ROWS || widest(values) > READ_COLS;
}

/** The length of the longest row. */
function widest(rows: readonly (readonly unknown[])[]): number {
  let width = 0;
  for (const row of rows) if (row.length > width) width = row.length;
  return width;
}

/**
 * Tab-separated values as a spreadsheet writes them (§7.5): lines by CR LF or LF, cells by tab, a
 * cell in double quotes may hold tabs, line breaks and `""` for a quote. A byte order mark at the
 * start, a last empty line and one blank line after it are no row. Read to `READ_ROWS` and `READ_COLS` and one past.
 */
export function readTsv(source: string): string[][] {
  const text = source.startsWith('\uFEFF') ? source.slice(1) : source;
  const rows: string[][] = [];
  let row: string[] = [];
  let cell = '';
  let i = 0;
  let atStart = true;
  while (i < text.length && rows.length <= READ_ROWS) {
    const ch = text[i] as string;
    if (atStart && ch === '"') {
      // A quoted cell: up to the quote that is not doubled, then to the next tab or line.
      let j = i + 1;
      let value = '';
      let closed = false;
      while (j < text.length) {
        if (text[j] === '"') {
          if (text[j + 1] === '"') { value += '"'; j += 2; continue; }
          closed = true;
          j++;
          break;
        }
        value += text[j];
        j++;
      }
      const next = text[j];
      if (closed && (next === undefined || next === '\t' || next === '\n' || next === '\r')) {
        cell = value;
        i = j;
        atStart = false;
        continue;
      }
      // Not a quoted cell after all: the quote is a character of it.
    }
    if (ch === '\t') { if (row.length <= READ_COLS) row.push(cell); cell = ''; atStart = true; i++; continue; }
    if (ch === '\n' || ch === '\r') {
      if (row.length <= READ_COLS) row.push(cell);
      rows.push(row);
      row = [];
      cell = '';
      atStart = true;
      i += ch === '\r' && text[i + 1] === '\n' ? 2 : 1;
      continue;
    }
    cell += ch;
    atStart = false;
    i++;
  }
  if ((cell !== '' || row.length > 0) && rows.length <= READ_ROWS) { if (row.length <= READ_COLS) row.push(cell); rows.push(row); }
  // One blank line at the end, as some copies end in two line breaks; a row of empty cells, tabs between them, stays.
  // Only at the text's end: a blank line where the read stopped at its bound has more after it.
  if (i >= text.length && rows.length > 1 && rows.at(-1)?.length === 1 && rows.at(-1)?.[0] === '') rows.pop();
  return squared(rows);
}

/** Whether clipboard words read as a spreadsheet's: a tab in a line (§7.5). */
export function isTsv(text: string): boolean {
  return /\t/u.test(text);
}

/** A cell of an HTML table as read: its words, and how many columns and rows it spans. */
export interface SpannedCell { text: string; colspan?: number; rowspan?: number }

/**
 * An HTML table's grid (§7.5): each row's cells in order, a cell spanning columns or rows
 * repeating its words in each place it covers. The web app reads the cells (`DOMParser`); this
 * places them.
 */
export function gridOfRows(source: readonly (readonly SpannedCell[])[]): string[][] {
  // Read to the bounds and one past (`isPastReading`): a span is cut at them, so no paste holds up the page.
  const rows = source.slice(0, READ_ROWS + 1);
  const most = READ_COLS + 1;
  const grid: (string | undefined)[][] = rows.map(() => []);
  rows.forEach((cells, r) => {
    const here = grid[r] as (string | undefined)[];
    let c = 0;
    for (const cell of cells) {
      while (c < most && here[c] !== undefined) c++;
      if (c >= most) break;
      const across = Math.max(1, Math.min(most - c, Math.floor(cell.colspan ?? 1) || 1));
      const down = Math.max(1, Math.min(rows.length - r, Math.floor(cell.rowspan ?? 1) || 1));
      for (let dr = 0; dr < down; dr++) {
        const line = grid[r + dr] as (string | undefined)[];
        for (let dc = 0; dc < across; dc++) line[c + dc] = cell.text;
      }
      c += across;
    }
  });
  return squared(grid.map((row) => Array.from(row, (value) => value ?? '')));
}

/** Every row as long as the longest, filled with empty cells. */
function squared(rows: string[][]): string[][] {
  const width = widest(rows);
  for (const row of rows) while (row.length < width) row.push('');
  return rows;
}

/** Values as tab-separated values: a cell holding a tab, a line break or a quote is quoted. */
export function tsvOf(values: readonly (readonly string[])[]): string {
  return values.map((row) => row.map((value) => (/[\t\n\r"]/u.test(value) ? `"${value.replaceAll('"', '""')}"` : value)).join('\t')).join('\n');
}

const ESCAPED: Readonly<Record<string, string>> = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' };

/** Values as an HTML table, each value its text only, a line break a `br`. */
export function htmlTableOf(values: readonly (readonly string[])[]): string {
  const escape = (value: string) => value.replace(/[&<>"]/gu, (ch) => ESCAPED[ch] ?? ch).replace(/\r?\n/gu, '<br>');
  return `<table>${values.map((row) => `<tr>${row.map((value) => `<td>${escape(value)}</td>`).join('')}</tr>`).join('')}</table>`;
}

// --- Values put on the empty board in three ways (§7.5) --------------------------------------------

/** The three ways a grid of values lands on the empty board (`values_as`, `specification.md` §4.3). */
export type ValuesAs = 'TABLE' | 'NOTE_PER_ROW' | 'NOTE_PER_CELL';

/** How many objects each way puts, and whether a table can hold the grid at all. */
export function valuesCount(values: readonly (readonly string[])[]): { rows: number; cols: number; rowNotes: number; cellNotes: number; fitsTable: boolean } {
  const rows = values.length;
  const cols = widest(values);
  // Past a reading bound no note is offered (`isPastReading`): its millions of cells are not counted.
  if (rows > READ_ROWS || cols > READ_COLS) return { rows, cols, rowNotes: 0, cellNotes: 0, fitsTable: false };
  const rowNotes = values.filter((row) => row.some((value) => value.trim() !== '')).length;
  const cellNotes = values.reduce((n, row) => n + row.filter((value) => value.trim() !== '').length, 0);
  return { rows, cols, rowNotes, cellNotes, fitsTable: rows >= 1 && cols >= 1 && rows <= MAX_ROWS && cols <= MAX_COLS };
}

/** The gap between notes laid out as a grid, and a note's side. */
const NOTE_GAP = 24;
const NOTE_SIDE = 160;
const ROW_NOTES_ACROSS = 5;

/**
 * A grid of values as new objects centred at a point (§7.5): one table with the head row on, a
 * note per row holding its non-empty cells as lines, or a note per non-empty cell laid out as the grid.
 */
export function valuesAs(how: ValuesAs, values: readonly (readonly string[])[], at: { x: number; y: number }, newId: () => string, size = 14): Element[] {
  if (how === 'TABLE') {
    const cols = Math.max(1, ...values.map((row) => row.length));
    const grid = values.map((row) => Array.from({ length: cols }, (_, c) => wordsOfValue(row[c] ?? '')));
    const widths = Array.from({ length: cols }, () => NEW_COL_WIDTH);
    const width = NEW_COL_WIDTH * cols;
    const height = grid.length * leastRowHeight(size);
    return [{ id: newId(), kind: 'TABLE', x: Math.round(at.x - width / 2), y: Math.round(at.y - height / 2), width, height, rows: grid.length, cols, cells: grid, col_widths: widths }];
  }
  const step = NOTE_SIDE + NOTE_GAP;
  const notes: { r: number; c: number; text: string }[] = [];
  if (how === 'NOTE_PER_ROW') {
    const lines = values.map((row) => row.filter((value) => value.trim() !== '').map((value) => wordsOfValue(value.replace(/\r?\n/gu, ' '))))
      .filter((row) => row.length > 0);
    // One row of notes per five, in the rows' order.
    lines.forEach((row, i) => notes.push({ r: Math.floor(i / ROW_NOTES_ACROSS), c: i % ROW_NOTES_ACROSS, text: row.join('\n') }));
  } else {
    values.forEach((row, r) => row.forEach((value, c) => { if (value.trim() !== '') notes.push({ r, c, text: wordsOfValue(value) }); }));
  }
  const across = Math.max(1, ...notes.map((n) => n.c + 1));
  const down = Math.max(1, ...notes.map((n) => n.r + 1));
  const left = Math.round(at.x - (across * step - NOTE_GAP) / 2);
  const top = Math.round(at.y - (down * step - NOTE_GAP) / 2);
  return notes.map((n) => ({ id: newId(), kind: 'STICKY', x: left + n.c * step, y: top + n.r * step, width: NOTE_SIDE, height: NOTE_SIDE, text: n.text }));
}

/** A table's words as one line for a list or a screen reader: each row's filled cells, the rows apart. */
export function tableText(t: Element, chipName?: ChipName): string {
  return gridOf(t).map((row) => row.map((cell) => plainOf(cell, chipName, true).replace(/\s+/gu, ' ').trim()).filter(Boolean).join(', ')).filter(Boolean).join('; ');
}
