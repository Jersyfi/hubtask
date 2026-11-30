// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import MainPanelDemo from './_MainPanelDemo.svelte';

export default {
  title: 'Wave 5 · Shell/MainPanel',
  component: MainPanelDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'density', 'zoom', 'width'],
} satisfies StoryMeta;

export const add: Story = {
  name: 'A hub’s ＋ Add over the main area',
  about:
    'Scene #s10e: a chooser opened from the sidebar takes the content’s place, raised as an overlay is, with its heading and a close. The sidebar beside it stays usable - nothing is inert and there is no scrim. The search takes the focus when the panel opens; `Escape` or ✕ closes it and the focus goes back to the row that opened it.',
};

export const long: Story = {
  name: 'The same panel in German',
  about: 'Rule 4: a long heading wraps inside the head and the close keeps its place at the end of the line.',
  args: { mode: 'long' },
};
