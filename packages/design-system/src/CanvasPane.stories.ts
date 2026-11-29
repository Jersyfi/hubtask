// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import Demo from './_CanvasPaneDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/CanvasPane',
  component: Demo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const beside: Story = {
  name: 'Beside the canvas, a sheet on a phone',
  about: 'A complementary region named by its heading, under the top islands, the canvas unmoved. Opening it moves focus to the heading; Escape inside it closes it and the caller hands focus back. At a phone\'s width it is a sheet from the foot with its grabber. Not modal: the canvas stays live beside it.',
};
