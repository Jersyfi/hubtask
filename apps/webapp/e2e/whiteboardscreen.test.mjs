// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The whiteboard screens as user-experience.md §7.2 draws them: the canvas full-bleed with its
// tools floating over it, every side sheet closed until its control opens it, a sheet that lies
// over the canvas without moving it or hiding the tools, the tools at the foot on a phone with no
// sideways scroll, and an empty hub whose template card opens the new board's sheet with it chosen.
//
// Chromium only: what this asserts is the rendered layout.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0d1';
const ELEMENTS = [
  { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 420, height: 720, text: 'Went well' },
  { id: 's1', kind: 'STICKY', x: 40, y: 40, width: 160, height: 160, text: 'Pairing', color_token: 'green' },
  { id: 's2', kind: 'STICKY', x: 2400, y: 1600, width: 160, height: 160, text: 'Far away', color_token: 'amber' },
  { id: 'f2', kind: 'FRAME', x: 2360, y: 1560, width: 240, height: 240, text: 'Later' },
];
const BOARD = {
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', element_count: ELEMENTS.length, elements: ELEMENTS, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(ELEMENTS).length, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
};

async function open(browser, width, height, path, { boards = [], posted, live = false } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height);
  // Live: the realtime socket hands out an empty drawing and then an empty state vector, which a
  // writer answers and so turns live: the board seeds its saved objects and says it is saved.
  if (live) await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => { ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0])); });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const request = route.request();
    const at = new URL(request.url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: BOARD });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`) && request.method() === 'POST') {
      posted?.push(request.postDataJSON());
      return route.fulfill({ status: 201, json: { ...BOARD, id: '01a0e2e0-0000-7000-8000-00000000b0d2' } });
    }
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: boards } });
    // Whiteboards are on: where they are off, the hub offers none of their templates (UC-CNV-01 check 26).
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}${path}`);
  return { page, context, failures };
}

const box = (locator) => locator.boundingBox();
const inside = (inner, outer) =>
  inner.x >= outer.x - 1 && inner.y >= outer.y - 1 && inner.x + inner.width <= outer.x + outer.width + 1 && inner.y + inner.height <= outer.y + outer.height + 1;

test('chromium: the board has no head; islands in the four corners and the dock at the foot cover under 8 % (W-1), and a sheet moves neither the canvas nor hides the dock', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, 1280, 860, `/whiteboards/${BOARD_ID}`);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });

  const stage = await box(page.locator('.stage'));
  const board = await box(page.locator('[data-board]'));
  assert.equal(stage.y, board.y, 'something stands above the board');
  const tools = await box(page.locator('[data-board-tools]'));
  assert.ok(inside(tools, stage), 'the dock lies over the canvas');
  assert.ok(Math.abs(tools.x + tools.width / 2 - (stage.x + stage.width / 2)) < 2, 'the dock stands at the foot centre');
  assert.ok(stage.y + stage.height - (tools.y + tools.height) < 40, 'the dock stands at the foot');
  const title = await box(page.locator('[data-board-island=title]'));
  const people = await box(page.locator('[data-board-island=people]'));
  const zoom = await box(page.locator('.zoombar'));
  assert.ok(title.x - stage.x < 40 && title.y - stage.y < 40, 'menu and title are not top left');
  assert.ok(stage.x + stage.width - (people.x + people.width) < 40 && people.y - stage.y < 40, 'people and moderation are not top right');
  assert.ok(stage.x + stage.width - (zoom.x + zoom.width) < 40 && stage.y + stage.height - (zoom.y + zoom.height) < 40, 'the zoom is not bottom right');
  const controls = [title, people, zoom, tools];
  const cover = controls.reduce((sum, each) => sum + each.width * each.height, 0) / (stage.width * stage.height);
  assert.ok(cover < 0.08, `the controls cover ${(cover * 100).toFixed(1)} % of the surface`);
  assert.equal(await page.locator('[data-board-side]').count(), 0, 'a sheet was open on arrival');
  // The board opens showing all it holds: the far note is on the screen.
  assert.ok(await canvas.locator('g.object').count() >= 2, 'the board did not open on everything it holds');

  await page.locator('[data-board-sheet=comments]').click();
  const side = page.locator('[data-board-side]');
  await side.waitFor({ timeout: 5_000 });
  assert.equal(await page.evaluate(() => document.activeElement?.id), 'board-sheet-title', 'focus did not move to the sheet');
  const after = await box(page.locator('.stage'));
  assert.deepEqual([after.width, after.height], [stage.width, stage.height], 'opening the sheet resized the canvas');
  const sheet = await box(side);
  const dock = await box(page.locator('[data-board-tools]'));
  assert.ok(sheet.y + sheet.height <= dock.y || dock.x + dock.width <= sheet.x, 'the sheet covers the dock');

  await page.keyboard.press('Escape');
  await side.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('data-board-sheet')), 'comments', 'focus did not return to the sheet’s control');
  // A sheet opened from the board's menu returns the focus to the menu's button, its opener (§11.1).
  await page.locator('[data-board-menu]').click();
  await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem', { name: 'Pointing here' }).click();
  await side.waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await side.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await page.evaluate(() => document.activeElement?.hasAttribute('data-board-menu')), true, 'focus did not return to the board\'s menu');
  assert.equal(await page.evaluate(() => document.scrollingElement.scrollWidth - innerWidth), 0);
  assert.deepEqual(failures, []);
});

