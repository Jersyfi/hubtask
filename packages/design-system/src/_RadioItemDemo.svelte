<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import RadioItem from './RadioItem.svelte';
  import Stack from './Stack.svelte';

  const { mode = 'table' }: { mode?: 'table' | 'states' | 'list' } = $props();

  // A pick list: a search's hits, each with the place it stands in.
  let picked = $state('');
  const hits = [
    { id: 'h1', title: 'Faster checkout everywhere', place: 'Portfolio › Initiatives 2027' },
    { id: 'h2', title: 'Faster checkout on the phone', place: 'Shop › Stories' },
    { id: 'h3', title: 'Checkout without an account', place: 'Shop › Stories' },
  ];

  // One group across a table's rows: the level whose entries are the board's columns.
  let board = $state('story');
  const levels = [
    { id: 'epic', name: 'Epic' },
    { id: 'story', name: 'Story' },
    { id: 'subtask', name: 'Sub-task' },
    { id: 'activity', name: 'Activity', reason: 'An activity has no columns of its own.' },
  ];

  let first = $state('on');
  let second = $state('on');
  let third = $state('');
</script>

{#if mode === 'list'}
  <ul class="hits" aria-label="Hits">
    {#each hits as hit (hit.id)}
      <li>
        <RadioItem name="pick-hit" value={hit.id} bind:group={picked} label={`Choose ${hit.title}`} layout="row" aria-describedby={`pick-${hit.id}`}>
          <span class="hit"><span>{hit.title}</span><span class="place" id={`pick-${hit.id}`}>{hit.place}</span></span>
        </RadioItem>
      </li>
    {/each}
  </ul>
  <p class="said">Chosen: {picked || 'nothing'}</p>
{:else if mode === 'states'}
  <Stack gap="200">
    <RadioItem name="states-a" value="off" bind:group={first} label="Not chosen" />
    <RadioItem name="states-a" value="on" bind:group={first} label="Chosen" />
    <RadioItem name="states-b" value="on" bind:group={second} label="Chosen, busy" isBusy busyLabel="Saving" />
    <RadioItem name="states-c" value="off" bind:group={third} label="Unavailable" disabledReason="Only one board level per ladder." />
    <RadioItem name="states-a" value="small" bind:group={first} label="Small, in a dense cell" density="sm" />
    <span class="cell"><RadioItem name="states-a" value="hidden" bind:group={first} label="Named by its row" isLabelHidden /></span>
  </Stack>
{:else}
  <table class="ladder">
    <thead>
      <tr><th scope="col">Level</th><th scope="col" id="radio-item-columns">In the columns</th></tr>
    </thead>
    <tbody>
      {#each levels as level (level.id)}
        <tr>
          <th scope="row">{level.name}</th>
          <td>
            <RadioItem
              name="board-level"
              value={level.id}
              bind:group={board}
              label={board === level.id ? 'Board level' : 'Work levels only'}
              density="sm"
              disabledReason={level.reason}
              aria-describedby="radio-item-columns"
            />
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
  <p class="said">Board level: {board}</p>
{/if}

<style>
  .ladder { border-collapse: collapse; }
  .ladder th, .ladder td { padding: var(--sp-100) var(--sp-200); border-block-end: var(--bw-hairline) solid var(--border-subtle); text-align: start; font-size: var(--fs-090); }
  .ladder thead th { color: var(--text-secondary); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
  .hits { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--sp-025); max-inline-size: var(--layout-field-md); }
  .hit { display: grid; }
  .place { color: var(--text-subtle); font-size: var(--fs-075); font-weight: var(--fw-regular); }
  .said { color: var(--text-secondary); font-size: var(--fs-090); }
  .cell { display: inline-flex; padding: var(--sp-100); border: var(--bw-hairline) dashed var(--border-subtle); }
</style>
