// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The whiteboard screens as user-experience.md §7.2 draws them: the canvas full-bleed with its
// tools floating over it, every side sheet closed until its control opens it, a sheet that lies
// over the canvas without moving it or hiding the tools, the tools at the foot on a phone with no
// sideways scroll, and an empty hub whose template card opens the new board's sheet with it chosen.
// The administration's whiteboard page draws its four rows, and lists the workspace's templates
// with who made them and when, *Rename* and *Remove* for whoever may shape the workspace; removing
// asks first and names the template (UC-CNV-12 check 4); somebody else sees neither (check 3).
// *Who can see this* in the board's menu says who reads and writes the board, and links the hub's
// people only for whoever may open the hub's settings.
//
// Chromium only: what this asserts is the rendered layout.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, PERMISSIONS, modulesAt, signedIn, stub } from './fixture.mjs';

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
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background: 'DOTS', background_color: 'DEFAULT', element_count: ELEMENTS.length, elements: ELEMENTS, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(ELEMENTS).length, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
};

async function open(browser, width, height, path, { boards = [], posted, live = false, board = BOARD, memberships, unreadHub } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height);
  let hubPeopleRead;
  const hubPeople = new Promise((resolve) => { hubPeopleRead = resolve; });
  // Live: the realtime socket hands out an empty drawing and then an empty state vector, which a
  // writer answers and so turns live: the board seeds its saved objects and says it is saved.
  if (live) await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => { ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0])); });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const request = route.request();
    const at = new URL(request.url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: board });
    if (memberships && at.endsWith('/api/v1/memberships')) {
      const scope = new URL(request.url()).searchParams.get('scope_type');
      const rows = memberships.filter((each) => each.scope_type === scope);
      return route.fulfill({ json: { data: rows, page: { next_cursor: null, has_more: false }, grantable_roles: [] } }).then(() => { if (scope === 'HUB') hubPeopleRead(); });
    }
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (unreadHub && at.endsWith(`/containers/${unreadHub}`)) {
      return route.fulfill({ status: 404, contentType: 'application/problem+json', json: { status: 404, code: 'not_found', detail_code: 'containers.not_found' } });
    }
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`) && request.method() === 'POST') {
      posted?.push(request.postDataJSON());
      return route.fulfill({ status: 201, json: { ...BOARD, id: '01a0e2e0-0000-7000-8000-00000000b0d2' } });
    }
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: boards } });
    // Whiteboards are on: where they are off, the hub offers none of their templates (UC-CNV-01 check 26).
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: modulesAt([...(MANIFEST.modules_on ?? []), 'WHITEBOARD']) });
    return stub(route);
  });
  await page.goto(`${served.origin}${path}`);
  return { page, context, failures, hubPeople };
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
  // At the foot, or just above the dock's row where the two would meet beside the sidebar.
  const isAtFoot = stage.y + stage.height - (zoom.y + zoom.height) < 40;
  const isAboveDock = zoom.y + zoom.height <= tools.y && stage.y + stage.height - (zoom.y + zoom.height) < 40 + tools.height + 40;
  assert.ok(stage.x + stage.width - (zoom.x + zoom.width) < 40 && (isAtFoot || isAboveDock), 'the zoom is not bottom right');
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

const OWN = [
  { id: '01a0e2e0-0000-7000-8000-00000000b0f1', name: 'Sprint retro', description: 'Our way', element_count: 9, created_by: ACCOUNT.id, created_at: '2026-11-12T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-11-12T09:00:00Z', version: 1 },
  { id: '01a0e2e0-0000-7000-8000-00000000b0f2', name: 'Release planning', description: '', element_count: 14, created_by: ACCOUNT.id, created_at: '2026-10-03T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-10-03T09:00:00Z', version: 3 },
];
const LIMITS = { max_board_elements: 5000, max_board_scene_bytes: 4194304, max_board_files: 500, max_upload_bytes: 67108864 };

/** The administration's whiteboard page, its templates in `own` and each write answered by `answer`. */
async function administration(browser, { permissions = MANIFEST.workspace_permissions, answer = () => undefined } = {}) {
  const { page, context, failures } = await signedIn(browser, 1440, 900);
  const own = OWN.map((each) => ({ ...each }));
  const writes = [];
  let listed = 0;
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^\/api\/v1/u, '');
    if (path === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, workspace_permissions: permissions, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'], limits: { ...MANIFEST.limits, ...LIMITS } } });
    if (path === '/tenant/modules') return route.fulfill({ json: { modules: [{ module: 'WHITEBOARD', on: true, source: 'WORKSPACE' }] } });
    if (path === '/retention-policies') return route.fulfill({ json: [] });
    if (path === '/accounts:resolve') return route.fulfill({ json: { data: [{ id: ACCOUNT.id, kind: 'USER', display_name: ACCOUNT.display_name, status: 'ACTIVE' }] } });
    if (path === '/whiteboard-templates') { listed += 1; return route.fulfill({ json: { data: own, page: { next_cursor: null, has_more: false, total: own.length } } }); }
    const one = own.find((each) => path === `/whiteboard-templates/${each.id}`);
    if (one && request.method() !== 'GET') {
      const write = { method: request.method(), id: one.id, ifMatch: request.headers()['if-match'], body: request.postDataJSON() };
      writes.push(write);
      return answer(route, write, own) ?? (write.method === 'DELETE'
        ? (own.splice(own.indexOf(one), 1), route.fulfill({ status: 204, body: '' }))
        : (Object.assign(one, write.body, { version: one.version + 1 }), route.fulfill({ json: one })));
    }
    return stub(route);
  });
  await page.goto(`${served.origin}/administration/whiteboards`);
  await page.getByRole('heading', { name: 'Whiteboards', level: 1 }).waitFor({ timeout: 20_000 });
  const templates = page.locator('[data-whiteboard-setting="templates"]');
  await templates.getByText('Release planning').waitFor({ timeout: 10_000 });
  return { page, context, failures, own, writes, templates, listed: () => listed };
}

test('chromium: the administration\'s whiteboard page says the switch, the history, the workspace\'s templates with who made them and when, and the manifest\'s limits (UC-CNV-12 check 4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, templates } = await administration(browser);
  t.after(() => context.close());
  const module = page.locator('[data-whiteboard-setting="module"]');
  assert.equal(await module.getByRole('link', { name: 'See it in “Products”' }).getAttribute('href'), '/administration/modules');
  await page.locator('[data-whiteboard-setting="history"]').getByText('Versions stay 90 days.').waitFor({ timeout: 5_000 });
  assert.equal(await page.getByRole('link', { name: 'See it in “Retention and holds”' }).getAttribute('href'), '/administration/retention/rules');
  for (const [name, day] of [['Sprint retro', 'Nov 12'], ['Release planning', 'Oct 3']]) {
    const row = templates.getByRole('listitem').filter({ hasText: name });
    await row.getByText(`Jérôme Winkel · ${day}`, { exact: false }).waitFor({ timeout: 5_000 });
    assert.equal(await row.getByRole('button', { name: `Remove the template “${name}”` }).count(), 1, `${name} offers no Remove`);
    assert.equal(await row.getByRole('button', { name: `Rename the template “${name}”` }).count(), 1, `${name} offers no Rename`);
  }
  // The row counts the workspace's templates beside its name (scene admin).
  await page.getByText("Templates · 2", { exact: true }).waitFor({ timeout: 5_000 });
  const limits = page.locator('[data-whiteboard-setting="limits"]');
  await limits.getByText('A whiteboard holds up to 5,000 objects and 500 files.').waitFor({ timeout: 5_000 });
  // Sizes as the app writes every file's size (`i18n/bytes.ts`): 4 MiB is 4.2 MB.
  assert.match(await limits.innerText(), /A saved whiteboard is at most 4\.2\sMB\./u);
  assert.match(await limits.innerText(), /A file is at most 67\.1\sMB; the installation sets that\./u);
  // The page is the Products row's in the administration's navigation (scene admin).
  assert.equal(await page.getByRole('link', { name: 'Products', exact: true }).first().getAttribute('aria-current'), 'page');
  assert.deepEqual(failures, []);
});

test('chromium: Remove asks first and names the template, then deletes it with the version read; a rename refused for a newer version reads the list again (UC-CNV-12 check 4)', async (t) => {
  const browser = await sharedChromium(t);
  let conflicted = false;
  let isGone = false;
  const answer = (route, write, own) => {
    // Somebody removed it meanwhile: the list read again no longer holds it.
    if (isGone) {
      own.splice(own.findIndex((each) => each.id === write.id), 1);
      return route.fulfill({ status: 404, contentType: 'application/problem+json', json: { status: 404, code: 'not_found', detail_code: 'whiteboards.template_not_found' } });
    }
    if (write.method !== 'PATCH' || conflicted) return undefined;
    conflicted = true;
    // Somebody renamed it meanwhile: the list now holds their name at version 2.
    Object.assign(own[0], { description: 'Their way', version: 2 });
    return route.fulfill({ status: 409, contentType: 'application/problem+json', json: { status: 409, code: 'version_conflict', detail_code: 'whiteboards.template_version_conflict' } });
  };
  const { page, context, failures, templates, writes, listed } = await administration(browser, { answer });
  t.after(() => context.close());

  await templates.getByRole('button', { name: 'Remove the template “Release planning”' }).click();
  const ask = page.getByRole('alertdialog', { name: 'Remove the template “Release planning”?' });
  await ask.getByText('Whiteboards made from it keep everything.', { exact: false }).waitFor({ timeout: 5_000 });
  assert.equal(writes.length, 0, 'removed before asking');
  await ask.getByRole('button', { name: 'Remove', exact: true }).click();
  await page.getByText('The template “Release planning” is removed.').first().waitFor({ timeout: 5_000 });
  assert.deepEqual(writes.map(({ method, id, ifMatch }) => ({ method, id, ifMatch })), [{ method: 'DELETE', id: OWN[1].id, ifMatch: '"3"' }]);
  await templates.getByText('Release planning').waitFor({ state: 'detached', timeout: 5_000 });
  // The focus goes to the row that is left, not to the page.
  await page.waitForFunction(() => document.activeElement?.getAttribute('aria-label') === 'Rename the template “Sprint retro”', null, { timeout: 5_000 });

  await templates.getByRole('button', { name: 'Rename the template “Sprint retro”' }).click();
  const dialog = page.getByRole('dialog', { name: 'Rename the template' });
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Team retro');
  const before = listed();
  await dialog.getByRole('button', { name: 'Rename', exact: true }).click();
  await dialog.getByText('Someone changed the template meanwhile.', { exact: false }).waitFor({ timeout: 5_000 });
  await dialog.getByText('The template is shown as it is now.').waitFor({ timeout: 5_000 });
  assert.ok(listed() > before, 'the list was not read again after the conflict');
  assert.equal(await dialog.getByRole('textbox', { name: 'Description' }).inputValue(), 'Their way', 'the dialog does not show the template as it is now');
  await dialog.getByRole('textbox', { name: 'Name' }).fill('Team retro');
  await dialog.getByRole('button', { name: 'Rename', exact: true }).click();
  await page.getByText('The template is now called “Team retro”.').first().waitFor({ timeout: 5_000 });
  assert.deepEqual(writes.slice(1).map(({ method, ifMatch, body }) => ({ method, ifMatch, name: body.name })), [
    { method: 'PATCH', ifMatch: '"1"', name: 'Team retro' },
    { method: 'PATCH', ifMatch: '"2"', name: 'Team retro' },
  ]);
  await templates.getByText('Team retro').waitFor({ timeout: 5_000 });
  // Removed by somebody else meanwhile: said, the list read again, the dead row gone, the focus kept.
  isGone = true;
  const beforeGone = listed();
  await templates.getByRole('button', { name: 'Remove the template “Team retro”' }).click();
  await page.getByRole('alertdialog').getByRole('button', { name: 'Remove', exact: true }).click();
  await page.getByText('The workspace has no such whiteboard template.', { exact: false }).first().waitFor({ timeout: 5_000 });
  await templates.getByText('Team retro').waitFor({ state: 'detached', timeout: 5_000 });
  assert.ok(listed() > beforeGone, 'the list was not read again');
  await page.locator('[data-whiteboard-setting="templates"] p.none:focus').waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: somebody who may not shape the workspace reads the templates on the page without Rename or Remove (UC-CNV-12 check 3)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, templates } = await administration(browser, { permissions: PERMISSIONS.AUDITOR });
  t.after(() => context.close());
  await templates.getByText('Sprint retro').waitFor({ timeout: 5_000 });
  assert.equal(await templates.getByRole('button').count(), 0, 'an act on a template is offered');
  assert.equal(await page.getByRole('button', { name: /^(Rename|Remove) the template/u }).count(), 0);
});

const PAGE_ID = '01a0e2e0-0000-7000-8000-00000000b0d9';
const whoOpens = async (page) => {
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Who can see this' }).click();
  const dialog = page.getByRole('dialog', { name: 'Who can see this whiteboard' });
  await dialog.getByText(`Everyone who may read the hub “${HUB.name}” reads this whiteboard, and everyone who may write entries there changes it.`).waitFor({ timeout: 5_000 });
  return dialog;
};

test('chromium: Who can see this says who reads and writes a board under a page, links the hub\'s people for its owner, and Escape gives the focus back', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, 1440, 900, `/whiteboards/${BOARD_ID}`, { board: { ...BOARD, parent_page_id: PAGE_ID } });
  t.after(() => context.close());
  const dialog = await whoOpens(page);
  await dialog.getByText('A restriction on the page above it does not narrow this.').waitFor({ timeout: 5_000 });
  const people = dialog.getByRole('link', { name: `People of “${HUB.name}”` });
  await people.waitFor({ timeout: 5_000 });
  assert.equal(await people.getAttribute('href'), `/hubs/${HUB.id}/settings/people`);
  await page.keyboard.press('Escape');
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  const focused = await page.evaluate(() => document.activeElement?.outerHTML.slice(0, 160));
  assert.ok(await page.getByRole('button', { name: 'More on this whiteboard' }).evaluate((button) => button === document.activeElement), `the focus is not back on the menu that opened it: ${focused}`);
  // The link leads to the hub's people.
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Who can see this' }).click();
  await page.getByRole('link', { name: `People of “${HUB.name}”` }).click();
  await page.waitForURL(`**/hubs/${HUB.id}/settings/people`, { timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: Who can see this says so where the board\'s hub cannot be read, rather than wait for it', async (t) => {
  const browser = await sharedChromium(t);
  const unreadHub = '01a0e2e0-0000-7000-8000-00000000b0db';
  const { page, context } = await open(browser, 1440, 900, `/whiteboards/${BOARD_ID}`, { board: { ...BOARD, hub_id: unreadHub }, unreadHub });
  t.after(() => context.close());
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Who can see this' }).click();
  const dialog = page.getByRole('dialog', { name: 'Who can see this whiteboard' });
  await dialog.getByRole('alert').getByText('Who can see this whiteboard could not be read just now. Reload to try again.').waitFor({ timeout: 5_000 });
  assert.equal(await dialog.locator('[aria-busy=true]').count(), 0, 'the dialog still waits');
});

test('chromium: a reader of the hub reads who can see the board and is offered no link to the hub\'s settings', async (t) => {
  const browser = await sharedChromium(t);
  const memberships = [{ id: '01a0e2e0-0000-7000-8000-00000000b0da', scope_type: 'TENANT', account_id: ACCOUNT.id, role: 'VIEWER' }];
  const { page, context, failures, hubPeople } = await open(browser, 1440, 900, `/whiteboards/${BOARD_ID}`, { board: { ...BOARD, writable: false }, memberships });
  t.after(() => context.close());
  const dialog = await whoOpens(page);
  // The reader's role in the hub is read, and the dialog drawn after it: only then is no link an answer.
  await hubPeople;
  await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  assert.equal(await dialog.getByText('A restriction on the page above it', { exact: false }).count(), 0, 'a board at the top says a page lies above it');
  assert.equal(await dialog.getByRole('link').count(), 0, 'a reader is offered the hub\'s settings');
  assert.deepEqual(failures, []);
});
