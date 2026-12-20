// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** The end of an eraser's press: what it held comes off the board (UC-CNV-01/31). */

import type { Board, BoardHistory } from '@hubtask/whiteboard';

/**
 * Removes as one undo step: the history merges changes within half a second, so without both stops
 * a stroke drawn just before or just after would go with the erase.
 */
export function eraseAsStep(board: Board, history: BoardHistory, ids: readonly string[]): void {
  history.stopCapturing();
  board.remove(ids);
  history.stopCapturing();
}
