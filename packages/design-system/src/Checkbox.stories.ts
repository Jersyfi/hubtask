// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import CheckboxDemo from './_CheckboxDemo.svelte';

export default {
  title: 'Wave 1 · Forms/Checkbox',
  component: CheckboxDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'motion', 'zoom'],
} satisfies StoryMeta;

export const threeStates: Story = {
  name: 'On, off, and partly',
  about:
    'The third state is the one a parent row has when some of its children are done. The input is transparent and on top rather than hidden, so the keyboard and the accessibility tree still have it — walk the tab order and the box\'s own border turns the focus colour, with no ring a gap outside it. Tick one: the check springs in (Motion set to reduced: it appears at once).',
};

export const sizes: Story = {
  name: 'Two sizes',
  about:
    'md is a form\'s box, sm a quiet option at a form\'s foot: a smaller box with a tighter corner, centred on the smaller line. On a touch screen the box takes a thumb\'s target, centred on it.',
  args: { mode: 'sizes' },
};

export const longLabels: Story = {
  name: 'Labels that wrap',
  about:
    'Set Text to +40 %. The box stays aligned with the first line of the label rather than being dragged down by the block.',
  args: { isLong: true },
};

export const unavailable: Story = {
  name: 'Switched off, with the reason',
  about: 'The reason sits under the label, indented past the box, and is pointed at by `aria-describedby`.',
  args: { mode: 'unavailable' },
};

export const inRow: Story = {
  name: 'In a row of buttons',
  about:
    'A box with its label drawn in the row, and with its label hidden in the table row - the case that used to hang a reason under nothing. The reason is a bubble at the control on hover, focus and tap, and takes no space: the row with it and the row without it have the same shape. Trying it reaches neither its own handler nor the row.',
  args: { mode: 'row' },
};

export const inTableRow: Story = {
  name: 'In a table row',
  about: 'The same in a table row: the row keeps its height whether the control is available or not.',
  args: { mode: 'table' },
};

export const busy: Story = {
  name: 'Busy, in place',
  about: 'Switch busy and back: the spinner turns inside the box, the box keeps its size, and pressing it does nothing while it works.',
  args: { mode: 'busy' },
};

export const invalid: Story = {
  name: 'A box the form needs ticked',
  about:
    'The form was pressed before the box was ticked (design-system.md §4, case 3): the box is `aria-invalid` and described by the sentence under its label, so focus moved there hears what to do. Tick it and the sentence goes.',
  args: { mode: 'invalid' },
};

export const more: Story = {
  name: 'More about it, beside the label',
  about:
    'What ticking it does stays the hint under the label; the why stands behind the ⓘ beside it (`more`, design-system.md §4, "Help text"). A press on the ⓘ opens it and never ticks the box.',
  args: { mode: 'more' },
};

export const every: Story = {
  name: 'Every state, both sizes, beside a switch and a field',
  about:
    'Off, on, partly, unavailable either way, busy, invalid and with more about it, at md and sm; then at the end of its row; then beside a Switch and a Select. The box is the check mark: border-box, md as tall as the switch\'s track, sm the space step under it. Focus turns the box\'s own edge into the focus colour (rule 5).',
  args: { mode: 'every' },
};

export const atEnd: Story = {
  name: 'At the end of its row',
  about:
    '`isControlAtEnd`, as `Switch` has it: the label, its ⓘ and its hint at the start, the box at the end of the first line - a settings panel\'s column of boxes and switches shares one edge.',
  args: { mode: 'atEnd' },
};
