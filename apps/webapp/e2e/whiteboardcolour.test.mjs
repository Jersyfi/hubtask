// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The board's colour (UC-CNV-01 check 36): a writer chooses Amber in the board menu's panel
// *Background …* by the keyboard and the save names it; the other person's open board, in dark,
// turns Amber's dark tone without a reload; Esc returns the focus to the menu's button; the pattern
// is chosen in the same panel; a reload keeps both; a reader sees the colour and has no row;
// presenting keeps the colour; under forced colours the stage has none; at 390 the panel is a
// sheet; offline the choice shows and is saved when the connection is back.
//
// Each person is a browser context of their own, joined by a relay that plays the realtime socket
// as whiteboardbackground does. Chromium only.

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

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0f9';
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
  const stored = { background: 'DOTS', background_color: 'DEFAULT', elements: ELEMENTS, saves: [] };
  const drawing = drawingOf(ELEMENTS);
  const sockets = [];
  const handedOut = [];
  const opened = [];
  for (const [index, person] of persons.entries()) {
    const { page, context, failures } = await signedIn(browser, person.width ?? 1440, person.height ?? 900, person.width && person.width < 768 ? { hasTouch: true, isMobile: true } : {});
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
        if (body.background_color) stored.background_color = body.background_color;
        if (body.elements) stored.elements = body.elements;
        return route.fulfill({ json: boardOf(person.writable, stored.elements, stored.background, stored.background_color) });
      }
      if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: boardOf(person.writable, stored.elements, stored.background, stored.background_color) });
      if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
      if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [boardOf(person.writable, stored.elements, stored.background, stored.background_color)] } });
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


// The design system's values of the colour: amber.100 in light, amber.1000 in dark (D-63).
const AMBER_LIGHT = 'rgb(255, 241, 204)';
const AMBER_DARK = 'rgb(25, 20, 10)';
/** The stage's own background, behind the board. */
const stageColour = (page) => page.getByRole('application').evaluate((svg) => getComputedStyle(svg.parentElement.closest('[data-board-colour]')).backgroundColor);
const waitForStage = (page, colour) => page.waitForFunction((want) => {
  const svg = document.querySelector('svg[role=application]');
  const stage = svg?.parentElement?.closest('[data-board-colour]');
  return stage && getComputedStyle(stage).backgroundColor === want;
}, colour, { timeout: 10_000 });
const saveOf = (page, key, value) => page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(`/whiteboards/${BOARD_ID}`) && request.postDataJSON()?.[key] === value, { timeout: 15_000 });

test('chromium: a writer chooses Amber by the keyboard, the save names it and the board turns amber; the other person, in dark, sees Amber\'s dark tone without a reload; Esc returns to the menu\'s button; Lines in the same panel; a reload keeps both (UC-CNV-01 check 36)', async (t) => {
  const browser = await sharedChromium(t);
  const opened = await people(browser, [{ account: ACCOUNT, writable: true }, { account: OTHER, writable: false, scheme: 'dark' }]);
  t.after(() => close(opened));
  const [writer, reader] = opened.map(({ page }) => page);
  assert.equal(await stageColour(writer), 'rgb(233, 236, 244)', 'a board nobody set is not the canvas');

  const panel = await backgroundPanel(writer);
  const swatches = panel.getByRole('radiogroup', { name: 'Colour' }).getByRole('radio');
  assert.deepEqual(await swatches.evaluateAll((all) => all.map((each) => each.getAttribute('aria-label'))), ['Default', 'Amber', 'Blue', 'Green', 'Violet']);
  await writer.waitForFunction(() => document.activeElement?.getAttribute('aria-label') === 'Default', null, { timeout: 5_000 });
  const saved = saveOf(writer, 'background_color', 'AMBER');
  await writer.keyboard.press('ArrowRight');
  assert.equal((await saved).postDataJSON().background_color, 'AMBER');
  await waitForStage(writer, AMBER_LIGHT);
  assert.equal(await panel.getByRole('radio', { name: 'Amber' }).getAttribute('aria-checked'), 'true');
  await waitForStage(reader, AMBER_DARK);

  const lines = saveOf(writer, 'background', 'LINES');
  await panel.getByRole('radio', { name: 'Lines' }).click();
  await lines;
  await waitForPattern(writer, 'LINES');
  await writer.keyboard.press('Escape');
  await panel.waitFor({ state: 'detached', timeout: 5_000 });
  await writer.waitForFunction(() => document.activeElement?.hasAttribute('data-board-menu'), null, { timeout: 5_000 });
  const menu = await boardMenu(writer);
  assert.match(await menu.getByRole('menuitem', { name: /^Background …/u }).textContent(), /Amber · Lines/u);
  await writer.keyboard.press('Escape');

  const readerMenu = await boardMenu(reader);
  assert.equal(await readerMenu.getByRole('menuitem', { name: /^Background …/u }).count(), 0, 'a reader is offered the colour');
  await reader.keyboard.press('Escape');

  await reader.reload();
  await reader.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await waitForStage(reader, AMBER_DARK);
  await waitForPattern(reader, 'LINES');
  for (const { failures } of opened) assert.deepEqual(failures, []);
});

