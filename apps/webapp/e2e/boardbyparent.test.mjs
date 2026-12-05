// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The board laned by parent (scene #s5): UC-WRK-49 checks 2 and 4 and, for the parent, UC-WRK-50
// check 3.
// The lanes are the groups of a second read of the board's filter, grouped by `parent`; each head is
// the parent with its state and progress, *Not available* before *Without Epic*. A drop on another
// lane writes `:drop-on-group` with `field: parent`, by the pointer and by the keyboard; a lane that
// takes no card and a refusal of the server say why, naming the level. A card carries its parent's
// chip and its children's progress (scenes #s5 and #s6e). Laned by a level further up
// (`ancestor.<key>`), a drop across the lanes writes no parent and says why.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, BUCKETS, MANIFEST, SCRUM_APP, SCRUM_LEVELS, chooseView } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';
import { choose, chosenValue, labelsOffered, offeredOptions } from './choose.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const APP = SCRUM_APP;
const [TODO, DOING] = BUCKETS;
const entry = (n, title, levelKey, extra = {}) => ({
  id: `01a0e2e0-0000-7000-8000-0000000059${n}`, type: 'TASK', level: levelKey, title, collection_id: APP.id,
  parent_id: null, depth: 0, order_key: `a${n}`, version: 1, number: Number(n), completion: { is_completed: false },
  label_ids: [], bucket_id: TODO.id, ...extra,
});
const CHECKOUT = entry('01', 'Checkout redesign', 'epic');
const OFFLINE = entry('02', 'Offline mode', 'epic');
const HIDDEN = '01a0e2e0-0000-7000-8000-000000005999';
// What `expand: [progress, part_of]` answers on a card: its children done and in all.
const stories = () => [
  entry('11', 'Pay with a saved card', 'story', { parent_id: CHECKOUT.id, depth: 1, progress: { done: 2, total: 3 } }),
  entry('12', 'Split payment between two cards', 'story', { parent_id: CHECKOUT.id, depth: 1, bucket_id: DOING.id, progress: { done: 0, total: 2 } }),
  entry('13', 'Queue changes while offline', 'story', { parent_id: OFFLINE.id, depth: 1, progress: { done: 1, total: 4 } }),
  entry('14', 'Wording of the store page', 'story', { parent_id: HIDDEN, depth: 1, progress: { done: 0, total: 0 } }),
  entry('15', 'Update the store screenshots', 'story', { progress: { done: 1, total: 2 } }),
];
// Sub-tasks below the stories, for lanes by a level further up: their epic is their story's.
const subTasks = () => [
  entry('21', 'Card form validation', 'sub_task', { type: 'WORK_PACKAGE', parent_id: stories()[0].id, depth: 2 }),
  entry('22', 'Retry queue on reconnect', 'sub_task', { type: 'WORK_PACKAGE', parent_id: stories()[2].id, depth: 2 }),
  entry('23', 'New screenshot sizes', 'sub_task', { type: 'WORK_PACKAGE', parent_id: stories()[4].id, depth: 1 }),
];
const head = (parent, done, total, status = null) => ({
  id: parent.id, available: true, title: parent.title, collection_id: APP.id, type: parent.type, level: parent.level,
  status, is_completed: false, progress: { done, total },
});
const done = { next_cursor: null, has_more: false };
const group = (key, rows, parentHead = null) => ({ key, head: parentHead, count: rows.length, data: rows, page: done });
/** More epics, each with a story in every column: a board with enough lanes to scroll. */
let moreEpics = [];
const manyEpics = (n) => Array.from({ length: n }, (_, at) => entry(String(30 + at), `Epic number ${at + 1}`, 'epic'));
const storiesOf = (epics) => epics.flatMap((epic, at) => BUCKETS.map((bucket, b) => entry(`${String(60 + at)}${b}`.padStart(2, '0'), `Story ${b + 1} of ${epic.title}`, 'story', {
  id: `01a0e2e0-0000-7000-8000-00000006${String(at).padStart(2, '0')}${b}0`, parent_id: epic.id, depth: 1, bucket_id: bucket.id, order_key: `b${at}${b}`, progress: { done: 0, total: 0 },
})));
/** The server's lanes: the epics in its order, then Not available, then Without Epic. */
function lanes(rows, status = null) {
  const groups = [];
  for (const [epic, progress] of [[CHECKOUT, [5, 8]], [OFFLINE, [2, 6]], ...moreEpics.map((each) => [each, [0, 3]])]) {
    const held = rows.filter((row) => row.parent_id === epic.id);
    if (held.length > 0) groups.push(group(epic.id, held, head(epic, ...progress, status)));
  }
  const hidden = rows.filter((row) => row.parent_id === HIDDEN);
  if (hidden.length > 0) groups.push(group('UNAVAILABLE', hidden));
  const without = rows.filter((row) => row.parent_id === null);
  if (without.length > 0) groups.push(group(null, without));
  return { json: { data: [], groups, groups_page: done, page: done, total: null } };
}
/** The server's lanes by `ancestor.epic`: each sub-task under its story's epic, then Without Epic. */
function epicLanes(rows) {
  const epicOf = (row) => stories().find((story) => story.id === row.parent_id)?.parent_id ?? null;
  const groups = [];
  for (const [epic, progress] of [[CHECKOUT, [5, 8]], [OFFLINE, [2, 6]]]) {
    const held = rows.filter((row) => epicOf(row) === epic.id);
    if (held.length > 0) groups.push(group(epic.id, held, head(epic, ...progress)));
  }
  const without = rows.filter((row) => epicOf(row) === null);
  if (without.length > 0) groups.push(group(null, without));
  return { json: { data: [], groups, groups_page: done, page: done, total: null } };
}
/** The board's columns: one group per bucket, counted. */
const columns = (rows) => ({
  json: { data: [], groups: BUCKETS.map((bucket) => group(bucket.id, rows.filter((row) => row.bucket_id === bucket.id))), page: done, total: rows.length },
});
/** A board of another level, grouped by done: Open and Done, each counted. */
const byDone = (rows) => ({
  json: { data: [], groups: ['false', 'true'].map((key) => group(key, rows.filter((row) => String(row.completion.is_completed) === key))), page: done, total: rows.length },
});
/** A board grouped by status: a group per status of the stories' workflow, a card's status its column's. */
const STATUS_OF = new Map(BUCKETS.map((bucket, at) => [bucket.id, ['todo', 'doing', 'done'][at]]));
const byStatus = (rows) => ({
  json: { data: [], groups: [...new Set(STATUS_OF.values())].map((key) => group(key, rows.filter((row) => STATUS_OF.get(row.bucket_id) === key).map((row) => ({ ...row, status: key })))), page: done, total: rows.length },
});
const page = (data) => ({ json: { data, groups: [], page: done, total: data.length } });
const levelOf = (filter) => {
  if (!filter) return undefined;
  if (filter.field === 'level') return filter.value;
  return (filter.nodes ?? []).map(levelOf).find(Boolean);
};

