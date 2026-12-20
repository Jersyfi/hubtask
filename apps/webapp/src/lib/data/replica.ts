// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the replica answers while the server cannot be reached, in this application's own
 * paths — the shape `live.ts` follows for the other direction.
 *
 * **The engine does not learn which path is a list of what.** It hands the request and the store
 * here, and this answers the document the path would have answered: the tree and one node, a
 * level's entries in the server's order, one entry, the collections the snapshot delivered. What
 * comes back is exactly what the server would have sent for that read, so that no component learns
 * where its data came from — the state carries `source: 'replica'`, and that is the whole of the
 * difference a screen sees.
 *
 * **`undefined` is a real answer and the common one.** A path the replica cannot answer is `failed`
 * as it would have been, named `sync.needs_connection`. Four kinds refuse *by design*, and the test
 * lists them: `/items:query` with a filter, a sort other than the manual order or a grouping other
 * than the board's, because the query language is the server's (ADR-0026) and answering a filter
 * from the copy would be a second implementation of it; `/search`, for the same reason twice over;
 * `/activity`, because the history is not synchronised (offline-sync.md §3.1 walks no history);
 * and the administration's data — accounts, groups, memberships, tokens, audit, backups,
 * providers, quotas — because §1's right column *is* administration.
 *
 * **The plain question a level asks is answered.** This client reads a level and a board through
 * `POST /items:query` (`items.svelte.ts`), not through `GET /items`; the question it asks there is
 * its own — a scope, the manual order, archived included, labels expanded — and a copy can answer
 * that without knowing the language. A board grouped by bucket is the same question in columns.
 */

import { OWN_COLLECTIONS, orderKeyBetween, type QueuedWrite, type ResourceRequest, type Storage, type StoredRecord, type VocabularyEntity } from '@hubtask/sync-engine';
import { ticketKeyOf } from './ticket.ts';

type Document = Record<string, unknown>;

/** A page, as the contract's envelope spells one: everything, on one page, no successor. */
const page = <T>(data: readonly T[]) => ({ data, page: { next_cursor: null, has_more: false } });

/** `order_key ASC` — the manual order, and the order the server lists in. */
const byOrderKey = (a: Document, b: Document): number => {
  const x = String(a.order_key ?? '');
  const y = String(b.order_key ?? '');
  return x < y ? -1 : x > y ? 1 : 0;
};

/** The documents of one collection, the sets an entry carries folded into the fields the API spells. */
async function documents(storage: Storage, collection: string): Promise<Document[]> {
  const held = await storage.all<StoredRecord<Document>>(collection);
  const rows = held.map((record) => withSets(record));
  return collection === 'items' ? marked(storage, rows) : rows;
}

// ---------------------------------------------------------------------------------------------
// What a collection hides of an entry (domain-model.md §2, "Narrowing hides, it never deletes").
// ---------------------------------------------------------------------------------------------

/** One type as the installation offers it: `/meta/capabilities`' `item_types`. */
export interface BoundType {
  readonly type?: string;
  readonly capabilities?: readonly string[];
}

/** A container's structure in force, as far as the mark reads it: its levels and fields. */
export interface StructureShape {
  readonly levels?: readonly { readonly type?: string }[];
  /** The whole ladder, where the structure answers one; `levels` then shows its system levels only. */
  readonly ladder?: readonly { readonly shape?: string }[];
  readonly fields?: Readonly<Record<string, { readonly capabilities?: readonly string[] } | undefined>>;
}

/**
 * The shapes the structure offers: every rung's of its ladder, else those of its levels. The server
 * offers by shape over the whole ladder (`NewOffered`), so an entry on a level of the workspace's
 * own is shown where its shape is held.
 */
const offeredShapes = (structure: StructureShape): Set<string | undefined> =>
  new Set(structure.ladder ? structure.ladder.map((rung) => rung.shape) : (structure.levels ?? []).map((level) => level.type));

/** `WorkItem.hidden`, as the server answers it on every read the replica stands in for. */
export interface EntryHidden {
  readonly level: boolean;
  readonly capabilities: string[];
  /** How many live entries under a shown entry the collection hides; set by `marked`. */
  readonly below?: number;
}

/** An entry as `belowOf` reads it: its type, its parent and whether it is live. */
export interface HeldEntry {
  readonly id: string;
  readonly type: string;
  readonly parent_id?: string | null;
  readonly deleted_at?: string | null;
  readonly archived_at?: string | null;
}

/**
 * How many live entries under a shown entry the collection hides (UC-WRK-24 check 4): every one
 * under it whose own level, or a level between, is not offered - the server's count
 * (`EntryGate.countBelow`), held to the same table (`below` in `api/fixtures/hidden-entries.json`).
 * Zero for an entry hidden itself; its whole subtree is hidden with it.
 */
export function belowOf(
  entry: HeldEntry,
  ancestors: readonly string[],
  children: ReadonlyMap<string, readonly HeldEntry[]>,
  structure: StructureShape,
  types: readonly BoundType[],
): number {
  if (hiddenOf(entry.type, ancestors, structure, types).level) return 0;
  const held = new Set(types.map((row) => row.type));
  const levels = offeredShapes(structure);
  const hides = (type: string) => held.has(type) && !levels.has(type);
  let count = 0;
  const walk = (id: string, hidden: boolean, depth: number): void => {
    if (depth > 16) return;
    for (const child of children.get(id) ?? []) {
      if (child.deleted_at || child.archived_at) continue;
      const under = hidden || hides(child.type);
      if (under) count += 1;
      walk(child.id, under, depth + 1);
    }
  };
  walk(entry.id, false, 0);
  return count;
}

/**
 * Whether the server applies a page's, a board's and a container's move from the queue
 * (`features.offline_moves`), handed over with the manifest as the types are (C-86). Until it is
 * known, a move is not queued: an older server would refuse each one as an unknown kind.
 */
let offlineMoves = false;

export function useOfflineMoves(features: Readonly<Record<string, unknown>> | undefined): void {
  offlineMoves = features?.offline_moves === true;
}

/**
 * The installation's types, handed over by `capabilities.svelte.ts` when the manifest arrives.
 * Until then no mark is answered: before the manifest nothing is shown as available, and a mark
 * derived from a guess would say something the client cannot know.
 */
let bound: readonly BoundType[] | undefined;

export function useBound(types: readonly BoundType[] | undefined): void {
  bound = types;
}

/**
 * What the collection hides of an entry of this type under these ancestors (nearest first): the
 * server's own rule (`StructureEntries.go`), held to the same table (`api/fixtures/hidden-entries.json`).
 * Sync records carry no mark - a change of a structure would otherwise rewrite every entry under it -
 * so the replica derives it from the container's structure, and the two answers must not drift.
 */
export function hiddenOf(
  type: string,
  ancestors: readonly string[],
  structure: StructureShape,
  types: readonly BoundType[],
): EntryHidden {
  const held = new Map(types.filter((row) => typeof row.type === 'string').map((row) => [row.type as string, row]));
  const levels = offeredShapes(structure);
  const level = [type, ...ancestors].some((each) => held.has(each) && !levels.has(each));
  const offered = structure.fields?.[type]?.capabilities;
  const capabilities = offered === undefined
    ? []
    : (held.get(type)?.capabilities ?? []).filter((capability) => capability !== 'COMPLETION' && !offered.includes(capability));
  return { level, capabilities };
}

/** The structure in force a container's record carries, or `undefined` for one from before it. */
function structureOf(container: Document | undefined): StructureShape | undefined {
  const structure = container?.structure as { settings?: StructureShape } | undefined;
  return structure?.settings?.levels || structure?.settings?.ladder ? structure.settings : undefined;
}

/**
 * Asks for the fresh snapshot `offline-sync.md` §4.2 promises a copy taken before the server
 * answered `structure`: where the manifest announces `features.structure` and a container is held
 * without one. Without it, a *List* collection read offline would offer what the installation
 * offers, and a write made there would be refused at the push. The engine keeps the "once per
 * device" and lets the request wait while offline; this only says when one is due, and it may say
 * so twice - from the manifest's arrival and from the store's attachment, whichever comes last.
 */
export async function fetchStructureAfresh(
  sync: { readonly storage: Storage | undefined; resynchronise(reason: string): Promise<boolean> },
  features: Readonly<Record<string, unknown>> | undefined,
): Promise<boolean> {
  const storage = sync.storage;
  if (features?.structure !== true || !storage) return false;
  const containers = await storage.all<StoredRecord<Document>>('containers');
  if (!containers.some((held) => held.document?.structure === undefined)) return false;
  return sync.resynchronise('structure');
}

/**
 * Asks for the fresh snapshot that files a copy taken before the engine filed each record by the
 * container the server named (UC-SYN-04 check 1): where any record of the server's is
 * held without `containerId`. Until it completes, a revocation judges such a record by its
 * document; once it has, the engine sweeps what the snapshot no longer delivered. Once per device,
 * waiting offline, as `fetchStructureAfresh`.
 */
export async function fileAfresh(
  sync: {
    readonly storage: Storage | undefined;
    resynchronisations(): Promise<Readonly<Record<string, string>>>;
    resynchronise(reason: string): Promise<boolean>;
  },
): Promise<boolean> {
  const storage = sync.storage;
  // Asked once: every later start would read the whole copy for nothing.
  if (!storage || (await sync.resynchronisations()).filing !== undefined) return false;
  for (const name of await storage.collections()) {
    if (OWN_COLLECTIONS.has(name)) continue;
    const held = await storage.all<StoredRecord<Document>>(name);
    if (held.some((record) => !('containerId' in record))) return sync.resynchronise('filing');
  }
  return false;
}

/** The entries with their marks, where the installation and the container's structure are known. */
async function marked(storage: Storage, rows: Document[]): Promise<Document[]> {
  if (!bound || rows.length === 0) return rows;
  const containers = new Map((await storage.all<StoredRecord<Document>>('containers')).map((record) => [record.id, record.document]));
  const items = new Map((await storage.all<StoredRecord<Document>>('items')).map((record) => [record.id, record.document]));
  const types = bound;
  const children = new Map<string, HeldEntry[]>();
  for (const [id, item] of items) {
    if (typeof item.parent_id !== 'string' || typeof item.type !== 'string') continue;
    const siblings = children.get(item.parent_id) ?? [];
    siblings.push({ ...(item as Omit<HeldEntry, 'id'>), id: String(id) });
    children.set(item.parent_id, siblings);
  }
  return rows.map((row) => {
    const structure = structureOf(containers.get(String(row.collection_id)));
    if (!structure || typeof row.type !== 'string') return row;
    const ancestors: string[] = [];
    for (let at = items.get(String(row.parent_id)); at && ancestors.length < 16; at = items.get(String(at.parent_id))) {
      if (typeof at.type === 'string') ancestors.push(at.type);
    }
    const below = belowOf({ id: String(row.id), type: row.type }, ancestors, children, structure, types);
    return { ...row, hidden: { ...hiddenOf(row.type, ancestors, structure, types), below } };
  });
}

/**
 * An entry's document as the API would send it with `expand: ['labels']`: the sets the replica
 * keeps beside the document become `label_ids` and `member_ids`. Held beside rather than inside,
 * because the server's document carries no sets and a whole object arriving later must not take
 * them with it (`replica.ts` in the package).
 */
