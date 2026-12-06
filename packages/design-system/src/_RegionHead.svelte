<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The heading of a region, on the canvas above it (page-system §4.2 rules 2 and 3): the name,
  // a count or a state, the region's own acts at the end, a sentence under it. A part of the
  // compositions, never a box of its own.
  import type { Snippet } from 'svelte';

  import HelpTip from './HelpTip.svelte';
  import VisuallyHidden from './VisuallyHidden.svelte';

  interface Props {
    title: string;
    /** The heading's level; a region of a page is a second level. */
    level?: 2 | 3;
    id?: string;
    /** A count or a state after the name: *2*, *2 set here*. */
    note?: string;
    description?: string;
    /** More about it on demand, behind an ⓘ beside the heading (`HelpTip`): the why, not the how. */
    more?: string;
    acts?: Snippet;
    /** Whether only assistive technology reads the name: where the page's title already says it. */
    isTitleHidden?: boolean;
  }

  const { title, level = 2, id, note, description, more, acts, isTitleHidden = false }: Props = $props();
</script>

<div class="region-head">
  {#if isTitleHidden}
    <!-- The outline keeps its heading; a second visible one would repeat the page's title. -->
    <VisuallyHidden as={`h${level}`} {id}>{title}</VisuallyHidden>
  {/if}
  {#if !isTitleHidden || more || note || acts}
    <div class="line">
      {#if !isTitleHidden}<svelte:element this={`h${level}`} class="name" {id}>{title}</svelte:element>{/if}
      {#if more}<HelpTip subject={title} text={more} />{/if}
      {#if note}<span class="note">{note}</span>{/if}
      {#if acts}<span class="acts">{@render acts()}</span>{/if}
    </div>
  {/if}
  {#if description}<p class="description">{description}</p>{/if}
</div>

<style>
  .region-head { display: flex; flex-direction: column; gap: var(--sp-050); min-width: 0; }
  .line { display: flex; align-items: baseline; flex-wrap: wrap; gap: var(--sp-100); }
  .name {
    margin: 0;
    font-size: var(--fs-400);
    font-weight: var(--fw-semibold);
    line-height: var(--lh-tight);
    overflow-wrap: anywhere;
  }
  .note { color: var(--text-subtle); font-size: var(--fs-100); }
  .acts { display: inline-flex; align-items: center; gap: var(--sp-100); margin-inline-start: auto; }
  .description { margin: 0; color: var(--text-secondary); font-size: var(--fs-100); max-inline-size: 72ch; }
</style>