/** The collection's board, its stories laned by their epic through the view panel. */
async function board(t, { width = 1440, height = 900, isMobile = false, refuse, empty = false, show = 'Stories', lanes: laned = true, pagedParents = false, place = APP, workflows, epicStatus = null, views, atAddress = false, epics = 0 } = {}) {
  const browser = await sharedChromium(t);
  const reads = [];
  moreEpics = manyEpics(epics);
  t.after(() => { moreEpics = []; });
  const rows = empty ? [] : [...stories(), ...storiesOf(moreEpics)];
  const parts = empty ? [] : subTasks();
  const walk = await productWalk(browser, {
    modules: ['WORKFLOWS'], width, height, isMobile,
    // The fields a board of another level groups by, as the server's catalogue declares them.
    manifest: { query_fields: [...MANIFEST.query_fields, { field: 'is_completed', operators: ['EQ'], sortable: false, groupable: true, nullable: false }, { field: 'status', operators: ['EQ', 'IN'], sortable: false, groupable: true, nullable: true }, ...(views ? ['parent', 'entry_type'].map((field) => ({ field, operators: ['EQ'], sortable: false, groupable: true, nullable: true })) : [])] },
    answer: (method, path, query, body) => {
      if (path === '/levels' && method === 'GET') return { json: { data: SCRUM_LEVELS, release_waiting: false } };
      if (path === `/containers/${APP.id}` && method === 'GET') return { json: place };
      if (path === '/containers' && query.get('parent_id') === APP.parent_id) return { json: { data: [place], items: [], page: done } };
      if (path === '/workflows' && method === 'GET' && workflows) return { json: workflows };
      if (path === '/views' && method === 'GET' && views) return { json: views };
      if (path === '/items:query' && body?.scope?.container_id === APP.id) {
        reads.push(body);
        const level = levelOf(body.filter);
        const shown = level === 'sub_task' ? parts : level === 'story' ? rows : level === 'epic' ? (empty ? [] : [CHECKOUT, OFFLINE]) : [CHECKOUT, OFFLINE, ...rows.filter((row) => row.parent_id === null)];
        if (body.group_by?.field === 'is_completed') return byDone(shown);
        // The parents' heads a page of one group at a time, as past 200 parents the server pages them.
        if (pagedParents && body.group_by?.field === 'parent' && body.group_by.limit_per_group === 1) {
          const all = lanes(shown).json.groups;
          const at = Number(body.group_by.groups_cursor ?? 0);
          const next = at + 1 < all.length ? String(at + 1) : null;
          return { json: { data: [], groups: all.slice(at, at + 1), groups_page: { next_cursor: next, has_more: next !== null }, page: done, total: null } };
        }
        if (body.group_by?.field === 'parent') return lanes(shown, epicStatus);
        if (body.group_by?.field === 'ancestor.epic') return level === 'story' ? lanes(shown) : epicLanes(shown);
        if (body.group_by?.field === 'status') return byStatus(shown);
        if (body.group_by?.field === 'bucket_id') return columns(shown);
        if (body.group_by?.field === 'entry_type') return { json: { data: [], groups: [group('story', shown)], page: done, total: shown.length } };
        return page(shown);
      }
      const dropped = /^\/items\/([^/]+):drop-on-group$/.exec(path);
      if (dropped && method === 'POST') {
        const row = rows.find((each) => each.id === dropped[1]);
        if (refuse?.(body)) {
          return { status: 422, contentType: 'application/problem+json', json: { status: 422, code: 'validation_failed', detail_code: 'items.parent_item_required', params: { item_type: 'TASK', level: 'story' } } };
        }
        row.parent_id = body.to === null ? null : body.to;
        row.depth = body.to === null ? 0 : 1;
        row.version += 1;
        return { json: row };
      }
      return undefined;
    },
  });
  t.after(walk.close);
  if (atAddress) {
    await walk.page.goto(`${served.origin}/collections/${APP.id}?layout=board`);
    await walk.page.getByRole('heading', { name: BUCKETS[0].name, exact: true }).waitFor({ timeout: 10_000 });
    return { ...walk, reads, rows };
  }
  await walk.page.goto(`${served.origin}/collections/${APP.id}`);
  await walk.page.getByText('Checkout redesign').first().waitFor({ timeout: 10_000 });
  // A phone's panel is a sheet of pages, each opened from its first page and left by *Back*.
  const turnTo = async (id) => {
    if (!isMobile) return;
    const back = walk.page.getByRole('button', { name: 'Back', exact: true });
    if (await back.isVisible()) await back.click();
    await walk.page.locator(`[data-view-page="${id}"]`).click();
  };
  if (isMobile) await walk.page.locator('[data-opener="filter"]').click();
  await walk.page.locator('[data-opener="view"]:visible').click();
  await turnTo('layout');
  await walk.page.locator('[data-layout="KANBAN"]').click();
  if (show) {
    await turnTo('show');
    await walk.page.getByRole('radio', { name: show }).check();
  }
  if (!laned) {
    if (isMobile) await walk.page.keyboard.press('Escape');
    return { ...walk, reads, rows };
  }
  await turnTo('board');
  const lanesBy = walk.page.getByLabel('Lanes by');
  assert.ok((await labelsOffered(lanesBy)).includes('Parent (Epic)'), 'Lanes offers the stories\' parent');
  await choose(lanesBy, { label: 'Parent (Epic)' });
  if (isMobile) await walk.page.keyboard.press('Escape');
  if (!empty) await walk.page.getByRole('heading', { name: /Without Epic/ }).waitFor({ timeout: 5_000 });
  return { ...walk, reads, rows };
}

/** The lanes' heads by their titles, in drawn order. */
const laneTitles = (page) => page.locator('[data-lane]').evaluateAll((lanes) => lanes.map((lane) => lane.querySelector('[role="heading"] .title')?.textContent.trim()));
/** The lane a card stands in, by its head's title. */
const laneOfCard = (page, title) => page.locator('[data-lane]').filter({ has: page.getByRole('link', { name: title, exact: true }) }).locator('[role="heading"] .title').textContent();
/**
 * A pointer carried from the middle of one element to the middle of another, as a hand would. The
 * target is measured once the carry began: a carry unfolds the folded columns.
 */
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
const zone = (page, laneTitle, column) => page.locator('[data-lane]').filter({ hasText: laneTitle }).locator(`[data-column-zone^="${column}|"]`);

