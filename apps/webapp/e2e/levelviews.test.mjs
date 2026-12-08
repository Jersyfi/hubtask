// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A view of one level, and everything as a tree (scenes #s5, #s6 and #s6d): UC-WRK-49 checks 1, 2,
// 3, 6 and 7 and the filter chip of UC-WRK-47 check 7. The panel's *Show* offers the collection's
// ladder by the levels' plural names and *Everything as a tree*; a level chosen is the query's
// `level` leaf, sent as such and named by the chip over the list; the tree is the line without one,
// opened; the sprint backlog stands in the parents' groups.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, SCRUM_APP, SCRUM_LEVELS, WORKSPACE } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const LEVELS = SCRUM_LEVELS;
const APP = SCRUM_APP;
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
const SUBTASKS = [
  entry('21', 'Card picker sheet', 'sub_task', { parent_id: STORIES[0].id, depth: 2, completion: { is_completed: true } }),
  entry('22', 'Retry with a growing pause', 'sub_task', { parent_id: STORIES[1].id, depth: 2 }),
  entry('23', 'Retake the tablet screenshots', 'sub_task', { parent_id: STORIES[2].id, depth: 1 }),
];
/** A story whose epic lies where this reader may not look. */
const HIDDEN_PARENT = entry('14', 'Wording of the store page', 'story', { parent_id: '01a0e2e0-0000-7000-8000-000000004999', depth: 1 });
const ESTIMATES = {
  [STORIES[0].id]: { unit: 'POINTS', value: 5, size: null },
  [STORIES[1].id]: { unit: 'SIZE', value: 3, size: 'M' },
};
const page = (data) => ({ json: { data, groups: [], page: { next_cursor: null, has_more: false }, total: data.length } });
const head = (parent, done, total) => ({
  id: parent.id, available: true, title: parent.title, collection_id: APP.id, type: parent.type, level: parent.level,
  status: null, is_completed: false, progress: { done, total },
});
const group = (key, rows, parentHead = null) => ({ key, head: parentHead, count: null, data: rows, page: { next_cursor: null, has_more: false } });
/** The server's groups: by the parent, or by the epic above, each head with its progress. */
const grouped = (field, rows) => {
  const epicOf = (row) => [CHECKOUT, OFFLINE].find((epic) => epic.id === row.parent_id || STORIES.some((story) => story.id === row.parent_id && story.parent_id === epic.id));
  const groups = [];
  for (const epic of [CHECKOUT, OFFLINE]) {
    const held = rows.filter((row) => (field === 'parent' ? row.parent_id === epic.id : epicOf(row) === epic));
    if (held.length > 0) groups.push(group(epic.id, held, head(epic, epic === CHECKOUT ? 5 : 2, epic === CHECKOUT ? 8 : 6)));
  }
  // Grouped by the parent, a sub-task's group is its story.
  for (const story of field === 'parent' ? STORIES : []) {
    const held = rows.filter((row) => row.parent_id === story.id);
    if (held.length > 0) groups.push(group(story.id, held, head(story, 1, 3)));
  }
  const hidden = rows.filter((row) => row.parent_id === HIDDEN_PARENT.parent_id);
  if (hidden.length > 0) groups.push(group('UNAVAILABLE', hidden));
  const without = rows.filter((row) => !groups.some((each) => each.data.includes(row)));
  if (without.length > 0) groups.push(group(null, without));
  return { json: { data: [], groups, groups_page: { next_cursor: null, has_more: false }, page: { next_cursor: null, has_more: false }, total: null } };
};
/** The tree a filter answers with its ancestors: the matches, and above them what they hang under. */
const TREE = [
  { ...CHECKOUT, matched: false, progress: { done: 5, total: 8 } },
  { ...STORIES[0], matched: false, progress: { done: 2, total: 3 } },
  { ...SUBTASKS[0], completion: { is_completed: false }, matched: true },
  { ...OFFLINE, matched: false, progress: { done: 2, total: 6 } },
  { ...STORIES[1], matched: false, progress: { done: 1, total: 4 } },
  { ...SUBTASKS[1], matched: true },
];
/** The level a read asks for: the `level` leaf of its filter, alone or under an and. */
const levelOf = (filter) => {
  if (!filter) return undefined;
  if (filter.field === 'level') return filter.value;
  return (filter.nodes ?? []).map(levelOf).find(Boolean);
};

/** The stories' points, a number field the list can add up (#s6 a). */
const POINTS = {
  id: '01a0e2e0-0000-7000-8000-000000004970', collection_id: APP.id, key: 'points', name: 'Points', kind: 'NUMBER', options: [],
  currency: null, is_required: false, applies_to: ['TASK', 'WORK_PACKAGE'], version: 1,
};
/** The collection of #s6 a, whose stories carry a due date. */
const DATED_APP = {
  ...APP,
  structure: { ...APP.structure, settings: { ...APP.structure.settings, fields: { TASK: { capabilities: ['COMPLETION', 'DUE_DATE'] }, WORK_PACKAGE: { capabilities: ['COMPLETION', 'DUE_DATE'] } } } },
};
const noon = (day) => `${day}T12:00:00Z`;
/** What lies below each entry, as the server adds it up: the figures asked of it, by name. */
const BELOW = {
  [CHECKOUT.id]: { 'SUM:custom_fields.points': '13', 'MIN:due_at': noon('2027-01-12'), 'MAX:due_at': noon('2027-02-27') },
  [OFFLINE.id]: { 'SUM:custom_fields.points': '8', 'MIN:due_at': null, 'MAX:due_at': null },
  [STORIES[0].id]: { 'SUM:custom_fields.points': '3', 'MIN:due_at': noon('2027-02-02'), 'MAX:due_at': noon('2027-02-13') },
  [STORIES[1].id]: { 'SUM:custom_fields.points': '21', 'MIN:due_at': null, 'MAX:due_at': null },
};
/** More than 10 000 entries lie below the second story: its figures count the first 10 000. */
const TRUNCATED = [STORIES[1].id];
const OWN_POINTS = { [STORIES[0].id]: 5, [STORIES[1].id]: 8, [STORIES[2].id]: 2, [HIDDEN_PARENT.id]: 3 };
/** An entry or a head with the figures a read asked, keyed as the server keys them. */
const rolled = (entry, asked) => {
  if (!entry || !asked?.length) return entry;
  const rollup = Object.fromEntries(asked.map((each) => `${each.function}:${each.field}`).map((name) => [name, BELOW[entry.id]?.[name] ?? null]));
  return { ...entry, rollup, rollup_truncated: TRUNCATED.includes(entry.id) };
};
const withFigures = (answer, asked) => {
  const json = answer.json;
  return { json: { ...json, data: json.data.map((row) => rolled(row, asked)), groups: json.groups.map((each) => ({ ...each, head: each.head ? rolled(each.head, asked) : null, data: each.data.map((row) => rolled(row, asked)) })) } };
};

