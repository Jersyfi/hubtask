// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Every key of the board and what it does (`specification-client.md` §2.7 R-6), pure so a test
 * reads it without a screen. Tab and Shift+Tab walk the objects and leave the board past either
 * end; Escape leads back; the space bar is the hand; Ctrl or ⌘ with A, Z, Y and D choose all, undo,
 * redo and duplicate; the arrows move the choice; Delete takes it off; Enter edits or opens; V
 * votes, N puts a note, and a tool's letter chooses it. A reader's keys only look: choose all, open,
 * and the select and hand tools.
 */

import type { ElementKind } from '@hubtask/whiteboard';

import { toolOfKey, type DockTool } from './dock.ts';
import { tabTarget } from './keys.ts';

/** How far an arrow moves the choice, in board units; with Shift five times as far. */
export const NUDGE = 10;

export interface KeyInfo { key: string; shift: boolean; ctrl: boolean; meta: boolean; alt: boolean }

export interface KeyContext {
  isWritable: boolean;
  /** The words of an object stand in the editing field: its keys are the field's. */
  isEditing: boolean;
  /** The objects Tab walks, in drawing order. */
  order: readonly string[];
  selected: readonly string[];
  /** The kind of the one chosen object, if one alone is chosen. */
  chosen: ElementKind | string | undefined;
  tool: string;
  isVoting: boolean;
}

/**
 * A letter pressed with Ctrl, ⌘, Shift or Alt. Only letters: a character key such as `+`, `]` or
 * `?` needs Shift or AltGr (which reports Ctrl and Alt) on some layouts to be typed at all.
 */
export function isModifiedLetter(key: KeyInfo): boolean {
  return /^\p{L}$/u.test(key.key) && (key.ctrl || key.meta || key.shift || key.alt);
}

export type KeyAct =
  | { id: 'choose.next'; target: string }
  | { id: 'escape'; leavesBoard: boolean }
  | { id: 'hand.hold' }
  | { id: 'choose.all' }
  | { id: 'card.open' }
  | { id: 'file.open' }
  | { id: 'history.undo' }
  | { id: 'history.redo' }
  | { id: 'card.tick' }
  | { id: 'duplicate' }
  | { id: 'move.by'; dx: number; dy: number }
  | { id: 'remove' }
  | { id: 'edit' }
  | { id: 'vote' }
  | { id: 'note.put' }
  | { id: 'tool.pick'; tool: DockTool };

/** What a key does, and whether the browser's own act for it is kept from happening; undefined: nothing. */
export function keyAct(key: KeyInfo, s: KeyContext): { act: KeyAct; prevents: boolean } | undefined {
  if (s.isEditing) return undefined;
  const does = (act: KeyAct, prevents = true) => ({ act, prevents });
  if (key.key === 'Tab') {
    const target = tabTarget(s.order, s.selected[0], key.shift);
    // Past the last object (or before the first) Tab is the page's again: focus leaves the board.
    return target === undefined ? undefined : does({ id: 'choose.next', target });
  }
  // Esc always leads back (W-3): a tool to select, a choice to none, then out to the dock.
  if (key.key === 'Escape') return does({ id: 'escape', leavesBoard: s.selected.length === 0 && s.tool === 'select' }, false);
  if (key.key === ' ' && !(s.isWritable && s.chosen === 'CARD')) return does({ id: 'hand.hold' });
  const mod = key.ctrl || key.meta;
  const letter = key.key.toLowerCase();
  /** Ctrl or ⌘ with the letter, with Shift only where the table says so, never with Alt. */
  const command = (wanted: string, shift = false) => mod && !key.alt && key.shift === shift && letter === wanted;
  if (command('a') && s.order.length > 0) return does({ id: 'choose.all' });
  if (key.key === 'Enter' && s.chosen === 'CARD') return does({ id: 'card.open' });
  if (key.key === 'Enter' && s.chosen === 'FILE') return does({ id: 'file.open' });
  if (!s.isWritable) {
    // A reader keeps the tools that only look (§11.6): select and hand.
    const tool = mod ? undefined : toolOfKey(key.key, key.alt || key.shift);
    return tool === 'select' || tool === 'HAND' ? does({ id: 'tool.pick', tool }) : undefined;
  }
  if (command('z')) return does({ id: 'history.undo' });
  if (command('z', true) || command('y')) return does({ id: 'history.redo' });
  if (key.key === ' ' && s.chosen === 'CARD') return does({ id: 'card.tick' });
  if (command('d') && s.selected.length > 0) return does({ id: 'duplicate' });
  const step = key.shift ? NUDGE * 5 : NUDGE;
  const moves: Record<string, [number, number]> = { ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, -step], ArrowDown: [0, step] };
  const by = moves[key.key];
  // Alt+arrows move as the arrows do until they resize, with the selection's handles (§11.4).
  if (by && !mod && s.selected.length > 0) return does({ id: 'move.by', dx: by[0], dy: by[1] });
  if ((key.key === 'Delete' || key.key === 'Backspace') && s.selected.length > 0) return does({ id: 'remove' });
  if (key.key === 'Enter' && s.chosen !== undefined) return does({ id: 'edit' });
  if (isModifiedLetter(key)) return undefined;
  if (letter === 'v' && s.chosen !== undefined && s.isVoting) return does({ id: 'vote' });
  if (letter === 'n') return does({ id: 'note.put' });
  const tool = toolOfKey(key.key, false);
  return tool ? does({ id: 'tool.pick', tool }) : undefined;
}
