// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The replica and the initial synchronisation, headless: a scripted Transport, a memory
// store, and a clock that does not move. What is asserted is what the store holds afterwards,
// because that is what a screen reads while offline - and the points of offline-sync.md §9 the
// engine owes as named tests: 3 (revocation empties the subtree), 4 (a cursor too old resyncs),
// 6 (sign-out deletes the store; the browser has no encryption, and says so), 7 (a field the
// engine has never seen is kept unchanged).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { SyncEngine } from '../src/SyncEngine.ts';
import { TransportError } from '../src/errors.ts';
import { MemoryStorage } from '../src/storage/MemoryStorage.ts';
import { SqliteStorage, copyNameFor } from '../src/storage/SqliteStorage.ts';
import { collectionOf, LIVE_UNSENT, META, Replica } from '../src/replica.ts';
import { CONFLICTS, FILES, QUEUE, REJECTED } from '../src/queue.ts';
import type { ChangeRecord, StoredRecord } from '../src/schema.ts';
import type { Storage, StreamEvent } from '../src/ports.ts';
import { FakeTransport, FixedClock } from './fakes.ts';
import { FakeShell } from './fakeShell.ts';

const HUB = '0192f000-0000-7000-8000-0000000000a1';
const COLLECTION = '0192f000-0000-7000-8000-0000000000c1';
const OTHER_COLLECTION = '0192f000-0000-7000-8000-0000000000c2';
const ITEM = '0192f000-0000-7000-8000-000000000001';
const OTHER_ITEM = '0192f000-0000-7000-8000-000000000002';
const LABEL = '0192f000-0000-7000-8000-0000000000e1';
const COMMENT = '0192f000-0000-7000-8000-0000000000f1';

/** A whole object, as the initial synchronisation and a creation carry one. */
const whole = (entity: string, id: string, payload: Record<string, unknown>, container?: string): ChangeRecord =>
  ({ op: 'UPSERT', entity, entity_id: id, container_id: container ?? null, payload: { id, ...payload } }) as ChangeRecord;

/** The workspace the fakes hand out: a hub, two collections, two entries, a label, a comment. */
const WORKSPACE: readonly ChangeRecord[] = [
  whole('container', HUB, { type: 'HUB', name: 'Engines', parent_id: null, version: 1 }),
  whole('container', COLLECTION, { type: 'COLLECTION', name: 'Inbox', parent_id: HUB, version: 1 }, HUB),
  whole('container', OTHER_COLLECTION, { type: 'COLLECTION', name: 'Elsewhere', parent_id: null, version: 1 }),
  whole('label', LABEL, { name: 'urgent', collection_id: COLLECTION }, COLLECTION),
  whole('item', ITEM, { title: 'Buy milk', collection_id: COLLECTION, version: 3, a_field_of_2029: { nested: true } }, COLLECTION),
  whole('item', OTHER_ITEM, { title: 'Elsewhere', collection_id: OTHER_COLLECTION, version: 1 }, OTHER_COLLECTION),
  { op: 'UPSERT', entity: 'item', entity_id: ITEM, container_id: COLLECTION, payload: { set: 'labels', element_id: LABEL, op: 'add' } } as ChangeRecord,
  whole('comment', COMMENT, { item_id: ITEM, body: 'soon' }, COLLECTION),
];

const pathsFor = (record: ChangeRecord) => (record.entity === 'item' ? [`/items/${record.entity_id}`] : []);

function frame(id: string, record: ChangeRecord): StreamEvent {
  return { id, event: record.entity, data: JSON.stringify(record) };
}

async function settle(turns = 12): Promise<void> {
  for (let i = 0; i < turns; i += 1) await new Promise((resolve) => setTimeout(resolve, 0));
}

/** The stores an engine runs over: the memory store, and the shells' SQLite over a fake shell. */
const STORES: readonly (readonly [string, () => Storage])[] = [
  ['memory', () => new MemoryStorage()],
  ['the shells\' SQLite', () => new SqliteStorage(copyNameFor('https://hubtask.example', 'account-1'), new FakeShell().call)],
];

/** An engine with a store attached and a device minted, over the fakes. */
async function attached(transport: FakeTransport, storage: Storage = new MemoryStorage()) {
  const clock = new FixedClock();
  const engine = new SyncEngine({ transport, clock });
  const device = await engine.attach(storage, { platform: 'web', displayName: 'Firefox on Linux' });
  return { engine, storage, device, clock };
}

const held = (storage: Storage, entity: string, id: string) =>
  storage.get<StoredRecord<Record<string, unknown>>>(collectionOf(entity), id);

test('a fresh sign-in takes the snapshot and holds every record of it; the cursor is the store\'s', async () => {
  const transport = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-100' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-100', has_more: false, tombstone_window_days: 90, server_time: '2026-09-17T10:00:00Z' });
  const { engine, storage, device } = await attached(transport);

  const stop = engine.listen({ pathsFor });
  await settle();
  stop();

  assert.equal(transport.snapshots.length, 1, 'one snapshot');
  assert.deepEqual(transport.snapshots[0]?.body, { device_id: device.id, platform: 'web', display_name: 'Firefox on Linux' });
  assert.ok(/^[0-9a-f-]{36}$/.test(device.id) && device.id[14] === '7', 'the device is a UUIDv7');

  const item = await held(storage, 'item', ITEM);
  assert.equal(item?.document.title, 'Buy milk');
  assert.equal(item?.version, 3);
  assert.deepEqual(item?.sets, { labels: [LABEL] }, 'the set element landed beside the entry');
  assert.equal((await held(storage, 'container', HUB))?.document.name, 'Engines');
  assert.equal((await held(storage, 'comment', COMMENT))?.document.body, 'soon');
  assert.equal((await storage.get<{ cursor: string; tombstoneWindowDays: number }>(META, 'position'))?.cursor, 'c-100');
  assert.equal((await storage.get<{ tombstoneWindowDays: number }>(META, 'position'))?.tombstoneWindowDays, 90, 'the window the pull named is kept beside the cursor');
  assert.equal(transport.streams[0]?.lastEventId, 'c-100', 'the stream resumed from the snapshot\'s cursor');
});

