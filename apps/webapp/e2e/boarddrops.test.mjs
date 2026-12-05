// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The writing drop (scene #s10c): UC-WRK-50 check 3, UC-WRK-17 check 2. A board grouped by done, by person, by label,
// by due date, by type, by a choice field or by the parent writes the group a card is dropped on
// through `:drop-on-group`, by the pointer and by the card's menu; Overdue and Later take no card
// and say why before anything is written. Grouped by due date, the board says whose calendar ends
// This week. The lanes by parent are walked in boardbyparent.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, COLLECTION, LABELS, MANIFEST, OTHER } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';
import { choose } from './choose.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const [MATERIALS, URGENT] = LABELS;
const [KITCHEN, HALL] = [
  { id: '01a0e2e0-0000-7000-8000-000000006091', title: 'Kitchen works' },
  { id: '01a0e2e0-0000-7000-8000-000000006092', title: 'Hall works' },
];
const ROOM = {
  id: '01a0e2e0-0000-7000-8000-000000006093', collection_id: COLLECTION.id, key: 'room', name: 'Room', kind: 'SELECT',
  options: ['Kitchen', 'Hall'], currency: null, is_required: false, applies_to: ['TASK'], version: 1,
};
const entry = (n, title, extra = {}) => ({
  id: `01a0e2e0-0000-7000-8000-0000000060${n}`, type: 'TASK', title, collection_id: COLLECTION.id,
  parent_id: null, depth: 0, order_key: `a${n}`, version: 1, number: Number(n), completion: { is_completed: false },
  label_ids: [], bucket_id: null, ...extra,
});
const DUE = { OVERDUE: 'Fix the leak', TODAY: 'Order the tiles', THIS_WEEK: 'Book the electrician', LATER: 'Paint the hall', NONE: 'Measure the wall' };
const rowsOf = () => [
  entry('01', 'Order the tiles', { assignee_id: ACCOUNT.id, label_ids: [MATERIALS.id], entry_type: 'task', due: 'TODAY', custom_fields: { room: 'Kitchen' }, parent_id: KITCHEN.id, depth: 1 }),
  entry('02', 'Book the electrician', { assignee_id: OTHER.id, label_ids: [URGENT.id], entry_type: 'bug', due: 'THIS_WEEK' }),
  entry('03', 'Fix the leak', { due: 'OVERDUE', entry_type: 'task' }),
  entry('04', 'Paint the hall', { due: 'LATER', entry_type: 'task' }),
  entry('05', 'Measure the wall', { due: 'NONE', entry_type: 'task', completion: { is_completed: true } }),
];
const done = { next_cursor: null, has_more: false };
/** The groups the server answers for a field: one per value held, in the order given. */
const KEYS = {
  is_completed: (row) => [String(row.completion.is_completed)],
  assignee_id: (row) => [row.assignee_id ?? null],
  labels: (row) => (row.label_ids.length > 0 ? row.label_ids : [null]),
  due_bucket: (row) => [row.due],
  entry_type: (row) => [row.entry_type],
  'custom_fields.room': (row) => [row.custom_fields?.room ?? null],
  parent: (row) => [row.parent_id ?? null],
};
const PARENTS = [KITCHEN, HALL];
/** A parent's head as the server answers it on a group by parent. */
const headOf = (key) => {
  const parent = PARENTS.find((each) => each.id === key);
  return parent ? { available: true, id: parent.id, title: parent.title, collection_id: COLLECTION.id, type: 'TASK', is_completed: false, progress: { done: 0, total: 1 } } : null;
};
const ORDER = {
  due_bucket: ['OVERDUE', 'TODAY', 'THIS_WEEK', 'LATER', 'NONE'], is_completed: ['false', 'true'],
  'custom_fields.room': ['Kitchen', 'Hall', null], parent: [KITCHEN.id, HALL.id, null],
};
function grouped(field, rows, week) {
  const keys = ORDER[field] ?? [...new Set(rows.flatMap(KEYS[field]))];
  const groups = keys.map((key) => {
    const held = rows.filter((row) => KEYS[field](row).includes(key));
    return { key, head: field === 'parent' ? headOf(key) : null, count: held.length, data: held, page: done };
  });
  return { json: { data: [], groups, page: done, total: rows.length, ...(field === 'due_bucket' ? { week } : {}) } };
}
const groupable = (field) => ({ field, operators: ['EQ'], sortable: false, groupable: true, nullable: true });

