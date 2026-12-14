// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The pen and the marker (UC-CNV-01 checks 28, 29, 30 and 31): a second press of the chosen pen -
// its key, a click or Enter - opens its options at the dock; what is chosen there is what the next
// stroke stores and what this device offers again after a reload; the line in progress is drawn as
// the stroke it becomes. With Shift a stroke is straight in steps of 15°. The eraser shows its ring,
// holds what it crosses faint, takes it off at the press's end as one undo step and says how many;
// a pen's eraser end erases under the note tool. At 390 the chosen pen stands in the dock after
// select and its options are a sheet.
//
// The realtime socket is played by the test: an empty drawing and its state vector, so a writer
// turns live. Chromium only: what this asserts is the rendered board.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { join, dirname } from 'node:path';

import { Board, Doc } from '@hubtask/whiteboard';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, modulesAt, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0f7';
const ELEMENTS = [{ id: 's1', kind: 'STICKY', x: 20, y: 30, width: 180, height: 150, text: 'Pairing worked', color_token: 'green' }];
const board = (elements) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(elements).length, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: OTHER.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
});
// The server's hand-out of a document it holds nothing of: an empty update, then its empty state
// vector, which a writer answers and so turns live.
const EMPTY_DRAWING = [Buffer.from([0, 1, 2, 0, 0]), Buffer.from([0, 0, 1, 0])];
// The Yjs the board package draws with, as its own module: a second copy would not read its documents.
const Y = await import(pathToFileURL(createRequire(import.meta.resolve('@hubtask/whiteboard')).resolve('yjs').replace(/\.cjs$/, '.mjs')).href);

async function open(browser, { width = 1440, height = 900, scheme = 'light', hasTouch = false } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height, { hasTouch });
  await page.emulateMedia({ colorScheme: scheme });
  // What the page sends on the socket, from its first message on.
  const sent = [];
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage((message) => { sent.push(message); });
    for (const message of EMPTY_DRAWING) ws.send(message);
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const request = route.request();
    const at = new URL(request.url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && request.method() === 'PATCH') return route.fulfill({ json: board(request.postDataJSON().elements ?? ELEMENTS) });
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: board(ELEMENTS) });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [board(ELEMENTS)] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: modulesAt([...(MANIFEST.modules_on ?? []), 'WHITEBOARD']) });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  await opened(page);
  return { page, context, failures, sent };
}

/** The board drawn and live: before its live document arrives a writer's board takes no change. */
async function opened(page) {
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
}

/** The objects the page sent on the socket, read as a board. */
function sentElements(sent) {
  const doc = new Doc();
  for (const message of sent) {
    if (typeof message === 'string' || message[0] !== 0 || (message[1] !== 1 && message[1] !== 2)) continue;
    let at = 2;
    let length = 0;
    for (let shift = 0; ; shift += 7) {
      const byte = message[at++];
      length += (byte & 0x7f) * 2 ** shift;
      if (byte < 0x80) break;
    }
    Y.applyUpdate(doc, new Uint8Array(message.subarray(at, at + length)));
  }
  return new Board(doc).elements();
}
/** The strokes sent on the socket, once `count` of them have left or the page has had its turns. */
async function sentStrokes(page, sent, count) {
  let found = [];
  for (let round = 0; round < 50 && (found = sentElements(sent).filter((e) => e.kind === 'STROKE')).length < count; round += 1) await page.evaluate(() => 0);
  return found;
}

const pen = (page) => page.locator('[data-tool=STROKE]');
const marker = (page) => page.locator('[data-tool=HIGHLIGHTER]');
const options = (page, name = 'Options of the pen') => page.getByRole('group', { name });
/** Whether the focused element shows the keyboard's focus ring. */
const ringed = (page) => page.evaluate(() => document.activeElement?.matches(':focus-visible') ?? false);
const focusedRadio = (page) => page.evaluate(() => (document.activeElement?.getAttribute('role') === 'radio' ? document.activeElement.getAttribute('aria-label') ?? document.activeElement.textContent.trim() : document.activeElement?.getAttribute('data-tool')));
/** What a drawn line looks like: its ink, width, see-through and dashes, as the engine computes them. */
const look = (locator) => locator.evaluate((path) => {
  const style = getComputedStyle(path);
  return { stroke: style.stroke, width: style.strokeWidth, opacity: style.strokeOpacity, dashes: style.strokeDasharray };
});
/** The colour a custom property resolves to on this page, as the engine writes a stroke's. */
const resolved = (page, property) => page.evaluate((name) => {
  const probe = document.createElementNS('http://www.w3.org/2000/svg', 'path');
  probe.style.stroke = `var(${name})`;
  document.querySelector('svg[role=application]').append(probe);
  const value = getComputedStyle(probe).stroke;
  probe.remove();
  return value;
}, property);

