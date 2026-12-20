// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The board on a touch screen (specification-client.md §5.3, §15.2), through Chromium's touch
// events: UC-CNV-01 check 22 (two fingers move and zoom the board, one finger on the empty board
// moves it, a cancelled touch leaves no gesture open) and the long press of UC-CNV-04 check 9 (on
// an object it opens the object's menu; on the empty board it starts the selection box). A tablet
// at 820 px, and a phone at 390 and 360 px: its dock, and the selection's bar at the foot
// (specification-client.md §11.2, §11.5, §11.6). A finger orders the frames pane's rows by a
// row's grip, as the mouse does (§10.3). Chromium.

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
  id: BOARD_ID, hub_id: HUB.id, title: 'Touch', background: 'DOTS', background_color: 'DEFAULT', element_count: ELEMENTS.length, elements: ELEMENTS, writable: true, trashed_at: null,
  scene_bytes: JSON.stringify(ELEMENTS).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-11-29T09:00:00Z',
  updated_by: OTHER.id, updated_at: '2026-11-29T09:00:00Z', version: 1, scene_version: 2,
};

async function open(browser, { width = 820, height = 1100, writable = true, elements = ELEMENTS, isConnecting = false, targets = [] } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height, { hasTouch: true });
  // `isConnecting`: the live document never arrives, and the page's clock moves only when the walk moves it.
  if (isConnecting) await page.clock.install();
  const saved = [];
  const boardOf = (all) => ({ ...board, elements: all, element_count: all.length, scene_bytes: JSON.stringify(all).length, writable });
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {});
    if (isConnecting) return;
    ws.send(Buffer.from([0, 1, 2, 0, 0]));
    ws.send(Buffer.from([0, 0, 1, 0]));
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
    if (at.endsWith('/references:resolve')) {
      const refs = route.request().postDataJSON().references;
      return route.fulfill({ json: { data: refs.map((ref) => targets.find((target) => target.id === ref.id) ?? { kind: ref.kind, id: ref.id, anchor: null, available: false }) } });
    }
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.locator('g.object, g.frame').first().waitFor({ timeout: 20_000 });
  const cdp = await context.newCDPSession(page);
  const touch = (type, points) => cdp.send('Input.dispatchTouchEvent', { type, touchPoints: points.map(([x, y], id) => ({ x, y, id })) });
  return { page, context, failures, canvas, touch, saved };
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

// The sheet a long press opens on a phone comes up under the finger: lifting it acts on nothing.
for (const writable of [true, false]) {
  test(`chromium 390 px: lifting the finger of a long press leaves the sheet it opened open, its rows not run, for a ${writable ? 'writer' : 'reader'} (UC-CNV-04 check 9)`, async (t) => {
    const browser = await sharedChromium(t);
    const PAGE_ID = '01a0e2e0-0000-7000-8000-00000000b0d1';
    const card = { id: 'c1', kind: 'CARD', x: 0, y: 200, width: 260, height: 52, target: { kind: 'PAGE', id: PAGE_ID } };
    const targets = [{ kind: 'PAGE', id: PAGE_ID, anchor: null, available: true, title: 'Team rituals', icon: null, hub_id: HUB.id }];
    const { page, context, failures, canvas, touch, saved } = await open(browser, { width: 390, height: 844, writable, elements: [ELEMENTS[0], card], targets });
    t.after(() => context.close());
    const before = page.url();
    const area = await canvas.locator('g.card[data-id="c1"]').boundingBox();
    const [x, y] = [area.x + area.width * 0.4, area.y + area.height * 0.7];
    await touch('touchStart', [[x, y]]);
    const sheet = page.getByRole('dialog', { name: writable ? 'Card' : /Card|Team rituals/u });
    await sheet.getByRole('menuitem', { name: /Open “Team rituals”/u }).waitFor({ timeout: 5_000 });
    // The finger stands over the sheet it opened: a writer's long one over its rows, a reader's short one over its scrim.
    if (writable) assert.ok(y > (await sheet.boundingBox()).y, 'the finger stands above the writer\'s sheet');
    await touch('touchEnd', []);
    // Two frames on, what the release would do has been done.
    await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));
    assert.equal(await sheet.isVisible(), true, 'the release closed the sheet');
    assert.equal(await page.getByRole('dialog').count(), 1, 'the release opened a dialog from a row');
    assert.equal(page.url(), before, 'the release opened the card');
    assert.deepEqual(saved, [], 'the release changed the board');
    // The sheet still takes a tap of its own: its close.
    await sheet.getByRole('button', { name: /Close/u }).tap();
    await sheet.waitFor({ state: 'detached', timeout: 5_000 });
    // Once the release's click is swallowed, a click that comes without a press - assistive
    // technology's activation, a script's `click()` - acts.
    await touch('touchStart', [[x, y]]);
    await sheet.getByRole('menuitem', { name: /Open “Team rituals”/u }).waitFor({ timeout: 5_000 });
    await touch('touchEnd', []);
    await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));
    await sheet.getByRole('menuitem', { name: /Open “Team rituals”/u }).evaluate((row) => row.click());
    await page.waitForURL((url) => url.href !== before, { timeout: 5_000 });
    assert.deepEqual(failures, []);
  });
}

