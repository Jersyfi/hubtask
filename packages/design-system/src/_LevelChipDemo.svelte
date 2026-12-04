<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Inline from './Inline.svelte';
  import LevelChip from './LevelChip.svelte';
  import Stack from './Stack.svelte';

  const { mode = 'system' }: { mode?: 'system' | 'own' | 'hidden' | 'long' | 'icons' } = $props();

  // The scenes' colours (mockups.html, the level table): the three levels Hubtask ships, and a
  // product team's own ladder.
  const system = [
    { name: 'Task', shape: 'TASK', colorToken: 'blue' },
    { name: 'Work package', shape: 'WORK_PACKAGE', colorToken: 'teal' },
    { name: 'Activity', shape: 'ACTIVITY', colorToken: 'slate' },
  ];
  const own = [
    { name: 'Initiative', shape: 'TASK', colorToken: 'magenta' },
    { name: 'Epic', shape: 'TASK', colorToken: 'violet' },
    { name: 'Story', shape: 'TASK', colorToken: 'green' },
    { name: 'Sub-task', shape: 'WORK_PACKAGE', colorToken: 'lime' },
    { name: 'Phase', shape: 'TASK', colorToken: 'amber' },
  ];
</script>

{#if mode === 'system'}
  <Inline gap="100">
    {#each system as level (level.name)}<LevelChip {...level} />{/each}
  </Inline>
{:else if mode === 'own'}
  <Inline gap="100">
    {#each own as level (level.name)}<LevelChip {...level} />{/each}
  </Inline>
{:else if mode === 'icons'}
  <Inline gap="100">
    <LevelChip name="Initiative" shape="TASK" colorToken="violet" icon="rocket" />
    <LevelChip name="Ticket" shape="TASK" colorToken="red" icon="circle-alert" />
    <LevelChip name="Sub-task" shape="WORK_PACKAGE" colorToken="slate" icon="file-text" />
  </Inline>
{:else if mode === 'hidden'}
  <Inline gap="100">
    <LevelChip name="Epic" shape="TASK" colorToken="violet" />
    <LevelChip name="Story" shape="TASK" colorToken="green" isHidden hiddenLabel="hidden here" />
    <LevelChip name="Sub-task" shape="WORK_PACKAGE" colorToken="lime" />
  </Inline>
{:else}
  <Stack gap="100">
    <LevelChip name="Arbeitspaket der Vorplanung und Ausschreibung" shape="WORK_PACKAGE" colorToken="teal" />
    <span class="narrow"><LevelChip name="Arbeitspaket der Vorplanung und Ausschreibung" shape="WORK_PACKAGE" colorToken="teal" /></span>
  </Stack>
{/if}

<style>
  .narrow { display: block; max-inline-size: var(--layout-field-sm); }
</style>
