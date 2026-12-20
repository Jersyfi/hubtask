// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Focus (UC-CNV-01 check 34): the button at the end of the top-right island, the board menu and
// Ctrl with . each enter it; the app bar and the sidebar go, every island and the dock stay, the
// page's root is in the browser's full screen and a toast still shows. The button, the key, the
// menu and the end of full screen each leave it; a reload and leaving the board end it, with no
// element left in full screen; presenting from Focus gives Focus back where full screen was
// refused. Said politely on entering and leaving. At 390 the phone's bar goes and an island holds
// Leave focus, the title and the board menu; a reader has Focus too.
// Chromium, whose headless browser answers the Fullscreen API (the first walk finds out).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0fc';
const ELEMENTS = [
  { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 420, height: 300, text: 'Went well', slide: 1 },
  { id: 'f2', kind: 'FRAME', x: 460, y: 0, width: 420, height: 300, text: 'To try', slide: 2 },
  { id: 's1', kind: 'STICKY', x: 30, y: 50, width: 180, height: 150, text: 'Pairing worked', color_token: 'green' },
];
const board = { id: BOARD_ID, hub_id: HUB.id, title: 'Retro Sprint 24', background: 'DOTS', background_color: 'DEFAULT', element_count: ELEMENTS.length, elements: ELEMENTS, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(ELEMENTS).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-12-09T09:00:00Z', updated_by: OTHER.id, updated_at: '2026-12-09T09:00:00Z', version: 1 };

/** The board opened at a width, for a writer or a reader; the realtime socket hands out an empty drawing. */
async function open(browser, { writable = true, width = 1440, height = 900, scheme = 'light', isMobile = false } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height, { isMobile });
  await page.emulateMedia({ colorScheme: scheme });
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {});
    ws.send(Buffer.from([0, 1, 2, 0, 0]));
    if (writable) ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && route.request().method() === 'PATCH') return route.fulfill({ json: { ...board, writable } });
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: { ...board, writable } });
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [{ ...board, writable }] } });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await page.waitForFunction((word) => document.querySelector('[data-board-status]')?.textContent.includes(word), writable ? 'Saved' : 'Read only', { timeout: 10_000 });
  return { page, context, failures };
}

const appBar = (page) => page.getByRole('banner', { name: 'Application bar' });
const sidebar = (page) => page.locator('aside.sidenav');
const said = (page) => page.locator('.announcement[role=status]').textContent();
/** Where the keyboard focus is: the board's surface or a control, never the page's body. */
const focusedOn = (page) => page.evaluate(() => {
  const at = document.activeElement;
  if (!at || at === document.body) return 'body';
  return at.getAttribute('role') === 'application' ? 'board' : at.matches('button, [role=menuitem], input, a[href]') ? 'control' : at.tagName;
});
const focusButton = (page) => page.getByRole('group', { name: 'Who is here, and the whiteboard\'s panes' }).locator('[data-board-focus]');

/** The frame's bars gone, and every island of a writer's board and the dock still there. */
async function inFocus(page, { isWriter = true } = {}) {
  await appBar(page).waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await sidebar(page).count(), 0, 'the sidebar is gone');
  for (const name of ['This whiteboard', 'Who is here, and the whiteboard\'s panes', 'The view', ...(isWriter ? ['Undo and redo'] : [])]) {
    assert.equal(await page.getByRole('group', { name }).isVisible(), true, `the island ${name} stays`);
  }
  assert.equal(await page.getByRole('toolbar', { name: 'Drawing tools' }).isVisible(), true, 'the dock stays');
  // A toggle keeps its name: pressed says Focus is on.
  const button = page.getByRole('group', { name: 'Who is here, and the whiteboard\'s panes' }).getByRole('button', { name: 'Focus', exact: true });
  assert.equal(await button.count(), 1, 'the pressed toggle is not named Focus');
  assert.equal(await button.getAttribute('aria-pressed'), 'true');
  assert.equal(await page.getByRole('button', { name: 'Leave focus', exact: true }).count(), 1, 'another control than the back arrow is named Leave focus');
}

/** The frame as it was: the app bar and the sidebar back, the button not pressed, no full screen. */
async function outOfFocus(page) {
  await appBar(page).waitFor({ timeout: 5_000 });
  assert.equal(await sidebar(page).isVisible(), true, 'the sidebar is back');
  assert.equal(await focusButton(page).getAttribute('aria-pressed'), 'false');
  // The browser leaves full screen a moment after it is asked to.
  await page.waitForFunction(() => document.fullscreenElement === null, null, { timeout: 5_000 });
}

