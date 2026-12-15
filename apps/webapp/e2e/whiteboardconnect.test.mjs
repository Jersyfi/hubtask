// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Connectors, outlines and trees (specification-client.md §5.6, §5.8, §6, §11.3, §15.2):
// UC-CNV-01 check 16 (each line's width and style, a shape's outline colour and fill, a
// connector's colour), UC-CNV-01 check 17 (the twenty outlines in two groups, from the dock and the
// bar), UC-CNV-04 check 10 (Tidy as tree in three directions, one step). A quick handle's connected
// copy and its line let go on the empty board (the small menu), Connect to… (L-8), a connector's
// ends re-attached to a side or left free, the line tool's free ends, a label edited in place, the
// heads, a lock that refuses (W-10) and a reader who changes nothing. Mouse and keyboard; Chromium.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { choose } from './choose.mjs';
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
const boardOf = (elements, writable = true) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Connect', background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable, trashed_at: null,
  scene_bytes: JSON.stringify(elements).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-11-30T09:00:00Z',
  updated_by: OTHER.id, updated_at: '2026-11-30T09:00:00Z', version: 1, scene_version: 2,
});

async function open(browser, elements = ELEMENTS, writable = true, drawn = true, [width, height] = [1440, 900]) {
  const { page, context, failures } = await signedIn(browser, width, height);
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
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: boardOf(elements, writable) });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  // A board whose objects lie far apart may open on none of them.
  await (drawn ? canvas.locator('g.object').first() : canvas).waitFor({ timeout: 20_000 });
  const state = writable ? 'Saved' : 'Read only';
  await page.waitForFunction((word) => document.querySelector('[data-board-status]')?.textContent.includes(word), state, { timeout: 10_000 });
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

/** Drags from a window point to a board point in steps, Ctrl/⌘ held where asked. */
async function dragTo(page, from, x, y, { ctrl = false, before } = {}) {
  const to = await screenOf(page, x, y);
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  if (ctrl) await page.keyboard.down('ControlOrMeta');
  await page.mouse.move((from.x + to.x) / 2, (from.y + to.y) / 2, { steps: 4 });
  await page.mouse.move(to.x, to.y, { steps: 4 });
  const seen = before ? await before() : undefined;
  await page.mouse.up();
  if (ctrl) await page.keyboard.up('ControlOrMeta');
  return seen;
}