function withSets(record: StoredRecord<Document>): Document {
  const sets = record.sets ?? {};
  return {
    ...record.document,
    ...(sets.labels ? { label_ids: [...sets.labels] } : {}),
    ...(sets.members ? { member_ids: [...sets.members] } : {}),
  };
}

/** A `setting` record's rows (offline-sync.md §3.1): each module, on or not, and its options in use. */
type SwitchRows = readonly { readonly module: string; readonly on: boolean; readonly options?: readonly { readonly option: string; readonly on: boolean }[] }[];

const rowsOf = (record: Document | undefined): SwitchRows | undefined =>
  Array.isArray(record?.modules) ? (record.modules as SwitchRows) : undefined;

/**
 * What `GET /containers/{id}/modules` answers while the server is away (UC-WRK-50 checks 6 and 7):
 * the hub's `setting` record as it was last written or walked - its modules on and their options
 * in use, as `module.option` -, narrowed at a collection by the options its own record leaves out.
 * Without the hub's record the server decides.
 */
async function modulesHeld(storage: Storage, containerId: string): Promise<unknown> {
  const container = await one(storage, 'containers', containerId);
  if (!container) return undefined;
  const hubId = container.type === 'HUB' ? containerId : String(container.parent_id ?? '');
  const hub = rowsOf(await one(storage, 'setting', hubId));
  if (!hub) return undefined;
  const leftOut = new Set((rowsOf(container.type === 'HUB' ? undefined : await one(storage, 'setting', containerId)) ?? [])
    .flatMap((row) => (row.options ?? []).filter((option) => !option.on).map((option) => `${row.module.toLowerCase()}.${option.option}`)));
  const on = hub.filter((row) => row.on);
  return {
    modules_on: on.map((row) => row.module),
    options_on: on.flatMap((row) => (row.options ?? []).filter((option) => option.on).map((option) => `${row.module.toLowerCase()}.${option.option}`))
      .filter((name) => !leftOut.has(name)),
  };
}

async function one(storage: Storage, collection: string, id: string): Promise<Document | undefined> {
  const record = await storage.get<StoredRecord<Document>>(collection, id);
  if (!record) return undefined;
  const document = withSets(record);
  return collection === 'items' ? (await marked(storage, [document]))[0] : document;
}

// ---------------------------------------------------------------------------------------------
// References resolved from the copy (P-19)
// ---------------------------------------------------------------------------------------------

const REFERENCE_STORES: Readonly<Record<string, string>> = {
  ENTRY: 'items', HUB: 'containers', COLLECTION: 'containers', PAGE: 'pages', WHITEBOARD: 'whiteboards',
  CI: 'cis', GOAL: 'goals', DASHBOARD: 'dashboards',
};

const text = (value: unknown): string | undefined => (typeof value === 'string' && value !== '' ? value : undefined);

/**
 * What `POST /references:resolve` answers, from the device's copy: the walk delivers only what the
 * reader may read, so an object held - live, and not hidden by its collection - is shown as the
 * server shows it, and one not held only by its address with `available: false`, as the server
 * answers one the reader may not see. A view is the server's alone (its query is the language's),
 * so offline it is not resolved either.
 */
export async function resolveHeld(storage: Storage, body: unknown): Promise<Document[]> {
  const asked = (body as { references?: readonly { kind?: string; id?: string; anchor?: string }[] } | undefined)?.references ?? [];
  const out: Document[] = [];
  for (const reference of asked.slice(0, 100)) {
    const kind = String(reference.kind ?? '');
    const id = String(reference.id ?? '');
    const anchor = reference.anchor ?? null;
    const unavailable = { kind, id, anchor, available: false };
    const store = REFERENCE_STORES[kind];
    const held = store ? await one(storage, store, id) : undefined;
    if (!held || held.deleted_at || held.trashed_at) {
      out.push(unavailable);
      continue;
    }
    const target: Document = { kind, id, anchor, available: true };
    switch (kind) {
      case 'ENTRY': {
        if ((held.hidden as EntryHidden | undefined)?.level) {
          out.push(unavailable);
          continue;
        }
        const collection = await one(storage, 'containers', String(held.collection_id));
        const number = typeof held.number === 'number' && held.number > 0 ? held.number : null;
        Object.assign(target, {
          title: held.title, level: held.type, entry_type: text(held.entry_type) ?? String(held.type ?? '').toLowerCase(),
          completed: (held.completion as { is_completed?: boolean } | undefined)?.is_completed === true,
          archived: Boolean(held.archived_at), collection_id: held.collection_id, number,
          key: ticketKeyOf({ handle: text(collection?.handle), key_prefix: text(collection?.key_prefix) }, number) ?? null,
          start_at: held.start_at ?? null, due_at: held.due_at ?? null,
        });
        break;
      }
      case 'HUB':
      case 'COLLECTION':
        if (held.type !== kind) {
          out.push(unavailable);
          continue;
        }
        Object.assign(target, { title: held.name, archived: Boolean(held.archived_at), key: text(held.handle) ?? null });
        break;
      case 'PAGE':
        Object.assign(target, { title: held.title, archived: Boolean(held.archived), hub_id: held.hub_id, icon: text(held.icon) ?? null });
        break;
      case 'WHITEBOARD':
        Object.assign(target, { title: held.title, hub_id: held.hub_id, ...(Array.isArray(held.elements) ? { element_count: held.elements.length } : {}) });
        break;
      case 'CI':
        Object.assign(target, { title: held.name, hub_id: held.hub_id, ci_class: held.class ?? held.ci_class, stage: held.stage });
        break;
      case 'GOAL':
        Object.assign(target, { title: held.title, status: held.status, ...(text(held.hub_id) ? { hub_id: held.hub_id } : {}) });
        break;
      case 'DASHBOARD':
        Object.assign(target, { title: held.name, ...(text(held.hub_id) ? { hub_id: held.hub_id } : {}) });
        break;
    }
    out.push(target);
  }
  return out;
}

/**
 * The plain level question - or an entry's whole subtree, which the entry page asks for in one
 * read - or nothing for one the copy would have to understand.
 */
function levelScope(body: unknown): { container_id?: string; item_id?: string; group?: boolean; descendants?: boolean } | undefined {
  if (body === null || typeof body !== 'object') return undefined;
  const query = body as Record<string, unknown>;
  if (query.filter !== undefined) return undefined;
  const sort = query.sort;
  const manual = sort === undefined
    || (Array.isArray(sort) && sort.length === 1 && (sort[0] as Document)?.field === 'order_key' && (sort[0] as Document)?.dir === 'ASC');
  if (!manual) return undefined;
  const group = query.group_by as Document | undefined;
  if (group !== undefined && group.field !== 'bucket_id') return undefined;
  const scope = query.scope as Document | undefined;
  if (!scope) return undefined;
  const containerId = typeof scope.container_id === 'string' ? scope.container_id : undefined;
  const itemId = typeof scope.item_id === 'string' ? scope.item_id : undefined;
  if (!containerId && !itemId) return undefined;
  // A whole collection or hub at once is a question no screen asks of the copy; an entry's
  // subtree is bounded by the levels below it and is what its page shows.
  if (scope.include_descendants && (!itemId || group !== undefined)) return undefined;
  return { container_id: containerId, item_id: itemId, group: group !== undefined, descendants: scope.include_descendants === true };
}

/**
 * The entries of one level - a collection's own, or one entry's children - in the manual order;
 * or everything under one entry, the anchor left out as the server leaves it out.
 */
async function level(storage: Storage, scope: { container_id?: string; item_id?: string; descendants?: boolean }): Promise<Document[]> {
  const items = await documents(storage, 'items');
  const live = items.filter((item) => !item.deleted_at);
  if (scope.item_id && scope.descendants) {
    const under = (parentId: string): Document[] =>
      live.filter((item) => item.parent_id === parentId).flatMap((child) => [child, ...under(child.id as string)]);
    return under(scope.item_id).sort(byOrderKey);
  }
  const own = live.filter((item) => {
    if (scope.item_id) return item.parent_id === scope.item_id;
    return item.collection_id === scope.container_id && !item.parent_id;
  });
  return own.sort(byOrderKey);
}

/**
 * The rows with their estimates where the read asked `estimate`, from the copy's own estimates; the
 * client asks only where the place uses Estimates, as the server answers only there (#s6).
 */
async function withEstimates(storage: Storage, rows: Document[], body: unknown): Promise<Document[]> {
  const expand = (body as { expand?: unknown } | null)?.expand;
  if (!Array.isArray(expand) || !expand.includes('estimate')) return rows;
  const held = new Map((await documents(storage, 'entry_estimates')).map((each) => [each.item_id, each]));
  return rows.map((row) => {
    const estimate = held.get(row.id);
    return estimate ? { ...row, estimate: { unit: estimate.unit, value: estimate.value, size: estimate.size ?? null } } : row;
  });
}

/** An entry the server would count in a progress: neither trashed nor archived. */
const isCounted = (item: Document): boolean => !item.deleted_at && !item.trashed_at && !item.archived_at;

/**
 * An entry as a read of one answers it, offline (clients.md §5): its parent in another place from
 * the copy, with its place, and its progress over the children and parts the copy holds. The copy
 * holds only what the account may read, so the figures count as the server counts for this reader,
 * but only what reached this device: nothing is added for rows the copy does not hold. A parent the
 * copy does not hold is left out rather than said to be out of reach (P-05).
 */
async function withParentAndProgress(storage: Storage, entry: Document, held?: readonly Document[]): Promise<Document> {
  const items = held ?? (await documents(storage, 'items'));
  const below = items.filter((item) => isCounted(item) && (item.parent_id === entry.id || item.part_of_id === entry.id));
  const isDone = (item: Document) => (item.completion as { is_completed?: boolean } | undefined)?.is_completed === true;
  const progress = { done: below.filter(isDone).length, total: below.length };
  if (typeof entry.part_of_id !== 'string' || entry.part_of_id === '') return { ...entry, progress };
  const rest: Document = { ...entry, progress };
  delete rest.part_of;
  const parent = items.find((item) => item.id === entry.part_of_id);
  if (!parent) return rest;
  const collection = await one(storage, 'containers', String(parent.collection_id));
  return {
    ...rest,
    part_of: {
      available: true, id: parent.id, title: parent.title, collection_id: parent.collection_id,
      ...(typeof collection?.parent_id === 'string' ? { hub_id: collection.parent_id } : {}),
      type: parent.type, ...(typeof parent.level === 'string' ? { level: parent.level } : {}),
      is_completed: isDone(parent), trashed: Boolean(parent.deleted_at || parent.trashed_at),
      ...((parent.hidden as { level?: boolean } | undefined)?.level ? { hidden: true } : {}),
    },
  };
}

/** The board: the same entries by column, the entries with no column last, as the API orders them. */
async function board(storage: Storage, containerId: string): Promise<unknown> {
  const rows = await level(storage, { container_id: containerId });
  const buckets = (await documents(storage, 'buckets'))
    .filter((bucket) => bucket.collection_id === containerId)
    .sort(byOrderKey);
  const groups = buckets.map((bucket) => {
    const data = rows.filter((row) => row.bucket_id === bucket.id);
    return { key: bucket.id as string, count: data.length, data, page: { next_cursor: null, has_more: false } };
  });
  const loose = rows.filter((row) => !row.bucket_id || !buckets.some((bucket) => bucket.id === row.bucket_id));
  groups.push({ key: null as unknown as string, count: loose.length, data: loose, page: { next_cursor: null, has_more: false } });
  return { data: [], groups, page: { next_cursor: null, has_more: false }, total: rows.length };
}

