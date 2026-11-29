<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A product as a card: the hub's add sheet, a hub's Settings → Products and the workspace's
  // Administration → Products share it (design-system.md §4, wave 3; scenes #s10e, #s10f, #s10h).
  //
  // The product's own tile (`ProductTile`, unchanged: the one mark of a product everywhere), its
  // name and one line; what it brings with it as a tag; at the foot what it adds to the
  // sidebar and *Add* as an explicit button, never a press on the whole card. Once added, the
  // button gives way to *Added*. What a settings page shows of the product - its switch, its
  // options - is the caller's, in the body.
  import type { Snippet } from 'svelte';
  import Button from './Button.svelte';
  import ProductTile, { type ProductId } from './ProductTile.svelte';
  import StateLozenge from './StateLozenge.svelte';
  import type { IconName } from './icons/index.ts';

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
    /** What it adds to the sidebar, its words resolved: "Adds to the sidebar:" and "Posts". */
    sidebarLabel?: string;
    sidebarName?: string;
    /** The explicit act: *Add*. Without `onAdd` the foot draws no button. */
    addLabel?: string;
    onAdd?: () => void;
    /** Whether the hub has it already: the button gives way to `addedLabel`, *Added*. */
    isAdded?: boolean;
    addedLabel?: string;
    /** A tag at the head's end (`StateLozenge shape="tag"`): *Standard set*, *Always on*, *Locked by the plan*. */
    status?: Snippet;
    /** What a settings page shows of it: its switch, its core, its options. */
    children?: Snippet;
    /** Whether it is the one card the screen points at - the first of *Most used*, the one unfolded: edged in the accent. */
    isFocal?: boolean;
  }

  const { name, line, icon, product, colorToken, need, sidebarLabel, sidebarName, addLabel, onAdd, isAdded = false, addedLabel, status, children, isFocal = false }: Props = $props();
</script>

<article class="product-card" data-added={isAdded ? '' : undefined} data-focal={isFocal ? '' : undefined}>
  <header class="head">
    <ProductTile {icon} {product} color={colorToken} size="lg" />
    <span class="words">
      <h3 class="name">{name}</h3>
      <span class="line">{line}</span>
    </span>
    {#if status}<span class="status">{@render status()}</span>{/if}
  </header>
  {#if need || children}
    <div class="body">
      {#if need}<span class="need"><StateLozenge label={need} tone="success" shape="tag" /></span>{/if}
      {#if children}{@render children()}{/if}
    </div>
  {/if}
  {#if sidebarLabel || (addLabel && onAdd) || isAdded}
    <footer class="foot">
      {#if sidebarLabel}<span class="adds">{sidebarLabel} <b>{sidebarName}</b></span>{/if}
      <span class="act">
        {#if isAdded && addedLabel}
          <StateLozenge label={addedLabel} vocabulary="category" state="done" />
        {:else if addLabel && onAdd}
          <Button size="sm" onclick={onAdd}>{addLabel}</Button>
        {/if}
      </span>
    </footer>
  {/if}
</article>

<style>
  /* The scenes' card: flat on the page with a hairline, as a sheet of eleven is (§6 rule 1); the
     head with the tile and words, a hairline over the foot. The one card the screen points at is
     edged in the accent, as #s10e and #s10h draw it, and stays flat. */
  .product-card {
    display: flex;
    flex-direction: column;
    min-inline-size: 0;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
  }
  .product-card[data-focal] { border-color: var(--accent-primary); }

  .head {
    display: flex;
    align-items: flex-start;
    gap: var(--sp-100);
    padding: var(--sp-150) var(--sp-150) var(--sp-100);
  }

  /* The scenes' tile beside a name and a line: the large tile's corner and glyph, a step smaller. */
  .head > :global(.tile) { inline-size: var(--layout-product-cardtile); block-size: var(--layout-product-cardtile); }

  .words { display: flex; flex: 1 1 auto; flex-direction: column; gap: var(--sp-025); min-inline-size: 0; }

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
  .adds b { color: var(--text-primary); font-weight: var(--fw-semibold); }
  .act { display: inline-flex; margin-inline-start: auto; }
</style>
