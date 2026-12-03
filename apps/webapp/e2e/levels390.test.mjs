// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The levels' scenes at 390×844 (clients.md §6, `levels390`): each scene of the concept opened on a
// phone, as a person holds it, asserting three things only - nothing scrolls sideways, the scene's
// words and controls stand in view, and none of them is cut at the screen's edge. What each scene
// does is proven by its own walk at desktop width; this suite holds the phone's layout of:
//
// * #s3 the level editor - UC-WRK-47 checks 2 and 3;
// * #s4 a hub's ladder - UC-WRK-47 check 5;
// * #s5 the board laned by epic - UC-WRK-49 check 2;
// * #s6 the stories grouped by their epic, and the tree - UC-WRK-49 checks 1 and 2;
// * #s7 an entry opened - UC-WRK-48 check 1 and UC-WRK-49 check 4;
// * #s8 the portfolio's list of initiatives - UC-WRK-48 check 3;
// * #s9 the classic tree with numbers - UC-WRK-49 check 1;
// * #s10 the start, *Note* beside *Entry* - UC-DOC-19 check 1;
// * #s10e the ＋ Add sheet and #s10f a hub's *Settings → Products* - UC-WRK-50 checks 6 and 18;
// * #s10j a collection's *From this hub's products* - UC-WRK-50 check 7;
// * #s12 a note in a hub without the Wiki - UC-DOC-19 check 3.
//
// The answers are the minimal ones of the suites that walk each scene at 1440.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sharedChromium } from './browser.mjs';
import { ACCOUNT, BUCKETS, HUB, SCRUM_APP, SCRUM_LEVELS } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';
import { PD, PD_PAGES, WEB, served, stubFor } from './kompassstub.mjs';

test.after(() => served.close());

const WIDTH = 390;
const PHONE = { width: WIDTH, height: 844, isMobile: true };
const done = { next_cursor: null, has_more: false };

/**
 * The phone's three promises for one scene: the page no wider than the screen, each part drawn, and
 * each part between the screen's edges and not clipped by a box that hides what overflows it. A part
 * in a box that scrolls is reachable and so not cut. Edges are compared to the hundredth of a pixel,
 * so a sub-pixel rounding of a layout that fits is not taken for a cut. Every problem is said at once.
 */
async function fitsThePhone(page, scene, parts) {
  const problems = [];
  for (const [name, part] of Object.entries(parts)) {
    const shown = part.filter({ visible: true }).first();
    await shown.waitFor({ timeout: 10_000 }).catch(() => {});
    if (!(await shown.isVisible())) {
      problems.push(`${name} is not in view`);
      continue;
    }
    const { start, end, clip } = await shown.evaluate((element) => {
      const round = (value) => Math.round(value * 100) / 100;
      const box = element.getBoundingClientRect();
      let clip = null;
      for (let box2 = element.parentElement; box2 && box2 !== document.documentElement; box2 = box2.parentElement) {
        if (!['hidden', 'clip'].includes(getComputedStyle(box2).overflowX)) continue;
        const edges = box2.getBoundingClientRect();
        if (round(box.left) < round(edges.left) || round(box.right) > round(edges.right)) {
          clip = `${box2.tagName.toLowerCase()}.${[...box2.classList].join('.')} at ${round(edges.left)}–${round(edges.right)} px`;
          break;
        }
      }
      return { start: round(box.left), end: round(box.right), clip };
    });
    if (start < 0 || end > WIDTH) problems.push(`${name} stands at ${start}–${end} px, outside 0–${WIDTH}`);
    if (clip) problems.push(`${name} at ${start}–${end} px is cut by ${clip}`);
  }
  const wide = await page.evaluate(() => document.documentElement.scrollWidth);
  if (wide > WIDTH) problems.push(`the page is ${wide} px wide and scrolls sideways by ${wide - WIDTH} px`);
  assert.deepEqual(problems, [], `${scene} at ${WIDTH} px`);
}

// #s3 - the level editor (levels.test.mjs).
const level = (key, shape, extra = {}) => ({
  key, shape, system: false, name: key[0].toUpperCase() + key.slice(1).replace('_', '-'), plural_name: null, translations: {}, icon: 'flag',
  rank: 0, children: [], standalone: false, nests: 0, board: false, hub_id: null, archived: false, version: 1, ...extra,
});
const system = (key, shape, icon) => level(key, shape, { system: true, name: null, icon, version: 0 });
const workflowsOption = (name, on) => ({
  module: 'WORKFLOWS', option: name, setting: `module.workflows.${name}`, kind: 'CHOICE', collection: false, standard: false,
  needs: [], value: on ? 'ON' : 'OFF', on, source: 'WORKSPACE',
});

