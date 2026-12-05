// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import ParentChipDemo from './_ParentChipDemo.svelte';

export default {
  title: 'Wave 3 · Domain/ParentChip',
  component: ParentChipDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const tree: Story = {
  name: 'The tree parent',
  about:
    'The parent in the same collection: its type’s tile and its title, a link to it. In a narrow cell the title loses its end (scenes #s5, #s6c).',
};

export const elsewhere: Story = {
  name: 'A parent in another place',
  about:
    'The same chip, its place after a rule with the link mark - one field for both kinds of parent (scene #s7, UC-WRK-48).',
  args: { mode: 'elsewhere' },
};

export const rail: Story = {
  name: 'A parent in another place, in a narrow field',
  about:
    'In a details rail the place wraps onto a line of its own before the title or the place loses a letter; a title longer than the whole field loses its end (scene #s7).',
  args: { mode: 'rail' },
};

export const unavailable: Story = {
  name: 'Not available',
  about:
    'A parent the reader may not read: dashed and quiet, the struck eye, no link and no id - even when the caller hands in an address (scene #s7, UC-WRK-48 check 2).',
  args: { mode: 'unavailable' },
};

export const trashed: Story = {
  name: 'Trashed, and hidden',
  about:
    'A parent in the trash keeps its chip with the title struck and the bin, and one whose level this place hides is dashed with the struck eye; a screen reader hears each after the title.',
  args: { mode: 'trashed' },
};

export const none: Story = {
  name: 'No parent',
  about: 'The empty state: an entry without a parent says so in the same quiet shape (scene #s5, *Without Epic*).',
  args: { mode: 'none' },
};
