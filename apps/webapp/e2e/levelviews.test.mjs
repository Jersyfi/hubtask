// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A view of one level, and everything as a tree (scenes #s5 and #s6): UC-WRK-49 check 1 and the
// filter chip of UC-WRK-47 check 7. The panel's *Show* offers the collection's ladder by the
// levels' plural names and *Everything as a tree*; a level chosen is the query's `level` leaf,
// sent as such and named by the chip over the list; the tree is the line without one, opened.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { COLLECTION } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const level = (key, shape, name, plural, extra = {}) => ({
  key, shape, system: false, name, plural_name: plural, translations: {}, icon: 'flag', rank: 0,
  children: [], standalone: false, nests: 0, board: false, hub_id: null, archived: false, version: 1, ...extra,
});
const LEVELS = [
  level('epic', 'TASK', 'Epic', 'Epics', { standalone: true, children: ['story'] }),
  level('story', 'TASK', 'Story', 'Stories', { standalone: true, children: ['sub_task'], board: true }),
  level('sub_task', 'WORK_PACKAGE', 'Sub-task', 'Sub-tasks'),
].map((each, rank) => ({ ...each, rank }));
const LADDER = [
  { key: 'epic', shape: 'TASK', name: null, standalone: true, nests: 0, board: false },
  { key: 'story', shape: 'TASK', name: null, standalone: true, nests: 0, board: true },
  { key: 'sub_task', shape: 'WORK_PACKAGE', name: null, standalone: false, nests: 0, board: false },
];
const APP = {
  ...COLLECTION, name: 'App development',
  structure: {
    preset: null,
    settings: {
      levels: [{ type: 'TASK', name: null }, { type: 'WORK_PACKAGE', name: null }], fields: { TASK: { capabilities: ['COMPLETION'] }, WORK_PACKAGE: { capabilities: ['COMPLETION'] } },
      ladder: LADDER, views: { offered: ['LIST_COLLAPSED', 'LIST_EXPANDED', 'KANBAN'], default: 'LIST_COLLAPSED' }, counts: { figure: 'OPEN', field_key: null },
      completion: 'MANUAL', capture: [], celebration: 'ALL', automation: [],
    },
    sources: { levels: 'COLLECTION' }, locks: {}, counts_clipped: null,
  },
};
const entry = (n, title, levelKey, extra = {}) => ({
  id: `01a0e2e0-0000-7000-8000-0000000049${n}`, type: levelKey === 'sub_task' ? 'WORK_PACKAGE' : 'TASK', level: levelKey, title,
  collection_id: APP.id, parent_id: null, depth: 0, order_key: `a${n}`, version: 1, number: Number(n), completion: { is_completed: false },
  labels: [], label_ids: [], ...extra,
});
const CHECKOUT = entry('01', 'Checkout redesign', 'epic');
const OFFLINE = entry('02', 'Offline mode', 'epic');
const STORIES = [
  entry('11', 'Pay with a saved card', 'story', { parent_id: CHECKOUT.id, depth: 1 }),
  entry('12', 'Queue changes while offline', 'story', { parent_id: OFFLINE.id, depth: 1 }),
  entry('13', 'Update the store screenshots', 'story'),
];
const page = (data) => ({ json: { data, groups: [], page: { next_cursor: null, has_more: false }, total: data.length } });
/** The level a read asks for: the `level` leaf of its filter, alone or under an and. */
const levelOf = (filter) => {
  if (!filter) return undefined;
  if (filter.field === 'level') return filter.value;
  return (filter.nodes ?? []).map(levelOf).find(Boolean);
};

