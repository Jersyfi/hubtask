// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Every keyboard shortcut of the web app, once (UC-WRK-27 check 3), and which press means which of
 * the global ones.
 *
 * **One list.** *Help and shortcuts* draws it, the palette draws a row's key from it, and the frame's
 * listener asks `intentOf` - so the key a reader is shown and the key that works are the same
 * entry. The list and rank keys on a list or a board are handled where they act (`rankIntent` in
 * the design system, the selection in the list); they are listed here so a reader can find them.
 *
 * **`⌘K` and `Ctrl K` both, everywhere.** The web build cannot tell a Mac from anything else
 * without reading the platform at run time, which this client does not do (design-system.md §6,
 * "width is not platform"); so both work on every system and both are shown. `⌘K` acts in a text field too. `Ctrl K` does
 * not: in a field it is the field's own key on some systems, and that is the one thing given up.
 *
 * **A single character acts only where nothing is being typed** (WCAG 2.1.4): `/` and `?` in a
 * field type themselves, and so they do in a menu, a listbox or a grid, whose keys are their own.
 *
 * Pure, and tested beside itself; `shortcuts.svelte.ts` listens.
 */

/** Where a shortcut applies, which is how *Help and shortcuts* groups them. */
export type Scope = 'everywhere' | 'palette' | 'list' | 'selection' | 'board';

/**
 * Where on a board a key acts (`specification-client.md` §11.4, its *Where* column): the headings
 * of the board's part of *Help and shortcuts*.
 */
export type BoardPlace = 'tools' | 'board' | 'chosen' | 'cell' | 'find' | 'writing' | 'frames' | 'presenting';

export interface Shortcut {
  readonly id: string;
  readonly scope: Scope;
  /** What it does, as a message code. */
  readonly code: string;
  /** The keys as drawn, each a way to press it. Key names, not sentences. */
  readonly drawn: readonly string[];
  /** The same as `aria-keyshortcuts` writes them. */
  readonly aria: readonly string[];
  /** On a board, where it acts. */
  readonly place?: BoardPlace;
}

/** A key of the board: one entry of the one list, under the board's scope. */
const board = (id: string, place: BoardPlace, drawn: readonly string[], aria: readonly string[]): Shortcut =>
  ({ id: `board.${id}`, scope: 'board', place, code: `app.shortcuts.board_${id.replace(/\./g, '_')}`, drawn, aria });

/**
 * The board's keys that exist today, as `specification-client.md` §11.4 holds them; a family that
 * builds a new act adds its key here. A way to press is its keys apart by spaces, each drawn as its
 * own key, as the `keys` scene draws them. The tools' letters are `dock.ts`'s, and the canvas's keydown
 * (`keymap.ts`) is what acts on them.
 */
