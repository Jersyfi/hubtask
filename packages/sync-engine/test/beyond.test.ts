// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The kinds beyond the entry's (offline-sync.md §3.2, §4.2) and a file captured offline (§1,
// the installed apps only), headless against the memory store: each kind is queued with its
// prediction and pushed in the order it was made; a captured file waits in the store, is
// uploaded and attached when the server answers, before what was made after it; a refused upload
// shows on the change; and a copy that holds no files refuses the capture.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { SyncEngine } from '../src/SyncEngine.ts';
import { TransportError } from '../src/errors.ts';
import { MemoryStorage } from '../src/storage/MemoryStorage.ts';
import { SqliteStorage, copyNameFor } from '../src/storage/SqliteStorage.ts';
import { FILES, QUEUE, REJECTED } from '../src/queue.ts';
import { Replica } from '../src/replica.ts';
import type { ChangeRecord, QueuedWrite, StoredRecord, SyncMutation, SyncMutationResult } from '../src/schema.ts';
import type { ByteTransfer, RequestOptions, Response, Storage } from '../src/ports.ts';
import { FakeTransport, FixedClock } from './fakes.ts';
import { FakeShell } from './fakeShell.ts';

const COLLECTION = '0192f000-0000-7000-8000-0000000000c1';
const ITEM = '0192f000-0000-7000-8000-000000000001';
const REMINDER = '0192f000-0000-7000-8000-0000000000a1';
const LABEL = '0192f000-0000-7000-8000-0000000000e1';
const MEDIA = '0192f000-0000-7000-8000-0000000000d1';
const RESTAGED = '0192f000-0000-7000-8000-0000000000d2';

const WORKSPACE: readonly ChangeRecord[] = [
  { op: 'UPSERT', entity: 'container', entity_id: COLLECTION, container_id: null, payload: { id: COLLECTION, type: 'COLLECTION', name: 'Inbox', parent_id: null, version: 1 } } as ChangeRecord,
  { op: 'UPSERT', entity: 'item', entity_id: ITEM, container_id: COLLECTION, payload: { id: ITEM, title: 'Buy milk', collection_id: COLLECTION, version: 3, order_key: 'a0' } } as ChangeRecord,
  { op: 'UPSERT', entity: 'label', entity_id: LABEL, container_id: COLLECTION, payload: { id: LABEL, collection_id: COLLECTION, name: 'Errand', version: 1 } } as ChangeRecord,
];

/** The test's `mutationFor`: the write is handed over as the body of `POST /queue`. */
const mutationFor = async (method: string, path: string, body: unknown): Promise<QueuedWrite | undefined> =>
  method === 'POST' && path === '/queue' ? (body as QueuedWrite) : undefined;

/** `/sync:push` applies each mutation once and answers its object as the server holds it. */
class Server extends FakeTransport {
  readonly pushes: { mutations: SyncMutation[] }[] = [];
  readonly sent: string[] = [];
  down = false;
  refuseMedia: TransportError | undefined;
  /** The element a `SET_ADD` is answered as placed, where the server put another than was sent. */
  placed: string | undefined;
  /** What happens on the device while the push is on its way, before its answer arrives. */
  beforeAnswer: (() => Promise<void>) | undefined;
  /** A deletion answered as the server answers one: the trashed object as its state. */
  deletionState: Record<string, unknown> | undefined;
  /** Every mutation answered `REJECTED`, with the state the server holds. */
  refuse = false;
  /**
   * A `SET_ADD` refused as `PushChanges` refuses a write to a purged entry: `gone`, `sync.gone`
   * (`rejected(m, shared.ErrGone.WithDetail("sync.gone"))`).
   */
  refuseSetAdd = false;
  /** Each request with the bearer it carried. */
  readonly bearers: (readonly [string, string | undefined])[] = [];
  /** What happens on the device once a request arrived, before it is answered. */
  onSend: ((path: string) => Promise<void>) | undefined;
  /** Each staging's key, and the object it staged: a repeated key is answered from its record. */
  readonly staged = new Map<string, { id: string; url: string; size: number }>();
  /**
   * A staging refused below 500, by its key: the idempotency guard stores such an answer and
   * replays it to every repeat of the key (`idempotency.Guard.Begin`, `Answer.Replayable`).
   */
  readonly refusedStagings = new Map<string, TransportError>();
  /**
   * The workspace's media quota, in bytes: a staging past it is refused as
   * `RequestMediaUpload` refuses it through `quota.Guard.MediaBytes` and `quota.Exceeded` - `422`,
   * `validation_failed`, `capacity.media_bytes` - and a deleted staging gives its bytes back.
   */
  mediaQuota: { limit: number; used: number } | undefined;
  /** The objects confirmed: the content route refuses their bytes (`media.already_confirmed`). */
  readonly sealed = new Set<string>();
  /** Upload addresses past their window: refused as the content route refuses an expired token. */
  readonly lapsed = new Set<string>();
  /** A deletion of a staged object refused so. */
  refuseDelete: TransportError | undefined;
  /** A transfer refused so, by its address. */
  refuseTransfer: ((url: string) => TransportError | undefined) | undefined;

