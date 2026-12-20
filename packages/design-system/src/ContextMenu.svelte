<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A menu opened at a point rather than at a trigger: a right click, a long press or Shift+F10 on
  // something that is no element of its own - an object on a board. The point is a zero box laid
  // out by `rectAnchor`, and the surface takes `openOverlay` as `Menu` does: a place in the layers'
  // register, `Escape`, a press outside. The keys are `Menu`'s: arrows, Home, End, type-ahead; Tab
  // closes it and moves on. On a phone's width it is a sheet from the foot, as `Menu` is. Given a
  // `room` - a canvas's room between its islands - it stays inside that element's box: opened lower
  // or further along than the room holds, it moves up and back, and a menu taller than the room
  // scrolls inside it (`pointWithin`).
  import Icon from './Icon.svelte';
  import Kbd from './Kbd.svelte';
  import Sheet from './Sheet.svelte';
  import { holdBlockSize, pointWithin, rectAnchor } from './anchor.ts';
  import { focusReturn, rovingIndex, typeAheadIndex } from './focus.ts';
  import { closeName, isCompactWidth } from './media.ts';
  import { MENU_ROWS, menuItemRole, menuRuns, openOverlay, type MenuItem } from './overlay.ts';

  interface Props {
    /** What the menu is called: whose acts these are. */
    label: string;
    /** Whether the name stands above the items as their head, a small one, outside the list the arrows walk. */
    isLabelShown?: boolean;
    items: readonly MenuItem[];
    /** Where it opens, in viewport pixels. */
    point: { x: number; y: number };
    isOpen: boolean;
    /** Called with the item's id. The menu closes first: what happens next may take focus itself. */
    onselect: (id: string) => void;
    /** Called by Escape, a press outside, Tab and every choice. */
    onClose: () => void;
    /**
     * Whether a key opened it (Shift+F10, the menu key): its first item wears the keyboard's ring.
     * Opened by a pointer - a right click, a long press, a drag let go - it takes the focus without
     * it until a key moves it, as `Popover` does.
     */
    isByKeyboard?: boolean;
    /** The element whose box the menu stays inside; without it, the viewport. */
    room?: HTMLElement | null;
  }

  const { label, isLabelShown = false, items, point, isOpen, onselect, onClose, isByKeyboard = false, room = null }: Props = $props();
  const uid = $props.id();
  const id = `context-menu-${uid}`;

  let host = $state<HTMLElement | null>(null);
  let surface = $state<HTMLElement | null>(null);
  let list = $state<HTMLElement | null>(null);
  let active = $state(0);
  let opener: Element | null = null;
  /** Opened by a pointer, its first item takes the focus without the keyboard's ring, until a key moves it. */
  let isPointed = false;
  const labels = $derived(items.map((item) => item.label));
  const isSheet = $derived(isOpen && isCompactWidth() && closeName() !== undefined);

  $effect(() => {
    if (!isOpen) return;
    opener = document.activeElement;
    isPointed = !isByKeyboard;
    active = 0;
  });

  function close(returnFocus = true) {
    onClose();
    if (returnFocus) focusReturn(opener);
  }

  function select(item: MenuItem) {
    if (item.disabledReason !== undefined) return;
    close();
    onselect(item.id);
  }

  function onKeydown(event: KeyboardEvent) {
    if (event.key === 'Tab') {
      close(false);
      return;
    }
    const next = rovingIndex(event.key, active, items.length) ?? typeAheadIndex(event.key, active, labels);
    if (next === null) return;
    isPointed = false;
    active = next;
    event.preventDefault();
  }

  $effect(() => {
    if (!isOpen || isSheet || !list) return;
    list.querySelectorAll<HTMLElement>(MENU_ROWS)[active]?.focus(isPointed ? { focusVisible: false } : undefined);
  });

  $effect(() => {
    const at = host;
    const panel = surface;
    if (!isOpen || isSheet || !at || !panel) return;
    const anchor = rectAnchor(at);
    let opensAt = point;
    let release = () => {};
    if (room) {
      // Held to the room and measured before it is tied, so the engine's first place is inside it.
      const within = room.getBoundingClientRect();
      const style = getComputedStyle(panel);
      const px = (value: string) => Number.parseFloat(value) || 0;
      release = holdBlockSize(panel, within.height - px(style.marginBlockStart) - px(style.marginBlockEnd));
      const box = panel.getBoundingClientRect();
      const size = { width: box.width + px(style.marginInlineStart) + px(style.marginInlineEnd), height: box.height + px(style.marginBlockStart) + px(style.marginBlockEnd) };
      opensAt = pointWithin(point, size, within, getComputedStyle(room).direction === 'rtl' ? 'rtl' : 'ltr');
    }
    // design-system-lint-ignore: a viewport box, measured from the viewport's left as the browser gives it.
    anchor.place({ top: opensAt.y, left: opensAt.x, width: 0, height: 0 });
    const shut = openOverlay({ layer: 'popover', trigger: anchor.element, surface: panel, placement: { side: 'block-end', align: 'start' }, onDismiss: () => close() });
    return () => {
      shut();
      release();
      anchor.release();
    };
  });
</script>

