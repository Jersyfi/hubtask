// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import StateLozengeDemo from './_StateLozengeDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/StateLozenge',
  component: StateLozengeDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom'],
} satisfies StoryMeta;

export const vocabularies: Story = {
  name: 'Every vocabulary, one shape',
  about: 'Status categories, SLA, goal, health, agent, rule, release and sync: the same square-cornered lozenge, tone and glyph decided once in `lozenge.ts`. A neutral state carries no glyph; every state whose tone says something also says it with a mark (UX-7).',
};

export const emphasis: Story = {
  name: 'Types, bold, the larger size and the chevron',
  about: 'An entry type with its own mark; the brand tint for the reader’s own work; `bold` for the one state that must be seen first; `md` where the lozenge stands alone; `hasChevron` where it is the face of a control that opens the choices (a list row’s or a card’s state chip).',
  args: { mode: 'emphasis' },
};

export const long: Story = {
  name: 'Long words',
  about: 'A lozenge never wraps; in a narrow column it ends in an ellipsis and keeps its glyph.',
  args: { mode: 'long' },
};

export const round: Story = {
  name: 'Round, at a group’s head',
  about: 'A parent’s status at the head of its group (GroupHead; scenes #s5, #s6): a pill without an edge and a dot of the tone where the glyph stands. The word says the state, so the dot is never alone (rule 3).',
  args: { mode: 'round' },
};

export const tag: Story = {
  name: 'Tag, a setting’s mark',
  about: 'What a setting or a product stands under (scenes #s4, #s10e, #s10f, #s10h): mono capitals on the tone’s surface without an edge, the lock only where the caller gives it. The word carries the mark, so the tone is never alone (rule 3); a reader hears the word in its own case.',
  args: { mode: 'tag' },
};
