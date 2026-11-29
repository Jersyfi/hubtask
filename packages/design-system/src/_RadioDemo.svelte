<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Radio from './Radio.svelte';
  import Stack from './Stack.svelte';

  const { mode = 'resting' }: { mode?: 'resting' | 'gated' | 'headed' } = $props();

  let when = $state('completion');
  let shown = $state('story');

  const levels = [
    { value: 'epic', label: 'Epics' },
    { value: 'story', label: 'Stories' },
    { value: 'subtask', label: 'Sub-tasks' },
    { value: 'tree', label: 'Everything as a tree', icon: 'tree' as const },
  ];

  const plain = [
    { value: 'schedule', label: 'On the schedule', hint: 'The next entry appears whether or not this one is done.' },
    { value: 'completion', label: 'When this one is completed' },
  ];

  const gated = [
    ...plain,
    { value: 'manual', label: 'Only when asked', disabledReason: 'Not available for an activity.' },
  ];
</script>

<Stack gap="300">
  {#if mode === 'headed'}
    <h3 id="radio-demo-heading" class="heading">Show</h3>
    <Radio labelledBy="radio-demo-heading" options={levels} bind:value={shown} />
  {:else}
    <Radio label="Repeat" options={mode === 'gated' ? gated : plain} bind:value={when} />
  {/if}
</Stack>

<style>
  .heading {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    text-transform: uppercase;
  }
</style>
