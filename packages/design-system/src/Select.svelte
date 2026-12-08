<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One of a known many: the WAI-ARIA APG select-only combobox. A closed field in the shell every
  // text field has, and a listbox that opens under it - at the field on a wide screen, as the
  // bottom sheet on a phone's width. Our own list rather than the platform's: the platform draws
  // its popup itself, in none of the tokens, and it can hold no filter (design-system.md §4).
  //
  // Focus stays on the field while the list is open and `aria-activedescendant` names the option
  // the keyboard is on; past ten options a filter stands above the list and takes focus instead,
  // with the same keys. `Escape` closes the list first and leaves focus on the field, so a second
  // one reaches the dialog around it (layers.ts).
  //
  // A choice reaches the caller as the change event a native select fires: dispatched from a hidden
  // input that carries the value and the field's `name`, so a form reading `currentTarget.value`
  // and one listening for `change` or `input` around the field both hear it.

  import { tick } from 'svelte';

  import Field from './_Field.svelte';
  import Icon from './Icon.svelte';
  import Sheet from './Sheet.svelte';
  import type { ControlSize, Disableable } from './control.ts';
  import { closeName, isCompactWidth, listWords } from './media.ts';
  import { openOverlay } from './overlay.ts';
  import { scrollEdges } from './scrollEdges.ts';
  import {
    TYPE_AHEAD_PAUSE,
    hasFilter,
    isChoosable,
    moveIn,
    opensOn,
    rowsOf,
    startOf,
    typeAhead,
    type Option,
    type OptionGroup,
    type Row,
  } from './select.ts';

  /** What a choice hands the caller: the event, its target carrying the chosen value. */
  type ChangeHandler = (event: Event & { readonly currentTarget: EventTarget & { readonly value: string } }) => void;

  interface Props extends Disableable {
    label: string;
    options: readonly Option[];
    /**
     * Options arranged under headings, drawn after `options`. For a list long enough that a person
     * scans by what the entries are about before reading them - forty event types, say. A group
     * with no options is not drawn.
     */
    groups?: readonly OptionGroup[];
    /** Kept for assistive technology and hidden from sight, where a column head already names it. */
    isLabelHidden?: boolean;
    /** A name drawn elsewhere - a setting row's, a table's column head - instead of `label`'s own. */
    'aria-labelledby'?: string;
    hint?: string;
    /** More about it on demand, behind an ⓘ beside the label (`HelpTip`): the why, not the how. */
    more?: string;
    error?: string;
    isRequired?: boolean;
    size?: ControlSize;
    /** What the closed field says while nothing is chosen. It is not an option. */
    placeholder?: string;
    value?: string;
    /** The name the value is sent under in a form, as a native select's. */
    name?: string;
    onchange?: ChangeHandler;
    oninput?: ChangeHandler;
    onclick?: (event: MouseEvent) => void;
    /**
     * How an unavailable option is written in the open list: its label and its reason, joined by
     * the caller from a message code - the separator and the order are a language's, not ours
     * (voice-and-tone.md §0). Without it, an unavailable option shows its label, and its reason
     * only as a pointer's tooltip.
     */
    describeUnavailable?: (label: string, reason: string) => string;
    /** The locale the filter and type-ahead fold case under. */
    locale?: string;
    [data: `data-${string}`]: string | boolean | undefined;
  }

  let {
    label,
    isLabelHidden = false,
    'aria-labelledby': labelledBy,
    options,
    hint,
    more,
    error,
    disabledReason,
    isRequired = false,
    size = 'md',
    placeholder,
    groups = [],
    value = $bindable(''),
    name,
    onchange,
    oninput,
    onclick,
    describeUnavailable,
    locale,
    ...data
  }: Props = $props();

  // Svelte's own id, not a random one: unique per instance and the same on every render.
  const instanceId = $props.id();
  const uid = `select-${instanceId}`;
  const listId = `${uid}-list`;

  const unavailable = $derived(disabledReason !== undefined);
  const all = $derived([...options, ...groups.flatMap((group) => group.options)]);
  const chosen = $derived(all.find((option) => option.value === value));
  /** What sizes the closed field: every label, never a reason (see the sizer below). */
  const labels = $derived([...(placeholder ? [placeholder] : []), ...all.map((option) => option.label)]);

  const words = $derived(listWords());
  const isFilterable = $derived(words !== undefined && hasFilter(all.length));

  let isOpen = $state(false);
  /** Opened as the bottom sheet: decided at the moment it opens, as a menu's is. */
  let sheetName = $state<string | undefined>(undefined);
  let term = $state('');
  let active = $state(0);
  let shell = $state<HTMLElement | null>(null);
  let trigger = $state<HTMLButtonElement | null>(null);
  let carrier = $state<HTMLInputElement | null>(null);
  let surface = $state<HTMLElement | null>(null);
  let list = $state<HTMLElement | null>(null);
  let filterBox = $state<HTMLInputElement | null>(null);

  const rows = $derived(rowsOf(options, groups, term, locale));
  /** The rows in runs by their group, each run drawn under its heading. */
  const runs = $derived(
    rows.reduce<{ label?: string; at: number; items: { row: Row; index: number }[] }[]>((out, row, index) => {
      const last = out.at(-1);
      if (last && last.at === row.section) last.items.push({ row, index });
      else out.push({ label: row.group, at: row.section, items: [{ row, index }] });
      return out;
    }, []),
  );
  const optionIdOf = (row: Row) => `${uid}-option-${all.indexOf(row.option)}`;
  const activeRow = $derived(isOpen ? rows[active] : undefined);
  const activeId = $derived(activeRow ? optionIdOf(activeRow) : undefined);

  /**
   * What an option says. The option that is chosen says its label alone - the closed field shows
   * it, and a reason there would read as the value - and the others say their reason in the list.
   */
  function textOf(option: Option): string {
    if (option.disabledReason === undefined || option.value === value || !describeUnavailable) return option.label;
    return describeUnavailable(option.label, option.disabledReason);
  }

  function open(at: 'chosen' | 'first' | 'last' = 'chosen', seed = '', seedAt = 0): void {
    if (unavailable) return;
    term = isFilterable ? seed : '';
    sheetName = closeName();
    if (sheetName !== undefined && !isCompactWidth()) sheetName = undefined;
    isOpen = true;
    // The rows are those of the emptied filter once it has been drawn.
    void tick().then(() => {
      active = at === 'first' ? 0 : at === 'last' ? Math.max(0, rows.length - 1) : term ? 0 : startOf(rows, value);
      if (isFilterable) filterBox?.focus();
      else if (sheetName !== undefined) list?.focus();
      // The letter keeps its own time, so the next one typed in the run joins it.
      if (!isFilterable && seed) find(seed, seedAt);
    });
  }

  function close(returnFocus = true): void {
    if (!isOpen) return;
    const wasInside = surface?.contains(document.activeElement) ?? false;
    isOpen = false;
    typed = '';
    if (returnFocus || wasInside) trigger?.focus();
  }

  function choose(row: Row | undefined): void {
    if (!row || !isChoosable(row)) return;
    const next = row.option.value;
    close();
    if (next === value) return;
    value = next;
    // The event a native select fires, from the element that carries the value.
    if (!carrier) return;
    carrier.value = next;
    carrier.dispatchEvent(new Event('input', { bubbles: true }));
    carrier.dispatchEvent(new Event('change', { bubbles: true }));
  }

  // Type-ahead on the field: characters typed in a run find the option that starts with them.
  let typed = '';
  let typedAt = 0;

  function find(character: string, at = 0): void {
    typed = at - typedAt > TYPE_AHEAD_PAUSE ? character : typed + character;
    typedAt = at;
    const to = typeAhead(typed, active, rows.map((row) => row.option.label), locale);
    if (to !== null) active = to;
  }

  const isPrintable = (event: KeyboardEvent) =>
    event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey && event.key !== ' ';

  function onFieldKeydown(event: KeyboardEvent): void {
    if (unavailable) return;
    if (!isOpen) {
      if (event.altKey && event.key === 'ArrowDown') open();
      else if (opensOn(event.key)) open(event.key === 'Home' ? 'first' : event.key === 'End' ? 'last' : 'chosen');
      else if (isPrintable(event)) {
        open('chosen', event.key, event.timeStamp);
      } else return;
      event.preventDefault();
      return;
    }
    onListKeydown(event);
  }

  /** The keys of the open list, from the field, the filter or the sheet's list alike. */
  function onListKeydown(event: KeyboardEvent): void {
    // An input method's keys in the filter - Enter ends its composition - are its own.
    if (event.isComposing || event.keyCode === 229) return;
    const isFilter = event.currentTarget === filterBox;
    if (event.key === 'Tab') {
      // Focus goes on from the field, as from a native one; the list closes without choosing.
      if (isFilter) trigger?.focus();
      close(false);
      return;
    }
    if (event.altKey && event.key === 'ArrowUp') {
      event.preventDefault();
      choose(rows[active]);
      return;
    }
    if (event.key === 'Enter' || (event.key === ' ' && !isFilter && typed === '')) {
      event.preventDefault();
      // The choice is the press's whole answer: a form around the field does not submit on it.
      event.stopPropagation();
      choose(rows[active]);
      return;
    }
    // In the filter, Home and End move its caret, as in any text field.
    const isCaretKey = isFilter && (event.key === 'Home' || event.key === 'End');
    const next = isCaretKey ? null : moveIn(event.key, active, rows.length);
    if (next !== null) {
      event.preventDefault();
      active = next;
      return;
    }
    if (!isFilter && (isPrintable(event) || (event.key === ' ' && typed !== ''))) {
      event.preventDefault();
      find(event.key, event.timeStamp);
    }
  }

  /**
   * The filter's keys on its own element, not delegated to the document as Svelte's `onkeydown` is:
   * a form's own keydown listener (Enter submits) sits between the two and would answer first.
   */
  function ownKeys(node: HTMLElement): () => void {
    node.addEventListener('keydown', onListKeydown);
    return () => node.removeEventListener('keydown', onListKeydown);
  }

  // The option the keyboard is on stays in sight as it moves.
  $effect(() => {
    const id = activeId;
    if (!id || !list) return;
    list.querySelector<HTMLElement>(`#${CSS.escape(id)}`)?.scrollIntoView({ block: 'nearest' });
  });

  $effect(() => {
    if (!isOpen || sheetName !== undefined || !shell || !surface) return;
    return openOverlay({
      layer: 'popover',
      trigger: shell,
      surface,
      placement: { side: 'block-end', align: 'start' },
      onDismiss: () => close(false),
    });
  });

  let sheetOpen = $state(false);
  $effect(() => {
    sheetOpen = isOpen && sheetName !== undefined;
  });
