<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One entry of the hierarchy, at any depth to twelve (L-3) and on any of the three shapes.
  //
  // §4 asks for four variants — `TASK`, `WORK_PACKAGE`, `ACTIVITY` and the collapsed state — and
  // the fourth is not a fourth type: it is whether the children are shown. So `type` says which
  // mark and which indent, and `expansion` says whether this row currently hides anything.
  //
  // It knows the three type names and nothing else about them. Which capabilities each carries is
  // the manifest's answer (`CapabilityGate`), and a row that decided for itself that an
  // activity has no labels would be the hard-coded matrix `domain-model.md` §2's extension example
  // exists to rule out.
  //
  // Built on `ListRow`, so a row that navigates is a link and a row that selects is a button — and
  // the completion mark sits in the leading slot, outside the activation, because ticking an
  // entry off is not a way to open it.

  import type { Snippet } from 'svelte';

  import Icon from './Icon.svelte';
  import IconButton from './IconButton.svelte';
  import ListRow from './ListRow.svelte';
  import ProductTile from './ProductTile.svelte';
  import StateMark from './StateMark.svelte';
  import type { IconName } from './icons/index.ts';
  import { rowIndentOf } from './structure.ts';

  /** Whether this row hides children, shows them, or has none. */
  export type Expansion = 'collapsed' | 'expanded' | 'leaf';

  interface Props {
    /** The item type, as the manifest names it — a string, because the set grows without this client. */
    type: string;
    /** The entry's own words. Resolved content, not a message code: this one is the reader's text. */
    title: string;
    isCompleted?: boolean;
    /** How deep under the collection, for the indent. `domain-model.md` §3.4's `depth`. */
    depth?: number;
    expansion?: Expansion;
    href?: string;
    /**
     * What a plain press on the title does instead of following `href`: opening the entry beside
     * the list (ADR-0061 decision 4). The link keeps its address for a new tab.
     */
    onOpen?: () => void;
    /** Whether this row is the one open beside the list. Announced as current, not only tinted. */
    isCurrent?: boolean;
    /** The name of the control that ticks it off. Required: it is a control, so it has a name. */
    completeLabel: string;
    /** Why completion is unavailable — archived, or a role that may not. There is no boolean. */
    completeDisabledReason?: string;
    /** The name of the control that shows or hides the children. */
    expandLabel?: string;
    /**
     * Whether the row keeps the twist's place. A level keeps it on every row, so the titles of the
     * level line up whether or not a row has children; a list of rows from anywhere - *Today*, a
     * search - opens nothing in place, and the empty place would only push the title in.
     */
    hasTwist?: boolean;
    onToggleComplete?: () => void;
    onToggleExpand?: () => void;
    /** Labels, a badge, a menu. Not part of the row's own activation. */
    trailing?: Snippet;
    /**
     * The state control in the mark's place, where the entry stands on a board or under a
     * workflow: the mark and the column or status chip after it (build-plan §5).
     */
    state?: Snippet;
    /**
     * A change this device made and the server has not yet confirmed: the row carries
     * the `pending` motion role beside a word, so it reads without motion too. Resolved text -
     * "Waiting to be sent" - and absent for an entry the server has.
     */
    pendingLabel?: string;
    /** One line, its end lost: a list nested in a page, where every row keeps the scene's height. */
    isOneLine?: boolean;
    /**
     * A row of a calm table (WB-4): ruled from the next by a hairline inside one region rather
     * than a card with a gap; the title on one line from `medium` up, its whole words on hover.
     */
    isRuled?: boolean;
    /**
     * The entry's key before its title ("SA-7"), where a list mixes collections and the key is
     * what a person quotes. Resolved text; absent where the collection gives no key.
     */
    entryKey?: string;
    /**
     * The row's outline number - "1.1.2", `outlineNumber` in structure.ts - in a column before
     * the indent, where the tree is numbered (scene #s9). Absent, the row draws no column.
     */
    outlineNumber?: string;
    /**
     * The level's colour, one of the ten label tokens: the mark becomes the level's coloured tile
     * on every row, the top included, as scene #s9 draws it. Absent, the grey mark below the top.
     */
    colorToken?: string;
    /** The level's own symbol in its tile, as #s6 draws an epic and a story apart; without it, the type's mark. */
    icon?: IconName;
    /** Whether the title is set bold: the level that holds the others' plan, a phase of scene #s9. */
    hasStrongTitle?: boolean;
    /**
     * The language the title is written in (BCP 47), where the caller knows it: a word breaks at
     * its syllables by that language's rules, not the reader's, and is spoken in it.
     */
    titleLang?: string;
  }

  const {
    type,
    title,
    isCompleted = false,
    depth = 0,
    expansion = 'leaf',
    href,
    onOpen,
    isCurrent = false,
    completeLabel,
    completeDisabledReason,
    expandLabel,
    hasTwist = true,
    onToggleComplete,
    onToggleExpand,
    trailing,
    state,
    pendingLabel,
    isOneLine = false,
    isRuled = false,
    entryKey,
    outlineNumber,
    colorToken,
    icon,
    hasStrongTitle = false,
    titleLang,
  }: Props = $props();

  const indent = $derived(rowIndentOf(depth));

  /**
   * The mark for a type, and the fallback for one this client has never heard of.
   *
   * A type the manifest reports and the icon set has no mark for still gets a row: "tolerant
   * behaviour towards unknown fields" is a binding client requirement (`roadmap.md` phase 5), and
   * refusing to draw an entry because its type is new would be the opposite of tolerant.
   */
  const MARKS: Record<string, IconName> = {
    TASK: 'task',
    WORK_PACKAGE: 'work-package',
    ACTIVITY: 'activity',
  };
  const mark = $derived(MARKS[type] ?? 'circle-check');
