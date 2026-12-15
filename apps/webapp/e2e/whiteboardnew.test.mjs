// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// One way to make a board (`specification-client.md` §12.1, §12.2): *Create*, the home and
// *Contents* open the same sheet; an empty board is named after the day and opens with its name
// ready to be typed over; the workspace's templates come before the shipped ones and a board made
// from one names it; a German interface puts German words; with the module off nothing of it is
// offered. UC-CNV-01 checks 12 and 26, UC-CNV-04 checks 13 and 14, UC-CNV-10 check 8, UC-CNV-12 check 2.
//
// Chromium only: what this asserts is the rendered sheet and the request that left.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { choose } from './choose.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, COLLECTION, HUB, MANIFEST, WORKSPACE, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const MADE = '01a0e2e0-0000-7000-8000-0000000047a1';
const OLD = '01a0e2e0-0000-7000-8000-0000000047a2';
const OWN = [
  { id: '01a0e2e0-0000-7000-8000-0000000047b1', name: 'Release planning', description: 'Goals, risks, dates', element_count: 1, created_by: ACCOUNT.id, created_at: '2026-11-20T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-11-20T09:00:00Z', version: 1 },
  { id: '01a0e2e0-0000-7000-8000-0000000047b2', name: 'Sprint retro', description: '', element_count: 1, created_by: ACCOUNT.id, created_at: '2026-11-21T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-11-21T09:00:00Z', version: 1 },
];
const ON = [...(MANIFEST.modules_on ?? []).filter((each) => each !== 'WHITEBOARD'), 'WHITEBOARD'];
const OFF = ON.filter((each) => each !== 'WHITEBOARD');

function varUint(n) {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
}
// An empty live document: its update, then its state vector, which a writer answers.
const EMPTY_DRAWING = [Buffer.from([0, 1, ...varUint(2), 0, 0]), Buffer.from([0, 0, 1, 0])];

/** A signed-in tab; every make of a board is answered and written down. */
async function as(browser, { path, locale = 'en', workspaceLocale = 'en', modulesOn = ON, own = [], width = 1280, hubs = [HUB], role, hubModulesOn = modulesOn, isLiveHeld = false, seen = ACCOUNT.products_seen } = {}) {
  const { context, page, failures } = await signedIn(browser, width, 860);
  const made = [];
  const reads = [];
  let title = '';
  // Where a walk holds the live document back, it arrives once the walk lets it.
  let letLive = () => {};
  const live = isLiveHeld ? new Promise((resolve) => (letLive = resolve)) : Promise.resolve();
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => { void live.then(() => { for (const message of EMPTY_DRAWING) ws.send(message); }); });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const request = route.request();
    const at = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    const method = request.method();
    if (at === '/accounts/me' && method === 'GET') return route.fulfill({ json: { ...ACCOUNT, locale, products_seen: seen } });
    if (at === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, modules_on: modulesOn } });
    if (at === '/tenant' && method === 'GET') return route.fulfill({ json: { ...WORKSPACE, default_locale: workspaceLocale } });
    if (/^\/containers\/[^/]+\/modules$/.test(at) && method === 'GET') return route.fulfill({ json: { modules_on: hubModulesOn } });
    if (at === '/containers' && new URL(request.url()).searchParams.get('type') === 'HUB' && hubs.length > 1) return route.fulfill({ json: { data: hubs, page: { next_cursor: null, has_more: false } } });
    // The reader's role in every hub and at the workspace, where a walk names one.
    if (at === '/memberships' && role) {
      const scope = new URL(request.url()).searchParams.get('scope_type');
      const rows = scope === 'TENANT' ? [{ id: 'm0', scope_type: 'TENANT', account_id: ACCOUNT.id, role }] : scope === 'HUB' ? hubs.map((hub, i) => ({ id: `m${i + 1}`, scope_type: 'HUB', scope_id: hub.id, account_id: ACCOUNT.id, role })) : [];
      return route.fulfill({ json: { data: rows, page: { next_cursor: null, has_more: false } } });
    }
    if (at === '/whiteboard-templates' && method === 'GET') return route.fulfill({ json: { data: own, page: { next_cursor: null, has_more: false, total: own.length } } });
    const one = own.find((each) => at === `/whiteboard-templates/${each.id}`);
    if (one) reads.push(one.id);
    if (one) return route.fulfill({ json: { ...one, scene_version: 2, elements: [{ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: one.name, color_token: 'amber' }] } });
    const madeIn = hubs.find((hub) => at === `/hubs/${hub.id}/whiteboards` && method === 'POST');
    if (madeIn) {
      const body = request.postDataJSON();
      made.push({ ...body, hub: madeIn.id });
      title = body.title;
      return route.fulfill({ status: 201, json: board(body.elements ?? [], title) });
    }
    // One board stands, so the home draws its rows rather than its first-visit page.
    if (at === `/hubs/${HUB.id}/whiteboards`) return route.fulfill({ json: { data: [{ ...board([], 'Retro'), id: OLD }], page: { next_cursor: null, has_more: false } } });
    if (at === `/whiteboards/${MADE}` && method === 'GET') return route.fulfill({ json: board([], title) });
    if (at === `/whiteboards/${MADE}` && method === 'PATCH') {
      title = request.postDataJSON().title ?? title;
      return route.fulfill({ json: { ...board([], title), version: 2 } });
    }
    if (at === `/whiteboards/${MADE}/comments`) return route.fulfill({ json: { data: [] } });
    return stub(route);
  });
  await page.goto(`${served.origin}${path}`);
  return { page, context, failures, made, reads, letLive };
}

