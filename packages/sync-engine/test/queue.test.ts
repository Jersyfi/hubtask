// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The queue and the push, headless: a scripted transport whose `/sync:push` applies
// what it is sent the way the server does - once per op_id - and a memory store. The points of
// offline-sync.md §9 the engine owes as named tests: 1 (a created entry's identity is the
// client's and final), 2 (the same push twice applies once), 5 (the server's answer overwrites
// the prediction; a rejection is shown, not swallowed).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { PUSH_BATCH, SyncEngine } from '../src/SyncEngine.ts';
import { TransportError } from '../src/errors.ts';
import { MemoryStorage } from '../src/storage/MemoryStorage.ts';
import { SqliteStorage, copyNameFor } from '../src/storage/SqliteStorage.ts';
import { QUEUE, REJECTED } from '../src/queue.ts';
import type { ChangeRecord, QueuedWrite, StoredRecord, SyncMutation, SyncMutationResult } from '../src/schema.ts';
import type { RequestOptions, Response, Storage } from '../src/ports.ts';
import { FakeTransport, FixedClock } from './fakes.ts';
import { FakeShell } from './fakeShell.ts';

const COLLECTION = '0192f000-0000-7000-8000-0000000000c1';
const ITEM = '0192f000-0000-7000-8000-000000000001';
const LABEL = '0192f000-0000-7000-8000-0000000000e1';
const FILE = '0192f000-0000-7000-8000-0000000000e2';
const ENTRY_TYPE = '0192f000-0000-7000-8000-0000000000f1';

const WORKSPACE: readonly ChangeRecord[] = [
  { op: 'UPSERT', entity: 'container', entity_id: COLLECTION, container_id: null, payload: { id: COLLECTION, type: 'COLLECTION', name: 'Inbox', parent_id: null, version: 1 } } as ChangeRecord,
  { op: 'UPSERT', entity: 'item', entity_id: ITEM, container_id: COLLECTION, payload: { id: ITEM, title: 'Buy milk', collection_id: COLLECTION, version: 3, order_key: 'a0' } } as ChangeRecord,
  { op: 'UPSERT', entity: 'entry_type', entity_id: ENTRY_TYPE, container_id: null, payload: { id: ENTRY_TYPE, key: 'bug', name: 'Bug', level: 'TASK', version: 2 } } as ChangeRecord,
];

const pathsFor = (record: ChangeRecord) => (record.entity === 'item' ? [`/items/${record.entity_id}`, '/items'] : []);

/** The application's `mutationFor`, as small as the test needs: a patch, a create, sets, a delete. */
const mutationFor = async (method: string, path: string, body: unknown, helpers: { mintId: () => string }): Promise<QueuedWrite | undefined> => {
  if (method === 'POST' && path === '/entry-types') {
    const payload = body as Record<string, unknown>;
    return { kind: 'ENTITY_UPSERT', entity: 'entry_type', entityKey: String(payload.key), itemId: helpers.mintId(), payload };
  }
  const type = /^\/entry-types\/([^/]+)$/.exec(path);
  if (type?.[1] && method === 'PATCH') {
    return { kind: 'ENTITY_PATCH', entity: 'entry_type', entityKey: type[1], itemId: ENTRY_TYPE, baseVersion: 2, payload: body as Record<string, unknown> };
  }
  if (type?.[1] && method === 'DELETE') return { kind: 'ENTITY_DELETE', entity: 'entry_type', entityKey: type[1], itemId: ENTRY_TYPE };
  if (method === 'POST' && path === '/time-records') {
    const id = helpers.mintId();
    return { kind: 'ENTITY_UPSERT', entity: 'time_record', entityKey: id, itemId: id, payload: body as Record<string, unknown> };
  }
  if (method === 'POST' && path === '/items') {
    return { kind: 'ITEM_CREATE', itemId: helpers.mintId(), payload: body as Record<string, unknown> };
  }
  let match = /^\/items\/([^/]+)$/.exec(path);
  if (match?.[1] && method === 'PATCH') return { kind: 'ITEM_PATCH', itemId: match[1], fields: body as Record<string, unknown> };
  if (match?.[1] && method === 'DELETE') return { kind: 'ITEM_DELETE', itemId: match[1] };
  // A place moved (offline-sync.md §4.2): the online body as the payload, the place it takes as
  // the prediction's fields.
  const moved = /^\/pages\/([^/:]+):move$/.exec(path);
  if (moved?.[1] && method === 'POST') {
    const payload = body as Record<string, unknown>;
    return { kind: 'PAGE_MOVE', itemId: '', entityId: moved[1], payload, fields: { parent_id: payload.parent_id ?? null, position: 'a5' } };
  }
  match = /^\/items\/([^/]+)\/labels\/([^/]+)$/.exec(path);
  if (match?.[1] && match[2]) return { kind: method === 'PUT' ? 'SET_ADD' : 'SET_REMOVE', itemId: match[1], set: 'labels', element: match[2] };
  match = /^\/items\/([^/]+)\/attachments\/([^/]+)$/.exec(path);
  if (match?.[1] && match[2]) return { kind: method === 'PUT' ? 'SET_ADD' : 'SET_REMOVE', itemId: match[1], set: 'attachments', element: match[2] };
  return undefined;
};

/**
 * A transport whose `/sync:push` is the server's: it applies each mutation once per op_id and
 * answers a result per mutation, and it can be told to go away, or to drop the answer to the
 * next push after applying it - the network failing on the way back. A push whose answer is
 * `held` is answered once that settles.
 */
class PushingTransport extends FakeTransport {
  readonly applied = new Map<string, SyncMutation>();
  readonly pushes: unknown[] = [];
  down = false;
  dropNextAnswer = false;
  held: Promise<void> | undefined;
  results: (mutation: SyncMutation) => SyncMutationResult = (mutation) => ({
    op_id: mutation.op_id, result: 'APPLIED', entity_id: mutation.item_id,
    server_state: { id: mutation.item_id, title: 'from the server', version: 4 },
  });

