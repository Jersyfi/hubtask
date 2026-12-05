<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One of a few, all of them visible at once.
  //
  // A group and not a single button, because a lone radio is a control a person cannot switch off
  // and the browser only gives arrow-key navigation to a named group. The `name` is generated when
  // the caller does not give one, so two groups on one page cannot silently become one.

  import type { Busyable, Disableable } from './control.ts';
  import HelpTip from './HelpTip.svelte';
  import Icon from './Icon.svelte';
  import type { IconName } from './icons/index.ts';
  import RadioMark from './RadioMark.svelte';
  import VisuallyHidden from './VisuallyHidden.svelte';
  import { guard, sharedReason } from './reason.ts';

  export interface RadioOption {
    readonly value: string;
    /** Display text: a resolved message code (ADR-0011). */
    readonly label: string;
    /** A symbol before the label, where the answers differ in kind and not only in name. */
    readonly icon?: IconName;
    readonly hint?: string;
    readonly disabledReason?: string;
  }

  interface Props extends Disableable, Busyable {
    /** The question the options answer. Rendered as the group's legend and accessible name. */
    label?: string;
    /**
     * The id of a heading already on the page that asks the question, in place of `label`: the
     * group is named by it and draws no legend, so a panel's sections keep one heading style.
     */
    labelledBy?: string;
    /** Announced but not drawn: the legend names the group, where the place around it already asks. */
    isLabelHidden?: boolean;
    /** More about the question on demand, behind an ⓘ beside the legend (`HelpTip`). */
    more?: string;
    /** `sm` for a dense panel or a table's cell: the small ring on the smaller line. */
    density?: 'sm' | 'md';
    /** What it is doing while busy, said to a reader: the present participle (voice-and-tone.md §2.4). */
    busyLabel?: string;
    options: readonly RadioOption[];
    hint?: string;
    error?: string;
    /** Shared by every input in the group; generated when absent. */
    name?: string;
    value?: string;
  }

  // Svelte's own id, not a random one: unique per instance and the same on every render, so a
  // prerendered page is identical between builds and a hydrated one matches its markup.
  const instanceId = $props.id();
  let {
    label,
    labelledBy,
    isLabelHidden = false,
    more,
    density = 'md',
    isBusy = false,
    busyLabel,
    options,
    hint,
    error,
    disabledReason,
    name = `radio-${instanceId}`,
    value = $bindable(''),
  }: Props = $props();

  const uid = `radio-group-${instanceId}`;
  const hintId = $derived(hint ? `${uid}-hint` : undefined);
  const errorId = $derived(error ? `${uid}-error` : undefined);
  // Inside a composite that states this same reason once, the group points at that one and says
  // nothing of its own (reason.ts).
  const shared = sharedReason();
  const groupReasonId = $derived(shared(disabledReason));
  const reasonId = $derived(disabledReason ? (groupReasonId ?? `${uid}-reason`) : undefined);
  const busyId = $derived(isBusy && busyLabel ? `${uid}-busy` : undefined);
  const describedBy = $derived([errorId, reasonId, busyId, hintId].filter(Boolean).join(' ') || undefined);
  /** The name drawn beside its ⓘ: then a line of its own, not a legend, which cannot share one. */
  const nameId = `${uid}-name`;
  const isNamedBeside = $derived(!labelledBy && more !== undefined && !isLabelHidden);

  // Busy, the chosen answer turns and no other can be chosen: refused as `Checkbox` refuses, without
  // a reason - it is not unavailable, it is saving the answer just given.
  let group = $state<HTMLFieldSetElement | null>(null);
  $effect(() => {
    if (!isBusy || !group) return;
    return guard([...group.querySelectorAll<HTMLElement>('input, label')], () => {});
  });
</script>

<!-- No `aria-invalid`: a fieldset's implicit `group` role does not support it, so the error is
     carried by `aria-describedby` and by the message below, which is where a person reads it. -->
<fieldset
  class="group"
  data-size={density}
  aria-labelledby={labelledBy ?? (isNamedBeside ? nameId : undefined)}
  aria-describedby={describedBy}
  aria-busy={isBusy ? 'true' : undefined}
  bind:this={group}
