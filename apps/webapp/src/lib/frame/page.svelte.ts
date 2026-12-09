// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the current page tells the frame about itself: its title and its menu, for the bar on a
 * phone, whether it draws its own edges, and whether the frame stands aside for it.
 *
 * Below `medium` the app bar carries the page's title in place of the wordmark, and the page head
 * asks for its `h1` to be read rather than drawn (`PageHeader`'s `isTitleInBar`), so a screen
 * keeps one heading and the reader is told the title once (ADR-0061 decision 2). The view that
 * hides its heading is the one that knows the title, so the view sets it here and clears it when
 * it leaves; a frame that derived titles from routes would be a second list of what each screen
 * is called. A view that sets nothing keeps its heading and the bar keeps the wordmark.
 */

import type { MenuItem } from '@hubtask/design-system/components';
import type { IconName } from '@hubtask/design-system/icons';

/** A short state under the phone bar's title, a glyph and a word: a board's saving state. */
export interface PageNote {
  readonly text: string;
  readonly icon?: IconName;
}

/** A page's own menu, in the shape `PageHeader` folds it into and `Menu` draws it from. */
export interface PageMenu {
  readonly label: string;
  readonly items: readonly MenuItem[];
  readonly onselect: (id: string) => void;
  readonly opener?: string;
}

class Page {
  #title = $state<string | undefined>(undefined);
  #menu = $state<PageMenu | undefined>(undefined);
  #fills = $state(false);
  #boundFrom = $state<'medium' | 'expanded'>('expanded');
  #place = $state<string | null | undefined>(undefined);

  get title(): string | undefined {
    return this.#title;
  }

  /** Sets the title for as long as the caller's effect lives; the cleanup clears it. */
  entitle(title: string | undefined): () => void {
    this.#title = title;
    return () => {
      if (this.#title === title) this.#title = undefined;
    };
  }

  /**
   * The container the page belongs to where the route does not say it: an entry's page lives in
   * its collection, and the tree marks that row rather than the workspace's. `null` is the
   * workspace itself (a goal of no hub); `undefined` is not known yet, while the screen reads.
   */
  get place(): string | null | undefined {
    return this.#place;
  }

  /** Sets the place for as long as the caller's effect lives; the cleanup clears it. */
  locate(containerId: string | null | undefined): () => void {
    this.#place = containerId;
    return () => {
      if (this.#place === containerId) this.#place = undefined;
    };
  }

  #ascent = $state<{ readonly label: string; readonly path: string } | undefined>(undefined);

  /** The phone bar's *‹ the level above*, where the screen knows it better than its route does. */
  get ascent(): { readonly label: string; readonly path: string } | undefined {
    return this.#ascent;
  }

  /** Sets the way up for as long as the caller's effect lives; the cleanup clears it. */
  ascend(ascent: { readonly label: string; readonly path: string } | undefined): () => void {
    this.#ascent = ascent;
    return () => {
      if (this.#ascent === ascent) this.#ascent = undefined;
    };
  }

  // Raw: the cleanup compares the note it set, which a deep proxy would never equal.
  #note = $state.raw<PageNote | undefined>(undefined);

  /** What the phone bar says under the title, where the page has a state worth seeing there. */
  get note(): PageNote | undefined {
    return this.#note;
  }

  /** Sets the note for as long as the caller's effect lives; the cleanup clears it. */
  annotate(note: PageNote | undefined): () => void {
    this.#note = note;
    return () => {
      if (this.#note === note) this.#note = undefined;
    };
  }

  get menu(): PageMenu | undefined {
    return this.#menu;
  }

  /**
   * Takes the page's menu, or takes it away.
   *
   * The head is what offers it: on `compact` ADR-0061 §1's table puts the menu in the bar, and the
   * head hands its **folded** list over rather than a second one assembled here — the folding is
   * `PageHeader`'s, and two foldings would eventually disagree about which action is an action and
   * which is an item. A plain setter rather than a scope like `entitle`, because the head calls it
   * from an effect that already has a cleanup and passes `undefined` there.
   */
  offer(menu: PageMenu | undefined): void {
    this.#menu = menu;
  }

  /**
   * Whether the page draws its own edges and takes the content region whole.
   *
   * Almost every screen is a document in the frame's padding, with the reading measure capped.
   * A canvas is not: the rule editor is a surface with its own head, its own hairlines and an
   * inspector against the far edge, and standing it inside the padding draws a slab of one colour
   * on a page of another - a box on a page. The page says so and
   * the frame gives it the room; the same answer would serve any later canvas, and there is no
   * route table in the frame to keep in step.
   *
   * **The room is a height as well as a width** (design-system.md §11.1): a filled page
   * is one screen, so the frame bounds the region to the viewport and what scrolls is inside the
   * page - its canvas, its panel - rather than the page itself. Without that bound the editor
   * grew past the fold and its panel, as tall as the viewport but starting below the bar and the
   * notices, ended below the window with no way to reach it.
   */
  get fills(): boolean {
    return this.#fills;
  }

  /**
   * From which width the frame bounds a filled page's region to the viewport: `expanded` for a
   * canvas whose details become a sheet below it, `medium` for a page whose head keeps its primary
   * in view while its content scrolls (*Create hub*, ADR-0111).
   */
  get boundFrom(): 'medium' | 'expanded' {
    return this.#boundFrom;
  }

  #writes = $state(0);

  /** Whether somebody writes in a page's body now: the phone's bottom bar then steps aside (§9). */
  get isWriting(): boolean {
    return this.#writes > 0;
  }

  /** Marks writing until the returned release runs. */
  write(): () => void {
    this.#writes++;
    let isReleased = false;
    return () => {
      if (isReleased) return;
      isReleased = true;
      this.#writes--;
    };
  }

  #takesScreen = $state(false);

  /**
   * Whether the page is a phone's whole screen: a task with its own bar - ✕ and its title - and
   * its primary in a bar at the foot (a filled `CreatePage`). Below `medium` the frame then draws
   * neither its bar nor its bottom bar, which would be a second way out and a second foot.
   */
  get takesScreen(): boolean {
    return this.#takesScreen;
  }

  /** Takes the phone's whole screen for as long as the caller's effect lives. */
  takeScreen(): () => void {
    this.#takesScreen = true;
    return () => {
      this.#takesScreen = false;
    };
  }

  #hidesFrame = $state(false);

  /**
   * Whether the frame is drawn without its bars and its sidebar: a board in Focus
   * (`specification-client.md` §17.3). The toasts and the live region stay. Nothing animates:
   * layout is never animated (`design-system.md`, motion).
   */
  get isFrameHidden(): boolean {
    return this.#hidesFrame;
  }

  /** Hides the frame's bars and sidebar until the returned release runs. */
  hideFrame(): () => void {
    this.#hidesFrame = true;
    return () => {
      this.#hidesFrame = false;
    };
  }

  /** Takes the content region for as long as the caller's effect lives, bounded from `from` up. */
  fill(from: 'medium' | 'expanded' = 'expanded'): () => void {
    this.#fills = true;
    this.#boundFrom = from;
    return () => {
      this.#fills = false;
      this.#boundFrom = 'expanded';
    };
  }
}

export const page = new Page();
