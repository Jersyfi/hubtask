// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Who saves a board (`specification-client.md` §3.5): among the writers present that take
 * part in saving, one of the highest scene version announced, and among those the one whose live
 * document client identifier is the lowest. A writer announces in its awareness state the scene
 * version it saves (`writes`); a reader says nothing of the kind. A writer whose saves failed says
 * it saves no more (`saves: false`) and still writes. Every client reads the same states, so no
 * election is needed: the saver is a fact of them.
 */

/** The awareness field a writer announces, and the scene version this client saves: 2 in this release. */
export const WRITES_FIELD = 'writes';
export const WRITES = 2;
/** The field a writer silenced by failed saves announces as `false`; absent, it saves as it writes. */
export const SAVES_FIELD = 'saves';

/** How long after its own last change a writer that is not the saver still saves when it leaves. */
export const LEAVE_SAVE_MS = 10_000;

/** A saver whose saves fail this many times in a row says it saves no more, so the next writer saves. */
export const FAILURES_BEFORE_SILENCE = 2;

/** The scene version a state writes, whether or not it says it saves no more. */
function writes(state: unknown): number | undefined {
  if (typeof state !== 'object' || state === null) return undefined;
  const version = (state as Record<string, unknown>)[WRITES_FIELD];
  return Number.isInteger(version) && (version as number) >= WRITES ? (version as number) : undefined;
}

/** The scene version a state saves where it takes part in saving: it writes, and does not say it saves no more. */
function saves(state: unknown): number | undefined {
  const version = writes(state);
  return version !== undefined && (state as Record<string, unknown>)[SAVES_FIELD] !== false ? version : undefined;
}

/**
 * Whether `self` saves: it takes part in saving, and no writer present that does saves a higher
 * version or the same with a lower identifier. A newer writer saves first because only it can
 * save the kinds an older one is refused for (D-29); the older one cannot learn this later, so the
 * rule ships before any newer release. A writer `silenced` by failed saves says it saves no more,
 * and still saves while no other writer takes part - or nobody would; among several silenced ones
 * only the first by the same rule, so two never save over each other.
 */
export function isSaver(states: ReadonlyMap<number, unknown>, self: number, silenced = false): boolean {
  if (silenced) {
    for (const [id, state] of states) if (id !== self && saves(state) !== undefined) return false;
    if (!states.has(self)) return false;
    const own = writes(states.get(self)) ?? WRITES;
    for (const [id, state] of states) {
      const version = writes(state);
      if (version !== undefined && id !== self && (version > own || (version === own && id < self))) return false;
    }
    return true;
  }
  const own = saves(states.get(self));
  if (own === undefined) return false;
  for (const [id, state] of states) {
    const version = saves(state);
    if (version !== undefined && id !== self && (version > own || (version === own && id < self))) return false;
  }
  return true;
}

/** The writer of a scene version newer than this client's that saves among `states`, or undefined (D-29). */
export function newerSaver(states: ReadonlyMap<number, unknown>): number | undefined {
  for (const [id, state] of states) if ((saves(state) ?? 0) > WRITES && isSaver(states, id)) return id;
  return undefined;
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
 * The pause after the last change before the saver saves (§3.5): 1,200 ms up to 1 MiB, then evenly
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
