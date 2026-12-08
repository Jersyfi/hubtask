<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Button from './Button.svelte';
  import Input from './Input.svelte';
  import Inline from './Inline.svelte';
  import SegmentedControl, { type Segment } from './SegmentedControl.svelte';
  import Stack from './Stack.svelte';

  const { mode = 'counts' }: { mode?: 'counts' | 'sizes' | 'icons' | 'unavailable' } = $props();

  const counts: Segment[][] = [
    [{ id: 'on', label: 'On' }, { id: 'off', label: 'Off' }],
    [{ id: 'week', label: 'Week' }, { id: 'month', label: 'Month' }, { id: 'quarter', label: 'Quarter' }],
    [{ id: 'all', label: 'All open' }, { id: 'mine', label: 'Mine' }, { id: 'breach', label: 'About to breach' }, { id: 'waiting', label: 'Waiting' }],
    [{ id: 'd', label: 'Day' }, { id: 'w', label: 'Week' }, { id: 'm', label: 'Month' }, { id: 'q', label: 'Quarter' }, { id: 'y', label: 'Year' }],
  ];
  const chosen = $state(counts.map((each) => each[0]?.id ?? ''));
  let size = $state('week');
  let small = $state('week');
  let icons = $state('list');
</script>

{#if mode === 'counts'}
  <Stack gap="200">
    {#each counts as segments, at (at)}
      <SegmentedControl label={`${segments.length} answers`} {segments} bind:selected={chosen[at]} />
    {/each}
  </Stack>
{:else if mode === 'sizes'}
  <Stack gap="300">
    <Inline gap="100" align="end">
      <Input label="Name" value="Sprint review" />
      <SegmentedControl label="Period" segments={counts[1] ?? []} bind:selected={size} />
      <Button tone="secondary">Save</Button>
    </Inline>
    <Inline gap="100" align="center">
      <Input label="Filter" isLabelHidden size="sm" placeholder="Filter" />
      <SegmentedControl label="Period" size="sm" segments={counts[1] ?? []} bind:selected={small} />
      <Button size="sm" tone="secondary">Apply</Button>
    </Inline>
  </Stack>
{:else if mode === 'icons'}
  <Inline gap="200" align="center">
    <SegmentedControl label="Layout" isIconOnly segments={[{ id: 'list', label: 'List', icon: 'list' }, { id: 'grid', label: 'Grid', icon: 'layout-grid' }]} bind:selected={icons} />
    <SegmentedControl label="Layout" size="sm" isIconOnly segments={[{ id: 'list', label: 'List', icon: 'list' }, { id: 'grid', label: 'Grid', icon: 'layout-grid' }]} bind:selected={icons} />
  </Inline>
{:else}
  <SegmentedControl
    label="Show"
    segments={[
      { id: 'list', label: 'List' },
      { id: 'timeline', label: 'Timeline', unavailableReason: 'The timeline needs start dates.' },
      { id: 'board', label: 'Board' },
    ]}
  />
{/if}
