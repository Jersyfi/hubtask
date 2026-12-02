<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Files on their way onto the board (§8.2–§8.4, scene media): while files are dragged over it the
  // whole board is the drop target and says what will land and where; each upload's placeholder at
  // its box with its name, how far it is and *Cancel*, or why it failed with *Try again* and *Remove*;
  // a PDF's small menu at the drop: as its card or as its pages.
  import { Button, ContextMenu, Icon, ProgressBar, type MenuItem } from '@hubtask/design-system/components';

  import { messages, t } from '../../i18n/i18n.svelte.ts';
  import { formatCount } from '../../i18n/number.ts';
  import { dragLeave, dragOver, dropped } from '../media/drop.ts';
  import { PDF_PAGES_MOST } from '../media/place.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store, room }: { store: BoardStore; room: HTMLElement | null } = $props();

  const over = $derived(store.filesOver);
  const count = $derived(over ? over.pictures + over.pdfs + over.files : 0);
  const kinds = $derived(over ? [
    over.pictures > 0 ? t('app.whiteboards.drop_pictures', { count: over.pictures }) : '',
    over.files > 0 ? t('app.whiteboards.drop_files', { count: over.files }) : '',
    over.pdfs > 0 ? t('app.whiteboards.drop_pdfs', { count: over.pdfs }) : '',
  ].filter(Boolean) : []);
  const listed = $derived(kinds.length > 1 ? t('app.whiteboards.drop_kinds', { first: kinds.slice(0, -1).join(', '), last: kinds.at(-1) ?? '' }) : (kinds[0] ?? ''));

  const view = $derived(store.view);
  const percent = $derived(new Intl.NumberFormat(messages.locale, { style: 'percent', maximumFractionDigits: 0 }));
  const shareOf = (each: { sent: number; total: number }) => (each.total > 0 ? Math.min(1, each.sent / each.total) : 0);
  const asked = $derived(store.uploads.asking);
  const pdfItems = $derived<MenuItem[]>(asked ? [
    { id: 'card', label: t('app.whiteboards.pdf_as_card'), icon: 'file-text', description: t('app.whiteboards.pdf_as_card_hint') },
    {
      id: 'pages', label: asked.pages > PDF_PAGES_MOST ? t('app.whiteboards.pdf_first_pages', { count: PDF_PAGES_MOST }) : t('app.whiteboards.pdf_as_pages'), icon: 'frame',
      description: asked.pages > PDF_PAGES_MOST ? t('app.whiteboards.pdf_too_long', { count: formatCount(asked.pages, messages.locale), most: String(PDF_PAGES_MOST) }) : t('app.whiteboards.pdf_as_pages_hint'),
    },
  ] : []);
</script>

{#if over}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="drop" data-board-drop role="status" ondragover={(event) => dragOver(store, event)} ondragleave={(event) => dragLeave(store, event)} ondrop={(event) => dropped(store, event)}>
    <div class="tint"></div>
    <div class="say">
      <span class="tile"><Icon name="cloud-upload" /></span>
      <strong>{t('app.whiteboards.drop_here', { count })}</strong>
      {#if listed}<span class="sub">{t('app.whiteboards.drop_where', { kinds: listed })}</span>{/if}
    </div>
  </div>
{/if}

{#each store.uploads.placeholders as each (each.id)}
  <div
    class="upload"
    class:failed={!!each.problem}
    role="group"
    aria-label={each.name}
    data-board-upload
    style:transform={`translate(${(each.x - view.x) * view.zoom}px, ${(each.y - view.y) * view.zoom}px)`}
    style:inline-size={`${Math.max(each.width * view.zoom, 220)}px`}
  >
    {#if each.problem}
      <span class="name"><Icon name="circle-alert" size="sm" />{each.name}</span>
      <span class="sub">{t('app.whiteboards.upload_failed', { reason: each.problem })}</span>
      <span class="acts">
        <Button size="sm" tone="secondary" onclick={() => store.uploads.retry(each.id)}>{t('app.whiteboards.upload_retry')}</Button>
        <Button size="sm" tone="subtle" onclick={() => store.uploads.remove(each.id)}>{t('app.whiteboards.upload_remove')}</Button>
      </span>
    {:else}
      <span class="name sub">{each.name}</span>
      <ProgressBar label={each.isPages ? t('app.whiteboards.pdf_pages_up', { name: each.name }) : t('app.whiteboards.upload_of', { name: each.name })} value={Math.round(100 * shareOf(each))} size="sm" />
      <span class="acts">
        <span class="share" aria-hidden="true">{each.isPages ? t('app.whiteboards.pdf_pages_count', { done: String(each.sent), count: String(each.total) }) : percent.format(shareOf(each))}</span>
        <Button size="sm" tone="subtle" onclick={() => store.uploads.cancel(each.id)}>{t('app.whiteboards.upload_cancel')}</Button>
      </span>
    {/if}
  </div>
{/each}

<ContextMenu
  label={asked ? t('app.whiteboards.pdf_heading', { name: asked.name, count: asked.pages }) : ''}
  isLabelShown
  items={pdfItems}
  point={asked?.client ?? { x: 0, y: 0 }}
  isOpen={!!asked && store.writable}
  {room}
  onselect={(id) => store.uploads.choosePdf(id === 'pages' ? 'pages' : 'card')}
  onClose={() => queueMicrotask(() => { if (store.uploads.asking) store.uploads.choosePdf('none'); })}
/>

<style>
  /* The whole board is the drop target (scene media): a dashed line a space step inside its edge. */
  .drop { position: absolute; inset: var(--sp-200); display: grid; place-items: center; border: var(--bw-ring) dashed var(--accent-primary); border-radius: var(--r-xl); }
  .tint { position: absolute; inset: 0; border-radius: inherit; background: var(--accent-primary-subtle); opacity: 0.8; pointer-events: none; }
  .say { position: relative; display: flex; flex-direction: column; align-items: center; gap: var(--sp-150); text-align: center; padding: var(--sp-300) var(--sp-400); border-radius: var(--r-xl); background: var(--bg-raised); box-shadow: var(--shadow-overlay); pointer-events: none; }
  .say strong { font-size: var(--fs-300); font-weight: var(--fw-semibold); }
  .tile { display: inline-grid; place-items: center; inline-size: var(--sp-500); block-size: var(--sp-500); border-radius: var(--r-lg); background: var(--accent-primary-subtle); color: var(--text-brand); }
  .sub { color: var(--text-secondary); font-size: var(--fs-090); }
  /* A placeholder stands at its box, at the board's zoom, on the sunken surface (scene media). */
  .upload { position: absolute; inset-block-start: 0; inset-inline-start: 0; transform-origin: 0 0; box-sizing: border-box; display: flex; flex-direction: column; gap: var(--sp-050); padding: var(--sp-100) var(--sp-150); border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-md); background: var(--bg-surface-sunken); }
  .upload.failed { border: var(--bw-thick) dashed var(--status-danger-border); background: var(--status-danger-surface); color: var(--status-danger-text); }
  .upload.failed .sub { color: var(--status-danger-text); }
  .name { display: flex; align-items: center; gap: var(--sp-050); font-size: var(--fs-075); font-weight: var(--fw-semibold); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .acts { display: flex; align-items: center; gap: var(--sp-050); justify-content: flex-end; }
  /* How far, at the row's start, Cancel at its end (scene media). */
  .share { margin-inline-end: auto; font-family: var(--font-mono); font-size: var(--fs-075); color: var(--text-primary); }
</style>