  override async send<T>(method: 'POST' | 'PATCH' | 'PUT' | 'DELETE', path: string, body: unknown, options: RequestOptions): Promise<Response<T>> {
    if (this.down) throw new TransportError('offline');
    if (path !== '/sync:push') return super.send<T>(method, path, body, options);
    this.pushes.push(body);
    await (this.held ?? Promise.resolve());
    const request = body as { mutations: SyncMutation[] };
    const results = request.mutations.map((mutation) => {
      const seen = this.applied.get(String(mutation.op_id));
      if (!seen) this.applied.set(String(mutation.op_id), mutation);
      return this.results(mutation);
    });
    if (this.dropNextAnswer) {
      this.dropNextAnswer = false;
      throw new TransportError('offline');
    }
    return { status: 200, body: { results, cursor: 'c-after-push' } as T };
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

async function synced(storage: Storage = new MemoryStorage(), clock = new FixedClock(1_700_000_000_000), options: Partial<ConstructorParameters<typeof SyncEngine>[0]> = {}) {
  const transport = new PushingTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  transport.answer(`/items/${ITEM}`, { id: ITEM, title: 'Buy milk', version: 3 });
  const engine = new SyncEngine({ transport, clock, mutationFor, ...options });
  await engine.attach(storage, { platform: 'web', displayName: 'test' });
  const stop = engine.listen({ pathsFor });
  await settle();
  stop();
  return { transport, engine, storage, clock };
}

const item = (storage: Storage) => storage.get<StoredRecord<Record<string, unknown>>>('items', ITEM);

test('online with an empty queue, a write goes straight to the server', async () => {
  const { transport, engine, storage } = await synced();
  transport.answer(`/items/${ITEM}`, { id: ITEM, title: 'Renamed', version: 4 });
  const answer = await engine.mutate<{ title: string }>('PATCH', `/items/${ITEM}`, { title: 'Renamed' }, { invalidates: ['/items'] });
  assert.equal(answer.title, 'Renamed');
  assert.equal(transport.pushes.length, 0, 'nothing was pushed');
  assert.equal((await storage.all(QUEUE)).length, 0);
  assert.equal(engine.queueState.count, 0);
});

test('a direct write the limiter refused is sent again directly and never queued', async () => {
  const waits: number[] = [];
  const { transport, engine, storage } = await synced(undefined, undefined, { token: () => 'access-1', wait: async (ms) => void waits.push(ms), random: () => 0 });
  const limited = new TransportError('problem', {
    status: 429, code: 'rate_limited', detailCode: 'access.rate_limit_exceeded', params: { level: 'credential' }, retryAfterMs: 1_000,
  });
  transport.failOnce(`/items/${ITEM}`, limited).answer(`/items/${ITEM}`, { id: ITEM, title: 'Renamed', version: 4 });

  const answer = await engine.mutate<{ title: string }>('PATCH', `/items/${ITEM}`, { title: 'Renamed' }, { invalidates: ['/items'] });

  assert.equal(answer.title, 'Renamed');
  assert.deepEqual(waits, [1_000]);
  assert.equal(transport.calls.filter((c) => c.method === 'PATCH').length, 2);
  assert.equal(transport.pushes.length, 0, 'something was pushed');
  assert.equal((await storage.all(QUEUE)).length, 0, 'the write was queued');
  assert.equal(engine.queueState.count, 0);
});

test('a direct write waiting after the limiter\'s refusal at sign-out is neither sent again nor queued', { timeout: 2_000 }, async () => {
  let release = () => {};
  const held = new Promise<void>((resolve) => { release = resolve; });
  const { transport, engine } = await synced(undefined, undefined, { token: () => 'access-1', wait: () => held, random: () => 0 });
  const limited = new TransportError('problem', {
    status: 429, code: 'rate_limited', detailCode: 'access.rate_limit_exceeded', params: { level: 'credential' }, retryAfterMs: 1_000,
  });
  transport.failOnce(`/items/${ITEM}`, limited).answer(`/items/${ITEM}`, { id: ITEM, title: 'Renamed', version: 4 });

  const write = engine.mutate('PATCH', `/items/${ITEM}`, { title: 'Renamed' }, { invalidates: ['/items'] });
  await settle();
  void engine.reset();

  await assert.rejects(write, (error: TransportError) => error instanceof TransportError && error.kind === 'timeout');
  release();
  await settle();
  assert.equal(transport.calls.filter((c) => c.method === 'PATCH').length, 1, 'the write was sent again');
  assert.equal(transport.pushes.length, 0, 'the write was queued and pushed');
});

test('a direct write on its way at sign-out that then fails to reach the server is not queued for the next person', { timeout: 2_000 }, async () => {
  const session = { token: 'alice' };
  const { transport, engine } = await synced(undefined, undefined, { token: () => session.token });
  transport.hold(`/items/${ITEM}`).fail(`/items/${ITEM}`, new TransportError('offline'));

  const write = engine.mutate('PATCH', `/items/${ITEM}`, { title: 'alice wrote' });
  await settle();
  await engine.reset();
  session.token = 'bob';
  await engine.attach(new MemoryStorage(), { platform: 'web', displayName: 'bob' });
  transport.release(`/items/${ITEM}`);

  await assert.rejects(write, (error: TransportError) => error instanceof TransportError);
  await settle();
  assert.equal(JSON.stringify(transport.pushes).includes('alice wrote'), false, 'Alice\'s write was pushed under Bob');
});

test('a push on its way when the session ends sends no further batch under the next token', { timeout: 10_000 }, async () => {
  const session = { token: 'alice' };
  const { transport, engine } = await synced(undefined, undefined, { token: () => session.token });
  transport.down = true;
  for (let i = 0; i <= PUSH_BATCH; i += 1) await engine.mutate('PATCH', `/items/${ITEM}`, { title: `alice ${i}` });
  assert.equal(engine.queueState.count, PUSH_BATCH + 1, 'two batches queued');

  transport.down = false;
  let answer = () => {};
  transport.held = new Promise<void>((resolve) => { answer = resolve; });
  const pushing = engine.push();
  await settle();
  assert.equal(transport.pushes.length, 1, 'the first batch is on its way');

  // The queue is kept for the same account's next sign-in; the next person signs in meanwhile.
  assert.equal(await engine.release(), PUSH_BATCH + 1);
  session.token = 'bob';
  await engine.attach(new MemoryStorage(), { platform: 'web', displayName: 'bob' });
  answer();
  await pushing;
  await settle();
  assert.equal(transport.pushes.length, 1, 'a batch of the last session went out under the next token');
});

/** A memory store that holds its next read of the refused changes until `gate` settles. */
class GatedStorage extends MemoryStorage {
  gate: Promise<void> | undefined;
  onGate: (() => void) | undefined;
  override async all<T>(collection: string): Promise<readonly T[]> {
    const gate = collection === REJECTED ? this.gate : undefined;
    if (gate) {
      this.gate = undefined;
      this.onGate?.();
      await gate;
    }
    return super.all<T>(collection);
  }
}

test('a session ending while its push publishes that it is pushing leaves no push shown, then or for the next account', { timeout: 5_000 }, async () => {
  const session = { token: 'alice' };
  const storage = new GatedStorage();
  const { transport, engine } = await synced(storage, undefined, { token: () => session.token });
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'alice 1' });
  transport.down = false;
  const seen: boolean[] = [];
  engine.queue((state) => seen.push(state.pushing));

  let open = () => {};
  let released: Promise<number> | undefined;
  storage.gate = new Promise<void>((resolve) => { open = resolve; });
  storage.onGate = () => { released = engine.release(); };
  const pushing = engine.push();
  await settle();
  open();
  await pushing;
  assert.equal(await released, 1);
  assert.equal(engine.queueState.pushing, false, 'a push is shown after the session ended');
  assert.equal(seen.at(-1), false, 'the last state published shows a push');

  session.token = 'bob';
  await engine.attach(new MemoryStorage(), { platform: 'web', displayName: 'bob' });
  assert.equal(engine.queueState.pushing, false, 'the next account is shown the last one\'s push');
});

test('a push answer landing after the session ended holds no cursor in the kept store', { timeout: 5_000 }, async () => {
  const session = { token: 'alice' };
  const storage = new MemoryStorage();
  const { transport, engine } = await synced(storage, undefined, { token: () => session.token });
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'alice 1' });
  transport.down = false;
  let answer = () => {};
  transport.held = new Promise<void>((resolve) => { answer = resolve; });
  const pushing = engine.push();
  await settle();
  assert.equal(transport.pushes.length, 1, 'the push is on its way');

  assert.equal(await engine.release(), 1);
  answer();
  await pushing;
  await settle();
  // A cursor without the copy would make the same account's next sign-in pull only a delta.
  assert.equal(await storage.get('meta', 'position'), undefined, 'a cursor was held in the emptied store');
});

