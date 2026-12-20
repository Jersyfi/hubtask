// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import Demo from './_BarSeamDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/BarSeam',
  component: Demo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const groups: Story = {
  name: 'Groups of a strip',
  about: 'A hairline between the groups of a raised strip. Set Width to a phone\'s: the controls grow to a thumb\'s target, and the seam stays a hairline.',
};
