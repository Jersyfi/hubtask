// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// One test for every Storage (ADR-0033 §2): the memory store, the IndexedDB store and the shells'
// SQLite store are held to the same promises, in the same file. The IndexedDB store runs here over
// a fake of the API slice it uses (test/fakeIndexedDb.ts), and the real engines open it in the
// browser job; the SQLite store runs over a fake of the shell's commands (test/fakeShell.ts), and
// the shell's own tests hold the encrypted database behind them to the same cases (copy.rs).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Storage } from '../src/ports.ts';
import { MemoryStorage } from '../src/storage/MemoryStorage.ts';
import { IndexedDbStorage, databaseNameFor } from '../src/storage/IndexedDbStorage.ts';
import { SqliteStorage, copyNameFor } from '../src/storage/SqliteStorage.ts';
import { fakeIndexedDb } from './fakeIndexedDb.ts';
import { FakeShell } from './fakeShell.ts';

interface Implementation {
  readonly name: string;
  readonly fresh: () => { storage: Storage; reopen: () => Storage; exists: () => boolean };
}

const IMPLEMENTATIONS: readonly Implementation[] = [
  {
    name: 'MemoryStorage',
    fresh: () => {
      const storage = new MemoryStorage();
      return { storage, reopen: () => storage, exists: () => true };
    },
  },
  {
    name: 'IndexedDbStorage',
    fresh: () => {
      const { factory, fake } = fakeIndexedDb();
      const name = databaseNameFor('https://hubtask.example', 'account-1');
      return {
        storage: new IndexedDbStorage(name, factory),
        reopen: () => new IndexedDbStorage(name, factory),
        exists: () => fake.databases.has(name),
      };
    },
  },
  {
    name: 'SqliteStorage',
    fresh: () => {
      // A delete lands later than a command called after it, as the shell's order allows.
      const shell = new FakeShell(['copy_delete']);
      const name = copyNameFor('https://hubtask.example', 'account-1');
      return {
        storage: new SqliteStorage(name, shell.call),
        reopen: () => new SqliteStorage(name, shell.call),
        exists: () => shell.files.has(name),
      };
    },
  },
];

