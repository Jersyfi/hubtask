<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Files dragged over the board (§8.2, scene media): the whole board is the drop target, over its
  // islands, and says what will land and where. The board's frame takes the drag's events.
  import { Icon } from '@hubtask/design-system/components';

  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();

  const over = $derived(store.filesOver);
  const count = $derived(over ? over.pictures + over.pdfs + over.files : 0);
  const kinds = $derived(over ? [
    over.pictures > 0 ? t('app.whiteboards.drop_pictures', { count: over.pictures }) : '',
    over.files > 0 ? t('app.whiteboards.drop_files', { count: over.files }) : '',
    over.pdfs > 0 ? t('app.whiteboards.drop_pdfs', { count: over.pdfs }) : '',
  ].filter(Boolean) : []);
  const listed = $derived(kinds.length > 1 ? t('app.whiteboards.drop_kinds', { first: kinds.slice(0, -1).join(', '), last: kinds.at(-1) ?? '' }) : (kinds[0] ?? ''));
</script>

{#if over}
  <div class="drop" data-board-drop role="status">
    <div class="tint"></div>
    <div class="say">
      <span class="tile"><Icon name="cloud-upload" /></span>
      <strong>{t('app.whiteboards.drop_here', { count })}</strong>
      {#if listed}<span class="sub">{t('app.whiteboards.drop_where', { kinds: listed })}</span>{/if}
    </div>
  </div>
{/if}

<style>
  /* The whole board is the drop target (scene media): a dashed line a space step inside its edge,
     over the islands - raised as they are and after them, so it lies on top. */
  .drop { position: absolute; z-index: var(--z-raised); inset: var(--sp-200); display: grid; place-items: center; border: var(--bw-ring) dashed var(--accent-primary); border-radius: var(--r-xl); }
  .tint { position: absolute; inset: 0; border-radius: inherit; background: var(--accent-primary-subtle); opacity: 0.8; pointer-events: none; }
  .say { position: relative; display: flex; flex-direction: column; align-items: center; gap: var(--sp-150); text-align: center; padding: var(--sp-300) var(--sp-400); border-radius: var(--r-xl); background: var(--bg-raised); box-shadow: var(--shadow-overlay); pointer-events: none; }
  .say strong { font-size: var(--fs-300); font-weight: var(--fw-semibold); }
  .tile { display: inline-grid; place-items: center; inline-size: var(--sp-500); block-size: var(--sp-500); border-radius: var(--r-lg); background: var(--accent-primary-subtle); color: var(--text-brand); }
  .sub { color: var(--text-secondary); font-size: var(--fs-090); }
</style>
