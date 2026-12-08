<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import CheckMark from './CheckMark.svelte';
  import RadioMark from './RadioMark.svelte';

  const states = [
    { name: 'Not chosen', props: {} },
    { name: 'Chosen', props: { checked: true } },
    { name: 'Busy', props: { checked: true, isBusy: true } },
    { name: 'Not chosen, unavailable', props: { isUnavailable: true } },
    { name: 'Chosen, unavailable', props: { checked: true, isUnavailable: true } },
  ];
</script>

<table class="grid">
  <thead><tr><th scope="col">State</th><th scope="col">md</th><th scope="col">sm</th><th scope="col">Beside a box</th></tr></thead>
  <tbody>
    {#each states as state (state.name)}
      <tr>
        <th scope="row">{state.name}</th>
        <td><RadioMark {...state.props} /></td>
        <td><RadioMark density="sm" {...state.props} /></td>
        <td class="beside"><RadioMark {...state.props} /><CheckMark checked={state.props.checked} isUnavailable={state.props.isUnavailable} /></td>
      </tr>
    {/each}
  </tbody>
</table>

<style>
  .grid { border-collapse: collapse; }
  .grid th, .grid td { padding: var(--sp-100) var(--sp-200); text-align: start; font-size: var(--fs-090); font-weight: var(--fw-regular); color: var(--text-secondary); }
  .beside { display: flex; gap: var(--sp-100); }
</style>
