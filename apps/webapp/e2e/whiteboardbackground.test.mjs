// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The board's background and snap (UC-CNV-01 checks 32 and 33): a writer chooses Lines in the board
// menu's panel *Background …* and the save names it; another person's open board draws lines without a reload; a reader
// sees the pattern and is offered neither Background nor Snap to the grid; a reload draws what was
// saved. Ctrl with ' switches snap on and says so, a note moved lands on the 20-unit step, and snap
// stays on over a reload. While presenting no pattern is drawn.
//
// Each person is a browser context of their own. The realtime socket is played by the test as a
// relay: every page gets the server's hand-out of the drawing, and what one page sends reaches the
// others, as the server relays the live document's updates. Chromium only.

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

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0f8';
const ELEMENTS = [
  { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 420, height: 300, text: 'Went well', slide: 1 },
  { id: 's1', kind: 'STICKY', x: 30, y: 50, width: 180, height: 150, text: 'Pairing worked', color_token: 'green' },
];
const boardOf = (writable, elements, background, colour = 'DEFAULT') => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background, background_color: colour, element_count: elements.length, elements, writable, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(elements).length, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-12-09T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-12-09T09:00:00Z', version: 1,
});

function varUint(n) {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
}
const Y = await import(pathToFileURL(createRequire(import.meta.resolve('@hubtask/whiteboard')).resolve('yjs').replace(/\.cjs$/, '.mjs')).href);
/** The server's hand-out of a drawing that holds these objects: its update, then its state vector. */
function drawingOf(elements) {
  const doc = new Doc();
  new Board(doc).seed(elements);
  const update = Y.encodeStateAsUpdate(doc);
  const vector = Y.encodeStateVector(doc);
  return [Buffer.from([0, 1, ...varUint(update.length), ...update]), Buffer.from([0, 0, ...varUint(vector.length), ...vector])];
}

/**
 * The people at one board, each in a context of their own, joined by the relay. What the board's
 * save stores is what every later read answers: `stored` holds it.
 */
async function people(browser, persons) {
  const stored = { background: 'DOTS', elements: ELEMENTS, saves: [] };
  const drawing = drawingOf(ELEMENTS);
  const sockets = [];
  const handedOut = [];
  const opened = [];
  for (const [index, person] of persons.entries()) {
    const { page, context, failures } = await signedIn(browser, person.width ?? 1440, person.height ?? 900);
    await page.emulateMedia({ colorScheme: person.scheme ?? 'light' });
    await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
      sockets[index] = ws;
      ws.onMessage((message) => {
        for (const [other, socket] of sockets.entries()) if (other !== index) void handedOut[other]?.then(() => socket?.send(message));
      });
      // A reader is sent no state vector: the server asks only a writer for what it holds.
      const given = person.writable ? drawing : drawing.filter((message) => !(message[0] === 0 && message[1] === 0));
      handedOut[index] = Promise.resolve().then(() => { for (const message of given) ws.send(message); });
    });
    await context.unroute('**/api/v1/**');
    await context.route('**/api/v1/**', (route) => {
      const request = route.request();
      const at = new URL(request.url()).pathname;
      if (at.endsWith('/api/v1/accounts/me')) return route.fulfill({ json: person.account });
      if (at.endsWith(`/whiteboards/${BOARD_ID}`) && request.method() === 'PATCH') {
        const body = request.postDataJSON();
        stored.saves.push(body);
        if (body.background) stored.background = body.background;
        if (body.elements) stored.elements = body.elements;
        return route.fulfill({ json: boardOf(person.writable, stored.elements, stored.background) });
      }
      if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: boardOf(person.writable, stored.elements, stored.background) });
      if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
      if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [boardOf(person.writable, stored.elements, stored.background)] } });
      if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
      if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: modulesAt([...(MANIFEST.modules_on ?? []), 'WHITEBOARD']) });
      return stub(route);
    });
    await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
    await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
    if (person.writable) await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
    opened.push({ page, context, failures });
  }
  opened.stored = stored;
  return opened;
}
const close = (opened) => Promise.all(opened.map(({ context }) => context.close()));

