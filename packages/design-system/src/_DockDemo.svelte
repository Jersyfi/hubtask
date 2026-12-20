<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Button from './Button.svelte';
  import Dock, { type DockGroup, type DockPick } from './Dock.svelte';

  const { mode = 'groups' }: { mode?: 'groups' | 'reader' | 'pens' } = $props();

  let tool = $state('select');
  let held = $state(false);
  let picked = $state<DockPick | undefined>(undefined);

  const all = [
    { id: 'move', label: 'Move', tools: [{ id: 'select', label: 'Select', icon: 'mouse-pointer-2', key: 'V' }, { id: 'hand', label: 'Hand', icon: 'hand', key: 'H', detail: 'Dragging moves the board.' }] },
    { id: 'create', label: 'Create', tools: [
      { id: 'note', label: 'Note', icon: 'sticky-note', key: 'N', detail: 'Click places a note. Double click holds the tool.' },
      { id: 'shape', label: 'Shape', icon: 'shapes', key: 'R', hasFan: true },
      { id: 'text', label: 'Text', icon: 'type', key: 'T' },
    ] },
    { id: 'draw', label: 'Draw', tools: [
      { id: 'pen', label: 'Pen', icon: 'pencil', key: 'P', detail: 'Blue, medium. Press again for colour and width.', hasFan: true, tone: { colour: 'blue' } },
      { id: 'marker', label: 'Marker', icon: 'highlighter', key: 'M', detail: 'Amber, medium. Press again for colour and width.', hasFan: true, tone: { colour: 'amber', isSeeThrough: true } },
      { id: 'eraser', label: 'Eraser', icon: 'eraser', key: 'E' },
    ] },
    { id: 'talk', label: 'Conversation', tools: [{ id: 'comment', label: 'Comment', icon: 'message-circle', key: 'C' }] },
  ] as const;

  const groups = $derived<DockGroup[]>(
    (mode === 'reader' ? all.slice(0, 1) : mode === 'pens' ? all.filter((group) => group.id !== 'create') : all.filter((group) => group.id !== 'draw')).map((group) => ({
      ...group,
      tools: group.tools.map((each) => ({ ...each, isPressed: tool === each.id, isHeld: tool === each.id && held, isFanOpen: tool === each.id && each.id === 'shape' })),
    })),
  );

  function onpick(id: string, how: DockPick) {
    tool = id;
    held = how === 'hold';
    picked = how;
  }
</script>

{#snippet insert()}
  <Button size="sm" tone="subtle" icon="plus">Insert</Button>
{/snippet}

<div class="room">
  <Dock label="Tools" {groups} {onpick} end={mode === 'reader' ? undefined : insert} />
  <p class="said">{tool}{held ? ', held' : ''}{picked ? ` (${picked})` : ''}</p>
</div>

<style>
  .room { display: grid; justify-items: center; gap: var(--sp-200); padding: var(--sp-600) var(--sp-300) var(--sp-300); background: var(--bg-canvas); }
  .said { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
</style>
