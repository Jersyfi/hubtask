<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A list of actions, fully operable from the keyboard (design-system.md §4, Wave 1) - which is
  // the reason the items are data rather than a snippet of children.
  //
  // Roving focus, type-ahead and "which item is the third one" are questions about a list. A menu
  // that took children would have to read them back out of the DOM, and the arithmetic that
  // answers them then could not be tested without a browser. Here it is `rovingIndex` and
  // `typeAheadIndex` in focus.ts, and this component is what turns their answer into a `focus()`.
  //
  // One `tabindex` of 0 among the items and -1 on the rest, per the ARIA authoring practices: the
  // menu is one stop in the page's tab order, and the arrows move within it. `Tab` closes it and
  // moves on, because a menu that swallowed `Tab` would trap a keyboard user in a list of actions
  // they had decided against.

  import type { Snippet } from 'svelte';

  import CheckMark from './CheckMark.svelte';
  import Icon from './Icon.svelte';
  import Kbd from './Kbd.svelte';
  import Reason from './_Reason.svelte';
  import Sheet from './Sheet.svelte';
  import { isCompactWidth, closeName } from './media.ts';
  import { focusReturn, rovingIndex, typeAheadIndex } from './focus.ts';
  import { MENU_ROWS, menuItemRole, menuRuns, openOverlay, type MenuItem } from './overlay.ts';
  import { scrollEdges } from './scrollEdges.ts';
  import type { Placement } from './anchor.ts';

  interface Props {
    /** What the list is called. A menu with no name is a list of verbs with no subject. */
    label: string;
    items: readonly MenuItem[];
    placement?: Placement;
    isOpen?: boolean;
    /** Called with the item's id. The menu closes first: what happens next may take focus itself. */
    onselect?: (id: string) => void;
    trigger: Snippet<[Record<string, unknown>]>;
    /**
     * Something above the items that is not one of them — a menu that belongs to a person names
     * them there.
     *
     * Outside the `menu` role rather than inside it: the children of a menu are its items, and a
     * heading among them is a row the arrows would have to skip. It sits in the surface, above
     * the list, and takes no focus.
     */
    head?: Snippet;
    /**
     * The name of the sheet's close control. The menu opens as a bottom sheet on a phone's width
     * (work-surface concept §7) - a menu drawn at its trigger there runs off the screen - named by
     * this or by the application's `setCloseLabel`.
     */
    closeLabel?: string;
    /** Stays at its trigger on every width: the navigation's own menus, which its concept places. */
    isAnchored?: boolean;
  }

  let {
    label,
    items,
    placement = { side: 'block-end', align: 'start' },
    isOpen = $bindable(false),
    onselect,
    trigger,
    head,
    closeLabel,
    isAnchored = false,
  }: Props = $props();

  // Svelte's own id, not a random one: unique per instance and the same on every render, so a
  // prerendered page is identical between builds and a hydrated one matches its markup.
  const instanceId = $props.id();
  const id = `menu-${instanceId}`;

  let anchor = $state<HTMLElement | null>(null);
  let surface = $state<HTMLElement | null>(null);
  /** The `menu` element itself: what the keyboard walks and what takes focus when it opens. */
  let list = $state<HTMLElement | null>(null);
  let active = $state(-1);
  /** Each item's button by the item's id: what a locked item's reason bubble hangs from. */
  const rows = $state<Record<string, HTMLElement | null>>({});
  /** Opened as a sheet: decided at the moment it opens, as a status's steps are. */
  let isSheet = $state(false);
  let sheetName = $state<string | undefined>(undefined);
  let opener: Element | null = null;

  const labels = $derived(items.map((item) => item.label));
  const runs = $derived(menuRuns(items));

  const triggerProps = $derived({
    'aria-expanded': isOpen,
    'aria-controls': isOpen ? id : undefined,
    'aria-haspopup': 'menu',
    onclick: () => toggle(0),
    onkeydown: (event: KeyboardEvent) => {
      // The arrows open the menu and say where to land, which is what a reader who never touches
      // the pointer expects and what the practices specify. The context-menu key and Shift+F10
      // are the keyboard's right click, and land on the first item.
      if (event.key === 'ArrowDown' || isContextKey(event)) toggle(0);
      else if (event.key === 'ArrowUp') toggle(items.length - 1);
      else return;
      event.preventDefault();
    },
  });

  function toggle(index: number) {
    if (isOpen) {
      close();
      return;
    }
    open(index);
  }

  /**
   * Opens the menu from outside its trigger - a right click on the row it belongs to, a long press,
   * the context-menu key - with the item at `index` focused, as the trigger's own arrows do.
   *
   * Exported rather than left to binding `isOpen`: a menu opened by a binding would have no item
   * focused and no idea where focus should return, and every caller would have to answer both. The
   * surface is still drawn at the trigger, so a menu belongs to one place on the page.
   */
  export function open(index = 0) {
    if (!isOpen) opener = document.activeElement;
    sheetName = isAnchored ? undefined : (closeLabel ?? closeName());
    isSheet = sheetName !== undefined && isCompactWidth();
    active = Math.max(0, Math.min(index, items.length - 1));
    isOpen = true;
  }

  /** The keyboard's right click: the context-menu key, or Shift+F10 where a keyboard has none. */
  const isContextKey = (event: KeyboardEvent) =>
    event.key === 'ContextMenu' || (event.key === 'F10' && event.shiftKey);

  function close(returnFocus = true) {
    if (!isOpen) return;
    isOpen = false;
    active = -1;
    if (returnFocus && !focusReturn(opener)) focusReturn(anchor?.firstElementChild);
  }

  function select(item: MenuItem) {
    if (item.disabledReason !== undefined) return;
    // One of several on or off: the menu stays, so a reader ticks a second without opening it again.
    if (item.kind === 'checkbox') {
      onselect?.(item.id);
      return;
    }
    // Closed before the action runs: what the action does may itself take focus, and a menu still
    // standing over it would be the thing that took it back.
    close();
    onselect?.(item.id);
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.key === 'Tab') {
      close(false);
      return;
    }
    const moved = rovingIndex(event.key, active, items.length);
    const found = moved === null ? typeAheadIndex(event.key, active, labels) : null;
    const next = moved ?? found;
    if (next === null) return;
    active = next;
    event.preventDefault();
  }

  // Focus follows the active index rather than being moved at every call site: there are five
  // places that change it, and four of them would eventually forget.
  $effect(() => {
    if (!isOpen || isSheet || !list || active < 0) return;
    list.querySelectorAll<HTMLElement>(MENU_ROWS)[active]?.focus();
  });

  $effect(() => {
    if (!isOpen || isSheet || !anchor || !surface) return;
    return openOverlay({ layer: 'popover', trigger: anchor, surface, placement, onDismiss: close });
  });
