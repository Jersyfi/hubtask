// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A parent in another place, opened (scene #s7): UC-WRK-48 checks 1, 2, 4 and 5. The field *Parent*
// is one field for the tree parent and the parent in another place; the second names its hub and
// collection and opens the parent; a parent the reader may not read is *Not available*, with no
// link and no id; a trashed parent reads as trashed, one on a hidden level with the hidden mark. An
// entry without a parent takes one from the field, among the entries on a level above its own in
// other places; one is removed from the field; a refusal names the level; an entry with a parent in
// its list is offered none (check 5). The server's halves are proven by
// `test/integration/part_of_doors_test.go`. *Change level* (UC-WRK-47 check 11), in the entry's ···
// menu, offers the other levels of the entry's shape, writes the one chosen, says a refusal by the
// levels' names, and offline is disabled with its reason; the server's half is `ChangeEntryLevel_test.go`.
// The history line of a change of level names both levels by the reader's names (UC-WRK-47 check
// 7); the server's half, the line kept with both keys, is `ChangeEntryLevel_test.go`.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, SCRUM_APP, SCRUM_LEVELS } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const APP = SCRUM_APP;
const MOBILE = { ...HUB, name: 'Mobile app' };
const PORTFOLIO = { id: '01a0e2e0-0000-7000-8000-000000004a01', type: 'HUB', parent_id: null, name: 'Portfolio', order_key: 'b0', version: 1 };
const INITIATIVES = { id: '01a0e2e0-0000-7000-8000-000000004a02', type: 'COLLECTION', parent_id: PORTFOLIO.id, name: 'Initiatives 2027', order_key: 'a0', version: 1 };
const LEVELS = [
  { ...SCRUM_LEVELS[0], key: 'initiative', name: 'Initiative', plural_name: 'Initiatives', rank: 0, children: ['epic'] },
  ...SCRUM_LEVELS.map((level, rank) => ({ ...level, rank: rank + 1 })),
];
const entry = (n, title, levelKey, extra = {}) => ({
  id: `01a0e2e0-0000-7000-8000-0000000048${n}`, type: levelKey === 'sub_task' ? 'WORK_PACKAGE' : 'TASK', level: levelKey, title,
  collection_id: APP.id, parent_id: null, depth: 0, order_key: `a${n}`, version: 1, number: Number(n), completion: { is_completed: false },
  label_ids: [], ...extra,
});
const INITIATIVE_ID = '01a0e2e0-0000-7000-8000-000000004a10';
/** The parent the second epic names, which this reader may not read: never sent to the screen. */
const UNREAD_ID = '01a0e2e0-0000-7000-8000-000000004a11';
const CHECKOUT = entry('01', 'Checkout redesign', 'epic', {
  part_of: { id: INITIATIVE_ID, available: true, title: 'Faster checkout everywhere', collection_id: INITIATIVES.id, hub_id: PORTFOLIO.id, type: 'TASK', level: 'initiative', status: null, is_completed: false, trashed: false },
});
const PAYMENT = entry('02', 'Payment service v2', 'epic', { part_of: { available: false } });
const OLD = entry('03', 'Old checkout', 'epic', {
  part_of: { id: INITIATIVE_ID, available: true, title: 'Faster checkout everywhere', collection_id: INITIATIVES.id, hub_id: PORTFOLIO.id, type: 'TASK', level: 'initiative', trashed: true },
});
const STORY = entry('11', 'Pay with a saved card', 'story', { parent_id: CHECKOUT.id, depth: 1 });
const VEILED = entry('05', 'Veiled checkout', 'epic', {
  part_of: { id: INITIATIVE_ID, available: true, title: 'Faster checkout everywhere', collection_id: INITIATIVES.id, hub_id: PORTFOLIO.id, type: 'TASK', level: 'initiative', trashed: false, hidden: true },
});
const LONE = entry('06', 'Lone epic', 'epic');
const INITIATIVE = {
  id: INITIATIVE_ID, type: 'TASK', level: 'initiative', title: 'Faster checkout everywhere', collection_id: INITIATIVES.id, parent_id: null, depth: 0,
  order_key: 'a0', version: 1, number: 1, completion: { is_completed: false }, label_ids: [],
};
/** An initiative in the epic's own collection: search finds it, the picker never offers it. */
const NEARBY = { ...INITIATIVE, id: '01a0e2e0-0000-7000-8000-000000004a12', title: 'Faster checkout nearby', collection_id: APP.id };
/** The initiative, opened: its one part in another place counted for this reader. */
const OPENED_INITIATIVE = { ...INITIATIVE, progress: { done: 0, total: 1 } };
/** An epic with its stories: the server counts two of three done for this reader. */
const COUNTED = entry('07', 'Counted epic', 'epic', { progress: { done: 2, total: 3 } });
const STORIES = [
  entry('21', 'Card picker sheet', 'story', { parent_id: COUNTED.id, depth: 1, completion: { is_completed: true } }),
  entry('22', 'Ask for the security code again', 'story', { parent_id: COUNTED.id, depth: 1, completion: { is_completed: true } }),
  entry('23', 'Store the card token safely', 'story', { parent_id: COUNTED.id, depth: 1 }),
];
/** The initiative's part, as listEntryParts answers it: in the mobile hub, with its own progress. */
const PART = { ...CHECKOUT, progress: { done: 5, total: 8 } };
/** The epic's history: it was a story until a planner changed its level. */
const LEVEL_STEP = {
  id: '01a0e2e0-0000-7000-8000-000000004a20', code: 'activity.item_level_changed', actor: { kind: 'USER', id: '01a0e2e0-0000-7000-8000-000000000001' },
  occurred_at: '2026-11-20T09:00:00Z', change_set: { level: { from: 'story', to: 'epic' } },
};
/** A sub-task: the one level of its shape on the ladder, so it has no other level to change to. */
const SUBTASK = entry('31', 'Check the card number', 'sub_task', { parent_id: STORY.id, depth: 2 });
const ENTRIES = [CHECKOUT, PAYMENT, OLD, STORY, VEILED, LONE, OPENED_INITIATIVE, COUNTED, SUBTASK];

/**
 * The portfolio's ladder offers its own type on the level: the type's violet and rocket are the
 * level's look there, which no type standing on the level and no ladder of the epic's place says.
 */