export const BOARD_SHORTCUTS: readonly Shortcut[] = [
  board('tool.select', 'tools', ['V'], ['V']),
  board('tool.hand', 'tools', ['H'], ['H']),
  board('tool.sticky', 'tools', ['N'], ['N']),
  board('tool.shape', 'tools', ['R'], ['R']),
  board('tool.text', 'tools', ['T'], ['T']),
  board('tool.connector', 'tools', ['L'], ['L']),
  board('tool.frame', 'tools', ['F'], ['F']),
  board('tool.stroke', 'tools', ['P'], ['P']),
  board('tool.highlighter', 'tools', ['M'], ['M']),
  board('tool.eraser', 'tools', ['E'], ['E']),
  board('tool.comment', 'tools', ['C'], ['C']),
  board('hand.hold', 'tools', ['Space'], ['Space']),
  board('escape', 'board', ['Esc'], ['Escape']),
  board('choose.next', 'board', ['Tab', 'Shift Tab'], ['Tab', 'Shift+Tab']),
  board('choose.all', 'board', ['⌘ A', 'Ctrl A'], ['Meta+A', 'Control+A']),
  board('clipboard.copy', 'board', ['⌘ C', 'Ctrl C'], ['Meta+C', 'Control+C']),
  board('clipboard.cut', 'board', ['⌘ X', 'Ctrl X'], ['Meta+X', 'Control+X']),
  board('clipboard.paste', 'board', ['⌘ V', 'Ctrl V'], ['Meta+V', 'Control+V']),
  board('duplicate', 'board', ['⌘ D', 'Ctrl D'], ['Meta+D', 'Control+D']),
  board('history.undo', 'board', ['⌘ Z', 'Ctrl Z'], ['Meta+Z', 'Control+Z']),
  board('history.redo', 'board', ['⌘ Shift Z', 'Ctrl Shift Z', '⌘ Y', 'Ctrl Y'], ['Meta+Shift+Z', 'Control+Shift+Z', 'Meta+Y', 'Control+Y']),
  board('view.zoom_in', 'board', ['⌘ +', 'Ctrl +'], ['Meta+Plus', 'Control+Plus']),
  board('view.zoom_out', 'board', ['⌘ −', 'Ctrl −'], ['Meta+-', 'Control+-']),
  board('view.zoom_reset', 'board', ['⌘ 0', 'Ctrl 0'], ['Meta+0', 'Control+0']),
  board('view.fit', 'board', ['Shift 1'], ['Shift+1']),
  board('view.fit_chosen', 'board', ['Shift 2'], ['Shift+2']),
  board('view.find', 'board', ['⌘ F', 'Ctrl F'], ['Meta+F', 'Control+F']),
  board('snap', 'board', ['⌘ \'', 'Ctrl \''], ['Meta+\'', 'Control+\'']),
  board('focus', 'board', ['⌘ .', 'Ctrl .'], ['Meta+.', 'Control+.']),
  board('view.pan', 'board', ['←↑↓→', 'Shift ←↑↓→'], ['ArrowLeft', 'ArrowUp', 'ArrowRight', 'ArrowDown', 'Shift+ArrowLeft', 'Shift+ArrowUp', 'Shift+ArrowRight', 'Shift+ArrowDown']),
  board('edit', 'chosen', ['Enter'], ['Enter']),
  board('remove', 'chosen', ['Delete', 'Backspace'], ['Delete', 'Backspace']),
  board('move.step', 'chosen', ['←↑↓→'], ['ArrowLeft', 'ArrowUp', 'ArrowRight', 'ArrowDown']),
  board('move.far', 'chosen', ['Shift ←↑↓→'], ['Shift+ArrowLeft', 'Shift+ArrowUp', 'Shift+ArrowRight', 'Shift+ArrowDown']),
  board('resize.step', 'chosen', ['Alt ←↑↓→'], ['Alt+ArrowLeft', 'Alt+ArrowUp', 'Alt+ArrowRight', 'Alt+ArrowDown']),
  board('resize.far', 'chosen', ['Alt Shift ←↑↓→'], ['Alt+Shift+ArrowLeft', 'Alt+Shift+ArrowUp', 'Alt+Shift+ArrowRight', 'Alt+Shift+ArrowDown']),
  board('lock', 'chosen', ['⌘ Shift L', 'Ctrl Shift L'], ['Meta+Shift+L', 'Control+Shift+L']),
  board('menu.open', 'chosen', ['Shift F10', 'Menu'], ['Shift+F10', 'ContextMenu']),
  board('vote.give', 'chosen', ['+'], ['+']),
  board('vote.take', 'chosen', ['−'], ['-']),
  board('order.forward', 'chosen', [']'], [']']),
  board('order.backward', 'chosen', ['['], ['[']),
  board('order.front', 'chosen', ['Shift ]'], ['Shift+]']),
  board('order.back', 'chosen', ['Shift ['], ['Shift+[']),
  board('group', 'chosen', ['⌘ G', 'Ctrl G'], ['Meta+G', 'Control+G']),
  board('ungroup', 'chosen', ['⌘ Shift G', 'Ctrl Shift G'], ['Meta+Shift+G', 'Control+Shift+G']),
  board('cell.move', 'cell', ['←↑↓→'], ['ArrowLeft', 'ArrowUp', 'ArrowRight', 'ArrowDown']),
  board('cell.range', 'cell', ['Shift ←↑↓→'], ['Shift+ArrowLeft', 'Shift+ArrowUp', 'Shift+ArrowRight', 'Shift+ArrowDown']),
  board('cell.next', 'cell', ['Tab', 'Shift Tab'], ['Tab', 'Shift+Tab']),
  board('cell.edit', 'cell', ['Enter'], ['Enter']),
  board('cell.clear', 'cell', ['Delete', 'Backspace'], ['Delete', 'Backspace']),
  board('cell.leave', 'cell', ['Esc'], ['Escape']),
  board('cell.width', 'cell', ['Alt ←', 'Alt →', 'Alt Shift ←', 'Alt Shift →'], ['Alt+ArrowLeft', 'Alt+ArrowRight', 'Alt+Shift+ArrowLeft', 'Alt+Shift+ArrowRight']),
  board('find.next', 'find', ['Enter'], ['Enter']),
  board('find.previous', 'find', ['Shift Enter'], ['Shift+Enter']),
  board('find.close', 'find', ['Esc'], ['Escape']),
  board('field.line', 'writing', ['Enter'], ['Enter']),
  board('field.done', 'writing', ['Esc'], ['Escape']),
  board('field.bold', 'writing', ['⌘ B', 'Ctrl B'], ['Meta+B', 'Control+B']),
  board('field.italic', 'writing', ['⌘ I', 'Ctrl I'], ['Meta+I', 'Control+I']),
  board('field.strike', 'writing', ['⌘ Shift S', 'Ctrl Shift S'], ['Meta+Shift+S', 'Control+Shift+S']),
  board('field.bullets', 'writing', ['⌘ Shift 8', 'Ctrl Shift 8'], ['Meta+Shift+8', 'Control+Shift+8']),
  board('field.numbers', 'writing', ['⌘ Shift 7', 'Ctrl Shift 7'], ['Meta+Shift+7', 'Control+Shift+7']),
  board('field.link', 'writing', ['⌘ K', 'Ctrl K'], ['Meta+K', 'Control+K']),
  board('field.child', 'writing', ['Tab'], ['Tab']),
  board('field.sibling', 'writing', ['⌘ Enter', 'Ctrl Enter'], ['Meta+Enter', 'Control+Enter']),
  board('frames.up', 'frames', ['Alt ↑'], ['Alt+ArrowUp']),
  board('frames.down', 'frames', ['Alt ↓'], ['Alt+ArrowDown']),
  board('present.next', 'presenting', ['→', 'Space', 'PageDown'], ['ArrowRight', 'Space', 'PageDown']),
  board('present.previous', 'presenting', ['←', 'PageUp'], ['ArrowLeft', 'PageUp']),
  board('present.first', 'presenting', ['Home'], ['Home']),
  board('present.last', 'presenting', ['End'], ['End']),
  board('present.end', 'presenting', ['Esc'], ['Escape']),
];