test('§9.7: a field the engine has never seen is stored and read back unchanged', async () => {
  const transport = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  const { engine, storage } = await attached(transport);
  const stop = engine.listen({ pathsFor });
  await settle();
  stop();
  assert.deepEqual((await held(storage, 'item', ITEM))?.document.a_field_of_2029, { nested: true });
  // And an entity this build has never heard of is held under its own name, whole.
  const transport2 = new FakeTransport()
    .snapshotSessions({ records: [whole('something_newer', OTHER_ITEM, { shape: [1, 2, 3] })], cursor: 'c-2' })
    .streamSessions({ open: true });
  transport2.answer('/sync:pull', { changes: [], cursor: 'c-2', has_more: false });
  const second = await attached(transport2);
  const stop2 = second.engine.listen({ pathsFor });
  await settle();
  stop2();
  assert.deepEqual((await second.storage.get<StoredRecord<unknown>>('something_newer', OTHER_ITEM))?.document, { id: OTHER_ITEM, shape: [1, 2, 3] });
});

test('a container\'s structure arrives with its record and a later one replaces it whole', async () => {
  const structure = (celebration: string, locks: Record<string, unknown>) => ({
    preset: 'LIST', settings: { celebration }, sources: { celebration: 'HUB' }, locks,
  });
  const transport = new FakeTransport()
    .snapshotSessions({
      records: [whole('container', COLLECTION, {
        type: 'COLLECTION', name: 'Inbox', parent_id: HUB, version: 1,
        structure: structure('SUBTLE', { views: { origin: 'WORKSPACE', locked_by: null } }),
      }, HUB)],
      cursor: 'c-1',
    })
    .streamSessions({ open: true })
    .answerEach('/sync:pull', [{
      changes: [{
        op: 'UPSERT', entity: 'container', entity_id: COLLECTION, container_id: COLLECTION,
        payload: { structure: structure('ALL', {}) },
      }],
      cursor: 'c-2', has_more: false,
    }]);
  const { engine, storage } = await attached(transport);
  const stop = engine.listen({ pathsFor });
  await settle();
  stop();
  const held = await storage.get<StoredRecord<Record<string, unknown>>>(collectionOf('container'), COLLECTION);
  // Transcribed, not merged: the server resolved the structure, and the lock it no longer answers
  // is gone from the copy too.
  assert.deepEqual(held?.document.structure, structure('ALL', {}));
  assert.equal(held?.document.name, 'Inbox', 'the rest of the container stays');
});

test('a second start takes the delta from the held cursor and no snapshot', async () => {
  const storage = new MemoryStorage();
  const first = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-100' }).streamSessions({ open: true });
  first.answer('/sync:pull', { changes: [], cursor: 'c-100', has_more: false });
  const a = await attached(first, storage);
  const stopA = a.engine.listen({ pathsFor });
  await settle();
  stopA();

  // The tab reloads: a new engine over the same store.
  const second = new FakeTransport().streamSessions({ open: true }).answerEach('/sync:pull', [
    { changes: [{ op: 'UPSERT', entity: 'item', entity_id: ITEM, container_id: COLLECTION, payload: { title: 'Buy oat milk' } }], cursor: 'c-101', has_more: true },
    { changes: [{ op: 'DELETE', entity: 'item', entity_id: OTHER_ITEM, container_id: OTHER_COLLECTION }], cursor: 'c-102', has_more: false },
  ]);
  const b = await attached(second, storage);
  assert.equal(b.device.id, a.device.id, 'the device survives a reload');
  const stopB = b.engine.listen({ pathsFor });
  await settle();
  stopB();

  assert.equal(second.snapshots.length, 0, 'no snapshot on a second start');
  const pulls = second.calls.filter((c) => c.path === '/sync:pull');
  assert.equal(pulls.length, 2, 'the delta was walked until has_more was false');
  assert.equal((pulls[0]?.body as { cursor: string }).cursor, 'c-100');
  assert.equal((pulls[1]?.body as { cursor: string }).cursor, 'c-101');
  const item = await held(storage, 'item', ITEM);
  assert.equal(item?.document.title, 'Buy oat milk', 'a field record updated that field');
  assert.deepEqual(item?.sets, { labels: [LABEL] }, 'and left the sets alone');
  assert.equal(item?.document.collection_id, COLLECTION, 'and the rest of the document');
  assert.equal(await held(storage, 'item', OTHER_ITEM), undefined, 'a DELETE removed the entry');
  assert.equal(second.streams[0]?.lastEventId, 'c-102', 'the stream resumes from where the delta ended');
});

test('a snapshot ending twice without its cursor is followed by the page walk', async () => {
  const transport = new FakeTransport()
    .snapshotSessions({ records: WORKSPACE.slice(0, 2) }, { records: WORKSPACE.slice(0, 3) })
    .streamSessions({ open: true })
    .answerEach('/sync:pull', [
      { changes: WORKSPACE.slice(0, 4), cursor: 'walk-1', has_more: true },
      { changes: WORKSPACE.slice(4), cursor: 'c-200', has_more: false },
      { changes: [], cursor: 'c-200', has_more: false },
    ]);
  const { engine, storage } = await attached(transport);
  const stop = engine.listen({ pathsFor });
  await settle(20);
  stop();

  assert.equal(transport.snapshots.length, 2, 'two attempts, then the pages');
  const pulls = transport.calls.filter((c) => c.path === '/sync:pull').map((c) => (c.body as { cursor: unknown }).cursor);
  assert.deepEqual(pulls.slice(0, 2), [null, 'walk-1'], 'the walk starts from nothing and continues page by page');
  assert.equal((await held(storage, 'item', ITEM))?.document.title, 'Buy milk');
  assert.equal((await storage.get<{ cursor: string }>(META, 'position'))?.cursor, 'c-200', 'the last page\'s cursor');
});

/** The stores again, each opened twice over one device: an app closed and started again. */
const REOPENED: readonly (readonly [string, () => () => Storage])[] = [
  ['memory', () => {
    const storage = new MemoryStorage();
    return () => storage;
  }],
  ['the shells\' SQLite', () => {
    const shell = new FakeShell();
    return () => new SqliteStorage(copyNameFor('https://hubtask.example', 'account-1'), shell.call);
  }],
];