test('§9.5: a write while the transport is down is queued, shown pending, pushed on reconnect and overwritten by the server', async () => {
  const { transport, engine, storage } = await synced();
  transport.down = true;

  const seen: string[] = [];
  engine.queue((state) => seen.push(`${state.count}:${state.pushing}`));
  const prediction = await engine.mutate<{ title: string }>('PATCH', `/items/${ITEM}`, { title: 'Buy oat milk' }, { invalidates: ['/items'] });
  assert.equal(prediction.title, 'Buy oat milk', 'the write answers its prediction');

  const held = await item(storage);
  assert.equal(held?.document.title, 'Buy oat milk', 'the prediction is in the replica');
  assert.equal(held?.pending, true, 'and marked pending');
  assert.equal(engine.queueState.count, 1);
  assert.equal(engine.queueState.oldestAt, 1_700_000_000_000);
  const queued = await storage.all<{ mutation: SyncMutation }>(QUEUE);
  assert.equal(queued[0]?.mutation.kind, 'ITEM_PATCH');
  assert.match(String((queued[0]?.mutation.fields as Record<string, { hlc: string }>)?.title?.hlc), /^\d{13}:\d{5}:/);

  // The server comes back: the next turn of the loop pushes, and the answer wins.
  transport.down = false;
  const stop = engine.listen({ pathsFor, wait: async () => {} });
  await settle(20);
  stop();
  assert.equal(transport.pushes.length, 1);
  const pushed = transport.pushes[0] as { device_id: string; platform: string; display_name: string; mutations: SyncMutation[] };
  assert.equal(pushed.device_id, engine.device?.id, 'the frame carries the device');
  assert.equal(pushed.platform, 'web');
  assert.equal(pushed.display_name, 'test');
  const after = await item(storage);
  assert.equal(after?.document.title, 'from the server', 'server_state overwrote the prediction');
  assert.equal(after?.pending, undefined);
  assert.equal(engine.queueState.count, 0);
  assert.ok(seen.includes('1:false') && seen.includes('0:false'), `the queue's subscribers saw ${seen.join(' ')}`);
  assert.equal((await storage.get<{ cursor: string }>('meta', 'position'))?.cursor, 'c-after-push', 'the push\'s cursor advanced the store\'s');
});

test('a write made offline is sent when the network returns, though the stream last asked to be come back to in an hour', async () => {
  const { transport, engine, storage } = await synced();
  // The server closed the stream with its word on when to come back; the loop waits it out.
  transport.streamSessions({ events: [{ data: '', retryMs: 3_600_000 }] });
  const waits: number[] = [];
  const stop = engine.listen({ pathsFor, random: () => 0.5, wait: (ms) => {
    waits.push(ms);
    return new Promise<void>(() => {});
  } });
  await settle(20);
  assert.deepEqual(waits, [3_600_000], 'the loop waits the server\'s hour');

  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'Buy oat milk' }, { invalidates: ['/items'] });
  assert.equal(engine.queueState.count, 1);

  transport.down = false;
  const streams = transport.streams.length;
  engine.reconnect();
  await settle(20);
  stop();
  assert.equal(transport.pushes.length, 1, 'the waiting write was sent at once');
  assert.equal(engine.queueState.count, 0);
  assert.equal((await item(storage))?.document.title, 'from the server');
  assert.equal(transport.streams.length, streams + 1, 'and the stream was opened again at once');
});

test('the network returning sends the queue with no stream to reconnect', async () => {
  const { transport, engine } = await synced();
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'Buy oat milk' }, { invalidates: ['/items'] });
  transport.down = false;
  engine.reconnect();
  await settle(20);
  assert.equal(transport.pushes.length, 1);
  assert.equal(engine.queueState.count, 0);
});

test('§9.2: the same push sent twice - the transport drops the first answer - applies once', async () => {
  const { transport, engine, storage } = await synced();
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'once' });
  transport.down = false;
  transport.dropNextAnswer = true;

  await engine.push();
  assert.equal(transport.pushes.length, 1);
  assert.equal(engine.queueState.count, 1, 'the answer never arrived: the mutation stays queued');
  assert.equal((await storage.all<{ attempts: number }>(QUEUE))[0]?.attempts, 1, 'one attempt older');

  await engine.push();
  assert.equal(transport.pushes.length, 2);
  const [first, second] = transport.pushes as { mutations: SyncMutation[] }[];
  assert.equal(first?.mutations[0]?.op_id, second?.mutations[0]?.op_id, 'the same op_id both times');
  assert.equal(transport.applied.size, 1, 'the server applied it once');
  assert.equal(engine.queueState.count, 0);
});

test('§9.1: a created entry keeps the identity the client minted, and the queue survives a reload', async () => {
  const storage = new MemoryStorage();
  const { transport, engine } = await synced(storage);
  transport.down = true;
  const created = await engine.mutate<{ id: string; title: string; version: number }>('POST', '/items', { type: 'TASK', collection_id: COLLECTION, title: 'Made offline' });
  assert.ok(created.id[14] === '7', `a UUIDv7: ${created.id}`);
  assert.equal(created.version, 0);
  assert.equal((await storage.get<StoredRecord<unknown>>('items', created.id))?.pending, true);

  // A second write behind the first, and the tab reloads: a new engine over the same store.
  await engine.mutate('PUT', `/items/${created.id}/labels/${LABEL}`, undefined);
  const again = new PushingTransport();
  again.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  again.results = (mutation) => ({ op_id: mutation.op_id, result: 'APPLIED', entity_id: mutation.item_id, server_state: { id: mutation.item_id, title: 'Made offline', version: 1 } });
  const reloaded = new SyncEngine({ transport: again, clock: new FixedClock(1_700_000_001_000), mutationFor });
  await reloaded.attach(storage, { platform: 'web', displayName: 'test' });
  assert.equal(reloaded.queueState.count, 2, 'the queue was in the store');

  await reloaded.push();
  const pushed = again.pushes[0] as { mutations: SyncMutation[] };
  assert.deepEqual(pushed.mutations.map((m) => m.kind), ['ITEM_CREATE', 'SET_ADD'], 'two writes queued in order arrive in order');
  assert.equal(pushed.mutations[0]?.item_id, created.id, 'the identity is final');
  assert.equal(pushed.mutations[1]?.set, 'labels');
  assert.equal(reloaded.queueState.count, 0);
  assert.equal((await storage.get<StoredRecord<{ title: string }>>('items', created.id))?.document.title, 'Made offline');
});

test('§9.5: a REJECTED result is kept with its code and removed only by dismissal', async () => {
  const { transport, engine, storage } = await synced();
  transport.results = (mutation) => ({ op_id: mutation.op_id, result: 'REJECTED', entity_id: mutation.item_id, error: { code: 'forbidden', message_code: 'errors.forbidden' } });
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'not allowed' });
  transport.down = false;
  await engine.push();

  assert.equal(engine.queueState.count, 0, 'out of the queue');
  assert.equal(engine.queueState.rejected.length, 1, 'and kept');
  const rejected = engine.queueState.rejected[0];
  assert.equal(rejected?.code, 'forbidden');
  assert.equal(rejected?.messageCode, 'errors.forbidden');
  assert.deepEqual(rejected?.local, { title: 'not allowed' }, 'with what the person wrote');
  assert.equal((await item(storage))?.pending, undefined, 'the prediction is no longer pending');

  await engine.push();
  assert.equal(engine.queueState.rejected.length, 1, 'a push does not clear it');
  await engine.dismissRejected(rejected?.id ?? '');
  assert.equal(engine.queueState.rejected.length, 0);
  assert.equal((await storage.all(REJECTED)).length, 0);
});

test('user-experience.md §5.11: a refused change opened as a draft is sent again with what the person changed', async () => {
  const { transport, engine, storage } = await synced();
  transport.results = (mutation) => ({ op_id: mutation.op_id, result: 'REJECTED', entity_id: mutation.item_id, error: { code: 'invalid', message_code: 'items.title_too_long' } });
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'far too long' });
  transport.down = false;
  await engine.push();
  const refused = engine.queueState.rejected[0];
  assert.ok(refused?.mutation, 'the refusal keeps the mutation it was');

  transport.results = (mutation) => ({ op_id: mutation.op_id, result: 'APPLIED', entity_id: mutation.item_id });
  transport.down = true;
  assert.equal(await engine.resendRejected(refused?.id ?? '', { title: 'short' }), true);
  assert.equal(engine.queueState.rejected.length, 0, 'the refusal leaves the list once the new write is queued');
  assert.equal(engine.queueState.count, 1, 'the draft is queued as a new write');
  const [queued] = await storage.all<{ id: string; mutation: { fields?: Record<string, { value: unknown }> } }>('queue');
  assert.notEqual(queued?.id, refused?.id, 'under a new operation');
  assert.equal(queued?.mutation.fields?.title?.value, 'short');
  assert.equal((await item(storage))?.document.title, 'short', 'and predicted in the copy');

  assert.equal(await engine.resendRejected('no-such-refusal', {}), false);
});

