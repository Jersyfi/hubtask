// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The export pane's state (`specification-client.md` §9.3): the choice its body makes and its
 * foot acts on, whether an export is under way, and what the last export could not carry. The
 * choice lives as long as the pane is open: the part follows the board's choice, the rest is kept.
 * The export under way and what it said are the board's, so a pane opened again finds them.
 */

import type { BoardStore } from '../store/BoardStore.svelte.ts';
import { copyPicture, exportBoard, formatsUnavailable, keptChoice, unavailable, whatOf, type Background, type Choice, type Format, type Left, type Scale, type What } from './exports.ts';
import { sureChoice } from './sure.ts';

/** What is chosen on the board, so a part picked in the pane holds until the board's choice changes. */
const boardChoice = (store: BoardStore) => `${store.chosen?.id ?? ''}|${store.selected.join(',')}`;

/** A board's exports: whether one runs, and what the latest said, by the number it was started under. */
class Exports {
  isBusy = $state(false);
  /** A picture being copied: drawn and written to the clipboard. */
  isCopying = $state(false);
  said = $state<{ run: number; left: Left | undefined } | undefined>();
  runs = 0;
}

const byBoard = new WeakMap<BoardStore, Exports>();

const exportsOf = (store: BoardStore) => {
  const known = byBoard.get(store);
  if (known) return known;
  const made = new Exports();
  byBoard.set(store, made);
  return made;
};

export class Exporting {
  format = $state<Format>('pdf');
  scale = $state<Scale>(2);
  background = $state<Background>('light');
  #picked = $state<{ what: What; on: string } | undefined>();
  readonly #store: BoardStore;
  readonly #exports: Exports;
  /** The first export whose word this opening shows: the one under way, else the next. */
  readonly #from: number;

  constructor(store: BoardStore) {
    this.#store = store;
    this.#exports = exportsOf(store);
    this.#from = this.#exports.isBusy ? this.#exports.runs : this.#exports.runs + 1;
    const kept = keptChoice();
    this.format = kept.format;
    this.scale = kept.scale;
    this.background = kept.background;
  }

  get isBusy(): boolean {
    return this.#exports.isBusy;
  }

  get isCopying(): boolean {
    return this.#exports.isCopying;
  }

  /** What the last export since this opening could not carry. */
  get left(): Left | undefined {
    const said = this.#exports.said;
    return said && said.run >= this.#from ? said.left : undefined;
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

  /**
   * The part as chosen, or the whole board where the chosen part has gone (its frame or selection
   * let go); the format as chosen, or a picture where it cannot be made now (a version looked at).
   */
  get sure(): Choice {
    return sureChoice(this.choice, unavailable(this.#store), formatsUnavailable(this.#store)).made;
  }

  /** Exports as sure, and keeps the person's own choice, not the fallback (`sureChoice`). */
  save(): Promise<void> {
    const { made, kept } = sureChoice(this.choice, unavailable(this.#store), formatsUnavailable(this.#store));
    return this.#run(made, kept);
  }

  /** Copies the part as a PNG; where the clipboard refuses, its toast saves the same PNG as an export, keeping no choice (§9.6). */
  copy(): void {
    if (this.isBusy || this.isCopying) return;
    const choice: Choice = { ...this.sure, format: 'png' };
    const exports = this.#exports;
    const run = ++exports.runs;
    exports.isCopying = true;
    void copyPicture(this.#store, choice, (left) => (exports.said = { run, left }), () => void this.#run(choice, undefined)).finally(() => (exports.isCopying = false));
  }

  async #run(choice: Choice, kept: Choice | undefined): Promise<void> {
    const exports = this.#exports;
    if (exports.isBusy) return;
    exports.isBusy = true;
    const run = ++exports.runs;
    try {
      exports.said = { run, left: await exportBoard(this.#store, choice, { kept }) };
    } finally {
      exports.isBusy = false;
    }
  }
}
