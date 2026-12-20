// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Pictures in either light (UC-CNV-08 check 9) and what is drawn in both appearances (UC-CNV-01
// check 35). One board holds dark line art and light line art, each a PNG on transparency, and a
// photo, a JPEG; their bytes are drawn in the walk's own page on a canvas and answered at their
// download addresses. In light only the light art stands on a plate, in the light plate's value; in
// dark only the dark art, in the dark value; the photo on none. A picture whose bytes the page's
// read is refused is drawn without a plate, and under forced colours the plate keeps its colour.
// After a refusal of the download budget the plates still come, one download a pause.
// The same board's ink, a blue pen's stroke and a note's words stand 4.5:1 or more against the
// board each person sees. Mouse; Chromium, 1440.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { values } from '@hubtask/design-system';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, plateArt, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0a1';
const DARK_ART = '01a0e2e0-0000-7000-8000-0000000a0001';
const LIGHT_ART = '01a0e2e0-0000-7000-8000-0000000a0002';
const PHOTO = '01a0e2e0-0000-7000-8000-0000000a0003';
const UNREAD = '01a0e2e0-0000-7000-8000-0000000a0004';

const ELEMENTS = [
  { id: 'dark', kind: 'IMAGE', x: 0, y: 0, width: 160, height: 160, media_id: DARK_ART },
  { id: 'light', kind: 'IMAGE', x: 200, y: 0, width: 160, height: 160, media_id: LIGHT_ART },
  { id: 'photo', kind: 'IMAGE', x: 400, y: 0, width: 160, height: 160, media_id: PHOTO },
  { id: 'unread', kind: 'IMAGE', x: 600, y: 0, width: 160, height: 160, media_id: UNREAD },
  { id: 'ink', kind: 'STROKE', x: 0, y: 220, width: 200, height: 40, pen: 'PEN', points: [0, 0, 100, 40, 200, 0] },
  { id: 'pen', kind: 'STROKE', x: 240, y: 220, width: 200, height: 40, pen: 'PEN', points: [0, 0, 100, 40, 200, 0], color_token: 'blue' },
  { id: 'note', kind: 'STICKY', x: 480, y: 200, width: 180, height: 140, text: 'Pairing worked', color_token: 'green' },
];
const boardOf = (elements) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(elements).length, file_count: elements.filter((e) => e.media_id).length,
  created_by: ACCOUNT.id, created_at: '2026-12-14T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-12-14T09:00:00Z', version: 1,
});

/**
 * The board open in one appearance, holding `elements` and the uploads of `more` besides the four;
 * `reads` counts the page's reads of each picture's bytes, `flight` how many downloads were on their
 * way at most and when each left. Each download is answered two frames late, so those on their way
 * together meet. `refuse(n)` refuses the `n`th download 429, as a spent budget does.
 */
async function open(browser, scheme, pictures, { elements = ELEMENTS, more = {}, refuse = () => false } = {}) {
  const { page, context, failures } = await signedIn(browser, 1440, 900);
  await page.emulateMedia({ colorScheme: scheme });
  const reads = new Map();
  const later = new Date(Date.now() + 10 * 60_000).toISOString();
  const files = {
    [DARK_ART]: { name: 'dark.png', type: 'image/png', bytes: pictures.dark },
    [LIGHT_ART]: { name: 'light.png', type: 'image/png', bytes: pictures.light },
    [PHOTO]: { name: 'photo.jpg', type: 'image/jpeg', bytes: pictures.photo },
    [UNREAD]: { name: 'unread.png', type: 'image/png', bytes: pictures.dark },
    ...more,
  };
  const flight = { now: 0, most: 0, left: [] };
  const recordOf = (id) => ({
    id, usage: 'ATTACHMENT', status: 'READY', file_name: files[id].name, content_type: files[id].type, size: files[id].bytes.length, ref_count: 1,
    created_by: ACCOUNT.id, created_at: '2026-12-14T09:00:00Z',
    download: { url: `${served.origin}/api/v1/media/${id}:content?token=down`, method: 'GET', expires_at: later },
  });
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === `/whiteboards/${BOARD_ID}` && request.method() === 'PATCH') return route.fulfill({ json: boardOf(elements) });
    if (path === `/whiteboards/${BOARD_ID}`) return route.fulfill({ json: boardOf(elements) });
    if (path === `/whiteboards/${BOARD_ID}/comments`) return route.fulfill({ json: { data: [] } });
    if (path === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(path)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    const record = /^\/media\/([^/:]+)$/.exec(path);
    if (record && files[record[1]]) return route.fulfill({ json: recordOf(record[1]) });
    const bytes = /^\/media\/([^/:]+):content$/.exec(path);
    if (bytes && files[bytes[1]]) {
      // The stage draws a picture as an image element; the plate's reading fetches the same address.
      const isRead = request.resourceType() !== 'image';
      if (isRead) reads.set(bytes[1], (reads.get(bytes[1]) ?? 0) + 1);
      flight.now += 1;
      flight.most = Math.max(flight.most, flight.now);
      const isRefused = refuse(flight.left.length + 1);
      flight.left.push({ at: Date.now(), isRefused });
      await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))).catch(() => {});
      flight.now -= 1;
      if (isRefused) {
        return route.fulfill({
          status: 429, headers: { 'Retry-After': '1' }, contentType: 'application/problem+json',
          body: JSON.stringify({ status: 429, code: 'rate_limited', detail_code: 'access.rate_limit_exceeded', params: { level: 'media' } }),
        });
      }
      if (isRead && bytes[1] === UNREAD) {
        return route.fulfill({ status: 404, contentType: 'application/problem+json', body: JSON.stringify({ type: 'about:blank', title: 'media.not_found', status: 404, code: 'media.not_found', params: {} }) });
      }
      return route.fulfill({ status: 200, contentType: files[bytes[1]].type, body: files[bytes[1]].bytes });
    }
    return stub(route);
  });
  // Asked before the board opens: the pictures are read as soon as they draw.
  const refused = page.waitForResponse((response) => response.url().includes(`/media/${UNREAD}:content`) && response.status() === 404, { timeout: 30_000 });
  refused.catch(() => {});
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.locator('g.object, image').first().waitFor({ timeout: 20_000 });
  return { page, context, failures, canvas, reads, refused, flight };
}