test('chromium 390 px: a double tap on a page\'s card opens the page; taps near its small open mark choose the card (D-37, WCAG 2.5.8)', async (t) => {
  const browser = await sharedChromium(t);
  const PAGE_ID = '01a0e2e0-0000-7000-8000-00000000b0d1';
  const card = { id: 'c1', kind: 'CARD', x: 0, y: 0, width: 260, height: 52, target: { kind: 'PAGE', id: PAGE_ID } };
  // A note far to the side, so the phone's opening fits the board small, as a full board opens.
  const note = { id: 'n1', kind: 'STICKY', x: 840, y: 0, width: 160, height: 140, text: 'Far', color_token: 'green' };
  const targets = [{ kind: 'PAGE', id: PAGE_ID, anchor: null, available: true, title: 'Team rituals', icon: null, hub_id: HUB.id }];
  const { page, context, failures, canvas, touch } = await open(browser, { width: 390, height: 844, elements: [card, note], targets });
  t.after(() => context.close());
  const mark = canvas.locator('g.card[data-id="c1"] .open-mark');
  await mark.waitFor({ timeout: 10_000 });
  const area = await mark.boundingBox();
  const [cx, cy] = [area.x + area.width / 2, area.y + area.height / 2];
  const [, , vw] = await viewOf(canvas);
  const zoom = (await canvas.boundingBox()).width / vw;
  t.diagnostic(`fitted at ${Math.round(zoom * 100)} %, the open mark ${area.width.toFixed(1)} x ${area.height.toFixed(1)} px`);
  assert.ok(area.width < 24, `the mark is ${area.width} px, so this walk does not measure a small mark`);

  // Ten taps a finger's width beside the mark on the card, each 6 to 12 px from its centre and outside it: each chooses the card.
  const box = await canvas.locator('g.card[data-id="c1"]').boundingBox();
  const chosen = canvas.locator('g.card.chosen[data-id="c1"]');
  const opened = [];
  for (let i = 0; i < 10; i += 1) {
    // Towards the card's inside: from straight left round to straight down, kept a pixel within the card.
    const angle = Math.PI / 2 + (i / 9) * Math.PI / 2;
    const far = 6 + (i % 4) * 2;
    const x = Math.max(box.x + 1, cx + Math.cos(angle) * far);
    const y = Math.min(box.y + box.height - 1, Math.max(box.y + 1, cy + Math.sin(angle) * far));
    assert.ok(Math.hypot(x - cx, y - cy) >= 6 && (x < area.x || x > area.x + area.width || y < area.y || y > area.y + area.height), `tap ${i} lands on the mark`);
    // A tap on the far note first chooses it instead, so two probe taps never make a double tap.
    const [ex, ey] = await screenOf(canvas, 920, 70);
    await touch('touchStart', [[ex, ey]]);
    await touch('touchEnd', []);
    await chosen.waitFor({ state: 'detached', timeout: 5_000 });
    await touch('touchStart', [[x, y]]);
    await touch('touchEnd', []);
    if (new URL(page.url()).pathname !== `/whiteboards/${BOARD_ID}`) {
      opened.push(i);
      await page.goBack();
      await mark.waitFor({ timeout: 10_000 });
      continue;
    }
    await chosen.waitFor({ timeout: 5_000 });
  }
  t.diagnostic(`taps beside the mark that opened the page: ${opened.length} of 10`);
  assert.deepEqual(opened, [], 'a tap beside the small mark opened the page instead of choosing the card');

  // A double tap anywhere on the card opens the page it names.
  const [px, py] = await screenOf(canvas, 60, 40);
  const before = failures.length;
  await touch('touchStart', [[px, py]]);
  await touch('touchEnd', []);
  await touch('touchStart', [[px, py]]);
  await touch('touchEnd', []);
  await page.waitForURL(`**/pages/${PAGE_ID}`, { timeout: 5_000 });
  assert.equal(failures.length, before);
});