async function collection(t, { childrenOpen = false, width = 1440, height = 900, isMobile = false, points = false, views = [], modules = ['WORKFLOWS'], ladder, subtasks = SUBTASKS, types, workspace, locale, stories } = {}) {
  const browser = await sharedChromium(t);
  const reads = [];
  const walk = await productWalk(browser, {
    modules, width, height, isMobile,
    answer: (method, path, query, body) => {
      if (locale && path === '/accounts/me' && method === 'GET') return { json: { ...ACCOUNT, locale } };
      if (path === '/levels' && method === 'GET') return { json: { data: LEVELS, release_waiting: false } };
      if (workspace && path === '/tenant' && method === 'GET') return { json: workspace };
      if (path === '/views' && method === 'GET') return { json: views };
      if (types && path === '/entry-types' && method === 'GET') return { json: { data: types } };
      const base = points ? DATED_APP : APP;
      const shown = ladder ? { ...base, structure: { ...base.structure, settings: { ...base.structure.settings, ladder } } } : base;
      if (path === `/containers/${APP.id}` && method === 'GET') return { json: shown };
      if (path === '/containers' && query.get('parent_id') === APP.parent_id) return { json: { data: [shown], items: [], page: { next_cursor: null, has_more: false } } };
      if (points && path === '/custom-fields' && query.get('collection_id') === APP.id) return { json: [POINTS] };
      // A list of stories in pages as the server answers them: its own read for each page.
      if (stories && path === '/items:query' && body?.scope?.container_id === APP.id && levelOf(body.filter) === 'story') {
        reads.push(body);
        return stories(body);
      }
      if (points && path === '/items:query' && body?.scope?.container_id === APP.id && body.group_by?.limit_per_group !== 1) {
        reads.push(body);
        const chosen = levelOf(body.filter);
        const own = (row) => ({ ...row, custom_fields: OWN_POINTS[row.id] === undefined ? {} : { points: OWN_POINTS[row.id] } });
        const rows = (chosen === 'story' ? [...STORIES, HIDDEN_PARENT] : [CHECKOUT, OFFLINE, STORIES[2]]).map(own);
        return withFigures(body.group_by ? grouped(body.group_by.field, rows) : page(rows), body.rollup);
      }
      // An entry opened in the tree: its children, as the server answers one level below it.
      if (childrenOpen && path === '/items:query' && body?.scope?.item_id) return page([...STORIES, ...subtasks].filter((row) => row.parent_id === body.scope.item_id));
      if (path === '/items:query' && body?.scope?.container_id === APP.id) {
        reads.push(body);
        const chosen = levelOf(body.filter);
        // As the server answers `expand=estimate`: each entry's estimate where one is set.
        const estimated = (list) => (body.expand?.includes('estimate') ? list.map((row) => (ESTIMATES[row.id] ? { ...row, estimate: ESTIMATES[row.id] } : row)) : list);
        const rows = chosen === 'story' ? estimated([...STORIES, HIDDEN_PARENT]) : chosen === 'sub_task' ? subtasks : undefined;
        if (rows && body.group_by) return grouped(body.group_by.field === 'parent' ? 'parent' : body.group_by.field, rows);
        if (body.with_ancestors) return page(TREE);
        if (chosen === 'story') return page(STORIES);
        if (chosen === 'sub_task') return page(subtasks);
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
  // As the scene draws it: the panel's section heading names the group, the tree carries its
  // symbol, and the chosen answer reads in bold.
  const heading = page.locator('[data-view-show]').getByRole('heading', { level: 3, name: 'Show', exact: true });
  assert.equal(await heading.count(), 1, 'Show is the section\'s heading');
  assert.equal(await show.locator('legend').count(), 0, 'no legend in another style');
  assert.equal(await show.locator('label', { hasText: 'Everything as a tree' }).locator('svg').count(), 1, 'the tree symbol before its words');
  const weight = (name) => show.locator('label', { hasText: name }).evaluate((label) => getComputedStyle(label).fontWeight);
  assert.equal(await weight('Everything as a tree'), '600', 'the checked row in bold');
  assert.ok(Number(await weight('Stories')) < 600, 'an unchecked row is not');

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
  assert.equal((await chips.locator('li > span').allTextContents()).join('|'), 'Level: Stories');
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
  // The strip's chip over the list names the level as the Show does, not by its key.
  const strip = page.locator('[data-query-strip]');
  await strip.getByText('Level', { exact: true }).first().waitFor({ timeout: 5_000 });
  const chip = (await strip.textContent()).replace(/\s+/gu, ' ');
  assert.match(chip, /Sub-tasks/u, `the chip names the level: ${chip}`);
  assert.doesNotMatch(chip, /sub_task/u, `the chip shows no key: ${chip}`);
});

// #s6 and #s9 at 390: the title takes the row's width, the state chip stands on the meta line under
// it beside the key (UC-WRK-45 check 9), and neither the tree nor the stories scroll sideways.
test('chromium: 390 × 844 — a row\'s title takes the row\'s width, its state under it, and nothing scrolls sideways (#s6, #s9)', async (t) => {
  const { page, errors } = await collection(t, { width: 390, height: 844, isMobile: true });
  const measure = () => page.evaluate(() => ({
    wide: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    rows: [...document.querySelectorAll('[data-row][data-phone]')].map((row) => ({
      title: row.querySelector('.title')?.textContent.trim(),
      share: row.querySelector('.title').getBoundingClientRect().width / row.getBoundingClientRect().width,
      chips: row.querySelectorAll('[data-state-chip]').length,
      chipsOnMeta: row.querySelectorAll('.phone-meta [data-state-chip]').length,
    })),
  }));
  for (const shown of ['tree', 'Stories']) {
    if (shown !== 'tree') {
      await page.locator('[data-opener="filter"]').click();
      await page.locator('[data-opener="view"]:visible').click();
      await page.locator('[data-view-page="show"]').click();
      await page.getByRole('radio', { name: shown }).check();
      await page.keyboard.press('Escape');
      await page.keyboard.press('Escape');
      await page.getByRole('link', { name: 'Update the store screenshots', exact: true }).waitFor({ timeout: 5_000 });
    }
    const { wide, rows } = await measure();
    assert.equal(wide, 0, `${shown}: the page scrolls sideways by ${wide} px`);
    assert.ok(rows.length > 0, `${shown}: no phone row`);
    for (const row of rows) {
      assert.ok(row.share >= 0.5, `${shown}: ${row.title} takes ${Math.round(row.share * 100)} % of its row`);
      assert.equal(row.chipsOnMeta, row.chips, `${shown}: ${row.title}'s state stands beside the title, not under it`);
    }
  }
  assert.deepEqual(errors(), []);
});

/** The answers of a radio group, by their labels, in their order. */
const answers = (group) => group.getByRole('radio').evaluateAll((inputs) => inputs.map((input) => input.labels?.[0]?.textContent.trim()));

/** The view panel opened on one level, by the keyboard. */
async function showLevel(page, name) {
  await page.locator('[data-opener="view"]:visible').click();
  const show = page.getByRole('group', { name: 'Show', exact: true });
  await show.getByRole('radio', { name }).focus();
  await page.keyboard.press('Space');
}

test('chromium: stories grouped by their epic, each head the epic with its progress, then Not available and Without Epic (UC-WRK-49 check 2, UC-WRK-47 check 7)', async (t) => {
  const { page, reads, errors } = await collection(t);
  await showLevel(page, 'Stories');
  const groupings = page.getByRole('group', { name: 'Group by', exact: true });
  assert.deepEqual(await answers(groupings), ['Not grouped', 'Type', 'Column', 'Parent (Epic)'], 'the stories\' parent is the one level above them, after what the list groups by itself, as radios');
  const before = reads.length;
  await groupings.getByRole('radio', { name: 'Parent (Epic)' }).focus();
  await page.keyboard.press('Space');
  const heads = page.getByRole('heading', { level: 2 }).filter({ has: page.locator('.title') });
  await heads.filter({ hasText: 'Without Epic' }).waitFor({ timeout: 5_000 });
  const asked = reads.slice(before).find((body) => body.group_by);
  assert.ok(asked, 'the list asks the server for its groups');
  assert.equal(asked.group_by.field, 'parent');
  assert.deepEqual(asked.expand.filter((each) => each === 'progress' || each === 'part_of'), ['progress', 'part_of'], 'the heads carry progress and the parent');
  assert.deepEqual(asked.filter, { field: 'level', op: 'EQ', value: 'story' }, 'still the one level');

  const names = (await heads.evaluateAll((all) => all.map((each) => each.querySelector('.title')?.textContent.trim())));
  assert.deepEqual(names, ['Checkout redesign', 'Offline mode', 'Not available', 'Without Epic'], 'the parents in the server\'s order, Not available before Without, which names the level');
  const checkout = heads.filter({ hasText: 'Checkout redesign' });
  assert.equal(await checkout.getByRole('link', { name: 'Checkout redesign', exact: true }).getAttribute('href'), `/items/${CHECKOUT.id}`, 'the head opens the parent');
  assert.match(await checkout.textContent(), /5 of 8/, 'the parent\'s progress in words');
  assert.equal(await checkout.getByRole('progressbar').count(), 1, 'and as a bar');
  assert.match(await checkout.textContent(), /Open/, 'its state as text');
  assert.match(await heads.filter({ hasText: 'Without Epic' }).textContent(), /1 story/, 'the group says what it holds by the level, lower case inside the phrase');
  const rows = await page.getByRole('link').evaluateAll((links) => links.map((link) => link.textContent.trim()));
  const at = (title) => rows.indexOf(title);
  assert.ok(at('Pay with a saved card') > at('Checkout redesign') && at('Pay with a saved card') < at('Offline mode'), 'a story under its epic');
  assert.ok(at('Wording of the store page') > at('Queue changes while offline'), 'the story of a hidden epic under Not available');
  assert.ok(at('Update the store screenshots') > at('Wording of the store page'), 'the story without an epic last');
  assert.equal(await page.getByRole('link', { name: 'Checkout redesign', exact: true }).count(), 1, 'the epic is a head, never a row of the stories');
  assert.deepEqual(errors(), []);
});

test('chromium: a saved view of the stories by the epic level groups them by their epic, the stories\' parent (#s6)', async (t) => {
  const view = {
    id: '01a0e2e0-0000-7000-8000-0000000049a1', key: 'backlog_by_epic', scope_type: 'COLLECTION', scope_id: APP.id, owner_id: ACCOUNT.id,
    name: 'Backlog by epic', layout: 'LIST_COLLAPSED', query: { scope_container_id: APP.id, filter: { field: 'level', op: 'EQ', value: 'story' } },
    grouping: { field: 'ancestor.epic' }, visible_fields: [], sharing: 'SCOPE', queue: false, queue_position: null, version: 1,
  };
  const { page, reads, errors } = await collection(t, { views: [view] });
  await page.goto(`${served.origin}/collections/${APP.id}?view=${view.id}`);
  const heads = page.getByRole('heading', { level: 2 }).filter({ has: page.locator('.title') });
  await heads.filter({ hasText: 'Without Epic' }).waitFor({ timeout: 10_000 }).catch(() => {});
  const asked = reads.filter((body) => body.group_by && body.group_by.limit_per_group !== 1).at(-1);
  assert.equal(asked?.group_by.field, 'parent', `the view's grouping by the epics was dropped: ${JSON.stringify(asked?.group_by)}`);
  assert.deepEqual((await heads.evaluateAll((all) => all.map((each) => each.querySelector('.title')?.textContent.trim()))).slice(0, 2), ['Checkout redesign', 'Offline mode']);
  assert.deepEqual(errors(), []);
});

// The chips over a saved view say each field and value by its name, never a key: a type by its
// name, a stored NOT around a level and a parent that is not none, in English and in German.
test('chromium: a saved view\'s chips name the field and the value, a negated one with not, in the reader\'s language', async (t) => {
  const kind = {
    key: 'bug', level: 'TASK', level_key: 'story', system: false, name: 'Bug', description: '', icon: 'bug', color_token: 'red',
    completable: true, workflow: false, record: false, schedulable: true, estimable: false, allowed_children: [], position: 1, archived: false, version: 1,
  };
  const view = {
    id: '01a0e2e0-0000-7000-8000-0000000049a3', key: 'below_bugs', scope_type: 'COLLECTION', scope_id: APP.id, owner_id: ACCOUNT.id,
    name: 'Below a bug', layout: 'LIST_COLLAPSED', query: { scope_container_id: APP.id, filter: { op: 'AND', nodes: [
      { field: 'entry_type', op: 'EQ', value: 'bug' },
      { op: 'NOT', nodes: [{ field: 'parent_id', op: 'IS_NULL' }] },
      { op: 'NOT', nodes: [{ field: 'level', op: 'EQ', value: 'sub_task' }] },
    ] } },
    grouping: null, visible_fields: [], sharing: 'SCOPE', queue: false, queue_position: null, version: 1,
  };
  // The place's ladder holds no sub-task, so the workspace's level names it.
  const ladder = SCRUM_APP.structure.settings.ladder.filter((rung) => rung.key !== 'sub_task').map((rung) => ({ ...rung, children: [] }));
  const { page, errors } = await collection(t, { views: [view], ladder, types: [kind] });
  await page.goto(`${served.origin}/collections/${APP.id}?view=${view.id}`);
  const chips = page.locator('[data-query-chips] li > span');
  await page.waitForFunction(() => document.querySelectorAll('[data-query-chips] li > span').length === 3 && !/_/u.test(document.querySelector('[data-query-chips]')?.textContent ?? '_'), null, { timeout: 10_000 });
  assert.deepEqual(await chips.allTextContents(), ['Entry type: Bug', 'Parent: not none', 'Level: not Sub-tasks']);
  assert.deepEqual(errors(), []);
});

test('chromium: in a German session the same chips are German', async (t) => {
  const kind = {
    key: 'bug', level: 'TASK', level_key: 'story', system: false, name: 'Bug', description: '', icon: 'bug', color_token: 'red',
    completable: true, workflow: false, record: false, schedulable: true, estimable: false, allowed_children: [], position: 1, archived: false, version: 1,
  };
  const view = {
    id: '01a0e2e0-0000-7000-8000-0000000049a4', key: 'not_parts', scope_type: 'COLLECTION', scope_id: APP.id, owner_id: ACCOUNT.id,
    name: 'Ohne Teile', layout: 'LIST_COLLAPSED', query: { scope_container_id: APP.id, filter: { op: 'AND', nodes: [
      { field: 'entry_type', op: 'EQ', value: 'bug' },
      { op: 'NOT', nodes: [{ field: 'parent_id', op: 'IS_NULL' }] },
    ] } },
    grouping: null, visible_fields: [], sharing: 'SCOPE', queue: false, queue_position: null, version: 1,
  };
  const { page, errors } = await collection(t, { views: [view], types: [kind], locale: 'de' });
  await page.goto(`${served.origin}/collections/${APP.id}?view=${view.id}`);
  await page.waitForFunction(() => document.querySelectorAll('[data-query-chips] li > span').length === 2 && !/_/u.test(document.querySelector('[data-query-chips]')?.textContent ?? '_'), null, { timeout: 10_000 });
  assert.deepEqual(await page.locator('[data-query-chips] li > span').allTextContents(), ['Eintragstyp: Bug', 'Übergeordnet: nicht keine']);
  assert.deepEqual(errors(), []);
});

test('chromium: Backlog by epic shows each story\'s points in a Points column where the place uses estimates, and asks none elsewhere (#s6)', async (t) => {
  const view = {
    id: '01a0e2e0-0000-7000-8000-0000000049a2', key: 'backlog_by_epic', scope_type: 'COLLECTION', scope_id: APP.id, owner_id: ACCOUNT.id,
    name: 'Backlog by epic', layout: 'LIST_COLLAPSED', query: { scope_container_id: APP.id, filter: { field: 'level', op: 'EQ', value: 'story' } },
    grouping: { field: 'ancestor.epic' }, visible_fields: ['estimate', 'due', 'people'], sharing: 'SCOPE', queue: false, queue_position: null, version: 1,
  };
  const { page, reads, errors } = await collection(t, { views: [view], modules: ['WORKFLOWS', 'PLANNING'] });
  await page.goto(`${served.origin}/collections/${APP.id}?view=${view.id}`);
  const cellOf = (id) => page.locator(`[data-row="${id}"] .cell[data-field="estimate"]`).first();
  await cellOf(STORIES[0].id).waitFor({ timeout: 10_000 }).catch(() => {});
  const heads = await page.locator('.fields-head .col-head.cell').allInnerTexts();
  const named = heads.map((each) => each.trim().toLowerCase());
  assert.ok(named.includes('points') && (!named.includes('due') || named.indexOf('points') < named.indexOf('due')), `the columns are ${JSON.stringify(heads)}`);
  assert.ok(reads.some((body) => body.expand?.includes('estimate')), 'the list asks each entry\'s estimate');
  assert.equal((await cellOf(STORIES[0].id).innerText()).trim(), '5', 'points as a number');
  assert.equal((await cellOf(STORIES[1].id).innerText()).trim(), 'M', 'a size by its letter');
  const headOf = (title) => page.locator('.parent-head').filter({ hasText: title }).locator('.cell[data-field="estimate"]');
  assert.equal((await headOf('Checkout redesign').innerText()).trim(), '5 points', 'the epic\'s head adds up its stories\' points (#s6)');
  assert.equal((await headOf('Offline mode').innerText()).trim(), '', 'a size adds up to nothing');
  const stored = await page.evaluate((key) => localStorage.getItem(key), `hubtask.list.${ACCOUNT.id}.${APP.id}`);
  assert.ok(stored === null || !JSON.parse(stored).fields.includes('estimate'), `the view's fields stay the view's, not the device's: ${stored}`);
  assert.deepEqual(errors(), []);

  // Where the place leaves estimates out, the same view shows no Points and asks none.
  const quiet = await collection(t, { views: [view] });
  await quiet.page.goto(`${served.origin}/collections/${APP.id}?view=${view.id}`);
  await quiet.page.locator(`[data-row="${STORIES[0].id}"]`).first().waitFor({ timeout: 10_000 });
  const quietHeads = await quiet.page.locator('.fields-head .col-head.cell').allInnerTexts();
  assert.equal(quietHeads.some((each) => /points/i.test(each)), false, `no Points where estimates are off: ${JSON.stringify(quietHeads)}`);
  assert.equal(quiet.reads.some((body) => body.expand?.includes('estimate')), false, 'no estimate is asked where the option is off');
});

test('chromium: 390 × 844 — Backlog by epic keeps the sum of the points on the epic\'s head (UC-WRK-49 check 7)', async (t) => {
  const view = {
    id: '01a0e2e0-0000-7000-8000-0000000049a5', key: 'backlog_by_epic', scope_type: 'COLLECTION', scope_id: APP.id, owner_id: ACCOUNT.id,
    name: 'Backlog by epic', layout: 'LIST_COLLAPSED', query: { scope_container_id: APP.id, filter: { field: 'level', op: 'EQ', value: 'story' } },
    grouping: { field: 'ancestor.epic' }, visible_fields: ['estimate', 'due', 'people'], sharing: 'SCOPE', queue: false, queue_position: null, version: 1,
  };
  const { page, errors } = await collection(t, { views: [view], modules: ['WORKFLOWS', 'PLANNING'], width: 390, height: 844, isMobile: true });
  await page.goto(`${served.origin}/collections/${APP.id}?view=${view.id}`);
  const head = page.locator('.parent-head').filter({ hasText: 'Checkout redesign' });
  await head.getByText('5 points', { exact: true }).waitFor({ timeout: 10_000 }).catch(() => {});
  assert.equal(await head.getByText('5 points', { exact: true }).count(), 1, `the epic's head at 390: ${await head.innerText()}`);
  assert.deepEqual(errors(), []);
});

test('chromium: a collection with levels asks nothing of Workflows\' options, which only the level editor needs and a member is refused (P-05)', async (t) => {
  const { page, errors } = await collection(t);
  const asked = [];
  page.on('request', (request) => { if (request.url().includes('/tenant/modules/WORKFLOWS/options')) asked.push(request.url()); });
  await page.reload();
  await page.getByText('Checkout redesign').first().waitFor({ timeout: 10_000 });
  await page.getByRole('navigation', { name: APP.name }).waitFor({ timeout: 10_000 });
  assert.deepEqual(asked, [], 'the collection read Workflows\' options');
  assert.deepEqual(errors(), []);
});

test('chromium: sub-tasks grouped by the epic two levels up, a level above (UC-WRK-49 check 2, UC-WRK-47 check 7)', async (t) => {
  const { page, reads, errors } = await collection(t);
  await showLevel(page, 'Sub-tasks');
  const groupings = page.getByRole('group', { name: 'Group by', exact: true });
  assert.deepEqual(await answers(groupings), ['Not grouped', 'Type', 'Column', 'Parent (Story)', 'Epic']);
  const epic = groupings.getByRole('radio', { name: 'Epic', exact: true });
  assert.equal(await epic.evaluate((input) => document.getElementById(input.getAttribute('aria-describedby') ?? '')?.textContent.trim()), 'a level above', 'the level further up says so beneath its name');
  const before = reads.length;
  await epic.focus();
  await page.keyboard.press('Space');
  const heads = page.getByRole('heading', { level: 2 }).filter({ has: page.locator('.title') });
  await heads.filter({ hasText: 'Without Epic' }).waitFor({ timeout: 5_000 });
  // The list's own read, past the one read of the parents' heads for the Story column.
  const asked = reads.slice(before).find((body) => body.group_by && body.group_by.limit_per_group !== 1);
  assert.equal(asked?.group_by.field, 'ancestor.epic', 'grouped by the epic above, read from each entry\'s path');
  assert.deepEqual(asked.expand.filter((each) => each === 'progress' || each === 'part_of'), ['progress', 'part_of']);
  const names = (await heads.evaluateAll((all) => all.map((each) => each.querySelector('.title')?.textContent.trim())));
  assert.deepEqual(names, ['Checkout redesign', 'Offline mode', 'Without Epic']);
  assert.match(await heads.filter({ hasText: 'Offline mode' }).textContent(), /2 of 6/);
  assert.match(await heads.filter({ hasText: 'Checkout redesign' }).textContent(), /1 sub-task/, 'lower case inside the phrase');
  assert.deepEqual(errors(), []);
});

test('chromium: each row adds the level its own level holds on the ladder, an epic a story and only a story a sub-task (#s6)', async (t) => {
  const { page, errors } = await collection(t);
  const inside = (name) => page.getByRole('button', { name, exact: true });
  await inside('Add Story inside Checkout redesign').waitFor({ state: 'attached', timeout: 5_000 });
  assert.equal(await inside('Add Sub-task inside Checkout redesign').count(), 0, 'an epic offers no sub-task: the rung below it is Story');
  assert.equal(await inside('Add Sub-task inside Update the store screenshots').count(), 1, 'a story offers its sub-task');
  assert.deepEqual(errors(), []);
});

test('chromium: the tree numbers the outline from the level that nests, and a level beside it stands unnumbered (#s9)', async (t) => {
  // As the classic project's phases nest and its RAID log stands beside them: here the epics nest
  // and the stories stand beside, holding nothing.
  const ladder = [
    { key: 'epic', shape: 'TASK', name: null, children: ['sub_task'], standalone: true, nests: 1, board: false },
    { key: 'story', shape: 'TASK', name: null, children: [], standalone: true, nests: 0, board: true },
    { key: 'sub_task', shape: 'WORK_PACKAGE', name: null, children: [], standalone: false, nests: 0, board: false },
  ];
  const { page, errors } = await collection(t, { ladder });
  const numberOf = (title) => page.locator('.task-row').filter({ has: page.getByRole('link', { name: title, exact: true }) }).locator('.number');
  await numberOf('Offline mode').waitFor({ timeout: 5_000 });
  assert.equal(await numberOf('Checkout redesign').innerText(), '1');
  assert.equal(await numberOf('Offline mode').innerText(), '2');
  assert.equal(await numberOf('Update the store screenshots').count(), 0, 'the level beside the outline takes no number');
  assert.deepEqual(errors(), []);
});

// A numbered row is one line of a table: its number, its marks and a one-line title stand on the
// row's middle, and the row's tint under the pointer covers the number too.
test('chromium: a numbered row stands centred, and its tint under the pointer covers its number (#s9)', async (t) => {
  const ladder = [
    { key: 'epic', shape: 'TASK', name: null, children: ['sub_task'], standalone: true, nests: 1, board: false },
    { key: 'story', shape: 'TASK', name: null, children: [], standalone: true, nests: 0, board: true },
    { key: 'sub_task', shape: 'WORK_PACKAGE', name: null, children: [], standalone: false, nests: 0, board: false },
  ];
  const { page, errors } = await collection(t, { ladder });
  const row = page.locator('.task-row').filter({ has: page.getByRole('link', { name: 'Offline mode', exact: true }) });
  await row.locator('.number').waitFor({ timeout: 5_000 });
  // Measured once the rows' arrival has settled.
  await page.waitForFunction(() => document.getAnimations().every((each) => each.playState !== 'running'), null, { timeout: 5_000 });
  const middles = await row.evaluate((element) => {
    const middle = (node) => { const box = node.getBoundingClientRect(); return box.top + box.height / 2; };
    const title = element.querySelector('.title');
    const line = parseFloat(getComputedStyle(title).lineHeight);
    return {
      row: middle(element),
      number: middle(element.querySelector('.number')),
      lead: middle(element.querySelector('.leading')),
      title: title.getBoundingClientRect().top + line / 2,
    };
  });
  for (const part of ['number', 'lead', 'title']) assert.ok(Math.abs(middles[part] - middles.row) <= 1, `the ${part} stands ${middles[part] - middles.row} px off the row's middle`);
  await row.locator('.number').hover();
  const tints = await row.evaluate((element) => {
    const fill = (node) => {
      for (let at = node; at; at = at.parentElement) {
        const colour = getComputedStyle(at).backgroundColor;
        if (colour !== 'rgba(0, 0, 0, 0)') return colour;
      }
      return '';
    };
    const probe = document.createElement('span');
    probe.style.background = 'var(--bg-surface-hover)';
    element.append(probe);
    const hover = getComputedStyle(probe).backgroundColor;
    probe.remove();
    return { number: fill(element.querySelector('.number')), title: fill(element.querySelector('.title')), hover };
  });
  assert.deepEqual(tints, { number: tints.hover, title: tints.hover, hover: tints.hover }, 'the row under the pointer is not tinted across its number');
  assert.deepEqual(errors(), []);
});

test('chromium: 390 × 844 — a numbered row drops its indent, which its number says, and a long word breaks at a syllable (#s9)', async (t) => {
  const ladder = [
    { key: 'epic', shape: 'TASK', name: null, children: ['story'], standalone: true, nests: 1, board: false },
    { key: 'story', shape: 'TASK', name: null, children: ['sub_task'], standalone: true, nests: 0, board: true },
    { key: 'sub_task', shape: 'WORK_PACKAGE', name: null, children: [], standalone: false, nests: 0, board: false },
  ];
  const { page, errors } = await collection(t, { ladder, childrenOpen: true, width: 390, height: 844, isMobile: true });
  const checkout = page.locator('.task-row').filter({ has: page.getByRole('link', { name: 'Checkout redesign', exact: true }) });
  await checkout.waitFor({ timeout: 5_000 });
  const twist = checkout.getByRole('button', { name: /Show what is inside/ });
  if (await twist.count() > 0) await twist.first().click();
  await page.getByRole('link', { name: 'Pay with a saved card', exact: true }).waitFor({ timeout: 5_000 });
  const rows = await page.evaluate(() => [...document.querySelectorAll('.task-row[data-numbered]')].map((row) => ({
    number: row.querySelector('.number')?.textContent.trim(),
    start: row.querySelector('.row').getBoundingClientRect().left,
    hyphens: getComputedStyle(row.querySelector('.title') ?? row).hyphens,
  })));
  const deep = rows.filter((row) => row.number?.includes('.'));
  assert.ok(deep.length > 0, 'a numbered row below the top');
  for (const row of rows) {
    assert.equal(row.start, rows[0].start, `${row.number} starts where 1 starts`);
    assert.equal(row.hyphens, 'auto', `${row.number}'s title hyphenates`);
  }
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= 390), 'nothing scrolls sideways');
  assert.deepEqual(errors(), []);
});

test('chromium: 390 × 844 — a title takes the language it is written in, the workspace\'s where the entry states none, so it hyphenates by that language in an English session (#s9)', async (t) => {
  const french = STORIES[0].id;
  const was = STORIES[0].content_language;
  STORIES[0].content_language = 'fr';
  t.after(() => { STORIES[0].content_language = was; });
  const { page, errors } = await collection(t, { childrenOpen: true, width: 390, height: 844, isMobile: true, workspace: { ...WORKSPACE, default_locale: 'de' } });
  const checkout = page.locator('.task-row').filter({ has: page.getByRole('link', { name: 'Checkout redesign', exact: true }) });
  await checkout.waitFor({ timeout: 5_000 });
  const twist = checkout.getByRole('button', { name: /Show what is inside/ });
  if (await twist.count() > 0) await twist.first().click();
  await page.getByRole('link', { name: 'Pay with a saved card', exact: true }).waitFor({ timeout: 5_000 });
  assert.equal(await page.evaluate(() => document.documentElement.lang), 'en', 'the reader\'s session is English');
  assert.equal(await checkout.locator('.title').getAttribute('lang'), 'de', 'an entry that states none is in the workspace\'s language');
  const stated = page.locator(`[data-row="${french}"] .title`);
  assert.equal(await stated.getAttribute('lang'), 'fr', 'an entry that states its language keeps it');
  assert.deepEqual(errors(), []);
});

test('chromium: in a place with levels every row carries its level\'s tile, its symbol in its colour, the epic\'s in the tree too (scenes #s6 and #s6c)', async (t) => {
  const { page, errors } = await collection(t);
  const tileOf = (title) => page.locator('.task-row').filter({ has: page.getByRole('link', { name: title, exact: true }) }).locator('.tile[data-token]');
  await showLevel(page, 'Stories');
  await page.getByRole('link', { name: 'Pay with a saved card', exact: true }).waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  assert.equal(await tileOf('Pay with a saved card').count(), 1, 'a story\'s row has its level\'s tile');
  const story = await tileOf('Pay with a saved card').getAttribute('data-token');
  await showLevel(page, 'Everything as a tree');
  await page.getByRole('link', { name: 'Checkout redesign', exact: true }).waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  assert.equal(await tileOf('Checkout redesign').count(), 1, 'the epic\'s row at the top has its tile');
  const epic = await tileOf('Checkout redesign').getAttribute('data-token');
  assert.ok(story && epic, 'each tile is in a label colour');
  assert.deepEqual(errors(), []);
});

// #s5 and #s6 draw a row's tile as its type's own (a story's bookmark, a bug's bug); a type without
// its own look keeps the level's.
test('chromium: a row whose type has its own icon and colour wears them as its tile, the others their level\'s', async (t) => {
  const bug = {
    key: 'bug_kind', level: 'WORK_PACKAGE', level_key: 'sub_task', system: false, name: 'Bug', description: '', icon: 'bug', color_token: 'red',
    completable: true, workflow: false, record: false, schedulable: true, estimable: false, allowed_children: [], position: 1, archived: false, version: 1,
  };
  const subtasks = SUBTASKS.map((each, at) => (at === 0 ? { ...each, entry_type: 'bug_kind' } : each));
  const own = { ...bug, key: 'sub_task_kind', name: 'Sub-task', icon: 'check', color_token: 'teal', position: 0 };
  const { page, errors } = await collection(t, { subtasks, types: [own, bug] });
  const tileOf = (title) => page.locator('.task-row').filter({ has: page.getByRole('link', { name: title, exact: true }) }).locator('.tile[data-token]');
  await showLevel(page, 'Sub-tasks');
  await page.getByRole('link', { name: SUBTASKS[0].title, exact: true }).waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  assert.equal(await tileOf(SUBTASKS[0].title).getAttribute('data-token'), 'red', 'the bug\'s row wears its type\'s colour');
  assert.notEqual(await tileOf(SUBTASKS[1].title).getAttribute('data-token'), 'red', 'a sub-task without a type of its own wears its level\'s');
  assert.deepEqual(errors(), []);
});

test('chromium: everything as a tree with a filter keeps the matches\' ancestors, nested and dimmed, and says how many match (UC-WRK-49 check 3)', async (t) => {
  const { page, reads, errors } = await collection(t);
  await page.locator('[data-opener="view"]:visible').click();
  const panel = page.locator('[data-view-panel]');
  const line = panel.getByRole('combobox', { name: 'What is seen' });
  await line.click();
  const before = reads.length;
  const filtered = page.waitForRequest((request) => request.url().endsWith('/items:query') && JSON.stringify(request.postDataJSON()?.filter ?? {}).includes('is_completed'), { timeout: 5_000 });
  await page.keyboard.type('is: open ');
  const asked = (await filtered).postDataJSON();
  assert.equal(asked.with_ancestors, true, 'the tree asks for the ancestors of what the filter keeps');
  assert.equal(asked.scope.include_descendants, true, 'every level in one read');
  assert.equal(levelOf(asked.filter), undefined, 'no level is shown');
  await page.keyboard.press('Escape');
  await page.getByRole('link', { name: 'Card picker sheet', exact: true }).waitFor({ timeout: 5_000 });

  // Nested by parent: each match under its story, each story under its epic.
  const depth = (title) => page.locator('[data-row]', { has: page.getByRole('link', { name: title, exact: true }) }).getAttribute('data-depth');
  assert.deepEqual(
    [await depth('Checkout redesign'), await depth('Pay with a saved card'), await depth('Card picker sheet'), await depth('Queue changes while offline'), await depth('Retry with a growing pause')],
    ['0', '1', '2', '1', '2'],
  );
  const rows = await page.locator('[data-row]').evaluateAll((all) => all.map((row) => row.querySelector('a')?.textContent.trim()));
  assert.deepEqual(rows, ['Checkout redesign', 'Pay with a saved card', 'Card picker sheet', 'Offline mode', 'Queue changes while offline', 'Retry with a growing pause']);
  assert.equal(reads.slice(before).filter((body) => body.scope?.item_id).length, 0, 'no child level is read: the tree arrived whole');

  // An ancestor answered only to complete the tree is drawn subtle; a match is not.
  const colour = (title) => page.getByRole('link', { name: title, exact: true }).evaluate((link) => getComputedStyle(link).color);
  const subtle = await page.evaluate(() => { const probe = document.createElement('span'); probe.style.color = 'var(--text-subtle)'; document.body.append(probe); const value = getComputedStyle(probe).color; probe.remove(); return value; });
  assert.equal(await colour('Checkout redesign'), subtle, 'the epic only completes the tree');
  assert.notEqual(await colour('Card picker sheet'), subtle, 'a match reads as a match');
  assert.equal(await page.locator('[data-row][data-ancestor]').count(), 4);
  assert.equal((await page.getByRole('status').filter({ hasText: 'match' }).textContent()).trim(), '2 entries match. The ancestors of the matches are kept, shown dimmed.');
  assert.deepEqual(errors(), []);
});

// The sprint backlog by parent (scene #s6d, UC-WRK-49 check 6): the board's level, the stories,
// grouped by the epic each hangs under, in the server's groups. The backlog keeps its rank: a row
// ranked by the keyboard is placed by its place in the whole backlog, not in its group.
const SPRINT = {
  id: '01a0e2e0-0000-7000-8000-0000000049f1', collection_id: APP.id, name: 'Sprint 14', goal: '', start_on: '2026-02-02', end_on: '2026-02-13',
  state: 'PLANNED', unit: 'POINTS', committed_value: 0, committed_count: 0, completed_value: 0, completed_count: 0, started_at: null, closed_at: null, version: 1,
};
const IN_BACKLOG = [
  [entry('31', 'Split payment between two cards', 'story', { parent_id: CHECKOUT.id, depth: 1 }), CHECKOUT.id, 8],
  [entry('32', 'App icon is blurry on tablets', 'story'), null, 1],
  [entry('33', 'Show what is waiting to sync', 'story', { parent_id: OFFLINE.id, depth: 1 }), OFFLINE.id, 5],
  [HIDDEN_PARENT, 'UNAVAILABLE', 2],
  [entry('34', 'Download a list for the trip', 'story', { parent_id: OFFLINE.id, depth: 1 }), OFFLINE.id, 5],
  [entry('35', 'Update the store screenshots', 'story'), null, 3],
];

/** The stories in the sprint: one under each epic, one without. */
const IN_SPRINT = [
  entry('41', 'Pay with a saved card', 'story', { parent_id: CHECKOUT.id, depth: 1, status: 'in_progress' }),
  entry('42', 'Resolve an edit made twice', 'story', { parent_id: '01a0e2e0-0000-7000-8000-000000004998', depth: 1, status: 'in_review' }),
  entry('43', 'Rename the app', 'story', { status: 'todo' }),
];
/** The workflow the place's stories run, so a sprint entry's status has its name. */
const SCRUM_FLOW = {
  key: 'scrum', system: false, name: 'Scrum', draft: null, published_at: '2026-01-30T09:00:00Z', version: 1,
  published: {
    statuses: [
      { key: 'todo', name: 'To do', category: 'TODO', color_token: 'slate' },
      { key: 'in_progress', name: 'In progress', category: 'IN_PROGRESS', color_token: 'blue' },
      { key: 'in_review', name: 'In review', category: 'IN_PROGRESS', color_token: 'yellow' },
      { key: 'done', name: 'Done', category: 'DONE', color_token: 'green' },
    ],
    initial: 'todo',
    steps: [{ key: 'review', name: 'Review', from: ['in_progress'], to: 'in_review' }, { key: 'finish', from: [], to: 'done' }],
  },
};

async function sprintBacklog(t, { isEmpty = false, width = 1440, height = 900, isMobile = false } = {}) {
  const browser = await sharedChromium(t);
  const rows = isEmpty ? [] : IN_BACKLOG;
  const reads = [];
  const walk = await productWalk(browser, {
    modules: ['WORKFLOWS', 'PLANNING'], width, height, isMobile,
    answer: (method, path, query, body) => {
      if (path === '/levels' && method === 'GET') return { json: { data: LEVELS, release_waiting: false } };
      if (path === `/containers/${APP.id}` && method === 'GET') return { json: APP };
      if (path === '/containers' && query.get('parent_id') === APP.parent_id) return { json: { data: [APP], items: [], page: { next_cursor: null, has_more: false } } };
      if (path === '/items:query' && body?.scope?.container_id === APP.id) {
        reads.push(body);
        const stories = [...rows.map(([row]) => row), ...(isEmpty ? [] : IN_SPRINT)];
        // The heads of the stories' parents, one row a group: the epics, then the hidden ones.
        if (body.group_by?.field === 'parent') {
          const groups = [CHECKOUT, OFFLINE].map((epic) => group(epic.id, stories.filter((row) => row.parent_id === epic.id).slice(0, 1), head(epic, 5, 8))).filter((each) => each.data.length > 0);
          return { json: { data: [], groups: [...groups, group('UNAVAILABLE', stories.filter((row) => row.parent_id && ![CHECKOUT.id, OFFLINE.id].includes(row.parent_id)).slice(0, 1))], groups_page: { next_cursor: null, has_more: false }, page: { next_cursor: null, has_more: false }, total: null } };
        }
        return page([CHECKOUT, OFFLINE, ...stories]);
      }
      if (path === '/workflows' && method === 'GET') return { json: { data: [SCRUM_FLOW], scheme: [{ container_id: APP.id, entry_type: null, workflow: 'scrum' }] } };
      if (path === `/collections/${APP.id}/sprints` && method === 'GET') return { json: { data: [SPRINT], runs_sprints: true } };
      if (path === `/collections/${APP.id}/sprint-backlog` && method === 'GET') {
        return {
          json: {
            data: rows.map(([row, key, value]) => ({ item_id: row.id, title: row.title, estimate: { unit: 'POINTS', value, size: null }, group: key })),
            groups: isEmpty ? [] : [{ key: CHECKOUT.id, head: head(CHECKOUT, 5, 8) }, { key: OFFLINE.id, head: head(OFFLINE, 2, 6) }, { key: 'UNAVAILABLE' }],
          },
        };
      }
      if (path === `/collections/${APP.id}/velocity` && method === 'GET') return { json: { unit: 'POINTS', average: 18, sprints: [] } };
      if (path === `/sprints/${SPRINT.id}` && method === 'GET') {
        const entries = (isEmpty ? [] : IN_SPRINT).map((row) => ({ item_id: row.id, title: row.title, added_at: '2026-02-01T08:00:00Z', removed_at: null, committed: true, outcome: null, done: false, started: false, completed_at: null, estimate: { unit: 'POINTS', value: 3, size: null } }));
        return { json: { sprint: SPRINT, entries, burndown: [] } };
      }
      const ranked = /^\/items\/([^/:]+):reorder$/.exec(path);
      if (ranked && method === 'POST') return { json: { ...rows.find(([row]) => row.id === ranked[1])[0], version: 2 } };
      return undefined;
    },
  });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}/collections/${APP.id}/backlog`);
  await walk.page.locator('[data-backlog-figure]').waitFor({ timeout: 10_000 });
  return { ...walk, reads };
}

test('chromium: the sprint backlog offers the stories grouped by their epic, Not available without a link, Without Epic last, and keeps its rank (UC-WRK-49 check 6, UC-PLN-06 check 2)', async (t) => {
  const { page, written, errors } = await sprintBacklog(t);
  const backlog = page.locator('[data-backlog]');
  await backlog.getByRole('link', { name: 'Split payment between two cards', exact: true }).waitFor({ timeout: 5_000 });
  const heads = backlog.getByRole('heading', { level: 3 });
  const names = await heads.evaluateAll((all) => all.map((each) => each.querySelector('.title')?.textContent.trim()));
  assert.deepEqual(names, ['Checkout redesign', 'Offline mode', 'Not available', 'Without Epic'], 'the server\'s groups in their order, then the stories without an epic');
  const checkout = heads.filter({ hasText: 'Checkout redesign' });
  assert.equal(await checkout.getByRole('link', { name: 'Checkout redesign', exact: true }).getAttribute('href'), `/items/${CHECKOUT.id}`, 'the head opens the epic');
  assert.equal(await checkout.getByRole('progressbar').count(), 1, 'its progress as a bar');
  assert.match(await checkout.textContent(), /5 of 8/, 'and in words');
  assert.match(await checkout.textContent(), /1 story · 8 points/, 'what the group holds, by the board level\'s name in the phrase, and its estimate in words');
  assert.match(await heads.filter({ hasText: 'Offline mode' }).textContent(), /2 stories · 10 points/);
  const unavailable = heads.filter({ hasText: 'Not available' });
  assert.equal(await unavailable.getByRole('link').count(), 0, 'a parent the reader may not read opens nothing (P-05)');
  assert.match(await heads.filter({ hasText: 'Without Epic' }).textContent(), /2 stories · 4 points/);

  const order = await backlog.getByRole('link').evaluateAll((links) => links.map((link) => link.textContent.trim()));
  const at = (title) => order.indexOf(title);
  assert.ok(at('Split payment between two cards') < at('Offline mode'), 'a story under its epic');
  assert.ok(at('Show what is waiting to sync') < at('Download a list for the trip') && at('Download a list for the trip') < at('Wording of the store page'), 'the epic\'s stories together, in the backlog\'s rank');
  assert.ok(at('App icon is blurry on tablets') > at('Wording of the store page'), 'a story without an epic under Without Epic, last');

  // Alt and the down arrow rank a row one place down the whole backlog: before the entry two
  // places further on, since the next one, the hidden epic's story, is passed.
  await backlog.getByRole('button', { name: 'Rank of Show what is waiting to sync: Alt with the arrow keys' }).focus();
  // The answer, not the request: the route records the write before it answers, so the write is
  // in `written` once the answer arrives.
  const answered = page.waitForResponse((response) => response.url().endsWith(':reorder'), { timeout: 5_000 });
  await page.keyboard.press('Alt+ArrowDown');
  await answered;
  const ranked = written.find((each) => each.path.endsWith(':reorder'));
  assert.equal(ranked.path, `/items/${IN_BACKLOG[2][0].id}:reorder`);
  assert.equal(ranked.body.before_item_id, IN_BACKLOG[4][0].id, 'the rank is the backlog\'s, not the group\'s');
  assert.deepEqual(errors(), []);
});

test('chromium: an empty sprint backlog says so and draws no group (UC-WRK-49 check 6)', async (t) => {
  const { page, errors } = await sprintBacklog(t, { isEmpty: true });
  const backlog = page.locator('[data-backlog]');
  await backlog.getByText('Every open entry is in a sprint.', { exact: true }).waitFor({ timeout: 5_000 });
  assert.equal(await backlog.getByRole('heading', { level: 3 }).count(), 0, 'no group without entries');
  assert.deepEqual(errors(), []);
});

test('chromium: a story in the sprint names its epic in the same chip as a card, Not available without a link (UC-WRK-49 checks 4 and 6, scene #s6d)', async (t) => {
  const { page, reads, errors } = await sprintBacklog(t);
  const sprint = page.locator('[data-planned]');
  await sprint.getByRole('link', { name: 'Pay with a saved card', exact: true }).waitFor({ timeout: 5_000 });
  await sprint.locator('.parent-chip').first().waitFor({ timeout: 5_000 }).catch(() => undefined);
  const chips = await sprint.locator('[data-card]').evaluateAll((rows) => rows.map((row) => {
    const chip = row.querySelector('.parent-chip');
    return [row.querySelector('a.title')?.textContent.trim(), chip?.textContent.trim() ?? null, chip?.getAttribute('href') ?? null];
  }));
  assert.deepEqual(chips, [
    ['Pay with a saved card', 'Checkout redesign', `/items/${CHECKOUT.id}`],
    ['Resolve an edit made twice', 'Not available', null],
    ['Rename the app', 'No parent', null],
  ], 'each story its parent, as the reader may read it (P-05)');
  const asked = reads.find((body) => body.group_by?.field === 'parent');
  assert.equal(asked?.group_by.limit_per_group, 1, 'one read of the parents\' heads');
  assert.deepEqual(asked.filter, { field: 'level', op: 'EQ', value: 'story' }, 'of the board\'s level');
  assert.deepEqual(errors(), []);
});

test('chromium: the sprint stands beside the backlog, each entry with its status (UC-WRK-49 check 6, scene #s6d)', async (t) => {
  const { page, errors } = await sprintBacklog(t);
  const sprint = page.locator('[data-planned]');
  await sprint.getByRole('link', { name: 'Pay with a saved card', exact: true }).waitFor({ timeout: 5_000 });
  const backlogBox = await page.locator('[data-backlog]').boundingBox();
  const sprintBox = await sprint.boundingBox();
  assert.ok(backlogBox.x + backlogBox.width <= sprintBox.x, `the backlog on the left, the sprint on the right (${JSON.stringify([backlogBox, sprintBox])})`);
  assert.ok(Math.abs(backlogBox.y - sprintBox.y) < 2, 'side by side, at the same height');
  assert.ok(sprintBox.width > backlogBox.width, 'the sprint the wider of the two, as the scene draws it');
  await sprint.locator('[data-status]').first().waitFor({ timeout: 5_000 }).catch(() => undefined);
  const states = await sprint.locator('[data-card]').evaluateAll((rows) => rows.map((row) => row.querySelector('[data-status]')?.textContent.trim() ?? null));
  assert.deepEqual(states, ['In progress', 'In review', 'To do'], 'each entry\'s status by the workflow\'s name');
  assert.deepEqual(errors(), []);
});

test('chromium: 390 × 844 — the backlog and then the sprint, one above the other (UC-WRK-49 check 6, scene #s6d)', async (t) => {
  const { page, errors } = await sprintBacklog(t, { width: 390, height: 844, isMobile: true });
  const sprint = page.locator('[data-planned]');
  await sprint.getByRole('link', { name: 'Pay with a saved card', exact: true }).waitFor({ timeout: 5_000 });
  const backlogBox = await page.locator('[data-backlog]').boundingBox();
  const sprintBox = await sprint.boundingBox();
  assert.ok(backlogBox.y + backlogBox.height <= sprintBox.y, 'the sprint under the backlog, in the reading order of the wide page');
  assert.ok(Math.abs(backlogBox.width - sprintBox.width) < 2, 'one column, each the page\'s width');
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), true, 'nothing wider than the phone');
  assert.deepEqual(errors(), []);
});

test('chromium: sub-tasks grouped by their epic name each one\'s story in a Story column, from one read of the parents (UC-WRK-49 checks 2 and 4, scene #s6c)', async (t) => {
  const { page, reads, errors } = await collection(t);
  await showLevel(page, 'Sub-tasks');
  const groupings = page.getByRole('group', { name: 'Group by', exact: true });
  await groupings.getByRole('radio', { name: 'Epic', exact: true }).focus();
  await page.keyboard.press('Space');
  const heads = page.getByRole('heading', { level: 2 }).filter({ has: page.locator('.title') });
  await heads.filter({ hasText: 'Without Epic' }).waitFor({ timeout: 5_000 });
  await page.locator('[data-row] .parent-chip').first().waitFor({ timeout: 5_000 }).catch(() => undefined);
  const column = await page.locator('.fields-head .col-head[data-field="parent"]').allTextContents();
  assert.deepEqual(column.map((each) => each.trim()), ['Story'], 'the column is named by the level above the sub-tasks');
  const chips = await page.locator('[data-row]').evaluateAll((rows) => rows.map((row) => {
    const chip = row.querySelector('.parent-chip');
    return [row.querySelector('a')?.textContent.trim(), chip?.textContent.trim() ?? null, chip?.getAttribute('href') ?? null];
  }));
  assert.deepEqual(chips, [
    ['Card picker sheet', 'Pay with a saved card', `/items/${STORIES[0].id}`],
    ['Retry with a growing pause', 'Queue changes while offline', `/items/${STORIES[1].id}`],
    ['Retake the tablet screenshots', 'Update the store screenshots', `/items/${STORIES[2].id}`],
  ], 'each sub-task its story, as a card names its parent');
  const asked = reads.find((body) => body.group_by?.field === 'parent' && body.group_by.limit_per_group === 1);
  assert.ok(asked, 'one read of the parents\' heads');
  assert.deepEqual(asked.filter, { field: 'level', op: 'EQ', value: 'sub_task' }, 'of the list\'s filter');
  assert.deepEqual(errors(), []);
});

// Where the ladder lets an epic hold a sub-task directly, the story between is
// skipped; the Story column names no epic for that sub-task.
test('chromium: a sub-task whose story was skipped names no parent in the Story column (UC-WRK-49 check 4, scene #s6c)', async (t) => {
  const ladder = [{ ...SCRUM_APP.structure.settings.ladder[0], children: ['story', 'sub_task'] }, ...SCRUM_APP.structure.settings.ladder.slice(1)];
  const skipped = entry('24', 'Settle the payment provider', 'sub_task', { parent_id: CHECKOUT.id, depth: 1 });
  const { page, errors } = await collection(t, { ladder, subtasks: [...SUBTASKS, skipped] });
  await showLevel(page, 'Sub-tasks');
  const groupings = page.getByRole('group', { name: 'Group by', exact: true });
  await groupings.getByRole('radio', { name: 'Epic', exact: true }).focus();
  await page.keyboard.press('Space');
  await page.locator('[data-row] .parent-chip').first().waitFor({ timeout: 5_000 });
  const chips = await page.locator('[data-row]').evaluateAll((rows) => rows.map((row) => [row.querySelector('a')?.textContent.trim(), row.querySelector('.parent-chip')?.textContent.trim() ?? null]));
  assert.deepEqual(chips.find(([title]) => title === 'Settle the payment provider'), ['Settle the payment provider', null], 'no epic under Story');
  assert.deepEqual(chips.find(([title]) => title === 'Card picker sheet'), ['Card picker sheet', 'Pay with a saved card'], 'a sub-task under a story names it');
  assert.deepEqual(errors(), []);
});

// A view of one level adds that level at its foot, by its first type, and names it,
// never the level of the collection's top.
test('chromium: the foot of a view of sub-tasks adds a sub-task and says so; without a type it says Entry (#s6)', async (t) => {
  const kind = {
    key: 'sub_task_kind', level: 'WORK_PACKAGE', level_key: 'sub_task', system: false, name: 'Sub-task', description: '', icon: 'check', color_token: 'teal',
    completable: true, workflow: false, record: false, schedulable: true, estimable: false, allowed_children: [], position: 1, archived: false, version: 1,
  };
  const ladder = SCRUM_APP.structure.settings.ladder.map((rung) => (rung.key === 'sub_task' ? { ...rung, entry_types: ['sub_task_kind'] } : rung));
  // A chore stands first on the shape; the foot's add still chooses the sub-task, as the view shows.
  const chore = { ...kind, key: 'chore', level_key: null, name: 'Chore', position: 0 };
  const { page, errors } = await collection(t, { ladder, types: [chore, kind] });
  await showLevel(page, 'Sub-tasks');
  const add = page.getByRole('button', { name: 'Sub-task in “App development”' });
  await add.waitFor({ timeout: 5_000 });
  assert.equal(await page.getByRole('button', { name: 'Story in “App development”' }).count(), 0, 'not the level of the collection\'s top');
  await add.click();
  const capture = page.getByRole('dialog');
  await capture.waitFor({ timeout: 5_000 });
  await capture.getByRole('button').filter({ hasText: 'Sub-task' }).waitFor({ timeout: 5_000 });
  assert.equal(await capture.getByRole('button').filter({ hasText: 'Chore' }).count(), 0, 'the sub-task chosen, not the shape\'s first type');
  assert.deepEqual(errors(), []);
});

test('chromium: the stories by epic, each head with the sum of the points and the span of the dates below it; the rolled-up columns, and a figure that counts the first 10 000 (UC-WRK-49 check 7, scene #s6 a)', async (t) => {
  const { page, reads, errors } = await collection(t, { points: true });
  await showLevel(page, 'Stories');
  const groupings = page.getByRole('group', { name: 'Group by', exact: true });
  await groupings.getByRole('radio', { name: 'Parent (Epic)' }).focus();
  await page.keyboard.press('Space');
  const fields = page.locator('[data-view-panel]').getByRole('group', { name: 'Fields', exact: true });
  await fields.getByRole('checkbox', { name: 'Points', exact: true }).check();
  const heads = page.getByRole('heading', { level: 2 }).filter({ has: page.locator('.title') });
  const checkout = heads.filter({ hasText: 'Checkout redesign' });
  const span = `${new Intl.DateTimeFormat('en', { day: 'numeric', month: 'short' }).format(Date.parse(noon('2027-01-12')))} – ${new Intl.DateTimeFormat('en', { day: 'numeric', month: 'short' }).format(Date.parse(noon('2027-02-27')))}`;
  await checkout.filter({ hasText: '13 Points' }).waitFor({ timeout: 5_000 }).catch(() => undefined);
  const asked = reads.filter((body) => body.group_by?.field === 'parent' && body.group_by.limit_per_group === 50).at(-1);
  assert.ok(asked, 'the list asks the server for its groups');
  assert.deepEqual(asked.rollup, [{ function: 'MIN', field: 'due_at' }, { function: 'MAX', field: 'due_at' }, { function: 'SUM', field: 'custom_fields.points' }], 'the heads\' figures of what is below: the span of the due dates and the sum of the points shown');
  const checkoutHead = await checkout.textContent();
  assert.match(checkoutHead, /13\s*Points/u, `the epic's head sums the points below it: ${checkoutHead}`);
  assert.ok(checkoutHead.includes(span), `and spans the dates below it, ${span}: ${checkoutHead}`);
  assert.match(checkoutHead, /5 of 8/u, 'beside its progress');
  assert.doesNotMatch(checkoutHead, /\bStor(y|ies)\b/u, `the parent's own head counts nothing more, its progress says how far (#s6 a): ${checkoutHead}`);
  const offline = await heads.filter({ hasText: 'Offline mode' }).textContent();
  assert.match(offline, /8\s*Points/u, `a head without dates below it sums its points: ${offline}`);
  assert.doesNotMatch(offline, / – /u, 'and draws no span');
  const without = await heads.filter({ hasText: 'Without Epic' }).textContent();
  assert.match(without, /2\s*Points/u, `Without Epic adds up what it holds: ${without}`);
  // #s6 a: each figure stands in the list's columns, the sum under Points and the span under Due -
  // with the panel closed, so the columns have the list's width.
  await page.keyboard.press('Escape');
  await page.locator('[data-view-panel]').waitFor({ state: 'hidden', timeout: 5_000 });
  const columnHead = (name) => page.locator('.fields-head .col-head').filter({ hasText: new RegExp(`^${name}$`, 'u') });
  const under = async (figure, name) => {
    // The columns are measured again once the panel has gone; wait for that, then judge.
    await figure.waitFor({ timeout: 5_000 });
    const head = await columnHead(name).elementHandle();
    await figure.evaluate((node, other) => new Promise((settled) => {
      const inside = () => { const [a, b] = [node.getBoundingClientRect(), other.getBoundingClientRect()]; return a.left >= b.left - 1 && a.right <= b.right + 1; };
      const look = (left) => (inside() || left === 0 ? settled(undefined) : requestAnimationFrame(() => look(left - 1)));
      look(60);
    }), head);
    const [inner, outer] = [await figure.boundingBox(), await columnHead(name).boundingBox()];
    return inner !== null && outer !== null && inner.x >= outer.x - 1 && inner.x + inner.width <= outer.x + outer.width + 1;
  };
  assert.ok(await under(checkout.getByText('13', { exact: true }), 'Points'), 'the head\'s sum stands under Points');
  assert.ok(await under(checkout.getByText(span, { exact: true }), 'Due'), 'the head\'s span of dates stands under Due');
  await page.locator('[data-opener="view"]:visible').click();

  await fields.getByRole('checkbox', { name: 'Sum of Points', exact: true }).check();
  await fields.getByRole('checkbox', { name: 'Latest due below', exact: true }).check();
  const columns = (await page.locator('.fields-head .col-head').allTextContents()).map((each) => each.trim());
  assert.ok(columns.includes('Sum of Points') && columns.includes('Latest due below'), `the rolled-up columns stand under their heads: ${columns}`);
  const row = (title) => page.locator('[data-row]').filter({ has: page.getByRole('link', { name: title, exact: true }) });
  const pay = row('Pay with a saved card');
  await pay.locator('[data-field="sum.points"]').getByText('3', { exact: true }).waitFor({ timeout: 5_000 });
  const latest = new Intl.DateTimeFormat('en', { day: 'numeric', month: 'short' }).format(Date.parse(noon('2027-02-13')));
  assert.equal((await pay.locator('[data-field="latest"]').textContent()).trim(), latest, 'the latest due below the story');
  const queue = (await row('Queue changes while offline').locator('[data-field="sum.points"]').textContent()).trim();
  assert.match(queue, /^21/u, 'the sum of a story with more than 10 000 below');
  assert.match(queue, /counts the first 10 000/iu, `says in words that it counts the first 10 000: ${queue}`);
  assert.doesNotMatch((await pay.locator('[data-field="sum.points"]').textContent()), /10 000/u, 'a figure over everything below says nothing more');
  const last = reads.filter((body) => body.group_by?.field === 'parent' && body.group_by.limit_per_group === 50).at(-1);
  assert.deepEqual(last.rollup.map((each) => `${each.function}:${each.field}`), ['MIN:due_at', 'MAX:due_at', 'SUM:custom_fields.points'], 'at most four, each once');
  assert.deepEqual(errors(), []);
});

