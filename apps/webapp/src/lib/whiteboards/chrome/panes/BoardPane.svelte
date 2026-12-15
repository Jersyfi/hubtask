<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The pane beside the board: the design system's `CanvasPane`, one part open at a time, below the
  // top-right island, so opening it never moves the board; on a phone a sheet from the foot.
  // Escape closes it, and the focus goes back to what opened it, or to the board.
  import { Button, CanvasPane } from '@hubtask/design-system/components';
  import type { IconName } from '@hubtask/design-system/icons';
  import { untrack } from 'svelte';

  import { viewport } from '../../../frame/viewport.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import BoardComments from '../../BoardComments.svelte';
  import CommentComposer from '../../CommentComposer.svelte';
  import { Exporting } from '../../export/choice.svelte.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';
  import type { Presence } from '../../store/presence.svelte.ts';
  import type { SessionState } from '../../store/sessionstate.svelte.ts';
  import ExportPane from './ExportPane.svelte';
  import FramesPane from './FramesPane.svelte';
  import HistoryPane from './HistoryPane.svelte';
  import ImportPane from './ImportPane.svelte';
  import PointingPane from './PointingPane.svelte';
  import SessionPane from './SessionPane.svelte';
  import { kindCode } from '../../bars.ts';

  const { store, sessionState, presence, onpresent }: { store: BoardStore; sessionState: SessionState; presence: Presence; onpresent: (from: number) => void } = $props();
  /** *Present from here*: from the chosen frame, else the first (scene frames). */
  const presentFrom = $derived(Math.max(0, store.frames.findIndex((e) => store.selected.includes(e.id))));
  const chosen = $derived(store.chosen);
  /** How many of the last import's objects still stand: *Take back* has nothing to take once none does. */
  const importLeft = $derived(store.imported ? store.importLeft().length : 0);
  // The export's choice lives while its part is open, so its body and its foot act on one: made
  // once on opening, never again for what the board chooses meanwhile (`choice.svelte.ts`).
  const exporting = $derived(store.pane === 'export' ? untrack(() => new Exporting(store)) : undefined);
  // The glyph each pane's scene draws before its heading, the one its opening control carries;
  // *Pointing here* has none in scene board.
  const GLYPHS: Partial<Record<NonNullable<BoardStore['pane']>, IconName>> = {
    frames: 'frame', session: 'timer', comments: 'message-circle', history: 'rotate-ccw-clock', export: 'download', import: 'cloud-upload',
  };
</script>

{#snippet exportFoot()}
  {#if exporting}
    <Button size="sm" icon="copy" isBusy={exporting.isCopying} busyLabel={t('app.whiteboards.export_copying')} disabledReason={exporting.isBusy ? t('app.whiteboards.export_busy') : undefined} onclick={() => exporting.copy()}>{t('app.whiteboards.export_copy')}</Button>
    <Button size="sm" tone="primary" icon="download" isBusy={exporting.isBusy} busyLabel={t('app.whiteboards.export_saving')} onclick={() => void exporting.save()}>{t('app.whiteboards.export_save', { format: exporting.sure.format })}</Button>
  {/if}
{/snippet}

{#snippet framesFoot()}
  <Button size="sm" tone="primary" icon="presentation" disabledReason={store.looking ? t('app.whiteboards.present_looking') : undefined} onclick={() => onpresent(presentFrom)}>{t('app.whiteboards.present_from_here')}</Button>
{/snippet}

{#snippet commentsFoot()}
  <CommentComposer
    boardId={store.board.id}
    pin={() => store.pinHere()}
    pinLabel={chosen ? t('app.whiteboards.comment_at_object', { kind: t(kindCode(chosen.kind, true)) }) : store.commentAt ? t('app.whiteboards.comment_at_click') : t('app.whiteboards.comment_at_view')}
    onsent={() => store.dropPendingPin()}
    onescape={() => store.giveUpPin()}
  />
{/snippet}

{#snippet historyFoot()}
  {#if store.looking}
    {@const looked = store.looking.version}
    <Button size="sm" icon="tag" onclick={() => { store.namingSeq = looked.seq; store.nameDraft = looked.name ?? ''; }}>{t('app.whiteboards.version_name_this')}</Button>
  {/if}
{/snippet}

{#snippet importFoot()}
  <Button size="sm" icon="undo-2" disabledReason={importLeft === 0 ? t('app.whiteboards.import_none_left') : undefined} onclick={() => store.takeBackImport()}>{t('app.whiteboards.import_take_back')}</Button>
  <Button size="sm" onclick={() => store.closePane()}>{t('app.whiteboards.sheet_close')}</Button>
{/snippet}

<CanvasPane
  foot={exporting ? exportFoot : store.pane === 'comments' && store.writable ? commentsFoot : store.pane === 'history' && store.looking && store.mayWrite && store.isLive ? historyFoot : store.pane === 'import' && store.imported ? importFoot : store.pane === 'frames' && store.frames.length > 0 && !viewport.isCompact ? framesFoot : undefined}
  title={store.pane === 'frames' ? t('app.whiteboards.frames_count', { count: String(store.frames.length) })
    : store.pane === 'import' ? t('app.whiteboards.sheet_import', { name: store.imported?.name ?? '' })
    : store.pane ? t(`app.whiteboards.sheet_${store.pane}`) : ''}
  icon={store.pane ? GLYPHS[store.pane] : undefined}
  closeLabel={t('app.whiteboards.sheet_close')}
  isOpen={store.pane !== undefined}
  onClose={() => store.closePane()}
  headingId="board-sheet-title"
  data-board-side
>
  <div class="part" data-board-part={store.pane}>
    {#if store.pane === 'session'}
      <SessionPane {store} {sessionState} {presence} />
    {:else if store.pane === 'comments'}
      <BoardComments
        boardId={store.board.id}
        writable={store.writable}
        comments={store.comments}
        at={(comment) => store.threadAt(comment)}
        bind:open={store.openThread}
        bind:withResolved={store.withResolved}
        bind:isGone={store.isThreadGone}
        failed={store.commentsFailed}
        onretry={() => void store.readCommentsAgain()}
        onshow={(comment) => store.showThread(comment, () => (presence.following = undefined))}
      />
    {:else if store.pane === 'history'}
      <HistoryPane {store} {presence} />
    {:else if store.pane === 'links'}
      <PointingPane {store} />
    {:else if store.pane === 'frames'}
      <FramesPane {store} {onpresent} />
    {:else if store.pane === 'export'}
      {#if exporting}<ExportPane {store} {exporting} />{/if}
    {:else if store.pane === 'import'}
      {#if store.imported}<ImportPane imported={store.imported} remaining={importLeft} />{/if}
    {/if}
  </div>
</CanvasPane>

<style>
  .part { display: grid; gap: var(--sp-150); }
</style>