/**
 * The three levels Hubtask ships, as `GET /levels` lists them where the workspace holds no row of
 * its own (`SystemLevels` in `Level.go`); once it holds one, the rows arrive with it.
 */
const SYSTEM_LEVELS: readonly Document[] = [
  { key: 'task', shape: 'TASK', icon: 'task', rank_key: 'a0', children: ['work_package', 'activity'], standalone: true, board: true },
  { key: 'work_package', shape: 'WORK_PACKAGE', icon: 'work-package', rank_key: 'a4', children: ['activity'], standalone: false, board: false },
  { key: 'activity', shape: 'ACTIVITY', icon: 'activity', rank_key: 'a8', children: [], standalone: false, board: false },
].map((level) => ({ system: true, name: null, plural_name: null, translations: {}, nests: 0, hub_id: null, archived: false, version: 0, ...level }));

/** `rank_key ASC` by code unit, as the server orders the keys `orderKeyBetween` mints. */
const byRankKey = (a: Document, b: Document): number => {
  const x = String(a.rank_key ?? '');
  const y = String(b.rank_key ?? '');
  return x < y ? -1 : x > y ? 1 : 0;
};

/**
 * `GET /levels` from the copy (UC-WRK-47 check 1, clients.md §5): the workspace's levels and, with
 * a hub, that hub's own, in the order of their rank keys, each with its rank among the levels in
 * use, as `ListLevels` answers. Levels are written online only, so whether own levels wait for the
 * next update is the server's to say: offline it is not claimed.
 */
async function levelsHeld(storage: Storage, hubId: string | null, withArchived: boolean): Promise<unknown> {
  const held = await documents(storage, 'levels');
  const shown = (held.length > 0 ? held : SYSTEM_LEVELS)
    .filter((level) => level.hub_id === null || level.hub_id === undefined || (hubId !== null && level.hub_id === hubId))
    .sort((a, b) => byRankKey(a, b) || (String(a.key) < String(b.key) ? -1 : 1));
  const inUse = shown.filter((level) => level.archived !== true);
  const data = (withArchived ? shown : inUse).map(({ rank_key: _rank, ...level }) => ({
    ...level,
    rank: (level.archived === true ? shown : inUse).findIndex((each) => each.key === level.key),
  }));
  return { data, release_waiting: false, page: { next_cursor: null, has_more: false } };
}

/** What a request's path says, split from its query. */
function parse(path: string): { pathname: string; query: URLSearchParams } {
  const url = new URL(path, 'http://localhost');
  return { pathname: url.pathname, query: url.searchParams };
}

/**
 * The document the replica answers for a request, or `undefined` for one it cannot.
 *
 * Every answered path is listed here, and the test lists every one refused by design.
 */
/** A day `YYYY-MM-DD` of an instant in a zone; an unknown zone counts in UTC. */
function dayIn(instant: unknown, zone: string): string | undefined {
  if (typeof instant !== 'string' || instant === '') return undefined;
  const at = Date.parse(instant);
  if (Number.isNaN(at)) return undefined;
  try {
    return new Intl.DateTimeFormat('en-CA', { timeZone: zone, year: 'numeric', month: '2-digit', day: '2-digit' }).format(at);
  } catch {
    return new Date(at).toISOString().slice(0, 10);
  }
}

/** Monday to Friday from one day to another, both counted, as the server counts without a calendar. */
function workdaysBetween(from: string, to: string): number {
  const first = Date.parse(`${from}T00:00:00Z`);
  const last = Date.parse(`${to}T00:00:00Z`);
  let count = 0;
  for (let at = first; at <= last; at += 86_400_000) {
    const weekday = new Date(at).getUTCDay();
    if (weekday !== 0 && weekday !== 6) count++;
  }
  return count;
}

/** The link types that make an entry wait, and which end waits: the copy's, else the shipped ones. */
async function waitingTypes(storage: Storage): Promise<Map<string, 'SOURCE' | 'TARGET'>> {
  const out = new Map<string, 'SOURCE' | 'TARGET'>([['blocks', 'TARGET'], ['depends_on', 'SOURCE']]);
  for (const row of await documents(storage, 'link_types')) {
    if (row.waits === 'SOURCE' || row.waits === 'TARGET') out.set(String(row.key), row.waits);
    else out.delete(String(row.key));
  }
  return out;
}

async function planFromCopy(storage: Storage, planId: string, zone: string): Promise<Document | undefined> {
  const containers = await documents(storage, 'containers');
  const place = containers.find((each) => each.id === planId);
  if (!place) return undefined;
  const collections = new Set(place.type === 'HUB'
    ? containers.filter((each) => each.parent_id === planId && !each.deleted_at).map((each) => String(each.id))
    : [planId]);
  const items = (await documents(storage, 'items'))
    .filter((item) => collections.has(String(item.collection_id)) && !item.deleted_at && !item.archived_at);
  const ids = new Set(items.map((item) => String(item.id)));
  const schedules = new Map((await documents(storage, 'entry_schedules')).map((row) => [String(row.item_id), row]));
  const parents = new Set(items.map((item) => item.parent_id).filter((id): id is string => typeof id === 'string'));
  const entries: Document[] = [];
  const unscheduled: string[] = [];
  const undated: Document[] = [];
  let finish: string | undefined;
  for (const item of items) {
    const id = String(item.id);
    const dueZone = item.due_date_only === true && typeof item.due_time_zone === 'string' ? item.due_time_zone : zone;
    const due = dayIn(item.due_at, dueZone);
    const start = dayIn(item.start_at, zone) ?? due;
    if (!due || !start) {
      unscheduled.push(id);
      undated.push({ item_id: id, title: item.title ?? '' });
      continue;
    }
    if (!finish || due > finish) finish = due;
    const scheduling = schedules.get(id);
    entries.push({
      item_id: id, title: item.title ?? '', parent_id: typeof item.parent_id === 'string' && ids.has(item.parent_id) ? item.parent_id : null,
      collection_id: item.collection_id, start, finish: due, duration_days: workdaysBetween(start, due), moved: false,
      total_float_days: 0, free_float_days: 0, critical: false, summary: parents.has(id), external: false,
      mode: scheduling?.mode === 'AUTOMATIC' ? 'AUTOMATIC' : 'MANUAL', milestone: scheduling?.milestone === true,
      done: item.is_completed === true, due_only: dayIn(item.start_at, zone) === undefined,
    });
  }
  const waits = await waitingTypes(storage);
  const dependencies: Document[] = [];
  for (const link of await documents(storage, 'entry_links')) {
    const end = waits.get(String(link.type));
    const source = String(link.source_id);
    const target = String(link.target_id);
    if (!end || !ids.has(source) || !ids.has(target)) continue;
    const [predecessor, successor] = end === 'TARGET' ? [source, target] : [target, source];
    dependencies.push({
      link_id: link.id, type: link.type, predecessor_id: predecessor, successor_id: successor,
      dependency_kind: link.dependency_kind ?? 'FS', lag_days: Number(link.lag_days ?? 0),
    });
  }
  return { zone, finish: finish ?? null, entries, dependencies, conflicts: [], unscheduled, undated, critical_path: [] };
}