  override async send<T>(method: 'POST' | 'PATCH' | 'PUT' | 'DELETE', path: string, body: unknown, options: RequestOptions): Promise<Response<T>> {
    if (this.down) throw new TransportError('offline');
    this.sent.push(`${method} ${path}`);
    this.bearers.push([path, options.token]);
    await this.onSend?.(path);
    if (path === '/media') {
      if (this.refuseMedia) throw this.refuseMedia;
      const key = options.idempotencyKey ?? '';
      const replayed = this.refusedStagings.get(key);
      if (replayed) throw replayed;
      const size = Number((body as { size?: number }).size ?? 0);
      const quota = this.mediaQuota;
      if (!this.staged.has(key) && quota && quota.used + size > quota.limit) {
        const refused = new TransportError('problem', {
          status: 422, code: 'validation_failed', detailCode: 'capacity.media_bytes',
          params: { quota: 'media_bytes', limit: String(quota.limit), used: String(quota.used) },
        });
        this.refusedStagings.set(key, refused);
        throw refused;
      }
      const object = this.staged.get(key)
        ?? (this.staged.size === 0 ? { id: MEDIA, url: 'https://store.example/put', size } : { id: RESTAGED, url: 'https://store.example/put-again', size });
      if (!this.staged.has(key) && quota) quota.used += size;
      this.staged.set(key, object);
      return { status: 201, body: { id: object.id, upload: { url: object.url } } as T };
    }
    if (method === 'DELETE' && /^\/media\/[^/:]+$/.test(path)) {
      if (this.refuseDelete) throw this.refuseDelete;
      const gone = [...this.staged.values()].find((each) => path === `/media/${each.id}`);
      if (gone && this.mediaQuota) this.mediaQuota.used -= gone.size;
      return { status: 204, body: undefined as T };
    }
    const confirmed = /^\/media\/(.+):confirm$/.exec(path)?.[1];
    if (confirmed) {
      this.sealed.add(confirmed);
      return { status: 200, body: { id: confirmed, status: 'READY' } as T };
    }
    if (path !== '/sync:push') return super.send<T>(method, path, body, options);
    const request = body as { mutations: SyncMutation[] };
    this.pushes.push(request);
    await this.beforeAnswer?.();
    const results: SyncMutationResult[] = request.mutations.map((m) => {
      const id = (m.entity_id ?? m.item_id ?? undefined) as string | undefined;
      const deletion = String(m.kind).endsWith('_DELETE');
      if (deletion && this.deletionState) {
        return {
          op_id: m.op_id, result: this.refuse ? 'REJECTED' : 'APPLIED', entity_id: id ?? null,
          server_state: { ...this.deletionState, id },
          ...(this.refuse ? { error: { code: 'conflict', message_code: 'sync.refused' } } : {}),
        } as SyncMutationResult;
      }
      if (m.kind === 'SET_ADD' && this.refuseSetAdd) {
        return { op_id: m.op_id, result: 'REJECTED', entity_id: id ?? null, error: { code: 'gone', message_code: 'sync.gone' } } as SyncMutationResult;
      }
      return {
        op_id: m.op_id, result: 'APPLIED', entity_id: id ?? null,
        ...(m.kind === 'SET_ADD' && this.placed ? { placed_element: this.placed } : {}),
        server_state: deletion || m.kind === 'TEMPLATE_APPLY' ? (m.kind === 'TEMPLATE_APPLY' ? { root_item_id: ITEM, created: 2 } : null)
          : { id, from: 'server', version: 2 },
      } as SyncMutationResult;
    });
    return { status: 200, body: { results, cursor: 'c-after-push' } as T };
  }

  override async transfer(transfer: ByteTransfer): Promise<void> {
    const object = [...this.staged.values()].find((each) => each.url === transfer.url);
    if (object && this.sealed.has(object.id)) {
      this.transfers.push(transfer);
      throw new TransportError('problem', { status: 409, code: 'conflict', detailCode: 'media.already_confirmed' });
    }
    const refused = this.refuseTransfer?.(transfer.url);
    if (refused) {
      this.transfers.push(transfer);
      throw refused;
    }
    if (this.lapsed.has(transfer.url)) {
      this.transfers.push(transfer);
      throw new TransportError('problem', { status: 422, code: 'validation_failed', detailCode: 'media.upload_expired' });
    }
    return super.transfer(transfer);
  }
}

async function settle(turns = 12): Promise<void> {
  for (let i = 0; i < turns; i += 1) await new Promise((resolve) => setTimeout(resolve, 0));
}

/** The stores an engine runs over: the memory store, and the shells' SQLite over a fake shell. */
const STORES: readonly (readonly [string, () => Storage])[] = [
  ['memory', () => new MemoryStorage()],
  ['the shells\' SQLite', () => new SqliteStorage(copyNameFor('https://hubtask.example', 'account-1'), new FakeShell().call)],
];

async function synced(holdsFiles = true, storage: Storage = new MemoryStorage(), token?: () => string | undefined) {
  const transport = new Server().snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  const engine = new SyncEngine({ transport, clock: new FixedClock(1_700_000_000_000), mutationFor, holdsFiles, ...(token ? { token } : {}) });
  await engine.attach(storage, { platform: 'linux', displayName: 'test' });
  const stop = engine.listen({ pathsFor: () => [] });
  await settle();
  stop();
  transport.down = true;
  return { transport, engine, storage };
}

const queue = (engine: SyncEngine, write: QueuedWrite) => engine.mutate('POST', '/queue', write);

