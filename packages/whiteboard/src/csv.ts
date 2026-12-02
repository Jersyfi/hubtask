// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The notes as values (`specification-client.md` §9.5): RFC 4180, UTF-8 with a byte-order mark so
 * a spreadsheet reads the umlauts, three columns - words, colour, frame. No author: the saved
 * scene stores none.
 */

export interface NoteRow { words: string; colour: string; frame: string }

/** What a spreadsheet reads as the start of a formula; such a field gets an apostrophe before it (§9.5). */
const FORMULA = /^[=+\-@\t\r]/u;

const field = (raw: string) => {
  const value = FORMULA.test(raw) ? `'${raw}` : raw;
  return /[",\r\n]/u.test(value) ? `"${value.replaceAll('"', '""')}"` : value;
};

/** The rows under a head row, each line ended by CRLF. */
export function notesCsv(head: NoteRow, rows: readonly NoteRow[]): string {
  return `﻿${[head, ...rows].map((row) => `${field(row.words)},${field(row.colour)},${field(row.frame)}\r\n`).join('')}`;
}
