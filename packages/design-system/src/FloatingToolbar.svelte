<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The writing bar above selected text (S-1), and a canvas's bar above its selection: a `Toolbar`
  // drawn over a box that is no element - the selection - through a phantom anchor inside the
  // container (`rectAnchor`), so it follows the text through a scroll and flips below it where
  // the top has no room.
  //
  // With a `room` the bar stays inside that element: the phantom and the bar are laid in it and the
  // bar is not raised, so its flips and its shift never leave it (a board's islands and dock stand
  // outside the room). A box taller than the room is clipped to it, and the bar stands at its top.
  // Items that do not fit the room's width fold under the `overflow` snippet's ⋯, in order; each
  // item marks itself `data-toolbar-item` with its id.
  //
  // Pressing it never takes the selection away: a pointer press on the bar is not a focus change,
  // so the words stay selected while a mark is applied. The keyboard reaches it as any toolbar,
  // one stop and the arrows.

  import type { Snippet } from 'svelte';

  import FloatingBar from './FloatingBar.svelte';
  import Toolbar from './Toolbar.svelte';
  import { anchorTo, reconsider, rectAnchor, type Box, type Placement, type RectAnchor } from './anchor.ts';
  import { fitting } from './rowfit.ts';

  interface Props {
    /** What the bar is called. */
    label: string;
    /** The element the selection's text lies in; the anchor is laid inside it. */
    container?: HTMLElement | undefined;
    /** The element whose box the bar stays inside; given, it is also where the anchor lies. */
    room?: HTMLElement | null | undefined;
    /** The selection's box in the viewport; absent draws nothing. */
    box: Box | undefined;
    /** Above the box by default; a line's own act stands at its end, inside it. */
    placement?: Placement;
    /** While a gesture runs the bar steps out of its way, and comes back where it stood. */
    isHidden?: boolean;
    /** The ⋯ at the row's end, handed the ids of the items folded into it. */
    overflow?: Snippet<[folded: readonly string[]]>;
    children: Snippet;
    /** A walk's or a stylesheet's mark on the bar. */
    [data: `data-${string}`]: unknown;
  }

  const { label, container, room, box, placement = { side: 'block-start', align: 'center' }, isHidden = false, overflow, children, ...marks }: Props = $props();

  let bar = $state<HTMLElement | null>(null);
  let anchor = $state<RectAnchor | undefined>(undefined);
  let folded = $state<readonly string[]>([]);
  const host = $derived(room ?? container);

  /**
   * The box inside the room: a selection taller or wider than the room is clipped to it, and one
   * partly or wholly beyond an edge is held at that edge, so the bar never stands outside the room.
   */
  function within(next: Box | undefined): Box | undefined {
    if (!next || !room) return next;
    const r = room.getBoundingClientRect();
    const clamp = (v: number, from: number, to: number) => Math.min(to, Math.max(from, v));
    const top = clamp(next.top, r.top, r.bottom);
    const left = clamp(next.left, r.left, r.right);
    const bottom = clamp(next.top + next.height, r.top, r.bottom);
    const right = clamp(next.left + next.width, r.left, r.right);
    return { top, left, width: Math.max(0, right - left), height: Math.max(0, bottom - top) };
  }

  $effect(() => {
    const at = host;
    const surface = bar;
    if (!at || !surface) return;
    const made = rectAnchor(at, { isFirst: !!room });
    made.place(within(box));
    const untie = anchorTo(made.element, surface, { placement, isContained: !!room });
    anchor = made;
    return () => {
      untie();
      made.release();
      anchor = undefined;
    };
  });

  $effect(() => {
    anchor?.place(within(box));
    // Each place the box takes is judged afresh: the asked-for side wherever it has room.
    if (anchor && bar) reconsider(bar);
  });

  /** Each item's width, kept while it is folded and so not drawn. */
  const widths = new Map<string, number>();
  function fold() {
    if (!overflow || !room || !bar) return;
    const items = [...bar.querySelectorAll<HTMLElement>('[data-toolbar-item]')];
    for (const item of items) if (!item.hidden) widths.set(item.dataset.toolbarItem ?? '', item.offsetWidth);
    const px = (value: string) => Number.parseFloat(value) || 0;
    const style = getComputedStyle(bar);
    // The bar's own frame and its air in the room; the ⋯ always stands at the end.
    const frame = bar.offsetWidth - bar.clientWidth + px(style.paddingInlineStart) + px(style.paddingInlineEnd) + px(style.marginInlineStart) + px(style.marginInlineEnd);
    const gap = px(getComputedStyle(bar.querySelector('[role=toolbar]') ?? bar).columnGap);
    const trigger = bar.querySelector<HTMLElement>('[data-toolbar-more] > *')?.offsetWidth ?? 0;
    const ids = items.map((item) => item.dataset.toolbarItem ?? '');
    const fits = fitting(ids.map((id) => widths.get(id) ?? 0), room.clientWidth - frame - trigger - gap, gap, 0);
    const next = ids.slice(fits);
    items.forEach((item, i) => { item.hidden = i >= fits; });
    if (next.join() !== folded.join()) folded = next;
  }

  // Folded again only when the room's width or the row's items change, never per frame of a pan:
  // a fold measures the items and so forces a layout.
  $effect(() => {
    if (!overflow || !room || !bar) return;
    fold();
    let width = room.clientWidth;
    const resized = new ResizeObserver(() => {
      if (room.clientWidth === width) return;
      width = room.clientWidth;
      fold();
    });
    resized.observe(room);
    const changed = new MutationObserver(() => fold());
    changed.observe(bar.querySelector('[role=toolbar]') ?? bar, { childList: true, subtree: true, characterData: true });
    return () => { resized.disconnect(); changed.disconnect(); };
  });

  const keep = (event: PointerEvent) => {
    if (!(event.target instanceof HTMLInputElement)) event.preventDefault();
  };
</script>

{#if box}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <FloatingBar bind:element={bar} class={[isHidden && 'is-hidden']} onpointerdown={keep} onmousedown={keep as never} data-floating-toolbar data-contained={room ? '' : undefined} {...marks}>
    <Toolbar {label}>
      {@render children()}
      {#if overflow}<span class="more" data-toolbar-more>{@render overflow(folded)}</span>{/if}
    </Toolbar>
  </FloatingBar>
{/if}

<style>
  /* Clear of the selected line it stands over. */
  :global(.floating-bar[data-floating-toolbar]) { margin: 0; margin-block: var(--sp-100); }
  /* Inside a room the bar keeps the room's air on every side. */
  :global(.floating-bar[data-floating-toolbar][data-contained]) { margin: var(--sp-100); white-space: nowrap; }
  :global(.floating-bar[data-floating-toolbar].is-hidden) { visibility: hidden; }
  .more { display: contents; }
  :global(.floating-bar[data-floating-toolbar] [data-toolbar-item][hidden]) { display: none; }
</style>
