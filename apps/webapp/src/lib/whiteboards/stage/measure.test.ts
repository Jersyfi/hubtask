// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The board's layouts are kept per object and measured only for words drawn as words
// (specification-client.md §4.2, §4.7).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element } from '@hubtask/whiteboard';

import { Layouts, measurer } from './measure.ts';

const note: Element = { id: 'n', kind: 'STICKY', x: 0, y: 0, width: 200, height: 160, text: 'Mittwoch ohne Termine ab Sprint 25' };

test('a layout is kept per object until its words, size, alignment or inner width change; a move keeps it', () => {
  const layouts = new Layouts();
  const first = layouts.layout(note, 'words');
  assert.equal(layouts.layout({ ...note, x: 400, y: 300 }, 'words'), first, 'a moved note was laid out again');
  assert.equal(layouts.layout({ ...note, height: 400 }, 'words'), first, 'a taller note of the same width was laid out again');
  assert.notEqual(layouts.layout({ ...note, width: 120 }, 'words'), first);
  assert.notEqual(layouts.layout({ ...note, width: 120, text_size: 18 }, 'words'), layouts.layout({ ...note, width: 120 }, 'words'));
});

test('far out the bars are laid out by an estimate: a font that arrives lays out the words again, never the bars', () => {
  const layouts = new Layouts();
  const words = layouts.layout(note, 'words');
  const bars = layouts.layout(note, 'bars');
  measurer.forget();
  assert.notEqual(layouts.layout(note, 'words'), words, 'the words kept a layout measured with the font before');
  assert.equal(layouts.layout(note, 'bars'), bars, 'the bars were laid out again for a font');
  assert.equal(bars.lines[0]?.width, [...'Mittwoch ohne Termine ab'].length * 14 * 0.5, 'a bar is half a size a character wide');
});

test('an object that leaves the board leaves its layouts behind', () => {
  const layouts = new Layouts();
  const first = layouts.layout(note, 'words');
  layouts.layout(note, 'bars');
  layouts.prune((id) => id !== note.id);
  assert.notEqual(layouts.layout(note, 'words'), first, 'laid out anew: nothing was kept for it');
  const kept = layouts.layout(note, 'words');
  layouts.prune((id) => id === note.id);
  assert.equal(layouts.layout(note, 'words'), kept, 'what is still on the board keeps its layout');
});

test('a table changed in one cell or one column lays out only those cells again; the others keep their layout (§7.2)', () => {
  const layouts = new Layouts();
  const cells = Array.from({ length: 4 }, (_, r) => Array.from({ length: 3 }, (__, c) => `Row ${r} column ${c}`));
  const table: Element = { id: 't', kind: 'TABLE', x: 0, y: 0, width: 360, height: 140, rows: 4, cols: 3, col_widths: [120, 120, 120], cells };
  const first = layouts.table(table, 'words');
  const typed = { ...table, cells: cells.map((row, r) => row.map((cell, c) => (r === 2 && c === 1 ? `${cell} and more` : cell))) };
  const second = layouts.table(typed, 'words');
  for (let r = 0; r < 4; r += 1) {
    for (let c = 0; c < 3; c += 1) {
      const same = second.cells[r]?.[c] === first.cells[r]?.[c];
      assert.equal(same, !(r === 2 && c === 1), `cell ${r}:${c} ${same ? 'kept' : 'laid out again'}`);
    }
  }
  const wider = layouts.table({ ...typed, col_widths: [120, 200, 120], width: 440 }, 'words');
  for (let r = 0; r < 4; r += 1) {
    assert.equal(wider.cells[r]?.[0], second.cells[r]?.[0], `cell ${r}:0 of a column that kept its width was laid out again`);
    assert.notEqual(wider.cells[r]?.[1], second.cells[r]?.[1]);
  }
  // The table's own size and alignment lay every cell out again.
  assert.notEqual(layouts.table({ ...typed, text_size: 18 }, 'words').cells[0]?.[0], second.cells[0]?.[0]);
});