for (const [store, device] of REOPENED) {
  test(`UC-SYN-01/1, SY-B: a first synchronisation cut short resumes after the last page it held (${store})`, async () => {
    const open = device();
    const phone = { platform: 'android', displayName: 'Pixel on Android' };

    // The installed apps walk pages from the start; the connection goes after the second page.
    const first = new FakeTransport().answerEach('/sync:pull', [
      { changes: WORKSPACE.slice(0, 4), cursor: 'walk-1', has_more: true },
      { changes: WORKSPACE.slice(4, 6), cursor: 'walk-2', has_more: true },
      new TransportError('offline'),
    ]);
    const a = new SyncEngine({ transport: first, clock: new FixedClock(), firstSynchronisation: 'pages' });
    const before = await a.attach(open(), phone);
    await assert.rejects(a.catchUp({ pathsFor }));
    assert.equal(first.snapshots.length, 0, 'no snapshot: a response cut short leaves nothing to resume from');

    // The app is closed and started again: a new engine over the same copy.
    const second = new FakeTransport().answerEach('/sync:pull', [
      { changes: WORKSPACE.slice(6), cursor: 'c-300', has_more: false },
    ]);
    const b = new SyncEngine({ transport: second, clock: new FixedClock(), firstSynchronisation: 'pages' });
    const storage = open();
    const after = await b.attach(storage, phone);
    assert.equal(after.id, before.id, 'the same device');
    assert.equal(await b.catchUp({ pathsFor }), 'c-300');

    assert.equal(second.snapshots.length, 0);
    const pulls = second.calls.filter((c) => c.path === '/sync:pull').map((c) => (c.body as { cursor: unknown }).cursor);
    assert.deepEqual(pulls, ['walk-2'], 'the walk continues after the last page held, not from nothing');
    const item = await held(storage, 'item', ITEM);
    assert.equal(item?.document.title, 'Buy milk', 'a page held before the interruption is still there');
    assert.deepEqual(item?.sets, { labels: [LABEL] }, 'and the page after it landed beside it');
    assert.equal((await held(storage, 'comment', COMMENT))?.document.body, 'soon');
    assert.equal((await storage.get<{ cursor: string }>(META, 'position'))?.cursor, 'c-300', 'the delta cursor the walk ended on');
  });
}

test('the browser still takes the snapshot first; the walk is the installed apps\' choice', async () => {
  const transport = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-100' });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-100', has_more: false });
  const { engine } = await attached(transport);
  await engine.catchUp({ pathsFor });
  assert.equal(transport.snapshots.length, 1);
  assert.deepEqual(transport.calls.filter((c) => c.path === '/sync:pull').map((c) => (c.body as { cursor: unknown }).cursor), ['c-100']);
});

test('the stream applies each record before it invalidates, and the cursor advances in the store', async () => {
  const transport = new FakeTransport()
    .snapshotSessions({ records: WORKSPACE, cursor: 'c-1' })
    .answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false })
    .answer(`/items/${ITEM}`, { id: ITEM, title: 'Buy milk' })
    .streamSessions({
      events: [
        frame('c-2', { op: 'UPSERT', entity: 'item', entity_id: ITEM, container_id: COLLECTION, payload: { title: 'Buy milk, and eggs' } } as ChangeRecord),
        frame('c-3', { op: 'UPSERT', entity: 'item', entity_id: ITEM, container_id: COLLECTION, payload: { set: 'labels', element_id: LABEL, op: 'remove' } } as ChangeRecord),
        frame('c-4', { op: 'DELETE', entity: 'container', entity_id: COLLECTION, container_id: HUB } as ChangeRecord),
      ],
      open: true,
    });
  const { engine, storage } = await attached(transport);
  const seen: string[] = [];
  engine.subscribe({ path: `/items/${ITEM}` }, (state) => seen.push(state.status));
  await settle();

  const stop = engine.listen({ pathsFor });
  await settle(20);
  stop();

  assert.equal(await held(storage, 'item', ITEM), undefined, 'the container deletion took the entry under it');
  assert.equal(await held(storage, 'comment', COMMENT), undefined, 'and the comment on the entry');
  assert.equal(await held(storage, 'label', LABEL), undefined, 'and the label of the collection');
  assert.equal(await held(storage, 'container', COLLECTION), undefined);
  assert.notEqual(await held(storage, 'container', HUB), undefined, 'the hub above stays');
  assert.notEqual(await held(storage, 'item', OTHER_ITEM), undefined, 'and the other collection\'s entry');
  assert.equal((await storage.get<{ cursor: string }>(META, 'position'))?.cursor, 'c-4', 'the cursor advanced in the store on the frame');
  assert.ok(seen.includes('ready'), 'the watched entry was re-read after the record');
});

// ADR-0108: a board's comments leave the device with the board, and another board's stay.
test('a deleted whiteboard takes its comments out of the store', async () => {
  const BOARD = '0192f000-0000-7000-8000-0000000000b1';
  const OTHER_BOARD = '0192f000-0000-7000-8000-0000000000b2';
  const ON_BOARD = '0192f000-0000-7000-8000-0000000000d1';
  const ON_OTHER = '0192f000-0000-7000-8000-0000000000d2';
  const transport = new FakeTransport()
    .snapshotSessions({
      records: [
        ...WORKSPACE,
        whole('whiteboard', BOARD, { hub_id: HUB, title: 'Plan' }, HUB),
        whole('whiteboard', OTHER_BOARD, { hub_id: HUB, title: 'Other' }, HUB),
        whole('whiteboard_comment', ON_BOARD, { whiteboard_id: BOARD, body: 'here' }, HUB),
        whole('whiteboard_comment', ON_OTHER, { whiteboard_id: OTHER_BOARD, body: 'there' }, HUB),
      ],
      cursor: 'c-1',
    })
    .answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false })
    .streamSessions({ events: [frame('c-2', { op: 'DELETE', entity: 'whiteboard', entity_id: BOARD, container_id: HUB } as ChangeRecord)], open: true });
  const { engine, storage } = await attached(transport);
  const stop = engine.listen({ pathsFor });
  await settle(20);
  stop();

  assert.equal(await held(storage, 'whiteboard', BOARD), undefined);
  assert.equal(await held(storage, 'whiteboard_comment', ON_BOARD), undefined, 'the board\'s comment stayed on the device');
  assert.notEqual(await held(storage, 'whiteboard_comment', ON_OTHER), undefined, 'another board\'s comment went with it');
});

