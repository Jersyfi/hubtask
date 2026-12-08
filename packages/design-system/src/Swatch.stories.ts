// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import SwatchDemo from './_SwatchDemo.svelte';

export default {
  title: 'Wave 1 · Forms/Swatch',
  component: SwatchDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'zoom'],
} satisfies StoryMeta;

export const pickers: Story = {
  name: 'A colour and a symbol, one ring',
  about:
    'Where the picture is the option - a colour, a symbol, a cover - no radio dot stands beside it. The chosen one carries one ring, its own hairline edge in the accent, inside its box; "none" is dashed. Each picker is one radio group: Tab comes in on the chosen one, the arrows walk and choose. Focus is rule 5\'s ring outside the edge, since the edge is the chosen mark.',
};

export const colours: Story = {
  name: 'Colours alone',
  about: 'The ten label colours and "none": each named in words, its tooltip the name, so a colour is never told by its colour alone (rule 3).',
  args: { mode: 'colours' },
};
