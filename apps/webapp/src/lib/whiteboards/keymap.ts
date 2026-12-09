// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Every key of the board and what it does (`specification-client.md` §2.7 R-6), pure so a test
 * reads it without a screen. Tab and Shift+Tab walk the objects and leave the board past either
 * end; Escape leads back; the space bar is the hand; Ctrl or ⌘ with A, Z, Y and D choose all, undo,
 * redo and duplicate, with + − 0 zoom and with F find on the board; Shift+1 and Shift+2 fit the board and the choice; the
 * arrows move the choice, with Alt they resize it, and with nothing chosen they move the board;
 * Shift+F10 opens the object's menu; `]` and `[` order the choice, with Shift to the front and the
 * back; Ctrl or ⌘ with G groups, with Shift+G ungroups; Delete takes it off; Enter edits or opens;
 * while a vote runs + and − give and take back a vote on the chosen object; N puts a note, and a
 * tool's letter chooses it, V the select tool at every time (§10.2); Ctrl or ⌘ with ' switches snap
 * to the grid (UC-CNV-01/33), with . Focus (UC-CNV-01/34). A reader's keys only look: choose all, open, the view, and the select
 * and hand tools.
 */

import type { ElementKind, Order } from '@hubtask/whiteboard';

import { toolOfKey, type DockTool } from './dock.ts';
import { tabTarget } from './keys.ts';

/** How far an arrow moves the choice, in board units; with Shift five times as far. */
export const NUDGE = 10;

export interface KeyInfo { key: string; shift: boolean; ctrl: boolean; meta: boolean; alt: boolean; code?: string; repeat?: boolean }

/** How far an arrow moves the board with nothing chosen, in screen pixels; with Shift five times as far. */
export const PAN_STEP = 50;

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
  /** A writer's board whose live document has not arrived: the keys that change it do nothing yet. */
  isConnecting?: boolean;
  /** A writer looks at a version: undo and redo are still the board's, to say why they do nothing. */
  isLooking?: boolean;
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
  | { id: 'link.open' }
  | { id: 'history.undo' }
  | { id: 'history.redo' }
  | { id: 'duplicate' }
  | { id: 'lock' }
  | { id: 'order'; how: Order }
  | { id: 'group' }
  | { id: 'ungroup' }
  | { id: 'move.by'; dx: number; dy: number }
  | { id: 'resize.by'; dw: number; dh: number }
  | { id: 'view.pan'; dx: number; dy: number }
  | { id: 'view.zoom_in' }
  | { id: 'view.zoom_out' }
  | { id: 'view.zoom_reset' }
  | { id: 'view.fit' }
  | { id: 'view.fit_chosen' }
  | { id: 'view.find' }
  | { id: 'menu.open' }
  | { id: 'remove' }
  | { id: 'edit' }
  | { id: 'vote.give' }
  | { id: 'vote.take' }
  | { id: 'note.put' }
  | { id: 'tool.pick'; tool: DockTool }
  | { id: 'snap' }
  /** A key the board takes from the browser and that does nothing here. */
  | { id: 'none' }
  /** A changing key while the live document has not arrived: the board only says that it waits (D-30). */
  | { id: 'waits' };

/** The acts that change the board: before the live document has arrived they only say so, the key still the board's. */
const CHANGES: ReadonlySet<KeyAct['id']> = new Set<KeyAct['id']>([
  'history.undo', 'history.redo', 'duplicate', 'lock', 'order', 'group', 'ungroup', 'move.by', 'resize.by', 'remove', 'edit', 'vote.give', 'vote.take', 'note.put',
]);

/**
 * Ctrl or ⌘ with . enters and leaves Focus (UC-CNV-01/34). By the character, as snap's key; the
 * board's element takes it rather than the canvas, so it acts from an island's button as well.
 */
export function isFocusKey(key: KeyInfo): boolean {
  // A held key repeats: only its first press toggles.
  return (key.ctrl || key.meta) && !key.alt && key.key === '.' && !key.repeat;
}

/** What a key does, and whether the browser's own act for it is kept from happening; undefined: nothing. */
export function keyAct(key: KeyInfo, s: KeyContext): { act: KeyAct; prevents: boolean } | undefined {
  const asked = actOf(key, s);
  return asked && s.isConnecting && CHANGES.has(asked.act.id) ? { act: { id: 'waits' }, prevents: asked.prevents } : asked;
}

