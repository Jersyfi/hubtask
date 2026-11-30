// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import BoardDemo from './_BoardDemo.svelte';

export default {
  title: 'Wave 3 · Domain/BucketColumn',
  component: BoardDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'density', 'zoom', 'width'],
} satisfies StoryMeta;

export const board: Story = {
  name: 'Three columns, one of them the done bucket',
  about:
    'A column is a **region** with an accessible name and its cards are inside it — a board of divs is one long run of titles a screen reader cannot tell apart. `isDoneBucket` is announced here and acted on by the board, which is the domain’s own division: Bucket.IsDoneBucket is “stored and reported; what reacts to it is the client that renders the board … the server completes nothing on its own account”. A component that completed an entry would be a component with a write in it.',
};

export const overLimit: Story = {
  name: 'Over its WIP limit',
  about:
    'Said, **not enforced**. The server accepts a card that takes a column past its `wipLimit` — the limit is a property of the bucket, not a constraint on the write — so a client that blocked the drop would be inventing a rule the workspace does not have. The column says it is over and the reader decides. Rule 3: the mark and the sentence carry it, not the colour alone.',
  args: { mode: 'overLimit' },
};

export const long: Story = {
  name: 'The same column in German',
  about:
    'Rule 4. The column keeps its width and the card wraps; the board scrolls sideways rather than the page, because a wide board that widened the document would take every other region with it.',
  args: { mode: 'long' },
};

export const phone: Story = {
  name: 'One column at a time, on a phone',
  about:
    'Below `medium` three columns do not fit and nothing said where the third went (ADR-0061). The board shows one column, the strip above it says which and how many, and a tap — or a swipe across the board, in the product — switches. Each column keeps its own head and its own actions; moving a card between columns is the card’s menu, which it has (SC 2.5.7). Switch the width axis to Compact.',
  args: { mode: 'phone' },
};

export const lanes: Story = {
  name: 'Split across lanes',
  about:
    'Scene #s5. In lanes the columns’ heads stand **once above the lanes** (`part="head"`) and each lane holds only cells (`part="cell"`): the cards of that column in that lane, without a head, a count or an add row. The board’s grid gives every column an equal share of the width, so a head stands over its cells in every lane. A cell is a region named by its column and its lane; a head is none, since it holds no card.',
  args: { mode: 'lanes' },
};

export const states: Story = {
  name: 'Headed by a state',
  about:
    'Scene #s6e. A board of a level that has no columns of its own groups by status: each head draws its status as a `StateLozenge` through `title`, while `name` stays the region’s name and the heading a reader hears.',
  args: { mode: 'states' },
};

export const givenColumns: Story = {
  name: 'A list’s own columns, one of them meaning done',
  about:
    'Scene #s10d. A list given columns of its own says in words which one means done: `doneTag` draws *means done* as a success badge in the head, folded or open, in place of the done mark. A board whose columns are a workflow’s, and a board in lanes (scene #s5), keep the mark alone; the caller decides by handing the words or not (UC-WRK-50 check 4).',
  args: { mode: 'givenColumns' },
};
