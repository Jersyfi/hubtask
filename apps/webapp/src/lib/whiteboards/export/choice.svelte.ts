// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The export pane's state (`specification-client.md` §9.3): the choice its body makes and its
 * foot acts on, whether an export is under way, and what the last export could not carry.
 */

import type { BoardStore } from '../store/BoardStore.svelte.ts';
import { copyPicture, exportBoard, keptChoice, unavailable, type Choice, type Left } from './exports.ts';

export class Exporting {
  choice = $state<Choice>() as Choice;
  isBusy = $state(false);
  left = $state<Left | undefined>();
  readonly #store: BoardStore;

  constructor(store: BoardStore) {
    this.#store = store;
    this.choice = keptChoice(store);
  }

  /** The part as chosen, or the whole board where the chosen part has gone (its frame or selection let go). */
  get sure(): Choice {
    return unavailable(this.#store)[this.choice.what] ? { ...this.choice, what: 'board' } : this.choice;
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
    copyPicture(this.#store, { ...this.sure, format: 'png' }, (left) => (this.left = left));
  }
}