test('chromium: stories laned by their epic, each head the epic with its state and progress, Not available before Without Epic (UC-WRK-49 check 2)', async (t) => {
  const { page, reads, errors } = await board(t);
  // Before the lanes, the cards' parents were read for their heads alone.
  const asked = reads.find((body) => body.group_by?.field === 'parent' && body.group_by.limit_per_group !== 1);
  assert.ok(asked, 'the lanes are a read grouped by parent');
  assert.equal(asked.group_by.limit_per_group, 200);
  assert.deepEqual(asked.filter, { field: 'level', op: 'EQ', value: 'story' }, 'of the board\'s filter');
  assert.deepEqual(asked.expand.filter((each) => each === 'progress' || each === 'part_of'), ['progress', 'part_of'], 'the heads carry progress');
  assert.ok(reads.some((body) => body.group_by?.field === 'bucket_id' && levelOf(body.filter) === 'story'), 'the columns keep their own read');

  assert.deepEqual(await laneTitles(page), ['Checkout redesign', 'Offline mode', 'Not available', 'Without Epic'], 'the epics in the server\'s order, Not available before Without, which names the level');
  const checkout = page.getByRole('heading').filter({ hasText: 'Checkout redesign' });
  assert.equal(await checkout.getByRole('link', { name: 'Checkout redesign', exact: true }).getAttribute('href'), `/items/${CHECKOUT.id}`, 'the head opens the epic');
  assert.match(await checkout.textContent(), /5 of 8/, 'its progress in words');
  assert.equal(await checkout.getByRole('progressbar').count(), 1, 'and as a bar');
  assert.match(await checkout.textContent(), /Open/, 'its state as text');
  assert.doesNotMatch(await checkout.textContent(), /Stor/, 'a parent\'s lane says its progress, not a count');
  assert.match(await page.getByRole('heading').filter({ hasText: 'Without Epic' }).textContent(), /1 Story/, 'the lane without one says what it holds by the level');
  assert.equal(await laneOfCard(page, 'Pay with a saved card'), 'Checkout redesign');
  assert.equal(await laneOfCard(page, 'Split payment between two cards'), 'Checkout redesign', 'in its own column of the lane');
  assert.equal(await laneOfCard(page, 'Wording of the store page'), 'Not available');
  assert.equal(await laneOfCard(page, 'Update the store screenshots'), 'Without Epic');
  assert.deepEqual(errors(), []);
});

// Scaled agile's programme board: the stories' columns are their own workflow's, and a lane's head
// is a feature running another workflow. Its status is named by that workflow.
test('chromium: a lane\'s head names its epic\'s status by the workflow its own type runs, not the cards\' (#s5)', async (t) => {
  const shape = (statuses) => ({ statuses: statuses.map(([key, name, category]) => ({ key, name, category, color_token: 'label-blue' })), steps: [] });
  const flow = (key, name, statuses) => ({ key, system: false, name, published: shape(statuses), draft: null, published_at: null, version: 1 });
  const typed = { ...APP, structure: { ...APP.structure, settings: { ...APP.structure.settings, ladder: APP.structure.settings.ladder.map((rung) => ({ ...rung, entry_types: [rung.key] })) } } };
  const workflows = {
    data: [
      flow('epic_flow', 'Epic flow', [['analysing', 'Analysing', 'TODO'], ['implementing', 'Implementing', 'IN_PROGRESS'], ['done', 'Done', 'DONE']]),
      flow('story_flow', 'Story flow', [['todo', 'To do', 'TODO'], ['doing', 'Doing', 'IN_PROGRESS'], ['done', 'Done', 'DONE']]),
    ],
    scheme: [{ container_id: APP.id, entry_type: 'epic', workflow: 'epic_flow' }, { container_id: APP.id, entry_type: 'story', workflow: 'story_flow' }],
  };
  const { page, errors } = await board(t, { place: typed, workflows, epicStatus: 'implementing' });
  const checkout = page.getByRole('heading').filter({ hasText: 'Checkout redesign' });
  assert.match(await checkout.textContent(), /Implementing/, 'the epic\'s status by its own workflow\'s name');
  assert.doesNotMatch(await checkout.textContent(), /implementing/, 'never its key');
  assert.deepEqual(errors(), []);
});

test('chromium: sub-tasks laned by their epic, a level further up; a drop across those lanes writes no parent and says why (UC-WRK-49 check 2)', async (t) => {
  const { page, reads, written, errors } = await board(t, { height: 1600, show: 'Sub-tasks', lanes: false });
  const lanesBy = page.getByLabel('Lanes by');
  const offered = await labelsOffered(lanesBy);
  assert.ok(offered.includes('Parent (Story)') && offered.includes('Epic'), `Lanes offers the parent and the level above it: ${offered}`);
  await choose(lanesBy, { label: 'Epic' });
  await page.getByRole('heading', { name: /Without Epic/ }).waitFor({ timeout: 5_000 });
  const asked = reads.find((body) => body.group_by?.field === 'ancestor.epic');
  assert.ok(asked, `the lanes are a read grouped by the epic: ${JSON.stringify(reads.map((body) => body.group_by))}`);
  assert.equal(asked.group_by.limit_per_group, 200);
  assert.equal(levelOf(asked.filter), 'sub_task', 'of the board\'s filter');
  assert.deepEqual(await laneTitles(page), ['Checkout redesign', 'Offline mode', 'Without Epic'], 'the epics in the server\'s order, then Without Epic');
  assert.equal(await laneOfCard(page, 'Card form validation'), 'Checkout redesign', 'a sub-task stands under its story\'s epic');
  assert.equal(await laneOfCard(page, 'Retry queue on reconnect'), 'Offline mode');

  const card = page.locator('[data-card]').filter({ hasText: 'Card form validation' });
  await carry(page, card, zone(page, 'Offline mode', 'false'));
  await page.getByRole('alert').filter({ hasText: 'The Sub-task stays under its Story' }).waitFor({ timeout: 5_000 });
  assert.equal(written.filter((each) => each.path.endsWith(':drop-on-group')).length, 0, 'no parent is written');
  assert.equal(await laneOfCard(page, 'Card form validation'), 'Checkout redesign', 'the card stays');
  assert.deepEqual(errors(), []);
});