const board = (elements, title) => ({
  id: MADE, hub_id: HUB.id, title, background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(elements).length, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-11-28T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-11-28T09:00:00Z', version: 1,
});
const sheetOf = (page, name = 'What do you start with?') => page.getByRole('dialog', { name });

test('chromium: Create in a hub makes a board named after the day; its sheet offers the templates, and left empty the name is ready to be typed over (UC-CNV-01 check 12)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, made } = await as(browser, { path: `/collections/${COLLECTION.id}` });
  t.after(() => context.close());
  await page.getByRole('banner').getByRole('button', { name: 'Create' }).click();
  await page.getByRole('group', { name: 'Create' }).locator('[data-kind="whiteboard"]').first().click();
  const sheet = sheetOf(page);
  await sheet.waitFor({ timeout: 20_000 });
  assert.equal(made.length, 1, 'the board was not made at once');
  const day = new Intl.DateTimeFormat('en', { day: 'numeric', month: 'long' }).format(new Date());
  assert.equal(made[0].title, `Whiteboard, ${day}`);
  assert.ok(await sheet.getByRole('radio', { name: /^Empty/ }).isChecked(), 'blank is not the card chosen first');
  assert.ok(await sheet.getByRole('button', { name: 'Import…' }).isVisible(), 'the sheet does not offer the import');
  assert.match(await sheet.innerText(), /In the hub House/u);
  assert.equal(new URL(page.url()).search, '', 'the board keeps ?new=1 in its address');
  // One act, one name (§12.1's *Leave empty*): the sheet's head and its foot with *Empty* chosen.
  assert.equal(await sheet.getByRole('button', { name: 'Leave empty', exact: true }).count(), 2, 'the foot does not name the act as the head does');
  assert.equal(await sheet.getByRole('button', { name: 'Start empty' }).count(), 0);
  await sheet.locator('[data-board-begin]').getByRole('button', { name: 'Leave empty' }).click();
  await sheet.waitFor({ state: 'detached', timeout: 5_000 });
  const field = page.getByRole('textbox', { name: 'Title' });
  await field.waitFor({ timeout: 5_000 });
  assert.equal(await field.inputValue(), `Whiteboard, ${day}`);
  assert.ok(await field.evaluate((input) => document.activeElement === input && input.selectionStart === 0 && input.selectionEnd === input.value.length), 'the name is not chosen, ready to be typed over');
  await page.keyboard.press('Escape');
  await field.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('role')), 'application', 'Escape in the name leaves the focus on the page, not the board');
  assert.deepEqual(failures, []);
});

