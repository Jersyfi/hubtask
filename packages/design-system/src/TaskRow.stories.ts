// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import TaskRowDemo from './_TaskRowDemo.svelte';

export default {
  title: 'Wave 3 · Domain/TaskRow',
  component: TaskRowDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'density', 'zoom', 'width'],
} satisfies StoryMeta;

export const levels: Story = {
  name: 'The three levels, expanded',
  about:
    'A task holds work packages, a work package holds activities — domain-model.md §3.4, and the indent is the depth. It mirrors in RTL, because it is `padding-inline-start` and not a left. Completion is the round **state mark** (`StateMark`), a checkbox to a screen reader: a two-state control announced as checked, its name announced rather than drawn because the title beside it is what the reader sees.',
};

export const collapsed: Story = {
  name: 'The fourth variant, which is not a fourth type',
  about:
    '§4 asks for four variants and the fourth is the collapsed state — whether the row hides anything, not what kind of entry it is. So `type` says which mark and which indent, and `expansion` says whether there is something behind the twist.',
  args: { mode: 'collapsed' },
};

export const unknown: Story = {
  name: 'A type this client has never heard of',
  about:
    'domain-model.md §2’s extension example is that a new type is a profile entry and no code change. So a type with no mark in the icon set still gets a row and a fallback mark — “tolerant behaviour towards unknown fields” is a binding client requirement, and refusing to draw an entry because its type is new is the opposite of tolerant.',
  args: { mode: 'unknown' },
};

export const long: Story = {
  name: 'The same rows in German',
  about:
    'Rule 4 against the component with the least room: the indent takes width from the title at every level. The title wraps rather than pushing the badge and the menu off the end.',
  args: { mode: 'long' },
};

export const phone: Story = {
  name: 'The three levels at a phone’s width',
  about:
    'In a 327 px pane a deep row whose fixed cells leave the title no track breaks the title one letter per line. Switch the width axis to Compact: the title keeps a few words at least, and the badge and the menu move under it when the line has no room for them — a second line of the same row, starting where the row starts — a rule of the row, so it holds in a 400 px detail pane as well as on a phone.',
  args: { mode: 'phone' },
};

export const subtree: Story = {
  name: 'Four levels in a 400 px tree',
  about:
    'An entry’s subtree as the detail pane holds it (ADR-0061 decision 4): the tree is `layout.pane.width` wide, so the indent’s step is the smaller one and stops at the third level — deeper rows keep that indent, and the type mark says the level. Depth comes from the tree, never from a type name: the fourth level here is a type this client has never heard of, at `depth 3`, and no code (arc42 Q-03). A container query on the tree, not a media query; switch the width axis to Desktop and the tree is still 400 px.',
  args: { mode: 'subtree' },
};

export const beside: Story = {
  name: 'One row open beside the list',
  about:
    'From `large` up an entry opens in the detail pane beside its list rather than on its own page (ADR-0061 decision 4). The row it came from stays `aria-current` and carries the rail, and a plain press on a title opens beside — the link keeps its address, so a middle click, a modifier or “open in a new tab” still go to the entry’s page, and a reader still hears a link. Press a title: the current row moves and focus stays in the list.',
  args: { mode: 'beside' },
};

export const inTableRow: Story = {
  name: 'In a table row',
  about:
    'A row whose completion box is unavailable, beside the same row with it available: the reason is a bubble at the box, so the two rows are the same height.',
  args: { mode: 'table' },
};

export const anywhere: Story = {
  name: 'Rows from anywhere, without the twist',
  about:
    'Rows gathered from many places - *Today*, a search - open nothing in place, so they leave the twist out (`hasTwist={false}`) and the mark starts at the row’s edge. A level keeps the twist’s place on every row, so its titles line up whether or not a row has children; compare with the first story. Each row carries its key before the title (`entryKey`), because a list that mixes collections is where a person quotes one.',
  args: { mode: 'anywhere' },
};

export const twelve: Story = {
  name: 'Twelve levels',
  about:
    'A phase nesting in itself down to an activity twelve deep (L-3): the indent grows one step a level and stops at twelve (`rowIndentOf` in structure.ts), so a row the server places deeper still leaves its title room. In a narrow tree the step is smaller and stops at the third level, as before.',
  args: { mode: 'twelve' },
};

export const numbered: Story = {
  name: 'Numbered',
  about:
    'The classic project tree of scene #s9: each row’s outline number (`outlineNumber`) in a column of its own before the indent, so the titles of a level line up however long the numbers grow; a number too long for the column loses its end and keeps its whole text as the title. Each row draws its level’s tile in the colour the caller gives (`colorToken`); without one, the grey mark below the top. As #s9 draws it, the rows are a flat table ruled across the number too (`isRuled`) and a phase’s title is bold (`hasStrongTitle`). Unlike #s9 every row keeps its round state mark, which wave 7 puts on every level (`StateMark`); the timeline beside it is the view’s.',
  args: { mode: 'numbered' },
};

export const numberedPhone: Story = {
  name: 'Numbered at a phone’s width',
  about:
    'Scene #s9 at 390: in a narrow tree a numbered row drops its indent, which its number already says, so a phase’s title keeps the width the number, the twist and the tile leave. A compound word too long for the line breaks at a syllable with a hyphen, by the language the caller names for the title (`titleLang`, German here in an English page), never in the middle of a syllable.',
  args: { mode: 'numberedphone' },
};

export const scrum: Story = {
  name: 'Levels with their own symbols',
  about:
    'Scene #s6c: a Scrum list of an epic, its stories and a story’s sub-tasks. Each row draws its level’s tile, the level’s own symbol (`icon`) in the level’s colour (`colorToken`), on every row the top included, so an epic and a story read apart though both are tasks underneath. Without `icon` the tile holds the type’s mark.',
  args: { mode: 'scrum' },
};