test('chromium: on a phone the tools are at the foot of the board, all on the screen, and nothing scrolls sideways', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, 375, 812, `/whiteboards/${BOARD_ID}`);
  t.after(() => context.close());
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });

  const stage = await box(page.locator('.stage'));
  const tools = page.locator('[data-board-tools]');
  const bar = await box(tools);
  assert.ok(inside(bar, stage), 'the tools leave the board');
  assert.ok(stage.y + stage.height - (bar.y + bar.height) < 24, 'the tools are not at the foot');
  const viewport = { x: 0, y: 0, width: 375, height: 812 };
  for (const button of await tools.locator('button').all()) assert.ok(inside(await box(button), viewport), 'a tool is off the screen');
  // A phone draws no view's corner over the board (scene board): a pinch zooms, and the board's
  // menu holds the zoom, Fit and the map.
  assert.equal(await page.getByRole('group', { name: 'The view' }).count(), 0, 'a phone draws the view\'s corner');
  assert.equal(await page.evaluate(() => document.scrollingElement.scrollWidth - innerWidth), 0, 'the page scrolls sideways');
  assert.deepEqual(failures, []);
});

test('chromium: on a phone the name and star stand once, and the list, the history and moderation are rows of the board menu (§7, WCAG 2.5.7)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, 390, 844, `/whiteboards/${BOARD_ID}`, { live: true });
  t.after(() => context.close());
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  const drawn = (selector) => page.locator(selector).evaluateAll((all) => all.filter((each) => each.getClientRects().length > 0 && each.closest('.visually-hidden, [data-visually-hidden]') === null && each.getBoundingClientRect().width > 1).length);
  assert.equal(await drawn('[data-board-island="title"] [aria-label^="Back"]'), 0, 'the island draws a second way back');
  assert.equal(await page.getByRole('heading', { level: 1, name: 'Retro' }).count(), 1);
  // The phone's bar holds the way back, the name, the saving state, the star and ⋯ (scene board,
  // L-11); no title island stands on the canvas.
  const bar = page.locator('[data-phone-bar]');
  assert.equal(await bar.locator('[data-bar="title"]').textContent(), 'Retro');
  // The saving state, in the words and the glyph the title island says it with at a wider width.
  await bar.locator('[data-bar="note"]', { hasText: 'Saved' }).waitFor({ timeout: 5_000 });
  assert.equal((await bar.locator('[data-bar="note"]').textContent()).trim(), 'Saved', 'the bar does not say the saving state');
  assert.equal(await bar.locator('[data-bar="note"] .icon').count(), 1, 'the saving state has no glyph');
  assert.equal(await drawn('[data-board-island="title"]'), 0, 'a title island stands on the phone\'s canvas');
  // On the canvas: the frame pager at the top start, faces and comments at the top end, each 44 px.
  const pager = await page.locator('[data-board-pager]').boundingBox();
  const people = await page.locator('[data-board-island="people"]').boundingBox();
  assert.ok(pager && people && pager.x < people.x && Math.abs(pager.y - people.y) < 2, 'the pager and the faces do not share the top');
  for (const control of await page.locator('[data-board-pager] button, [data-board-island="people"] button').all()) {
    const at = await control.boundingBox();
    assert.ok(at.width >= 44 && at.height >= 44, `a control of the phone's islands is ${at.width}×${at.height}`);
  }
  await page.getByRole('button', { name: 'Next frame' }).click();
  await page.locator('[data-board-pager]', { hasText: 'Later' }).waitFor({ timeout: 5_000 });
  // The frame's name in the pager opens the frames' list as a sheet from the foot (scene frames).
  await page.locator('[data-board-pager]').getByRole('button', { name: /Later/u }).click();
  const sheet = page.locator('[data-board-part=frames]');
  await sheet.waitFor({ timeout: 5_000 });
  const sheetBox = await page.locator('[data-board-side]').boundingBox();
  assert.ok(sheetBox.y + sheetBox.height >= page.viewportSize().height - 1, `the frames' list is no sheet from the foot: ${JSON.stringify(sheetBox)}`);
  await page.keyboard.press('Escape');
  await sheet.waitFor({ state: 'detached', timeout: 5_000 });

  const menu = async () => {
    await bar.locator('[data-opener="board-menu"]').click();
    return page.getByRole('menu', { name: 'More on this whiteboard' });
  };
  // What a tablet's or a desktop's view corner holds is a row of the phone's board menu (scene board).
  const rows = (await (await menu()).getByRole('menuitem').allTextContents()).map((each) => each.trim());
  for (const row of ['Zoom in', 'Zoom out', 'Zoom to 100 %', 'Show everything', 'Map of the whiteboard']) assert.ok(rows.some((each) => each.startsWith(row)), `the board menu has no ${row}: ${rows.join(' | ')}`);
  await page.getByRole('menuitem', { name: 'Map of the whiteboard' }).click();
  await page.locator('button[data-board-map]').waitFor({ timeout: 5_000 });
  await (await menu()).getByRole('menuitem', { name: 'Map of the whiteboard' }).click();
  await page.locator('button[data-board-map]').waitFor({ state: 'detached', timeout: 5_000 });
  await (await menu()).getByRole('menuitem', { name: 'Show as a list' }).click();
  await page.locator('[data-board-mode-list], .board-list, [data-board-list]').first().waitFor({ timeout: 5_000 }).catch(() => {});
  await (await menu()).getByRole('menuitem', { name: 'Show as a surface' }).waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await (await menu()).getByRole('menuitem', { name: 'Moderate' }).click();
  await page.locator('[data-board-sheet-body="session"], [role="dialog"], aside').first().waitFor({ timeout: 5_000 });
  assert.ok(await page.getByRole('button', { name: /vot/i }).count() > 0, 'no way to start a vote');

  // Left by the bar's way back, the board takes its note along: the hub's boards say none.
  await page.keyboard.press('Escape');
  await bar.locator('[data-back]').click();
  await page.waitForURL((url) => !url.pathname.startsWith('/whiteboards/'), { timeout: 5_000 });
  await bar.locator('[data-bar="title"]').waitFor({ timeout: 5_000 });
  const left = await bar.locator('[data-bar="note"]').allTextContents();
  assert.deepEqual(left, [], `another screen's bar still says ${left.join(', ')}`);
  assert.deepEqual(failures, []);
});

