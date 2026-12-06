// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import DoneMarkDemo from './_DoneMarkDemo.svelte';

export default {
  title: 'Wave 1 · Forms/Done mark',
  component: DoneMarkDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'zoom'],
} satisfies StoryMeta;

export const steps: Story = {
  name: 'A checklist that is read, not pressed',
  about:
    'The first steps of a workspace: each step says whether it is done, and nothing here can be pressed. Each step\'s act is the caller\'s, at its end.',
};

export const states: Story = {
  name: 'Every state, beside the controls',
  about:
    'Waiting is a dashed ring where a radio\'s is solid; done is the success tint with its tick (rule 3) where a ticked box is the accent. Round where a box is square. md is as tall as a Checkbox\'s box.',
  args: { mode: 'states' },
};
