// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import BoardDemo from './_BoardDemo.svelte';

export default {
  title: 'Wave 3 · Domain/WorkItemCard',
  component: BoardDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'density', 'zoom', 'width'],
} satisfies StoryMeta;

export const covers: Story = {
  name: 'With a cover, and without',
  about:
    '§4 asks for `cover` as a colour **or** an image — the same field with two shapes (domain-model.md §3.4), and a card that supported one would render half the entries wrong rather than plainly. A colour cover is a strip rather than a filled card: a label token’s background was measured against its own foreground, not against the card’s, so filling the card would put the title on a tint nobody checked it against.',
  args: { mode: 'covers' },
};

export const board: Story = {
  name: 'On a board, with labels',
  about:
    'The card is a **link**, for the reason ListRow is: readers open cards in a new tab constantly, and a div with a click handler takes that away. A completed card is struck through as well as dimmed — rule 3, so it reads in greyscale.',
};

export const beside: Story = {
  name: 'Opened beside the board',
  about:
    'A plain press on a card’s title opens it beside the board (ADR-0061 decision 4) instead of following the link; a press with Ctrl, ⌘ or Shift is still the browser’s, so a card opens in a new tab as before. The card open beside is announced as current and carries the rail a list row has, so it reads in greyscale (rule 3).',
  args: { mode: 'beside' },
};

export const zones: Story = {
  name: 'The zones, sparse and full',
  about:
    'Concept round 2, §3: a card has fixed zones in a fixed order, and an empty zone takes no room - so a card with a title alone is as calm as a full one, and a full one stays ordered. The labels above the title, at most two and "+n"; the title, three lines at most; one footer line with the date and the counts at its start and the people at its end.',
  args: { mode: 'zones' },
};

export const withParent: Story = {
  name: 'With parent',
  about:
    'Scene #s5: the entry’s level as a tile before its title, and its parent as a `ParentChip` on the footer’s first line, alone; an entry without one says *No parent* in the dashed chip.',
  args: { mode: 'withParent' },
};

export const withChildren: Story = {
  name: 'With children',
  about:
    'The children done of all as the server counted them for this reader, a short bar and “2 of 3”, in the success accent once every child is done. The track is set into the card, the sunken surface, so a card at “0 of 2” still shows its bar in dark. An entry without children draws neither - no “0 of 0” on a card (`cardProgressOf`).',
  args: { mode: 'withChildren' },
};

export const both: Story = {
  name: 'Both',
  about: 'Scenes #s5 and #s6e as drawn: the parent on a line of its own, under it the bar and the count, the people at that line’s end. The parent’s title loses its end first.',
  args: { mode: 'both' },
};

export const neither: Story = {
  name: 'Neither',
  about: 'Neither a parent nor children: the tile and the title, and the people where there are any - the footer line goes where nothing is in it.',
  args: { mode: 'neither' },
};

export const withMark: Story = {
  name: 'With its mark',
  about:
    'Scene #s10c: on a board grouped by a field, a plain list’s card starts with the entry’s round mark (`state`), the same `StateMark` as its row, a checkbox to a screen reader; the title follows on its line. A card with its level’s tile draws no mark (#s5, #s6e).',
  args: { mode: 'withMark' },
};
