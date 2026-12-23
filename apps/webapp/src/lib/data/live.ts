// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What a change record makes stale, in this application's own paths.
 *
 * **The engine does not learn what a hub is.** It reads `entity`, `entity_id`, `container_id` and
 * `op`, hands them here, and invalidates what comes back — so this function is the one place that
 * knows a comment lives under `/items/{id}/comments` and a label under a container. That split is
 * `project-structure.md` §2.1's: the seam is the network, the paths are the product.
 *
 * **A record is a signal to re-read, never data to apply.** Nothing here touches `payload`. Applying
 * it would be a merge, and merging is the server's (ADR-0021, `offline-sync.md` §4) — which is also
 * why a record for something this client does not draw returns nothing at all rather than an
 * invalidation of everything.
 *
 * **The names are `touches.ts`'s**, the same ones a write declares, so the write's answer and the
 * record for it agree on what is stale - naming `/items` here would re-read an entry's thread, its reminders
 * and its series for a retitled entry, once for the write and again for each record of it.
 * `entity_id` is the record's own entity - a reminder's id on a reminder record, not its entry's -
 * which is why the reminders, the threads and the series are named with a star in place of the
 * entry: the record cannot name it, and only the open entry's are watched.
 *
 * **Two names for an entry, deliberately.** The change log records a work item as `item`
 * (`CreateWorkItem.recordChange`) and the purge records one as `work_item` (`Purge.go`). Both are
 * accepted here rather than one being picked: a client that guessed would go blind for whichever
 * writer it guessed against, and being tolerant of a name is cheaper than being wrong about one.
 */

import type { ChangeRecord, ResourceRequest } from '@hubtask/sync-engine';

import { ANY_ENTRY_DOCUMENT, ENTRY_LISTS, GROUP_TOUCHES, HUB_LIST, MODULE_TOUCHES, entryDocument, entryHistory, entryStatus } from './touches.ts';

/** The paths a change to an entry makes stale. */
function itemPaths(record: ChangeRecord): readonly string[] {
  const id = record.entity_id;
  return [
    // Every list and board, the entry's own document, and its history - a change made anywhere
    // is a step somebody may be reading. Not the thread, the reminders or the attachments under
    // it: each of those is an entity with a record of its own.
    ENTRY_LISTS,
    entryDocument(id),
    entryHistory(id),
    // Its status, steps and clocks, which somebody else's step or tick moves.
    ...entryStatus(id),
    // An entry that left for the trash, or came back from it, is a row of that screen too.
    ...(record.op === 'DELETE' ? ['/trash'] : []),
  ];
}

/**
 * What this record makes stale. Empty means "this changes nothing this client is showing".
 *
 * Empty is a real answer and the common one: a record about an entity this version does not draw
 * should cost nothing, and invalidating everything "to be safe" would turn one person's edit into
 * a reload of every screen in the workspace.
 */