/** The level editor at 390×844, its levels read. */
async function editor(t) {
  const levels = [level('epic', 'TASK', { standalone: true }), system('task', 'TASK', 'task'), system('work_package', 'WORK_PACKAGE', 'work-package'), system('activity', 'ACTIVITY', 'activity')];
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS'], ...PHONE,
    answer: (method, path) => {
      if (path === '/levels' && method === 'GET') return { json: { data: levels.map((each, rank) => ({ ...each, rank })), release_waiting: false } };
      if (path === '/tenant/modules/WORKFLOWS/options' && method === 'GET') return { json: { data: [workflowsOption('own_levels', true), workflowsOption('drafts', true)] } };
      return undefined;
    },
  });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}/administration/levels`);
  return { ...walk, table: walk.page.getByRole('table', { name: 'Levels' }) };
}

test('chromium: #s3 at 390×844 - the level editor\'s levels and Add level stand on the phone (UC-WRK-47 check 2)', async (t) => {
  const { page, table, errors } = await editor(t);
  await fitsThePhone(page, '#s3', {
    'the row Epic': table.getByRole('row').filter({ hasText: 'Epic' }),
    'the row Work package': table.getByRole('row').filter({ hasText: 'Work package' }),
    'More for Epic': table.getByRole('button', { name: 'More for Epic' }),
    'Add level': page.getByRole('button', { name: 'Add level' }),
  });
  assert.deepEqual(errors(), []);
});

test('chromium: #s3 at 390×844 - the insert row\'s name, shape, Add here and Cancel stand on the phone (UC-WRK-47 check 3)', async (t) => {
  const { page, table, errors } = await editor(t);
  await page.getByRole('button', { name: 'Add level' }).click();
  await fitsThePhone(page, '#s3 inserting', {
    'the new level\'s name': table.getByRole('textbox', { name: 'Name of the new level' }),
    'its shape': table.getByRole('combobox', { name: 'Shape' }),
    'Add here': table.getByRole('button', { name: 'Add here' }),
    'Cancel': table.getByRole('button', { name: 'Cancel' }),
  });
  assert.deepEqual(errors(), []);
});

// #s4 - a hub's ladder at Types & forms (ladder.test.mjs).
const LADDER_LEVELS = [
  level('epic', 'TASK', { standalone: true, children: ['story'] }), level('feature', 'TASK'), level('story', 'TASK', { standalone: true, children: ['sub_task'] }),
  system('task', 'TASK', 'task'), system('work_package', 'WORK_PACKAGE', 'work-package'), level('sub_task', 'WORK_PACKAGE'), system('activity', 'ACTIVITY', 'activity'),
].map((each, rank) => ({ ...each, rank }));
const HUB_LADDER = [
  { key: 'epic', shape: 'TASK', name: null, standalone: true, nests: 0, board: false },
  { key: 'story', shape: 'TASK', name: null, standalone: true, nests: 0, board: true },
  { key: 'sub_task', shape: 'WORK_PACKAGE', name: null, standalone: false, nests: 0, board: false },
];
const entryType = (key, levelKey, icon, color, position) => ({
  key, level: 'TASK', level_key: levelKey, system: false, name: key[0].toUpperCase() + key.slice(1), icon, color_token: color, completable: true, workflow: true,
  record: false, schedulable: true, estimable: true, allowed_children: [], position, archived: false, version: 1, description: '', translations: {},
});

test('chromium: #s4 at 390×844 - a hub\'s ladder, its rungs and their controls stand on the phone (UC-WRK-47 check 5)', async (t) => {
  const hub = {
    ...HUB, name: 'Mobile app',
    structure: {
      preset: null,
      settings: {
        levels: [{ type: 'TASK', name: null }], fields: { TASK: { capabilities: ['COMPLETION'] } }, ladder: HUB_LADDER,
        views: { offered: ['LIST_COLLAPSED', 'KANBAN'], default: 'LIST_COLLAPSED' }, counts: { figure: 'OPEN', field_key: null },
        completion: 'MANUAL', capture: [], celebration: 'ALL', automation: [],
      },
      sources: { levels: 'HUB' }, locks: {}, counts_clipped: null,
    },
  };
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS'], ...PHONE,
    answer: (method, path, query) => {
      if (path === '/levels' && method === 'GET') return { json: { data: LADDER_LEVELS, release_waiting: false } };
      if (path === '/entry-types' && method === 'GET') return { json: { data: [entryType('epic', 'epic', 'zap', 'violet', 0), entryType('story', 'story', 'star', 'green', 1), entryType('bug', 'story', 'circle-alert', 'red', 2)] } };
      if (path === '/tenant/modules/WORKFLOWS/options' && method === 'GET') return { json: { data: [workflowsOption('own_levels', true)] } };
      if (path === `/containers/${hub.id}` && method === 'GET') return { json: hub };
      if (path === '/containers' && query.get('type') === 'HUB') return { json: { data: [hub], items: [], page: done } };
      return undefined;
    },
  });
  t.after(walk.close);
  const { page } = walk;
  await page.goto(`${served.origin}/hubs/${hub.id}/settings/types`);
  // The ladder's box has no role of its own; its rungs are groups named by their levels.
  const ladder = page.locator('[data-ladder]');
  await fitsThePhone(page, '#s4', {
    'the rung Epic': ladder.getByRole('group', { name: 'Epic' }),
    'the rung Story': ladder.getByRole('group', { name: 'Story' }),
    'the rung Sub-task': ladder.getByRole('group', { name: 'Sub-task' }),
    'More for Story': ladder.getByRole('button', { name: 'More for Story' }),
    'Add a level from the workspace': ladder.getByRole('button', { name: 'Add a level from the workspace' }),
    'the hub\'s own ladder said': ladder.getByText('This hub chose its own ladder. Another hub\'s ladder does not change.'),
  });
  assert.deepEqual(walk.errors(), []);
});

// #s5, #s6, #s9 - the Scrum collection's stories under their epics (boardbyparent.test.mjs, levelviews.test.mjs).
const APP = SCRUM_APP;
const [TODO, DOING] = BUCKETS;
const entry = (n, title, levelKey, extra = {}) => ({
  id: `01a0e2e0-0000-7000-8000-0000000039${n}`, type: levelKey === 'sub_task' ? 'WORK_PACKAGE' : 'TASK', level: levelKey, title,
  collection_id: APP.id, parent_id: null, depth: 0, order_key: `a${n}`, version: 1, number: Number(n), completion: { is_completed: false },
  labels: [], label_ids: [], bucket_id: TODO.id, ...extra,
});
const CHECKOUT = entry('01', 'Checkout redesign', 'epic');
const OFFLINE = entry('02', 'Offline mode', 'epic');
const HIDDEN = '01a0e2e0-0000-7000-8000-000000003999';
const STORIES = [
  entry('11', 'Pay with a saved card', 'story', { parent_id: CHECKOUT.id, depth: 1, progress: { done: 2, total: 3 } }),
  entry('12', 'Queue changes while offline', 'story', { parent_id: OFFLINE.id, depth: 1, bucket_id: DOING.id, progress: { done: 1, total: 4 } }),
  entry('13', 'Update the store screenshots', 'story', { progress: { done: 1, total: 2 } }),
];
const VEILED_STORY = entry('14', 'Wording of the store page', 'story', { parent_id: HIDDEN, depth: 1, progress: { done: 0, total: 0 } });
const SUBTASKS = [
  entry('21', 'Card picker sheet', 'sub_task', { parent_id: STORIES[0].id, depth: 2, completion: { is_completed: true } }),
  entry('22', 'Retry with a growing pause', 'sub_task', { parent_id: STORIES[1].id, depth: 2 }),
];
const listPage = (data) => ({ json: { data, groups: [], page: done, total: data.length } });
const parentHead = (parent, doneCount, total) => ({
  id: parent.id, available: true, title: parent.title, collection_id: APP.id, type: parent.type, level: parent.level,
  status: null, is_completed: false, progress: { done: doneCount, total },
});
const group = (key, rows, head = null) => ({ key, head, count: rows.length, data: rows, page: done });
/** The server's groups by parent: the epics in its order, then Not available, then Without Epic. */
function byParent(rows) {
  const groups = [];
  for (const [epic, progress] of [[CHECKOUT, [5, 8]], [OFFLINE, [2, 6]]]) {
    const held = rows.filter((row) => row.parent_id === epic.id);
    if (held.length > 0) groups.push(group(epic.id, held, parentHead(epic, ...progress)));
  }
  const hidden = rows.filter((row) => row.parent_id === HIDDEN);
  if (hidden.length > 0) groups.push(group('UNAVAILABLE', hidden));
  const without = rows.filter((row) => row.parent_id === null);
  if (without.length > 0) groups.push(group(null, without));
  return { json: { data: [], groups, groups_page: done, page: done, total: null } };
}
const levelOf = (filter) => {
  if (!filter) return undefined;
  if (filter.field === 'level') return filter.value;
  return (filter.nodes ?? []).map(levelOf).find(Boolean);
};

/** The Scrum collection opened at 390, its reads answered as the server does; `ladder` replaces its own. */
async function scrum(t, { ladder, views = [], path = `/collections/${APP.id}` } = {}) {
  const shown = ladder ? { ...APP, structure: { ...APP.structure, settings: { ...APP.structure.settings, ladder } } } : APP;
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS'], ...PHONE,
    answer: (method, at, query, body) => {
      if (at === '/levels' && method === 'GET') return { json: { data: SCRUM_LEVELS, release_waiting: false } };
      if (at === '/views' && method === 'GET') return { json: views };
      if (at === `/containers/${APP.id}` && method === 'GET') return { json: shown };
      if (at === '/containers' && query.get('parent_id') === APP.parent_id) return { json: { data: [shown], items: [], page: done } };
      // An entry opened in the tree: its children, one level below it.
      if (at === '/items:query' && body?.scope?.item_id) return listPage([...STORIES, ...SUBTASKS].filter((row) => row.parent_id === body.scope.item_id));
      if (at === '/items:query' && body?.scope?.container_id === APP.id) {
        const chosen = levelOf(body.filter);
        const rows = chosen === 'story' ? [...STORIES, VEILED_STORY] : chosen === 'sub_task' ? SUBTASKS : chosen === 'epic' ? [CHECKOUT, OFFLINE] : [CHECKOUT, OFFLINE, STORIES[2]];
        if (body.group_by?.field === 'parent') return byParent(rows);
        if (body.group_by?.field === 'bucket_id') return { json: { data: [], groups: BUCKETS.map((bucket) => group(bucket.id, rows.filter((row) => row.bucket_id === bucket.id))), page: done, total: rows.length } };
        return listPage(rows);
      }
      return undefined;
    },
  });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}${path}`);
  await walk.page.getByText('Checkout redesign').first().waitFor({ timeout: 10_000 });
  return walk;
}