const IDS = { dark: DARK_ART, light: LIGHT_ART, photo: PHOTO, unread: UNREAD };
/** A picture's group on the board, found by the upload its image is drawn from. */
const pictureOf = (canvas, name) => canvas.locator('g.card').filter({ has: canvas.page().locator(`image[href*="${IDS[name]}"]`) });

/** The plates shown, by picture, each with its fill as the screen paints it. */
const shownPlates = (canvas) => canvas.locator('rect.plate').evaluateAll((all, ids) => Object.fromEntries(all
  .filter((plate) => getComputedStyle(plate).display !== 'none')
  .map((plate) => {
    const href = plate.parentElement?.querySelector('image')?.getAttribute('href') ?? '';
    return [Object.keys(ids).find((name) => href.includes(ids[name])), getComputedStyle(plate).fill];
  })), IDS);

/** `#rrggbb` as the browser writes a computed colour. */
const rgbOf = (hex) => `rgb(${[1, 3, 5].map((at) => parseInt(hex.slice(at, at + 2), 16)).join(', ')})`;

const channel = (v) => {
  const c = v / 255;
  return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
};
const luminance = (rgb) => {
  const [r, g, b] = rgb.match(/[\d.]+/gu).map(Number);
  return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b);
};
const ratio = (one, other) => {
  const [lighter, darker] = [luminance(one), luminance(other)].sort((x, y) => y - x);
  return (lighter + 0.05) / (darker + 0.05);
};

for (const [scheme, onPlate, offPlate] of [['light', 'light', 'dark'], ['dark', 'dark', 'light']]) {
  test(`chromium: in ${scheme}, only the ${onPlate} line art stands on a plate, in the ${scheme} plate's value; the photo and the ${offPlate} art on none; a picture whose read is refused on none (UC-CNV-08 check 9)`, async (t) => {
    const browser = await sharedChromium(t);
    const pictures = await plateArt(browser);
    const { page, context, failures, canvas, reads, refused } = await open(browser, scheme, pictures);
    t.after(() => context.close());
    await pictureOf(canvas, onPlate).locator(`rect.plate[data-in-${scheme}]`).waitFor({ state: 'attached', timeout: 20_000 });
    await refused;
    const fill = rgbOf(values[scheme].board.picturePlate);
    assert.deepEqual(await shownPlates(canvas), { [onPlate]: fill });
    const plate = pictureOf(canvas, onPlate).locator('rect.plate');
    const [box, picture] = await Promise.all([plate.boundingBox(), pictureOf(canvas, onPlate).locator('image').boundingBox()]);
    assert.deepEqual([box.x, box.y, box.width, box.height].map(Math.round), [picture.x, picture.y, picture.width, picture.height].map(Math.round), 'the plate is not the picture\'s box');
    assert.equal(await pictureOf(canvas, 'photo').locator('rect.plate').count(), 0, 'the photo stands on a plate');
    assert.equal(await pictureOf(canvas, 'unread').locator('rect.plate').count(), 0, 'a picture whose bytes could not be read stands on a plate');
    assert.equal(reads.get(PHOTO), undefined, 'a JPEG was read for its plate');
    assert.equal(reads.get(DARK_ART), 1, 'a picture was read more than once');

    // Under forced colours the plate keeps the token's colour: the picture is not forced either.
    await page.emulateMedia({ colorScheme: scheme, forcedColors: 'active' });
    assert.deepEqual(await shownPlates(canvas), { [onPlate]: fill }, 'forced colours changed the plate');
    assert.deepEqual(failures, []);
  });

  test(`chromium: in ${scheme}, ink, a blue pen's stroke and a note's words stand 4.5:1 or more against the board (UC-CNV-01 check 35)`, async (t) => {
    const browser = await sharedChromium(t);
    const pictures = await plateArt(browser);
    const { failures, context, canvas } = await open(browser, scheme, pictures);
    t.after(() => context.close());
    const board = await canvas.evaluate((svg) => getComputedStyle(svg.closest('.stage')).backgroundColor);
    assert.equal(board, rgbOf(values[scheme].bg.canvas), 'the board is not the canvas of this appearance');
    const ink = await canvas.locator('path.stroke').nth(0).evaluate((path) => getComputedStyle(path).stroke);
    const pen = await canvas.locator('path.stroke').nth(1).evaluate((path) => getComputedStyle(path).stroke);
    const words = await canvas.locator('g.object[data-id=note] text.words').first().evaluate((text) => getComputedStyle(text).fill);
    assert.equal(pen, rgbOf(values[scheme].label.blue.fg), 'the blue pen is not blue in this appearance');
    for (const [what, colour] of [['ink', ink], ['the blue pen', pen], ['the note\'s words', words]]) {
      const measured = ratio(colour, board);
      assert.ok(measured >= 4.5, `${what} (${colour}) stands ${measured.toFixed(2)}:1 against the board (${board})`);
    }
    assert.deepEqual(failures, []);
  });
}

