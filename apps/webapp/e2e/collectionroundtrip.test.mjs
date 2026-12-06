// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Collections opened one after the other from the sidebar and back again, as a person moves between
// a hub's collections: each opens with its own list - its columns, its grouping - and nothing throws
// on the way back, when every read of the first is answered at once from what the client keeps.
// Every layout makes the round trip - the list, the opened list, the tree, the board, the board in
// lanes, the timeline -, through saved views and queues, across two hubs and from one hub's plan to
// another's; and a list arranged by hand comes back arranged.
// No use case check: it holds the round trip between collections of several shapes (a service
// desk's queues with the hub's saved views and workflow, a project, a shopping list, a place with
// levels) and between hubs.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, BUCKETS, CHILDREN, COLLECTION, DEFAULT_STRUCTURE, GROCERIES, HUB, ITEMS, PAGE, SCRUM_APP, SCRUM_LEVELS, chooseView, ladderOf } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const id = (n) => `01a0e2e0-0000-7000-8000-0000000019${n}`;
/** A desk's collection: it offers the hub's request types, so it acts as a desk. */
const desk = (n, name, order) => ({
  ...COLLECTION, id: id(n), name, description: null, handle: null, order_key: order,
  structure: { ...DEFAULT_STRUCTURE, settings: { ...DEFAULT_STRUCTURE.settings, ladder: ladderOf(DEFAULT_STRUCTURE.settings.levels), entry_types: { TASK: ['problem', 'change'] } } },
});
const PROBLEMS = desk('01', 'Problems', 'b1');
const CHANGES = desk('02', 'Changes', 'b2');
/** A scrum team's collection, opening on its board. */
const SCRUM = {
  ...SCRUM_APP, id: id('03'), name: 'App team', order_key: 'b3', handle: null,
  structure: { ...SCRUM_APP.structure, settings: { ...SCRUM_APP.structure.settings, views: { offered: ['LIST_COLLAPSED', 'LIST_EXPANDED', 'KANBAN'], default: 'KANBAN' } } },
};
const entry = (n, title, at, type, status) => ({
  ...ITEMS[0], id: id(`1${n}`), title, collection_id: at.id, order_key: `a${n}`, number: Number(n), key: `${at.name.slice(0, 3).toUpperCase()}-${n}`,
  type: 'TASK', entry_type: type, status, labels: [], label_ids: [], bucket_id: null, counts: undefined, created_by: ACCOUNT.id,
});
const ENTRIES = {
  [PROBLEMS.id]: [entry('1', 'Certificates fail after renewal', PROBLEMS, 'problem', 'known_error')],
  [CHANGES.id]: [entry('2', 'Upgrade the database', CHANGES, 'change', 'review'), entry('3', 'Firewall rules at the depot', CHANGES, 'change', 'approved')],
};
const portal = { channels: [{ channel: 'PORTAL' }] };
const TYPES = [
  { key: 'problem', level: 'TASK', name: 'Problem', system: false, position: 1, archived: false, completable: true, workflow: true, record: false, schedulable: true, estimable: false, allowed_children: [], form: portal, version: 1 },
  { key: 'change', level: 'TASK', name: 'Change', system: false, position: 2, archived: false, completable: true, workflow: true, record: false, schedulable: true, estimable: false, allowed_children: [], form: portal, version: 1 },
];
const SHAPE = {
  statuses: [
    { key: 'review', name: 'Review', category: 'TODO', color_token: 'slate' },
    { key: 'approved', name: 'Approved', category: 'IN_PROGRESS', color_token: 'blue' },
    { key: 'known_error', name: 'Known error', category: 'IN_PROGRESS', color_token: 'amber' },
    { key: 'closed', name: 'Closed', category: 'DONE', color_token: 'green' },
  ],
  initial: 'review', steps: [],
};
/** The hub's saved views, as the desk's queues and lists are kept: shared with the place. */
const view = (n, name, layout, extra = {}) => ({
  id: id(`2${n}`), key: `view_${n}`, scope_type: 'HUB', scope_id: HUB.id, owner_id: ACCOUNT.id, name, layout,
  query: { scope_container_id: HUB.id }, grouping: {}, visible_fields: [], sharing: 'PLACE', queue: false, queue_position: null, version: 1, ...extra,
});
const VIEWS = [
  view('1', 'Mine', 'LIST_COLLAPSED', { queue: true, queue_position: 1 }),
  view('2', 'Unassigned', 'LIST_COLLAPSED', { queue: true, queue_position: 2 }),
  view('3', 'Close to a breach', 'LIST_EXPANDED'),
];

