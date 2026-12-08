<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One pane beside a canvas (a board's comments, history, frames …): a complementary region on the
  // raised surface at the end side, under the top islands, so opening it never moves the canvas.
  // Below `medium` it is a sheet from the foot with its grabber.
  //
  // **Not modal.** The canvas under it stays live - people keep drawing while a reader reads the
  // comments - so it traps no focus and takes no place in the layer register; `Escape` inside it
  // closes it, and only that `Escape`: while a list or menu opened inside it is up, that one is
  // what the key closes (layers.ts).
  //
  // Focus goes to its heading when it opens. Where focus goes when it closes is the caller's: only
  // the caller knows whether the control that opened it still stands.
  import type { Snippet } from 'svelte';
  import { tick } from 'svelte';
  import type { HTMLAttributes } from 'svelte/elements';

  import Icon from './Icon.svelte';
  import IconButton from './IconButton.svelte';
  import type { IconName } from './icons/index.ts';
  import { layers } from './layers.ts';
  import { scrollEdges } from './scrollEdges.ts';

  interface Props extends HTMLAttributes<HTMLElement> {
    title: string;
    /** A glyph before the heading, the one the control that opens the pane carries. Decoration: the heading names the pane. */
    icon?: IconName;
    closeLabel: string;
    isOpen: boolean;
    onClose: () => void;
    /** The heading's id, for whoever names the pane's content by it. */
    headingId?: string;
    /** Buttons beside the close control in the head. */
    actions?: Snippet;
    /** The pane's acts at its foot, outside its scrolling body, the primary one last. */
    foot?: Snippet;
    children: Snippet;
  }

  const instanceId = $props.id();
  const { title, icon, closeLabel, isOpen, onClose, headingId = `canvas-pane-${instanceId}`, actions, foot, children, class: extra, ...rest }: Props = $props();

  let heading = $state<HTMLElement | null>(null);

  $effect(() => {
    if (!isOpen) return;
    void tick().then(() => heading?.focus());
  });

  function onkeydown(event: KeyboardEvent) {
    if (event.key !== 'Escape' || layers.size > 0) return;
    event.stopPropagation();
    onClose();
  }
</script>

{#if isOpen}
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <aside class={['canvas-pane', extra]} aria-labelledby={headingId} {onkeydown} {...rest}>
    <span class="grabber" aria-hidden="true"></span>
    <div class="head">
      {#if icon}<span class="glyph"><Icon name={icon} /></span>{/if}
      <h2 class="title" id={headingId} tabindex="-1" bind:this={heading}>{title}</h2>
      {#if actions}{@render actions()}{/if}
      <IconButton size="sm" icon="x" label={closeLabel} onclick={onClose} />
    </div>
    <!-- The frame holds the body's box alone, so its shades lie between the head and the foot. -->
    <div class="frame"><div class="body" {@attach scrollEdges}>{@render children()}</div></div>
    {#if foot}<div class="foot">{@render foot()}</div>{/if}
  </aside>
{/if}

<style>
  .canvas-pane {
    position: absolute;
    z-index: var(--z-raised);
    inset-block-start: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-200));
    inset-inline-end: var(--sp-200);
    box-sizing: border-box;
    inline-size: min(var(--layout-pane-width), calc(100% - 2 * var(--sp-200)));
    max-block-size: calc(100% - 2 * var(--sp-200) - 2 * var(--density-control-md-min) - 3 * var(--sp-200));
    display: flex;
    flex-direction: column;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-raised);
    color: var(--text-primary);
    box-shadow: var(--shadow-overlay);
    overflow: clip;
  }
  .grabber { display: none; }
  .head { display: flex; align-items: center; gap: var(--sp-100); padding: var(--sp-200) var(--sp-200) var(--sp-150); }
  .glyph { display: inline-flex; flex: none; color: var(--text-secondary); }
  .title { flex: 1 1 auto; margin: 0; font-size: var(--fs-200); font-weight: var(--fw-semibold); }
  /* Focused only by the pane's opening, for a screen reader, never by Tab: no ring, as a page's main has none. */
  .title:focus { outline: none; }
  .foot { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: var(--sp-100); padding: var(--sp-150) var(--sp-200) var(--sp-200); border-block-start: var(--bw-hairline) solid var(--border-subtle); }
  .frame { position: relative; display: flex; flex-direction: column; flex: 0 1 auto; min-block-size: 0; }
  /* Where the body is the last of the column, its frame takes the pane's lower corners. */
  .frame:last-child {
    border-end-start-radius: calc(var(--r-lg) - var(--bw-hairline));
    border-end-end-radius: calc(var(--r-lg) - var(--bw-hairline));
  }
  .body { display: grid; align-content: start; gap: var(--sp-150); min-block-size: 0; padding: 0 var(--sp-200) var(--sp-200); overflow-y: auto; overscroll-behavior: contain; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .canvas-pane {
      inset-block: auto 0;
      inset-inline: 0;
      inline-size: auto;
      max-block-size: 60%;
      border-radius: var(--r-xl) var(--r-xl) 0 0;
    }
    .frame:last-child { border-end-start-radius: 0; border-end-end-radius: 0; }
    .grabber {
      display: block;
      align-self: center;
      inline-size: var(--sp-500);
      block-size: var(--sp-050);
      margin-block-start: var(--sp-100);
      border-radius: var(--r-full);
      background: var(--border-strong);
    }
  }
</style>
