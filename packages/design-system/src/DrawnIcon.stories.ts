// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import Demo from './_DrawnIconDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/DrawnIcon',
  component: Demo,
  status: 'draft',
  axes: ['theme', 'zoom'],
} satisfies StoryMeta;

export const marks: Story = {
  name: 'Inside an SVG',
  about: 'Icons of the set drawn inside one SVG on a disc each, at the side of the type scale\'s 075 step: the size is the token\'s, written as attributes, not the whole drawing\'s.',
};
