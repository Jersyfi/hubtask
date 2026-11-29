// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the *Structure* panel holds between opening and saving (UC-WRK-23 checks 1-3, 7): the
 * values shown, the preset chosen, the settings sent back to what is set above - and the one
 * `PATCH …/structure` they make.
 *
 * The server resolves; this computes nothing it would decide. A preset's values are the ones
 * `/presets` answered; a reset sends the setting's name and shows its value until the answer
 * brings what is set above; a locked setting is never sent - the server refuses it, and the
 * panel shows it as the lock keeps it (`structure.setting_locked`).
 */

import type { Capabilities, EffectiveStructure, LadderLevel, Preset, StructureChange, StructureSettings } from '@hubtask/sync-engine';

import { allowedChildTypes, rootTypes } from '../data/capability.ts';
import { presetChoice, presetValue } from '../data/presetChoice.ts';

/**
 * The nine settings, in the order the panel shows them (UC-WRK-23 check 2). `entry_types` is drawn
 * only where the workflows module is on (UC-FLW-01 checks 3, 8).
 */
export const SETTINGS = ['levels', 'fields', 'views', 'counts', 'completion', 'capture', 'celebration', 'automation', 'entry_types'] as const;
export type SettingName = (typeof SETTINGS)[number];

export interface Draft {
  /**
   * The preset chosen in this sitting, if any - Hubtask's key or a saved preset's id
   * (`presetChoice.ts`): its values replace the container's own.
   */
  readonly preset: string | undefined;
  /** What each setting shows now. */
  readonly values: StructureSettings;
  /** The settings sent back to what is set above. */
  readonly reset: readonly SettingName[];
  /** The structure in force when the draft was started; what the reader's own change is measured against. */
  readonly from?: EffectiveStructure;
  /** Started from a save's answer the structure in force has not caught up with yet. */
  readonly answered?: true;
  /** Saved, answered by a job: the next structure in force is the save's own. */
  readonly awaiting?: true;
}

/** The source of a value the container sets itself: a collection's own, or a hub's. */
export const ownSource = (type: string): 'HUB' | 'COLLECTION' => (type === 'HUB' ? 'HUB' : 'COLLECTION');

/** The lock on a whole setting, or on one field of one level (`fields.TASK.DUE_DATE`). */
export function lockOf(structure: EffectiveStructure, key: string): EffectiveStructure['locks'][string] | undefined {
  return structure.locks?.[key];
}

/** Whether a setting is set by this container and may be sent back to what is set above. */
export function isOwn(structure: EffectiveStructure, setting: SettingName, containerType: string): boolean {
  return structure.sources?.[setting] === ownSource(containerType) && lockOf(structure, setting) === undefined;
}

const cloneSettings = (settings: StructureSettings): StructureSettings => JSON.parse(JSON.stringify(settings)) as StructureSettings;

export function startDraft(structure: EffectiveStructure): Draft {
  return { preset: undefined, values: cloneSettings(structure.settings), reset: [], from: structure };
}

/** The draft a save's answer starts, before the container's refresh brings it into force. */
export function startAnswered(structure: EffectiveStructure): Draft {
  return { ...startDraft(structure), answered: true };
}

/**
 * The draft once a save is answered. `before` is the structure in force when it was sent: if
 * another one came into force meanwhile it is the answer or a later one - an earlier version
 * `If-Match` refuses - so the draft starts from it, never measures it against the answer.
 */
export function afterSave(answer: EffectiveStructure, before: EffectiveStructure | undefined, inForce: EffectiveStructure | undefined): Draft {
  return inForce === undefined || inForce === before ? startAnswered(answer) : startDraft(inForce);
}

/**
 * The draft once a save is answered by a job (`202`): the answer carries no structure, so the next
 * structure in force is the save's own and the draft starts again from it (premise 256).
 */
export function afterJob(draft: Draft): Draft {
  return { ...draft, answered: undefined, awaiting: true };
}

/**
 * The draft once the structure in force changed while the panel is open - another tab, another
 * device, a template applied. A draft the reader has not changed starts again from it, so a change
 * made elsewhere is never counted as theirs. One they changed is kept as it is and is then
 * `isBehind` (UC-WRK-23 check 10): the save sends the refreshed version, so its `If-Match` passes,
 * and only `rebase` makes it safe to save. `seen` is the structure in force at the last call: a
 * save's answer stays while it is unchanged, since the container has not refreshed yet.
 */
