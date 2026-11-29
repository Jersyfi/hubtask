// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The board on a touch screen (specification-client.md §5.3, §15.2), through Chromium's touch
// events: UC-CNV-01 check 22 (two fingers move and zoom the board, one finger on the empty board
// moves it, a cancelled touch leaves no gesture open) and the long press of UC-CNV-04 check 9 (on
// an object it opens the object's menu; on the empty board it starts the selection box). A tablet
// at 820 px, and a phone at 390 px: its dock (specification-client.md §11.5, §11.6). Chromium.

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

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0c2';
const ELEMENTS = [
  { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 160, height: 140, text: 'Pairing', color_token: 'green' },
  { id: 'n2', kind: 'STICKY', x: 220, y: 0, width: 160, height: 140, text: 'Dark mode', color_token: 'green' },
];
const board = {
  id: BOARD_ID, hub_id: HUB.id, title: 'Touch', element_count: ELEMENTS.length, elements: ELEMENTS, writable: true, trashed_at: null,
  scene_bytes: JSON.stringify(ELEMENTS).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-11-29T09:00:00Z',
  updated_by: OTHER.id, updated_at: '2026-11-29T09:00:00Z', version: 1, scene_version: 2,
};

async function open(browser, { width = 820, height = 1100, writable = true } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height, { hasTouch: true });
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => { ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0])); });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: { ...board, writable } });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  const cdp = await context.newCDPSession(page);
  const touch = (type, points) => cdp.send('Input.dispatchTouchEvent', { type, touchPoints: points.map(([x, y], id) => ({ x, y, id })) });
  return { page, context, failures, canvas, touch };
}

const viewOf = async (canvas) => (await canvas.getAttribute('viewBox')).split(/\s+/u).map(Number);

/** The window point of a board point. */
const screenOf = (canvas, x, y) => canvas.evaluate((svg, [bx, by]) => {
  const [vx, vy, vw] = svg.getAttribute('viewBox').split(/\s+/u).map(Number);
  const rect = svg.getBoundingClientRect();
  const zoom = rect.width / vw;
  return [rect.x + (bx - vx) * zoom, rect.y + (by - vy) * zoom];
}, [x, y]);

test('chromium: two fingers zoom and move the board, one finger on the empty board moves it (UC-CNV-01 check 22)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas, touch } = await open(browser);
  t.after(() => context.close());
  const area = await canvas.boundingBox();
  const y = area.y + area.height - 200;
  const x = area.x + area.width / 2;

  // One finger on the empty board carries it.
  const [x0] = await viewOf(canvas);
  await touch('touchStart', [[x, y]]);
  for (let step = 1; step <= 5; step += 1) await touch('touchMove', [[x - step * 20, y]]);
  await touch('touchEnd', []);
  const [x1] = await viewOf(canvas);
  assert.ok(Math.abs(x1 - x0 - 100) < 2, `one finger moved the board by ${x1 - x0} units, not 100`);
  assert.equal(await canvas.locator('[data-board-marquee]').count(), 0, 'a finger drew a selection box');

  // Two fingers spread apart zoom in about their midpoint; moved together they carry the board.
  const [, , w0] = await viewOf(canvas);
  await touch('touchStart', [[x - 50, y], [x + 50, y]]);
  for (let step = 1; step <= 5; step += 1) await touch('touchMove', [[x - 50 - step * 10, y], [x + 50 + step * 10, y]]);
  await touch('touchEnd', []);
  const [, , w1] = await viewOf(canvas);
  assert.ok(Math.abs(w0 / w1 - 2) < 0.05, `the pinch from 100 to 200 px zoomed by ${(w0 / w1).toFixed(2)}, not 2`);
  const [xa, ya] = await viewOf(canvas);
  await touch('touchStart', [[x - 50, y], [x + 50, y]]);
  for (let step = 1; step <= 4; step += 1) await touch('touchMove', [[x - 50, y - step * 20], [x + 50, y - step * 20]]);
  await touch('touchEnd', []);
  const [xb, yb, wb] = await viewOf(canvas);
  assert.ok(Math.abs(wb - w1) < 0.5 && Math.abs(xb - xa) < 1 && yb > ya, 'two fingers moved together did not carry the board up');
  assert.deepEqual(failures, []);
});

test('chromium: a cancelled touch leaves no gesture open (UC-CNV-01 check 22)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas, touch } = await open(browser);
  t.after(() => context.close());
  const area = await canvas.boundingBox();
  const [x, y] = [area.x + area.width / 2, area.y + area.height - 200];
  await touch('touchStart', [[x, y]]);
  await touch('touchMove', [[x - 40, y]]);
  await touch('touchCancel', []);
  const after = await viewOf(canvas);
  // A mouse move after it moves nothing: no pan was left open.
  await page.mouse.move(x - 200, y - 100);
  assert.deepEqual(await viewOf(canvas), after, 'a gesture was still open after the cancelled touch');
  assert.deepEqual(failures, []);
});

test('chromium: a long press on an object opens its menu; on the empty board it starts the selection box (UC-CNV-04 check 9)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas, touch } = await open(browser);
  t.after(() => context.close());
  const [nx, ny] = await screenOf(canvas, 80, 70);
  await touch('touchStart', [[nx, ny]]);
  const menu = page.getByRole('menu', { name: 'Sticky note' });
  await menu.waitFor({ timeout: 5_000 });
  await touch('touchEnd', []);
  assert.equal(await canvas.locator('g.chosen').count(), 1, 'the pressed note is not chosen');
  await page.keyboard.press('Escape');
  await menu.waitFor({ state: 'detached', timeout: 5_000 });

  // On the empty board above the notes: the box starts at the press and grows with the finger.
  const [ex, ey] = await screenOf(canvas, -40, -60);
  await touch('touchStart', [[ex, ey]]);
  await page.waitForFunction(() => document.body.textContent.includes('Selection box: move your finger to draw it'), null, { timeout: 5_000 });
  const [fx, fy] = await screenOf(canvas, 400, 160);
  await touch('touchMove', [[(ex + fx) / 2, (ey + fy) / 2]]);
  await touch('touchMove', [[fx, fy]]);
  assert.equal(await canvas.locator('[data-board-marquee]').count(), 1, 'the long press did not start a selection box');
  await touch('touchEnd', []);
  assert.equal(await canvas.locator('g.chosen').count(), 2, 'the box did not choose the two notes');
  assert.deepEqual(failures, []);
});

const docked = (page) => page.getByRole('toolbar', { name: 'Drawing tools' }).locator('button[data-tool]').evaluateAll((tools) => tools.map((each) => each.dataset.tool));

test('chromium 390 px: a phone\'s dock holds select, note, text, comment and ＋; a reader\'s select and the hand alone (§11.5, §11.6)', async (t) => {
  const browser = await sharedChromium(t);
  const writer = await open(browser, { width: 390, height: 844 });
  t.after(() => writer.context.close());
  assert.deepEqual(await docked(writer.page), ['select', 'STICKY', 'TEXT', 'COMMENT']);
  assert.equal(await writer.page.getByRole('button', { name: 'Put on the board' }).count(), 1, 'the phone\'s dock has no ＋');
  const reader = await open(browser, { width: 390, height: 844, writable: false });
  t.after(() => reader.context.close());
  assert.deepEqual(await docked(reader.page), ['select', 'HAND'], 'a reader\'s phone dock');
  assert.equal(await reader.page.getByRole('button', { name: 'Put on the board' }).count(), 0, 'a reader is offered ＋');
  assert.deepEqual([...writer.failures, ...reader.failures], []);
});

