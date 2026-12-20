<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts" module>
  import type { IconName } from './icons/index.ts';
  import type { LadderRung } from './LadderLine.svelte';

  export interface ChoiceCard {
    readonly value: string;
    /** The card's title: a resolved message code (ADR-0011). */
    readonly label: string;
    /** One line of what choosing it means. */
    readonly description?: string;
    /** What it is, cut after two lines on the card; a reader hears all of it. */
    readonly summary?: string;
    /** Names drawn as neutral pills under the words - the products a template switches on. */
    readonly chips?: readonly string[];
    /** A template's ladder, drawn as a `LadderLine` under the words (#s13). */
    readonly ladder?: readonly LadderRung[];
    /** A quiet note after the ladder: "with the teams' epics as parts". */
    readonly ladderNote?: string;
    /** The views it ships, drawn as outlined pills under the ladder. */
    readonly views?: readonly string[];
    /** A message with the info mark at the card's foot: a version that waits for the next update. */
    readonly message?: string;
    readonly icon?: IconName;
    /** The start from nothing among templates: its edge is dashed until it is chosen. */
    readonly isBlank?: boolean;
    readonly disabledReason?: string;
  }

  /** Cards under a heading: one family of templates. */
  export interface ChoiceCardGroup {
    readonly label: string;
    readonly options: readonly ChoiceCard[];
  }
</script>

<script lang="ts">
  // One of a few choices that each need a sentence to be understood, drawn as cards: a title, one
  // explaining line, an optional mark. `Radio` is the same question where a word per answer is
  // enough.
  //
  // Native radios of one name inside their cards' labels, so the whole card is pressed, the arrow
  // keys walk and choose as in any radio group - across the groups too, because the name is one -
  // and a reader hears "radio, 1 of 2" in a named group. The chosen card is marked by its edge,
  // its surface and the filled dot or tick - never by colour alone. Nothing is chosen unless the
  // caller chose it, and a value whose card the caller leaves out stays chosen: a filter hides a
  // tile, it does not answer the question.
  //
  // `grid` with `tick` is a gallery that is a choice (the start of a hub): tiles no narrower than
  // a gallery card, the tick in the top end corner. A gallery whose card carries its own act is
  // `TemplateCard`.

  import type { Snippet } from 'svelte';

  import type { Disableable } from './control.ts';
  import Icon from './Icon.svelte';
  import LadderLine from './LadderLine.svelte';
  import { sharedReason } from './reason.ts';
  import VisuallyHidden from './VisuallyHidden.svelte';

  interface Props extends Disableable {
    /** The question the cards answer: the group's legend and accessible name. */
    label: string;
    /** Read but not drawn, where a heading beside the cards already asks the question. */
    isLabelHidden?: boolean;
    /** Cards without a heading, drawn before the groups. */
    options?: readonly ChoiceCard[];
    /** Cards under headings, after `options`; a group of none is not drawn. */
    groups?: readonly ChoiceCardGroup[];
    /** Shared by every input in the group; generated when absent. */
    name?: string;
    value?: string;
    /** `dot` at the start of the card, or `tick` in its top end corner: an empty ring until chosen. */
    mark?: 'dot' | 'tick';
    /** `stack` in one column, or `grid` of tiles that fill the width; one per row on a phone. */
    layout?: 'stack' | 'grid';
    /**
     * `sm` draws a stack as rows: no edge until chosen or pointed at, a small dot and words, close
     * together - for a pane beside a canvas, where the whole question has to stand at once.
     */
    size?: 'sm' | 'md';
    /**
     * A drawing of what a tile puts, at its top in `grid` (a board's templates, told apart by their
     * drawings). Decoration: the tile's name and summary say what it is.
     */
    picture?: Snippet<[value: string]>;
  }

  const instanceId = $props.id();
  let {
    label,
    isLabelHidden = false,
    options = [],
    groups = [],
    disabledReason,
    name = `choice-${instanceId}`,
    value = $bindable(''),
    mark = 'dot',
    layout = 'stack',
    size = 'md',
    picture,
  }: Props = $props();

  const uid = `choice-cards-${instanceId}`;
  /** The chips or views a tile names before it counts the rest: a narrow tile holds one and a count. */
  const PILLS_ON_A_TILE = 1;
  const shared = sharedReason();
  const groupReasonId = $derived(shared(disabledReason));
  const reasonId = $derived(disabledReason ? (groupReasonId ?? `${uid}-reason`) : undefined);