test('chromium: the columns\' heads stand once above the lanes, each lane only cells, every column an equal share (scene #s5)', async (t) => {
  const { page, errors } = await board(t);
  for (const bucket of BUCKETS) {
    assert.equal(await page.getByRole('heading', { name: bucket.name, exact: true }).count(), 1, `${bucket.name} is headed once`);
  }
  const placed = await page.evaluate(() => {
    const box = (element) => { const rect = element.getBoundingClientRect(); return { x: Math.round(rect.x), width: Math.round(rect.width) }; };
    return {
      heads: [...document.querySelectorAll('.lanes-head h3')].map((each) => box(each.closest('.column'))),
      lanes: [...document.querySelectorAll('[data-lane]')].map((lane) => ({
        headed: lane.querySelectorAll('h3').length,
        cells: [...lane.querySelectorAll('[data-column-zone] > section')].map((cell) => ({ ...box(cell), name: cell.getAttribute('aria-label') })),
      })),
    };
  });
  assert.equal(placed.heads.length, BUCKETS.length, 'one head per column');
  assert.equal(new Set(placed.heads.map((each) => each.width)).size, 1, `the columns are equal shares: ${JSON.stringify(placed.heads)}`);
  for (const lane of placed.lanes) {
    assert.equal(lane.headed, 0, 'a lane repeats no column head');
    assert.deepEqual(lane.cells.map(({ x, width }) => ({ x, width })), placed.heads, 'each cell stands under its column\'s head');
  }
  assert.equal(placed.lanes[0].cells[0].name, `${BUCKETS[0].name} in Checkout redesign`, 'a cell is named by its column and its lane');
  assert.equal(await page.getByText('means done', { exact: true }).count(), 0, 'the laned board draws no tag on its done column (#s5)');
  assert.deepEqual(errors(), []);
});

test('chromium: 1440 — a card with a long epic stands inside its column (scene #s5)', async (t) => {
  const was = CHECKOUT.title;
  CHECKOUT.title = 'Checkout redesign for every market, every currency and every saved wallet';
  t.after(() => { CHECKOUT.title = was; });
  const { page, errors } = await board(t);
  await page.getByRole('heading').filter({ hasText: 'Checkout redesign for every market' }).waitFor({ timeout: 5_000 });
  const over = await page.locator('[data-column-zone]').evaluateAll((zones) => zones.flatMap((zone) => {
    const edge = zone.getBoundingClientRect().right;
    return [...zone.querySelectorAll('[data-card]')].filter((card) => card.getBoundingClientRect().right > edge + 0.5).map((card) => card.textContent.trim().slice(0, 40));
  }));
  assert.deepEqual(over, [], 'no card stands past its column');
  assert.deepEqual(errors(), []);
});

test('chromium: a card dropped on another lane is put under that lane\'s epic (UC-WRK-50 check 3, the parent)', async (t) => {
  const { page, written, errors } = await board(t, { height: 1600 });
  const card = page.locator('[data-card]').filter({ hasText: 'Update the store screenshots' });
  await carry(page, card, zone(page, 'Offline mode', DOING.id));
  await page.getByRole('link', { name: 'Update the store screenshots', exact: true }).locator('xpath=ancestor::*[@data-lane]').filter({ hasText: 'Offline mode' }).waitFor({ timeout: 5_000 });
  const drop = written.find((each) => each.path.endsWith(':drop-on-group'));
  assert.ok(drop, `a drop on another lane writes: ${JSON.stringify(written)}`);
  assert.deepEqual(drop.body, { field: 'parent', from: null, to: OFFLINE.id });
  assert.ok(written.some((each) => each.method === 'PATCH' && each.body?.bucket_id === DOING.id), 'and the column it was dropped in');
  assert.equal(await laneOfCard(page, 'Update the store screenshots'), 'Offline mode', 'the card stands in its new lane');
  assert.deepEqual(errors(), []);
});

test('chromium: by the keyboard, Alt with the arrow past a lane\'s last card carries it into the next lane, over Not available (UC-WRK-50 check 3)', async (t) => {
  const { page, written, errors } = await board(t);
  await page.getByRole('link', { name: 'Queue changes while offline', exact: true }).focus();
  await page.keyboard.press('Alt+ArrowDown');
  await page.getByRole('link', { name: 'Queue changes while offline', exact: true }).locator('xpath=ancestor::*[@data-lane]').filter({ hasText: 'Without Epic' }).waitFor({ timeout: 5_000 });
  const drop = written.find((each) => each.path.endsWith(':drop-on-group'));
  assert.deepEqual(drop?.body, { field: 'parent', from: OFFLINE.id, to: null }, 'Without Epic, past Not available');
  assert.equal(await laneOfCard(page, 'Queue changes while offline'), 'Without Epic');
  assert.deepEqual(errors(), []);
});

test('chromium: Not available takes no card, and a refusal of the server names the level (UC-WRK-50 check 3)', async (t) => {
  const { page, written } = await board(t, { height: 1600, refuse: (body) => body.to === null });
  const card = page.locator('[data-card]').filter({ hasText: 'Pay with a saved card' });
  await carry(page, card, zone(page, 'Not available', TODO.id));
  await page.getByRole('alert').filter({ hasText: 'The Story cannot be put under an entry you may not read.' }).waitFor({ timeout: 5_000 });
  assert.equal(written.filter((each) => each.path.endsWith(':drop-on-group')).length, 0, 'nothing is written');

  await carry(page, card, zone(page, 'Without Epic', TODO.id));
  await page.getByRole('alert').filter({ hasText: 'The Story cannot be put in Without Epic.' }).waitFor({ timeout: 5_000 });
  assert.match(await page.getByRole('alert').textContent(), /has to sit inside another entry/, 'with the server\'s reason');
  assert.equal(await laneOfCard(page, 'Pay with a saved card'), 'Checkout redesign', 'the card stays');
});

test('chromium: 390 × 844 — the lanes stand one under the other, each head the epic (UC-WRK-49 check 2)', async (t) => {
  const { page } = await board(t, { width: 390, height: 844, isMobile: true });
  assert.deepEqual(await laneTitles(page), ['Checkout redesign', 'Offline mode', 'Not available', 'Without Epic']);
  const widths = await page.locator('[data-lane]').evaluateAll((lanes) => lanes.map((lane) => lane.getBoundingClientRect().width));
  assert.ok(widths.every((width) => width <= 390), `a lane fits the phone: ${widths}`);
});