export async function storeFor(request: ResourceRequest, storage: Storage): Promise<unknown> {
  const { pathname, query } = parse(request.path);

  if (pathname === '/references:resolve') return { data: await resolveHeld(storage, request.body) };

  if (pathname === '/items:query') {
    const scope = levelScope(request.body);
    if (!scope) return undefined;
    // A container the copy does not hold - one of a hub a narrowed copy leaves to the server - is
    // not a container with nothing in it.
    if (scope.container_id && !(await storage.get('containers', scope.container_id))) return undefined;
    if (scope.group) return scope.container_id ? board(storage, scope.container_id) : undefined;
    const rows = await withEstimates(storage, await level(storage, scope), request.body);
    return { data: rows, groups: [], page: { next_cursor: null, has_more: false }, total: rows.length };
  }

  if (pathname === '/containers') {
    const all = (await documents(storage, 'containers')).filter((c) => !c.deleted_at);
    const type = query.get('type');
    const parent = query.get('parent_id');
    const chosen = all.filter((container) => {
      if (type && container.type !== type) return false;
      if (parent && container.parent_id !== parent) return false;
      if (!parent && !type) return true;
      return true;
    });
    return page(chosen.sort(byOrderKey));
  }

  let match = /^\/containers\/([^/]+)$/.exec(pathname);
  if (match?.[1]) return one(storage, 'containers', match[1]);

  match = /^\/containers\/([^/]+)\/modules$/.exec(pathname);
  if (match?.[1]) return modulesHeld(storage, match[1]);

  match = /^\/containers\/([^/]+)\/(buckets|labels)$/.exec(pathname);
  if (match?.[1] && match[2]) {
    const collectionId = match[1];
    const rows = (await documents(storage, match[2])).filter((row) => row.collection_id === collectionId);
    return rows.sort(byOrderKey);
  }

  match = /^\/items\/([^/]+)$/.exec(pathname);
  if (match?.[1]) {
    const found = await one(storage, 'items', match[1]);
    return found && withParentAndProgress(storage, found);
  }

  match = /^\/items\/([^/]+)\/parts$/.exec(pathname);
  if (match?.[1]) {
    const partOf = match[1];
    const items = await documents(storage, 'items');
    const parts = items.filter((item) => item.part_of_id === partOf && isCounted(item));
    const byPlace = (a: Document, b: Document) => String(a.collection_id).localeCompare(String(b.collection_id)) || byOrderKey(a, b);
    return page(await Promise.all(parts.sort(byPlace).map((part) => withParentAndProgress(storage, part, items))));
  }

  match = /^\/items\/([^/]+)\/comments$/.exec(pathname);
  if (match?.[1]) {
    const itemId = match[1];
    const rows = (await documents(storage, 'comments')).filter((row) => row.item_id === itemId);
    rows.sort((a, b) => String(a.created_at ?? '').localeCompare(String(b.created_at ?? '')));
    return page(rows);
  }

  match = /^\/items\/([^/]+)\/reminders$/.exec(pathname);
  if (match?.[1]) {
    const itemId = match[1];
    return (await documents(storage, 'reminder')).filter((row) => row.item_id === itemId);
  }

  match = /^\/items\/([^/]+)\/recurrence$/.exec(pathname);
  if (match?.[1]) {
    const itemId = match[1];
    return (await documents(storage, 'recurrence_rule')).find((row) => row.item_id === itemId);
  }

  // An entry's SLA goals and its approvals with their trail while the server is away (M5): as the
  // server answers them, goals by kind and approvals newest first. Nobody may decide offline -
  // who may is the server's question, and a decision needs it.
  match = /^\/items\/([^/]+)\/sla$/.exec(pathname);
  if (match?.[1]) {
    const itemId = match[1];
    const goals = ['FIRST_RESPONSE', 'NEXT_RESPONSE', 'RESOLUTION'];
    const rows = (await documents(storage, 'entry_slas'))
      .filter((row) => row.item_id === itemId)
      .map(({ id: _id, item_id: _item, ...row }) => row)
      .sort((a, b) => goals.indexOf(String(a.goal)) - goals.indexOf(String(b.goal)));
    return { data: rows };
  }

  match = /^\/items\/([^/]+)\/approvals$/.exec(pathname);
  if (match?.[1]) {
    const itemId = match[1];
    const rows = (await documents(storage, 'approvals'))
      .filter((row) => row.item_id === itemId)
      .map((row): Record<string, unknown> => ({ ...row, may_decide: false }))
      .sort((a, b) => String(b.requested_at ?? '').localeCompare(String(a.requested_at ?? '')) || String(b.id).localeCompare(String(a.id)));
    return { data: rows };
  }

  // An entry's files in a store while the server is away (UC-INT-14), in the order they were
  // added as the server answers them.
  match = /^\/items\/([^/]+)\/file-links$/.exec(pathname);
  if (match?.[1]) {
    const itemId = match[1];
    const rows = (await documents(storage, 'file_links'))
      .filter((row) => row.item_id === itemId)
      .sort((a, b) => String(a.added_at ?? '').localeCompare(String(b.added_at ?? '')) || String(a.id).localeCompare(String(b.id)));
    return { data: rows };
  }

  // An entry's commits, branches and pull requests while the server is away (UC-INT-13), the
  // latest first as the server answers them.
  match = /^\/items\/([^/]+)\/code-links$/.exec(pathname);
  if (match?.[1]) {
    const itemId = match[1];
    const rows = (await documents(storage, 'code_links'))
      .filter((row) => row.item_id === itemId)
      .sort((a, b) => String(b.happened_at ?? '').localeCompare(String(a.happened_at ?? '')) || String(a.id).localeCompare(String(b.id)));
    return { data: rows };
  }

  // A hub's pages and a page read while the server is away (M3): the tree without the bodies, as
  // the server lists it, and a page with its breadcrumb walked up the copy. Nothing is writable
  // offline - a page is written through its live document, which needs the server.
  match = /^\/hubs\/([^/:]+)\/pages$/.exec(pathname);
  if (match?.[1]) {
    const hubId = match[1];
    const withArchived = query.get('include_archived') === 'true';
    const templatesOnly = query.get('templates') === 'true';
    const rows = (await documents(storage, 'pages'))
      .filter((row) => row.hub_id === hubId && !row.trashed_at && (withArchived || !row.archived) && (!templatesOnly || row.template))
      .map(({ body: _body, ...row }) => row)
      .sort((a, b) => {
        // The server's order: the top of the space first, then by position among siblings.
        const x = `${String(a.parent_id ?? '')}\u0000${String(a.position ?? '')}`;
        const y = `${String(b.parent_id ?? '')}\u0000${String(b.position ?? '')}`;
        return x < y ? -1 : x > y ? 1 : 0;
      });
    return { data: rows };
  }

  match = /^\/pages\/([^/:]+)$/.exec(pathname);
  if (match?.[1]) {
    const held = await documents(storage, 'pages');
    const byId = new Map(held.map((row) => [String(row.id), row]));
    const page = byId.get(match[1]);
    if (!page || page.trashed_at) return undefined;
    const ancestors: { id: string; title: string }[] = [];
    for (let above = page.parent_id; typeof above === 'string' && ancestors.length < 16; ) {
      const parent = byId.get(above);
      if (!parent) break;
      ancestors.unshift({ id: String(parent.id), title: String(parent.title) });
      above = parent.parent_id;
    }
    const until = typeof page.verified_until === 'string' ? Date.parse(page.verified_until) : Number.NaN;
    return { ...page, ancestors, writable: false, due_for_review: Number.isFinite(until) && until <= Date.now() };
  }

  // A hub's inventory read while the server is away (M6, offline-sync.md §3): the CIs in the
  // server's order, a CI with its relations and the protection it inherits computed from the copy
  // as the server computes it, the impact walked the same way, and the catalogue. Nothing is
  // writable offline - a CI is written through the reconciliation, which needs the server.
  const inventory = await cmdbFor(pathname, query, storage);
  if (inventory !== NOT_CMDB) return inventory;

  // The custom field definitions in force while the server is away: the workspace's and, named a
  // collection, its own - a bare array in the server's order, the workspace's first, then by key.
  if (pathname === '/custom-fields') {
    const collectionId = query.get('collection_id');
    const rows = (await documents(storage, 'custom_fields'))
      .filter((row) => row.collection_id == null || (collectionId !== null && row.collection_id === collectionId))
      .sort((a, b) => {
        const x = `${a.collection_id == null ? '0' : `1${String(a.collection_id)}`}\u0000${String(a.key)}`;
        const y = `${b.collection_id == null ? '0' : `1${String(b.collection_id)}`}\u0000${String(b.key)}`;
        return x < y ? -1 : x > y ? 1 : 0;
      });
    return rows;
  }

  // The person's running timer and the workspace's kinds of work and policy while the server is
  // away (M7): the copy holds the reader's own timer alone, its minutes counted here; a policy
  // never set is the default.
  if (pathname === '/timer') {
    // A stop waiting in the queue leaves the timer stopped (`timerOf`).
    const timer = (await documents(storage, 'time_timers')).find((row) => row.stopped_at === undefined);
    if (!timer) return { running: false };
    const started = typeof timer.started_at === 'string' ? Date.parse(timer.started_at) : Number.NaN;
    const elapsed = Number.isFinite(started) ? Math.max(0, Math.floor((Date.now() - started) / 60000)) : 0;
    const { account_id: _account, ...rest } = timer;
    return { ...rest, running: true, elapsed_minutes: elapsed };
  }
  if (pathname === '/time-work-types') {
    const [held] = await documents(storage, 'time_work_types');
    return { data: Array.isArray(held?.data) ? held.data : [] };
  }
  if (pathname === '/time-policy') {
    const [held] = await documents(storage, 'time_policy');
    return held ?? { locked_through: null, visibility: 'FULL', version: 0 };
  }

  // A person's own week, capacities, the shared calendar of absences and the cost rates while the
  // server is away (UC-TIM-02, 06, 07, 08): the copy holds the reader's own weeks and records, and
  // the rates only for whoever manages costs. Another person's week, the approval queue and a
  // plan's budget with its burn - summed over everybody's records - wait for the server.
  match = /^\/timesheets\/(\d{4}-\d{2}-\d{2})$/.exec(pathname);
  if (match && !query.has('account_id')) return weekOf(storage, mondayOf(match[1]!));
  if (pathname === '/time-capacities' && !query.has('account_id')) {
    const [held] = await documents(storage, 'time_capacities');
    return { data: Array.isArray(held?.data) ? held.data : [] };
  }
  if (pathname === '/time-absences') {
    const from = query.get('from') ?? '';
    const to = query.get('to') ?? '';
    const person = query.get('account_id');
    const rows = (await documents(storage, 'time_absences'))
      .filter((row) => String(row.from) <= to && String(row.to) >= from && (!person || row.account_id === person))
      .sort((a, b) => String(a.from).localeCompare(String(b.from)) || String(a.account_id).localeCompare(String(b.account_id))
        || String(a.id).localeCompare(String(b.id)));
    return { data: rows };
  }
  if (pathname === '/cost-rates') {
    const [held] = await documents(storage, 'time_cost_rates');
    // Without the record the reader does not manage costs, or no rate is set: the server decides.
    return held ? { data: Array.isArray(held.data) ? held.data : [] } : undefined;
  }

  // The periods, the goals and the dashboards while the server is away (UC-GOL-01, 02, 04): the
  // copy holds each as its definition - a private dashboard its owner's alone -, so a goal's
  // progress, its linked entries' share and a key result's live value are the server's, and so is
  // one goal's page, which shows its linked entries.
  if (pathname === '/goal-periods') {
    const rows = (await documents(storage, 'goal_periods'))
      .sort((a, b) => String(b.start_on).localeCompare(String(a.start_on)) || String(a.id).localeCompare(String(b.id)));
    return { data: rows };
  }
  if (pathname === '/goals') {
    const all = await documents(storage, 'goals');
    const wanted = (row: Document) =>
      (!query.get('period_id') || row.period_id === query.get('period_id'))
      && (!query.get('hub_id') || row.hub_id === query.get('hub_id'))
      && (query.get('workspace_only') !== 'true' || !row.hub_id)
      && (!query.get('owner_id') || row.owner_id === query.get('owner_id'))
      && (!query.get('parent_id') || row.parent_id === query.get('parent_id'));
    const rows = all.filter(wanted).sort((a, b) => String(a.id).localeCompare(String(b.id)));
    return { data: rows.map((row) => goalOf(row, all)) };
  }
  if (pathname === '/dashboards') {
    const hub = query.get('hub_id');
    const rows = (await documents(storage, 'dashboards'))
      .filter((row) => !hub || row.hub_id === hub)
      .sort((a, b) => String(a.name).localeCompare(String(b.name)) || String(a.id).localeCompare(String(b.id)));
    return { data: rows };
  }
  match = /^\/dashboards\/([^/:]+)$/.exec(pathname);
  if (match?.[1]) return one(storage, 'dashboards', match[1]);

  // The agents' registry while the server is away (UC-AGT-01 … 04): the copy holds an agent, its
  // held acts and its runs for its owner, and every row for whoever administers agents. One agent's
  // spending, the ledger, the jobs and the metering are the server's.
  if (pathname === '/agents') {
    const owner = query.get('owner_id');
    const model = query.get('model_id');
    const rows = (await documents(storage, 'agents'))
      .filter((row) => (!owner || row.owner_id === owner) && (!model || row.model_id === model))
      .sort((a, b) => (String(a.name) < String(b.name) ? -1 : String(a.name) > String(b.name) ? 1 : String(a.id).localeCompare(String(b.id))));
    return { data: rows };
  }
  if (pathname === '/agent-models') {
    const rows = (await documents(storage, 'agent_models')).sort((a, b) => String(a.key).localeCompare(String(b.key)));
    return { data: rows };
  }
  if (pathname === '/agent-requests') {
    const status = query.get('status') ?? 'PENDING';
    const agent = query.get('agent_id');
    const rows = (await documents(storage, 'agent_requests'))
      .filter((row) => row.status === status && (!agent || row.agent_id === agent))
      .sort((a, b) => String(b.created_at).localeCompare(String(a.created_at)) || String(a.id).localeCompare(String(b.id)))
      .map(({ owner_id: _owner, ...row }) => row);
    return { data: rows };
  }
  match = /^\/agents\/([^/:]+)\/(cases|evaluations)$/.exec(pathname);
  if (match?.[1] && match[2]) {
    const agentId = match[1];
    if (match[2] === 'cases') {
      const rows = (await documents(storage, 'agent_cases'))
        .filter((row) => row.agent_id === agentId)
        .sort((a, b) => String(a.created_at).localeCompare(String(b.created_at)) || String(a.id).localeCompare(String(b.id)));
      return { data: rows };
    }
    const rows = (await documents(storage, 'agent_runs'))
      .filter((row) => row.agent_id === agentId)
      .sort((a, b) => String(b.at).localeCompare(String(a.at)) || String(a.id).localeCompare(String(b.id)))
      .map(({ owner_id: _owner, ...row }) => row);
    return { data: rows };
  }

  // The portfolios while the server is away (UC-GOL-03): the copy holds each with the projects
  // the reader may read, named from the reader's own copy of the containers; the roll-up - counts,
  // progress, budgets - and the latest status update are the server's.
  if (pathname === '/portfolios') {
    const rows = (await documents(storage, 'portfolios'))
      .sort((a, b) => String(a.name).localeCompare(String(b.name)) || String(a.id).localeCompare(String(b.id)));
    return { data: await Promise.all(rows.map((row) => portfolioOf(storage, row))) };
  }
  match = /^\/portfolios\/([^/:]+)$/.exec(pathname);
  if (match?.[1]) {
    const held = await one(storage, 'portfolios', match[1]);
    return held ? { ...(await portfolioOf(storage, held)), latest_update: null } : undefined;
  }

  // A collection's sprints read while the server is away (M2), in the server's order - the latest
  // start first. The burndown and the velocity are computed by the server and wait for it.
  match = /^\/collections\/([^/:]+)\/sprints$/.exec(pathname);
  if (match?.[1]) {
    const collectionId = match[1];
    const state = query.get('state');
    const rows = (await documents(storage, 'sprints'))
      .filter((row) => row.collection_id === collectionId && (!state || row.state === state))
      .sort((a, b) => {
        const x = String(a.start_on ?? '');
        const y = String(b.start_on ?? '');
        if (x !== y) return x < y ? 1 : -1;
        return String(a.id) < String(b.id) ? -1 : 1;
      });
    return { data: rows };
  }

  // A plan read while the server is away (UC-PLN-02 check 9): the entries of the collection - or
  // of every collection of the hub - with their own dates as days in the reader's zone, their mode
  // and milestone mark, and the dependencies between them with their kind and lag. The server's
  // scheduling stays the server's: nothing is proposed, no float or critical chain is reckoned and
  // no dependency is judged broken, so a screen draws the plan as it stands and says so.
  match = /^\/plans\/([^/:]+)\/schedule$/.exec(pathname);
  if (match?.[1]) return planFromCopy(storage, match[1], query.get('zone') ?? 'UTC');

  // A hub's releases and a release read while the server is away (UC-PLN-08 check 8): the list in
  // the server's order - the latest day first - each with its done and open entries, and a release
  // with the entries the copy holds of it, each with its title, key, type's name and whether it is
  // done.
  match = /^\/hubs\/([^/:]+)\/releases$/.exec(pathname);
  if (match?.[1]) {
    const hubId = match[1];
    const state = query.get('state');
    const rows = (await documents(storage, 'releases'))
      .filter((row) => row.hub_id === hubId && (!state || row.state === state))
      .sort((a, b) => {
        const x = String(a.release_on ?? '');
        const y = String(b.release_on ?? '');
        if (x !== y) return x < y ? 1 : -1;
        return String(a.id) < String(b.id) ? -1 : 1;
      });
    const members = await documents(storage, 'release_entries');
    const counted: Document[] = [];
    for (const row of rows) {
      let done = 0;
      let open = 0;
      for (const member of members.filter((each) => each.release_id === row.id)) {
        const item = await one(storage, 'items', String(member.item_id));
        if (!item) continue;
        if (item.is_completed === true) done++;
        else open++;
      }
      counted.push({ ...row, done_count: done, open_count: open });
    }
    return { data: counted };
  }
  match = /^\/releases\/([^/:]+)$/.exec(pathname);
  if (match?.[1]) {
    const releaseId = match[1];
    const held = await one(storage, 'releases', releaseId);
    if (!held) return undefined;
    const names = new Map((await documents(storage, 'entry_types')).map((row) => [String(row.key), String(row.name ?? '')]));
    const entries: Document[] = [];
    for (const member of (await documents(storage, 'release_entries')).filter((row) => row.release_id === releaseId)) {
      const item = await one(storage, 'items', String(member.item_id));
      if (!item) continue;
      const collection = await one(storage, 'containers', String(item.collection_id));
      const number = typeof item.number === 'number' && item.number > 0 ? item.number : null;
      // The copy holds no workflow to name a status by: the state is done or open, as without one.
      entries.push({
        item_id: item.id, title: item.title, type_name: names.get(String(item.entry_type ?? '')) ?? '',
        done: item.is_completed === true, collection_id: item.collection_id, added_at: item.created_at,
        key: ticketKeyOf({ handle: text(collection?.handle), key_prefix: text(collection?.key_prefix) }, number) ?? null,
        status_name: null, status_category: null,
      });
    }
    const done = entries.filter((entry) => entry.done).length;
    return { ...held, entries, done_count: done, open_count: entries.length - done };
  }

  // A hub's boards and a board read while the server is away (UC-CNV-01 check 9): the list without
  // the objects, the last changed first, and a board with its objects, never writable - a board is
  // drawn on through its live document, which needs the server. The trash is the server's.
  match = /^\/hubs\/([^/:]+)\/whiteboards$/.exec(pathname);
  if (match?.[1] && query.get('trashed') !== 'true') {
    const hubId = match[1];
    const rows = (await documents(storage, 'whiteboards'))
      .filter((row) => row.hub_id === hubId && !row.trashed_at)
      .map(({ elements: _elements, ...row }) => row)
      .sort((a, b) => String(b.updated_at).localeCompare(String(a.updated_at)) || String(a.id).localeCompare(String(b.id)));
    return { data: rows };
  }

  match = /^\/whiteboards\/([^/:]+)$/.exec(pathname);
  if (match?.[1]) {
    const board = (await documents(storage, 'whiteboards')).find((row) => row.id === match?.[1]);
    if (!board || board.trashed_at) return undefined;
    return { ...board, writable: false };
  }

  if (pathname === '/levels') return levelsHeld(storage, query.get('hub_id'), query.get('include_archived') === 'true');

  if (pathname === '/entry-types') {
    // The server's order: by level as the levels run, then position, then key.
    const levels = ['TASK', 'WORK_PACKAGE', 'ACTIVITY'];
    const rank = (row: Document) => levels.indexOf(String(row.level));
    const rows = (await documents(storage, 'entry_types')).sort((a, b) =>
      rank(a) - rank(b) || Number(a.position ?? 0) - Number(b.position ?? 0) || String(a.key).localeCompare(String(b.key)));
    return { data: rows };
  }

  if (pathname === '/workflows') {
    // The shipped workflow first - its stored row where it has one - then the workspace's own by
    // key, as ListWorkflows orders them. Without the scheme the copy cannot draw a board.
    const held = (await documents(storage, 'workflow_scheme'))[0];
    const shipped = held?.shipped as Document | undefined;
    if (!held || !shipped) return undefined;
    const rows = await documents(storage, 'workflows');
    const stored = rows.find((row) => row.key === shipped.key);
    const own = rows.filter((row) => row.key !== shipped.key).sort((a, b) => String(a.key).localeCompare(String(b.key)));
    return { data: [stored ? { ...stored, system: true } : shipped, ...own], scheme: held.scheme ?? [] };
  }

  if (pathname === '/link-types') {
    const rows = (await documents(storage, 'link_types')).sort((a, b) =>
      Number(a.position ?? 0) - Number(b.position ?? 0) || String(a.key).localeCompare(String(b.key)));
    return { data: rows };
  }

  if (pathname === '/templates') {
    // The container's own, and the ones above it: its hub's, and the workspace's. The tree is
    // the containers', walked up by parent_id.
    const containerId = query.get('container_id');
    const above = new Set<string | null>([null]);
    if (containerId) {
      const containers = await documents(storage, 'containers');
      let at: string | undefined = containerId;
      while (at) {
        above.add(at);
        const container = containers.find((c) => c.id === at);
        at = typeof container?.parent_id === 'string' ? container.parent_id : undefined;
      }
    }
    const rows = (await documents(storage, 'template'))
      .filter((row) => !row.deleted_at && (!containerId || above.has((row.scope_id ?? null) as string | null)));
    return page(rows);
  }

  return undefined;
}