<!-- The viewport's box the point is read in; it draws and takes nothing. -->
<span class="host" bind:this={host} aria-hidden="true"></span>
{#if isSheet}
  <Sheet isOpen title={label} closeLabel={closeName() ?? ''} layer="popover" {items} onClose={() => close()} onselect={(chosen) => onselect(chosen)} />
{:else if isOpen}
  <div class="surface" bind:this={surface} data-context-menu>
    {#if isLabelShown}<p class="head" aria-hidden="true">{label}</p>{/if}
    <div {id} class="menu" role="menu" aria-label={label} tabindex="-1" bind:this={list} onkeydown={onKeydown}>
      {#snippet row(item: MenuItem, index: number)}
        <button
          type="button"
          class="item"
          role={menuItemRole(item)}
          aria-checked={item.kind ? item.checked === true : undefined}
          data-destructive={item.isDestructive ? 'true' : undefined}
          tabindex={index === active ? 0 : -1}
          aria-disabled={item.disabledReason !== undefined ? 'true' : undefined}
          aria-keyshortcuts={item.shortcut?.aria}
          aria-describedby={[item.disabledReason !== undefined ? `${id}-${item.id}-reason` : undefined, item.description ? `${id}-${item.id}-description` : undefined].filter(Boolean).join(' ') || undefined}
          onclick={() => select(item)}
        >
          {#if item.icon}<Icon name={item.icon} size="sm" />{/if}
          <span class="label">{item.label}</span>
          {#if item.shortcut}
            <span class="shortcut" aria-hidden="true">{#each item.shortcut.drawn as key (key)}<Kbd size="sm">{key}</Kbd>{/each}</span>
          {:else if item.kind === 'radio' && item.checked}
            <span class="tick" aria-hidden="true"><Icon name="check" size="sm" /></span>
          {/if}
          {#if item.description}<span id={`${id}-${item.id}-description`} class="description">{item.description}</span>{/if}
          {#if item.disabledReason !== undefined}<span id={`${id}-${item.id}-reason`} class="reason">{item.disabledReason}</span>{/if}
        </button>
      {/snippet}
      <!-- A named run is a group labelled by its heading (Menu does the same). -->
      {#each menuRuns(items) as run (run.items[0]?.item.id)}
        {#if run.hasSeparatorBefore}<hr class="separator" />{/if}
        {#if run.heading}
          {@const headId = `${id}-${run.items[0]?.item.id}-group`}
          <div class="group" role="group" aria-labelledby={headId}>
            <p class="head" id={headId} aria-hidden="true">{run.heading}</p>
            {#each run.items as each (each.item.id)}{@render row(each.item, each.index)}{/each}
          </div>
        {:else if run.isGroup}
          <div class="run" role="group">
            {#each run.items as each (each.item.id)}{@render row(each.item, each.index)}{/each}
          </div>
        {:else}
          {#each run.items as each (each.item.id)}{@render row(each.item, each.index)}{/each}
        {/if}
      {/each}
    </div>
  </div>
{/if}

<style>
  /* A named run stands in the list as its items do: the group is for a screen reader alone. */
  .group, .run { display: contents; }
  /* The viewport as the point's frame: fixed, so a point in viewport pixels is a point in it. */
  .host { position: fixed; inset: 0; pointer-events: none; }

  .surface {
    position: fixed;
    z-index: var(--z-popover);
    min-width: var(--sp-1000);
    width: max-content;
    max-width: 40ch;
    max-height: 60vh;
    margin: var(--sp-050);
    padding: var(--sp-050);
    overflow: auto;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    font-weight: var(--fw-regular);
    background: var(--bg-raised);
    box-shadow: var(--shadow-overlay);
  }

  .menu { display: flex; flex-direction: column; }
  .menu:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }

  .item {
    display: grid;
    grid-template-columns: auto 1fr auto;
    align-items: center;
    gap: var(--density-row-gap);
    padding: calc(var(--density-row-block) - var(--sp-025)) var(--sp-100);
    min-block-size: var(--density-control-sm-min);
    border: var(--bw-hairline) solid transparent;
    border-radius: var(--r-sm);
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    font-size: var(--fs-090);
    text-align: start;
    cursor: pointer;
  }
  .item:hover { background: var(--bg-surface-hover); }
  .item:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  .item[data-destructive='true'] { color: var(--text-danger); }
  .item[aria-disabled='true'] { color: var(--text-subtle); cursor: not-allowed; }
  .label { grid-column: 2; overflow-wrap: anywhere; }
  .shortcut { grid-column: 3; display: inline-flex; gap: var(--sp-025); padding-inline-start: var(--sp-200); }
  .tick { grid-column: 3; display: inline-flex; padding-inline-start: var(--sp-200); color: var(--text-brand); }
  .reason { grid-column: 2; color: var(--text-secondary); font-size: var(--fs-075); }
  /* A quieter line under the label, as Menu draws it. */
  .description { grid-column: 2; color: var(--text-secondary); font-size: var(--fs-075); overflow-wrap: anywhere; }
  /* The name as a section's head is set: small, spaced capitals in the subtle tone. */
  .head {
    margin: 0;
    padding: calc(var(--sp-050) + var(--sp-025)) var(--sp-100) var(--sp-025);
    color: var(--text-subtle);
    font-size: var(--fs-065);
    font-weight: var(--fw-semibold);
    /* design-system-lint-ignore: tracking in em follows the type step it spaces */
    letter-spacing: var(--ls-caps);
    text-transform: uppercase;
  }
  .separator { margin: var(--sp-050) 0; border: none; border-block-start: var(--bw-hairline) solid var(--border-subtle); }
</style>