test('chromium: #s5 at 390×844 - the board laned by epic, its lanes one under the other, each head and card on the phone (UC-WRK-49 check 2)', async (t) => {
  const walk = await scrum(t);
  const { page } = walk;
  // A phone's view panel is a sheet of pages, each opened from its first page and left by Back
  // (boardbyparent.test.mjs); its openers have no role that names them, so they are found by theirs.
  const turnTo = async (id) => {
    const back = page.getByRole('button', { name: 'Back', exact: true });
    if (await back.isVisible()) await back.click();
    await page.locator(`[data-view-page="${id}"]`).click();
  };
  await page.locator('[data-opener="filter"]').click();
  await page.locator('[data-opener="view"]:visible').click();
  await turnTo('layout');
  await page.locator('[data-layout="KANBAN"]').click();
  await turnTo('show');
  await page.getByRole('radio', { name: 'Stories' }).check();
  await turnTo('board');
  await page.getByLabel('Lanes by').selectOption({ label: 'Parent (Epic)' });
  await page.keyboard.press('Escape');
  const lane = (title) => page.locator('[data-lane]').filter({ has: page.getByRole('heading', { name: new RegExp(title) }) });
  await fitsThePhone(page, '#s5', {
    'the lane Checkout redesign': lane('Checkout redesign'),
    'its head': page.getByRole('heading', { name: /Checkout redesign/ }),
    'the lane Offline mode': lane('Offline mode'),
    'the lane Not available': lane('Not available'),
    'the lane Without Epic': lane('Without Epic'),
    'the card Pay with a saved card': page.getByRole('link', { name: 'Pay with a saved card', exact: true }),
    'the card Update the store screenshots': page.getByRole('link', { name: 'Update the store screenshots', exact: true }),
  });
  assert.deepEqual(walk.errors(), []);
});

