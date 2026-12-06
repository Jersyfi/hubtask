<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Who is on this entry: one person, or a set of them.
  //
  // **One control with two shapes, because the model has two.** An entry carries `assigneeId` or
  // `members[]` depending on what the installation reports, and building two controls for that
  // would be two keyboard implementations, two empty states and two ways of announcing a change —
  // for a difference that is one line: whether choosing replaces the set or adds to it.
  //
  // **It fetches nothing.** The candidates are handed in, and who may be assigned in this
  // container is a question the domain answers. A control that went looking would be a
  // control that has to know which container it is in, which server it is talking to, and what to
  // do when the answer is slow — three things a component in this package may not know.
  //
  // **A person is `Avatar` plus their name**, the same way `AvatarGroup` draws one on a card, so
  // that the card and the panel do not disagree about what a member looks like.
  //
  // Filterable by typing, for the reason `LabelPicker` is: a workspace with thirty members is one
  // where arrow keys alone stop being usable.

  import Avatar from './Avatar.svelte';
  import CheckMark from './CheckMark.svelte';
  import Icon from './Icon.svelte';
  import SearchField from './SearchField.svelte';
  import type { Disableable } from './control.ts';
  import ReasonMark from './_ReasonMark.svelte';
  import { provideReasonGroup } from './reason.ts';
  import { rovingIndex } from './focus.ts';
  import { scrollEdges } from './scrollEdges.ts';

  /** One candidate, as the control needs it: who they are, and their picture if they have one. */
  export interface Candidate {
    readonly id: string;
    readonly name: string;
    readonly src?: string;
  }

  interface Props extends Disableable {
    /** What the list of people is called, for a reader who arrives by keyboard. */
    label: string;
    /** Who may be chosen. Handed in: the domain answers who, and this draws them. */
    candidates: readonly Candidate[];
    /**
     * Who is chosen. A list in both shapes — `single` simply never holds more than one, which
     * keeps the call site from switching on the shape twice.
     */
    selected?: readonly string[];
    /**
     * Whether the entry carries one assignee or a set, as the installation reports it. The only
     * behavioural difference: choosing replaces, or choosing toggles.
     */
    selection?: 'single' | 'multiple';
    /** The name of the filter field. */
    filterLabel: string;
    /**
     * The locale the filter folds case under - `toLowerCase` without one is not the reader's
     * fold (under `tr`, a capital I lowers to a dotless ı). Without it, the host's.
     */
    locale?: string;
    /** What nobody-to-choose-from says. Resolved text (ADR-0011). */
    emptyLabel: string;
    /** What a filter that matched nothing says — a different sentence (voice-and-tone.md §4.2). */
    noMatchLabel: string;
    /** What the summary of who is chosen is called, so a screen reader announces a change with a name. */
    chosenLabel: string;
    /** What nobody-chosen-yet says, in the summary. */
    unassignedLabel: string;
    /**
     * What is wrong now - nobody chosen where the form needs somebody. Said under the list and
     * hung on it, the list `aria-invalid`, so a form finds the first thing to fix
     * (design-system.md §4, case 3).
     */
    error?: string;
    /** The next selection, already computed for the shape this control is in. */
    onSelect?: (ids: readonly string[]) => void;
  }

  const {
    label,
    candidates,
    selected = [],
    selection = 'single',
    filterLabel,
    locale,
    emptyLabel,
    noMatchLabel,
    chosenLabel,
    unassignedLabel,
    disabledReason,
    error,
    onSelect,
  }: Props = $props();

  let term = $state('');
  let list = $state<HTMLElement | null>(null);
  let active = $state(0);

  const unavailable = $derived(disabledReason !== undefined);
  // Svelte's own id, not a random one: unique per instance and the same on every render, so a
  // prerendered page is identical between builds and a hydrated one matches its markup.
  const instanceId = $props.id();
  // One reason for every part (design-system.md §4): the parts that are off for it point at the
  // mark's and draw nothing of their own, and the mark's guard stands over all of them.
  const groupId = `group-reason-${instanceId}`;
  provideReasonGroup(() => ({ id: groupId, reason: disabledReason }));
  let container = $state<HTMLElement | null>(null);
  const errorId = $derived(error ? `assignee-${instanceId}-error` : undefined);

  const shown = $derived(
    term.trim() === ''
      ? candidates
      : candidates.filter((person) =>
          person.name.toLocaleLowerCase(locale).includes(term.trim().toLocaleLowerCase(locale)),
        ),
  );

  /** The chosen people in the order the caller holds them, so the summary does not reorder itself. */
  const chosen = $derived(selected.map((id) => candidates.find((person) => person.id === id)).filter((person) => person !== undefined));

  function choose(id: string) {
    if (unavailable) return;
    if (selection === 'single') {
      // Choosing the one already chosen clears it: an entry with no assignee is a state the model
      // has, and a control that could only ever set one would make it unreachable.
      onSelect?.(selected.includes(id) ? [] : [id]);
      return;
    }
    onSelect?.(selected.includes(id) ? selected.filter((held) => held !== id) : [...selected, id]);
  }

  function onKeydown(event: KeyboardEvent) {
    const next = rovingIndex(event.key, active, shown.length, { orientation: 'vertical' });
    if (next === null) return;
    event.preventDefault();
    active = next;
    list?.querySelector<HTMLElement>(`[data-index="${next}"]`)?.focus();
  }