test('chromium: a board of epics has no columns of its own: grouped by open and done, and it says so (UC-WRK-49 check 1)', async (t) => {
  OFFLINE.completion = { is_completed: true };
  t.after(() => { OFFLINE.completion = { is_completed: false }; });
  const { page, reads, errors } = await board(t, { show: 'Epics', lanes: false });
  await page.locator('.board').getByRole('link', { name: 'Offline mode', exact: true }).waitFor({ timeout: 5_000 });
  const asked = reads.findLast((body) => levelOf(body.filter) === 'epic' && body.group_by?.field !== 'parent');
  assert.equal(asked?.group_by?.field, 'is_completed', `without a workflow the epics are grouped by done: ${JSON.stringify(asked?.group_by)}`);
  assert.equal(await page.getByRole('note').filter({ hasText: 'no columns of its own' }).textContent(), 'Grouped by open and done. This board has no columns of its own: the collection\'s columns carry the Stories.');
  // #s6e: the line runs across the board, from its first column to its last.
  const [line, first, last] = [await page.getByRole('note').filter({ hasText: 'no columns of its own' }).boundingBox(), await page.getByRole('region', { name: 'Open' }).boundingBox(), await page.getByRole('region', { name: 'Done' }).boundingBox()];
  assert.ok(line.x <= first.x + 1 && line.x + line.width >= last.x + last.width - 1, `the line runs across the board: ${JSON.stringify({ line, first, last })}`);
  for (const state of ['Open', 'Done']) {
    const head = page.locator('.board').getByRole('heading', { name: state, exact: true });
    assert.equal(await head.count(), 1, `a column for ${state}`);
    assert.equal(await head.locator('[data-shape="round"], [data-tone]').count() > 0, true, `${state} is drawn as its state's lozenge`);
  }
  assert.equal(await page.getByRole('region', { name: 'Open' }).getByRole('link', { name: 'Checkout redesign', exact: true }).count(), 1);
  assert.equal(await page.getByRole('region', { name: 'Done' }).getByRole('link', { name: 'Offline mode', exact: true }).count(), 1);
  assert.equal(await page.getByRole('button', { name: 'Create column' }).count(), 0, 'no column of its own to create');
  assert.equal(await page.getByRole('button', { name: /^Actions for (Open|Done)$/ }).count(), 0, 'no column actions');
  // #s6e: the bar names the grouping, and the view panel's Columns by offers no collection columns.
  await page.getByRole('button', { name: 'Group: Done', exact: true }).click();
  const columnsBy = page.getByRole('combobox', { name: 'Columns by' });
  await columnsBy.waitFor({ timeout: 5_000 });
  assert.equal(await chosenValue(columnsBy), 'is_completed', 'Columns by names the grouping the board shows');
  assert.equal((await offeredOptions(columnsBy)).filter((each) => each.value === 'bucket_id').length, 0, 'the collection\'s columns are offered on a board of another level');
  assert.deepEqual(errors(), []);
});

test('chromium: the board of the board\'s own level keeps its columns and says nothing (UC-WRK-49 check 1)', async (t) => {
  const { page, reads } = await board(t, { lanes: false });
  await page.getByRole('heading', { name: 'To do', exact: true }).waitFor({ timeout: 5_000 });
  assert.equal(reads.findLast((body) => levelOf(body.filter) === 'story' && body.group_by?.field !== 'parent')?.group_by?.field, 'bucket_id');
  assert.equal(await page.getByRole('note').filter({ hasText: 'no columns of its own' }).count(), 0);
  assert.equal(await page.getByRole('button', { name: /^Group: / }).count(), 0, 'a board of its own columns names no grouping in its bar');
});

test('chromium: the board shown without a level shows the board\'s own level in its columns, the epics not among them (#s4, #s5)', async (t) => {
  const { page, reads, rows } = await board(t, { lanes: false, show: null });
  if (await page.locator('[data-opener="view"]:visible').count()) await page.keyboard.press('Escape');
  const story = rows.find((row) => row.parent_id !== null);
  await page.getByRole('link', { name: story.title, exact: true }).first().waitFor({ timeout: 5_000 });
  assert.equal(levelOf(reads.findLast((body) => body.group_by?.field === 'bucket_id')?.filter), 'story', 'the board reads its own level');
  assert.equal(reads.filter((body) => body.group_by?.field === 'bucket_id' && levelOf(body.filter) !== 'story').length, 0, 'no board read brings the epics into the columns');
});

/** A card on the board, by its title. */
const cardOf = (page, title) => page.getByRole('article').filter({ has: page.getByRole('link', { name: title, exact: true }) });
/** A card's parent chip: its words, and where it leads, or null where it leads nowhere. */
const chipOf = async (page, title) => {
  const chip = cardOf(page, title).locator('.parent-chip');
  if ((await chip.count()) !== 1) return [`${await chip.count()} chips`, null];
  return [(await chip.textContent()).trim(), await chip.getAttribute('href')];
};

test('chromium: laned by epic, a card shows its epic from the lane\'s head and its children done, Not available without a link (UC-WRK-49 check 4)', async (t) => {
  const { page, reads, errors } = await board(t);
  const asked = reads.findLast((body) => body.group_by?.field === 'bucket_id');
  assert.deepEqual(asked.expand.filter((each) => each === 'progress' || each === 'part_of'), ['progress', 'part_of'], 'the board\'s read carries each card\'s progress and parent');
  await cardOf(page, 'Pay with a saved card').waitFor({ timeout: 5_000 });
  assert.deepEqual(await chipOf(page, 'Pay with a saved card'), ['Checkout redesign', `/items/${CHECKOUT.id}`], 'the card names its epic and leads to it');
  assert.deepEqual(await chipOf(page, 'Queue changes while offline'), ['Offline mode', `/items/${OFFLINE.id}`]);
  assert.deepEqual(await chipOf(page, 'Wording of the store page'), ['Not available', null], 'an epic the reader may not read: no link, no id (P-05)');
  assert.deepEqual(await chipOf(page, 'Update the store screenshots'), ['No parent', null], 'a story without an epic says so');
  const pay = cardOf(page, 'Pay with a saved card');
  assert.match(await pay.textContent(), /2 of 3/, 'its children done, in words');
  assert.equal(await pay.getByRole('progressbar', { name: '2 of 3' }).count(), 1, 'and as a bar');
  // #s5, #s6e: the bar stands under the chip, at the card's start, the count after it.
  const [chip, bar, words] = [await pay.getByRole('link', { name: 'Checkout redesign', exact: true }).boundingBox(), await pay.getByRole('progressbar', { name: '2 of 3' }).boundingBox(), await pay.getByText('2 of 3', { exact: true }).boundingBox()];
  assert.ok(bar.y >= chip.y + chip.height && words.y >= chip.y + chip.height && bar.x <= chip.x + 1 && words.x > bar.x, `the bar under the chip, then the count: ${JSON.stringify({ chip, bar, words })}`);
  assert.equal(await cardOf(page, 'Wording of the store page').getByRole('progressbar').count(), 0, 'no bar without children');
  assert.equal(await pay.locator('.footer .count svg').count(), 0, 'the progress, not the parts\' count a second time');
  assert.deepEqual(errors(), []);
});

test('chromium: not laned, a card names its epic from one read of the parents (UC-WRK-49 check 4)', async (t) => {
  const { page, reads, errors } = await board(t, { lanes: false });
  await cardOf(page, 'Pay with a saved card').waitFor({ timeout: 5_000 });
  await cardOf(page, 'Pay with a saved card').locator('.parent-chip', { hasText: 'Checkout redesign' }).waitFor({ timeout: 5_000 }).catch(() => undefined);
  const parents = reads.filter((body) => body.group_by?.field === 'parent' && levelOf(body.filter) === 'story');
  assert.equal(parents.length, 1, 'one read of the stories\' parents');
  assert.equal(parents[0].group_by.limit_per_group, 1, 'which asks for the heads, not the cards');
  assert.deepEqual(parents[0].filter, { field: 'level', op: 'EQ', value: 'story' }, 'of the board\'s filter');
  assert.deepEqual(await chipOf(page, 'Pay with a saved card'), ['Checkout redesign', `/items/${CHECKOUT.id}`]);
  assert.deepEqual(await chipOf(page, 'Wording of the store page'), ['Not available', null]);
  assert.deepEqual(await chipOf(page, 'Update the store screenshots'), ['No parent', null]);
  assert.deepEqual(errors(), []);
});

