// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import Demo from './_DockDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/Dock',
  component: Demo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const groups: Story = {
  name: 'Groups, a held tool and a fan',
  about:
    'One raised strip, the groups split by seams, each tool its glyph over its key. Tab reaches the dock once and the arrows walk it. Hover or focus a tool: its tooltip names it, says what it does in a few words and shows its key. A double click holds a tool (the dot); the shape tool carries the corner mark of its fan. At a phone\'s width the tools grow to a thumb\'s target and lose their keys.',
};

export const reader: Story = {
  name: 'A reader\'s dock',
  about: 'Only what does not write: select and hand, nothing after them.',
  args: { mode: 'reader' },
};

export const pens: Story = {
  name: 'The pens\' colours',
  about: 'A pen and a marker carry their colour as a dot at the button\'s top corner, the marker\'s see-through at opacity.marker, ringed in border.default, and the corner mark that says a second press opens their options. Their tooltip says the colour and the width in words. Under forced colours the dot keeps its colour inside a ring of the text colour.',
  args: { mode: 'pens' },
};
