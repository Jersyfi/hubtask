<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import CheckMark from './CheckMark.svelte';
  import DoneMark from './DoneMark.svelte';
  import RadioMark from './RadioMark.svelte';

  const { mode = 'steps' }: { mode?: 'steps' | 'states' } = $props();

  const steps = [
    { name: 'Name your workspace', isDone: true },
    { name: 'Invite the people you work with', isDone: true },
    { name: 'Create your first collection', isDone: false },
    { name: 'Connect your calendar', isDone: false },
  ];
</script>

{#if mode === 'states'}
  <table class="grid">
    <thead><tr><th scope="col">State</th><th scope="col">md</th><th scope="col">sm</th><th scope="col">Beside the controls it must not look like</th></tr></thead>
    <tbody>
      <tr><th scope="row">Waiting</th><td><DoneMark /></td><td><DoneMark size="sm" /></td><td class="beside"><DoneMark /><RadioMark /><CheckMark /></td></tr>
      <tr><th scope="row">Done</th><td><DoneMark isDone /></td><td><DoneMark isDone size="sm" /></td><td class="beside"><DoneMark isDone /><RadioMark checked /><CheckMark checked /></td></tr>
    </tbody>
  </table>
{:else}
  <ol class="steps">
    {#each steps as step (step.name)}
      <li data-done={step.isDone ? '' : undefined}><DoneMark isDone={step.isDone} label={step.isDone ? 'Done' : 'Not done yet'} /><span>{step.name}</span></li>
    {/each}
  </ol>
{/if}

<style>
  .grid { border-collapse: collapse; }
  .grid th, .grid td { padding: var(--sp-100) var(--sp-200); text-align: start; font-size: var(--fs-090); font-weight: var(--fw-regular); color: var(--text-secondary); }
  .beside { display: flex; gap: var(--sp-100); }
  .steps { display: grid; gap: var(--sp-100); margin: 0; padding: 0; list-style: none; }
  .steps li { display: flex; align-items: center; gap: var(--sp-100); font-size: var(--fs-100); }
  .steps li[data-done] span { color: var(--text-subtle); }
</style>
