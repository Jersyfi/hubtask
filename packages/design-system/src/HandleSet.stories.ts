// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import Demo from './_HandleSetDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/HandleSet',
  component: Demo,
  status: 'draft',
  axes: ['theme', 'dir', 'zoom'],
} satisfies StoryMeta;

export const one: Story = {
  name: 'One object',
  about: 'The outline, eight resize handles, the turn above the top side and the quick handles beside the other three sides; the top one is left out where the turn stands. Press a handle: the demo names it. Handles take no focus: their keyboard way is the caller\'s (Alt with the arrows, the object\'s menu).',
};

export const turned: Story = { name: 'A turned box', about: 'Turned by 20°, the set turns with it about the box\'s centre.', args: { rotation: 20 } };

export const several: Story = {
  name: 'Several objects',
  about: 'One box round several objects, with its eight handles and the turn; no quick handles, which belong to one object.',
  args: { several: true, handles: ['corners', 'sides', 'rotate'] },
};

export const locked: Story = { name: 'Locked', about: 'A locked choice: the box dashed, no handle.', args: { isLocked: true } };
