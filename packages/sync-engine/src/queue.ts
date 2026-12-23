// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The mutation queue (offline-sync.md §3.2, §9): what a device did while the server could not be
// reached, in the order it did it, held in the store until the server has answered each one.
//
// Three things are decided here and nowhere else. **The prediction**: a queued mutation is applied
// to the replica at once, marked `pending`, so that the screen shows what the person did - and it
// is a prediction, not a merge: the server's answer overwrites it whole (§9.5). **The answer**:
// `APPLIED` and `MERGED` write the server's state over the prediction, and a placed element over
// the one pushed; `CONFLICT` writes the
// server's state and keeps both values beside the entry for the resolver to show (§5);
// `REJECTED` takes the mutation out of the queue and keeps it, with its code, until the person
// dismisses it - `sync.gone` (§7) and `forbidden` (§6) by name. **The order**: what was made
// first is pushed first, and a push that fails to reach the server leaves the queue as it was.

import type { Storage } from './ports.ts';
import { collectionOf, Replica, META, FILES } from './replica.ts';
import type {
  ChangeRecord, ConflictRecord, MutationKind, PendingMutation, QueuedKind, QueuedWrite, RefusedField, RejectedMutation, StoredRecord,
  SyncMutation, SyncMutationResult,
} from './schema.ts';

export const QUEUE = 'queue';
export const REJECTED = 'rejected';
export const CONFLICTS = 'conflicts';
export { FILES };

/**
 * What a kind beyond the entry's is about (offline-sync.md §4.2): the entity its records carry
 * and how it travels - whole on creation and deletion, field by field between. Undefined for the
 * entry's own kinds and for applying a template, which predicts nothing: its entries arrive as
 * ordinary creations with the next pull.
 */
export function familyOf(kind: QueuedKind): { entity: string; shape: 'CREATE' | 'PATCH' | 'DELETE' } | undefined {
  const match = /^(REMINDER|RECURRENCE|CONTAINER|LABEL|BUCKET)_(CREATE|PATCH|DELETE)$/.exec(kind);
  if (!match?.[1] || !match[2]) return undefined;
  const entity = { REMINDER: 'reminder', RECURRENCE: 'recurrence_rule', CONTAINER: 'container', LABEL: 'label', BUCKET: 'bucket' }[match[1]];
  return entity ? { entity, shape: match[2] as 'CREATE' | 'PATCH' | 'DELETE' } : undefined;
}

/**
 * The entity a place move moves (§4.2's hierarchy row): a page or a board under another page, a
 * hub or a collection among its siblings. Undefined for every other kind.
 */
export function placeOf(kind: QueuedKind): string | undefined {
  return PLACES[kind];
}

const PLACES: Readonly<Partial<Record<QueuedKind, string>>> = { PAGE_MOVE: 'page', WHITEBOARD_MOVE: 'whiteboard', CONTAINER_REORDER: 'container' };

/** The entity and identifier a queued write's prediction and answer are filed under. */
export function subjectOf(write: { kind: QueuedKind; itemId: string; entityId?: string; entity?: unknown; payload?: Readonly<Record<string, unknown>> }, opId: string): { entity: string; id: string } {
  if (onEntity(write.kind)) return { entity: String(write.entity ?? ''), id: write.itemId };
  const family = familyOf(write.kind);
  if (family) return { entity: family.entity, id: write.entityId ?? '' };
  const place = placeOf(write.kind);
  if (place) return { entity: place, id: write.entityId ?? '' };
  if (write.kind === 'COMMENT_ADD') return { entity: 'comment', id: String(write.payload?.id ?? opId) };
  return { entity: 'item', id: write.itemId };
}

/** The next sequence number, kept in the store so a reload continues the order. */
async function nextSeq(storage: Storage): Promise<number> {
  const held = await storage.get<{ seq: number }>(META, 'queue');
  const seq = (held?.seq ?? 0) + 1;
  await storage.put(META, 'queue', { seq });
  return seq;
}