// ---------------------------------------------------------------------------------------------
// The CMDB from the copy (M6).
// ---------------------------------------------------------------------------------------------

const NOT_CMDB = Symbol('not a CMDB path');
const LEVELS = ['NORMAL', 'HIGH', 'VERY_HIGH'];
/** The walk's bound, the server's (`impactDepth`). */
const IMPACT_DEPTH = 8;

type Protection = { c: string | null; i: string | null; a: string | null };

const higher = (x: unknown, y: unknown): string | null => {
  const a = LEVELS.indexOf(String(x));
  const b = LEVELS.indexOf(String(y));
  const top = Math.max(a, b);
  return top < 0 ? null : (LEVELS[top] ?? null);
};

/** The relation types' impact by key, split the way the server's walk reads it. */
function suffering(catalogue: Document | undefined): { source: Set<string>; target: Set<string> } {
  const source = new Set<string>();
  const target = new Set<string>();
  for (const t of (catalogue?.relation_types ?? []) as Document[]) {
    if (t.impact === 'SOURCE' || t.impact === 'BOTH') source.add(String(t.key));
    if (t.impact === 'TARGET' || t.impact === 'BOTH') target.add(String(t.key));
  }
  return { source, target };
}

/**
 * The CIs an impact reaches, each at its nearest depth, as `WalkCmdbImpact` answers: downstream,
 * what suffers when the CI fails; upstream, what it suffers from. Breadth first, so the first
 * depth a CI is reached at is its nearest.
 */
export function walkImpact(
  from: string, downstream: boolean, relations: readonly Document[], catalogue: Document | undefined, depth = IMPACT_DEPTH,
): { ci: string; depth: number }[] {
  const { source, target } = suffering(catalogue);
  const reached = new Map<string, number>([[from, 0]]);
  let frontier = [from];
  for (let step = 1; step <= depth && frontier.length > 0; step++) {
    const next: string[] = [];
    for (const at of frontier) {
      for (const r of relations) {
        const type = String(r.type);
        const towards = downstream
          ? (r.target_ci_id === at && source.has(type) ? r.source_ci_id : r.source_ci_id === at && target.has(type) ? r.target_ci_id : undefined)
          : (r.source_ci_id === at && source.has(type) ? r.target_ci_id : r.target_ci_id === at && target.has(type) ? r.source_ci_id : undefined);
        if (typeof towards === 'string' && !reached.has(towards)) {
          reached.set(towards, step);
          next.push(towards);
        }
      }
    }
    frontier = next;
  }
  reached.delete(from);
  return [...reached].map(([ci, d]) => ({ ci, depth: d })).sort((a, b) => a.depth - b.depth || (a.ci < b.ci ? -1 : a.ci > b.ci ? 1 : 0));
}

const active = (ci: Document | undefined) => ci !== undefined && ci.stage !== 'RETIRED' && ci.stage !== 'DISPOSED';

/** The protection a CI inherits by the maximum principle; a dimension fixed keeps its own. */
export function inheritedProtection(ci: Document, reached: readonly Document[]): Protection {
  const own = (ci.protection ?? {}) as Document;
  const effective: Protection = { c: higher(own.c, null), i: higher(own.i, null), a: higher(own.a, null) };
  for (const other of reached) {
    if (!active(other)) continue;
    const p = (other.protection ?? {}) as Document;
    effective.c = higher(effective.c, p.c);
    effective.i = higher(effective.i, p.i);
    effective.a = higher(effective.a, p.a);
  }
  for (const d of (own.fixed ?? []) as string[]) {
    if (d === 'c' || d === 'i' || d === 'a') effective[d] = higher(own[d], null);
  }
  return effective;
}

