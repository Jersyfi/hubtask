// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The level editor at Administration → How we work → Levels (scene #s3): UC-WRK-47 checks 2, 3,
// 15 and 16. A level is inserted between two others with only the shapes the rank allows there;
// the refusals name their levels by name, never by key; a system level moves only within its
// shape; under the release gate the page says why at its top and Add level is disabled with its
// reason as text; where Own levels is not in use the editor is not offered; a person without the
// right to shape reads the levels and is offered no control (P-05). *New type* picks one of the
// workspace's levels by its name, in rank order, and sends that level.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { HUB, MANIFEST } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const level = (key, shape, extra = {}) => ({
  key, shape, system: false, name: key[0].toUpperCase() + key.slice(1), plural_name: null, translations: {}, icon: 'flag',
  rank: 0, children: [], standalone: false, nests: 0, board: false, hub_id: null, archived: false, version: 1, ...extra,
});
const system = (key, shape, icon) => level(key, shape, { system: true, name: null, icon, version: 0 });
const SYSTEM = [system('task', 'TASK', 'task'), system('work_package', 'WORK_PACKAGE', 'work-package'), system('activity', 'ACTIVITY', 'activity')];
const option = (name, on) => ({
  module: 'WORKFLOWS', option: name, setting: `module.workflows.${name}`, kind: 'CHOICE', collection: false, standard: false,
  needs: [], value: on ? 'ON' : 'OFF', on, source: 'WORKSPACE',
});
const problem = (code, params) => ({
  status: 409, contentType: 'application/problem+json',
  json: { type: 'about:blank', title: code, status: 409, code: 'conflict', detail_code: code, params },
});

/** A walk of the editor over a list the walk keeps, with Own levels on or off and the gate open or not. */
async function editor(t, { ownLevels = true, waiting = false, permissions, answer = () => undefined, width, height, isMobile, path = '/administration/levels' } = {}) {
  const browser = await sharedChromium(t);
  const levels = [level('epic', 'TASK', { standalone: true }), ...SYSTEM];
  const walk = await productWalk(browser, {
    modules: ['WORKFLOWS'], width, height, isMobile,
    manifest: permissions ? { workspace_permissions: permissions } : {},
    answer: (method, path, query, body) => {
      const own = answer(method, path, body, levels);
      if (own) return own;
      if (path === '/levels' && method === 'GET') {
        const shown = levels.filter((each) => each.hub_id === null || each.hub_id === query.get('hub_id'));
        return { json: { data: shown.map((each, rank) => ({ ...each, rank })), release_waiting: waiting } };
      }
      if (path === '/tenant/modules/WORKFLOWS/options' && method === 'GET') return { json: { data: [option('own_levels', ownLevels), option('drafts', true)] } };
      if (path === '/levels' && method === 'POST') {
        const made = level(body.key, body.shape, { name: body.name, icon: body.icon, standalone: body.standalone, hub_id: body.hub_id ?? null });
        levels.splice(body.position, 0, made);
        return { status: 201, json: made };
      }
      return undefined;
    },
  });
  t.after(walk.close);
  await walk.page.goto(`${served.origin}${path}`);
  return walk;
}

