// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import CheckMarkDemo from './_CheckMarkDemo.svelte';

export default {
  title: 'Wave 1 · Forms/Check mark',
  component: CheckMarkDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'motion', 'zoom'],
} satisfies StoryMeta;

export const states: Story = {
  name: 'Every state, both sizes',
  about:
    'The picture of a tick box and nothing else: `Checkbox` draws it beside its input, a listbox\'s or a menu\'s checkable row inside itself. Off, on, partly, busy, invalid, and unavailable either way, at md (as tall as a Switch\'s track) and sm. Border-box: the side is the whole box.',
};

export const rows: Story = {
  name: 'Inside a row that is the control',
  about:
    'Where the row is the control - an option of a multi-select\'s list - the row carries `data-check-host`, and the box answers its hover (the accent edge) and its focus (its own edge in the focus colour, rule 5). Walk the rows with Tab and press Space.',
  args: { mode: 'rows' },
};
