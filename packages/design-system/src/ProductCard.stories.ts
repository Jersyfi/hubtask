// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import ProductCardDemo from './_ProductCardDemo.svelte';

export default {
  title: 'Wave 3 · Domain/ProductCard',
  component: ProductCardDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const plain: Story = {
  name: 'Plain',
  about:
    'A product not yet in use, as the hub’s add sheet lists it (scene #s10e): its own tile, its name and one line, what it adds to the sidebar, and *Add* as an explicit button at the foot’s end, also on a card that adds no sidebar row - the card itself is no button. A card without an act is the head alone.',
};

export const need: Story = {
  name: 'With need',
  about: 'What adding it brings along, said before it acts: *Also adds Workflows* as a tag under the head (`StateLozenge shape="tag"`, as #s10e draws it, without a glyph); *Needs nothing more* where it brings nothing. Every card is flat with a hairline; Posts, the first of *Most used*, is the one card the sheet points at and is edged in the accent (`isFocal`). A long sidebar line wraps inside itself and *Add* keeps its place beside it.',
  args: { mode: 'need' },
};

export const added: Story = {
  name: 'Added',
  about: 'Once the hub has it, the button gives way to *Added*, the done lozenge; press *Add* on Time to see it change.',
  args: { mode: 'added' },
};

export const feet: Story = {
  name: 'Administration feet',
  about: 'Administration → Products (scene #s10h): a card that adds nothing to a sidebar says in its foot how far it is used (`footNote`: *In use in 6 hubs*, *In every hub*) and carries the caller’s act at the end (`footAct`: *Options*, which unfolds the card). Lists is always on: a tag at the head’s end and no switch. The cards are the page’s first level under its title, so their names are second-level headings (`level`).',
  args: { mode: 'feet' },
};

export const back: Story = {
  name: 'Back to the standard set',
  about: 'A hub’s Settings → Products (scene #s10f): the Wiki with its two changes as a tag, its options in the body, and the way back as the foot’s only act, at the foot’s start.',
  args: { mode: 'back' },
};

export const locked: Story = {
  name: 'Locked by the plan',
  about: 'Scene #s10h’s Whiteboards: the provider’s plan does not include it. The name is greyed, the tag with its lock says what holds it, and the reason stands as a sentence under the switch (`reason`); the switch points at that sentence, draws no bubble and does not move.',
  args: { mode: 'locked' },
};