export const SHORTCUTS: readonly Shortcut[] = [
  { id: 'palette', scope: 'everywhere', code: 'app.shortcuts.palette', drawn: ['⌘K', 'Ctrl K', '/'], aria: ['Meta+K', 'Control+K', '/'] },
  { id: 'help', scope: 'everywhere', code: 'app.shortcuts.help', drawn: ['?'], aria: ['Shift+?'] },
  { id: 'capture', scope: 'everywhere', code: 'app.shortcuts.capture', drawn: ['C', 'Q'], aria: ['C', 'Q'] },
  { id: 'star', scope: 'everywhere', code: 'app.shortcuts.star', drawn: ['S'], aria: ['S'] },
  { id: 'sidebar', scope: 'everywhere', code: 'app.shortcuts.sidebar', drawn: ['Ctrl ['], aria: ['Control+['] },
  { id: 'palette-move', scope: 'palette', code: 'app.shortcuts.palette_move', drawn: ['↑', '↓'], aria: ['ArrowUp', 'ArrowDown'] },
  { id: 'palette-enter', scope: 'palette', code: 'app.shortcuts.palette_enter', drawn: ['Enter'], aria: ['Enter'] },
  { id: 'palette-escape', scope: 'palette', code: 'app.shortcuts.palette_escape', drawn: ['Esc'], aria: ['Escape'] },
  { id: 'rank-step', scope: 'list', code: 'app.shortcuts.rank_step', drawn: ['Alt ↑', 'Alt ↓'], aria: ['Alt+ArrowUp', 'Alt+ArrowDown'] },
  { id: 'rank-end', scope: 'list', code: 'app.shortcuts.rank_end', drawn: ['Alt Shift ↑', 'Alt Shift ↓'], aria: ['Alt+Shift+ArrowUp', 'Alt+Shift+ArrowDown'] },
  { id: 'select-one', scope: 'selection', code: 'app.shortcuts.select_one', drawn: ['Ctrl click', '⌘ click'], aria: [] },
  { id: 'select-range', scope: 'selection', code: 'app.shortcuts.select_range', drawn: ['Shift click'], aria: [] },
  { id: 'select-end', scope: 'selection', code: 'app.shortcuts.select_end', drawn: ['Esc'], aria: ['Escape'] },
  ...BOARD_SHORTCUTS,
];