async function cmdbFor(pathname: string, query: URLSearchParams, storage: Storage): Promise<unknown> {
  if (pathname === '/cmdb/classes' || pathname === '/cmdb/relation-types') {
    const catalogue = (await documents(storage, 'cmdb_catalogue'))[0];
    if (!catalogue) return undefined;
    return { data: pathname === '/cmdb/classes' ? catalogue.classes : catalogue.relation_types };
  }

  let match = /^\/hubs\/([^/:]+)\/cis$/.exec(pathname);
  if (match?.[1]) {
    const hubId = match[1];
    const wanted = query.get('class');
    const withMerged = query.get('include_merged') === 'true';
    const catalogue = (await documents(storage, 'cmdb_catalogue'))[0];
    const lineage = new Map(((catalogue?.classes ?? []) as Document[]).map((c) => [String(c.key), (c.lineage ?? []) as string[]]));
    if (wanted && catalogue && !lineage.has(wanted)) return undefined;
    const rows = (await documents(storage, 'cis'))
      .filter((ci) => ci.hub_id === hubId && (withMerged || !ci.merged_into))
      .filter((ci) => !wanted || ci.class === wanted || (lineage.get(String(ci.class)) ?? []).includes(wanted))
      .sort((a, b) => (String(a.id) < String(b.id) ? -1 : String(a.id) > String(b.id) ? 1 : 0));
    return { data: rows, next: null };
  }

  // A hub's groups and asset register, and a CI's asset, as the copy holds them (UC-AST-11 check 4,
  // UC-AST-12 check 4) in the server's order. A group's member count needs the filter run over the
  // whole inventory, so it is left out rather than guessed; an asset the copy lacks is unknown.
  match = /^\/hubs\/([^/:]+)\/(ci-groups|assets)$/.exec(pathname);
  if (match?.[1]) {
    const hubId = match[1];
    if (match[2] === 'ci-groups') {
      const rows = (await documents(storage, 'ci_groups')).filter((g) => g.hub_id === hubId)
        .sort((a, b) => (String(a.key) < String(b.key) ? -1 : String(a.key) > String(b.key) ? 1 : 0));
      return { data: rows };
    }
    const wanted = query.get('state');
    const cis = new Map((await documents(storage, 'cis')).map((ci) => [String(ci.id), ci]));
    const rows = (await documents(storage, 'ci_assets'))
      .filter((a) => a.hub_id === hubId && (!wanted || a.state === wanted))
      .sort((a, b) => (String(a.ci_id) < String(b.ci_id) ? -1 : String(a.ci_id) > String(b.ci_id) ? 1 : 0))
      .map((a) => ({ ...a, name: cis.get(String(a.ci_id))?.name, class: cis.get(String(a.ci_id))?.class }));
    return { data: rows };
  }

  match = /^\/cis\/([^/:]+)\/asset$/.exec(pathname);
  if (match?.[1]) {
    const id = match[1];
    return (await documents(storage, 'ci_assets')).find((a) => a.ci_id === id);
  }

  match = /^\/cis\/([^/:]+)(\/impact)?$/.exec(pathname);
  if (match?.[1]) {
    const id = match[1];
    const cis = await documents(storage, 'cis');
    const byId = new Map(cis.map((ci) => [String(ci.id), ci]));
    const ci = byId.get(id);
    if (!ci) return undefined;
    const relations = await documents(storage, 'ci_relations');
    const catalogue = (await documents(storage, 'cmdb_catalogue'))[0];
    if (match[2]) {
      const downstream = query.get('direction') !== 'UPSTREAM';
      const asked = Number(query.get('depth'));
      const depth = asked > 0 && asked <= IMPACT_DEPTH ? asked : IMPACT_DEPTH;
      const services = new Set(((catalogue?.classes ?? []) as Document[])
        .filter((c) => ((c.lineage ?? []) as string[]).includes('service')).map((c) => String(c.key)));
      const reached = walkImpact(id, downstream, relations, catalogue, depth)
        .map(({ ci: other, depth: d }) => ({ other: byId.get(other), depth: d }))
        .filter((r): r is { other: Document; depth: number } => r.other !== undefined);
      return {
        ci_id: id, direction: downstream ? 'DOWNSTREAM' : 'UPSTREAM',
        reached: reached.map(({ other, depth: d }) => ({ ci_id: other.id, class: other.class, name: other.name, stage: other.stage, depth: d })),
        services: reached.filter(({ other }) => services.has(String(other.class)) && active(other)).map(({ other }) => other.id),
      };
    }
    const reached = walkImpact(id, true, relations, catalogue).map((r) => byId.get(r.ci)).filter((r): r is Document => r !== undefined);
    return {
      ...ci,
      effective_protection: inheritedProtection(ci, reached),
      relations: relations
        .filter((r) => r.source_ci_id === id || r.target_ci_id === id)
        .sort((a, b) => String(a.type).localeCompare(String(b.type)) || (String(a.id) < String(b.id) ? -1 : 1)),
    };
  }

  return NOT_CMDB;
}

// ---------------------------------------------------------------------------------------------
// The other direction: what a write becomes when it has to be queued.
// ---------------------------------------------------------------------------------------------

/**
 * `mutationFor` maps a write - its method, path and body, as `mutate` was called - to the
 * mutation `:push` takes, without its clocks (the engine stamps them), or to `undefined` for a
 * write that cannot be made offline and goes straight to the server as before. The kinds
 * (`offline-sync.md` §3.2, §4.2):
 *
 * - `POST /items` is an `ITEM_CREATE` with an identifier the client mints (§9.1: final), where the
 *   ladder offers its level there (`ladderAllows`). The direct path keeps the server's
 *   identifier, because a direct create is not a mutation.
 * - `PATCH /items/{id}`, `:complete`, `:reopen`, `:assign`, `:unassign`, the due date set or
 *   cleared, and a custom field written are an `ITEM_PATCH`, one clock per field.
 * - `:move` and `:reorder` are a `MOVE`: the parent, and the rank as a key minted between the
 *   neighbours the copy knows - the server's own scheme (`ordering.ts`), so a rank chosen offline
 *   is a rank the server would have chosen.
 * - a label, a member or an attachment put or deleted is a `SET_ADD` or `SET_REMOVE`.
 * - `DELETE /items/{id}` is an `ITEM_DELETE`; `POST /items/{id}/comments` a `COMMENT_ADD` with a
 *   comment identifier the client mints.
 * - a reminder, the entry's series, a container, a label and a bucket created, changed or deleted
 *   are their `*_CREATE`, `*_PATCH` and `*_DELETE`, the creation under an identifier the client
 *   mints; a series the copy already holds is changed rather than created again.
 * - `POST /templates/{id}:instantiate` is a `TEMPLATE_APPLY`; its entries arrive with the pull.
 *
 * - an entry type, a link type, a workflow's draft or a custom role created, changed or deleted,
 *   and a link drawn or removed, are `ENTITY_*` mutations (§4.4, `vocabularyOf`).
 *
 * Everything else answers `undefined`, and the test says which and why: archiving and restoring
 * change lifecycle the server owns; the cover, a bulk and a duplicate have no mutation kind; a
 * container's structure, policies, privacy and place, a template's definition and views stay
 * online; and the administration's writes are §1's right column.
 */
interface HeldRung {
  readonly key?: string;
  readonly children?: readonly string[] | null;
  readonly standalone?: boolean | null;
  readonly nests?: number | null;
}

/**
 * Whether the ladder of the collection an entry is made in offers its level there (UC-WRK-47
 * check 4, clients.md §5): on a rung, under a parent whose rung allows it or where the level nests,
 * alone only where it stands alone. What the copy does not hold - no ladder, a parent or its level
 * unknown, a rung's answer missing - is left to the server. A create it refuses is not queued, so
 * offline it is refused where it is made, and online the server says why.
 */
async function ladderAllows(fields: Record<string, unknown>, storage: Storage): Promise<boolean> {
  const level = text(fields.level);
  if (!level) return true;
  const parentId = text(fields.parent_id);
  const parent = parentId ? (await storage.get<StoredRecord<Document>>('items', parentId))?.document : undefined;
  const collectionId = text(fields.collection_id) ?? text(parent?.collection_id);
  const container = collectionId ? (await storage.get<StoredRecord<Document>>('containers', collectionId))?.document : undefined;
  const ladder = (container?.structure as { settings?: { ladder?: readonly HeldRung[] } } | undefined)?.settings?.ladder;
  if (!ladder) return true;
  const rung = ladder.find((each) => each.key === level);
  if (!rung) return false;
  if (!parentId) return rung.standalone !== false;
  const above = ladder.find((each) => each.key === text(parent?.level));
  if (!above) return true;
  if (above.key === level && (rung.nests ?? 0) > 0) return true;
  return !Array.isArray(above.children) || above.children.includes(level);
}

/** Whether the copy holds an entry that is not deleted. */
async function holds(storage: Storage, itemId: string): Promise<boolean> {
  const record = await storage.get<StoredRecord<Document>>('items', itemId);
  return record !== undefined && !record.tombstone;
}