/** The middle of a handle on the screen. */
async function middleOf(locator) {
  const b = await locator.boundingBox();
  return { x: b.x + b.width / 2, y: b.y + b.height / 2 };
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
  // A shape's quick handle stands clear of the arrowhead that ends on its side (§5.8): the head runs
  // 15 of the shape's units back from the side at a medium width.
  await clickAt(page, 480, 50);
  const goal = await canvas.locator('g.object[data-id="s2"] > path').boundingBox();
  const disc = await page.locator('[data-handle="quick-w"] .disc').boundingBox();
  const head = (15 * goal.width) / 160;
  assert.ok(disc.x + disc.width <= goal.x - head, `the quick handle covers the arrowhead: ${disc.x + disc.width} against ${goal.x - head}`);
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
  // The dialog's title names the act once; its button is the act's verb (voice-and-tone §2.1).
  assert.deepEqual(await dialog.getByText('Connect to', { exact: true }).evaluateAll((all) => all.map((each) => each.getBoundingClientRect().width > 4)), [true, false], 'the field draws the title a second time');
  await choose(dialog.getByRole('combobox', { name: 'Connect to' }), { label: 'Shape: Goal' });
  const saving = saveWhere(page, (elements) => elements.some((e) => e.kind === 'CONNECTOR' && e.from === 'n1' && e.to === 's2'));
  await dialog.getByRole('button', { name: 'Connect', exact: true }).click();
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
  // Half way along the line from the first shape's right side (160, 50) to the second's left (400, 50).
  const pill = await canvas.locator('g.connector [data-board-label]').evaluate((rect) => {
    const b = rect.getBBox();
    return [Math.round(b.x + b.width / 2), Math.round(b.y + b.height / 2)];
  });
  assert.deepEqual(pill, [280, 50], 'the label does not stand half way along its line');

  await clickAt(page, 280, 50);
  const bar = page.locator('[data-board-bar]');
  const ended = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && e.end === 'TRIANGLE'));
  await bar.getByRole('button', { name: /^End: / }).click();
  await page.locator('[data-board-heads]').getByRole('button', { name: 'Triangle' }).click();
  await ended;
  assert.equal(await canvas.locator('g.connector .line').getAttribute('marker-end'), 'url(#wb-head-triangle-chosen)', 'the head is not the triangle\'s marker');

  const widened = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && e.stroke_width === 'THICK'));
  await bar.getByRole('button', { name: /^Line: / }).click();
  await page.locator('[data-board-line]').getByRole('radio', { name: 'Thick' }).click();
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
  assert.deepEqual(['ra', 'rb'].map((id) => laid.find((e) => e.id === id)).map((c) => [c.route, c.from_side, c.to_side]), [['STRAIGHT', 'RIGHT', 'LEFT'], ['STRAIGHT', 'RIGHT', 'LEFT']], 'the connectors do not face along the tree, their route kept');
  const back = saveWhere(page, (elements) => elements.some((e) => e.id === 'a' && e.x === -200));
  await page.getByRole('application').focus();
  await page.keyboard.press('ControlOrMeta+z');
  const undone = (await back).postDataJSON().elements;
  assert.equal(undone.find((e) => e.id === 'b').x, 250, 'one undo did not take the whole tidy back');
  const more = page.locator('[data-board-bar]').getByRole('button', { name: 'More' });
  const down = saveWhere(page, (elements) => elements.filter((e) => e.id === 'a' || e.id === 'b').every((e) => e.y === 120));
  await clickAt(page, 50, 20);
  await more.click();
  await page.getByRole('menuitem', { name: 'Tidy as tree: downwards' }).click();
  const below = (await down).postDataJSON().elements;
  assert.deepEqual(['a', 'b'].map((id) => below.find((e) => e.id === id).x), [-62, 62], 'downwards, the children do not stand side by side, centred under the root');
  // To both sides: one child a level to the right of the root, the other a level to its left.
  const both = saveWhere(page, (elements) => elements.filter((e) => e.id === 'a' || e.id === 'b').map((e) => e.x).sort((p, q) => p - q).join() === '-180,180');
  await clickAt(page, 50, 20);
  await more.click();
  await page.getByRole('menuitem', { name: 'Tidy as tree: to both sides' }).click();
  await both;
  assert.deepEqual(failures, []);
});

test('chromium: a chosen connector\'s end dragged onto a side re-attaches there, ringed while it moves (§6.5, §6.1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  await clickAt(page, 280, 50);
  const handles = canvas.locator('[data-board-line-handles]');
  assert.equal(await handles.locator('[data-handle^="end-"]').count(), 2, 'a chosen connector has no handle at each end');
  assert.equal(await handles.locator('[data-handle="label"]').count(), 1, 'a chosen connector has no handle at its label\'s place');
  const moved = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && e.to === 'n1' && e.to_side === 'TOP'));
  // The note's top side's middle is (80, 300): the end let go 4 units above it.
  const seen = await dragTo(page, await middleOf(handles.locator('[data-handle="end-to"]')), 82, 296, {
    before: async () => ({ ring: await canvas.locator('[data-board-ring]').getAttribute('data-board-ring'), side: await canvas.locator('[data-board-side]').getAttribute('data-board-side') }),
  });
  assert.deepEqual(seen, { ring: 'n1', side: 'TOP' }, 'the target is not ringed and its side not marked while the end moves');
  const line = (await moved).postDataJSON().elements.find((e) => e.id === 'c1');
  assert.deepEqual([line.from, line.to, line.to_side], ['s1', 'n1', 'TOP']);
  assert.equal(await canvas.locator('[data-board-ring]').count(), 0, 'the ring outlives the drag');
  // The line now ends on the note's top side, not at its centre (360).
  const end = await canvas.locator('g.connector[data-id="c1"] .line').evaluate((path) => { const at = path.getPointAtLength(path.getTotalLength()); return [Math.round(at.x), Math.round(at.y)]; });
  assert.deepEqual(end, [80, 300], 'the line does not meet the side it was let go on');
  assert.deepEqual(failures, []);
});