test('chromium: a board of many see-through pictures reads each once more for its plate, after they drew, and never more than four downloads at once (UC-CNV-08 check 9)', async (t) => {
  const browser = await sharedChromium(t);
  const pictures = await plateArt(browser);
  const ids = Array.from({ length: 12 }, (_, i) => `01a0e2e0-0000-7000-8000-0000000a01${String(i).padStart(2, '0')}`);
  const more = Object.fromEntries(ids.map((id, i) => [id, { name: `art${i}.png`, type: 'image/png', bytes: pictures.dark }]));
  const elements = ids.map((id, i) => ({ id: `art${i}`, kind: 'IMAGE', x: (i % 6) * 180, y: Math.floor(i / 6) * 180, width: 160, height: 160, media_id: id }));
  const { context, failures, canvas, reads, flight } = await open(browser, 'dark', pictures, { elements, more });
  t.after(() => context.close());
  await canvas.page().waitForFunction((n) => document.querySelectorAll('svg[role=application] rect.plate[data-in-dark]').length === n, ids.length, { timeout: 30_000 });
  assert.ok(flight.most <= 4, `${flight.most} downloads were on their way at once; four at most`);
  assert.deepEqual(ids.map((id) => reads.get(id)), ids.map(() => 1), 'a picture was read for its plate other than once');
  assert.deepEqual(failures, []);
});

test('chromium: after the download budget refused for the moment, every see-through picture still gets its plate, one download a pause and never more than four at once (UC-CNV-08 check 9)', async (t) => {
  const browser = await sharedChromium(t);
  const pictures = await plateArt(browser);
  const ids = Array.from({ length: 6 }, (_, i) => `01a0e2e0-0000-7000-8000-0000000a02${String(i).padStart(2, '0')}`);
  const more = Object.fromEntries(ids.map((id, i) => [id, { name: `art${i}.png`, type: 'image/png', bytes: pictures.dark }]));
  const elements = ids.map((id, i) => ({ id: `art${i}`, kind: 'IMAGE', x: (i % 3) * 180, y: Math.floor(i / 3) * 180, width: 160, height: 160, media_id: id }));
  // The budget holds four; the next download is refused, and so is every one for a second after it.
  let firstRefusal;
  const refuse = (n) => {
    if (n <= 4) return false;
    firstRefusal ??= Date.now();
    return Date.now() < firstRefusal + 1000;
  };
  const { context, failures, canvas, flight } = await open(browser, 'dark', pictures, { elements, more, refuse });
  t.after(() => context.close());
  await canvas.page().waitForFunction((n) => document.querySelectorAll('svg[role=application] rect.plate[data-in-dark]').length === n, ids.length, { timeout: 60_000 });
  assert.ok(flight.left.some((each) => each.isRefused), 'the walk models no refusal');
  assert.ok(flight.most <= 4, `${flight.most} downloads were on their way at once; four at most`);
  const last = flight.left.findLastIndex((each) => each.isRefused);
  const after = flight.left.slice(last).map((each) => each.at);
  const gaps = after.slice(1).map((at, i) => at - after[i]);
  assert.ok(gaps.every((gap) => gap >= 800), `after the refusal downloads left ${gaps.join(', ')} ms apart; one a pause of a second`);
  assert.deepEqual(failures, []);
});
