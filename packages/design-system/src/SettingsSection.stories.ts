// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import SettingsSectionDemo from './_SettingsSectionDemo.svelte';

export default {
  title: 'Wave 6 · Compositions/SettingsSection',
  component: SettingsSectionDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'density', 'zoom'],
} satisfies StoryMeta;

export const passwords: Story = {
  name: 'Passwords',
  about:
    'The heading, a sentence and the state on the canvas; one region of setting rows below, quiet group labels between them, *Advanced* folded at the end, and the save bar that stays at the foot while values are changed.',
};

export const locked: Story = {
  name: 'A row locked by the installation',
  about:
    'The lock’s reason beside the control.',
  args: { isLocked: true },
};

export const titleHidden: Story = {
  name: 'The only section of its page',
  about:
    'Where the page’s own title already names the section, its heading is read by assistive technology only and the sentence stands first; the outline keeps the heading, so the regions below stay third-level.',
  args: { isTitleHidden: true },
};

export const cards: Story = {
  name: 'Cards on the canvas',
  about:
    'A hub’s Settings → Products (scene #s10f): the section holds product cards, each with its own hairline, so the region draws no frame around them and they stand on the canvas under the heading (`content="cards"`).',
  args: { content: 'cards' },
};