test('chromium: a level is inserted between two others with the shapes the rank allows there (UC-WRK-47 checks 2 and 3)', async (t) => {
  const { page, written, errors } = await editor(t);
  const table = page.getByRole('table', { name: 'Levels' });
  await table.getByRole('row').filter({ hasText: 'Epic' }).waitFor({ timeout: 10_000 });
  assert.deepEqual(
    (await table.getByRole('row').filter({ has: page.getByRole('cell') }).evaluateAll((rows) => rows.map((row) => row.cells[1].innerText))).map((text) => text.toLowerCase()),
    ['epic', 'task\nhubtask\'s own', 'work package\nhubtask\'s own', 'activity\nhubtask\'s own'],
    'the levels in rank order, the system ones marked',
  );
  // The navigation offers the page under How we work, after Workflows.
  const nav = page.getByRole('link', { name: 'Levels', exact: true });
  await nav.waitFor({ timeout: 5_000 });

  // Below Task the rank allows Work and Part: Task is a Work level, Work package a Part one. By the
  // keyboard: the row's ⋯ menu inserts, and the new name field takes the focus.
  await table.getByRole('row').filter({ hasText: 'Task' }).getByRole('button', { name: 'More for Task' }).focus();
  await page.keyboard.press('Enter');
  const below = page.getByRole('menuitem', { name: 'Insert a level below' });
  await below.waitFor({ timeout: 5_000 });
  await below.focus();
  await page.keyboard.press('Enter');
  const newName = table.getByRole('textbox', { name: 'Name of the new level' });
  await newName.waitFor({ timeout: 5_000 });
  const isFocused = await page.waitForFunction((field) => field === document.activeElement, await newName.elementHandle(), { timeout: 3_000 }).then(() => true, () => false);
  assert.equal(isFocused, true, 'the new name field takes the focus');
  const shape = table.getByRole('combobox', { name: 'Shape' });
  assert.deepEqual(await shape.locator('option').allInnerTexts(), ['Work', 'Part']);
  await page.keyboard.type('Story');
  await shape.selectOption({ label: 'Work' });
  await table.getByRole('button', { name: 'Add here' }).click();

  await table.getByRole('row').filter({ hasText: 'Story' }).waitFor({ timeout: 5_000 });
  const sent = written.find((each) => each.method === 'POST' && each.path === '/levels');
  assert.deepEqual(sent?.body, { key: 'story', name: 'Story', shape: 'TASK', icon: 'task', position: 2, standalone: false, nests: 0, board: false });
  assert.equal(await table.getByRole('row').nth(3).getByRole('cell').first().innerText(), '3', 'Story stands third');
  assert.deepEqual(errors(), []);
});

// The levels are drawn as every list of records in the settings is: the same head, rows and hover
// as the Entry types beside them.
test('chromium: the levels table looks as the Entry types table does', async (t) => {
  const { page, errors } = await editor(t);
  const look = async (name) => {
    const table = page.getByRole('table', { name, exact: true });
    await table.getByRole('row').nth(1).waitFor({ timeout: 10_000 });
    return table.evaluate((element) => {
      const of = (node, ...keys) => Object.fromEntries(keys.map((key) => [key, getComputedStyle(node)[key]]));
      const head = element.querySelector('th');
      const cell = element.querySelector('tbody td');
      return {
        head: of(head, 'fontSize', 'fontWeight', 'textTransform', 'color', 'backgroundColor', 'paddingInlineStart'),
        cell: of(cell, 'paddingInlineStart', 'borderBlockEndWidth', 'borderBlockEndColor'),
        table: of(element, 'borderCollapse'),
      };
    });
  };
  const levels = await look('Levels');
  await page.goto(page.url().replace('/administration/levels', '/administration/types'));
  const types = await look('Entry types');
  assert.deepEqual(levels, types, 'the levels table is drawn otherwise than the Entry types table');
  assert.deepEqual(errors(), []);
});

// A tablet keeps the types a level offers; only a phone's row leaves them out.
test('chromium: 768 × 1024, the levels table keeps its Types column', async (t) => {
  const { page, errors } = await editor(t, { width: 768, height: 1024 });
  const table = page.getByRole('table', { name: 'Levels', exact: true });
  await table.getByRole('row').nth(1).waitFor({ timeout: 10_000 });
  assert.equal(await table.getByRole('columnheader', { name: 'Types on it' }).isVisible(), true, 'the Types column is hidden on a tablet');
  assert.deepEqual(errors(), []);
});

test('chromium: the refusals name their rule and their levels by name, never by key (UC-WRK-47 checks 3 and 15)', async (t) => {
  let refusal;
  const { page, written } = await editor(t, {
    answer: (method, path) => (method === 'POST' && path === '/levels' && refusal ? refusal : undefined),
  });
  const table = page.getByRole('table', { name: 'Levels' });
  await table.getByRole('row').filter({ hasText: 'Epic' }).waitFor({ timeout: 10_000 });

  refusal = problem('levels.shape_order', { level: 'work_package', child_level: 'epic' });
  await page.getByRole('button', { name: 'Add level' }).click();
  await table.getByRole('textbox', { name: 'Name of the new level' }).fill('Phase');
  await table.getByRole('button', { name: 'Add here' }).click();
  await page.getByText('Epic cannot stand under Work package', { exact: false }).waitFor({ timeout: 5_000 });
  assert.equal(await page.getByText('work_package', { exact: false }).count(), 0, 'a key is shown');

  refusal = problem('levels.key_taken', { key: 'phase' });
  await table.getByRole('button', { name: 'Add here' }).click();
  await page.getByText('A level or a type with the key phase already exists', { exact: false }).waitFor({ timeout: 5_000 });
  assert.equal(written.filter((each) => each.method === 'POST' && each.path === '/levels').length, 2);

  // A system level moves only within its shape: Task has Work package below it.
  await table.getByRole('row').filter({ hasText: 'Task' }).getByRole('button', { name: 'More for Task' }).click();
  const down = page.getByRole('menuitem', { name: 'Move down' });
  assert.equal(await down.getAttribute('aria-disabled'), 'true');
  // The menu says a reason at its item (design-system.md §4, case 2), as its description.
  assert.match(await down.evaluate((item) => document.getElementById(item.getAttribute('aria-describedby') ?? '')?.textContent ?? ''), /moves only among the levels of its own shape/);
  await down.click({ force: true });
  assert.equal(written.filter((each) => each.method === 'PATCH').length, 0, 'a refused move was sent');
});

