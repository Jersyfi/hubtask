<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The pane beside the board: one part open at a time, below the top-right island, so opening it
  // never moves the board; on a phone a sheet from the foot. Escape closes it.
  import { IconButton } from '@hubtask/design-system/components';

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
</script>

{#if store.pane}
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <aside class="sheet" class:at-corner={store.pane === 'frames'} aria-label={t('app.whiteboards.side')} data-board-side onkeydown={(event) => { if (event.key === 'Escape' && store.pane) { event.stopPropagation(); store.closePane(); } }}>
    {#if store.pane}
      <section class="part" aria-labelledby="board-sheet-title" data-board-part={store.pane}>
        <div class="part-head">
          <h2 class="part-title" id="board-sheet-title" tabindex="-1">{t(`app.whiteboards.sheet_${store.pane}`)}</h2>
          <IconButton size="sm" icon="x" label={t('app.whiteboards.sheet_close')} onclick={() => store.closePane()} />
        </div>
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
      </section>
    {/if}
  </aside>
{/if}

<style>
  .sheet {
    position: absolute;
    inset-block-start: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-200));
    inset-inline-end: var(--sp-200);
    max-block-size: calc(100% - 2 * var(--sp-200) - 2 * var(--density-control-md-min) - 3 * var(--sp-200));
    box-sizing: border-box;
    inline-size: min(var(--layout-pane-width), calc(100% - 2 * var(--sp-200)));
    display: grid;
    align-content: start;
    gap: var(--sp-200);
    padding: var(--sp-200);
    overflow-y: auto;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-raised);
    box-shadow: var(--shadow-overlay);
    z-index: 2;
  }
  .sheet.at-corner {
    inset-block: auto calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-200));
    inline-size: min(calc(var(--layout-pane-width) * 0.8), calc(100% - 2 * var(--sp-200)));
  }
  .part { display: grid; gap: var(--sp-150); }
  .part-head { display: flex; align-items: center; justify-content: space-between; gap: var(--sp-100); }
  .part-title { margin: 0; font-size: var(--fs-200); font-weight: var(--fw-semibold); }
  .part-title:focus { outline: none; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .sheet {
      inset-block: auto 0;
      inset-inline: 0;
      inline-size: auto;
      max-block-size: 60%;
      border-radius: var(--r-xl) var(--r-xl) 0 0;
    }
  }
</style>