test('chromium: P twice opens the pen\'s options at the dock; blue and thick chosen by keys are what the next stroke stores and what the pen offers after a reload (UC-CNV-01/28)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, sent } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.focus();

  // The key once chooses the pen; again, it opens its options at the dock, the focus on the chosen colour.
  await page.keyboard.press('p');
  assert.equal(await pen(page).getAttribute('aria-pressed'), 'true');
  assert.equal(await options(page).count(), 0, 'the options open on the first press');
  await page.keyboard.press('p');
  await options(page).waitFor({ timeout: 5_000 });
  const panel = await options(page).boundingBox();
  const button = await pen(page).boundingBox();
  assert.ok(panel.y + panel.height <= button.y, 'the options do not stand above the dock');
  assert.ok(panel.x <= button.x + button.width / 2 && panel.x + panel.width >= button.x + button.width / 2, 'the options do not stand at the pen');
  assert.equal(await focusedRadio(page), 'Ink', 'the focus is not on the chosen colour');
  assert.equal(await ringed(page), true, 'opened by a key, the focused colour shows no focus ring');

  // By the keys: the arrows walk the colours to blue, Tab reaches the width, an arrow chooses thick.
  for (let i = 0; i < 6; i += 1) await page.keyboard.press('ArrowRight');
  await page.keyboard.press('Tab');
  await page.keyboard.press('ArrowRight');
  const colours = options(page).getByRole('radiogroup', { name: 'Colour' });
  assert.equal(await colours.getByRole('radio', { name: 'Blue' }).getAttribute('aria-checked'), 'true');
  assert.equal(await options(page).getByRole('radiogroup', { name: 'Width' }).getByRole('radio', { name: 'Thick' }).getAttribute('aria-checked'), 'true');
  assert.match(await options(page).textContent(), /Blue · Thick · Solid/u, 'the head does not sum the choice up');

  // Esc closes and gives the focus back to the pen; the dot on the pen is its colour now.
  await page.keyboard.press('Escape');
  await options(page).waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await focusedRadio(page), 'STROKE', 'Esc does not give the focus back to the pen');
  assert.equal(await pen(page).locator('[data-tone]').getAttribute('data-tone'), 'blue');

  // A click on the chosen pen opens the options, a colour focused without the keyboard's ring; a
  // press on the board closes them as the stroke starts.
  await pen(page).click();
  await options(page).waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => document.activeElement?.getAttribute('role') === 'radio', null, { timeout: 5_000 });
  assert.equal(await ringed(page), false, 'opened by a click, the focused colour shows the keyboard\'s focus ring');
  const area = await canvas.boundingBox();
  const from = { x: area.x + area.width / 2, y: area.y + area.height / 2 };
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  await options(page).waitFor({ state: 'detached', timeout: 5_000 });
  await page.mouse.move(from.x + 140, from.y + 60, { steps: 6 });
  await page.mouse.up();

  const [stroke] = await sentStrokes(page, sent, 1);
  assert.deepEqual([stroke?.pen ?? 'PEN', stroke?.color_token, stroke?.stroke_width], ['PEN', 'blue', 'THICK'], 'the stroke did not leave with the pen\'s options');
  const drawn = await look(canvas.locator('path.stroke').last());
  assert.deepEqual([drawn.stroke, drawn.width], [await resolved(page, '--label-blue-fg'), '6px'], 'the stroke is not drawn blue and thick');

  // Chosen, the stroke's swatch in the bar is the colour it is drawn in (scene penbar).
  await page.keyboard.press('v');
  await page.mouse.click(from.x + 70, from.y + 30);
  const swatch = page.locator('[data-board-bar]').getByRole('button', { name: 'Colour: Blue' });
  await swatch.waitFor({ timeout: 5_000 });
  assert.equal(await swatch.locator('i').evaluate((i) => getComputedStyle(i).backgroundColor), await resolved(page, '--label-blue-fg'), 'the bar\'s swatch is not the stroke\'s colour');
  await page.keyboard.press('Escape');
  await page.keyboard.press('p');

  // Enter on the pen's button opens its options too.
  await pen(page).focus();
  await page.keyboard.press('Enter');
  await options(page).waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');

  // After a reload on the same device the pen offers them again.
  await page.reload();
  await opened(page);
  await page.getByRole('application').focus();
  await page.keyboard.press('p');
  await page.keyboard.press('p');
  await options(page).waitFor({ timeout: 5_000 });
  assert.equal(await options(page).getByRole('radio', { name: 'Blue' }).getAttribute('aria-checked'), 'true', 'the colour is forgotten at a reload');
  assert.equal(await options(page).getByRole('radio', { name: 'Thick' }).getAttribute('aria-checked'), 'true', 'the width is forgotten at a reload');
  assert.deepEqual(failures, []);
});