test('chromium: not laned, the parents\' read continues past its first page, so a card on a later page still names its epic (UC-WRK-49 check 4)', async (t) => {
  const { page, reads, errors } = await board(t, { lanes: false, pagedParents: true });
  await cardOf(page, 'Queue changes while offline').locator('.parent-chip', { hasText: 'Offline mode' }).waitFor({ timeout: 5_000 }).catch(() => undefined);
  const pages = reads.filter((body) => body.group_by?.field === 'parent' && body.group_by.limit_per_group === 1).map((body) => body.group_by.groups_cursor ?? null);
  assert.deepEqual(pages.filter((cursor) => cursor !== null), ['1', '2', '3'], `every page of the parents is read, each after the one before: ${pages}`);
  assert.deepEqual(await chipOf(page, 'Queue changes while offline'), ['Offline mode', `/items/${OFFLINE.id}`], 'a parent of the second page names its card');
  assert.deepEqual(await chipOf(page, 'Update the store screenshots'), ['No parent', null], 'and the last page says which have none');
  assert.deepEqual(errors(), []);
});

// The epic tops the ladder: one without a parent elsewhere draws no chip.
test('chromium: a board of epics shows each epic\'s parent in another place, and no chip where it has none (UC-WRK-49 check 4, scene #s6e)', async (t) => {
  CHECKOUT.part_of = { id: '01a0e2e0-0000-7000-8000-0000000059a1', available: true, title: 'Faster checkout everywhere', collection_id: '01a0e2e0-0000-7000-8000-0000000059a2', type: 'TASK', level: 'initiative' };
  CHECKOUT.progress = { done: 5, total: 8 };
  t.after(() => { delete CHECKOUT.part_of; delete CHECKOUT.progress; });
  const { page, errors } = await board(t, { show: 'Epics', lanes: false });
  await cardOf(page, 'Checkout redesign').waitFor({ timeout: 5_000 });
  assert.deepEqual(await chipOf(page, 'Checkout redesign'), ['Faster checkout everywhere', '/items/01a0e2e0-0000-7000-8000-0000000059a1'], 'the parent in another place, by its title');
  assert.deepEqual(await chipOf(page, 'Offline mode'), ['0 chips', null], 'a top level names no parent it cannot have');
  assert.match(await cardOf(page, 'Checkout redesign').textContent(), /5 of 8/);
  assert.deepEqual(errors(), []);
});

/** A saved board of the place, as a template saves it: the stories, grouped by `field`. */
const savedBoard = (n, name, field) => ({
  id: `01a0e2e0-0000-7000-8000-0000000059c${n}`, key: `board_${n}`, scope_type: 'HUB', scope_id: APP.parent_id, owner_id: ACCOUNT.id, name, layout: 'KANBAN',
  query: { scope_container_id: APP.parent_id, filter: { field: 'level', op: 'EQ', value: 'story' } },
  grouping: { field }, visible_fields: [], sharing: 'PLACE', queue: false, queue_position: null, version: 1,
});
/** The columns drawn, by the value each stands for, in order. */
const columnKeys = (page) => page.locator('[data-column-zone]').evaluateAll((zones) => zones.map((zone) => zone.getAttribute('data-column-zone')));

// From the bucket board, a saved board grouped by another field opens in place where the replica
// holds that board already, with no failure, and the bar's Board afterwards has its own columns.
for (const [name, field, expected] of [['Board by parent', 'parent', [CHECKOUT.id, OFFLINE.id, 'UNAVAILABLE', 'none']], ['Board by type', 'entry_type', ['story']]]) {
  test(`chromium: from the Board, ${name} opens in place without an error, and the Board after it has its columns again (UC-WRK-49 check 2)`, async (t) => {
    const views = [savedBoard(1, 'Board by parent', 'parent'), savedBoard(2, 'Board by type', 'entry_type')];
    const { page, reads, errors } = await board(t, { views, atAddress: true, show: null, lanes: false });
    const opened = async () => {
      await chooseView(page, name);
      await page.waitForURL(/[?&]view=/);
      await page.locator(`[data-column-zone="${expected[0]}"]`).waitFor({ timeout: 5_000 }).catch(() => assert.fail(`the grouped board is not drawn: ${JSON.stringify(errors())}`));
      assert.ok(reads.some((body) => body.group_by?.field === field && body.group_by.limit_per_group !== 1), 'the view\'s grouping is read');
      assert.deepEqual(await columnKeys(page), expected, 'a column per group');
      assert.equal(await page.getByText('This screen stopped working').count(), 0, 'no failure is shown');
    };
    const plain = async () => {
      await chooseView(page, 'Board');
      await page.waitForURL(/[?&]layout=board/);
      await page.locator(`[data-column-zone="${BUCKETS[1].id}"]`).waitFor({ timeout: 5_000 }).catch(() => assert.fail('the Board keeps the view\'s grouping'));
      assert.deepEqual(await columnKeys(page), BUCKETS.map((bucket) => bucket.id), 'every column of the board again');
      assert.equal(await page.getByText(/changed/).count(), 0, 'the Board carries none of the view\'s state as a change');
      assert.equal(await page.getByText('This screen stopped working').count(), 0, 'no failure is shown');
    };
    assert.deepEqual(await columnKeys(page), BUCKETS.map((bucket) => bucket.id), 'the bucket board first');
    await opened();
    await plain();
    // Opened again from a fresh load, the replica draws the grouped board at once: the switch in place.
    await page.goto(`${served.origin}/collections/${APP.id}?layout=board`);
    await page.locator(`[data-column-zone="${BUCKETS[1].id}"]`).waitFor({ timeout: 10_000 });
    await opened();
    assert.equal(await page.getByRole('button', { name: 'Reload' }).count(), 0, 'no failure to reload away');
    assert.deepEqual(errors(), [], 'the switch in place throws nothing');
    await plain();
    assert.deepEqual(errors(), []);
  });
}


