// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A board beside the plain list (scene #s10c 1 and 2): UC-WRK-50 check 2. The view bar's ＋ offers
// every layout on a list without columns; choosing one writes a saved view of the collection, for
// the reader or, with the right to shape, for everyone, and opens it. A board added to the plain
// list is grouped by open and done and gives the list no columns. A reader who may not shape the
// place sees no For everyone (P-05).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, GROCERIES, GROCERY_ITEMS, MANIFEST, PAGE, resetGroceries } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const done = { next_cursor: null, has_more: false };
/** The list's entries grouped by done, as the server answers a board's read. */
function byDone() {
  const groups = ['false', 'true'].map((key) => {
    const held = GROCERY_ITEMS.filter((row) => String(row.completion?.is_completed === true) === key);
    return { key, head: null, count: held.length, data: held, page: done };
  });
  return { json: { data: [], groups, page: done, total: GROCERY_ITEMS.length } };
}

/** The grocery list, a list without columns, its saved views kept by the walk; `role` the reader's. */
async function plainList(t, { role = 'OWNER', width = 1440 } = {}) {
  resetGroceries();
  const browser = await sharedChromium(t);
  const saved = [];
  const walk = await productWalk(browser, {
    modules: [], width, height: 900,
    // The server declares done groupable (`view/Field.go`); the shared manifest leaves it out.
    manifest: { query_fields: [...MANIFEST.query_fields, { field: 'is_completed', operators: ['EQ'], sortable: false, groupable: true, nullable: false }] },
    answer: (method, path, query, body) => {
      if (path === `/containers/${GROCERIES.id}/buckets`) return { json: [] };
      if (path === '/views' && method === 'GET') return { json: saved };
      if (path === '/views' && method === 'POST') {
        const view = {
          id: `01a0e2e0-0000-7000-8000-0000000019a${saved.length + 1}`, key: `view_${saved.length + 1}`,
          scope_type: body.scope_type, scope_id: body.scope_id, owner_id: ACCOUNT.id, name: body.name, layout: body.layout,
          query: body.query, grouping: body.grouping ?? {}, visible_fields: body.visible_fields ?? [], sharing: body.sharing ?? 'PRIVATE',
          queue: false, queue_position: null, version: 1,
        };
        saved.push(view);
        return { status: 201, json: view };
      }
      if (path === '/items:query' && body?.scope?.container_id === GROCERIES.id && body.group_by?.field === 'is_completed') return byDone();
      if (path === '/memberships' && role !== 'OWNER') {
        const rows = query.get('scope_type') === 'TENANT' ? [{ id: 'm0', scope_type: 'TENANT', account_id: ACCOUNT.id, role }] : [];
        return { json: { ...PAGE, data: rows, grantable_roles: [] } };
      }
      return undefined;
    },
  });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}/collections/${GROCERIES.id}`);
  const bar = walk.page.getByRole('navigation', { name: GROCERIES.name });
  await bar.getByRole('link', { name: 'List' }).waitFor({ timeout: 10_000 });
  return { ...walk, bar, saved };
}

/** The ＋ opened: its menu, or a failed assertion where the bar draws no menu at the ＋. */
async function openAdd(page, bar) {
  const plus = bar.getByRole('button', { name: 'Add a view' });
  assert.equal(await plus.count(), 1, `the bar offers no ＋ named Add a view: ${await bar.innerText()}`);
  await plus.click();
  const menu = page.getByRole('dialog', { name: 'Add a view' });
  await menu.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await menu.count(), 1, 'the ＋ opened no menu Add a view');
  return menu;
}

test('chromium: the ＋ of a plain list offers every layout and adds a board grouped by open and done, for me (UC-WRK-50 check 2)', async (t) => {
  const { page, bar, written, errors } = await plainList(t);
  const menu = await openAdd(page, bar);
  const layouts = await menu.locator('[data-layout]').evaluateAll((rows) => rows.map((row) => row.textContent.trim()));
  assert.deepEqual(layouts, ['List', 'Board', 'Timeline', 'Calendar', 'Tree'], 'the ＋ offers every layout in the scene\'s order');
  const forMe = menu.getByRole('radio', { name: 'For me' });
  assert.equal(await forMe.count(), 1, 'the ＋ asks for whom the view is');
  assert.equal(await forMe.getAttribute('aria-checked'), 'true', 'For me is the first answer');

  await menu.getByRole('button', { name: 'Board' }).click();
  await page.waitForURL(/\?view=/, { timeout: 5_000 }).catch(() => {});
  const created = written.find((each) => each.method === 'POST' && each.path === '/views');
  assert.ok(created, `no view was written: ${JSON.stringify(written)}`);
  assert.equal(created.body.scope_type, 'COLLECTION');
  assert.equal(created.body.scope_id, GROCERIES.id);
  assert.equal(created.body.name, 'Board');
  assert.equal(created.body.layout, 'KANBAN');
  assert.equal(created.body.sharing, 'PRIVATE');
  assert.equal(created.body.grouping?.field, 'is_completed', 'a board on a list without columns is grouped by open and done');
  assert.equal(created.body.query?.scope_container_id, GROCERIES.id);

  // The board stands in the bar beside the list, opened, with Open and Done; the list keeps no columns.
  const board = bar.getByRole('link', { name: 'Board' });
  await board.waitFor({ timeout: 5_000 });
  assert.equal(await board.getAttribute('aria-current'), 'page', 'the added board is the view shown');
  assert.equal(await bar.getByRole('link', { name: 'List' }).count(), 1, 'the list stays in the bar');
  for (const name of ['Open', 'Done']) await page.getByRole('region', { name, exact: true }).waitFor({ timeout: 5_000 });
  assert.equal(written.filter((each) => each.path.includes('buckets') || each.path.includes('columns')).length, 0, 'the list gets no columns');
  // Under the board, the line that says the list has no columns of its own (#s10c 2).
  assert.equal(
    await page.getByRole('note').filter({ hasText: 'This list has no columns of its own. The board shows whether an entry is done.' }).count(), 1,
    'the board says the list has no columns of its own',
  );
  assert.deepEqual(errors(), []);
});

test('chromium: with the right to shape, For everyone adds a timeline the place shares (UC-WRK-50 check 2)', async (t) => {
  const { page, bar, written, errors } = await plainList(t);
  const menu = await openAdd(page, bar);
  const everyone = menu.getByRole('radio', { name: 'For everyone' });
  assert.equal(await everyone.count(), 1, 'a reader who shapes the place is offered For everyone');
  await everyone.click();
  await menu.getByRole('button', { name: 'Timeline' }).click();
  await page.waitForURL(/\/timeline/, { timeout: 5_000 }).catch(() => {});
  const created = written.find((each) => each.method === 'POST' && each.path === '/views');
  assert.ok(created, `no view was written: ${JSON.stringify(written)}`);
  assert.deepEqual([created.body.name, created.body.layout, created.body.sharing], ['Timeline', 'TIMELINE', 'SCOPE']);
  assert.match(page.url(), new RegExp(`/collections/${GROCERIES.id}/timeline\\?view=`), 'the timeline opens');
  assert.deepEqual(errors(), []);
});

test('chromium: a reader who may not shape the place sees no For everyone and adds for themselves (UC-WRK-50 checks 2 and 11)', async (t) => {
  const { page, bar, written, errors } = await plainList(t, { role: 'MEMBER' });
  const menu = await openAdd(page, bar);
  assert.equal(await menu.getByRole('button', { name: 'Tree' }).count(), 1, 'every layout is offered to a member');
  assert.equal(await menu.getByRole('radio', { name: 'For everyone' }).count(), 0, 'no For everyone without the right to shape');
  assert.equal(await menu.getByText('Only you see the views you add here.').count(), 1, 'the menu says for whom the view is');
  await menu.getByRole('button', { name: 'Tree' }).click();
  await bar.getByRole('link', { name: 'Tree' }).waitFor({ timeout: 5_000 }).catch(() => {});
  const created = written.find((each) => each.method === 'POST' && each.path === '/views');
  assert.ok(created, `no view was written: ${JSON.stringify(written)}`);
  assert.deepEqual([created.body.name, created.body.layout, created.body.sharing], ['Tree', 'LIST_EXPANDED', 'PRIVATE']);
  assert.deepEqual(errors(), []);
});
