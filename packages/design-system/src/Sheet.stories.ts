// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import SheetDemo from './_SheetDemo.svelte';

export default {
  title: 'Wave 5 · Shell/Sheet',
  component: SheetDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'motion', 'zoom', 'width'],
} satisfies StoryMeta;

export const context: Story = {
  name: 'The context sheet',
  about:
    'A long press on a row (§9): Star, Create under, Move to…, Change order, Archive, Move to the trash. A heading and Close; Escape or the scrim closes it.',
  args: { mode: 'context' },
};

export const create: Story = {
  name: 'New on Contents',
  about:
    'Page, Page from a template…, Whiteboard; Collection where allowed.',
  args: { mode: 'new' },
};

export const menu: Story = {
  name: 'A row’s actions on a phone',
  about:
    'What ⋯ opens on compact: the row’s name and its verbs, one row each, the destructive one last and red. A row that cannot be used now keeps its one line with an ⓘ at its end; a tap or focus shows its reason as a bubble, and Escape closes the bubble before the sheet. A row’s description stays whole and wraps. Like every sheet it is as tall as what it holds, at most 85 % of the screen, its body scrolling under a head that stays; a pull down on the grabber, a press on it, ✕ or Escape puts it away.',
  args: { mode: 'menu' },
};

export const choices: Story = {
  name: 'A menu’s choices on a phone',
  about:
    'The order menu as a sheet: the orders are radio items heard as checked, their tick at the end, and stand in a group of their own beside the act below them - as in the anchored menu.',
  args: { mode: 'choices' },
};

export const filters: Story = {
  name: 'The filters of a list',
  about: 'What *Filters (n)* opens on a phone: the pickers over the results, *Clear* and the act that shows the count at its foot.',
  args: { mode: 'filters' },
};

export const layered: Story = {
  name: 'A dialog opened from inside it',
  about: 'The sheet is on the overlay rank, so Escape closes the dialog first, then the sheet.',
  args: { mode: 'layered' },
};
