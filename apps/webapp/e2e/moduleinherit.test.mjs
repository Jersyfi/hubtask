// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A product switched on at the workspace is offered to the hubs, not switched on in them
// (UC-INS-21 checks 2, 3 and 13): the switch asks in which existing hubs, none chosen; the hub
// chosen has it on, the other off and free to switch it on itself, a hub made afterwards on; off at
// the workspace no hub is offered it (UC-WRK-50 check 9), and on again gives each hub the state it
// had. The backend below keeps the switches as the server does (setting/ModuleHubs_test.go proves
// the server's half). Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { HUB, PAGE, chooseNew } from './fixture.mjs';
import { serve } from './serve.mjs';
import { ids, productWalk } from './productwalk.mjs';
import { pick, valueOf } from './several.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const GARDEN = { ...HUB, id: '01a0e2e0-0000-7000-8000-0000001867b1', name: 'Garden', order_key: 'a1' };
const MODULE = 'PLANNING';

/**
 * One workspace's Planning switch and its hubs', kept as the server keeps them: a hub without a
 * value of its own follows the workspace, and a workspace switch that turns writes each such hub
 * the state it had. `on` is the manifest's `modules_on`, which the walk hands to `productWalk`.
 */
function workspace(hubs) {
  const on = [];
  const own = new Map();
  const newId = ids('1867c');
  let stored = false;
  const isOn = () => on.includes(MODULE);
  const state = (hubId) => {
    if (!hubId) return { module: MODULE, on: isOn(), source: stored ? 'WORKSPACE' : 'DEFAULT' };
    const mine = own.get(hubId);
    return { module: MODULE, on: isOn() && (mine ?? true), source: mine === undefined ? (stored ? 'WORKSPACE' : 'DEFAULT') : 'HUB' };
  };
  const answer = (method, path, query, body) => {
    if (path === '/containers' && method === 'GET') {
      return { json: { ...PAGE, data: query.get('type') === 'HUB' ? hubs : [] } };
    }
    if (path === '/containers' && method === 'POST') {
      const made = { ...HUB, id: newId(), name: body.name, order_key: `a${hubs.length + 1}` };
      hubs.push(made);
      return { status: 201, json: made };
    }
    const one = hubs.find((each) => path === `/containers/${each.id}`);
    if (one && method === 'GET') return { json: one };
    if (path === '/config/templates' && method === 'GET') return { json: { data: [] } };
    if (path === '/tenant/modules' && method === 'GET') return { json: { modules: [state(query.get('hub_id') ?? undefined)] } };
    if (path === `/tenant/modules/${MODULE}/reach` && method === 'GET') return { json: { module: MODULE, on: isOn(), people: 0 } };
    if (path === `/tenant/modules/${MODULE}` && method === 'PUT') {
      const next = body.switch === 'ON';
      if (body.hub_id) {
        if (next && !isOn()) return { status: 403, json: { code: 'forbidden', detail_code: 'setting.not_allowed', status: 403, request_id: 'req_e2e' } };
        if (body.switch === 'INHERIT') own.delete(body.hub_id); else own.set(body.hub_id, next);
        return { json: { modules: [state(body.hub_id)] } };
      }
      const was = isOn();
      stored = body.switch !== 'INHERIT';
      if (was !== next) {
        for (const hub of hubs) if (!own.has(hub.id)) own.set(hub.id, was);
        if (next) on.push(MODULE); else on.splice(on.indexOf(MODULE), 1);
      }
      for (const id of body.hub_ids ?? []) own.set(id, true);
      return { json: { modules: [state()] } };
    }
    return undefined;
  };
  return { on, answer };
}

/** The hub's own switch in its settings, once it is drawn. */
async function hubSwitch(page, hub) {
  await page.goto(`${served.origin}/hubs/${hub.id}/settings/modules`);
  const row = page.locator(`[data-module="${MODULE}"]`);
  await row.getByRole('switch').waitFor({ timeout: 10_000 });
  return row;
}