test('chromium: #s6 at 390×844 - the stories grouped by their epic, each head with its progress, on the phone (UC-WRK-49 check 2)', async (t) => {
  const view = {
    id: '01a0e2e0-0000-7000-8000-0000000039a1', key: 'backlog_by_epic', scope_type: 'COLLECTION', scope_id: APP.id, owner_id: ACCOUNT.id,
    name: 'Backlog by epic', layout: 'LIST_COLLAPSED', query: { scope_container_id: APP.id, filter: { field: 'level', op: 'EQ', value: 'story' } },
    grouping: { field: 'ancestor.epic' }, visible_fields: [], sharing: 'SCOPE', queue: false, queue_position: null, version: 1,
  };
  const walk = await scrum(t, { views: [view], path: `/collections/${APP.id}?view=${view.id}` });
  const { page } = walk;
  const heads = page.getByRole('heading', { level: 2 });
  await fitsThePhone(page, '#s6 grouped', {
    'the head Checkout redesign': heads.filter({ hasText: 'Checkout redesign' }),
    'its progress': heads.filter({ hasText: 'Checkout redesign' }).getByRole('progressbar'),
    'the head Offline mode': heads.filter({ hasText: 'Offline mode' }),
    'the head Not available': heads.filter({ hasText: 'Not available' }),
    'the head Without Epic': heads.filter({ hasText: 'Without Epic' }),
    'the story Pay with a saved card': page.getByRole('link', { name: 'Pay with a saved card', exact: true }),
    'the story Wording of the store page': page.getByRole('link', { name: 'Wording of the store page', exact: true }),
  });
  assert.deepEqual(walk.errors(), []);
});

test('chromium: #s6 at 390×844 - everything as a tree, an epic opened into its stories, on the phone (UC-WRK-49 check 1)', async (t) => {
  const walk = await scrum(t);
  const { page } = walk;
  const checkout = page.locator('.task-row').filter({ has: page.getByRole('link', { name: 'Checkout redesign', exact: true }) });
  await checkout.getByRole('button', { name: /Show what is inside/ }).first().click();
  await fitsThePhone(page, '#s6 tree', {
    'the epic Checkout redesign': page.getByRole('link', { name: 'Checkout redesign', exact: true }),
    'its twist, opened': checkout.getByRole('button', { name: /what is inside/ }),
    'its story Pay with a saved card': page.getByRole('link', { name: 'Pay with a saved card', exact: true }),
    'the epic Offline mode': page.getByRole('link', { name: 'Offline mode', exact: true }),
    'the story Update the store screenshots': page.getByRole('link', { name: 'Update the store screenshots', exact: true }),
    'Filter': page.getByRole('button', { name: /^Filter/ }),
  });
  assert.deepEqual(walk.errors(), []);
});

