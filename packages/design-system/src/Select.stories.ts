// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import SelectDemo from './_SelectDemo.svelte';

export default {
  title: 'Wave 1 · Forms/Select',
  component: SelectDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const resting: Story = {
  name: 'One of a known many',
  about:
    'A select-only combobox: the field has the shell of every text field - border, radius, the control height of its size - and opens a listbox under it, flipped above where there is no room below. Focus stays on the field and the arrows, Home, End and typed letters walk the list; Enter chooses, Escape closes it and leaves focus on the field. The chosen option carries a check.',
};

export const states: Story = {
  name: 'Every state',
  about:
    'Chosen, nothing chosen yet (the placeholder is not an option), required and wrong, unavailable (it opens nothing and says why in a bubble at the field), with a hint. Focused or open, the field’s own border takes the focus colour; there is no ring a gap outside it.',
  args: { mode: 'states' },
};

export const sizes: Story = {
  name: 'In a row, both sizes',
  about: '`md` in a form, `sm` in a toolbar or a table cell: the select is as high as the field and the button beside it.',
  args: { mode: 'sizes' },
};

export const long: Story = {
  name: 'A long list, filtered',
  about:
    'Past ten options a filter stands above the list and takes focus when it opens; the arrows and Enter work from it. A letter typed on the closed field opens the list with that letter in the filter. On a phone’s width the list is the bottom sheet, rows a thumb’s height.',
  args: { mode: 'long' },
};

export const inDialog: Story = {
  name: 'Inside a dialog',
  about:
    'The list is drawn above the dialog and flips within the window. The first Escape closes the list and leaves focus on the field; the second reaches the dialog.',
  args: { mode: 'dialog' },
};

export const withUnavailableOption: Story = {
  name: 'An option that cannot be chosen',
  about:
    'The option carries its own reason. The capability principle reaches into the list rather than stopping at the control.',
  args: { mode: 'gated' },
};

export const grouped: Story = {
  name: 'Under headings',
  about:
    'A list long enough that a person scans by what the entries are about before reading them takes `groups`: each group is named by its heading for a screen reader, and the arrows walk across the groups as one list. Forty event types are readable this way and not as one column.',
  args: { mode: 'grouped' },
};

export const inRow: Story = {
  name: 'In a row of buttons',
  about:
    'A select, unavailable: it offers only the value it holds. The reason is a bubble at the control on hover, focus and tap, and takes no space: the row with it and the row without it have the same shape. Trying it reaches neither its own handler nor the row.',
  args: { mode: 'row' },
};

export const inTableRow: Story = {
  name: 'In a table row',
  about: 'The same in a table row: the row keeps its height whether the control is available or not.',
  args: { mode: 'table' },
};

export const option: Story = {
  name: 'An option with its reason',
  about:
    'An unavailable option says why in the open list, worded by the caller (`describeUnavailable`). The closed control is sized by the labels alone, so the reason does not widen it: the row with it and the row without it have the same shape.',
  args: { mode: 'option' },
};

export const inForm: Story = {
  name: 'In a form that saves on Enter',
  about:
    'The form asks to submit when Enter is pressed in a text field. Enter in the open list - in its filter too - chooses and does not submit; the form saves the chosen value on a later Enter in its own field.',
  args: { mode: 'form' },
};

export const events: Story = {
  name: 'What a choice tells the caller',
  about:
    'One change and one input per choice, as a native select fires them, from the hidden input that carries the value; none when the page opens, none when the chosen option is chosen again, and none when the value is set from outside.',
  args: { mode: 'events' },
};
