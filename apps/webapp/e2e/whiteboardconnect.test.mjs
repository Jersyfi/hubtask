// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Connectors, outlines and trees (specification-client.md §5.6, §5.8, §6, §11.3, §15.2):
// UC-CNV-01 check 16 (a connector's and a shape's line, a shape's fill), UC-CNV-01 check 17 (the
// twenty outlines drawn as outlines), UC-CNV-04 check 10 (Tidy as tree, one step). The quick
// handle's connected copy, Connect to… (L-8), a label edited in place, the heads, and a lock that
// refuses (W-10). Mouse and keyboard; Chromium.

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

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000c0c1';
// Two shapes joined by a connector, a note below, and a small tree to the right.
const ELEMENTS = [
  { id: 's1', kind: 'SHAPE', shape: 'RECTANGLE', x: 0, y: 0, width: 160, height: 100, text: 'Start' },
  { id: 's2', kind: 'SHAPE', shape: 'RECTANGLE', x: 400, y: 0, width: 160, height: 100, text: 'Goal' },
  { id: 'c1', kind: 'CONNECTOR', from: 's1', to: 's2', route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 },
  { id: 'n1', kind: 'STICKY', x: 0, y: 300, width: 160, height: 120, text: 'Loose', color_token: 'amber' },
];
const TREE = [
  { id: 'r', kind: 'SHAPE', shape: 'ROUNDED', x: 0, y: 0, width: 100, height: 40, text: 'Root' },
  { id: 'a', kind: 'SHAPE', shape: 'ROUNDED', x: -200, y: 300, width: 100, height: 40, text: 'A' },
  { id: 'b', kind: 'SHAPE', shape: 'ROUNDED', x: 250, y: -250, width: 100, height: 40, text: 'B' },
  { id: 'ra', kind: 'CONNECTOR', from: 'r', to: 'a', route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 },
  { id: 'rb', kind: 'CONNECTOR', from: 'r', to: 'b', route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 },
];
const boardOf = (elements) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Connect', element_count: elements.length, elements, writable: true, trashed_at: null,
  scene_bytes: JSON.stringify(elements).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-11-30T09:00:00Z',
  updated_by: OTHER.id, updated_at: '2026-11-30T09:00:00Z', version: 1, scene_version: 2,
});

async function open(browser, elements = ELEMENTS) {
  const { page, context, failures } = await signedIn(browser, 1440, 900);
  const saved = [];
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && route.request().method() === 'PATCH') {
      const body = route.request().postDataJSON();
      saved.push(body);
      return route.fulfill({ json: boardOf(body.elements ?? elements) });
    }
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: boardOf(elements) });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  return { page, context, failures, saved, canvas };
}

/** The window point of a board point. */
async function screenOf(page, x, y) {
  return page.getByRole('application').evaluate((svg, [bx, by]) => {
    const [vx, vy, vw] = svg.getAttribute('viewBox').split(/\s+/u).map(Number);
    const rect = svg.getBoundingClientRect();
    const zoom = rect.width / vw;
    return { x: rect.x + (bx - vx) * zoom, y: rect.y + (by - vy) * zoom };
  }, [x, y]);
}

async function clickAt(page, x, y, options = {}) {
  const p = await screenOf(page, x, y);
  await page.mouse.click(p.x, p.y, options);
}

/** Waits for a save whose scene the test accepts, registered before the act that causes it. */
function saveWhere(page, accepts) {
  return page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID) && accepts(request.postDataJSON().elements ?? []), { timeout: 15_000 });
}

test('chromium: a quick handle\'s click puts a connected copy beyond its side, its field open (§5.8, L-8)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  await clickAt(page, 80, 50);
  await page.locator('[data-handle="quick-e"]').click();
  assert.equal(await canvas.locator('g.object.shape').count(), 3, 'the click put no copy');
  assert.equal(await canvas.locator('g.connector').count(), 2, 'the copy is not connected');
  const field = page.getByRole('textbox', { name: 'Words' });
  await field.waitFor({ timeout: 5_000 });
  const saving = saveWhere(page, (elements) => elements.some((e) => e.kind === 'SHAPE' && e.text === 'Copy'));
  await page.keyboard.type('Copy');
  await page.keyboard.press('Escape');
  const elements = (await saving).postDataJSON().elements;
  const copy = elements.find((e) => e.text === 'Copy');
  assert.equal(copy.shape ?? 'RECTANGLE', 'RECTANGLE');
  assert.equal(copy.x, 160 + 80, 'the copy does not stand 80 beyond the side');
  const line = elements.find((e) => e.kind === 'CONNECTOR' && e.to === copy.id);
  assert.equal(line?.from, 's1', 'the copy is not connected to the shape it came from');
  assert.equal(line?.route, 'ELBOW');
  assert.deepEqual(failures, []);
});

