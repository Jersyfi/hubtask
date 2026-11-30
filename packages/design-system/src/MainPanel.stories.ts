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

export const replaced: Story = {
  name: 'Its opener replaced, as on a phone',
  about:
    'On a phone the panel stands in for the Browse step that held the row which opened it, so that row is gone while the panel is open. Closed, the focus goes to the control `returnTo` names once the step is back, never to the page’s start.',
  args: { mode: 'replaced' },
};

export const empty: Story = {
  name: 'Nothing to offer',
  about:
    'Without a field the panel’s heading takes the focus, so a screen reader says what opened, and the body says why it is empty. A field drawn later - a search waiting for its list - takes the focus from the heading.',
  args: { mode: 'empty' },
};
