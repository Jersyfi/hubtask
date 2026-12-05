<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Page or whiteboard* from *Insert* (UC-CNV-02 check 10, scene dock): a page or a board of the
  // hub - a frame of it, *Whole board* first - put as its card where things land. The lists are the
  // hub's, a page at a time (no page numbers); a board's frames are read from its saved objects, as
  // the page's "/" › *Whiteboard* reads them (`specification-client.md` §8.7, As E.1 built it).
  // The board itself is not offered: a card of a board on itself leads nowhere new. A page says its
  // own icon and the page it stands under, and the pages are narrowed by their titles' words.
  import { Button, Dialog, Input, LoadMore, Radio, Stack } from '@hubtask/design-system/components';
  import type { PageList, WhiteboardList, WhiteboardRead } from '@hubtask/sync-engine';
  import type { Element as BoardElement } from '@hubtask/whiteboard';

  import { engine } from '../../../data/engine.ts';
  import { pagesPath } from '../../../data/pages.svelte.ts';
  import { resourceWhen } from '../../../data/resource.svelte.ts';
  import { boardPath, boardsPath } from '../../../data/whiteboards.svelte.ts';
  import { messages, t } from '../../../i18n/i18n.svelte.ts';
  import { matchesSearch } from '../../../page/list.ts';
  import { renderProblem } from '../../../problem.ts';
  import { frameOrder } from '../../list.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();

  /** The whole board's value among the frames; a frame's id is never empty. */
  const WHOLE = '';
  let kind = $state<'PAGE' | 'WHITEBOARD'>('PAGE');
  let chosen = $state('');
  let frames = $state<readonly { id: string; name: string }[] | undefined>(undefined);
  let frame = $state(WHOLE);
  let arrived = $state<string | undefined>(undefined);
  let moreFailed = $state<string | undefined>(undefined);
  let words = $state('');

  const pages = resourceWhen<PageList>(() => (kind === 'PAGE' ? pagesPath(store.board.hub_id) : undefined));
  const boards = resourceWhen<WhiteboardList>(() => (kind === 'WHITEBOARD' ? boardsPath(store.board.hub_id) : undefined));
  const list = $derived(kind === 'PAGE' ? pages : boards);
  const rows = $derived.by(() => {
    const state = list.state;
    if (state.status === 'failed') return [];
    if (state.status !== 'ready') return undefined;
    const all = state.data.data as readonly { id: string; title: string; icon?: string | null; parent_id?: string | null }[];
    const titles = new Map(all.map((each) => [each.id, each.title || t('app.whiteboards.card_untitled')]));
    return all
      .filter((each) => each.id !== store.board.id && (kind !== 'PAGE' || matchesSearch(words, [each.title])))
      .map((each) => {
        const title = titles.get(each.id) ?? '';
        const parent = each.parent_id ? titles.get(each.parent_id) : undefined;
        return { value: each.id, label: each.icon ? `${each.icon} ${title}` : title, hint: parent ? t('app.whiteboards.card_page_under', { title: parent }) : undefined };
      });
  });
  // A hub's pages come whole; its boards a page at a time.
  const hasMore = $derived(kind === 'WHITEBOARD' && boards.state.status === 'ready' && (boards.state.data.page?.has_more ?? false));

  $effect(() => {
    void kind;
    chosen = '';
    words = '';
    arrived = undefined;
    moreFailed = undefined;
  });

  async function more(): Promise<void> {
    moreFailed = undefined;
    try {
      await boards.loadMore();
      arrived = t('app.whiteboards.card_more_arrived', { count: rows?.length ?? 0 });
    } catch (error) {
      moreFailed = renderProblem(error as never, messages).message;
    }
  }

  // A board chosen: its frames, read from its saved scene, in their order.
  $effect(() => {
    const id = kind === 'WHITEBOARD' ? chosen : '';
    frames = undefined;
    frame = WHOLE;
    if (!id) return;
    void engine.refresh<WhiteboardRead>({ path: boardPath(id) }).then((state) => {
      if (chosen !== id) return;
      const found = state.status === 'ready' ? frameOrder(((state.data.elements ?? []) as BoardElement[]).filter((e) => e.kind === 'FRAME')) : [];
      frames = found.map((e) => ({ id: e.id, name: e.text || t('app.pages.board_frame_unnamed') }));
    });
  });

  function put() {
    if (!chosen) return;
    store.isPickingCard = false;
    store.putCard(kind === 'WHITEBOARD' && frame !== WHOLE ? { kind, id: chosen, anchor: frame } : { kind, id: chosen });
  }
</script>

<Dialog size="s" bind:isOpen={store.isPickingCard} title={t('app.whiteboards.put_card')} dismissLabel={t('app.links.cancel')}
  primary={{ label: t('app.whiteboards.put_entry_confirm'), disabledReason: chosen ? undefined : t('app.links.choose_first'), onclick: put }}>
  <Stack gap="200">
    <Radio label={t('app.whiteboards.put_card_kind')} options={[{ value: 'PAGE', label: t('app.whiteboards.card_kind_page') }, { value: 'WHITEBOARD', label: t('app.whiteboards.card_kind_board') }]} bind:value={kind} />
    {#if kind === 'PAGE'}
      <Input label={t('app.whiteboards.card_find_page')} type="search" bind:value={words} />
    {/if}
    {#if rows === undefined}
      <p class="quiet" aria-live="polite">{t('app.pages.reference_loading')}</p>
    {:else if rows.length === 0}
      <p class="quiet" role="status">{kind === 'PAGE' ? t(words.trim() ? 'app.whiteboards.card_no_page_found' : 'app.whiteboards.card_no_pages') : t('app.pages.no_boards')}</p>
    {:else}
      <Radio label={kind === 'PAGE' ? t('app.whiteboards.card_which_page') : t('app.pages.board_embed_which')} options={rows} bind:value={chosen} />
      {#if hasMore || arrived}
        <LoadMore label={t('app.whiteboards.card_more')} {hasMore} arrivedLabel={arrived} failedLabel={moreFailed} onLoadMore={() => void more()} />
      {/if}
      {#if kind === 'WHITEBOARD' && chosen && frames === undefined}
        <p class="quiet" aria-live="polite">{t('app.pages.reference_loading')}</p>
      {:else if kind === 'WHITEBOARD' && chosen && frames && frames.length > 0}
        <Radio label={t('app.pages.board_frames', { title: rows.find((each) => each.value === chosen)?.label ?? '' })}
          options={[{ value: WHOLE, label: t('app.pages.board_whole') }, ...frames.map((each) => ({ value: each.id, label: each.name }))]} bind:value={frame} />
      {/if}
    {/if}
  </Stack>
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (store.isPickingCard = false)}>{t('app.links.cancel')}</Button>
  {/snippet}
</Dialog>

<style>
  .quiet { margin: 0; color: var(--text-secondary); }
</style>
