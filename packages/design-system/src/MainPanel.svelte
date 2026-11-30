<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A panel over the main area (design-system.md §4, wave 5): a chooser opened from the sidebar
  // that takes the content's place while the sidebar beside it stays usable - the hub's ＋ Add
  // (scene #s10e). Raised as an overlay is, with its heading and a close, and drawn by the frame
  // where the page would be; choosing another place in the sidebar leaves it.
  //
  // It is a region, not a dialog: nothing behind it is inert, it traps no focus and draws no
  // scrim. `Escape` closes it through the register as the weakest layer, so a menu opened inside
  // it goes first. Where its body holds a field, the field takes the focus once it is drawn - a
  // search that waits for its list included - as `Dialog` does; until then, or where none comes,
  // the heading holds it, so the panel says what it is; on close the focus goes back to
  // what opened it, or, where that is gone - a phone's Browse step the panel stood in for - to
  // `returnTo` once the page is back, as `focusFirst` does.
  import type { Snippet } from 'svelte';

  import IconButton from './IconButton.svelte';
  import { escapeHandler, focusReturn } from './focus.ts';
  import { layers } from './layers.ts';

  interface Props {
    /** The heading: "Add to Rowing club". Resolved text (ADR-0011). */
    title: string;
    /** The name of the control that closes it. Required: a panel is always dismissible. */
    dismissLabel: string;
    onClose: () => void;
    /** A selector for the control that takes the opener's place where the opener is gone. */
    returnTo?: string;
    children: Snippet;
  }

  const { title, dismissLabel, onClose, returnTo, children }: Props = $props();

  const instanceId = $props.id();
  const titleId = `main-panel-${instanceId}`;
  const FIELD = 'input:not([type="hidden"]), textarea, select';
  let node = $state<HTMLElement | null>(null);
  let heading = $state<HTMLHeadingElement | null>(null);

  $effect(() => {
    const handle = layers.open('overlay', onClose);
    const onKeydown = escapeHandler();
    document.addEventListener('keydown', onKeydown);
    return () => {
      document.removeEventListener('keydown', onKeydown);
      handle.release();
    };
  });

  $effect(() => {
    const panel = node;
    if (!panel) return;
    const opener = document.activeElement === document.body ? null : document.activeElement;
    // The first field once it is drawn, unless the person has already moved into the panel.
    const focusField = (): boolean => {
      const active = document.activeElement;
      if (active !== heading && panel.contains(active)) return true;
      const field = panel.querySelector<HTMLElement>(FIELD);
      field?.focus();
      return field !== null;
    };
    const watch = new MutationObserver(() => {
      if (focusField()) watch.disconnect();
    });
    if (!focusField()) {
      heading?.focus();
      watch.observe(panel, { childList: true, subtree: true });
    }
    return () => {
      watch.disconnect();
      if (!panel.contains(document.activeElement) && document.activeElement !== document.body) return;
      if (focusReturn(opener)) return;
      // A microtask, so that the page the panel stood in for is drawn again first.
      queueMicrotask(() => {
        if (document.activeElement !== document.body) return;
        if (focusReturn(opener)) return;
        if (returnTo) document.querySelector<HTMLElement>(returnTo)?.focus();
      });
    };
  });
</script>

<section class="main-panel" aria-labelledby={titleId} bind:this={node}>
  <header class="head">
    <h2 class="title" id={titleId} tabindex="-1" bind:this={heading}>{title}</h2>
    <IconButton icon="x" label={dismissLabel} size="sm" onclick={onClose} />
  </header>
  <div class="body">{@render children()}</div>
</section>

<style>
  /* The scenes' panel: the surface, a hairline, the large corner and the overlay's shadow, so it
     reads as lying over the main area; the head keeps a hairline under the heading. */
  .main-panel {
    display: flex;
    flex-direction: column;
    min-inline-size: 0;
    background: var(--bg-surface);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    box-shadow: var(--shadow-overlay);
  }

  .head {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    padding: var(--sp-150) var(--sp-200);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
  }

  .title {
    flex: 1;
    min-inline-size: 0;
    margin: 0;
    color: var(--text-primary);
    font-size: var(--fs-100);
    font-weight: var(--fw-semibold);
    line-height: var(--lh-snug);
  }

  .body {
    min-inline-size: 0;
    padding: var(--sp-200);
  }
</style>