test('chromium: the tooltip of a pen chosen from the dock stays and says to press again; it goes when the options open (UC-CNV-01/28)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());

  await pen(page).focus();
  const tip = page.getByRole('tooltip').filter({ hasText: 'Press again for colour and width.' });
  await tip.waitFor({ timeout: 5_000 });
  await page.keyboard.press('Enter');
  assert.equal(await pen(page).getAttribute('aria-pressed'), 'true');
  // A tooltip dismissed as the pen is chosen goes in a microtask: the page has its turns first.
  for (let round = 0; round < 3; round += 1) await page.evaluate(() => 0);
  assert.equal(await tip.isVisible(), true, 'choosing the pen hid the tooltip that says to press again');
  await page.keyboard.press('Enter');
  await options(page).waitFor({ timeout: 5_000 });
  await tip.waitFor({ state: 'hidden', timeout: 5_000 });
  await page.keyboard.press('Escape');
  assert.deepEqual(failures, []);
});

for (const scheme of ['light', 'dark']) {
  test(`chromium, ${scheme}: while a stroke is drawn, the line in progress has the colour, width, style and see-through the stroke has once it is let go (UC-CNV-01/29)`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, context, failures, sent } = await open(browser, { scheme });
    t.after(() => context.close());
    const canvas = page.getByRole('application');
    const area = await canvas.boundingBox();
    const strokes = canvas.locator('.stroke');

    // The pen in red, thick and dashed; the marker in green, chosen by a click each.
    await pen(page).click();
    await pen(page).click();
    await options(page).getByRole('radio', { name: 'Red' }).click();
    await options(page).getByRole('radio', { name: 'Thick' }).click();
    await options(page).getByRole('radio', { name: 'Dashed' }).click();
    await page.keyboard.press('Escape');
    await marker(page).click();
    await marker(page).click();
    await options(page, 'Options of the marker').getByRole('radio', { name: 'Green' }).click();
    assert.equal(await options(page, 'Options of the marker').getByRole('radiogroup', { name: 'Style' }).count(), 0, 'the marker offers a style');
    await page.keyboard.press('Escape');

    let count = 0;
    for (const [tool, y] of [[pen, 0.3], [marker, 0.6]]) {
      await tool(page).click();
      const from = { x: area.x + area.width * 0.3, y: area.y + area.height * y };
      await page.mouse.move(from.x, from.y);
      await page.mouse.down();
      await page.mouse.move(from.x + 120, from.y + 40, { steps: 5 });
      await page.mouse.move(from.x + 240, from.y, { steps: 5 });
      assert.equal(await strokes.count(), count + 1, 'no line in progress is drawn');
      const drafting = await look(strokes.last());
      await page.mouse.up();
      count += 1;
      await sentStrokes(page, sent, count);
      await page.waitForFunction((n) => document.querySelectorAll('svg[role=application] path.stroke').length === n, count, { timeout: 5_000 });
      const stored = await look(canvas.locator('path.stroke').last());
      assert.deepEqual(drafting, stored, `the ${tool === pen ? 'pen' : 'marker'}'s line in progress is not drawn as its stroke`);
    }
    const [red, green] = (await sentStrokes(page, sent, 2)).sort((a, b) => a.y - b.y);
    assert.deepEqual([red.color_token, red.stroke_width, red.stroke_style], ['red', 'THICK', 'DASHED']);
    assert.deepEqual([green.pen, green.color_token], ['HIGHLIGHTER', 'green']);
    assert.deepEqual(failures, []);
  });
}

