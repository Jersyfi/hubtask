<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts" module>
  /** One level of a ladder as a line draws it: its chip, the types it offers, a word after it. */
  export interface LadderRung {
    /** The level's name, resolved. Content of the workspace or a template, not a message code. */
    readonly name: string;
    /** `TASK`, `WORK_PACKAGE` or `ACTIVITY`. */
    readonly shape: string;
    /** One of the ten label tokens; another value falls back to slate. */
    readonly colorToken?: string;
    /** The entry types the level offers, named on its chip where it offers more than one. */
    readonly types?: readonly string[];
    /** A word after the chip: that it nests, or that it may be skipped. */
    readonly note?: string;
    /** Whether the level nests under itself: drawn with the repeat mark before its note. */
    readonly nests?: boolean;
    /** A level beside the chain rather than under the one before it: set off by a dot, not an arrow. */
    readonly isApart?: boolean;
  }
</script>

<script lang="ts">
  // A ladder in one line (#s13): the levels top down as their chips, joined by arrows, the types a
  // level offers on its chip and a quiet word after it. A level beside the chain - a log kept apart
  // from the phases - follows after a dot. The arrows are marks; a reader hears the names in order.
  import Icon from './Icon.svelte';
  import LevelChip from './LevelChip.svelte';

  interface Props {
    rungs: readonly LadderRung[];
    /** A quiet note after the last level: "with the teams' epics as parts". */
    note?: string;
    id?: string;
  }

  const { rungs, note, id }: Props = $props();
</script>

<span class="ladder" {id}>
  {#each rungs as rung, i (i)}
    {#if i > 0}
      {#if rung.isApart}<span class="apart" aria-hidden="true">·</span>
      {:else}<span class="step" aria-hidden="true"><Icon name="arrow-right" size="sm" /></span>{/if}
    {/if}
    <span class="rung" data-typed={rung.types && rung.types.length > 1 ? '' : undefined}>
      <LevelChip name={rung.name} shape={rung.shape} colorToken={rung.colorToken} />
      {#if rung.types && rung.types.length > 1}<span class="types">{rung.types.join(' · ')}</span>{/if}
    </span>
    {#if rung.note}
      <span class="note">{#if rung.nests}<span class="mark" aria-hidden="true"><Icon name="repeat" size="sm" /></span>{/if}{rung.note}</span>
    {/if}
  {/each}
  {#if note}<span class="note">{note}</span>{/if}
</span>

<style>
  .ladder { display: flex; flex-wrap: wrap; align-items: center; gap: calc(var(--sp-050) + var(--sp-025)); min-inline-size: 0; }

  /* A level offering several types is a pill around its chip, the types quiet beside it. */
  .rung { display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050); min-inline-size: 0; max-inline-size: 100%; }
  .rung[data-typed] {
    padding-inline-end: var(--sp-100);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
  }

  /* The types wrap inside their pill rather than out of a narrow tile. */
  .types, .note { color: var(--text-secondary); font-size: var(--fs-050); }
  .types { min-inline-size: 0; overflow-wrap: anywhere; }
  .note { display: inline-flex; align-items: center; gap: var(--sp-025); }

  .step, .apart, .mark { display: inline-flex; color: var(--text-subtle); }
  .step :global(.icon), .mark :global(.icon) { inline-size: var(--fs-075); block-size: var(--fs-075); }
</style>