test('chromium: an empty hub\'s template card opens the new board\'s sheet with it chosen; using it makes the board named and drawn from it (UC-CNV-01 check 12)', async (t) => {
  const browser = await sharedChromium(t);
  const posted = [];
  const { page, context, failures } = await open(browser, 1280, 860, `/hubs/${HUB.id}/whiteboards`, { posted });
  t.after(() => context.close());
  const start = page.locator('[data-boards-start]');
  await start.waitFor({ timeout: 20_000 });
  assert.deepEqual(
    await start.locator('[data-board-start]').evaluateAll((cards) => cards.map((card) => card.getAttribute('data-board-start'))),
    ['BLANK', 'RETRO_START_STOP_CONTINUE', 'RETRO_FOUR_LS', 'RETRO_MAD_SAD_GLAD', 'KANBAN', 'BRAINSTORM', 'FLOWCHART', 'USER_STORY_MAP',
      'MIND_MAP', 'SWOT', 'LEAN_CANVAS', 'IMPACT_EFFORT', 'CUSTOMER_JOURNEY', 'WEEKLY_PLAN', 'TEAM_AGREEMENT', 'ICEBREAKER'],
    'the three retrospectives are not cards of their own, or the fifteen are not all offered',
  );
  await start.locator('[data-board-start=RETRO_MAD_SAD_GLAD] button').click();
  const sheet = page.getByRole('dialog', { name: 'What do you start with?' });
  await sheet.waitFor({ timeout: 5_000 });
  assert.ok(await sheet.getByRole('radio', { name: /^Mad, sad, glad/ }).isChecked(), 'the card pressed is not the one chosen');
  assert.equal(posted.length, 0, 'a board was made before the sheet was answered');
  await sheet.getByRole('button', { name: 'Use “Mad, sad, glad”' }).click();
  await page.waitForFunction(() => location.pathname.startsWith('/whiteboards/'), null, { timeout: 5_000 });

  assert.equal(posted.length, 1);
  assert.equal(posted[0].title, 'Mad, sad, glad');
  assert.equal(posted[0].scene_version, 2, 'the make does not name the version of the scene it writes');
  const frames = posted[0].elements.filter((e) => e.kind === 'FRAME').map((e) => e.text);
  assert.deepEqual(frames, ['Mad', 'Sad', 'Glad'], 'the board was not made from the chosen questions');
  assert.ok(!page.url().includes('new=1'), 'a board made from a template asked again what to start with');
  assert.deepEqual(failures, []);
});
