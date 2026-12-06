// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import RadioMarkDemo from './_RadioMarkDemo.svelte';

export default {
  title: 'Wave 1 · Forms/Radio mark',
  component: RadioMarkDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'zoom'],
} satisfies StoryMeta;

export const states: Story = {
  name: 'Every state, both sizes, beside a box',
  about:
    'The picture of a radio: `Radio` and `RadioItem` draw it beside their input. Not chosen, chosen, busy, and unavailable either way, at md and sm - the same sides as the check mark beside it, so a box and a radio stand level in a row. The dot is an inset ring of the accent; focus is drawn by the control that hosts it.',
};