/** The board of a plain collection, its columns by the field given through the view panel. */
async function board(t, field, { week = { ends_on: '2026-11-27', by: 'WORKSPACE' } } = {}) {
  const browser = await sharedChromium(t);
  const rows = rowsOf();
  const walk = await productWalk(browser, {
    // The types are read where Workflows is on (entrytypes.svelte.ts); the place runs no workflow.
    modules: ['WORKFLOWS'], width: 1440, height: 1000,
    // The choice field is the collection's own, offered by its definition rather than the manifest.
    manifest: { query_fields: [...MANIFEST.query_fields, ...Object.keys(KEYS).filter((key) => !key.startsWith('custom_fields.')).map(groupable)] },
    answer: (method, path, query, body) => {
      if (path === '/items:query' && body?.scope?.container_id === COLLECTION.id && body.group_by?.field === field) return grouped(field, rows, week);
      if (path === '/custom-fields' && method === 'GET' && query.get('collection_id') === COLLECTION.id) return { json: [ROOM] };
      if (path === '/entry-types' && method === 'GET') {
        return { json: { data: ['task', 'bug'].map((key) => ({ key, name: key === 'task' ? 'Task' : 'Bug', level: 'TASK', archived: false })) } };
      }
      const ticked = /^\/items\/([^/]+):(complete|reopen)$/.exec(path);
      const own = ticked && rows.find((each) => each.id === ticked[1]);
      if (own && method === 'POST') {
        own.completion = { is_completed: ticked[2] === 'complete' };
        own.version += 1;
        return { json: own };
      }
      const dropped = /^\/items\/([^/]+):drop-on-group$/.exec(path);
      if (dropped && method === 'POST') {
        const row = rows.find((each) => each.id === dropped[1]);
        if (body.field === 'is_completed') row.completion = { is_completed: body.to === 'true' };
        if (body.field === 'assignee_id') row.assignee_id = body.to;
        if (body.field === 'labels') row.label_ids = [...row.label_ids.filter((id) => id !== body.from), body.to];
        if (body.field === 'due_bucket') row.due = body.to;
        if (body.field === 'entry_type') row.entry_type = body.to;
        if (body.field === 'custom_fields.room') row.custom_fields = { ...row.custom_fields, room: body.to };
        if (body.field === 'parent') row.parent_id = body.to;
        row.version += 1;
        // `due` is this walk's own note of the row's group, not a field of an entry.
        const { due: _due, ...item } = row;
        return { json: item };
      }
      return undefined;
    },
  });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}/collections/${COLLECTION.id}`);
  await walk.page.getByText('Order the tiles').first().waitFor({ timeout: 10_000 });
  await walk.page.locator('[data-opener="view"]:visible').click();
  await walk.page.locator('[data-layout="KANBAN"]').click();
  await choose(walk.page.getByLabel('Columns by'), field);
  await walk.page.locator('[data-opener="view"]:visible').click();
  return { ...walk, rows };
}

/** A pointer carried from one element to another, as a hand would. */
async function carry(page, from, to) {
  await from.scrollIntoViewIfNeeded();
  const a = await from.boundingBox();
  await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
  await page.mouse.down();
  await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2 + 24, { steps: 4 });
  const b = await to.boundingBox();
  await page.mouse.move(b.x + b.width / 2, b.y + b.height / 2, { steps: 12 });
  await page.mouse.up();
}
const column = (page, name) => page.getByRole('region', { name, exact: true });
const card = (page, title) => page.locator('[data-card]').filter({ hasText: title });

/** One drop: the card carried onto the column, the request it wrote, and where it then stands. */
async function dropOnto(t, field, title, to, wanted) {
  const { page, written, errors } = await board(t, field);
  await card(page, title).waitFor({ timeout: 5_000 });
  assert.equal(await column(page, to).count(), 1, `the board has a column ${to}: ${await page.getByRole('region').evaluateAll((all) => all.map((each) => each.getAttribute('aria-label')))}`);
  await carry(page, card(page, title), column(page, to));
  await column(page, to).getByRole('link', { name: title, exact: true }).waitFor({ timeout: 5_000 });
  const drop = written.find((each) => each.path.endsWith(':drop-on-group'));
  assert.deepEqual(drop?.body, wanted, `the drop writes the group: ${JSON.stringify(written)}`);
  assert.deepEqual(errors(), []);
}

test('chromium: grouped by done, a card dropped on Done is completed (UC-WRK-50 check 3)', async (t) => {
  await dropOnto(t, 'is_completed', 'Order the tiles', 'Done', { field: 'is_completed', from: 'false', to: 'true' });
});

test('chromium: grouped by a field, each card starts with its round mark, and a press completes the entry (#s10c, UC-WRK-50 check 3)', async (t) => {
  const { page, written, errors } = await board(t, 'is_completed');
  const tiles = card(page, 'Order the tiles');
  const mark = tiles.getByRole('checkbox', { name: 'Mark Order the tiles as done' });
  await mark.waitFor({ timeout: 5_000 }).catch(() => undefined);
  assert.equal(await mark.count(), 1, 'the open card draws its round mark');
  const [box, title] = [await mark.boundingBox(), await tiles.getByRole('link', { name: 'Order the tiles', exact: true }).boundingBox()];
  assert.ok(box.x < title.x && box.y < title.y + title.height, `the mark stands before the title, on its line: ${JSON.stringify({ box, title })}`);
  assert.equal(await card(page, 'Measure the wall').getByRole('checkbox', { name: 'Mark Measure the wall as not done' }).isChecked(), true, 'a done card\'s mark is ticked');
  const completed = page.waitForResponse((response) => response.url().endsWith('/items/01a0e2e0-0000-7000-8000-000000006001:complete'));
  await mark.click();
  await completed;
  assert.equal(written.filter((each) => each.path === '/items/01a0e2e0-0000-7000-8000-000000006001:complete').length, 1, 'the press completes the entry');
  await page.getByRole('checkbox', { name: 'Mark Order the tiles as not done' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(errors(), []);
});

test('chromium: grouped by person, a card dropped on another person is assigned to them (UC-WRK-50 check 3)', async (t) => {
  await dropOnto(t, 'assignee_id', 'Order the tiles', OTHER.display_name, { field: 'assignee_id', from: ACCOUNT.id, to: OTHER.id });
});

test('chromium: grouped by label, a drop adds the target\'s label and removes the source\'s (UC-WRK-50 check 3)', async (t) => {
  await dropOnto(t, 'labels', 'Order the tiles', URGENT.name, { field: 'labels', from: MATERIALS.id, to: URGENT.id });
});

test('chromium: grouped by due date, a card dropped on Today gets today (UC-WRK-50 check 3)', async (t) => {
  await dropOnto(t, 'due_bucket', DUE.NONE, 'Today', { field: 'due_bucket', from: 'NONE', to: 'TODAY' });
});

test('chromium: grouped by type, a card dropped on Bug becomes one (UC-WRK-50 check 3)', async (t) => {
  await dropOnto(t, 'entry_type', 'Order the tiles', 'Bug', { field: 'entry_type', from: 'task', to: 'bug' });
});

test('chromium: grouped by a choice field, a card dropped on another choice gets it (UC-WRK-50 check 3)', async (t) => {
  await dropOnto(t, 'custom_fields.room', 'Order the tiles', 'Hall', { field: 'custom_fields.room', from: 'Kitchen', to: 'Hall' });
});

test('chromium: grouped by the parent, the columns are the parents by title and a drop re-parents (UC-WRK-50 check 3)', async (t) => {
  await dropOnto(t, 'parent', 'Order the tiles', HALL.title, { field: 'parent', from: KITCHEN.id, to: HALL.id });
});

test('chromium: grouped by due date, the board says whose calendar ends This week (UC-WRK-50 check 3)', async (t) => {
  for (const [by, said] of [
    ['WORKSPACE', /^This week ends on Friday,? (27 November|November 27): this hub keeps no calendar of its own, so the workspace's working hours decide\. A hub with its own calendar ends the week on its own last working day\.$/],
    ['HUB', /^This week ends on Thursday,? (26 November|November 26), the last working day of this hub's own calendar\.$/],
  ]) {
    const { page, close } = await board(t, 'due_bucket', { week: { ends_on: by === 'HUB' ? '2026-11-26' : '2026-11-27', by } });
    await column(page, 'This week').waitFor({ timeout: 5_000 });
    const notes = await page.getByRole('note').allInnerTexts();
    assert.ok(notes.some((text) => said.test(text.trim())), `the board says which calendar ends the week (${by}): ${JSON.stringify(notes)}`);
    // #s10c 4: the line runs across the board, from its first column to its last.
    const [line, first, last] = [await page.getByRole('note').filter({ hasText: said }).boundingBox(), await column(page, 'Overdue').boundingBox(), await column(page, 'No date').boundingBox()];
    assert.ok(line.x <= first.x + 1 && line.x + line.width >= last.x + last.width - 1, `the line runs across the board: ${JSON.stringify({ line, first, last })}`);
    await close();
  }
});

test('chromium: Overdue and Later take no card and say why, and nothing is written (UC-WRK-50 check 3)', async (t) => {
  const { page, written } = await board(t, 'due_bucket');
  await column(page, 'Overdue').waitFor({ timeout: 5_000 });
  for (const [name, said] of [['Overdue', 'A card cannot be placed in Overdue.'], ['Later', 'A card cannot be placed in Later.']]) {
    await carry(page, card(page, DUE.TODAY), column(page, name));
    await page.getByRole('alert').filter({ hasText: said }).waitFor({ timeout: 5_000 });
    assert.equal(await column(page, 'Today').getByRole('link', { name: DUE.TODAY, exact: true }).count(), 1, 'the card stays');
  }
  assert.equal(written.filter((each) => each.path.endsWith(':drop-on-group')).length, 0, 'nothing is written');
});

test('chromium: by the keyboard, the card\'s menu moves it to another group (UC-WRK-50 check 3)', async (t) => {
  const { page, written } = await board(t, 'is_completed');
  await column(page, 'Done').waitFor({ timeout: 5_000 });
  await card(page, 'Order the tiles').getByRole('button', { name: /Order the tiles/ }).first().focus();
  await page.keyboard.press('Enter');
  await page.getByRole('menuitem', { name: 'Move Order the tiles to Done' }).click();
  await column(page, 'Done').getByRole('link', { name: 'Order the tiles', exact: true }).waitFor({ timeout: 5_000 });
  assert.deepEqual(written.find((each) => each.path.endsWith(':drop-on-group'))?.body, { field: 'is_completed', from: 'false', to: 'true' });
});
