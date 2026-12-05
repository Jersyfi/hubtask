<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A product as a card: a hub's Settings → Products and the workspace's Administration →
  // Products share it (design-system.md §4, wave 3; scenes #s10f, #s10h).
  //
  // The product's own tile (`ProductTile`, unchanged: the one mark of a product everywhere), its
  // name and one line; what it brings with it as a tag; at the foot a note and the caller's act.
  // What a settings page shows of the product - its switch, its options - is the caller's, in the body.
  import type { Snippet } from 'svelte';
  import ProductTile, { type ProductId } from './ProductTile.svelte';
  import StateLozenge from './StateLozenge.svelte';
  import type { IconName } from './icons/index.ts';
  import { provideReasonGroup } from './reason.ts';

  interface Props {
    /** The product's name, resolved: *Posts*, *Service desk*. */
    name: string;
    /** One line: what the product is for. */
    line: string;
    /** The product's symbol; with `product` its own colour, else one of the ten label tokens. */
    icon: IconName;
    product?: ProductId;
    colorToken?: string;
    /** What adding it brings along, as a tag: *Also adds Workflows*, *Needs nothing more*. */
    need?: string;
    /** A tag at the head's end (`StateLozenge shape="tag"`): *Standard set*, *Always on*, *Locked by the plan*. */
    status?: Snippet;
    /** What a settings page shows of it: its switch, its core, its options. */
    children?: Snippet;
    /** Whether it is the one card the screen points at - the first of *Most used*, the one unfolded: edged in the accent. */
    isFocal?: boolean;
    /** The foot's words: *In use in 6 hubs*, *In every hub*. */
    footNote?: string;
    /** The foot's act, the caller's: *Options* that unfolds the card, the product's settings behind a gear, *Back to the standard set*. */
    footAct?: Snippet;
    /**
     * Why the product cannot be allowed here, a sentence under the body: *Your provider's plan does
     * not include Whiteboards.* With it the card is greyed, and a control in the body that names
     * the same reason as its `disabledReason` points at this sentence and draws no bubble.
     */
    reason?: string;
    /** The name's heading level under the page's own: 3 in a sheet under its title, 2 where the cards are the page's first level. */
    level?: 2 | 3 | 4;
  }

  const { name, line, icon, product, colorToken, need, status, children, isFocal = false, footNote, footAct, reason, level = 3 }: Props = $props();

  const instanceId = $props.id();
  const reasonId = `product-${instanceId}-reason`;
  provideReasonGroup(() => ({ id: reasonId, reason }));
</script>

<article class="product-card" data-focal={isFocal ? '' : undefined} data-unavailable={reason !== undefined ? '' : undefined}>
  <header class="head">
    <ProductTile {icon} {product} color={colorToken} size="lg" />
    <span class="words">
      <svelte:element this={`h${level}`} class="name">{name}</svelte:element>
      <span class="line">{line}</span>
    </span>
    {#if status}<span class="status">{@render status()}</span>{/if}
  </header>
  {#if need || children || reason !== undefined}
    <div class="body">
      {#if need}<span class="need"><StateLozenge label={need} tone="success" shape="tag" /></span>{/if}
      {#if children}{@render children()}{/if}
      {#if reason !== undefined}<span id={reasonId} class="reason">{reason}</span>{/if}
    </div>
  {/if}
  {#if footNote || footAct}
    <footer class="foot">
      {#if footNote}<span class="note">{footNote}</span>{/if}
      {#if footAct}<span class="act">{@render footAct()}</span>{/if}
    </footer>
  {/if}
</article>

<style>
  /* The scenes' card: flat on the page with a hairline, as a sheet of eleven is (§6 rule 1); the
     head with the tile and words, a hairline over the foot. The one card the screen points at is
     edged in the accent, as #s10h draws it, and stays flat. */
  .product-card {
    display: flex;
    flex-direction: column;
    min-inline-size: 0;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
  }
  .product-card[data-focal] { border-color: var(--accent-primary); }

  /* The words keep room for a name and a line: where the status would leave them less than a
     few words, it goes to a line of its own, at the end, rather than crushing the name (rule 4). */
  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: var(--sp-100);
    padding: var(--sp-150) var(--sp-150) var(--sp-100);
  }

  /* The scenes' tile beside a name and a line: the large tile's corner and glyph, a step smaller. */
  .head > :global(.tile) { inline-size: var(--layout-product-cardtile); block-size: var(--layout-product-cardtile); }

  .words { display: flex; flex: 1 1 0; flex-direction: column; gap: var(--sp-025); min-inline-size: min(100%, 12ch); }

  .name {
    margin: 0;
    color: var(--text-primary);
    font-family: var(--font-display);
    font-size: var(--fs-100);
    font-weight: var(--fw-bold);
    line-height: var(--lh-snug);
  }

  .line { color: var(--text-secondary); font-size: var(--fs-075); line-height: var(--lh-snug); }

  .status { display: inline-flex; flex: none; margin-inline-start: auto; }

  .body {
    display: flex;
    flex-direction: column;
    gap: var(--sp-100);
    min-inline-size: 0;
    padding: 0 var(--sp-150) var(--sp-150);
  }
  .need { align-self: flex-start; }

  .foot {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--sp-100);
    margin-block-start: auto;
    padding: var(--sp-100) var(--sp-150);
    border-block-start: var(--bw-hairline) solid var(--border-subtle);
    color: var(--text-secondary);
    font-size: var(--fs-075);
  }
  /* A long note wraps inside itself, so the act keeps the foot's end beside it. Each stands a
     small control tall, so a foot with a note alone is as tall as one with *Options*: the area under
     the hairline is one height on every card of a page. */
  .note { flex: 1 1 0; min-inline-size: 0; display: flex; align-items: center; min-block-size: var(--density-control-sm-min); }
  .act { display: inline-flex; align-items: center; gap: var(--sp-100); min-block-size: var(--density-control-sm-min); margin-inline-start: auto; }
  /* The act alone stands at the foot's start, as #s10f's *Back to the standard set*. */
  .act:first-child { margin-inline-start: 0; }

  /* Not allowed here (#s10h's Whiteboards): the name greyed, the tag and the sentence say why in
     words (rule 3). The sentence stands under the words of the switch the body starts with. */
  .product-card[data-unavailable] .name { color: var(--text-subtle); }
  .reason {
    margin-block-start: calc(var(--sp-050) - var(--sp-100));
    margin-inline-start: calc(var(--layout-switch-width) + var(--sp-150));
    color: var(--text-secondary);
    font-size: var(--fs-075);
    line-height: var(--lh-snug);
  }
</style>