test('each kind beyond the entry is queued with its prediction and pushed in the order it was made', async () => {
  const { transport, engine, storage } = await synced();
  const writes: QueuedWrite[] = [
    { kind: 'REMINDER_CREATE', itemId: ITEM, entityId: REMINDER, payload: { offset_spec: 'REL:-PT1H' } },
    { kind: 'REMINDER_PATCH', itemId: ITEM, entityId: REMINDER, fields: { offset_spec: 'REL:-PT2H' } },
    { kind: 'RECURRENCE_CREATE', itemId: ITEM, entityId: '0192f000-0000-7000-8000-0000000000b1', payload: { rrule: 'FREQ=WEEKLY' } },
    { kind: 'RECURRENCE_PATCH', itemId: ITEM, entityId: '0192f000-0000-7000-8000-0000000000b1', fields: { time_zone: 'UTC' } },
    { kind: 'TEMPLATE_APPLY', itemId: '', payload: { template_id: 't', collection_id: COLLECTION } },
    { kind: 'CONTAINER_CREATE', itemId: '', entityId: '0192f000-0000-7000-8000-0000000000c9', payload: { type: 'HUB', name: 'Allotment' } },
    { kind: 'CONTAINER_PATCH', itemId: '', entityId: '0192f000-0000-7000-8000-0000000000c9', fields: { name: 'Garden' } },
    { kind: 'LABEL_PATCH', itemId: '', entityId: LABEL, containerId: COLLECTION, fields: { name: 'Errands' } },
    { kind: 'BUCKET_CREATE', itemId: '', entityId: '0192f000-0000-7000-8000-0000000000f1', payload: { collection_id: COLLECTION, name: 'Doing' } },
    { kind: 'BUCKET_PATCH', itemId: '', entityId: '0192f000-0000-7000-8000-0000000000f1', containerId: COLLECTION, fields: { wip_limit: 3 } },
    { kind: 'REMINDER_DELETE', itemId: ITEM, entityId: REMINDER },
    { kind: 'RECURRENCE_DELETE', itemId: ITEM, entityId: '0192f000-0000-7000-8000-0000000000b1' },
    { kind: 'BUCKET_DELETE', itemId: '', entityId: '0192f000-0000-7000-8000-0000000000f1', containerId: COLLECTION },
    { kind: 'LABEL_DELETE', itemId: '', entityId: LABEL, containerId: COLLECTION },
    { kind: 'CONTAINER_DELETE', itemId: '', entityId: '0192f000-0000-7000-8000-0000000000c9' },
  ];

  const reminder = await queue(engine, writes[0]!) as { id: string; offset_spec: string };
  assert.equal(reminder.id, REMINDER, 'the creation answers its prediction under the identifier minted');
  assert.equal(reminder.offset_spec, 'REL:-PT1H');
  for (const write of writes.slice(1, 8)) await queue(engine, write);
  const label = await storage.get<StoredRecord<Record<string, unknown>>>('labels', LABEL);
  assert.equal(label?.document.name, 'Errands', 'a patch predicts its fields');
  assert.equal(label?.pending, true);
  assert.equal((await storage.get<StoredRecord<Record<string, unknown>>>('reminder', REMINDER))?.document.offset_spec, 'REL:-PT2H');
  for (const write of writes.slice(8)) await queue(engine, write);
  assert.equal(await storage.get('reminder', REMINDER), undefined, 'a deletion predicts the object gone');
  assert.equal(engine.queueState.count, writes.length);

  transport.down = false;
  await engine.push();
  assert.equal(transport.pushes.length, 1);
  const pushed = transport.pushes[0]!.mutations;
  assert.deepEqual(pushed.map((m) => m.kind), writes.map((w) => w.kind), 'pushed in the order made');
  const patch = pushed[1]!;
  assert.equal(patch.entity_id, REMINDER);
  assert.equal(patch.item_id, ITEM);
  assert.match(String((patch.fields as Record<string, { hlc: string }>).offset_spec?.hlc), /^\d{13}:\d{5}:/, 'one clock per field');
  assert.equal(pushed[4]!.item_id, undefined, 'a template applied names no entry');
  assert.equal(pushed[7]!.container_id, COLLECTION, "a label's patch names its collection");
  assert.ok(pushed[0]!.hlc && pushed[10]!.hlc, 'a creation and a deletion carry a reading');
  assert.equal(engine.queueState.count, 0);
  assert.equal((await storage.get<StoredRecord<Record<string, unknown>>>('containers', '0192f000-0000-7000-8000-0000000000c9')), undefined,
    'the deletion answered stays a deletion');
});

test('the server answer overwrites a creation\'s prediction, and a template applied leaves no record of its own', async () => {
  const { transport, engine, storage } = await synced();
  await queue(engine, { kind: 'LABEL_CREATE', itemId: '', entityId: '0192f000-0000-7000-8000-0000000000e2', payload: { collection_id: COLLECTION, name: 'New' } });
  await queue(engine, { kind: 'TEMPLATE_APPLY', itemId: '', payload: { template_id: 't', collection_id: COLLECTION } });
  transport.down = false;
  await engine.push();
  const held = await storage.get<StoredRecord<Record<string, unknown>>>('labels', '0192f000-0000-7000-8000-0000000000e2');
  assert.equal(held?.document.from, 'server');
  assert.equal(held?.pending, undefined);
  assert.deepEqual((await storage.all<{ id: string }>('items')).map((held) => held.id), [ITEM], 'the stamp\'s answer is not a document');
});

