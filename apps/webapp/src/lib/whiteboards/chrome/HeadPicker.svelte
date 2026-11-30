<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts" module>
  import { HEAD_SHAPES, type Head } from '@hubtask/whiteboard';

  /** A head's picture: a short line ending in the head as the board draws it, its tip at the end. */
  export function headPicture(head: Head): { d: string; isOpen: boolean } | undefined {
    return head === 'NONE' ? undefined : HEAD_SHAPES[head];
  }
</script>

<script lang="ts">
  // The six heads of one end as pictures (the concept's §5.3, scene select's Heads): each button a
  // line ending in its head, named by it, the one the end carries pressed; *Swap ends* under them.
  import { Button } from '@hubtask/design-system/components';
  import { HEADS } from '@hubtask/whiteboard';

  import { t } from '../../i18n/i18n.svelte.ts';

  interface Props {
    heading: string;
    value: Head;
    onpick: (head: Head) => void;
    onswap: () => void;
  }

  const { heading, value, onpick, onswap }: Props = $props();
</script>

<div class="heads" data-board-heads>
  <p class="heads-head" id="board-heads-head">{heading}</p>
  <div class="heads-grid" role="group" aria-labelledby="board-heads-head">
    {#each HEADS as head (head)}
      {@const drawn = headPicture(head)}
      <button type="button" class="head" aria-pressed={head === value} data-head={head} onclick={() => onpick(head)}>
        <svg viewBox="-36 -8 40 16" aria-hidden="true">
          <path class="stem" d={`M -34 0 H ${drawn ? (drawn.isOpen ? -1 : -8) : 0}`} />
          {#if drawn}<path class="tip" class:open={drawn.isOpen} d={drawn.d} />{/if}
        </svg>
        <span>{t(`app.whiteboards.connector_head_${head.toLowerCase()}`)}</span>
      </button>
    {/each}
  </div>
  <div class="heads-foot"><Button size="sm" tone="subtle" icon="arrow-right-left" onclick={onswap}>{t('app.whiteboards.connector_swap')}</Button></div>
</div>

<style>
  .heads { display: flex; flex-direction: column; gap: var(--sp-100); }
  .heads-head { margin: 0; font-size: var(--fs-090); font-weight: var(--fw-semibold); }
  .heads-grid { display: grid; grid-template-columns: repeat(3, calc(var(--sp-800) + var(--sp-100))); gap: var(--sp-050); }
  .head {
    display: grid; justify-items: center; gap: var(--sp-025); padding: var(--sp-050);
    border: var(--bw-hairline) solid transparent; border-radius: var(--r-md); background: transparent;
    color: var(--text-primary); font: inherit; font-size: var(--fs-075); cursor: pointer;
  }
  .head:hover { background: var(--bg-surface-sunken); }
  .head[aria-pressed='true'] { background: var(--accent-primary-subtle); border-color: var(--accent-primary); color: var(--text-brand); }
  .head:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--bw-ring); }
  .head svg { inline-size: var(--sp-500); overflow: visible; }
  .stem { fill: none; stroke: currentColor; stroke-width: var(--layout-line-medium); }
  .tip { fill: currentColor; }
  .tip.open { fill: none; stroke: currentColor; stroke-width: var(--layout-line-medium); stroke-linecap: round; stroke-linejoin: round; }
  .heads-foot { border-block-start: var(--bw-hairline) solid var(--border-subtle); padding-block-start: var(--sp-050); }
</style>