function actOf(key: KeyInfo, s: KeyContext): { act: KeyAct; prevents: boolean } | undefined {
  if (s.isEditing) return undefined;
  const does = (act: KeyAct, prevents = true) => ({ act, prevents });
  if (key.key === 'Tab') {
    const target = tabTarget(s.order, s.selected[0], key.shift);
    // Past the last object (or before the first) Tab is the page's again: focus leaves the board.
    return target === undefined ? undefined : does({ id: 'choose.next', target });
  }
  // Esc always leads back (W-3): a tool to select, a choice to none, then out to the dock.
  if (key.key === 'Escape') return does({ id: 'escape', leavesBoard: s.selected.length === 0 && s.tool === 'select' }, false);
  if (key.key === ' ') return does({ id: 'hand.hold' });
  const mod = key.ctrl || key.meta;
  const letter = key.key.toLowerCase();
  /** Ctrl or ⌘ with the letter, with Shift only where the table says so, never with Alt. */
  const command = (wanted: string, shift = false) => mod && !key.alt && key.shift === shift && letter === wanted;
  if (command('a') && s.order.length > 0) return does({ id: 'choose.all' });
  // The browser's own zoom keys are the board's while the canvas has focus (§11.4).
  if (mod && !key.alt && (key.key === '+' || key.key === '=')) return does({ id: 'view.zoom_in' });
  if (mod && !key.alt && (key.key === '-' || key.key === '_')) return does({ id: 'view.zoom_out' });
  if (mod && !key.alt && key.key === '0') return does({ id: 'view.zoom_reset' });
  // By the key's place, so that Shift's character on any layout does not matter.
  if (key.shift && !mod && !key.alt && key.code === 'Digit1') return does({ id: 'view.fit' });
  if (key.shift && !mod && !key.alt && key.code === 'Digit2' && s.selected.length > 0) return does({ id: 'view.fit_chosen' });
  if ((key.key === 'F10' && key.shift && !mod && !key.alt) || key.key === 'ContextMenu') {
    return s.selected.length > 0 ? does({ id: 'menu.open' }) : undefined;
  }
  const arrows: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };
  const arrow = arrows[key.key];
  if (arrow && !mod && !key.alt && s.selected.length === 0) {
    const far = key.shift ? 5 : 1;
    return does({ id: 'view.pan', dx: arrow[0] * PAN_STEP * far, dy: arrow[1] * PAN_STEP * far });
  }
  // The browser's find is the board's while the canvas has focus, for a reader as for a writer (§12.4).
  if (command('f')) return does({ id: 'view.find' });
  if (key.key === 'Enter' && s.chosen === 'CARD') return does({ id: 'card.open' });
  if (key.key === 'Enter' && s.chosen === 'FILE') return does({ id: 'file.open' });
  if (key.key === 'Enter' && s.chosen === 'LINK') return does({ id: 'link.open' });
  if (!s.isWritable) {
    if (s.isLooking && command('z')) return does({ id: 'history.undo' });
    if (s.isLooking && (command('z', true) || command('y'))) return does({ id: 'history.redo' });
    // A reader keeps the tools that only look (§11.6): select and hand.
    const tool = mod ? undefined : toolOfKey(key.key, key.alt || key.shift);
    return tool === 'select' || tool === 'HAND' ? does({ id: 'tool.pick', tool }) : undefined;
  }
  if (command('z')) return does({ id: 'history.undo' });
  if (command('z', true) || command('y')) return does({ id: 'history.redo' });
  // By the character, Shift ignored: some layouts need Shift for the apostrophe.
  if (mod && !key.alt && key.key === '\'') return does({ id: 'snap' });
  if (command('d') && s.selected.length > 0) return does({ id: 'duplicate' });
  if (command('l', true) && s.selected.length > 0) return does({ id: 'lock' });
  if (command('g') && s.selected.length > 1) return does({ id: 'group' });
  if (command('g', true) && s.selected.length > 0) return does({ id: 'ungroup' });
  // Too few chosen, the keys still are the board's, not the browser's find next and previous (§11.4).
  if (command('g') || command('g', true)) return does({ id: 'none' });
  // By the character, before the order keys: on a German layout + is the key at `BracketRight`, and
  // during a vote it votes there (§11.4, the conflicts).
  if (s.isVoting && s.chosen !== undefined && !mod && !key.alt) {
    if (key.key === '+') return does({ id: 'vote.give' });
    if (key.key === '-' || key.key === '−') return does({ id: 'vote.take' });
  }
  // By the key's place: Shift's character differs by layout, and Ctrl [ is the sidebar's (§11.4).
  const bracket = key.code === 'BracketRight' ? 'up' : key.code === 'BracketLeft' ? 'down' : undefined;
  if (bracket && !mod && !key.alt && s.selected.length > 0) {
    return does({ id: 'order', how: bracket === 'up' ? (key.shift ? 'front' : 'forward') : key.shift ? 'back' : 'backward' });
  }
  const step = key.shift ? NUDGE * 5 : NUDGE;
  // Alt with the arrows resizes: the handles' keyboard way (WCAG 2.5.7).
  if (arrow && !mod && key.alt && s.selected.length > 0) return does({ id: 'resize.by', dw: arrow[0] * step, dh: arrow[1] * step });
  if (arrow && !mod && s.selected.length > 0) return does({ id: 'move.by', dx: arrow[0] * step, dy: arrow[1] * step });
  if ((key.key === 'Delete' || key.key === 'Backspace') && s.selected.length > 0) return does({ id: 'remove' });
  if (key.key === 'Enter' && s.chosen !== undefined) return does({ id: 'edit' });
  if (isModifiedLetter(key)) return undefined;
  if (letter === 'n') return does({ id: 'note.put' });
  const tool = toolOfKey(key.key, false);
  return tool ? does({ id: 'tool.pick', tool }) : undefined;
}