test('chromium: the button enters Focus - the app bar and the sidebar go, every island and the dock stay, the page\'s root is in full screen, a toast shows, and it is said; the button leaves it (UC-CNV-01 check 34)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  assert.equal(await page.evaluate(() => document.fullscreenEnabled), true, 'the headless browser offers full screen');
  await appBar(page).waitFor();
  assert.equal(await sidebar(page).isVisible(), true);
  const button = focusButton(page);
  assert.equal((await button.textContent()).trim(), 'Focus');
  assert.equal(await button.getAttribute('aria-keyshortcuts'), 'Meta+. Control+.');
  // Its tooltip names it, says what it does and its key (scene focus).
  await button.hover();
  const tip = page.getByRole('tooltip');
  await tip.waitFor({ timeout: 5_000 });
  assert.equal((await tip.textContent()).trim(), 'Focus⌘.Hides the app around the whiteboard.');

  await button.click();
  await inFocus(page);
  await page.waitForFunction(() => document.fullscreenElement === document.documentElement, null, { timeout: 5_000 });
  assert.equal(await said(page), 'Focus on. Press ⌘ . or Leave focus to return.');
  // The way back leaves Focus first, and says so.
  assert.equal(await page.getByRole('group', { name: 'This whiteboard' }).getByRole('button', { name: 'Leave focus' }).count(), 1);
  // In full screen the tooltip says that Esc leaves it too.
  await page.mouse.move(0, 400);
  await button.hover();
  await page.getByRole('tooltip').filter({ hasText: 'Esc also leaves the browser\'s full screen.' }).waitFor({ timeout: 5_000 });

  // A toast shows in Focus: the toasts stand outside the board, in the page's root.
  await page.getByRole('application').focus();
  await page.keyboard.press('Tab');
  await page.keyboard.press('Delete');
  const toast = page.locator('[data-toast-stack]').getByText('Taken off the whiteboard.');
  await toast.waitFor({ timeout: 5_000 });
  assert.equal(await toast.isVisible(), true);

  await button.click();
  await outOfFocus(page);
  assert.equal(await said(page), 'Focus off.');
  assert.deepEqual(failures, []);
});

test('chromium: Ctrl with . enters and leaves Focus, from the board and from the button; the board menu enters and leaves it too (UC-CNV-01 check 34)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  await page.getByRole('application').focus();
  await page.keyboard.press('Control+.');
  await inFocus(page);
  await page.waitForFunction(() => document.fullscreenElement === document.documentElement, null, { timeout: 5_000 });
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('role')), 'application', 'the keyboard focus stays on the board');
  await page.keyboard.press('Control+.');
  await outOfFocus(page);

  // From the island's button, where the click left the keyboard focus.
  await focusButton(page).click();
  await inFocus(page);
  await page.keyboard.press('Control+.');
  await outOfFocus(page);

  // The board menu's item, with its key.
  await page.locator('[data-board-menu]').click();
  const menu = page.getByRole('menu', { name: 'More on this whiteboard' });
  const item = menu.getByRole('menuitem', { name: /^Focus/u });
  assert.equal(await item.getAttribute('aria-keyshortcuts'), 'Meta+. Control+.');
  await item.click();
  await inFocus(page);
  await page.locator('[data-board-menu]').click();
  await menu.getByRole('menuitem', { name: /^Leave focus/u }).click();
  await outOfFocus(page);
  assert.deepEqual(failures, []);
});

test('chromium: the end of the browser\'s full screen leaves Focus; a reload and leaving the board end it, with no element left in full screen (UC-CNV-01 check 34)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  // The browser's Esc ends full screen; the walk asks the browser for the same.
  await focusButton(page).click();
  await page.waitForFunction(() => document.fullscreenElement === document.documentElement, null, { timeout: 5_000 });
  await page.evaluate(() => document.exitFullscreen());
  await outOfFocus(page);

  // Presenting from Focus asks full screen for the board. A person's Esc there leaves the browser's
  // full screen entirely before the page sees it, and so ends both; the walk asks the browser the same.
  await focusButton(page).click();
  await page.waitForFunction(() => document.fullscreenElement === document.documentElement, null, { timeout: 5_000 });
  await page.getByRole('button', { name: 'Present' }).click();
  await page.waitForFunction(() => document.fullscreenElement?.matches('[data-board]'), null, { timeout: 5_000 });
  await page.evaluate(async () => { while (document.fullscreenElement) await document.exitFullscreen(); });
  await page.locator('[data-board][data-presenting]').waitFor({ state: 'detached', timeout: 5_000 });
  await outOfFocus(page);

  // A reload: Focus is never remembered.
  await focusButton(page).click();
  await inFocus(page);
  await page.reload();
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await outOfFocus(page);

  // The way back leaves Focus first; pressed again it leaves the board.
  await focusButton(page).click();
  await inFocus(page);
  const back = page.getByRole('group', { name: 'This whiteboard' }).getByRole('button', { name: 'Leave focus' });
  await back.click();
  await outOfFocus(page);
  assert.match(new URL(page.url()).pathname, new RegExp(`/whiteboards/${BOARD_ID}$`, 'u'), 'still on the board');

  // Leaving the board in Focus, by the command palette: the frame is back and full screen is over.
  await focusButton(page).click();
  await inFocus(page);
  await page.waitForFunction(() => document.fullscreenElement === document.documentElement, null, { timeout: 5_000 });
  await page.keyboard.press('Control+k');
  const field = page.getByRole('combobox').first();
  await field.waitFor({ timeout: 5_000 });
  await field.fill('Settings');
  await page.getByRole('option', { name: /Your settings/u }).click();
  await page.waitForFunction((id) => !location.pathname.includes(id), BOARD_ID, { timeout: 10_000 });
  await appBar(page).waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => document.fullscreenElement === null, null, { timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: where the browser refuses full screen, Esc ends presenting started in Focus and Focus stays (UC-CNV-01 check 34)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  // A browser that refuses every request for full screen, as many phones' do.
  await page.evaluate(() => { Element.prototype.requestFullscreen = () => Promise.reject(new TypeError('refused')); });
  await focusButton(page).click();
  await inFocus(page);
  await page.getByRole('button', { name: 'Present' }).click();
  await page.locator('[data-board][data-presenting]').waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await page.locator('[data-board][data-presenting]').waitFor({ state: 'detached', timeout: 5_000 });
  await inFocus(page);
  assert.equal(await page.evaluate(() => document.fullscreenElement), null);
  assert.deepEqual(failures, []);
});