test('chromium: an end let go on the empty board, or with Ctrl/⌘ held on an object, stays free; one undo takes it back (§6.5)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  await clickAt(page, 280, 50);
  const handles = canvas.locator('[data-board-line-handles]');
  const freed = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && !e.to && e.x + e.width === 600 && e.y + e.height === 250));
  await dragTo(page, await middleOf(handles.locator('[data-handle="end-to"]')), 600, 250);
  const line = (await freed).postDataJSON().elements.find((e) => e.id === 'c1');
  assert.equal(line.from, 's1', 'the other end let go of its object');
  assert.equal(line.to_side ?? null, null);
  const held = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && !e.to && Math.round(e.x + e.width) === 80 && Math.round(e.y + e.height) === 360));
  await dragTo(page, await middleOf(handles.locator('[data-handle="end-to"]')), 80, 360, { ctrl: true });
  await held;
  const back = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && !e.to && e.x + e.width === 600));
  await page.getByRole('application').focus();
  await page.keyboard.press('ControlOrMeta+z');
  await back;
  assert.deepEqual(failures, []);
});

test('chromium: the line tool draws a line with free ends on the empty board, chosen; dragged by its middle it moves (§6.5)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  await page.getByRole('application').focus();
  await page.keyboard.press('l');
  const drawn = saveWhere(page, (elements) => elements.some((e) => e.kind === 'CONNECTOR' && !e.from && !e.to && e.x === 700 && e.y === 200));
  await dragTo(page, await screenOf(page, 700, 200), 900, 300);
  const line = (await drawn).postDataJSON().elements.find((e) => e.kind === 'CONNECTOR' && !e.from);
  assert.deepEqual([line.width, line.height, line.end], [200, 100, 'ARROW']);
  await page.locator('[data-board-bar]').getByRole('button', { name: /Straight/u }).waitFor({ timeout: 5_000 });
  const moved = saveWhere(page, (elements) => elements.some((e) => e.id === line.id && e.x === 750 && e.y === 200));
  await dragTo(page, await screenOf(page, 800, 250), 850, 250);
  await moved;
  assert.equal(await canvas.locator('g.connector').count(), 2);
  assert.deepEqual(failures, []);
});

test('chromium: a press of the line tool let go within 4 px draws nothing and keeps the tool, so the next drag draws the line; after it the dock shows select (§6.5)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  await canvas.focus();
  await page.keyboard.press('l');
  const at = await screenOf(page, 700, 200);
  await page.mouse.move(at.x, at.y);
  await page.mouse.down();
  await page.mouse.move(at.x + 3, at.y + 1);
  await page.mouse.up();
  assert.equal(await canvas.locator('g.connector').count(), 1, 'a press that did not move drew a line');
  assert.equal(await page.locator('[data-tool=CONNECTOR]').getAttribute('aria-pressed'), 'true', 'a press that drew nothing used the line tool up');
  const drawn = saveWhere(page, (elements) => elements.some((e) => e.kind === 'CONNECTOR' && !e.from && !e.to && e.x === 700 && e.y === 200));
  await dragTo(page, at, 900, 300);
  await drawn;
  assert.equal(await canvas.locator('g.connector').count(), 2, 'the drag after the press drew no line');
  assert.equal(await page.locator('[data-tool=select]').getAttribute('aria-pressed'), 'true', 'the dock does not show select after the line');
  assert.deepEqual(failures, []);
});

test('chromium: the line tool from an object to another\'s side attaches both ends, the side kept (§6.5)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  await page.getByRole('application').focus();
  await page.keyboard.press('l');
  const drawn = saveWhere(page, (elements) => elements.some((e) => e.kind === 'CONNECTOR' && e.from === 'n1' && e.to === 's2'));
  // From the note to 6 units left of the second shape's left side's middle (400, 50).
  await dragTo(page, await screenOf(page, 80, 360), 394, 50);
  const line = (await drawn).postDataJSON().elements.find((e) => e.from === 'n1');
  assert.equal(line.to_side, 'LEFT');
  assert.deepEqual(failures, []);
});

test('chromium: the object\'s menu adds after it in four directions, as a quick handle does, connected and its field open (§5.8, §11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  await clickAt(page, 80, 50);
  await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
  const names = await page.getByRole('menuitem', { name: /^Add after: / }).allTextContents();
  assert.deepEqual(names.map((each) => each.trim()), ['Add after: to the right', 'Add after: below', 'Add after: to the left', 'Add after: above']);
  await page.getByRole('menuitem', { name: 'Add after: below' }).click();
  await page.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  assert.equal(await canvas.locator('g.object.shape').count(), 3, 'the act put no copy');
  const saving = saveWhere(page, (elements) => elements.some((e) => e.kind === 'SHAPE' && e.text === 'Below'));
  await page.keyboard.type('Below');
  await page.keyboard.press('Escape');
  const elements = (await saving).postDataJSON().elements;
  const below = elements.find((e) => e.text === 'Below');
  const from = elements.find((e) => e.id === 's1');
  assert.ok(below.y >= from.y + from.height + 80, `the copy does not stand 80 below the shape: ${below.y}`);
  const line = elements.find((e) => e.kind === 'CONNECTOR' && e.to === below.id);
  assert.deepEqual([line?.from, line?.from_side, line?.to_side], ['s1', 'BOTTOM', 'TOP'], 'the copy is not connected from the side it was added after');
  assert.deepEqual(failures, []);
});

