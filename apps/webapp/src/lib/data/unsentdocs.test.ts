// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A live document's words the server has not had yet are kept on the device under the document,
// and leaving the page while any wait asks first.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { Doc, LiveDocument, type LiveSocket } from '@hubtask/editor';
import { LIVE_UNSENT, MemoryStorage } from '@hubtask/sync-engine';

import { UnsentDocuments, keeperIn } from './unsentdocs.ts';

test('a document keeps its unsent updates apart from every other document', async () => {
  const storage = new MemoryStorage();
  const page = keeperIn(storage, 'page', 'p1');
  const board = keeperIn(storage, 'whiteboard', 'p1');
  await page.save(7, [new Uint8Array([1, 2])], [3]);
  assert.deepEqual(await page.load(), [{ owner: 7, updates: [new Uint8Array([1, 2])], counts: [3] }]);
  assert.deepEqual(await board.load(), []);
  await page.save(7, [], []);
  assert.deepEqual(await page.load(), []);
  assert.deepEqual(await storage.collections(), [], 'nothing is left once sent');
});

test('two tabs keep their records side by side, and a record the release before kept is read', async () => {
  const storage = new MemoryStorage();
  const page = keeperIn(storage, 'page', 'p1');
  await storage.put(LIVE_UNSENT, 'page:p1', { id: 'page:p1', updates: [new Uint8Array([9])] });
  await page.save(1, [new Uint8Array([1])], [2]);
  await page.save(2, [new Uint8Array([2])], [1]);
  await keeperIn(storage, 'page', 'p10').save(1, [new Uint8Array([5])], [1]);
  const groups = await page.load();
  assert.deepEqual(groups.map((group) => group.owner ?? 'before').sort(), [1, 2, 'before']);
  const before = groups.find((group) => group.owner === undefined)!;
  assert.equal(before.counts, undefined);
  await page.save(1, [new Uint8Array([1]), new Uint8Array([3])], [2, 1]);
  await page.forget(groups.find((group) => group.owner === 1)!);
  assert.equal((await page.load()).length, 3, 'a tab\'s records kept since were forgotten');
  await page.forget(before);
  assert.deepEqual((await page.load()).map((group) => group.owner).sort(), [1, 2]);
});

// A tab still open replaced its record with another of the same size since it was read (a
// keystroke typed over another): the record is that tab's newest, and is not forgotten.
test('a tab\'s record is forgotten only while it holds the bytes that were read', async () => {
  const storage = new MemoryStorage();
  const page = keeperIn(storage, 'page', 'p1');
  await page.save(1, [new Uint8Array([1, 2])], [1]);
  const seen = (await page.load())[0]!;
  await page.save(1, [new Uint8Array([3, 4])], [1]);
  assert.equal(await page.forget(seen), false);
  assert.deepEqual((await page.load()).map((group) => group.updates), [[new Uint8Array([3, 4])]], 'a newer record of the same size was forgotten');
  // The same bytes, made another generation's meanwhile: judged ended as read, it stands as stored.
  const unstamped = (await page.load())[0]!;
  await page.save(1, unstamped.updates, [1], 8);
  assert.equal(await page.forget(unstamped), false);
  assert.deepEqual((await page.load()).map((group) => group.generation), [8], 'a record stamped with its generation since it was read was forgotten');
  assert.equal(await page.forget((await page.load())[0]!), true, 'the store deleted it and the keeper does not say so');
  assert.deepEqual(await page.load(), []);
});

/** A socket that never opens: every tab here is offline. */
class Never implements LiveSocket {
  binaryType = '';
  readyState = 0;
  onopen = null;
  onmessage = null;
  onclose = null;
  onerror = null;
  send(): void {}
  close(): void {
    this.readyState = 3;
  }
}

const flush = () => new Promise((resolve) => setImmediate(resolve));

function tabOn(storage: MemoryStorage) {
  const doc = new Doc();
  const live = new LiveDocument(doc, { open: () => new Never(), writable: true, keep: keeperIn(storage, 'page', 'p1'), schedule: () => () => {}, deadline: () => () => {} });
  return { doc, live, type: (words: string) => doc.getText('t').insert(doc.getText('t').length, words) };
}

