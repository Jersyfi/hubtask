<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // "/" › *Whiteboard* in a page (whiteboard concept, specification-client.md §12.5, L-10): a
  // dialog lists the hub's boards, and once one is chosen its frames, *Whole board* first, in the
  // frames' order; *Insert* puts the live board, or that frame of it, as the page's block.
  import { Button, Dialog, Radio, Stack } from '@hubtask/design-system/components';
  import type { WhiteboardList, WhiteboardRead } from '@hubtask/sync-engine';
  import type { Element as BoardElement } from '@hubtask/whiteboard';

  import { engine } from '../data/engine.ts';
  import { boardPath, boardsPath } from '../data/whiteboards.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';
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

  let boards = $state<readonly { id: string; title: string }[] | undefined>(undefined);
  let boardId = $state('');
  let frames = $state<readonly { id: string; name: string }[] | undefined>(undefined);
  let frame = $state(WHOLE);

  $effect(() => {
    if (!isOpen) return;
    boards = undefined;
    boardId = '';
    void engine.refresh<WhiteboardList>({ path: boardsPath(hubId) }).then((state) => {
      boards = state.status === 'ready' ? state.data.data.map((each) => ({ id: each.id, title: each.title })) : [];
    });
  });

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