test('chromium: Add after below or above an object at the edge of the room brings the new object into view, under no island and not under the dock (§5.8, §13 2.4.11)', async (t) => {
  const browser = await sharedChromium(t);
  // Two notes far apart: the board opens with one at the room's top and the other at its foot.
  const elements = [
    { id: 'top', kind: 'STICKY', x: 0, y: 0, width: 160, height: 120, text: 'Top', color_token: 'amber' },
    { id: 'low', kind: 'STICKY', x: 0, y: 1600, width: 160, height: 120, text: 'Low', color_token: 'amber' },
  ];
  for (const [id, side] of [['low', 'below'], ['top', 'above']]) {
    const { page, context, failures, canvas } = await open(browser, elements);
    t.after(() => context.close());
    const at = await canvas.locator(`g.object[data-id=${id}]`).boundingBox();
    await page.mouse.click(at.x + at.width / 2, at.y + at.height / 2);
    await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
    await page.getByRole('menuitem', { name: `Add after: ${side}` }).click();
    await page.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
    const added = await canvas.locator('g.object.chosen').boundingBox();
    const window = page.viewportSize();
    const covers = { dock: await page.getByRole('toolbar', { name: 'Drawing tools' }).boundingBox(), title: await page.locator('[data-board-island=title]').boundingBox() };
    const apart = (a, b) => a.y >= b.y + b.height || a.y + a.height <= b.y || a.x >= b.x + b.width || a.x + a.width <= b.x;
    assert.ok(added.y >= 0 && added.y + added.height <= window.height, `Add after: ${side} put the note out of view: ${JSON.stringify(added)}`);
    for (const [name, cover] of Object.entries(covers)) assert.ok(apart(added, cover), `Add after: ${side} put the note under the ${name}: ${JSON.stringify([added, cover])}`);
    assert.deepEqual(failures, []);
  }
});