test('chromium: before the next update the page says why and Add level waits, the levels readable (UC-WRK-47 check 16)', async (t) => {
  const { page, written } = await editor(t, { waiting: true });
  await page.getByText('Own levels arrive with the next update').waitFor({ timeout: 10_000 });
  const table = page.getByRole('table', { name: 'Levels' });
  assert.equal(await table.getByRole('row').count(), 5, 'the head and the four levels');
  const add = page.getByRole('button', { name: 'Add level' });
  assert.equal(await add.getAttribute('aria-disabled'), 'true');
  // The reason is text beside the button, not a tooltip.
  assert.ok(await page.getByText('Adding a level waits for the next update of this installation.', { exact: false }).filter({ visible: true }).isVisible());
  assert.equal(await table.getByRole('button', { name: /^More for/ }).count(), 0, 'a row offers a change');
  await add.click({ force: true });
  assert.equal(await table.getByRole('textbox').count(), 0, 'a disabled Add level opened the insert row');
  assert.equal(written.filter((each) => each.path.startsWith('/levels')).length, 0, 'a level was written');
});

test('chromium: where Own levels is not in use the editor is not offered (UC-WRK-47 check 2)', async (t) => {
  const { page } = await editor(t, { ownLevels: false });
  await page.getByText('Own levels is not in use').waitFor({ timeout: 10_000 });
  assert.equal(await page.getByRole('table', { name: 'Levels' }).count(), 0);
  assert.equal(await page.getByRole('link', { name: 'Levels', exact: true }).count(), 0, 'the navigation offers the editor');
  await page.getByRole('link', { name: 'Workflows', exact: true }).first().waitFor({ timeout: 5_000 });
});

test('chromium: a person without the right to shape reads the levels and is offered no control (P-05)', async (t) => {
  const permissions = MANIFEST.workspace_permissions.filter((each) => each !== 'STRUCTURE');
  const { page } = await editor(t, { permissions });
  const table = page.getByRole('table', { name: 'Levels' });
  await table.getByRole('row').filter({ hasText: 'Epic' }).waitFor({ timeout: 10_000 });
  assert.equal(await page.getByRole('button', { name: 'Add level' }).count(), 0);
  assert.equal(await table.getByRole('button').count(), 0, 'a row offers a control');
});

test('chromium: at 390×844 the levels and the insert row fit the phone', async (t) => {
  const { page } = await editor(t, { width: 390, height: 844, isMobile: true });
  const table = page.getByRole('table', { name: 'Levels' });
  await table.getByRole('row').filter({ hasText: 'Epic' }).waitFor({ timeout: 10_000 });
  await page.getByRole('button', { name: 'Add level' }).click();
  await table.getByRole('textbox', { name: 'Name of the new level' }).waitFor({ timeout: 5_000 });
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  assert.equal(overflow, 0, 'the page scrolls sideways');
});

