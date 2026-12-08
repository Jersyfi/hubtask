<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import LadderLine from './LadderLine.svelte';
  import Stack from './Stack.svelte';

  const { mode = 'chain' }: { mode?: 'chain' | 'apart' | 'german' } = $props();

  // Scene #s13's ladders: Scrum's with its typed Story, scaled agile's with a level that may be
  // skipped, and the classic project's phases with the log kept beside them.
  const scrum = [
    { name: 'Epic', shape: 'TASK', colorToken: 'violet' },
    { name: 'Story', shape: 'TASK', colorToken: 'blue', types: ['Story', 'Bug'] },
    { name: 'Sub-task', shape: 'WORK_PACKAGE' },
  ];
  const scaled = [
    { name: 'Epic', shape: 'TASK', colorToken: 'violet' },
    { name: 'Capability', shape: 'TASK', colorToken: 'amber', note: 'may be skipped' },
    { name: 'Feature', shape: 'TASK', colorToken: 'teal', types: ['Feature', 'ROAM risk'] },
    { name: 'Story', shape: 'TASK', colorToken: 'blue' },
    { name: 'Sub-task', shape: 'WORK_PACKAGE' },
  ];
  const classic = [
    { name: 'Phase', shape: 'TASK', colorToken: 'amber', note: 'nests', nests: true },
    { name: 'Work package', shape: 'WORK_PACKAGE', colorToken: 'teal' },
    { name: 'Activity', shape: 'ACTIVITY' },
    { name: 'Log entry', shape: 'TASK', colorToken: 'red', types: ['RAID item', 'Risk', 'Issue', 'Change request'], isApart: true },
  ];
  const german = [
    { name: 'Teilprojekt', shape: 'TASK', colorToken: 'amber' },
    { name: 'Teilaufgabe', shape: 'TASK', colorToken: 'orange', note: 'verschachtelt', nests: true },
    { name: 'Arbeitspaket', shape: 'WORK_PACKAGE', colorToken: 'teal' },
    { name: 'Vorgang', shape: 'ACTIVITY' },
  ];
</script>

{#if mode === 'chain'}
  <Stack gap="150">
    <LadderLine rungs={scrum} />
    <LadderLine rungs={scaled} />
  </Stack>
{:else if mode === 'apart'}
  <LadderLine rungs={classic} />
{:else}
  <LadderLine rungs={german} note="wie ein klassisches Projekt" />
{/if}
