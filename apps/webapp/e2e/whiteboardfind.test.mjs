// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Find on the board (specification-client.md §12.4, scene find): UC-CNV-01 check 23 and the find
// key of check 11. Ctrl+F on the board and the view island's button open the field at the top
// centre, below the top islands; the words of notes, a frame's name, a connector's label, a
// caption and a table's cells are found, a comment's are not; the count is shown and announced;
// Enter and Shift+Enter step round, the board moving each hit into the room the islands and the
// field leave and ringing it; Escape closes and gives the focus back to the board. A reader finds
// too, and a phone opens it from the board's menu. Chromium.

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

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000f1d0';
// In reading order the hits for "review" are the frame, the connector's label, the first note,
// the picture's caption, the second note and the table's third row (find.ts, list.ts).
const ELEMENTS = [
  { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 900, height: 500, text: 'Review' },
  { id: 's1', kind: 'STICKY', x: 40, y: 60, width: 180, height: 150, text: 'Review-Demo lief', color_token: 'lime' },
  { id: 's2', kind: 'STICKY', x: 300, y: 60, width: 180, height: 150, text: 'Pairing worked', color_token: 'green' },
  { id: 's3', kind: 'STICKY', x: 40, y: 280, width: 180, height: 150, text: 'Review-Termin kollidierte', color_token: 'orange' },
  { id: 'c1', kind: 'CONNECTOR', from: 's2', to: 's3', route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0, text: 'review later' },
  { id: 'p1', kind: 'IMAGE', x: 1000, y: 0, width: 200, height: 150, media_id: '01a0e2e0-0000-7000-8000-0000000f1d01', text: 'Review wall, photographed' },
  {
    id: 'tb', kind: 'TABLE', x: 0, y: 700, width: 600, height: 120, rows: 3, cols: 3, col_widths: [300, 150, 150],
    cells: [['Was', 'Wer', 'Bis'], ['UI-Tests in Quarantäne', 'Sven', '4. Dez.'], ['Review eine Stunde früher', 'Jana', '2. Dez.']],
  },
];
const board = { id: BOARD_ID, hub_id: HUB.id, title: 'Retro Sprint 24', element_count: ELEMENTS.length, elements: ELEMENTS, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(ELEMENTS).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-12-01T09:00:00Z', updated_by: OTHER.id, updated_at: '2026-12-01T09:00:00Z', version: 1 };
// A comment pinned to the first note, whose words find never reads.
const COMMENT = {
  id: '01a0e2e0-0000-7000-8000-00000000f1dc', whiteboard_id: BOARD_ID, parent_id: null, author_id: ACCOUNT.id, body: 'The review ran long, rehearse it', element_id: 's2', x: 0, y: 0,
  resolved: false, resolved_at: null, resolved_by: null, created_at: '2026-12-05T10:05:00Z', edited_at: null, deleted: false, version: 1,
};

/** The board opened and live, as a person sees it. */
async function open(browser, { writable = true, width = 1440, height = 900, isMobile = false } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height, isMobile ? { isMobile: true } : {});
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {});
    ws.send(Buffer.from([0, 1, 2, 0, 0]));
    ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && route.request().method() === 'PATCH') {
      return route.fulfill({ json: { ...board, writable, elements: route.request().postDataJSON().elements ?? ELEMENTS } });
    }
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: { ...board, writable } });
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [{ ...board, writable }] } });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [COMMENT] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await page.waitForFunction((word) => document.querySelector('[data-board-status]')?.textContent.includes(word), writable ? 'Saved' : 'Read only', { timeout: 10_000 });
  return { page, context, failures };
}

const field = (page) => page.getByRole('searchbox', { name: 'Find on the board' });
const bar = (page) => page.getByRole('group', { name: 'Find on the board' });
const announced = (page, words) => page.locator('#announcer, [aria-live]').filter({ hasText: words }).first().waitFor({ state: 'attached', timeout: 5_000 });

/** Where the ring of the hit shown stands, and the room it must stand in: the stage below the find field. */
async function ringInRoom(page) {
  return page.evaluate(() => {
    const ring = document.querySelector('[data-board-found-at]')?.getBoundingClientRect();
    const stage = document.querySelector('svg[role=application]')?.getBoundingClientRect();
    const find = document.querySelector('[data-board-find]')?.getBoundingClientRect();
    const dock = document.querySelector('[role=toolbar][aria-label="Drawing tools"]')?.getBoundingClientRect();
    if (!ring || !stage || !find) return { ring: false };
    return {
      ring: true, height: ring.height,
      inside: ring.top >= find.bottom && ring.left >= stage.left && ring.right <= stage.right && ring.bottom <= (dock ? dock.top : stage.bottom),
    };
  });
}

