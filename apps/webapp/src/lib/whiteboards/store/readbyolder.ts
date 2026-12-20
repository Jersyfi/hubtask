// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A board read through an older Hubtask's server while a rollout is half done: its answer leaves out
// what this release stores (a rotation, a table's cells, a connector's sides), so a live document
// seeded from it, or a save of it, would drop that from the board (`specification-client.md` §3.5).

/** How long a board an older server answered waits before it is read again. */
export const READ_AGAIN_MS = 5000;

/**
 * Whether a writer's board came from an older server: this release's server answers a board's
 * objects with `scene_version`, 1 for a board that holds nothing newer, and an older one with none.
 * A reader's board is drawn as answered: it neither seeds nor saves.
 */
export function readByOlder(board: { readonly writable: boolean; readonly scene_version?: number }): boolean {
  return board.writable && board.scene_version === undefined;
}
