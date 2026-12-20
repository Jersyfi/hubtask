// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The replica: the local copy of the workspace, written from what the server sends and from
// nothing else (offline-sync.md §2, §3).
//
// **Nothing here merges.** A record is the server's decision, already taken: an initial
// synchronisation carries whole objects, a delta carries the field that moved under the clock
// that decided it, a set change carries the element and whether it is in or out. Applying that to
// the stored copy is transcription. What would be a merge - two values for one field, and a rule
// choosing - happens on the server when a push meets it, and reaches this store as one more
// record like any other (ADR-0021, §4).
//
// Records are held by collection, keyed on the identifier, and a collection is the entity's name
// as the server sends it - `containers`, `items`, and for an entity this build has never heard of
// its own name, unchanged. That is rule 7 of §9 from the store's side: a record is kept as it came,
// fields this client does not read included, so that a later version of this client, or a push
// that sends the object back, finds them where the server put them.

import type { Clock, Storage } from './ports.ts';
import type { ChangeRecord, StoredRecord } from './schema.ts';
import type { DeviceIdentity } from './device.ts';
import type { HlcReading } from './hlc.ts';

/** The store's own collection: the cursor, the device, the clock. Never a server entity. */
export const META = 'meta';
/** The application's collection of live documents' unsent words (offline-sync.md §13). */
export const LIVE_UNSENT = 'live_unsent';
/** The conflicts the server answered, beside the entries they concern (queue.ts). */
const CONFLICTS = 'conflicts';
/** Where a captured file's bytes wait, under its operation's identifier, until they are up. */
export const FILES = 'files';
/**
 * The collections that are the device's rather than the server's: the store's own records, the
 * queue's three (queue.ts), a captured file's bytes and a live document's unsent words. A walk
 * over the replica's entities skips them, and emptying the replica keeps them - what a device did
 * offline is not stale because its copy is.
 */
export const OWN_COLLECTIONS: ReadonlySet<string> = new Set([META, 'queue', 'rejected', CONFLICTS, FILES, LIVE_UNSENT]);

/** Where the delta left off, and what the server said beside it. */
export interface SyncPosition {
  readonly cursor?: string;
  /** The window the server named on the last pull or snapshot: how long a cursor stays usable. */
  readonly tombstoneWindowDays?: number;
  /** The server's own time on that answer, for a client that wants to show how far behind it is. */
  readonly serverTime?: string;
  /** When this position was written, by the injected clock. */
  readonly at: number;
}

/**
 * The names the server uses for the entities the schema types name, both spellings of an entry
 * included (`live.ts` explains the two). Anything else is held under its own name.
 */
export function collectionOf(entity: string): string {
  switch (entity) {
    case 'item':
    case 'work_item':
      return 'items';
    case 'container':
      return 'containers';
    case 'bucket':
      return 'buckets';
    case 'label':
      return 'labels';
    case 'comment':
      return 'comments';
    case 'entry_type':
      return 'entry_types';
    case 'level':
      return 'levels';
    case 'link_type':
      return 'link_types';
    case 'entry_link':
      return 'entry_links';
    case 'entry_schedule':
      return 'entry_schedules';
    case 'sprint':
      return 'sprints';
    case 'sprint_entry':
      return 'sprint_entries';
    case 'entry_estimate':
      return 'entry_estimates';
    case 'release':
      return 'releases';
    case 'release_entry':
      return 'release_entries';
    case 'custom_field':
      return 'custom_fields';
    case 'time_record':
      return 'time_records';
    case 'time_timer':
      return 'time_timers';
    case 'timesheet':
      return 'timesheets';
    case 'time_absence':
      return 'time_absences';
    case 'time_budget':
      return 'time_budgets';
    case 'workflow':
      return 'workflows';
    case 'custom_role':
      return 'custom_roles';
    case 'goal_period':
      return 'goal_periods';
    case 'goal':
      return 'goals';
    case 'goal_check_in':
      return 'goal_check_ins';
    case 'dashboard':
      return 'dashboards';
    case 'portfolio':
      return 'portfolios';
    case 'agent':
      return 'agents';
    case 'agent_model':
      return 'agent_models';
    case 'agent_request':
      return 'agent_requests';
    case 'agent_eval_case':
      return 'agent_cases';
    case 'agent_eval_run':
      return 'agent_runs';
    case 'role_grant':
      return 'role_grants';
    case 'page':
      return 'pages';
    case 'approval':
      return 'approvals';
    case 'entry_sla':
      return 'entry_slas';
    case 'satisfaction_rating':
      return 'satisfaction_ratings';
    case 'code_link':
      return 'code_links';
    case 'file_link':
      return 'file_links';
    case 'whiteboard':
      return 'whiteboards';
    case 'cmdb_ci':
      return 'cis';
    case 'cmdb_relation':
      return 'ci_relations';
    case 'cmdb_affected':
      return 'ci_affected';
    case 'cmdb_ci_group':
      return 'ci_groups';
    case 'cmdb_asset':
      return 'ci_assets';
    default:
      return entity;
  }
}