test('chromium: Ctrl+F opens the field at the top centre below the islands, finds as typed, counts, steps round and fits each hit (UC-CNV-01/23)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  await page.getByRole('application').focus();
  await page.keyboard.press('Control+f');
  await field(page).waitFor();
  assert.equal(await field(page).evaluate((el) => el === document.activeElement), true, 'the field does not take the focus');

  // At the top centre of the board, below the band of the top islands (scene find).
  const place = await page.evaluate(() => {
    const find = document.querySelector('[data-board-find]').getBoundingClientRect();
    const stage = document.querySelector('svg[role=application]').getBoundingClientRect();
    const title = document.querySelector('[data-board-island=title]').getBoundingClientRect();
    return { centre: find.left + find.width / 2, stageCentre: stage.left + stage.width / 2, top: find.top, islandsEnd: title.bottom };
  });
  assert.ok(Math.abs(place.centre - place.stageCentre) <= 2, `the field is not centred: ${JSON.stringify(place)}`);
  assert.ok(place.top >= place.islandsEnd, `the field stands in the islands' band: ${JSON.stringify(place)}`);

  await field(page).fill('review');
  await bar(page).getByText('1 of 6', { exact: true }).waitFor();
  await announced(page, '1 of 6');
  assert.equal((await ringInRoom(page)).inside, true, 'the first hit is not shown in the room');
  assert.equal(await page.locator('[data-board-found]').count(), 6, 'each object with a hit is marked once');

  // Enter steps to the next hit and the board moves it into the room; the sixth is the table's cell.
  for (const at of [2, 3, 4, 5, 6]) {
    await page.keyboard.press('Enter');
    await bar(page).getByText(`${at} of 6`, { exact: true }).waitFor();
    const ring = await ringInRoom(page);
    assert.equal(ring.inside, true, `hit ${at} is not in the room`);
  }
  const cell = await page.evaluate(() => {
    const ring = document.querySelector('[data-board-found-at]').getBoundingClientRect();
    const table = [...document.querySelectorAll('svg[role=application] g.object')].find((g) => g.textContent.includes('Quarantäne')).getBoundingClientRect();
    return { ring: ring.height, table: table.height };
  });
  assert.ok(cell.ring < cell.table / 2, `the table's hit rings the whole table, not its cell: ${JSON.stringify(cell)}`);
  // Round the end and back.
  await page.keyboard.press('Enter');
  await bar(page).getByText('1 of 6', { exact: true }).waitFor();
  await page.keyboard.press('Shift+Enter');
  await bar(page).getByText('6 of 6', { exact: true }).waitFor();
  await bar(page).getByRole('button', { name: 'Previous hit' }).click();
  await bar(page).getByText('5 of 6', { exact: true }).waitFor();
  await bar(page).getByRole('button', { name: 'Next hit' }).click();
  await bar(page).getByText('6 of 6', { exact: true }).waitFor();

  // Every word typed, case and accents folded; a comment's words are not the board's.
  await field(page).fill('FRUHER review');
  await bar(page).getByText('1 of 1', { exact: true }).waitFor();
  await field(page).fill('rehearse');
  await bar(page).getByText('No hits', { exact: true }).first().waitFor();
  await announced(page, 'No hits');
  assert.equal(await page.locator('[data-board-found-at]').count(), 0);

  // Escape closes, the marks go, and the focus is the board's again.
  await field(page).press('Escape');
  await field(page).waitFor({ state: 'detached' });
  assert.equal(await page.locator('[data-board-found]').count(), 0);
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('role')), 'application');
  assert.deepEqual(failures, []);
});

test('chromium: the view island\'s button opens find and shows it pressed; a reader finds too; Help lists the keys', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { writable: false });
  t.after(() => context.close());
  const button = page.getByRole('group', { name: 'The view' }).getByRole('button', { name: 'Find on the board' });
  await button.click();
  await field(page).waitFor();
  assert.equal(await button.getAttribute('aria-pressed'), 'true');
  await field(page).fill('termin');
  await bar(page).getByText('1 of 1', { exact: true }).waitFor();
  assert.equal((await ringInRoom(page)).inside, true);
  // The button closes it again.
  await button.click();
  await field(page).waitFor({ state: 'detached' });
  assert.equal(await button.getAttribute('aria-pressed'), 'false');

  await page.getByRole('application').focus();
  await page.keyboard.press('Shift+?');
  const help = page.getByRole('dialog', { name: /Help and shortcuts/u });
  await help.getByText('Find on the board', { exact: true }).waitFor();
  await help.getByText('In the find field', { exact: true }).waitFor();
  for (const what of ['Next hit', 'Previous hit']) await help.getByText(what, { exact: true }).waitFor();
  assert.deepEqual(failures, []);
});

test('chromium: on a phone the board\'s menu opens find at the top of the board', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { width: 390, height: 844, isMobile: true });
  t.after(() => context.close());
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Find on the board' }).click();
  await field(page).waitFor();
  await field(page).fill('jana');
  await bar(page).getByText('1 of 1', { exact: true }).waitFor();
  const fits = await page.evaluate(() => {
    const find = document.querySelector('[data-board-find]').getBoundingClientRect();
    return find.left >= 0 && find.right <= window.innerWidth;
  });
  assert.equal(fits, true, 'the field runs past the phone\'s width');
  assert.equal((await ringInRoom(page)).inside, true);
  assert.deepEqual(failures, []);
});
