// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The values a spreadsheet put on the clipboard (`specification-client.md` §7.5): an HTML table's
 * cells read into an inert document - no script runs, nothing is loaded - and placed by their spans,
 * else tab-separated values. Undefined where the clipboard holds neither.
 */

import { MAX_COLS, MAX_ROWS, gridOfRows, isTsv, readTsv, type SpannedCell } from '@hubtask/whiteboard';

/** How many rows and columns an HTML table is read to at most: a grid this large is said, never cut, past a table's bounds. */
const READ_ROWS = MAX_ROWS * 50;
const READ_COLS = MAX_COLS * 50;

export function clipboardValues(html: string, plain: string): string[][] | undefined {
  if (/<table[\s>]/iu.test(html) && typeof DOMParser !== 'undefined') {
    const table = new DOMParser().parseFromString(html, 'text/html').querySelector('table');
    if (table) {
      const rows: SpannedCell[][] = [...table.querySelectorAll('tr')].slice(0, READ_ROWS).map((tr) => [...tr.querySelectorAll(':scope > td, :scope > th')].slice(0, READ_COLS).map((cell) => ({
        text: (cell.textContent ?? '').trim(),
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
