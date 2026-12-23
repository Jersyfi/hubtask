// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Seeding a page's live document from its body, with the real editor, binding and merge library in
// a browser (`editorpage.mjs`): what a client may count on when the server asks it for the first
// state of a document (offline-sync.md §13).
//
// No use case check: these hold the libraries' behaviour that the live document's seed rests on.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sharedChromium } from './browser.mjs';
import { editorPage } from './editorpage.mjs';

const MIB = 1 << 20;
/** The longest body a page may hold, and the largest snapshot the server stores today. */
const BODY_MAX = MIB;
const SNAPSHOT_MAX = 16 * MIB;

const seededAs = async (t, ...args) => {
  const { page, context, failures } = await editorPage(await sharedChromium(t));
  const answer = await page.evaluate(([shape, bytes, how]) => trials.size(shape, bytes, how), args);
  await context.close();
  assert.deepEqual(failures, []);
  return answer;
};

test('the state of the longest body: text stays under the snapshot\'s bound, a table of short cells passes it', async (t) => {
  const sizes = {};
  for (const shape of ['prose', 'one-word paragraphs', 'handbook', 'dense links and marks', 'a table of words', 'a table of figures', 'a table of empty cells']) {
    const seeded = await seededAs(t, shape, BODY_MAX, { editable: true, named: true });
    t.diagnostic(`${shape}: ${JSON.stringify(seeded)}`);
    assert.ok(seeded.body <= BODY_MAX && seeded.body > BODY_MAX - 2_000, `${shape}: a body of ${seeded.body} bytes is not the longest`);
    sizes[shape] = seeded.state;
  }
  for (const shape of ['prose', 'one-word paragraphs', 'handbook', 'dense links and marks', 'a table of words']) {
    assert.ok(sizes[shape] < SNAPSHOT_MAX, `${shape}: ${sizes[shape]} bytes`);
  }
  assert.ok(sizes['a table of figures'] > SNAPSHOT_MAX, 'a table of figures fits the bound');
  // What the bound has to be for every body the editor can write.
  assert.ok(Math.max(...Object.values(sizes)) < 32 * MIB, `the largest state is ${Math.max(...Object.values(sizes))} bytes`);
});

test('blocks that bring their identifiers are the size of blocks the editor names itself', async (t) => {
  const own = await seededAs(t, 'one-word paragraphs', 8 * 1024, { editable: true, named: false });
  const brought = await seededAs(t, 'one-word paragraphs', 8 * 1024, { editable: true, named: true });
  // The editor's own identifiers are nine or ten characters long.
  assert.ok(Math.abs(own.state - brought.state) < own.blocks, `${own.state} and ${brought.state} bytes for ${own.blocks} blocks`);
});

for (const editable of [true, false]) {
  const kind = editable ? 'an editable' : 'a read-only';
  test(`${kind} editor writes a seed into the document within the call, and nothing after it`, async (t) => {
    const { page, failures } = await editorPage(await sharedChromium(t));
    const seeded = await page.evaluate((is) => trials.moment(is), editable);
    assert.deepEqual(seeded.before, [0, 0], 'the editor wrote into the empty document by itself');
    assert.equal(seeded.took, true);
    assert.equal(seeded.during, 1, 'the seed is not one update');
    assert.equal(seeded.later, 0, 'the document changed again after the call');
    assert.match(seeded.own, /Welcome to the team\./);
    assert.equal(seeded.elsewhere, seeded.own, 'the state encoded in the call is not the page');
    assert.deepEqual(failures, []);
  });
}

test('an empty body leaves a read-only editor\'s document empty; an editable one writes a paragraph', async (t) => {
  const { page } = await editorPage(await sharedChromium(t));
  const [readOnly, editable] = await page.evaluate(async () => [await trials.moment(false, ''), await trials.moment(true, '')]);
  assert.deepEqual(readOnly.state, [0, 0]);
  assert.ok(editable.state.length > 2, `the state is ${editable.state}`);
});

test('a read-only editor names no block: the first letter names them all, unless the seed brought the names', async (t) => {
  const { page } = await editorPage(await sharedChromium(t));
  const [bare, named] = await page.evaluate(() => [trials.firstLetter(200, false), trials.firstLetter(200, true)]);
  assert.deepEqual([bare.seeded, bare.onlyEditable, bare.typed], [0, 0, 200]);
  assert.ok(bare.bytes > 200 * 20, `the first letter wrote ${bare.bytes} bytes`);
  assert.deepEqual([named.seeded, named.onlyEditable, named.typed], [200, 0, 200]);
  assert.ok(named.bytes < 100, `the first letter wrote ${named.bytes} bytes`);
});