/** The wire shape of a queued write, its fields stamped: one clock per field (§4.2). */
export function mutationOf(write: QueuedWrite, opId: string, stamp: () => string): SyncMutation {
  // An entity mutation names no entry: its `item_id` would be the replica's identifier of the
  // record, which is no entry's, and the contract reads it as one.
  const mutation: Record<string, unknown> = onEntity(write.kind)
    ? { op_id: opId, kind: write.kind, entity: write.entity, entity_key: write.entityKey }
    : { op_id: opId, kind: write.kind };
  if (!onEntity(write.kind)) {
    if (write.itemId) mutation.item_id = write.itemId;
    if (write.entityId) mutation.entity_id = write.entityId;
    if (write.containerId) mutation.container_id = write.containerId;
  }
  if (write.baseVersion !== undefined) mutation.base_version = write.baseVersion;
  const family = familyOf(write.kind);
  if (family?.shape === 'PATCH') {
    const fields: Record<string, { value: unknown; hlc: string }> = {};
    for (const [field, value] of Object.entries(write.fields ?? {})) fields[field] = { value, hlc: stamp() };
    mutation.fields = fields;
    return mutation as SyncMutation;
  }
  if (family?.shape === 'CREATE' || write.kind === 'TEMPLATE_APPLY') {
    mutation.payload = { ...(write.payload ?? {}) };
    mutation.hlc = stamp();
    return mutation as SyncMutation;
  }
  if (family?.shape === 'DELETE') {
    mutation.hlc = stamp();
    return mutation as SyncMutation;
  }
  switch (write.kind) {
    case 'ITEM_PATCH': {
      const fields: Record<string, { value: unknown; hlc: string }> = {};
      for (const [field, value] of Object.entries(write.fields ?? {})) fields[field] = { value, hlc: stamp() };
      mutation.fields = fields;
      break;
    }
    case 'SET_ADD':
    case 'SET_REMOVE':
      mutation.set = write.set;
      mutation.element = write.element;
      mutation.hlc = stamp();
      break;
    case 'ITEM_CREATE':
    case 'COMMENT_ADD':
    case 'MOVE':
    case 'ENTITY_UPSERT':
    case 'ENTITY_PATCH':
    case 'PAGE_MOVE':
    case 'WHITEBOARD_MOVE':
    case 'CONTAINER_REORDER':
      mutation.payload = { ...(write.payload ?? {}) };
      mutation.hlc = stamp();
      break;
    case 'ITEM_DELETE':
    case 'ENTITY_DELETE':
      mutation.hlc = stamp();
      break;
  }
  return mutation as SyncMutation;
}

/** Whether a queued mutation adds the element to or removes it from the entry's set. */
export function namesElement(pending: PendingMutation, itemId: string, set: unknown, element: unknown): boolean {
  return (pending.kind === 'SET_ADD' || pending.kind === 'SET_REMOVE') && pending.itemId === itemId
    && pending.mutation.set === set && pending.mutation.element === element;
}

/** Whether a kind deletes its subject, so that its prediction holds nothing. */
function deletes(kind: QueuedKind): boolean {
  return kind === 'ITEM_DELETE' || kind === 'ENTITY_DELETE' || familyOf(kind)?.shape === 'DELETE';
}

/** Whether a kind writes the workspace's vocabulary rather than an entry (§4.4). */
export function onEntity(kind: QueuedKind): boolean {
  return kind === 'ENTITY_UPSERT' || kind === 'ENTITY_PATCH' || kind === 'ENTITY_DELETE';
}

/** The replica's entity a pending mutation's prediction sits in: the entry, a comment or the vocabulary's. */
export function entityOf(pending: Pick<PendingMutation, 'kind' | 'mutation'>): string {
  if (onEntity(pending.kind)) return String(pending.mutation.entity ?? '');
  return pending.kind === 'COMMENT_ADD' ? 'comment' : 'item';
}