// The shells' store too: what a revocation deletes is deleted through the port, whichever store is
// beneath it (F7-04).
for (const [store, fresh] of STORES) {
  test(`§9.3: an ACCESS_REVOKED for a hub leaves nothing of the hub in the store (${store})`, async () => {
    const transport = new FakeTransport()
      .snapshotSessions({ records: WORKSPACE, cursor: 'c-1' })
      .answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false })
      .streamSessions({
        events: [frame('c-2', { op: 'ACCESS_REVOKED', entity: 'container', entity_id: HUB, container_id: HUB } as ChangeRecord)],
        open: true,
      });
    const { engine, storage } = await attached(transport, fresh());
    const stop = engine.listen({ pathsFor });
    await settle(20);
    stop();

    for (const [entity, id] of [['container', HUB], ['container', COLLECTION], ['item', ITEM], ['label', LABEL], ['comment', COMMENT]] as const) {
      assert.equal(await held(storage, entity, id), undefined, `${entity} ${id} survived the revocation`);
    }
    assert.notEqual(await held(storage, 'container', OTHER_COLLECTION), undefined, 'a collection outside the hub stays');
    assert.notEqual(await held(storage, 'item', OTHER_ITEM), undefined);
  });
}

// UC-SYN-05 check 1: a position that is too old loads the workspace again from the start.
// ---------------------------------------------------------------------------------------------
// The filing (UC-SYN-04 check 1, offline-sync.md §6): each record is held under the container the
// server filed it under, so a revocation takes every record of the lost hub, whatever its
// document names; a record of the whole workspace stays.
// ---------------------------------------------------------------------------------------------

const PAGE = '0192f000-0000-7000-8000-0000000000b1';
const BOARD = '0192f000-0000-7000-8000-0000000000b2';
const BOARD_COMMENT = '0192f000-0000-7000-8000-0000000000b3';
const HUB_TYPE = '0192f000-0000-7000-8000-0000000000b4';
const ENTRY_TYPE = '0192f000-0000-7000-8000-0000000000b5';
const WORKFLOW = '0192f000-0000-7000-8000-0000000000b6';
const LOST_TYPE = '0192f000-0000-7000-8000-0000000000b7';

/** The workspace with what the document test misses: a page and a board name their hub as `hub_id`. */
const FILED: readonly ChangeRecord[] = [
  ...WORKSPACE,
  whole('page', PAGE, { hub_id: HUB, title: 'Notes', version: 1 }, HUB),
  whole('whiteboard', BOARD, { hub_id: HUB, title: 'Plan', version: 1 }, HUB),
  whole('whiteboard_comment', BOARD_COMMENT, { whiteboard_id: BOARD, body: 'see here' }, HUB),
  whole('level', HUB_TYPE, { key: 'epic', hub_id: HUB }, HUB),
  whole('entry_type', ENTRY_TYPE, { key: 'task' }),
  whole('workflow', WORKFLOW, { key: 'default' }),
];

for (const [store, fresh] of STORES) {
  test(`UC-SYN-04/1: a revocation takes every record filed under the hub and keeps the workspace's and the device's own (${store})`, async () => {
    const transport = new FakeTransport()
      .snapshotSessions({ records: FILED, cursor: 'c-1' })
      .answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false })
      .streamSessions({ open: true });
    const storage = fresh();
    const { engine } = await attached(transport, storage);
    const stop = engine.listen({ pathsFor });
    await settle(20);
    stop();
    await storage.put(CONFLICTS, 'op-1', { id: 'op-1', itemId: ITEM, field: 'notes', mine: 'mine', theirs: 'another person\'s words', at: 1 });
    await storage.put(QUEUE, 'op-2', { id: 'op-2', seq: 1, kind: 'ITEM_PATCH', itemId: ITEM, mutation: { op_id: 'op-2', kind: 'ITEM_PATCH' }, queuedAt: 1, attempts: 0 });
    await storage.put(REJECTED, 'op-3', { id: 'op-3', kind: 'ITEM_PATCH', itemId: ITEM, code: 'forbidden', at: 1 });
    await new Replica(storage, new FixedClock()).apply({ op: 'ACCESS_REVOKED', entity: 'container', entity_id: HUB, container_id: HUB } as ChangeRecord);

    for (const [entity, id] of [['page', PAGE], ['whiteboard', BOARD], ['whiteboard_comment', BOARD_COMMENT], ['level', HUB_TYPE], ['item', ITEM]] as const) {
      assert.equal(await held(storage, entity, id), undefined, `${entity} ${id} survived the revocation`);
    }
    assert.equal(await storage.get(CONFLICTS, 'op-1'), undefined, 'a conflict of a removed entry holds another person\'s words');
    assert.notEqual(await storage.get(QUEUE, 'op-2'), undefined, 'what the person did waits to be sent');
    assert.notEqual(await storage.get(REJECTED, 'op-3'), undefined);
    assert.notEqual(await held(storage, 'entry_type', ENTRY_TYPE), undefined, 'the workspace\'s entry types stay');
    assert.notEqual(await held(storage, 'workflow', WORKFLOW), undefined);
    assert.notEqual(await held(storage, 'item', OTHER_ITEM), undefined);
  });
}

test('a prediction keeps the container the server filed the record under', async () => {
  const storage = new MemoryStorage();
  const replica = new Replica(storage, new FixedClock());
  await replica.apply(whole('page', PAGE, { hub_id: HUB, title: 'Notes', version: 1 }, HUB));
  assert.equal((await held(storage, 'page', PAGE))?.containerId, HUB);
  await replica.apply(whole('entry_type', ENTRY_TYPE, { key: 'task' }));
  assert.equal((await held(storage, 'entry_type', ENTRY_TYPE))?.containerId, null, 'filed under no container');
  await replica.transcribe({ op: 'UPSERT', entity: 'page', entity_id: PAGE, container_id: null, payload: { title: 'Renamed' } } as ChangeRecord);
  assert.equal((await held(storage, 'page', PAGE))?.containerId, HUB, 'the device\'s own write files nothing');
  await replica.transcribe(whole('page', PAGE, { hub_id: HUB, title: 'Answered', version: 2 }));
  assert.equal((await held(storage, 'page', PAGE))?.containerId, HUB, 'nor does an answer it adopts');
});

/** A record as a build before the filing held it: no `containerId` key at all. */
const unfiled = (storage: Storage, collection: string, id: string, document: Record<string, unknown>, pending?: true) =>
  storage.put(collection, id, { id, document: { id, ...document }, version: 1, seenAt: 0, ...(pending ? { pending } : {}) });