/**
 * The memory store with a moment between a taking tab's read of another tab's record and the
 * delete that follows it: `between` runs there once. Where the read and the delete are one step
 * (`deleteIf`), the other tab's write lands after that step, as in the durable stores, which run
 * no other write of the record inside it.
 */
class Interleaving extends MemoryStorage {
  between: (() => Promise<void>) | undefined;
  failDelete = false;

  override async get<T>(collection: string, id: string): Promise<T | undefined> {
    const held = await super.get<T>(collection, id);
    await this.#between();
    return held;
  }

  override async delete(collection: string, id: string): Promise<void> {
    if (this.failDelete) throw new Error('the tab ended');
    return super.delete(collection, id);
  }

  override async deleteIf<T>(collection: string, id: string, same: (held: T) => boolean): Promise<boolean> {
    const deleted = await super.deleteIf<T>(collection, id, (held) => {
      void this.#between();
      return same(held) && !this.failDelete;
    });
    if (this.failDelete) throw new Error('the tab ended');
    return deleted;
  }

  async #between(): Promise<void> {
    const run = this.between;
    this.between = undefined;
    await run?.();
  }
}

async function takenWhileSaving(failDelete: boolean): Promise<string> {
  const storage = new Interleaving();
  const b = tabOn(storage);
  await flush();
  b.type('B1 ');
  await flush();
  storage.between = async () => {
    b.type('B2 ');
    await flush();
  };
  storage.failDelete = failDelete;
  const a = tabOn(storage);
  for (let i = 0; i < 6; i += 1) await flush();
  storage.failDelete = false;
  b.live.destroy();
  a.live.destroy();
  const c = tabOn(storage);
  for (let i = 0; i < 6; i += 1) await flush();
  const words = c.doc.getText('t').toString();
  c.live.destroy();
  return words;
}

// Tab B saves its newest change while tab A opens, between A's read of B's record and A's forget
// of it; then both close before B types again (offline-sync.md §13).
test('a save between a taking tab\'s read and its forget stays kept, so the next opening holds it', async () => {
  const words = await takenWhileSaving(false);
  assert.ok(words.includes('B1') && words.includes('B2'), `the next opening restores ${JSON.stringify(words)}`);
});

test('a save between a taking tab\'s read and its forget stays kept, and the taker ending before its forget loses nothing', async () => {
  const words = await takenWhileSaving(true);
  assert.ok(words.includes('B1') && words.includes('B2'), `the next opening restores ${JSON.stringify(words)}`);
});

/** A store that is full: it refuses every save and still deletes. */
class Full extends MemoryStorage {
  full = false;

  override async put<T>(collection: string, id: string, value: T): Promise<void> {
    if (this.full) throw new DOMException('the store is full', 'QuotaExceededError');
    return super.put(collection, id, value);
  }
}

// A taker whose own save failed holds the other tab's words in memory only: forgetting that tab's
// key would lose them once the taker closes (path a36).
test('a taker whose own save the store refuses forgets no other tab\'s key', async () => {
  const storage = new Full();
  const closed = tabOn(storage);
  await flush();
  closed.type('B1 ');
  for (let turn = 0; turn < 4; turn += 1) await flush();
  closed.live.destroy();

  storage.full = true;
  const taker = tabOn(storage);
  for (let turn = 0; turn < 10; turn += 1) await flush();
  taker.live.destroy();
  storage.full = false;

  const next = tabOn(storage);
  for (let turn = 0; turn < 10; turn += 1) await flush();
  const words = next.doc.getText('t').toString();
  next.live.destroy();
  assert.ok(words.includes('B1'), `the next opening restores ${JSON.stringify(words)}`);
});

test('leaving asks while any open document holds unsent changes', () => {
  const unsent = new UnsentDocuments();
  assert.equal(unsent.waiting, 0);
  unsent.set('page:p1', 3);
  unsent.set('whiteboard:b1', 1);
  assert.equal(unsent.waiting, 4);
  unsent.set('page:p1', 0);
  unsent.forget('whiteboard:b1');
  assert.equal(unsent.waiting, 0);
});