for (const { name, fresh } of IMPLEMENTATIONS) {
  test(`${name}: a record is put, read back, listed and deleted`, async () => {
    const { storage } = fresh();
    assert.equal(await storage.get('items', 'a'), undefined);

    await storage.put('items', 'a', { id: 'a', title: 'one' });
    await storage.put('items', 'b', { id: 'b', title: 'two' });
    await storage.put('containers', 'c', { id: 'c' });
    assert.deepEqual(await storage.get('items', 'a'), { id: 'a', title: 'one' });
    assert.deepEqual(
      ((await storage.all<{ id: string }>('items')).map((r) => r.id)).sort(),
      ['a', 'b'],
    );
    assert.deepEqual([...(await storage.collections())].sort(), ['containers', 'items']);

    await storage.put('items', 'a', { id: 'a', title: 'one, again' });
    assert.deepEqual(await storage.get('items', 'a'), { id: 'a', title: 'one, again' }, 'a put replaces');

    await storage.delete('items', 'a');
    assert.equal(await storage.get('items', 'a'), undefined);
    assert.deepEqual((await storage.all<{ id: string }>('items')).map((r) => r.id), ['b']);
    await storage.delete('items', 'never-there');
  });

  test(`${name}: a collection this build never named is a collection like any other (§9.7)`, async () => {
    const { storage } = fresh();
    const record = { id: 'r', document: { id: 'r', kind: 'something_newer', extra: { nested: [1, 2] } } };
    await storage.put('something_newer', 'r', record);
    assert.deepEqual(await storage.get('something_newer', 'r'), record);
    assert.ok((await storage.collections()).includes('something_newer'));
  });

  test(`${name}: what is held is a copy, not the caller's object`, async () => {
    const { storage } = fresh();
    const given = { id: 'a', tags: ['x'] };
    await storage.put('items', 'a', given);
    given.tags.push('y');
    assert.deepEqual(await storage.get('items', 'a'), { id: 'a', tags: ['x'] });
    const read = await storage.get<{ tags: string[] }>('items', 'a');
    read?.tags.push('z');
    assert.deepEqual(await storage.get('items', 'a'), { id: 'a', tags: ['x'] });
  });

  // A file captured offline waits in the store as bytes (offline-sync.md §1) and is uploaded from
  // what comes back, so each kind the engine accepts returns as itself.
  test(`${name}: bytes come back as the kind they went in as`, async () => {
    const { storage } = fresh();
    const record = {
      array: new Uint8Array([0, 1, 254, 255]),
      buffer: new Uint8Array([9, 8]).buffer,
      blob: new Blob([new Uint8Array([7, 7, 7])], { type: 'application/pdf' }),
      nested: [{ bytes: new Uint8Array([42]) }],
    };
    await storage.put('files', 'op-1', record);
    const back = await storage.get<typeof record>('files', 'op-1');
    assert.ok(back?.array instanceof Uint8Array);
    assert.deepEqual([...back.array], [0, 1, 254, 255]);
    assert.ok(back.buffer instanceof ArrayBuffer);
    assert.deepEqual([...new Uint8Array(back.buffer)], [9, 8]);
    assert.ok(back.blob instanceof Blob);
    assert.equal(back.blob.type, 'application/pdf');
    assert.deepEqual([...new Uint8Array(await back.blob.arrayBuffer())], [7, 7, 7]);
    assert.deepEqual([...(back.nested[0]?.bytes ?? [])], [42]);
    const listed = await storage.all<typeof record>('files');
    assert.deepEqual([...(listed[0]?.array ?? [])], [0, 1, 254, 255]);
  });

  test(`${name}: clear leaves nothing, and the store works again afterwards (§9.6)`, async () => {
    const { storage, reopen, exists } = fresh();
    await storage.put('items', 'a', { id: 'a' });
    await storage.put('meta', 'device', { id: 'd' });
    await storage.clear();
    assert.equal(exists() && name !== 'MemoryStorage', false, 'the database is deleted, not emptied');
    assert.equal(await storage.get('items', 'a'), undefined);
    assert.equal(await storage.get('meta', 'device'), undefined);
    assert.deepEqual(await storage.collections(), []);
    // And a store opened again under the same name starts empty and takes writes.
    const again = reopen();
    assert.equal(await again.get('items', 'a'), undefined);
    await again.put('items', 'b', { id: 'b' });
    assert.deepEqual(await again.get('items', 'b'), { id: 'b' });
  });

  test(`${name}: deleteIf deletes a record only as it was compared`, async () => {
    const { storage } = fresh();
    assert.equal(await storage.deleteIf('items', 'a', () => true), false, 'nothing held, nothing deleted');
    await storage.put('items', 'a', { id: 'a', n: 1 });
    assert.equal(await storage.deleteIf<{ n: number }>('items', 'a', (held) => held.n === 2), false);
    assert.deepEqual(await storage.get('items', 'a'), { id: 'a', n: 1 });
    assert.equal(await storage.deleteIf<{ n: number }>('items', 'a', (held) => held.n === 1), true);
    assert.equal(await storage.get('items', 'a'), undefined);
  });

  // Another tab - another store over the same database, or another caller on the same page in the
  // installed app - writes the record while the compare runs: the write is not deleted.
  test(`${name}: deleteIf lets no other write of the record come between its read and its delete`, async () => {
    const { storage, reopen } = fresh();
    const other = reopen();
    await storage.put('items', 'a', { id: 'a', n: 1 });
    // Read later, as a tab reads another's record: the put's own transaction has completed, and
    // the other tab's store is open.
    assert.deepEqual(await other.get('items', 'a'), { id: 'a', n: 1 });
    await new Promise((resolve) => setTimeout(resolve, 5));
    let written: Promise<void> | undefined;
    await storage.deleteIf<{ n: number }>('items', 'a', (held) => {
      written = other.put('items', 'a', { id: 'a', n: 2 });
      return held.n === 1;
    });
    await written;
    assert.deepEqual(await storage.get('items', 'a'), { id: 'a', n: 2 }, 'the newer write was deleted');
  });
}

