// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import MenuDemo from './_MenuDemo.svelte';

export default {
  title: 'Wave 1 · Overlays/Menu',
  component: MenuDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'motion', 'zoom'],
} satisfies StoryMeta;

export const actions: Story = {
  name: 'Operable without a pointer',
  about:
    'Tab to the button and press Down: the menu opens on the first item. Arrows walk it and wrap, Home and End jump, Escape closes it and gives focus back to the trigger, and Tab closes it and moves on rather than trapping you in a list of actions you had decided against. The unavailable item is still reachable — a disabled control the arrows skip is one nobody can ask about — and keeps its one line: the ⓘ at its end says there is a reason, and the reason is a bubble on hover, focus, a click or a tap, its description for a screen reader. Escape closes the bubble before the menu. The macro’s description stays whole and wraps. *Duplicate* carries its keys at its end, as `Kbd`, and names them in `aria-keyshortcuts`.',
};

export const long: Story = {
  name: 'Fifteen items, and type-ahead',
  about:
    'Where arrows alone stop being usable. Open it and press “a” twice: focus walks the items that share the letter, starting after the one it is on, which is what makes a repeated letter walk a group rather than sticking on the first match.',
  args: { mode: 'long' },
};

export const pick: Story = {
  name: 'One of several, the current ticked',
  about:
    'A menu that picks one value, such as a text size: each item is a `menuitemradio`, the one that holds now has `aria-checked` and a tick at its end in the brand tone, so the choice is never told by colour alone. Pick another and the tick moves.',
  args: { mode: 'pick' },
};

export const groups: Story = {
  name: 'Groups under their names',
  about:
    'A divider parts two groups, and a group can carry its name above its first item: small, spaced capitals in the subtle tone. The name is no item: the arrows pass it, and each item keeps its own name. A named group is a `group` labelled by its name, so a screen reader says “From elsewhere” on entering it; the context menu does the same. On a phone the sheet draws the same name above the same row, as the same group.',
  args: { mode: 'groups' },
};

export const outside: Story = {
  name: 'Opened from the row it belongs to',
  about:
    'Right-click “Buy milk”, or focus it and press the context-menu key or Shift+F10: the same menu opens at its button with the first item focused, and Escape gives focus back to the row. A right click with Shift keeps the browser’s own menu. A long press on touch opens it the same way (design-system.md §11.9).',
  args: { mode: 'outside' },
};

export const foot: Story = {
  name: 'At the foot of a phone’s screen',
  about:
    'Set the width to compact or the window to a phone, and open the menu on the last row: neither the room above its button nor the room below holds all fifteen items. The menu opens towards the larger room, shrinks to it and scrolls inside, so every item is reachable without scrolling the page.',
  args: { mode: 'foot' },
};

export const inDialog: Story = {
  name: 'Inside a dialog, on a phone',
  about:
    'Set the window to a phone and open the step: the dialog fills the screen, and its ⋯ menu opens as a bottom sheet over it. Escape closes the sheet only; the dialog stays with what was typed, and a second Escape closes it.',
  args: { mode: 'dialog' },
};

export const edges: Story = {
  name: 'Scroll shades: none, the end, both, the start',
  about:
    'Four lists held where they are scrolled to. A shade shows only at an edge with more beyond it: none on the list that does not scroll, the end at the top, both in the middle, the start at the end. It lies over the rows, so a row under the pointer does not cover it, and inside the surface’s rounded corners. Scroll any of them and the shades follow.',
  args: { mode: 'edges' },
};

export const checkable: Story = {
  name: 'Choices: one of several, several on or off',
  about:
    'An item may be a choice rather than an act. `kind: \'radio\'` is one of its kind - `menuitemradio`, the tick at the end of the chosen one; `kind: \'checkbox\'` is on or off - `menuitemcheckbox`, the small box at the end, and the menu stays open so a second is ticked at once. Each is `aria-checked`. A locked choice keeps its ⓘ before its mark. The pattern of a status menu, for every menu.',
  args: { mode: 'checkable' },
};
