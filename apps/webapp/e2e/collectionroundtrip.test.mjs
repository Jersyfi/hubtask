// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Collections opened one after the other from the sidebar and back again, as a person moves between
// a hub's collections: each opens with its own list - its columns, its grouping - and nothing throws
// on the way back, when every read of the first is answered at once from what the client keeps.
// No use case check: it holds the round trip between collections of several shapes (a service
// desk's queues with the hub's saved views and workflow, a project, a shopping list).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, COLLECTION, DEFAULT_STRUCTURE, GROCERIES, HUB, ITEMS, PAGE, SCRUM_APP, ladderOf } from './fixture.mjs';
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

/** The hub's collections and what they hold; everything else is the shared fixture's. */
function answer(method, path, query, body) {
  if (method !== 'GET' && path !== '/items:query') return undefined;
  if (path === '/containers' && query.get('parent_id') === HUB.id) return { json: { ...PAGE, data: [COLLECTION, GROCERIES, PROBLEMS, CHANGES, SCRUM] } };
  const place = [PROBLEMS, CHANGES, SCRUM].find((each) => path === `/containers/${each.id}`);
  if (place) return { json: place };
  if (path === '/entry-types') return { json: { data: TYPES } };
  if (path === '/workflows') {
    return { json: { data: [{ key: 'itil', system: false, name: 'ITIL', published: SHAPE, draft: null, published_at: '2026-10-30T09:00:00Z', version: 1 }], scheme: [{ container_id: HUB.id, entry_type: null, workflow: 'itil' }] } };
  }
  // The desk's collections carry the hub's saved views; the others none.
  if (path === '/views') return { json: [PROBLEMS.id, CHANGES.id].includes(query.get('container_id')) ? VIEWS : [] };
  if (/^\/items\/[^/]+\/sla$/.test(path)) return { json: { data: [] } };
  if (path === '/items:query' && ENTRIES[body?.scope?.container_id]) {
    const data = ENTRIES[body.scope.container_id];
    return { json: { data, groups: [], page: { next_cursor: null, has_more: false }, total: data.length } };
  }
  return undefined;
}

/** The column heads of the list on screen, in order: none where it is drawn without them. */
const heads = (page) => page.locator('.entries .col-head').evaluateAll((cells) => cells.map((cell) => (cell.textContent ?? '').trim()));

/** Opens `name` from the hub's collections in the sidebar, and waits for its heading. */
async function openFromSidebar(page, name) {
  await page.locator('aside.sidenav').getByRole('treeitem', { name: new RegExp(`^${name}`) }).getByText(name, { exact: true }).click();
  await page.getByRole('heading', { level: 1, name }).waitFor({ timeout: 10_000 });
}

/** Walks `first`, `second` - a board where `isBoard` - and `first` again; answers what the first showed each time. */
async function roundTrip(t, first, second, row, { isBoard = false } = {}) {
  const browser = await sharedChromium(t);
  const walk = await productWalk(browser, { modules: ['SERVICE_DESK', 'WORKFLOWS'], answer, width: 1440 });
  t.after(walk.close);
  const { page } = walk;
  await page.goto(`${served.origin}/collections/${first.id}`);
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
