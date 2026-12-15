// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The file a picture holds a place for in the board's budget of pictures loading
 * (`RenderContext.cover`). The board hands a picture's object anew with every change, so only a
 * change of its file frees the place of the one before; leaving the stage frees the last.
 */
export class CoverHold {
  #held: string | undefined;
  readonly #free: (mediaId: string) => void;

  constructor(free: (mediaId: string) => void) {
    this.#free = free;
  }

  /** The file it holds a place for now. */
  get held(): string | undefined {
    return this.#held;
  }

  /** The object arrived, perhaps anew, naming this file. */
  follow(mediaId: string | undefined): void {
    if (mediaId === this.#held) return;
    this.leave();
    this.#held = mediaId;
  }

  /** The picture left the stage: its place is free. */
  leave(): void {
    if (this.#held !== undefined) this.#free(this.#held);
    this.#held = undefined;
  }
}