test('chromium: everything as a tree is exported as CSV at every depth, each row named by its level; one level shown, that level (UC-WRK-47 check 7, the CSV)', async (t) => {
  const { page, errors } = await collection(t);
  const exported = [];
  // The level's name is the server's last column; the walk hands the file over as answered.
  const csv = 'id,title,level_name\n1,Checkout redesign,Epic\n2,Pay with a saved card,Story\n3,Card picker sheet,Sub-task\n';
  await page.route('**/api/v1/items:export', (route) => {
    exported.push(route.request().postDataJSON());
    return route.fulfill({ status: 200, headers: { 'Content-Type': 'text/csv; charset=utf-8', 'Content-Disposition': 'attachment; filename="app.csv"' }, body: csv });
  });
  const exportList = async () => {
    await page.locator('[data-opener="view"]:visible').click();
    await page.locator('[data-view-panel]').getByRole('button', { name: 'Export this list…' }).click();
    const dialog = page.getByRole('dialog', { name: 'Export this list' });
    await dialog.waitFor({ timeout: 5_000 });
    const download = page.waitForEvent('download', { timeout: 5_000 });
    await dialog.getByRole('button', { name: 'Export' }).click();
    const file = await download;
    await dialog.getByText('app.csv was saved.').waitFor({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await dialog.waitFor({ state: 'hidden', timeout: 5_000 });
    return file;
  };
  const tree = await exportList();
  assert.equal(exported.length, 1);
  assert.equal(exported[0].format, 'CSV');
  assert.deepEqual(exported[0].query.scope, { container_id: APP.id, include_descendants: true }, 'the tree is exported at every depth');
  const { readFile } = await import('node:fs/promises');
  assert.equal(await readFile(await tree.path(), 'utf8'), csv, 'the file is the server\'s, each row with its level\'s name');

  await showLevel(page, 'Stories');
  await page.keyboard.press('Escape');
  await page.getByText('Pay with a saved card').first().waitFor({ timeout: 5_000 });
  await exportList();
  assert.deepEqual(exported[1].query.scope, { container_id: APP.id, include_descendants: false }, 'one level is the level the list reads');
  assert.deepEqual(exported[1].query.filter, { field: 'level', op: 'EQ', value: 'story' }, 'the stories, by the level the line names');
  assert.deepEqual(errors(), []);
});

// Paged groups as the server answers them (api-guidelines.md, `group_by`): at most 200 groups a
// page, each group its first `limit_per_group` rows with its own cursor; a group is continued by
// its key as a filter and its cursor as the cursor, a page of 50.
const pagedEpic = (n) => entry('00', `Epic ${n}`, 'epic', { id: `01a0e2e0-0000-7000-8001-${String(n).padStart(12, '0')}`, order_key: `e${String(n).padStart(4, '0')}` });
const pagedStory = (n, parent) => entry('00', `Story ${n}`, 'story', { id: `01a0e2e0-0000-7000-8002-${String(n).padStart(12, '0')}`, parent_id: parent.id, depth: 1, order_key: `s${String(n).padStart(4, '0')}` });
const DONE = { next_cursor: null, has_more: false };
const groupPage = (groups, next) => ({ json: { data: [], groups, groups_page: next ? { next_cursor: next, has_more: true } : DONE, page: DONE, total: null } });
/** The first rows of a group, with the cursor after its last one where more follow. */
const firstOf = (key, rows, limit, parentHead) => ({
  key, head: parentHead, count: null, data: rows.slice(0, limit),
  page: rows.length > limit ? { next_cursor: `${key}:${limit}`, has_more: true } : DONE,
});
/** The leaf a continuation names its group by, beside the level. */
const groupLeafOf = (filter) => (filter?.nodes ?? []).find((node) => node.field === 'parent');

// The groups read by *Show more groups* draw their rows under their heads, not their heads alone.
test('chromium: stories grouped by their epic beyond 200 epics: the next groups come with their stories (UC-WRK-49 check 2)', async (t) => {
  const epics = Array.from({ length: 202 }, (_, n) => pagedEpic(n + 1));
  const stories = epics.map((epic, n) => pagedStory(n + 1, epic));
  const groupOf = (epic, index) => firstOf(epic.id, [stories[index]], 50, head(epic, 0, 1));
  const { page, reads, errors } = await collection(t, {
    stories: (body) => {
      if (!body.group_by) return groupPage([]);
      if (body.group_by.groups_cursor === 'groups:200') return groupPage(epics.slice(200).map((epic, n) => groupOf(epic, n + 200)));
      return groupPage(epics.slice(0, 200).map(groupOf), 'groups:200');
    },
  });
  await showLevel(page, 'Stories');
  await page.getByRole('group', { name: 'Group by', exact: true }).getByRole('radio', { name: 'Parent (Epic)' }).check();
  await page.keyboard.press('Escape');
  await page.getByRole('link', { name: 'Story 200', exact: true }).waitFor({ timeout: 10_000 });
  assert.equal(await page.getByRole('link', { name: 'Epic 201', exact: true }).count(), 0, 'the 201st epic is on the next page');

  const before = reads.length;
  await page.getByRole('button', { name: 'Show more groups - 200 shown' }).click();
  await page.getByRole('link', { name: 'Epic 202', exact: true }).waitFor({ timeout: 5_000 });
  assert.equal(reads.slice(before).find((body) => body.group_by)?.group_by.groups_cursor, 'groups:200', 'the next groups are asked from the cursor');
  const order = await page.getByRole('link').evaluateAll((links) => links.map((link) => link.textContent.trim()));
  assert.ok(order.indexOf('Story 201') > order.indexOf('Epic 201') && order.indexOf('Story 201') < order.indexOf('Epic 202'), `the story under its epic of the next page: ${order.slice(-6).join(', ')}`);
  assert.ok(order.indexOf('Story 202') > order.indexOf('Epic 202'), 'and the last one under its own');
  assert.deepEqual(errors(), []);
});

// A group with more stories than its first page offers the rest, a page at a time; the
// parents out of sight are one group no leaf can name, so it offers none.
test('chromium: a group of 260 stories shows its first page and *Show more* brings the next stories of that epic (UC-WRK-49 check 2)', async (t) => {
  const many = Array.from({ length: 260 }, (_, n) => pagedStory(n + 1, CHECKOUT));
  const hidden = Array.from({ length: 60 }, (_, n) => ({ ...pagedStory(n + 301, CHECKOUT), parent_id: HIDDEN_PARENT.parent_id }));
  const { page, reads, errors } = await collection(t, {
    stories: (body) => {
      if (body.group_by) {
        const limit = body.group_by.limit_per_group;
        return groupPage([firstOf(CHECKOUT.id, many, limit, head(CHECKOUT, 3, 260)), { ...firstOf('UNAVAILABLE', hidden, limit, null), page: hidden.length > limit ? { next_cursor: 'hidden', has_more: true } : DONE }]);
      }
      // Not yet grouped, the stories' first page; then the group continued from its cursor, 50 at a time.
      if (!body.page?.cursor) return { json: { data: many.slice(0, 200), groups: [], page: { next_cursor: 'stories:200', has_more: true }, total: null } };
      const at = Number(body.page.cursor.split(':')[1]);
      const rows = many.slice(at, at + body.page.size);
      const next = at + body.page.size < many.length ? { next_cursor: `${CHECKOUT.id}:${at + body.page.size}`, has_more: true } : DONE;
      return { json: { data: rows, groups: [], page: next, total: null } };
    },
  });
  await showLevel(page, 'Stories');
  await page.getByRole('group', { name: 'Group by', exact: true }).getByRole('radio', { name: 'Parent (Epic)' }).check();
  await page.keyboard.press('Escape');
  const asked = reads.filter((body) => body.group_by).at(-1);
  const limit = asked.group_by.limit_per_group;
  assert.equal(limit, 50, 'a group by the parent asks its first 50 rows');
  await page.getByRole('link', { name: `Story ${limit}`, exact: true }).waitFor({ timeout: 10_000 });
  assert.equal(await page.getByRole('link', { name: `Story ${limit + 1}`, exact: true }).count(), 0, 'the group draws its first page');
  const more = page.getByRole('button', { name: `Show more in Checkout redesign - ${limit} shown` });
  assert.equal(await more.count(), 1, 'the group offers the rest');
  assert.equal(await page.getByRole('button', { name: /^Show more in Not available/u }).count(), 0, 'the parents out of sight cannot be asked for by themselves');
  assert.match(await page.getByRole('heading', { level: 2 }).filter({ hasText: 'Checkout redesign' }).textContent(), /3 of 260/u, 'the head\'s progress is the server\'s, whole');

  const before = reads.length;
  await more.click();
  await page.getByRole('link', { name: `Story ${limit + 50}`, exact: true }).waitFor({ timeout: 5_000 });
  const continued = reads.slice(before).find((body) => !body.group_by);
  assert.deepEqual(groupLeafOf(continued.filter), { field: 'parent', op: 'EQ', value: CHECKOUT.id }, 'the group is asked by its parent');
  assert.deepEqual(continued.page, { cursor: `${CHECKOUT.id}:${limit}`, size: 50 }, 'from the group\'s cursor, a page of 50');
  assert.equal(continued.group_by, undefined, 'without the grouping');
  const order = await page.getByRole('link').evaluateAll((links) => links.map((link) => link.textContent.trim()));
  assert.ok(order.indexOf(`Story ${limit + 1}`) > order.indexOf(`Story ${limit}`) && order.indexOf(`Story ${limit + 1}`) < order.indexOf('Story 301'), 'the next stories stand in their epic\'s group, before Not available');
  await page.getByRole('button', { name: `Show more in Checkout redesign - ${limit + 50} shown` }).waitFor({ timeout: 5_000 });
  assert.deepEqual(errors(), []);
});
