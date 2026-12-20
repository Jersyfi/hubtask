// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The values a spreadsheet put on the clipboard (`specification-client.md` §7.5): an HTML table's
 * cells read into an inert document - no script runs, nothing is loaded - each cell's words with its
 * line breaks, and placed by their spans, else tab-separated values. Undefined where the clipboard holds neither.
 */

import { READ_COLS, READ_ROWS, gridOfRows, isTsv, readTsv, type SpannedCell } from '@hubtask/whiteboard';

export function clipboardValues(html: string, plain: string): string[][] | undefined {
  if (/<table[\s>]/iu.test(html) && typeof DOMParser !== 'undefined') {
    const table = new DOMParser().parseFromString(html, 'text/html').querySelector('table');
    if (table) {
      // The table's own rows and cells: a table nested in a cell is that cell's words, not rows of this one.
      // Only the bounded count is taken from the live collections; a copy of all would come first.
      const first = <T>(all: { length: number; item(index: number): T | null }, most: number) => Array.from({ length: Math.min(all.length, most) }, (_, i) => all.item(i) as T);
      const rows: SpannedCell[][] = first(table.rows, READ_ROWS + 1).map((tr) => first(tr.cells, READ_COLS + 1).map((cell) => ({
        text: wordsOf(cell),
        colspan: Number(cell.getAttribute('colspan') ?? 1),
        rowspan: Number(cell.getAttribute('rowspan') ?? 1),
      })));
      const grid = gridOfRows(rows);
      if (grid.length > 0 && grid.some((row) => row.length > 0)) return grid;
    }
  }
  if (isTsv(plain)) return readTsv(plain);
  return undefined;
}

/** Elements whose end is a line's end, as a browser draws them. */
const BLOCKS = new Set(['ADDRESS', 'BLOCKQUOTE', 'DD', 'DIV', 'DL', 'DT', 'FIGCAPTION', 'FIGURE', 'H1', 'H2', 'H3', 'H4', 'H5', 'H6', 'HR', 'LI', 'OL', 'P', 'PRE', 'SECTION', 'TABLE', 'TR', 'UL']);

/**
 * A cell's words as it is drawn, not its bare characters: `br` and the end of a block such as a
 * paragraph break the line, and a run of white space in the markup is one space, as the browser
 * draws it (a `pre` keeps its own). Each line is trimmed and empty lines at either end dropped.
 */
function wordsOf(cell: Element): string {
  let out = '';
  const walk = (node: Node, isPre: boolean) => {
    for (const child of node.childNodes) {
      if (child.nodeType === Node.TEXT_NODE) out += isPre ? child.nodeValue ?? '' : (child.nodeValue ?? '').replace(/\s+/gu, ' ');
      else if (child instanceof Element) {
        if (child.tagName === 'BR') { out += '\n'; continue; }
        // The cells of a row of a nested table stand side by side: a space between them.
        if ((child.tagName === 'TD' || child.tagName === 'TH') && out !== '' && !/\s$/u.test(out)) out += ' ';
        const isBlock = BLOCKS.has(child.tagName);
        if (isBlock && out !== '' && !out.endsWith('\n')) out += '\n';
        walk(child, isPre || child.tagName === 'PRE');
        if (isBlock && !out.endsWith('\n')) out += '\n';
      }
    }
  };
  walk(cell, false);
  const lines = out.split('\n').map((line) => line.trim());
  while (lines.length > 0 && lines[0] === '') lines.shift();
  while (lines.length > 0 && lines.at(-1) === '') lines.pop();
  return lines.join('\n');
}
