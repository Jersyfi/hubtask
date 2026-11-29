<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The field the words of one object are written in, laid over it at its place and size. Escape
  // ends it and returns to the board; Tab in a note or a shape ends it and starts the next beside.
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const editing = $derived(store.editing ? store.byId.get(store.editing) : undefined);
</script>

{#if editing}
  <textarea
    class="editor"
    bind:this={store.parts.editor}
    aria-label={t('app.whiteboards.words')}
    style:inset-inline-start={`${(editing.x - store.view.x) * store.view.zoom}px`}
    style:inset-block-start={`${(editing.y - store.view.y) * store.view.zoom}px`}
    style:inline-size={`${editing.width * store.view.zoom}px`}
    style:block-size={`${editing.height * store.view.zoom}px`}
    bind:value={store.draft}
    onblur={() => store.commitEdit()}
    onkeydown={(event) => {
      if (event.key === 'Escape') { event.preventDefault(); store.commitEdit(); store.parts.surface?.focus(); }
      else if (event.key === 'Tab' && !event.shiftKey && (editing.kind === 'STICKY' || editing.kind === 'SHAPE')) {
        event.preventDefault();
        const from = editing;
        store.commitEdit();
        store.addNeighbour(store.model.get(from.id) ?? from);
      }
    }}
    maxlength="2000"
  ></textarea>
{/if}

<style>
  .editor {
    position: absolute;
    box-sizing: border-box;
    padding: var(--sp-100);
    border: var(--bw-hairline) solid var(--accent-primary);
    background: var(--bg-raised);
    color: var(--text-primary);
    font: inherit;
    resize: none;
  }
</style>
