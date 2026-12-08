// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Presets of one's own and the workspace's (UC-WRK-30 checks 1-4), walked over the shared
// fixture's structure hub:
//
// * *Save as preset* in a collection's settings, *Template*, sends the collection and the choice - for
//   me, or for the workspace where the reader may shape it; a member is not offered the workspace;
// * creating a collection offers Hubtask's, the workspace's and the reader's own presets, each
//   marked with where it comes from - the installation's too (UC-INS-18 check 2) -, and a saved one
//   chosen is sent as `preset_id`;
// * *Templates*' *Presets* tab saves a hub's structure for the workspace (*Save from a hub*),
//   renames and withdraws a workspace preset, draws the default's
//   withdrawal unavailable with its reason, chooses the default - never the installation's preset -
//   and sets a lock, the installation's lock not the workspace's to lift - each sent as the server
//   expects.
//
// Chromium only; what the server decides is its own tests'.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { ACCOUNT, DEFAULT_STRUCTURE, MANIFEST, PAGE, PERMISSIONS, PRESETS, PRESET_SETTINGS, SHAPE_HUB, SHAPES, WORKSPACE, forgetUnstubbed, showStructures, stub, openSettings, openNewCollection, kindChoice } from './fixture.mjs';
import { serve } from './serve.mjs';
import { chipsOf, focused, openBeside } from './several.mjs';
import { choose, chosenValue, labelsOffered } from './choose.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());
showStructures();

/** This walk's own saved presets: identifiers no other fixture record uses. */
const SHOP = { origin: 'WORKSPACE', id: '01a0e2e0-0000-7000-8000-0000000027f1', name: 'Weekly shop', version: 2, settings: PRESET_SETTINGS.LIST };
const CLIENT = { origin: 'OWN', id: '01a0e2e0-0000-7000-8000-0000000027f2', name: 'Client project', version: 1, settings: PRESET_SETTINGS.PROJECT };
const DEFAULTED = { origin: 'WORKSPACE', id: '01a0e2e0-0000-7000-8000-0000000027f3', name: 'Household', version: 1, settings: PRESET_SETTINGS.TASKS };
/** The installation's (UC-INS-18): offered, marked, and never the workspace's default. */
const CRAFT = { origin: 'INSTALLATION', id: '01a0e2e0-0000-7000-8000-0000000027f4', name: 'Craft order', version: 1, settings: PRESET_SETTINGS.PROJECT };

/** A signed-in tab whose reader holds `role` on the workspace; every write is recorded. */
async function as(browser, role, { width = 1280, defaultPreset = DEFAULTED.id } = {}) {
  const context = await browser.newContext({ viewport: { width, height: 900 } });
  forgetUnstubbed();
  const written = [];
  const structure = {
    ...DEFAULT_STRUCTURE, default_preset: null, default_preset_id: defaultPreset,
    locks: { 'fields.TASK.DUE_DATE': { origin: 'WORKSPACE', locked_by: ACCOUNT.id }, celebration: { origin: 'INSTANCE', locked_by: null } },
  };
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^.*\/api\/v1/, '');
    const method = request.method();
    if (method !== 'GET') written.push({ method, path, body: request.postDataJSON?.() ?? null, ifMatch: request.headers()['if-match'] });
    if (path === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, workspace_permissions: PERMISSIONS[role] } });
    if (path === '/memberships') {
      const rows = url.searchParams.get('scope_type') === 'TENANT' ? [{ id: 'm0', scope_type: 'TENANT', account_id: ACCOUNT.id, role }] : [];
      return route.fulfill({ json: { ...PAGE, data: rows, grantable_roles: [] } });
    }
    if (path === '/presets' && method === 'GET') return route.fulfill({ json: [...PRESETS, CRAFT, SHOP, DEFAULTED, CLIENT] });
    if (path === '/presets' && method === 'POST') {
      const body = request.postDataJSON();
      return route.fulfill({ status: 201, json: { origin: body.origin, id: '01a0e2e0-0000-7000-8000-0000000027f9', name: body.name, version: 1, settings: PRESET_SETTINGS.LIST } });
    }
    if (path.startsWith('/presets/') && method === 'PATCH') return route.fulfill({ json: { ...SHOP, ...request.postDataJSON(), version: SHOP.version + 1 } });
    if (path.startsWith('/presets/') && method === 'DELETE') return route.fulfill({ status: 204, body: '' });
    if (path === '/tenant' && method === 'GET') return route.fulfill({ json: { ...WORKSPACE, structure } });
    if (path === '/tenant/structure' && method === 'PATCH') return route.fulfill({ json: { ...structure, ...request.postDataJSON() } });
    if (path === '/containers' && method === 'POST') {
      return route.fulfill({ status: 201, json: { ...SHAPES.list, id: '01a0e2e0-0000-7000-8000-0000000027fa', name: request.postDataJSON().name } });
    }
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));
  return { context, page, failures, written };
}

