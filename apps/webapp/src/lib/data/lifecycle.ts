// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The two lifecycle states that are not deletion, and the one that is.
 *
 * `domain-model.md` §3.4's state machine is the specification: active → archived and back, active
 * or archived → trashed, trashed → active within the retention period, and then the retention job.
 * The distinctions this module makes are the ones a screen gets wrong.
 *
 * **Archived is read-only, not hidden** (I-C3, I-W4). An archived thing is reachable and readable;
 * the area says once, at its top, why nothing in it can be changed, and its writing controls are
 * absent (design-system.md §4, case 5).
 *
 * **Archived in its own right is not the same as archived from above.** A container separates
 * `archived_at` from `effective_archived` precisely so a client can tell them apart, and they are
 * different offers: the first has an unarchive control here, the second has one on the thing above
 * it and none here. An **entry** has only `archived_at` — what reaches it from above is its
 * collection's archive alone (I-C3); an archived parent entry freezes itself, not its children.
 */

import type { WorkItem } from '@hubtask/sync-engine';

import type { Archival } from './containers.ts';

/**
 * Where an entry stands in the archive.
 *
 * `isBelowArchived` is the caller's, because the contract does not give an entry an
 * `effective_archived`: an archived collection makes its entries read-only (I-C3), which the screen
 * already knows from what it is drawing. Answer it with `isBelowArchived` below.
 */
export function archivalOfItem(item: WorkItem, isBelowArchived: boolean): Archival {
  if (item.archived_at) return 'archived';
  return isBelowArchived ? 'inherited' : 'active';
}

/**
 * Whether the children of an entry stand below something archived.
 *
 * Only the collection's archive reaches down. An archived entry is frozen itself, and a work
 * package under an archived task stays writable - "that is the model rather than an oversight"
 * (ArchiveWorkItem.go) - so the parent's own archival is deliberately not an input that decides.
 */
export function isBelowArchived(_parent: Archival, isCollectionArchived: boolean): boolean {
  return isCollectionArchived;
}

/** Milliseconds in a day, named once so the arithmetic below reads as what it is. */
const DAY = 24 * 60 * 60 * 1000;

/**
 * How many whole days are left before the retention job takes this for good.
 *
 * Rounded **up**, because a thing with eleven hours left has a day left as far as a decision goes,
 * and rounding down would tell somebody they had none while restore still worked. Never below
 * zero: a row past its period is one the job has not reached yet, and "−2 days" is not a sentence.
 *
 * `undefined` when the window is not known, which is the ordinary case rather than an error — the
 * period is the workspace's configuration and reading it needs `retention:read`, which an ordinary
 * member does not have. A number invented here would be a promise this client cannot keep.
 */
export function remainingDays(
  deletedAt: string,
  retainDays: number | undefined,
  now: number,
): number | undefined {
  if (retainDays === undefined) return undefined;
  const deleted = Date.parse(deletedAt);
  if (Number.isNaN(deleted)) return undefined;
  return Math.max(0, Math.ceil((deleted + retainDays * DAY - now) / DAY));
}

/**
 * Which endpoint puts a row back, and which one destroys it.
 *
 * The trash mixes containers and entries by design — the contract says so — so every row carries
 * the `kind` that says which of the two it is. A screen that guessed from the subtype would be
 * reading `HUB` and `TASK` out of a field the contract documents as free text.
 */
export function isContainer(kind: string): boolean {
  return kind === 'CONTAINER';
}

/** The kinds the one trash lists, in the contract's order (user-experience.md §5.9). */
export const TRASH_KINDS = ['CONTAINER', 'ITEM', 'PAGE', 'WHITEBOARD', 'GOAL', 'DASHBOARD', 'SPRINT', 'RELEASE', 'TIME_RECORD'] as const;
export type TrashKind = (typeof TRASH_KINDS)[number];

/** The kinds the trash puts back through their own `:restore` alone, by the path of their kind. */
const OBJECT_PATHS: Readonly<Partial<Record<TrashKind, string>>> = {
  GOAL: '/goals', DASHBOARD: '/dashboards', SPRINT: '/sprints', RELEASE: '/releases', TIME_RECORD: '/time-records',
};

/** The path that restores a goal, a dashboard, a sprint, a release or a time record; undefined for any other kind. */
export function objectRestorePath(kind: string, id: string): string | undefined {
  const at = OBJECT_PATHS[kind as TrashKind];
  return at ? `${at}/${id}:restore` : undefined;
}

/**
 * Whether a row of the trash can be restored from it: one of the kinds whose `:restore` this
 * client knows. A kind a newer server lists is shown without a restore rather than sent to the
 * wrong endpoint.
 */
export function isRestorable(kind: string): kind is TrashKind {
  return (TRASH_KINDS as readonly string[]).includes(kind);
}

/**
 * Whether a row can be deleted for good on its own: only an entry has `:purge`. A container, a
 * page and a whiteboard go when the trash is emptied or the period runs out.
 */
export function isPurgeableAlone(kind: string): boolean {
  return kind === 'ITEM';
}

/**
 * How many whole days are left until a moment the server named - the trash entry's `purge_after`,
 * the pass's own date. Rounded up and never below zero, for the reasons `remainingDays` gives.
 */
export function daysUntil(at: string, now: number): number | undefined {
  const moment = Date.parse(at);
  if (Number.isNaN(moment)) return undefined;
  return Math.max(0, Math.ceil((moment - now) / DAY));
}