test('SqliteStorage: two writes of one record land in the order they were made, whatever order the shell answers in', async () => {
  const shell = new FakeShell();
  const name = copyNameFor('https://hubtask.example', 'account-1');
  // The shell runs each command off the main thread: the first put is the slower one here.
  let puts = 0;
  const slow: typeof shell.call = async (command, args) => {
    if (command === 'copy_put') {
      const wait = puts === 0 ? 20 : 0;
      puts += 1;
      await new Promise((resolve) => setTimeout(resolve, wait));
    }
    return shell.call(command, args);
  };
  const storage = new SqliteStorage(name, slow);
  await Promise.all([
    storage.put('live_unsent', 'page:p1:7', { n: 1 }),
    storage.put('live_unsent', 'page:p1:7', { n: 2 }),
  ]);
  assert.deepEqual(await storage.get('live_unsent', 'page:p1:7'), { n: 2 }, 'the older save landed last');
});

// A second launch of the installed app on Windows or Linux is a second process over the same copy
// file: its page holds a module of its own, so nothing ordered in one page orders the other.
test('SqliteStorage: deleteIf in one process leaves a save another process made after its read', async () => {
  const shell = new FakeShell();
  const name = copyNameFor('https://hubtask.example', 'account-1');
  // The other process's page: the same module loaded again, so its state is its own.
  const elsewhere = '../src/storage/SqliteStorage.ts?another-process';
  const { SqliteStorage: InAnotherProcess } = (await import(elsewhere)) as { SqliteStorage: typeof SqliteStorage };
  // This process's commands each take a while to land; the other's land at once.
  const slow: typeof shell.call = async (command, args) => {
    await new Promise((resolve) => setTimeout(resolve, 5));
    return shell.call(command, args);
  };
  const taker = new SqliteStorage(name, slow);
  const other = new InAnotherProcess(name, shell.call);
  await other.put('live_unsent', 'page:p1:7', { n: 1 });

  let written: Promise<void> | undefined;
  await taker.deleteIf<{ n: number }>('live_unsent', 'page:p1:7', (held) => {
    written = other.put('live_unsent', 'page:p1:7', { n: 2 });
    return held.n === 1;
  });
  await written;
  assert.deepEqual(await other.get('live_unsent', 'page:p1:7'), { n: 2 }, 'the other process\'s newer save was deleted');
});

test('IndexedDbStorage: the database name is the origin and the account, so two accounts never share one', () => {
  assert.equal(databaseNameFor('https://hubtask.example', 'acc-1'), 'hubtask:https://hubtask.example:acc-1');
  assert.notEqual(databaseNameFor('https://hubtask.example', 'acc-1'), databaseNameFor('https://hubtask.example', 'acc-2'));
  assert.notEqual(databaseNameFor('https://a.example', 'acc-1'), databaseNameFor('https://b.example', 'acc-1'));
});

test('IndexedDbStorage: a runtime with no IndexedDB is refused at construction, not at first use', () => {
  assert.throws(() => new IndexedDbStorage('x', undefined), TypeError);
});

test('IndexedDbStorage: a connection the browser ends, or another tab deletes the database under, is opened again at the next use', async () => {
  for (const end of ['clearSiteData', 'deleteElsewhere'] as const) {
    const { factory, fake } = fakeIndexedDb();
    const storage = new IndexedDbStorage('hubtask:test:account', factory);
    await storage.put('item', 'before', 1);
    // Its transaction is over: a forced end aborts one that is not, which this fake does not play.
    await new Promise((resolve) => setTimeout(resolve, 10));
    fake[end]('hubtask:test:account');
    assert.equal(await storage.get('item', 'before').catch(String), undefined, `${end}: what was deleted is gone`);
    await storage.put('item', 'after', 2);
    assert.equal(await storage.get('item', 'after'), 2, `${end}: the store does not hold what was written after`);
  }
});