export function followStructure(draft: Draft, structure: EffectiveStructure, chosen: Preset | undefined, seen?: EffectiveStructure): Draft {
  if (draft.from === undefined || draft.from === structure) return draft;
  if (draft.awaiting) return startDraft(structure);
  if (draft.answered && seen === structure) return draft;
  if (changeOf(draft, draft.from, chosen) === undefined) return startDraft(structure);
  return draft.answered ? { ...draft, answered: undefined } : draft;
}

/**
 * A preset chosen: its values replace every setting the workspace has not locked; a locked one
 * keeps the value in force, as the server keeps it (`kept_by_lock`). Resets chosen before are
 * dropped - the preset replaces them as it replaces the rest.
 */
export function choosePreset(draft: Draft, structure: EffectiveStructure, preset: Preset): Draft {
  const values = cloneSettings(structure.settings) as Record<string, unknown>;
  const from = cloneSettings(preset.settings) as Record<string, unknown>;
  for (const setting of SETTINGS) {
    if (lockOf(structure, setting) !== undefined) continue;
    if (from[setting] !== undefined) values[setting] = from[setting];
  }
  return { ...draft, preset: presetValue(preset), values: values as StructureSettings, reset: [] };
}

/** One setting changed in the panel; the ladder is the levels setting's full form, locked and reset with it. */
export function setValue<K extends SettingName | 'ladder'>(draft: Draft, setting: K, value: StructureSettings[K]): Draft {
  return { ...draft, values: { ...draft.values, [setting]: value }, reset: draft.reset.filter((each) => each !== setting) };
}

/** One setting sent back to what is set above; its value shows as it was until the answer arrives. */
export function resetSetting(draft: Draft, structure: EffectiveStructure, setting: SettingName): Draft {
  const values = { ...draft.values, [setting]: cloneSettings(structure.settings)[setting] } as StructureSettings;
  return { ...draft, values, reset: draft.reset.includes(setting) ? draft.reset : [...draft.reset, setting] };
}

/**
 * A comparable form of a value: arrays of words sorted, since the order of a set of capabilities,
 * views or capture words carries nothing - except the levels, whose order is the top-down one.
 */
function canonical(value: unknown, key = ''): unknown {
  if (Array.isArray(value)) {
    const items = value.map((each) => canonical(each));
    return key !== 'levels' && items.every((each) => typeof each === 'string') ? [...items].sort() : items;
  }
  if (value && typeof value === 'object') {
    return Object.fromEntries(
      Object.entries(value as Record<string, unknown>)
        // An absent value and a null one say the same: no field named, no name given.
        .filter(([, each]) => each !== undefined && each !== null)
        .map(([name, each]) => [name, canonical(each, name)] as const)
        .sort(([a], [b]) => (a < b ? -1 : 1)),
    );
  }
  return value ?? null;
}
const same = (a: unknown, b: unknown, key: string): boolean => JSON.stringify(canonical(a, key)) === JSON.stringify(canonical(b, key));

/**
 * Whether one setting says the same in two sets of values. The levels setting is its old member
 * and its ladder: the old member shows the system levels only, so a ladder of the workspace's own
 * levels changes while it stays the same.
 */
const sameSetting = (a: Record<string, unknown>, b: Record<string, unknown>, setting: SettingName): boolean =>
  same(a[setting], b[setting], setting) && (setting !== 'levels' || same(a.ladder, b.ladder, 'levels'));

/**
 * A changed ladder is sent instead of the old members, never beside them
 * (`structure.ladder_required`): what the panel changed of a system level's fields and entry types
 * travels in that level's rung.
 */
function foldIntoLadder(settings: Record<string, unknown>, ladder: readonly LadderLevel[]): void {
  const fields = settings.fields as Record<string, unknown> | undefined;
  const offered = settings.entry_types as Record<string, unknown> | undefined;
  settings.ladder = ladder.map((rung) => {
    const shape = String(rung.shape);
    const isSystem = rung.key === shape.toLowerCase();
    return {
      ...rung,
      ...(isSystem && fields?.[shape] ? { fields: fields[shape] } : {}),
      ...(isSystem && offered?.[shape] ? { entry_types: offered[shape] } : {}),
    };
  });
  delete settings.levels;
  delete settings.fields;
  delete settings.entry_types;
}

