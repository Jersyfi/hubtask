<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Radio from './Radio.svelte';
  import Stack from './Stack.svelte';

  const { mode = 'resting' }: { mode?: 'resting' | 'gated' | 'headed' | 'states' | 'busy' } = $props();

  let small = $state('completion');
  let hidden = $state('schedule');
  let saving = $state('schedule');
  let isSaving = $state(false);
  // The save a caller would send, stood in for by a pause: busy while it runs.
  function save() {
    isSaving = true;
    setTimeout(() => (isSaving = false), 900);
  }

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
  {#if mode === 'states'}
    <div class="states">
      <Radio label="Repeat (md)" options={gated} bind:value={when} hint="When the next one appears." />
      <Radio label="Repeat (sm)" density="sm" options={gated} bind:value={small} />
      <Radio label="Repeat, with more about it" options={plain} bind:value={when} more="A repeat on the schedule makes the next entry even while this one is open." />
      <Radio label="Repeat, named by the place around it" isLabelHidden options={plain} bind:value={hidden} />
      <Radio label="Repeat, busy" options={plain} value="schedule" isBusy busyLabel="Saving" />
      <Radio label="Repeat, unavailable" options={plain} value="completion" disabledReason="Only the owner of the series can change it." />
      <Radio label="Repeat, wrong" options={plain} value="" error="Choose when the next one appears." />
    </div>
  {:else if mode === 'busy'}
    <!-- A choice reaches the caller as the inputs' own change event. -->
    <div onchange={save}><Radio label="Repeat" options={plain} bind:value={saving} isBusy={isSaving} busyLabel="Saving" /></div>
  {:else if mode === 'headed'}
    <h3 id="radio-demo-heading" class="heading">Show</h3>
    <Radio labelledBy="radio-demo-heading" options={levels} bind:value={shown} />
  {:else}
    <Radio label="Repeat" options={mode === 'gated' ? gated : plain} bind:value={when} />
  {/if}
</Stack>

<style>
  .states { display: grid; grid-template-columns: repeat(auto-fill, minmax(var(--layout-sidenav-width), 1fr)); gap: var(--sp-300); }

  .heading {
    margin: 0;
    color: var(--text-secondary);
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    text-transform: uppercase;
  }
</style>