test('chromium: #s9 at 390×844 - the tree with numbers, an epic opened, its numbers and titles on the phone (UC-WRK-49 check 1)', async (t) => {
  const ladder = [
    { key: 'epic', shape: 'TASK', name: null, children: ['story'], standalone: true, nests: 1, board: false },
    { key: 'story', shape: 'TASK', name: null, children: ['sub_task'], standalone: true, nests: 0, board: true },
    { key: 'sub_task', shape: 'WORK_PACKAGE', name: null, children: [], standalone: false, nests: 0, board: false },
  ];
  const walk = await scrum(t, { ladder });
  const { page } = walk;
  const row = (title) => page.locator('.task-row').filter({ has: page.getByRole('link', { name: title, exact: true }) });
  await row('Checkout redesign').getByRole('button', { name: /Show what is inside/ }).first().click();
  // A number has no role of its own; it is found inside its row.
  await fitsThePhone(page, '#s9', {
    'the number 1': row('Checkout redesign').locator('.number'),
    'the epic Checkout redesign': page.getByRole('link', { name: 'Checkout redesign', exact: true }),
    'the number 1.1': row('Pay with a saved card').locator('.number'),
    'the story Pay with a saved card': page.getByRole('link', { name: 'Pay with a saved card', exact: true }),
    'the number 2': row('Offline mode').locator('.number'),
    'the epic Offline mode': page.getByRole('link', { name: 'Offline mode', exact: true }),
  });
  assert.equal((await row('Pay with a saved card').locator('.number').innerText()).trim(), '1.1');
  assert.deepEqual(walk.errors(), []);
});

// #s7, #s8 - an entry opened and the portfolio (parentacross.test.mjs).
const PORTFOLIO = { id: '01a0e2e0-0000-7000-8000-000000003a01', type: 'HUB', parent_id: null, name: 'Portfolio', order_key: 'b0', version: 1 };
const INITIATIVES = { id: '01a0e2e0-0000-7000-8000-000000003a02', type: 'COLLECTION', parent_id: PORTFOLIO.id, name: 'Initiatives 2027', order_key: 'a0', version: 1 };
const MOBILE = { ...HUB, name: 'Mobile app' };
const PORTFOLIO_LEVELS = [
  { ...SCRUM_LEVELS[0], key: 'initiative', name: 'Initiative', plural_name: 'Initiatives', rank: 0, children: ['epic'] },
  ...SCRUM_LEVELS.map((each, rank) => ({ ...each, rank: rank + 1 })),
];
const INITIATIVE_ID = '01a0e2e0-0000-7000-8000-000000003a10';
const INITIATIVE = {
  id: INITIATIVE_ID, type: 'TASK', level: 'initiative', title: 'Faster checkout everywhere', collection_id: INITIATIVES.id, parent_id: null, depth: 0,
  order_key: 'a0', version: 1, number: 1, completion: { is_completed: false }, label_ids: [],
};
const PART_OF = { id: INITIATIVE_ID, available: true, title: INITIATIVE.title, collection_id: INITIATIVES.id, hub_id: PORTFOLIO.id, type: 'TASK', level: 'initiative', status: null, is_completed: false, trashed: false };
/** An epic in another place's initiative, with three stories of which two are done. */
const COUNTED = entry('07', 'Counted epic', 'epic', { progress: { done: 2, total: 3 }, part_of: PART_OF });
const COUNTED_STORIES = [
  entry('31', 'Card picker sheet', 'story', { parent_id: COUNTED.id, depth: 1, completion: { is_completed: true } }),
  entry('32', 'Ask for the security code again', 'story', { parent_id: COUNTED.id, depth: 1, completion: { is_completed: true } }),
  entry('33', 'Store the card token safely', 'story', { parent_id: COUNTED.id, depth: 1 }),
];

test('chromium: #s7 at 390×844 - an entry opened shows its parent, level, points and children in view, nothing cut (UC-WRK-48 check 1, UC-WRK-49 check 4)', async (t) => {
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS'], ...PHONE,
    answer: (method, path, query, body) => {
      if (path === '/items:query' && method === 'POST' && body?.scope?.item_id === COUNTED.id) return listPage(COUNTED_STORIES);
      if (method !== 'GET') return undefined;
      if (path === '/levels') return { json: { data: PORTFOLIO_LEVELS, release_waiting: false } };
      if (path === `/containers/${APP.id}`) return { json: APP };
      if (path === '/containers' && query.get('parent_id') === APP.parent_id) return { json: { data: [APP], items: [], page: done } };
      if (path === `/containers/${MOBILE.id}`) return { json: MOBILE };
      if (path === `/containers/${PORTFOLIO.id}`) return { json: PORTFOLIO };
      if (path === `/containers/${INITIATIVES.id}`) return { json: INITIATIVES };
      if (path === `/items/${COUNTED.id}`) return { json: query.get('expand')?.split(',').includes('estimate') ? { ...COUNTED, estimate: { unit: 'POINTS', value: 5, size: null } } : COUNTED };
      return undefined;
    },
  });
  t.after(walk.close);
  const { page } = walk;
  await page.goto(`${served.origin}/items/${COUNTED.id}`);
  // The entry's detail rows have no role of their own; they are found by their attribute.
  const parent = page.locator('[data-detail="parent"]');
  const children = page.locator('#entry-parts');
  await fitsThePhone(page, '#s7', {
    'the title': page.getByRole('heading', { name: 'Counted epic' }),
    'Parent': parent,
    'the parent in another place': parent.getByRole('link', { name: /Faster checkout everywhere/ }),
    'Level': page.locator('[data-detail="level"]'),
    'Change level': page.getByRole('button', { name: 'Change level' }),
    'Points': page.locator('[data-detail="estimate"]'),
    'the children\'s count': children.getByRole('progressbar', { name: '2 of 3' }),
    'the child Store the card token safely': children.getByRole('link', { name: 'Store the card token safely' }),
  });
  assert.deepEqual(walk.errors(), []);
});