test('IndexedDbStorage: an ended connection heard of late lets the one opened since stand', async () => {
  const { factory, fake } = fakeIndexedDb();
  let opened = 0;
  const open = fake.open.bind(fake);
  fake.open = (name, version) => { opened += 1; return open(name, version); };
  const storage = new IndexedDbStorage('hubtask:test:account', factory);
  await storage.put('item', 'before', 1);
  await new Promise((resolve) => setTimeout(resolve, 10));
  const ended = fake.databases.get('hubtask:test:account');
  fake.clearSiteData('hubtask:test:account');
  await storage.put('item', 'after', 2);
  ended?.onclose?.();
  await new Promise((resolve) => setTimeout(resolve, 10));
  assert.equal(await storage.get('item', 'after'), 2);
  assert.equal(opened, 2, 'the standing connection was let go and left open beside a third');
});

// The window a reused transaction meets: the writing transaction is kept for the next request, and between its
// last request's completion and its `complete` event it is finished but still held. A request
// issued on it from a later task throws `TransactionInactiveError`; the store answers from a
// fresh transaction rather than reporting the copy empty.
test('IndexedDbStorage: a read or write after the writing transaction finished is answered, not thrown', async () => {
  const { factory } = fakeIndexedDb();
  const storage = new IndexedDbStorage(databaseNameFor('https://hubtask.example', 'account-2'), factory);
  await storage.put('items', 'i1', { title: 'first' });

  // A task later: the transaction has gone inactive, and its `complete` has not yet fired.
  await new Promise<void>((resolve) => setTimeout(resolve, 0));
  assert.deepEqual(await storage.get('items', 'i1'), { title: 'first' });

  await new Promise<void>((resolve) => setTimeout(resolve, 0));
  await storage.put('items', 'i2', { title: 'second' });
  await new Promise<void>((resolve) => setTimeout(resolve, 0));
  assert.deepEqual(await storage.all('items'), [{ title: 'first' }, { title: 'second' }]);
  await new Promise<void>((resolve) => setTimeout(resolve, 0));
  await storage.delete('items', 'i1');
  assert.deepEqual(await storage.all('items'), [{ title: 'second' }]);
});

test('SqliteStorage: the copy is named by origin and account, escaped so no two share one and no path is read out of it', () => {
  assert.equal(copyNameFor('https://hubtask.example', 'acc-1'), 'https_3A_2F_2Fhubtask.example/acc-1');
  assert.equal(copyNameFor('http://localhost:8080', 'acc-1'), 'http_3A_2F_2Flocalhost_3A8080/acc-1');
  assert.notEqual(copyNameFor('https://hubtask.example', 'acc-1'), copyNameFor('https://hubtask.example', 'acc-2'));
  assert.notEqual(copyNameFor('https://a.example', 'acc-1'), copyNameFor('https://b.example', 'acc-1'));
  // An underscore of the origin's own is escaped too, so the escaping is reversible.
  assert.notEqual(copyNameFor('http://a_3A', 'x'), copyNameFor('http://a:', 'x'));
  assert.match(copyNameFor('https://ü.example/../x', '../y'), /^[A-Za-z0-9._-]+\/[A-Za-z0-9._-]+$/);
  assert.equal(copyNameFor('https://hubtask.example', '../y').split('/')[1], '.._2Fy');
});

test('SqliteStorage: clear deletes the copy and keeps its key; forget - sign-out - removes both', async () => {
  const shell = new FakeShell();
  const name = copyNameFor('https://hubtask.example', 'account-1');
  const storage = new SqliteStorage(name, shell.call);
  await storage.put('items', 'a', { id: 'a' });
  assert.ok(shell.files.has(name) && shell.keys.has(name));

  await storage.clear();
  assert.equal(shell.files.has(name), false);
  assert.equal(shell.keys.has(name), true, 'a reset keeps the account\'s key');

  await storage.put('items', 'b', { id: 'b' });
  await storage.forget();
  assert.equal(shell.files.has(name), false, 'the file is gone');
  assert.equal(shell.keys.has(name), false, 'and the key');
});