test('chromium: Add after to the right or to the left of an object at the room\'s side brings the new object with its outline wholly into view at 1280 and 390, and moves no view where there is room (§5.8, §13 2.4.11)', async (t) => {
  const browser = await sharedChromium(t);
  // Two notes apart: the board opens fitted, one at the room's start and the other at its end.
  const notes = (apart) => [
    { id: 'west', kind: 'STICKY', x: 0, y: 0, width: 160, height: 120, text: 'West', color_token: 'amber' },
    { id: 'east', kind: 'STICKY', x: apart, y: 0, width: 160, height: 120, text: 'East', color_token: 'amber' },
  ];
  const viewBox = (page) => page.getByRole('application').getAttribute('viewBox');
  for (const [width, height, apart] of [[1280, 800, 2400], [390, 844, 400]]) {
    for (const [id, side, isRoom] of [['east', 'to the right', false], ['west', 'to the left', false], ['east', 'to the left', true]]) {
      const { page, context, failures, canvas } = await open(browser, notes(apart), true, true, [width, height]);
      t.after(() => context.close());
      const at = await canvas.locator(`g.object[data-id=${id}]`).boundingBox();
      await page.mouse.click(at.x + at.width / 2, at.y + at.height / 2);
      const before = await viewBox(page);
      // A phone's bar at the foot holds no More: the object's menu is reached by Shift+F10 there.
      if (width < 600) await page.keyboard.press('Shift+F10');
      else await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
      await page.getByRole('menuitem', { name: `Add after: ${side}` }).click();
      await page.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
      const added = await canvas.locator('g.object.chosen').boundingBox();
      const stage = await canvas.boundingBox();
      // The chosen outline's corner squares stand half outside the object's box.
      const reach = await page.evaluate(() => Number.parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--layout-handle')) / 2);
      const where = `${width} px, Add after: ${side} of ${id}: ${JSON.stringify([added, stage])}`;
      assert.ok(added.x - stage.x >= reach && stage.x + stage.width - (added.x + added.width) >= reach, `the new note or its outline is cut at the side, ${where}`);
      assert.ok(added.y >= stage.y && added.y + added.height <= stage.y + stage.height, `the new note is out of view, ${where}`);
      if (isRoom) assert.equal(await viewBox(page), before, `the view moved though the new note had room, ${where}`);
      assert.deepEqual(failures, []);
    }
  }
});

test('chromium: a quick handle\'s drag let go on the empty board opens the small menu; Enter puts a connected note, Escape leaves a free end (§5.8)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  await clickAt(page, 80, 360);
  await dragTo(page, await middleOf(page.locator('[data-handle="quick-e"]')), 500, 360);
  const menu = page.getByRole('menu', { name: 'Put here' });
  await menu.waitFor({ timeout: 5_000 });
  assert.deepEqual((await menu.getByRole('menuitem').locator('.label').allTextContents()).map((each) => each.trim()), ['Note', 'Shape', 'Text', 'Copy of this', 'Just the line']);
  assert.equal(await canvas.locator('[data-board-draft]').count(), 1, 'the line is not drawn while the menu asks');
  // While the menu asks, the line stands as it will be drawn, solid with its arrow and its ends marked (scene connect).
  assert.equal(await canvas.locator('[data-board-draft]').getAttribute('data-board-draft'), 'set', 'the waiting line is drawn as the dashed draft');
  assert.equal(await canvas.locator('[data-board-draft]').evaluate((path) => getComputedStyle(path).strokeDasharray), 'none', 'the waiting line is dashed');
  assert.equal(await canvas.locator('[data-board-draft-head]').count(), 1, 'the waiting line has no arrow');
  assert.equal(await canvas.locator('[data-board-draft-end]').count(), 2, 'the waiting line\'s ends are not marked');
  const put = saveWhere(page, (elements) => elements.filter((e) => e.kind === 'STICKY').length === 2);
  await page.keyboard.press('Enter');
  await page.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  const elements = (await put).postDataJSON().elements;
  const note = elements.find((e) => e.kind === 'STICKY' && e.id !== 'n1');
  assert.deepEqual([note.x + note.width / 2, note.y + note.height / 2], [500, 360], 'the note is not centred on the release');
  const line = elements.find((e) => e.kind === 'CONNECTOR' && e.to === note.id);
  assert.deepEqual([line?.from, line?.from_side], ['n1', 'RIGHT'], 'the note is not connected from the handle\'s side');

  await clickAt(page, 80, 360);
  await dragTo(page, await middleOf(page.locator('[data-handle="quick-s"]')), 80, 600);
  await menu.waitFor({ timeout: 5_000 });
  const free = saveWhere(page, (all) => all.some((e) => e.kind === 'CONNECTOR' && e.from === 'n1' && e.from_side === 'BOTTOM' && !e.to));
  await page.keyboard.press('Escape');
  const loose = (await free).postDataJSON().elements.find((e) => e.kind === 'CONNECTOR' && e.from_side === 'BOTTOM');
  assert.deepEqual([loose.x + loose.width, loose.y + loose.height], [80, 600], 'the free end is not where the drag was let go');
  assert.deepEqual(failures, []);
});

test('chromium: a connector\'s menu opened low on the board stays inside the room between the islands, never over the top bar', async (t) => {
  const browser = await sharedChromium(t);
  const tall = [
    { id: 'top', kind: 'SHAPE', shape: 'RECTANGLE', x: 0, y: 0, width: 160, height: 100, text: 'Top' },
    { id: 'foot', kind: 'SHAPE', shape: 'RECTANGLE', x: 0, y: 1400, width: 160, height: 100, text: 'Foot' },
    { id: 'down', kind: 'CONNECTOR', from: 'top', to: 'foot', route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 },
  ];
  const { page, context, failures } = await open(browser, tall);
  t.after(() => context.close());
  await clickAt(page, 80, 1320, { button: 'right' });
  const menu = page.locator('[data-context-menu]');
  await menu.waitFor({ timeout: 5_000 });
  const drawn = await menu.boundingBox();
  for (const island of await page.locator('[data-board-island]').all()) {
    const at = await island.boundingBox();
    if (!at || at.height === 0) continue;
    const overlaps = drawn.x < at.x + at.width && at.x < drawn.x + drawn.width && drawn.y < at.y + at.height && at.y < drawn.y + drawn.height;
    assert.ok(!overlaps, `the menu covers an island: ${JSON.stringify([drawn, at])}`);
  }
  const bar = await page.locator('header, [role=banner]').first().boundingBox();
  if (bar) assert.ok(drawn.y >= bar.y + bar.height, `the menu opens over the top bar: ${drawn.y} above ${bar.y + bar.height}`);
  assert.deepEqual(failures, []);
});

