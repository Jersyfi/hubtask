// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import type { Story, StoryMeta } from '../workbench/lib/story.ts';
import ContextMenuDemo from './_ContextMenuDemo.svelte';

export default {
  title: 'Wave 7 · Work surface/ContextMenu',
  component: ContextMenuDemo,
  status: 'draft',
  axes: ['theme', 'dir', 'text', 'zoom'],
} satisfies StoryMeta;

export const atPointer: Story = {
  name: 'At the pointer',
  about: 'Right-click the surface: the menu opens at the pointer with its first item focused. Arrows walk it, Home and End jump, a letter jumps to the item it starts, Escape or a press outside closes it and gives focus back, Tab closes it and moves on. Each item carries its keys at its end, as `Kbd`, and names them in `aria-keyshortcuts`. On a phone\'s width it is a sheet from the foot.',
};

export const topStart: Story = { name: 'Near the top start', about: 'Opened at the top start corner: it opens below and after the point.', args: { corner: 'top-start' } };
export const topEnd: Story = { name: 'Near the top end', about: 'At the top end corner it shifts back inside the viewport.', args: { corner: 'top-end' } };
export const bottomStart: Story = { name: 'Near the bottom start', about: 'At the foot it flips above the point.', args: { corner: 'bottom-start' } };
export const bottomEnd: Story = { name: 'Near the bottom end', about: 'At the bottom end corner it flips above and shifts back.', args: { corner: 'bottom-end' } };

export const inRoom: Story = {
  name: 'Kept inside a room',
  about: 'Given a room - a canvas\'s room between its islands - the menu stays inside that element\'s box: right-click near the surface\'s foot or end and it opens moved up and back until it meets them, never over what stands above the room; a menu taller than the room scrolls inside it.',
  args: { isInRoom: true, corner: 'bottom-end' },
};

export const withHead: Story = {
  name: 'With its name as a head',
  about: 'A canvas\'s small menu of what to put at a point: its name stands above the items as a small head outside the list, and an item\'s quieter line under its label says what it puts. The arrows walk the items only.',
  args: { isPutting: true },
};