test('chromium: a template used on a new board before its live document arrives waits for it, then puts it (C §12.1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, letLive } = await as(browser, { path: `/collections/${COLLECTION.id}`, isLiveHeld: true });
  t.after(() => context.close());
  await page.getByRole('banner').getByRole('button', { name: 'Create' }).click();
  await page.getByRole('group', { name: 'Create' }).locator('[data-kind="whiteboard"]').first().click();
  const sheet = sheetOf(page);
  await sheet.waitFor({ timeout: 20_000 });
  await sheet.getByRole('radio', { name: /^Kanban sketch/ }).check();
  await sheet.getByRole('button', { name: 'Use “Kanban sketch”' }).click();
  // The board takes no change yet: the sheet stays, its button busy, until the live document is there.
  await page.waitForFunction(() => document.querySelector('[data-board-begin]')?.closest('dialog')?.querySelector('[aria-busy=true]'), null, { timeout: 5_000 });
  letLive();
  await sheet.waitFor({ state: 'detached', timeout: 10_000 });
  const canvas = page.getByRole('application');
  await canvas.locator('g.frame').first().waitFor({ timeout: 10_000 });
  assert.equal(await canvas.locator('g.frame').count(), 3, 'the template\'s three columns were not put');
  assert.deepEqual(failures, []);
});

test('chromium: an address that asks for a new board opens its sheet on the first visit; the product tour waits until it closes', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, made } = await as(browser, { path: '/whiteboards?new=1', seen: ACCOUNT.products_seen.filter((each) => each !== 'WHITEBOARD') });
  t.after(() => context.close());
  const sheet = sheetOf(page);
  await sheet.waitFor({ timeout: 20_000 });
  // The home takes the act out of its address once the sheet is open; the visit stays the act's.
  await page.waitForURL((url) => url.search === '');
  assert.equal(await page.getByText('Step 1 of 3').count(), 0, 'the product tour opened over the sheet');
  await page.keyboard.press('Escape');
  await sheet.waitFor({ state: 'hidden' });
  assert.equal(await page.getByText('Step 1 of 3').count(), 0, 'the product tour opened after the sheet on the same visit');
  // The next visit of the home is a home's first visit: the tour this person has not answered comes.
  await page.goto(page.url());
  await page.getByText('Step 1 of 3').waitFor({ timeout: 20_000 });
  assert.equal(made.length, 0);
  assert.deepEqual(failures, []);
});

test('chromium: a card chosen with the mouse keeps the focus, so Enter does not close the sheet; Show all gives it to the first card it shows (C §12.1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, made } = await as(browser, { path: '/whiteboards?new=1' });
  t.after(() => context.close());
  const sheet = sheetOf(page);
  await sheet.waitFor({ timeout: 20_000 });
  const focused = () => page.evaluate(() => { const at = document.activeElement; return at instanceof HTMLInputElement ? `${at.type}:${at.value}:${at.checked}` : `${at?.tagName}:${at?.textContent?.trim()}`; });
  await sheet.getByText('Mad, sad, glad', { exact: true }).click();
  assert.equal(await focused(), 'radio:RETRO_MAD_SAD_GLAD:true');
  await page.keyboard.press('Enter');
  // The dialog closes itself in the microtask after a press; by this evaluation it has.
  assert.deepEqual(await page.evaluate(() => ({ isOpen: document.querySelector('[data-board-begin]')?.closest('dialog')?.open, at: document.activeElement instanceof HTMLInputElement ? document.activeElement.value : document.activeElement?.tagName })), { isOpen: true, at: 'RETRO_MAD_SAD_GLAD' }, 'Enter after a pressed card closed the sheet or moved the focus');
  assert.equal(made.length, 0);
  await sheet.getByRole('button', { name: 'Show all 15' }).click();
  assert.equal(await focused(), 'radio:FLOWCHART:false', 'the focus did not go to the first card Show all drew');
  assert.deepEqual(failures, []);
});