</script>

{#snippet row(item: MenuItem, index: number)}
  {@const locked = item.disabledReason !== undefined}
  <button
    type="button"
    class="item"
    role={menuItemRole(item)}
    aria-checked={item.kind ? item.checked === true : undefined}
    data-checkable={item.kind ? '' : undefined}
    data-destructive={item.isDestructive ? 'true' : undefined}
    tabindex={index === active ? 0 : -1}
    aria-disabled={locked ? 'true' : undefined}
    aria-keyshortcuts={item.shortcut?.aria}
    aria-describedby={[locked ? `${id}-${item.id}-reason` : undefined, item.description ? `${id}-${item.id}-description` : undefined].filter(Boolean).join(' ') || undefined}
    onclick={() => select(item)}
    bind:this={rows[item.id]}
  >
    {#if item.icon}<Icon name={item.icon} size="sm" />{/if}
    <span class="label">{item.label}</span>
    {#if locked}
      <span class="mark" data-reason-mark="" aria-hidden="true"><Icon name="info" size="sm" /></span>
    {:else if item.shortcut}
      <span class="shortcut" aria-hidden="true">{#each item.shortcut.drawn as key (key)}<Kbd size="sm">{key}</Kbd>{/each}</span>
    {/if}
    {#if item.kind === 'checkbox'}
      <span class="check" aria-hidden="true"><CheckMark density="sm" checked={item.checked === true} isUnavailable={locked} /></span>
    {:else if item.kind === 'radio'}
      <span class="check" aria-hidden="true">{#if item.checked}<Icon name="check" size="sm" />{/if}</span>
    {/if}
    {#if item.description}<span id={`${id}-${item.id}-description`} class="description">{item.description}</span>{/if}
  </button>
{/snippet}

<span class="anchor" bind:this={anchor}>
  {@render trigger(triggerProps)}
</span>
{#if isSheet && sheetName !== undefined}
  <Sheet
    bind:isOpen
    title={label}
    closeLabel={sheetName}
    layer="popover"
    {items}
    onClose={() => { isSheet = false; active = -1; }}
    onselect={(id) => onselect?.(id)}
  />
{:else if isOpen}
  <div class="surface" bind:this={surface}>
    {#if head}<div class="head">{@render head()}</div>{/if}
    <!-- The frame the list scrolls in, and where its shades are drawn. -->
    <div class="frame">
  <!-- The keydown listener is on the list rather than on each item: the arrows are a property of
       the menu, and one handler cannot disagree with itself. -->
  <div
    {id}
    class="menu"
    role="menu"
    aria-label={label}
    tabindex="-1"
    bind:this={list}
    onkeydown={onKeydown}
    {@attach scrollEdges}
  >
    <!-- A named run is a group labelled by its heading, so a screen reader says the name the eye
         reads; a set of radio items among plain ones is a group of its own (APG menu), one chosen
         within it. The items stay in one list for the arrows and type-ahead. -->
    {#each runs as run (run.items[0]?.item.id)}
      {#if run.hasSeparatorBefore}
        <hr class="separator" />
      {/if}
      {#if run.heading}
        {@const headId = `${id}-${run.items[0]?.item.id}-group`}
        <div class="group" role="group" aria-labelledby={headId}>
          <p class="group-heading" id={headId} aria-hidden="true">{run.heading}</p>
          {#each run.items as { item, index } (item.id)}{@render row(item, index)}{/each}
        </div>
      {:else if run.isGroup}
        <div role="group" class="run">
          {#each run.items as { item, index } (item.id)}{@render row(item, index)}{/each}
        </div>
      {:else}
        {#each run.items as { item, index } (item.id)}{@render row(item, index)}{/each}
      {/if}
    {/each}
    </div>
    </div>
    <!-- The reasons are bubbles at their items (design-system.md §4, case 2), drawn beside the list
         rather than in it: inside an item a bubble's words would join its name, and the children of
         a menu are its items. Inside the surface, so a press on one is not a press outside it. -->
    {#each items as item (item.id)}
      {#if item.disabledReason !== undefined}
        <Reason
          id={`${id}-${item.id}-reason`}
          text={item.disabledReason}
          control={rows[item.id] ?? null}
          placement={{ side: 'inline-end', align: 'start' }}
        />
      {/if}
    {/each}
  </div>
{/if}

<style>
  .anchor { display: inline-flex; }

  /* The surface is what is anchored and drawn; the list inside it is what the keyboard walks. */
  .surface {
    position: fixed;
    /* Anchored to a trigger and dismissed by it: the `popover` rank, from tokens.json. */
    z-index: var(--z-popover);
    display: flex;
    flex-direction: column;
    min-width: var(--sp-1000);
    /* As wide as its longest item rather than as wide as the room left beside the trigger: an
       anchor near an edge would otherwise squeeze the list into a column of broken words, and a
       surface that overflows instead is what lets the engine flip it to the side with room. Where
       no side holds it, the last resort in anchor.ts centres it on the trigger, gives it the
       larger side's room in place of this height, and lets it scroll. */
    width: max-content;
    max-inline-size: min(var(--layout-menu-max), calc(100vw - 2 * var(--sp-050)));
    max-height: 60vh;
    margin: var(--sp-050);
    padding: var(--sp-050);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    /* Drawn where its trigger is, so it would inherit a current row's weight and a row's single
       line: items are regular, and its words wrap. */
    font-weight: var(--fw-regular);
    white-space: normal;
    background: var(--bg-raised);
    box-shadow: var(--shadow-overlay);
    animation: open var(--motion-attach-duration) var(--motion-attach-easing) both;
  }

  /* A list taller than its room scrolls inside the surface, never the surface itself: Chromium
     lays an anchored overlay in the top layer out again on its own scroll, and the surface's scroll
     springs back by the difference between its tried sizes - the item scrolled to slides away
     under the pointer. The frame around it does not scroll and carries the shades at an edge with
     more to come (scrollEdges.css). It reaches over the surface's padding to its border, its corners
     the border's inner ones, and clips the scrollbar to them: a shade that stopped at the padding
     left a strip of bare surface between its darkest row and the border, which read as a line. */
  .frame {
    position: relative;
    display: flex;
    flex-direction: column;
    min-block-size: 0;
    margin: calc(-1 * var(--sp-050));
    overflow: clip;
    border-radius: calc(var(--r-lg) - var(--bw-hairline));
  }

  /* Below a head, the frame starts under the head's hairline, not over it. */
  .head + .frame {
    margin-block-start: 0;
    border-start-start-radius: 0;
    border-start-end-radius: 0;
  }

  .menu {
    display: flex;
    flex-direction: column;
    min-block-size: 0;
    padding: var(--sp-050);
    overflow: auto;
    scrollbar-gutter: var(--scrollbar-gutter);
    overscroll-behavior: contain;
  }

  .run { display: flex; flex-direction: column; }

  /* Above the items and not among them: a hairline under it, and it takes no focus. */
  /* A heading longer than the menu is wide wraps inside it, between words where it can and inside
     one where it must: the menu never scrolls sideways for its heading. */
  .head {
    min-inline-size: 0;
    overflow-wrap: anywhere;
    padding: var(--sp-100) var(--sp-150);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
    margin-block-end: var(--sp-050);
  }

  /* A label rather than a person: the words alone, as a section head is set, with no line. */
  .head:has(> :global([data-menu-label])) {
    padding: calc(var(--sp-050) + var(--sp-025)) var(--sp-100) var(--sp-025);
    border-block-end: 0;
    margin-block-end: 0;
  }

  .menu:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  .item {
    display: grid;
    grid-template-columns: auto 1fr auto;
    align-items: center;
    gap: var(--density-row-gap);
    /* Set as the sidebar's rows are (design-system.md §11.3), a step under a field's text: a menu
       opened from a row reads as that row's, not as a form. */
    padding: calc(var(--density-row-block) - var(--sp-025)) var(--sp-100);
    border: var(--bw-hairline) solid transparent;
    border-radius: var(--r-sm);
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    font-size: var(--fs-090);
    text-align: start;
    cursor: pointer;
    /* Under a thumb the row grows to the target (the spacious density's small control). */
    min-block-size: var(--density-control-sm-min);
    /* The minimum above replaces the content's own as a flex item's floor: an item that could
       shrink is squeezed to it once the list is taller than its room, and its second line runs over
       the next item. The list scrolls instead. */
    flex-shrink: 0;
  }

  .item:hover { background: var(--bg-surface-hover); }

  /* Rule 5, and the reason the ring is worth checking here in particular: with roving focus the
     ring is the only thing that says which item the arrows are on. */
  .item:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  .item[data-destructive='true'] { color: var(--text-danger); }

  .item[aria-disabled='true'] { color: var(--text-subtle); cursor: not-allowed; }
  .item[aria-disabled='true']:hover { background: transparent; }

  .label { grid-column: 2; overflow-wrap: anywhere; }

  /* A locked item keeps its one line: the ⓘ at its end says there is a reason, and the reason is
     the bubble's, never a line under the label. */
  .mark {
    grid-column: 3;
    grid-row: 1;
    display: inline-flex;
    color: var(--text-subtle);
  }

  /* The item's keys at its end, on its first line, in the mark's column. */
  .shortcut {
    grid-column: 3;
    grid-row: 1;
    display: inline-flex;
    gap: var(--sp-025);
    padding-inline-start: var(--sp-200);
  }

  /* A choice's mark at the item's end, as a status menu's tick: a column of its own, so the ⓘ of a
     locked choice stands before it and every label starts at one line. A radio's tick is the
     brand's colour; an unticked radio keeps the room. */
  .item[data-checkable] { grid-template-columns: auto 1fr auto auto; }
  .check {
    grid-column: 4;
    grid-row: 1;
    display: inline-grid;
    place-items: center;
    inline-size: var(--fs-100);
    color: var(--text-brand);
  }
  /* Whole and wrapped, never cut: the words are what tells two such items apart. */
  .description {
    grid-column: 2;
    color: var(--text-secondary);
    font-size: var(--fs-075);
    overflow-wrap: anywhere;
  }

  /* A named run stands in the list as its items do: the group is for a screen reader alone. */
  .group { display: contents; }

  /* A group's name, set as a section's head: small, spaced capitals in the subtle tone. */
  .group-heading {
    margin: 0;
    padding: var(--sp-100) var(--sp-100) var(--sp-050);
    color: var(--text-subtle);
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    /* design-system-lint-ignore: tracking in em follows the type step it spaces */
    letter-spacing: var(--ls-caps);
    text-transform: uppercase;
  }

  .separator {
    margin: var(--sp-050) 0;
    border: none;
    border-top: var(--bw-hairline) solid var(--border-subtle);
  }

  /* Opacity alone, because a `transform` here is a trap. `animation-fill-mode:
     both` leaves the last keyframe standing, and a `transform: none` keyframe computes to an
     identity *matrix* rather than to `none` - which still makes the element a containing block for
     every `position: fixed` descendant. A popover opened from inside this one is then laid out in
     its box and clipped by its `overflow`. Rule 6 allows both properties; only one of them is safe
     for a surface that other overlays are opened from. */
  @keyframes open {
    from { opacity: 0; }
    to { opacity: 1; }
  }

  @media (prefers-reduced-motion: reduce) {
    .menu { animation: none; }
  }

  :global([data-motion='reduced']) .menu { animation: none; }
</style>