/** A stroke's first and last point on the board, and the angle between them in degrees. */
const angleOf = (stroke) => {
  const [x0, y0] = stroke.points;
  const [x1, y1] = stroke.points.slice(-2);
  return Math.round((Math.atan2(y1 - y0, x1 - x0) * 180) / Math.PI);
};

test('chromium: with Shift held the pen and the marker draw a straight line from where the stroke started, at 30° where the pointer went at 29° (UC-CNV-01/30)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, sent } = await open(browser);
  t.after(() => context.close());
  const area = await page.getByRole('application').boundingBox();

  let count = 0;
  for (const [tool, y] of [[pen, 0.3], [marker, 0.6]]) {
    await tool(page).click();
    const from = { x: area.x + area.width * 0.3, y: area.y + area.height * y };
    await page.mouse.move(from.x, from.y);
    await page.mouse.down();
    // A wavy way first, freehand; then Shift, and the pointer ends 29° below the level.
    await page.mouse.move(from.x + 40, from.y + 30, { steps: 4 });
    await page.keyboard.down('Shift');
    await page.mouse.move(from.x + 175, from.y + 97, { steps: 6 });
    assert.equal(await page.locator('[data-board-baseline]').count(), 1, 'no level is drawn for the straight line');
    await page.mouse.up();
    await page.keyboard.up('Shift');
    count += 1;
    const strokes = await sentStrokes(page, sent, count);
    const stroke = strokes.find((each) => (each.pen ?? 'PEN') === (tool === pen ? 'PEN' : 'HIGHLIGHTER'));
    assert.equal(stroke?.points.length, 4, `the ${tool === pen ? 'pen' : 'marker'}'s line is not two points`);
    assert.equal(angleOf(stroke), 30, `the ${tool === pen ? 'pen' : 'marker'}'s line is not at 30°`);
    assert.equal(await page.locator('[data-board-baseline]').count(), 0, 'the level stays after the stroke');
  }
  assert.deepEqual(failures, []);
});

