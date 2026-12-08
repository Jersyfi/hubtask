// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import RadioItemDemo from './_RadioItemDemo.svelte';

export default {
  title: 'Wave 1 · Forms/Radio item',
  component: RadioItemDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom'],
} satisfies StoryMeta;

export const table: Story = {
  name: 'One group across a table\'s rows',
  about:
    'A fieldset cannot hold answers that stand in a table\'s rows: each row\'s radio is a `RadioItem` with the group\'s `name`, and the browser makes them one group - Tab comes in on the chosen one, the arrows walk and choose across the rows. An unavailable row stays reachable and says why in a bubble. The column heading describes each radio.',
};

export const states: Story = {
  name: 'Every state',
  about: 'Not chosen, chosen, busy (the spinner turns in the ring and a press does nothing), unavailable with its reason, the small ring of a dense cell, and the label hidden where the row names the answer.',
  args: { mode: 'states' },
};

export const list: Story = {
  name: 'A pick list\'s rows',
  about:
    'One of a search\'s hits, a folder\'s files or a page\'s versions: `layout="row"` makes the whole row the press, tinted on hover and when chosen. The row draws its own content - here a second line with the place - while `label` stays the radio\'s name; the place describes it. The arrows walk and choose, as in any radio group.',
  args: { mode: 'list' },
};
