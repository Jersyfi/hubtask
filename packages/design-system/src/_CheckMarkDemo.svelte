<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import CheckMark from './CheckMark.svelte';

  const { mode = 'states' }: { mode?: 'states' | 'rows' } = $props();

  const states = [
    { name: 'Off', props: {} },
    { name: 'On', props: { checked: true } },
    { name: 'Partly', props: { isIndeterminate: true } },
    { name: 'Busy', props: { isBusy: true } },
    { name: 'Invalid', props: { isInvalid: true } },
    { name: 'Off, unavailable', props: { isUnavailable: true } },
    { name: 'On, unavailable', props: { checked: true, isUnavailable: true } },
  ];

  // Rows that are themselves the control, as a listbox's options are: the box answers their hover
  // and their focus through `data-check-host`.
  let ticked = $state<string[]>(['Kitchen']);
  const rooms = ['Kitchen', 'Bath', 'Hall'];
  function toggle(room: string) {
    ticked = ticked.includes(room) ? ticked.filter((each) => each !== room) : [...ticked, room];
  }
</script>

{#if mode === 'rows'}
  <div class="rows" role="listbox" aria-label="Rooms" aria-multiselectable="true">
    {#each rooms as room (room)}
      <div
        class="row"
        role="option"
        tabindex="0"
        aria-selected={ticked.includes(room)}
        data-check-host=""
        onclick={() => toggle(room)}
        onkeydown={(event) => {
          if (event.key !== ' ' && event.key !== 'Enter') return;
          event.preventDefault();
          toggle(room);
        }}
      >
        <CheckMark checked={ticked.includes(room)} />{room}
      </div>
    {/each}
  </div>
{:else}
  <table class="grid">
    <thead><tr><th scope="col">State</th><th scope="col">md</th><th scope="col">sm</th></tr></thead>
    <tbody>
      {#each states as state (state.name)}
        <tr>
          <th scope="row">{state.name}</th>
          <td><CheckMark {...state.props} /></td>
          <td><CheckMark density="sm" {...state.props} /></td>
        </tr>
      {/each}
    </tbody>
  </table>
{/if}

<style>
  .grid { border-collapse: collapse; }
  .grid th, .grid td { padding: var(--sp-100) var(--sp-200); text-align: start; font-size: var(--fs-090); font-weight: var(--fw-regular); color: var(--text-secondary); }
  .rows { display: grid; gap: var(--sp-025); inline-size: var(--layout-sidenav-width); }
  .row { display: flex; align-items: center; gap: var(--sp-100); padding: var(--sp-100); border-radius: var(--r-md); cursor: pointer; }
  .row:hover, .row:focus-visible { background: var(--bg-surface-hover); }
  .row:focus-visible { outline: var(--bw-ring) solid transparent; }
</style>