/** The pattern the board draws behind its objects, or none. */
const pattern = (page) => page.getByRole('application').locator('[data-board-background]').evaluateAll((all) => all.map((each) => each.getAttribute('data-board-background')));
const waitForPattern = (page, name) => page.getByRole('application').locator(`[data-board-background=${name}]`).waitFor({ timeout: 10_000 });
/** The board menu's row *Background …* opens the panel with the colour and the pattern (D-69). */
async function backgroundPanel(page) {
  const menu = await boardMenu(page);
  await menu.getByRole('menuitem', { name: /^Background …/u }).click();
  const panel = page.getByRole('dialog', { name: 'Background' });
  await panel.waitFor({ timeout: 5_000 });
  return panel;
}
async function boardMenu(page) {
  await page.locator('[data-board-menu]').click();
  const menu = page.getByRole('menu', { name: 'More on this whiteboard' });
  await menu.waitFor({ timeout: 5_000 });
  return menu;
}

test('chromium: a writer sets Lines in the board menu, the save names it, and the reader\'s open board draws lines without a reload; the reader is offered neither item, and a reload keeps the lines (UC-CNV-01 check 32)', async (t) => {
  const browser = await sharedChromium(t);
  const opened = await people(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: false }]);
  t.after(() => close(opened));
  const [writer, reader] = opened.map(({ page }) => page);
  assert.deepEqual(await pattern(writer), ['DOTS'], 'a board nobody set draws dots');
  assert.deepEqual(await pattern(reader), ['DOTS']);

  const menu = await boardMenu(writer);
  assert.equal(await menu.getByRole('menuitemradio').count(), 0, 'the pattern\'s radio rows are still in the menu');
  assert.match(await menu.getByRole('menuitem', { name: /^Background …/u }).textContent(), /Default · Dots/u, 'the row does not say the colour and the pattern');
  const snap = menu.getByRole('menuitemcheckbox', { name: /Snap to the grid/u });
  assert.equal(await snap.getAttribute('aria-checked'), 'false');
  assert.equal(await menu.getByText('Show the grid').count(), 0, 'Show the grid is still offered');
  await writer.keyboard.press('Escape');
  const panel = await backgroundPanel(writer);
  const patterns = panel.getByRole('radiogroup', { name: 'Pattern' }).getByRole('radio');
  assert.deepEqual(await patterns.allTextContents().then((all) => all.map((each) => each.trim())), ['Dots', 'Lines', 'None']);
  assert.equal(await panel.getByRole('radio', { name: 'Dots' }).getAttribute('aria-checked'), 'true');
  const saved = writer.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(`/whiteboards/${BOARD_ID}`) && request.postDataJSON()?.background === 'LINES', { timeout: 15_000 });
  await panel.getByRole('radio', { name: 'Lines' }).click();
  await waitForPattern(writer, 'LINES');
  const body = (await saved).postDataJSON();
  assert.equal(body.elements.length, ELEMENTS.length, 'the background is saved with the objects');

  // The reader's open board takes it from the live document, without a reload.
  await waitForPattern(reader, 'LINES');
  assert.deepEqual(await pattern(reader), ['LINES']);
  const readerMenu = await boardMenu(reader);
  assert.equal(await readerMenu.getByRole('menuitem', { name: /^Background …/u }).count(), 0, 'a reader is offered a background');
  assert.equal(await readerMenu.getByRole('menuitemcheckbox').count(), 0, 'a reader is offered snap');
  assert.equal(await readerMenu.getByText('Background', { exact: true }).count(), 0);
  await reader.keyboard.press('Escape');

  // Read again, the board draws what was saved.
  await reader.reload();
  await reader.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await waitForPattern(reader, 'LINES');
  for (const { failures } of opened) assert.deepEqual(failures, []);
});