test('chromium: a locked connector has no end handles; an end let go on a locked object attaches there, which does not change it (W-10, §5.4)', async (t) => {
  const browser = await sharedChromium(t);
  const lockedLine = ELEMENTS.map((e) => (e.id === 'c1' ? { ...e, locked: true } : e));
  const first = await open(browser, lockedLine);
  t.after(() => first.context.close());
  await clickAt(first.page, 280, 50);
  await first.page.locator('[data-board-bar]').waitFor({ timeout: 5_000 });
  assert.equal(await first.canvas.locator('[data-board-line-handles]').count(), 0, 'a locked connector shows its end handles');
  // Its end object removed, the locked line keeps a free end, and the toast says so (§5.4).
  await clickAt(first.page, 480, 50);
  await first.page.keyboard.press('Delete');
  await first.page.getByRole('paragraph').filter({ hasText: '1 locked connector keeps a free end where its object was.' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(first.failures, []);

  const lockedNote = ELEMENTS.map((e) => (e.id === 'n1' ? { ...e, locked: true } : e));
  const { page, context, failures, canvas } = await open(browser, lockedNote);
  t.after(() => context.close());
  await clickAt(page, 280, 50);
  const attached = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && e.to === 'n1'));
  await dragTo(page, await middleOf(canvas.locator('[data-handle="end-to"]')), 80, 360);
  const note = (await attached).postDataJSON().elements.find((e) => e.id === 'n1');
  assert.deepEqual([note.x, note.y, note.locked], [0, 300, true], 'the locked note changed');
  assert.deepEqual(failures, []);
});

test('chromium: a reader sees every connector drawn and changes none: no handles on a chosen one (§6.5)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas, saved } = await open(browser, ELEMENTS, false);
  t.after(() => context.close());
  assert.equal(await canvas.locator('g.connector .line').getAttribute('marker-end'), 'url(#wb-head-arrow-ink)');
  await clickAt(page, 280, 50);
  assert.equal(await canvas.locator('g.connector.chosen').count(), 1, 'a reader cannot choose a connector');
  assert.equal(await canvas.locator('[data-board-line-handles], [data-handle]').count(), 0, 'a reader sees handles');
  await dragTo(page, await screenOf(page, 400, 50), 80, 360);
  assert.equal(saved.length, 0, 'a reader saved');
  assert.deepEqual(failures, []);
});

// UC-CNV-01 check 16: each line's width and style, a shape's outline colour and fill, a connector's colour.
const LINES = [
  ...ELEMENTS.slice(0, 3),
  { id: 'p1', kind: 'STROKE', pen: 'PEN', x: 0, y: 300, width: 200, height: 10, points: [0, 0, 100, 10, 200, 0] },
  { id: 'f1', kind: 'FRAME', x: 600, y: 300, width: 300, height: 200, text: 'Frame' },
];

