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
 * passes over the whole board. A board still `seeding` is not whole and owes nothing.
 */
export function owesSave(saver: { was: boolean; now: boolean; reconnected: boolean; seeding?: boolean }, scene: () => string, held: string): boolean {
  return saver.now && !saver.seeding && (!saver.was || saver.reconnected) && scene() !== held;
}

/**
 * Whether a seed in parts was left unfinished: its `seeder`'s marker stands, and that client is not
 * among the awareness states - though this device has waited long enough to have heard from every
 * client present (`settled`), since the server keeps no awareness and a newcomer learns of the
 * others only as each renews its state.
 */
export function seedLeft(seeder: number | undefined, states: ReadonlyMap<number, unknown>, settled: boolean): boolean {
  return seeder !== undefined && settled && !states.has(seeder);
}

/** The pause after the last change before a save, for a scene up to one MiB. */
export const PAUSE_MS = 1200;
/** No change waits longer than this for its save, at every size. */
export const LONGEST_WAIT_MS = 10_000;
const MIB = 1024 * 1024;

/**
 * The pause after the last change before the saver saves (A-4): 1,200 ms up to 1 MiB, then evenly
 * longer to 10 s at 4 MiB, so a large scene is written less often while it is drawn on.
 */
export function pauseFor(sceneBytes: number): number {
  if (sceneBytes <= MIB) return PAUSE_MS;
  if (sceneBytes >= 4 * MIB) return LONGEST_WAIT_MS;
  return Math.round(PAUSE_MS + ((LONGEST_WAIT_MS - PAUSE_MS) * (sceneBytes - MIB)) / (3 * MIB));
}

/** How long the save waits now: the pause, but never past the longest wait since the first unsaved change. */
export function waitFor(sceneBytes: number, sinceFirstUnsaved: number): number {
  return Math.max(0, Math.min(pauseFor(sceneBytes), LONGEST_WAIT_MS - sinceFirstUnsaved));
}