// The bytes wait in the shells' encrypted copy as they do in memory, and leave it as bytes (F7-04).
for (const [store, fresh] of STORES) {
  test(`a file captured offline waits in the copy, is uploaded and attached on reconnect, before what was made after it (${store})`, async () => {
    const { transport, engine, storage } = await synced(true, fresh());
    assert.equal(engine.holdsFiles, true);
    const bytes = new Uint8Array([1, 2, 3, 4]);
    await engine.capture({ itemId: ITEM, fileName: 'receipt.pdf', contentType: 'application/pdf', size: bytes.length, bytes });
    await queue(engine, { kind: 'ITEM_PATCH', itemId: ITEM, fields: { title: 'Paid' } });
    assert.equal(engine.queueState.count, 2);
    const held = await storage.all<{ bytes: Uint8Array }>(FILES);
    assert.deepEqual([...(held[0]?.bytes ?? [])], [1, 2, 3, 4], 'the bytes wait in the store');
    assert.equal((await storage.get<StoredRecord<unknown>>('items', ITEM))?.pending, true);

    transport.down = false;
    await engine.push();
    assert.deepEqual(transport.sent.filter((s) => s !== 'POST /sync:pull'), ['POST /media', `POST /media/${MEDIA}:confirm`, 'POST /sync:push']);
    assert.equal(transport.transfers.length, 1);
    assert.equal(transport.transfers[0]!.url, 'https://store.example/put');
    assert.deepEqual([...(transport.transfers[0]!.body as Uint8Array)], [1, 2, 3, 4]);
    const pushed = transport.pushes[0]!.mutations;
    assert.deepEqual(pushed.map((m) => m.kind), ['SET_ADD', 'ITEM_PATCH'], 'the attachment first, then what was made after');
    assert.equal(pushed[0]!.set, 'attachments');
    assert.equal(pushed[0]!.element, MEDIA);
    assert.ok(pushed[0]!.hlc);
    assert.equal(engine.queueState.count, 0);
    assert.equal((await storage.all(FILES)).length, 0, 'the bytes left the store');
  });
}

// UC-SYN-01 check 6: a session that ended unasked keeps what was done, the captured bytes with it.
for (const [store, fresh] of STORES) {
  test(`a captured file's bytes survive a session that ended (${store})`, async () => {
    const { engine, storage } = await synced(true, fresh());
    await engine.capture({ itemId: ITEM, fileName: 'a.png', contentType: 'image/png', size: 2, bytes: new Uint8Array([4, 2]) });
    assert.equal(await engine.release(), 1);
    const held = await storage.all<{ bytes: Uint8Array }>(FILES);
    assert.deepEqual([...(held[0]?.bytes ?? [])], [4, 2], 'the bytes wait for the same account');
    assert.equal((await storage.all(QUEUE)).length, 1);
  });
}

test('a capture that cannot reach the server stays queued with its bytes', async () => {
  const { transport, engine, storage } = await synced(true);
  await engine.capture({ itemId: ITEM, fileName: 'a.png', contentType: 'image/png', size: 1, bytes: new Uint8Array([9]) });
  await engine.push();
  assert.equal(transport.sent.filter((s) => s !== 'POST /sync:pull').length, 0);
  assert.equal(engine.queueState.count, 1);
  assert.equal((await storage.all(FILES)).length, 1);
  assert.equal((await storage.all<{ attempts: number }>(QUEUE))[0]?.attempts, 1);
});

test('a refused upload shows on the change with its code, and the rest of the queue goes on', async () => {
  const { transport, engine, storage } = await synced(true);
  await engine.capture({ itemId: ITEM, fileName: 'big.mov', contentType: 'video/quicktime', size: 10, bytes: new Uint8Array(10) });
  await queue(engine, { kind: 'ITEM_PATCH', itemId: ITEM, fields: { title: 'After' } });
  transport.down = false;
  // `media.TooLarge`, the installation's upload limit: no later push can pass it.
  transport.refuseMedia = new TransportError('problem', { status: 422, code: 'validation_failed', detailCode: 'media.too_large', params: { limit_bytes: '5' } });
  await engine.push();
  const rejected = engine.queueState.rejected;
  assert.equal(rejected.length, 1);
  assert.equal(rejected[0]!.kind, 'ATTACHMENT_CAPTURE');
  assert.equal(rejected[0]!.code, 'validation_failed');
  assert.equal(rejected[0]!.messageCode, 'media.too_large');
  assert.deepEqual(rejected[0]!.local, { file_name: 'big.mov', size: 10 });
  assert.equal((await storage.all(FILES)).length, 0, 'a refused file does not stay in the copy');
  assert.deepEqual(transport.pushes[0]!.mutations.map((m) => m.kind), ['ITEM_PATCH']);
  assert.equal(engine.queueState.count, 0);
});

// A full workspace is a refusal the person can lift: the file is refused and the rest goes on, but
// its bytes stay with the refusal until it is sent again or dismissed.
test('a capture refused for quota keeps its bytes with the refusal, and dismissing it deletes them', async () => {
  const { transport, engine, storage } = await synced(true);
  await engine.capture({ itemId: ITEM, fileName: 'big.mov', contentType: 'video/quicktime', size: 10, bytes: new Uint8Array(10) });
  await queue(engine, { kind: 'ITEM_PATCH', itemId: ITEM, fields: { title: 'After' } });
  transport.down = false;
  transport.mediaQuota = { limit: 5, used: 0 };
  await engine.push();
  const rejected = engine.queueState.rejected;
  assert.deepEqual(rejected.map((each) => each.messageCode), ['capacity.media_bytes']);
  assert.deepEqual(rejected[0]!.file, { fileName: 'big.mov', contentType: 'video/quicktime', size: 10 }, 'the refusal does not say the file is kept');
  assert.equal((await storage.all(FILES)).length, 1, 'the bytes of a file refused for quota were deleted');
  assert.deepEqual(transport.pushes[0]!.mutations.map((m) => m.kind), ['ITEM_PATCH'], 'the rest did not go on');
  await engine.dismissRejected(rejected[0]!.id);
  assert.equal((await storage.all(FILES)).length, 0, 'a dismissed refusal left its bytes');
});

