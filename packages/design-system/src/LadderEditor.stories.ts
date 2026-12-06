// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import LadderEditorDemo from './_LadderEditorDemo.svelte';

export default {
  title: 'Wave 3 · Domain/LadderEditor',
  component: LadderEditorDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const one: Story = {
  name: '1 rung',
  about: 'The shortest ladder: one level, nothing allowed below it, the level in the columns. A ladder is never empty - the server refuses taking its last level out.',
  args: { mode: 'one' },
};

export const four: Story = {
  name: '4 rungs',
  about:
    'Scene #s4’s ladder, its values and sources, under an Initiative: each rung’s level with its shape mark, what may stand directly below, whether it stands alone and under itself, and the one level in the columns - a Part or Step level says *Work levels only* there. Each answer carries where it comes from (`SourceChip`). A level goes in above any rung, so above or between, or below the last through the foot.',
};

export const eight: Story = {
  name: '8 rungs',
  about: 'A full ladder: every insert and the foot’s button are unavailable, still focusable, and the reason stands beside them as text - a breakdown has one to eight levels (L-1).',
  args: { mode: 'eight' },
};

export const refusal: Story = {
  name: 'A refusal',
  about: 'What the caller was refused, said under the ladder in the words it came in, naming its rule (scene #s3): a Work level cannot stand under a Part level.',
  args: { mode: 'refusal' },
};

export const grip: Story = {
  name: 'A place’s ladder',
  about:
    'Scene #s4 in a hub’s or a collection’s settings: the ladder keeps the workspace’s rank order, so each rung starts with a grip whose menu holds its acts - naming the level for this place, taking it out - and the foot adds a level of the workspace in its place.',
  args: { mode: 'grip' },
};