/** A place with levels, opening on its list: an epic with a story below it, and a story alone. */
const LEVELLED = { ...SCRUM_APP, id: id('04'), name: 'Mobile', order_key: 'b4', handle: null };
const scrum = (n, title, level, extra = {}) => ({
  ...ITEMS[0], id: id(`3${n}`), title, collection_id: LEVELLED.id, parent_id: null, depth: 0, order_key: `a${n}`, number: Number(n), key: `MOB-${n}`,
  type: 'TASK', level, status: 'review', labels: [], label_ids: [], bucket_id: BUCKETS[0].id, counts: undefined, created_by: ACCOUNT.id, ...extra,
});
const EPIC = scrum('1', 'Checkout redesign', 'epic');
const STORY = scrum('2', 'Pay with a saved card', 'story', { parent_id: EPIC.id, depth: 1 });
const ALONE = scrum('3', 'Update the store screenshots', 'story');
/** The place's saved views: the tree a filter narrows, and the stories on the board in lanes by their epic. */
const levelView = (n, name, layout, query, grouping = {}) => ({
  id: id(`5${n}`), key: `level_view_${n}`, scope_type: 'COLLECTION', scope_id: LEVELLED.id, owner_id: ACCOUNT.id, name, layout,
  query: { scope_container_id: LEVELLED.id, ...query }, grouping, visible_fields: [], sharing: 'SCOPE', queue: false, queue_position: null, version: 1,
});
const OPEN_TREE = levelView('1', 'Open work', 'LIST_EXPANDED', { filter: { field: 'is_completed', op: 'EQ', value: false } });
const BY_EPIC = levelView('2', 'Stories by epic', 'KANBAN', { filter: { field: 'level', op: 'EQ', value: 'story' } }, { lanes_by: 'parent' });

/** A second hub, with one collection of its own. */
const OFFICE = { ...HUB, id: id('06'), name: 'Office', order_key: 'a1' };
const ACCOUNTS = { ...COLLECTION, id: id('07'), parent_id: OFFICE.id, name: 'Accounts', description: null, handle: null, order_key: 'a0' };
ENTRIES[ACCOUNTS.id] = [{ ...entry('4', 'File the VAT return', ACCOUNTS, null, null), entry_type: undefined, status: undefined }];

/** A hub's plan as `GET /plans/{id}/schedule` answers it: its entries, nothing waiting on another. */
const day = (offset) => new Date(Date.now() + offset * 86_400_000).toISOString().slice(0, 10);
const planned = (item, at, start, finish) => ({
  item_id: item.id, title: item.title, parent_id: null, collection_id: at, start: day(start), finish: day(finish), duration_days: finish - start + 1,
  moved: false, total_float_days: 0, free_float_days: 0, critical: false, summary: false, external: false, mode: 'AUTOMATIC', milestone: false, done: false,
});
const scheduleOf = (entries) => ({ zone: 'UTC', finish: day(20), entries, dependencies: [], conflicts: [], unscheduled: [], undated: [], critical_path: [] });
const SCHEDULES = {
  [HUB.id]: scheduleOf([planned(ITEMS[0], COLLECTION.id, 1, 3), planned(ITEMS[2], COLLECTION.id, 5, 8)]),
  [OFFICE.id]: scheduleOf([planned(ENTRIES[ACCOUNTS.id][0], ACCOUNTS.id, 2, 6)]),
};