// A saved board grouped by status with lanes by the epic (a template's *Board by epic*): from it the
// Board opens with its own columns and no failure, and back on the view the Board's *Create column*
// is gone again — a view's board is a board of its own, nothing of the other is kept.
const byEpicBoard = (t, size = {}) => {
  const shape = (statuses) => ({ statuses: statuses.map(([key, name, category]) => ({ key, name, category, color_token: 'label-blue' })), steps: [] });
  const workflows = {
    data: [{ key: 'story_flow', system: false, name: 'Story flow', published: shape([['todo', 'To do', 'TODO'], ['doing', 'Doing', 'IN_PROGRESS'], ['done', 'Done', 'DONE']]), draft: null, published_at: null, version: 1 }],
    scheme: [{ container_id: APP.id, entry_type: 'story', workflow: 'story_flow' }],
  };
  const typed = { ...APP, structure: { ...APP.structure, settings: { ...APP.structure.settings, ladder: APP.structure.settings.ladder.map((rung) => ({ ...rung, entry_types: [rung.key] })) } } };
  const byEpic = { ...savedBoard(3, 'Board by epic', 'status'), grouping: { field: 'status', lanes_by: 'ancestor.epic' } };
  return board(t, { views: [byEpic], place: typed, workflows, atAddress: true, show: null, lanes: false, ...size });
};
test('chromium: from a board by status in lanes by epic, the Board opens without an error, and the view again has no Create column (UC-WRK-49 check 2)', async (t) => {
  const { page, errors } = await byEpicBoard(t);
  const createColumn = page.getByRole('button', { name: 'Create column', exact: true });
  const laned = async () => {
    await chooseView(page, 'Board by epic');
    await page.waitForURL(/[?&]view=/);
    await page.getByRole('heading', { name: /Without Epic/ }).waitFor({ timeout: 5_000 }).catch(() => assert.fail(`the lanes are not drawn: ${JSON.stringify(errors())}`));
    assert.deepEqual(await page.locator('.heads [data-part="head"] h3 [aria-hidden="true"]').allTextContents(), ['To do', 'Doing', 'Done'], 'a column per status of the stories\' workflow');
    assert.equal(await createColumn.count(), 0, 'a board by status creates no column');
  };
  const plain = async () => {
    await chooseView(page, 'Board');
    await page.waitForURL(/[?&]layout=board/);
    await page.locator(`[data-column-zone="${BUCKETS[1].id}"]`).waitFor({ timeout: 5_000 }).catch(() => assert.fail(`the Board is not drawn: ${JSON.stringify(errors())}`));
    assert.deepEqual(await columnKeys(page), BUCKETS.map((bucket) => bucket.id), 'every column of the board');
    await createColumn.waitFor({ timeout: 5_000 }).catch(async () => assert.fail(`the Board offers no Create column: ${JSON.stringify(errors())}`));
    assert.equal(await page.getByText('Something did not work').count(), 0, 'no failure is shown');
    assert.deepEqual(errors(), [], 'the switch throws nothing');
  };
  assert.equal(await createColumn.count(), 1, 'the Board first, with its Create column');
  await laned();
  await plain();
  await laned();
  assert.equal(await page.getByRole('heading', { level: 3, name: 'To do' }).count(), 1, 'one head per column, none of the Board\'s left over');
  // A folded lane is a row of counts under the columns: the Board opens from it as well.
  await page.getByRole('button', { name: 'Fold “Without Epic”' }).click();
  await page.getByRole('button', { name: 'Show “Without Epic”' }).waitFor({ timeout: 5_000 });
  await plain();
  await laned();
  assert.deepEqual(errors(), []);
});

// Wider than the content's measure, a board in lanes fills the page from its own edges; the page
// stands as wide and where it stands in every other view.
test('chromium: 1920 × 1080, the board in lanes stands as wide as the plain board, at the same place', async (t) => {
  const { page, errors } = await byEpicBoard(t, { width: 1920, height: 1080 });
  const bar = () => page.locator('[data-tour="layouts"]').evaluate((element) => { const rect = element.getBoundingClientRect(); return { start: Math.round(rect.left), width: Math.round(rect.width) }; });
  const plain = await bar();
  await chooseView(page, 'Board by epic');
  await page.getByRole('heading', { name: /Without Epic/ }).waitFor({ timeout: 5_000 });
  assert.deepEqual(await bar(), plain, 'the same width and start as the plain board');
  assert.deepEqual(errors(), []);
});

// A board wider than the page scrolls within the page's own width: what scrolls past an edge ends
// under that edge's fade, the plain board and the board in lanes alike.
for (const laned of [false, true]) {
  test(`chromium: 1024 × 768, the ${laned ? 'board in lanes' : 'plain board'} scrolled sideways ends at the page's edge, under its fade`, async (t) => {
    const { page, errors } = await board(t, { width: 1024, height: 768, epics: 3, ...(laned ? {} : { atAddress: true, show: null, lanes: false }) });
    await page.keyboard.press('Escape');
    const scroller = page.locator('.board');
    // Scrolled once its columns stand: past the start, with more past the end, both fades shown.
    await page.waitForFunction(() => { const element = document.querySelector('.board'); return element && element.scrollWidth > element.clientWidth + 100; }, null, { timeout: 10_000 });
    await scroller.evaluate((element) => { element.scrollLeft = (element.scrollWidth - element.clientWidth) / 2; });
    await page.locator('.frame[data-more-start][data-more-end]').waitFor({ timeout: 5_000 });
    const boxes = await scroller.evaluate((element) => {
      const inline = (box) => ({ start: Math.round(box.left), end: Math.round(box.right) });
      const style = getComputedStyle(element);
      return { scroller: inline(element.getBoundingClientRect()), page: inline(element.closest('.frame').getBoundingClientRect()), wider: element.scrollWidth > element.clientWidth, padding: [style.paddingInlineStart, style.paddingInlineEnd] };
    });
    assert.ok(boxes.wider, 'the board is wider than the page');
    assert.deepEqual(boxes.scroller, boxes.page, 'the scroller clips at the page\'s edges, where the fades stand');
    assert.deepEqual(boxes.padding, ['0px', '0px'], 'nothing scrolls beyond them');
    assert.deepEqual(errors(), []);
  });
}

/** The board's own box and where its sticky parts stand, as the reader sees them. */
const placed = (page) => page.evaluate(() => {
  const box = (element) => { const rect = element.getBoundingClientRect(); return { x: Math.round(rect.x), y: Math.round(rect.y), bottom: Math.round(rect.bottom) }; };
  const board = document.querySelector('.board');
  const heads = document.querySelector('.heads');
  const under = [...document.querySelectorAll('[data-lane]')].find((lane) => { const rect = lane.getBoundingClientRect(); return rect.top < heads.getBoundingClientRect().bottom && rect.bottom > heads.getBoundingClientRect().bottom + 40; });
  return { board: box(board), heads: box(heads), firstHead: box(heads.firstElementChild), lane: under?.getAttribute('data-lane'), laneHead: under ? box(under.querySelector('.parent-lane')) : undefined };
});
const settled = (page) => page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));

