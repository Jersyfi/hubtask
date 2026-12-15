// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The base functions of boards, objects and goals in their screens, UC-WRK-50 check 18: a board is
// moved to another hub after its pre-check and copied; a hub's objects are exported, also while
// Assets is off; a board is exported while Whiteboards is off and time records while Time is off;
// an object and a goal are copied. A note's move is walked in `notesbase`.
//
// The server's halves are core/application/service/whiteboard/MoveToHub_test.go,
// test/integration/whiteboard_move_to_hub_test.go, core/application/service/whiteboard/Copy_test.go,
// core/application/service/cmdb/ExportCis_test.go, core/application/service/cmdb/CopyCi_test.go,
// core/application/service/goal/Copy_test.go, core/application/service/whiteboard/Boards_test.go,
// core/application/service/timekeeping/Keeper_test.go and test/architecture/optiongate_test.go
// (no product refuses an export).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sharedChromium } from './browser.mjs';
import { ALL, GOALS, IT, MAP, PD, boardRead, goalRead, id, open, served } from './kompassstub.mjs';

test.after(() => served.close());

/** Records each write the walk answers itself, by its path. */
async function answering(page, answers) {
  const seen = [];
  await page.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace('/api/v1', '');
    const answer = answers[path];
    if (!answer || request.method() !== 'POST') return route.fallback();
    seen.push({ path, body: request.postDataJSON() });
    return route.fulfill(answer);
  });
  return seen;
}

const boardMenu = async (page) => {
  await page.locator('[data-board-menu]').click();
  return page.getByRole('menu', { name: 'More on this whiteboard' });
};

test('a board moves to another hub after the pre-check, which says what changes (UC-WRK-50 check 18)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser, { modulesOn: ALL, owner: true, path: `/whiteboards/${MAP.id}`, ready: (at) => at.locator('[data-board-menu]') });
  t.after(close);
  const seen = await answering(page, {
    [`/whiteboards/${MAP.id}:move-to-hub-preview`]: { json: { movable: true, obstacles: [], consequences: [] } },
    [`/whiteboards/${MAP.id}:move-to-hub`]: { json: (({ writable: _w, scene_version: _v, scene_bytes: _b, file_count: _f, ...board }) => board)(boardRead({ ...MAP, hub_id: PD.id, version: 2 })) },
  });
  await (await boardMenu(page)).getByRole('menuitem', { name: 'Move to another hub' }).click();
  const dialog = page.getByRole('dialog', { name: `Move “${MAP.title}”` });
  await dialog.getByRole('radio', { name: PD.name }).click();
  // The pre-check's answer, as the dialog says it: a wait for the response that starts after the
  // click misses an answer that arrives before it.
  await dialog.getByText('You may write in both hubs.').waitFor({ timeout: 5_000 });
  // A press folds the list into its field, the chosen hub's too; the arrows only choose, even after
  // a press that chose nothing.
  const field = dialog.getByRole('button', { name: /^To:/ });
  assert.equal(await field.getAttribute('aria-expanded'), 'false', 'a press left the list open');
  await field.click();
  await dialog.getByRole('radio', { name: PD.name }).click();
  assert.equal(await field.getAttribute('aria-expanded'), 'false', 'a press on the chosen hub left the list open');
  await field.click();
  await dialog.getByRole('radio', { name: PD.name }).focus();
  await page.keyboard.press('ArrowDown');
  assert.equal(await field.getAttribute('aria-expanded'), 'true', 'an arrow folded the list');
  await page.keyboard.press('ArrowUp');
  assert.equal(await dialog.getByRole('radio', { name: PD.name }).isChecked(), true);
  await dialog.getByText('You may write in both hubs.').waitFor({ timeout: 5_000 });
  await dialog.getByRole('button', { name: 'Move', exact: true }).click();
  await dialog.waitFor({ state: 'hidden', timeout: 5_000 });
  const moves = seen.filter((each) => each.path.endsWith(':move-to-hub'));
  assert.deepEqual(moves.map((each) => each.body), [{ target_hub_id: PD.id }], 'one move, to the hub chosen');
  assert.ok(seen.findIndex((each) => each.path.endsWith(':move-to-hub-preview')) < seen.indexOf(moves[0]), 'the pre-check comes first');
  assert.deepEqual(failures, []);
});

test('a board is copied and the copy opens (UC-WRK-50 check 18)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser, { modulesOn: ALL, owner: true, path: `/whiteboards/${MAP.id}`, ready: (at) => at.locator('[data-board-menu]') });
  t.after(close);
  const copy = { ...MAP, id: id(499) };
  const seen = await answering(page, { [`/whiteboards/${MAP.id}:copy`]: { status: 201, json: boardRead(copy) } });
  await (await boardMenu(page)).getByRole('menuitem', { name: 'Copy board' }).click();
  await page.waitForURL(`**/whiteboards/${copy.id}`, { timeout: 5_000 });
  assert.equal(seen.length, 1);
  assert.deepEqual(failures, []);
});