test('chromium: a hub adds a level of its own beside the workspace\'s, which it reads and does not change (UC-WRK-47 check 2)', async (t) => {
  const { page, written, errors } = await editor(t, { path: `/hubs/${HUB.id}/settings` });
  const section = page.getByRole('link', { name: 'Levels', exact: true }).or(page.getByRole('button', { name: 'Levels', exact: true }));
  await page.getByRole('link', { name: 'Templates and presets' }).or(page.getByRole('button', { name: 'Templates and presets' })).first().waitFor({ timeout: 10_000 });
  assert.equal(await section.count(), 1, 'the hub\'s settings offer no levels');
  await section.click();
  const table = page.getByRole('table', { name: 'Levels' });
  await table.getByRole('row').filter({ hasText: 'Epic' }).waitFor({ timeout: 10_000 });
  await page.getByText('A level added here belongs to this hub alone', { exact: false }).waitFor({ timeout: 5_000 });
  // The workspace's levels stand in the rank, read-only here: no menu and no panel.
  assert.equal(await table.getByRole('button', { name: /^More for/ }).count(), 0, 'a workspace level offers a change in a hub');

  await page.getByRole('button', { name: 'Add level' }).click();
  await table.getByRole('textbox', { name: 'Name of the new level' }).fill('Chore');
  await table.getByRole('combobox', { name: 'Shape' }).selectOption({ label: 'Step' });
  await table.getByRole('button', { name: 'Add here' }).click();

  const row = table.getByRole('row').filter({ hasText: 'Chore' });
  await row.waitFor({ timeout: 5_000 });
  const sent = written.find((each) => each.method === 'POST' && each.path === '/levels');
  assert.equal(sent?.body.hub_id, HUB.id, 'the level was not added for the hub');
  assert.match(await row.innerText(), /this hub's own/i);
  assert.equal(await row.getByRole('button', { name: 'More for Chore' }).count(), 1, 'the hub\'s own level offers no change');
  // Its panel says whose answer it holds: the hub's, not the workspace's.
  await row.getByRole('button', { name: 'Chore', exact: true }).click();
  await page.getByText('Shape', { exact: true }).first().waitFor({ timeout: 5_000 });
  assert.equal(await page.getByText('This hub\'s answer — a collection\'s ladder may decide differently for its place').count(), 1, 'the panel names the hub\'s answer');
  assert.equal(await page.getByText('The workspace\'s answer', { exact: false }).count(), 0);
  assert.deepEqual(errors(), []);
});

test('chromium: a hub\'s settings offer no levels where Own levels is not in use (UC-WRK-47 check 2)', async (t) => {
  const { page } = await editor(t, { ownLevels: false, path: `/hubs/${HUB.id}/settings` });
  await page.getByRole('link', { name: 'Templates and presets' }).or(page.getByRole('button', { name: 'Templates and presets' })).first().waitFor({ timeout: 10_000 });
  assert.equal(await page.getByRole('link', { name: 'Levels', exact: true }).or(page.getByRole('button', { name: 'Levels', exact: true })).count(), 0, 'the hub offers a level editor');
});

/** The editor with Story under Epic and a step level of the workspace's own, Check. */
const withStory = (t) => editor(t, {
  answer: (method, path, body, levels) => {
    if (!levels.some((each) => each.key === 'story')) {
      levels[0].children = ['story'];
      levels.splice(1, 0, level('story', 'TASK', { children: ['check'] }));
      levels.push(level('check', 'ACTIVITY'));
    }
    return undefined;
  },
});

test('chromium: a step level\'s panel says nothing about skipping (scene #s3)', async (t) => {
  const { page } = await withStory(t);
  const table = page.getByRole('table', { name: 'Levels' });
  await table.getByRole('button', { name: 'Check', exact: true }).click();
  const step = page.getByRole('region', { name: 'Check' });
  await step.getByText('A Step level has nothing below it.').waitFor({ timeout: 5_000 });
  assert.equal(await step.getByText('Skipping is a choice', { exact: false }).count(), 0, 'a step level says nothing about skipping');
});

test('chromium: the insert row\'s Add here waits for a name and says so', async (t) => {
  const { page } = await editor(t);
  const table = page.getByRole('table', { name: 'Levels' });
  await table.getByRole('row').filter({ hasText: 'Epic' }).waitFor({ timeout: 10_000 });
  await page.getByRole('button', { name: 'Add level' }).click();
  const addHere = table.getByRole('button', { name: 'Add here' });
  assert.equal(await addHere.getAttribute('aria-disabled'), 'true');
  const reason = await addHere.evaluate((button) => (button.getAttribute('aria-describedby') ?? '').split(' ').map((id) => document.getElementById(id)?.textContent ?? '').join(' ').trim());
  assert.equal(reason, 'Give the new level a name first.');
});

test('chromium: a level\'s panel says its switches for the level, the switch after its words (scene #s3)', async (t) => {
  const { page } = await withStory(t);
  const table = page.getByRole('table', { name: 'Levels' });
  await table.getByRole('button', { name: 'Story', exact: true }).click();
  const panel = page.getByRole('region', { name: 'Story' });
  await panel.getByRole('switch', { name: 'May stand without a parent' }).waitFor({ timeout: 5_000 });
  assert.equal(await panel.getByText('Story without Epic above it is allowed.').count(), 1, 'the hint is said for the level');
  assert.equal(await panel.getByText('Story under Story. Depth: —').count(), 1);
  const alone = panel.getByRole('switch', { name: 'May stand without a parent' });
  const label = panel.getByText('May stand without a parent', { exact: true });
  assert.ok((await alone.boundingBox()).x > (await label.boundingBox()).x, 'the switch stands after its label, as the scene draws it');
  assert.equal(await panel.getByText('Skipping is a choice', { exact: false }).count(), 1, 'a work level says how skipping works');
});

test('chromium: the palette finds Levels before the administration was opened (UC-WRK-47 check 2)', async (t) => {
  const { page } = await editor(t, { path: '/' });
  await page.getByRole('main').waitFor({ timeout: 10_000 });
  await page.evaluate(() => (document.activeElement instanceof HTMLElement ? document.activeElement.blur() : undefined));
  await page.keyboard.press('Control+k');
  await page.getByRole('listbox').first().waitFor({ timeout: 5_000 });
  await page.keyboard.type('Levels');
  const found = await page.getByRole('option').filter({ hasText: 'Levels' }).filter({ hasText: 'Administration' }).first().waitFor({ timeout: 5_000 }).then(() => true, () => false);
  assert.equal(found, true, 'the palette offers Levels');
});

test('chromium: New type picks one of the workspace\'s levels by its name, in rank order, and sends it (scene #s3, UC-FLW-01 check 1)', async (t) => {
  const { page, written, errors } = await editor(t, {
    path: '/administration/types',
    answer: (method, path, body) => (path === '/entry-types' && method === 'POST'
      ? { status: 201, json: { system: false, completable: true, workflow: false, record: false, schedulable: true, estimable: false, allowed_children: [], position: 1, archived: false, version: 1, translations: {}, ...body } }
      : undefined),
  });
  await page.getByRole('main').getByRole('button', { name: 'New type', exact: true }).first().click();
  const dialog = page.getByRole('dialog', { name: 'New type' });
  const level = dialog.getByRole('combobox', { name: 'Level' });
  await level.locator('option', { hasText: 'Epic' }).waitFor({ state: 'attached', timeout: 10_000 });
  assert.deepEqual(await level.locator('option').allInnerTexts(), ['Epic', 'Task', 'Work package', 'Activity'], 'the levels by name, in rank order');

  await level.selectOption({ label: 'Epic' });
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Theme');
  await dialog.getByRole('button', { name: 'Create' }).click();
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  const sent = written.find((each) => each.method === 'POST' && each.path === '/entry-types');
  assert.equal(sent?.body.level, 'TASK', 'the type is not of the level\'s shape');
  assert.equal(sent?.body.level_key, 'epic', 'the type does not sit on the level chosen');
  assert.deepEqual(errors(), []);
});

test('chromium: New type on a system level sends its shape alone (scene #s3)', async (t) => {
  const { page, written } = await editor(t, {
    path: '/administration/types',
    answer: (method, path, body) => (path === '/entry-types' && method === 'POST'
      ? { status: 201, json: { system: false, completable: true, workflow: false, record: false, schedulable: true, estimable: false, allowed_children: [], position: 1, archived: false, version: 1, translations: {}, ...body } }
      : undefined),
  });
  await page.getByRole('main').getByRole('button', { name: 'New type', exact: true }).first().click();
  const dialog = page.getByRole('dialog', { name: 'New type' });
  const level = dialog.getByRole('combobox', { name: 'Level' });
  await level.locator('option', { hasText: 'Epic' }).waitFor({ state: 'attached', timeout: 10_000 });
  await level.selectOption({ label: 'Work package' });
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Checklist');
  await dialog.getByRole('button', { name: 'Create' }).click();
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  const sent = written.find((each) => each.method === 'POST' && each.path === '/entry-types');
  assert.equal(sent?.body.level, 'WORK_PACKAGE');
  assert.equal('level_key' in (sent?.body ?? {}), false, 'a system level was named by its key');
});