test('user-experience.md §5.11: a refusal keeps what it says about each field and its values', async () => {
  const { transport, engine } = await synced();
  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'REJECTED', entity_id: mutation.item_id,
    error: {
      code: 'invalid', message_code: 'items.title_too_long', params: { max: '500' },
      field_errors: [{ path: '/title', code: 'items.title_too_long', params: { max: '500' } }],
    },
  });
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'far too long' });
  transport.down = false;
  await engine.push();
  const refused = engine.queueState.rejected[0];
  assert.deepEqual(refused?.params, { max: '500' });
  assert.deepEqual(refused?.fieldErrors, [{ path: '/title', code: 'items.title_too_long', params: { max: '500' } }]);
});

// Through the port, whichever store is beneath it: the shells' too (F7-04).
for (const [store, fresh] of STORES) {
  test(`§9.3, §7: a sync.gone is discarded, the copy goes, and the local text is offered back (${store})`, async () => {
    const { transport, engine, storage } = await synced(fresh());
    // The shape the server answers: the category as `code`, the message code beside it.
    transport.results = (mutation) => ({ op_id: mutation.op_id, result: 'REJECTED', entity_id: mutation.item_id, error: { code: 'gone', message_code: 'sync.gone' } });
    transport.down = true;
    await engine.mutate('PATCH', `/items/${ITEM}`, { notes: 'written to a purged entry' });
    transport.down = false;
    await engine.push();

    assert.equal(await item(storage), undefined, 'the copy of a purged entry goes');
    assert.equal(engine.queueState.rejected[0]?.code, 'gone');
    assert.equal(engine.queueState.rejected[0]?.messageCode, 'sync.gone');
    assert.deepEqual(engine.queueState.rejected[0]?.local, { notes: 'written to a purged entry' });
  });
}

test('a CONFLICT writes the server\'s state and keeps both values', async () => {
  const { transport, engine, storage } = await synced();
  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'CONFLICT', entity_id: mutation.item_id,
    server_state: { id: mutation.item_id, title: 'theirs', version: 5 },
    conflict: { field: 'title', mine: 'mine', theirs: 'theirs', preserved_comment_id: '0192f000-0000-7000-8000-0000000000f9' },
  });
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'mine' });
  transport.down = false;
  await engine.push();
  assert.equal((await item(storage))?.document.title, 'theirs');
  assert.equal(engine.queueState.conflicts.length, 1);
  assert.deepEqual(engine.queueState.conflicts[0]?.mine, 'mine');
  assert.equal(engine.queueState.conflicts[0]?.preservedCommentId, '0192f000-0000-7000-8000-0000000000f9');
  await engine.dismissConflict(engine.queueState.conflicts[0]?.id ?? '');
  assert.equal(engine.queueState.conflicts.length, 0);
});

test('a write behind a queued one is queued too, and pushed at once while the server answers', async () => {
  const { transport, engine } = await synced();
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'first' });
  transport.down = false;
  // The server answers again, but the queue is not empty: the next write joins the queue and
  // the push runs at once, in order.
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'second' });
  await settle();
  await engine.push();
  const kinds = (transport.pushes as { mutations: SyncMutation[] }[]).flatMap((p) => p.mutations.map((m) => (m.fields as Record<string, { value: string }>)?.title?.value));
  assert.deepEqual(kinds, ['first', 'second']);
  assert.equal(engine.queueState.count, 0);
});

test('a write the application cannot queue fails in front of the person, named as one that needs a connection', async () => {
  const { transport, engine } = await synced();
  transport.down = true;
  // Not the bare outage: the frame says changes are kept on the device, and this one is not.
  await assert.rejects(
    () => engine.mutate('POST', `/items/${ITEM}:archive`, undefined),
    (error: unknown) => error instanceof TransportError && error.kind === 'offline' && error.detailCode === 'sync.needs_connection',
  );
  assert.equal(engine.queueState.count, 0);
});

test('the HLC of a queued field never moves backwards under a clock that does', async () => {
  const clock = new FixedClock(1_700_000_000_000);
  const { transport, engine, storage } = await synced(new MemoryStorage(), clock);
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'a' });
  clock.advance(-60_000);
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'b' });
  const [first, second] = [...(await storage.all<{ seq: number; mutation: SyncMutation }>(QUEUE))].sort((x, y) => x.seq - y.seq);
  const hlc = (m?: { mutation: SyncMutation }) => String((m?.mutation.fields as Record<string, { hlc: string }>)?.title?.hlc);
  assert.ok(hlc(second) > hlc(first), `${hlc(second)} is not after ${hlc(first)}`);
});

test('sync.device_revoked on a push clears the store and forgets the device', async () => {
  const { transport, engine, storage } = await synced();
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'x' });
  transport.down = false;
  const before = engine.device?.id;
  transport.send = async () => { throw new TransportError('problem', { status: 403, code: 'forbidden', detailCode: 'sync.device_revoked' }); };
  await engine.push();
  assert.equal(await item(storage), undefined, 'the store is emptied');
  assert.equal(await storage.get('meta', 'device'), undefined, 'the device is forgotten');
  assert.equal(engine.device, undefined);
  const again = await engine.attach(storage, { platform: 'web', displayName: 'test' });
  assert.notEqual(again.id, before, 'a new device is minted');
});

test('forgetting another device refuses its next push, and that device starts over', async () => {
  // One fake server, two devices of one account: A and B, each with a store of its own.
  const forgotten = new Set<string>();
  class Server extends PushingTransport {
    override async send<T>(method: 'POST' | 'PATCH' | 'PUT' | 'DELETE', path: string, body: unknown, options: RequestOptions): Promise<Response<T>> {
      const match = /^\/sync\/devices\/([^/]+)$/.exec(path);
      if (method === 'DELETE' && match?.[1]) {
        forgotten.add(match[1]);
        return { status: 204, body: undefined as T };
      }
      if (path === '/sync:push' && forgotten.has((body as { device_id: string }).device_id)) {
        throw new TransportError('problem', { status: 403, code: 'forbidden', detailCode: 'sync.device_revoked' });
      }
      return super.send<T>(method, path, body, options);
    }
  }
  const server = new Server().snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }).streamSessions({ open: true });
  server.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  server.answer('/sync/devices', []);

  const a = new SyncEngine({ transport: server, clock: new FixedClock(), mutationFor });
  await a.attach(new MemoryStorage(), { platform: 'web', displayName: 'A' });
  const b = new SyncEngine({ transport: server, clock: new FixedClock(), mutationFor });
  const storageB = new MemoryStorage();
  const deviceB = await b.attach(storageB, { platform: 'web', displayName: 'B' });
  const stopB = b.listen({ pathsFor });
  await settle();
  stopB();

  // B makes a change while away; meanwhile A forgets B from its device list.
  server.down = true;
  await b.mutate('PATCH', `/items/${ITEM}`, { title: 'from B' });
  server.down = false;
  await a.mutate('DELETE', `/sync/devices/${deviceB.id}`, undefined, { invalidates: ['/sync/devices'] });
  assert.ok(forgotten.has(deviceB.id));

  // B's next push is refused: its store is emptied, the device forgotten, and a fresh attach
  // mints a new identity the server has never seen.
  await b.push();
  assert.equal(b.queueState.count, 0);
  assert.equal(b.queueState.rejected[0]?.code, 'sync.device_revoked', 'what B had not sent is kept as refused, not lost');
  assert.deepEqual(b.queueState.rejected[0]?.local, { title: 'from B' });
  assert.equal(await storageB.get('meta', 'device'), undefined);
  const again = await b.attach(storageB, { platform: 'web', displayName: 'B' });
  assert.notEqual(again.id, deviceB.id);
  assert.ok(!forgotten.has(again.id));
});

