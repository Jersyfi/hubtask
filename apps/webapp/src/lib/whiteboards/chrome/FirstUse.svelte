<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An empty board's first minute: what to do, said in its middle where the eye is, and on a board
  // just made the new board's sheet (`specification-client.md` §12.1, scene `empty`).
  import { Button, Kbd, ProductTile } from '@hubtask/design-system/components';
  import { untrack } from 'svelte';

  import { containers } from '../../data/containers.svelte.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import { type Start } from '../starts.ts';
  import { putStart } from './putStart.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import NewBoard from './NewBoard.svelte';

  const { store, onbegin }: { store: BoardStore; onbegin?: (choice: Start, name: string) => void } = $props();

  let chosen = $state<Start>('BLANK');
  const hubs = $derived([{ id: store.board.hub_id, label: containers.find(store.board.hub_id)?.name ?? '' }]);

  /**
   * The start asked for while the board's live document has not arrived: a board takes no change
   * before it (`BoardStore.isConnecting`), so the sheet waits, busy, and puts it once it is there -
   * never naming the board after a template it does not hold.
   */
  let asked = $state<{ choice: Start; name: string } | undefined>(undefined);

  $effect(() => {
    const start = asked;
    if (!start || store.isConnecting) return;
    untrack(() => {
      asked = undefined;
      void use(start.choice, start.name);
    });
  });

  async function use(choice: Start, name: string) {
    store.isBeginning = false;
    if (await putStart(store, choice, name)) onbegin?.(choice, name);
  }

  function leaveEmpty() {
    asked = undefined;
    if (!store.isBeginning) return;
    store.isBeginning = false;
    onbegin?.('BLANK', store.board.title);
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
      <!-- A phone offers no templates on a board (the concept's §6.10). -->
      {#if !store.isBeginning && !viewport.isCompact}
        <Button size="sm" tone="secondary" icon="layout-template" onclick={() => (store.isTemplating = true)}>{t('app.whiteboards.template_put_menu')}</Button>
      {/if}
    {:else}
      <p class="blank-title">{t('app.whiteboards.blank_read')}</p>
    {/if}
  </div>
{/if}
{#if store.isBeginning}
  <!-- Closing it without a choice leaves the board empty, its name ready to be typed over. -->
  <NewBoard bind:chosen {hubs} hubId={store.board.hub_id} blankName={store.board.title} isBusy={asked !== undefined}
    onuse={(choice, _hub, name) => (asked = { choice, name })}
    onempty={leaveEmpty}
    onimport={() => { store.isBeginning = false; store.isImporting = true; }}
    onclose={leaveEmpty} />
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
</style>
