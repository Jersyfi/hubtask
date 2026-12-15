// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import FloatingToolbarDemo from './_FloatingToolbarDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/FloatingToolbar',
  component: FloatingToolbarDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom'],
} satisfies StoryMeta;

export const selection: Story = {
  name: 'Above selected words',
  about: 'The writing bar stands above the selection, centred on it, and flips below where the top has no room (S-1).',
  args: { mode: 'selection' },
};

export const room: Story = {
  name: 'Inside a room, with overflow',
  about: 'A canvas\'s bar stays inside the room between its islands and its dock: near the room\'s top it flips below the chosen box and shifts inside the room\'s sides, never over the bands. The room is narrower than the row: what does not fit folds, in order, under ⋯, which also holds the bar\'s own acts.',
  args: { mode: 'room' },
};
