<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One of a known many, or a new one named in place: the WAI-ARIA APG editable combobox with list
  // autocomplete. The field is `Input`'s shell with a chevron; typing narrows the list, and when the
  // trimmed text names no option, case folded, a last row offers to create it. With no match that
  // row is the only one, so typing and Enter creates; with matches the first is where the keyboard
  // is, so Enter never creates by accident.
  //
  // A new name is not made here. The field holds it, marked new, and the caller makes it with the
  // form it belongs to, so a cancelled form leaves nothing behind. Text typed and left - Tab, a
  // press elsewhere, the form's own button - takes the row the keyboard is on, cleared text the
  // answer "none" (`keptOf`). `Escape` closes the
  // list first, then puts back what the field held before typing, and only then reaches the dialog
  // (layers.ts). Enter in the open list chooses and never submits the form around it. An option
  // with an empty value is the answer "none": the empty field shows its label as the placeholder.

  import Badge from './Badge.svelte';
  import Field from './_Field.svelte';
  import Icon from './Icon.svelte';
  import type { ControlSize, Disableable } from './control.ts';
  import { openOverlay } from './overlay.ts';
  import { scrollEdges } from './scrollEdges.ts';
  import { creatableRowsOf, isRowChoosable, keptOf, moveInEditable, startOfTyped, type CreatableChoice, type EditableRow, type NoneRow, type Option } from './select.ts';

  interface Props extends Disableable {
    label: string;
    options: readonly Option[];
    /** The chosen option's value; empty while nothing or a new one is chosen. */
    value?: string;
    /** The name of the new option the field holds, made by the caller with its form. */
    created?: string;
    /** The create row's words for the typed name, resolved by the caller: `Create "Ops"`. */
    createLabel: (name: string) => string;
    /** The mark beside a new name, and what a screen reader hears after it: "New". */
    newLabel: string;
    /**
     * The caller's own rule for a new name - its length, the characters it may hold. The reason
     * stands under the field while the person types, and the create row cannot be chosen.
     */
    refusalOf?: (name: string) => string | undefined;
    hint?: string;
    error?: string;
    isRequired?: boolean;
    size?: ControlSize;
    placeholder?: string;
    onchange?: (choice: CreatableChoice) => void;
    /** The locale the filter folds case under. */
    locale?: string;
    [data: `data-${string}`]: string | boolean | undefined;
  }

  let {
    label,
    options,
    value = $bindable(''),
    created = $bindable(),
    createLabel,
    newLabel,
    refusalOf,
    hint,
    error,
    disabledReason,
    isRequired = false,
    size = 'md',
    placeholder,
    onchange,
    locale,
    ...data
  }: Props = $props();

  const instanceId = $props.id();
  const uid = `creatable-${instanceId}`;
  const listId = `${uid}-list`;
  const unavailable = $derived(disabledReason !== undefined);

  /** The answer "none", shown as the empty field's placeholder rather than as text one types after. */
  const noneLabel = $derived(options.find((option) => option.value === '')?.label);
  /** What the field says while nobody types: the new name, or the chosen option's label. */
  const committed = $derived(created ?? (value === '' ? '' : (options.find((option) => option.value === value)?.label ?? '')));

  /** What the field shows: what it holds, until the person types. */
  let text = $derived(committed);
  /** Whether the person typed since the field last showed what it holds. */
  let isTyping = $state(false);
  let isOpen = $state(false);
  let active = $state(0);
  let shell = $state<HTMLElement | null>(null);
  let surface = $state<HTMLElement | null>(null);
  let list = $state<HTMLElement | null>(null);

  const term = $derived(isTyping ? text : '');
  const rows = $derived(creatableRowsOf(options, term, locale, refusalOf));
  const refusal = $derived.by(() => {
    const last = rows.at(-1);
    return last?.kind === 'create' ? last.disabledReason : undefined;
  });
  const rowId = (index: number) => `${uid}-row-${index}`;
  const activeId = $derived(isOpen && rows[active] ? rowId(active) : undefined);

  function open(): void {
    if (unavailable || isOpen) return;
    isOpen = true;
    const at = rows.findIndex((row) => row.kind === 'option' && row.option.value === value);
    active = at >= 0 && !isTyping ? at : 0;
  }

  function close(): void {
    isOpen = false;
  }

  /** Puts back what the field held before the person typed. */
  function restore(): void {
    isTyping = false;
    text = committed;
  }

  /** Focus leaves with typed text: what it takes is chosen, unless the caller's rule refuses it - then it stays typed, its reason beside it. */
  function leave(): void {
    close();
    if (!isTyping) return;
    choose(keptOf(rows, active, text));
  }

  function choose(row: EditableRow | NoneRow | undefined): void {
    if (!row || (row.kind !== 'none' && !isRowChoosable(row))) return;
    const next: CreatableChoice =
      row.kind === 'none' ? { value: '' } : row.kind === 'create' ? { value: '', created: row.text } : { value: row.option.value };
    close();
    isTyping = false;
    if (next.value === value && next.created === created) {
      text = committed;
      return;
    }
    value = next.value;
    created = next.created;
    text = committed;
    onchange?.(next);
  }

  function onInput(event: Event & { currentTarget: HTMLInputElement }): void {
    text = event.currentTarget.value;
    isTyping = true;
    if (!isOpen) isOpen = true;
    active = startOfTyped(rows, text, locale);
  }

  function onKeydown(event: KeyboardEvent): void {
    // An input method's keys - Enter ends its composition - are its own (keyCode 229 where a
    // browser has ended it already).
    if (unavailable || event.isComposing || event.keyCode === 229) return;
    if (event.key === 'Enter') {
      if (!isOpen) return;
      // The choice lands, and the form around the field is not asked to submit.
      event.preventDefault();
      event.stopPropagation();
      choose(rows[active]);
      return;
    }
    if (event.key === 'Escape') {
      if (isOpen) close();
      else if (isTyping || text !== committed) restore();
      else return;
      event.preventDefault();
      event.stopPropagation();
      return;
    }
    if (event.key === 'Tab') {
      leave();
      return;
    }
    if (!isOpen) {
      if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
        event.preventDefault();
        open();
      }
      return;
    }
    if (event.altKey && event.key === 'ArrowUp') {
      event.preventDefault();
      choose(rows[active]);
      return;
    }
    const next = moveInEditable(event.key, active, rows.length);
    if (next !== null) {
      event.preventDefault();
      active = next;
    }
  }

  /**
   * The field's keys on its own element, not delegated to the document as Svelte's `onkeydown` is:
   * a form's own keydown listener (Enter submits) sits between the two and would answer first.
   */
  function ownKeys(node: HTMLElement): () => void {
    node.addEventListener('keydown', onKeydown);
    return () => node.removeEventListener('keydown', onKeydown);
  }

  // The row the keyboard is on stays in sight as it moves.
  $effect(() => {
    const id = activeId;
    if (!id || !list) return;
    list.querySelector<HTMLElement>(`#${CSS.escape(id)}`)?.scrollIntoView({ block: 'nearest' });
  });

  $effect(() => {
    if (!isOpen || !shell || !surface) return;
    return openOverlay({
      layer: 'popover',
      trigger: shell,
      surface,
      placement: { side: 'block-end', align: 'start' },
      onDismiss: leave,
    });
  });
