<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // On, off, or partly - the third state a parent row has when some of its children are done.
  //
  // The native input carries the state and the keyboard; the box beside it is what is painted,
  // because a styled `appearance: none` checkbox loses the platform's own indeterminate rendering
  // and its high-contrast-mode outline. The input is not hidden with `display: none`, which would
  // take it out of the accessibility tree - it is transparent and on top, so the pointer target is
  // the control itself.

  import { onMount } from 'svelte';
  import type { Attachment } from 'svelte/attachments';
  import type { HTMLInputAttributes } from 'svelte/elements';

  import HelpTip from './HelpTip.svelte';
  import Icon from './Icon.svelte';
  import Reason from './_Reason.svelte';
  import Spinner from './Spinner.svelte';
  import VisuallyHidden from './VisuallyHidden.svelte';
  import type { Busyable, Disableable } from './control.ts';
  import { guard, sharedReason } from './reason.ts';

  interface Props extends Omit<HTMLInputAttributes, 'disabled' | 'type' | 'checked'>, Disableable, Busyable {
    label: string;
    /** What it is doing while busy, said to a reader: the present participle (voice-and-tone.md §2.4). */
    busyLabel?: string;
    /** Standing help under the label: what ticking it does. */
    hint?: string;
    /** More about it on demand, behind an ⓘ beside the label (`HelpTip`): the why or an example, never what ticking it does. */
    more?: string;
    /**
     * What is wrong now - a box the form needs ticked and that is not. Said under the label, the
     * box `aria-invalid`, so a form finds the first thing to fix (design-system.md §4, case 3).
     */
    error?: string;
    /** Some but not all: `aria-checked="mixed"`, and the box shows a bar rather than a tick. */
    isIndeterminate?: boolean;
    /**
     * Announced but not drawn, for a checkbox whose meaning the row around it already carries.
     *
     * A completion box in a list of entries is the case: the title beside it is what the reader
     * sees, and a second "Completed" printed against every row would be noise on screen and
     * nothing in the accessibility tree. Hidden, **never** absent — a checkbox with no accessible
     * name is a control a screen reader announces as "checkbox" and nothing else.
     */
    isLabelHidden?: boolean;
    /** `sm` for a quiet option at a form's foot - *Keep capturing* - the box centred on the smaller line. */
    density?: 'sm' | 'md';
    checked?: boolean;
  }

  let {
    label,
    hint,
    more,
    error,
    disabledReason,
    isIndeterminate = false,
    isLabelHidden = false,
    density = 'md',
    isBusy = false,
    busyLabel,
    checked = $bindable(false),
    class: extra, ...rest
  }: Props = $props();

  // Svelte's own id, not a random one: unique per instance and the same on every render, so a
  // prerendered page is identical between builds and a hydrated one matches its markup.
  const instanceId = $props.id();
  const uid = `checkbox-${instanceId}`;
  const hintId = $derived(hint ? `${uid}-hint` : undefined);
  const errorId = $derived(error ? `${uid}-error` : undefined);

  // Unavailable, it stays focusable and says why in a bubble at the box: `aria-disabled` rather
  // than the native attribute, and the guard (reason.ts) refuses the click - on the box and on the
  // label that forwards one to it - and `Space`. Busy, it shows progress inside the box and is
  // refused the same way, without a reason: it is not unavailable, it is working.
  const unavailable = $derived(disabledReason !== undefined);
  const shared = sharedReason();
  const groupReasonId = $derived(shared(disabledReason));
  const ownReasonId = `${uid}-reason`;
  const reasonId = $derived(disabledReason === undefined ? undefined : (groupReasonId ?? ownReasonId));
  const busyId = $derived(isBusy && busyLabel ? `${uid}-busy` : undefined);
  const describedBy = $derived([errorId, reasonId, busyId, hintId].filter(Boolean).join(' ') || undefined);
  let native = $state<HTMLInputElement | null>(null);
  let labelElement = $state<HTMLLabelElement | null>(null);

  $effect(() => {
    if (!isBusy || unavailable) return;
    return guard([native, labelElement], () => {});
  });

  // Off for a reason a group states once - a composite's mark, or a notice the caller drew over a
  // whole area - the box draws no bubble of its own, but it is still refused here: an area's notice
  // has no guard of its own, and a box that flipped while it said it was unavailable would be the
  // one lie this rule exists to prevent. Under a composite's mark the mark's guard runs first.
  $effect(() => {
    if (!unavailable || !groupReasonId) return;
    return guard([native, labelElement], () => {});
  });

  // The tick springs in when it appears by a change, never on a box drawn checked - a page load, a
  // view switched, a row drawn again. Read when a mark is made, so no state re-renders the box.
  let hasMounted = false;
  onMount(() => {
    hasMounted = true;
  });
  const tickIn: Attachment<HTMLElement> = (node) => {
    if (hasMounted) node.dataset['new'] = '';
  };