async function openPanel(page, collection) {
  await page.goto(`${served.origin}/collections/${collection.id}`);
  await page.getByRole('heading', { name: collection.name, level: 1 }).waitFor({ state: 'attached', timeout: 15_000 });
  await page.waitForTimeout(600);
  await openSettings(page, collection.name);
  await page.getByRole('navigation', { name: 'Parts of the structure' }).getByRole('link', { name: /^Templates and presets( |$)/u }).click();
  const panel = page.locator('[data-structure-panel]');
  await panel.waitFor({ timeout: 5_000 });
  return panel;
}

test('chromium: Save as preset - for the workspace, sent with the collection (check 1)', async (t) => {
  const browser = await sharedChromium(t);
  const { context, page, failures, written } = await as(browser, 'OWNER');
  t.after(() => context.close());

  const panel = await openPanel(page, SHAPES.list);
  // The picker marks each preset with where it comes from (check 2).
  const options = await labelsOffered(panel.getByLabel('Preset', { exact: true }));
  for (const expected of ["List (Hubtask's)", "Weekly shop (The workspace's)", 'Client project (Yours)']) {
    assert.ok(options.includes(expected), `the picker offers ${JSON.stringify(options)}, not ${expected}`);
  }
  await panel.getByRole('button', { name: 'Save as preset' }).click();
  const dialog = page.locator('[data-save-preset]');
  await dialog.waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByRole('radio', { name: 'For the workspace' }).count(), 1, 'the workspace is not offered to its owner');
  assert.equal(await dialog.getByRole('radio', { name: 'Replace “Weekly shop”' }).count(), 1, "the workspace's preset cannot be replaced");
  // A name is asked for before anything is sent.
  await page.getByRole('button', { name: 'Save preset' }).click();
  assert.equal(await dialog.getByText('Give the preset a name.').count(), 1, 'a missing name is not said');
  await dialog.getByRole('radio', { name: 'For the workspace' }).check();
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Groceries');
  await page.getByRole('button', { name: 'Save preset' }).click();
  await dialog.waitFor({ state: 'hidden', timeout: 5_000 });
  const saved = written.find((write) => write.path === '/presets');
  assert.deepEqual(saved?.body, { name: 'Groceries', origin: 'WORKSPACE', container_id: SHAPES.list.id });
  assert.deepEqual(failures, []);
});

test('chromium: the picker shows the preset in force until another is chosen', async (t) => {
  const browser = await sharedChromium(t);
  const { context, page, failures } = await as(browser, 'OWNER');
  t.after(() => context.close());

  const panel = await openPanel(page, SHAPES.list);
  const picker = panel.getByLabel('Preset', { exact: true });
  assert.equal(await chosenValue(picker), 'LIST', 'the picker does not show the preset the collection started from');
  await choose(picker, SHOP.id);
  assert.equal(await chosenValue(picker), SHOP.id, 'the preset chosen is not shown');
  assert.deepEqual(failures, []);
});

