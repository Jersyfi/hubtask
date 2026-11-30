<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The frames' part of the pane (the concept's §6.6, scene frames): the frames in the order they
  // are presented, each with its number, its picture, its name and how many objects it holds; a
  // press fits one. A writer renames one in place and moves it up or down by its row's ⋯ or by
  // Alt+↑ and Alt+↓ on the focused row, a list's rank keys (§10.3, WCAG 2.5.7), which write every
  // frame's `slide`.
  import { tick } from 'svelte';
  import { IconButton, Input, Kbd, Menu, handleEscape, type MenuItem } from '@hubtask/design-system/components';
  import { box, fit, withinFrame, type Element } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import { keys } from '../../objectacts.ts';
  import BoardThumb from '../../BoardThumb.svelte';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const frames = $derived(store.frames);

  /** The frame being renamed, and its name as typed. */
  let renaming = $state<string | undefined>(undefined);
  let draft = $state('');

  /** The lead's words around its keys, each key drawn as a key (scene frames). */
  const MARK = '\u0000';
  const lead = $derived(t('app.whiteboards.frames_order', { keys: MARK }).split(MARK));
  const nameOf = (frame: Element) => frame.text || t('app.whiteboards.kind_frame');

  function actsOf(at: number): MenuItem[] {
    return [
      { id: 'rename', label: t('app.whiteboards.frame_rename'), icon: 'pencil' },
      {
        id: 'up', label: t('app.whiteboards.frame_up'), icon: 'chevron-up', shortcut: keys('frames.up'), hasSeparatorBefore: true,
        disabledReason: at === 0 ? t('app.whiteboards.frame_first_already') : undefined,
      },
      {
        id: 'down', label: t('app.whiteboards.frame_down'), icon: 'chevron-down', shortcut: keys('frames.down'),
        disabledReason: at === frames.length - 1 ? t('app.whiteboards.frame_last_already') : undefined,
      },
    ];
  }

  /** Moves a frame and keeps the focus on its row, which now stands at its new place. */
  async function move(frame: Element, step: -1 | 1) {
    store.moveFrame(frame.id, step);
    await tick();
    document.querySelector<HTMLElement>(`[data-board-frame-row="${frame.id}"]`)?.focus();
  }

  function chose(frame: Element, id: string) {
    // A locked frame's name is not changed (W-10): the field is not offered, the refusal said.
    if (id === 'rename' && frame.locked) store.refuse();
    else if (id === 'rename') { renaming = frame.id; draft = frame.text ?? ''; }
    else void move(frame, id === 'up' ? -1 : 1);
  }

  function rowKey(event: KeyboardEvent, frame: Element) {
    if (!store.writable || !event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return;
    event.preventDefault();
    void move(frame, event.key === 'ArrowUp' ? -1 : 1);
  }

  /** The rename ends; by Enter or Escape the focus goes back to the row, a blur leaves it where it went. */
  async function renamed(frame: Element, keeps: boolean, byKey = false) {
    if (renaming !== frame.id) return;
    if (keeps && draft.trim() !== (frame.text ?? '')) store.model.update(frame.id, { text: draft.trim() });
    renaming = undefined;
    if (!byKey) return;
    await tick();
    document.querySelector<HTMLElement>(`[data-board-frame-row="${frame.id}"]`)?.focus();
  }

  /** Escape closes one layer: an open row menu first, the pane only after (design-system.md §6). */
  function listKey(event: KeyboardEvent) {
    if (event.key === 'Escape' && handleEscape(event.key)) {
      event.preventDefault();
      event.stopPropagation();
    }
  }
</script>

{#if frames.length > 0 && store.writable}
  <p class="quiet small lead">
    {lead[0]}<Kbd size="sm">{keys('frames.up')?.drawn.join(' ')}</Kbd> <Kbd size="sm">{keys('frames.down')?.drawn.join(' ')}</Kbd>{lead[1] ?? ''}
  </p>
{/if}
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<ol class="rows" aria-label={t('app.whiteboards.frames')} onkeydown={listKey}>
  {#each frames as frame, at (frame.id)}
    <li class="item" class:current={store.selected.includes(frame.id)}>
      {#if renaming === frame.id}
        <span class="number">{at + 1}</span>
        <!-- svelte-ignore a11y_autofocus -->
        <Input size="sm" label={t('app.whiteboards.frame_title')} bind:value={draft} maxlength={200} autofocus
          onkeydown={(event: KeyboardEvent) => { if (event.key === 'Enter') void renamed(frame, true, true); else if (event.key === 'Escape') { event.stopPropagation(); void renamed(frame, false, true); } }}
          onblur={() => void renamed(frame, true)} />
      {:else}
        <button type="button" class="row choice" data-board-frame-row={frame.id} aria-keyshortcuts={store.writable ? 'Alt+ArrowUp Alt+ArrowDown' : undefined}
          onclick={() => { store.view = fit(store.view, box(frame)); store.choose([frame.id]); }} onkeydown={(event) => rowKey(event, frame)}>
          <span class="number">{at + 1}</span>
          <span class="picture" aria-hidden="true"><BoardThumb elements={withinFrame(store.elements, frame)} /></span>
          <span class="row-text">
            <span class="row-name">{nameOf(frame)}</span>
            <span class="quiet small">{t('app.whiteboards.objects', { count: String(withinFrame(store.elements, frame).length - 1) })}</span>
          </span>
        </button>
        {#if store.writable}
          <Menu label={t('app.whiteboards.frame_more', { name: nameOf(frame) })} items={actsOf(at)} onselect={(id: string) => chose(frame, id)}>
            {#snippet trigger(props)}<IconButton {...props} size="sm" tone="subtle" icon="ellipsis" label={t('app.whiteboards.frame_more', { name: nameOf(frame) })} />{/snippet}
          </Menu>
        {/if}
      {/if}
    </li>
  {:else}
    <li class="quiet none">{t('app.whiteboards.no_frames')}</li>
  {/each}
</ol>

<style>
  .lead { margin-block-end: var(--sp-100); }
  .rows { display: grid; gap: var(--sp-050); margin: 0; padding: 0; list-style: none; }
  .item { display: flex; align-items: center; gap: var(--sp-050); padding-inline-end: var(--sp-050); border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-md); background: var(--bg-surface); }
  .item.current { border-color: var(--accent-primary); background: var(--accent-primary-subtle); }
  .row { display: grid; flex: 1 1 auto; grid-template-columns: auto auto 1fr; align-items: center; gap: var(--sp-100); min-inline-size: 0; padding: var(--sp-100); border-radius: var(--r-md); color: var(--text-secondary); }
  .picture { display: block; inline-size: var(--sp-1000); block-size: var(--sp-600); overflow: hidden; border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-sm); background: var(--bg-canvas); }
  .row-text { display: grid; min-inline-size: 0; }
  .row-name { overflow: hidden; color: var(--text-primary); font-weight: var(--fw-semibold); text-overflow: ellipsis; white-space: nowrap; }
  .quiet { margin: 0; color: var(--text-secondary); }
  .small { font-size: var(--fs-075); }
  .none { padding: var(--sp-200) 0; text-align: center; }
  .row.choice { border: 0; background: none; font: inherit; text-align: start; cursor: pointer; }
  .row.choice:hover { background: var(--bg-surface-hover); }
  .row.choice:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: calc(-1 * var(--bw-ring)); }
  /* The place stands plain in the secondary tone, as scene frames draws it. */
  .number { min-inline-size: var(--sp-150); color: var(--text-secondary); font-family: var(--font-mono); font-size: var(--fs-075); text-align: end; font-variant-numeric: tabular-nums; }
  .item:has(.number + :global(*)) > .number { margin-inline-start: var(--sp-100); }
</style>