// "Not now" is not "not ever": a busy server or a sign-in that lapsed keeps the file for the next push.
for (const [what, status] of [['a busy server', 503], ['a lapsed sign-in', 401]] as const) {
  test(`an upload refused by ${what} keeps the file queued with its bytes`, async () => {
    const { transport, engine, storage } = await synced(true);
    await engine.capture({ itemId: ITEM, fileName: 'a.png', contentType: 'image/png', size: 1, bytes: new Uint8Array([9]) });
    transport.down = false;
    transport.refuseMedia = new TransportError('problem', { status, code: status === 401 ? 'unauthenticated' : 'unavailable' });
    await engine.push();
    assert.deepEqual(await storage.all(REJECTED), [], 'the file is not recorded as refused');
    assert.equal((await storage.all(FILES)).length, 1, 'the bytes wait for the next push');
    assert.equal((await storage.all<{ attempts: number }>(QUEUE))[0]?.attempts, 1);
  });
}

// A shared device: the next person signs in while the last one's file is on its way. Nothing of
// the upload goes out under the next bearer, and the step waits, untouched, for the same account.
for (const [step, path] of [['staged', '/media'], ['confirmed', `/media/${MEDIA}:confirm`]] as const) {
  test(`an upload whose session ends once the file is ${step} sends nothing more and leaves the step as it was`, async () => {
    const account = { token: 'alice' };
    const { transport, engine, storage } = await synced(true, new MemoryStorage(), () => account.token);
    await engine.capture({ itemId: ITEM, fileName: 'a.png', contentType: 'image/png', size: 2, bytes: new Uint8Array([4, 2]) });
    transport.down = false;
    transport.onSend = async (sent) => {
      if (sent !== path) return;
      await engine.release();
      account.token = 'bob';
    };
    await engine.push();
    await settle();
    assert.deepEqual(transport.bearers.filter(([, bearer]) => bearer === 'bob'), [], 'nothing under the next bearer');
    assert.equal(transport.transfers.length, step === 'staged' ? 0 : 1, 'no bytes leave after the session ended');
    assert.deepEqual(await storage.all(REJECTED), [], 'the file is not recorded as refused');
    const waiting = await storage.all<{ attempts: number }>(QUEUE);
    assert.equal(waiting.length, 1);
    assert.equal(waiting[0]!.attempts, 0, 'an ended session is no failed attempt');
    assert.equal((await storage.all(FILES)).length, 1, 'the bytes wait for the same account');
  });
}

// The same account signs in again after a release that landed while its upload was on its way:
// the staging is answered from its key's record, with the first address. A file the server
// already sealed is confirmed under the same key; an address past its window is staged anew.
for (const [moment, path] of [['once confirmed', '/media/' + MEDIA + ':confirm'], ['once staged and the address lapsed', '/media']] as const) {
  test(`the same account's push after a release that landed ${moment} attaches the file`, async () => {
    const account = { token: 'alice' };
    const { transport, engine, storage } = await synced(true, new MemoryStorage(), () => account.token);
    await engine.capture({ itemId: ITEM, fileName: 'a.png', contentType: 'image/png', size: 2, bytes: new Uint8Array([4, 2]) });
    transport.down = false;
    transport.onSend = async (sent) => {
      if (sent !== path) return;
      transport.onSend = undefined;
      await engine.release();
    };
    await engine.push();
    await settle();
    if (path === '/media') transport.lapsed.add('https://store.example/put');
    await engine.attach(storage, { platform: 'linux', displayName: 'test' });
    await settle();
    await engine.push();
    assert.deepEqual(await storage.all(REJECTED), [], 'the file is not recorded as refused');
    assert.equal((await storage.all(FILES)).length, 0, 'the bytes left the store once attached');
    assert.equal((await storage.all(QUEUE)).length, 0);
    const attached = transport.pushes.flatMap((push) => push.mutations).filter((m) => m.kind === 'SET_ADD');
    assert.deepEqual(attached.map((m) => m.element), [path === '/media' ? RESTAGED : MEDIA]);
    if (path === '/media') assert.equal(transport.staged.size, 2, 'a lapsed address is staged anew under a new key');
    else assert.equal(transport.staged.size, 1, 'a sealed file is not staged again');
  });
}