// Laned by epic, the board is the one scroller both ways.
test('chromium: 1024 × 768, laned by epic — the columns\' heads stay at the top with their totals, a lane\'s head under them and at the start, while the board scrolls both ways (UC-WRK-49 check 2)', async (t) => {
  const { page, rows, errors } = await board(t, { epics: 12, width: 1024, height: 768 });
  await page.keyboard.press('Escape');
  const scroller = page.locator('.board');
  const sizes = await scroller.evaluate((element) => ({ high: element.scrollHeight - element.clientHeight, wide: element.scrollWidth - element.clientWidth, page: document.scrollingElement.scrollHeight - innerHeight }));
  assert.ok(sizes.high > 600 && sizes.wide > 100, `the board scrolls both ways: ${JSON.stringify(sizes)}`);
  assert.ok(sizes.page <= 1, `the page itself does not scroll: ${JSON.stringify(sizes)}`);
  assert.match(await page.locator('.heads > *').first().textContent(), new RegExp(`\\b${rows.filter((row) => row.bucket_id === TODO.id).length}\\b`), 'a column\'s head counts it across every lane');

  await scroller.evaluate((element) => { element.scrollTop = 900; });
  await settled(page);
  const down = await placed(page);
  assert.ok(Math.abs(down.heads.y - down.board.y) <= 1, `the columns' heads stay at the board's top: ${JSON.stringify(down)}`);
  assert.ok(down.lane && Math.abs(down.laneHead.y - down.heads.bottom) <= 1, `the head of the lane in view stands under them: ${JSON.stringify(down)}`);
  await scroller.evaluate((element) => { element.scrollTop = 1500; });
  await settled(page);
  const further = await placed(page);
  assert.ok(Math.abs(further.heads.y - down.heads.y) <= 1 && further.lane !== down.lane && Math.abs(further.laneHead.y - further.heads.bottom) <= 1, `further down the next lane's head takes its place: ${JSON.stringify(further)}`);

  const moved = await scroller.evaluate((element) => { element.scrollLeft = 150; return element.scrollLeft; });
  await settled(page);
  const across = await placed(page);
  assert.ok(moved > 50 && Math.abs(across.firstHead.x - (further.firstHead.x - moved)) <= 1, `the columns move sideways: ${JSON.stringify({ further, across })}`);
  assert.ok(Math.abs(across.laneHead.x - further.laneHead.x) <= 1 && Math.abs(across.heads.y - further.heads.y) <= 1, `the lane's head stays at the start, the heads at the top: ${JSON.stringify({ further, across })}`);
  assert.deepEqual(errors(), []);
});

test('chromium: 1024 × 768, laned by epic — a card that takes focus stops below the columns\' and its lane\'s heads (WCAG 2.4.11)', async (t) => {
  const { page, errors } = await board(t, { epics: 12, width: 1024, height: 768 });
  await page.keyboard.press('Escape');
  // A card of a lane further down, scrolled until it stands just under the columns' heads: in
  // sight, so focus by Tab or Shift+Tab would leave it where the heads cover it.
  const card = page.locator('[data-lane]').filter({ hasText: 'Epic number 5' }).locator('[data-card]').first();
  await card.evaluate((element) => {
    const board = element.closest('.board');
    board.scrollTop += element.getBoundingClientRect().top - board.getBoundingClientRect().top - 20;
  });
  await settled(page);
  await card.getByRole('link').first().focus();
  await settled(page);
  const at = await card.evaluate((element) => {
    const lane = element.closest('[data-lane]').querySelector('.parent-lane').getBoundingClientRect();
    return { card: Math.round(element.getBoundingClientRect().top), heads: Math.round(document.querySelector('.heads').getBoundingClientRect().bottom), lane: Math.round(lane.bottom) };
  });
  assert.ok(at.card >= at.heads && at.card >= at.lane - 1, `the focused card stands below the heads: ${JSON.stringify(at)}`);
  assert.deepEqual(errors(), []);
});

test('chromium: 640 × 360 (1280 × 720 at 200 %), laned by epic — the page is not bounded: its head and the board scroll with it (WCAG 1.4.10)', async (t) => {
  const { page, errors } = await board(t, { epics: 3, width: 640, height: 360 });
  await page.keyboard.press('Escape');
  assert.equal(await page.locator('main').getAttribute('data-filled'), null, 'a short window gets no filled page');
  const sizes = await page.evaluate(() => ({ page: document.scrollingElement.scrollHeight - innerHeight }));
  assert.ok(sizes.page > 0, `the page scrolls: ${JSON.stringify(sizes)}`);
  const add = page.getByRole('button', { name: /^Add/ }).first();
  await add.scrollIntoViewIfNeeded();
  assert.ok(await add.isVisible(), 'the head\'s primary is reachable');
  assert.deepEqual(errors(), []);
});

test('chromium: laned by epic, every lane folds to one line of counts under its columns, kept on this device (UC-WRK-49 check 2)', async (t) => {
  const { page, errors } = await board(t, { epics: 3, width: 1440, height: 900 });
  await page.keyboard.press('Escape');
  await page.getByRole('button', { name: 'Fold every lane' }).click();
  await page.getByRole('button', { name: 'Show every lane' }).waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[data-lane] [data-card]').count(), 0, 'no card stands in a folded lane');
  const epic = page.locator('[data-lane]').filter({ hasText: 'Epic number 1' });
  assert.deepEqual(await epic.locator('.lane-counts > *').evaluateAll((counts) => counts.map((count) => [count.querySelector('.visually-hidden').textContent, count.querySelector('[aria-hidden="true"]').textContent])), BUCKETS.map((bucket) => [`${bucket.name} · 1`, '1']), 'each count under its column, named in words a reader reads out');
  const [count, column] = [await epic.locator('.lane-counts > *').nth(1).boundingBox(), await page.locator('.heads > *').nth(1).boundingBox()];
  assert.ok(count.x >= column.x - 1 && count.x + count.width <= column.x + column.width + 1, `a count stands under its column: ${JSON.stringify({ count, column })}`);
  assert.deepEqual(JSON.parse(await page.evaluate(() => Object.entries(localStorage).find(([key]) => key.startsWith('hubtask.lanes.'))?.[1] ?? '[]')).length, (await laneTitles(page)).length, 'the folded lanes are kept on this device');

  // Drawn again, the board opens with them folded.
  await chooseView(page, 'List');
  await chooseView(page, 'Board');
  await page.getByRole('button', { name: 'Show every lane' }).waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[data-lane] [data-card]').count(), 0);
  await page.getByRole('button', { name: 'Show every lane' }).click();
  await page.locator('[data-lane] [data-card]').first().waitFor({ timeout: 5_000 });
  assert.deepEqual(errors(), []);
});