</script>

<div class="task-row" style:--depth={indent} data-numbered={outlineNumber !== undefined ? '' : undefined} data-type={type} data-completed={isCompleted ? '' : undefined} data-pending={pendingLabel !== undefined ? '' : undefined} data-one-line={isOneLine ? '' : undefined} data-ruled={isRuled ? '' : undefined} data-strong={hasStrongTitle ? '' : undefined}>
  {#if outlineNumber !== undefined}<span class="number" title={outlineNumber}>{outlineNumber}</span>{/if}
  <ListRow {href} onactivate={onOpen} isSelected={isCurrent} {trailing}>
    {#snippet leading()}
      <!-- The twist first, so the titles of a level line up whether or not a row has children. -->
      {#if hasTwist}
        <span class="twist">
          {#if expansion !== 'leaf' && expandLabel}
            <IconButton
              icon={expansion === 'expanded' ? 'chevron-down' : 'chevron-right'}
              label={expandLabel}
              size="sm"
              onclick={() => onToggleExpand?.()}
            />
          {/if}
        </span>
      {/if}
      <!-- The round mark, a checkbox to a screen reader, because that is what completion is: a
           two-state control announced as checked or not, the same mark on every level (StateMark).
           Its name is announced and not drawn — the title beside it is what the reader sees. -->
      {#if state}
        {@render state()}
      {:else}
        <StateMark
          label={completeLabel}
          checked={isCompleted}
          disabledReason={completeDisabledReason}
          onclick={() => onToggleComplete?.()}
        />
      {/if}
      <!-- The level's mark below the top only: a top-level row is the collection's own kind, and
           its indent and twist already say where a nested one stands. -->
      {#if colorToken}<span class="tile"><ProductTile icon={icon ?? mark} color={colorToken} /></span>
      {:else if depth > 0}<span class="mark" aria-hidden="true"><Icon name={mark} size="sm" /></span>{/if}
    {/snippet}

    {#if entryKey}<span class="key" data-entry-key>{entryKey}</span>{/if}
    <span class="title" lang={titleLang} title={isOneLine || isRuled ? title : undefined}>{title}</span>
    {#if pendingLabel !== undefined}
      <!-- The change is on its way: the mark turns with the `pending` role, the word says why. -->
      <span class="pending"><span class="pending-mark" aria-hidden="true"><Icon name="cloud-upload" size="sm" /></span>{pendingLabel}</span>
    {/if}
  </ListRow>
</div>

<style>
  /* The indent mirrors itself: `padding-inline-start` and not `padding-left`, so a deep entry in
     Arabic is indented from the right. */
  .task-row { padding-inline-start: calc(var(--depth) * var(--sp-300)); }

  .key {
    flex: none;
    margin-inline-end: var(--sp-050);
    white-space: nowrap;
    color: var(--text-secondary);
    font-family: var(--font-mono);
    font-size: var(--fs-075);
    font-variant-numeric: tabular-nums;
  }

  /* In a narrow tree - a phone, a 400 px pane - the step is smaller and stops at the third level:
     deeper rows keep that indent and their type mark says the level (ADR-0061). A container query
     on the tree's width, not a media query: the tree is what has the room or lacks it. The caller
     makes the tree a container; a row on its own is measured against nothing and keeps the step. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a container query cannot read a custom property. */
  @container (inline-size < 600px) {
    .task-row { padding-inline-start: calc(min(var(--depth), 3) * var(--sp-200)); }
  }
  /* A numbered tree: the numbers stand in a column of their own before the indent, so the titles
     of a level line up however long its numbers are (scene #s9). */
  .task-row[data-numbered] {
    display: grid;
    grid-template-columns: var(--layout-level-number) minmax(0, 1fr);
    align-items: center;
    padding-inline-start: 0;
  }
  .task-row[data-numbered] > :global(.row) { margin-inline-start: calc(var(--depth) * var(--sp-300)); }
  /* A numbered row reads by its first line: the number, the marks and the title's first line share
     one line as high as the twist, however many lines the title takes. The title never goes under
     the marks; on a narrow tree only the trailing controls take a second line, under the title. */
  .task-row[data-numbered] { align-items: start; }
  .task-row[data-numbered] > :global(.row) {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: start;
  }
  .task-row[data-numbered] > :global(.row) > :global(.leading),
  .task-row[data-numbered] > :global(.row) > :global(.trailing) { min-block-size: var(--density-control-sm-min); }
  /* The row's air split evenly above and below the twist's line, so a one-line row stands on its
     middle and the number, given the same air, on the same line; a longer title grows downwards. */
  .task-row[data-numbered] { --numbered-air: calc(var(--sp-025) + (var(--sp-500) - var(--density-control-sm-min)) / 2); }
  :global([data-density='compact']) .task-row[data-numbered] { --numbered-air: calc((var(--density-row-height) - var(--density-control-sm-min)) / 2); }
  .task-row[data-numbered][data-one-line] { --numbered-air: calc((var(--sp-400) - var(--density-control-sm-min)) / 2); }
  .task-row[data-numbered] > :global(.row),
  :global([data-density='compact']) .task-row[data-numbered] > :global(.row) {
    min-block-size: var(--density-control-sm-min);
    padding-block: var(--numbered-air);
  }
  /* The title's first line on the twist's middle. The content is no taller than its words: on a
     phone its press still reaches layout.target through ListRow's own hit area, so the trailing
     line does not stand a target's height under a one-line title. */
  .task-row[data-numbered] > :global(.row) > :global(.content) {
    min-block-size: 0;
    padding-block-start: calc((var(--density-control-sm-min) - 1lh) / 2);
  }
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a container query cannot read a custom property. */
  @container (inline-size < 600px) {
    /* The number says the level, so a narrow numbered row drops the indent (scene #s9 at 390). */
    .task-row[data-numbered] > :global(.row) {
      grid-template-columns: auto minmax(0, 1fr);
      margin-inline-start: 0;
    }
    .task-row[data-numbered] > :global(.row) > :global(.trailing) { grid-column: 2; justify-self: start; margin-inline-start: 0; }
  }
  .number {
    padding-block: calc(var(--numbered-air) + var(--bw-hairline));
    line-height: var(--density-control-sm-min);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--text-subtle);
    font-family: var(--font-mono);
    font-size: var(--fs-050);
    font-weight: var(--fw-semibold);
    font-variant-numeric: tabular-nums;
  }

  /* The concept's row: a card of the surface on the canvas, one line high, its corners rounded and
     a gap to the next, so a list reads as entries rather than as lines of a table. */
  .task-row > :global(.row) {
    min-block-size: var(--sp-500);
    padding-block: var(--sp-025);
    padding-inline: var(--sp-050) var(--sp-100);
    border: var(--bw-hairline) solid transparent;
    background: var(--bg-surface);
  }

  /* A list the person made compact (WB-4, E-5): the row as high as the region's density says. */
  :global([data-density='compact']) .task-row > :global(.row) { min-block-size: var(--density-row-height); padding-block: 0; }

  .task-row > :global(.row:hover) { border-color: var(--border-subtle); background: var(--bg-surface); }

  /* One line inside a page: the rows of a table, ruled apart instead of cards with a gap, so a
     part is as high as the scene draws it. */
  .task-row[data-one-line] > :global(.row) {
    min-block-size: var(--sp-400);
    padding-block: 0;
    border-radius: 0;
    border-color: transparent transparent var(--border-subtle);
  }
  .task-row[data-one-line] > :global(.row:hover) { border-color: transparent transparent var(--border-subtle); background: var(--bg-surface-hover); }

  /* A calm table's row (WB-4): square, ruled from the next by a hairline, tinted under the pointer;
     the region around the rows is the caller's. */
  .task-row[data-ruled] > :global(.row) {
    border-radius: 0;
    border-color: transparent transparent var(--border-subtle);
  }
  .task-row[data-ruled] > :global(.row:hover) { border-color: transparent transparent var(--border-subtle); background: var(--bg-surface-hover); }
  /* A numbered table's rule runs under the number too, across the whole line (scene #s9). */
  .task-row[data-ruled][data-numbered] {
    grid-template-columns: calc(var(--layout-level-number) + var(--sp-150)) minmax(0, 1fr);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
    background: var(--bg-surface);
  }
  .task-row[data-ruled][data-numbered] > :global(.row),
  .task-row[data-ruled][data-numbered] > :global(.row:hover) { border-color: transparent; }
  .task-row[data-ruled][data-numbered] .number { padding-inline-start: var(--sp-150); }
  /* The line is one row of the table: under the pointer and while open beside the list it is
     tinted across the number too, not only the part the number stands before. */
  .task-row[data-numbered]:is([data-ruled], [data-one-line]) > :global(.row),
  .task-row[data-numbered]:is([data-ruled], [data-one-line]) > :global(.row:hover) { background: transparent; }
  .task-row[data-numbered]:is([data-ruled], [data-one-line]):hover { background: var(--bg-surface-hover); }
  .task-row[data-numbered]:is([data-ruled], [data-one-line]):has(> :global(.row[data-selected])) { background: var(--accent-primary-subtle); }
  /* One line from a tablet's width, also in a list a panel narrows: the viewport decides (N14). */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width >= 600px) {
    .task-row[data-ruled] .title { display: block; white-space: nowrap; text-overflow: ellipsis; min-inline-size: 0; }
  }
  /* The entry open beside the list: outlined in the brand and tinted, as the concept marks it;
     the outline is what says it in greyscale (rule 3). */
  .task-row > :global(.row[data-selected]) {
    border-color: var(--accent-primary);
    background: var(--accent-primary-subtle);
    box-shadow: none;
  }

  .twist { display: inline-flex; flex: none; width: var(--sp-400); justify-content: center; }
  /* A thumb's target (§7): the twist is layout.target wide where the pointer is coarse. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (pointer: coarse), (width < 600px) {
    .twist { width: var(--layout-target); }
  }
  .mark { display: inline-flex; flex: none; width: var(--sp-300); justify-content: center; }

  .mark { color: var(--text-subtle); }
  .tile { display: inline-flex; flex: none; }

  /* A title takes a few lines and then loses its end: the row is a row, and the whole
     text is on the entry's own page. The prefixed form is what every engine on the browser row
     implements; the standard property stands beside it for the day they take it. */
  .title {
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    overflow: hidden;
    overflow-wrap: anywhere;
    /* A compound word breaks at a syllable, by the title's language, before anywhere. */
    hyphens: auto;
  }

  .task-row[data-strong] .title { font-weight: var(--fw-bold); }

  .task-row[data-one-line] .title { display: block; white-space: nowrap; text-overflow: ellipsis; min-inline-size: 0; }

  /* A change waiting to be sent: the `pending` role on the mark - a continuous indicator with
     no end - and the word beside it, because a pulse alone is a colour argument (rule 3) and is
     stilled under reduced motion (rule 6). Opacity only. */
  .pending {
    display: inline-flex;
    align-items: center;
    gap: var(--sp-050);
    margin-inline-start: var(--sp-100);
    color: var(--text-secondary);
    font-size: var(--fs-075);
  }

  .pending-mark {
    display: inline-flex;
    animation: breathe var(--motion-pending-duration) var(--motion-pending-easing) infinite alternate;
  }

  @keyframes breathe {
    from { opacity: 1; }
    to { opacity: 0.4; }
  }

  @media (prefers-reduced-motion: reduce) {
    .pending-mark { animation: none; }
  }

  :global([data-motion='reduced']) .pending-mark { animation: none; }

  /* Rule 3: a completed entry is not told apart by colour alone — the mark is filled and the words
     are struck, so it reads in greyscale. */
  .task-row[data-completed] .title {
    color: var(--text-subtle);
    text-decoration: line-through;
  }

  /* Tier 1 of §7, every completion: the type mark settles with the `celebration` role - a
     satisfying micro-animation, part of the normal motion system, in transform and opacity alone.
     Under reduced motion the struck title above is the acknowledgement (rule 6). */
  .task-row[data-completed] .mark {
    animation: settle var(--motion-celebration-duration) var(--motion-celebration-easing) both;
  }

  @keyframes settle {
    0% { opacity: 0.4; transform: scale(0.7); }
    60% { opacity: 1; transform: scale(1.15); }
    100% { opacity: 1; transform: scale(1); }
  }

  @media (prefers-reduced-motion: reduce) {
    .task-row[data-completed] .mark { animation: none; }
  }

  :global([data-motion='reduced']) .task-row[data-completed] .mark { animation: none; }
</style>