// The next session's push never joins the last one's, which may still wait for its answer.
test('a push of the next session is its own, though the last session\'s push still waits', async () => {
  const account = { token: 'alice' };
  const { transport, engine } = await synced(true, new MemoryStorage(), () => account.token);
  await queue(engine, { kind: 'ITEM_PATCH', itemId: ITEM, fields: { title: 'alice' } });
  transport.down = false;
  let answer = () => {};
  const held = new Promise<void>((resolve) => { answer = resolve; });
  transport.beforeAnswer = async () => {
    transport.beforeAnswer = undefined;
    await held;
  };
  const alices = engine.push();
  await settle();
  assert.equal(await engine.release(), 1);
  account.token = 'bob';
  await engine.attach(new MemoryStorage(), { platform: 'linux', displayName: 'test' });
  await settle();
  await queue(engine, { kind: 'ITEM_PATCH', itemId: ITEM, fields: { title: 'bob' } });
  const bobs = await Promise.race([engine.push().then(() => true), settle(40).then(() => false)]);
  assert.equal(bobs, true, 'the next session\'s push did not wait for the last one\'s');
  const titles = transport.pushes.map((push) => push.mutations.map((m) => (m.fields as Record<string, { value: unknown }>)?.title?.value));
  assert.deepEqual(titles.at(-1), ['bob']);
  assert.equal(engine.queueState.count, 0);
  answer();
  await alices;
  await settle();
  assert.equal(engine.queueState.pushing, false, 'the last session\'s end publishes nothing into the next');
  assert.equal(engine.queueState.count, 0);
});

test('a copy that holds no files refuses a capture: sync.needs_connection', async () => {
  const { engine, storage } = await synced(false);
  assert.equal(engine.holdsFiles, false);
  await assert.rejects(
    engine.capture({ itemId: ITEM, size: 1, bytes: new Uint8Array([1]) }),
    (error: unknown) => error instanceof TransportError && error.detailCode === 'sync.needs_connection',
  );
  assert.equal(engine.queueState.count, 0);
  assert.equal((await storage.all(FILES)).length, 0);
});

// UC-SYN-04 check 1: an answer that arrives after the hub's revocation does not bring the entry
// back - not its state, and not the element the server placed (data.md §4.2).
// A deletion is answered with the trashed entry, its title included (`PushChanges.go`, `trash`).
const TRASHED = { collection_id: COLLECTION, title: 'Buy milk', deleted_at: '2026-12-20T09:00:00Z', version: 4 };
for (const [what, write, placed, deletion, refuse] of [
  ['a change', { kind: 'ITEM_PATCH', itemId: ITEM, fields: { title: 'Paid' } }, undefined, undefined, false],
  ['an attachment the server placed as a copy', { kind: 'SET_ADD', itemId: ITEM, set: 'attachments', element: MEDIA }, '0192f000-0000-7000-8000-0000000000d2', undefined, false],
  ['a deletion applied', { kind: 'ITEM_DELETE', itemId: ITEM }, undefined, TRASHED, false],
  ['a deletion refused', { kind: 'ITEM_DELETE', itemId: ITEM }, undefined, TRASHED, true],
] as const) {
  test(`an answer to ${what} that arrives after the revocation leaves nothing of the entry`, async () => {
    const { transport, engine, storage } = await synced();
    await queue(engine, write as QueuedWrite);
    transport.placed = placed;
    transport.deletionState = deletion;
    transport.refuse = refuse;
    transport.beforeAnswer = () => new Replica(storage, new FixedClock()).apply(
      { op: 'ACCESS_REVOKED', entity: 'container', entity_id: COLLECTION, container_id: COLLECTION } as ChangeRecord);
    transport.down = false;
    await engine.push();
    assert.equal(transport.pushes.length, 1);
    assert.equal(await storage.get('items', ITEM), undefined, 'the answer did not write the entry back');
    assert.equal(engine.queueState.count, 0);
  });
}

// The same answer to a deletion while the copy still holds the collection: the trashed entry is
// the server's word, and it is filed under its collection so a later revocation takes it.
for (const refuse of [false, true]) {
  test(`a deletion ${refuse ? 'refused' : 'applied'} with a state, its collection held, is filed under it`, async () => {
    const { transport, engine, storage } = await synced();
    await queue(engine, { kind: 'ITEM_DELETE', itemId: ITEM });
    transport.deletionState = TRASHED;
    transport.refuse = refuse;
    transport.down = false;
    await engine.push();
    const held = await storage.get<StoredRecord<Record<string, unknown>>>('items', ITEM);
    assert.equal(held?.document.deleted_at, TRASHED.deleted_at, 'the answer is the server\'s word');
    assert.equal(held?.containerId, COLLECTION, 'filed under the collection the state names');
    await new Replica(storage, new FixedClock()).apply(
      { op: 'ACCESS_REVOKED', entity: 'container', entity_id: COLLECTION, container_id: COLLECTION } as ChangeRecord);
    assert.equal(await storage.get('items', ITEM), undefined, 'a later revocation takes it');
  });
}

/** A file captured and pushed once, its first address past its window. */
async function lapsedOnce() {
  const { transport, engine, storage } = await synced(true);
  await engine.capture({ itemId: ITEM, fileName: 'a.png', contentType: 'image/png', size: 2, bytes: new Uint8Array([4, 2]) });
  transport.down = false;
  transport.lapsed.add('https://store.example/put');
  return { transport, engine, storage };
}