test('chromium: Connect to… in the object\'s menu joins it to another object chosen from a list (L-8)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  await clickAt(page, 80, 360);
  await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
  await page.getByRole('menuitem', { name: 'Connect to…' }).click();
  const dialog = page.getByRole('dialog', { name: 'Connect to' });
  await dialog.getByRole('combobox').selectOption({ label: 'Shape: Goal' });
  const saving = saveWhere(page, (elements) => elements.some((e) => e.kind === 'CONNECTOR' && e.from === 'n1' && e.to === 's2'));
  await dialog.getByRole('button', { name: 'Apply' }).click();
  assert.equal(await canvas.locator('g.connector').count(), 2, 'no connector is drawn');
  await saving;
  assert.deepEqual(failures, []);
});

test('chromium: a double click on a connector edits its label in place; the bar changes its end and its width', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  const p = await screenOf(page, 280, 50);
  await page.mouse.dblclick(p.x, p.y);
  const field = page.getByRole('textbox', { name: 'Words' });
  await field.waitFor({ timeout: 5_000 });
  const labelled = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && e.text === 'yes'));
  await page.keyboard.type('yes');
  await page.keyboard.press('Escape');
  await labelled;
  assert.match(await canvas.locator('g.connector').textContent(), /yes/u, 'the label is not drawn');
  assert.equal(await canvas.locator('g.connector [data-board-label]').count(), 1, 'the label stands on no pill');

  await clickAt(page, 280, 50);
  const bar = page.locator('[data-board-bar]');
  const ended = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && e.end === 'TRIANGLE'));
  await bar.getByRole('button', { name: /^End: / }).click();
  await page.getByRole('menuitemradio', { name: 'Triangle' }).or(page.getByRole('menuitem', { name: 'Triangle' })).click();
  await ended;
  assert.equal(await canvas.locator('g.connector .line').getAttribute('marker-end'), 'url(#wb-head-triangle-chosen)', 'the head is not the triangle\'s marker');

  const widened = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && e.stroke_width === 'THICK'));
  await bar.getByRole('button', { name: /^Line: / }).click();
  await page.locator('[data-board-line]').getByRole('button', { name: 'Thick' }).click();
  await widened;
  assert.ok(await canvas.locator('g.connector .line').evaluate((line) => line.classList.contains('width-thick')), 'the line is not drawn thick');
  assert.deepEqual(failures, []);
});

test('chromium: a shape takes one of twenty outlines from the bar\'s pictures (UC-CNV-01 check 17)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  await clickAt(page, 80, 50);
  const bar = page.locator('[data-board-bar]');
  await bar.getByRole('button', { name: /^Outline: / }).click();
  const outlines = page.locator('[data-board-outlines]');
  assert.equal(await outlines.locator('button svg path').count(), 22, 'the popover does not draw fourteen and eight outlines');
  const shaped = saveWhere(page, (elements) => elements.some((e) => e.id === 's1' && e.shape === 'CLOUD'));
  await outlines.getByRole('button', { name: 'Cloud' }).click();
  await shaped;
  assert.match(await canvas.locator('g.object.shape').first().locator('path').first().getAttribute('d'), / C /u, 'the cloud is not drawn by its curves');
  assert.deepEqual(failures, []);
});

test('chromium: a locked connector refuses its label, and says so (W-10)', async (t) => {
  const browser = await sharedChromium(t);
  const locked = ELEMENTS.map((e) => (e.id === 'c1' ? { ...e, locked: true } : e));
  const { page, context, failures, saved } = await open(browser, locked);
  t.after(() => context.close());
  const p = await screenOf(page, 280, 50);
  await page.mouse.dblclick(p.x, p.y);
  await page.getByRole('paragraph').filter({ hasText: 'Locked: unlock it first to change it.' }).waitFor({ timeout: 5_000 });
  assert.equal(await page.getByRole('textbox', { name: 'Words' }).count(), 0, 'a locked connector opened its label');
  assert.ok(saved.every((body) => (body.elements ?? []).every((e) => e.id !== 'c1' || !e.text)), 'a locked connector\'s label was written');
  assert.deepEqual(failures, []);
});

test('chromium: Tidy as tree lays out what is connected to the right as one step, and undo takes it back (UC-CNV-04 check 10)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, TREE);
  t.after(() => context.close());
  await clickAt(page, 50, 20);
  const tidied = saveWhere(page, (elements) => elements.filter((e) => e.id === 'a' || e.id === 'b').every((e) => e.x === 180));
  await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
  await page.getByRole('menuitem', { name: 'Tidy as tree: to the right' }).click();
  const laid = (await tidied).postDataJSON().elements;
  const [b, a] = ['b', 'a'].map((id) => laid.find((e) => e.id === id));
  assert.deepEqual([b.y, a.y], [-32, 32], 'the children do not stand one under another, centred on the root, in their order');
  const back = saveWhere(page, (elements) => elements.some((e) => e.id === 'a' && e.x === -200));
  await page.getByRole('application').focus();
  await page.keyboard.press('ControlOrMeta+z');
  const undone = (await back).postDataJSON().elements;
  assert.equal(undone.find((e) => e.id === 'b').x, 250, 'one undo did not take the whole tidy back');
  assert.deepEqual(failures, []);
});