type Document = Record<string, unknown>;

/**
 * Whether a held record goes with the containers gone: by its filing where it has one, else by
 * what its document names.
 */
function filedUnder(held: StoredRecord<Document>, gone: ReadonlySet<string>): boolean {
  if ('containerId' in held) return typeof held.containerId === 'string' && gone.has(held.containerId);
  const { collection_id: collectionId, container_id: containerId } = held.document;
  return (typeof collectionId === 'string' && gone.has(collectionId)) || (typeof containerId === 'string' && gone.has(containerId));
}

/** A set change as a record carries it: which set, which element, in or out. */
function setChangeOf(payload: Document): { set: string; element: string; op: 'add' | 'remove' } | undefined {
  const { set, element_id: element, op } = payload;
  if (typeof set !== 'string' || typeof element !== 'string') return undefined;
  if (op !== 'add' && op !== 'remove') return undefined;
  return { set, element, op };
}

export class Replica {
  readonly #storage: Storage;
  readonly #clock: Clock;

  constructor(storage: Storage, clock: Clock) {
    this.#storage = storage;
    this.#clock = clock;
  }

  /** The store beneath, for the engine's own reads. */
  get store(): Storage {
    return this.#storage;
  }

  // ------------------------------------------------------------------ what the store knows

  async position(): Promise<SyncPosition | undefined> {
    return this.#storage.get<SyncPosition>(META, 'position');
  }

  async hold(position: Omit<SyncPosition, 'at'>): Promise<void> {
    await this.#storage.put<SyncPosition>(META, 'position', { ...position, at: this.#clock.now() });
  }

  async device(): Promise<DeviceIdentity | undefined> {
    return this.#storage.get<DeviceIdentity>(META, 'device');
  }

  async holdDevice(device: DeviceIdentity): Promise<void> {
    await this.#storage.put(META, 'device', device);
  }

  async hlc(): Promise<HlcReading | undefined> {
    return this.#storage.get<HlcReading>(META, 'hlc');
  }

  async holdHlc(reading: HlcReading): Promise<void> {
    await this.#storage.put(META, 'hlc', reading);
  }