test('UC-SYN-04 check 1, offline-sync.md §6: the filing snapshot files what it delivers and sweeps only what it should have delivered and did not', async () => {
  const storage = new MemoryStorage();
  const LOST_PAGE = '0192f000-0000-7000-8000-0000000000b8';
  const MADE_HERE = '0192f000-0000-7000-8000-0000000000b9';
  const QUEUED = '0192f000-0000-7000-8000-0000000000ba';
  await unfiled(storage, 'entry_types', ENTRY_TYPE, { key: 'task' });
  await unfiled(storage, 'workflows', WORKFLOW, { key: 'default' });
  await unfiled(storage, 'pages', PAGE, { hub_id: HUB, title: 'Notes' });
  await unfiled(storage, 'pages', LOST_PAGE, { hub_id: 'a-hub-no-longer-read', title: 'Theirs' });
  await unfiled(storage, 'pages', MADE_HERE, { title: 'Made offline' }, true);
  await unfiled(storage, 'entry_types', QUEUED, { key: 'waiting' });
  await storage.put(QUEUE, 'op-q', { id: 'op-q', seq: 1, kind: 'ENTITY_PATCH', itemId: QUEUED, mutation: { op_id: 'op-q', kind: 'ENTITY_PATCH', entity: 'entry_type' }, queuedAt: 1, attempts: 0 });
  await storage.put(META, 'position', { cursor: 'c-100', at: 0 });
  const transport = new FakeTransport()
    .snapshotSessions({ records: [
      whole('entry_type', ENTRY_TYPE, { key: 'task' }),
      whole('workflow', WORKFLOW, { key: 'default' }),
      whole('page', PAGE, { hub_id: HUB, title: 'Notes' }, HUB),
    ], cursor: 'c-300' })
    .streamSessions({ open: true })
    .answer('/sync:pull', { changes: [], cursor: 'c-100', has_more: false });
  const { engine } = await attached(transport, storage);
  assert.equal(await engine.resynchronise('filing'), true);
  const stop = engine.listen({ pathsFor });
  await settle(30);
  stop();

  assert.equal((await held(storage, 'entry_type', ENTRY_TYPE))?.containerId, null);
  assert.equal((await held(storage, 'workflow', WORKFLOW))?.containerId, null, 'a record of the whole workspace is never swept');
  assert.equal((await held(storage, 'page', PAGE))?.containerId, HUB);
  assert.equal(await held(storage, 'page', LOST_PAGE), undefined, 'the snapshot no longer delivers it: the person cannot read it');
  assert.notEqual(await held(storage, 'page', MADE_HERE), undefined, 'a record the device made and has not sent stays');
  assert.notEqual(await held(storage, 'entry_type', QUEUED), undefined, 'a record a queued change names stays');
  assert.deepEqual(await storage.get(META, 'resynchronisations'), { filing: 'done' });
});

// C-91: a reload between the filing snapshot's cursor and its sweep leaves the request pending,
// so the next start reads the copy whole again and sweeps then.
test('UC-SYN-04 check 1, offline-sync.md §6: a sweep a reload cut short runs with the next start', async () => {
  const storage = new MemoryStorage();
  const LOST_PAGE = '0192f000-0000-7000-8000-0000000000b8';
  await storage.put('pages', PAGE, { id: PAGE, document: { id: PAGE, hub_id: HUB, title: 'Notes' }, version: 1, seenAt: 0, containerId: HUB });
  await unfiled(storage, 'pages', LOST_PAGE, { hub_id: 'a-hub-no-longer-read', title: 'Theirs' });
  await storage.put(META, 'position', { cursor: 'c-300', at: 0 });
  await storage.put(META, 'resynchronisations', { filing: 'pending' });
  const transport = new FakeTransport()
    .snapshotSessions({ records: [whole('page', PAGE, { hub_id: HUB, title: 'Notes' }, HUB)], cursor: 'c-400' })
    .streamSessions({ open: true })
    .answer('/sync:pull', { changes: [], cursor: 'c-300', has_more: false });
  const { engine } = await attached(transport, storage);
  const stop = engine.listen({ pathsFor });
  await settle(30);
  stop();

  assert.equal(transport.snapshots.length, 1, 'the copy is read whole again');
  assert.equal(await held(storage, 'page', LOST_PAGE), undefined, 'the sweep ran with it');
  assert.equal((await held(storage, 'page', PAGE))?.containerId, HUB);
  assert.deepEqual(await storage.get(META, 'resynchronisations'), { filing: 'done' });
});

test('§9.4: sync.cursor_too_old empties the store and resynchronises; the device stays', async () => {
  const transport = new FakeTransport()
    .snapshotSessions({ records: WORKSPACE.slice(0, 5), cursor: 'c-old' }, { records: WORKSPACE, cursor: 'c-new' })
    .streamSessions(
      { refuse: new TransportError('problem', { status: 410, code: 'conflict', detailCode: 'sync.cursor_too_old' }) },
      { open: true },
    );
  // The delta after each snapshot answers the cursor it was asked from: nothing moved.
  transport.answerEach('/sync:pull', [
    { changes: [], cursor: 'c-old', has_more: false },
    { changes: [], cursor: 'c-new', has_more: false },
  ]);
  const { engine, storage, device } = await attached(transport);
  // A live document's words typed offline are the device's, not the stale copy's.
  await storage.put(LIVE_UNSENT, 'page:p1', { id: 'page:p1', updates: [new Uint8Array([7])] });
  // So are a captured file's bytes, waiting for their upload (UC-SYN-01 check 6).
  await storage.put(FILES, 'op-capture', { bytes: new Uint8Array([4, 2]) });
  const stop = engine.listen({ pathsFor });
  await settle(30);
  stop();

  assert.equal(transport.snapshots.length, 2, 'the refusal led to a second initial synchronisation');
  assert.deepEqual(await storage.get(FILES, 'op-capture'), { bytes: new Uint8Array([4, 2]) }, 'the captured bytes stay');
  assert.deepEqual(await storage.get(LIVE_UNSENT, 'page:p1'), { id: 'page:p1', updates: [new Uint8Array([7])] }, 'the unsent words stay');
  assert.equal((await storage.get<{ cursor: string }>(META, 'position'))?.cursor, 'c-new');
  assert.equal((await held(storage, 'comment', COMMENT))?.document.body, 'soon', 'the second snapshot filled the store again');
  assert.equal((await storage.get<{ id: string }>(META, 'device'))?.id, device.id, 'the device is the same device');
  assert.deepEqual(transport.streams.map((s) => s.lastEventId), ['c-old', 'c-new']);
});