test("a hub's objects are exported while Assets is off (UC-WRK-50 check 18, P-03)", async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser, { modulesOn: ['PLANNING'], owner: true, path: `/hubs/${IT.id}/inventory` });
  t.after(close);
  const seen = await answering(page, {
    [`/hubs/${IT.id}/cis:export`]: { status: 200, contentType: 'text/csv', headers: { 'content-disposition': 'attachment; filename="objects.csv"' }, body: 'id,name\n' },
  });
  await page.locator('[data-objects-kept]').getByRole('button', { name: 'Export objects' }).click();
  const dialog = page.getByRole('dialog', { name: 'Export objects' });
  await dialog.getByRole('button', { name: 'Export', exact: true }).click();
  await dialog.locator('[data-objects-exported]').waitFor({ timeout: 5_000 });
  assert.deepEqual(seen.map((each) => each.body), [{ format: 'CSV' }]);
  assert.deepEqual(failures, []);
});

test('an object is copied from its menu and the copy opens (UC-WRK-50 check 18)', async (t) => {
  const browser = await sharedChromium(t);
  const server = id(980);
  const { page, failures, close } = await open(browser, { modulesOn: ALL, owner: true, path: `/cis/${server}` });
  t.after(close);
  const copy = id(990);
  const seen = await answering(page, {
    [`/cis/${server}:copy`]: { status: 201, json: {
      id: copy, hub_id: IT.id, class: 'server', name: 'srv-app-00', stage: 'IN_USE', status: 'OK', attributes: {}, provenance: {},
      protection: { c: null, i: null, a: null, fixed: [], reason: '' }, quantity: 1, created_at: '2026-12-01T08:00:00Z', updated_at: '2026-12-01T08:00:00Z', version: 1,
    } },
  });
  await page.getByRole('button', { name: 'Actions for srv-app-00' }).first().click();
  await page.getByRole('menuitem', { name: 'Copy object' }).click();
  await page.waitForURL(`**/cis/${copy}`, { timeout: 5_000 });
  assert.equal(seen.length, 1);
  assert.deepEqual(failures, []);
});

test('a goal is copied from its menu and the copy opens (UC-WRK-50 check 18)', async (t) => {
  const browser = await sharedChromium(t);
  const goal = GOALS[0];
  const { page, failures, close } = await open(browser, { modulesOn: ALL, owner: true, path: `/goals/${goal.id}` });
  t.after(close);
  const copy = id(720);
  const seen = await answering(page, { [`/goals/${goal.id}:copy`]: { status: 201, json: goalRead({ ...goal, id: copy }) } });
  await page.getByRole('button', { name: 'More', exact: true }).first().click();
  await page.getByRole('menuitem', { name: 'Copy goal' }).click();
  await page.waitForURL(`**/goals/${copy}`, { timeout: 5_000 });
  assert.equal(seen.length, 1);
  assert.deepEqual(failures, []);
});

// Whiteboards off where the board lives: its link says so, and the board is exported all the same.
test('a board is exported while Whiteboards is off (UC-WRK-50 check 18, P-03)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser, { modulesOn: ['PLANNING'], owner: true, path: '/' });
  t.after(close);
  await page.route(`**/api/v1/whiteboards/${MAP.id}`, (route) => (route.request().method() === 'GET'
    ? route.fulfill({ status: 403, contentType: 'application/problem+json', body: JSON.stringify({ status: 403, code: 'forbidden', detail_code: 'module.off', params: { module: 'WHITEBOARD' } }) })
    : route.fallback()));
  const seen = await answering(page, {
    [`/whiteboards/${MAP.id}:export`]: { json: { format: 'hubtask.whiteboard', version: 1, title: MAP.title, exported_at: '2026-11-30T10:00:00Z', elements: [] } },
  });
  await page.goto(`${served.origin}/whiteboards/${MAP.id}`);
  const kept = page.locator('[data-board-kept]');
  assert.equal(await kept.waitFor({ timeout: 10_000 }).then(() => true, () => false), true, 'the board\'s link does not offer its export while Whiteboards is off');
  assert.match(await kept.innerText(), /This board stays while Whiteboards is off\./u);
  await kept.getByRole('button', { name: 'Export board' }).click();
  assert.equal(await page.getByText(/\.json was saved\./u).first().waitFor({ timeout: 5_000 }).then(() => true, () => false), true, 'the saved file is not said');
  assert.deepEqual(seen.map((each) => each.path), [`/whiteboards/${MAP.id}:export`]);
  assert.deepEqual(failures, []);
});

test('time records are exported while Time is off (UC-WRK-50 check 18, P-03)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser, { modulesOn: ['PLANNING'], owner: true, path: `/hubs/${IT.id}/time` });
  t.after(close);
  const seen = await answering(page, {
    '/time-records:export': { json: { columns: [], rows: [], truncated: false } },
  });
  await page.locator('[data-time-kept]').getByRole('button', { name: 'Export time records' }).click();
  const dialog = page.getByRole('dialog', { name: 'Export time records' });
  await dialog.getByLabel('From').fill('2026-11-01');
  await dialog.getByLabel('To').fill('2026-11-30');
  await dialog.getByRole('button', { name: 'Export', exact: true }).click();
  await dialog.locator('[data-time-exported]').waitFor({ timeout: 5_000 });
  assert.deepEqual(seen.map((each) => each.body), [{ from: '2026-11-01', to: '2026-11-30', hub_id: IT.id }]);
  assert.match(await dialog.locator('[data-time-exported]').innerText(), /time-2026-11-01-2026-11-30\.csv was saved\./u);
  assert.deepEqual(failures, []);
});
