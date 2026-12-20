<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The frames' part of the pane (the concept's §6.6, scene frames): the frames in the order they
  // are presented, each with its number, its picture, its name and how many objects it holds; a
  // press fits one. A writer renames one in place and moves it up or down by its row's ⋯ or by
  // Alt+↑ and Alt+↓ on the focused row, a list's rank keys (§10.3, WCAG 2.5.7), or drags a row by
  // its grip, with a mouse, a pen or a finger; each writes every frame's `slide` as one step.
  import { tick } from 'svelte';
  import { Icon, IconButton, Input, Kbd, Menu, boundariesOf, dropIndex, handleEscape, hasLeftTheHandle, type MenuItem } from '@hubtask/design-system/components';
  import { box, fit, withinFrame, type Element } from '@hubtask/whiteboard';

  import { viewport } from '../../../frame/viewport.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import { keys } from '../../objectacts.ts';
  import BoardThumb from '../../BoardThumb.svelte';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store, onpresent }: { store: BoardStore; onpresent: (from: number) => void } = $props();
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
      // A version looked at is not presented: the others would be taken to frames of then.
      ...(viewport.isCompact ? [] : [{ id: 'present', label: t('app.whiteboards.present_from_here'), icon: 'presentation' as const, ...(store.looking ? { disabledReason: t('app.whiteboards.present_looking') } : {}) }]),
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
    else if (id === 'rename') void rename(frame);
    else if (id === 'present') onpresent(frames.findIndex((e) => e.id === frame.id));
    else void move(frame, id === 'up' ? -1 : 1);
  }

  /** The field stands in the name's place and takes the focus: `autofocus` passed to `Input` only sets the attribute, which a field mounted later ignores. */
  async function rename(frame: Element) {
    renaming = frame.id;
    draft = frame.text ?? '';
    await tick();
    list?.querySelector<HTMLInputElement>('.row-text input')?.focus();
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

  /** A row dragged by its grip: where it was pressed, how far it went, and where it would land. */
  let dragging = $state<{ id: string; pointer: number; startY: number; by: number; to: number; isAway: boolean } | undefined>(undefined);
  let list = $state<HTMLOListElement | null>(null);

  function gripDown(event: PointerEvent, frame: Element, at: number) {
    if (!store.writable || event.button !== 0) return;
    event.preventDefault();
    (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
    dragging = { id: frame.id, pointer: event.pointerId, startY: event.clientY, by: 0, to: at, isAway: false };
  }

  function gripMove(event: PointerEvent) {
    if (!dragging || event.pointerId !== dragging.pointer) return;
    const isAway = dragging.isAway || hasLeftTheHandle({ x: 0, y: dragging.startY }, { x: 0, y: event.clientY });
    // The rows as they stand: the dragged one is only drawn moved, so the places stay put.
    const rows = [...(list?.querySelectorAll<HTMLElement>(':scope > li') ?? [])].map((row) => row.getBoundingClientRect());
    const extents = rows.map((r) => ({ start: r.top, end: r.bottom }));
    dragging = { ...dragging, isAway, by: event.clientY - dragging.startY, to: dropIndex(event.clientY, boundariesOf(extents)) };
  }

  function gripUp(event: PointerEvent) {
    if (!dragging || event.pointerId !== dragging.pointer) return;
    const { id, to, isAway } = dragging;
    dragging = undefined;
    if (isAway) store.placeFrame(id, to);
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
    {lead[0]}<span class="caps"><Kbd size="sm">{keys('frames.up')?.drawn.join(' ')}</Kbd> <Kbd size="sm">{keys('frames.down')?.drawn.join(' ')}</Kbd></span>{lead[1] ?? ''}
  </p>
{/if}
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<ol class="rows" aria-label={t('app.whiteboards.frames')} onkeydown={listKey} bind:this={list}>
  {#each frames as frame, at (frame.id)}
    {@const isDragged = dragging?.id === frame.id && dragging.isAway}
    {@const count = t('app.whiteboards.objects', { count: String(withinFrame(store.elements, frame).length - 1) })}
    <li class="item" class:current={store.selected.includes(frame.id)} class:dragged={isDragged} class:drop-before={!!dragging?.isAway && !isDragged && dragging.to === at && dragging.to < frames.findIndex((e) => e.id === dragging?.id)}
      class:drop-after={!!dragging?.isAway && !isDragged && dragging.to === at && dragging.to > frames.findIndex((e) => e.id === dragging?.id)}
      style:translate={isDragged ? `0 ${dragging?.by ?? 0}px` : undefined}>
      {#if store.writable}
        <!-- The grip is the pointer's way; the keys and ⋯ are the others (WCAG 2.5.7). -->
        <span class="grip" aria-hidden="true" data-board-frame-grip={frame.id}
          onpointerdown={(event) => gripDown(event, frame, at)} onpointermove={gripMove} onpointerup={gripUp} onpointercancel={() => (dragging = undefined)}><Icon name="grip-vertical" size="sm" /></span>
      {/if}
      {#if renaming === frame.id}
        <!-- Renamed in place: the row keeps its number, picture, count and ⋯; the field stands in the name's place (scene frames). -->
        <div class="row">
          <span class="number">{at + 1}</span>
          <span class="picture" aria-hidden="true"><BoardThumb elements={withinFrame(store.elements, frame)} /></span>
          <span class="row-text">
            <Input size="sm" label={t('app.whiteboards.frame_title')} isLabelHidden bind:value={draft} maxlength={200}
              onkeydown={(event: KeyboardEvent) => { if (event.key === 'Enter') void renamed(frame, true, true); else if (event.key === 'Escape') { event.stopPropagation(); void renamed(frame, false, true); } }}
              onblur={() => void renamed(frame, true)} />
            <span class="quiet small">{count}</span>
          </span>
        </div>
      {:else}
        <button type="button" class="row choice" data-board-frame-row={frame.id} aria-keyshortcuts={store.writable ? 'Alt+ArrowUp Alt+ArrowDown' : undefined}
          onclick={() => { store.view = fit(store.view, box(frame)); store.choose([frame.id]); }} onkeydown={(event) => rowKey(event, frame)}>
          <span class="number">{at + 1}</span>
          <span class="picture" aria-hidden="true"><BoardThumb elements={withinFrame(store.elements, frame)} /></span>
          <span class="row-text">
            <span class="row-name">{nameOf(frame)}</span>
            <span class="quiet small">{count}</span>
          </span>
        </button>
      {/if}
      {#if store.writable}
        <Menu label={t('app.whiteboards.frame_more', { name: nameOf(frame) })} items={actsOf(at)} onselect={(id: string) => chose(frame, id)}>
          {#snippet trigger(props)}<IconButton {...props} size="sm" tone="subtle" icon="ellipsis" label={t('app.whiteboards.frame_more', { name: nameOf(frame) })} />{/snippet}
        </Menu>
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
  /* A row being dragged is lifted and offset, as scene frames draws it; the place it lands is marked. */
  .item.dragged { position: relative; z-index: var(--z-raised); border-color: var(--accent-primary); box-shadow: var(--shadow-overlay); }
  .item.drop-before { box-shadow: 0 calc(-1 * var(--bw-ring)) 0 var(--accent-primary); }
  .item.drop-after { box-shadow: 0 var(--bw-ring) 0 var(--accent-primary); }
  .grip { display: inline-flex; flex: none; margin-inline-start: var(--sp-050); color: var(--text-subtle); cursor: grab; touch-action: none; }
  .item.dragged .grip { cursor: grabbing; }
  .row { display: grid; flex: 1 1 auto; grid-template-columns: auto auto 1fr; align-items: center; gap: var(--sp-100); min-inline-size: 0; padding: var(--sp-100); border-radius: var(--r-md); color: var(--text-secondary); }
  .picture { display: block; inline-size: var(--sp-1000); block-size: var(--sp-600); overflow: hidden; border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-sm); background: var(--bg-canvas); }
  .row-text { display: grid; gap: var(--sp-025); min-inline-size: 0; }
  .row-name { overflow: hidden; color: var(--text-primary); font-weight: var(--fw-semibold); text-overflow: ellipsis; white-space: nowrap; }
  .quiet { margin: 0; color: var(--text-secondary); }
  .small { font-size: var(--fs-075); }
  .none { padding: var(--sp-200) 0; text-align: center; }
  .row.choice { border: 0; background: none; font: inherit; text-align: start; cursor: pointer; }
  .row.choice:hover { background: var(--bg-surface-hover); }
  /* The ring rounds the whole row, its ⋯ included, as scene frames draws a focused row. */
  .row.choice:focus-visible { outline: none; }
  .item:has(> .row.choice:focus-visible) { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--bw-hairline); }
  /* The open row's ⋯ takes the pressed look, as the bar's menu triggers do (scene frames). */
  .item :global(.icon-button[aria-expanded='true']) { border-color: var(--accent-primary); background: var(--accent-primary-subtle); color: var(--text-brand); }
  /* The two keys stay together on one line. */
  .caps { white-space: nowrap; }
  /* The place stands plain in the secondary tone, as scene frames draws it. */
  .number { inline-size: var(--sp-300); color: var(--text-secondary); font-family: var(--font-mono); font-size: var(--fs-075); text-align: end; font-variant-numeric: tabular-nums; }
</style>