test('chromium: #s8 at 390×844 - the portfolio\'s initiatives with their progress and the hubs of their parts on the phone (UC-WRK-48 check 3)', async (t) => {
  const list = {
    ...INITIATIVES,
    structure: { ...APP.structure, settings: { ...APP.structure.settings, ladder: [{ key: 'initiative', shape: 'TASK', name: null, standalone: true, nests: 0, board: false }] } },
  };
  const row = {
    ...INITIATIVE, progress: { done: 0, total: 3 },
    parts_in: { hubs: [{ id: MOBILE.id, name: 'Mobile app', icon: null, color_token: null }, { id: '01a0e2e0-0000-7000-8000-000000003a20', name: 'Platform', icon: null, color_token: null }], others: 1 },
  };
  const quiet = { ...INITIATIVE, id: '01a0e2e0-0000-7000-8000-000000003a21', title: 'Readable for everyone', order_key: 'a1', progress: { done: 0, total: 0 } };
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS'], ...PHONE,
    answer: (method, path, query) => {
      if (method !== 'GET') return undefined;
      if (path === '/items' && query.get('collection_id') === INITIATIVES.id) return { json: { data: [row, quiet], page: done } };
      if (path === '/levels') return { json: { data: PORTFOLIO_LEVELS, release_waiting: false } };
      if (path === '/views') return { json: [] };
      if (path === `/containers/${INITIATIVES.id}`) return { json: list };
      if (path === '/containers' && query.get('type') === 'HUB') return { json: { data: [HUB, PORTFOLIO], page: done } };
      if (path === '/containers' && query.get('parent_id') === PORTFOLIO.id) return { json: { data: [list], page: done } };
      if (path === `/containers/${PORTFOLIO.id}`) return { json: PORTFOLIO };
      return undefined;
    },
  });
  t.after(walk.close);
  const { page } = walk;
  await page.goto(`${served.origin}/collections/${INITIATIVES.id}`);
  const main = page.getByRole('main');
  const first = main.getByRole('listitem').filter({ has: page.getByRole('link', { name: 'Faster checkout everywhere' }) });
  await fitsThePhone(page, '#s8', {
    'the view Initiatives with progress': main.getByText('Initiatives with progress'),
    'the initiative Faster checkout everywhere': main.getByRole('link', { name: 'Faster checkout everywhere' }),
    'its progress': main.getByRole('progressbar', { name: '0 of 3' }),
    'the hub Platform': first.getByText('Platform'),
    'the hub it may not open, counted': first.getByText('and 1 hub you cannot open'),
    'the initiative Readable for everyone': main.getByRole('link', { name: 'Readable for everyone' }),
  });
  assert.deepEqual(walk.errors(), []);
});

// #s10f, #s10e, #s10j - the products (products.test.mjs).
const HOUSE = '01a0e2e0-0000-7000-8000-000000000002';
const KITCHEN = '01a0e2e0-0000-7000-8000-000000000003';
const productOption = (module, key, value, extra = {}) => ({
  module, option: key, setting: `module.${module.toLowerCase()}.${key}`, kind: 'CHOICE', collection: false,
  standard: false, needs: [], value, on: value === 'ON' || value === true, source: 'WORKSPACE', ...extra,
});

