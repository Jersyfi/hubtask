<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import { untrack } from 'svelte';
  import SwatchGroup, { type SwatchOption } from './SwatchGroup.svelte';

  const { withPaper = false, withInk = false, look = 'fill' }: { withPaper?: boolean; withInk?: boolean; look?: 'fill' | 'line' | 'marker' | 'board' } = $props();
  const LABELS: SwatchOption[] = [
    { value: 'amber', label: 'Amber', token: 'amber' }, { value: 'orange', label: 'Orange', token: 'orange' },
    { value: 'red', label: 'Red', token: 'red' }, { value: 'magenta', label: 'Magenta', token: 'magenta' },
    { value: 'violet', label: 'Violet', token: 'violet' }, { value: 'blue', label: 'Blue', token: 'blue' },
    { value: 'teal', label: 'Teal', token: 'teal' }, { value: 'green', label: 'Green', token: 'green' },
    { value: 'lime', label: 'Lime', token: 'lime' }, { value: 'slate', label: 'Slate', token: 'slate' },
  ];
  const BOARD: SwatchOption[] = [
    { value: 'DEFAULT', label: 'Default', token: 'canvas' }, { value: 'AMBER', label: 'Amber', token: 'amber' },
    { value: 'BLUE', label: 'Blue', token: 'blue' }, { value: 'GREEN', label: 'Green', token: 'green' },
    { value: 'VIOLET', label: 'Violet', token: 'violet' },
  ];
  const options = $derived(look === 'board' ? BOARD : withInk ? [{ value: 'ink', label: 'Ink', token: 'ink' as const }, ...LABELS]
    : withPaper ? [...LABELS, { value: 'paper', label: 'Paper', token: 'paper' as const }, { value: 'none', label: 'None', token: 'none' as const }] : LABELS);
  let value = $state(untrack(() => (look === 'board' ? 'AMBER' : look === 'line' ? 'blue' : withInk ? 'ink' : 'amber')));
</script>

<div class="frame">
  <SwatchGroup label="Colour" {value} {options} {look} onchange={(next) => (value = next)} />
  <p class="said">Chosen: {value}</p>
</div>

<style>
  .frame { display: grid; gap: var(--sp-150); justify-items: start; padding: var(--sp-200); }
  .said { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
</style>
