// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import LevelChipDemo from './_LevelChipDemo.svelte';

export default {
  title: 'Wave 3 · Domain/LevelChip',
  component: LevelChipDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom', 'width'],
} satisfies StoryMeta;

export const system: Story = {
  name: 'The three system levels',
  about:
    'Task, Work package and Activity, each with the mark of its shape - a filled square, a half-filled one, a ring - before its name, in the label pair the caller hands in (scenes #s3, #s7).',
};

export const own: Story = {
  name: 'A team’s own levels',
  about:
    'Own levels stand on the same three shapes, so a ladder of Initiative, Epic, Story and Sub-task reads by its marks: the first three are whole, the sub-task half (scene #s4).',
  args: { mode: 'own' },
};

export const icons: Story = {
  name: 'With the level’s own icon',
  about:
    'Where the caller has the level’s configured icon - a ladder a template brings, previewed before it is added - the icon stands in place of the shape’s mark, in the level’s colour.',
  args: { mode: 'icons' },
};

export const hidden: Story = {
  name: 'A level this place hides',
  about:
    'Story hidden here: the chip turns quiet with a dashed edge and the struck eye, and a screen reader hears “hidden here” after the name, so it is not told by colour alone (rule 3).',
  args: { mode: 'hidden' },
};

export const long: Story = {
  name: 'A long name',
  about:
    'A name keeps one line and loses its end inside a narrow cell; the whole name is in its title. The mark never shrinks.',
  args: { mode: 'long' },
};
