<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An empty board's first minute: what to do, said in its middle where the eye is, and on a board
  // just made the sheet of templates (scene wnew).
  import { Button, Dialog, Kbd, ProductTile } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import BoardTemplates, { templateOf, type BoardStart } from '../BoardTemplates.svelte';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store, onbegin }: { store: BoardStore; onbegin?: (choice: BoardStart) => void } = $props();

  function begin(choice: BoardStart) {
    store.isBeginning = false;
    const name = templateOf(choice);
    if (name) store.putTemplate(name);
    onbegin?.(choice);
  }
</script>

{#if store.elements.length === 0 && (store.isLive || store.status !== 'connecting')}
  <div class="blank" class:beginning={store.isBeginning} data-board-blank>
    {#if store.writable}
      <!-- The first use's hint (scene wnew 2): the three ways in, as keys. -->
      <span class="blank-mark"><ProductTile icon="layout-template" product="whiteboards" size="md" /></span>
      <p class="blank-title">{t('app.whiteboards.first_title')}</p>
      {#if viewport.isCompact}
        <p class="quiet">{t('app.whiteboards.first_phone')}</p>
      {:else}
        <p class="quiet keys" data-board-first-use>
          <Kbd>N</Kbd> {t('app.whiteboards.first_note')} · <Kbd>{t('app.whiteboards.first_double')}</Kbd> {t('app.whiteboards.first_double_does')} · <Kbd>{t('app.whiteboards.first_space')}</Kbd> {t('app.whiteboards.first_space_does')}
        </p>
      {/if}
      {#if !store.isBeginning}
        <Button size="sm" tone="secondary" icon="layout-template" onclick={() => (store.isTemplating = true)}>{t('app.whiteboards.template_put_menu')}</Button>
      {/if}
    {:else}
      <p class="blank-title">{t('app.whiteboards.blank_read')}</p>
    {/if}
  </div>
{/if}
{#if store.isBeginning}
  <!-- The overlay ladder's own dialog: closing it without a choice leaves the board empty. -->
  <Dialog size="l" isOpen={true} title={t('app.whiteboards.begin_title')} dismissLabel={t('app.whiteboards.begin_leave_empty')}
    onClose={() => { if (store.isBeginning) begin('BLANK'); }}>
    <div class="begin" data-board-begin>
      <p class="quiet">{t('app.whiteboards.begin_body')}</p>
      <BoardTemplates look="tiles" bind:chosen={store.templateStart} onpick={begin} />
    </div>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => begin('BLANK')}>{t('app.whiteboards.begin_leave_empty')}</Button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .quiet { margin: 0; color: var(--text-secondary); }
  /* An empty board says what to do in its middle, where the eye is. */
  .blank {
    position: absolute;
    inset: 0;
    margin: auto;
    inline-size: fit-content;
    block-size: fit-content;
    display: grid;
    justify-items: center;
    gap: var(--sp-100);
    max-inline-size: min(calc(100% - 2 * var(--sp-300)), var(--layout-pane-width));
    text-align: center;
    pointer-events: none;
  }
  .blank :global(button) { pointer-events: auto; }
  .blank-title { margin: 0; font-size: var(--fs-300); font-weight: var(--fw-semibold); color: var(--text-primary); }
  .blank.beginning { inset-block: calc(var(--sp-1600) + var(--sp-400)) auto; margin-block: 0; }
  .keys { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: var(--sp-050); }
  .begin { display: grid; gap: var(--sp-200); }
</style>