test('a write its caller stopped is neither queued nor taken for an outage', async () => {
  const { transport, engine } = await synced();
  const stop = new AbortController();
  stop.abort();
  transport.fail(`/items/${ITEM}:translate`, new TransportError('timeout'));

  await assert.rejects(
    engine.mutate('POST', `/items/${ITEM}:translate`, { target_locale: 'de' }, { signal: stop.signal, invalidates: [] }),
  );

  // The next write still goes straight to the server: nothing decided the server had gone.
  transport.answer(`/items/${ITEM}`, { id: ITEM, title: 'Renamed', version: 4 });
  const answer = await engine.mutate<{ title: string }>('PATCH', `/items/${ITEM}`, { title: 'Renamed' }, { invalidates: ['/items'] });
  assert.equal(answer.title, 'Renamed');
  assert.equal(engine.queueState.count, 0);
});

test('§4.4: a type changed offline is an ENTITY_PATCH under its key, predicted in the replica and replaced by the answer', async () => {
  const { transport, engine, storage } = await synced();
  transport.down = true;
  const prediction = await engine.mutate<{ name: string }>('PATCH', '/entry-types/bug', { name: 'Defect' }, { invalidates: ['/entry-types'] });
  assert.equal(prediction.name, 'Defect', 'the write answers its prediction');
  const held = await storage.get<StoredRecord<Record<string, unknown>>>('entry_types', ENTRY_TYPE);
  assert.equal(held?.document.name, 'Defect');
  assert.equal(held?.document.level, 'TASK', 'what the change does not name is kept');
  assert.equal(held?.pending, true);

  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'APPLIED', entity_id: ENTRY_TYPE,
    server_state: { id: ENTRY_TYPE, key: 'bug', name: 'Defect', level: 'TASK', version: 3 },
  });
  transport.down = false;
  await engine.push();
  const pushed = (transport.pushes[0] as { mutations: SyncMutation[] }).mutations[0];
  assert.equal(pushed?.kind, 'ENTITY_PATCH');
  assert.equal(pushed?.entity, 'entry_type');
  assert.equal(pushed?.entity_key, 'bug');
  assert.equal(pushed?.base_version, 2, 'the version the device read');
  assert.equal(pushed?.item_id, undefined, 'an entity mutation names no entry');
  assert.deepEqual(pushed?.payload, { name: 'Defect' });
  const after = await storage.get<StoredRecord<Record<string, unknown>>>('entry_types', ENTRY_TYPE);
  assert.equal(after?.version, 3);
  assert.equal(after?.pending, undefined);
});

test('§4.4: a type created offline is predicted under a minted identifier, which the server\'s replaces', async () => {
  const { transport, engine, storage } = await synced();
  transport.down = true;
  await engine.mutate('POST', '/entry-types', { key: 'risk', name: 'Risk', level: 'TASK' }, { invalidates: ['/entry-types'] });
  const predicted = (await storage.all<StoredRecord<Record<string, unknown>>>('entry_types')).find((row) => row.document.key === 'risk');
  assert.ok(predicted?.pending, 'the creation is shown pending');

  const SERVER = '0192f000-0000-7000-8000-0000000000f2';
  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'APPLIED', entity_id: SERVER,
    server_state: { id: SERVER, key: 'risk', name: 'Risk', level: 'TASK', version: 1 },
  });
  transport.down = false;
  await engine.push();
  const rows = (await storage.all<StoredRecord<Record<string, unknown>>>('entry_types')).filter((row) => row.document.key === 'risk');
  assert.deepEqual(rows.map((row) => row.id), [SERVER], 'one record, under the server\'s identifier');
});

// user-experience.md §5.11: time recorded offline shows in the copy as pending, is sent as a
// `time_record` mutation on reconnect, and the server's record takes the prediction's place.
test('a time record made offline is sent on reconnect under the server\'s identifier', async () => {
  const { transport, engine, storage } = await synced();
  transport.down = true;
  await engine.mutate('POST', '/time-records', { day: '2026-11-03', minutes: 45, work_type: 'development' }, { invalidates: ['/timesheets/2026-11-02'] });
  const predicted = await storage.all<StoredRecord<Record<string, unknown>>>('time_records');
  assert.equal(predicted.length, 1);
  assert.ok(predicted[0]?.pending, 'the record is shown pending');
  assert.equal(predicted[0]?.document.minutes, 45);
  assert.equal(transport.pushes.length, 0, 'nothing reached the server while it was away');

  const SERVER = '0192f000-0000-7000-8000-0000000000a9';
  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'APPLIED', entity_id: SERVER,
    server_state: { id: SERVER, day: '2026-11-03', minutes: 45, work_type: 'development', version: 1 },
  });
  transport.down = false;
  await engine.push();
  const sent = (transport.pushes[0] as { mutations: SyncMutation[] }).mutations[0];
  assert.equal(sent?.kind, 'ENTITY_UPSERT');
  assert.equal(sent?.entity, 'time_record');
  assert.equal((sent?.payload as Record<string, unknown>).minutes, 45);
  const rows = await storage.all<StoredRecord<Record<string, unknown>>>('time_records');
  assert.deepEqual(rows.map((row) => [row.id, Boolean(row.pending)]), [[SERVER, false]], 'one record, under the server\'s identifier');
});

test('§4.4: a type deleted offline goes from the replica and is pushed as an ENTITY_DELETE', async () => {
  const { transport, engine, storage } = await synced();
  transport.down = true;
  await engine.mutate('DELETE', '/entry-types/bug', undefined, { invalidates: ['/entry-types'] });
  const held = await storage.get<StoredRecord<Record<string, unknown>>>('entry_types', ENTRY_TYPE);
  assert.ok(!held || held.tombstone, 'the copy is gone');
  transport.results = (mutation) => ({ op_id: mutation.op_id, result: 'APPLIED' });
  transport.down = false;
  await engine.push();
  const pushed = (transport.pushes[0] as { mutations: SyncMutation[] }).mutations[0];
  assert.equal(pushed?.kind, 'ENTITY_DELETE');
  assert.equal(pushed?.entity_key, 'bug');
  assert.equal(engine.queueState.count, 0);
});

test('an entry deleted offline is queued once: a deletion predicts no document and is still queued', async () => {
  const { transport, engine } = await synced();
  transport.down = true;
  await engine.mutate('DELETE', `/items/${ITEM}`, undefined, { invalidates: ['/items'] });
  assert.equal(engine.queueState.count, 1, 'queued once, not queued and then queued again after a failed send');
});

test('§9.6: a refused credential keeps the queue, and the same account signing in again pushes it', async () => {
  const storage = new MemoryStorage();
  const { transport, engine } = await synced(storage);
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'Done in the field' });
  assert.equal(engine.queueState.count, 1);

  // The session ended while offline: the copy goes, what the person did stays.
  assert.equal(await engine.release(), 1, 'one change kept');
  assert.equal(engine.queueState.count, 0, 'nothing is shown for an account that is not signed in');
  assert.equal(await item(storage), undefined, 'the copy is gone');
  assert.equal((await storage.all(QUEUE)).length, 1, 'the queue is still in the account\'s store');
  const device = await storage.get<{ id: string }>('meta', 'device');
  assert.ok(device, 'and the device with it');

  // The same account signs in again: its store is attached, and the first turn pushes the queue.
  const again = new PushingTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-2' }).streamSessions({ open: true });
  again.answer('/sync:pull', { changes: [], cursor: 'c-2', has_more: false });
  const signedIn = new SyncEngine({ transport: again, clock: new FixedClock(1_700_000_100_000), mutationFor });
  await signedIn.attach(storage, { platform: 'web', displayName: 'test' });
  assert.equal(signedIn.queueState.count, 1, 'the kept change is waiting again');
  const stop = signedIn.listen({ pathsFor, wait: async () => {} });
  await settle(20);
  stop();
  assert.equal(again.applied.size, 1, 'the kept change was pushed');
  const pushed = again.pushes[0] as { device_id: string; mutations: SyncMutation[] };
  assert.equal(pushed.device_id, device.id, 'under the same device');
  assert.equal(pushed.mutations[0]?.kind, 'ITEM_PATCH');
  assert.equal(signedIn.queueState.count, 0);
});

