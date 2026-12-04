// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * An import's report as the pane keeps it until it is closed (`specification-client.md` §9.1).
 * A board made of a file opens in a new screen, so its report is handed to that board's store
 * through here, once.
 */

import type { Report, Target } from './flow.ts';

export interface Imported {
  /** The file's name, as the pane's heading names it. */
  name: string;
  /** When it came in, as an ISO moment. */
  at: string;
  target: Target;
  report: Report;
  /** The objects put, by their identifiers on the board: what *Take back* removes. */
  ids: readonly string[];
  /** Pictures and files the board could not hold as its own; they draw as their place. */
  unplaced: number;
}

const handed = new Map<string, Imported>();

/** Kept for the board a file was made into, until that board opens. */
export function handTo(boardId: string, imported: Imported): void {
  handed.set(boardId, imported);
}

/** The report handed to a board as it opens, once. */
export function takeHanded(boardId: string): Imported | undefined {
  const imported = handed.get(boardId);
  handed.delete(boardId);
  return imported;
}
