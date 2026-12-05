<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A setting that takes effect at once.
  //
  // Not a checkbox with a different skin. A checkbox is a value in a form that is submitted; a
  // switch is a setting that applies the moment it moves, and that difference is the whole reason
  // both exist. It is `role="switch"` on a real checkbox input, so the keyboard and the
  // accessibility tree are the platform's and only the announcement changes.
  //
  // Rule 3: colour never stands alone. The knob moves, which is the state a person reads without
  // seeing a colour at all.

  import type { HTMLInputAttributes } from 'svelte/elements';

  import Reason from './_Reason.svelte';
  import Spinner from './Spinner.svelte';
  import VisuallyHidden from './VisuallyHidden.svelte';
  import type { Busyable, Disableable } from './control.ts';
  import { guard, sharedReason } from './reason.ts';

  interface Props extends Omit<HTMLInputAttributes, 'disabled' | 'type' | 'checked'>, Disableable, Busyable {
    label: string;
    /** Announced but not drawn, where the name is beside it already - a `SettingRow`. */
    isLabelHidden?: boolean;
    /** What it is doing while busy, said to a reader: the present participle (voice-and-tone.md §2.4). */
    busyLabel?: string;
    hint?: string;
    checked?: boolean;
    /** The box after the label and its hint, as a settings panel draws it (scene #s3); else before. */
    isControlAtEnd?: boolean;
  }

  let { label, isLabelHidden = false, hint, disabledReason, isBusy = false, busyLabel, checked = $bindable(false), isControlAtEnd = false, class: extra, ...rest }: Props = $props();

  // Svelte's own id, not a random one: unique per instance and the same on every render, so a
  // prerendered page is identical between builds and a hydrated one matches its markup.
  const instanceId = $props.id();
  const uid = `switch-${instanceId}`;
  const hintId = $derived(hint ? `${uid}-hint` : undefined);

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
  const describedBy = $derived([reasonId, busyId, hintId].filter(Boolean).join(' ') || undefined);
  let native = $state<HTMLInputElement | null>(null);
  let labelElement = $state<HTMLLabelElement | null>(null);

  $effect(() => {
    if (!isBusy || unavailable) return;
    return guard([native, labelElement], () => {});
  });

  // Off for a reason its composite states once (an option's row, a ladder) it draws no bubble, so
  // nothing else guards it: refused here, or it would flip while its row says it cannot (reason.ts).
  $effect(() => {
    if (!unavailable || !groupReasonId) return;
    return guard([native, labelElement], () => {});
  });
</script>