/**
 * The question's hubs: a list from data, so the field (design-system.md §4). Opens it and answers
 * the hubs offered in their order and how many of them are chosen, then closes it onto the field.
 */
async function offered(page, field) {
  await field.click();
  const list = page.getByRole('listbox');
  await list.waitFor({ timeout: 5_000 });
  const names = await list.getByRole('option').evaluateAll((options) => options.map((option) => document.getElementById(option.getAttribute('aria-labelledby'))?.textContent?.trim()));
  const chosen = await list.getByRole('option', { selected: true }).count();
  await page.keyboard.press('Escape');
  await list.waitFor({ state: 'detached', timeout: 5_000 });
  return { names, chosen };
}

const hubsField = (dialog) => dialog.getByRole('button', { name: /^Switch on in which existing hubs\?/u });

/** The workspace's switch on *Modules*, once it is drawn. */
async function workspaceSwitch(page) {
  await page.goto(`${served.origin}/administration/modules`);
  const row = page.locator(`[data-module="${MODULE}"]`);
  await row.getByRole('switch').waitFor({ timeout: 10_000 });
  return row;
}

test('chromium: switching a product on asks in which existing hubs, and each hub keeps its state (UC-INS-21 checks 3, 13)', async (t) => {
  const browser = await sharedChromium(t);
  const hubs = [HUB, GARDEN];
  const shared = workspace(hubs);
  const walk = await productWalk(browser, { modules: shared.on, answer: shared.answer });
  t.after(walk.close);
  const { page } = walk;
  const switches = () => walk.written.filter((each) => each.method === 'PUT' && each.path === `/tenant/modules/${MODULE}`);

  // The question: every hub the person may shape, none chosen, and nothing sent before it is answered.
  let row = await workspaceSwitch(page);
  await row.getByRole('switch').click();
  const dialog = page.getByRole('dialog');
  const question = hubsField(dialog);
  await question.waitFor({ timeout: 5_000 });
  assert.equal(await valueOf(question), 'Nothing chosen', 'a hub is chosen before the person chose');
  assert.deepEqual(await offered(page, question), { names: ['House', 'Garden'], chosen: 0 });
  assert.equal(switches().length, 0, 'the switch was sent before its question was answered');
  assert.equal(await row.getByRole('switch').isChecked(), false, 'the switch is drawn on while its question stands');

  assert.deepEqual(await pick(page, question, ['House']), ['House']);
  await dialog.getByRole('button', { name: 'Switch on', exact: true }).click();
  await row.getByRole('switch', { checked: true }).waitFor({ timeout: 5_000 });
  assert.deepEqual(switches().map((each) => each.body), [{ switch: 'ON', hub_ids: [HUB.id] }]);
  assert.equal(await row.getByRole('switch').isChecked(), true);
  // The count in its plural form (known-traps.md, "A count needs the plural form").
  await page.getByText('Planning is on, and on in 1 hub.').first().waitFor({ timeout: 5_000 });

  // The hub chosen has it on; the other has it off and may switch it on itself (check 3).
  row = await hubSwitch(page, HUB);
  assert.equal(await row.getByRole('switch').isChecked(), true, 'the chosen hub is off');
  row = await hubSwitch(page, GARDEN);
  assert.equal(await row.getByRole('switch').isChecked(), false, 'a hub nobody chose was switched on');
  assert.equal(await row.getByRole('switch').isEnabled(), true, 'a hub may not switch on what the workspace has on');

  // A hub made afterwards starts with it on.
  await page.goto(`${served.origin}/`);
  await page.getByRole('tree').first().waitFor({ timeout: 10_000 });
  await chooseNew(page, 'Create hub');
  const create = page.locator('#main [data-create-hub]');
  await create.getByRole('textbox', { name: 'Hub name' }).fill('Workshop');
  await page.locator('#main').getByRole('button', { name: 'Create hub', exact: true }).click();
  await create.waitFor({ state: 'detached', timeout: 10_000 });
  const workshop = hubs.find((each) => each.name === 'Workshop');
  assert.ok(workshop, 'the hub was not made');
  row = await hubSwitch(page, workshop);
  assert.equal(await row.getByRole('switch').isChecked(), true, 'a hub made afterwards starts without the product');

  // Off at the workspace takes it from every hub, although the hub keeps a value of its own
  // (check 3): a hub's Settings → Products does not offer what the workspace does not allow
  // (UC-WRK-50 check 9).
  row = await workspaceSwitch(page);
  await row.getByRole('switch').click();
  await page.getByRole('dialog').getByRole('button', { name: 'Switch off', exact: true }).click();
  await page.getByText('Planning is off. Its data is kept.').first().waitFor({ timeout: 5_000 });
  // Both reads that decide the offer answered, so an absent card is not one drawn too early.
  const decided = Promise.all([
    page.waitForResponse((answer) => answer.url().endsWith('/meta/capabilities'), { timeout: 10_000 }),
    page.waitForResponse((answer) => answer.url().includes(`/tenant/modules?hub_id=${HUB.id}`), { timeout: 10_000 }),
  ]);
  await page.goto(`${served.origin}/hubs/${HUB.id}/settings/modules`);
  await decided;
  await page.locator('[data-base]').waitFor({ timeout: 10_000 });
  assert.equal(await page.locator(`[data-module="${MODULE}"]`).count(), 0, 'a hub is offered a product the workspace has off');

  // On again, nothing chosen: each hub has the state it had (check 13).
  row = await workspaceSwitch(page);
  await row.getByRole('switch').click();
  const again = hubsField(page.getByRole('dialog'));
  await again.waitFor({ timeout: 5_000 });
  const offeredAgain = await offered(page, again);
  assert.equal(offeredAgain.names.length, 3, 'the hub made since is not offered');
  assert.equal(offeredAgain.chosen, 0);
  await page.getByRole('dialog').getByRole('button', { name: 'Switch on', exact: true }).click();
  await page.getByText('Planning is on.', { exact: true }).first().waitFor({ timeout: 5_000 });
  assert.deepEqual(switches().at(-1).body, { switch: 'ON' }, 'hubs were sent that nobody chose');
  for (const [hub, expected] of [[HUB, true], [GARDEN, false], [workshop, true]]) {
    row = await hubSwitch(page, hub);
    assert.equal(await row.getByRole('switch').isChecked(), expected, `${hub.name} did not get the state it had`);
  }
  assert.deepEqual(walk.errors(), []);
});