/**
 * The keys drawn by a word that is named in the reader's language (the `keys` scene draws
 * Leertaste and Entf), as message codes; every other key is drawn as it stands.
 * `aria-keyshortcuts` keeps the standard names.
 */
const KEY_NAMES: Readonly<Record<string, string>> = {
  Space: 'app.shortcuts.key_space',
  Delete: 'app.shortcuts.key_delete',
  Backspace: 'app.shortcuts.key_backspace',
  Menu: 'app.shortcuts.key_menu',
  PageDown: 'app.shortcuts.key_page_down',
  PageUp: 'app.shortcuts.key_page_up',
  Home: 'app.shortcuts.key_home',
  End: 'app.shortcuts.key_end',
};

/** The message code that names a drawn key, or undefined for a key drawn as it stands. */
export function keyNameCode(key: string): string | undefined {
  return Object.hasOwn(KEY_NAMES, key) ? KEY_NAMES[key] : undefined;
}

/** The keys of a shortcut as drawn; nothing for an id the list does not hold. */
export function drawnKeysOf(id: string): readonly string[] {
  return SHORTCUTS.find((each) => each.id === id)?.drawn ?? [];
}

/** The keys of a shortcut as `aria-keyshortcuts` writes them. */
export function ariaKeysOf(id: string): readonly string[] {
  return SHORTCUTS.find((each) => each.id === id)?.aria ?? [];
}

/** What a global press means: open or close the palette, help, the capture field, or star the place. */
export type Intent = 'palette' | 'help' | 'capture' | 'star';

/** The parts of a key press the decision reads - a `KeyboardEvent` is one. */
export interface Press {
  readonly key: string;
  readonly code?: string;
  readonly metaKey: boolean;
  readonly ctrlKey: boolean;
  readonly altKey: boolean;
  readonly shiftKey: boolean;
  readonly isComposing?: boolean;
  readonly defaultPrevented?: boolean;
  getModifierState?(key: string): boolean;
}

/** Where the press happened, as far as it matters. */
export interface Where {
  /** Focus is in something a person types into. */
  readonly isTextField: boolean;
  /** Focus is inside a menu, a listbox, a select (a combobox) or a grid, whose keys are their own. */
  readonly isInWidget: boolean;
  /** A layer other than the palette is on top - a dialog, a menu, a popover. */
  readonly isLayerOpen: boolean;
  /** The palette is open, in the bar or in its dialog. */
  readonly isPaletteOpen: boolean;
}

/** A Latin letter, which is what `event.key` is for `K` on a Latin layout. */
const isLatin = (key: string) => /^[a-z]$/i.test(key);

/**
 * Whether the press is the letter: by `key` on a Latin layout, and by the physical key where the
 * layout is not Latin (Russian `л`, Arabic `ن` on the key that is `K` elsewhere).
 */
function isLetter(press: Press, letter: string): boolean {
  if (isLatin(press.key)) return press.key.toLowerCase() === letter;
  return press.code === `Key${letter.toUpperCase()}`;
}

/** Which global shortcut a press is, or `null` for every press that is not one here. */
export function intentOf(press: Press, where: Where): Intent | null {
  if (press.defaultPrevented || press.isComposing) return null;
  // AltGr arrives as Ctrl and Alt together on some systems, and it is how a German keyboard types
  // characters, not a modifier the reader meant.
  const isAltGraph = press.getModifierState?.('AltGraph') === true;
  const ctrl = press.ctrlKey && !isAltGraph;
  const alt = press.altKey && !isAltGraph;
  const meta = press.metaKey;

  if (isLetter(press, 'k') && !alt && !press.shiftKey && meta !== ctrl) {
    // `Ctrl K` in a field is the field's key; `⌘K` acts everywhere.
    if (ctrl && where.isTextField) return null;
    if (where.isPaletteOpen) return 'palette';
    if (where.isLayerOpen || where.isInWidget) return null;
    return 'palette';
  }

  if (ctrl || meta || alt) return null;
  if (where.isTextField || where.isInWidget || where.isLayerOpen || where.isPaletteOpen) return null;
  if (press.key === '/') return 'palette';
  if (press.key === '?' || press.key === '؟') return 'help';
  if (isLetter(press, 'q') || isLetter(press, 'c')) return 'capture';
  if (isLetter(press, 's')) return 'star';
  return null;
}
