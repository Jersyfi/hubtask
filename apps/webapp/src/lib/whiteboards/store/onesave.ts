// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// One save of a scene at a time: the saver's pause and an export's save first can ask for the same
// scene while its save is still under way, which would send it twice (`specification-client.md` §3.5).

/** Sends a scene's save unless the same scene's save is under way; a second asker has the first's answer. */
export class OneSave {
  #key: string | undefined;
  #sending: Promise<void> | undefined;

  run(key: string, send: () => Promise<void>): Promise<void> {
    if (this.#sending && this.#key === key) return this.#sending;
    const sending = send().finally(() => {
      if (this.#sending === sending) this.#sending = this.#key = undefined;
    });
    this.#key = key;
    this.#sending = sending;
    return sending;
  }
}
