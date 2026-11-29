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
    'A product not yet in use, as the hub’s add sheet lists it (scene #s10e): its own tile, its name and one line, what it adds to the sidebar, and *Add* as an explicit button - the card itself is no button. A card without an act is the head alone.',
};

export const need: Story = {
  name: 'With need',
  about: 'What adding it brings along, said before it acts: *Also adds Workflows* as a tag under the head (`StateLozenge shape="tag"`, as #s10e draws it, without a glyph); *Needs nothing more* where it brings nothing. Every card is flat with a hairline; Posts, the first of *Most used*, is the one card the sheet points at and is edged in the accent (`isFocal`).',
  args: { mode: 'need' },
};

export const added: Story = {
  name: 'Added',
  about: 'Once the hub has it, the button gives way to *Added*, the done lozenge; press *Add* on Time to see it change.',
  args: { mode: 'added' },
};
