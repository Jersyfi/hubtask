<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The head of a group whose key is a parent: a board's lane, a list's group (design-system.md
  // §4, wave 3; scenes #s5, #s6, #s6c, #s6d).
  //
  // The parent is the head: its type's tile, its title - a link that opens it -, its status and how
  // far it is. *Without <level>* and *Not available* are groups too, drawn quieter and opening
  // nothing. The twist folds the group; what a folded group keeps is the caller's.
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';
  import IconButton from './IconButton.svelte';
  import ProductTile from './ProductTile.svelte';
  import ProgressBar from './ProgressBar.svelte';
  import type { IconName } from './icons/index.ts';
  import { progressOf, type ParentVariant } from './levels.ts';

  interface Props {
    /** The parent's title, or the resolved *Without Epic* or *Not available*. */
    title: string;
    variant?: ParentVariant;
    /** The parent's type: its symbol and one of the ten label tokens. */
    icon?: IconName;
    colorToken?: string;
    /** Where the title leads; only a parent's title is a link. */
    href?: string;
    onOpen?: () => void;
    /** The children done and in all, as the server counted them for this reader. */
    done?: number;
    total?: number;
    /** The count in words - "5 of 8" - shown beside the bar and its accessible name. */
    progressLabel?: string;
    /** Whether the group's rows are shown. With `toggleLabel` the head draws its twist. */
    isExpanded?: boolean;
    toggleLabel?: string;
    onToggle?: () => void;
    /** The parent's status, as a round `StateLozenge` (`shape="round"`). */
    status?: Snippet;
    /** What the group sums: "4 sub-tasks", points, dates. */
    summary?: Snippet;
  }

  const {
    title,
    variant = 'parent',
    icon,
    colorToken,
    href,
    onOpen,
    done,
    total,
    progressLabel,
    isExpanded = true,
    toggleLabel,
    onToggle,
    status,
    summary,
  }: Props = $props();

  const progress = $derived(done !== undefined && total !== undefined ? progressOf(done, total) : undefined);
</script>

<div class="group-head" data-variant={variant}>
  {#if toggleLabel}
    <IconButton
      icon={isExpanded ? 'chevron-down' : 'chevron-right'}
      label={toggleLabel}
      size="sm"
      aria-expanded={isExpanded}
      onclick={() => onToggle?.()}
    />
  {/if}
  {#if variant === 'parent' && icon}
    <ProductTile {icon} color={colorToken ?? 'slate'} size="md" />
  {:else if variant === 'not-available'}
    <span class="glyph" aria-hidden="true"><Icon name="eye-off" size="sm" /></span>
  {/if}
  {#if variant === 'parent' && href !== undefined}
    <a
      class="title"
      {href}
      onclick={(event) => {
        if (!onOpen || event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
        event.preventDefault();
        onOpen();
      }}>{title}</a
    >
  {:else}
    <span class="title">{title}</span>
  {/if}
  <span class="meta">
  {#if variant === 'parent' && status}{@render status()}{/if}
  <span class="sum">
    {#if progress && progressLabel}
      <span class="meter" data-done={progress.isDone ? '' : undefined}><ProgressBar label={progressLabel} value={progress.percent} size="sm" /></span>
      <span class="count" aria-hidden="true">{progressLabel}</span>
    {/if}
    {#if summary}{@render summary()}{/if}
  </span>
  </span>
</div>

<style>
  /* The scenes' head: a tinted band as tall as a control, the title strong, the figures quiet at
     its end. */
  .group-head {
    display: flex;
    align-items: center;
    gap: var(--sp-150);
    min-block-size: var(--sp-500);
    padding-inline: var(--sp-150);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
    background: var(--bg-surface-hover);
    color: var(--text-primary);
    font-size: var(--fs-090);
    font-weight: var(--fw-semibold);
  }

  .title {
    min-inline-size: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: inherit;
    text-decoration: none;
    border-radius: var(--r-xs);
  }
  a.title:hover { text-decoration: underline; }
  a.title:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  /* Without a parent, or one the reader may not read: the title quiet, nothing to open. */
  .group-head[data-variant='none'] .title,
  .group-head[data-variant='not-available'] .title { color: var(--text-secondary); }
  .glyph { display: inline-flex; flex: none; color: var(--text-subtle); }

  .sum {
    display: flex;
    align-items: center;
    gap: var(--sp-150);
    margin-inline-start: auto;
    color: var(--text-secondary);
    font-size: var(--fs-075);
    font-weight: var(--fw-regular);
    white-space: nowrap;
  }

  /* The bar's own track and fill, a little stronger than the system's small bar, and the success
     accent once every child is done - the count beside it says the same in words (rule 3). */
  .meter { display: inline-flex; flex: none; inline-size: var(--layout-level-bar); }
  .meter :global(.progress) { flex: 1 1 auto; }
  .meter :global(.bar) { block-size: calc(var(--sp-050) + var(--sp-025)); background: var(--bg-recess); }
  .meter :global(progress.bar::-webkit-progress-bar) { background: var(--bg-recess); }
  .meter[data-done] :global(.bar::-webkit-progress-value) { background: var(--status-success-accent); }
  .meter[data-done] :global(.bar::-moz-progress-bar) { background: var(--status-success-accent); }

  .count {
    color: var(--text-subtle);
    font-family: var(--font-mono);
    font-size: var(--fs-050);
    font-weight: var(--fw-medium);
    font-variant-numeric: tabular-nums;
  }

  /* The status and the figures follow the title on a wide head ... */
  .meta { display: contents; }

  /* ... and on a phone take a second line under it, so the title keeps the first. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .group-head { flex-wrap: wrap; row-gap: var(--sp-050); padding-block: var(--sp-100); }
    .title { flex: 1 1 0; }
    .meta { display: flex; flex-basis: 100%; flex-wrap: wrap; align-items: center; gap: var(--sp-050) var(--sp-150); min-inline-size: 0; }
    .sum { flex-wrap: wrap; row-gap: var(--sp-050); margin-inline-start: 0; }
  }
</style>