test('chromium: the palette opened in Focus closes when the end of full screen ends Focus, rather than standing open in the app bar (UC-CNV-01 check 34)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  await focusButton(page).click();
  await inFocus(page);
  await page.waitForFunction(() => document.fullscreenElement === document.documentElement, null, { timeout: 5_000 });
  await page.keyboard.press('Control+k');
  await page.getByRole('option').first().waitFor({ timeout: 5_000 });
  // A person's Esc ends the browser's full screen before the page sees it; the walk asks the same.
  await page.evaluate(() => document.exitFullscreen());
  await outOfFocus(page);
  assert.equal(await appBar(page).getByRole('combobox').first().getAttribute('aria-expanded'), 'false', 'the palette stands open in the app bar after Focus ended');
  assert.equal(await page.getByRole('option').count(), 0, 'the palette\'s list stands after Focus ended');
  assert.deepEqual(failures, []);
});

test('chromium: at 390 the board menu\'s sheet enters Focus; the phone\'s bar goes and an island holds Leave focus, the title and the board menu (UC-CNV-01 check 34)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { width: 390, height: 844, isMobile: true });
  t.after(() => context.close());
  await appBar(page).waitFor();
  await appBar(page).getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Focus' }).click();
  await appBar(page).waitFor({ state: 'detached', timeout: 5_000 });
  const island = page.locator('[data-board-island=focus]');
  await island.waitFor({ timeout: 5_000 });
  // The sheet and the bar that held it are gone: the keyboard focus is not left on the body.
  assert.notEqual(await focusedOn(page), 'body', 'entering Focus from the sheet left the keyboard focus on the body');
  assert.equal(await island.getByRole('button', { name: 'Leave focus' }).isVisible(), true);
  assert.equal(await island.getByText('Retro Sprint 24', { exact: true }).isVisible(), true, 'the title');
  assert.equal(await island.getByRole('button', { name: 'More on this whiteboard' }).isVisible(), true);
  assert.equal(await page.getByRole('toolbar', { name: 'Drawing tools' }).isVisible(), true, 'the dock stays');
  // The frames' pager, a top-start island too, stands under the focus island.
  const islandEnd = await island.evaluate((element) => element.getBoundingClientRect().bottom);
  const pagerTop = await page.getByRole('group', { name: 'Frames' }).evaluate((element) => element.getBoundingClientRect().top);
  assert.ok(pagerTop >= islandEnd, `${pagerTop} < ${islandEnd}`);
  // The board takes the whole window.
  const height = await page.locator('[data-board]').evaluate((element) => element.getBoundingClientRect().height);
  assert.equal(Math.round(height), 844);
  await island.getByRole('button', { name: 'Leave focus' }).click();
  await appBar(page).waitFor({ timeout: 5_000 });
  assert.equal(await island.count(), 0);
  assert.notEqual(await focusedOn(page), 'body', 'leaving Focus by the island left the keyboard focus on the body');
  assert.equal(await said(page), 'Focus off.');
  assert.deepEqual(failures, []);
});

test('chromium: a reader has Focus too, by the button and the key, in dark (UC-CNV-01 check 34)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { writable: false, scheme: 'dark' });
  t.after(() => context.close());
  await focusButton(page).click();
  await inFocus(page, { isWriter: false });
  await page.getByRole('application').focus();
  await page.keyboard.press('Control+.');
  await outOfFocus(page);
  // A reader's board menu holds Focus after Who can see this.
  await page.locator('[data-board-menu]').click();
  const labels = await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem').evaluateAll((all) => all.map((each) => each.textContent.trim()));
  const who = labels.findIndex((label) => label.startsWith('Who can see this'));
  assert.ok(who >= 0 && labels[who + 1].startsWith('Focus'), JSON.stringify(labels));
  assert.deepEqual(failures, []);
});
