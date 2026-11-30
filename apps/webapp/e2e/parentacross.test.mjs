// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A parent in another place, opened (scene #s7): UC-WRK-48 checks 1, 2 and 4. The field *Parent* is
// one field for the tree parent and the parent in another place; the second names its hub and
// collection and opens the parent; a parent the reader may not read is *Not available*, with no
// link and no id; a trashed parent reads as trashed, one on a hidden level with the hidden mark.
// The server's halves are proven by `test/integration/part_of_doors_test.go`. *Change level* (UC-WRK-47 check 11) offers the other
// levels of the entry's shape, writes the one chosen, says a refusal by the levels' names, and
// offline is disabled with its reason beside it; the server's half is `ChangeEntryLevel_test.go`.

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
const VEILED = entry('05', 'Veiled checkout', 'epic', {
  part_of: { id: INITIATIVE_ID, available: true, title: 'Faster checkout everywhere', collection_id: INITIATIVES.id, hub_id: PORTFOLIO.id, type: 'TASK', level: 'initiative', trashed: false, hidden: true },
});
const ENTRIES = [CHECKOUT, PAYMENT, OLD, STORY, VEILED];

async function opened(t, entryId, { onLevel } = {}) {
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS'],
    answer: (method, path, query, body) => {
      const moved = /^\/items\/([^/]+)\/level$/.exec(path);
      if (moved && method === 'PUT' && onLevel) return onLevel(ENTRIES.find((each) => each.id === moved[1]), body);
      if (method !== 'GET') return undefined;
      if (path === '/levels') return { json: { data: LEVELS, release_waiting: false } };
      if (path === `/containers/${APP.id}`) return { json: APP };
      if (path === '/containers' && query.get('parent_id') === APP.parent_id) return { json: { data: [APP], items: [], page: { next_cursor: null, has_more: false } } };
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

test('chromium: a parent in another place on a hidden level reads with the hidden mark (UC-WRK-48 check 4)', async (t) => {
  const { page, errors } = await opened(t, VEILED.id);
  const row = await drawnRow(page);
  await row.getByRole('link', { name: /Faster checkout everywhere/ }).waitFor({ timeout: 5_000 });
  assert.match(await row.textContent(), /hidden here/, 'said in words');
  assert.doesNotMatch(await row.textContent(), /in the trash/, 'and nothing else');
  assert.deepEqual(errors(), []);
});

/** The level's row, asserted drawn. */
async function levelRow(page) {
  const row = page.locator('[data-detail="level"]');
  await row.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await row.count(), 1, 'the entry shows its level');
  return row;
}

test('chromium: Change level offers the other levels of its shape and writes the one chosen (UC-WRK-47 check 11, scene #s7)', async (t) => {
  const story = { ...STORY };
  ENTRIES[3] = story;
  t.after(() => { ENTRIES[3] = STORY; });
  const { page, written, errors } = await opened(t, STORY.id, {
    onLevel: (entry, body) => {
      Object.assign(entry, { level: body.level, version: entry.version + 1 });
      return { json: entry };
    },
  });
  const row = await levelRow(page);
  assert.match(await row.textContent(), /^Level\s*Story/, 'the level by its name');
  await row.getByRole('button', { name: 'Change level' }).click();
  const menu = page.getByRole('menu');
  assert.deepEqual((await menu.getByRole('menuitem').allTextContents()).map((each) => each.trim()), ['Epic'], 'the other level of its shape on the ladder, no Sub-task');
  await page.keyboard.press('Enter');
  await page.waitForFunction(() => document.querySelector('[data-detail="level"]')?.textContent?.includes('Epic'), null, { timeout: 5_000 }).catch(() => {});
  assert.deepEqual(written.filter((each) => each.path.endsWith('/level')), [{ method: 'PUT', path: `/items/${STORY.id}/level`, body: { level: 'epic' } }], 'the write names the level by its key');
  assert.match(await row.textContent(), /Epic/, 'the screen shows the new level');
  assert.deepEqual(errors(), []);
});

test('chromium: a level change refused names the levels, not their keys (UC-WRK-47 check 11)', async (t) => {
  const { page } = await opened(t, STORY.id, {
    onLevel: () => ({ status: 422, contentType: 'application/problem+json', json: { status: 422, code: 'validation_failed', detail_code: 'items.level_refuses_children', params: { level: 'epic', child_level: 'sub_task' } } }),
  });
  const row = await levelRow(page);
  await row.getByRole('button', { name: 'Change level' }).click();
  await page.getByRole('menuitem', { name: 'Epic' }).click();
  const alert = page.getByRole('alert').filter({ hasText: 'below it' });
  await alert.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.match(await alert.textContent().catch(() => ''), /^Epic does not allow Sub-task below it/, 'the refusal in the levels\' names');
});

test('chromium: offline Change level is disabled and says why beside it; nothing is sent (UC-WRK-47 check 11, scene #s7)', async (t) => {
  const { page, written } = await opened(t, STORY.id, { onLevel: () => ({ json: STORY }) });
  const row = await levelRow(page);
  await page.context().setOffline(true);
  const why = row.getByText('Changing a level needs a connection.', { exact: false });
  await why.waitFor({ timeout: 10_000 }).catch(() => {});
  assert.equal((await why.textContent().catch(() => '')).trim(), 'Changing a level needs a connection. Nothing changed — try again once you are back online.', 'the reason as text beside it');
  const button = row.getByRole('button', { name: 'Change level' });
  assert.equal(await button.getAttribute('aria-disabled'), 'true');
  const described = await button.evaluate((each) => document.getElementById(each.getAttribute('aria-describedby') ?? '')?.textContent?.trim());
  assert.equal(described, 'Changing a level needs a connection. Nothing changed — try again once you are back online.', 'the button is described by that text');
  await button.focus();
  await page.keyboard.press('Enter');
  assert.equal(await page.getByRole('menu').count(), 0, 'no menu opens');
  assert.deepEqual(written.filter((each) => each.path.endsWith('/level')), []);
  await page.context().setOffline(false);
});
