// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import TimelineDemo from './_TimelineDemo.svelte';

export default {
  title: 'Wave 3 · Time/Timeline',
  component: TimelineDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'density', 'zoom', 'width'],
} satisfies StoryMeta;

export const mixed: Story = {
  name: 'Spans, points, and what cannot be placed',
  about:
    'A span where both dates exist and a point where only the due date does — the two are different statements, and drawing a bar for a date with no beginning would invent one. The axis is ruled by dated gridlines and today is marked across every row, so a bar is read against a date rather than counted along from an edge. The undated are trayed beside the axis rather than dropped: a timeline that hid what it could not draw would be a filter nobody chose.',
};

export const carried: Story = {
  name: 'A bar is dragged, and an end is dragged alone',
  about:
    'A bar dragged moves both dates and keeps its length; an end dragged moves one. The span redraws where it would land rather than being carried, because what a reader wants to see is the span they would get. A drag names columns and nothing else — what they mean for a date is the application’s (ADR-0063 decision 12). Drag a tray entry across the axis and it is given its first dates. The single-pointer alternative SC 2.5.7 asks for is the row itself, which opens the entry and its date editor.',
};

export const locked: Story = {
  name: 'Rows the reader may not move',
  about:
    'A row the caller marks `isLocked` draws no ends and takes no drag, on the axis or in the tray: a bar that can be dragged promises that the server will accept the new dates, and for a viewer, or a contributor on somebody else’s entry, it will not. The title still opens the entry, so reading it is unchanged. Here *Kitchen fit-out* and *Choose the tiles* are locked; the others still move.',
  args: { mode: 'locked' },
};

export const monthScale: Story = {
  name: 'Half a year, ruled by months',
  about:
    'The scale is how far you are looking and how finely it is ruled, together: a fortnight ruled by months says nothing and half a year ruled by days is unreadable. Each column is a day at a width the scale chooses, so the same picture holds a fortnight or six months.',
  args: { scale: 'month' },
};

export const undatedOnly: Story = {
  name: 'Nothing is dated yet',
  about:
    'The axis is empty and the work is not. This is the state a plan starts in, and the tray is the whole of it — which is why it folds. From here an entry is dragged across the axis to be given its first dates, or opened, where `DueDateControl` is what sets them.',
  args: { mode: 'undatedOnly' },
};

export const trayFolded: Story = {
  name: 'The tray folded under the axis',
  about:
    'Where most of the plan is dated, what is not is a remainder: the tray opens folded, one line under the axis that names its count, and unfolds to the same rows with their actions. Carrying an entry from it onto the axis still gives it its first dates.',
  args: { mode: 'actions', isTrayFolded: true },
};

export const empty: Story = {
  name: 'A window with nothing in it',
  about:
    'voice-and-tone.md §4.1: name the next step rather than report emptiness.',
  args: { mode: 'empty' },
};

export const actions: Story = {
  name: 'A menu on every row, and the one open beside',
  about:
    'Each row carries the entry’s menu at the end of its title, on the axis and in the tray, in a place the title keeps for it: the columns the axis rules are the same with or without it. The row open beside the timeline (*Electrics first fix*) is announced as current and drawn with the rail a list row has. On touch, a finger held still on a row and lifted asks for the same menu; a hold that moves drags the bar instead, and the lift opens nothing else (design-system.md §11.9).',
  args: { mode: 'actions' },
};

export const dependencies: Story = {
  name: 'Dependencies between rows',
  about:
    'An arrow leaves the end of the entry waited for and reaches the start of the waiting one. *Electrics first fix* starts before *Kitchen fit-out* is due, so its arrow is dashed and tinted, and each arrow is said in words below the axis (UC-PLN-01 check 6).',
  args: { mode: 'dependencies' },
};

export const gantt: Story = {
  name: 'As a Gantt chart',
  about:
    'A summary bar spans its children and is thinner, so it does not read as one more task; a milestone is a diamond on its day, a date without a duration; the critical chain is tinted, and the caller’s table says “critical” in words; a baseline is a thin lane under the bar, the agreed dates against today’s. Drag from the knob after a bar onto another row to draw a dependency: the row under the pointer is outlined, and the arrow appears when it is let go (UC-PLN-02 check 7).',
  args: { mode: 'gantt' },
};

export const levels: Story = {
  name: 'Nested by level, numbered',
  about:
    'The classic project tree of scene #s9 on the light look: each row its outline number in a column before the indent, a twist where it has parts (the arrow keys on its title fold and open it), its level’s symbol in the level’s tile, a phase’s title bold, a phase in a phase tagged, a part that stands in another place with that place’s tile after its full title (#s8). On a phone the number keeps its own width and the indent is dropped, since the number says the depth. A bar takes its level’s colour; a parent without dates of its own spans what is below it as a hatched, dashed band, *from its parts* after it, and cannot be carried, a work package keeps its own dates, an activity with one date is a point (UC-WRK-49 check 5).',
  args: { mode: 'levels' },
};

export const levelColours: Story = {
  name: 'Every level colour on the light look',
  about:
    'Each of the ten label colours a level may wear, a bar of its own dates filled in that colour as scene #s9 draws a work package, its end marks drawn under the pointer alone, in the surface colour. Then a band spanning its parts, hatched and dashed, and a date alone as a ring, filled once done. Theme Both shows that every colour reads on the surface (UC-WRK-49 check 5).',
  args: { mode: 'colours' },
};

export const yearScale: Story = {
  name: 'Three years, ruled by years',
  about:
    'The zoom runs from a day to a year: a quarter shows a year ruled by quarters, a year shows three ruled by years. Each column is still a day, at a width the scale chooses. The word on the today line keeps a line of the axis to itself, under the ticks\' labels, so it never runs into the next one.',
  args: { mode: 'gantt', scale: 'year' },
};