test('chromium: None leaves the board bare for everyone, and a change of background is no undo step (UC-CNV-01 check 32)', async (t) => {
  const browser = await sharedChromium(t);
  const opened = await people(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: true }]);
  t.after(() => close(opened));
  const [first, second] = opened.map(({ page }) => page);
  const panel = await backgroundPanel(first);
  await panel.getByRole('radio', { name: 'None' }).click();
  await first.getByRole('application').locator('[data-board-background]').waitFor({ state: 'detached', timeout: 10_000 });
  await second.getByRole('application').locator('[data-board-background]').waitFor({ state: 'detached', timeout: 10_000 });
  assert.equal(await first.locator('.island.bottom-left').getByRole('button', { name: 'Undo' }).getAttribute('aria-disabled'), 'true', 'the background is an undo step');
  for (const { failures } of opened) assert.deepEqual(failures, []);
});

test('chromium: Ctrl with \' switches snap to the grid on and says so, a moved note lands on the 20-unit step, and snap stays on over a reload (UC-CNV-01 check 33)', async (t) => {
  const browser = await sharedChromium(t);
  const opened = await people(browser, [{ account: ACCOUNT, writable: true }]);
  t.after(() => close(opened));
  const [{ page, failures }] = opened;
  const canvas = page.getByRole('application');
  await canvas.focus();
  const said = page.locator('.announcement[role="status"]');
  await page.keyboard.press('Control+\'');
  await said.filter({ hasText: 'Snap to the grid on.' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(await pattern(page), ['DOTS'], 'snap changed the pattern');
  let menu = await boardMenu(page);
  assert.equal(await menu.getByRole('menuitemcheckbox', { name: /Snap to the grid/u }).getAttribute('aria-checked'), 'true');
  await page.keyboard.press('Escape');

  const note = await canvas.locator('g.object[data-id=s1]').boundingBox();
  const moved = page.waitForRequest((request) => request.method() === 'PATCH' && request.postDataJSON()?.elements?.some((e) => e.id === 's1' && e.x !== 30), { timeout: 15_000 });
  await page.mouse.move(note.x + note.width / 2, note.y + note.height / 2);
  await page.mouse.down();
  await page.mouse.move(note.x + note.width / 2 + 23, note.y + note.height / 2 + 41, { steps: 6 });
  await page.mouse.up();
  const s1 = (await moved).postDataJSON().elements.find((e) => e.id === 's1');
  assert.ok(s1.x % 20 === 0 && s1.y % 20 === 0, `the note landed at ${s1.x}, ${s1.y}, off the 20-unit step`);

  await page.reload();
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  menu = await boardMenu(page);
  assert.equal(await menu.getByRole('menuitemcheckbox', { name: /Snap to the grid/u }).getAttribute('aria-checked'), 'true', 'snap was forgotten at the reload');
  await menu.getByRole('menuitemcheckbox', { name: /Snap to the grid/u }).click();
  assert.equal(await page.evaluate(() => localStorage.getItem('hubtask.board.snap')), 'false');
  assert.deepEqual(failures, []);
});

test('chromium: while presenting no pattern is drawn, and it comes back after (UC-CNV-01 check 32)', async (t) => {
  const browser = await sharedChromium(t);
  const opened = await people(browser, [{ account: ACCOUNT, writable: true }]);
  t.after(() => close(opened));
  const [{ page, failures }] = opened;
  await page.evaluate(() => { Element.prototype.requestFullscreen = undefined; });
  await page.locator('[data-board-present]').click();
  await page.locator('[data-board-presenting]').waitFor({ timeout: 5_000 });
  assert.deepEqual(await pattern(page), [], 'presenting draws the pattern');
  await page.keyboard.press('Escape');
  await page.locator('[data-board-presenting]').waitFor({ state: 'detached', timeout: 5_000 });
  await waitForPattern(page, 'DOTS');
  assert.deepEqual(failures, []);
});
