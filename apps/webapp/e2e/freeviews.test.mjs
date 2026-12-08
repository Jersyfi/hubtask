// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A board beside the plain list (scene #s10c 1 and 2): UC-WRK-50 check 2. The view bar's ＋ offers
// every layout on a list without columns; choosing one writes a saved view of the collection, for
// the reader or, with the right to shape, for everyone, and opens it. A board added to the plain
// list is grouped by open and done and gives the list no columns. A reader who may not shape the
// place sees no For everyone (P-05). Columns as the list's own structure (scene #s10d): UC-WRK-50
// check 4. The board's panel gives the list columns of its own stages, one of them meaning done,
// and takes them away again; the list and every view stay.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, COLLECTION, GROCERIES, GROCERY_ITEMS, MANIFEST, PAGE, resetGroceries } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';
import { chosenLabel } from './choose.mjs';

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

/** The list's entries grouped by their column, as the server answers a board of a list's columns. */
function byColumn(columns) {
  const groups = columns.map((column) => {
    const held = GROCERY_ITEMS.filter((row) => row.bucket_id === column.id);
    return { key: column.id, head: null, count: held.length, data: held, page: done };
  });
  return { json: { data: [], groups, page: done, total: GROCERY_ITEMS.length } };
}

const column = (n, name, isDone, order) => ({
  id: `01a0e2e0-0000-7000-8000-0000000019c${n}`, collection_id: GROCERIES.id, name, order_key: order,
  wip_limit: null, is_done_bucket: isDone, statuses: [], color_token: null, version: 1,
});

/**
 * The columns the walk's server keeps: `columns:add` makes Open and Done and places the entries,
 * `columns:remove` takes them off, and the columns' own writes rename, make and move them. `failing`
 * is the one write that is refused, a path's last part (`buckets` for a column made).
 */
function columnsServer(mode, failing) {
  const state = { mode, columns: mode === 'COLUMNS' ? [column(1, 'Open', false, 'a0'), column(2, 'Done', true, 'a1')] : [] };
  const refused = { status: 422, json: { type: 'about:blank', title: 'Refused', status: 422, code: 'validation.failed' } };
  state.answer = (method, path, body) => {
    const base = `/containers/${GROCERIES.id}`;
    if (path === base && method === 'GET') return { json: { ...GROCERIES, state_mode: state.mode } };
    if (path === `${base}/buckets` && method === 'GET') return { json: state.columns };
    if (path === `${base}/columns:add`) {
      state.columns = [column(1, 'Open', false, 'a0'), column(2, 'Done', true, 'a1')];
      for (const row of GROCERY_ITEMS) row.bucket_id = row.completion?.is_completed ? state.columns[1].id : state.columns[0].id;
      state.mode = 'COLUMNS';
      return { json: { ...GROCERIES, state_mode: 'COLUMNS' } };
    }
    if (path === `${base}/columns:remove`) {
      state.columns = [];
      for (const row of GROCERY_ITEMS) row.bucket_id = null;
      state.mode = 'NONE';
      return { json: { ...GROCERIES, state_mode: 'NONE' } };
    }
    if (path === `${base}/board:switch` && body?.dry_run) {
      return { json: { dry_run: true, level_before: state.mode, level_after: 'NONE', columns_created: 0, columns_removed: state.columns.length, entries_placed: GROCERY_ITEMS.length } };
    }
    if (path === `${base}/buckets` && method === 'POST') {
      if (failing === 'buckets') return refused;
      const made = column(state.columns.length + 1, body.name, body.is_done_bucket === true, `a${state.columns.length}`);
      state.columns = [...state.columns, made];
      return { status: 201, json: made };
    }
    const one = state.columns.find((each) => path.startsWith(`${base}/buckets/${each.id}`));
    if (one && path.endsWith(':reorder')) {
      const rest = state.columns.filter((each) => each !== one);
      const at = body.before_bucket_id ? rest.findIndex((each) => each.id === body.before_bucket_id) : rest.length;
      rest.splice(at, 0, one);
      state.columns = rest;
      return { json: one };
    }
    if (one && method === 'PATCH') {
      Object.assign(one, { name: body.name ?? one.name, version: one.version + 1 });
      return { json: one };
    }
    return undefined;
  };
  return state;
}

