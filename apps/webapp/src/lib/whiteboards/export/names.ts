// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** How long a picture waits for the names it draws. */

/** What the app knows of its connection. */
export interface Reach {
  /** Whether the app knows it is offline now. */
  readonly isOffline: () => boolean;
  /** Calls `then` once the app learns it went offline; answers how to stop listening. */
  readonly whenOffline: (then: () => void) => () => void;
}

/**
 * Waits for the names while they can come. Offline the picture is drawn at once with the names
 * known: the reads would fail five times over about 15 s before they were given up
 * (`accountbatch.ts`), and anew at every export.
 */
export function namedWhileOnline(named: () => Promise<void>, reach: Reach): Promise<void> {
  if (reach.isOffline()) return Promise.resolve();
  return new Promise((done) => {
    let stop = () => {};
    const end = () => {
      stop();
      done();
    };
    stop = reach.whenOffline(end);
    void named().then(end);
  });
}
