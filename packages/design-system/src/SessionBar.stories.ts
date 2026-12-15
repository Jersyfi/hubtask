// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import Demo from './_SessionBarDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/SessionBar',
  component: Demo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const running: Story = {
  name: 'A running timer',
  about: 'The clock is a timer for assistive technology; the moderator\'s pause and one minute more stand beside it.',
  args: { state: 'running' },
};

export const paused: Story = {
  name: 'A paused timer',
  about: 'Paused, the play control takes the place of pause.',
  args: { state: 'paused' },
};

export const vote: Story = {
  name: 'A timer, a vote and private mode',
  about: 'Three parts with a seam between each. Below the top islands it moves down a control and a step; on a phone it spans the top.',
  args: { state: 'vote' },
};

export const stacked: Story = {
  name: 'Stacked in a narrow room',
  about: 'Where one row is wider than its room (beside an open pane at a tablet\'s width), the parts stand one under another with a seam between, so no act is cut.',
  args: { state: 'vote', room: 320 },
};
