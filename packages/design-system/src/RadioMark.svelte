<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The picture of a radio, and nothing else: `CheckMark`'s round sibling. `Radio` and `RadioItem`
  // draw it beside their native input, so every radio in the product has one size, one ring and
  // one dot (design-system.md §4, wave 1). Pointer and keyboard states are the control's: the input
  // just before it, or the row around it, carries `data-check-host`.

  import Spinner from './Spinner.svelte';

  interface Props {
    checked?: boolean;
    /** `md` as tall as a Switch's track and a Checkbox's box, `sm` as a small box. */
    density?: 'sm' | 'md';
    /** Working: a spinner in place of the dot, the ring keeping its size. */
    isBusy?: boolean;
    /** Cannot be chosen now; the control says why. */
    isUnavailable?: boolean;
  }

  const { checked = false, density = 'md', isBusy = false, isUnavailable = false }: Props = $props();
</script>

<span
  class="radio-mark"
  data-size={density}
  data-on={checked && !isBusy ? '' : undefined}
  data-unavailable={isUnavailable ? '' : undefined}
  aria-hidden="true"
>{#if isBusy}<Spinner size="sm" />{/if}</span>

<style>
  /* Border-box, so the side is the whole ring and matches `CheckMark`'s box beside it. */
  .radio-mark {
    /* How far the chosen dot stands inside the ring: about half the ring's side is dot. */
    --fill: calc(var(--sp-050) - var(--bw-hairline));
    box-sizing: border-box;
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    inline-size: var(--layout-switch-height);
    block-size: var(--layout-switch-height);
    border: var(--bw-thick) solid var(--border-default);
    border-radius: var(--r-full);
    background: var(--bg-surface);
    color: var(--text-secondary);
    transition:
      box-shadow var(--motion-state-duration) var(--motion-state-easing),
      border-color var(--motion-state-duration) var(--motion-state-easing);
  }

  .radio-mark[data-size='sm'] {
    --fill: var(--sp-025);
    inline-size: var(--sp-200);
    block-size: var(--sp-200);
  }

  /* The filled centre is an inset ring rather than a child element, so there is nothing to
     mis-centre when the ring grows with the type scale. */
  .radio-mark[data-on] {
    border-color: var(--accent-primary);
    box-shadow: inset 0 0 0 var(--fill) var(--accent-primary);
  }

  :global([data-check-host]:hover:not([aria-disabled='true'], :disabled)) + .radio-mark:not([data-on]),
  :global([data-check-host]:hover:not([aria-disabled='true'], :disabled)) .radio-mark:not([data-on]) { border-color: var(--accent-primary); }

  /* Rule 5, as a field's: the ring's own border takes the focus colour, no ring a gap outside it;
     chosen, a ring of the surface parts the border from the dot, and the dot keeps its whole
     width inside it. The transparent outline draws nothing until forced colours paint it. */
  :global([data-check-host]:focus-visible) + .radio-mark,
  :global([data-check-host]:focus-visible) .radio-mark {
    outline: var(--bw-ring) solid transparent;
    border-color: var(--focus-ring);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring);
  }

  :global([data-check-host]:focus-visible) + .radio-mark[data-on],
  :global([data-check-host]:focus-visible) .radio-mark[data-on] {
    box-shadow: inset 0 0 0 var(--bw-thick) var(--bg-surface), inset 0 0 0 calc(var(--bw-thick) + var(--fill)) var(--accent-primary);
  }

  .radio-mark[data-unavailable] { background: var(--bg-surface-sunken); border-color: var(--border-subtle); }
  .radio-mark[data-unavailable][data-on] { box-shadow: inset 0 0 0 var(--fill) var(--border-default); border-color: var(--border-default); }

  /* Forced colours drop every shadow, so a chosen ring would look as an empty one: the mark keeps
     its own system colours, the dot in the highlight, and draws focus as a ring outside it. */
  @media (forced-colors: active) {
    .radio-mark { forced-color-adjust: none; border-color: CanvasText; background: Canvas; }
    .radio-mark[data-on] { border-color: Highlight; box-shadow: inset 0 0 0 calc(var(--bw-thick) + var(--fill)) Highlight; }
    .radio-mark[data-unavailable] { border-color: GrayText; }
    .radio-mark[data-unavailable][data-on] { box-shadow: inset 0 0 0 calc(var(--bw-thick) + var(--fill)) GrayText; }

    :global([data-check-host]:focus-visible) + .radio-mark,
    :global([data-check-host]:focus-visible) .radio-mark {
      outline: var(--bw-ring) solid Highlight;
      outline-offset: var(--bw-hairline);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .radio-mark { transition-duration: var(--dur-instant); }
  }

  :global([data-motion='reduced']) .radio-mark { transition-duration: var(--dur-instant); }
</style>
