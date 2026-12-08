// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import BreadcrumbDemo from './_BreadcrumbDemo.svelte';

export default {
  title: 'Wave 2 · Structure/Breadcrumb',
  component: BreadcrumbDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'density', 'zoom', 'width'],
} satisfies StoryMeta;

export const three: Story = {
  name: 'Three crumbs',
  about:
    'A hub, a collection and an epic: a trail of up to five crumbs is drawn whole, as the scenes draw it (#s7). The current level is not a link and says so with `aria-current`.',
  args: { mode: 'three' },
};

export const six: Story = {
  name: 'Six crumbs',
  about:
    'Beyond five the trail collapses to `Hub / … / Parent / Current`: the first says which workspace, the last two what this is and what holds it. The ellipsis is a control that shows the levels in between in place - a breadcrumb that hid a level with no way to reach it would have removed navigation, not saved space.',
};

export const twelve: Story = {
  name: 'Twelve deep',
  about:
    'An activity under eleven nested phases, twelve deep in its collection (L-3): fourteen crumbs, three shown. Expanded, the trail wraps rather than scrolls.',
  args: { mode: 'twelve' },
};

export const marks: Story = {
  name: 'With marks',
  about:
    'Scene #s7’s trail: the hub’s tile before the hub and the epic’s level tile before the epic, drawn by the caller (`mark`) and hidden from a reader, since the name says it. A crumb without a mark draws none. The scene’s hub tile carries the hub’s initial; the design system has no letter tile, so the story draws the hub’s house (S6 hands the hub’s own mark in).',
  args: { mode: 'marks' },
};

export const long: Story = {
  name: 'The same depth in German',
  about:
    'Rule 4 on the component whose job is to fit a path into one line. Each label truncates on its own rather than the trail scrolling, so the last level — the one saying what you are looking at — is never the one pushed off the end.',
  args: { mode: 'long' },
};
