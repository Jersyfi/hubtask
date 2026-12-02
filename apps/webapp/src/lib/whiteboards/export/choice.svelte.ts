// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The export pane's state (`specification-client.md` §9.3): the choice its body makes and its
 * foot acts on, whether an export is under way, and what the last export could not carry. One
 * lives as long as the pane is open: the part follows the board's choice, the rest is kept.
 */

import type { BoardStore } from '../store/BoardStore.svelte.ts';
import { copyPicture, exportBoard, keptChoice, unavailable, whatOf, type Background, type Choice, type Format, type Left, type Scale, type What } from './exports.ts';

/** What is chosen on the board, so a part picked in the pane holds until the board's choice changes. */
const boardChoice = (store: BoardStore) => `${store.chosen?.id ?? ''}|${store.selected.join(',')}`;

export class Exporting {
  format = $state<Format>('pdf');
  scale = $state<Scale>(2);
  background = $state<Background>('light');
  isBusy = $state(false);
  left = $state<Left | undefined>();
  #picked = $state<{ what: What; on: string } | undefined>();
  readonly #store: BoardStore;

  constructor(store: BoardStore) {
    this.#store = store;
    const kept = keptChoice();
    this.format = kept.format;
    this.scale = kept.scale;
    this.background = kept.background;
  }

  /** The part: the one picked in the pane while the board's choice stands, else the one the board's choice gives. */
  get what(): What {
    const picked = this.#picked;
    return picked && picked.on === boardChoice(this.#store) ? picked.what : whatOf(this.#store);
  }

  set what(what: What) {
    this.#picked = { what, on: boardChoice(this.#store) };
  }

  get choice(): Choice {
    return { what: this.what, format: this.format, scale: this.scale, background: this.background };
  }

  /** The part as chosen, or the whole board where the chosen part has gone (its frame or selection let go). */
  get sure(): Choice {
    const choice = this.choice;
    return unavailable(this.#store)[choice.what] ? { ...choice, what: 'board' } : choice;
  }

  async save(): Promise<void> {
    if (this.isBusy) return;
    this.isBusy = true;
    try {
      this.left = await exportBoard(this.#store, this.sure);
    } finally {
      this.isBusy = false;
    }
  }

  copy(): void {
    if (this.isBusy) return;
    copyPicture(this.#store, { ...this.sure, format: 'png' }, (left) => (this.left = left));
  }
}