export class Queue {
  readonly #replica: Replica;
  readonly #storage: Storage;

  constructor(replica: Replica) {
    this.#replica = replica;
    this.#storage = replica.store;
  }

  /** Everything waiting, oldest first. */
  async pending(): Promise<PendingMutation[]> {
    const held = await this.#storage.all<PendingMutation>(QUEUE);
    return [...held].sort((a, b) => a.seq - b.seq);
  }

  async rejected(): Promise<RejectedMutation[]> {
    const held = await this.#storage.all<RejectedMutation>(REJECTED);
    return [...held].sort((a, b) => a.at - b.at);
  }

  async conflicts(): Promise<ConflictRecord[]> {
    const held = await this.#storage.all<ConflictRecord>(CONFLICTS);
    return [...held].sort((a, b) => a.at - b.at);
  }

  /** Queues a write: the mutation into the store, and its prediction into the replica. */
  async enqueue(write: QueuedWrite, mutation: SyncMutation, at: number): Promise<PendingMutation> {
    const pending: PendingMutation = {
      id: String(mutation.op_id),
      seq: await nextSeq(this.#storage),
      kind: write.kind,
      itemId: write.itemId,
      ...(write.entityId ? { entityId: write.entityId } : {}),
      mutation,
      ...(write.invalidates ? { invalidates: write.invalidates } : {}),
      queuedAt: at,
      attempts: 0,
    };
    await this.#storage.put(QUEUE, pending.id, pending);
    await this.predict(write, mutation, at);
    return pending;
  }

  /**
   * The prediction: what the replica would hold if the server applied this as sent. Marked
   * `pending` on the record, and overwritten whole by the server's answer.
   */
  async predict(write: QueuedWrite, mutation: SyncMutation, at: number): Promise<void> {
    const mark = async (collection: string, id: string) => {
      const held = await this.#storage.get<StoredRecord<Record<string, unknown>>>(collection, id);
      if (held) await this.#storage.put(collection, id, { ...held, pending: true, seenAt: at });
    };
    const family = familyOf(write.kind);
    if (family && write.entityId) {
      const id = write.entityId;
      if (family.shape === 'DELETE') return this.#replica.transcribe(record('DELETE', family.entity, id));
      const document = family.shape === 'CREATE'
        ? { ...(write.payload ?? {}), id, ...(write.itemId ? { item_id: write.itemId } : {}), version: 0 }
        : { ...(write.fields ?? {}) };
      await this.#replica.transcribe(record('UPSERT', family.entity, id, document));
      return mark(collectionOf(family.entity), id);
    }
    const place = placeOf(write.kind);
    if (place) {
      // A refused move sent again carries no place of its own: the copy keeps the one it holds.
      if (!write.entityId || !write.fields) return;
      await this.#replica.transcribe(record('UPSERT', place, write.entityId, { ...write.fields }));
      return mark(collectionOf(place), write.entityId);
    }
    switch (write.kind) {
      case 'ITEM_CREATE':
        await this.#replica.transcribe(record('UPSERT', 'item', write.itemId, {
          ...(write.payload ?? {}), id: write.itemId, version: 0,
          completion: { is_completed: false, completed_at: null, completed_by: null },
        }));
        return mark('items', write.itemId);
      case 'ITEM_PATCH': {
        const fields: Record<string, unknown> = {};
        for (const [field, value] of Object.entries(write.fields ?? {})) {
          if (field === 'completion') {
            const done = typeof value === 'boolean' ? value : (value as { is_completed?: boolean })?.is_completed === true;
            fields.completion = { is_completed: done, completed_at: done ? new Date(at).toISOString() : null, completed_by: null };
          } else if (field.startsWith('custom_fields.')) {
            const held = await this.#storage.get<StoredRecord<Record<string, unknown>>>('items', write.itemId);
            const custom = { ...((held?.document.custom_fields as Record<string, unknown> | undefined) ?? {}) };
            const key = field.slice('custom_fields.'.length);
            if (value === null || value === undefined) delete custom[key];
            else custom[key] = value;
            fields.custom_fields = custom;
          } else {
            fields[field] = value;
          }
        }
        await this.#replica.transcribe(record('UPSERT', 'item', write.itemId, fields));
        return mark('items', write.itemId);
      }
      case 'SET_ADD':
      case 'SET_REMOVE':
        await this.#replica.transcribe(record('UPSERT', 'item', write.itemId, {
          set: write.set, element_id: write.element, op: write.kind === 'SET_ADD' ? 'add' : 'remove',
        }));
        return mark('items', write.itemId);
      case 'MOVE':
        await this.#replica.transcribe(record('UPSERT', 'item', write.itemId, { ...(write.payload ?? {}) }));
        return mark('items', write.itemId);
      case 'ITEM_DELETE':
        return this.#replica.transcribe(record('DELETE', 'item', write.itemId));
      case 'COMMENT_ADD': {
        const payload = write.payload ?? {};
        const id = String(payload.id ?? mutation.op_id);
        await this.#replica.transcribe(record('UPSERT', 'comment', id, {
          ...payload, id, item_id: write.itemId, created_at: new Date(at).toISOString(), version: 0,
        }));
        return mark('comments', id);
      }
      case 'ENTITY_UPSERT':
      case 'ENTITY_PATCH': {
        // Versioned entities are decided whole by the server (§4.4); the prediction is the
        // payload over the held copy, which the answer replaces.
        const entity = String(write.entity);
        const held = await this.#storage.get<StoredRecord<Record<string, unknown>>>(collectionOf(entity), write.itemId);
        const keyed = entity === 'entry_link' ? {} : { key: write.entityKey };
        await this.#replica.transcribe(record('UPSERT', entity, write.itemId, held
          ? { ...(write.payload ?? {}), ...keyed }
          : { ...(write.payload ?? {}), ...keyed, id: write.itemId, version: 0 }));
        return mark(collectionOf(entity), write.itemId);
      }
      case 'ENTITY_DELETE':
        return this.#replica.transcribe(record('DELETE', String(write.entity), write.itemId));
    }
  }

  /**
   * One result, applied as the server's word (§9.5). Answers the entry the result concerned, so
   * the caller can invalidate what shows it.
   */
  async settle(pending: PendingMutation, result: SyncMutationResult, at: number): Promise<void> {
    const subject = subjectOf({
      ...pending, entity: pending.mutation.entity, payload: pending.mutation.payload as Record<string, unknown> | undefined,
    }, pending.id);
    const entity = subject.entity;
    const entityId = result.entity_id ?? subject.id;
    // An answer is transcribed only into a record the copy still holds: one a revocation removed
    // while the push was on its way stays gone (UC-SYN-04 check 1). A deletion's prediction holds
    // nothing, and its answer is taken as before.
    const holds = deletes(pending.kind) || (await this.#storage.get(collectionOf(entity), subject.id)) !== undefined;
    // Before the answered mutation leaves the queue: the store has no transaction, and a crash
    // between the two pushes the addition again under its op_id, answered with the same element.
    if (holds && (result.result === 'APPLIED' || result.result === 'MERGED')) await this.#placed(pending, result, at);
    await this.#storage.delete(QUEUE, pending.id);
    await this.#storage.delete(FILES, pending.id);
    if (pending.kind === 'TEMPLATE_APPLY' && result.result !== 'REJECTED') {
      // Nothing was predicted, and the answer names the stamp rather than a document: the entries
      // arrive as ordinary creations with the next pull.
      return;
    }
    if (!holds && result.result !== 'REJECTED') return;
    if (onEntity(pending.kind) && entityId !== pending.itemId) {
      // A vocabulary entry created offline was predicted under an identifier minted here; the
      // server names it by its own, so the prediction goes and the answer takes its place.
      await this.#storage.delete(collectionOf(entity), pending.itemId);
    }

    switch (result.result) {
      case 'APPLIED':
      case 'MERGED':
        await this.#adopt(entity, entityId, result.server_state ?? null, pending);
        return;
      case 'CONFLICT':
        await this.#adopt(entity, entityId, result.server_state ?? null, pending);
        if (result.conflict?.field) {
          await this.#storage.put<ConflictRecord>(CONFLICTS, pending.id, {
            id: pending.id, itemId: pending.itemId, field: result.conflict.field,
            mine: result.conflict.mine, theirs: result.conflict.theirs,
            ...(result.conflict.preserved_comment_id ? { preservedCommentId: result.conflict.preserved_comment_id } : {}),
            at,
          });
        }
        return;
      case 'REJECTED': {
        const code = result.error?.code ?? 'rejected';
        const messageCode = result.error?.message_code;
        const params = textParams(result.error?.params);
        const fieldErrors = refusedFields(result.error?.field_errors);
        await this.#storage.put<RejectedMutation>(REJECTED, pending.id, {
          id: pending.id, kind: pending.kind, itemId: pending.itemId, code,
          ...(messageCode ? { messageCode } : {}),
          ...(params ? { params } : {}),
          ...(fieldErrors.length > 0 ? { fieldErrors } : {}),
          local: localOf(pending.mutation),
          at,
          mutation: pending.mutation,
          ...(pending.invalidates ? { invalidates: pending.invalidates } : {}),
        });
        // The server answers the category as `code` (`gone`) and the message code beside it
        // (`sync.gone`); either names §7's purge.
        if (code === 'sync.gone' || messageCode === 'sync.gone') {
          // The object was purged (§7): the copy goes with it, and what the person wrote is in
          // the rejected record for safekeeping.
          await this.#replica.transcribe(record('DELETE', entity, entityId));
          return;
        }
        // Refused for another reason: the prediction was wrong. The server's state, where it
        // named one, replaces it; otherwise the copy is left marked until the next read.
        if (!holds) return;
        if (result.server_state) await this.#adopt(entity, entityId, result.server_state, pending);
        else await this.#unmark(entity, entityId);
        return;
      }
      default:
        return;
    }
  }

  /**
   * The element the server put where it differs from the one pushed - an office file attached as
   * the person's own copy - takes the pushed one's place in the set, and in every mutation still
   * queued for the same entry and set that names the pushed one: a removal of the pushed element
   * would otherwise find it absent and leave the copy. A queued mutation that already names the
   * placed element, rewritten before a crash, is predicted again over the set. Transcription of the
   * answer, kept in the store with the queue.
   */
  async #placed(pending: PendingMutation, result: SyncMutationResult, at: number): Promise<void> {
    const { set, element } = pending.mutation;
    const placed = result.placed_element;
    if (pending.kind !== 'SET_ADD' || !set || !element || !placed || placed === element) return;
    await this.#replica.transcribe(record('UPSERT', 'item', pending.itemId, { set, element_id: element, op: 'remove' }));
    await this.#replica.transcribe(record('UPSERT', 'item', pending.itemId, { set, element_id: placed, op: 'add' }));
    for (const later of await this.pending()) {
      if (later.id === pending.id) continue;
      let mutation = later.mutation;
      if (namesElement(later, pending.itemId, set, element)) {
        mutation = { ...later.mutation, element: placed } as SyncMutation;
        await this.#storage.put(QUEUE, later.id, { ...later, mutation });
      } else if (!namesElement(later, pending.itemId, set, placed)) {
        continue;
      }
      await this.predict({ kind: later.kind, itemId: later.itemId, set, element: placed } as QueuedWrite, mutation, at);
    }
  }

  /** The server's state over the prediction, and the mark cleared. */
  async #adopt(entity: string, entityId: string, state: Record<string, unknown> | null, pending: PendingMutation): Promise<void> {
    if (state && deletes(pending.kind)) {
      // A deletion's prediction holds nothing to keep the filing, and its answer carries the
      // object, words included: taken only under a container the copy still holds, and filed
      // there, so a revocation before or after it leaves nothing (UC-SYN-04 check 1).
      const place = await this.#placeOf(entity, entityId, state);
      if (place === undefined) await this.#replica.transcribe(record('DELETE', entity, entityId));
      else await this.#replica.apply({ ...record('UPSERT', entity, entityId, { ...state, id: entityId }), container_id: place });
      return;
    }
    if (state) {
      await this.#replica.transcribe(record('UPSERT', entity, entityId, { ...state, id: entityId }));
    } else if (deletes(pending.kind)) {
      await this.#replica.transcribe(record('DELETE', entity, entityId));
      return;
    }
    await this.#unmark(entity, entityId);
  }

  /**
   * The container a deleted object's state is filed under, as the snapshot files it: a container
   * under itself, below a parent the copy holds or none; anything else under the collection, the
   * container or the hub it names. Null for an object that names none, the workspace's own;
   * undefined where the copy no longer holds the container named.
   */
  async #placeOf(entity: string, entityId: string, state: Record<string, unknown>): Promise<string | null | undefined> {
    const held = async (id: unknown) => typeof id === 'string' && (await this.#storage.get('containers', id)) !== undefined;
    if (collectionOf(entity) === 'containers') {
      const parent = state.parent_id;
      return parent === null || parent === undefined || (await held(parent)) ? entityId : undefined;
    }
    const named = [state.collection_id, state.container_id, state.hub_id].find((id) => typeof id === 'string');
    if (named === undefined) return null;
    return (await held(named)) ? (named as string) : undefined;
  }

  async #unmark(entity: string, entityId: string): Promise<void> {
    const collection = collectionOf(entity);
    const held = await this.#storage.get<StoredRecord<Record<string, unknown>>>(collection, entityId);
    if (!held?.pending) return;
    const { pending: _pending, ...rest } = held;
    await this.#storage.put(collection, entityId, rest);
  }

  /**
   * The device was forgotten: every waiting mutation is refused under `sync.device_revoked` and
   * kept, with what it carried, until dismissed - shown rather than lost (§9.5).
   */
  async revoked(mutations: readonly PendingMutation[], at: number): Promise<void> {
    for (const pending of mutations) {
      await this.#storage.delete(QUEUE, pending.id);
      await this.#storage.delete(FILES, pending.id);
      await this.#storage.put<RejectedMutation>(REJECTED, pending.id, {
        id: pending.id, kind: pending.kind, itemId: pending.itemId, code: 'sync.device_revoked',
        local: localOf(pending.mutation), at,
      });
    }
  }

  /**
   * A file captured offline (the installed apps' alone): its bytes into the store under the
   * operation's identifier, and a queued step that uploads them when the server answers and then
   * becomes the `SET_ADD` that attaches the object - in the order the person worked, so a change
   * made after the capture is pushed after the attachment.
   */
  async capture(
    capture: { itemId: string; fileName: string | null; contentType: string | null; size: number; bytes: unknown; invalidates?: readonly string[] },
    opId: string,
    at: number,
  ): Promise<PendingMutation> {
    const pending: PendingMutation = {
      id: opId,
      seq: await nextSeq(this.#storage),
      kind: 'ATTACHMENT_CAPTURE',
      itemId: capture.itemId,
      mutation: { op_id: opId, kind: 'SET_ADD', item_id: capture.itemId, set: 'attachments' } as SyncMutation,
      file: { fileName: capture.fileName, contentType: capture.contentType, size: capture.size },
      ...(capture.invalidates ? { invalidates: capture.invalidates } : {}),
      queuedAt: at,
      attempts: 0,
    };
    await this.#storage.put(FILES, opId, { bytes: capture.bytes });
    await this.#storage.put(QUEUE, opId, pending);
    const held = await this.#storage.get<StoredRecord<Record<string, unknown>>>('items', capture.itemId);
    if (held) await this.#storage.put('items', capture.itemId, { ...held, pending: true, seenAt: at });
    return pending;
  }

  /** The bytes a captured file holds in the store, or undefined once they are gone. */
  async bytesOf(pending: PendingMutation): Promise<unknown> {
    return (await this.#storage.get<{ bytes: unknown }>(FILES, pending.id))?.bytes;
  }

  /** The file is staged anew under `key`: a repeat of the step stages under it. */
  async restaged(pending: PendingMutation, key: string): Promise<PendingMutation> {
    const step: PendingMutation = { ...pending, ...(pending.file ? { file: { ...pending.file, stagedKey: key } } : {}) };
    await this.#storage.put(QUEUE, pending.id, step);
    return step;
  }

  /**
   * A quota refusal of the new staging taken as "not now": one attempt older, one wait more, and
   * the next staging under `key`, since the refused key's answer is replayed.
   */
  async waitedForQuota(pending: PendingMutation, key: string): Promise<void> {
    const file = pending.file ? { file: { ...pending.file, stagedKey: key, quotaWaits: (pending.file.quotaWaits ?? 0) + 1 } } : {};
    await this.#storage.put(QUEUE, pending.id, { ...pending, ...file, attempts: pending.attempts + 1 });
  }

  /**
   * The bytes are up and the object is ready: the step becomes the `SET_ADD` it waited to be, in
   * its place in the order, and the bytes leave the store.
   */
  async uploaded(pending: PendingMutation, mediaId: string, hlc: string): Promise<PendingMutation> {
    const attach: PendingMutation = {
      ...pending,
      kind: 'SET_ADD',
      mutation: { ...pending.mutation, element: mediaId, hlc } as SyncMutation,
    };
    const { file: _file, ...rest } = attach;
    await this.#storage.put(QUEUE, pending.id, rest);
    await this.#storage.delete(FILES, pending.id);
    return rest;
  }

  /**
   * The server refused the file - too large, a type it does not take, the quota spent: shown on
   * the change with its code (§9.5), as any refusal is. The bytes leave the store, unless `keep`:
   * a refusal the person can lift keeps them with the record until it is sent again or dismissed.
   */
  async refusedUpload(
    pending: PendingMutation,
    refusal: { code: string; messageCode?: string; params?: Readonly<Record<string, string>>; keep: boolean },
    at: number,
  ): Promise<void> {
    await this.#storage.delete(QUEUE, pending.id);
    if (!refusal.keep) await this.#storage.delete(FILES, pending.id);
    const kept = refusal.keep && pending.file
      ? { file: { fileName: pending.file.fileName, contentType: pending.file.contentType, size: pending.file.size } }
      : {};
    await this.#storage.put<RejectedMutation>(REJECTED, pending.id, {
      id: pending.id, kind: pending.kind, itemId: pending.itemId, code: refusal.code,
      ...(refusal.messageCode ? { messageCode: refusal.messageCode } : {}),
      ...(refusal.params ? { params: refusal.params } : {}),
      local: { file_name: pending.file?.fileName ?? null, size: pending.file?.size ?? 0 },
      ...kept,
      ...(pending.invalidates ? { invalidates: pending.invalidates } : {}),
      at,
    });
    await this.#unmark('item', pending.itemId);
  }

  /**
   * A file refused with its bytes kept, captured again as the person's new act: a new step at the
   * end of the queue under `opId`, so it is staged under a new key, and the refusal gone. Undefined
   * where the record keeps no file or its bytes are gone.
   */
  async captureAgain(rejectedId: string, opId: string, at: number): Promise<PendingMutation | undefined> {
    const rejected = await this.#storage.get<RejectedMutation>(REJECTED, rejectedId);
    const bytes = await this.#storage.get<{ bytes: unknown }>(FILES, rejectedId);
    if (!rejected?.file || bytes === undefined) return undefined;
    const pending = await this.capture({
      itemId: rejected.itemId, fileName: rejected.file.fileName, contentType: rejected.file.contentType,
      size: rejected.file.size, bytes: bytes.bytes, ...(rejected.invalidates ? { invalidates: rejected.invalidates } : {}),
    }, opId, at);
    await this.dismiss(rejectedId);
    return pending;
  }

  /** A push that never reached the server: the mutations stay, one attempt older. */
  async failed(mutations: readonly PendingMutation[]): Promise<void> {
    for (const pending of mutations) {
      await this.#storage.put(QUEUE, pending.id, { ...pending, attempts: pending.attempts + 1 });
    }
  }

  /** The refusal is seen: the record goes, and the bytes of a file it kept with it. */
  async dismiss(rejectedId: string): Promise<void> {
    await this.#storage.delete(REJECTED, rejectedId);
    await this.#storage.delete(FILES, rejectedId);
  }

  async dismissConflict(conflictId: string): Promise<void> {
    await this.#storage.delete(CONFLICTS, conflictId);
  }
}