async function collection(t, { width = 1440, height = 900, isMobile = false } = {}) {
  const browser = await sharedChromium(t);
  const reads = [];
  const walk = await productWalk(browser, {
    modules: ['WORKFLOWS'], width, height, isMobile,
    answer: (method, path, query, body) => {
      if (path === '/levels' && method === 'GET') return { json: { data: LEVELS, release_waiting: false } };
      if (path === `/containers/${APP.id}` && method === 'GET') return { json: APP };
      if (path === '/containers' && query.get('parent_id') === APP.parent_id) return { json: { data: [APP], items: [], page: { next_cursor: null, has_more: false } } };
      if (path === '/items:query' && body?.scope?.container_id === APP.id) {
        reads.push(body);
        const chosen = levelOf(body.filter);
        if (chosen === 'story') return page(STORIES);
        return page([CHECKOUT, OFFLINE, STORIES[2]]);
      }
      return undefined;
    },
  });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}/collections/${APP.id}`);
  await walk.page.getByText('Checkout redesign').first().waitFor({ timeout: 10_000 });
  return { ...walk, reads };
}

test('chromium: a view shows one chosen level, sent as the query\'s level, and the chip names it; the tree is the line without one, by the keyboard (UC-WRK-49 check 1, UC-WRK-47 check 7)', async (t) => {
  const { page, reads, errors } = await collection(t);
  await page.locator('[data-opener="view"]:visible').click();
  const show = page.getByRole('group', { name: 'Show', exact: true });
  await show.waitFor({ timeout: 5_000 });
  const radios = await show.getByRole('radio').evaluateAll((inputs) => inputs.map((input) => [input.labels[0]?.textContent.trim(), input.checked]));
  assert.deepEqual(radios, [['Epics', false], ['Stories', false], ['Sub-tasks', false], ['Everything as a tree', true]], 'the ladder by its plurals, then the tree, which a line without a level is');

  const before = reads.length;
  await show.getByRole('radio', { name: 'Stories' }).focus();
  await page.keyboard.press('Space');
  await page.getByRole('link', { name: 'Queue changes while offline', exact: true }).waitFor({ timeout: 5_000 });
  const asked = reads.slice(before).find((body) => levelOf(body.filter) === 'story');
  assert.ok(asked, 'the read asks for the stories');
  assert.deepEqual(asked.filter, { field: 'level', op: 'EQ', value: 'story' });
  assert.equal(asked.scope.include_descendants, false, 'the collection\'s list; the server reads the level at every depth');
  assert.equal(await show.getByRole('radio', { name: 'Stories' }).isChecked(), true);
  assert.equal(await page.getByRole('link', { name: 'Checkout redesign', exact: true }).count(), 0, 'an epic is not a story');
  // The chip over the list names the level, not its key.
  const chips = page.locator('[data-query-chips]');
  assert.equal((await chips.locator('li > span').allTextContents()).join('|'), 'level: Stories');
  assert.equal(await page.locator('[data-view-line]').textContent(), 'level: story', 'the line keeps the key the server compares');

  // Everything as a tree takes the level out and opens the list.
  const tree = reads.length;
  await show.getByRole('radio', { name: 'Everything as a tree' }).focus();
  await page.keyboard.press('Space');
  await page.getByRole('link', { name: 'Checkout redesign', exact: true }).waitFor({ timeout: 5_000 });
  // The top entries were read before, so the copy answers them without a second request.
  assert.equal(reads.slice(tree).filter((body) => levelOf(body.filter) !== undefined).length, 0, 'nothing asks for a level');
  assert.equal(await page.locator('[data-view-line]').count(), 0, 'the line holds nothing');
  assert.equal(await chips.count(), 0, 'no chip without a condition');
  assert.equal(await page.locator('[data-layout="LIST_EXPANDED"]').getAttribute('aria-pressed'), 'true', 'the tree is the opened list');
  assert.deepEqual(errors(), []);
});

test('chromium: 390 × 844 — Show is a page of the sheet that names what is shown (UC-WRK-49 check 1)', async (t) => {
  const { page, reads } = await collection(t, { width: 390, height: 844, isMobile: true });
  // A phone reaches the panel from *Filter* on the chip's line.
  await page.locator('[data-opener="filter"]').click();
  await page.locator('[data-opener="view"]:visible').click();
  const opener = page.locator('[data-view-page="show"]');
  assert.equal((await opener.textContent()).trim(), 'Show: Everything as a tree');
  await opener.click();
  const asked = page.waitForRequest((request) => request.url().endsWith('/items:query') && levelOf(request.postDataJSON()?.filter) === 'sub_task', { timeout: 5_000 });
  await page.getByRole('radio', { name: 'Sub-tasks' }).check();
  await asked;
  assert.ok(reads.some((body) => levelOf(body.filter) === 'sub_task'), 'the read asks for the sub-tasks');
});
