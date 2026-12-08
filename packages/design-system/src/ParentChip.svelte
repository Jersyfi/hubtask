<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An entry's parent, on a card, a row or the entry's own field (design-system.md §4, wave 3).
  //
  // One chip for the tree parent and the parent in another place: the second only adds its place
  // after a rule. A parent the reader may not read is *Not available* - dashed, no link, no id -,
  // and an entry without a parent says *No parent* in the same quiet shape.
  import Icon from './Icon.svelte';
  import ProductTile from './ProductTile.svelte';
  import VisuallyHidden from './VisuallyHidden.svelte';
  import type { IconName } from './icons/index.ts';
  import { parentLink, type ParentVariant } from './levels.ts';

  interface Props {
    /** The parent's title, or the resolved *Not available* or *No parent*. */
    title: string;
    variant?: ParentVariant;
    /** The parent's type: its symbol and one of the ten label tokens. */
    icon?: IconName;
    colorToken?: string;
    /** Where the parent lives when that is another place - "Portfolio › Initiatives 2027". */
    place?: string;
    /** Where pressing it goes. Ignored unless the parent may be read. */
    href?: string;
    /** What a plain press does instead of following `href`. */
    onOpen?: () => void;
    /** Whether the parent is in the trash: its title struck, `trashedLabel` announced. */
    isTrashed?: boolean;
    trashedLabel?: string;
    /** Whether this place hides the parent's level: the eye struck, `hiddenLabel` announced. */
    isHidden?: boolean;
    hiddenLabel?: string;
  }

  const {
    title,
    variant = 'parent',
    icon,
    colorToken,
    place,
    href,
    onOpen,
    isTrashed = false,
    trashedLabel,
    isHidden = false,
    hiddenLabel,
  }: Props = $props();

  const link = $derived(parentLink(variant, href));
</script>

{#snippet face()}
  <span class="head">
    {#if variant === 'not-available'}
      <span class="glyph" aria-hidden="true"><Icon name="eye-off" size="sm" /></span>
    {:else if variant === 'parent' && icon}
      <ProductTile {icon} color={colorToken ?? 'slate'} size="sm" />
    {/if}
    <span class="title">{title}</span>
    {#if variant === 'parent' && isTrashed}
      <span class="glyph" aria-hidden="true"><Icon name="trash" size="sm" /></span>
      {#if trashedLabel}<VisuallyHidden>{trashedLabel}</VisuallyHidden>{/if}
    {/if}
    {#if variant === 'parent' && isHidden}
      <span class="glyph" aria-hidden="true"><Icon name="eye-off" size="sm" /></span>
      {#if hiddenLabel}<VisuallyHidden>{hiddenLabel}</VisuallyHidden>{/if}
    {/if}
  </span>
  {#if variant === 'parent' && place}
    <span class="place"><span class="glyph" aria-hidden="true"><Icon name="link" size="sm" /></span><span class="place-name">{place}</span></span>
  {/if}
{/snippet}

{#if link !== undefined}
  <a
    class="parent-chip"
    href={link}
    data-trashed={isTrashed ? '' : undefined}
    data-hidden={isHidden ? '' : undefined}
    onclick={(event) => {
      if (!onOpen || event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
      event.preventDefault();
      onOpen();
    }}>{@render face()}</a
  >
{:else}
  <span
    class="parent-chip"
    data-variant={variant}
    data-trashed={isTrashed ? '' : undefined}
    data-hidden={isHidden ? '' : undefined}>{@render face()}</span
  >
{/if}

<style>
  /* The scenes' chip: squared off like a label, the type's tile at its start. */
  .parent-chip {
    display: inline-flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0 calc(var(--sp-050) + var(--sp-025));
    max-inline-size: 100%;
    min-inline-size: 0;
    padding-block: var(--bw-hairline);
    padding-inline: var(--sp-025) var(--sp-100);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-sm);
    background: var(--bg-surface);
    color: var(--text-primary);
    font-size: var(--fs-075);
    line-height: var(--sp-250);
    text-decoration: none;
    vertical-align: middle;
  }

  a.parent-chip:hover { border-color: var(--border-strong); background: var(--bg-surface-hover); }
  a.parent-chip:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  /*
   * A narrow cell (a details rail, #s7) wraps the place onto a line of its own before either part
   * loses letters; a title longer than the whole cell loses its end.
   */
  .head {
    display: inline-flex;
    flex: 0 1 auto;
    align-items: center;
    gap: calc(var(--sp-050) + var(--sp-025));
    min-inline-size: 0;
    white-space: nowrap;
  }
  .title { min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; }
  .glyph { display: inline-flex; flex: none; color: var(--text-subtle); }
  .glyph :global(.icon) { inline-size: var(--fs-075); block-size: var(--fs-075); }

  /* The other place, after a rule, quieter than the title it belongs to. */
  .place {
    display: inline-flex;
    flex: 0 1 auto;
    align-items: center;
    gap: var(--sp-050);
    min-inline-size: 0;
    white-space: nowrap;
    padding-inline-start: calc(var(--sp-050) + var(--sp-025));
    border-inline-start: var(--bw-hairline) solid var(--border-subtle);
    color: var(--text-subtle);
  }
  .place-name { min-inline-size: 0; overflow: hidden; text-overflow: ellipsis; }

  /* Not available and no parent: dashed and quiet, nothing to press (rule 3: the edge says it). */
  .parent-chip[data-variant='not-available'],
  .parent-chip[data-variant='none'] {
    padding-inline-start: calc(var(--sp-050) + var(--sp-025));
    border-style: dashed;
    border-color: var(--border-strong);
    background: transparent;
    color: var(--text-subtle);
  }

  .parent-chip[data-trashed] .title { color: var(--text-subtle); text-decoration: line-through; }
  .parent-chip[data-hidden] { border-style: dashed; }
</style>
