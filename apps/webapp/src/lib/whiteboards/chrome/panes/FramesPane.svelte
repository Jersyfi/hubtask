<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The frames' part of the pane: the frames in reading order, numbered as the phone pages them; a
  // press fits one.
  import { box, fit, withinFrame } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
</script>

<ol class="rows" aria-label={t('app.whiteboards.frames')}>
  {#each store.frames as frame, at (frame.id)}
    <li>
      <button type="button" class="row choice" class:current={store.selected.includes(frame.id)} data-board-frame-row={frame.id} onclick={() => { store.view = fit(store.view, box(frame)); store.choose([frame.id]); }}>
        <span class="number">{at + 1}</span>
        <span class="row-text">
          <span class="row-name">{frame.text || t('app.whiteboards.kind_frame')}</span>
          <span class="quiet small">{t('app.whiteboards.objects', { count: String(withinFrame(store.elements, frame).length - 1) })}</span>
        </span>
      </button>
    </li>
  {:else}
    <li class="quiet none">{t('app.whiteboards.no_frames')}</li>
  {/each}
</ol>

<style>
  .rows { display: grid; gap: var(--sp-025); margin: 0; padding: 0; list-style: none; }
  .row { display: grid; grid-template-columns: auto 1fr auto; align-items: center; gap: var(--sp-100); padding: var(--sp-100); border-radius: var(--r-md); color: var(--text-secondary); }
  .row-text { display: grid; min-inline-size: 0; }
  .row-name { overflow: hidden; color: var(--text-primary); font-weight: var(--fw-semibold); text-overflow: ellipsis; white-space: nowrap; }
  .quiet { margin: 0; color: var(--text-secondary); }
  .small { font-size: var(--fs-075); }
  .none { padding: var(--sp-200) 0; text-align: center; }
  .row.choice { inline-size: 100%; border: 0; background: none; font: inherit; text-align: start; cursor: pointer; }
  .row.choice:hover { background: var(--bg-surface-hover); }
  .row.choice.current { background: var(--accent-primary-subtle); }
  .number { display: inline-grid; place-items: center; inline-size: var(--sp-300); block-size: var(--sp-300); border-radius: var(--r-md); background: var(--bg-surface-sunken); color: var(--text-primary); font-size: var(--fs-075); font-weight: var(--fw-semibold); font-variant-numeric: tabular-nums; }
  .choice:hover, .choice:focus-visible { background: var(--bg-surface-hover); }
</style>
