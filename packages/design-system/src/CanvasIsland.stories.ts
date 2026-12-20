// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import Demo from './_CanvasIslandDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/CanvasIsland',
  component: Demo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const corners: Story = {
  name: 'Four corners and the centre',
  about: 'Each island is named as a group and placed by its corner, inset by the space scale and closer to the edge on a phone. Switch Direction to RTL: start and end change sides.',
};
