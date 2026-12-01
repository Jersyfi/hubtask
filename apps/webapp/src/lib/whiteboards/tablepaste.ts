// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The values a spreadsheet put on the clipboard (`specification-client.md` §7.5): an HTML table's
 * cells read into an inert document - no script runs, nothing is loaded - and placed by their spans,
 * else tab-separated values. Undefined where the clipboard holds neither.
 */

import { READ_COLS, READ_ROWS, gridOfRows, isTsv, readTsv, type SpannedCell } from '@hubtask/whiteboard';

export function clipboardValues(html: string, plain: string): string[][] | undefined {
  if (/<table[\s>]/iu.test(html) && typeof DOMParser !== 'undefined') {
    const table = new DOMParser().parseFromString(html, 'text/html').querySelector('table');
    if (table) {
      const rows: SpannedCell[][] = [...table.querySelectorAll('tr')].slice(0, READ_ROWS + 1).map((tr) => [...tr.querySelectorAll(':scope > td, :scope > th')].slice(0, READ_COLS + 1).map((cell) => ({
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