test('chromium: a whiteboard made under a page is named after the day as the sheet names it, and an emptied title falls back to that name (C §12.1)', async (t) => {
  const browser = await sharedChromium(t);
  const parent = '01a0e2e0-0000-7000-8000-0000000047c1';
  const { page, context, failures, made } = await as(browser, { path: `/hubs/${HUB.id}/contents?new=whiteboard&parent=${parent}` });
  t.after(() => context.close());
  const dialog = page.getByRole('dialog', { name: /^(New whiteboard|Create under)/u });
  await dialog.waitFor({ timeout: 20_000 });
  const day = new Intl.DateTimeFormat('en', { day: 'numeric', month: 'long' }).format(new Date());
  const field = dialog.getByRole('textbox', { name: 'Title' });
  assert.equal(await field.inputValue(), `Whiteboard, ${day}`);
  // The sheet's words for the same things: *Empty* named after the day, and *Import…*.
  assert.ok(await dialog.getByRole('radio', { name: /^Empty/u }).isChecked());
  assert.match(await dialog.getByRole('radio', { name: /^Empty/u }).evaluate((radio) => radio.closest('label')?.textContent ?? ''), new RegExp(`“Whiteboard, ${day}”`, 'u'));
  assert.equal(await dialog.getByText('Import…', { exact: true }).count(), 1);
  assert.equal(await dialog.getByText('Blank', { exact: true }).count(), 0);
  await field.fill('');
  const make = dialog.getByRole('button', { name: 'Make the whiteboard' });
  assert.equal(await make.getAttribute('aria-disabled'), null, 'an empty title still refuses to make the board');
  await make.click();
  await page.waitForURL((url) => url.pathname === `/whiteboards/${MADE}`, { timeout: 10_000 });
  assert.equal(made.length, 1);
  assert.equal(made[0].title, `Whiteboard, ${day}`);
  assert.equal(made[0].parent_page_id, parent);
  assert.deepEqual(failures, []);
});

test('chromium: Enter in a new board\'s name keeps it and gives the board the focus (C §12.1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await as(browser, { path: `/whiteboards/${MADE}?new=name` });
  t.after(() => context.close());
  const field = page.getByRole('textbox', { name: 'Title' });
  await field.waitFor({ timeout: 20_000 });
  const renamed = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(`/whiteboards/${MADE}`), { timeout: 5_000 });
  await field.fill('Launch plan');
  await page.keyboard.press('Enter');
  assert.equal((await renamed).postDataJSON().title, 'Launch plan');
  await field.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('role')), 'application', 'Enter in the name leaves the focus on the page, not the board');
  assert.deepEqual(failures, []);
});

test('chromium: the workspace\'s templates stand before the shipped ones; a board made from one sends its id and takes its name (UC-CNV-12 check 2, UC-CNV-04 check 14)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, made } = await as(browser, { path: '/whiteboards?new=1', own: OWN });
  t.after(() => context.close());
  const sheet = sheetOf(page);
  await sheet.waitFor({ timeout: 20_000 });
  const groups = sheet.locator('fieldset fieldset');
  await groups.first().getByRole('radio', { name: /^Sprint retro/ }).waitFor({ timeout: 5_000 });
  assert.deepEqual(await groups.locator('legend').allTextContents(), ['In this workspace · 2', 'From Hubtask · 15']);
  assert.equal(await groups.first().getByRole('radio').count(), 3, 'blank and the two workspace templates are not the first group');
  assert.equal(await groups.nth(1).getByRole('radio').count(), 5, 'the shipped group does not start with five');
  await sheet.getByRole('button', { name: 'Show all 15' }).click();
  await groups.nth(1).getByRole('radio', { name: /^Icebreaker/ }).waitFor({ timeout: 5_000 });
  assert.equal(await groups.nth(1).getByRole('radio').count(), 15, 'the shipped group does not show all fifteen');
  assert.equal(made.length, 0, 'a board was made before the sheet was answered');
  await groups.first().getByRole('radio', { name: /^Sprint retro/ }).check();
  await sheet.getByRole('button', { name: 'Use “Sprint retro”' }).click();
  await page.waitForURL((url) => url.pathname === `/whiteboards/${MADE}`, { timeout: 5_000 });
  assert.equal(made.length, 1);
  assert.equal(made[0].template_id, OWN[1].id);
  assert.equal(made[0].title, 'Sprint retro');
  assert.equal(made[0].elements, undefined, 'the client sent objects the server takes from the template');
  assert.deepEqual(failures, []);
});

