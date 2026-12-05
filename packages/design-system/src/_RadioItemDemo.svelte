<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import RadioItem from './RadioItem.svelte';
  import Stack from './Stack.svelte';

  const { mode = 'table' }: { mode?: 'table' | 'states' } = $props();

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

{#if mode === 'states'}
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
  .said { color: var(--text-secondary); font-size: var(--fs-090); }
  .cell { display: inline-flex; padding: var(--sp-100); border: var(--bw-hairline) dashed var(--border-subtle); }
</style>