test('chromium: a member saves for themselves alone, and replacing their own keeps its name (check 1)', async (t) => {
  const browser = await sharedChromium(t);
  const { context, page, failures, written } = await as(browser, 'MEMBER');
  t.after(() => context.close());

  // A member holds no Structure panel on a collection they do not shape, so the walk grants the
  // hub: the workspace's shape is still not theirs.
  await context.route('**/api/v1/memberships**', (route) => {
    const url = new URL(route.request().url());
    const rows = url.searchParams.get('scope_type') === 'TENANT'
      ? [{ id: 'm0', scope_type: 'TENANT', account_id: ACCOUNT.id, role: 'MEMBER' }]
      : url.searchParams.get('scope_type') === 'HUB'
        ? [{ id: 'm1', scope_type: 'HUB', scope_id: SHAPE_HUB.id, account_id: ACCOUNT.id, role: 'ADMIN' }]
        : [];
    return route.fulfill({ json: { ...PAGE, data: rows, grantable_roles: [] } });
  });
  const panel = await openPanel(page, SHAPES.list);
  await panel.getByRole('button', { name: 'Save as preset' }).click();
  const dialog = page.locator('[data-save-preset]');
  await dialog.waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByRole('radio', { name: 'For the workspace' }).count(), 0, 'the workspace is offered to a member');
  assert.equal(await dialog.getByRole('radio', { name: 'Replace “Weekly shop”' }).count(), 0, "a member may replace the workspace's preset");
  await dialog.getByRole('radio', { name: 'Replace “Client project”' }).check();
  await page.getByRole('button', { name: 'Save preset' }).click();
  await dialog.waitFor({ state: 'hidden', timeout: 5_000 });
  const replaced = written.find((write) => write.path === `/presets/${CLIENT.id}`);
  assert.deepEqual(replaced?.body, { container_id: SHAPES.list.id });
  assert.equal(replaced?.ifMatch, '"1"');
  assert.deepEqual(failures, []);
});

test("chromium: creating a collection offers every origin, marked, and sends a saved one's id (check 2)", async (t) => {
  const browser = await sharedChromium(t);
  const { context, page, failures, written } = await as(browser, 'OWNER');
  t.after(() => context.close());

  await page.goto(`${served.origin}/hubs/${SHAPE_HUB.id}`);
  await page.getByRole('heading', { name: SHAPE_HUB.name, level: 1 }).waitFor({ timeout: 15_000 });
  await openNewCollection(page);
  const dialog = page.locator('dialog[open]');
  await kindChoice(dialog, 'Weekly shop').waitFor({ timeout: 5_000 });
  for (const [name, origin] of [['List', "Hubtask's"], ['Craft order', "The installation's"], ['Weekly shop', "The workspace's"], ['Client project', 'Yours']]) {
    const choice = kindChoice(dialog, name);
    assert.equal(await choice.count(), 1, `${name} is not offered`);
    const described = await choice.evaluate((radio) => radio.closest('label')?.textContent ?? '');
    assert.ok(described.includes(origin), `${name} is marked ${JSON.stringify(described)}, not ${origin}`);
  }
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Acme');
  await kindChoice(dialog, 'Client project').check();
  await dialog.getByRole('button', { name: 'Create', exact: true }).click();
  await page.waitForFunction(() => document.querySelector('dialog[open]') === null, null, { timeout: 5_000 }).catch(() => {});
  const created = written.find((write) => write.path === '/containers');
  assert.equal(created?.body.preset_id, CLIENT.id);
  assert.equal(created?.body.preset, undefined);
  assert.deepEqual(failures, []);
});