export async function mutationFor(
  method: 'POST' | 'PATCH' | 'PUT' | 'DELETE',
  path: string,
  body: unknown,
  helpers: { readonly storage: Storage; readonly mintId: () => string },
): Promise<QueuedWrite | undefined> {
  const { pathname } = parse(path);
  const fields = (body ?? {}) as Record<string, unknown>;

  if (method === 'POST' && pathname === '/items') {
    if (!(await ladderAllows(fields, helpers.storage))) return undefined;
    return { kind: 'ITEM_CREATE', itemId: helpers.mintId(), payload: fields };
  }

  // A change written into an entry the copy lacks would predict a partial entry: it goes directly
  // online and is refused offline (UC-SYN-01 check 3). A deletion and the entry's own records - a
  // reminder, the series - file a record of their own and stay queued.
  const into = /^\/items\/([^/:]+)(?::(?:complete|reopen|assign|unassign|move|reorder)|\/(?:due|custom-fields\/[^/]+|labels\/[^/]+|members\/[^/]+|attachments\/[^/]+|comments))?$/.exec(pathname);
  if (into?.[1] && !(method === 'DELETE' && pathname === `/items/${into[1]}`) && !(await holds(helpers.storage, into[1]))) {
    return undefined;
  }

  let match = /^\/items\/([^/:]+)$/.exec(pathname);
  if (match?.[1]) {
    if (method === 'PATCH') return { kind: 'ITEM_PATCH', itemId: match[1], fields };
    if (method === 'DELETE') return { kind: 'ITEM_DELETE', itemId: match[1] };
    return undefined;
  }

  match = /^\/items\/([^/:]+):(complete|reopen|assign|unassign|move|reorder)$/.exec(pathname);
  if (match?.[1] && match[2]) {
    const itemId = match[1];
    switch (match[2]) {
      case 'complete':
        return { kind: 'ITEM_PATCH', itemId, fields: { completion: { is_completed: true } } };
      case 'reopen':
        return { kind: 'ITEM_PATCH', itemId, fields: { completion: { is_completed: false } } };
      case 'assign':
        // The body names the account (`Assignment.account_id`); the field it sets on the entry
        // is `assignee_id`.
        return typeof fields.account_id === 'string'
          ? { kind: 'ITEM_PATCH', itemId, fields: { assignee_id: fields.account_id } }
          : undefined;
      case 'unassign':
        return { kind: 'ITEM_PATCH', itemId, fields: { assignee_id: null } };
      case 'move':
      case 'reorder':
        return moveOf(itemId, match[2], fields, helpers.storage);
      default:
        return undefined;
    }
  }

  match = /^\/items\/([^/]+)\/due$/.exec(pathname);
  if (match?.[1]) {
    if (method === 'PUT') {
      return { kind: 'ITEM_PATCH', itemId: match[1], fields: {
        due_at: fields.due_at ?? null,
        due_date_only: fields.due_date_only ?? false,
        due_time_zone: fields.due_time_zone ?? null,
      } };
    }
    if (method === 'DELETE') return { kind: 'ITEM_PATCH', itemId: match[1], fields: { due_at: null } };
    return undefined;
  }

  match = /^\/items\/([^/]+)\/custom-fields\/([^/]+)$/.exec(pathname);
  if (match?.[1] && match[2] && method === 'PUT') {
    return { kind: 'ITEM_PATCH', itemId: match[1], fields: { [`custom_fields.${decodeURIComponent(match[2])}`]: fields.value ?? null } };
  }

  match = /^\/items\/([^/]+)\/(labels|members|attachments)\/([^/]+)$/.exec(pathname);
  if (match?.[1] && match[2] && match[3] && (method === 'PUT' || method === 'DELETE')) {
    return { kind: method === 'PUT' ? 'SET_ADD' : 'SET_REMOVE', itemId: match[1], set: match[2] as 'labels' | 'members' | 'attachments', element: match[3] };
  }

  match = /^\/items\/([^/]+)\/comments$/.exec(pathname);
  if (match?.[1] && method === 'POST') {
    return { kind: 'COMMENT_ADD', itemId: match[1], payload: { ...fields, id: helpers.mintId() } };
  }

  match = /^\/items\/([^/]+)\/reminders(?:\/([^/]+))?$/.exec(pathname);
  if (match?.[1]) {
    const itemId = match[1];
    const reminderId = match[2];
    if (!reminderId && method === 'POST') return { kind: 'REMINDER_CREATE', itemId, entityId: helpers.mintId(), payload: fields };
    if (reminderId && method === 'PATCH') return { kind: 'REMINDER_PATCH', itemId, entityId: reminderId, fields };
    if (reminderId && method === 'DELETE') return { kind: 'REMINDER_DELETE', itemId, entityId: reminderId };
    return undefined;
  }

  match = /^\/items\/([^/]+)\/recurrence$/.exec(pathname);
  if (match?.[1] && (method === 'PUT' || method === 'DELETE')) {
    const itemId = match[1];
    const held = (await documents(helpers.storage, 'recurrence_rule')).find((row) => row.item_id === itemId && !row.deleted_at);
    const heldId = typeof held?.id === 'string' ? held.id : undefined;
    if (method === 'DELETE') return heldId ? { kind: 'RECURRENCE_DELETE', itemId, entityId: heldId } : undefined;
    return heldId
      ? { kind: 'RECURRENCE_PATCH', itemId, entityId: heldId, fields }
      : { kind: 'RECURRENCE_CREATE', itemId, entityId: helpers.mintId(), payload: fields };
  }

  match = /^\/templates\/([^/:]+):instantiate$/.exec(pathname);
  if (match?.[1] && method === 'POST') {
    return { kind: 'TEMPLATE_APPLY', itemId: '', payload: { ...fields, template_id: match[1] } };
  }

  if (pathname === '/containers' && method === 'POST') {
    return { kind: 'CONTAINER_CREATE', itemId: '', entityId: helpers.mintId(), payload: fields };
  }
  match = /^\/containers\/([^/:]+)$/.exec(pathname);
  if (match?.[1]) {
    if (method === 'PATCH') return { kind: 'CONTAINER_PATCH', itemId: '', entityId: match[1], fields };
    if (method === 'DELETE') return { kind: 'CONTAINER_DELETE', itemId: '', entityId: match[1] };
    return undefined;
  }

  match = /^\/containers\/([^/]+)\/(labels|buckets)(?:\/([^/:]+))?$/.exec(pathname);
  if (match?.[1] && match[2]) {
    const containerId = match[1];
    const prefix = match[2] === 'labels' ? 'LABEL' : 'BUCKET';
    const id = match[3];
    if (!id && method === 'POST') {
      return { kind: `${prefix}_CREATE`, itemId: '', entityId: helpers.mintId(), payload: { ...fields, collection_id: containerId } };
    }
    if (id && method === 'PATCH') return { kind: `${prefix}_PATCH`, itemId: '', entityId: id, containerId, fields };
    if (id && method === 'DELETE') return { kind: `${prefix}_DELETE`, itemId: '', entityId: id, containerId };
    return undefined;
  }

  match = /^\/(pages|whiteboards|containers)\/([^/:]+):(move|reorder)$/.exec(pathname);
  if (match?.[1] && match[2] && method === 'POST') return placeOf(match[1], match[3] ?? '', match[2], fields, helpers.storage);

  if (pathname === '/timer:start' || pathname === '/timer:stop' || pathname === '/timer') {
    return timerOf(method, pathname, fields, helpers);
  }
  if (pathname === '/time-records' || pathname.startsWith('/time-records/')) {
    return timeRecordOf(method, pathname, fields, helpers);
  }

  return vocabularyOf(method, pathname, fields, helpers);
}

/**
 * The person's own timer started, stopped or discarded while the server is away (UC-TIM-01): an
 * `ENTITY_*` mutation of `time_timer` carrying the device's moment, so the record a stop writes holds
 * the minutes the timer ran, not the minutes the push waited (offline-sync.md §4.4). A stop or a
 * discard of a timer the copy does not hold goes online.
 */
async function timerOf(
  method: 'POST' | 'PATCH' | 'PUT' | 'DELETE',
  pathname: string,
  fields: Record<string, unknown>,
  helpers: { readonly storage: Storage; readonly mintId: () => string },
): Promise<QueuedWrite | undefined> {
  const held = (await helpers.storage.all<StoredRecord<Document>>('time_timers'))
    .find((record) => !record.tombstone && record.document.stopped_at === undefined);
  const now = new Date().toISOString();
  if (method === 'POST' && pathname === '/timer:start') {
    return {
      kind: 'ENTITY_UPSERT', entity: 'time_timer', entityKey: 'own', itemId: held?.id ?? helpers.mintId(),
      payload: { ...fields, started_at: now },
    };
  }
  if (!held) return undefined;
  if (method === 'POST' && pathname === '/timer:stop') {
    // *Record until…* names its moment; a plain stop takes the device's.
    const stoppedAt = typeof fields.stopped_at === 'string' ? fields.stopped_at : now;
    return { kind: 'ENTITY_PATCH', entity: 'time_timer', entityKey: 'own', itemId: held.id, payload: { ...fields, stopped_at: stoppedAt } };
  }
  if (method === 'DELETE' && pathname === '/timer') {
    return { kind: 'ENTITY_DELETE', entity: 'time_timer', entityKey: 'own', itemId: held.id };
  }
  return undefined;
}

/**
 * Time recorded, corrected, changed or deleted while the server is away (user-experience.md §5.11):
 * an `ENTITY_*` mutation of `time_record`. A recording or a correction is keyed by an identifier
 * minted here, which the server's answer replaces; a change or a deletion names the record the copy
 * holds at its version, and one the copy does not hold goes online.
 */
async function timeRecordOf(
  method: 'POST' | 'PATCH' | 'PUT' | 'DELETE',
  pathname: string,
  fields: Record<string, unknown>,
  helpers: { readonly storage: Storage; readonly mintId: () => string },
): Promise<QueuedWrite | undefined> {
  if (method === 'POST' && pathname === '/time-records') {
    const id = helpers.mintId();
    return { kind: 'ENTITY_UPSERT', entity: 'time_record', entityKey: id, itemId: id, payload: fields };
  }
  const match = /^\/time-records\/([^/:]+)(:correct)?$/.exec(pathname);
  if (!match?.[1]) return undefined;
  const recordId = decodeURIComponent(match[1]);
  if (match[2]) {
    if (method !== 'POST') return undefined;
    const id = helpers.mintId();
    return { kind: 'ENTITY_UPSERT', entity: 'time_record', entityKey: id, itemId: id, payload: { ...fields, corrects: recordId } };
  }
  const held = await helpers.storage.get<StoredRecord<Document>>('time_records', recordId);
  if (!held || held.tombstone) return undefined;
  if (method === 'PATCH') {
    return { kind: 'ENTITY_PATCH', entity: 'time_record', entityKey: recordId, itemId: recordId, baseVersion: held.version, payload: fields };
  }
  if (method === 'DELETE') {
    return { kind: 'ENTITY_DELETE', entity: 'time_record', entityKey: recordId, itemId: recordId, baseVersion: held.version };
  }
  return undefined;
}

/** The vocabulary's paths, each the entity its change log names (offline-sync.md §4.4). */
const VOCABULARY: Readonly<Record<string, { entity: VocabularyEntity; collection: string }>> = {
  'entry-types': { entity: 'entry_type', collection: 'entry_types' },
  'link-types': { entity: 'link_type', collection: 'link_types' },
  workflows: { entity: 'workflow', collection: 'workflows' },
  roles: { entity: 'custom_role', collection: 'custom_roles' },
};

/**
 * A write of the workspace's vocabulary as an `ENTITY_*` mutation: a type, a link type, a
 * workflow's draft or a custom role created, changed or deleted, and a link drawn or removed.
 * A versioned entity carries the version the copy holds as `base_version`, so a change made
 * against an older one is refused by the server rather than laid over a newer one. Publishing a
 * workflow, setting its scheme, a type's form and a role's grants stay online: §4.4 gives them no
 * mutation - the scheme is read from the copy, never written there.
 */
