// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import TooltipDemo from './_TooltipDemo.svelte';

export default {
  title: 'Wave 1 · Overlays/Tooltip',
  component: TooltipDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'motion', 'zoom'],
} satisfies StoryMeta;

export const row: Story = {
  name: 'The four sides',
  about:
    'Tab to a button rather than hovering it: the tooltip belongs to focus as much as to the pointer, and Escape dismisses it (SC 1.4.13) without touching anything underneath — it is deliberately not in the layer register. Switch Direction to RTL and `inline-start` turns with the text.',
};

export const edges: Story = {
  name: 'Against the edge',
  about:
    'What ADR-0039 bought: the bubble flips to the other side rather than being cut off, during layout, by the engine - every engine on the support row has anchor positioning, and the browser job asks each of them.',
  args: { mode: 'edges' },
};

export const keys: Story = {
  name: 'A tool with its key',
  about:
    'Tier E carries a shortcut: the keys stand after the name as `Kbd` on the bubble\'s fill, and the control names them in `aria-keyshortcuts`. A `detail` says in a few words what the control does, a quieter line under the name - a board\'s tool (W-12).',
  args: { mode: 'keys' },
};

export const drawn: Story = {
  name: 'On a mark inside an SVG',
  about:
    'A canvas\'s mark is no HTML element and cannot be wrapped: the tooltip is given it as `control` and draws from a phantom over its box on the screen, measured as the pointer arrives. The mark keeps its own name; the bubble describes it.',
  args: { mode: 'drawn' },
};