/** A change record shaped for the replica's apply: what the server would have sent. */
function record(op: 'UPSERT' | 'DELETE', entity: string, id: string, payload?: Record<string, unknown>): ChangeRecord {
  return { op, entity, entity_id: id, container_id: null, ...(payload ? { payload } : {}) } as ChangeRecord;
}

/**
 * The write a refused mutation was, with the values a person changed in its draft: what
 * `mutationOf` makes a new mutation of. Undefined for a record kept without its mutation.
 */
export function rewriteOf(rejected: RejectedMutation, values: Readonly<Record<string, unknown>>): QueuedWrite | undefined {
  const sent = rejected.mutation;
  if (!sent) return undefined;
  const write: Record<string, unknown> = { kind: rejected.kind, itemId: rejected.itemId };
  if (sent.entity) write.entity = sent.entity;
  if (sent.entity_key) write.entityKey = sent.entity_key;
  if (sent.base_version !== undefined) write.baseVersion = sent.base_version;
  if (sent.fields) write.fields = { ...(localOf(sent) as Record<string, unknown>), ...values };
  else if (sent.payload) write.payload = { ...sent.payload, ...values };
  if (sent.set) {
    write.set = sent.set;
    write.element = sent.element;
  }
  if (rejected.invalidates) write.invalidates = rejected.invalidates;
  return write as unknown as QueuedWrite;
}

