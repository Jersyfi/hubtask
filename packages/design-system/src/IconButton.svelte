<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A button whose label is not painted.
  //
  // `label` is required and is not decoration: a control with no visible text has no accessible
  // name unless something gives it one, and `VisuallyHidden` is in wave 0 for exactly this. It is
  // also the native tooltip while the button works, so the two cannot say different things. While it
  // is unavailable the bubble says why instead, and the native one is withdrawn: two tooltips at
  // once would cover each other.

  import type { HTMLButtonAttributes } from 'svelte/elements';

  import Reason from './_Reason.svelte';
  import Icon from './Icon.svelte';
  import Spinner from './Spinner.svelte';
  import VisuallyHidden from './VisuallyHidden.svelte';
  import type { IconName } from './icons/index.ts';
  import type { Busyable, ButtonTone, ControlSize, Disableable } from './control.ts';
  import { guard, sharedReason } from './reason.ts';

  interface Props extends Omit<HTMLButtonAttributes, 'disabled'>, Disableable, Busyable {
    icon: IconName;
    /** What the control does, in words. Required: an icon is not an accessible name. */
    label: string;
    tone?: ButtonTone;
    size?: ControlSize;
    /**
     * A count worth seeing before pressing it, drawn as a mark at the glyph's end corner (a
     * board's open comments). It is not read out: the label says it.
     */
    count?: number;
    /**
     * Where it leads: drawn as a link with the same face - a product's settings behind a gear. A
     * place to go is a link, so it can be opened in a new tab and a screen reader announces it as one.
     */
    href?: string;
  }

  const {
    icon,
    label,
    tone = 'subtle',
    size = 'md',
    isBusy = false,
    disabledReason,
    type = 'button',
    count,
    href,
    class: extra, ...rest
  }: Props = $props();

  const unavailable = $derived(disabledReason !== undefined);
  // Svelte's own id, not a random one: unique per instance and the same on every render, so a
  // prerendered page is identical between builds and a hydrated one matches its markup.
  const instanceId = $props.id();
  // Inside a composite that states this same reason once, the button points at that one and
  // draws no bubble of its own, so it refuses itself: no bubble's guard stands over it (reason.ts).
  const shared = sharedReason();
  const groupReasonId = $derived(shared(disabledReason));
  const reasonId = $derived(unavailable ? (groupReasonId ?? `reason-${instanceId}`) : undefined);
  let button = $state<HTMLElement | null>(null);
  $effect(() => {
    if (!unavailable || !groupReasonId) return;
    return guard([button], () => {});
  });
</script>

<!-- A button, or a link where it leads somewhere: both are interactive, the linter only cannot
     tell from the tag. -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<svelte:element
  this={href ? 'a' : 'button'}
  type={href ? undefined : type}
  {href}
  class={['icon-button', extra]}
  data-tone={tone}
  data-size={size}
  aria-disabled={unavailable ? 'true' : undefined}
  aria-busy={isBusy ? 'true' : undefined}
  aria-describedby={reasonId}
  title={unavailable ? undefined : label}
  bind:this={button}
  {...rest}
>
  {#if isBusy}
    <Spinner {size} />
  {:else}
    <Icon name={icon} size={size === 'sm' ? 'sm' : 'md'} />
  {/if}
  {#if count}<span class="count" aria-hidden="true">{count}</span>{/if}
  <VisuallyHidden>{label}</VisuallyHidden>
</svelte:element>
{#if unavailable && reasonId && !groupReasonId}
  <Reason id={reasonId} text={disabledReason ?? ''} control={button} />
{/if}

<style>
  .icon-button {
    position: relative;
    /* A button's own sizing, which a link does not have: the square includes its edge. */
    box-sizing: border-box;
    display: inline-flex;
    /* Never squeezed by a crowded row: its size is its target (§7). */
    flex: none;
    align-items: center;
    justify-content: center;
    border: var(--bw-hairline) solid transparent;
    border-radius: var(--r-md);
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    text-decoration: none;
    cursor: pointer;
    transition:
      transform var(--motion-state-duration) var(--motion-state-easing),
      opacity var(--motion-state-duration) var(--motion-state-easing);
  }

  /* Square, and big enough to hit. The target is the control, not the glyph. */
  .icon-button[data-size='md'] {
    width: var(--density-control-md-min);
    height: var(--density-control-md-min);
  }

  .icon-button[data-size='sm'] {
    width: var(--density-control-sm-min);
    height: var(--density-control-sm-min);
  }

  .icon-button:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  .icon-button:hover:not([aria-disabled='true']) { background: var(--bg-surface-hover); color: var(--text-primary); }
  .icon-button:active:not([aria-disabled='true']) { background: var(--bg-surface-pressed); transform: scale(0.94); }

  .icon-button[data-tone='primary'] { background: var(--accent-primary); color: var(--text-inverse); }
  .icon-button[data-tone='primary']:hover:not([aria-disabled='true']) { background: var(--accent-primary-hover); color: var(--text-inverse); }

  .icon-button[data-tone='secondary'] {
    background: var(--bg-surface);
    border-color: var(--border-default);
    color: var(--text-primary);
  }

  .icon-button[data-tone='danger'] { color: var(--text-danger); }

  /* The one selected look of a toggle - a board's chosen tool, a pressed format - whatever its
     tone: the chips' subtle tint with the accent's edge, never the primary's fill, which means
     "the next step" (WB-2). The edge keeps it apart without the tint (rule 3). */
  .icon-button[aria-pressed='true'] {
    border-color: var(--accent-primary);
    background: var(--accent-primary-subtle);
    color: var(--text-brand);
  }
  .icon-button[aria-pressed='true']:hover:not([aria-disabled='true']) { background: var(--accent-primary-subtle); color: var(--text-brand); }

  .count {
    position: absolute;
    inset-block-start: calc(-1 * var(--sp-050));
    inset-inline-end: calc(-1 * var(--sp-050));
    box-sizing: border-box;
    min-inline-size: var(--sp-200);
    block-size: var(--sp-200);
    padding-inline: var(--sp-050);
    border-radius: var(--r-full);
    background: var(--accent-primary);
    color: var(--text-inverse);
    font-size: var(--fs-050);
    font-weight: var(--fw-bold);
    line-height: var(--sp-200);
    text-align: center;
  }

  .icon-button[aria-disabled='true'] {
    background: var(--bg-surface-sunken);
    border-color: var(--border-subtle);
    color: var(--text-subtle);
    cursor: not-allowed;
  }

  @media (prefers-reduced-motion: reduce) {
    .icon-button { transition-duration: var(--dur-instant); }
    .icon-button:active:not([aria-disabled='true']) { transform: none; }
  }

  :global([data-motion='reduced']) .icon-button { transition-duration: var(--dur-instant); }
  :global([data-motion='reduced']) .icon-button:active:not([aria-disabled='true']) { transform: none; }
</style>
