// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import Demo from './_SwatchGroupDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/SwatchGroup',
  component: Demo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom'],
} satisfies StoryMeta;

export const labels: Story = {
  name: 'The ten labels',
  about: 'A radio group of round swatches, each a 24 px target with its colour inside and its word under it; the chosen one is ringed and ticked, so colour is never the only sign. One tab stop: the arrows walk and choose, Home and End jump. On a coarse pointer each swatch grows to layout.target.',
};

export const paperAndNone: Story = {
  name: 'Paper and none',
  about: 'The ten labels, then paper (the raised surface) and none (drawn with a cross), as a fill offers them.',
  args: { withPaper: true },
};

export const ink: Story = {
  name: 'Ink and the labels',
  about: 'A line\'s colour: ink, its own colour, drawn as the primary text colour, then the ten labels, as the line popover offers them. The tick on ink stands in the inverse text colour.',
  args: { withInk: true },
};

export const line: Story = {
  name: 'A pen\'s colours',
  about: 'look line: each swatch shows the deep tone a stroke is drawn in, ink the primary text colour, the tick inverse on it - as a pen\'s options offer them.',
  args: { withInk: true, look: 'line' },
};

export const marker: Story = {
  name: 'A marker\'s colours',
  about: 'look marker: the deep tone at the marker\'s see-through (opacity.marker), the tick opaque in the primary text colour - as the marker\'s options offer them.',
  args: { withInk: true, look: 'marker' },
};

export const board: Story = {
  name: 'A board\'s colours',
  about: 'look board: Default (the canvas), then the four board colours, each the board\'s paper in this light, the tick in the primary text colour - as a board\'s background panel offers them. In dark the five are dark tones, told apart by their words.',
  args: { look: 'board' },
};