test("chromium: Templates' Presets - rename, withdraw, the default kept; New hubs - the default chosen, a lock set (checks 3, 4)", async (t) => {
  const browser = await sharedChromium(t);
  const { context, page, failures, written } = await as(browser, 'OWNER');
  t.after(() => context.close());

  // The old address moved to the list page's Presets tab (page-system §9.1).
  await page.goto(`${served.origin}/administration/presets`);
  await page.waitForURL(/\/administration\/templates$/u, { timeout: 15_000 });
  await page.goto(`${served.origin}/administration/templates?tab=presets`);
  await page.getByRole('heading', { name: 'Templates', level: 1 }).first().waitFor({ timeout: 15_000 });
  const shop = page.locator(`[data-preset="${SHOP.id}"]`);
  await shop.waitFor({ timeout: 10_000 });
  assert.equal(await page.locator(`[data-preset="${CLIENT.id}"]`).count(), 0, "a person's own preset is among the workspace's");
  assert.match(await page.getByRole('row').filter({ has: page.locator(`[data-preset="${DEFAULTED.id}"]`) }).innerText(), /Default for new hubs/u);

  // Check 3: renamed and withdrawn, under the version read - each from the row's menu, by its dialog.
  await page.getByRole('button', { name: 'More for Weekly shop' }).click();
  await page.getByRole('menuitem', { name: 'Rename…' }).click();
  const renaming = page.locator('dialog[open]');
  await renaming.getByRole('textbox', { name: 'Name' }).fill('Big shop');
  await renaming.getByRole('button', { name: 'Rename' }).last().click();
  await page.waitForTimeout(300);
  const renamed = written.find((write) => write.method === 'PATCH' && write.path === `/presets/${SHOP.id}`);
  assert.deepEqual(renamed?.body, { name: 'Big shop' });
  assert.equal(renamed?.ifMatch, '"2"');
  await page.waitForFunction(() => document.querySelector('dialog[open]') === null, null, { timeout: 5_000 });
  await page.getByRole('button', { name: 'More for Weekly shop' }).click();
  await page.getByRole('menuitem', { name: 'Withdraw…' }).click();
  const withdrawing = page.locator('dialog[open]');
  await withdrawing.locator('[data-withdraw-preset]').waitFor({ timeout: 5_000 });
  await withdrawing.getByRole('button', { name: 'Withdraw', exact: true }).last().click();
  await page.waitForTimeout(300);
  assert.ok(written.some((write) => write.method === 'DELETE' && write.path === `/presets/${SHOP.id}`), 'the withdrawal was not sent');
  await page.waitForFunction(() => document.querySelector('dialog[open]') === null, null, { timeout: 5_000 });

  // The default's withdrawal is unavailable, with its reason, and sends nothing.
  await page.getByRole('button', { name: 'More for Household' }).click();
  const withdrawDefault = page.getByRole('menuitem', { name: /Withdraw…/u });
  assert.equal(await withdrawDefault.getAttribute('aria-disabled'), 'true', "the default's withdrawal is offered");
  await withdrawDefault.click({ force: true });
  const reason = await withdrawDefault.evaluate((item) => document.getElementById(item.getAttribute('aria-describedby') ?? '')?.textContent ?? '');
  assert.ok(reason.includes('New hubs start from this preset'), `the reason reads ${JSON.stringify(reason)}`);
  assert.ok(!written.some((write) => write.path === `/presets/${DEFAULTED.id}`), "the default's withdrawal was sent");
  await page.keyboard.press('Escape');

  // Check 4 on the workspace screen's *New hubs* (page-system §9.1), saved by its bar: the default
  // chosen - a workspace preset by id, Hubtask's by key.
  await page.goto(`${served.origin}/administration/workspace/new-hubs`);
  const defaultSelect = page.getByLabel('A new hub starts from');
  await defaultSelect.waitFor({ timeout: 15_000 });
  assert.equal(await defaultSelect.locator(`option[value="${CRAFT.id}"]`).count(), 0, "the installation's preset is offered as the workspace's default");
  const save = page.getByRole('button', { name: 'Save', exact: true });
  await choose(defaultSelect, SHOP.id);
  await save.click();
  await page.waitForTimeout(300);
  await choose(defaultSelect, 'FLOW');
  await save.click();
  await page.waitForTimeout(300);
  const defaults = written.filter((write) => write.path === '/tenant/structure').map((write) => write.body);
  assert.deepEqual(defaults, [{ default_preset_id: SHOP.id }, { default_preset: 'FLOW' }]);

  // Check 4: a lock, the whole set sent with the field's lock kept; the installation's is not the workspace's.
  // The nine settings are one field named by its row (design-system.md §4).
  const locks = page.locator('[data-presets-locks]').getByRole('button', { name: /^Locks/u });
  assert.equal(await locks.getAttribute('aria-haspopup'), 'listbox', 'the locks are not one field named by its row');
  await locks.click();
  const lockList = page.getByRole('listbox', { name: 'Locks' });
  await lockList.waitFor({ timeout: 5_000 });
  assert.equal(await lockList.getByRole('option', { name: 'Success', exact: true }).getAttribute('aria-disabled'), 'true', "the installation's lock can be lifted");
  await lockList.getByRole('option', { name: 'Views', exact: true }).click();
  await page.keyboard.press('Escape');
  await lockList.waitFor({ state: 'detached', timeout: 5_000 });
  assert.match(await focused(page), /^button "Locks /u, 'closing the list left focus elsewhere');
  assert.ok((await chipsOf(locks)).includes('Views'), 'the field does not name the lock chosen');
  await save.click();
  await page.waitForTimeout(300);
  const locked = written.filter((write) => write.path === '/tenant/structure').at(-1);
  assert.deepEqual(locked?.body, { locks: ['views', 'fields.TASK.DUE_DATE'] });
  assert.deepEqual(failures, []);
});

test('chromium: Save from a hub - a Dialog M saving the hub for the workspace (check 1)', async (t) => {
  const browser = await sharedChromium(t);
  const { context, page, failures, written } = await as(browser, 'OWNER');
  t.after(() => context.close());
  await page.goto(`${served.origin}/administration/templates?tab=presets`);
  await page.getByRole('button', { name: 'Save from a hub' }).first().click();
  const dialog = page.locator('dialog[open]');
  await dialog.locator('[data-save-hub]').waitFor({ timeout: 10_000 });
  assert.equal(await dialog.getAttribute('data-size'), 'm');
  await choose(dialog.getByRole('combobox', { name: 'Hub' }), SHAPE_HUB.id);
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Our product team');
  await dialog.getByRole('button', { name: 'Save preset' }).last().click();
  await page.waitForFunction(() => document.querySelector('dialog[open]') === null, null, { timeout: 5_000 });
  const saved = written.find((write) => write.method === 'POST' && write.path === '/presets');
  assert.deepEqual(saved?.body, { name: 'Our product team', origin: 'WORKSPACE', container_id: SHAPE_HUB.id });
  assert.deepEqual(failures, []);
});

test("chromium: a member reaches no Presets screen", async (t) => {
  const browser = await sharedChromium(t);
  const { context, page, written } = await as(browser, 'MEMBER');
  t.after(() => context.close());
  await page.goto(`${served.origin}/administration/templates?tab=presets`);
  await page.waitForTimeout(1500);
  assert.equal(await page.locator('[data-presets-saved]').count(), 0, 'a member is shown the workspace\'s presets to change');
  assert.ok(!written.some((write) => write.path.startsWith('/presets') || write.path === '/tenant/structure'));
});

// The locks' list opened where its row stands near the middle of a short screen (anchor.ts, the
// shrunk fallback): at 1280×720 it covers neither the field nor runs past the viewport, End
// focuses an option the reader sees, and the page does not scroll.
test('chromium: 1280×720 - the locks open beside their field, inside the screen', async (t) => {
  const browser = await sharedChromium(t);
  const { context, page } = await as(browser, 'OWNER');
  t.after(() => context.close());
  await page.setViewportSize({ width: 1280, height: 720 });
  await page.goto(`${served.origin}/administration/workspace/new-hubs`);
  const locks = page.locator('[data-presets-locks]').getByRole('button', { name: /^Locks/u });
  await locks.waitFor({ timeout: 15_000 });
  await locks.scrollIntoViewIfNeeded();
  await locks.focus();
  await page.keyboard.press('Enter');
  await page.getByRole('listbox').waitFor({ timeout: 5_000 });
  assert.deepEqual(await openBeside(page), { coversField: false, insideViewport: true, endFocusesVisibleOption: true, behindScrolled: 0 });
});

// The locks are named alike wherever the reader meets them: the field by its row, the list's
// popover at 1280 and its sheet at 390 by the same words.
for (const width of [1280, 390]) {
  test(`chromium: ${width} px - the locks' list is called what their field is called`, async (t) => {
    const browser = await sharedChromium(t);
    const { context, page } = await as(browser, 'OWNER', { width });
    t.after(() => context.close());
    await page.goto(`${served.origin}/administration/workspace/new-hubs`);
    const locks = page.locator('[data-presets-locks]').getByRole('button', { name: /^Locks/u });
    await locks.waitFor({ timeout: 15_000 });
    await locks.scrollIntoViewIfNeeded();
    await locks.click();
    await page.getByRole('listbox').waitFor({ timeout: 5_000 });
    assert.equal(await page.getByRole('dialog', { name: 'Locks', exact: true }).count(), 1, 'the list is called otherwise than its field');
  });
}