test('chromium: #s10f at 390×844 - a hub\'s Settings → Products, the base first and each product with its options, on the phone (UC-WRK-50 checks 6 and 18)', async (t) => {
  const planning = [
    productOption('PLANNING', 'estimates', 'OFF', { collection: true, source: 'HUB' }),
    productOption('PLANNING', 'sprints', 'AVAILABLE', { collection: true, needs: ['planning.estimates'] }),
    productOption('PLANNING', 'releases', 'AVAILABLE'),
  ];
  const wiki = [productOption('KNOWLEDGE', 'comments', 'OFF', { source: 'HUB', standard: true }), productOption('KNOWLEDGE', 'verification', 'ON', { source: 'HUB' })];
  const states = [
    { module: 'WORKFLOWS', on: true, source: 'WORKSPACE', options: [] },
    { module: 'PLANNING', on: true, source: 'WORKSPACE', options: planning },
    { module: 'KNOWLEDGE', on: true, source: 'WORKSPACE', options: wiki, bundle: 'kanban@2' },
    { module: 'GOALS', on: false, source: 'WORKSPACE', options: [] },
    { module: 'WHITEBOARD', on: false, source: 'PLAN', locked_by: 'PLAN', options: [] },
  ];
  const workspace = [
    { module: 'PLANNING', on: true, source: 'WORKSPACE', options: planning.map((each) => ({ ...each, value: 'AVAILABLE', on: true, source: 'WORKSPACE' })) },
    { module: 'KNOWLEDGE', on: true, source: 'WORKSPACE', options: [productOption('KNOWLEDGE', 'comments', 'ON', { standard: true }), productOption('KNOWLEDGE', 'verification', 'AVAILABLE')] },
  ];
  const templates = [{ key: 'kanban', version: 2, name: 'Kanban team', origin: 'WORKSPACE', provenance: 'kanban@2', document: {}, created_at: '2026-11-01T00:00:00Z', update_available: false, taken_version: 2 }];
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS', 'PLANNING', 'KNOWLEDGE', 'GOALS'], ...PHONE, placeModules: () => ['WORKFLOWS', 'PLANNING', 'KNOWLEDGE'],
    answer: (method, path, query) => {
      if (path === '/tenant/modules' && method === 'GET') return { json: { modules: query.get('hub_id') ? states : workspace } };
      if (path === '/config/templates' && method === 'GET') return { json: { data: query.get('hub_id') === HOUSE ? templates : [] } };
      return undefined;
    },
  });
  t.after(walk.close);
  const { page } = walk;
  await page.goto(`${served.origin}/hubs/${HOUSE}/settings/modules`);
  // A product's card and an option's row have no role that names them; they are found by theirs.
  const planningCard = page.locator('[data-module="PLANNING"]');
  const wikiCard = page.locator('[data-module="KNOWLEDGE"]');
  await fitsThePhone(page, '#s10f', {
    'Started from': page.locator('[data-started-from]').getByText(/Started from: Kanban team/),
    'the card Lists': page.getByRole('article').filter({ has: page.getByRole('heading', { name: 'Lists', exact: true }) }),
    'Always on': page.locator('[data-base]').getByText('Always on', { exact: true }),
    'Planning\'s On in this hub': planningCard.getByRole('switch', { name: 'On in this hub' }),
    'Standard set': planningCard.getByText('Standard set', { exact: true }),
    'Needs Estimates.': planningCard.getByText('Needs Estimates.', { exact: true }),
    'the Wiki\'s 2 changes': wikiCard.getByText('2 changes', { exact: true }),
    'Back to the standard set': wikiCard.getByRole('button', { name: 'Back to the standard set', exact: true }),
    'Goals under Not in use here': page.locator('[data-not-in-use] [data-module="GOALS"]').getByRole('switch', { name: 'On in this hub' }),
  });
  assert.deepEqual(walk.errors(), []);
});

test('chromium: #s10e at 390×844 - the ＋ Add sheet from the hub\'s step in Browse, its products and Add, on the phone (UC-WRK-50 checks 6 and 18)', async (t) => {
  const states = [
    { module: 'WORKFLOWS', on: false, source: 'WORKSPACE', options: [] },
    { module: 'PLANNING', on: false, source: 'WORKSPACE', options: [] },
    { module: 'KNOWLEDGE', on: false, source: 'WORKSPACE', options: [] },
    { module: 'POSTS', on: false, source: 'WORKSPACE', options: [] },
    { module: 'WHITEBOARD', on: false, source: 'PLAN', locked_by: 'PLAN', options: [] },
    { module: 'SERVICE_DESK', on: false, source: 'WORKSPACE', options: [] },
    { module: 'TIME', on: true, source: 'HUB', options: [] },
  ];
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS', 'PLANNING', 'POSTS', 'SERVICE_DESK', 'TIME'], ...PHONE,
    placeModules: () => states.filter((each) => each.on).map((each) => each.module),
    answer: (method, path) => (path === '/tenant/modules' && method === 'GET' ? { json: { modules: states } } : undefined),
  });
  t.after(walk.close);
  const { page } = walk;
  await page.goto(`${served.origin}/hubs/${HOUSE}`);
  await page.getByRole('link', { name: 'Browse', exact: true }).click();
  await page.getByRole('link', { name: 'House', exact: true }).last().click();
  // The row's list has no name of its own, and the level holds other buttons named Add.
  const addRow = page.locator('[data-add-product]').getByRole('button', { name: 'Add', exact: true });
  await fitsThePhone(page, '#s10e Browse', { '＋ Add': addRow });
  await addRow.click();
  const sheet = page.getByRole('region', { name: 'Add to House' });
  const card = (name) => sheet.getByRole('article').filter({ has: page.getByRole('heading', { name, exact: true }) });
  await fitsThePhone(page, '#s10e', {
    'the heading Add to House': sheet.getByRole('heading', { name: 'Add to House', exact: true }),
    'Search products': sheet.getByRole('searchbox', { name: 'Search products' }),
    'Most used': sheet.getByRole('heading', { name: 'Most used' }),
    'the card Posts': card('Posts'),
    'Posts\' Add': card('Posts').getByRole('button', { name: 'Add', exact: true }),
    'the card Service desk': card('Service desk'),
    'Also adds Workflows': card('Service desk').getByText('Also adds Workflows', { exact: true }),
    'Service desk\'s Add': card('Service desk').getByRole('button', { name: 'Add', exact: true }),
    'Lists and Notes are already in every hub.': sheet.getByText('Lists and Notes are already in every hub.', { exact: true }),
  });
  assert.deepEqual(walk.errors(), []);
});