test('chromium: while the board connects, a finger held on a note and dragged says the board waits; a plain drag moves the board and says nothing (D-30)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas, touch } = await open(browser, { isConnecting: true });
  t.after(() => context.close());
  // The clock stands from here: the note's own 2 s fallback does not come.
  await page.clock.pauseAt(await page.evaluate(() => Date.now() + 50));
  const waits = page.locator('[data-board-waits]');
  assert.equal(await waits.count(), 0, 'the note stands before any act');
  // A plain drag on the note moves the board, by design: nothing is refused.
  const [nx, ny] = await screenOf(canvas, 80, 70);
  await touch('touchStart', [[nx, ny]]);
  await touch('touchMove', [[nx + 30, ny + 10]]);
  await touch('touchMove', [[nx + 60, ny + 20]]);
  await touch('touchEnd', []);
  assert.equal(await waits.count(), 0, 'a plain drag on a note was refused');
  // Held past the hold and dragged: the finger meant the note, and the board says why it stays.
  const [hx, hy] = await screenOf(canvas, 80, 70);
  await touch('touchStart', [[hx, hy]]);
  await page.clock.runFor(350);
  await touch('touchMove', [[hx + 30, hy + 10]]);
  await touch('touchMove', [[hx + 60, hy + 20]]);
  await waits.getByText('The whiteboard is still connecting.', { exact: false }).waitFor({ timeout: 5_000 });
  await touch('touchEnd', []);
  assert.deepEqual(failures, []);
});

const docked = (page) => page.getByRole('toolbar', { name: 'Drawing tools' }).locator('button[data-tool]').evaluateAll((tools) => tools.map((each) => each.dataset.tool));

test('chromium 390 px: a phone\'s dock holds select, note, text, comment and ＋; a reader\'s select and the hand alone (§11.5, §11.6)', async (t) => {
  const browser = await sharedChromium(t);
  const writer = await open(browser, { width: 390, height: 844 });
  t.after(() => writer.context.close());
  assert.deepEqual(await docked(writer.page), ['select', 'STICKY', 'TEXT', 'COMMENT']);
  assert.equal(await writer.page.getByRole('button', { name: 'Insert' }).count(), 1, 'the phone\'s dock has no ＋');
  const reader = await open(browser, { width: 390, height: 844, writable: false });
  t.after(() => reader.context.close());
  assert.deepEqual(await docked(reader.page), ['select', 'HAND'], 'a reader\'s phone dock');
  assert.equal(await reader.page.getByRole('button', { name: 'Insert' }).count(), 0, 'a reader is offered ＋');
  assert.deepEqual([...writer.failures, ...reader.failures], []);
});