test('chromium: a shape, a connector, a stroke and a frame take a line width and style, a shape its outline colour and fill, a connector its colour (UC-CNV-01 check 16)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, LINES);
  t.after(() => context.close());
  const bar = page.locator('[data-board-bar]');
  const lineOf = async (pick, colour, width, style) => {
    await bar.getByRole('button', { name: /^Line: / }).click();
    const pop = page.locator('[data-board-line]');
    if (colour) await pop.getByRole('radio', { name: colour }).click();
    await pop.getByRole('radio', { name: width }).click();
    await pop.getByRole('radio', { name: style }).click();
    await page.keyboard.press('Escape');
    return pick;
  };
  const savedAs = (id, accepts) => saveWhere(page, (elements) => elements.some((e) => e.id === id && accepts(e)));
  /** A drawn line's dash and gap as seen, from its computed style: a round cap grows a dash by half its width at each end. */
  const dashSeen = (locator) => locator.evaluate((path) => {
    const style = getComputedStyle(path);
    const width = Number.parseFloat(style.strokeWidth);
    const [on, off] = style.strokeDasharray.split(/[\s,]+/u).map((each) => Number.parseFloat(each));
    const cap = style.strokeLinecap === 'round' ? width : 0;
    return { width, mark: on + cap, gap: off - cap, isRound: style.strokeLinecap === 'round' };
  });
  /** A dashed line's dashes read as dashes and a dotted line's as round dots, each with a gap at least the width wide. */
  const gapped = async (locator, style, what) => {
    const seen = await dashSeen(locator);
    assert.ok(seen.gap >= seen.width - 0.1, `${what}: a gap of ${seen.gap} at a width of ${seen.width}`);
    if (style === 'DOTTED') assert.ok(seen.isRound && Math.abs(seen.mark - seen.width) < 0.1, `${what}: not round dots (${JSON.stringify(seen)})`);
    else assert.ok(seen.mark >= 2 * seen.width, `${what}: a dash of ${seen.mark} at a width of ${seen.width}`);
  };

  await clickAt(page, 80, 50);
  const shaped = savedAs('s1', (e) => e.stroke_token === 'teal' && e.stroke_width === 'THICK' && e.stroke_style === 'DASHED' && e.fill === 'NONE');
  await lineOf('s1', 'Teal', 'Thick', 'Dashed');
  await bar.locator('[data-bar="shape.fill"] button').click();
  await page.locator('[data-board-colours]').getByRole('radio', { name: 'No fill' }).click();
  await shaped;
  const shapePath = canvas.locator('g.object.shape[data-id="s1"] > path');
  assert.deepEqual(await shapePath.evaluate((path) => [...path.classList].filter((c) => /^(?:width|style)-/u.test(c) || c === 'unfilled').sort()), ['style-dashed', 'unfilled', 'width-thick']);
  assert.equal(await shapePath.evaluate((path) => getComputedStyle(path).fill), 'none', 'a shape of no fill is filled');
  assert.equal(await shapePath.evaluate((path) => getComputedStyle(path).strokeWidth), '3px', 'a thick outline is not drawn thick');
  await gapped(shapePath, 'DASHED', 'a thick dashed outline');
  const plain = await canvas.locator('g.object.shape[data-id="s2"] > path').evaluate((path) => [getComputedStyle(path).stroke, getComputedStyle(path).strokeWidth]);
  assert.notEqual(plain[0], 'none', 'a shape of its own line draws no outline');
  assert.equal(plain[1], '1.5px', 'a shape\'s own line is not thin');

  await clickAt(page, 280, 50);
  const lined = savedAs('c1', (e) => e.color_token === 'red' && e.stroke_width === 'THIN' && e.stroke_style === 'DOTTED');
  await lineOf('c1', 'Red', 'Thin', 'Dotted');
  await lined;
  const line = canvas.locator('g.connector[data-id="c1"] .line');
  assert.deepEqual(await line.evaluate((path) => [...path.classList].filter((c) => /^(width|style)-/u.test(c)).sort()), ['style-dotted', 'width-thin']);
  await gapped(line, 'DOTTED', 'a thin dotted connector');

  await clickAt(page, 100, 310);
  const stroked = savedAs('p1', (e) => e.stroke_width === 'THICK' && e.stroke_style === 'DASHED');
  await lineOf('p1', undefined, 'Thick', 'Dashed');
  await stroked;
  assert.ok(await canvas.locator('path.stroke.style-dashed').count() === 1, 'the stroke is not drawn dashed');
  await gapped(canvas.locator('path.stroke'), 'DASHED', 'a thick dashed pen stroke');
  // No longer chosen, the connector's head at its end is drawn by the marker of its kind and its colour (§6.3).
  assert.equal(await line.getAttribute('marker-end'), 'url(#wb-head-arrow-red)', 'the head is not at the end that carries it, in the line\'s colour');
  const [ink, head] = await line.evaluate((path) => [getComputedStyle(path).stroke, getComputedStyle(document.querySelector('#wb-head-arrow-red path')).stroke]);
  assert.equal(head, ink, 'the head is not drawn in the line\'s colour');

  await clickAt(page, 610, 290);
  const framed = savedAs('f1', (e) => e.stroke_width === 'THICK' && e.stroke_style === 'DOTTED');
  await lineOf('f1', undefined, 'Thick', 'Dotted');
  await framed;
  assert.deepEqual(await canvas.locator('g.frame > path').evaluate((path) => [...path.classList].filter((c) => /^(width|style)-/u.test(c)).sort()), ['style-dotted', 'width-thick']);
  await gapped(canvas.locator('g.frame > path'), 'DOTTED', 'a thick dotted frame');
  assert.deepEqual(failures, []);
});

