// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// One mark for an entry on every surface (scenes #s5, #s6, #s7): a hub whose ladder offers the type
// `initiative` (its own rocket in violet, standing on its shape's level, no `level_key`) on the
// level `initiatives`, whose own symbol is the compass - a fixture where the type's mark and the
// level's differ, so a surface that drew the level's would show. The list of initiatives' row (#s8), the board's card, the
// mark before the entry's title and its key carry the same symbol and colour, and the level in
// *Details* the same colour; none is a colour picked from the level's key.
// No use case check: it holds that an entry's level and type draw one mark on every surface.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { BUCKETS, SCRUM_APP, chooseView } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const system = (key, shape, rank) => ({
  key, shape, system: true, name: null, plural_name: null, translations: {}, icon: 'tag', rank, children: [],
  standalone: true, nests: 0, board: false, hub_id: null, archived: false, version: 0,
});
const LEVELS = [
  { ...system('initiatives', 'TASK', 0), system: false, name: 'Initiative', plural_name: 'Initiatives', icon: 'compass', board: true, version: 1 },
  system('task', 'TASK', 1), system('work_package', 'WORK_PACKAGE', 2), system('activity', 'ACTIVITY', 3),
];
const typeBase = { completable: true, workflow: false, record: false, schedulable: true, estimable: false, allowed_children: [], archived: false, version: 1, hub_id: null, level_key: null };
const TYPES = [
  { ...typeBase, key: 'task', level: 'TASK', system: true, name: null, icon: 'square-check', color_token: 'slate', position: 0, version: 0 },
  { ...typeBase, key: 'initiative', level: 'TASK', system: false, name: 'Initiative', icon: 'rocket', color_token: 'violet', position: 1 },
];
const APP = {
  ...SCRUM_APP, name: 'Initiatives',
  structure: {
    ...SCRUM_APP.structure,
    settings: {
      ...SCRUM_APP.structure.settings,
      ladder: [{ key: 'initiatives', shape: 'TASK', name: 'Initiative', plural_name: 'Initiatives', children: [], standalone: true, nests: 0, board: true, entry_types: ['initiative'] }],
    },
  },
};
const INITIATIVE = {
  id: '01a0e2e0-0000-7000-8000-000000004c01', type: 'TASK', level: 'initiatives', entry_type: 'initiative', title: 'Enter the Austrian market',
  collection_id: APP.id, parent_id: null, depth: 0, order_key: 'a0', version: 1, number: 1, completion: { is_completed: false },
  labels: [], label_ids: [], bucket_id: BUCKETS[0].id,
};
const empty = { next_cursor: null, has_more: false };

async function walked(t) {
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS'],
    width: 1440,
    answer: (method, path, query, body) => {
      if (path === '/levels' && method === 'GET') return { json: { data: LEVELS, release_waiting: false } };
      if (path === '/entry-types' && method === 'GET') return { json: { data: TYPES } };
      if (path === `/containers/${APP.id}` && method === 'GET') return { json: APP };
      if (path === '/containers' && query.get('parent_id') === APP.parent_id) return { json: { data: [APP], items: [], page: empty } };
      if (path === `/items/${INITIATIVE.id}` && method === 'GET') return { json: INITIATIVE };
      // The portfolio's list of initiatives (#s8) reads its entries with their progress.
      if (path === '/items' && method === 'GET' && query.get('collection_id') === APP.id) return { json: { data: [{ ...INITIATIVE, progress: { done: 0, total: 0 } }], page: empty } };
      if (path === '/items:query' && body?.scope?.container_id === APP.id) {
        if (body.group_by?.field === 'bucket_id') {
          const groups = BUCKETS.map((bucket, n) => ({ key: bucket.id, head: null, count: null, data: n === 0 ? [INITIATIVE] : [], page: empty }));
          return { json: { data: [], groups, groups_page: empty, page: empty, total: null } };
        }
        return { json: { data: [INITIATIVE], groups: [], page: empty, total: 1 } };
      }
      return undefined;
    },
  });
  t.after(walk.close);
  return walk;
}

/** A tile's colour and the symbol it draws, read the way the person sees them: its token and its glyph. */
const tileOf = async (tile) => {
  await tile.waitFor({ timeout: 10_000 });
  return tile.evaluate((element) => ({ token: element.getAttribute('data-token'), glyph: element.querySelector('svg')?.innerHTML ?? '' }));
};

test('chromium: an initiative wears one symbol and one colour on its row, its card, its head, its key and its level', async (t) => {
  const { page, errors } = await walked(t);
  await page.goto(`${served.origin}/collections/${APP.id}`);
  await page.getByText(INITIATIVE.title).first().waitFor({ timeout: 10_000 });
  const row = await tileOf(page.locator('li', { hasText: INITIATIVE.title }).locator('.tile').first());

  await chooseView(page, 'Board');
  const card = await tileOf(page.locator('article.card', { hasText: INITIATIVE.title }).locator('.tile').first());

  await page.goto(`${served.origin}/items/${INITIATIVE.id}`);
  await page.getByRole('heading', { name: INITIATIVE.title }).first().waitFor({ timeout: 10_000 });
  const head = await tileOf(page.locator('[data-title-mark] .tile').first());
  const key = await tileOf(page.locator('.key .tile').first());
  const level = await page.locator('[data-detail="level"] .level-chip').first().getAttribute('data-token');

  assert.equal(row.token, 'violet', 'the row wears the type\'s colour, not one picked from the level\'s key');
  for (const [name, seen] of Object.entries({ card, head, key })) {
    assert.equal(seen.token, row.token, `the ${name} wears the row's colour`);
    assert.equal(seen.glyph, row.glyph, `the ${name} draws the row's symbol`);
  }
  assert.equal(level, 'violet', 'the level in Details wears the same colour');
  assert.deepEqual(errors(), []);
});
