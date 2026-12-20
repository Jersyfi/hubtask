// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Bringing a board's older version back (UC-CNV-06 check 3): what stands is saved and, when the
 * newest version holding it has no name, named - a named version is never folded into, so the
 * save after the restore cannot overwrite it in the history. Then the scene is replaced. A version
 * the board already shows changes nothing: nothing is kept, named or replaced, and no step is made
 * whose *Undo* would change nothing. The person is told as the scene changes, not after the
 * save that follows: the board shows the version from that moment.
 */

/** A version as the list answers it: newest first. */
export interface Listed {
  readonly seq: number;
  readonly name?: string | null;
}

export interface RestoreSteps {
  /** Whether the board already shows the version, as a save compares scenes. */
  isThere(): boolean;
  /** Saves the scene as it stands. */
  save(): Promise<void>;
  versions(): Promise<readonly Listed[]>;
  name(seq: number, name: string): Promise<unknown>;
  /** Puts the version's objects in place of the scene; false when nothing changed. */
  replace(): boolean;
  /** Says the version is back, as soon as it is drawn. */
  replaced(): void;
}

/** `back`: the board now shows the version; `already`: it showed it before; `refused`: past the board's limit. */
export type Restored = 'back' | 'already' | 'refused';

export async function keepThenReplace(steps: RestoreSteps, seq: number, keptName: string): Promise<Restored> {
  if (steps.isThere()) return 'already';
  await steps.save();
  const newest = (await steps.versions())[0];
  if (newest && newest.seq !== seq && !newest.name) await steps.name(newest.seq, keptName);
  if (!steps.replace()) return 'refused';
  steps.replaced();
  await steps.save();
  return 'back';
}

/**
 * How the person who brings a version back reads it named: by its name where it has one, as the
 * others' message names it (D-28), with the sentence `named`; else by its time, with `byTime`.
 */
export function versionWords(name: string | null | undefined, when: string, byTime: string, named: string): [string, Record<string, string>] {
  const kept = name?.trim();
  return kept ? [named, { version: kept }] : [byTime, { when }];
}