</script>

{#snippet pills(items: readonly string[], id: string, line: string, pill: string)}
  <!-- A tile names the first few and counts the rest, so the line does not wrap; a reader hears all. -->
  {@const shown = layout === 'grid' ? items.slice(0, PILLS_ON_A_TILE) : items}
  <span {id} class={line}>
    {#each shown as item, index (index)}<span class={pill}>{item}</span>{/each}
    {#if shown.length < items.length}
      <span class={[pill, 'more']} aria-hidden="true">+{items.length - shown.length}</span>
      <VisuallyHidden>{items.slice(shown.length).join(', ')}</VisuallyHidden>
    {/if}
  </span>
{/snippet}

{#snippet cards(list: readonly ChoiceCard[])}
  <div class="cards">
    {#each list as option (option.value)}
      {@const optionId = `${uid}-${option.value}`}
      {@const off = disabledReason !== undefined || option.disabledReason !== undefined}
      {@const hasChips = (option.chips?.length ?? 0) > 0}
      {@const hasLadder = (option.ladder?.length ?? 0) > 0}
      {@const hasViews = (option.views?.length ?? 0) > 0}
      {@const described = [
        option.description ? `${optionId}-line` : undefined,
        option.summary ? `${optionId}-summary` : undefined,
        hasLadder ? `${optionId}-ladder` : undefined,
        hasViews ? `${optionId}-views` : undefined,
        hasChips ? `${optionId}-chips` : undefined,
        option.message ? `${optionId}-message` : undefined,
        option.disabledReason ? `${optionId}-reason` : undefined,
      ].filter(Boolean).join(' ')}
      <label class="card" data-icon={option.icon ? '' : undefined} data-blank={option.isBlank ? '' : undefined} data-picture={picture && layout === 'grid' ? '' : undefined}>
        {#if picture && layout === 'grid'}<span class="picture" aria-hidden="true">{@render picture(option.value)}</span>{/if}
        <span class="control">
          <input
            id={optionId}
            type="radio"
            class="native"
            {name}
            value={option.value}
            bind:group={value}
            disabled={off}
            aria-describedby={described || undefined}
          />
          {#if mark === 'tick'}
            <span class="tick" aria-hidden="true"><Icon name="check" size="sm" /></span>
          {:else}
            <span class="dot" aria-hidden="true"></span>
          {/if}
        </span>
        {#if option.icon}<span class="mark" aria-hidden="true"><Icon name={option.icon} /></span>{/if}
        <span class="words">
          <!-- A tile clamps the name at two lines; the whole name stays the radio's and the pointer's. -->
          <span class="title" title={layout === 'grid' ? option.label : undefined}>{option.label}</span>
          {#if option.description}<span id={`${optionId}-line`} class="line">{option.description}</span>{/if}
          {#if option.summary}<span id={`${optionId}-summary`} class="summary">{option.summary}</span>{/if}
          {#if hasLadder}
            <span class="ladder"><LadderLine id={`${optionId}-ladder`} rungs={option.ladder ?? []} note={option.ladderNote} /></span>
          {/if}
          {#if hasViews}{@render pills(option.views ?? [], `${optionId}-views`, 'views', 'view')}{/if}
          {#if hasChips}{@render pills(option.chips ?? [], `${optionId}-chips`, 'chips', 'chip')}{/if}
          {#if option.message}
            <span id={`${optionId}-message`} class="message"><span class="message-mark" aria-hidden="true"><Icon name="info" size="sm" /></span><span>{option.message}</span></span>
          {/if}
          {#if option.disabledReason}<span id={`${optionId}-reason`} class="reason">{option.disabledReason}</span>{/if}
        </span>
      </label>
    {/each}
  </div>
{/snippet}

<fieldset class="choices" role="radiogroup" aria-describedby={reasonId} data-mark={mark} data-layout={layout} data-size={size} data-label-hidden={isLabelHidden ? '' : undefined}>
  <legend class="legend">{label}</legend>

  {#if options.length > 0}{@render cards(options)}{/if}

  {#each groups as group (group.label)}
    {#if group.options.length > 0}
      <!-- A family inside the one radio group: a reader hears its legend on entering it. -->
      <fieldset class="group">
        <legend class="heading">{group.label}</legend>
        {@render cards(group.options)}
      </fieldset>
    {/if}
  {/each}

  {#if disabledReason && !groupReasonId}
    <p id={reasonId} class="reason">{disabledReason}</p>
  {/if}
</fieldset>

<style>
  .choices {
    display: flex;
    flex-direction: column;
    gap: var(--sp-100);
    min-inline-size: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }

  .legend {
    padding: 0;
    margin-block-end: var(--sp-100);
    color: var(--text-primary);
    font-weight: var(--fw-semibold);
    text-align: start;
  }

  /* Announced but not drawn - never `display: none`, which would take the group's name away. */
  .choices[data-label-hidden] > .legend {
    position: absolute;
    inline-size: var(--sp-025);
    block-size: var(--sp-025);
    margin: calc(var(--sp-025) * -1);
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  /* With its legend out of the flow, the first family's heading opens the group. */
  .choices[data-label-hidden] > .group:first-of-type { margin-block-start: 0; }

  .group {
    min-inline-size: 0;
    margin: var(--sp-100) 0 0;
    padding: 0;
    border: 0;
  }

  .heading {
    padding: 0;
    margin-block-end: var(--sp-100);
    color: var(--text-secondary);
    font-size: var(--fs-075);
    font-weight: var(--fw-semibold);
    text-align: start;
  }

  /* The grid sits on an element of its own, not on a fieldset: engines have laid out a fieldset's
     grid differently. */
  .cards {
    display: flex;
    flex-direction: column;
    gap: var(--sp-100);
    min-inline-size: 0;
  }

  .choices[data-layout='grid'] .cards {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--layout-gallery-card)), 1fr));
    gap: var(--sp-150);
  }

  /* The whole card is the label: a press anywhere on it chooses. Its measures are its outer ones,
     wherever it is drawn: an application that does not size every box by its border too would
     otherwise grow a tile by its padding and edge. */
  .card {
    box-sizing: border-box;
    position: relative;
    display: grid;
    grid-template-columns: var(--sp-250) minmax(0, 1fr);
    gap: var(--sp-100);
    padding: var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-md);
    background: var(--bg-surface);
    color: var(--text-primary);
    cursor: pointer;
    transition:
      background-color var(--motion-state-duration) var(--motion-state-easing),
      border-color var(--motion-state-duration) var(--motion-state-easing);
  }

  .card[data-icon] { grid-template-columns: var(--sp-250) auto minmax(0, 1fr); }

  .card:hover { border-color: var(--border-default); }

  .card:has(.native:checked) {
    border-color: var(--accent-primary);
    background: var(--accent-primary-subtle);
  }

  .card:has(.native:focus-visible) {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  .card:has(.native:disabled) { cursor: not-allowed; }
  .card:has(.native:disabled):hover { border-color: var(--border-subtle); }
  .card:has(.native:disabled) .title { color: var(--text-subtle); }

  /* The picture spans the tile's top, above the words, and keeps clear of the tick. */
  .picture {
    grid-column: 1 / -1;
    display: block;
    box-sizing: border-box;
    block-size: var(--sp-1000);
    padding: var(--sp-050);
    border-radius: var(--r-md);
    background: var(--bg-surface-sunken);
    overflow: hidden;
  }
  .choices[data-mark='tick'] .card[data-picture] { padding-inline-end: var(--sp-150); }
  .choices[data-mark='tick'] .card[data-picture] .picture { margin-inline-end: var(--sp-300); }

  /* The start from nothing is dashed until chosen: a choice that sets up nothing reads as one. */
  .card[data-blank]:not(:has(.native:checked)) { border-style: dashed; }

  /* The dot sits on the title's first line, as `Radio`'s does. */
  .control {
    position: relative;
    display: inline-flex;
    margin-block-start: calc((1lh - var(--sp-250)) / 2);
  }

  /* In the tree and focusable, drawn by the dot or the tick beside it. */
  .native {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    margin: 0;
    opacity: 0;
    cursor: inherit;
  }

  /* Measured by its border and never shrunk: its column is as wide as the dot, and a dot that grew by
     its border and shrank to the column was drawn as an oval. Chosen, a filled dot inside its ring. */
  .dot {
    box-sizing: border-box;
    flex: none;
    pointer-events: none;
    display: inline-block;
    width: var(--sp-250);
    height: var(--sp-250);
    border: var(--bw-thick) solid var(--border-strong);
    border-radius: var(--r-full);
    background: var(--bg-surface);
    transition: box-shadow var(--motion-state-duration) var(--motion-state-easing);
  }

  .native:checked + .dot {
    border-color: var(--accent-primary);
    background: var(--accent-primary);
    box-shadow: inset 0 0 0 var(--sp-050) var(--bg-surface);
  }

  .native:disabled + .dot { background: var(--bg-surface-sunken); border-color: var(--border-subtle); }

  /* The tick: in the top end corner, out of the words' columns. */
  .choices[data-mark='tick'] .card {
    grid-template-columns: minmax(0, 1fr);
    padding-inline-end: var(--sp-400);
  }

  .choices[data-mark='tick'] .card[data-icon] { grid-template-columns: auto minmax(0, 1fr); }

  /* Under the pointer an unchosen tile darkens its edge; a chosen one keeps its brand edge. */
  .choices[data-mark='tick'] .card:not(:has(.native:checked)):hover { border-color: var(--border-strong); }
  .choices[data-mark='tick'] .card:has(.native:disabled):hover { border-color: var(--border-subtle); }

  /* Chosen, the edge doubles inward: a heavier line, not only another hue (SC 1.4.1). */
  .choices[data-mark='tick'] .card:has(.native:checked) { box-shadow: inset 0 0 0 var(--bw-hairline) var(--accent-primary); }

  .choices[data-mark='tick'] .control {
    position: absolute;
    inset-block-start: var(--sp-100);
    inset-inline-end: var(--sp-100);
    margin: 0;
  }

  /* An empty ring until chosen, then filled with the tick: a shape, not a hue. */
  .tick {
    box-sizing: border-box;
    pointer-events: none;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: var(--sp-250);
    height: var(--sp-250);
    border: var(--bw-hairline) solid var(--border-default);
    border-radius: var(--r-full);
    background: var(--bg-surface);
    color: transparent;
    transition:
      background-color var(--motion-state-duration) var(--motion-state-easing),
      border-color var(--motion-state-duration) var(--motion-state-easing);
  }

  .native:checked + .tick {
    border-color: var(--accent-primary);
    background: var(--accent-primary);
    color: var(--text-inverse);
  }

  .native:disabled + .tick { background: var(--bg-surface-sunken); border-color: var(--border-subtle); }

  .mark {
    display: inline-flex;
    margin-block-start: calc((1lh - var(--sp-250)) / 2);
    color: var(--text-secondary);
  }

  .words { display: flex; flex-direction: column; gap: var(--sp-025); min-inline-size: 0; }

  .title { font-weight: var(--fw-semibold); overflow-wrap: anywhere; }

  .line { color: var(--text-secondary); font-size: var(--fs-090); overflow-wrap: anywhere; }

  .summary {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    overflow: hidden;
    color: var(--text-secondary);
    font-size: var(--fs-075);
    overflow-wrap: anywhere;
  }

  .chips { display: flex; flex-wrap: wrap; gap: var(--sp-050); margin-block-start: var(--sp-050); }

  /* The space scale has no step as small as the pill's block padding: it is the hairline's. */
  .chip {
    padding: var(--bw-hairline) var(--sp-100);
    border-radius: var(--r-full);
    background: var(--status-neutral-surface);
    color: var(--status-neutral-text);
    font-size: var(--fs-050);
  }

  .ladder { margin-block-start: var(--sp-100); }

  /* A view a template ships: an outlined pill, quieter than a product's. */
  .views { display: flex; flex-wrap: wrap; gap: var(--sp-050); margin-block-start: var(--sp-050); }
  .view {
    padding-inline: var(--sp-100);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-full);
    color: var(--text-secondary);
    font-size: var(--fs-050);
    white-space: nowrap;
  }

  /* The scenes' info message: its mark before the words, on the info surface. */
  .message {
    display: flex;
    gap: var(--sp-100);
    align-items: flex-start;
    margin-block-start: var(--sp-100);
    padding: var(--sp-100) var(--sp-150);
    border-radius: var(--r-md);
    background: var(--status-info-surface);
    color: var(--status-info-text);
    font-size: var(--fs-075);
  }
  .message-mark { display: inline-flex; margin-block-start: var(--sp-025); }

  .reason { margin: 0; color: var(--text-subtle); font-size: var(--fs-075); }

  /* The tile: a gallery card's corner and height, the mark a square at the start. */
  .choices[data-layout='grid'] .card {
    align-content: start;
    column-gap: var(--sp-150);
    min-block-size: calc(var(--sp-1000) + var(--sp-150));
    border-radius: var(--r-lg);
  }

  /* The glyphs a size below Icon's own, as the tile draws them: the tick in the caption's size,
     the mark in the body's. */
  .tick :global(.icon) { inline-size: var(--fs-075); block-size: var(--fs-075); }
  .choices[data-layout='grid'] .mark :global(.icon) { inline-size: var(--fs-200); block-size: var(--fs-200); }

  .choices[data-layout='grid'] .mark {
    align-items: center;
    justify-content: center;
    align-self: start;
    inline-size: var(--sp-400);
    block-size: var(--sp-400);
    margin: 0;
    border-radius: var(--r-md);
    background: var(--status-neutral-surface);
    color: var(--status-neutral-text);
  }

  .choices[data-layout='grid'] .title { font-size: var(--fs-100); line-height: var(--lh-snug); }

  /* Rows: no edge until chosen or pointed at; the chosen one tinted with its edge, its dot filled -
     a shape besides the colour. */
  .choices[data-size='sm'] .cards { gap: var(--sp-025); }
  .choices[data-size='sm'] .card {
    column-gap: var(--sp-100);
    /* The edge inside the row's measure: a row is as tall with its edge as without. */
    padding: calc(var(--sp-050) - var(--bw-hairline)) var(--sp-100);
    border-color: transparent;
    background: transparent;
    grid-template-columns: var(--sp-200) minmax(0, 1fr);
  }
  .choices[data-size='sm'] .card[data-icon] { grid-template-columns: var(--sp-200) auto minmax(0, 1fr); }
  .choices[data-size='sm'] .card:hover { border-color: var(--border-subtle); }
  .choices[data-size='sm'] .card:has(.native:checked) { border-color: var(--accent-primary); background: var(--accent-primary-subtle); }
  .choices[data-size='sm'] .card:has(.native:disabled):hover { border-color: transparent; }
  .choices[data-size='sm'] .words { gap: 0; }
  .choices[data-size='sm'] .title { font-size: var(--fs-090); font-weight: var(--fw-medium); }
  .choices[data-size='sm'] .line { font-size: var(--fs-075); }
  .choices[data-size='sm'] :is(.control, .mark) { margin-block-start: calc((1lh - var(--sp-200)) / 2); }
  .choices[data-size='sm'] .dot { width: var(--sp-200); height: var(--sp-200); }
  .choices[data-size='sm'] .native:checked + .dot { box-shadow: inset 0 0 0 var(--sp-025) var(--bg-surface); }
  .choices[data-size='sm'] .mark :global(.icon) { inline-size: var(--sp-200); block-size: var(--sp-200); }

  /* A tile keeps its lines: the name and its line at two each, the chips and the views on one line
     that ends in an ellipsis, a level's types on one line beside its chip. The tiles of a row share
     the tallest one's height (the grid's own stretch). */
  .choices[data-layout='grid'] :is(.title, .line) {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    overflow: hidden;
  }
  .choices[data-layout='grid'] :is(.chips, .views) { flex-wrap: nowrap; min-inline-size: 0; }
  /* In a narrow tile the named ones give way, each by its own length, and end in an ellipsis; the
     count stays whole. */
  .choices[data-layout='grid'] :is(.chip, .view) {
    flex: 0 1 auto;
    min-inline-size: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .choices[data-layout='grid'] .more { flex: none; }
  .choices[data-layout='grid'] .ladder :global(.rung) { flex-wrap: nowrap; }
  .choices[data-layout='grid'] .ladder :global(.types) { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .choices[data-layout='grid'] .cards { grid-template-columns: minmax(0, 1fr); gap: var(--sp-100); }
    .choices[data-layout='grid'] .card { min-block-size: var(--sp-800); }
  }

  @media (prefers-reduced-motion: reduce) {
    .card, .dot, .tick { transition-duration: var(--dur-instant); }
  }

  :global([data-motion='reduced']) :is(.card, .dot, .tick) { transition-duration: var(--dur-instant); }
</style>