</script>

<Field {label} {hint} error={refusal ?? error} {disabledReason} guardOptions={{ isPressRefused: true }} {isRequired}>
  {#snippet children({ id, describedBy, invalid })}
    <div class="shell" data-size={size} data-invalid={invalid ? '' : undefined} bind:this={shell}>
      <input
        {id}
        class="input"
        type="text"
        role="combobox"
        aria-autocomplete="list"
        aria-expanded={isOpen}
        aria-controls={isOpen ? listId : undefined}
        aria-activedescendant={activeId}
        aria-disabled={unavailable ? 'true' : undefined}
        aria-required={isRequired && !unavailable ? 'true' : undefined}
        aria-invalid={invalid ? 'true' : undefined}
        aria-describedby={[describedBy, created !== undefined && !isTyping ? `${uid}-new` : undefined].filter(Boolean).join(' ') || undefined}
        autocomplete="off"
        spellcheck="false"
        readonly={unavailable}
        placeholder={noneLabel ?? placeholder}
        {...data}
        value={text}
        oninput={onInput}
        {@attach ownKeys}
        onclick={open}
        onblur={(event) => {
          const to = event.relatedTarget;
          if (to instanceof Node && surface?.contains(to)) return;
          leave();
        }}
      />
      {#if created !== undefined && !isTyping}
        <span class="new" id={`${uid}-new`}><Badge size="sm">{newLabel}</Badge></span>
      {/if}
      <!-- The chevron is the field's picture of a list, not a second stop for the keyboard; a
           pointer opens and closes the list on it, while a click in the text only moves the caret.
           The press brings the focus into the field, or keeps it there. -->
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <span class="chevron" aria-hidden="true" onpointerdown={(event) => {
        event.preventDefault();
        if (!unavailable) shell?.querySelector('input')?.focus();
        if (isOpen) close();
        else open();
      }}><Icon name="chevron-down" size="sm" /></span>
    </div>
  {/snippet}
</Field>

{#if isOpen && rows.length > 0}
  <!-- A press inside does not take focus from the field: the keyboard stays there. -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="surface" data-size={size} bind:this={surface} onpointerdown={(event) => event.preventDefault()}>
    <div class="list" role="listbox" id={listId} aria-label={label} bind:this={list} {@attach scrollEdges}>
      {#each rows as row, index (row.kind === 'create' ? '+create' : row.option.value)}
        {@const isChosen = row.kind === 'option' && row.option.value === value && created === undefined}
        <!-- The keys are the field's (aria-activedescendant); a row takes the pointer. -->
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div
          class="row"
          role="option"
          tabindex="-1"
          id={rowId(index)}
          data-create={row.kind === 'create' ? '' : undefined}
          aria-selected={isChosen}
          aria-disabled={isRowChoosable(row) ? undefined : 'true'}
          title={row.kind === 'create' ? row.disabledReason : row.option.disabledReason}
          data-active={index === active ? '' : undefined}
          onpointermove={() => (active = index)}
          onclick={() => choose(row)}
        >
          {#if row.kind === 'create'}
            <Icon name="plus" size="sm" />
            <span class="name">{createLabel(row.text)}</span>
          {:else}
            <span class="name">{row.option.label}</span>
            <span class="tick" aria-hidden="true">{#if isChosen}<Icon name="check" size="sm" />{/if}</span>
          {/if}
        </div>
      {/each}
    </div>
  </div>
{/if}

<style>
  /* Input's shell: its border, radius, height from the control scale, and its focus. */
  .shell {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    border: var(--bw-hairline) solid var(--border-default);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    color: var(--text-subtle);
  }

  .shell[data-size='md'] { padding-inline: var(--sp-150); min-block-size: var(--density-control-md-min); }
  .shell[data-size='sm'] { padding-inline: var(--sp-100); min-block-size: var(--density-control-sm-min); }

  .shell:hover { border-color: var(--border-strong); }

  /* The transparent outline draws nothing - until forced colours paint it (Input). */
  .shell:has(.input:focus-visible),
  .shell:has(.input[aria-expanded='true']) {
    outline: var(--bw-ring) solid transparent;
    outline-offset: calc(-1 * var(--bw-ring));
    border-color: var(--focus-ring);
    box-shadow: inset 0 0 0 var(--bw-hairline) var(--focus-ring);
  }

  .shell[data-invalid] { border-color: var(--status-danger-border); border-width: var(--bw-thick); background: var(--status-danger-surface); }

  .shell:has(.input[aria-disabled='true']) {
    background: var(--bg-surface-sunken);
    border-color: var(--border-subtle);
    cursor: not-allowed;
  }

  .input {
    flex: 1;
    align-self: stretch;
    min-inline-size: 0;
    border: 0;
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    text-align: start;
  }

  .shell[data-size='md'] .input { padding-block: var(--density-control-md-block); }
  .shell[data-size='sm'] .input { padding-block: var(--density-control-sm-block); font-size: var(--fs-075); }

  .input:focus { outline: none; }
  .input::placeholder { color: var(--text-subtle); }
  .input[aria-disabled='true'] { color: var(--text-subtle); cursor: not-allowed; }

  .new, .chevron { display: inline-flex; flex: none; }
  .chevron { cursor: pointer; }

  /* As Select's list: raised, anchored to the field, at least as wide as it (anchor.ts ties it). */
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

  .list {
    display: flex;
    flex-direction: column;
    min-block-size: 0;
    overflow-y: auto;
    overscroll-behavior: contain;
    scrollbar-gutter: var(--scrollbar-gutter);
  }

  .row {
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

  .surface[data-size='sm'] .row { font-size: var(--fs-075); }

  /* The create row stands apart from the options by a hairline above it. */
  .row[data-create] { color: var(--text-brand); }
  .row + .row[data-create] {
    margin-block-start: var(--sp-050);
    border-block-start: var(--bw-hairline) solid var(--border-subtle);
    border-start-start-radius: 0;
    border-start-end-radius: 0;
  }

  .row[data-active] { background: var(--bg-surface-hover); }
  .row[aria-selected='true'] { font-weight: var(--fw-semibold); }
  .row[aria-disabled='true'] { color: var(--text-subtle); cursor: not-allowed; }

  .name { flex: 1 1 auto; min-inline-size: 0; overflow-wrap: anywhere; }

  .tick {
    display: inline-flex;
    flex: none;
    inline-size: var(--sp-200);
    color: var(--accent-primary);
  }

  /* A thumb's target on a coarse pointer (design-system.md §9). */
  @media (pointer: coarse) {
    .row { min-block-size: var(--layout-target); }
  }

  @keyframes open {
    from { opacity: 0; }
    to { opacity: 1; }
  }

  @media (prefers-reduced-motion: reduce) {
    .surface { animation: none; }
  }

  :global([data-motion='reduced']) .surface { animation: none; }
</style>