test('§9.6: with nothing owed, an ended session deletes the store as sign-out does', async () => {
  const storage = new MemoryStorage();
  const { engine } = await synced(storage);
  assert.equal(await engine.release(), 0);
  assert.equal((await storage.collections()).length, 0, 'nothing is left behind');
});

test('an APPLIED SET_ADD that names a placed element holds it in place of the one pushed', async () => {
  const PLACED = '0192f000-0000-7000-8000-0000000000e9';
  const { transport, engine, storage } = await synced();
  transport.down = true;
  await engine.mutate('PUT', `/items/${ITEM}/attachments/${FILE}`, undefined);
  assert.deepEqual((await item(storage))?.sets?.attachments, [FILE], 'the prediction holds the element pushed');

  transport.down = false;
  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'APPLIED', entity_id: mutation.item_id, placed_element: PLACED,
    server_state: { id: mutation.item_id, title: 'Buy milk', version: 3 },
  });
  await engine.push();

  assert.deepEqual((await item(storage))?.sets?.attachments, [PLACED], 'the set holds the element the server put');
});

/**
 * The server's set for the placed-element tests: an addition of `FILE` puts `PLACED` (the
 * person's own copy), a removal of an element the set does not hold changes nothing and answers
 * `MERGED`, as `sync/Set.go` does. One answer per op_id, as the operation log keeps it.
 */
function placingServer(transport: PushingTransport, placed: string): Set<string> {
  const held = new Set<string>();
  const answers = new Map<string, SyncMutationResult>();
  transport.results = (mutation) => {
    const known = answers.get(String(mutation.op_id));
    if (known) return known;
    const element = String(mutation.element);
    const state = { id: mutation.item_id, title: 'Buy milk', version: 4 };
    let answer: SyncMutationResult;
    if (mutation.kind === 'SET_ADD') {
      const put = element === FILE ? placed : element;
      held.add(put);
      answer = { op_id: mutation.op_id, result: 'APPLIED', entity_id: mutation.item_id, server_state: state, ...(put !== element ? { placed_element: put } : {}) };
    } else if (held.delete(element)) {
      answer = { op_id: mutation.op_id, result: 'APPLIED', entity_id: mutation.item_id, server_state: state };
    } else {
      answer = { op_id: mutation.op_id, result: 'MERGED', entity_id: mutation.item_id, server_state: state };
    }
    answers.set(String(mutation.op_id), answer);
    return answer;
  };
  return held;
}

test('a removal queued after an addition the server placed differently removes what the server put', async () => {
  const PLACED = '0192f000-0000-7000-8000-0000000000e9';
  const { transport, engine, storage } = await synced();
  const server = placingServer(transport, PLACED);
  transport.down = true;
  await engine.mutate('PUT', `/items/${ITEM}/attachments/${FILE}`, undefined);
  await engine.mutate('DELETE', `/items/${ITEM}/attachments/${FILE}`, undefined);

  transport.down = false;
  await engine.push();

  assert.deepEqual([...server], [], 'the server still holds the element it put');
  assert.deepEqual((await item(storage))?.sets?.attachments ?? [], [], 'the device still holds an element');
  assert.equal((await storage.all(QUEUE)).length, 0);
});

for (const [name, open] of STORES) {
  test(`over ${name}, the rewritten removal is kept in the queue across a stop and pushed after it`, async () => {
    const PLACED = '0192f000-0000-7000-8000-0000000000e9';
    const storage = open();
    const { transport, engine } = await synced(storage);
    const server = placingServer(transport, PLACED);
    const answer = transport.results;
    transport.down = true;
    await engine.mutate('PUT', `/items/${ITEM}/attachments/${FILE}`, undefined);
    await engine.mutate('DELETE', `/items/${ITEM}/attachments/${FILE}`, undefined);

    // The connection goes once the addition is answered: the removal waits in the store.
    transport.down = false;
    transport.results = (mutation) => {
      const result = answer(mutation);
      if (mutation.kind === 'SET_ADD') transport.down = true;
      return result;
    };
    await engine.push();
    const waiting = await storage.all<{ mutation: SyncMutation }>(QUEUE);
    assert.deepEqual(waiting.map((each) => [each.mutation.kind, each.mutation.element]), [['SET_REMOVE', PLACED]]);
    assert.deepEqual((await item(storage))?.sets?.attachments ?? [], [], 'the prediction holds the element the server put');

    transport.results = answer;
    transport.down = false;
    await engine.push();
    assert.deepEqual([...server], []);
    assert.deepEqual((await item(storage))?.sets?.attachments ?? [], []);
  });

  test(`over ${name}, a crash between the rewrite and the answered addition's removal leaves no copy`, async () => {
    const PLACED = '0192f000-0000-7000-8000-0000000000e9';
    const storage = new CrashingStorage(open());
    const { transport, engine } = await synced(storage);
    const server = placingServer(transport, PLACED);
    transport.down = true;
    await engine.mutate('PUT', `/items/${ITEM}/attachments/${FILE}`, undefined);
    await engine.mutate('DELETE', `/items/${ITEM}/attachments/${FILE}`, undefined);

    // The store has no transaction: the second write to the queue while the answer is settled fails.
    transport.down = false;
    storage.crashAtQueueWrite = 2;
    await assert.rejects(engine.push());
    await engine.push();

    assert.deepEqual([...server], [], 'the server still holds the element it put');
    assert.deepEqual((await item(storage))?.sets?.attachments ?? [], []);
    assert.equal((await storage.all(QUEUE)).length, 0);
  });
}

test('a placed element rewrites only its own entry\'s queue, and what follows the cut keeps its order', async () => {
  const PLACED = '0192f000-0000-7000-8000-0000000000e9';
  const OTHER = '0192f000-0000-7000-8000-000000000002';
  const { transport, engine } = await synced();
  placingServer(transport, PLACED);
  transport.down = true;
  await engine.mutate('PUT', `/items/${ITEM}/attachments/${FILE}`, undefined);
  await engine.mutate('PUT', `/items/${OTHER}/attachments/${FILE}`, undefined);
  await engine.mutate('DELETE', `/items/${ITEM}/attachments/${FILE}`, undefined);

  transport.down = false;
  await engine.push();

  const sent = (transport.pushes as { mutations: SyncMutation[] }[])
    .map((push) => push.mutations.map((each) => [each.kind, each.item_id, each.element]));
  assert.deepEqual(sent, [
    [['SET_ADD', ITEM, FILE]],
    [['SET_ADD', OTHER, FILE], ['SET_REMOVE', ITEM, PLACED]],
  ]);
  assert.equal(engine.queueState.count, 0);
});

/** A store that fails the n-th write to the queue once it is armed, as a crash would end it. */
class CrashingStorage implements Storage {
  crashAtQueueWrite = 0;
  readonly #inner: Storage;

  constructor(inner: Storage) {
    this.#inner = inner;
  }

