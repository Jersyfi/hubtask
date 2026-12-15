// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The keys of a chosen table cell (`specification-client.md` §7.3, §11.4): the arrows go to the
 * next cell and with Shift stretch a range, Tab and Shift+Tab walk the cells (Tab in the last adds a
 * row), Enter or a typed character edits - the space bar stays the board's hand - Delete clears the range, Escape goes back to the table,
 * Alt with ← or → narrows or widens the cell's column, with Shift five times as far. A reader's
 * keys only look. Pure, so the keymap's tests read it without a screen; a key it does not take is
 * the board's.
 */

import type { KeyInfo } from './keymap.ts';

export type CellAct =
  | { id: 'cell.move'; dRow: number; dCol: number; extend: boolean }
  | { id: 'cell.next'; back: boolean }
  | { id: 'cell.edit'; typed: string }
  | { id: 'cell.clear' }
  | { id: 'cell.leave' }
  | { id: 'cell.width'; by: number }
  /** A key the cell takes so the board's does not act, and that does nothing on a cell. */
  | { id: 'cell.none' };

/** What a key does on a chosen cell; undefined: the board's keys decide. */
export function cellKeyAct(key: KeyInfo, isWritable: boolean): CellAct | undefined {
  const mod = key.ctrl || key.meta;
  const arrows: Record<string, [number, number]> = { ArrowLeft: [0, -1], ArrowRight: [0, 1], ArrowUp: [-1, 0], ArrowDown: [1, 0] };
  const arrow = arrows[key.key];
  if (arrow && !mod && key.alt) {
    // The column's width by a step, with Shift by five (§7.4, §11.4); ↑ and ↓ do nothing on a cell -
    // the board's resize of the table would be a key the cell's row does not hold.
    if (!isWritable || arrow[1] === 0) return { id: 'cell.none' };
    return { id: 'cell.width', by: arrow[1] * (key.shift ? 5 : 1) };
  }
  if (arrow && !mod) return { id: 'cell.move', dRow: arrow[0], dCol: arrow[1], extend: key.shift };
  if (key.key === 'Tab' && !mod && !key.alt) return { id: 'cell.next', back: key.shift };
  if (key.key === 'Escape') return { id: 'cell.leave' };
  if (!isWritable) return undefined;
  if (key.key === 'Enter' && !mod && !key.alt && !key.shift) return { id: 'cell.edit', typed: '' };
  if ((key.key === 'Delete' || key.key === 'Backspace') && !mod && !key.alt) return { id: 'cell.clear' };
  // One character typed, as a person types it (AltGr reports Ctrl and Alt on some layouts): it starts the
  // words. Not the space bar: held, it is the board's hand (§11.4), and a tap of it does nothing.
  if ([...key.key].length === 1 && key.key !== ' ' && !(mod && !key.alt) && /\S/u.test(key.key)) return { id: 'cell.edit', typed: key.key };
  return undefined;
}
