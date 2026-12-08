// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// OKR's view by goal (UC-WRK-49 check 8; concept §6 "plus by goal"): a view that groups by `goals`
// opens as a list the server groups by the goals its entries serve. Each group is named by its
// goal's title as the goal list answers it, an entry that serves two goals stands once, in its
// first, and the entries that serve none come last under *Without a goal*. Where Goals is off the
// list offers no grouping by goal (`listview.test.ts`).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, COLLECTION, ITEMS, PAGE } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const GROW = { id: '01a0e2e0-0000-7000-8000-0000000013a1', title: 'Grow revenue in the north' };
const FASTER = { id: '01a0e2e0-0000-7000-8000-0000000013a2', title: 'Ship every month' };
const VIEW = {
  id: '01a0e2e0-0000-7000-8000-0000000013b1', key: 'by_goal', scope_type: 'HUB', scope_id: COLLECTION.parent_id,
  owner_id: ACCOUNT.id, name: 'By goal', layout: 'LIST_EXPANDED', query: { scope_container_id: COLLECTION.parent_id },
  grouping: { field: 'goals' }, visible_fields: [], sharing: 'PLACE', queue: false, queue_position: null, version: 1,
};
const done = { next_cursor: null, has_more: false };

/** The collection with the view, its goals and its entries grouped by the server. */
async function byGoal(t, modules) {
  const browser = await sharedChromium(t);
  const [first, both, none, second] = ITEMS;
  const walk = await productWalk(browser, {
    modules, width: 1440, height: 900,
    answer: (method, path, query, body) => {
      if (path === '/views' && method === 'GET') return { json: [VIEW] };
      if (path === '/goals' && method === 'GET') {
        return { json: { ...PAGE, data: [GROW, FASTER].map((goal) => ({ ...goal, status: 'ON_TRACK', progress: 0.5, key_results: [] })) } };
      }
      if (path === '/items:query' && body?.group_by?.field === 'goals') {
        const groups = [
          { key: GROW.id, head: null, count: null, data: [first, both], page: done },
          { key: FASTER.id, head: null, count: null, data: [both, second], page: done },
          { key: null, head: null, count: null, data: [none], page: done },
        ];
        return { json: { data: [], groups, groups_page: done, page: done, total: null } };
      }
      return undefined;
    },
  });
  t.after(walk.close);
  return { ...walk, first, both, none, second };
}

test('chromium: the view by goal lists each goal\'s entries under its title, an entry once, the rest without a goal', async (t) => {
  const { page, written, errors, first, both, none, second } = await byGoal(t, ['WORKFLOWS', 'GOALS']);
  await page.goto(`${served.origin}/collections/${COLLECTION.id}?view=${VIEW.id}`);
  const heads = page.locator('h2.group-head .group-name');
  await heads.filter({ hasText: 'Without a goal' }).waitFor({ timeout: 15_000 });

  assert.deepEqual(
    (await heads.allInnerTexts()).map((each) => each.trim()),
    [GROW.title, FASTER.title, 'Without a goal'],
    'the groups are the goals by title in the server\'s order, then the entries without a goal',
  );
  const asked = written.find((each) => each.path === '/items:query' && each.body?.group_by?.field === 'goals');
  assert.ok(asked, 'the list is read grouped by goals');
  for (const entry of [first, both, none, second]) {
    assert.equal(await page.getByText(entry.title, { exact: true }).count(), 1, `${entry.title} stands once`);
  }
  const growCount = page.locator('h2.group-head').filter({ hasText: GROW.title }).locator('.group-count');
  assert.equal((await growCount.innerText()).trim(), '2', 'the first goal holds the entry that serves both');
  const fasterCount = page.locator('h2.group-head').filter({ hasText: FASTER.title }).locator('.group-count');
  assert.equal((await fasterCount.innerText()).trim(), '1', 'the second goal draws the shared entry no second time');
  assert.deepEqual(errors(), []);
});
