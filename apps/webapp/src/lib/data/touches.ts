// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What a write to an entry makes stale, named precisely.
 *
 * A write that named `/items` - the prefix of everything - would make a retitled entry re-read
 * its comments, its reminders, its attachments and its series along with itself, none of which
 * moved; on a real server a title saved once is then twenty-one requests, and the third write of
 * a session meets the credential's burst. So the engine's names take two marks:
 * a trailing `$` ends the name at the path itself, and `*` stands for one segment - so these are
 * the three things an entry's own write changes, and the one shape a write that may reach other
 * entries takes.
 *
 * A collection's figure is not named here: it is counted on the collection's read, and a write to
 * an entry re-reads it through `figures.svelte.ts`, which gathers the changes of a second into one
 * read rather than re-reading the navigation per write.
 *
 * Pure and tested, and imported by every store that writes an entry and by `live.ts`, which maps
 * a record to the same names: the write's answer and the record for it must agree on what is
 * stale, or one of them reloads something the other did not.
 */

/** Every list and board: `POST /items:query`, whatever its document. */
export const ENTRY_LISTS = '/items:query';

/** The entry's own document, with or without `?expand=labels`, and nothing under it. */
export const entryDocument = (id: string): string => `/items/${id}$`;

/** The entry's history: every change to it is a step somebody may be reading. */
export const entryHistory = (id: string): string => `/items/${id}/activity`;

/** Every entry document a screen holds open - the open entry, and the one beside the list. */
export const ANY_ENTRY_DOCUMENT = '/items/*$';

/** Every entry history a screen holds open. */
export const ANY_ENTRY_HISTORY = '/items/*/activity';

/** What a write to one entry's own fields makes stale: the lists, its document, its history. */
export function touchesOf(id: string): readonly string[] {
  return [ENTRY_LISTS, entryDocument(id), entryHistory(id)];
}

/**
 * What a write that may reach entries beyond the one named makes stale - a move, a completion
 * (a parent's rule may complete the parent), an archive (the subtree follows), a bulk, a trash.
 * Every open document and history, and the lists; still not the threads and the reminders, which
 * no such write changes.
 */
export const TOUCHES_ANY_ENTRY: readonly string[] = [ENTRY_LISTS, ANY_ENTRY_DOCUMENT, ANY_ENTRY_HISTORY];

/**
 * What a write that may move an entry's status makes stale besides: in a collection a workflow
 * runs, ticking an entry off moves it to a done status, and a step stops or starts its
 * service-level clocks - so the open entry's steps and clocks are re-read with its document.
 */
export const TOUCHES_ANY_STATUS: readonly string[] = [...TOUCHES_ANY_ENTRY, '/items/*/steps', '/items/*/sla'];

/** One entry's status, the steps it offers and its clocks: what a change to it may move. */
export const entryStatus = (id: string): readonly string[] => [`/items/${id}/steps`, `/items/${id}/sla`];

/**
 * The configuration check (configuration.md §11): a write to a building block it reads - a
 * type, a workflow, a role, a field, a rule - may add or settle a finding, so each one names it.
 */
export const CONFIG_CHECK = '/config/check';

/**
 * The hub list, named whole: each hub's `viewer` carries the reader's role, the modules on and
 * their pages to review, so a write that moves one of the three names it. The prefix would read
 * every hub's options in use again.
 */
export const HUB_LIST = '/containers$';

/** What a membership granted, changed or taken away makes stale. */
export const MEMBERSHIP_TOUCHES: readonly string[] = ['/memberships', HUB_LIST];

/** What a group made, changed or deleted makes stale: its people hold the roles it holds. */
export const GROUP_TOUCHES: readonly string[] = ['/groups', ...MEMBERSHIP_TOUCHES];

/** What a module or an option switched makes stale: the switches, the manifest, every place's set. */
export const MODULE_TOUCHES: readonly string[] = ['/tenant/modules', '/meta/capabilities', '/containers/*/modules', HUB_LIST];
