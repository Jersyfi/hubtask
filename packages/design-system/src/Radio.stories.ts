// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import RadioDemo from './_RadioDemo.svelte';

export default {
  title: 'Wave 1 · Forms/Radio',
  component: RadioDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom'],
} satisfies StoryMeta;

export const resting: Story = {
  name: 'A group, not a button',
  about:
    'A lone radio is a control nobody can switch off, and only a named group gets arrow-key navigation from the browser. The `name` is generated when the caller gives none, so two groups on one page cannot silently become one.',
};

export const gated: Story = {
  name: 'One option that cannot be chosen',
  about: 'Each option may carry its own reason, and the reason is announced with the option rather than with the group.',
  args: { mode: 'gated' },
};

export const headed: Story = {
  name: 'Named by a heading, one answer with a symbol',
  about:
    'Where a panel already asks the question as a section heading, `labelledBy` names the group by it and no legend is drawn, so every section keeps one heading style. An answer of another kind carries a symbol before its label; the chosen answer reads in bold.',
  args: { mode: 'headed' },
};

export const states: Story = {
  name: 'Every state, both sizes',
  about:
    'md and sm (a dense panel\'s or a table cell\'s); more about the question behind an ⓘ beside its name; the name hidden where the place around it asks; busy (the chosen ring turns, nothing else can be chosen); unavailable as a whole and per answer; wrong. The ring is the radio mark: border-box, as tall as a Checkbox\'s box and a Switch\'s track.',
  args: { mode: 'states' },
};

export const busy: Story = {
  name: 'Saving the answer',
  about: 'Choose another answer: while it saves, the spinner turns in its ring and no other answer can be chosen.',
  args: { mode: 'busy' },
};