test('sync.cursor_invalid restarts with no cursor and keeps the replica', async () => {
  const transport = new FakeTransport()
    .snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }, { records: [], cursor: 'c-again' })
    .streamSessions(
      { refuse: new TransportError('problem', { status: 400, code: 'validation', detailCode: 'sync.cursor_invalid' }) },
      { open: true },
    );
  transport.answerEach('/sync:pull', [
    { changes: [], cursor: 'c-1', has_more: false },
    { changes: [], cursor: 'c-again', has_more: false },
  ]);
  const { engine, storage } = await attached(transport);
  const stop = engine.listen({ pathsFor });
  await settle(30);
  stop();

  assert.equal((await held(storage, 'item', ITEM))?.document.title, 'Buy milk', 'nothing held was dropped');
  assert.deepEqual(transport.streams.map((s) => s.lastEventId), ['c-1', 'c-again']);
});

test('§9.6: sign-out deletes the store - the copy, the cursor and the device go together', async () => {
  const transport = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  const { engine, storage } = await attached(transport);
  const stop = engine.listen({ pathsFor });
  await settle();
  stop();
  assert.ok((await storage.collections()).length > 0);

  await engine.reset();
  assert.deepEqual(await storage.collections(), []);
  assert.equal(await storage.get(META, 'device'), undefined);
  assert.equal(engine.device, undefined);
  assert.equal(engine.storage, undefined);
  // The browser has no encryption at rest, by decision (ADR-0033 §4): what §9.6 asks of it is
  // exactly this deletion. Reported rather than tested, because there is nothing to test.
});

test('without a store the engine is what it was: online-only, the cursor in memory', async () => {
  const transport = new FakeTransport().streamSessions({ events: [frame('7', whole('item', ITEM, { title: 'x' }))], open: true });
  const engine = new SyncEngine({ transport });
  const stop = engine.listen({ pathsFor });
  await settle();
  stop();
  assert.equal(transport.snapshots.length, 0);
  assert.equal(transport.calls.filter((c) => c.path === '/sync:pull').length, 0);
  assert.equal(engine.storage, undefined);
});

test('a stamp is the device\'s clock, and survives a reload through the store', async () => {
  const storage = new MemoryStorage();
  const transport = new FakeTransport();
  const a = await attached(transport, storage);
  const first = await a.engine.stamp();
  assert.match(first ?? '', /^\d{13}:00000:[0-9a-f-]{36}$/);
  const second = await a.engine.stamp();
  assert.ok((second ?? '') > (first ?? ''), 'the clock moved');
  const b = await attached(new FakeTransport(), storage);
  const third = await b.engine.stamp();
  assert.ok((third ?? '') > (second ?? ''), 'a new engine over the same store continues, never stamps backwards');
});

// ---------------------------------------------------------------------------------------------
// Reads answered by the replica.
// ---------------------------------------------------------------------------------------------

/** The application's `storeFor`, as small as one is: one entry by its path, nothing else. */
const storeFor = async (request: { path: string }, storage: { get<T>(c: string, id: string): Promise<T | undefined> }) => {
  const match = /^\/items\/([^/?]+)$/.exec(request.path);
  if (!match?.[1]) return undefined;
  return (await storage.get<StoredRecord<unknown>>('items', match[1]))?.document;
};

test('a transport that stops answering leaves an answered path ready from the replica and another failed', async () => {
  const transport = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  const clock = new FixedClock(1_700_000_000_000);
  const storage = new MemoryStorage();
  const engine = new SyncEngine({ transport, clock, storeFor });
  await engine.attach(storage, { platform: 'web', displayName: 'test' });
  const stop = engine.listen({ pathsFor });
  await settle();
  stop();
  clock.advance(60_000);

  // The server goes away: every read fails to reach it.
  transport.fail(`/items/${ITEM}`, new TransportError('offline'));
  transport.fail(`/items/${ITEM}/activity`, new TransportError('offline'));

  const fromCopy = await engine.refresh<{ title: string }>({ path: `/items/${ITEM}` });
  assert.equal(fromCopy.status, 'ready');
  if (fromCopy.status !== 'ready') return;
  assert.equal(fromCopy.source, 'replica');
  assert.equal(fromCopy.data.title, 'Buy milk');
  assert.equal(fromCopy.etag, undefined, 'a replica state states no version');
  assert.equal(fromCopy.at, 1_700_000_000_000, 'as of the store\'s last synchronisation, not now');

  const unanswered = await engine.refresh({ path: `/items/${ITEM}/activity` });
  assert.equal(unanswered.status, 'failed');
  if (unanswered.status !== 'failed') return;
  assert.equal(unanswered.error.kind, 'offline');
  assert.equal(unanswered.error.detailCode, 'sync.needs_connection', 'named as what the copy does not hold');
});

test('a refusal the server answered is never replaced by the copy', async () => {
  const transport = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  const engine = new SyncEngine({ transport, clock: new FixedClock(), storeFor });
  await engine.attach(new MemoryStorage(), { platform: 'web', displayName: 'test' });
  const stop = engine.listen({ pathsFor });
  await settle();
  stop();
  transport.fail(`/items/${ITEM}`, new TransportError('problem', { status: 403, code: 'forbidden' }));
  const state = await engine.refresh({ path: `/items/${ITEM}` });
  assert.equal(state.status, 'failed');
  if (state.status === 'failed') assert.equal(state.error.status, 403);
});

test('a path the copy could not answer is read again once the server answers a pull', async () => {
  // With a store: the copy answers the entry and not its history, which must not stay failed.
  const transport = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  const engine = new SyncEngine({ transport, clock: new FixedClock(), storeFor });
  await engine.attach(new MemoryStorage(), { platform: 'web', displayName: 'test' });
  const first = engine.listen({ pathsFor });
  await settle();
  first();

  transport.fail(`/items/${ITEM}/activity`, new TransportError('offline'));
  const seen: string[] = [];
  engine.subscribe<{ data: string[] }>({ path: `/items/${ITEM}/activity` }, (state) => {
    if (state.status === 'failed') seen.push(`failed:${state.error.detailCode ?? state.error.kind}`);
    if (state.status === 'ready') seen.push(`ready:${state.data.data.length}`);
  });
  await settle();
  assert.deepEqual(seen, ['failed:sync.needs_connection']);

  transport.recover(`/items/${ITEM}/activity`);
  transport.answer(`/items/${ITEM}/activity`, { data: ['created'] });
  const reads = transport.calls.filter((c) => c.path === `/items/${ITEM}/activity`).length;
  const second = engine.listen({ pathsFor, wait: async () => {} });
  await settle(20);
  second();
  assert.equal(seen.at(-1), 'ready:1', 'what the copy could not answer stayed failed after the reconnect');
  assert.equal(transport.calls.filter((c) => c.path === `/items/${ITEM}/activity`).length - reads, 1, 'read again exactly once');
});

