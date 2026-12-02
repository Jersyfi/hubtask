// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The notes as values (`specification-client.md` §9.5): RFC 4180, UTF-8 with a byte-order mark so
 * a spreadsheet reads the umlauts, three columns - words, colour, frame. No author: the saved
 * scene stores none.
 */

import { withinFrame } from './geometry.ts';
import type { Element } from './scene.ts';

export interface NoteRow { words: string; colour: string; frame: string }

/** What a spreadsheet reads as the start of a formula; such a field gets an apostrophe before it (§9.5). */
const FORMULA = /^[=+\-@\t\r]/u;

/** A signed number alone - `-5`, `+3,5`, `-1.200,50` - computes nothing, so it keeps its sign bare. */
const SIGNED_NUMBER = /^[+-]\d+(?:[.,]\d+)*$/u;

const field = (raw: string) => {
  const value = FORMULA.test(raw) && !SIGNED_NUMBER.test(raw) ? `'${raw}` : raw;
  return /[",\r\n]/u.test(value) ? `"${value.replaceAll('"', '""')}"` : value;
};

/** The rows under a head row, each line ended by CRLF. */
export function notesCsv(head: NoteRow, rows: readonly NoteRow[]): string {
  return `\uFEFF${[head, ...rows].map((row) => `${field(row.words)},${field(row.colour)},${field(row.frame)}\r\n`).join('')}`;
}

const reading = (a: Element, b: Element) => a.y - b.y || a.x - b.x || a.id.localeCompare(b.id);

/**
 * The notes in reading order, each with the name of the first frame in reading order that holds
 * it on the board given - also where `within` narrows the notes to a part that leaves the frame out.
 */
export function notesOf(board: readonly Element[], within?: ReadonlySet<string>): { note: Element; frame: string }[] {
  const holders = new Map<string, string>();
  for (const frame of board.filter((e) => e.kind === 'FRAME').sort(reading)) {
    for (const e of withinFrame(board, frame)) if (!holders.has(e.id)) holders.set(e.id, frame.text ?? '');
  }
  return board.filter((e) => e.kind === 'STICKY' && (!within || within.has(e.id))).sort(reading).map((note) => ({ note, frame: holders.get(note.id) ?? '' }));
}
