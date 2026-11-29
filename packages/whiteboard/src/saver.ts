// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Who saves a board (`specification-client.md` §3.5, A-4): among the writers present, the one
 * whose live document client identifier is the lowest. A writer says it writes in its awareness
 * state (`writes: 2`); a reader says nothing of the kind. Every client reads the same states, so
 * no election is needed: the lowest identifier is a fact of them.
 */

/** The awareness field a writer announces, and its value. */
export const WRITES_FIELD = 'writes';
export const WRITES = 2;

/** How long after its own last change a writer that is not the saver still saves when it leaves. */
export const LEAVE_SAVE_MS = 10_000;

/** A saver whose saves fail this many times in a row stops announcing, so the next writer saves. */
export const FAILURES_BEFORE_SILENCE = 2;

function writes(state: unknown): boolean {
  return typeof state === 'object' && state !== null && (state as Record<string, unknown>)[WRITES_FIELD] === WRITES;
}

/**
 * Whether `self` saves: it announces that it writes, and no writer present has a lower identifier.
 * A writer `silenced` by failed saves no longer announces, and still saves while no other writer
 * announces - or nobody would.
 */
export function isSaver(states: ReadonlyMap<number, unknown>, self: number, silenced = false): boolean {
  if (silenced) {
    for (const [id, state] of states) if (id !== self && writes(state)) return false;
    return states.has(self);
  }
  if (!writes(states.get(self))) return false;
  for (const [id, state] of states) if (id < self && writes(state)) return false;
  return true;
}

/**
 * Whether a writer owes a save no change of its own scheduled: it has just become the saver - the
 * one before it left, timed out or fell silent - or has just come back online as the saver, and
 * its scene is not the one last saved. `scene` gives the scene's key; it is read only then, as it
 * passes over the whole board.
 */
export function owesSave(saver: { was: boolean; now: boolean; reconnected: boolean }, scene: () => string, held: string): boolean {
  return saver.now && (!saver.was || saver.reconnected) && scene() !== held;
}
