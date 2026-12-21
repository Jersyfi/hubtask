// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A live document's words the server has not had yet are kept on the device under the document,
// and leaving the page while any wait asks first.

import { test } from 'node:test';
import assert from 'node:assert/strict';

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
  await page.forget(seen);
  assert.deepEqual((await page.load()).map((group) => group.updates), [[new Uint8Array([3, 4])]], 'a newer record of the same size was forgotten');
  await page.forget((await page.load())[0]!);
  assert.deepEqual(await page.load(), []);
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