const done = { next_cursor: null, has_more: false };
const levelOf = (filter) => (!filter ? undefined : filter.field === 'level' ? filter.value : (filter.nodes ?? []).map(levelOf).find(Boolean));
/** The place's entries grouped as a read asks: by their epic with its head, else by the field's value. */
function groupedBy(field, rows) {
  const keyOf = (row) => (field === 'parent' ? row.parent_id : field === 'is_completed' ? String(row.completion?.is_completed ?? false) : (row[field] ?? null));
  const keys = [...new Set(rows.map(keyOf))];
  const head = (key) => {
    const parent = [EPIC, STORY, ALONE].find((each) => each.id === key);
    return field === 'parent' && parent ? { id: parent.id, available: true, title: parent.title, collection_id: LEVELLED.id, type: parent.type, level: parent.level, status: null, is_completed: false, progress: { done: 0, total: 1 } } : null;
  };
  const groups = keys.map((key) => ({ key, head: head(key), count: rows.filter((row) => keyOf(row) === key).length, data: rows.filter((row) => keyOf(row) === key), page: done }));
  return { json: { data: [], groups, groups_page: done, page: done, total: rows.length } };
}
/** What the place with levels answers to a read of its entries. */
function levelled(body) {
  const page = (data) => ({ json: { data, groups: [], page: done, total: data.length } });
  if (body.scope?.item_id) return page([STORY, ALONE].filter((row) => row.parent_id === body.scope.item_id));
  const level = levelOf(body.filter);
  const rows = level === 'story' ? [STORY, ALONE] : level === 'epic' ? [EPIC] : [EPIC, ALONE];
  if (body.group_by) return groupedBy(body.group_by.field, rows);
  if (body.with_ancestors) return page([{ ...EPIC, matched: false }, { ...STORY, matched: true }, { ...ALONE, matched: true }]);
  return page(rows);
}

/** The hubs, their collections and what they hold; everything else is the shared fixture's. */
function answer(method, path, query, body) {
  if (method !== 'GET' && path !== '/items:query') return undefined;
  if (path === '/containers' && query.get('type') === 'HUB') return { json: { ...PAGE, data: [HUB, OFFICE] } };
  if (path === '/containers' && query.get('parent_id') === HUB.id) return { json: { ...PAGE, data: [COLLECTION, GROCERIES, PROBLEMS, CHANGES, SCRUM, LEVELLED] } };
  if (path === '/containers' && query.get('parent_id') === OFFICE.id) return { json: { ...PAGE, data: [ACCOUNTS] } };
  const place = [PROBLEMS, CHANGES, SCRUM, LEVELLED, OFFICE, ACCOUNTS].find((each) => path === `/containers/${each.id}`);
  if (place) return { json: place };
  if (path === '/levels') return { json: { data: SCRUM_LEVELS, release_waiting: false } };
  if (path === '/entry-types') return { json: { data: TYPES } };
  if (path === '/workflows') {
    return { json: { data: [{ key: 'itil', system: false, name: 'ITIL', published: SHAPE, draft: null, published_at: '2026-10-30T09:00:00Z', version: 1 }], scheme: [{ container_id: HUB.id, entry_type: null, workflow: 'itil' }] } };
  }
  // The desk's collections carry the hub's saved views, the place with levels its own; the others none.
  if (path === '/views') {
    const at = query.get('container_id');
    return { json: [PROBLEMS.id, CHANGES.id].includes(at) ? VIEWS : at === LEVELLED.id ? [OPEN_TREE, BY_EPIC] : [] };
  }
  if (/^\/items\/[^/]+\/sla$/.test(path)) return { json: { data: [] } };
  const plan = /^\/plans\/([^/]+)\/(schedule|baselines|tolerance)$/.exec(path);
  if (plan && SCHEDULES[plan[1]]) {
    if (plan[2] === 'schedule') return { json: SCHEDULES[plan[1]] };
    if (plan[2] === 'baselines') return { json: { data: [] } };
    return { json: { time_tolerance_days: null, source: 'DEFAULT', locked_by: null, baseline_id: null, exception: null } };
  }
  if (path === '/items:query' && (body?.scope?.container_id === LEVELLED.id || [EPIC, STORY, ALONE].some((each) => each.id === body?.scope?.item_id))) return levelled(body);
  if (path === '/items:query' && ENTRIES[body?.scope?.container_id]) {
    const data = ENTRIES[body.scope.container_id];
    return { json: { data, groups: [], page: { next_cursor: null, has_more: false }, total: data.length } };
  }
  return undefined;
}