test('the initial synchronisation does not read again what the server already answered', async () => {
  // Invalidating everything watched once the snapshot ends would make a first page load read
  // every resource twice - once on arrival, once more a moment later.
  const transport = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  transport.answer(`/items/${ITEM}`, { id: ITEM, title: 'from the server' });
  const engine = new SyncEngine({ transport, clock: new FixedClock(), storeFor });
  engine.subscribe({ path: `/items/${ITEM}` }, () => {});
  await settle();
  assert.equal(transport.calls.filter((c) => c.path === `/items/${ITEM}`).length, 1);

  await engine.attach(new MemoryStorage(), { platform: 'web', displayName: 'test' });
  const stop = engine.listen({ pathsFor });
  await settle(20);
  stop();
  assert.equal(transport.snapshots.length, 1, 'the initial synchronisation did not run');
  assert.equal(transport.calls.filter((c) => c.path === `/items/${ITEM}`).length, 1, 'read again after the snapshot for nothing');
});

test('the first server answer after a reconnect replaces the replica\'s state', async () => {
  const transport = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-1' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-1', has_more: false });
  const engine = new SyncEngine({ transport, clock: new FixedClock(), storeFor });
  await engine.attach(new MemoryStorage(), { platform: 'web', displayName: 'test' });
  const first = engine.listen({ pathsFor });
  await settle();
  first();

  // The server goes away: the read is answered from the copy.
  transport.fail(`/items/${ITEM}`, new TransportError('offline'));
  const seen: string[] = [];
  engine.subscribe<{ title: string }>({ path: `/items/${ITEM}` }, (state) => {
    if (state.status === 'ready') seen.push(`${state.source}:${state.data.title}`);
  });
  await settle();
  assert.deepEqual(seen, ['replica:Buy milk']);

  // The server comes back: the loop's next turn pulls, and what the screen shows from the copy is
  // read again - once, on the reconnect, not on every render.
  transport.recover(`/items/${ITEM}`);
  transport.answer(`/items/${ITEM}`, { id: ITEM, title: 'Buy milk (server)' });
  const reads = transport.calls.filter((c) => c.path === `/items/${ITEM}`).length;
  const second = engine.listen({ pathsFor, wait: async () => {} });
  await settle(20);
  second();
  assert.equal(seen.at(-1), 'server:Buy milk (server)');
  assert.equal(transport.calls.filter((c) => c.path === `/items/${ITEM}`).length - reads, 1, 'read again exactly once');
});

// ---------------------------------------------------------------------------------------------
// A fresh snapshot, once (offline-sync.md §4.2: a container held from before the server answered
// `structure`). Which copy needs one is the application's question; these hold the engine's half.
// ---------------------------------------------------------------------------------------------

const STRUCTURE = { preset: 'LIST', settings: { levels: [{ type: 'TASK' }] }, sources: {}, locks: {} };
/** The workspace as a server that answers `structure` sends it. */
const STRUCTURED: readonly ChangeRecord[] = WORKSPACE.map((record) =>
  record.entity === 'container' ? ({ ...record, payload: { ...(record.payload as object), structure: STRUCTURE } } as ChangeRecord) : record);

/** A store synchronised before the server answered `structure`: its containers hold none. */
async function heldFromBefore(): Promise<MemoryStorage> {
  const storage = new MemoryStorage();
  const transport = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-100' }).streamSessions({ open: true });
  transport.answer('/sync:pull', { changes: [], cursor: 'c-100', has_more: false });
  const { engine } = await attached(transport, storage);
  const stop = engine.listen({ pathsFor });
  await settle();
  stop();
  return storage;
}

/**
 * The server today: one entry deleted since the copy was taken, so the delta from the held cursor
 * carries its deletion and the snapshot no longer lists it; every container with its structure.
 */
const today = () => new FakeTransport()
  .snapshotSessions({ records: STRUCTURED.filter((record) => record.entity_id !== OTHER_ITEM), cursor: 'c-300' })
  .streamSessions({ open: true })
  .answerEach('/sync:pull', [
    { changes: [{ op: 'DELETE', entity: 'item', entity_id: OTHER_ITEM, container_id: OTHER_COLLECTION }], cursor: 'c-200', has_more: false },
    { changes: [], cursor: 'c-300', has_more: false },
  ]);

test('a fresh snapshot asked for is taken once, after the delta, and the copy holds every structure', async () => {
  const storage = await heldFromBefore();
  const transport = today();
  const { engine } = await attached(transport, storage);
  assert.deepEqual(await engine.resynchronisations(), {});
  assert.equal(await engine.resynchronise('structure'), true);
  assert.equal(await engine.resynchronise('structure'), false, 'asked once');
  assert.deepEqual(await engine.resynchronisations(), { structure: 'pending' });
  const stop = engine.listen({ pathsFor });
  await settle(30);
  stop();

  assert.equal(transport.snapshots.length, 1, 'one snapshot');
  const pulls = transport.calls.filter((c) => c.path === '/sync:pull').map((c) => (c.body as { cursor: unknown }).cursor);
  assert.deepEqual(pulls, ['c-100', 'c-300'], 'the delta from the held cursor first, then from the snapshot\'s');
  assert.deepEqual((await held(storage, 'container', COLLECTION))?.document.structure, STRUCTURE);
  assert.equal(await held(storage, 'item', OTHER_ITEM), undefined, 'a deletion since the held cursor is not written back');
  assert.deepEqual(await storage.get(META, 'resynchronisations'), { structure: 'done' });
  assert.deepEqual(await engine.resynchronisations(), { structure: 'done' });
  assert.equal(transport.streams[0]?.lastEventId, 'c-300');
});

test('a second start after the fresh snapshot takes none, and the reason cannot be asked again', async () => {
  const storage = await heldFromBefore();
  const first = await attached(today(), storage);
  await first.engine.resynchronise('structure');
  const stopFirst = first.engine.listen({ pathsFor });
  await settle(30);
  stopFirst();

  const transport = today();
  const second = await attached(transport, storage);
  assert.equal(await second.engine.resynchronise('structure'), false, 'once per device, across a reload');
  const stop = second.engine.listen({ pathsFor });
  await settle(30);
  stop();
  assert.equal(transport.snapshots.length, 0, 'no snapshot on a second start');
});