test('chromium: #s10j at 390×844 - a collection\'s From this hub\'s products, its switches and their words, on the phone (UC-WRK-50 check 7)', async (t) => {
  const at = (module, key, on, source, extra = {}) => ({
    module, option: key, setting: `module.${module.toLowerCase()}.${key}`, kind: 'CHOICE', collection: true,
    standard: false, needs: [], value: on ? 'ON' : 'OFF', on, source, ...extra,
  });
  const here = {
    WORKFLOWS: [at('WORKFLOWS', 'types_forms', true, 'HUB'), at('WORKFLOWS', 'approvals', false, 'HUB')],
    PLANNING: [at('PLANNING', 'estimates', true, 'HUB'), at('PLANNING', 'sprints', false, 'COLLECTION', { needs: ['planning.estimates'] }), at('PLANNING', 'releases', true, 'HUB', { collection: false })],
  };
  const states = [
    { module: 'WORKFLOWS', on: true, source: 'HUB', options: here.WORKFLOWS },
    { module: 'PLANNING', on: true, source: 'HUB', options: here.PLANNING },
    { module: 'TIME', on: true, source: 'HUB', options: [] },
  ];
  const shape = (statuses) => ({ statuses: statuses.map(([key, category]) => ({ key, name: null, category, color_token: 'label-blue' })), steps: [] });
  const flows = [
    { key: 'default', system: true, name: null, published: shape([['todo', 'TODO'], ['done', 'DONE']]), draft: null, published_at: null, version: 1 },
    { key: 'support', system: false, name: 'Support flow', hub_id: HUB.id, published: shape([['new', 'TODO'], ['waiting', 'IN_PROGRESS'], ['solved', 'DONE']]), draft: null, published_at: null, version: 1 },
  ];
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS', 'PLANNING', 'TIME'], ...PHONE,
    answer: (method, path, query) => {
      if (path === '/tenant/modules' && method === 'GET') return { json: { modules: states } };
      if (path === '/workflows' && method === 'GET') return { json: { data: flows, scheme: [{ container_id: KITCHEN, entry_type: null, workflow: 'support' }] } };
      const read = /^\/tenant\/modules\/([A-Z_]+)\/options$/.exec(path);
      if (read && method === 'GET' && query.get('collection_id') === KITCHEN) return { json: { data: here[read[1]] ?? [] } };
      return undefined;
    },
  });
  t.after(walk.close);
  const { page } = walk;
  await page.goto(`${served.origin}/collections/${KITCHEN}/settings/products`);
  // The section has no role of its own; its rows are found by their switches' names.
  const section = page.locator('[data-collection-options]');
  await fitsThePhone(page, '#s10j', {
    'Types and forms': section.getByRole('switch', { name: 'Types and forms' }),
    'Estimates': section.getByRole('switch', { name: 'Estimates' }),
    'Sprints': section.getByRole('switch', { name: 'Sprints' }),
    'Planning left out here': section.getByText('Planning · this list leaves it out; the hub keeps it'),
    'Only the options House uses are listed here.': section.getByText('Only the options House uses are listed here.'),
  });
  assert.deepEqual(walk.errors(), []);
});

// #s10, #s12 - the start and a note in a hub without the Wiki (notesbase.test.mjs, kompassphone.test.mjs).
/** A phone opened on `path` in the kompass workspace, Product development without the Wiki. */
async function kompassPhone(t, path) {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: WIDTH, height: 844 }, isMobile: true, hasTouch: true });
  t.after(() => context.close());
  const { handler } = stubFor({ modulesOn: ['PLANNING', 'KNOWLEDGE'], hubModules: { [PD.id]: ['PLANNING'] }, owner: true });
  await context.route('**/api/v1/**', handler);
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));
  await page.goto(`${served.origin}${path}`);
  return { page, failures };
}

test('chromium: #s10 at 390×844 - a collection\'s Create offers Note beside Entry, without the Wiki, on the phone (UC-DOC-19 check 1)', async (t) => {
  const { page, failures } = await kompassPhone(t, `/collections/${WEB.id}`);
  const create = page.getByRole('navigation', { name: 'Sections' }).getByRole('button', { name: 'Create' });
  await fitsThePhone(page, '#s10 the collection', {
    'the collection Web app': page.getByRole('heading', { name: 'Web app' }),
    'Create': create,
  });
  await create.click();
  const menu = page.getByRole('group', { name: 'Create' });
  await fitsThePhone(page, '#s10 Create', {
    'the line for a new entry': page.getByRole('textbox', { name: 'A new entry in one sentence' }),
    'Entry': menu.getByRole('button', { name: 'Entry', exact: true }),
    'Note': menu.getByRole('button', { name: 'Note', exact: true }),
  });
  assert.deepEqual(failures, []);
});

test('chromium: #s12 at 390×844 - a note without the Wiki, its acts and Add a page below, on the phone (UC-DOC-19 check 3)', async (t) => {
  const handbook = PD_PAGES[0];
  const { page, failures } = await kompassPhone(t, `/pages/${handbook.id}`);
  // The note's head and its row of acts have no role of their own.
  const acts = page.locator('[data-note-acts]');
  await fitsThePhone(page, '#s12', {
    'the note\'s title': page.locator('[data-page-head]').getByText(handbook.title),
    'History': acts.getByRole('button', { name: /^History/ }),
    'Move to another hub': acts.getByRole('button', { name: /^Move to another hub/ }),
    'Export': acts.getByRole('button', { name: /^Export/ }),
    'Copy': acts.getByRole('button', { name: /^Copy/ }),
    'Add a page below': page.locator('[data-add-page-below]'),
  });
  assert.deepEqual(failures, []);
});