/** The column heads of the list on screen, in order: none where it is drawn without them. */
const heads = (page) => page.locator('.entries .col-head').evaluateAll((cells) => cells.map((cell) => (cell.textContent ?? '').trim()));
/** What the screen draws, in order: the list's heads and rows, the board's columns, lanes and cards, the plan's rows. */
const drawn = (page) => page.evaluate(() => {
  const texts = (selector) => [...document.querySelectorAll(selector)].map((each) => (each.textContent ?? '').trim());
  const values = (name) => [...document.querySelectorAll(`main [data-${name}]`)].map((each) => each.getAttribute(`data-${name}`));
  return { heads: texts('.entries .col-head'), rows: values('row'), columns: values('column'), lanes: values('lane'), cards: values('card') };
});

const side = (page) => page.locator('aside.sidenav');
/** Opens `name` from the hub's collections in the sidebar, and waits for its heading. */
async function openFromSidebar(page, name) {
  await side(page).getByRole('treeitem', { name: new RegExp(`^${name}`) }).getByText(name, { exact: true }).click();
  await page.getByRole('heading', { level: 1, name }).waitFor({ timeout: 10_000 });
}
/** Goes up to every hub in the sidebar, into `hub` and opens its collection `name`. */
async function openInHub(page, hub, name) {
  await side(page).getByRole('button', { name: 'All hubs' }).click();
  await side(page).getByRole('tree', { name: 'Hubs' }).getByRole('treeitem', { name: new RegExp(`^${hub}`) }).first().click();
  await side(page).getByRole('region', { name: hub }).getByRole('treeitem', { name: new RegExp(`^${name}`) }).getByText(name, { exact: true }).click();
  await page.getByRole('heading', { level: 1, name }).waitFor({ timeout: 10_000 });
}