<div class="switch" class:at-end={isControlAtEnd}>
  <div class="row">
    <span class="control">
      <input
        id={uid}
        type="checkbox"
        role="switch"
        class={['native', extra]}
        bind:checked
        aria-disabled={unavailable ? 'true' : undefined}
        aria-busy={isBusy ? 'true' : undefined}
        aria-describedby={describedBy}
        bind:this={native}
        {...rest}
      />
      <span class="track" aria-hidden="true">
        <span class="knob">{#if isBusy}<Spinner size="sm" />{/if}</span>
      </span>
      {#if busyId}
        <!-- Inside the box's own span, which is positioned: a hidden sentence there is no flex
             item of the column and adds no gap. -->
        <span id={busyId}><VisuallyHidden>{busyLabel}</VisuallyHidden></span>
      {/if}
    </span>
    <label class="label" class:is-hidden={isLabelHidden} for={uid} bind:this={labelElement}>{label}</label>
  </div>
  {#if disabledReason !== undefined && !groupReasonId}
    <Reason id={ownReasonId} text={disabledReason} control={native} forwarders={[labelElement]} />
  {/if}
  {#if hint}
    <p id={hintId} class="message">{hint}</p>
  {/if}
</div>

<style>
  /* Announced but not drawn - never `display: none`, which would take the name away too. */
  .label.is-hidden {
    position: absolute;
    inline-size: var(--sp-025);
    block-size: var(--sp-025);
    margin: calc(var(--sp-025) * -1);
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  .switch { display: flex; flex-direction: column; gap: var(--sp-050); }

  .row { display: flex; align-items: center; gap: var(--sp-150); }

  .control { position: relative; display: inline-flex; flex: none; }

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

  /* The track's measures are tokens (layout.switch): as tall as a Checkbox's box, the knob the
     same distance from the edge on every side, off and on. That distance - the inset - is what
     the knob travels short of the track's length on each end. */
  .track {
    --inset: calc((var(--layout-switch-height) - var(--layout-switch-knob)) / 2);
    /* How far the knob travels. Named here so the RTL rule below can negate it rather than repeat
       the arithmetic. */
    --travel: calc(var(--layout-switch-width) - var(--layout-switch-knob) - 2 * var(--inset));
    /* The input above is the control; this is a picture of it. Without this the knob swallowed the
       click that was meant to switch it off - a translated element creates a stacking context, so
       the moved knob painted above the transparent input and took the pointer with it. The switch
       could then only be turned off by clicking the track beside its own knob. */
    pointer-events: none;
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    inline-size: var(--layout-switch-width);
    block-size: var(--layout-switch-height);
    /* The edge is part of the inset, so the knob's distance is measured from the track's outside. */
    padding-inline: calc(var(--inset) - var(--bw-hairline));
    border: var(--bw-hairline) solid var(--border-strong);
    border-radius: var(--r-full);
    background: var(--bg-surface-sunken);
    transition:
      background-color var(--motion-state-duration) var(--motion-state-easing),
      border-color var(--motion-state-duration) var(--motion-state-easing);
  }

  .knob {
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    inline-size: var(--layout-switch-knob);
    block-size: var(--layout-switch-knob);
    border-radius: var(--r-full);
    background: var(--border-strong);
    /* Rule 6: transform only. The knob moves; nothing is laid out again. */
    transition: translate var(--motion-state-duration) var(--motion-state-easing);
  }

  .native:checked + .track .knob {
    translate: var(--travel) 0;
    background: var(--text-inverse);
  }

  /* `translate` is physical: its X is the screen's X and not the writing direction's. The knob has
     to travel towards the *end* of the line, so in RTL the same distance is negated. This is the
     one place in the wave where a logical property does not exist and the direction has to be
     asked for by name - and asked of the `dir` attribute, not of `:dir(rtl)`: Chromium does not
     match `:dir()` on an element inserted after its ancestor's `dir` was set, which is every
     element the workbench renders into a pane and every element the app renders after the
     manifest turns the document round. */
  :global([dir='rtl']) .native:checked + .track .knob {
    translate: calc(-1 * var(--travel)) 0;
  }

  .native:checked + .track {
    background: var(--accent-primary);
    border-color: var(--accent-primary);
  }

  /* Rule 5, as a checkbox's: the track's own edge takes the focus colour and doubles inward - no
     ring a gap outside it. The transparent outline draws nothing until forced colours paint it. */
  .native:focus-visible + .track {
    outline: var(--bw-ring) solid transparent;
    border-color: var(--focus-ring);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring);
  }

  /* On, the edge is already the accent, which the focus colour hardly changes: a ring of the
     surface inside the fill is the signal, as a ticked box's. */
  .native:focus-visible:checked + .track {
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring), inset 0 0 0 calc(var(--bw-hairline) * 2) var(--bg-surface);
  }

  .native:hover:not([aria-disabled='true']):not(:focus-visible) + .track { border-color: var(--accent-primary); }

  .native[aria-disabled='true'] + .track { background: var(--bg-surface-sunken); border-color: var(--border-subtle); }
  .native[aria-disabled='true'] + .track .knob { background: var(--border-default); }
  .native[aria-disabled='true']:checked + .track { background: var(--border-default); border-color: var(--border-default); }

  /* A switch that is on and cannot be changed still has to read as *on*. With the disabled knob
     grey on the disabled track's grey it disappeared, and the control read as off - which is the
     opposite of what it says. The position is what carries the state (rule 3: never colour
     alone), so the knob keeps a surface the track cannot swallow. */
  .native[aria-disabled='true']:checked + .track .knob { background: var(--bg-surface); }

  .label {
    color: var(--text-primary);
    font-size: var(--fs-100);
    text-align: start;
    cursor: pointer;
    overflow-wrap: anywhere;
  }

  .row:has(.native[aria-disabled='true']) .label { color: var(--text-subtle); cursor: not-allowed; }

  .message {
    max-width: 60ch;
    margin: 0;
    margin-inline-start: calc(var(--layout-switch-width) + var(--sp-150));
    color: var(--text-subtle);
    font-size: var(--fs-075);
    text-align: start;
  }

  /* The box at the end: the label over its hint in the first column, the box beside both. */
  .switch.at-end { display: grid; grid-template-columns: minmax(0, 1fr) auto; column-gap: var(--sp-150); row-gap: var(--sp-025); }
  .at-end .row { display: contents; }
  .at-end .control { grid-column: 2; grid-row: 1 / span 2; align-self: center; }
  .at-end .label { grid-column: 1; grid-row: 1; }
  .at-end .message { grid-column: 1; grid-row: 2; margin-inline-start: 0; }

  /* A thumb's target (§7): the row is a target tall and the transparent input spans it, reaching
     past the track to a target's width. It never reaches over a row above or below. At the end of
     its row there is no row box, so the control is a target tall itself. */
  @media (pointer: coarse) {
    .row { min-block-size: var(--layout-target); }
    .control { align-self: stretch; align-items: center; }
    .at-end .control { min-block-size: var(--layout-target); }
    .native { inset: 0 calc((var(--layout-switch-width) - var(--layout-target)) / 2); width: auto; height: auto; }
  }

  @media (prefers-reduced-motion: reduce) {
    .track, .knob { transition-duration: var(--dur-instant); }
  }

  :global([data-motion='reduced']) .track,
  :global([data-motion='reduced']) .knob { transition-duration: var(--dur-instant); }
</style>