const INITIATIVE_TYPE = {
  key: 'initiative', level: 'TASK', level_key: null, system: false, name: 'Initiative', icon: 'rocket', color_token: 'violet', position: 1,
  completable: true, workflow: false, record: false, schedulable: true, estimable: false, allowed_children: [], archived: false, version: 1, hub_id: null,
};
const OFFERING = {
  ...INITIATIVES,
  structure: { preset: null, settings: { ladder: [{ key: 'initiative', shape: 'TASK', name: 'Initiative', plural_name: 'Initiatives', children: [], standalone: true, nests: 0, board: false, entry_types: ['initiative'] }] } },
};

async function opened(t, entryId, { onLevel, onPartOf, width, height, app = APP, offering = false } = {}) {
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS'],
    ...(width ? { width } : {}),
    ...(height ? { height, isMobile: true } : {}),
    answer: (method, path, query, body) => {
      const moved = /^\/items\/([^/]+)\/level$/.exec(path);
      if (moved && method === 'PUT' && onLevel) return onLevel(ENTRIES.find((each) => each.id === moved[1]), body);
      const parted = /^\/items\/([^/]+)\/part-of$/.exec(path);
      if (parted && onPartOf) return onPartOf(method, ENTRIES.find((each) => each.id === parted[1]), body);
      if (path === '/items:query' && method === 'POST' && body?.scope?.item_id === COUNTED.id) {
        return { json: { data: STORIES, groups: [], page: { next_cursor: null, has_more: false }, total: STORIES.length } };
      }
      if (path === `/items/${CHECKOUT.id}/activity` && method === 'GET') return { json: { data: [LEVEL_STEP], page: { next_cursor: null, has_more: false } } };
      if (path === `/items/${INITIATIVE_ID}/parts` && method === 'GET') return { json: { data: [PART], page: { next_cursor: null, has_more: false } } };
      if (path === '/search' && method === 'POST') return { json: { data: [INITIATIVE, NEARBY], page: { next_cursor: null, has_more: false } } };
      if (method !== 'GET') return undefined;
      if (path === '/levels') return { json: { data: LEVELS, release_waiting: false } };
      if (path === `/containers/${APP.id}`) return { json: app };
      if (path === '/containers' && query.get('parent_id') === APP.parent_id) return { json: { data: [app], items: [], page: { next_cursor: null, has_more: false } } };
      if (path === `/containers/${MOBILE.id}`) return { json: MOBILE };
      if (path === `/containers/${PORTFOLIO.id}`) return { json: PORTFOLIO };
      if (path === `/containers/${INITIATIVES.id}`) return { json: offering ? OFFERING : INITIATIVES };
      if (path === '/entry-types' && offering) return { json: { data: [INITIATIVE_TYPE] } };
      const one = /^\/items\/([^/:]+)$/.exec(path);
      const found = one ? ENTRIES.find((each) => each.id === one[1]) : undefined;
      if (found) return { json: found.id === COUNTED.id && query.get('expand')?.split(',').includes('estimate') ? { ...found, estimate: { unit: 'POINTS', value: 5, size: null } } : found };
      return undefined;
    },
  });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}/items/${entryId}`);
  await walk.page.getByRole('heading', { name: ENTRIES.find((each) => each.id === entryId).title }).first().waitFor({ timeout: 10_000 });
  return walk;
}
/** The field's row: it has no role of its own, so it is found by its attribute. */
const parentRow = (page) => page.locator('[data-detail="parent"]');
/** The field, asserted drawn: a walk fails on what the person would not see, not on a timeout. */
async function drawnRow(page) {
  const row = parentRow(page);
  await row.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await row.count(), 1, 'the entry shows the field Parent');
  return row;
}

test('chromium: a story names its epic in the field Parent, which opens it (UC-WRK-48 check 1, scene #s7)', async (t) => {
  const { page, errors } = await opened(t, STORY.id);
  const row = await drawnRow(page);
  assert.match(await row.textContent(), /^Parent/, 'the field is named Parent');
  const link = row.getByRole('link', { name: 'Checkout redesign' });
  assert.equal(await link.getAttribute('href'), `/items/${CHECKOUT.id}`, 'the tree parent opens');
  assert.doesNotMatch(await row.textContent(), /›/, 'a tree parent names no other place');
  assert.deepEqual(errors(), []);
});

// The parent's chip wears the look its own place gives its level, never a colour picked from the
// level's key, which no other surface draws it in.
test('chromium: an epic\'s parent in the portfolio wears the colour its own ladder gives the initiative (scene #s7)', async (t) => {
  const { page, errors } = await opened(t, CHECKOUT.id, { offering: true });
  const row = await drawnRow(page);
  const tile = row.locator('.parent-chip .tile').first();
  await page.waitForFunction((element) => element.getAttribute('data-token') === 'violet', await tile.elementHandle(), { timeout: 5_000 }).catch(() => {});
  assert.equal(await tile.getAttribute('data-token'), 'violet', 'the parent chip wears a colour picked from the level\'s key');
  assert.deepEqual(errors(), []);
});

test('chromium: an epic names its initiative in another place with its hub and collection (UC-WRK-48 check 1, scene #s7)', async (t) => {
  const { page, errors } = await opened(t, CHECKOUT.id);
  const row = await drawnRow(page);
  const link = row.getByRole('link', { name: /Faster checkout everywhere/ });
  assert.equal(await link.getAttribute('href'), `/items/${INITIATIVE_ID}`, 'the parent in another place opens');
  await row.getByText('Portfolio › Initiatives 2027').waitFor({ timeout: 5_000 });
  assert.deepEqual(errors(), []);
});

test('chromium: at 1440 the rail shows a parent in another place whole (UC-WRK-48 check 1, scene #s7)', async (t) => {
  const { page } = await opened(t, CHECKOUT.id, { width: 1440 });
  const row = await drawnRow(page);
  const title = row.getByText('Faster checkout everywhere', { exact: true });
  await title.waitFor({ timeout: 5_000 }).catch(() => {});
  const cut = await title.evaluate((each) => each.scrollWidth > each.clientWidth);
  assert.equal(cut, false, 'the title loses no letter');
  const place = row.getByText('Portfolio › Initiatives 2027', { exact: true });
  assert.equal(await place.evaluate((each) => each.scrollWidth > each.clientWidth), false, 'nor does its place');
});

test('chromium: an entry\'s head shows its level\'s symbol before the title, not the badge of its shape (scene #s7)', async (t) => {
  const { page } = await opened(t, CHECKOUT.id);
  const title = page.getByRole('heading', { name: CHECKOUT.title, level: 1 });
  // The symbol has no role: the level is said by the field Level, so the mark is found by its attribute.
  await title.locator('[data-title-mark]').waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await title.locator('[data-title-mark]').count(), 1, 'the level\'s symbol stands before the title');
  assert.equal(await page.locator('[data-tour="entry"]').getByText('Task', { exact: true }).count(), 0, 'the head draws no badge of the shape');
});

test('chromium: a parent the reader may not read is Not available, with no link and no id (UC-WRK-48 check 2, P-05)', async (t) => {
  const { page, errors } = await opened(t, PAYMENT.id);
  const row = await drawnRow(page);
  assert.equal((await row.textContent()).replace(/\s+/g, ' ').trim(), 'Parent Not available', 'nothing but the two words');
  assert.equal(await row.getByRole('link').count(), 0, 'no link');
  assert.doesNotMatch(await page.content(), new RegExp(UNREAD_ID), 'no id of the parent anywhere');
  assert.deepEqual(errors(), []);
});

test('chromium: a trashed parent in another place reads as trashed (UC-WRK-48 check 4)', async (t) => {
  const { page, errors } = await opened(t, OLD.id);
  const row = await drawnRow(page);
  await row.getByRole('link', { name: /Faster checkout everywhere/ }).waitFor({ timeout: 5_000 });
  assert.match(await row.textContent(), /in the trash/, 'said in words');
  assert.deepEqual(errors(), []);
});

test('chromium: a parent in another place on a hidden level reads with the hidden mark (UC-WRK-48 check 4)', async (t) => {
  const { page, errors } = await opened(t, VEILED.id);
  const row = await drawnRow(page);
  await row.getByRole('link', { name: /Faster checkout everywhere/ }).waitFor({ timeout: 5_000 });
  assert.match(await row.textContent(), /hidden here/, 'said in words');
  assert.doesNotMatch(await row.textContent(), /in the trash/, 'and nothing else');
  assert.deepEqual(errors(), []);
});

/** The level's row, asserted drawn. */
async function levelRow(page) {
  const row = page.locator('[data-detail="level"]');
  await row.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await row.count(), 1, 'the entry shows its level');
  return row;
}

/** The entry's ··· menu, opened from its head. */
async function entryMenuOf(page, title) {
  await page.getByRole('button', { name: `Actions for ${title}`, exact: true }).first().click();
  const menu = page.getByRole('menu', { name: `Actions for ${title}` });
  await menu.waitFor({ timeout: 5_000 });
  return menu;
}

// *Change level* is an item of the entry's ··· menu, one for each other level of its shape, and no
// button beside the level in *Details*, where it read as a field of its own.
test('chromium: Change level offers the other levels of its shape in the entry\'s menu and writes the one chosen (UC-WRK-47 check 11, scene #s7)', async (t) => {
  const story = { ...STORY };
  ENTRIES[3] = story;
  t.after(() => { ENTRIES[3] = STORY; });
  const { page, written, errors } = await opened(t, STORY.id, {
    onLevel: (entry, body) => {
      Object.assign(entry, { level: body.level, version: entry.version + 1 });
      return { json: entry };
    },
  });
  const row = await levelRow(page);
  assert.match(await row.textContent(), /^Level\s*Story/, 'the level by its name');
  assert.equal(await row.getByRole('button').count(), 0, 'no button beside the level');
  const menu = await entryMenuOf(page, STORY.title);
  const offered = (await menu.getByRole('menuitem').allTextContents()).map((each) => each.trim()).filter((each) => each.startsWith('Change level'));
  assert.deepEqual(offered, ['Change level to Epic'], 'the other level of its shape on the ladder, no Sub-task');
  await menu.getByRole('menuitem', { name: 'Change level to Epic' }).click();
  await page.waitForFunction(() => document.querySelector('[data-detail="level"]')?.textContent?.includes('Epic'), null, { timeout: 5_000 }).catch(() => {});
  assert.deepEqual(written.filter((each) => each.path.endsWith('/level')), [{ method: 'PUT', path: `/items/${STORY.id}/level`, body: { level: 'epic' } }], 'the write names the level by its key');
  assert.match(await row.textContent(), /Epic/, 'the screen shows the new level');
  assert.deepEqual(errors(), []);
});

test('chromium: an entry whose shape has one level here offers no Change level', async (t) => {
  const { page, errors } = await opened(t, SUBTASK.id);
  const menu = await entryMenuOf(page, SUBTASK.title);
  assert.equal(await menu.getByRole('menuitem', { name: /^Change level/ }).count(), 0, 'a sub-task has no other level of its shape');
  assert.deepEqual(errors(), []);
});

test('chromium: a level change refused names the levels, not their keys (UC-WRK-47 check 11)', async (t) => {
  const { page } = await opened(t, STORY.id, {
    onLevel: () => ({ status: 422, contentType: 'application/problem+json', json: { status: 422, code: 'validation_failed', detail_code: 'items.level_refuses_children', params: { level: 'epic', child_level: 'sub_task' } } }),
  });
  await levelRow(page);
  const menu = await entryMenuOf(page, STORY.title);
  await menu.getByRole('menuitem', { name: 'Change level to Epic' }).click();
  // Said where the menu's other refused acts say theirs, not under the Level row away from the menu.
  const said = page.getByText(/^Epic does not allow Sub-task below it/).filter({ visible: true });
  await said.first().waitFor({ timeout: 5_000 }).catch(() => {});
  assert.ok(await said.count() > 0, 'the refusal is not said in the levels\' names');
  assert.equal(await page.locator('[data-detail="level"]').getByText(/below it/).count(), 0, 'the refusal stands under the Level row, away from the menu');
});

test('chromium: offline Change level is disabled and says why; nothing is sent (UC-WRK-47 check 11, scene #s7)', async (t) => {
  const { page, written } = await opened(t, STORY.id, { onLevel: () => ({ json: STORY }) });
  await levelRow(page);
  await page.context().setOffline(true);
  await page.waitForFunction(() => document.querySelector('[data-detail="level"]') !== null, null, { timeout: 5_000 });
  const menu = await entryMenuOf(page, STORY.title);
  const item = menu.getByRole('menuitem', { name: 'Change level to Epic' });
  await page.waitForFunction(() => [...document.querySelectorAll('[role="menuitem"]')].find((each) => each.textContent?.includes('Change level to Epic'))?.getAttribute('aria-disabled') === 'true', null, { timeout: 10_000 }).catch(() => {});
  assert.equal(await item.getAttribute('aria-disabled'), 'true');
  const described = await item.evaluate((each) => (each.getAttribute('aria-describedby') ?? '').split(' ').map((id) => document.getElementById(id)?.textContent?.trim()).join(' '));
  assert.match(described, /Changing a level needs a connection\. Nothing changed — try again once you are back online\./, 'the item is described by the reason');
  await item.click({ force: true });
  assert.deepEqual(written.filter((each) => each.path.endsWith('/level')), []);
  await page.context().setOffline(false);
});

/** The field Parent's editor of an entry without a parent, opened from *More fields*. */
async function openedPicker(page) {
  await page.getByRole('button', { name: /^Unfold More fields, \d+$/ }).click();
  const row = page.locator('[data-more-fields] [data-detail="parent"]');
  await row.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await row.count(), 1, 'an entry without a parent offers the field Parent');
  await row.click();
  return page.getByRole('dialog');
}

test('chromium: an epic without a parent takes an initiative in another place from the field (UC-WRK-48 check 1, scene #s7)', async (t) => {
  const lone = { ...LONE };
  ENTRIES[5] = lone;
  t.after(() => { ENTRIES[5] = LONE; });
  const { page, written, errors } = await opened(t, LONE.id, {
    onPartOf: (method, entry, body) => {
      Object.assign(entry, { version: entry.version + 1, part_of: { id: body.parent_id, available: true, title: INITIATIVE.title, collection_id: INITIATIVES.id, hub_id: PORTFOLIO.id, type: 'TASK', level: 'initiative', trashed: false, hidden: false } });
      return { json: entry };
    },
  });
  const dialog = await openedPicker(page);
  await dialog.getByRole('button', { name: 'Choose Faster checkout everywhere' }).waitFor({ timeout: 5_000 }).catch(() => {});
  const asked = written.filter((each) => each.path === '/search');
  assert.deepEqual(asked.at(-1)?.body?.filter, { op: 'IN', field: 'level', value: ['initiative'] }, 'only the levels above the epic are asked for');
  assert.deepEqual(await dialog.getByRole('button', { name: /^Choose / }).evaluateAll((each) => each.map((hit) => hit.getAttribute('aria-label'))), ['Choose Faster checkout everywhere'], 'nothing in its own collection is offered');
  await dialog.getByRole('button', { name: 'Choose Faster checkout everywhere' }).press('Enter');
  await page.locator('[data-details]:not([data-more-fields]) [data-detail="parent"]').getByText('Portfolio › Initiatives 2027').waitFor({ timeout: 5_000 }).catch(() => {});
  assert.deepEqual(written.filter((each) => each.path.endsWith('/part-of')), [{ method: 'PUT', path: `/items/${LONE.id}/part-of`, body: { parent_id: INITIATIVE_ID } }], 'the write names the parent');
  assert.match(await page.locator('[data-detail="parent"]').first().textContent(), /Faster checkout everywhere/, 'the screen shows the new parent');
  assert.deepEqual(errors(), []);
});

test('chromium: the parent picker names each candidate\'s hub and collection (UC-WRK-48 check 1, scene #s7)', async (t) => {
  const { page } = await opened(t, LONE.id);
  const dialog = await openedPicker(page);
  const choice = dialog.getByRole('button', { name: 'Choose Faster checkout everywhere' });
  await choice.getByText('Portfolio › Initiatives 2027').waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await choice.getByText('Portfolio › Initiatives 2027').count(), 1, 'the candidate names its place');
  const described = await choice.evaluate((each) => (each.getAttribute('aria-describedby') ?? '').split(' ').map((id) => document.getElementById(id)?.textContent?.trim()).join(' '));
  assert.equal(described, 'Portfolio › Initiatives 2027', 'and is described by it');
});

test('chromium: a refused parent says which level it has to rank above, by its name (UC-WRK-48 check 1)', async (t) => {
  const { page } = await opened(t, LONE.id, {
    onPartOf: () => ({ status: 422, contentType: 'application/problem+json', json: { status: 422, code: 'validation_failed', detail_code: 'links.part_of_level', params: { level: 'epic' } } }),
  });
  const dialog = await openedPicker(page);
  await dialog.getByRole('button', { name: 'Choose Faster checkout everywhere' }).click();
  const alert = page.getByRole('alert').filter({ hasText: 'rank above' });
  await alert.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal((await alert.textContent().catch(() => '')).trim(), 'A parent in another place has to rank above Epic.', 'the refusal in the level\'s name');
});

test('chromium: a parent in another place is removed from the field (UC-WRK-48 check 1, scene #s7)', async (t) => {
  const checkout = { ...CHECKOUT };
  ENTRIES[0] = checkout;
  t.after(() => { ENTRIES[0] = CHECKOUT; });
  const { page, written, errors } = await opened(t, CHECKOUT.id, {
    onPartOf: (method, entry) => {
      Object.assign(entry, { version: entry.version + 1, part_of: null });
      return { json: entry };
    },
  });
  await drawnRow(page);
  const pencil = page.getByRole('button', { name: 'Change the parent of “Checkout redesign”' });
  await pencil.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await pencil.count(), 1, 'a writer may change the parent from the field');
  await pencil.click();
  await page.getByRole('dialog').getByRole('button', { name: 'Remove parent' }).click();
  await page.waitForFunction(() => !document.querySelector('[data-details]:not([data-more-fields]) [data-detail="parent"]'), null, { timeout: 5_000 }).catch(() => {});
  assert.deepEqual(written.filter((each) => each.path.endsWith('/part-of')), [{ method: 'DELETE', path: `/items/${CHECKOUT.id}/part-of`, body: null }], 'the parent is cleared');
  assert.equal(await page.locator('[data-details]:not([data-more-fields]) [data-detail="parent"]').count(), 0, 'the field no longer names it');
  // WCAG 2.4.3: the field went to *More fields*, folded, so focus goes to its head, not the body.
  const focused = await page.evaluate(() => document.activeElement?.getAttribute('aria-label') ?? document.activeElement?.tagName);
  assert.match(focused ?? '', /^Unfold More fields, \d+$/, `focus stays at the field, on ${focused}`);
  assert.deepEqual(errors(), []);
});

test('chromium: an entry with a parent in its list is offered no parent in another place (UC-WRK-48 check 5, P-05)', async (t) => {
  const { page } = await opened(t, STORY.id);
  await drawnRow(page);
  assert.equal(await page.getByRole('button', { name: /^Change the parent of/ }).count(), 0, 'no editor beside a tree parent');
  assert.equal(await page.locator('[data-more-fields] [data-detail="parent"]').count(), 0, 'and none among the empty fields');
});

test('chromium: offline the field Parent says why and offers nothing; nothing is sent (UC-WRK-48 check 1)', async (t) => {
  const { page, written } = await opened(t, LONE.id, { onPartOf: () => ({ json: LONE }) });
  await page.context().setOffline(true);
  const dialog = await openedPicker(page);
  const why = dialog.getByText('Changing a parent needs a connection.', { exact: false });
  await why.waitFor({ timeout: 10_000 }).catch(() => {});
  assert.equal((await why.textContent().catch(() => '')).trim(), 'Changing a parent needs a connection. Nothing changed — try again once you are back online.', 'the reason as text');
  assert.equal(await dialog.getByRole('textbox').count(), 0, 'no search offered');
  assert.deepEqual(written.filter((each) => each.path.endsWith('/part-of')), []);
  await page.context().setOffline(false);
});

// A place's own name for a level carries its own plural, and the section reads it.
test('chromium: an epic\'s children stand under the plural the place gave its own name for their level (UC-WRK-47 check 5, scene #s7)', async (t) => {
  const ladder = APP.structure.settings.ladder.map((rung) => (rung.key === 'story' ? { ...rung, name: 'Kundenwunsch', plural_name: 'Kundenwünsche' } : rung));
  const app = { ...APP, structure: { ...APP.structure, settings: { ...APP.structure.settings, ladder } } };
  const { page, errors } = await opened(t, COUNTED.id, { app });
  const section = page.locator('#entry-parts');
  await section.getByRole('heading', { name: 'Kundenwünsche' }).waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await section.getByRole('heading', { name: 'Kundenwünsche' }).count(), 1, 'headed by the place\'s plural, not its name');
  const mark = page.getByRole('navigation', { name: /^Sections of / }).getByRole('link', { name: /^Kundenwünsche/ });
  assert.match((await mark.textContent()).replace(/\s+/g, ' ').trim(), /^Kundenwünsche\s*2 of 3$/, 'the jump mark says the same');
  assert.deepEqual(errors(), []);
});

test('chromium: at 390 the entry shows its parent, its level, its points and its children without a press (UC-WRK-49 check 4, scene #s7)', async (t) => {
  const { page, errors } = await opened(t, COUNTED.id, { width: 390, height: 844 });
  const level = page.locator('[data-detail="level"]').filter({ visible: true });
  await level.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await level.count(), 1, 'the level stands in view, not behind All properties');
  const points = page.locator('[data-detail="estimate"]').filter({ visible: true });
  assert.match(await points.textContent(), /Points\s*5/, 'the points the read answered');
  const section = page.locator('#entry-parts');
  assert.equal(await section.isVisible(), true, 'the children stand under the properties, not behind a mark');
  await section.getByRole('link', { name: 'Store the card token safely' }).waitFor({ timeout: 5_000 });
  assert.equal(await section.getByRole('progressbar', { name: '2 of 3' }).count(), 1, 'with their count');
  assert.equal(await page.getByRole('navigation', { name: /^Sections of / }).getByRole('link', { name: /^Stories/ }).count(), 0, 'no mark for them');
  // #s7: each child one line - its check at the row's start, its title beside it, nothing under it.
  const row = section.locator('.task-row').filter({ has: page.getByRole('link', { name: 'Store the card token safely' }) });
  const [check, title, box] = await Promise.all([row.getByRole('checkbox').boundingBox(), row.getByRole('link', { name: 'Store the card token safely' }).boundingBox(), row.boundingBox()]);
  const opener = await row.getByRole('button', { name: /^Expand|^Collapse/ }).count();
  assert.ok(check.x - box.x < (opener > 0 ? 64 : 24), `no empty place before the check: ${check.x - box.x}`);
  assert.ok(Math.abs((check.y + check.height / 2) - (title.y + title.height / 2)) < 4, 'the title beside the check');
  assert.ok(box.height < 56, `one line: ${box.height}`);
  assert.equal(await row.locator('[data-field="type"]').count(), 0, 'its tile names the level, no type word');
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= 390), 'nothing scrolls sideways');
  assert.deepEqual(errors(), []);
});

test('chromium: at 390 a story names its epic in view (UC-WRK-48 check 1, scene #s7)', async (t) => {
  const { page, errors } = await opened(t, STORY.id, { width: 390, height: 844 });
  const row = page.locator('[data-detail="parent"]').filter({ visible: true });
  await row.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await row.count(), 1, 'Parent stands in view');
  assert.equal(await row.getByRole('link', { name: 'Checkout redesign' }).count(), 1, 'naming the epic');
  assert.deepEqual(errors(), []);
});

test('chromium: an epic\'s stories stand under their level\'s name with a bar and the count (UC-WRK-48 check 3, scene #s7)', async (t) => {
  const { page, errors } = await opened(t, COUNTED.id);
  const section = page.locator('#entry-parts');
  await section.getByRole('heading', { name: 'Stories' }).waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await section.getByRole('heading', { name: 'Stories' }).count(), 1, 'headed by the child level\'s plural');
  assert.equal(await section.getByRole('progressbar', { name: '2 of 3' }).count(), 1, 'the bar, named by the count');
  assert.match(await section.locator('header').first().textContent(), /Stories\s*2 of 3/, 'the count in words');
  const mark = page.getByRole('navigation', { name: /^Sections of / }).getByRole('link', { name: /^Stories/ });
  assert.match((await mark.textContent()).replace(/\s+/g, ' ').trim(), /^Stories\s*2 of 3$/, 'the jump mark names and counts as the heading does');
  await section.getByRole('link', { name: 'Store the card token safely' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(errors(), []);
});

test('chromium: an initiative lists its parts in other places with their place and progress (UC-WRK-48 check 3, scene #s7)', async (t) => {
  const { page, errors } = await opened(t, INITIATIVE_ID);
  const section = page.locator('#entry-parts-elsewhere');
  await section.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await section.getByRole('heading', { name: 'Parts in other places' }).count(), 1, 'the parts are a section of their own');
  const link = section.getByRole('link', { name: 'Checkout redesign' });
  assert.equal(await link.getAttribute('href'), `/items/${CHECKOUT.id}`, 'a part opens');
  // The shared fixture's navigation names the hub of the epic's collection.
  await section.getByText(`${HUB.name} › App development`).waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await section.getByText(`${HUB.name} › App development`).count(), 1, 'the part names its hub and collection');
  assert.equal(await section.getByRole('progressbar', { name: '5 of 8' }).count(), 1, 'its own progress for this reader');
  assert.equal(await section.getByRole('progressbar', { name: '0 of 1' }).count(), 1, 'the initiative counted over its parts alone');
  assert.deepEqual(errors(), []);
});

test('chromium: an entry without parts draws no section for them (UC-WRK-48 check 3)', async (t) => {
  const { page } = await opened(t, COUNTED.id);
  await page.locator('#entry-parts').waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('#entry-parts-elsewhere').count(), 0, 'nothing drawn without a part');
});

// Scene #s8: the portfolio's collection holds initiatives alone, so its list draws each one's
// progress from its parts and the hubs they stand in (UC-WRK-48 check 3). The server's half is
// `TestAListNamesTheHubsAnEntrysPartsStandIn` in `test/integration/part_of_doors_test.go`.
const PORTFOLIO_LIST = {
  ...INITIATIVES,
  structure: { ...APP.structure, settings: { ...APP.structure.settings, ladder: [{ key: 'initiative', shape: 'TASK', name: null, standalone: true, nests: 0, board: false }] } },
};
const PLATFORM_ID = '01a0e2e0-0000-7000-8000-000000004a20';
const ROW = {
  ...INITIATIVE, progress: { done: 0, total: 3 },
  parts_in: { hubs: [{ id: MOBILE.id, name: 'Mobile app', icon: null, color_token: null }, { id: PLATFORM_ID, name: 'Platform', icon: null, color_token: null }], others: 1 },
};
const QUIET = { ...INITIATIVE, id: '01a0e2e0-0000-7000-8000-000000004a21', title: 'Readable for everyone', order_key: 'a1', progress: { done: 0, total: 0 } };

/**
 * #s8's collection opened. `onList` answers the list instead of `rows`; `before` runs before the
 * page opens; `from` opens another address first and leaves the walk to go on from there.
 */
async function portfolio(t, rows, { onList, onQuery, before, from, levels = LEVELS, views = [] } = {}) {
  const asked = [];
  const walk = await productWalk(await sharedChromium(t), {
    modules: ['WORKFLOWS'],
    answer: (method, path, query, body) => {
      if (onQuery && method === 'POST' && path === '/items:query' && body?.scope?.container_id === INITIATIVES.id) return onQuery(body);
      if (method !== 'GET') return undefined;
      if (path === '/items' && query.get('collection_id') === INITIATIVES.id) {
        asked.push(query.get('expand') ?? '');
        return onList ? onList() : { json: { data: rows, page: { next_cursor: null, has_more: false } } };
      }
      if (path === `/items/${INITIATIVE_ID}`) return { json: OPENED_INITIATIVE };
      if (path === `/items/${INITIATIVE_ID}/parts`) return { json: { data: [PART], page: { next_cursor: null, has_more: false } } };
      if (path === '/levels') return { json: { data: levels, release_waiting: false } };
      if (path === '/views') return { json: views };
      if (path === `/containers/${INITIATIVES.id}`) return { json: PORTFOLIO_LIST };
      // The portfolio is one of the reader's hubs, so its level is read with the others, as the frame reads them.
      if (path === '/containers' && query.get('type') === 'HUB') return { json: { data: [HUB, PORTFOLIO], page: { next_cursor: null, has_more: false } } };
      if (path === '/containers' && query.get('parent_id') === PORTFOLIO.id) return { json: { data: [PORTFOLIO_LIST], page: { next_cursor: null, has_more: false } } };
      if (path === `/containers/${PORTFOLIO.id}`) return { json: PORTFOLIO };
      if (path === `/containers/${APP.id}`) return { json: APP };
      if (path === `/containers/${MOBILE.id}`) return { json: MOBILE };
      return undefined;
    },
  });
  t.after(walk.close);
  if (before) await before(walk);
  await walk.page.goto(`${served.origin}${from ?? `/collections/${INITIATIVES.id}`}`);
  if (!from) await walk.page.getByRole('heading', { name: INITIATIVES.name }).first().waitFor({ timeout: 10_000 });
  return { ...walk, asked };
}

test('chromium: a list of initiatives shows each one\'s progress from its parts and the hubs they stand in (UC-WRK-48 check 3, scene #s8)', async (t) => {
  const { page, errors, asked } = await portfolio(t, [ROW, QUIET]);
  const main = page.getByRole('main');
  await main.getByText('Progress, from its parts').waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await main.getByText('Progress, from its parts').count(), 1, 'the list is #s8\'s, headed by progress from its parts');
  assert.equal(await main.getByText('Parts in', { exact: true }).count(), 1, 'a column names the hubs of the parts');
  assert.ok(asked.some((expand) => expand.split(',').includes('parts_in') && expand.split(',').includes('progress')), `the list asks progress and parts_in, asked ${JSON.stringify(asked)}`);
  const link = main.getByRole('link', { name: 'Faster checkout everywhere' });
  assert.equal(await link.getAttribute('href'), `/items/${INITIATIVE_ID}`, 'an initiative opens');
  assert.equal(await main.getByRole('progressbar', { name: '0 of 3' }).count(), 1, 'its progress for this reader');
  const row = main.getByRole('listitem').filter({ has: page.getByRole('link', { name: 'Faster checkout everywhere' }) });
  assert.match(await row.textContent(), /Mobile app.*Platform/, 'the hubs it may open are named');
  assert.equal(await row.getByText('and 1 hub you cannot open').count(), 1, 'a hub it may not open is counted, not named');
  assert.deepEqual(errors(), []);
});

test('chromium: the portfolio\'s saved view of its one level, whose parts stand elsewhere, is #s8\'s list with progress (UC-WRK-48 check 3, scene #s8)', async (t) => {
  // As the portfolio template ships it: the initiatives name no children; the teams' epics below
  // them are parts in other places, and the level is the top of the rank.
  const levels = LEVELS.map((level) => (level.key === 'initiative' ? { ...level, children: [] } : level));
  const view = {
    id: '01a0e2e0-0000-7000-8000-000000004a91', key: 'initiatives_progress', scope_type: 'HUB', scope_id: PORTFOLIO.id, owner_id: ACCOUNT.id,
    name: 'Initiatives with progress', layout: 'LIST_EXPANDED', query: { scope_container_id: PORTFOLIO.id, filter: { field: 'level', op: 'EQ', value: 'initiative' } },
    grouping: {}, visible_fields: [], sharing: 'SCOPE', queue: false, queue_position: null, version: 1,
  };
  const { page, errors, asked } = await portfolio(t, [ROW, QUIET], { levels, views: [view], from: `/collections/${INITIATIVES.id}?view=${view.id}` });
  const main = page.getByRole('main');
  await main.getByText('Progress, from its parts').waitFor({ timeout: 10_000 }).catch(() => {});
  assert.equal(await main.getByText('Progress, from its parts').count(), 1, 'the view naming the one level is #s8\'s list');
  assert.ok(asked.some((expand) => expand.split(',').includes('parts_in')), 'the list asks the parts\' places');
  assert.equal(await main.getByRole('progressbar', { name: '0 of 3' }).count(), 1, 'its progress for this reader');
  // One tab per name: the place's own list keeps its name beside the saved view of the same level.
  assert.equal(await main.getByRole('link', { name: 'Initiatives with progress' }).count(), 1, 'two tabs carry the view\'s name');
  assert.deepEqual(errors(), []);
});

test('chromium: an initiative unfolds into its parts with their place, by keyboard (UC-WRK-48 check 3, scene #s8)', async (t) => {
  const { page, errors } = await portfolio(t, [ROW, QUIET]);
  const main = page.getByRole('main');
  const twist = main.getByRole('button', { name: 'Show what is inside Faster checkout everywhere' });
  await twist.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await twist.count(), 1, 'an initiative with parts unfolds');
  assert.equal(await main.getByRole('button', { name: 'Show what is inside Readable for everyone' }).count(), 0, 'one without parts offers nothing to unfold');
  await twist.focus();
  await page.keyboard.press('Enter');
  const part = main.getByRole('link', { name: 'Checkout redesign' });
  await part.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await part.getAttribute('href'), `/items/${CHECKOUT.id}`, 'the part stands under it and opens');
  // The place is the navigation's name for the part's collection, which the shared fixture holds.
  const place = main.getByRole('listitem').filter({ has: page.getByRole('link', { name: 'Checkout redesign' }) }).getByText(`${HUB.name} › `);
  await place.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await place.count(), 1, 'the part names its place');
  assert.equal(await main.getByRole('button', { name: 'Hide what is inside Faster checkout everywhere' }).getAttribute('aria-expanded'), 'true');
  assert.deepEqual(errors(), []);
});

test('chromium: the roadmap by initiative draws each initiative\'s parts below its bar with their hub, and one without dates spans its parts (UC-WRK-48 check 3, scene #s8)', async (t) => {
  const levels = LEVELS.map((level) => (level.key === 'initiative' ? { ...level, children: [] } : level));
  const view = {
    id: '01a0e2e0-0000-7000-8000-000000004a92', key: 'initiatives_roadmap', scope_type: 'HUB', scope_id: PORTFOLIO.id, owner_id: ACCOUNT.id,
    name: 'Roadmap by initiative', layout: 'TIMELINE', query: { scope_container_id: PORTFOLIO.id, filter: { field: 'level', op: 'EQ', value: 'initiative' } },
    grouping: {}, visible_fields: [], sharing: 'SCOPE', queue: false, queue_position: null, version: 1,
  };
  const dated = { ...INITIATIVE, start_at: '2027-01-04T08:00:00Z', due_at: '2027-06-25T17:00:00Z' };
  const undatedOne = { ...QUIET, start_at: null, due_at: null };
  const quietPart = { ...entry('08', 'Contrast everywhere', 'epic'), start_at: '2027-03-01T08:00:00Z', due_at: '2027-05-28T17:00:00Z' };
  const datedPart = { ...PART, start_at: '2027-01-04T08:00:00Z', due_at: '2027-03-26T17:00:00Z' };
  const partsAsked = [];
  const { page, errors } = await portfolio(t, [], {
    levels, views: [view], from: `/collections/${INITIATIVES.id}/timeline?view=${view.id}`,
    onQuery: () => ({ json: { data: [dated, undatedOne], page: { next_cursor: null, has_more: false } } }),
    before: ({ context }) => context.route(/\/api\/v1\/items\/[^/]+\/parts$/, (route) => {
      const id = new URL(route.request().url()).pathname.split('/').at(-2);
      partsAsked.push(id);
      const data = id === INITIATIVE_ID ? [datedPart, { ...LONE, start_at: null, due_at: null }] : id === QUIET.id ? [quietPart] : [];
      return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data, page: { next_cursor: null, has_more: false } }) });
    }),
  });
  const chart = page.locator('[data-plan-view="schedule"]');
  const partRow = chart.locator(`[data-row="${CHECKOUT.id}"]`);
  await partRow.waitFor({ timeout: 10_000 }).catch(() => {});
  assert.equal(await partRow.count(), 1, `the part stands on the roadmap, parts read for ${JSON.stringify(partsAsked)}: ${await chart.innerText().catch(() => '')}`);
  assert.deepEqual([...new Set(partsAsked)].sort(), [INITIATIVE_ID, QUIET.id].sort(), 'each initiative\'s parts are read, for this reader');
  const order = await chart.locator('[data-row]').evaluateAll((rows) => rows.map((row) => row.getAttribute('data-row')));
  assert.deepEqual(order.filter((id) => [INITIATIVE_ID, CHECKOUT.id, QUIET.id, quietPart.id].includes(id)), [INITIATIVE_ID, CHECKOUT.id, QUIET.id, quietPart.id], 'each part stands below its initiative');
  assert.equal(await partRow.getByText(HUB.name, { exact: true }).count(), 1, 'the part names its hub');
  // The hub as its small tile after the part's full title, never a chip cut to a few letters (#s8).
  assert.equal(await partRow.locator('.place').getAttribute('title'), HUB.name, 'the part\'s hub is no tile');
  assert.equal(await partRow.locator('.tag').count(), 0, 'the hub stands as a cut chip');
  // *Bars: Initiatives*: the roadmap draws the level a person picks (#s8).
  const bars = page.getByRole('button', { name: 'Bars: Initiatives', exact: true });
  assert.equal(await bars.count(), 1, 'no Bars control names the level drawn');
  await bars.click();
  assert.deepEqual(await page.getByRole('menuitemradio').allInnerTexts(), ['Everything as a tree', 'Initiatives']);
  await page.keyboard.press('Escape');
  const quiet = chart.locator(`[data-row="${QUIET.id}"]`);
  assert.match(await quiet.innerText(), /from its parts/, 'an initiative without dates spans its parts, and says so');
  assert.equal(await chart.getByText('1 without dates', { exact: true }).count(), 1, 'a part without dates waits in the tray, counted');
  const twist = chart.getByRole('button', { name: 'Parts of Faster checkout everywhere' });
  assert.equal(await twist.getAttribute('aria-expanded'), 'true', 'an initiative with parts folds');
  await twist.focus();
  await page.keyboard.press('Enter');
  await partRow.waitFor({ state: 'detached', timeout: 5_000 }).catch(() => {});
  assert.equal(await partRow.count(), 0, 'folded, its parts leave the roadmap');
  assert.deepEqual(errors(), []);
});

test('chromium: the view of a list of initiatives is named Initiatives with progress (scene #s8)', async (t) => {
  const { page, errors } = await portfolio(t, [ROW, QUIET]);
  const view = page.getByRole('main').getByRole('link', { name: 'Initiatives with progress' });
  await view.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await view.count(), 1, 'the view is named by its level and its progress');
  assert.equal(await view.getAttribute('aria-current'), 'page', 'and is the view shown');
  assert.deepEqual(errors(), []);
});

test('chromium: a list of initiatives offers no selection, density or View, which it does not take (scene #s8)', async (t) => {
  const { page, errors } = await portfolio(t, [ROW, QUIET]);
  const main = page.getByRole('main');
  await main.getByRole('progressbar', { name: '0 of 3' }).waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await main.getByRole('progressbar', { name: '0 of 3' }).count(), 1, 'the list is #s8\'s');
  assert.equal(await main.getByRole('button', { name: 'Select entries' }).count(), 0, 'nothing in it is selectable, so selecting is not offered');
  assert.equal(await main.getByLabel('Density').count(), 0, 'its rows take no density');
  assert.equal(await main.getByRole('button', { name: 'View', exact: true }).count(), 0, 'it takes no View panel');
  assert.deepEqual(errors(), []);
});

test('chromium: a list of initiatives shows that it is being read, then its rows (scene #s8)', async (t) => {
  let release;
  const held = new Promise((resolve) => (release = resolve));
  const { page, errors } = await portfolio(t, [ROW, QUIET], {
    before: ({ context }) => context.route(/\/api\/v1\/items\?collection_id=/, async (route) => { await held; await route.fallback(); }),
  });
  const main = page.getByRole('main');
  const busy = main.locator('[aria-busy="true"]');
  await busy.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await busy.count(), 1, 'while the list is read, the place of its rows says it is busy');
  release();
  await main.getByRole('progressbar', { name: '0 of 3' }).waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await main.getByRole('progressbar', { name: '0 of 3' }).count(), 1, 'the rows follow');
  assert.equal(await busy.count(), 0, 'and nothing says busy any more');
  assert.deepEqual(errors(), []);
});

test('chromium: a list of initiatives that cannot be read says why and offers to try again (scene #s8)', async (t) => {
  let refused = true;
  const { page, asked } = await portfolio(t, [ROW], {
    onList: () => (refused ? { status: 403, contentType: 'application/problem+json', json: { status: 403, code: 'forbidden' } } : { json: { data: [ROW], page: { next_cursor: null, has_more: false } } }),
  });
  const main = page.getByRole('main');
  const why = main.getByText('You do not have permission for this action.');
  await why.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await why.count(), 1, 'the reason the server gave');
  refused = false;
  await main.getByRole('button', { name: 'Try again' }).click();
  await main.getByRole('progressbar', { name: '0 of 3' }).waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await main.getByRole('progressbar', { name: '0 of 3' }).count(), 1, 'trying again reads the list');
  assert.equal(asked.length, 2, `the list is asked again, asked ${asked.length} times`);
});

test('chromium: offline, a list of initiatives says it needs a connection (scene #s8, clients.md §5)', async (t) => {
  // The browser's offline mode does not stop the walk's own answers, so the list's read fails as
  // the network fails a device without one.
  let isOffline = false;
  const { page, asked } = await portfolio(t, [ROW], {
    from: `/items/${INITIATIVE_ID}`,
    before: ({ context }) => context.route(/\/api\/v1\/items\?collection_id=/, (route) => (isOffline ? route.abort('internetdisconnected') : route.fallback())),
  });
  await page.getByRole('heading', { name: INITIATIVE.title }).first().waitFor({ timeout: 10_000 });
  await page.context().setOffline(true);
  isOffline = true;
  await page.getByRole('link', { name: INITIATIVES.name }).first().click();
  const main = page.getByRole('main');
  const why = main.getByText('This needs a connection.', { exact: false });
  await why.waitFor({ timeout: 10_000 }).catch(() => {});
  assert.equal((await why.first().textContent().catch(() => '')).trim(), 'This needs a connection. It is not kept on this device, and the server cannot be reached right now.', 'the offline notice, where the rows would be');
  assert.deepEqual(asked, [], 'nothing reached the server');
  await page.context().setOffline(false);
});

test('chromium: an empty list of initiatives says so (UC-WRK-48 check 3, scene #s8)', async (t) => {
  const { page, errors } = await portfolio(t, []);
  const main = page.getByRole('main');
  await main.getByText('Nothing stands in this list yet.').waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await main.getByText('Nothing stands in this list yet.').count(), 1, 'the empty list says so');
  assert.deepEqual(errors(), []);
});

test('chromium: the history line of a change of level names both levels (UC-WRK-47 check 7, scene #s7)', async (t) => {
  const { page, errors } = await opened(t, CHECKOUT.id);
  await page.getByRole('tablist', { name: 'Conversation' }).getByRole('tab', { name: /^History/ }).click();
  const line = page.locator('#entry-conversation').getByText('changed the level', { exact: false }).first();
  await line.waitFor({ timeout: 5_000 }).catch(() => {});
  assert.equal(await line.count(), 1, 'the history has no line for the change of level');
  const feed = await page.locator('#entry-conversation').innerText();
  assert.match(feed, /Story → Epic/u, 'the line does not name the levels');
  assert.doesNotMatch(feed, /story → epic/u, 'the line names the levels by their keys');
  assert.deepEqual(errors(), []);
});
