<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The pane beside the board: the design system's `CanvasPane`, one part open at a time, below the
  // top-right island, so opening it never moves the board; on a phone a sheet from the foot.
  // Escape closes it, and the focus goes back to what opened it, or to the board.
  import { CanvasPane } from '@hubtask/design-system/components';
  import type { IconName } from '@hubtask/design-system/icons';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import BoardComments from '../../BoardComments.svelte';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';
  import type { Presence } from '../../store/presence.svelte.ts';
  import type { SessionState } from '../../store/sessionstate.svelte.ts';
  import ExportPane from './ExportPane.svelte';
  import FramesPane from './FramesPane.svelte';
  import HistoryPane from './HistoryPane.svelte';
  import PointingPane from './PointingPane.svelte';
  import SessionPane from './SessionPane.svelte';

  const { store, sessionState, presence }: { store: BoardStore; sessionState: SessionState; presence: Presence } = $props();
  const chosen = $derived(store.chosen);
  // The glyph each pane's scene draws before its heading, the one its opening control carries;
  // *Pointing here* has none in scene board.
  const GLYPHS: Partial<Record<NonNullable<BoardStore['pane']>, IconName>> = {
    frames: 'frame', session: 'timer', comments: 'message-circle', history: 'rotate-ccw-clock', export: 'download',
  };
</script>

<CanvasPane
  title={store.pane === 'frames' ? t('app.whiteboards.frames_count', { count: String(store.frames.length) }) : store.pane ? t(`app.whiteboards.sheet_${store.pane}`) : ''}
  icon={store.pane ? GLYPHS[store.pane] : undefined}
  closeLabel={t('app.whiteboards.sheet_close')}
  isOpen={store.pane !== undefined}
  onClose={() => store.closePane()}
  headingId="board-sheet-title"
  data-board-side
>
  <div class="part" data-board-part={store.pane}>
    {#if store.pane === 'session'}
      <SessionPane {store} {sessionState} />
    {:else if store.pane === 'comments'}
      <BoardComments
        boardId={store.board.id}
        writable={store.writable}
        comments={store.comments}
        pin={() => store.pinHere()}
        pinLabel={chosen ? t('app.whiteboards.comment_at_object', { kind: t(`app.whiteboards.kind_${chosen.kind.toLowerCase()}`) }) : t('app.whiteboards.comment_at_view')}
        bind:open={store.openThread}
        bind:withResolved={store.withResolved}
        onshow={(comment) => store.showThread(comment, () => (presence.following = undefined))}
      />
    {:else if store.pane === 'history'}
      <HistoryPane {store} />
    {:else if store.pane === 'links'}
      <PointingPane {store} />
    {:else if store.pane === 'frames'}
      <FramesPane {store} />
    {:else if store.pane === 'export'}
      <ExportPane {store} />
    {/if}
  </div>
</CanvasPane>

<style>
  .part { display: grid; gap: var(--sp-150); }
</style>
