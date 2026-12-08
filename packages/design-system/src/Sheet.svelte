<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A bottom sheet on compact (design-system.md §4, wave 5; the navigation concept's §9): the
  // view bar's views, the context sheet of a long press, *New*, the account. A modal dialog
  // rising from the bottom, with a grabber, a heading and *Close* - every sheet has both - over a
  // scrim; `Escape` and a press on the scrim close it, and the focus goes back where it was.
  //
  // A list of actions is `items` (page-system §4.4): one row each, the destructive one in the
  // danger colour and never the first focused.
  //
  // **One height for every sheet**: as tall as what it holds, at most 85 % of the screen; beyond
  // that its body scrolls under a head that stays. Every sheet has its grabber, and pulling it down
  // closes the sheet; with `grabLabel` the grabber is also a button that closes it.
  import { untrack, type Snippet } from 'svelte';

  import CheckMark from './CheckMark.svelte';
  import Icon from './Icon.svelte';
  import IconButton from './IconButton.svelte';
  import Reason from './_Reason.svelte';
  import type { IconName } from './icons/index.ts';
  import { escapeHandler, focusReturn } from './focus.ts';
  import { layers, type DismissibleLayer } from './layers.ts';
  import { closeName } from './media.ts';
  import { MENU_ROWS, menuItemRole, menuRuns, type MenuItem } from './overlay.ts';
  import { scrollEdges } from './scrollEdges.ts';

  interface Props {
    /** The heading and the dialog's name: "Views", "Create under Team". */
    title: string;
    closeLabel: string;
    /** The mark of the thing the sheet is about, before its heading: a long press's row. */
    icon?: IconName;
    isOpen?: boolean;
    onClose?: () => void;
    /** The grabber's name; given, the grabber is a button that closes the sheet as a pull does. */
    grabLabel?: string;
    /** A list of actions instead of a body: one row each, closing the sheet before it runs. */
    items?: readonly MenuItem[];
    onselect?: (id: string) => void;
    /** The buttons at its foot - *Clear* and *Show 9 people*. */
    actions?: Snippet;
    children?: Snippet;
    /**
     * What `Escape` ranks it as (layers.ts). A popover or a menu that became a sheet keeps the popover's
     * rank: opened from inside a dialog, it is what `Escape` closes first, not the dialog.
     */
    layer?: DismissibleLayer;
  }

  let {
    title,
    closeLabel,
    icon,
    isOpen = $bindable(false),
    onClose,
    grabLabel,
    items,
    onselect,
    actions,
    children,
    layer = 'overlay',
  }: Props = $props();

  const instanceId = $props.id();
  const titleId = `sheet-${instanceId}`;
  let node = $state<HTMLDialogElement | null>(null);
  /** Each action row by its item's id: what a locked row's reason bubble hangs from. */
  const rows = $state<Record<string, HTMLElement | null>>({});
  let opener: Element | null = null;

  /** Where a pull began and how far it has gone; a quarter of the sheet decides. */
  let pullFrom: number | null = null;
  let pulled = 0;
  /** A pull ends in a click on the grabber; that click is the pull's, not a press of its own. */
  let wasPulled = false;

  function close() {
    isOpen = false;
  }

  /** This instance closed the element: the close event that follows is its echo (as `Dialog`). */
  let isClosedHere = false;
  function shut(element: HTMLDialogElement) {
    if (!element.open) return;
    isClosedHere = true;
    element.close();
  }

  function grab(event: PointerEvent) {
    pullFrom = event.clientY;
    pulled = 0;
    (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
  }

  function pull(event: PointerEvent) {
    if (pullFrom !== null) pulled = event.clientY - pullFrom;
  }

  function letGo(event: PointerEvent) {
    if (pullFrom === null) return;
    (event.currentTarget as HTMLElement).releasePointerCapture(event.pointerId);
    pullFrom = null;
    const reach = (node?.getBoundingClientRect().height ?? 0) / 4;
    wasPulled = pulled !== 0;
    if (pulled > reach) close();
    pulled = 0;
  }

  function choose(item: MenuItem) {
    if (item.disabledReason !== undefined) return;
    // One of several on or off: the sheet stays, as the anchored menu does.
    if (item.kind === 'checkbox') {
      onselect?.(item.id);
      return;
    }
    close();
    onselect?.(item.id);
  }

  $effect(() => {
    const sheet = node;
    if (!sheet) return;
    if (!isOpen) {
      shut(sheet);
      return;
    }
    opener = document.activeElement;
    if (!sheet.open) sheet.showModal();
    // A list of actions is a menu: focus starts on its first row, not on the grabber or the close
    // button, so the arrows move among the rows at once - never on a destructive one.
    if (untrack(() => (items?.length ?? 0) > 0)) {
      const rows = [...sheet.querySelectorAll<HTMLElement>(MENU_ROWS)];
      (rows.find((row) => !row.hasAttribute('data-destructive') && row.getAttribute('aria-disabled') !== 'true') ?? rows[0])?.focus();
    }
    const handle = layers.open(untrack(() => layer), close);
    const onKeydown = escapeHandler();
    document.addEventListener('keydown', onKeydown);
    return () => {
      document.removeEventListener('keydown', onKeydown);
      handle.release();
      shut(sheet);
      focusReturn(opener);
      onClose?.();
    };
  });

  /** Up, Down, Home and End move among the action rows, the ends wrapping round. */
  function moveAmongItems(event: KeyboardEvent): void {
    const rows = [...(event.currentTarget as HTMLElement).querySelectorAll<HTMLElement>(MENU_ROWS)];
    const at = rows.indexOf(document.activeElement as HTMLElement);
    const to = event.key === 'ArrowDown' ? (at + 1) % rows.length
      : event.key === 'ArrowUp' ? (at - 1 + rows.length) % rows.length
        : event.key === 'Home' ? 0
          : event.key === 'End' ? rows.length - 1 : -1;
    if (to < 0 || rows.length === 0) return;
    event.preventDefault();
    rows[to]?.focus();
  }
</script>

<!-- One row of a list of actions: a menu item, or a choice heard as checked with its mark at the end. -->
{#snippet itemRow(item: MenuItem)}
  {@const locked = item.disabledReason !== undefined}
  <li role="none">
    <button
      type="button"
      role={menuItemRole(item)}
      aria-checked={item.kind ? item.checked === true : undefined}
      class="item"
      data-destructive={item.isDestructive ? '' : undefined}
      data-separated={item.hasSeparatorBefore && !item.groupHeading ? '' : undefined}
      aria-disabled={locked ? 'true' : undefined}
      aria-describedby={[locked ? `${titleId}-${item.id}` : undefined, item.description ? `${titleId}-${item.id}-description` : undefined].filter(Boolean).join(' ') || undefined}
      onclick={() => choose(item)}
      bind:this={rows[item.id]}
    >
      {#if item.icon}<Icon name={item.icon} size="sm" />{/if}
      <span class="item-text">
        <span class="label">{item.label}</span>
        {#if item.description}<span class="description" id={`${titleId}-${item.id}-description`}>{item.description}</span>{/if}
      </span>
      {#if locked}<span class="mark" data-reason-mark="" aria-hidden="true"><Icon name="info" size="sm" /></span>{/if}
      {#if item.kind === 'checkbox'}
        <span class="check" aria-hidden="true"><CheckMark checked={item.checked === true} isUnavailable={locked} /></span>
      {:else if item.kind === 'radio'}
        <span class="check" aria-hidden="true">{#if item.checked}<Icon name="check" size="sm" />{/if}</span>
      {/if}
    </button>
  </li>
{/snippet}

<dialog
  class="sheet"
  bind:this={node}
  aria-labelledby={titleId}
  oncancel={(event) => event.preventDefault()}
  onclose={(event) => {
    // A task after the element closed: the echo of this sheet's own close is ignored; any other
    // counts only while the element is still closed, as it may have opened again in between.
    if (isClosedHere) isClosedHere = false;
    else if (!event.currentTarget.open) close();
  }}
  onclick={(event) => {
    if (event.target === node) close();
  }}
>
  <div class="panel">
    {#if grabLabel !== undefined}
      <button
        type="button"
        class="grabber"
        aria-label={grabLabel}
        onclick={() => {
          if (wasPulled) wasPulled = false;
          else close();
        }}
        onpointerdown={grab}
        onpointermove={pull}
        onpointerup={letGo}
        onpointercancel={letGo}
      >
        <span class="grip"></span>
      </button>
    {:else}
      <span class="grabber" aria-hidden="true" onpointerdown={grab} onpointermove={pull} onpointerup={letGo} onpointercancel={letGo}><span class="grip"></span></span>
    {/if}
    <header class="head">
      <h2 class="title" id={titleId}>{#if icon}<Icon name={icon} size="sm" />{/if}{title}</h2>
      <!-- A thumb's target (§9: 44 px): the regular size, not the small one. -->
      <IconButton icon="x" label={closeName() ?? closeLabel} tone="subtle" onclick={() => close()} />
    </header>
    <!-- The frames the body and a list of actions scroll in, and where their shades are drawn. -->
    <div class="frame">
    <div class="body" {@attach scrollEdges}>
      {#if items}
        <!-- A list of actions is the menu it stands for on a phone: its rows are menu items, the
             arrows move between them as in the anchored menu (WAI-ARIA menu pattern). -->
        <div class="frame items-frame">
        <ul class="items" role="menu" aria-labelledby={titleId} onkeydown={moveAmongItems} {@attach scrollEdges}>
          <!-- A named run is a group labelled by its heading, and a set of radio items among plain
               ones a group of its own, as in the anchored menu. -->
          {#each menuRuns(items) as run (run.items[0]?.item.id)}
            {#if run.heading}
              {@const headId = `${titleId}-${run.items[0]?.item.id}-group`}
              <li role="none" class="group">
                <ul role="group" class="group" aria-labelledby={headId}>
                  <li role="none"><span class="group-heading" id={headId} data-separated={run.hasSeparatorBefore ? '' : undefined} aria-hidden="true">{run.heading}</span></li>
                  {#each run.items as { item } (item.id)}{@render itemRow(item)}{/each}
                </ul>
              </li>
            {:else if run.isGroup}
              <li role="none">
                <ul role="group" class="run">
                  {#each run.items as { item } (item.id)}{@render itemRow(item)}{/each}
                </ul>
              </li>
            {:else}
              {#each run.items as { item } (item.id)}{@render itemRow(item)}{/each}
            {/if}
          {/each}
        </ul>
        <!-- A locked row's reason is a bubble above it on a tap or on focus (design-system.md §4,
             case 2), across the screen with its tip on the row's ⓘ, as in the anchored menu: beside
             the list, so its words never join the row's name, and inside the sheet, so a tap on it
             does not reach the scrim. -->
        {#each items as item (item.id)}
          {#if item.disabledReason !== undefined}
            <Reason
              id={`${titleId}-${item.id}`}
              text={item.disabledReason}
              control={rows[item.id] ?? null}
              aim={rows[item.id]?.querySelector<HTMLElement>('[data-reason-mark]') ?? null}
              isFullWidth
            />
          {/if}
        {/each}
        </div>
      {/if}
      {@render children?.()}
    </div>
    </div>
    {#if actions}<footer class="actions">{@render actions()}</footer>{/if}
  </div>
</dialog>

<style>
  /* In the top layer as a modal dialog: no z-index, the overlay rank decides what Escape reaches. */
  .sheet {
    inline-size: 100%;
    max-inline-size: 100%;
    max-block-size: 85%;
    margin: auto 0 0;
    padding: 0;
    border: 0;
    border-start-start-radius: var(--layout-sheet-radius);
    border-start-end-radius: var(--layout-sheet-radius);
    background: var(--bg-raised);
    box-shadow: var(--shadow-overlay);
    color: var(--text-primary);
    /* A dialog inherits from where it is mounted: a row's nowrap would widen the sheet past the screen. */
    white-space: normal;
    overflow: hidden;
    animation: rise var(--motion-entrance-duration) var(--motion-entrance-easing) both;
  }

  @keyframes rise {
    from { transform: translateY(100%); }
    to { transform: none; }
  }

  /* The head and the foot stay; only the body scrolls once the sheet is at its most. */
  /* The margin again where it is open: a page's flow spacing (`.page > * + *`) reaches a sheet that
     stands among its children and pushed it to the top. */
  .sheet[open] { display: flex; flex-direction: column; margin: auto 0 0; }
  .panel { flex: 1 1 auto; min-block-size: 0; box-sizing: border-box; }
  .frame { position: relative; display: flex; flex-direction: column; min-block-size: 0; }
  .panel > .frame { flex: 1 1 auto; }
  .body { flex: 1 1 auto; min-block-size: 0; overflow: auto; scrollbar-gutter: var(--scrollbar-gutter); }
  /* A list of actions is the scroller itself, so the menu stands inside the screen, not only its body. */
  .body:has(> .items-frame) { display: flex; flex-direction: column; }
  .items-frame { flex: 0 1 auto; }
  .run { display: flex; flex-direction: column; margin: 0; padding: 0; list-style: none; }
  .items { flex: 0 1 auto; min-block-size: 0; overflow: auto; scrollbar-gutter: var(--scrollbar-gutter); }
  /* The frames reach the sheet's sides, and its foot where nothing stands below, and the panel's
     padding moves inside the scroller: a shade runs edge to edge instead of stopping hard at the
     padding line. */
  .panel > .frame { margin-inline: calc(-1 * var(--sp-150)); }
  .panel > .frame > .body { padding-inline: var(--sp-150); }
  .panel > .frame:last-child { margin-block-end: calc(-1 * (var(--sp-250) + env(safe-area-inset-bottom, 0))); }
  .panel > .frame:last-child > .body { padding-block-end: calc(var(--sp-250) + env(safe-area-inset-bottom, 0)); }
  .body > .items-frame { margin-inline: calc(-1 * var(--sp-150)); }
  .items-frame > .items { padding-inline: var(--sp-150); }

  .sheet::backdrop { background: var(--bg-scrim); }

  .panel {
    display: flex;
    flex-direction: column;
    padding: var(--sp-100) var(--sp-150) calc(var(--sp-250) + env(safe-area-inset-bottom, 0));
  }

  /* The whole strip above the head is the grabber, so a thumb finds it anywhere along the edge. */
  .grabber {
    align-self: stretch;
    display: grid;
    place-items: center;
    padding: var(--sp-050) var(--sp-200) var(--sp-100);
    margin: 0;
    border: 0;
    border-radius: var(--r-sm);
    background: none;
    cursor: grab;
    touch-action: none;
  }

  /* A thumb's target (§7): the grabber that closes is layout.target tall where the pointer is coarse. */
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (pointer: coarse), (width < 600px) {
    button.grabber { min-block-size: var(--layout-target); padding-block: 0; }
  }

  .grabber .grip {
    display: block;
    inline-size: var(--layout-sheet-grabber);
    block-size: var(--layout-sheet-grabberheight);
    border-radius: var(--r-full);
    background: var(--border-strong);
  }

  .grabber:focus-visible,
  .item:focus-visible {
    outline: var(--bw-ring) solid var(--focus-ring);
    outline-offset: var(--sp-025);
  }

  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--sp-100);
    margin: 0 var(--sp-050) var(--sp-100);
  }

  .title {
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    margin: 0;
    font-family: var(--font-ui);
    font-size: var(--fs-200);
    font-weight: var(--fw-semibold);
  }

  .body :global(ul) {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  /* The sheet is the surface: its rows stand plain, without a card or a hairline between them,
     and a second list is set off by one hairline (the navigation concept's phone screens). */
  .body :global(.row[data-size='touch']) {
    border-block-end: 0;
    border-radius: var(--layout-nav-radius);
  }

  .body :global(ul:has(> .row) + ul:has(> .row)) {
    margin-block-start: var(--sp-050);
    padding-block-start: var(--sp-050);
    border-block-start: var(--bw-hairline) solid var(--border-subtle);
  }

  .items { margin: 0; padding: 0; list-style: none; }

  .item {
    display: flex;
    align-items: center;
    gap: var(--sp-150);
    inline-size: 100%;
    min-block-size: var(--density-control-md-min);
    padding: var(--sp-150) 0;
    border: 0;
    border-block-start: var(--bw-hairline) solid var(--border-subtle);
    background: none;
    color: var(--text-primary);
    font: inherit;
    font-size: var(--fs-200);
    text-align: start;
    cursor: pointer;
  }

  .item[data-separated] { border-block-start-color: var(--border-default); }
  /* A named run stands in the list as its rows do: the group is for a screen reader alone. */
  .group { display: contents; }
  /* A group's name above its first row, set as a section's head: small, spaced capitals. */
  /* The group's divider stands above its name, not between the name and its first row. */
  .group-heading[data-separated] { border-block-start: var(--bw-hairline) solid var(--border-default); }
  .group-heading {
    display: block;
    padding: var(--sp-150) var(--sp-100) var(--sp-050);
    color: var(--text-subtle);
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    /* design-system-lint-ignore: tracking in em follows the type step it spaces */
    letter-spacing: var(--ls-caps);
    text-transform: uppercase;
  }
  .item[data-destructive] { color: var(--text-danger); }
  .item[aria-disabled='true'] { color: var(--text-subtle); cursor: not-allowed; }
  .item-text { display: flex; flex: 1 1 auto; flex-direction: column; gap: var(--sp-025); min-inline-size: 0; overflow-wrap: anywhere; }
  /* Whole and wrapped, never cut. */
  .description { font-size: var(--fs-075); color: var(--text-secondary); }
  /* The ⓘ at the row's end: there is a reason, and a tap says it. */
  .mark { display: inline-flex; flex: none; color: var(--text-subtle); }
  /* A choice's mark at the row's end, as in the anchored menu. */
  .check { display: inline-grid; flex: none; place-items: center; min-inline-size: var(--fs-100); color: var(--text-brand); }

  .actions { display: flex; gap: var(--sp-150); margin-block-start: var(--sp-150); }
  .actions :global(> :last-child) { flex: 1; }

  @media (prefers-reduced-motion: reduce) {
    .sheet { animation: none; }
  }

  :global([data-motion='reduced']) .sheet { animation: none; }
</style>