/** The grocery list, a list without columns, its saved views kept by the walk; `role` the reader's. */
async function plainList(t, { role = 'OWNER', width = 1440, columns, held = [] } = {}) {
  resetGroceries();
  const browser = await sharedChromium(t);
  const saved = [...held];
  const walk = await productWalk(browser, {
    modules: [], width, height: 900,
    // The server declares done groupable (`view/Field.go`); the shared manifest leaves it out.
    manifest: { query_fields: [...MANIFEST.query_fields, { field: 'is_completed', operators: ['EQ'], sortable: false, groupable: true, nullable: false }] },
    answer: (method, path, query, body) => {
      const kept = columns?.answer(method, path, body);
      if (kept) return kept;
      if (columns && path === '/items:query' && body?.scope?.container_id === GROCERIES.id && body.group_by?.field === 'bucket_id') return byColumn(columns.columns);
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

const heldView = (n, name, scopeType, scopeId) => ({
  id: `01a0e2e0-0000-7000-8000-0000000019b${n}`, key: `held_${n}`, scope_type: scopeType, scope_id: scopeId, owner_id: ACCOUNT.id,
  name, layout: 'KANBAN', query: { scope_container_id: scopeId }, grouping: {}, visible_fields: [], sharing: 'PRIVATE',
  queue: false, queue_position: null, version: 1,
});

test('chromium: the bar of a plain list holds its own and its hub\'s views, never the reader\'s views of other places (#s10c)', async (t) => {
  // `GET /views` answers the reader's own views wherever they live; the bar keeps this place's.
  const { bar } = await plainList(t, { held: [
    heldView(1, 'Shop by aisle', 'HUB', GROCERIES.parent_id),
    heldView(2, 'Board by epic', 'HUB', '01a0e2e0-0000-7000-8000-0000000019ff'),
    heldView(3, 'Sprint board', 'COLLECTION', '01a0e2e0-0000-7000-8000-0000000019fe'),
  ] });
  await bar.getByRole('link', { name: 'Shop by aisle' }).waitFor({ timeout: 10_000 });
  assert.equal(await bar.getByRole('link', { name: 'Board by epic' }).count(), 0, 'an own view of another hub is not in this bar');
  assert.equal(await bar.getByRole('link', { name: 'Sprint board' }).count(), 0, 'an own view of another list is not in this bar');
});

test('chromium: an entry opened beside a saved view keeps the view, and closing it returns to the view (#s10c)', async (t) => {
  const view = { ...heldView(4, 'Shopping round', 'COLLECTION', GROCERIES.id), layout: 'LIST_COLLAPSED' };
  const { page, bar, errors } = await plainList(t, { held: [view] });
  await page.goto(`${served.origin}/collections/${GROCERIES.id}?view=${view.id}`);
  const tab = bar.getByRole('link', { name: 'Shopping round' });
  await tab.waitFor({ timeout: 10_000 });
  await page.getByRole('link', { name: 'apples' }).click();
  await page.getByRole('complementary', { name: 'apples' }).waitFor({ timeout: 5_000 });
  const opened = new URL(page.url()).searchParams;
  assert.deepEqual([opened.get('view'), opened.get('item')], [view.id, GROCERY_ITEMS[0].id], 'opening an entry dropped the view from the address');
  assert.equal(await tab.getAttribute('aria-current'), 'page', 'the bar left the view while an entry is open');
  await page.keyboard.press('Escape');
  await page.getByRole('complementary', { name: 'apples' }).waitFor({ state: 'hidden', timeout: 5_000 });
  assert.equal(new URL(page.url()).search, `?view=${view.id}`, 'closing the pane left the view');
  assert.equal(await tab.getAttribute('aria-current'), 'page');
  assert.deepEqual(errors(), []);
});

// A board's saved view is drawn as a board however the address reaches it: by a link opened
// fresh, and by a move inside the app from another collection - never as the device's list.
test('chromium: a saved board opened by a deep link or a move from another collection draws as a board', async (t) => {
  const view = { ...heldView(5, 'Round by done', 'COLLECTION', GROCERIES.id), grouping: { field: 'is_completed' } };
  const { page, bar, errors } = await plainList(t, { held: [view], columns: columnsServer('NONE') });
  const isBoard = async (how) => {
    await bar.getByRole('link', { name: 'Round by done' }).waitFor({ timeout: 10_000 });
    for (const name of ['Open', 'Done']) await page.getByRole('region', { name, exact: true }).waitFor({ timeout: 5_000 }).catch(() => assert.fail(`${how}: the board's ${name} is not drawn`));
    assert.equal(await page.getByRole('link', { name: 'apples' }).first().isVisible(), true, `${how}: the board holds no entries`);
  };
  await page.goto(`${served.origin}/collections/${GROCERIES.id}?view=${view.id}`);
  await isBoard('a deep link');
  await page.goto(`${served.origin}/collections/${COLLECTION.id}`);
  await page.getByRole('main').waitFor();
  await page.evaluate((path) => {
    history.pushState(null, '', path);
    dispatchEvent(new PopStateEvent('popstate'));
  }, `/collections/${GROCERIES.id}?view=${view.id}`);
  await isBoard('a move inside the app');
  assert.deepEqual(errors(), []);
});

// A view shown from the palette while the address opens another draws its layout on the screen
// only: when the address's view ends, the layout is the one this device opens the list with.
test('chromium: a view shown over an open saved view leaves the device\'s layout for the view\'s end', async (t) => {
  const list = { ...heldView(6, 'Shopping round', 'COLLECTION', GROCERIES.id), layout: 'LIST_COLLAPSED' };
  const board = { ...heldView(7, 'Round by done', 'COLLECTION', GROCERIES.id), grouping: { field: 'is_completed' } };
  const { page, bar, errors } = await plainList(t, { held: [list, board], columns: columnsServer('NONE') });
  const open = page.getByRole('region', { name: 'Open', exact: true });
  await page.goto(`${served.origin}/collections/${GROCERIES.id}?view=${list.id}`);
  await bar.getByRole('link', { name: 'Shopping round' }).waitFor({ timeout: 10_000 });
  await page.getByRole('link', { name: 'apples' }).first().waitFor({ timeout: 5_000 });
  assert.equal(await open.count(), 0, 'the list view drew a board');

  // ⌘K opens the palette, on a desk the bar's search field with its hits in a list under it.
  await page.keyboard.press('Meta+k');
  await page.keyboard.type('Show Round by done');
  await page.locator('#search-menu').getByRole('option', { name: /Show Round by done/u }).first().click();
  await open.waitFor({ timeout: 5_000 });

  await page.evaluate((path) => {
    history.pushState(null, '', path);
    dispatchEvent(new PopStateEvent('popstate'));
  }, `/collections/${GROCERIES.id}`);
  await page.getByRole('link', { name: 'apples' }).first().waitFor({ timeout: 5_000 });
  await open.waitFor({ state: 'detached', timeout: 5_000 }).catch(() => assert.fail('the view\'s end kept the layout of the view shown over it'));
  assert.deepEqual(errors(), []);
});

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

test('chromium: the ＋ of a plain list offers every layout and adds a board grouped by open and done, for me (UC-WRK-50 check 2, UC-WRK-05 check 11)', async (t) => {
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
  assert.equal(created.body.name, 'Board 2', 'the list\'s own Board keeps its name, so the one added is numbered');
  assert.equal(created.body.layout, 'KANBAN');
  assert.equal(created.body.sharing, 'PRIVATE');
  assert.equal(created.body.grouping?.field, 'is_completed', 'a board on a list without columns is grouped by open and done');
  assert.equal(created.body.query?.scope_container_id, GROCERIES.id);

  // The board stands in the bar beside the list, opened, with Open and Done; the list keeps no columns.
  const board = bar.getByRole('link', { name: 'Board 2', exact: true });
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
  assert.deepEqual([created.body.name, created.body.layout, created.body.sharing], ['Timeline 2', 'TIMELINE', 'SCOPE'], 'the list\'s own Timeline keeps its name');
  assert.match(page.url(), new RegExp(`/collections/${GROCERIES.id}/timeline\\?view=`), 'the timeline opens');
  assert.deepEqual(errors(), []);
});

test('chromium: a saved timeline opened is the bar\'s current view, not the Timeline (#s8)', async (t) => {
  const view = { ...heldView(5, 'Shopping roadmap', 'COLLECTION', GROCERIES.id), layout: 'TIMELINE' };
  const { page, bar, errors } = await plainList(t, { held: [view] });
  await page.goto(`${served.origin}/collections/${GROCERIES.id}?view=${view.id}`);
  await page.waitForURL(/\/timeline\?view=/, { timeout: 10_000 });
  const tab = bar.getByRole('link', { name: 'Shopping roadmap' });
  await tab.waitFor({ timeout: 10_000 });
  assert.equal(await tab.getAttribute('aria-current'), 'page', 'the view opened is not the current tab');
  assert.deepEqual(await bar.locator('[aria-current="page"]').allInnerTexts().then((all) => all.map((each) => each.trim())), ['Shopping roadmap'], 'one tab is current, the view');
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

/** The list's own Board, as the demo's list draws it (#s10c 2), and the view panel opened over it. */
async function boardPanel(page, bar) {
  const board = bar.getByRole('link', { name: 'Board', exact: true });
  await board.click({ timeout: 5_000 });
  await page.waitForURL(/layout=board/, { timeout: 5_000 });
  await page.locator('[data-opener="view"]:visible').click();
}

test('chromium: a plain list\'s own Board is grouped by Open and Done and says the list has no columns of its own (#s10c 2)', async (t) => {
  const columns = columnsServer('NONE');
  const { page, bar, written, errors } = await plainList(t, { columns });
  const board = bar.getByRole('link', { name: 'Board', exact: true });
  await board.click({ timeout: 5_000 });
  for (const name of ['Open', 'Done']) await page.getByRole('region', { name, exact: true }).waitFor({ timeout: 5_000 });
  await page.getByRole('note').filter({ hasText: 'This list has no columns of its own. The board shows whether an entry is done.' }).waitFor({ timeout: 5_000 });
  assert.equal(await page.getByText('Without column').count(), 0, 'no column of the list is drawn');
  assert.equal(await page.getByRole('button', { name: /Create column/ }).count(), 0, 'no column is offered on the board');
  assert.ok(written.some((each) => each.path === '/items:query' && each.body?.group_by?.field === 'is_completed'), 'the board asks for its entries by done');
  assert.equal(await board.getAttribute('aria-current'), 'page');
  assert.equal((await page.locator('[data-opener="view"]:visible').innerText()).trim(), 'View', 'the tab counts no change');
  assert.equal(written.filter((each) => each.method !== 'GET' && /\/(views|buckets|columns)/.test(each.path)).length, 0, 'no view and no column is written');
  assert.deepEqual(errors(), []);
});

const writesOf = (written, part) => written.filter((each) => each.method !== 'GET' && each.path.includes(part));

test('chromium: the board\'s panel gives a plain list columns of its own stages, one of them meaning done (UC-WRK-50 check 4, UC-WRK-05 check 11)', async (t) => {
  const columns = columnsServer('NONE');
  const { page, bar, written, errors } = await plainList(t, { columns });
  await boardPanel(page, bar);
  // The board's grouping is named as the scene's Group by names it, never by its key.
  assert.equal(await chosenLabel(page.getByLabel('Columns by')), 'Done');
  const give = page.getByRole('button', { name: /Give this list columns/ });
  await give.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await give.count(), 1, 'the board\'s panel offers Give this list columns');
  assert.match(await give.innerText(), /stages of your own/);
  await give.click();

  const dialog = page.getByRole('dialog', { name: 'Give this list columns?' });
  await dialog.waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByText('Stages of your own. One of them means done.').count(), 1);
  const names = await dialog.getByRole('textbox').evaluateAll((fields) => fields.map((field) => field.value));
  assert.deepEqual(names, ['To do', 'Waiting for someone', 'Done'], 'the dialog names three stages');
  const doneRadios = dialog.getByRole('radio', { name: 'means done' });
  assert.equal(await doneRadios.count(), 3, 'each stage can be the one that means done');
  assert.equal(await doneRadios.nth(2).isChecked(), true, 'Done means done');
  assert.equal(await dialog.getByText('The list and every view stay as they are.').count(), 1);
  assert.equal(await dialog.getByText('The columns can be taken away again. Every entry keeps whether it is done or open.').count(), 1);
  assert.deepEqual((await dialog.locator('footer').getByRole('button').allTextContents()).map((each) => each.trim()), ['Cancel', 'Add columns'], 'Cancel stands beside Add columns, as #s10d draws');
  // By the keyboard: the grip moves a stage, and each stage takes a name.
  await dialog.getByRole('button', { name: 'Move Waiting for someone' }).focus();
  await page.keyboard.press('Enter');
  await page.getByRole('menuitem', { name: 'Move up' }).click({ timeout: 5_000 });
  assert.deepEqual(await dialog.getByRole('textbox').evaluateAll((fields) => fields.map((field) => field.value)), ['Waiting for someone', 'To do', 'Done']);
  await dialog.getByRole('button', { name: 'Move To do' }).click({ timeout: 5_000 });
  await page.getByRole('menuitem', { name: 'Move up' }).click({ timeout: 5_000 });

  await dialog.getByRole('button', { name: 'Add columns' }).click({ timeout: 5_000 });
  await dialog.waitFor({ state: 'detached', timeout: 5_000 }).catch(() => {});
  if ((await dialog.count()) > 0) assert.fail(`the dialog stays open: ${await dialog.innerText({ timeout: 1_000 })}`);
  assert.equal(writesOf(written, '/columns:add').length, 1, 'columns:add made the columns');
  const [open, closed] = [column(1, 'Open', false, 'a0'), column(2, 'Done', true, 'a1')];
  const renamed = writesOf(written, `/buckets/${open.id}`).filter((each) => each.method === 'PATCH');
  assert.deepEqual(renamed.map((each) => each.body), [{ name: 'To do' }], 'the open column takes the first stage\'s name');
  assert.equal(writesOf(written, `/buckets/${closed.id}`).filter((each) => each.method === 'PATCH').length, 0, 'Done keeps its name');
  assert.deepEqual(written.filter((each) => each.method === 'POST' && each.path.endsWith('/buckets')).map((each) => each.body.name), ['Waiting for someone']);
  assert.deepEqual(columns.columns.map((each) => each.name), ['To do', 'Waiting for someone', 'Done'], 'the columns stand in the stages\' order');

  // Afterwards the board has the columns, Done carries means done; the list and every view stay.
  for (const name of ['To do', 'Waiting for someone', 'Done']) await page.getByRole('region', { name, exact: true }).first().waitFor({ timeout: 5_000 });
  const doneZone = page.locator(`[data-column-zone="${closed.id}"]`);
  assert.equal(await doneZone.getByText('means done', { exact: true }).count(), 1, 'Done carries means done');
  assert.equal(await bar.getByRole('link', { name: 'List' }).count(), 1, 'the list stays in the bar');
  assert.equal(written.filter((each) => each.path.startsWith('/views') && each.method !== 'GET').length, 0, 'no view is written');
  assert.deepEqual(errors(), []);
});

test('chromium: a write after columns:add that fails is named, and what was made stays (UC-WRK-50 check 4)', async (t) => {
  const columns = columnsServer('NONE', 'buckets');
  const { page, bar, written, errors } = await plainList(t, { columns });
  await boardPanel(page, bar);
  const give = page.getByRole('button', { name: /Give this list columns/ });
  await give.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await give.count(), 1, 'the board\'s panel offers Give this list columns');
  await give.click();
  const dialog = page.getByRole('dialog', { name: 'Give this list columns?' });
  await dialog.getByRole('button', { name: 'Add columns' }).click();
  const said = dialog.getByRole('alert');
  await said.waitFor({ timeout: 5_000 });
  assert.match(await said.innerText(), /^The columns were made, but the stage Waiting for someone could not be added: .+ What was made stays\.$/s);
  assert.equal(await dialog.getByRole('button', { name: 'Add columns' }).count(), 0, 'nothing is offered again');
  assert.equal(writesOf(written, '/columns:remove').length + written.filter((each) => each.method === 'DELETE').length, 0, 'nothing is undone');
  assert.equal(columns.columns.length, 2, 'the columns made stay');
  await dialog.getByRole('button', { name: 'Close' }).click();
  assert.deepEqual(errors().filter((each) => !/Unprocessable Entity/.test(each.message)), [], 'nothing fails but the refused column');
});

test('chromium: the board\'s panel takes a list\'s columns away, previewed first; the list and every view stay (UC-WRK-50 check 4, UC-WRK-05 check 13)', async (t) => {
  const columns = columnsServer('COLUMNS');
  const { page, bar, written, errors } = await plainList(t, { columns });
  await boardPanel(page, bar);
  const take = page.getByRole('button', { name: /Remove columns/ });
  await take.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await take.count(), 1, 'the board\'s panel offers Remove columns where the list has columns');
  await take.click();
  const dialog = page.getByRole('dialog', { name: "Remove this list's columns?" });
  await dialog.waitFor({ timeout: 5_000 });
  await dialog.getByText('2 columns are taken off.').waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByText('Every entry keeps whether it is done or open.').count(), 1);
  assert.equal(await dialog.getByText('The list and every view stay as they are.').count(), 1);
  assert.ok(written.some((each) => each.path.endsWith('/board:switch') && each.body?.dry_run === true), 'the preview is the server\'s dry run');
  await dialog.getByRole('button', { name: 'Remove columns' }).click();
  await dialog.waitFor({ state: 'detached', timeout: 5_000 }).catch(() => {});
  assert.equal(writesOf(written, '/columns:remove').length, 1, 'columns:remove took the columns off');
  assert.equal(written.filter((each) => each.path.endsWith('/board:switch') && each.body?.dry_run === false).length, 0, 'no switch was written');
  // The board shows whether an entry is done again, and says the list has no columns of its own.
  await page.getByRole('note').filter({ hasText: 'This list has no columns of its own.' }).waitFor({ timeout: 5_000 });
  for (const name of ['Open', 'Done']) await page.getByRole('region', { name, exact: true }).first().waitFor({ timeout: 5_000 });
  assert.equal(await bar.getByRole('link', { name: 'List' }).count(), 1, 'the list stays in the bar');
  assert.equal(written.filter((each) => each.path.startsWith('/views') && each.method !== 'GET').length, 0, 'no view is written');
  assert.deepEqual(errors(), []);
});