/** The change the draft makes, or `undefined` where it makes none. */
export function changeOf(draft: Draft, structure: EffectiveStructure, chosen: Preset | undefined): StructureChange | undefined {
  const base = (draft.preset && chosen ? choosePreset(startDraft(structure), structure, chosen).values : structure.settings) as Record<string, unknown>;
  const values = draft.values as Record<string, unknown>;
  const settings: Record<string, unknown> = {};
  for (const setting of SETTINGS) {
    if (draft.reset.includes(setting) || lockOf(structure, setting) !== undefined) continue;
    if (values[setting] === undefined || same(values[setting], base[setting], setting)) continue;
    settings[setting] = values[setting];
  }
  if (lockOf(structure, 'levels') === undefined && !draft.reset.includes('levels') && values.ladder !== undefined && !same(values.ladder, base.ladder, 'levels')) {
    foldIntoLadder(settings, values.ladder as LadderLevel[]);
  }
  const change: StructureChange = {
    ...presetChoice(draft.preset),
    ...(Object.keys(settings).length > 0 ? { settings: settings as StructureSettings } : {}),
    ...(draft.reset.length > 0 ? { reset: [...draft.reset] } : {}),
  };
  return Object.keys(change).length > 0 ? change : undefined;
}

/** How many changes the save bar counts: the preset, each setting set, each reset. */
export function countOf(change: StructureChange | undefined): number {
  if (!change) return 0;
  return (change.preset || change.preset_id ? 1 : 0) + Object.keys(change.settings ?? {}).length + (change.reset?.length ?? 0);
}

// -------------------------------------------------------------------------------------------------
// Changed meanwhile (UC-WRK-23 check 10)
// -------------------------------------------------------------------------------------------------

/** A setting's locks - the whole setting's and its parts' (`fields.TASK.DUE_DATE`) - comparably. */
function locksOf(structure: EffectiveStructure, setting: SettingName): string {
  return JSON.stringify(
    Object.entries(structure.locks ?? {})
      .filter(([key]) => key === setting || key.startsWith(`${setting}.`))
      .map(([key, lock]) => [key, lock.origin, lock.locked_by])
      .sort(([a], [b]) => (String(a) < String(b) ? -1 : 1)),
  );
}

/** The settings whose value or lock differs between two structures in force. */
export function changedElsewhere(from: EffectiveStructure, structure: EffectiveStructure): SettingName[] {
  const before = from.settings as Record<string, unknown>;
  const now = structure.settings as Record<string, unknown>;
  return SETTINGS.filter((setting) => !sameSetting(before, now, setting) || locksOf(from, setting) !== locksOf(structure, setting));
}

/** The reader's own change: measured against the structure the draft started from. */
export function ownChangeOf(draft: Draft, structure: EffectiveStructure, chosen: Preset | undefined): StructureChange | undefined {
  return changeOf(draft, draft.from ?? structure, chosen);
}

/**
 * Whether the reader changed the draft and the settings were changed elsewhere since it started.
 * A save's answer the container has not caught up with is not that: it is this reader's own.
 */
export function isBehind(draft: Draft, structure: EffectiveStructure, chosen: Preset | undefined): boolean {
  if (draft.from === undefined || draft.from === structure || draft.answered) return false;
  return changedElsewhere(draft.from, structure).length > 0 && ownChangeOf(draft, structure, chosen) !== undefined;
}

/** The change a save may send: none while the draft is behind, so nothing the reader did not change is written. */
export function toSave(draft: Draft, structure: EffectiveStructure, chosen: Preset | undefined): StructureChange | undefined {
  return isBehind(draft, structure, chosen) ? undefined : changeOf(draft, structure, chosen);
}

/**
 * The reader's own change laid over the structure in force: the preset they chose, the settings
 * they changed and the resets they chose, and nothing else. A setting changed on both sides keeps
 * the reader's value; one locked meanwhile keeps the lock's, as the server would; a reset of a
 * value no longer set here has nothing left to reset.
 */
export function rebase(draft: Draft, structure: EffectiveStructure, containerType: string, chosen: Preset | undefined): Draft {
  const own = ownChangeOf(draft, structure, chosen);
  let next = draft.preset && chosen ? choosePreset(startDraft(structure), structure, chosen) : { ...startDraft(structure), preset: draft.preset };
  for (const [setting, value] of Object.entries(own?.settings ?? {})) {
    if (lockOf(structure, setting) !== undefined) continue;
    next = setValue(next, setting as SettingName, value as never);
  }
  for (const setting of (own?.reset ?? []) as SettingName[]) {
    if (isOwn(structure, setting, containerType)) next = resetSetting(next, structure, setting);
  }
  return next;
}

/** The settings changed elsewhere that applying the reader's change would replace - the ones both sides changed. */
export function bothChanged(draft: Draft, structure: EffectiveStructure, containerType: string, chosen: Preset | undefined): SettingName[] {
  if (draft.from === undefined) return [];
  const rebased = rebase(draft, structure, containerType, chosen);
  const values = rebased.values as Record<string, unknown>;
  const now = structure.settings as Record<string, unknown>;
  return changedElsewhere(draft.from, structure).filter((setting) => rebased.reset.includes(setting) || !sameSetting(values, now, setting));
}