test('chromium: a German interface puts a template\'s words in German, from the home\'s card through the sheet (UC-CNV-10 check 8, UC-CNV-04 check 13)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, made } = await as(browser, { path: '/whiteboards', locale: 'de' });
  t.after(() => context.close());
  await page.waitForFunction(() => document.documentElement.lang === 'de', null, { timeout: 15_000 });
  const card = page.locator('[data-boards-templates] [data-board-start=BRAINSTORM] button');
  await card.waitFor({ timeout: 20_000 });
  await card.click();
  const sheet = sheetOf(page, 'Womit beginnst du?');
  await sheet.waitFor({ timeout: 5_000 });
  assert.ok(await sheet.getByRole('radio', { name: /^Brainstorming/ }).isChecked(), 'the card pressed is not the one chosen');
  await sheet.getByRole('radio', { name: /^Kanban-Skizze/ }).check();
  await sheet.getByRole('button', { name: '„Kanban-Skizze“ verwenden' }).click();
  await page.waitForURL((url) => url.pathname === `/whiteboards/${MADE}`, { timeout: 5_000 });
  assert.equal(made[0].title, 'Kanban-Skizze');
  assert.deepEqual(made[0].elements.filter((e) => e.kind === 'FRAME').map((e) => e.text), ['Offen', 'In Arbeit', 'Erledigt']);
  assert.deepEqual(failures, []);
});

test('chromium: the empty card names the board as it is stored, in the workspace\'s language where the account has none (C §12.1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, made } = await as(browser, { path: '/whiteboards?new=1', locale: null, workspaceLocale: 'de' });
  t.after(() => context.close());
  const sheet = sheetOf(page);
  await sheet.waitFor({ timeout: 20_000 });
  const day = new Intl.DateTimeFormat('de', { day: 'numeric', month: 'long' }).format(new Date());
  await sheet.getByRole('radio', { name: new RegExp(`^Empty.*Whiteboard, ${day}`, 'u') }).waitFor({ timeout: 5_000 });
  await sheet.getByRole('button', { name: 'Leave empty' }).last().click();
  await page.waitForURL((url) => url.pathname === `/whiteboards/${MADE}`, { timeout: 5_000 });
  assert.equal(made[0].title, `Whiteboard, ${day}`, 'the board is not named as its card said');
  assert.deepEqual(failures, []);
});

test('chromium: Create outside a hub offers a whiteboard; its sheet names the hub it is made in (C §12.1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, made } = await as(browser, { path: '/profile' });
  t.after(() => context.close());
  await page.getByRole('banner').getByRole('button', { name: 'Create' }).click();
  await page.getByRole('group', { name: 'Create' }).locator('[data-kind="whiteboard"]').first().click();
  const sheet = sheetOf(page);
  await sheet.waitFor({ timeout: 20_000 });
  await sheet.getByText('In the hub House').waitFor({ timeout: 10_000 });
  assert.equal(made.length, 0, 'a board was made before the sheet was answered');
  await sheet.getByRole('button', { name: 'Leave empty' }).last().click();
  await page.waitForURL((url) => url.pathname === `/whiteboards/${MADE}`, { timeout: 5_000 });
  assert.match(made[0].title, /^Whiteboard, /u);
  await page.getByRole('textbox', { name: 'Title' }).waitFor({ timeout: 5_000 });
  assert.equal(await sheetOf(page).count(), 0, 'a board made from an answered sheet asked again');
  assert.deepEqual(failures, []);
});