test('chromium: leaving the question switches nothing on', async (t) => {
  const browser = await sharedChromium(t);
  const shared = workspace([HUB, GARDEN]);
  const walk = await productWalk(browser, { modules: shared.on, answer: shared.answer });
  t.after(walk.close);
  const { page } = walk;

  const row = await workspaceSwitch(page);
  await row.getByRole('switch').click();
  const dialog = page.getByRole('dialog');
  await dialog.getByRole('button', { name: 'Keep it off', exact: true }).last().click();
  await dialog.waitFor({ state: 'hidden', timeout: 5_000 });
  assert.equal(await row.getByRole('switch').isChecked(), false);
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT'), []);
  assert.deepEqual(walk.errors(), []);
});

test('chromium: without a hub the switch goes through without a question (UC-INS-21 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const shared = workspace([]);
  const walk = await productWalk(browser, { modules: shared.on, answer: shared.answer });
  t.after(walk.close);
  const { page } = walk;

  const row = await workspaceSwitch(page);
  await row.getByRole('switch').click();
  await page.locator(`[data-switched-on="${MODULE}"]`).waitFor({ timeout: 5_000 });
  assert.equal(await page.getByRole('dialog').count(), 0, 'a question without a hub to choose');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT').map((each) => each.body), [{ switch: 'ON' }]);
  assert.deepEqual(walk.errors(), []);
});

