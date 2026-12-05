// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import CreatableSelectDemo from './_CreatableSelectDemo.svelte';

export default {
  title: 'Wave 1 · Forms/CreatableSelect',
  component: CreatableSelectDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const resting: Story = {
  name: 'Choose one, or name a new one',
  about:
    'An editable combobox: typing narrows the list, and when the trimmed text names no option (case folded) a last row offers to create it, with a plus. With no match that row is the only one, so typing and Enter creates; with matches the first is where the keyboard is. A new name shows a New badge and is made with the form, so a cancelled form leaves nothing. A name typed and left - by Tab, a click elsewhere or the form’s button - is kept as the new name, or as the option it names. Escape closes the list, then puts back what the field held.',
};

export const refused: Story = {
  name: 'A name the rule refuses',
  about:
    'The caller’s rule for a new name - here at most twenty characters - stands under the field while the person types, and the create row cannot be chosen.',
  args: { mode: 'refused' },
};

export const inForm: Story = {
  name: 'In a form, beside a button',
  about:
    'Enter in the open list chooses and never submits the form; Enter on the closed field does. The field is as high as the button beside it at both sizes.',
  args: { mode: 'form' },
};

export const open: Story = {
  name: 'Left open',
  about:
    'An option with an empty value is the answer “none”: the closed field shows its label as a placeholder, not as text, so typing starts a name rather than adding to it. The list still offers it to choose.',
  args: { mode: 'open' },
};