async function vocabularyOf(
  method: 'POST' | 'PATCH' | 'PUT' | 'DELETE',
  pathname: string,
  fields: Record<string, unknown>,
  helpers: { readonly storage: Storage; readonly mintId: () => string },
): Promise<QueuedWrite | undefined> {
  let match = /^\/items\/([^/:]+)\/links$/.exec(pathname);
  if (match?.[1] && method === 'POST') {
    const id = helpers.mintId();
    return {
      kind: 'ENTITY_UPSERT', entity: 'entry_link', entityKey: id, itemId: id,
      payload: { ...fields, item_id: match[1] },
    };
  }
  match = /^\/links\/([^/:]+)$/.exec(pathname);
  if (match?.[1] && method === 'DELETE') {
    return { kind: 'ENTITY_DELETE', entity: 'entry_link', entityKey: match[1], itemId: match[1] };
  }

  match = /^\/(entry-types|link-types|workflows|roles)(?:\/([^/:]+))?$/.exec(pathname);
  const vocabulary = match?.[1] ? VOCABULARY[match[1]] : undefined;
  if (!match || !vocabulary) return undefined;
  const key = match[2] === undefined ? (typeof fields.key === 'string' ? fields.key : undefined) : decodeURIComponent(match[2]);
  if (!key) return undefined;
  if (match[2] === undefined && method !== 'POST') return undefined;
  if (match[2] !== undefined && method !== 'PATCH' && method !== 'DELETE') return undefined;

  const held = (await helpers.storage.all<StoredRecord<Document>>(vocabulary.collection))
    .find((record) => record.document.key === key && !record.tombstone);
  if (method === 'DELETE') {
    return held ? { kind: 'ENTITY_DELETE', entity: vocabulary.entity, entityKey: key, itemId: held.id } : undefined;
  }
  if (method === 'POST') {
    return { kind: 'ENTITY_UPSERT', entity: vocabulary.entity, entityKey: key, itemId: held?.id ?? helpers.mintId(), payload: fields };
  }
  // A change of an entity the copy does not hold names no version to be decided against.
  if (!held) return undefined;
  return {
    kind: 'ENTITY_PATCH', entity: vocabulary.entity, entityKey: key, itemId: held.id,
    baseVersion: held.version, payload: fields,
  };
}

/**
 * A move or a reorder as a `MOVE`: where the entry goes, and the rank it takes there. The rank
 * is minted between the neighbours the copy knows at the destination - the entry to go before,
 * and whatever sits above it - with the server's own scheme, so that two devices inserting into
 * one list keep both insertions (§4.2). A destination the copy does not hold cannot name a rank,
 * and the write then goes directly.
 *
 * The payload always names the collection: the server's applier requires a destination -
 * a collection or a parent - and a reorder at a collection's top level is a move to the same
 * place, which only the collection can name. A move names the collection it was asked for; a
 * reorder names the one the entry is in, which its parent's, where it has one, agrees with.
 */
async function moveOf(
  itemId: string, verb: 'move' | 'reorder', body: Record<string, unknown>, storage: Storage,
): Promise<QueuedWrite | undefined> {
  const moving = await one(storage, 'items', itemId);
  if (!moving) return undefined;
  const parentId = verb === 'move'
    ? (typeof body.target_parent_id === 'string' ? body.target_parent_id : null)
    : ((moving.parent_id as string | null | undefined) ?? null);
  const collectionId = verb === 'move' && typeof body.target_collection_id === 'string'
    ? body.target_collection_id
    : (moving.collection_id as string | undefined);
  if (!collectionId) return undefined;

  const siblings = (await level(storage, parentId ? { item_id: parentId } : { container_id: collectionId }))
    .filter((row) => row.id !== itemId);
  const beforeId = typeof body.before_item_id === 'string' ? body.before_item_id : null;
  let previous = '';
  let next = '';
  if (beforeId) {
    const at = siblings.findIndex((row) => row.id === beforeId);
    if (at < 0) return undefined;
    next = String(siblings[at]?.order_key ?? '');
    previous = at > 0 ? String(siblings[at - 1]?.order_key ?? '') : '';
  } else {
    previous = siblings.length > 0 ? String(siblings[siblings.length - 1]?.order_key ?? '') : '';
  }
  let orderKey: string;
  try {
    orderKey = orderKeyBetween(previous, next);
  } catch {
    return undefined;
  }
  return { kind: 'MOVE', itemId, payload: { parent_id: parentId, collection_id: collectionId, order_key: orderKey } };
}

/** A held record that is not deleted, trashed or deleted on the server. */
async function heldPlace(storage: Storage, collection: string, id: string): Promise<Document | undefined> {
  const record = await storage.get<StoredRecord<Document>>(collection, id);
  if (!record || record.tombstone || record.document.trashed_at || record.document.deleted_at) return undefined;
  return record.document;
}

/** A key between two neighbours, or `undefined` where the held keys name no place between them. */
function keyBetween(previous: string, next: string): string | undefined {
  try {
    return orderKeyBetween(previous, next);
  } catch {
    return undefined;
  }
}

/**
 * A page's or a board's move, or a hub's or collection's reorder, as `PAGE_MOVE`,
 * `WHITEBOARD_MOVE` or `CONTAINER_REORDER` (offline-sync.md §4.2): the online body travels as it
 * is, and the prediction is the place the server would give it - the parent and a key minted
 * between the neighbours the copy holds, as `placeAfter` and `ReorderContainer` mint it. Only
 * where the server applies these kinds; a subject, a parent or a neighbour the copy lacks names no
 * place, and the move goes online (C-88). A collection's `:move` to another hub stays online.
 */
async function placeOf(
  route: string, verb: string, id: string, body: Record<string, unknown>, storage: Storage,
): Promise<QueuedWrite | undefined> {
  if (!offlineMoves) return undefined;
  const keyOf = (row: Document) => String((route === 'containers' ? row.order_key : row.position ?? row.order_key) ?? '');
  if (route === 'containers') {
    if (verb !== 'reorder') return undefined;
    const moving = await heldPlace(storage, 'containers', id);
    if (!moving) return undefined;
    const siblings = (await documents(storage, 'containers'))
      .filter((row) => row.id !== id && !row.deleted_at && (row.parent_id ?? null) === (moving.parent_id ?? null) && (moving.parent_id || row.type === moving.type))
      .sort(byOrderKey);
    const before = typeof body.before_container_id === 'string' ? body.before_container_id : null;
    const at = before ? siblings.findIndex((row) => row.id === before) : siblings.length;
    if (at < 0) return undefined;
    const key = keyBetween(at > 0 ? keyOf(siblings[at - 1] as Document) : '', at < siblings.length ? keyOf(siblings[at] as Document) : '');
    return key === undefined ? undefined : { kind: 'CONTAINER_REORDER', itemId: '', entityId: id, payload: body, fields: { order_key: key } };
  }
  if (verb !== 'move') return undefined;
  const isPage = route === 'pages';
  const moving = await heldPlace(storage, route, id);
  if (!moving) return undefined;
  const parentField = isPage ? 'parent_id' : 'parent_page_id';
  const parentId = typeof body[parentField] === 'string' ? (body[parentField] as string) : null;
  if (parentId && !(await heldPlace(storage, 'pages', parentId))) return undefined;
  // Pages and boards share one order under a parent, as `mergedByKey` lists them.
  const pages = (await documents(storage, 'pages')).filter((row) => (row.parent_id ?? null) === parentId);
  const boards = (await documents(storage, 'whiteboards')).filter((row) => (row.parent_page_id ?? null) === parentId);
  const deleted = new Set([...(await storage.all<StoredRecord<Document>>('pages')), ...(await storage.all<StoredRecord<Document>>('whiteboards'))]
    .filter((record) => record.tombstone).map((record) => record.id));
  const siblings = [...pages, ...boards]
    .filter((row) => row.id !== id && row.hub_id === moving.hub_id && !row.trashed_at && !deleted.has(String(row.id)))
    .sort((a, b) => (keyOf(a) < keyOf(b) ? -1 : keyOf(a) > keyOf(b) ? 1 : 0));
  const after = typeof body.after_id === 'string' ? body.after_id : null;
  const at = after ? siblings.findIndex((row) => row.id === after) : -1;
  if (after && at < 0) return undefined;
  const key = keyBetween(at >= 0 ? keyOf(siblings[at] as Document) : '', at + 1 < siblings.length ? keyOf(siblings[at + 1] as Document) : '');
  if (key === undefined) return undefined;
  return isPage
    ? { kind: 'PAGE_MOVE', itemId: '', entityId: id, payload: body, fields: { parent_id: parentId, position: key } }
    : { kind: 'WHITEBOARD_MOVE', itemId: '', entityId: id, payload: body, fields: { parent_page_id: parentId, order_key: key } };
}

/** The Monday of a day's week, as the server counts weeks (ISO, Monday first). */
export function mondayOf(day: string): string {
  const at = new Date(`${day}T00:00:00Z`);
  at.setUTCDate(at.getUTCDate() - ((at.getUTCDay() + 6) % 7));
  return at.toISOString().slice(0, 10);
}

function dayAfter(day: string, days: number): string {
  const at = new Date(`${day}T00:00:00Z`);
  at.setUTCDate(at.getUTCDate() + days);
  return at.toISOString().slice(0, 10);
}

/**
 * The reader's week from the copy, as `ReadTimesheet` answers it: the head as last told, or an open
 * week never handed in, the week's records placed by their entries and the days locked by the policy.
 */
async function weekOf(storage: Storage, start: string): Promise<unknown> {
  const end = dayAfter(start, 6);
  const head = (await documents(storage, 'timesheets')).find((row) => row.week_start === start);
  const [policy] = await documents(storage, 'time_policy');
  const lockedThrough = typeof policy?.locked_through === 'string' ? policy.locked_through : undefined;
  const held = (await documents(storage, 'time_records'))
    .filter((row) => String(row.day) >= start && String(row.day) <= end)
    .sort((a, b) => String(a.day).localeCompare(String(b.day)) || String(a.id).localeCompare(String(b.id)));
  const records: Document[] = await Promise.all(held.map(async (row) => {
    const entry = typeof row.entry_id === 'string' ? await one(storage, 'items', row.entry_id) : undefined;
    return {
      ...row,
      collection_id: entry?.collection_id ?? null,
      hub_id: entry?.hub_id ?? null,
      entry_title: typeof entry?.title === 'string' ? entry.title : '',
    };
  }));
  const days = Array.from({ length: 7 }, (_, i) => {
    const day = dayAfter(start, i);
    const minutes = records.filter((row) => row.day === day).reduce((sum, row) => sum + Number(row.minutes ?? 0), 0);
    return { day, minutes, locked: lockedThrough !== undefined && day <= lockedThrough };
  });
  const sheet = head ?? {
    week_start: start, state: 'OPEN', submitted_minutes: 0, decided_by: null, reason: '', version: 0,
    submitted_at: null, decided_at: null,
  };
  return { ...sheet, records, days, minutes: days.reduce((sum, day) => sum + day.minutes, 0) };
}

/** A portfolio from the copy as `ListPortfolios` answers it: each project held named, none counted. */
async function portfolioOf(storage: Storage, row: Document): Promise<Document> {
  const projects = Array.isArray(row.items) ? (row.items as Document[]) : [];
  const items: Document[] = [];
  for (const project of projects) {
    const container = typeof project.container_id === 'string' ? await one(storage, 'containers', project.container_id) : undefined;
    if (!container) continue;
    items.push({
      container_id: project.container_id, kind: container.type, name: container.name,
      archived: Boolean(container.effective_archived ?? container.archived_at),
      start_on: project.start_on ?? null, end_on: project.end_on ?? null, status: project.status,
      entries: null, done: null, progress: null,
    });
  }
  return { ...row, items, progress: null };
}

/** A goal from the copy as `ListGoals` answers it, with nothing computed for its reader. */
function goalOf(row: Document, all: readonly Document[]): Document {
  const results = Array.isArray(row.key_results) ? (row.key_results as Document[]) : [];
  return {
    ...row,
    key_results: results.map((result) => ({ ...result, progress: null, live: false })),
    entries: null,
    child_count: all.filter((other) => other.parent_id === row.id).length,
    progress: null,
  };
}
