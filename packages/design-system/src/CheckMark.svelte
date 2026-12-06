<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The picture of a tick box, and nothing else: no input, no name, no click. `Checkbox` draws it
  // beside its native input; a listbox's or a menu's checkable row draws it inside itself, where
  // the row is the control. One picture, so every box in the product has one size, one border,
  // one fill and one tick (design-system.md §4, wave 1).
  //
  // Pointer and keyboard states are the control's, not the picture's (§5): the control carries
  // `data-check-host`, and the box answers its hover and its focus - as the input just before it,
  // or as the row around it.

  import { onMount } from 'svelte';
  import type { Attachment } from 'svelte/attachments';

  import Icon from './Icon.svelte';
  import Spinner from './Spinner.svelte';

  interface Props {
    checked?: boolean;
    /** Some but not all: a bar rather than a tick, filled as a ticked box is. */
    isIndeterminate?: boolean;
    /** `md` as tall as a Switch's track, `sm` a quiet option's at a form's foot or in a dense row. */
    density?: 'sm' | 'md';
    /** Working: a spinner in place of the tick, the box keeping its size. */
    isBusy?: boolean;
    /** The value is wrong now; the control says why. */
    isInvalid?: boolean;
    /** Cannot change now; the control says why. */
    isUnavailable?: boolean;
  }

  const {
    checked = false,
    isIndeterminate = false,
    density = 'md',
    isBusy = false,
    isInvalid = false,
    isUnavailable = false,
  }: Props = $props();

  // The tick springs in when it appears by a change, never on a box drawn ticked - a page load, a
  // view switched, a row drawn again. Read when a mark is made, so no state re-renders the box.
  let hasMounted = false;
  onMount(() => {
    hasMounted = true;
  });
  const tickIn: Attachment<HTMLElement> = (node) => {
    if (hasMounted) node.dataset['new'] = '';
  };
</script>

<span
  class="check-mark"
  data-size={density}
  data-on={checked || isIndeterminate ? '' : undefined}
  data-invalid={isInvalid ? '' : undefined}
  data-unavailable={isUnavailable ? '' : undefined}
  aria-hidden="true"
>
  {#if isBusy}
    <Spinner size="sm" />
  {:else if isIndeterminate}
    <span class="tick" {@attach tickIn}><Icon name="minus" size="sm" /></span>
  {:else if checked}
    <span class="tick" {@attach tickIn}><Icon name="check" size="sm" /></span>
  {/if}
</span>

<style>
  /* Border-box, so the side is the whole box: `md` is the Switch's track height, the two
     standing level in a row; `sm` the space step under it. */
  .check-mark {
    box-sizing: border-box;
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    inline-size: var(--layout-switch-height);
    block-size: var(--layout-switch-height);
    /* The default border, not the strong one: an empty box is an offer, not a wall. */
    border: var(--bw-thick) solid var(--border-default);
    border-radius: var(--r-sm);
    background: var(--bg-surface);
    color: var(--text-inverse);
    transition:
      background-color var(--motion-state-duration) var(--motion-state-easing),
      border-color var(--motion-state-duration) var(--motion-state-easing);
  }

  .check-mark[data-size='sm'] {
    inline-size: var(--sp-200);
    block-size: var(--sp-200);
    border-radius: var(--r-xs);
  }

  /* The small box's inside is narrower than an icon's small size: the tick follows the box. */
  .check-mark[data-size='sm'] .tick :global(.icon) { inline-size: var(--fs-075); block-size: var(--fs-075); }

  .check-mark[data-on] { background: var(--accent-primary); border-color: var(--accent-primary); }

  /* The tick springs in when a change makes it; transform and opacity only (rule 6). */
  .tick { display: inline-flex; }
  .tick:global([data-new]) { animation: tick-in var(--motion-emphasis-duration) var(--motion-emphasis-easing); }

  @keyframes tick-in {
    from { opacity: 0; transform: scale(0.5); }
    to { opacity: 1; transform: scale(1); }
  }

  /* The control's hover, as the input before the box or the row around it. */
  :global([data-check-host]:hover:not([aria-disabled='true'])) + .check-mark:not([data-on], [data-invalid]),
  :global([data-check-host]:hover:not([aria-disabled='true'])) .check-mark:not([data-on], [data-invalid]) { border-color: var(--accent-primary); }

  /* Rule 5, as a field's: the box's own border takes the focus colour and doubles inward - no ring
     a gap outside it. The transparent outline draws nothing until forced colours paint it. A ticked
     box's border is already the accent: a ring of the surface inside the fill is the signal. */
  :global([data-check-host]:focus-visible) + .check-mark,
  :global([data-check-host]:focus-visible) .check-mark {
    outline: var(--bw-ring) solid transparent;
    border-color: var(--focus-ring);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring);
  }

  :global([data-check-host]:focus-visible) + .check-mark[data-on],
  :global([data-check-host]:focus-visible) .check-mark[data-on] {
    box-shadow: inset 0 0 0 var(--bw-thick) var(--bg-surface);
  }

  .check-mark[data-invalid] { border-color: var(--status-danger-border); background: var(--status-danger-surface); }

  .check-mark[data-unavailable] {
    background: var(--bg-surface-sunken);
    border-color: var(--border-subtle);
    color: var(--text-subtle);
  }

  .check-mark[data-unavailable][data-on] { background: var(--border-default); border-color: var(--border-default); }

  @media (prefers-reduced-motion: reduce) {
    .check-mark { transition-duration: var(--dur-instant); }
    .tick:global([data-new]) { animation: none; }
  }

  :global([data-motion='reduced']) .check-mark { transition-duration: var(--dur-instant); }
  :global([data-motion='reduced']) .tick:global([data-new]) { animation: none; }
</style>