// A restaging gives the first staging back first, so the file is never refused for quota by its
// own orphan: with the first staging deleted, a quota refusal is the quota's word, and the rest of
// the queue goes on (offline-sync.md §1).
test('a restaging deletes the first staged object, and a quota refusal of it then refuses the file and lets the rest go on', async () => {
  const { transport, engine, storage } = await lapsedOnce();
  const quota = { limit: 3, used: 0 };
  transport.mediaQuota = quota;
  // Somebody else's upload takes the room the deletion gave back.
  transport.onSend = async (path) => {
    if (path === `/media/${MEDIA}`) quota.used += quota.limit;
  };
  await queue(engine, { kind: 'REMINDER_CREATE', itemId: ITEM, entityId: REMINDER, payload: { offset_spec: 'REL:-PT1H' } });
  await engine.push();
  assert.ok(transport.sent.includes(`DELETE /media/${MEDIA}`), 'the first staging was left behind');
  const rejected = await storage.all<{ messageCode?: string }>(REJECTED);
  assert.deepEqual(rejected.map((each) => each.messageCode), ['capacity.media_bytes'], 'the full quota was not said on the change');
  assert.deepEqual(transport.pushes.flatMap((push) => push.mutations).map((m) => m.kind), ['REMINDER_CREATE'], 'the change made after the file waits');
  assert.equal((await storage.all(QUEUE)).length, 0);
});

// Where the server would not delete the first staging, it may hold the quota until the day's sweep:
// a quota refusal is "not now" then, three pushes at most, and the file is refused after them.
test('a quota refusal while the first staging was left waits three pushes, then refuses the file and lets the rest go on', async () => {
  const { transport, engine, storage } = await lapsedOnce();
  transport.mediaQuota = { limit: 3, used: 0 };
  transport.refuseDelete = new TransportError('problem', { status: 409, code: 'conflict', detailCode: 'media.still_referenced' });
  await queue(engine, { kind: 'REMINDER_CREATE', itemId: ITEM, entityId: REMINDER, payload: { offset_spec: 'REL:-PT1H' } });
  for (let push = 0; push < 3; push += 1) {
    await engine.push();
    assert.deepEqual(await storage.all(REJECTED), [], `the file was refused at push ${push + 1}`);
    assert.equal((await storage.all(FILES)).length, 1, 'the bytes were deleted while waiting');
  }
  await engine.push();
  const rejected = await storage.all<{ id: string; messageCode?: string }>(REJECTED);
  assert.deepEqual(rejected.map((each) => each.messageCode), ['capacity.media_bytes'], 'the file waits without end');
  assert.deepEqual(transport.pushes.flatMap((push) => push.mutations).map((m) => m.kind), ['REMINDER_CREATE']);
  assert.equal((await storage.all(FILES)).length, 1, 'the bytes of a file refused for quota were deleted');

  // The person frees space and sends the file again: a new step, staged under a new key.
  const keys = transport.staged.size + transport.refusedStagings.size;
  transport.mediaQuota!.limit = 10;
  assert.equal(await engine.sendFileAgain(rejected[0]!.id), true);
  await engine.push();
  assert.deepEqual(await storage.all(REJECTED), [], 'the refusal stayed after the file was sent again');
  assert.equal(transport.staged.size + transport.refusedStagings.size, keys + 1, 'the file was not staged under a new key');
  const attached = transport.pushes.flatMap((push) => push.mutations).filter((m) => m.kind === 'SET_ADD');
  assert.equal(attached.length, 1, 'the file sent again was not attached');
  assert.equal((await storage.all(FILES)).length, 0, 'the bytes stayed after the file was attached');
  assert.equal(await engine.sendFileAgain(rejected[0]!.id), false, 'a refusal sent once is sent again');
});

// The guard replays a stored refusal to every repeat of its key, so each wait asks under a new
// key: once the room is there, the next push attaches the file.
test('a quota refusal while the first staging was left asks under a new key each wait, and attaches the file once there is room', async () => {
  const { transport, engine, storage } = await lapsedOnce();
  const quota = { limit: 3, used: 0 };
  transport.mediaQuota = quota;
  transport.refuseDelete = new TransportError('problem', { status: 409, code: 'conflict', detailCode: 'media.still_referenced' });
  await engine.push();
  assert.deepEqual(await storage.all(REJECTED), [], 'the file was refused at the first push');
  quota.limit = 10;
  await engine.push();
  assert.deepEqual(await storage.all(REJECTED), [], 'the file was refused once there was room');
  const attached = transport.pushes.flatMap((push) => push.mutations).filter((m) => m.kind === 'SET_ADD');
  assert.equal(attached.length, 1, 'the file was not attached once there was room');
  assert.equal((await storage.all(FILES)).length, 0);
});

// A delete of the first staging that cannot be reached now ends the attempt: nothing restaged.
test('a busy delete of the first staging keeps the file queued with its bytes, nothing restaged', async () => {
  const { transport, engine, storage } = await lapsedOnce();
  transport.refuseDelete = new TransportError('problem', { status: 503, code: 'unavailable' });
  await engine.push();
  assert.deepEqual(await storage.all(REJECTED), []);
  assert.equal((await storage.all(FILES)).length, 1);
  assert.equal(transport.staged.size, 1, 'a second object was staged while the first was not deleted');
  transport.refuseDelete = undefined;
  await engine.push();
  const attached = transport.pushes.flatMap((push) => push.mutations).filter((m) => m.kind === 'SET_ADD');
  assert.deepEqual(attached.map((m) => m.element), [RESTAGED]);
});