test('chromium: Create outside a hub asks which hub where several let the reader write; the board is made in the one chosen (C §12.1)', async (t) => {
  const browser = await sharedChromium(t);
  const GARDEN = { ...HUB, id: '01a0e2e0-0000-7000-8000-0000000047c1', name: 'Garden', order_key: 'a1' };
  const { page, context, failures, made } = await as(browser, { path: '/profile', hubs: [HUB, GARDEN], role: 'OWNER' });
  t.after(() => context.close());
  await page.getByRole('banner').getByRole('button', { name: 'Create' }).click();
  await page.getByRole('group', { name: 'Create' }).locator('[data-kind="whiteboard"]').first().click();
  const sheet = sheetOf(page);
  const hub = sheet.getByRole('combobox', { name: 'Hub' });
  await hub.waitFor({ timeout: 20_000 });
  assert.equal(await sheet.getByText(/^In the hub /u).count(), 0, 'one hub is named where the reader chooses among several');
  await choose(hub, { label: 'Garden' });
  await sheet.getByRole('button', { name: 'Leave empty' }).last().click();
  await page.waitForURL((url) => url.pathname === `/whiteboards/${MADE}`, { timeout: 5_000 });
  assert.equal(made.length, 1);
  assert.equal(made[0].hub, GARDEN.id, 'the board was not made in the hub chosen');
  assert.deepEqual(failures, []);
});

test('chromium: a person who may write in no hub is told so by the sheet, which makes nothing (C §12.1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, made } = await as(browser, { path: '/whiteboards?new=1', role: 'VIEWER' });
  t.after(() => context.close());
  const sheet = sheetOf(page);
  // The paragraph, not the button's reason, which says the same in its tooltip.
  await sheet.locator('p', { hasText: 'No hub where whiteboards are on lets you write.' }).waitFor({ timeout: 20_000 });
  const primary = sheet.getByRole('button', { name: 'Leave empty' }).last();
  assert.equal(await primary.getAttribute('aria-disabled'), 'true', 'the sheet offers to make a board nowhere');
  await primary.click({ force: true });
  assert.equal(made.length, 0, 'a board was made without a hub to write in');
  assert.deepEqual(failures, []);
  // The same with a writer's role: the hub is named and the board can be made, so the sentence
  // above was the reader's role and not a hub the walk failed to give.
  const writer = await as(browser, { path: '/whiteboards?new=1', role: 'MEMBER' });
  t.after(() => writer.context.close());
  await sheetOf(writer.page).getByText('In the hub House').waitFor({ timeout: 20_000 });
  assert.equal(await sheetOf(writer.page).getByText('No hub where whiteboards are on lets you write.').count(), 0);
});

test('chromium: the address lets go of the ask once it is taken: Cancel and Create again asks again, and Back reopens no sheet (C §12.1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, made } = await as(browser, { path: '/profile' });
  t.after(() => context.close());
  const createBoard = async () => {
    await page.getByRole('banner').getByRole('button', { name: 'Create' }).click();
    await page.getByRole('group', { name: 'Create' }).locator('[data-kind="whiteboard"]').first().click();
  };
  await createBoard();
  const sheet = sheetOf(page);
  await sheet.getByText('In the hub House').waitFor({ timeout: 20_000 });
  await page.waitForURL((url) => url.pathname === '/whiteboards' && url.search === '', { timeout: 5_000 });
  await sheet.getByRole('button', { name: 'Cancel' }).last().click();
  await sheet.waitFor({ state: 'detached', timeout: 5_000 });
  await createBoard();
  await sheet.getByText('In the hub House').waitFor({ timeout: 10_000 });
  await sheet.getByRole('button', { name: 'Leave empty' }).last().click();
  await page.waitForURL((url) => url.pathname === `/whiteboards/${MADE}` && url.search === '', { timeout: 5_000 });
  assert.equal(made.length, 1);
  await page.getByRole('textbox', { name: 'Title' }).waitFor({ timeout: 5_000 });
  await page.goBack();
  await page.waitForURL((url) => url.pathname === '/whiteboards', { timeout: 5_000 });
  await page.getByRole('heading', { level: 1 }).first().waitFor({ timeout: 10_000 });
  assert.equal(await sheetOf(page).count(), 0, 'Back reopened the sheet');
  assert.deepEqual(failures, []);
});

