<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One whiteboard drawn full-bleed (M4, UC-CNV-01 … UC-CNV-03; user-experience.md §7.2): renamed,
  // put in the trash and brought back from here. A hub's boards are listed and made in *All
  // contents* (the navigation concept §2.4), so this view opens one board only; a new one is made at
  // once and opens here with its templates as a sheet (scene wnew).
  //
  // **What the reader may never do is not drawn** (P-05): the board's own `writable` says whether
  // its menu offers a write.
  import { untrack } from 'svelte';

  import FailureNote from '../lib/frame/FailureNote.svelte';
  import { Button, Dialog, Input, ProductTile, Spinner, VisuallyHidden } from '@hubtask/design-system/components';
  import { viewport } from '../lib/frame/viewport.svelte.ts';
  import type { Whiteboard, WhiteboardRead } from '@hubtask/sync-engine';

  import { actor } from '../lib/data/account.svelte.ts';
  import { containers } from '../lib/data/containers.svelte.ts';
  import { resource } from '../lib/data/resource.svelte.ts';
  import { boardPath, whiteboards } from '../lib/data/whiteboards.svelte.ts';
  import { boardFileName } from '../lib/data/whiteboards.ts';
  import { platform } from '../lib/platform/index.ts';
  import { toast } from '../lib/frame/toasts.svelte.ts';
  import { page as frame } from '../lib/frame/page.svelte.ts';
  import { messages, t } from '../lib/i18n/i18n.svelte.ts';
  import { renderProblem } from '../lib/problem.ts';
  import BoardCanvas from '../lib/whiteboards/BoardCanvas.svelte';
  import { isEmptyBoardName } from '../lib/whiteboards/make.ts';
  import type { Start } from '../lib/whiteboards/starts.ts';
  import { noteBoardOpened } from '../lib/whiteboards/opened.ts';
  import HubMoveDialog from '../lib/workspace/HubMoveDialog.svelte';
  import StarToggle from '../lib/workspace/StarToggle.svelte';

  interface Props {
    boardId: string;
    /** A board just made (`?new=1`): it opens with the templates as a sheet (scene wnew). */
    isNew?: boolean;
    /** A board made empty from an answered sheet (`?new=name`): it opens with its name ready to be typed over. */
    isAskedNaming?: boolean;
    /** … or with a file asked for (`?new=import`). */
    isImportAsked?: boolean;
    /** A thread to open at once (`?comment=`), from the home's comments to the reader. */
    thread?: string;
    onnavigate: (path: string) => void;
    /** Replaces the address without a step back: the ask of `?new=` is let go once taken. */
    onreplace?: (path: string) => void;
  }

  const { boardId, isNew = false, isAskedNaming = false, isImportAsked = false, thread, onnavigate, onreplace }: Props = $props();

  // The ask is taken once: the address lets go of it, so that a reload or Back does not ask again.
  const newAsked = untrack(() => isNew);
  const importAsked = untrack(() => isImportAsked);
  const namingWanted = untrack(() => isAskedNaming);
  if (untrack(() => isNew || isAskedNaming || isImportAsked)) untrack(() => onreplace?.(`/whiteboards/${boardId}`));

  const opened = untrack(() => resource<WhiteboardRead>(boardPath(boardId)));
  const current = $derived(opened.state.status === 'ready' ? opened.state.data : undefined);
  const openRefusal = $derived(opened.state.status === 'failed' ? renderProblem(opened.state.error, messages).message : undefined);
  /**
   * Whiteboards is off where the board lives: the board is kept and exported all the same, since
   * exporting is the base's (P-03, UC-WRK-50 check 18) and asks only for its identifier.
   */
  const isProductOff = $derived(opened.state.status === 'failed' && (opened.state.error.detailCode === 'module.off' || opened.state.error.code === 'module.off'));
  let isExportingKept = $state(false);
  async function exportKept() {
    isExportingKept = true;
    try {
      const native = await whiteboards.exportNative(boardId);
      const name = boardFileName(native.title, 'json');
      platform.saveFile(new Blob([JSON.stringify(native, null, 2)], { type: 'application/json' }), name);
      toast.show({ text: t('app.export.done', { name }), tone: 'success' });
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    } finally {
      isExportingKept = false;
    }
  }
  const hubId = $derived(current?.hub_id ?? '');
  // The whiteboards' home continues what was opened here last (scene whome).
  $effect(() => {
    const seen = current?.id;
    if (seen) untrack(() => noteBoardOpened(actor.account?.id, seen, Date.now()));
  });
  // The sidebar shows this hub's level; the route names only the board (`levelOf`).
  $effect(() => frame.locate(hubId || undefined));
  const hub = $derived(hubId ? containers.find(hubId) : undefined);
  /** Where the hub's boards are listed. */
  const boardsOf = (at: string) => `/hubs/${at}/contents?kind=whiteboards`;

  $effect(() => frame.entitle(current?.title ?? t('app.whiteboards.title')));
  // A board is a canvas, not a document: it takes the content region whole (`page.fill`).
  $effect(() => frame.fill());

  let renaming = $state(false);
  let titleDraft = $state('');

  async function act<T>(run: () => Promise<T>, done?: string): Promise<T | undefined> {
    try {
      const out = await run();
      if (done) toast.show({ text: done, tone: 'success' });
      return out;
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
      return undefined;
    }
  }

  async function rename() {
    const board = current;
    const title = titleDraft.trim();
    renaming = false;
    if (board && title && title !== board.title) await act(() => whiteboards.rename(board, title));
  }

  let isMovingHub = $state(false);
  async function copyBoard(board: Whiteboard) {
    const made = await act(() => whiteboards.copy(board), t('app.copy.copied', { name: board.title }));
    if (made) onnavigate(`/whiteboards/${made.id}`);
  }

  async function trashBoard(board: Whiteboard) {
    const done = await act(() => whiteboards.trash(board, { leaving: true }),t('app.whiteboards.trashed', { title: board.title }));
    if (done) onnavigate(boardsOf(board.hub_id));
  }

  /**
   * A board made empty takes its template's name, until a person names it; left empty, it opens with
   * its name ready to be typed over (`specification-client.md` §12.1).
   */
  async function begun(choice: Start, name: string) {
    const board = current;
    if (!board) return;
    if (choice === 'BLANK') { startNaming(); return; }
    if (name && isEmptyBoardName(board.title, new Date(board.created_at))) await act(() => whiteboards.rename(board, name));
  }

  /** The title's field open in the top-left island, its words chosen; on a phone, the rename dialog. */
  let isNaming = $state(false);
  function startNaming() {
    if (!current?.writable) return;
    titleDraft = current.title;
    if (viewport.isCompact) renaming = true;
    else isNaming = true;
  }
  let namingAsked = namingWanted;
  $effect(() => {
    if (namingAsked && current) untrack(() => { namingAsked = false; startNaming(); });
  });
  function chooseAll(field: HTMLInputElement) {
    field.focus();
    field.select();
  }
  /** Once named, the board takes the focus as it does when it opens, not the page's body. */
  function toBoard(field: HTMLElement) {
    field.closest('[data-board]')?.querySelector<SVGSVGElement>('[role="application"]')?.focus({ preventScroll: true });
  }
  function nameKey(event: KeyboardEvent) {
    const field = event.currentTarget as HTMLInputElement;
    if (event.key === 'Enter') { event.preventDefault(); toBoard(field); }
    if (event.key === 'Escape') { event.preventDefault(); event.stopPropagation(); titleDraft = current?.title ?? ''; toBoard(field); isNaming = false; }
  }
  function nameDone() {
    if (!isNaming) return;
    isNaming = false;
    void rename();
  }

  const collections = $derived(hubId ? containers.collectionsOf(hubId).map((each) => ({ id: each.id, name: each.name, settings: each.structure?.settings })) : []);
  const boardMenu = $derived(
    current?.writable
      ? {
          items: [
            { id: 'rename', label: t('app.whiteboards.rename'), icon: 'pencil' as const },
            // Base functions of every object (UC-WRK-50 check 18).
            { id: 'copy', label: t('app.copy.copy_board'), icon: 'copy' as const },
            { id: 'move-hub', label: t('app.notes.move_to_hub'), icon: 'arrow-right-left' as const },
            { id: 'trash', label: t('app.whiteboards.trash'), icon: 'trash' as const, isDestructive: true, hasSeparatorBefore: true },
          ],
          onselect: (id: string) => {
            if (!current) return;
            if (id === 'rename') { titleDraft = current.title; renaming = true; }
            if (id === 'copy') void copyBoard(current);
            if (id === 'move-hub') isMovingHub = true;
            if (id === 'trash') void trashBoard(current);
          },
        }
      : undefined,
  );
