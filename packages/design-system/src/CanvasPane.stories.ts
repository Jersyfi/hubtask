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

export const withGlyph: Story = {
  name: 'With a glyph before its heading',
  about: 'The glyph the control that opens the pane carries stands before the heading, in the secondary tone. It is decoration: the heading alone names the pane.',
  args: { icon: 'message-circle' },
};

export const withFoot: Story = {
  name: 'With its acts at the foot',
  about: 'A pane whose part ends in acts - an export\'s copy and its primary save - holds them at its foot under a hairline, outside the scrolling body, so they stay in reach however long the body grows; the primary act last.',
  args: { icon: 'download', hasFoot: true },
};