/** A signed-in walk of the hubs above, opened at `path`. */
async function walkAt(t, path, { modules = ['SERVICE_DESK', 'WORKFLOWS'] } = {}) {
  const browser = await sharedChromium(t);
  const walk = await productWalk(browser, { modules, answer, width: 1440 });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}${path}`);
  return walk;
}

/** Opens the *View* panel, chooses `layout` there and closes it again. */
async function chooseLayout(page, layout) {
  await page.locator('[data-opener="view"]:visible').click();
  await page.locator(`[data-layout="${layout}"]`).click();
  await page.keyboard.press('Escape');
}

/** Walks `first`, `second` - a board where `isBoard` - and `first` again; answers what the first showed each time. */
async function roundTrip(t, first, second, row, { isBoard = false } = {}) {
  const walk = await walkAt(t, `/collections/${first.id}`);
  const { page } = walk;
  await page.locator(`[data-row="${row}"]`).waitFor({ timeout: 15_000 });
  await page.locator('.entries .col-head').first().waitFor({ state: 'attached', timeout: 10_000 });
  const before = await heads(page);
  await openFromSidebar(page, second.name);
  await page.locator(isBoard ? '.entries .board' : '.entries .col-head').first().waitFor({ state: 'attached', timeout: 10_000 });
  await openFromSidebar(page, first.name);
  await page.locator(`[data-row="${row}"]`).waitFor({ timeout: 10_000 });
  return { page, walk, before, after: await heads(page) };
}

test('chromium: a desk\'s problems, its changes and the problems again - the queue\'s columns each time, no error', async (t) => {
  const { walk, before, after } = await roundTrip(t, PROBLEMS, CHANGES, ENTRIES[PROBLEMS.id][0].id);
  assert.deepEqual(before.slice(0, 4), ['Key', 'Request', 'Type', 'Requester'], 'the problems did not open as the desk\'s queue');
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the problems came back with another list');
});

test('chromium: a project, a shopping list and the project again - its own list each time, no error', async (t) => {
  const { walk, before, after } = await roundTrip(t, COLLECTION, GROCERIES, ITEMS[0].id);
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the Kitchen came back with another list');
});

test('chromium: a desk\'s changes, a project and the changes again - the queue\'s columns each time, no error', async (t) => {
  const { walk, before, after } = await roundTrip(t, CHANGES, COLLECTION, ENTRIES[CHANGES.id][0].id);
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the changes came back with another list');
});

test('chromium: a desk\'s changes, a scrum team\'s board and the changes again - the queue\'s columns each time, no error', async (t) => {
  const { walk, before, after } = await roundTrip(t, CHANGES, SCRUM, ENTRIES[CHANGES.id][0].id, { isBoard: true });
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the changes came back with another list');
});

test('chromium: a project without saved views, a scrum team\'s board and the project again - its own list each time, no error', async (t) => {
  const { walk, before, after } = await roundTrip(t, COLLECTION, SCRUM, ITEMS[0].id, { isBoard: true });
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the Kitchen came back with another list');
});

/** `ready` is what the screen shows once it is drawn: an element that waits for the first answer. */
async function layoutTrip(t, { at, layout, ready, away = GROCERIES, back = 'sidebar' }) {
  const walk = await walkAt(t, at.path ?? `/collections/${at.id}`);
  const { page } = walk;
  await page.getByRole('heading', { level: 1, name: at.name }).waitFor({ timeout: 15_000 });
  if (layout) await layout(page);
  await page.locator(ready).first().waitFor({ timeout: 10_000 });
  const before = await drawn(page);
  // A saved view opened by its address counts no change before the person makes one.
  const firstLabel = at.path?.includes('?view=') ? (await page.locator('[data-opener="view"]:visible').innerText()).trim() : undefined;
  await openFromSidebar(page, away.name);
  await page.locator('.entries').first().waitFor({ timeout: 10_000 });
  if (back === 'history') await page.goBack();
  else await openFromSidebar(page, at.name);
  await page.locator(ready).first().waitFor({ timeout: 10_000 });
  return { walk, page, before, firstLabel, after: await drawn(page) };
}

test('chromium: a project opened as a list, a shopping list and the project again - the same rows, no error', async (t) => {
  const { walk, before, after } = await layoutTrip(t, { at: COLLECTION, layout: (page) => chooseLayout(page, 'LIST_COLLAPSED'), ready: `[data-row="${ITEMS[0].id}"]` });
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the Kitchen came back drawn otherwise');
});

test('chromium: a project with everything opened, a shopping list and the project again - its children open, no error', async (t) => {
  const child = CHILDREN[ITEMS[0].id][0];
  const { walk, before, after } = await layoutTrip(t, { at: COLLECTION, layout: (page) => chooseLayout(page, 'LIST_EXPANDED'), ready: `[data-row="${CHILDREN[child.id][1].id}"]` });
  assert.ok(before.rows.includes(child.id), 'the opened list shows what is inside');
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the Kitchen came back drawn otherwise');
});

test('chromium: in the opened list a row the layout opened folds when the person hides what is inside it', async (t) => {
  const walk = await walkAt(t, `/collections/${COLLECTION.id}`);
  const { page } = walk;
  await page.getByRole('heading', { level: 1, name: COLLECTION.name }).waitFor({ timeout: 15_000 });
  await chooseLayout(page, 'LIST_EXPANDED');
  const child = CHILDREN[ITEMS[0].id][0];
  await page.locator(`[data-row="${child.id}"]`).waitFor({ timeout: 10_000 });
  await page.getByRole('button', { name: `Hide what is inside ${ITEMS[0].title}` }).click();
  await page.locator(`[data-row="${child.id}"]`).waitFor({ state: 'detached', timeout: 5_000 });
  await page.getByRole('button', { name: `Show what is inside ${ITEMS[0].title}` }).click();
  await page.locator(`[data-row="${child.id}"]`).waitFor({ timeout: 5_000 });
  assert.deepEqual(walk.errors(), []);
});

test('chromium: a place with levels as the opened list, a shopping list and the place again - the epic\'s story open, no error', async (t) => {
  const { walk, before, after } = await layoutTrip(t, { at: LEVELLED, layout: (page) => chooseLayout(page, 'LIST_EXPANDED'), ready: `[data-row="${STORY.id}"]` });
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the place came back drawn otherwise');
});

test('chromium: a saved view of a place with levels as a tree a filter narrows, a shopping list and back - the same tree, no error', async (t) => {
  const { walk, page, before, after } = await layoutTrip(t, { at: { ...LEVELLED, path: `/collections/${LEVELLED.id}?view=${OPEN_TREE.id}` }, ready: `[data-row="${STORY.id}"]`, back: 'history' });
  assert.ok(new URL(page.url()).search.includes(OPEN_TREE.id), 'back on the saved view');
  assert.ok(await page.locator('[data-row][data-ancestor]').count() > 0, 'the tree keeps the matches\' ancestors');
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the tree came back drawn otherwise');
});

test('chromium: a place with levels as its board, a shopping list and the board again - the same columns and cards, no error', async (t) => {
  const { walk, before, after } = await layoutTrip(t, { at: LEVELLED, layout: (page) => chooseLayout(page, 'KANBAN'), ready: `[data-card="${STORY.id}"]` });
  assert.ok(before.columns.length > 0, 'a board with its columns');
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the board came back drawn otherwise');
});

test('chromium: a saved view of the stories on the board in lanes by their epic, a shopping list and back - the same lanes, no error', async (t) => {
  const { walk, before, after } = await layoutTrip(t, { at: { ...LEVELLED, path: `/collections/${LEVELLED.id}?view=${BY_EPIC.id}` }, ready: `[data-lane="${EPIC.id}"] [data-card="${STORY.id}"]`, back: 'history' });
  assert.ok(before.lanes.length > 1, `a board in lanes: ${JSON.stringify(before.lanes)}`);
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the lanes came back drawn otherwise');
});

test('chromium: a project\'s timeline, a shopping list and back - the same rows, no error', async (t) => {
  const { walk, before, after } = await layoutTrip(t, { at: COLLECTION, layout: (page) => chooseView(page, 'Timeline'), ready: '.timeline .scroller [data-row]', back: 'history' });
  assert.ok(before.rows.length > 0, 'the timeline draws its entries');
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the timeline came back drawn otherwise');
});

test('chromium: a desk\'s queue, the desk\'s changes and back - the queue\'s columns and rows, no error', async (t) => {
  const queue = VIEWS[0];
  const { walk, page, before, firstLabel, after } = await layoutTrip(t, { at: { ...PROBLEMS, path: `/collections/${PROBLEMS.id}?view=${queue.id}` }, away: CHANGES, ready: '.entries .col-head >> text=Requester', back: 'history' });
  assert.equal(firstLabel, 'View', 'the queue opened by its address: nothing changed in it');
  assert.ok(new URL(page.url()).search.includes(queue.id), 'back on the queue');
  assert.equal((await page.locator('[data-opener="view"]:visible').innerText()).trim(), 'View', 'the queue as it was saved: nothing changed in it');
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the queue came back drawn otherwise');
});

test('chromium: a desk\'s opened saved view, a project and back - its columns and rows, no error', async (t) => {
  const { walk, before, firstLabel, after } = await layoutTrip(t, { at: { ...CHANGES, path: `/collections/${CHANGES.id}?view=${VIEWS[2].id}` }, away: COLLECTION, ready: '.entries .col-head >> text=Requester', back: 'history' });
  assert.equal(firstLabel, 'View', 'the saved view opened by its address: nothing changed in it');
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(after, before, 'the saved view came back drawn otherwise');
});

test('chromium: a desk in one hub, a collection in another hub and the desk again - the queue\'s columns each time, no error', async (t) => {
  const walk = await walkAt(t, `/collections/${PROBLEMS.id}`);
  const { page } = walk;
  const row = `[data-row="${ENTRIES[PROBLEMS.id][0].id}"]`;
  await page.locator(row).waitFor({ timeout: 15_000 });
  await page.locator('.entries .col-head').first().waitFor({ state: 'attached', timeout: 10_000 });
  const before = await drawn(page);
  await openInHub(page, OFFICE.name, ACCOUNTS.name);
  await page.locator(`[data-row="${ENTRIES[ACCOUNTS.id][0].id}"]`).waitFor({ timeout: 10_000 });
  await openInHub(page, HUB.name, PROBLEMS.name);
  await page.locator(row).waitFor({ timeout: 10_000 });
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(await drawn(page), before, 'the problems came back drawn otherwise');
});

test('chromium: one hub\'s plan, another hub\'s and the first again - the same rows each time, no error', async (t) => {
  const walk = await walkAt(t, `/hubs/${HUB.id}/plan`, { modules: ['SERVICE_DESK', 'WORKFLOWS', 'PLANNING'] });
  const { page } = walk;
  const rowOf = (item) => page.locator(`.timeline [data-row="${item.id}"]`).first();
  await rowOf(ITEMS[0]).waitFor({ timeout: 15_000 });
  const before = await drawn(page);
  const switchTo = async (from, to) => {
    await side(page).getByRole('region', { name: from }).getByRole('button', { name: 'Switch hub' }).click({ timeout: 10_000 });
    await page.getByRole('dialog', { name: 'Switch hub' }).getByRole('link', { name: to }).click();
  };
  await switchTo(HUB.name, OFFICE.name);
  await page.waitForFunction((at) => location.pathname === `/hubs/${at}/plan`, OFFICE.id, { timeout: 5_000 });
  await rowOf(ENTRIES[ACCOUNTS.id][0]).waitFor({ timeout: 10_000 });
  await switchTo(OFFICE.name, HUB.name);
  await page.waitForFunction((at) => location.pathname === `/hubs/${at}/plan`, HUB.id, { timeout: 5_000 });
  await rowOf(ITEMS[0]).waitFor({ timeout: 10_000 });
  assert.deepEqual(walk.errors(), []);
  assert.deepEqual(await drawn(page), before, 'the first plan came back drawn otherwise');
});

test('chromium: a list arranged by hand, a shopping list and the list again - the arrangement kept', async (t) => {
  const walk = await walkAt(t, `/collections/${COLLECTION.id}`);
  const { page } = walk;
  await page.locator(`[data-row="${ITEMS[0].id}"]`).waitFor({ timeout: 15_000 });
  const opened = await heads(page);
  await page.locator('[data-opener="view"]:visible').click();
  const fields = page.getByRole('group', { name: 'Fields', exact: true });
  await fields.waitFor({ timeout: 5_000 });
  const unchecked = fields.getByRole('checkbox', { checked: false }).first();
  const name = (await unchecked.evaluate((input) => input.labels?.[0]?.textContent ?? '')).trim();
  await unchecked.check();
  await page.keyboard.press('Escape');
  await page.waitForFunction((was) => JSON.stringify([...document.querySelectorAll('.entries .col-head')].map((cell) => (cell.textContent ?? '').trim())) !== was, JSON.stringify(opened), { timeout: 5_000 });
  const arranged = await heads(page);
  assert.notDeepEqual(arranged, opened, `showing ${name} changes the columns`);
  await openFromSidebar(page, GROCERIES.name);
  await openFromSidebar(page, COLLECTION.name);
  await page.locator(`[data-row="${ITEMS[0].id}"]`).waitFor({ timeout: 10_000 });
  assert.deepEqual(await heads(page), arranged, 'the Kitchen came back without its arrangement');
  const stored = await page.evaluate((key) => localStorage.getItem(key), `hubtask.list.${ACCOUNT.id}.${COLLECTION.id}`);
  assert.ok(stored !== null, 'the arrangement is kept on this device');
  assert.deepEqual(walk.errors(), []);
});