test('chromium: the home\'s Templates tab draws the workspace\'s templates first, then the fifteen shipped; For you counts them all (UC-CNV-12 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await as(browser, { path: '/whiteboards', own: OWN });
  t.after(() => context.close());
  const all = page.getByRole('link', { name: /^All \d+ templates/u });
  await all.waitFor({ timeout: 20_000 });
  await page.getByRole('link', { name: 'All 17 templates' }).waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[data-boards-templates] [data-board-start]').first().getAttribute('data-board-start'), `workspace:${OWN[0].id}`, 'For you does not start with the workspace\'s template');
  await all.click();
  const tiles = page.locator('[data-board-start]');
  await page.locator(`[data-board-start="workspace:${OWN[1].id}"]`).waitFor({ timeout: 10_000 });
  const starts = await tiles.evaluateAll((each) => each.map((one) => one.getAttribute('data-board-start')));
  assert.deepEqual(starts.slice(0, 2), OWN.map((each) => `workspace:${each.id}`));
  assert.equal(starts.length, 17, 'not the workspace\'s two and the fifteen shipped');
  assert.ok(starts.includes('MIND_MAP') && starts.includes('ICEBREAKER'), 'the eight new templates are missing');
  await page.locator(`[data-board-start="workspace:${OWN[0].id}"] button`).click();
  const sheet = sheetOf(page);
  await sheet.waitFor({ timeout: 5_000 });
  assert.ok(await sheet.getByRole('radio', { name: /^Release planning/u }).isChecked(), 'the card pressed is not the one chosen');
  assert.deepEqual(failures, []);
});

test('chromium: the home\'s Templates tab heads its two groups, names who made each workspace template and leads to the administration (C §12.3, scene home 4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await as(browser, { path: '/whiteboards?tab=templates', own: OWN });
  t.after(() => context.close());
  const workspace = page.getByRole('region', { name: 'In this workspace · 2' });
  await workspace.waitFor({ timeout: 20_000 });
  await page.getByRole('region', { name: 'From Hubtask · 15' }).waitFor({ timeout: 5_000 });
  assert.equal(await workspace.getByRole('link', { name: 'In the administration' }).getAttribute('href'), '/administration/whiteboards');
  await workspace.locator(`[data-board-start="workspace:${OWN[0].id}"]`).getByText('Jérôme Winkel · Goals, risks, dates').waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: the home reads in full only the workspace templates it draws, each once, though two galleries offer them', async (t) => {
  const browser = await sharedChromium(t);
  const seven = Array.from({ length: 7 }, (_, i) => ({ ...OWN[1], id: `01a0e2e0-0000-7000-8000-0000000047c${i}`, name: `Kept ${i}`, created_at: `2026-11-2${i}T09:00:00Z` }));
  const { page, context, failures, reads } = await as(browser, { path: '/whiteboards', own: seven });
  t.after(() => context.close());
  // For you's row draws five; the workspace's first five lead it. Until the workspace's list answers,
  // the row is the shipped five, drawn at once; a workspace tile draws once its read is answered.
  const drawnAll = (within, ids) => Promise.all(ids.map((id) => within.locator(`[data-board-start="workspace:${id}"] svg`).first().waitFor({ timeout: 20_000 })));
  const first = seven.slice(0, 5).map((each) => each.id);
  await drawnAll(page.locator('[data-boards-templates]'), first);
  const atRow = [...reads];
  await page.getByRole('link', { name: /^All \d+ templates/u }).click();
  await drawnAll(page.getByRole('region', { name: 'In this workspace · 7' }), seven.map((each) => each.id));
  assert.deepEqual(atRow.sort(), first.sort(), 'For you read a template it does not draw, or one twice');
  assert.deepEqual([...reads].sort(), seven.map((each) => each.id).sort(), 'a template was read twice or not at all');
  assert.deepEqual(failures, []);
});