</script>

{#snippet panel()}
  <!-- A press inside does not take focus from the field or the filter: the keyboard stays there. -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="panel" data-size={size} onpointerdown={(event) => { if (event.target !== filterBox) event.preventDefault(); }}>
    {#if isFilterable && words}
      <div class="top">
        <input
          class="filter"
          type="text"
          role="combobox"
          aria-label={words.filterOf?.(label) ?? words.filter}
          placeholder={words.filter}
          aria-expanded="true"
          aria-controls={listId}
          aria-autocomplete="list"
          aria-activedescendant={activeId}
          autocomplete="off"
          spellcheck="false"
          bind:value={term}
          bind:this={filterBox}
          oninput={() => (active = 0)}
          {@attach ownKeys}
        />
      </div>
      <!-- Stands while the list is open, so that the sentence is heard when a filter empties it. -->
      <div role="status">{#if rows.length === 0}<p class="empty">{words.noMatch}</p>{/if}</div>
    {/if}
    <div class="frame">
      <!-- On a phone the list itself takes focus inside the sheet, and the same keys walk it. -->
      <div
        class="list"
        role="listbox"
        id={listId}
        aria-label={label}
        tabindex={sheetName !== undefined && !isFilterable ? 0 : -1}
        aria-activedescendant={sheetName !== undefined && !isFilterable ? activeId : undefined}
        onkeydown={sheetName !== undefined && !isFilterable ? onListKeydown : undefined}
        bind:this={list}
        {@attach scrollEdges}
      >
        {#each runs as run (run.label ?? `#${run.at}`)}
          {#if run.label !== undefined}
            <div class="group" role="group" aria-labelledby={`${uid}-group-${run.at}`}>
              <span class="heading" id={`${uid}-group-${run.at}`} role="presentation">{run.label}</span>
              {#each run.items as { row, index } (row.option.value)}{@render line(row, index)}{/each}
            </div>
          {:else}
            {#each run.items as { row, index } (row.option.value)}{@render line(row, index)}{/each}
          {/if}
        {/each}
      </div>
    </div>
  </div>
{/snippet}

{#snippet line(row: Row, index: number)}
  {@const isChosen = row.option.value === value}
  <!-- The keys are the field's or the filter's (aria-activedescendant); a row takes the pointer. -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <div
    class="option"
    role="option"
    tabindex="-1"
    id={optionIdOf(row)}
    data-value={row.option.value}
    aria-selected={isChosen}
    aria-disabled={isChoosable(row) ? undefined : 'true'}
    title={row.option.disabledReason}
    data-active={index === active ? '' : undefined}
    onpointermove={() => (active = index)}
    onclick={() => choose(row)}
  >
    <span class="name">{textOf(row.option)}</span>
    <span class="tick" aria-hidden="true">{#if isChosen}<Icon name="check" size="sm" />{/if}</span>
  </div>
{/snippet}

<!-- An unavailable select refuses the press and every key: it offers nothing else to choose, and it
     stays focusable and readable, its reason in a bubble at the field (design-system.md §4). -->
<Field {label} {isLabelHidden} {hint} {more} {error} {disabledReason} guardOptions={{ isPressRefused: true, isEveryKeyRefused: true }} {isRequired}>
  {#snippet children({ id, describedBy, invalid })}
    <div class="shell" data-size={size} data-invalid={invalid ? '' : undefined} bind:this={shell}>
      <button
        {id}
        type="button"
        class="trigger"
        role="combobox"
        aria-haspopup="listbox"
        aria-expanded={isOpen}
        aria-controls={isOpen ? listId : undefined}
        aria-activedescendant={isFilterable ? undefined : activeId}
        aria-labelledby={labelledBy}
        aria-disabled={unavailable ? 'true' : undefined}
        aria-required={isRequired && !unavailable ? 'true' : undefined}
        aria-invalid={invalid ? 'true' : undefined}
        aria-describedby={describedBy}
        {...data}
        bind:this={trigger}
        onclick={(event) => {
          onclick?.(event);
          if (unavailable) return;
          if (isOpen) close();
          else open();
        }}
        onkeydown={onFieldKeydown}
        onblur={(event) => {
          // Focus leaving for anything but the open list's own filter closes it, as Tab does.
          const to = event.relatedTarget;
          if (isOpen && sheetName === undefined && !(to instanceof Node && surface?.contains(to))) close(false);
        }}
      >
        <span class="value" data-empty={chosen ? undefined : ''}>{chosen?.label ?? placeholder ?? ''}</span>
        <Icon name="chevron-down" size="sm" />
      </button>
      <input type="hidden" {name} value={value ?? ''} bind:this={carrier} {onchange} {oninput} />
      <!-- The closed field's width comes from here: as wide as its longest label, never its
           reason, so a reason in the list does not move the page. Takes no height and is not seen. -->
      <span class="sizer" aria-hidden="true">
        {#each labels as each, position (position)}<span>{each}</span>{/each}
      </span>
    </div>
  {/snippet}
</Field>

{#if sheetName !== undefined}
  <Sheet bind:isOpen={sheetOpen} title={label} closeLabel={sheetName} layer="popover" onClose={() => { isOpen = false; sheetName = undefined; }}>
    {@render panel()}
  </Sheet>
{:else if isOpen}
  <div class="surface" bind:this={surface} data-size={size}>
    {@render panel()}
  </div>
{/if}

<style>
  .shell {
    position: relative;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
  }

  /* Input's shell: its border, radius, height from the control scale, and its focus. */
  .trigger {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    inline-size: 100%;
    min-inline-size: 0;
    padding-inline: var(--sp-150);
    border: var(--bw-hairline) solid var(--border-default);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    color: var(--text-primary);
    font: inherit;
    text-align: start;
    cursor: pointer;
  }

  .shell[data-size='md'] .trigger {
    min-block-size: var(--density-control-md-min);
    padding-block: var(--density-control-md-block);
  }

  .shell[data-size='sm'] .trigger {
    min-block-size: var(--density-control-sm-min);
    padding-block: var(--density-control-sm-block);
    font-size: var(--fs-075);
  }

  .trigger:hover { border-color: var(--border-strong); }

  /* Focused, or open, the field's own border takes the focus colour and doubles inward
     (design-system.md §10): the edge the person sees is the field's, not a ring a gap outside it.
     The transparent outline draws nothing - until forced colours paint it, where border and
     shadow no longer tell focus apart. */
  .trigger:focus-visible,
  .trigger[aria-expanded='true'] {
    outline: var(--bw-ring) solid transparent;
    outline-offset: calc(-1 * var(--bw-ring));
    border-color: var(--focus-ring);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring);
  }

  .trigger:focus:not(:focus-visible, [aria-expanded='true']) { outline: none; }

  .shell[data-invalid] .trigger {
    border-color: var(--status-danger-border);
    border-width: var(--bw-thick);
    background: var(--status-danger-surface);
  }

  .trigger[aria-disabled='true'] {
    border-color: var(--border-subtle);
    background: var(--bg-surface-sunken);
    color: var(--text-subtle);
    cursor: not-allowed;
  }

  .value {
    flex: 1 1 auto;
    min-inline-size: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .value[data-empty] { color: var(--text-subtle); }

  .trigger :global(svg) { flex: none; color: var(--text-subtle); }

  .sizer {
    display: flex;
    flex-direction: column;
    height: 0;
    /* The trigger's padding, its gap and its chevron, so the longest label fits beside them. */
    padding-inline: var(--sp-150) calc(var(--sp-150) + var(--sp-100) + var(--sp-200));
    overflow: hidden;
    visibility: hidden;
    white-space: nowrap;
  }

  .shell[data-size='sm'] .sizer { font-size: var(--fs-075); }

  /* As Menu's surface: raised, anchored to the field, at least as wide as it (anchor.ts ties it). */
  .surface {
    position: fixed;
    z-index: var(--z-popover);
    display: flex;
    flex-direction: column;
    inline-size: max-content;
    min-inline-size: anchor-size(inline);
    max-inline-size: max(40ch, anchor-size(inline));
    max-block-size: min(60vh, var(--layout-rail));
    margin-block: var(--sp-050);
    padding: var(--sp-050);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-raised);
    box-shadow: var(--shadow-overlay);
    color: var(--text-primary);
    font-weight: var(--fw-regular);
    animation: open var(--motion-attach-duration) var(--motion-attach-easing) both;
  }

  .panel {
    display: flex;
    flex-direction: column;
    gap: var(--sp-050);
    min-block-size: 0;
    min-inline-size: 0;
  }

  /* What holds the panel - the surface, the sheet's body - lets it shrink: the options scroll, the
     filter stays. */
  :global(*):has(> .panel) { display: flex; flex-direction: column; min-block-size: 0; }

  .top { flex: none; padding: var(--sp-025); }

  .filter {
    inline-size: 100%;
    min-block-size: var(--density-control-sm-min);
    padding: var(--density-control-sm-block) var(--sp-100);
    border: var(--bw-hairline) solid var(--border-default);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    color: var(--text-primary);
    font: inherit;
    font-size: var(--fs-075);
  }

  .filter:focus-visible,
  .filter:focus {
    outline: var(--bw-ring) solid transparent;
    outline-offset: calc(-1 * var(--bw-ring));
    border-color: var(--focus-ring);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring);
  }

  .empty { margin: 0; padding: var(--sp-100); color: var(--text-subtle); font-size: var(--fs-075); }

  .frame {
    position: relative;
    display: flex;
    flex-direction: column;
    min-block-size: 0;
  }

  .list {
    display: flex;
    flex-direction: column;
    min-block-size: 0;
    overflow-y: auto;
    overscroll-behavior: contain;
    scrollbar-gutter: var(--scrollbar-gutter);
    outline: none;
  }

  .list:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  .group { display: flex; flex-direction: column; }
  .group + .group,
  .option + .group { margin-block-start: var(--sp-100); }

  .heading {
    padding: var(--sp-050) var(--sp-100) var(--sp-025);
    color: var(--text-secondary);
    font-size: var(--fs-075);
    font-weight: var(--fw-semibold);
  }

  /* A row as a menu's item is set, in the field's own text size: the list belongs to the field.
     The chosen one carries a check at its end and reads semibold. */
  .option {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--sp-100);
    min-block-size: var(--density-control-sm-min);
    padding: calc(var(--density-row-block) - var(--sp-025)) var(--sp-100);
    border-radius: var(--r-sm);
    text-align: start;
    cursor: pointer;
  }

  .surface[data-size='sm'] .option { font-size: var(--fs-075); }

  .option[data-active] { background: var(--bg-surface-hover); }
  .option[aria-selected='true'] { font-weight: var(--fw-semibold); }
  .option[aria-disabled='true'] { color: var(--text-subtle); cursor: not-allowed; }

  .name { flex: 1 1 auto; min-inline-size: 0; overflow-wrap: anywhere; }

  .tick {
    display: inline-flex;
    flex: none;
    inline-size: var(--sp-200);
    color: var(--accent-primary);
  }

  /* A thumb's target on a coarse pointer, and where the list is the bottom sheet (design-system.md §9). */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (pointer: coarse), (width < 600px) {
    .option { min-block-size: var(--layout-target); }
  }

  /* Opacity alone, for the reason Menu gives: a transform would make the surface a containing
     block for an overlay opened from inside it. */
  @keyframes open {
    from { opacity: 0; }
    to { opacity: 1; }
  }

  @media (prefers-reduced-motion: reduce) {
    .surface { animation: none; }
  }

  :global([data-motion='reduced']) .surface { animation: none; }
</style>
