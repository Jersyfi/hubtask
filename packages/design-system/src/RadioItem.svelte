<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One radio of a group that runs across a table's rows or a list's cards, where a fieldset
  // cannot hold its answers: the column *In the columns* of a ladder, a board's *means done*.
  //
  // The caller gives every item of the group the same `name` and binds the same `group`; the
  // browser then makes them one radio group, with its arrow keys, wherever they stand. The table
  // or the list names the question: its column heading, through `describedBy` where a reader needs
  // it. Unavailable, an item stays focusable and says why in a bubble, as `Checkbox` does.
  //
  // As a `row` it is one line of a pick list - a search's hits, a folder's files, a page's
  // versions: the whole row is the press, and the row's own content (a symbol, a second line)
  // takes the label's place while `label` stays its name.

  import type { Snippet } from 'svelte';
  import type { HTMLInputAttributes } from 'svelte/elements';

  import Reason from './_Reason.svelte';
  import RadioMark from './RadioMark.svelte';
  import VisuallyHidden from './VisuallyHidden.svelte';
  import type { Busyable, Disableable } from './control.ts';
  import { guard, sharedReason } from './reason.ts';

  interface Props extends Omit<HTMLInputAttributes, 'disabled' | 'type' | 'checked' | 'name' | 'value' | 'group'>, Disableable, Busyable {
    /** The answer, said to a reader and drawn unless hidden. */
    label: string;
    /** The group this item belongs to: the same on every item of the group, and unique on the page. */
    name: string;
    value: string;
    /** The group's chosen value, bound on every item of the group. */
    group?: string;
    /** Announced but not drawn, where the row around it already says the answer. */
    isLabelHidden?: boolean;
    /** `sm` for a dense table's cell. */
    density?: 'sm' | 'md';
    /** What it is doing while busy, said to a reader: the present participle (voice-and-tone.md §2.4). */
    busyLabel?: string;
    /** `row`: a pick list's line, pressed anywhere, as wide as its list. */
    layout?: 'inline' | 'row';
    /** What the row draws in place of `label`, which stays the radio's name. */
    children?: Snippet;
  }

  let {
    label,
    name,
    value,
    group = $bindable(''),
    isLabelHidden = false,
    density = 'md',
    disabledReason,
    isBusy = false,
    busyLabel,
    layout = 'inline',
    children,
    class: extra,
    ...rest
  }: Props = $props();

  const instanceId = $props.id();
  const uid = `radio-item-${instanceId}`;

  // As `Checkbox`: unavailable is `aria-disabled` and the guard, so the arrows reach it and the
  // bubble says why; busy is refused the same way, without a reason. A refused click on a radio
  // puts the earlier choice back, which the browser does for a cancelled click.
  const unavailable = $derived(disabledReason !== undefined);
  const shared = sharedReason();
  const groupReasonId = $derived(shared(disabledReason));
  const ownReasonId = `${uid}-reason`;
  const reasonId = $derived(disabledReason === undefined ? undefined : (groupReasonId ?? ownReasonId));
  const busyId = $derived(isBusy && busyLabel ? `${uid}-busy` : undefined);
  const describedBy = $derived([reasonId, busyId, rest['aria-describedby']].filter(Boolean).join(' ') || undefined);
  let native = $state<HTMLInputElement | null>(null);
  let labelElement = $state<HTMLLabelElement | null>(null);

  $effect(() => {
    if (!isBusy || unavailable) return;
    return guard([native, labelElement], () => {});
  });

  $effect(() => {
    if (!unavailable || !groupReasonId) return;
    return guard([native, labelElement], () => {});
  });
</script>

<span class="radio-item" data-size={density} data-layout={layout}>
  <span class="control">
    <input
      {...rest}
      id={uid}
      type="radio"
      class={['native', extra]}
      {name}
      {value}
      bind:group
      aria-disabled={unavailable ? 'true' : undefined}
      aria-busy={isBusy ? 'true' : undefined}
      aria-describedby={describedBy}
      aria-label={children ? label : rest['aria-label']}
      data-check-host=""
      bind:this={native}
    />
    <RadioMark checked={group === value} {density} isBusy={isBusy && group === value} isUnavailable={unavailable} />
    {#if busyId}<span id={busyId}><VisuallyHidden>{busyLabel}</VisuallyHidden></span>{/if}
  </span>
  <label class="label" class:is-hidden={isLabelHidden} for={uid} bind:this={labelElement}>{#if children}{@render children()}{:else}{label}{/if}</label>
  {#if disabledReason !== undefined && !groupReasonId}
    <Reason id={ownReasonId} text={disabledReason} control={native} forwarders={[labelElement]} />
  {/if}
</span>

<style>
  .radio-item {
    --ring: var(--layout-switch-height);
    display: inline-flex;
    align-items: start;
    gap: var(--sp-100);
    font-size: var(--fs-100);
  }

  .radio-item[data-size='sm'] { --ring: var(--sp-200); font-size: var(--fs-075); }

  /* Centred on the label's first line, as `Radio`'s and `Checkbox`'s are. */
  .control {
    position: relative;
    display: inline-flex;
    flex: none;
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

  .native[aria-disabled='true'] { cursor: not-allowed; }
  .native[aria-busy='true'] { cursor: progress; }

  /* A picture of the control, never the control (Switch.svelte works the failure through). */
  .native + :global(.radio-mark) { pointer-events: none; }

  .label {
    color: var(--text-primary);
    text-align: start;
    cursor: pointer;
    overflow-wrap: anywhere;
  }

  /* The chosen answer reads first, not only by its dot - as in `Radio`. */
  .radio-item:has(.native:checked) .label { font-weight: var(--fw-semibold); }
  .radio-item:has(.native[aria-disabled='true']) .label { color: var(--text-subtle); cursor: not-allowed; }

  /* Announced but not drawn - never `display: none`, which would take the name away. */
  .label.is-hidden {
    position: absolute;
    inline-size: var(--sp-025);
    block-size: var(--sp-025);
    margin: calc(var(--sp-025) * -1);
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  /* A pick list's row: the transparent input covers the whole row, so a press anywhere chooses;
     hover and the choice tint the row, as a select's options are tinted. */
  .radio-item[data-layout='row'] {
    position: relative;
    display: flex;
    box-sizing: border-box;
    inline-size: 100%;
    padding-block: var(--density-row-block);
    padding-inline: var(--sp-100);
    border-radius: var(--r-md);
  }

  .radio-item[data-layout='row'] .control { position: static; }
  .radio-item[data-layout='row'] .label { flex: 1 1 auto; min-inline-size: 0; }
  .radio-item[data-layout='row']:hover { background: var(--bg-surface-hover); }
  .radio-item[data-layout='row']:has(.native:checked) { background: var(--accent-primary-subtle); }
  .radio-item[data-layout='row']:has(.native[aria-disabled='true']):hover { background: transparent; }

  /* A thumb's target (§7): the transparent input reaches a target's size around the ring; the
     caller's row gives it the room. */
  @media (pointer: coarse) {
    .radio-item { align-items: center; min-block-size: var(--layout-target); }
    .control { align-self: stretch; align-items: center; margin-block-start: 0; }
    .native { inset: 0 calc((var(--ring) - var(--layout-target)) / 2); width: auto; height: auto; }
    .radio-item[data-layout='row'] .native { inset: 0; }
  }
</style>