export function pathsFor(record: ChangeRecord): readonly string[] {
  const id = record.entity_id;
  const container = record.container_id;

  switch (record.entity) {
    case 'item':
    case 'work_item':
      return itemPaths(record);

    case 'container':
      // The tree - the hubs, and the children of each - and the container's own document, which
      // is a heading and a row in the sidebar. And the entries: a record cannot say which field
      // moved without its payload, and a change of the structure in force moves what every entry
      // under it is marked hidden (domain-model.md §2) - for a hub, every collection that
      // inherits. A trashed container takes its entries to the trash under records of their own.
      return [
        HUB_LIST, `/containers/${id}$`, ENTRY_LISTS, ANY_ENTRY_DOCUMENT,
        ...(record.op === 'DELETE' ? ['/trash'] : []),
      ];

    case 'comment':
      // The thread it is in. `container_id` is the collection, so the entry is not in the record —
      // and a thread is read at `/items/{itemId}/comments`, which this record cannot name.
      // Every open thread is right and cheap: only the open entry's is watched.
      return ['/items/*/comments'];

    case 'label':
      // A label belongs to a collection and is drawn, expanded, on every entry that carries it:
      // the collection's labels, the lists, and every open document.
      return [...(container ? [`/containers/${container}/labels`] : ['/containers']), ENTRY_LISTS, ANY_ENTRY_DOCUMENT];

    case 'bucket':
      // The board's columns, and the lists that group by them.
      return [...(container ? [`/containers/${container}/buckets`] : ['/containers']), ENTRY_LISTS];

    case 'reminder':
      // The record names the reminder, not its entry.
      return ['/items/*/reminders'];

    case 'recurrence_rule':
      // The series, and the entry's own document, which carries `recurrence_rule_id`. The
      // occurrences a series makes arrive as entry records of their own.
      return ['/items/*/recurrence', ANY_ENTRY_DOCUMENT];

    case 'media_object':
      return [`/media/${id}`, '/items/*/attachments'];

    case 'membership':
    case 'group':
      // The reader's own role at a hub comes with the hub list.
      return GROUP_TOUCHES;

    case 'custom_field':
    case 'custom_field_definition':
      return ['/custom-fields', ENTRY_LISTS, ANY_ENTRY_DOCUMENT];

    case 'saved_view':
      return ['/views'];

    case 'template':
      return ['/templates'];

    case 'account':
      return [`/accounts/${id}`];

    case 'page':
    case 'whiteboard': {
      // Filed under its hub; a trash and a restore are upserts. The open page or board is not
      // re-read on an upsert: the writer's own body save records one too, and re-reading would
      // draw the saved body over the one being typed. A DELETE is a page gone from this reader -
      // and also what a save of a restricted page or a post records, so that one is re-read.
      const kind = record.entity === 'page' ? 'pages' : 'whiteboards';
      return [
        container ? `/hubs/${container}/${kind}` : `/hubs/*/${kind}`, '/trash',
        // The reader's pages to review are counted on the hub list.
        ...(kind === 'pages' ? [HUB_LIST] : []),
        ...(record.op === 'DELETE' ? [`/${kind}/${id}$`] : []),
      ];
    }

    case 'entry_type':
      return ['/entry-types'];

    case 'level':
      return ['/levels'];

    case 'link_type':
      return ['/link-types'];

    case 'workflow':
      return ['/workflows', '/items/*/steps'];

    case 'setting':
      // A module switched at the workspace or a hub (the record's place): the switches themselves,
      // every place's own set - a hub's switch moves its collections', the workspace's every
      // hub's - and the manifest, whose `modules_on` every other screen asks. The names are
      // `modules.switch`'s, so the switching client and every other one re-read the same. The
      // workspace's own record - under no hub - is also its name or look changing (ADR-0112), so
      // the look is read again and the header, the switcher and the tab follow, and the workspace
      // where this reader holds it.
      return [...MODULE_TOUCHES, ...(container ? [] : ['/tenant$', '/tenant/look'])];

    case 'whiteboard_comment':
      // Filed under the board's hub; the record names the comment, not its board, so every board's
      // thread that is being read: the open board's panel and the home's "to you".
      return ['/whiteboards/*/comments'];

    // Walked into a device's copy, and no read of this client is re-read on their record: each
    // is a decision, held to the walk's kinds by test/architecture, so that a new kind cannot
    // fall into `default` unnoticed.
    case 'custom_role':
    case 'entry_link':
    case 'role_grant':
    case 'cmdb_ci':
    case 'cmdb_relation':
    case 'cmdb_affected':
    case 'cmdb_ci_group':
    case 'cmdb_asset':
    case 'cmdb_catalogue':
    case 'entry_schedule':
    case 'goal_period':
    case 'goal':
    case 'goal_check_in':
    case 'dashboard':
    case 'sprint':
    case 'sprint_entry':
    case 'entry_estimate':
    case 'release':
    case 'release_entry':
    case 'time_record':
    case 'time_timer':
    case 'time_work_types':
    case 'time_policy':
    case 'timesheet':
    case 'time_capacities':
    case 'time_absence':
    case 'time_cost_rates':
    case 'time_budget':
    case 'portfolio':
    case 'agent_model':
    case 'agent':
    case 'agent_request':
    case 'agent_eval_case':
    case 'agent_eval_run':
    case 'approval':
    case 'entry_sla':
    case 'satisfaction_rating':
    case 'code_link':
    case 'file_link':
    case 'workflow_scheme':
      return [];

    default:
      // A newer server's entity. Nothing here draws it, so nothing here is stale — and a client
      // that reloaded everything on a name it had never met would punish the installation for
      // being ahead of it.
      return [];
  }
}

/** How long a burst of records is gathered before the reads it made stale reload, once each. */
export const LIVE_BATCH_MS = 300;

/**
 * Whether an entry record cannot change a list's answer: the list is one level of one collection
 * (`include_descendants: false`, a collection's level or board), the record is about an entry of
 * another collection, and the answer holds no row of that entry - an entry moved out still reloads
 * the list it left. A list over a subtree may span collections, so it is never left alone.
 */
export function unaffected(record: ChangeRecord, request: ResourceRequest, data: unknown): boolean {
  if (record.entity !== 'item' && record.entity !== 'work_item') return false;
  if (request.path !== ENTRY_LISTS || !record.container_id) return false;
  const scope = (request.body as { scope?: { container_id?: string; include_descendants?: boolean } } | undefined)?.scope;
  if (!scope?.container_id || scope.include_descendants !== false || scope.container_id === record.container_id) return false;
  const answer = data as { data?: readonly { id?: string }[]; groups?: readonly { data?: readonly { id?: string }[] }[] } | null;
  if (!answer || !Array.isArray(answer.data)) return false;
  const rows = [...answer.data, ...(answer.groups ?? []).flatMap((group) => group.data ?? [])];
  return !rows.some((row) => row?.id === record.entity_id);
}

/**
 * The container a record says access was revoked to, or nothing when it is not that kind.
 *
 * `offline-sync.md` §6 and §9 rule 3 bind a client to **delete what it holds** for a container it
 * lost. This client holds a cache and nothing more, so "delete" is "drop it and stop showing it" —
 * but the obligation is the same one, and pretending a record we cannot act on is only a hint would
 * be reading the rule as advice.
 */
export function revokedContainerOf(record: ChangeRecord): string | undefined {
  if (record.op !== 'ACCESS_REVOKED') return undefined;
  // The container itself is the subject when the entity is a container; otherwise the record names
  // the container the lost thing lived in.
  if (record.entity === 'container') return record.entity_id;
  return record.container_id ?? undefined;
}
