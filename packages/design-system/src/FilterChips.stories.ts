// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import FilterChipsDemo from './_FilterChipsDemo.svelte';

export default {
  title: 'Wave 1 · Forms/Filter chips',
  component: FilterChipsDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'motion', 'zoom'],
} satisfies StoryMeta;

export const single: Story = {
  name: 'One of them',
  about:
    'A radio group, as a segmented control is: one Tab stop, the arrows move and choose, an unavailable chip takes focus and says why in a bubble. For answers that are many, wrap or carry a count; two to five short ones are a `SegmentedControl`. The chosen chip carries a tick as well as its tint (rule 3).',
};

export const multiple: Story = {
  name: 'Several of them',
  about: 'Toggle buttons in a named group, each its own stop and `aria-pressed`. Press one to add it, press it again to take it away.',
  args: { mode: 'multiple' },
};

export const states: Story = {
  name: 'Every state, both sizes',
  about:
    'Resting, chosen, with an icon and a count, unavailable (dashed, its reason a bubble) - one height per size, the scale\'s control heights, so a row of chips lines up with the fields and buttons beside it. Focus turns the chip\'s own edge into the focus colour (rule 5). Under a thumb a chip is a target tall.',
  args: { mode: 'states' },
};
