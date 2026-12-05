<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import FilterChips, { type FilterChip } from './FilterChips.svelte';
  import Stack from './Stack.svelte';

  const { mode = 'single' }: { mode?: 'single' | 'multiple' | 'action' | 'one-line' | 'states' } = $props();

  const kinds: FilterChip[] = [
    { id: 'all', label: 'Everything', count: 42 },
    { id: 'entries', label: 'Entries', icon: 'square-check', count: 30 },
    { id: 'pages', label: 'Pages', icon: 'file-text', count: 9 },
    { id: 'posts', label: 'Posts', count: 3 },
    { id: 'files', label: 'Files', count: 0, unavailableReason: 'Files are not searched in this workspace.' },
  ];
  const groups: FilterChip[] = [
    { id: 'planning', label: 'Planning' },
    { id: 'service', label: 'Service' },
    { id: 'people', label: 'People and teams' },
    { id: 'operations', label: 'Operations' },
  ];

  const templates: FilterChip[] = [
    { id: 'announcement', label: 'Announcement', mark: '📣' },
    { id: 'release', label: 'Release note', mark: '🚀' },
    { id: 'review', label: 'Monthly review', mark: '📅' },
  ];

  let kind = $state<readonly string[]>(['all']);
  let shown = $state<readonly string[]>(['planning', 'people']);
  let started = $state<readonly string[]>([]);
  let starts = $state(0);
</script>

{#if mode === 'states'}
  <Stack gap="300">
    {#each ['md', 'sm'] as const as size (size)}
      <FilterChips label={`One of them, ${size}`} chips={kinds} selected={['entries']} {size} />
      <FilterChips label={`Several, ${size}`} chips={groups} selected={['planning', 'operations']} isMultiple {size} />
    {/each}
  </Stack>
{:else if mode === 'multiple'}
  <Stack gap="200">
    <FilterChips label="Template groups" chips={groups} bind:selected={shown} isMultiple />
    <p class="said">Shown: {shown.join(', ') || 'none'}</p>
  </Stack>
{:else if mode === 'one-line'}
  <FilterChips label="Kind" chips={kinds} bind:selected={kind} size="sm" isOneLine />
{:else if mode === 'action'}
  <Stack gap="200">
    <FilterChips label="With a template" chips={templates} bind:selected={started} isAction onchange={() => (starts += 1)} />
    <p class="said">Started: {started.join(', ') || 'none'} · {starts} starts</p>
  </Stack>
{:else}
  <Stack gap="200">
    <FilterChips label="Kind" chips={kinds} bind:selected={kind} />
    <p class="said">Kind: {kind.join(', ')}</p>
  </Stack>
{/if}

<style>
  .said { margin: 0; color: var(--text-secondary); font-size: var(--fs-090); }
</style>