// -------------------------------------------------------------------------------------------------
// The levels
// -------------------------------------------------------------------------------------------------

/** The installation's types, top-down: each root, then what it holds, breadth first. */
export function typesTopDown(manifest: Capabilities | undefined): readonly string[] {
  const order: string[] = [...rootTypes(manifest)];
  for (let index = 0; index < order.length; index += 1) {
    for (const child of allowedChildTypes(manifest, order[index] ?? '')) if (!order.includes(child)) order.push(child);
  }
  return order;
}

/** The parent types the installation gives a type: an activity has two. */
const parentsOf = (manifest: Capabilities | undefined, type: string): readonly string[] =>
  typesTopDown(manifest).filter((each) => allowedChildTypes(manifest, each).includes(type));

/**
 * Why a level cannot be switched as asked, or nothing: the top level is always offered, and a
 * level is offered only beneath a level it belongs under (`structure.levels_not_closed`).
 */
export function levelRefusal(manifest: Capabilities | undefined, offered: readonly string[], type: string): 'top' | 'parent' | undefined {
  if (rootTypes(manifest).includes(type)) return 'top';
  if (offered.includes(type)) return undefined;
  return parentsOf(manifest, type).some((parent) => offered.includes(parent)) ? undefined : 'parent';
}

/**
 * The levels after switching one: in the installation's order, names kept; a level that loses
 * every level it sits beneath goes with it, as the server would refuse it otherwise.
 */
export function toggleLevel(manifest: Capabilities | undefined, levels: StructureSettings['levels'], type: string): NonNullable<StructureSettings['levels']> {
  const current = levels ?? [];
  const names = new Map(current.map((level) => [level.type as string, level.name ?? null]));
  const wanted = new Set(current.map((level) => level.type as string));
  if (wanted.has(type)) wanted.delete(type);
  else wanted.add(type);
  const kept: string[] = [];
  for (const each of typesTopDown(manifest)) {
    if (!wanted.has(each)) continue;
    if (rootTypes(manifest).includes(each) || parentsOf(manifest, each).some((parent) => kept.includes(parent))) kept.push(each);
  }
  return kept.map((each) => ({ type: each, name: names.get(each) ?? null })) as NonNullable<StructureSettings['levels']>;
}

/** The levels with one level's own name set; an empty one is no name, and the translated default applies. */
export function renameLevel(levels: StructureSettings['levels'], type: string, name: string): NonNullable<StructureSettings['levels']> {
  const trimmed = name.trim();
  return (levels ?? []).map((level) => (level.type === type ? { ...level, name: trimmed === '' ? null : name } : level)) as NonNullable<StructureSettings['levels']>;
}

/**
 * The fields after the panel's checkboxes for one level changed. The checkboxes speak only for the
 * capabilities they draw: one the installation does not offer here stays as it is, and so does the
 * rest of the level's entry - its `categories` (UX-12's grouping, chosen in its own dialog) above
 * all. *Done or open* is always carried.
 */
/**
 * The collection's entry types after the reader ticked `selected` of a level's `inUse` keys
 * (UC-FLW-01 check 3): every one ticked leaves the level out - it offers every type, including one
 * added later - and none ticked is not a choice, so the value stays as it was.
 */
export function chooseEntryTypesOf(
  offered: StructureSettings['entry_types'],
  type: string,
  inUse: readonly string[],
  selected: readonly string[],
): NonNullable<StructureSettings['entry_types']> {
  const current = { ...(offered ?? {}) } as Record<string, string[]>;
  const kept = inUse.filter((key) => selected.includes(key));
  if (kept.length === 0) return current as NonNullable<StructureSettings['entry_types']>;
  if (kept.length === inUse.length) delete current[type];
  else current[type] = kept;
  return current as NonNullable<StructureSettings['entry_types']>;
}

export function chooseFieldsOf(
  fields: StructureSettings['fields'],
  type: string,
  offered: readonly string[],
  selected: readonly string[],
): NonNullable<StructureSettings['fields']> {
  const own = fields?.[type];
  const beyond = (own?.capabilities ?? []).filter((capability) => !offered.includes(capability));
  const capabilities = [...offered.filter((capability) => capability === 'COMPLETION' || selected.includes(capability)), ...beyond];
  return { ...(fields ?? {}), [type]: { ...(own ?? {}), capabilities } } as NonNullable<StructureSettings['fields']>;
}