  /**
   * The fresh snapshots the application asked for, by the name it asked under: `pending` until a
   * snapshot has been read whole, `done` from then on. Kept in the store rather than in memory,
   * because "once per device" has to survive a reload, and kept through `empty()`, because a copy
   * synchronised again for another reason does not make a name askable again.
   */
  async resynchronisations(): Promise<Readonly<Record<string, 'pending' | 'done'>>> {
    return (await this.#storage.get<Record<string, 'pending' | 'done'>>(META, 'resynchronisations')) ?? {};
  }

  async holdResynchronisations(held: Readonly<Record<string, 'pending' | 'done'>>): Promise<void> {
    await this.#storage.put(META, 'resynchronisations', held);
  }

  // ------------------------------------------------------------------ what the server sent

  /**
   * One record the server sent, transcribed and filed: held under the container its envelope
   * names, or under none where the envelope names none (`StoredRecord.containerId`).
   */
  async apply(record: ChangeRecord): Promise<void> {
    return this.#apply(record, true);
  }

  /**
   * One record the device wrote itself - a prediction, an answer it adopts, a placed element -
   * transcribed without filing: the queue's records carry no envelope of the server's, so the
   * record keeps the container it was held under.
   */
  async transcribe(record: ChangeRecord): Promise<void> {
    return this.#apply(record, false);
  }

  async #apply(record: ChangeRecord, filed: boolean): Promise<void> {
    switch (record.op) {
      case 'UPSERT':
        return this.#upsert(record, filed);
      case 'DELETE':
        return this.#delete(record);
      case 'ACCESS_REVOKED':
        // What a subtree deletion does, at the root the record names (§6). The root is the
        // container the grant covered; the record's own identity is that container too where
        // the server spelled it so.
        return this.#deleteSubtree(record.container_id ?? record.entity_id);
      default:
        // An operation this build does not know. Kept out of the store rather than guessed at:
        // the cursor still moves past it, and a later build reads the server again.
        return;
    }
  }

  async #upsert(record: ChangeRecord, filed: boolean): Promise<void> {
    const collection = collectionOf(record.entity);
    const id = record.entity_id;
    const payload = (record.payload ?? undefined) as Document | undefined;
    const existing = await this.#storage.get<StoredRecord<Document>>(collection, id);
    const seenAt = this.#clock.now();
    // The server leaves the key out where it files the record under no container.
    const filing = filed
      ? { containerId: record.container_id ?? null }
      : existing && 'containerId' in existing ? { containerId: existing.containerId ?? null } : {};

    if (payload === undefined) {
      // Nothing moved that the record spells out - a touch. The copy is kept and marked seen.
      if (existing) await this.#storage.put(collection, id, { ...existing, seenAt });
      return;
    }

