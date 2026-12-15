<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // "/" › *Whiteboard* in a page (whiteboard concept, specification-client.md §12.5, L-10): a
  // dialog lists the hub's boards, and once one is chosen its frames, *Whole board* first, in the
  // frames' order; *Insert* puts the live board, or that frame of it, as the page's block.
  import { Button, Dialog, LoadMore, Radio, Stack } from '@hubtask/design-system/components';
  import type { WhiteboardList, WhiteboardRead } from '@hubtask/sync-engine';
  import type { Element as BoardElement } from '@hubtask/whiteboard';

  import { engine } from '../data/engine.ts';
  import { resourceWhen } from '../data/resource.svelte.ts';
  import { boardPath, boardsPath } from '../data/whiteboards.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { frameOrder } from '../whiteboards/list.ts';

  interface Props {
    isOpen: boolean;
    /** The hub whose boards are offered: the page's own. */
    hubId: string;
    /** Puts the block: the board, and the frame or null for the whole board. */
    oninsert: (id: string, frame: string | null) => void;
  }

  let { isOpen = $bindable(false), hubId, oninsert }: Props = $props();

  /** The whole board's value among the frames; a frame's id is never empty. */
  const WHOLE = '';

  // The hub's boards while the dialog is open, a page at a time: *More boards* reads the next, as
  // every list of the app does (no page numbers).
  const list = resourceWhen<WhiteboardList>(() => (isOpen ? boardsPath(hubId) : undefined));
  const boards = $derived(list.state.status === 'ready' ? list.state.data.data.map((each) => ({ id: each.id, title: each.title })) : list.state.status === 'failed' ? [] : undefined);
  const hasMore = $derived(list.state.status === 'ready' && (list.state.data.page?.has_more ?? false));
  let boardId = $state('');
  let frames = $state<readonly { id: string; name: string }[] | undefined>(undefined);
  let frame = $state(WHOLE);
  let arrived = $state<string | undefined>(undefined);
  let moreFailed = $state<string | undefined>(undefined);

  $effect(() => {
    if (!isOpen) return;
    boardId = '';
    arrived = undefined;
    moreFailed = undefined;
  });

  async function more(): Promise<void> {
    moreFailed = undefined;
    try {
      await list.loadMore();
      arrived = t('app.pages.boards_arrived', { count: boards?.length ?? 0 });
    } catch (error) {
      moreFailed = renderProblem(error as never, messages).message;
    }
  }

  // A board chosen: its frames, read from its saved scene, in their order.
  $effect(() => {
    const id = boardId;
    frames = undefined;
    frame = WHOLE;
    if (!id) return;
    void engine.refresh<WhiteboardRead>({ path: boardPath(id) }).then((state) => {
      if (boardId !== id) return;
      const found = state.status === 'ready' ? frameOrder(((state.data.elements ?? []) as BoardElement[]).filter((e) => e.kind === 'FRAME')) : [];
      frames = found.map((e) => ({ id: e.id, name: e.text || t('app.pages.board_frame_unnamed') }));
    });
  });

  const chosenTitle = $derived(boards?.find((each) => each.id === boardId)?.title ?? '');

  function insert() {
    if (!boardId) return;
    oninsert(boardId, frame === WHOLE ? null : frame);
    isOpen = false;
  }
</script>

{#if isOpen}
  <Dialog
    size="s"
    bind:isOpen
    title={t('app.pages.board_embed_title')}
    dismissLabel={t('app.links.cancel')}
    primary={{ label: t('app.pages.board_embed_confirm'), disabledReason: boardId ? undefined : t('app.links.choose_first'), onclick: insert }}
  >
    <Stack gap="200">
      {#if boards === undefined}
        <p class="quiet" aria-live="polite">{t('app.pages.reference_loading')}</p>
      {:else if boards.length === 0}
        <p class="quiet">{t('app.pages.no_boards')}</p>
      {:else}
        <Radio label={t('app.pages.board_embed_which')} options={boards.map((each) => ({ value: each.id, label: each.title }))} bind:value={boardId} />
        {#if hasMore || arrived}
          <LoadMore label={t('app.pages.boards_more')} {hasMore} arrivedLabel={arrived} failedLabel={moreFailed} onLoadMore={() => void more()} />
        {/if}
        {#if boardId && frames === undefined}
          <p class="quiet" aria-live="polite">{t('app.pages.reference_loading')}</p>
        {:else if boardId && frames}
          <Radio
            label={t('app.pages.board_frames', { title: chosenTitle })}
            options={[{ value: WHOLE, label: t('app.pages.board_whole') }, ...frames.map((each) => ({ value: each.id, label: each.name }))]}
            bind:value={frame}
          />
        {/if}
      {/if}
    </Stack>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (isOpen = false)}>{t('app.links.cancel')}</Button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .quiet { margin: 0; color: var(--text-secondary); }
</style>
