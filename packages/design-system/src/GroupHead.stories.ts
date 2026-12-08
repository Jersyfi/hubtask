// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import GroupHeadDemo from './_GroupHeadDemo.svelte';

export default {
  title: 'Wave 3 · Domain/GroupHead',
  component: GroupHeadDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const progress: Story = {
  name: 'A parent with progress',
  about:
    'The parent is the head: the twist, its type’s tile, its title as a link, its status, and at the end the bar with “5 of 8” and what the group sums (scenes #s5, #s6). A parent whose children are all done fills the bar in the success accent; the count says it in words too.',
};

export const zero: Story = {
  name: '0 of 0',
  about: 'A parent without children: an empty bar and “0 of 0” - nothing to finish is not finished.',
  args: { mode: 'zero' },
};

export const without: Story = {
  name: 'Without a parent',
  about: 'The group of entries without one, *Without Epic*, last: quiet, no tile, nothing to open (scene #s5).',
  args: { mode: 'without' },
};

export const unavailable: Story = {
  name: 'Not available',
  about:
    'Entries whose parent the reader may not read, gathered before *Without*: the struck eye, no link and no id, whatever the caller hands in (UC-WRK-49 check 4).',
  args: { mode: 'unavailable' },
};