>
  {#if isNamedBeside}
    <!-- Beside the name, not in it: inside, its name would join the group's. -->
    <div class="name-line"><span class="legend" id={nameId}>{label}</span><HelpTip subject={label ?? ''} text={more ?? ''} /></div>
  {:else if !labelledBy}<legend class="legend" class:is-hidden={isLabelHidden}>{label}</legend>{/if}

  {#each options as option (option.value)}
    {@const optionId = `${uid}-${option.value}`}
    {@const off = disabledReason !== undefined || option.disabledReason !== undefined}
    <div class="row">
      <span class="control">
        <input
          id={optionId}
          type="radio"
          class="native"
          {name}
          value={option.value}
          bind:group={value}
          disabled={off}
          aria-describedby={option.disabledReason ? `${optionId}-reason` : option.hint ? `${optionId}-hint` : undefined}
          data-check-host=""
        />
        <RadioMark checked={value === option.value} {density} isBusy={isBusy && value === option.value} isUnavailable={off} />
      </span>
      <label class="label" class:marked={option.icon !== undefined} for={optionId}>{#if option.icon}<Icon name={option.icon} size="sm" />{/if}{option.label}</label>
      {#if option.disabledReason}
        <p id={`${optionId}-reason`} class="message">{option.disabledReason}</p>
      {:else if option.hint}
        <p id={`${optionId}-hint`} class="message">{option.hint}</p>
      {/if}
    </div>
  {/each}

  {#if error}
    <p id={errorId} class="message error">{error}</p>
  {/if}
  {#if disabledReason && !groupReasonId}
    <p id={reasonId} class="message">{disabledReason}</p>
  {/if}
  {#if hint}
    <p id={hintId} class="message">{hint}</p>
  {/if}
  {#if busyId}<span id={busyId}><VisuallyHidden>{busyLabel}</VisuallyHidden></span>{/if}
</fieldset>

<style>
  .group {
    display: flex;
    flex-direction: column;
    gap: var(--sp-100);
    margin: 0;
    padding: 0;
    border: 0;
  }

  .legend {
    padding: 0;
    color: var(--text-secondary);
    font-size: var(--fs-075);
    font-weight: var(--fw-medium);
    text-align: start;
  }

  /* The option's size on the row, so `1lh` below is the option's line. */
  .row {
    display: grid;
    grid-template-columns: auto 1fr;
    align-items: start;
    gap: var(--sp-025) var(--sp-100);
    font-size: var(--fs-100);
  }

  /* The option's line and the ring's side per size: `sm` a dense panel's or a table cell's. */
  .group { --ring: var(--layout-switch-height); }
  .group[data-size='sm'] { --ring: var(--sp-200); }
  .group[data-size='sm'] .row,
  .group[data-size='sm'] .label { font-size: var(--fs-075); }

  /* Announced but not drawn - never `display: none`, which would take the group's name away. */
  .legend.is-hidden {
    position: absolute;
    inline-size: var(--sp-025);
    block-size: var(--sp-025);
    margin: calc(var(--sp-025) * -1);
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  .name-line { display: flex; align-items: center; gap: var(--sp-050); }

  /* Centred on the option's first line, as the checkbox is. */
  .control {
    position: relative;
    display: inline-flex;
    margin-block-start: calc((1lh - var(--ring)) / 2);
  }

  .native {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    margin: 0;
    opacity: 0;
    cursor: pointer;
  }

  /* A thumb's target (§7), as Checkbox's: the option's first line a target tall, the transparent
     input spanning it and reaching past the ring sideways only, never over the row above or below. */
  @media (pointer: coarse) {
    .row { align-items: center; }
    .control { min-block-size: var(--layout-target); align-items: center; margin-block-start: 0; }
    .native { inset: 0 calc((var(--ring) - var(--layout-target)) / 2); width: auto; height: auto; }
  }

  .native:disabled { cursor: not-allowed; }
  .group[aria-busy='true'] .native { cursor: progress; }

  /* A picture of the control, never the control: the transparent input above it takes every
     click (the failure is worked through in Switch.svelte). */
  .native + :global(.radio-mark) { pointer-events: none; }

  .label {
    color: var(--text-primary);
    font-size: var(--fs-100);
    text-align: start;
    cursor: pointer;
    overflow-wrap: anywhere;
  }

  .label.marked {
    display: inline-flex;
    align-items: center;
    gap: var(--sp-100);
  }

  /* The chosen answer reads first in a column of them, not only by its dot. */
  .row:has(.native:checked) .label { font-weight: var(--fw-semibold); }

  .row:has(.native:disabled) .label { color: var(--text-subtle); cursor: not-allowed; }

  .message {
    grid-column: 2;
    max-width: 60ch;
    margin: 0;
    color: var(--text-subtle);
    font-size: var(--fs-075);
    text-align: start;
  }

  .message.error { grid-column: auto; color: var(--text-danger); }
</style>