// The switch pressed before the hub list has answered waits for it: decided on the hubs read so
// far - none - it would go through unasked (check 13).
test('chromium: a switch pressed while the hub list is still being read waits and then asks (UC-INS-21 check 13)', async (t) => {
  const browser = await sharedChromium(t);
  const shared = workspace([HUB, GARDEN]);
  const walk = await productWalk(browser, { modules: shared.on, answer: shared.answer });
  t.after(walk.close);
  const { page } = walk;
  let release;
  let hubsAsked;
  const held = new Promise((resolve) => { release = resolve; });
  const asked = new Promise((resolve) => { hubsAsked = resolve; });
  // Order, not time, proves the switch waited: no PUT may be recorded before the hubs are answered.
  const order = [];
  page.on('request', (request) => { if (request.method() === 'PUT') order.push('PUT'); });
  await walk.context.route('**/api/v1/containers?*', async (route) => {
    if (new URL(route.request().url()).searchParams.get('type') === 'HUB') {
      hubsAsked();
      await held;
    }
    return route.fallback();
  });

  const row = await workspaceSwitch(page);
  await row.getByRole('switch').click();
  await asked;
  assert.equal(await page.getByRole('dialog').count(), 0, 'the question stands before the hubs are read');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT'), [], 'the switch went through unasked while the hub list was out');
  assert.equal(await row.getByRole('switch').isChecked(), false, 'the switch is drawn on while it waits');

  order.push('hubs answered');
  release();
  const question = hubsField(page.getByRole('dialog'));
  await question.waitFor({ timeout: 5_000 });
  assert.deepEqual(order, ['hubs answered'], 'the switch went through before the hub list was answered');
  assert.equal((await offered(page, question)).names.length, 2, 'the question does not offer both hubs');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT'), []);
  assert.deepEqual(walk.errors(), []);
});

// On a phone the question takes the whole screen, its primary in the bar (page-system §5).
test('chromium: the question on a phone fills the screen and switches on in the hubs chosen (UC-INS-21 check 13)', async (t) => {
  const browser = await sharedChromium(t);
  const shared = workspace([HUB, GARDEN]);
  const walk = await productWalk(browser, { modules: shared.on, answer: shared.answer, width: 390, height: 844, isMobile: true });
  t.after(walk.close);
  const { page } = walk;

  const row = await workspaceSwitch(page);
  await row.getByRole('switch').click();
  const dialog = page.getByRole('dialog', { name: 'Switch Planning on' });
  const question = hubsField(dialog);
  await question.waitFor({ timeout: 5_000 });
  const box = await dialog.boundingBox();
  assert.ok(box.width >= 390 * 0.9 && box.height >= 844 * 0.9, `the question is ${box.width}x${box.height} on a 390x844 screen`);
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), 'the question scrolls sideways');
  // The list is the field's sheet over the question, the one sheet there (design-system.md §4).
  await question.click();
  const list = page.getByRole('listbox');
  await list.waitFor({ timeout: 5_000 });
  await list.getByRole('option', { name: 'Garden', exact: true }).click();
  await list.getByRole('option', { name: 'House', exact: true }).click();
  await page.getByRole('button', { name: 'Done', exact: true }).click();
  await list.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await page.locator(':focus').getAttribute('aria-haspopup'), 'listbox', 'Done left the focus elsewhere than on the field');
  await dialog.getByRole('button', { name: 'Switch on', exact: true }).click();
  await page.getByText('Planning is on, and on in 2 hubs.').first().waitFor({ timeout: 5_000 });
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT').map((each) => each.body), [{ switch: 'ON', hub_ids: [GARDEN.id, HUB.id] }]);
  assert.deepEqual(walk.errors(), []);
});
