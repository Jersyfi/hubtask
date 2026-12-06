<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A row of chips that narrows what a page shows: one of them (a kind, a period, a group of
  // templates) or several (the facets a search keeps). Chips rather than a `SegmentedControl` where
  // the answers are many, wrap onto a second line, or carry a count; one height per size, so every
  // such row in the product stands the same.
  //
  // One of them is a radio group, as `SegmentedControl` is: one stop, the arrows move and choose.
  // Several are toggle buttons in a named group, each its own stop and `aria-pressed`; so is one of
  // them whose press acts at once, where an arrow that chose would act on every step. A chosen
  // chip carries a tick before its label as well as its tint (rule 3: never colour alone).

  import Icon from './Icon.svelte';
  import Reason from './_Reason.svelte';
  import type { ControlSize } from './control.ts';
  import { rovingIndex } from './focus.ts';
  import type { IconName } from './icons/index.ts';

  /** One chip. The label is resolved text (ADR-0011), never a code. */
  export interface FilterChip {
    readonly id: string;
    readonly label: string;
    readonly icon?: IconName;
    /** A decorative mark before the label - the emoji a template carries. Drawn, never heard. */
    readonly mark?: string;
    /** How many the chip would show, drawn quieter after the label and part of its name. */
    readonly count?: number;
    /** Why this chip cannot be chosen here. Present means unavailable. */
    readonly unavailableReason?: string;
    /** The id of a text beside the row that says more about this chip: what a chosen preset brings. */
    readonly describedBy?: string;
  }

  interface Props {
    /** What the chips narrow. A group with no name is a row of words. */
    label: string;
    chips: readonly FilterChip[];
    /** One of them (a radio group) or several (toggle buttons). */
    isMultiple?: boolean;
    /**
     * Whether a press acts at once - starts a post from a template, writes. One of them is then a
     * row of toggle buttons, each its own stop, and the arrows choose nothing.
     */
    isAction?: boolean;
    /** Whether the row keeps one line and scrolls sideways - a phone's kinds above its results. */
    isOneLine?: boolean;
    /** The chosen ids: one at most unless `isMultiple`. */
    selected?: readonly string[];
    /** The new choice, after a press or the arrows. */
    onchange?: (selected: readonly string[]) => void;
    /** `sm` in a head or a card, `md` beside a form's fields: the scale's control heights. */
    size?: ControlSize;
  }

  let { label, chips, isMultiple = false, isAction = false, isOneLine = false, selected = $bindable([]), onchange, size = 'md' }: Props = $props();

  /** Toggle buttons, each its own stop, rather than a radio group walked by the arrows. */
  const isButtons = $derived(isMultiple || isAction);

  const instanceId = $props.id();
  const reasonId = (id: string) => `chips-${instanceId}-reason-${id}`;
  const elements: (HTMLButtonElement | null)[] = $state([]);
  let group = $state<HTMLElement | null>(null);

  const chosen = $derived(Math.max(0, chips.findIndex((chip) => selected.includes(chip.id))));
  /** Where focus is in a single choice: the chosen chip unless the arrows went onto an unavailable one. */
  let focused = $state<number | null>(null);
  const stop = $derived(focused ?? chosen);

  function press(chip: FilterChip) {
    if (chip.unavailableReason !== undefined) return;
    const next = isMultiple
      ? selected.includes(chip.id) ? selected.filter((id) => id !== chip.id) : [...selected, chip.id]
      : [chip.id];
    selected = next;
    onchange?.(next);
  }

  // A single choice walks as a radio group does (APG): the arrows move and choose in one press,
  // and an unavailable chip takes focus, so a keyboard reader hears why it is off.
  function onKeydown(event: KeyboardEvent) {
    if (isButtons) return;
    const dir = group !== null && getComputedStyle(group).direction === 'rtl' ? 'rtl' : 'ltr';
    const moved = rovingIndex(event.key, stop, chips.length, { orientation: 'horizontal', dir });
    if (moved === null) return;
    event.preventDefault();
    const chip = chips[moved];
    if (!chip) return;
    focused = moved;
    press(chip);
    elements[moved]?.focus();
  }

  function onFocusout(event: FocusEvent) {
    if (group && event.relatedTarget instanceof Node && group.contains(event.relatedTarget)) return;
    focused = null;
  }
</script>

<!-- The group holds the arrows of a single choice, which bubble from its chips; the chips carry its roving 0. -->
<div
  class="chips"
  data-size={size}
  data-one-line={isOneLine ? '' : undefined}
  role={isButtons ? 'group' : 'radiogroup'}
  aria-label={label}
  bind:this={group}
  onkeydown={onKeydown}
  onfocusout={onFocusout}
>
  {#each chips as chip, position (chip.id)}
    {@const isOn = selected.includes(chip.id)}
    {@const isOff = chip.unavailableReason !== undefined}
    <button
      type="button"
      class="chip"
      role={isButtons ? undefined : 'radio'}
      aria-checked={isButtons ? undefined : isOn}
      aria-pressed={isButtons ? isOn : undefined}
      aria-disabled={isOff ? 'true' : undefined}
      aria-describedby={[isOff ? reasonId(chip.id) : undefined, chip.describedBy].filter(Boolean).join(' ') || undefined}
      tabindex={isButtons ? undefined : position === stop ? 0 : -1}
      data-chip={chip.id}
      bind:this={elements[position]}
      onclick={() => {
        focused = isButtons ? null : position;
        press(chip);
      }}
    >
      {#if isOn}<span class="tick" aria-hidden="true"><Icon name="check" size="sm" /></span>{:else if chip.icon}<Icon name={chip.icon} size="sm" />{/if}
      {#if chip.mark}<span class="mark" aria-hidden="true">{chip.mark}</span>{/if}
      <span class="label">{chip.label}</span>
      {#if chip.count !== undefined}<span class="count">{chip.count}</span>{/if}
    </button>
  {/each}
</div>
<!-- Outside the group, whose children are its chips; out of the flow wherever they are. -->
{#each chips as chip, position (chip.id)}
  {#if chip.unavailableReason !== undefined}
    <Reason id={reasonId(chip.id)} text={chip.unavailableReason} control={elements[position] ?? null} />
  {/if}
{/each}

<style>
  .chips { display: flex; flex-wrap: wrap; gap: var(--sp-100); }
  .chips[data-size='sm'] { gap: var(--sp-050); }
  /* One line that scrolls: the chips keep their width, and a focused chip scrolls into view. Its
     focus ring is inset, so the scrolling box clips none of it. */
  /* The product's one thin scrollbar stays (scrollbar.css): a mouse without a sideways wheel drags it. */
  .chips[data-one-line] { flex-wrap: nowrap; overflow-x: auto; }
  .chips[data-one-line] .chip { flex: none; }

  /* A pill as tall as the scale's control of its size, so a row of chips lines up with the fields
     and buttons beside it; its border is its own, the edge rule 5 turns into the focus colour. */
  .chip {
    box-sizing: border-box;
    display: inline-flex;
    align-items: center;
    gap: var(--sp-050);
    min-block-size: var(--density-control-md-min);
    padding-inline: var(--sp-150);
    border: var(--bw-hairline) solid var(--border-default);
    border-radius: var(--r-full);
    background: var(--bg-surface);
    color: var(--text-secondary);
    font: inherit;
    font-size: var(--fs-090);
    font-weight: var(--fw-medium);
    white-space: nowrap;
    cursor: pointer;
    transition:
      background-color var(--motion-state-duration) var(--motion-state-easing),
      border-color var(--motion-state-duration) var(--motion-state-easing);
  }

  .chips[data-size='sm'] .chip {
    min-block-size: var(--density-control-sm-min);
    padding-inline: var(--sp-100);
    font-size: var(--fs-075);
  }

  .chip:hover:not([aria-disabled='true']) { background: var(--bg-surface-hover); color: var(--text-primary); }

  /* Rule 3: the chosen chip carries a tick before its label as well as its tint. */
  .chip[aria-checked='true'],
  .chip[aria-pressed='true'] {
    border-color: var(--accent-primary);
    background: var(--accent-primary-subtle);
    color: var(--text-brand);
  }

  .tick { display: inline-flex; }
  .count { color: var(--text-subtle); font-variant-numeric: tabular-nums; }
  .chip[aria-checked='true'] .count,
  .chip[aria-pressed='true'] .count { color: inherit; }

  /* Rule 5, as a field's: the chip's own border takes the focus colour and doubles inward. The
     transparent outline draws nothing until forced colours paint it. */
  .chip:focus-visible {
    outline: var(--bw-ring) solid transparent;
    outline-offset: calc(-1 * var(--bw-ring));
    border-color: var(--focus-ring);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring);
  }

  /* A chosen chip's edge is already the accent and its tint near the focus colour: a ring of the
     surface inside the edge is the signal, as a ticked box's (CheckMark). */
  .chip[aria-checked='true']:focus-visible,
  .chip[aria-pressed='true']:focus-visible {
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring), inset 0 0 0 calc(var(--bw-hairline) + var(--bw-thick)) var(--bg-surface);
  }

  .chip[aria-disabled='true'] { color: var(--text-subtle); border-style: dashed; cursor: not-allowed; }

  /* A thumb's target (§7). */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (pointer: coarse), (width < 600px) {
    .chip, .chips[data-size='sm'] .chip { min-block-size: var(--layout-target); }
  }

  @media (prefers-reduced-motion: reduce) {
    .chip { transition-duration: var(--dur-instant); }
  }

  :global([data-motion='reduced']) .chip { transition-duration: var(--dur-instant); }
</style>