test('chromium: the home\'s Import… makes an empty board and asks for its file (scene home 1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, made } = await as(browser, { path: '/whiteboards', own: OWN });
  t.after(() => context.close());
  await page.getByRole('button', { name: 'Import…' }).click({ timeout: 20_000 });
  await page.getByRole('dialog', { name: 'Bring a whiteboard in' }).waitFor({ timeout: 10_000 });
  assert.equal(made.length, 1, 'not one board made');
  assert.equal(made[0].hub, HUB.id);
  assert.ok(!made[0].template_id && (made[0].elements ?? []).length === 0, 'the board made for an import is not empty');
  assert.deepEqual(failures, []);
});

test('chromium: with the module off in the workspace a board\'s address says so calmly, as the whiteboards\' home does, without a refused read', async (t) => {
  const browser = await sharedChromium(t);
  for (const path of [`/whiteboards/${MADE}`, '/whiteboards']) {
    const { page, context, failures } = await as(browser, { path, modulesOn: OFF });
    const refused = [];
    page.on('response', (response) => { if (response.status() >= 400 && response.url().includes('/whiteboards')) refused.push(response.url()); });
    await page.getByText('Whiteboards is switched off in this workspace').waitFor({ timeout: 20_000 });
    assert.equal(await page.getByRole('alert').count(), 0, `${path} draws a danger banner`);
    assert.deepEqual(refused, [], `${path} asked the server for what it refuses`);
    assert.deepEqual(failures, []);
    await context.close();
  }
});

test('chromium: with the module off at the hub, neither Create, Contents nor the whiteboards\' home offers a whiteboard or its templates (UC-CNV-01 check 26)', async (t) => {
  const browser = await sharedChromium(t);
  const hubModules = (page) => page.waitForResponse((response) => /\/containers\/[^/]+\/modules$/u.test(new URL(response.url()).pathname), { timeout: 20_000 });
  const drawn = (page) => page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  const { page, context, failures } = await as(browser, { path: `/hubs/${HUB.id}/contents?kind=whiteboards`, hubModulesOn: OFF });
  t.after(() => context.close());
  await page.getByRole('heading', { name: 'All contents' }).first().waitFor({ timeout: 20_000 });
  await page.getByRole('banner').getByRole('button', { name: 'Create' }).click();
  await page.getByRole('group', { name: 'Create' }).locator('[data-kind="entry"]').first().waitFor({ timeout: 5_000 });
  // The hub's own modules arrive after the workspace's, which have whiteboards on: Create offers no
  // whiteboard once they are drawn.
  await page.getByRole('group', { name: 'Create' }).locator('[data-kind="whiteboard"]').first().waitFor({ state: 'detached', timeout: 10_000 });
  assert.equal(await page.getByRole('group', { name: 'Create' }).locator('[data-kind="whiteboard"]').count(), 0, 'Create offers a whiteboard');
  await page.keyboard.press('Escape');
  assert.equal(await page.getByRole('button', { name: 'New whiteboard' }).count(), 0, 'Contents offers a new whiteboard');
  assert.equal(await page.locator('[data-board-start]').count(), 0, 'Contents offers the templates');
  // The workspace has whiteboards on, its one hub not: the home has nowhere to make a board.
  const answered = hubModules(page);
  await page.goto(`${served.origin}/whiteboards`);
  await page.getByRole('heading', { name: 'Whiteboards', level: 1 }).waitFor({ timeout: 20_000 });
  await answered;
  await drawn(page);
  assert.equal(await page.getByRole('button', { name: /New whiteboard/u }).count(), 0, 'the home offers a new whiteboard');
  assert.equal(await page.locator('[data-board-start]').count(), 0, 'the home offers the templates');
  assert.deepEqual(failures, []);
});