  #write(collection: string): void {
    if (collection !== QUEUE || this.crashAtQueueWrite === 0) return;
    this.crashAtQueueWrite -= 1;
    if (this.crashAtQueueWrite === 0) throw new Error('the store went away');
  }

  get<T>(collection: string, id: string) { return this.#inner.get<T>(collection, id); }
  all<T>(collection: string) { return this.#inner.all<T>(collection); }
  collections() { return this.#inner.collections(); }
  clear() { return this.#inner.clear(); }
  async put<T>(collection: string, id: string, value: T) {
    this.#write(collection);
    await this.#inner.put(collection, id, value);
  }
  async delete(collection: string, id: string) {
    this.#write(collection);
    await this.#inner.delete(collection, id);
  }
  async deleteIf<T>(collection: string, id: string, same: (held: T) => boolean) {
    this.#write(collection);
    return this.#inner.deleteIf(collection, id, same);
  }
}

test('an addition whose answer was lost is answered again with its placed element, and the removal after it follows', async () => {
  const PLACED = '0192f000-0000-7000-8000-0000000000e9';
  const { transport, engine, storage } = await synced();
  const server = placingServer(transport, PLACED);
  transport.down = true;
  await engine.mutate('PUT', `/items/${ITEM}/attachments/${FILE}`, undefined);
  await engine.mutate('DELETE', `/items/${ITEM}/attachments/${FILE}`, undefined);

  transport.down = false;
  transport.dropNextAnswer = true;
  await engine.push();
  await engine.push();

  assert.deepEqual([...server], []);
  assert.deepEqual((await item(storage))?.sets?.attachments ?? [], []);
  assert.equal((await storage.all(QUEUE)).length, 0);
});

test('a label toggled offline goes out in one push: only an attachment can be placed differently', async () => {
  const { transport, engine } = await synced();
  transport.down = true;
  for (let i = 0; i < 5; i += 1) {
    await engine.mutate(i % 2 === 0 ? 'PUT' : 'DELETE', `/items/${ITEM}/labels/${LABEL}`, undefined);
  }
  transport.down = false;
  await engine.push();

  assert.equal(transport.pushes.length, 1, 'one push');
  assert.equal(engine.queueState.count, 0);
});

test('an APPLIED SET_ADD without a placed element keeps the element pushed', async () => {
  const { transport, engine, storage } = await synced();
  transport.down = true;
  await engine.mutate('PUT', `/items/${ITEM}/attachments/${FILE}`, undefined);
  transport.down = false;
  await engine.push();

  assert.deepEqual((await item(storage))?.sets?.attachments, [FILE]);
});

const PAGE = '0192f000-0000-7000-8000-0000000000a1';
const PARENT = '0192f000-0000-7000-8000-0000000000a2';

/** A page the copy holds at the top of its hub, filed under the collection the workspace has. */
async function withPage(storage: Storage): Promise<void> {
  await storage.put('pages', PAGE, {
    id: PAGE, document: { id: PAGE, title: 'Release notes', parent_id: null, position: 'a1', version: 2 }, version: 2, seenAt: 0, containerId: COLLECTION,
  });
}

const page = (storage: Storage) => storage.get<StoredRecord<Record<string, unknown>>>('pages', PAGE);

test('UC-WRK-38 check 8: a page moved offline is a PAGE_MOVE of its place, predicted pending and replaced by the answer', async () => {
  const { transport, engine, storage } = await synced();
  await withPage(storage);
  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'APPLIED', entity_id: mutation.entity_id,
    server_state: { id: PAGE, title: 'Release notes', parent_id: PARENT, position: 'a3', version: 3 },
  });
  transport.down = true;
  const prediction = await engine.mutate<{ parent_id: string }>('POST', `/pages/${PAGE}:move`, { parent_id: PARENT }, { invalidates: ['/pages'] });

  assert.equal(prediction.parent_id, PARENT, 'the write answers its prediction');
  const held = await page(storage);
  assert.equal(held?.document.parent_id, PARENT);
  assert.equal(held?.document.position, 'a5');
  assert.equal(held?.document.title, 'Release notes', 'the rest of the page stays');
  assert.equal(held?.pending, true);
  const [queued] = await storage.all<{ kind: string; entityId?: string; mutation: SyncMutation }>(QUEUE);
  assert.equal(queued?.kind, 'PAGE_MOVE');
  assert.equal(queued?.mutation.entity_id, PAGE);
  assert.equal(queued?.mutation.item_id, undefined, 'a page is no entry');
  assert.deepEqual(queued?.mutation.payload, { parent_id: PARENT }, 'the online body, not the prediction');
  assert.match(String(queued?.mutation.hlc), /^\d{13}:\d{5}:/);

  transport.down = false;
  await engine.push();
  const after = await page(storage);
  assert.equal(after?.document.position, 'a3', 'the server\'s place over the prediction');
  assert.equal(after?.pending, undefined);
  assert.equal(engine.queueState.count, 0);
});

test('UC-WRK-38 check 8: a refused move takes the place the server answers back into the copy', async () => {
  const { transport, engine, storage } = await synced();
  await withPage(storage);
  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'REJECTED', entity_id: mutation.entity_id,
    error: { code: 'validation_failed', message_code: 'pages.parent_cycle' },
    server_state: { id: PAGE, title: 'Release notes', parent_id: null, position: 'a1', version: 2 },
  });
  transport.down = true;
  await engine.mutate('POST', `/pages/${PAGE}:move`, { parent_id: PARENT });
  transport.down = false;
  await engine.push();

  const held = await page(storage);
  assert.equal(held?.document.parent_id, null, 'the row is back where the server keeps it');
  assert.equal(held?.pending, undefined);
  assert.equal(engine.queueState.rejected[0]?.messageCode, 'pages.parent_cycle');
  assert.equal(engine.queueState.rejected[0]?.kind, 'PAGE_MOVE');
});

test('brief item 7.5: an older server answers sync.kind_unknown without a state; the copy reads the place the server keeps again', async () => {
  const { transport, engine, storage } = await synced();
  await withPage(storage);
  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'REJECTED', entity_id: mutation.entity_id,
    error: { code: 'validation_failed', message_code: 'sync.kind_unknown' },
  });
  transport.down = true;
  await engine.mutate('POST', `/pages/${PAGE}:move`, { parent_id: PARENT });
  transport.down = false;
  await engine.push();

  assert.equal((await page(storage))?.pending, undefined, 'no longer shown as waiting');
  assert.equal(engine.queueState.count, 0);
  assert.equal(engine.queueState.rejected[0]?.messageCode, 'sync.kind_unknown');
  assert.deepEqual(Object.values(await engine.resynchronisations()), ['pending'], 'the server never moved it: the copy is read again');

  transport.snapshotSessions({
    records: [...WORKSPACE, {
      op: 'UPSERT', entity: 'page', entity_id: PAGE, container_id: COLLECTION,
      payload: { id: PAGE, title: 'Release notes', parent_id: null, position: 'a1', version: 2 },
    } as ChangeRecord],
    cursor: 'c-2',
  });
  const stop = engine.listen({ pathsFor });
  await settle();
  stop();
  assert.equal((await page(storage))?.document.parent_id, null, 'the row is back where the server keeps it');
});

test('a move refused as an unknown kind after the session ended asks the next session for nothing', async () => {
  const { transport, engine, storage } = await synced();
  await withPage(storage);
  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'REJECTED', entity_id: mutation.entity_id,
    error: { code: 'validation_failed', message_code: 'sync.kind_unknown' },
  });
  transport.down = true;
  await engine.mutate('POST', `/pages/${PAGE}:move`, { parent_id: PARENT });
  transport.down = false;
  let answer = () => {};
  transport.held = new Promise<void>((resolve) => { answer = resolve; });
  const pushed = engine.push();
  await settle();
  await engine.release();
  await engine.attach(new MemoryStorage(), { platform: 'web', displayName: 'test' });
  answer();
  await pushed;
  assert.deepEqual(await engine.resynchronisations(), {}, 'the next session\'s copy is not read again for the last one\'s move');
});

test('two moves refused as an unknown kind in two pushes ask under one reason, asked again once taken', async () => {
  const { transport, engine, storage } = await synced();
  await withPage(storage);
  transport.results = (mutation) => ({
    op_id: mutation.op_id, result: 'REJECTED', entity_id: mutation.entity_id,
    error: { code: 'validation_failed', message_code: 'sync.kind_unknown' },
  });
  transport.down = true;
  await engine.mutate('POST', `/pages/${PAGE}:move`, { parent_id: PARENT });
  transport.down = false;
  await engine.push();
  transport.snapshotSessions({ records: [...WORKSPACE], cursor: 'c-2' });
  const stop = engine.listen({ pathsFor });
  await settle();
  stop();
  assert.deepEqual(Object.values(await engine.resynchronisations()), ['done']);

  transport.down = true;
  await engine.mutate('POST', `/pages/${PAGE}:move`, { parent_id: null });
  transport.down = false;
  await engine.push();
  assert.deepEqual(Object.values(await engine.resynchronisations()), ['pending'], 'one reason, asked again');
});

