// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import SegmentedControlDemo from './_SegmentedControlDemo.svelte';

export default {
  title: 'Wave 3 · Hubtask/SegmentedControl',
  component: SegmentedControlDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'motion', 'density', 'zoom', 'width'],
} satisfies StoryMeta;

export const counts: Story = {
  name: 'Two to five answers',
  about:
    'A radio group on a recessed track; the chosen answer is raised. Choose another: the raised piece slides to it (Motion set to reduced: it jumps). The arrows move and choose in one press; focus turns the segment\'s own border the focus colour. More than five answers are a Select.',
};

export const sizes: Story = {
  name: 'One height with fields and buttons',
  about:
    'md stands beside a form\'s fields and buttons, sm in a head or a toolbar: the track is as tall as the control of its size, at every density.',
  args: { mode: 'sizes' },
};

export const icons: Story = {
  name: 'Marks alone',
  about: 'Square segments for a head with room only for icons; each label is the radio\'s name and its tooltip.',
  args: { mode: 'icons' },
};

export const unavailable: Story = {
  name: 'An answer off, with the reason',
  about: 'The arrows still land on it, its reason a bubble; the chosen answer stays chosen.',
  args: { mode: 'unavailable' },
};
