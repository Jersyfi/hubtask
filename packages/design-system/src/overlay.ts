// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// What it means to open a layer, in one place.
//
// `Menu` and `Popover` do the same four things when they open - take a place in the register, tie
// themselves to their trigger, listen for `Escape`, and close when the pointer goes somewhere else
// - and a component that did three of them would be the one that leaves an entry in the register
// after it is gone. Writing it twice is how the two come to disagree about what dismisses them,
// which is a difference a reader feels and nobody can name.
//
// It returns the function that undoes all of it. Focus is deliberately *not* part of that: where
// focus goes when an overlay closes depends on why it closed - back to the trigger after `Escape`,
// onwards after a menu item that opened a dialog - and only the component knows.

import { anchorTo, type Placement, type TipOptions } from './anchor.ts';
import type { IconName } from './icons/index.ts';
import { escapeHandler } from './focus.ts';
import { layers, type DismissibleLayer } from './layers.ts';

export interface OverlayOptions {
  /** Which rank this takes in the register - what `Escape` reaches first (design-system.md §6). */
  readonly layer: DismissibleLayer;
  readonly trigger: HTMLElement;
  /** What the surface is drawn against, when it is not the trigger: a sidebar head it drops from. */
  readonly anchor?: HTMLElement;
  readonly surface: HTMLElement;
  readonly placement: Placement;
  /** A surface with a tip pointing at its anchor (`anchorTo`'s `tip`): a help tip. */
  readonly tip?: TipOptions;
  /** Close this overlay. Called by `Escape`, and by a pointer that went elsewhere. */
  readonly onDismiss: () => void;
}

export function openOverlay({ layer, trigger, anchor = trigger, surface, placement, tip, onDismiss }: OverlayOptions): () => void {
  const entry = layers.open(layer, onDismiss);
  const unanchor = anchorTo(anchor, surface, { placement, tip });
  const onKeydown = escapeHandler();

  // Capture, and `pointerdown` rather than `click`: a menu that closed on click would still be
  // open while the pointer was pressed on something behind it, and a click on a control that
  // re-renders never reaches the document at all.
  const onPointerDown = (event: Event) => {
    const target = event.target as Node | null;
    if (!target || surface.contains(target) || trigger.contains(target)) return;
    onDismiss();
  };

  document.addEventListener('keydown', onKeydown);
  document.addEventListener('pointerdown', onPointerDown, true);

  return () => {
    document.removeEventListener('keydown', onKeydown);
    document.removeEventListener('pointerdown', onPointerDown, true);
    unanchor();
    // Idempotent on purpose: `Escape` took the entry out before calling `onDismiss`, and this runs
    // afterwards either way.
    entry.release();
  };
}

/**
 * One line of a `Menu`. It is data rather than markup because the keyboard needs it to be: roving
 * focus, type-ahead and "which item is the third one" are all questions about a list, and a
 * component that took a snippet of children would have to read the DOM back to answer them.
 */
export interface MenuItem {
  readonly id: string;
  /** What it does, in the verb voice-and-tone.md §2.1 asks for. Resolved text (ADR-0011). */
  readonly label: string;
  readonly icon?: IconName;
  /** What it does, in a quieter line under the label: a macro's effect, a step's question. */
  readonly description?: string;
  /** Why it cannot be used. Present means unavailable - the rule `Disableable` states. */
  readonly disabledReason?: string;
  /** A destructive item is marked as one, and is never the item focus lands on by default. */
  readonly isDestructive?: boolean;
  /** Draws a divider above this item. A group of related actions, not decoration. */
  readonly hasSeparatorBefore?: boolean;
  /**
   * A choice rather than an act: `radio` is one of the items of that kind (the current order, a
   * mode), `checkbox` one of several that are on or off (the labels shown, the columns). Each
   * says `checked`, and its mark stands at the item's end: a tick for a radio, a box for a checkbox.
   */
  readonly kind?: 'radio' | 'checkbox';
  /** Whether a `kind` item is chosen now. `aria-checked`, never only a colour. */
  readonly checked?: boolean;
}

/** The role of an item, by its kind: a plain act, or a choice a reader hears as checked or not. */
export function menuItemRole(item: MenuItem): 'menuitem' | 'menuitemradio' | 'menuitemcheckbox' {
  return item.kind === 'radio' ? 'menuitemradio' : item.kind === 'checkbox' ? 'menuitemcheckbox' : 'menuitem';
}

/** A run of a menu's items: consecutive radio items are a group where the menu holds other items too. */
export interface MenuRun {
  readonly items: { readonly item: MenuItem; readonly index: number }[];
  isGroup: boolean;
}

/**
 * The items in runs (APG menu): a set of radio items among plain ones is a group of its own, one
 * chosen within it, not within the whole menu. A separator before a radio item starts a new set.
 */
export function menuRuns(items: readonly MenuItem[]): MenuRun[] {
  const out: MenuRun[] = [];
  items.forEach((item, index) => {
    const isRadio = item.kind === 'radio';
    const last = out.at(-1);
    if (last && last.isGroup === isRadio && !(isRadio && item.hasSeparatorBefore)) last.items.push({ item, index });
    else out.push({ items: [{ item, index }], isGroup: isRadio });
  });
  if (out.length === 1) out[0]!.isGroup = false;
  return out;
}

/** Every row of a menu, whatever its kind: what the arrows walk. */
export const MENU_ROWS = '[role="menuitem"], [role="menuitemradio"], [role="menuitemcheckbox"]';
