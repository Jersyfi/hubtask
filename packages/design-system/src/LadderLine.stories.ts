// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import LadderLineDemo from './_LadderLineDemo.svelte';

export default {
  title: 'Wave 3 · Domain/LadderLine',
  component: LadderLineDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const chain: Story = {
  name: 'A template’s ladder in one line',
  about:
    'The levels top down as their chips, joined by arrows (scene #s13). A level offering more than one type is a pill with the types beside its chip; a level the one above may pass over says so after it. The line wraps at a narrow width; the arrows are marks, and a reader hears the names in order.',
};

export const apart: Story = {
  name: 'A level kept beside the chain',
  about: 'A level no rung names as a child - the classic project’s log beside its phases - follows after a dot, not an arrow. A level that nests carries the repeat mark before its word.',
  args: { mode: 'apart' },
};

export const german: Story = {
  name: 'German names and a note after the line',
  about: 'Names of real length and a quiet note after the last level; the chips keep their names whole and the line wraps between them.',
  args: { mode: 'german' },
};