/** The foot bar's items as `data-bar` names them, those folded under ⋯ apart, and its box. */
const footOf = (page) => page.locator('[data-board-bar]').evaluate((bar) => {
  const all = [...bar.querySelectorAll('[data-bar]')];
  const r = bar.getBoundingClientRect();
  const targets = [...bar.querySelectorAll('button')].filter((b) => !b.closest('[hidden]')).map((b) => b.getBoundingClientRect());
  return {
    shown: all.filter((e) => !e.closest('[hidden]')).map((e) => e.dataset.bar), folded: all.filter((e) => e.closest('[hidden]')).map((e) => e.dataset.bar),
    box: { x: r.x, y: r.y, right: r.right, bottom: r.bottom }, least: Math.min(...targets.map((b) => Math.min(b.width, b.height))),
    // A glyph alone makes a square target; words would widen it.
    wide: [...bar.querySelectorAll('button')].filter((b) => !b.closest('[hidden]')).filter((b) => Math.abs(b.getBoundingClientRect().width - b.getBoundingClientRect().height) > 1).map((b) => b.getAttribute('aria-label') ?? b.textContent.trim()),
  };
});

test('chromium 390 px: Properties shows the chosen note\'s bar at the foot above the dock, glyphs on thumb targets (§11.2, scene select)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { width: 390, height: 844 });
  t.after(() => context.close());
  const [nx, ny] = await screenOf(canvas, 80, 70);
  await page.touchscreen.tap(nx, ny);
  await canvas.locator('g.chosen').waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[data-board-bar]').count(), 0, 'the bar stands before Properties asks for it');
  await page.getByRole('button', { name: 'Properties' }).tap();
  await page.locator('[data-board-bar]').waitFor({ timeout: 5_000 });
  const foot = await footOf(page);
  assert.deepEqual(foot.shown, ['colour', 'text.size', 'text.bold', 'comment', 'lock', 'task.make', 'more'], 'the foot bar\'s row');
  assert.deepEqual(foot.wide, [], `the foot bar draws words: ${foot.wide.join(', ')}`);
  // The view's corner gives the band above the dock to the bar while it stands.
  assert.equal(await page.getByRole('group', { name: 'The view' }).isVisible(), false, 'the view\'s corner stands beside the foot bar');
  assert.ok(foot.least >= 44, `a target of the foot bar is ${foot.least} px, under 44`);
  const dock = await page.getByRole('toolbar', { name: 'Drawing tools' }).boundingBox();
  assert.ok(foot.box.bottom <= dock.y, `the foot bar stands on the dock: its foot ${foot.box.bottom}, its top ${foot.box.y}, the dock's top ${dock.y}`);
  assert.ok(foot.box.x >= 0 && foot.box.right <= 390, 'the foot bar leaves the window');
  // As wide as its seven targets, bold among them, side by side and in the middle, as the scene draws it.
  assert.ok(foot.box.right - foot.box.x <= 7 * 44 + 16, `the foot bar is ${foot.box.right - foot.box.x} px wide, more than its seven targets`);
  assert.ok(Math.abs((foot.box.x + foot.box.right) / 2 - 195) < 2, `the foot bar stands off the middle: ${foot.box.x}–${foot.box.right}`);
  // Every act stands inside the bar, the colour's swatch first among them.
  const outside = await page.locator('[data-board-bar]').evaluate((bar) => {
    const r = bar.getBoundingClientRect();
    return [...bar.querySelectorAll('button')].filter((b) => !b.closest('[hidden]')).map((b) => [b.getAttribute('aria-label'), b.getBoundingClientRect(), getComputedStyle(b).position, b.parentElement?.className])
      .filter(([, b]) => b.left < r.left - 1 || b.right > r.right + 1 || b.top < r.top - 1 || b.bottom > r.bottom + 1).map(([name, b, pos, parent]) => `${name} at ${Math.round(b.left)},${Math.round(b.top)} ${pos} in ${parent}`);
  });
  assert.deepEqual(outside, [], 'an act of the foot bar stands outside it');
  assert.deepEqual(failures, []);
});