/**
 * An entry's read on a store that answers it offline, the transport refusing reads while down, and
 * what the screen was shown, in order, as `source:title`.
 */
async function pushedWhileRead() {
  const { transport, engine } = await synced(new MemoryStorage(), new FixedClock(1_700_000_000_000), {
    storeFor: async (request, storage) => (await storage.get<{ document: unknown }>('items', request.path.split('/').at(-1) as string))?.document,
  });
  const get = transport.get.bind(transport);
  (transport as { get: typeof transport.get }).get = async (path, options) => {
    if (transport.down) throw new TransportError('offline');
    return get(path, options);
  };
  const shown: string[] = [];
  engine.subscribe<{ title: string }>({ path: `/items/${ITEM}` }, (state) => {
    if (state.status === 'ready') shown.push(`${state.source}:${state.data.title}`);
  });
  await settle();
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'Offline edit' }, { invalidates: [`/items/${ITEM}`] });
  await settle();
  transport.down = false;
  let release!: () => void;
  transport.held = new Promise<void>((resolve) => { release = resolve; });
  const pushing = engine.push();
  await settle();
  // A stream record or a screen opening asks the entry while the push is on its way.
  await engine.refresh({ path: `/items/${ITEM}` });
  await settle();
  const since = shown.length;
  return { transport, pushing, release, shown, since };
}

test('a read answered while a queued push is on its way is held until the push lands', async () => {
  const { transport, pushing, release, shown, since } = await pushedWhileRead();
  transport.answer(`/items/${ITEM}`, { id: ITEM, title: 'Offline edit', version: 4 });
  release();
  await pushing;
  await settle();
  assert.ok(shown.slice(0, since).some((each) => each.endsWith(':Offline edit')), 'the prediction was never shown');
  assert.deepEqual(shown.slice(shown.findIndex((each) => each.endsWith(':Offline edit'))).filter((each) => each.endsWith(':Buy milk')), [], 'the older value was shown over the person\'s edit while it was pushed');
  assert.equal(shown.at(-1), 'server:Offline edit');
});

test('a read held behind a push that does not reach the server leaves the prediction shown', async () => {
  const { transport, pushing, release, shown } = await pushedWhileRead();
  transport.dropNextAnswer = true;
  release();
  await pushing;
  await settle();
  assert.deepEqual(shown.slice(shown.findIndex((each) => each.endsWith(':Offline edit'))).filter((each) => each.endsWith(':Buy milk')), [], 'the older value was shown over the queued edit');
  assert.ok(shown.at(-1)?.endsWith(':Offline edit'));
});

test('a first read answered behind a push that does not reach the server is shown once the push ends', async () => {
  const { transport, engine } = await synced();
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'Offline edit' }, { invalidates: [`/items/${ITEM}`] });
  transport.down = false;
  let release!: () => void;
  transport.held = new Promise<void>((resolve) => { release = resolve; });
  const pushing = engine.push();
  await settle();
  const seen: string[] = [];
  engine.subscribe<{ title: string }>({ path: `/items/${ITEM}` }, (state) => { seen.push(state.status === 'ready' ? state.data.title : state.status); });
  await settle(20);
  assert.equal(seen.at(-1), 'loading', 'an answer from before the push was shown');

  transport.dropNextAnswer = true;
  release();
  await pushing;
  await settle(20);
  assert.equal(seen.at(-1), 'Buy milk', 'the screen was left at loading');
});

test('a first read awaited behind a push that is not answered is answered once the push ends', async () => {
  const { transport, engine } = await synced();
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'Offline edit' }, { invalidates: [`/items/${ITEM}`] });
  transport.down = false;
  let release!: () => void;
  transport.held = new Promise<void>((resolve) => { release = resolve; });
  const pushing = engine.push();
  await settle();
  let answered: string | undefined;
  void engine.refresh<{ title: string }>({ path: `/items/${ITEM}` }).then((state) => {
    answered = state.status === 'ready' ? state.data.title : state.status;
  });
  await settle(20);
  assert.equal(answered, undefined, 'the caller was answered before the push ended');

  transport.dropNextAnswer = true;
  release();
  await pushing;
  await settle(20);
  assert.equal(answered, 'Buy milk', 'the caller was left waiting');
});

test('a queue listener that throws fails no write that was queued, and reaches onListenerError', async () => {
  const thrown: unknown[] = [];
  const { transport, engine } = await synced(new MemoryStorage(), new FixedClock(1_700_000_000_000), { onListenerError: (error) => thrown.push(error) });
  const broken = new Error('a status line failed');
  engine.queue(() => {
    throw broken;
  });
  transport.down = true;
  const prediction = await engine.mutate<{ title: string }>('PATCH', `/items/${ITEM}`, { title: 'Offline edit' }, { invalidates: [`/items/${ITEM}`] });
  assert.equal(prediction.title, 'Offline edit');
  assert.equal(engine.queueState.count, 1);
  assert.ok(thrown.length >= 2 && thrown.every((each) => each === broken), 'the throws did not reach onListenerError');
});

/** A store the test tells to fail: `put` in the queue as a full one does, `delete` as a broken one. */
class FailingStorage extends MemoryStorage {
  failing: 'put' | 'delete' | undefined;
  override async put<T>(collection: string, id: string, value: T): Promise<void> {
    if (this.failing === 'put' && collection === QUEUE) throw new DOMException('full', 'QuotaExceededError');
    return super.put(collection, id, value);
  }
  override async delete(collection: string, id: string): Promise<void> {
    if (this.failing === 'delete') throw new Error('the store failed');
    return super.delete(collection, id);
  }
}

test('a first read held behind a write the full store would not queue is shown', async () => {
  const storage = new FailingStorage();
  const { transport, engine } = await synced(storage);
  let fail!: (cause: Error) => void;
  const send = transport.send.bind(transport);
  (transport as { send: typeof transport.send }).send = (method, path, body, options) =>
    method === 'PATCH' ? new Promise((_, reject) => { fail = reject; }) : send(method, path, body, options);
  const writing = assert.rejects(engine.mutate('PATCH', `/items/${ITEM}`, { title: 'Edit' }, { invalidates: [`/items/${ITEM}$`] }), /full/u);
  await settle();
  const seen: string[] = [];
  engine.subscribe<{ title: string }>({ path: `/items/${ITEM}` }, (state) => { seen.push(state.status === 'ready' ? state.data.title : state.status); });
  await settle(20);
  assert.equal(seen.at(-1), 'loading');

  storage.failing = 'put';
  fail(new TransportError('timeout'));
  await writing;
  await settle(20);
  assert.equal(seen.at(-1), 'Buy milk', 'the screen was left at loading');
});

test('a first read held behind a push whose answer the store would not take is read again', async () => {
  const storage = new FailingStorage();
  const { transport, engine } = await synced(storage);
  transport.down = true;
  await engine.mutate('PATCH', `/items/${ITEM}`, { title: 'Offline edit' }, { invalidates: [`/items/${ITEM}$`] });
  transport.down = false;
  let release!: () => void;
  transport.held = new Promise<void>((resolve) => { release = resolve; });
  const pushing = assert.rejects(engine.push(), /the store failed/u);
  await settle();
  const seen: string[] = [];
  engine.subscribe<{ title: string }>({ path: `/items/${ITEM}` }, (state) => { seen.push(state.status === 'ready' ? state.data.title : state.status); });
  await settle(20);
  assert.equal(seen.at(-1), 'loading');

  storage.failing = 'delete';
  transport.answer(`/items/${ITEM}`, { id: ITEM, title: 'Offline edit', version: 4 });
  release();
  await pushing;
  await settle(20);
  assert.equal(seen.at(-1), 'Offline edit', 'the screen was left at loading');
});