// The restaging's key is the step's from then on: a repeat stages nothing more.
test('a step restaged under a new key repeats under that key, and stages no third object', async () => {
  const { transport, engine, storage } = await lapsedOnce();
  let busy = true;
  transport.refuseTransfer = (url) => (busy && url === 'https://store.example/put-again' ? new TransportError('problem', { status: 503, code: 'unavailable' }) : undefined);
  await engine.push();
  assert.equal((await storage.all(FILES)).length, 1, 'a busy store deleted the bytes');
  busy = false;
  await engine.push();
  assert.equal(transport.staged.size, 2, 'the repeat staged a third object');
  const attached = transport.pushes.flatMap((push) => push.mutations).filter((m) => m.kind === 'SET_ADD');
  assert.deepEqual(attached.map((m) => m.element), [RESTAGED]);
  assert.equal((await storage.all(FILES)).length, 0);
});

// A refusal of the new address is the server's word: a file every transfer refuses is
// recorded refused after one restaging, and staged no more.
test('a file every transfer refuses as a type mismatch is refused after two stagings, and staged no third time', async () => {
  const { transport, engine, storage } = await synced(true);
  await engine.capture({ itemId: ITEM, fileName: 'a.png', contentType: 'image/png', size: 2, bytes: new Uint8Array([4, 2]) });
  transport.down = false;
  transport.refuseTransfer = () => new TransportError('problem', { status: 422, code: 'validation_failed', detailCode: 'media.type_mismatch' });
  await engine.push();
  const rejected = await storage.all<{ messageCode?: string }>(REJECTED);
  assert.equal(rejected.length, 1);
  assert.equal(rejected[0]!.messageCode, 'media.type_mismatch');
  assert.equal(transport.staged.size, 2);
  assert.equal((await storage.all(FILES)).length, 0);
  await engine.push();
  assert.equal(transport.staged.size, 2, 'a refused file was staged again');
});

/** A file captured offline and refused once for the workspace's storage (limit 5, size 10): the lone change. */
async function refusedForQuota() {
  const { transport, engine, storage } = await synced(true);
  await engine.capture({ itemId: ITEM, fileName: 'big.mov', contentType: 'video/quicktime', size: 10, bytes: new Uint8Array(10) });
  transport.down = false;
  transport.mediaQuota = { limit: 5, used: 0 };
  await engine.push();
  return { transport, engine, storage, quota: transport.mediaQuota };
}

// (c), the lone refused file: nothing else is queued behind it, and the panel learns of the
// refusal from the push itself, not from a later change.
test('a lone captured file refused for quota is shown refused at once, nothing left sending', async () => {
  const { engine, storage } = await refusedForQuota();
  assert.equal((await storage.all(REJECTED)).length, 1);
  assert.equal(engine.queueState.rejected.length, 1, 'the refusal was not published');
  assert.equal(engine.queueState.count, 0);
  assert.equal(engine.queueState.pushing, false, 'the panel still says it is sending');
});

// (c), *Send again* while the storage is still full: refused again for quota, the bytes kept once.
test('Send again while the storage is still full is refused again, its bytes kept once', async () => {
  const { engine, storage } = await refusedForQuota();
  const id = (await storage.all<{ id: string }>(REJECTED))[0]!.id;
  assert.equal(await engine.sendFileAgain(id), true);
  await engine.push();
  const rejected = await storage.all<{ id: string; messageCode?: string; file?: unknown }>(REJECTED);
  assert.deepEqual(rejected.map((each) => [each.messageCode, Boolean(each.file)]), [['capacity.media_bytes', true]]);
  assert.notEqual(rejected[0]!.id, id, 'the refusal is the new capture\'s');
  assert.equal((await storage.all(FILES)).length, 1);
  assert.equal(engine.queueState.rejected.length, 1);
  assert.equal(await engine.sendFileAgain(id), false, 'the first refusal can be sent again');
});

// (c), *Send again* pressed twice at once (a double click): the file is captured once, staged
// once, attached once, and the workspace's storage charged once.
test('Send again pressed twice at once captures, attaches and charges the file once', async () => {
  const { transport, engine, storage, quota } = await refusedForQuota();
  const id = (await storage.all<{ id: string }>(REJECTED))[0]!.id;
  quota.limit = 100;
  transport.down = true;
  const answers = await Promise.all([engine.sendFileAgain(id), engine.sendFileAgain(id)]);
  assert.deepEqual(answers.filter(Boolean).length, 1, 'both presses sent the file');
  assert.equal((await storage.all(QUEUE)).length, 1);
  assert.equal((await storage.all(FILES)).length, 1);
  transport.down = false;
  await engine.push();
  await engine.push();
  assert.equal(transport.pushes.flatMap((push) => push.mutations).filter((m) => m.kind === 'SET_ADD').length, 1);
  assert.equal(quota.used, 10, 'the storage was charged twice');
  assert.deepEqual(await storage.all(REJECTED), []);
  assert.equal((await storage.all(FILES)).length, 0);
});

// (c), the attachment refused after the upload (the entry deleted meanwhile): the step was the
// file's SET_ADD, its bytes already gone, and the refusal says the server's code.
test('a captured file whose attachment is refused after the upload is refused as SET_ADD, its bytes gone', async () => {
  const { transport, engine, storage } = await synced(true);
  await engine.capture({ itemId: ITEM, fileName: 'a.png', contentType: 'image/png', size: 2, bytes: new Uint8Array([4, 2]) });
  transport.down = false;
  transport.refuseSetAdd = true;
  await engine.push();
  const rejected = engine.queueState.rejected;
  assert.deepEqual(rejected.map((each) => [each.kind, each.messageCode]), [['SET_ADD', 'sync.gone']]);
  assert.equal(rejected[0]!.file, undefined);
  assert.equal((await storage.all(FILES)).length, 0);
});