</script>

{#if openRefusal || !current}
  <div class="waiting" data-page-kind="work">
    <h1 class="title">{t('app.whiteboards.title')}</h1>
    {#if openRefusal}
      <FailureNote problem={openRefusal} />
      {#if isProductOff}
        <p class="kept" data-board-kept>{t('app.export.board_while_off')}
          <Button size="sm" tone="secondary" icon="download" isBusy={isExportingKept} busyLabel={t('app.workspace.saving')} onclick={() => void exportKept()}>{t('app.export.export_board')}</Button></p>
      {/if}
    {:else}
      <Spinner label={t('app.whiteboards.loading')} />
    {/if}
  </div>
{:else}
  {#key current.id}
    <BoardCanvas board={current} {collections} {onnavigate} {boardMenu} isNew={newAsked} isImportAsked={importAsked} {thread} onbegin={(choice, name) => void begun(choice, name)} back={hub ? boardsOf(hub.id) : '/whiteboards'}>
      {#snippet heading()}
        {#if viewport.isCompact}
          <!-- The bar draws the name and the star on a phone; the heading is read, not drawn twice. -->
          <VisuallyHidden><h1>{current.title}</h1></VisuallyHidden>
        {:else}
          <div class="trail">
            <ProductTile icon="frame" product="whiteboards" size="sm" />
            {#if isNaming}
              <VisuallyHidden><h1>{current.title}</h1></VisuallyHidden>
              <input class="title-field" aria-label={t('app.whiteboards.board_title')} maxlength="200" bind:value={titleDraft} use:chooseAll onkeydown={nameKey} onblur={nameDone} />
            {:else}
              <h1 class="board-title" title={current.title}>{current.title}</h1>
            {/if}
            <StarToggle kind="WHITEBOARD" id={current.id} name={current.title} />
          </div>
        {/if}
      {/snippet}
    </BoardCanvas>
  {/key}
{/if}

{#if isMovingHub && current}
  {@const board = current}
  <HubMoveDialog name={board.title} fromHubId={board.hub_id} previewPath={`${boardPath(board.id)}:move-to-hub-preview`} onmove={(target) => whiteboards.moveToHub(board, target)} bind:isOpen={isMovingHub} />
{/if}

{#if renaming}
  <Dialog size="s" bind:isOpen={renaming} title={t('app.whiteboards.rename')} dismissLabel={t('app.links.cancel')}>
    <form onsubmit={(event) => { event.preventDefault(); if (titleDraft.trim()) void rename(); }}>
      <Input label={t('app.whiteboards.board_title')} bind:value={titleDraft} maxlength={200} />
    </form>
    {#snippet actions()}
      <Button tone="secondary" onclick={() => (renaming = false)}>{t('app.links.cancel')}</Button>
      <Button tone="primary" disabledReason={titleDraft.trim() ? undefined : t('app.whiteboards.needs_title')} onclick={() => void rename()}>{t('app.whiteboards.rename')}</Button>
    {/snippet}
  </Dialog>
{/if}

<style>
  form { margin: 0; }
  .waiting { display: grid; gap: var(--sp-150); padding: var(--sp-300); }
  .title { margin: 0; font-size: var(--fs-400); font-weight: var(--fw-semibold); }
  .kept { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-100); margin: 0; color: var(--text-secondary); }
  .trail { display: flex; align-items: center; gap: var(--sp-050); min-inline-size: 0; }
  .title-field {
    inline-size: calc(var(--sp-1600) * 2.5);
    padding: var(--sp-025) var(--sp-050);
    border: var(--bw-hairline) solid var(--accent-primary);
    border-radius: var(--r-sm);
    background: var(--bg-surface);
    color: var(--text-primary);
    font: inherit;
  }
  .title-field:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--bw-ring); }
  .board-title { margin: 0; overflow: hidden; font-size: var(--fs-100); font-weight: var(--fw-semibold); text-overflow: ellipsis; white-space: nowrap; }
</style>