/** What a mutation carried, for a rejected one to offer back: its fields or its payload. */
function localOf(mutation: SyncMutation): unknown {
  if (mutation.fields) {
    const values: Record<string, unknown> = {};
    for (const [field, change] of Object.entries(mutation.fields)) values[field] = (change as { value?: unknown })?.value;
    return values;
  }
  if (mutation.payload) return mutation.payload;
  if (mutation.set) return { set: mutation.set, element: mutation.element };
  return undefined;
}

export type { MutationKind };

/** A message's values as text, the only kind the server sends (ADR-0011); anything else is left out. */
function textParams(raw: Record<string, unknown> | null | undefined): Record<string, string> | undefined {
  if (!raw) return undefined;
  const params = Object.fromEntries(Object.entries(raw).filter((entry): entry is [string, string] => typeof entry[1] === 'string'));
  return Object.keys(params).length > 0 ? params : undefined;
}

function refusedFields(raw: readonly { path?: string; code?: string; params?: Record<string, unknown> }[] | null | undefined): RefusedField[] {
  const fields: RefusedField[] = [];
  for (const field of raw ?? []) {
    if (!field.path || !field.code) continue;
    const params = textParams(field.params);
    fields.push({ path: field.path, code: field.code, ...(params ? { params } : {}) });
  }
  return fields;
}