</script>

<div class="checkbox">
  <div class="row" data-size={density}>
    <span class="control">
      <input
        id={uid}
        type="checkbox"
        class={['native', extra]}
        bind:checked
        indeterminate={isIndeterminate}
        aria-disabled={unavailable ? 'true' : undefined}
        aria-busy={isBusy ? 'true' : undefined}
        aria-invalid={error ? 'true' : undefined}
        aria-describedby={describedBy}
        bind:this={native}
        {...rest}
      />
      <span class="box" aria-hidden="true">
        {#if isBusy}
          <Spinner size="sm" />
        {:else if isIndeterminate}
          <span class="mark" {@attach tickIn}><Icon name="minus" size="sm" /></span>
        {:else if checked}
          <span class="mark" {@attach tickIn}><Icon name="check" size="sm" /></span>
        {/if}
      </span>
      {#if busyId}
        <!-- Inside the box's own span, which is positioned: a hidden sentence there is no flex
             item of the column and adds no gap. -->
        <span id={busyId}><VisuallyHidden>{busyLabel}</VisuallyHidden></span>
      {/if}
    </span>
    <label class="label" class:is-hidden={isLabelHidden} for={uid} bind:this={labelElement}>{label}</label>
    <!-- Beside the label, not in it: inside, its name would join the box's and a press on it would tick the box. -->
    {#if more && !isLabelHidden}<HelpTip subject={label} text={more} />{/if}
  </div>
  {#if disabledReason !== undefined && !groupReasonId}
    <Reason id={ownReasonId} text={disabledReason} control={native} forwarders={[labelElement]} />
  {/if}
  {#if error}
    <p id={errorId} class="message error">{error}</p>
  {/if}
  {#if hint}
    <p id={hintId} class="message">{hint}</p>
  {/if}
</div>

<style>
  .checkbox { display: flex; flex-direction: column; gap: var(--sp-050); }

  /* The label's size on the row, so `1lh` below is the label's line. */
  .row { display: flex; align-items: start; gap: var(--sp-100); font-size: var(--fs-100); }
  .row[data-size='sm'] { font-size: var(--fs-075); }

  /* Announced but not drawn. Never `display: none`, which would take the name out of the
     accessibility tree along with the text — and a checkbox with no name is a control a screen
     reader can only call "checkbox". */
  .label.is-hidden {
    position: absolute;
    inline-size: var(--sp-025);
    block-size: var(--sp-025);
    margin: calc(var(--sp-025) * -1);
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  /* The box's side per size: md the field's companion, sm a quiet option at a form's foot. */
  .checkbox { --box: var(--sp-250); }
  .checkbox:has(> .row[data-size='sm']) { --box: var(--sp-200); }

  .control {
    position: relative;
    display: inline-flex;
    flex: none;
    /* Centred on the first line of the label rather than on the block, so a label that wraps
       does not drag the box down with it - and a label of one line stands centred beside it. */
    margin-block-start: calc((1lh - var(--box)) / 2);
  }

  /* On top and transparent, never `display: none`: the input is what the keyboard and the
     accessibility tree see, and hiding it would remove both. */
  .native {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    margin: 0;
    opacity: 0;
    cursor: pointer;
  }

  .native[aria-disabled='true'] { cursor: not-allowed; }

  /* The input above is the control; this is a picture of it, and a picture never takes the click
     (the failure is worked through in Switch.svelte, where a moved knob did). */
  .box {
    pointer-events: none;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: var(--box);
    height: var(--box);
    /* The default border, not the strong one: an empty box is an offer, not a wall. */
    border: var(--bw-thick) solid var(--border-default);
    border-radius: var(--r-sm);
    background: var(--bg-surface);
    color: var(--text-inverse);
    transition:
      background-color var(--motion-state-duration) var(--motion-state-easing),
      border-color var(--motion-state-duration) var(--motion-state-easing);
  }

  .row[data-size='sm'] .box { border-radius: var(--r-xs); }

  /* The tick springs in when a change makes it; transform and opacity only (rule 6). */
  .mark { display: inline-flex; }
  .mark[data-new] { animation: tick-in var(--motion-emphasis-duration) var(--motion-emphasis-easing); }

  @keyframes tick-in {
    from { opacity: 0; transform: scale(0.5); }
    to { opacity: 1; transform: scale(1); }
  }

  .native:checked + .box,
  .native:indeterminate + .box {
    background: var(--accent-primary);
    border-color: var(--accent-primary);
  }

  /* Rule 5, as a field's: the box's own border takes the focus colour and doubles inward - no
     ring a gap outside it. On the painted box, because the input it belongs to is invisible. The
     transparent outline draws nothing - until forced colours paint it, where border and shadow
     no longer tell focus apart. */
  .native:focus-visible + .box {
    outline: var(--bw-ring) solid transparent;
    border-color: var(--focus-ring);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring);
  }

  /* A ticked box's border is already the accent, which the focus colour hardly changes: a ring of
     the surface inside the fill is the signal. */
  .native:focus-visible:checked + .box,
  .native:focus-visible:indeterminate + .box {
    box-shadow: inset 0 0 0 var(--bw-thick) var(--bg-surface);
  }

  .native:hover:not([aria-disabled='true']) + .box { border-color: var(--accent-primary); }

  .native[aria-disabled='true'] + .box {
    background: var(--bg-surface-sunken);
    border-color: var(--border-subtle);
    color: var(--text-subtle);
  }

  .native[aria-disabled='true']:checked + .box,
  .native[aria-disabled='true']:indeterminate + .box { background: var(--border-default); border-color: var(--border-default); }

  .label {
    color: var(--text-primary);
    font-size: var(--fs-100);
    text-align: start;
    cursor: pointer;
    overflow-wrap: anywhere;
  }

  /* `:has` on the row rather than a sibling combinator: the label is not a sibling of the input,
     it is a sibling of the span the input sits in. */
  .row:has(.native[aria-disabled='true']) .label { color: var(--text-subtle); cursor: not-allowed; }

  .message {
    max-width: 60ch;
    margin: 0;
    /* Under the label, not under the box: the text is what it explains. */
    margin-inline-start: calc(var(--box) + var(--sp-100));
    color: var(--text-subtle);
    font-size: var(--fs-075);
    text-align: start;
  }

  .message.error { color: var(--text-danger); }

  .native[aria-invalid='true'] + .box { border-color: var(--status-danger-border); background: var(--status-danger-surface); }

  /* A thumb's target (§7): the row is a target tall and the transparent input spans it, reaching
     past the painted box sideways only. It never reaches over a row above or below - a tap there
     would tick the neighbour (SC 2.5.8); a caller with no room beside the box gives it some. */
  @media (pointer: coarse) {
    .row { min-block-size: var(--layout-target); align-items: center; }
    .control { align-self: stretch; align-items: center; margin-block-start: 0; }
    .native { inset: 0 calc((var(--box) - var(--layout-target)) / 2); width: auto; height: auto; }
  }

  @media (prefers-reduced-motion: reduce) {
    .box { transition-duration: var(--dur-instant); }
    .mark[data-new] { animation: none; }
  }

  :global([data-motion='reduced']) .box { transition-duration: var(--dur-instant); }
  :global([data-motion='reduced']) .mark[data-new] { animation: none; }
</style>
