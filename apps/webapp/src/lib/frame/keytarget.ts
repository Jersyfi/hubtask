// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Where a key was pressed, as the global shortcuts ask it (`lib/shortcuts.ts`): in a field one
 * types into, or in a widget whose own keys the letters and arrows are. Kept apart from the
 * listener so that it is tested without the frame.
 */

/** Text inputs: every input but the ones that are pressed rather than typed into. */
const PRESSED = new Set(['button', 'submit', 'reset', 'checkbox', 'radio', 'range', 'color', 'file', 'image']);

export function isTextField(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  if (target.isContentEditable) return true;
  if (target instanceof HTMLTextAreaElement || target instanceof HTMLSelectElement) return true;
  return target instanceof HTMLInputElement && !PRESSED.has(target.type);
}

/**
 * A menu, a list or a grid owns its keys; a combobox only while its list is open. Closed, a select's
 * letters are its own (it stops them itself) and ⌘K still reaches the palette, as from a field.
 */
export function isInWidget(target: EventTarget | null): boolean {
  return target instanceof Element && target.closest('[role="menu"], [role="listbox"], [role="grid"], [role="combobox"][aria-expanded="true"]') !== null;
}
