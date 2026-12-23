<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The notes below the title island (scene states): a save that failed, with its consequence and
  // *Try again* (`specification-client.md` §3.5); a save held by an object of a newer Hubtask, in the
  // information tone, with *Show the object* and, once a newer release is out, *Reload* (D-29); a
  // writer's board still waiting for its live document, at the first refused act or after 2 s
  // (D-30, §3.3); on a phone, a change too large to send, with *Try again* (scene
  // live-too-large-board); and how full the board is, from four fifths of its nearest limit on (W-14), its first sentence bold and the numbers after it on one line. On a
  // phone the fullness note is its title alone, across the top, the numbers standing in the bar's
  // line. The refusal at the limit is the toast of the act that would pass it.
  import { Banner, Button } from '@hubtask/design-system/components';

  import { isReleaseDue } from '../../frame/release.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { formatFileSize } from '../../i18n/bytes.ts';
  import { messages, t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const full = $derived(store.fullness);
  const count = (n: number) => new Intl.NumberFormat(messages.locale).format(n);
  const detail = $derived(
    !full ? ''
    : full.of === 'bytes' ? t('app.whiteboards.full_bytes', { used: formatFileSize(full.used, messages.locale, t), maximum: formatFileSize(full.maximum, messages.locale, t) })
    : t(`app.whiteboards.full_${full.of}`, { used: count(full.used), maximum: count(full.maximum) }),
  );
  const isFailed = $derived(store.saveFailed && store.writable && store.mode === 'surface');
  // A change too large to send: on a phone the island's detail and *Try again* stand here, its
  // word in the bar's line.
  const isTooLarge = $derived(viewport.isCompact && store.status === 'refused' && store.refusedFor === 'too_large');
  const held = $derived(store.writable ? store.heldByNewer : undefined);
  // Read again at each refusal: the builds heard are not reactive, and a board's saves are answers.
  const isDue = $derived(held ? isReleaseDue() : false);
  // The title's sentence for the connection's state, said as what the person can do meanwhile.
  const WAITS: Readonly<Record<string, string>> = { 'app.whiteboards.status_connecting': 'app.whiteboards.wait_connecting', 'app.whiteboards.status_offline': 'app.whiteboards.wait_offline' };
  const waits = $derived(store.waitSaid && store.connectingReason ? t(WAITS[store.connectingReason] ?? store.connectingReason) : undefined);
</script>

{#if (full || isFailed || isTooLarge || store.writable) && store.mode === 'surface'}
  <div class="notes" class:compact={viewport.isCompact}>
    {#if store.writable}
      <!-- Both statuses stand mounted, empty and unseen, and take their sentence when it comes: a status
           inserted with its words already set is not read by every screen reader (D-29, D-30). -->
      <div class="note" class:unsaid={!waits} data-board-wait-region data-board-waits={waits ? '' : undefined}><Banner tone="info">{waits ?? ''}</Banner></div>
      <div class="note" class:unsaid={!held} data-board-held-region data-board-held={held ? '' : undefined} bind:this={store.parts.held}>
        <Banner tone="info">
          <!-- One state, at most two short sentences: a newer writer saves; else a newer build to reload; else the wait (D-29). -->
          {#if held}{store.heldSaver ? t('app.whiteboards.held_by_newer_saving', { name: store.heldSaver }) : isDue ? t('app.whiteboards.held_by_newer_reload') : t('app.whiteboards.held_by_newer')}{/if}
          {#snippet action()}
            {#if held?.id !== undefined}<Button size="sm" tone="secondary" onclick={() => store.showHeld()}>{t('app.whiteboards.show_object')}</Button>{/if}
            {#if isDue}<Button size="sm" tone="secondary" onclick={() => location.reload()}>{t('app.whiteboards.reload')}</Button>{/if}
          {/snippet}
        </Banner>
      </div>
    {/if}
    {#if isTooLarge}
      <div class="note" data-board-too-large>
        <Banner tone="danger">
          {t('app.live.too_large')}
          {#snippet action()}<Button size="sm" tone="secondary" icon="rotate-cw" onclick={() => store.retryLive()}>{t('app.retry')}</Button>{/snippet}
        </Banner>
      </div>
    {/if}
    {#if isFailed}
      <div class="note" data-board-save-failed>
        <Banner tone="danger">
          <strong>{t('app.whiteboards.save_failed_title')}</strong> {store.saveFailedReason ? `${store.saveFailedReason} ` : ''}{t('app.whiteboards.save_failed_detail')}
          {#snippet action()}<Button size="sm" tone="secondary" onclick={() => void store.save()}>{t('app.whiteboards.save_retry')}</Button>{/snippet}
        </Banner>
      </div>
    {/if}
    {#if full}
      <div class="note" data-board-fullness>
        {#if viewport.isCompact}
          <Banner tone="warning">{t('app.whiteboards.full_title', { percent: String(full.percent) })}</Banner>
        {:else}
          <Banner tone="warning"><strong>{t('app.whiteboards.full_title', { percent: String(full.percent) })}</strong> {detail}</Banner>
        {/if}
      </div>
    {/if}
  </div>
{/if}

<style>
  .notes {
    position: absolute;
    inset-block-start: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-200));
    inset-inline-start: var(--sp-200);
    display: grid;
    justify-items: start;
    gap: var(--sp-100);
    max-inline-size: calc(100% - 2 * var(--sp-200));
    z-index: var(--z-raised);
  }
  .note { box-shadow: var(--shadow-overlay); border-radius: var(--r-lg); }
  /* Mounted and read, not seen, until its sentence comes: the design system's `VisuallyHidden` clip,
     as a class, since wrapping the status in that component would mount it anew with its words. */
  .note.unsaid {
    position: absolute;
    /* The clip pattern's one pixel, as `VisuallyHidden` keeps it: no design value. */
    /* design-system-lint-ignore */
    width: 1px;
    /* design-system-lint-ignore */
    height: 1px;
    margin: -1px;
    padding: 0;
    overflow: hidden;
    clip-path: inset(50%);
    border: 0;
    white-space: nowrap;
    box-shadow: none;
  }
  /* The words read in the reading colour, the first sentence bold (scene states). */
  .note :global(.text) { color: var(--text-primary); }
  .note strong { font-weight: var(--fw-bold); }
  /* On a phone below the top islands, a thumb target with its frame, as the scene draws it. */
  .notes.compact {
    inset-block-start: calc(var(--sp-100) + var(--layout-target) + 2 * var(--sp-050) + 2 * var(--bw-hairline) + var(--sp-100));
    inset-inline: var(--sp-100);
    max-inline-size: none;
    justify-items: stretch;
  }
</style>