test('chromium: presenting keeps the colour, and under forced colours the stage has none (UC-CNV-01 check 36)', async (t) => {
  const browser = await sharedChromium(t);
  const opened = await people(browser, [{ account: ACCOUNT, writable: true }]);
  t.after(() => close(opened));
  const [{ page, failures }] = opened;
  const panel = await backgroundPanel(page);
  await panel.getByRole('radio', { name: 'Amber' }).click();
  await waitForStage(page, AMBER_LIGHT);
  await page.keyboard.press('Escape');
  await page.evaluate(() => { Element.prototype.requestFullscreen = undefined; });
  await page.locator('[data-board-present]').click();
  await page.locator('[data-board-presenting]').waitFor({ timeout: 5_000 });
  assert.equal(await stageColour(page), AMBER_LIGHT, 'presenting dropped the colour');
  await page.keyboard.press('Escape');
  await page.locator('[data-board-presenting]').waitFor({ state: 'detached', timeout: 5_000 });
  await page.emulateMedia({ forcedColors: 'active' });
  assert.notEqual(await stageColour(page), AMBER_LIGHT, 'forced colours kept the board\'s colour');
  await page.emulateMedia({ forcedColors: 'none' });
  await waitForStage(page, AMBER_LIGHT);
  assert.deepEqual(failures, []);
});

test('chromium: offline the choice shows at once and is saved when the connection is back (UC-CNV-01 check 36)', async (t) => {
  const browser = await sharedChromium(t);
  const opened = await people(browser, [{ account: ACCOUNT, writable: true }]);
  t.after(() => close(opened));
  const [{ page, context, failures }] = opened;
  const panel = await backgroundPanel(page);
  await context.setOffline(true);
  await panel.getByRole('radio', { name: 'Green' }).click();
  await waitForStage(page, 'rgb(217, 247, 234)');
  const saved = saveOf(page, 'background_color', 'GREEN');
  await context.setOffline(false);
  const request = await saved;
  assert.equal(request.postDataJSON().background_color, 'GREEN');
  await request.response();
  assert.equal(opened.stored.background_color, 'GREEN', 'the server was not told');
  assert.deepEqual(failures.filter((each) => !/offline|network|Failed to fetch|ERR_INTERNET_DISCONNECTED/iu.test(String(each))), []);
});

test('chromium: at 390 the panel is a sheet titled Background with the colour and the pattern (UC-CNV-01 check 36)', async (t) => {
  const browser = await sharedChromium(t);
  const opened = await people(browser, [{ account: ACCOUNT, writable: true, width: 390, height: 844 }]);
  t.after(() => close(opened));
  const [{ page, failures }] = opened;
  await page.locator('[data-opener="board-menu"]').click();
  const sheet = page.getByRole('menu', { name: 'More on this whiteboard' });
  await sheet.waitFor({ timeout: 5_000 });
  await sheet.getByRole('menuitem', { name: /^Background …/u }).click();
  const panel = page.getByRole('dialog', { name: 'Background' });
  await panel.waitFor({ timeout: 5_000 });
  await panel.getByRole('radio', { name: 'Violet' }).click();
  await waitForStage(page, 'rgb(241, 232, 255)');
  assert.equal(await panel.getByRole('radiogroup', { name: 'Pattern' }).count(), 1);
  const box = await panel.boundingBox();
  assert.ok(box && box.width >= 380, `the panel is ${box?.width} wide, not a sheet`);
  assert.deepEqual(failures, []);
});