test('chromium: a marker\'s Line offers its width and no style, a marker stored dotted is drawn solid, and a pen\'s Line still offers both (UC-CNV-01 check 16)', async (t) => {
  const browser = await sharedChromium(t);
  const marker = { id: 'm1', kind: 'STROKE', pen: 'HIGHLIGHTER', x: 300, y: 300, width: 200, height: 10, points: [0, 0, 100, 10, 200, 0], color_token: 'amber', stroke_style: 'DOTTED' };
  const { page, context, failures, canvas } = await open(browser, [...LINES, marker]);
  t.after(() => context.close());
  const drawn = canvas.locator('path.stroke.highlighter');
  assert.equal(await drawn.evaluate((path) => getComputedStyle(path).strokeDasharray), 'none', 'a marker stored dotted is drawn dotted');
  const bar = page.locator('[data-board-bar]');
  await clickAt(page, 400, 305);
  const trigger = bar.getByRole('button', { name: /^Line: / });
  await trigger.waitFor({ timeout: 5_000 });
  assert.equal(await bar.getByRole('button', { name: 'Line: Medium', exact: true }).count(), 1, 'the marker\'s Line names a style');
  await trigger.click();
  const pop = page.locator('[data-board-line]');
  await pop.getByRole('radiogroup', { name: 'Width' }).waitFor({ timeout: 5_000 });
  assert.equal(await pop.getByRole('radiogroup', { name: 'Style' }).count(), 0, 'the marker\'s Line offers a style');
  // What the marker stored is kept as it was: nothing is rewritten, it is only drawn solid.
  const thick = saveWhere(page, (elements) => elements.some((e) => e.id === 'm1' && e.stroke_width === 'THICK' && e.stroke_style === 'DOTTED'));
  await pop.getByRole('radio', { name: 'Thick' }).click();
  await thick;
  await page.keyboard.press('Escape');
  await clickAt(page, 100, 310);
  await bar.getByRole('button', { name: /^Line: / }).click();
  await pop.getByRole('radiogroup', { name: 'Style' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: the shape tool offers twenty outlines in two groups as pictures, and puts the one picked (UC-CNV-01 check 17)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  await page.getByRole('application').focus();
  await page.keyboard.press('r');
  const fan = page.locator('[data-board-fan]');
  await fan.waitFor({ timeout: 5_000 });
  assert.equal(await fan.locator('[role="group"], .outlines-group').count() >= 2, true, 'the outlines stand in no groups');
  assert.equal(await fan.locator('button svg path').count(), 22, 'the fan does not draw fourteen basic and eight flowchart outlines');
  await fan.getByRole('button', { name: 'Hexagon' }).click();
  const put = saveWhere(page, (elements) => elements.some((e) => e.kind === 'SHAPE' && e.shape === 'HEXAGON'));
  await clickAt(page, 700, 200);
  await put;
  assert.equal(await canvas.locator('g.object.shape').count(), 3);
  assert.deepEqual(failures, []);
});

test('chromium: Swap ends between objects far apart saves a line the server takes; Shift+2 on a connector fits its drawn line', async (t) => {
  const browser = await sharedChromium(t);
  const far = [
    { id: 's1', kind: 'SHAPE', shape: 'RECTANGLE', x: 0, y: 0, width: 160, height: 100, text: 'Start' },
    { id: 's2', kind: 'SHAPE', shape: 'RECTANGLE', x: 152_552, y: 0, width: 160, height: 100, text: 'Far' },
    { id: 'c1', kind: 'CONNECTOR', from: 's1', to: 's2', route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 },
  ];
  const { page, context, failures } = await open(browser, far, true, false);
  t.after(() => context.close());
  // The board opens on the middle of the two, at its least zoom: the line runs across the view.
  await clickAt(page, 76_356, 50);
  await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
  const swapped = saveWhere(page, (elements) => elements.some((e) => e.id === 'c1' && e.from === 's2'));
  await page.getByRole('menuitem', { name: 'Swap ends' }).click();
  const line = (await swapped).postDataJSON().elements.find((e) => e.id === 'c1');
  assert.ok(Math.abs(line.width) <= 100_000 && Math.abs(line.height) <= 100_000, `the saved vector passes the server's bound: ${line.width}`);
  assert.equal(line.to, 's1', 'the arrow does not point at the other object');
  // The line chosen, Shift+2 shows its drawn length, not the board's origin at the largest zoom.
  await page.getByRole('application').focus();
  await page.keyboard.press('Shift+2');
  await page.waitForFunction(() => {
    const [x, , width] = document.querySelector('[role="application"]').getAttribute('viewBox').split(/\s+/u).map(Number);
    return Math.abs(x + width / 2 - 76_356) < 1000;
  }, undefined, { timeout: 5_000 });
  assert.deepEqual(failures, []);
});
