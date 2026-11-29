// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import OptionRowDemo from './_OptionRowDemo.svelte';

export default {
  title: 'Wave 3 · Domain/OptionRow',
  component: OptionRowDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const on: Story = {
  name: 'On',
  about:
    'The Wiki’s *Drafts* and *Verification* as two options (decision 251), each a row of its own: the name, one line under it - here *Changed: on here*, where the hub differs from its standard set (scene #s10f), in the line’s own colour: a state is drawn on its surface or not coloured at all (design-system.md §6 rule 3) - and the switch at the end.',
};

export const off: Story = {
  name: 'Off',
  about: 'Both switched off; a row without a line is the name alone, as tall as the switch.',
  args: { mode: 'off' },
};

export const lockedOn: Story = {
  name: 'Locked on',
  about:
    'A level above holds the value: the lozenge with its lock names it, and the reason stands under the name as text, never as a bubble. The switch stays focusable and reads as on; pressing it changes nothing and the reason is what a screen reader hears with it.',
  args: { mode: 'lockedOn' },
};

export const lockedOff: Story = {
  name: 'Locked off',
  about: 'The same, held off by the hub: the knob at the start says off without the colour (rule 3).',
  args: { mode: 'lockedOff' },
};

export const notAllowed: Story = {
  name: 'Not allowed',
  about:
    'An option this place may not use stays visible, greyed, with *Not allowed* and the reason beside it (scene #s10f, UC-WRK-50): a person learns that it exists and whom to ask.',
  args: { mode: 'notAllowed' },
};

export const table: Story = {
  name: 'Allowed, in a table',
  about:
    'Administration → Products (scene #s10h): Planning’s options, each with the column’s word after its switch (`switchWord`: *Allowed*) and what it needs on its name’s line (`need`: *— needs Estimates*). A reader hears both with the switch, which keeps the option’s name.',
  args: { mode: 'table' },
};