</script>

<div
  class="control"
  role="group"
  aria-label={label}
  aria-describedby={unavailable ? groupId : undefined}
  bind:this={container}
>
  <!-- The control's heading is the caller's; the mark sits in its corner. -->
  <span class="corner"><ReasonMark id={groupId} text={disabledReason} {container} /></span>
  <!-- The summary is a live region, so choosing announces a name rather than leaving a reader to
       go looking for what changed. It is polite: a person choosing is not interrupted by the
       result of their own click. -->
  <p class="chosen" aria-live="polite" aria-label={chosenLabel}>
    {#if chosen.length === 0}
      <span class="empty-inline">{unassignedLabel}</span>
    {:else}
      {#each chosen as person (person.id)}
        <span class="person">
          <Avatar name={person.name} src={person.src} size="sm" />
          <span class="name">{person.name}</span>
        </span>
      {/each}
    {/if}
  </p>

  <SearchField
    label={filterLabel}
    isLabelHidden
    clearLabel={filterLabel}
    size="sm"
    bind:value={term}
  />

  {#if candidates.length === 0}
    <p class="empty">{emptyLabel}</p>
  {:else if shown.length === 0}
    <p class="empty">{noMatchLabel}</p>
  {:else}
    <!-- The frame the options scroll in, and where their shades are drawn. -->
    <div class="frame">
    <ul
      class="list"
      role="listbox"
      aria-label={label}
      aria-multiselectable={selection === 'multiple'}
      aria-invalid={error ? 'true' : undefined}
      aria-describedby={errorId}
      bind:this={list}
      {@attach scrollEdges}
      onkeydown={onKeydown}
    >
      {#each shown as person, index (person.id)}
        <li>
          <button
            type="button"
            class="option"
            role="option"
            data-index={index}
            aria-selected={selected.includes(person.id)}
            data-check-host={selection === 'multiple' ? '' : undefined}
            aria-describedby={unavailable ? groupId : undefined}
            aria-disabled={unavailable ? 'true' : undefined}
            tabindex={index === active ? 0 : -1}
            onclick={() => {
              active = index;
              choose(person.id);
            }}
          >
            <!-- Rule 3: a box (several) or a tick (one) says who is chosen, as MultiSelect and
                 Select say it. An avatar says nothing about whether they are on this entry. -->
            {#if selection === 'multiple'}<CheckMark density="sm" checked={selected.includes(person.id)} isUnavailable={unavailable} />{/if}
            <Avatar name={person.name} src={person.src} size="sm" />
            <span class="name">{person.name}</span>
            {#if selection !== 'multiple'}<span class="tick" aria-hidden="true">{#if selected.includes(person.id)}<Icon name="check" size="sm" />{/if}</span>{/if}
          </button>
        </li>
      {/each}
    </ul>
    </div>
  {/if}

  {#if error}
    <p id={errorId} class="error">{error}</p>
  {/if}
</div>

<style>
  .control { position: relative; display: flex; flex-direction: column; gap: var(--sp-100); min-width: 0; }

  .error { margin: 0; color: var(--text-danger); font-size: var(--fs-075); text-align: start; }

  .corner {
    position: absolute;
    inset-block-start: 0;
    inset-inline-end: 0;
  }

  .chosen {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--sp-100);
    margin: 0;
    min-block-size: var(--sp-400);
  }

  .person { display: inline-flex; align-items: center; gap: var(--sp-050); min-width: 0; }

  .frame { position: relative; }

  .list {
    display: flex;
    flex-direction: column;
    gap: var(--sp-025);
    margin: 0;
    padding: 0;
    list-style: none;
    max-block-size: 40vh;
    overflow-y: auto;
    scrollbar-gutter: var(--scrollbar-gutter);
  }

  .option {
    display: flex;
    align-items: center;
    gap: var(--density-row-gap);
    inline-size: 100%;
    padding-block: var(--density-row-block);
    padding-inline: var(--sp-100);
    border: 0;
    border-radius: var(--r-md);
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    text-align: start;
    cursor: pointer;
  }

  .option:hover:not([aria-disabled='true']) { background: var(--bg-surface-hover); }

  .option[aria-disabled='true'] { background: var(--bg-surface-sunken); color: var(--text-subtle); cursor: not-allowed; }

  .option:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  .tick { display: inline-flex; flex: none; margin-inline-start: auto; color: var(--accent-primary); }

  .name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .empty-inline,
  .empty,

  .empty { margin: 0; padding: var(--sp-150); }

</style>
