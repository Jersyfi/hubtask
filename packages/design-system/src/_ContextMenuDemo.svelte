<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import ContextMenu from './ContextMenu.svelte';
  import type { MenuItem } from './overlay.ts';

  const { corner = 'none', isPutting = false, isInRoom = false }: { corner?: 'none' | 'top-start' | 'top-end' | 'bottom-start' | 'bottom-end'; isPutting?: boolean; isInRoom?: boolean } = $props();

  /** A canvas's small menu of what to put at a point: its name as its head, a line under two items. */
  const PUT: MenuItem[] = [
    { id: 'note', label: 'Note', icon: 'sticky-note' },
    { id: 'shape', label: 'Shape', icon: 'shapes', description: 'The last one chosen: rounded' },
    { id: 'text', label: 'Text', icon: 'type' },
    { id: 'line', label: 'Just the line', icon: 'move-up-right', description: 'The end stays free', hasSeparatorBefore: true },
  ];
  const ACTS: MenuItem[] = [
    { id: 'copy', label: 'Copy', icon: 'copy', shortcut: { drawn: ['⌘', 'C'], aria: 'Meta+C' } },
    { id: 'duplicate', label: 'Duplicate', icon: 'copy', shortcut: { drawn: ['⌘', 'D'], aria: 'Meta+D' } },
    { id: 'task', label: 'Task from it', icon: 'square-check', hasSeparatorBefore: true },
    { id: 'comment', label: 'Comment', icon: 'message-circle' },
    { id: 'lock', label: 'Lock', icon: 'lock', hasSeparatorBefore: true, shortcut: { drawn: ['⌘', 'Shift', 'L'], aria: 'Meta+Shift+L' } },
    { id: 'remove', label: 'Delete', icon: 'trash', isDestructive: true, hasSeparatorBefore: true, shortcut: { drawn: ['Delete'], aria: 'Delete' } },
  ];

  let open = $state<{ x: number; y: number } | undefined>(undefined);
  let chosen = $state('');
  let area = $state<HTMLElement | null>(null);

  function at(event: MouseEvent) {
    event.preventDefault();
    open = { x: event.clientX, y: event.clientY };
  }

  // A corner opens it there at once, so its flip and shift at an edge can be seen.
  $effect(() => {
    if (corner === 'none' || !area) return;
    const box = area.getBoundingClientRect();
    open = {
      x: corner.endsWith('end') ? box.right - 4 : box.left + 4,
      y: corner.startsWith('bottom') ? box.bottom - 4 : box.top + 4,
    };
  });
</script>

<div class="area" role="application" aria-label="A surface" bind:this={area} oncontextmenu={at}>
  <p>Right-click anywhere here.</p>
  {#if chosen}<p>Chosen: {chosen}</p>{/if}
</div>
<ContextMenu label={isPutting ? 'Put here' : 'Note'} isLabelShown={isPutting} items={isPutting ? PUT : ACTS} point={open ?? { x: 0, y: 0 }} isOpen={!!open} room={isInRoom ? area : null} onselect={(id) => (chosen = id)} onClose={() => (open = undefined)} />

<style>
  .area {
    display: grid;
    place-content: center;
    block-size: calc(var(--sp-1000) * 4);
    border: var(--bw-hairline) dashed var(--border-default);
    border-radius: var(--r-lg);
    background: var(--bg-canvas);
  }
</style>