for (const scheme of ['light', 'dark']) {
  test(`chromium, ${scheme}: the eraser shows its ring, holds what it crosses faint, takes both off at the press's end as one undo step and says so; a pen's eraser end erases under the note tool (UC-CNV-01/31)`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, context, failures, sent } = await open(browser, { scheme });
    t.after(() => context.close());
    const canvas = page.getByRole('application');
    const area = await canvas.boundingBox();
    const strokes = canvas.locator('path.stroke');
    const at = (x, y) => ({ x: area.x + area.width * x, y: area.y + area.height * y });

    // Two strokes, one above the other.
    await pen(page).click();
    for (const y of [0.4, 0.55]) {
      const from = at(0.3, y);
      await page.mouse.move(from.x, from.y);
      await page.mouse.down();
      await page.mouse.move(from.x + 300, from.y, { steps: 6 });
      await page.mouse.up();
    }
    await sentStrokes(page, sent, 2);
    await page.waitForFunction(() => document.querySelectorAll('svg[role=application] path.stroke').length === 2, null, { timeout: 5_000 });

    // The ring stands at the pointer before any press, as wide as the eraser's reach.
    await page.locator('[data-tool=ERASER]').click();
    const top = at(0.45, 0.3);
    await page.mouse.move(top.x, top.y);
    const ring = page.locator('[data-board-eraser]');
    await ring.waitFor({ timeout: 5_000 });
    const drawn = await ring.boundingBox();
    assert.ok(Math.abs(drawn.x + drawn.width / 2 - top.x) < 2 && Math.abs(drawn.y + drawn.height / 2 - top.y) < 2, 'the ring does not stand at the pointer');
    assert.ok(drawn.width >= 16 && drawn.width <= 20, `the ring is ${drawn.width} px wide, not the reach of 8 px round the pointer`);

    // Pressed across both, both stay and go faint; let go, both go at once.
    await page.mouse.down();
    const bottom = at(0.45, 0.7);
    await page.mouse.move(bottom.x, bottom.y, { steps: 40 });
    assert.equal(await strokes.count(), 2, 'a stroke goes before the press ends');
    assert.deepEqual(await strokes.evaluateAll((all) => all.map((path) => getComputedStyle(path).opacity)), ['0.3', '0.3'], 'the strokes crossed are not faint');
    await page.mouse.up();
    await page.waitForFunction(() => document.querySelectorAll('svg[role=application] path.stroke').length === 0, null, { timeout: 5_000 });
    assert.equal(sentElements(sent).filter((e) => e.kind === 'STROKE').length, 0, 'the erasure did not leave on the socket');
    await page.waitForFunction(() => [...document.querySelectorAll('[aria-live=polite]')].some((region) => region.textContent.includes('2 drawings erased')), null, { timeout: 5_000 });

    // One undo brings both back.
    await page.keyboard.press('ControlOrMeta+z');
    await page.waitForFunction(() => document.querySelectorAll('svg[role=application] path.stroke').length === 2, null, { timeout: 5_000 });
    assert.equal((await sentStrokes(page, sent, 2)).length, 2, 'the undo did not leave on the socket');

    // A pen's eraser end, with the note tool chosen, erases the stroke it presses and puts no note.
    await page.locator('[data-tool=STICKY]').click();
    const notes = sentElements(sent).filter((e) => e.kind === 'STICKY').length;
    const on = at(0.45, 0.4);
    await canvas.evaluate((svg, { x, y }) => {
      const options = { bubbles: true, cancelable: true, composed: true, pointerId: 7, pointerType: 'pen', isPrimary: true, clientX: x, clientY: y, button: 0, buttons: 32 };
      svg.dispatchEvent(new PointerEvent('pointerdown', options));
      svg.dispatchEvent(new PointerEvent('pointermove', { ...options, clientY: y + 2 }));
      svg.dispatchEvent(new PointerEvent('pointerup', { ...options, clientY: y + 2, buttons: 0 }));
    }, on);
    await page.waitForFunction(() => document.querySelectorAll('svg[role=application] path.stroke').length === 1, null, { timeout: 5_000 });
    assert.equal(sentElements(sent).filter((e) => e.kind === 'STROKE').length, 1, 'the eraser end\'s erasure did not leave on the socket');
    assert.equal(sentElements(sent).filter((e) => e.kind === 'STICKY').length, notes, 'the eraser end put a note');
    assert.deepEqual(failures, []);
  });
}

test('chromium: at 390 the chosen pen stands in the dock after select, and a second press opens its options as a sheet (UC-CNV-01/28)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { width: 390, height: 844, hasTouch: true });
  t.after(() => context.close());
  const tools = () => page.locator('[data-tool]').evaluateAll((all) => all.map((each) => each.getAttribute('data-tool')));
  assert.deepEqual(await tools(), ['select', 'STICKY', 'TEXT', 'COMMENT'], 'a phone\'s dock holds a pen before one is chosen');

  // The pen stays under Insert; chosen there, it stands after select with its colour.
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: 'Pen' }).click();
  assert.deepEqual(await tools(), ['select', 'STROKE', 'STICKY', 'TEXT', 'COMMENT'], 'the chosen pen does not stand after select');
  assert.equal(await pen(page).locator('[data-tone]').getAttribute('data-tone'), 'ink');

  // Pressed again, its options are a sheet titled with the pen's name.
  await pen(page).click();
  const sheet = page.getByRole('dialog', { name: 'Pen' });
  await sheet.waitFor({ timeout: 5_000 });
  await sheet.getByRole('group', { name: 'Options of the pen' }).getByRole('radio', { name: 'Teal' }).click();
  await page.keyboard.press('Escape');
  await sheet.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await pen(page).locator('[data-tone]').getAttribute('data-tone'), 'teal');
  const kept = await page.evaluate(() => JSON.parse(localStorage.getItem('hubtask.board.pens') ?? '{}'));
  assert.equal(kept.PEN?.color, 'teal', 'the colour is not kept on the device');

  // Another tool takes the pen out of the dock again.
  await page.locator('[data-tool=select]').click();
  assert.deepEqual(await tools(), ['select', 'STICKY', 'TEXT', 'COMMENT']);
  assert.deepEqual(failures, []);
});
