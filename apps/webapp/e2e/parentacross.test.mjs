// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A parent in another place, opened (scene #s7): UC-WRK-48 checks 1, 2 and 4. The field *Parent* is
// one field for the tree parent and the parent in another place; the second names its hub and
// collection and opens the parent; a parent the reader may not read is *Not available*, with no
// link and no id; a trashed parent reads as trashed. The server's halves are proven by
// `test/integration/part_of_doors_test.go`.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { HUB, SCRUM_APP, SCRUM_LEVELS } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const APP = SCRUM_APP;
const MOBILE = { ...HUB, name: 'Mobile app' };
const PORTFOLIO = { id: '01a0e2e0-0000-7000-8000-000000004a01', type: 'HUB', parent_id: null, name: 'Portfolio', order_key: 'b0', version: 1 };
const INITIATIVES = { id: '01a0e2e0-0000-7000-8000-000000004a02', type: 'COLLECTION', parent_id: PORTFOLIO.id, name: 'Initiatives 2027', order_key: 'a0', version: 1 };
const LEVELS = [
  { ...SCRUM_LEVELS[0], key: 'initiative', name: 'Initiative', plural_name: 'Initiatives', rank: 0, children: ['epic'] },
  ...SCRUM_LEVELS.map((level, rank) => ({ ...level, rank: rank + 1 })),
];
const entry = (n, title, levelKey, extra = {}) => ({
  id: `01a0e2e0-0000-7000-8000-0000000048${n}`, type: levelKey === 'sub_task' ? 'WORK_PACKAGE' : 'TASK', level: levelKey, title,
  collection_id: APP.id, parent_id: null, depth: 0, order_key: `a${n}`, version: 1, number: Number(n), completion: { is_completed: false },
  labels: [], label_ids: [], ...extra,
});
const INITIATIVE_ID = '01a0e2e0-0000-7000-8000-000000004a10';
/** The parent the second epic names, which this reader may not read: never sent to the screen. */
const UNREAD_ID = '01a0e2e0-0000-7000-8000-000000004a11';
const CHECKOUT = entry('01', 'Checkout redesign', 'epic', {
  part_of: { id: INITIATIVE_ID, available: true, title: 'Faster checkout everywhere', collection_id: INITIATIVES.id, hub_id: PORTFOLIO.id, type: 'TASK', level: 'initiative', status: null, is_completed: false, trashed: false },
});
const PAYMENT = entry('02', 'Payment service v2', 'epic', { part_of: { available: false } });
const OLD = entry('03', 'Old checkout', 'epic', {
  part_of: { id: INITIATIVE_ID, available: true, title: 'Faster checkout everywhere', collection_id: INITIATIVES.id, hub_id: PORTFOLIO.id, type: 'TASK', level: 'initiative', trashed: true },
});
const STORY = entry('11', 'Pay with a saved card', 'story', { parent_id: CHECKOUT.id, depth: 1 });
const ENTRIES = [CHECKOUT, PAYMENT, OLD, STORY];

async function opened(t, entryId) {
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS'],
    answer: (method, path) => {
      if (method !== 'GET') return undefined;
      if (path === '/levels') return { json: { data: LEVELS, release_waiting: false } };
      if (path === `/containers/${APP.id}`) return { json: APP };
      if (path === `/containers/${MOBILE.id}`) return { json: MOBILE };
      if (path === `/containers/${PORTFOLIO.id}`) return { json: PORTFOLIO };
      if (path === `/containers/${INITIATIVES.id}`) return { json: INITIATIVES };
      const one = /^\/items\/([^/:]+)$/.exec(path);
      const found = one ? ENTRIES.find((each) => each.id === one[1]) : undefined;
      if (found) return { json: found };
      return undefined;
    },
  });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}/items/${entryId}`);
  await walk.page.getByRole('heading', { name: ENTRIES.find((each) => each.id === entryId).title }).first().waitFor({ timeout: 10_000 });
  return walk;
}
/** The field's row: it has no role of its own, so it is found by its attribute. */
const parentRow = (page) => page.locator('[data-detail="parent"]');
/** The field, asserted drawn: a walk fails on what the person would not see, not on a timeout. */
async function drawnRow(page) {
  const row = parentRow(page);
  await row.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await row.count(), 1, 'the entry shows the field Parent');
  return row;
}

test('chromium: a story names its epic in the field Parent, which opens it (UC-WRK-48 check 1, scene #s7)', async (t) => {
  const { page, errors } = await opened(t, STORY.id);
  const row = await drawnRow(page);
  assert.match(await row.textContent(), /^Parent/, 'the field is named Parent');
  const link = row.getByRole('link', { name: 'Checkout redesign' });
  assert.equal(await link.getAttribute('href'), `/items/${CHECKOUT.id}`, 'the tree parent opens');
  assert.doesNotMatch(await row.textContent(), /›/, 'a tree parent names no other place');
  assert.deepEqual(errors(), []);
});

test('chromium: an epic names its initiative in another place with its hub and collection (UC-WRK-48 check 1, scene #s7)', async (t) => {
  const { page, errors } = await opened(t, CHECKOUT.id);
  const row = await drawnRow(page);
  const link = row.getByRole('link', { name: /Faster checkout everywhere/ });
  assert.equal(await link.getAttribute('href'), `/items/${INITIATIVE_ID}`, 'the parent in another place opens');
  await row.getByText('Portfolio › Initiatives 2027').waitFor({ timeout: 5_000 });
  assert.deepEqual(errors(), []);
});

test('chromium: a parent the reader may not read is Not available, with no link and no id (UC-WRK-48 check 2, P-05)', async (t) => {
  const { page, errors } = await opened(t, PAYMENT.id);
  const row = await drawnRow(page);
  assert.equal((await row.textContent()).replace(/\s+/g, ' ').trim(), 'Parent Not available', 'nothing but the two words');
  assert.equal(await row.getByRole('link').count(), 0, 'no link');
  assert.doesNotMatch(await page.content(), new RegExp(UNREAD_ID), 'no id of the parent anywhere');
  assert.deepEqual(errors(), []);
});

test('chromium: a trashed parent in another place reads as trashed (UC-WRK-48 check 4)', async (t) => {
  const { page, errors } = await opened(t, OLD.id);
  const row = await drawnRow(page);
  await row.getByRole('link', { name: /Faster checkout everywhere/ }).waitFor({ timeout: 5_000 });
  assert.match(await row.textContent(), /in the trash/, 'said in words');
  assert.deepEqual(errors(), []);
});