test('chromium 360 px: what does not fit the phone\'s foot folds under ⋯, in order, and ⋯ offers it first (§11.2)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { width: 360, height: 780 });
  t.after(() => context.close());
  await canvas.focus();
  await page.keyboard.press('ControlOrMeta+a');
  await page.getByRole('button', { name: 'Properties' }).tap();
  await page.locator('[data-board-bar]').waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-bar] [hidden]'), null, { timeout: 5_000 });
  const foot = await footOf(page);
  const row = ['several.count', 'colour', 'arrange.align', 'group', 'task.make', 'comment', 'lock'];
  assert.ok(foot.folded.length > 0, 'nothing folded at 360 px');
  assert.deepEqual([...foot.shown.filter((id) => id !== 'more'), ...foot.folded], row, 'the row and what folded are not the bar\'s order');
  assert.equal(foot.shown.at(-1), 'more');
  assert.ok(foot.box.x >= 0 && foot.box.right <= 360, `the foot bar leaves the window: ${foot.box.x}–${foot.box.right}`);
  await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).tap();
  const more = page.getByRole('menu', { name: 'More' });
  await more.waitFor({ timeout: 5_000 });
  const first = (await more.getByRole('menuitem').allTextContents()).map((each) => each.trim()).slice(0, foot.folded.length);
  assert.equal(first.length, foot.folded.length, 'the menu does not begin with what folded');
  assert.deepEqual(failures, []);
});

test('chromium: a finger drags a frames-pane row by its grip, the row lifted, and the drop writes every slide (§10.3)', async (t) => {
  const browser = await sharedChromium(t);
  const frames = [
    { id: 'fa', kind: 'FRAME', x: 0, y: 0, width: 400, height: 300, text: 'Alpha' },
    { id: 'fb', kind: 'FRAME', x: 600, y: 0, width: 400, height: 300, text: 'Beta' },
    { id: 'fc', kind: 'FRAME', x: 1200, y: 0, width: 400, height: 300, text: 'Gamma' },
  ];
  const { page, context, failures, canvas, touch, saved } = await open(browser, { elements: frames });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=frames]').tap();
  const pane = page.locator('[data-board-part=frames]');
  await pane.waitFor({ timeout: 5_000 });
  const names = () => pane.locator('.row-name').allTextContents();
  assert.deepEqual(await names(), ['Alpha', 'Beta', 'Gamma']);

  // Gamma's row carried by a finger on its grip above Alpha's.
  const before = await viewOf(canvas);
  const grip = await pane.locator('[data-board-frame-grip=fc]').boundingBox();
  const first = await pane.locator('li').first().boundingBox();
  const x = grip.x + grip.width / 2;
  const y = grip.y + grip.height / 2;
  await touch('touchStart', [[x, y]]);
  for (let step = 1; step <= 8; step += 1) await touch('touchMove', [[x, y + ((first.y + 4 - y) * step) / 8]]);
  assert.equal(await pane.locator('li.dragged').count(), 1, 'the row under the finger is not drawn lifted');
  const writes = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  await touch('touchEnd', []);
  await page.waitForFunction(() => document.querySelector('[data-board-part=frames] .row-name')?.textContent === 'Gamma', null, { timeout: 5_000 });
  assert.deepEqual(await names(), ['Gamma', 'Alpha', 'Beta']);
  await writes;
  const byId = Object.fromEntries(saved.at(-1).elements.map((e) => [e.id, e]));
  assert.deepEqual([byId.fc.slide, byId.fa.slide, byId.fb.slide], [1, 2, 3], 'the finger\'s drag did not write the slides');
  // The finger's drag was the row's: the board did not move under the pane.
  assert.deepEqual(await viewOf(canvas), before, 'the finger on the grip moved the board');
  assert.deepEqual(failures, []);
});