    const setChange = setChangeOf(payload);
    if (setChange) {
      // A set travels element by element beside the entry, never inside its document (§4.2): the
      // document the server sends for an entry carries no labels, and a whole object arriving
      // later must not take the elements with it.
      const sets = { ...(existing?.sets ?? {}) };
      const held = new Set(sets[setChange.set] ?? []);
      if (setChange.op === 'add') held.add(setChange.element);
      else held.delete(setChange.element);
      sets[setChange.set] = [...held];
      await this.#storage.put<StoredRecord<Document>>(collection, id, {
        id,
        document: existing?.document ?? { id },
        version: existing?.version ?? 0,
        seenAt,
        sets,
        hlc: record.hlc ?? existing?.hlc,
        ...filing,
      });
      return;
    }

    const whole = payload.id === id;
    const document: Document = whole ? payload : { ...(existing?.document ?? { id }), ...payload };
    const version = typeof document.version === 'number' ? document.version : (existing?.version ?? 0);
    await this.#storage.put<StoredRecord<Document>>(collection, id, {
      id,
      document,
      version,
      seenAt,
      ...(existing?.sets ? { sets: existing.sets } : {}),
      hlc: record.hlc ?? existing?.hlc,
      ...filing,
    });
  }

  async #delete(record: ChangeRecord): Promise<void> {
    const collection = collectionOf(record.entity);
    if (collection === 'containers') {
      await this.#deleteSubtree(record.entity_id);
      return;
    }
    await this.#storage.delete(collection, record.entity_id);
    if (collection === 'items') await this.#deleteUnderItems(new Set([record.entity_id]));
    if (collection === 'whiteboards') await this.#deleteBoardComments(record.entity_id);
  }

  /** A board's comments leave the device with the board (ADR-0108); the server records none. */
  async #deleteBoardComments(boardId: string): Promise<void> {
    const name = collectionOf('whiteboard_comment');
    for (const held of await this.#storage.all<StoredRecord<Document>>(name)) {
      if (held.document?.whiteboard_id === boardId) await this.#storage.delete(name, held.id);
    }
  }

  /**
   * Everything under a container, by the tree the containers describe: the container, every
   * container below it, every record filed under any of them, every record that points at one of
   * their entries, and the conflicts of those entries, which hold another person's words (§4.2's
   * subtree deletion, §6's revocation). A record filed under no container is the whole
   * workspace's and stays; one held from before the filing is judged by what its document names.
   */
  async #deleteSubtree(rootId: string): Promise<void> {
    const containers = await this.#storage.all<StoredRecord<Document>>('containers');
    const gone = new Set<string>([rootId]);
    let grew = true;
    while (grew) {
      grew = false;
      for (const container of containers) {
        const parent = container.document.parent_id;
        if (!gone.has(container.id) && typeof parent === 'string' && gone.has(parent)) {
          gone.add(container.id);
          grew = true;
        }
      }
    }
    for (const id of gone) await this.#storage.delete('containers', id);

    const items = new Set<string>();
    for (const name of await this.#storage.collections()) {
      if (OWN_COLLECTIONS.has(name) || name === 'containers') continue;
      for (const held of await this.#storage.all<StoredRecord<Document>>(name)) {
        if (!held.document) continue;
        if (!filedUnder(held, gone)) continue;
        await this.#storage.delete(name, held.id);
        if (name === 'items') items.add(held.id);
      }
    }
    await this.#deleteUnderItems(items);
    for (const conflict of await this.#storage.all<{ id: string; itemId?: string }>(CONFLICTS)) {
      if (conflict.itemId !== undefined && items.has(conflict.itemId)) await this.#storage.delete(CONFLICTS, conflict.id);
    }
  }

  /**
   * After the snapshot asked for under `filing`: the records still held without a filing are
   * those the snapshot should have rewritten and did not, so the person can no longer read them.
   * A record the device made and has not had answered (`pending`), and one a queued mutation
   * names (`spared`, as `collection` NUL `id`), stay. Answers how many went.
   */
  async sweepUnfiled(spared: ReadonlySet<string>): Promise<number> {
    let swept = 0;
    for (const name of await this.#storage.collections()) {
      if (OWN_COLLECTIONS.has(name)) continue;
      for (const held of await this.#storage.all<StoredRecord<Document>>(name)) {
        if ('containerId' in held || held.pending || spared.has(`${name}\u0000${held.id}`)) continue;
        await this.#storage.delete(name, held.id);
        swept += 1;
      }
    }
    return swept;
  }

  /** Every record that names one of these entries as its own: comments, reminders, rules. */
  async #deleteUnderItems(items: ReadonlySet<string>): Promise<void> {
    if (items.size === 0) return;
    for (const name of await this.#storage.collections()) {
      if (OWN_COLLECTIONS.has(name) || name === 'items' || name === 'containers') continue;
      for (const held of await this.#storage.all<StoredRecord<Document>>(name)) {
        if (!held.document) continue;
        const itemId = held.document.item_id;
        if (typeof itemId === 'string' && items.has(itemId)) await this.#storage.delete(name, held.id);
      }
    }
  }

  /**
   * Empties the replica and forgets the position, and keeps the device and the queue: what
   * `sync.cursor_too_old` asks for (§7, §9.4). The device is the same device - it is the copy
   * that is stale, not the identity - and a store that minted a new one on every resync would
   * leave a row per resync in the server's list. The queue is what the person did, and a stale
   * copy is no reason to lose it.
   */
  async empty(): Promise<void> {
    for (const name of await this.#storage.collections()) {
      if (OWN_COLLECTIONS.has(name)) continue;
      for (const held of await this.#storage.all<{ id: string }>(name)) await this.#storage.delete(name, held.id);
    }
    await this.#storage.delete(META, 'position');
  }
}