test('without a request no fresh snapshot is taken', async () => {
  const storage = await heldFromBefore();
  const transport = today();
  const { engine } = await attached(transport, storage);
  const stop = engine.listen({ pathsFor });
  await settle(30);
  stop();
  assert.equal(transport.snapshots.length, 0);
  assert.equal((await held(storage, 'container', COLLECTION))?.document.structure, undefined);
});

test('a request made while the stream is open reconnects and takes the snapshot now', async () => {
  const storage = await heldFromBefore();
  const transport = today();
  const { engine } = await attached(transport, storage);
  const stop = engine.listen({ pathsFor });
  await settle(30);
  assert.equal(transport.snapshots.length, 0);
  assert.equal(transport.streams.length, 1);

  await engine.resynchronise('structure');
  await settle(30);
  stop();
  assert.equal(transport.snapshots.length, 1, 'taken without waiting for the server to close the stream');
  assert.equal(transport.streams.length, 2, 'one reconnect');
  assert.deepEqual((await held(storage, 'container', HUB))?.document.structure, STRUCTURE);
});

/**
 * What the store holds outside the engine's own collections, by name, and the cursor. A record the
 * server sent again may be newer; none may be missing.
 */
async function copyOf(storage: Storage) {
  const records: string[] = [];
  for (const name of await storage.collections()) {
    if (name === META || name === QUEUE || name === REJECTED || name === CONFLICTS) continue;
    for (const each of await storage.all<StoredRecord<Record<string, unknown>>>(name)) records.push(`${name}/${each.id}`);
  }
  return { records: records.sort(), cursor: (await storage.get<{ cursor?: string }>(META, 'position'))?.cursor };
}

for (const reason of ['filing', 'structure', 'place']) {
  for (const [how, session] of [
    ['refused as it begins', { refuse: new TransportError('offline') }],
    ['cut off after its first record', { records: [STRUCTURED[0]], breaks: new TransportError('offline') }],
  ] as const) {
    test(`a snapshot asked under ${reason} that is ${how} leaves the copy as it was, and the request waits`, async () => {
      const storage = await heldFromBefore();
      await unfiled(storage, 'pages', PAGE, { hub_id: HUB, title: 'Notes' });
      const before = await copyOf(storage);
      const transport = new FakeTransport()
        .snapshotSessions(session)
        .streamSessions({ open: true })
        .answer('/sync:pull', { changes: [], cursor: 'c-100', has_more: false });
      const { engine } = await attached(transport, storage);
      assert.equal(await engine.resynchronise(reason), true);
      const stop = engine.listen({ pathsFor, random: () => 1 });
      await settle(30);
      stop();

      assert.ok(transport.snapshots.length > 0, 'the snapshot was asked');
      assert.deepEqual(await copyOf(storage), before, 'the copy the person reads offline changed');
      assert.equal((await engine.resynchronisations())[reason], 'pending');
    });
  }
}

test('offline the request waits in the store and is taken once the server answers', async () => {
  const storage = await heldFromBefore();
  const offline = new FakeTransport().fail('/sync:pull', new TransportError('offline'));
  const away = await attached(offline, storage);
  await away.engine.resynchronise('structure');
  const stopAway = away.engine.listen({ pathsFor });
  await settle(10);
  stopAway();
  assert.equal(offline.snapshots.length, 0, 'nothing taken while the server cannot be reached');
  assert.deepEqual(await storage.get(META, 'resynchronisations'), { structure: 'pending' });
  assert.equal((await held(storage, 'item', ITEM))?.document.title, 'Buy milk', 'and the copy is kept for the offline reads');

  const transport = today();
  const back = await attached(transport, storage);
  const stop = back.engine.listen({ pathsFor });
  await settle(30);
  stop();
  assert.equal(transport.snapshots.length, 1);
  assert.deepEqual(await storage.get(META, 'resynchronisations'), { structure: 'done' });
});

test('without a store there is nothing to take a snapshot into', async () => {
  const engine = new SyncEngine({ transport: new FakeTransport(), clock: new FixedClock() });
  assert.equal(await engine.resynchronise('structure'), false);
});

test('a label deleted and then restored is held whole again', async () => {
  const storage = new MemoryStorage();
  const first = new FakeTransport().snapshotSessions({ records: WORKSPACE, cursor: 'c-100' }).streamSessions({ open: true });
  first.answer('/sync:pull', { changes: [], cursor: 'c-100', has_more: false });
  const a = await attached(first, storage);
  const stopA = a.engine.listen({ pathsFor });
  await settle();
  stopA();

  // The deletion is a payload-less DELETE; the restoration one UPSERT of the whole label, because
  // a field record alone would leave the replica with a label it knows nothing else about.
  const restored = { id: LABEL, collection_id: COLLECTION, name: 'urgent', color_token: 'accent.red', description: null, deleted_at: null, version: 3 };
  const second = new FakeTransport().streamSessions({ open: true }).answerEach('/sync:pull', [
    { changes: [{ op: 'DELETE', entity: 'label', entity_id: LABEL, container_id: COLLECTION }], cursor: 'c-101', has_more: true },
    { changes: [{ op: 'UPSERT', entity: 'label', entity_id: LABEL, container_id: COLLECTION, payload: restored }], cursor: 'c-102', has_more: false },
  ]);
  const b = await attached(second, storage);
  const stopB = b.engine.listen({ pathsFor });
  await settle();
  stopB();

  const label = await held(storage, 'label', LABEL);
  assert.deepEqual(label?.document, restored, 'the restored label is held with every field');
  const item = await held(storage, 'item', ITEM);
  assert.deepEqual(item?.sets, { labels: [LABEL] }, 'the entry still carries it: the deletion rewrote no entry');
});

// UC-PLN-02 check 2 offline: an entry's scheduling mode is held in a collection of its own.
test('an entry\'s scheduling is held under its own collection', () => {
  assert.equal(collectionOf('entry_schedule'), 'entry_schedules');
});

// UC-WRK-47 offline (clients.md §5): a level's change record is held under the levels, whose
// rows the replica answers `GET /levels` from.
test('a level is held under the levels', () => {
  assert.equal(collectionOf('level'), 'levels');
});
