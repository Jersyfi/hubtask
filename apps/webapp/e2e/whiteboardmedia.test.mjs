// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Pictures, files and a PDF's pages on a board (specification-client.md §8.1-§8.4, §15.2):
// UC-CNV-08 checks 5, 6 and 7. Files dropped (a DataTransfer built in the page), pasted and chosen
// several at once land in a grid at the drop point, a picture in its own proportion and a HEIC as
// a file card, as one step; a placeholder with its share and Cancel, a failed upload with its reason,
// Try again and Remove; a PDF as its card or as its pages, each page a picture in a frame of its own
// in a row, and a longer one saying how many pages it has; a picture's corner keeping its proportion;
// plain text pasted as one note per line, and past the board's room said; the emoji from Insert at
// size 48; a second page seeing a dropped picture only once the board holds its file; a reader
// dropping nothing; a board of pictures, pages and cards left alone writing nothing; a board of
// forty pictures read a few at a time with their addresses from the board's list, one page read, no
// record read per picture, the list and a picture refused 429 asked again; a picture the scanner
// holds read again after a pause that grows and drawn once it is ready; pictures refused by the
// address's budget for longer than a minute all drawn in the end, four at a time. Mouse and
// keyboard; Chromium.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { join, dirname } from 'node:path';

import { Board, Doc } from '@hubtask/whiteboard';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { pdfOf } from './pdf.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000d0e1';
/** A picture of one pixel: what a picture's download answers where the walk received no bytes. */
const PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==', 'base64');
const NOTE = { id: 'n1', kind: 'STICKY', x: -600, y: -400, width: 160, height: 120, text: 'Loose', color_token: 'amber' };
const boardOf = (elements, writable = true) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Media', background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable, trashed_at: null,
  scene_bytes: JSON.stringify(elements).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-12-02T09:00:00Z',
  updated_by: OTHER.id, updated_at: '2026-12-02T09:00:00Z', version: 1, scene_version: 2,
});

/**
 * The media of this walk's workspace: staging, the bytes, the confirmation that judges the type,
 * the record and its download, the board's list of its files with their downloads, a page of
 * `size` at a time, and the board's placing. `hold` keeps a file's bytes until the walk
 * lets them go; `refuse` answers a file's confirmation as the server does for a type it does not
 * see in the bytes, once; `refusePlacing` answers the nth placing from now with a problem. A placing
 * counts once per upload, as the server keeps it (`placedCount`, the board's `file_count`).
 */
function mediaStore({ pictureWhenUnseen = false } = {}) {
  const objects = new Map();
  const sent = [];
  const held = new Map();
  const refused = new Set();
  const cut = new Set();
  const placing = { gate: undefined };
  const placingRefusals = new Map();
  let placings = 0;
  let next = 0;
  const later = new Date(Date.now() + 10 * 60_000).toISOString();
  const recordOf = (id) => {
    const o = objects.get(id);
    return { id, usage: 'ATTACHMENT', status: o.status ?? (o.ready ? 'READY' : 'PENDING'), file_name: o.name, content_type: o.type, size: o.size, ref_count: o.placed ? 1 : 0, created_by: ACCOUNT.id, created_at: '2026-12-02T09:00:00Z' };
  };
  return {
    sent, objects, placing,
    hold(name) { let release; const gate = new Promise((resolve) => (release = resolve)); held.set(name, gate); return release; },
    refuse(name) { refused.add(name); },
    refusePlacing(nth, problem) { placingRefusals.set(placings + nth, problem); },
    placedCount() { return [...objects.values()].filter((o) => o.placed).length; },
    /** The connection drops whenever a file's bytes go, until the answer heals it. */
    cut(name) { cut.add(name); return () => cut.delete(name); },
    async answer(route, path, method) {
      const request = route.request();
      if (path === '/media' && method === 'POST') {
        const body = request.postDataJSON();
        next += 1;
        const id = `01a0e2e0-0000-7000-8000-${String(next).padStart(12, '0')}`;
        objects.set(id, { name: body.file_name, type: body.content_type ?? 'application/octet-stream', size: body.size, bytes: Buffer.alloc(0) });
        sent.push(['stage', body.file_name]);
        return route.fulfill({ status: 201, json: { ...recordOf(id), upload: { url: `${served.origin}/api/v1/media/${id}:content?token=up`, method: 'PUT', expires_at: later } } });
      }
      const bytes = /^\/media\/([^/:]+):content$/.exec(path);
      if (bytes && method === 'PUT') {
        const o = objects.get(bytes[1]);
        const gate = held.get(o.name);
        if (gate) await gate;
        if (cut.has(o.name)) { sent.push(['cut', o.name]); return route.abort('internetdisconnected'); }
        o.bytes = request.postDataBuffer() ?? Buffer.alloc(0);
        sent.push(['bytes', o.name]);
        return route.fulfill({ status: 204 });
      }
      if (bytes) {
        const o = objects.get(bytes[1]);
        // The bytes of an upload the browser sent as a file stream do not reach the walk; a walk that
        // looks at the drawn picture asks for a picture all the same (`pictureWhenUnseen`).
        const body = o?.bytes?.length ? o.bytes : pictureWhenUnseen && o?.type?.startsWith('image/') ? PNG : Buffer.alloc(0);
        return route.fulfill({ status: 200, contentType: o?.type ?? 'application/octet-stream', body });
      }
      const confirm = /^\/media\/([^/:]+):confirm$/.exec(path);
      if (confirm) {
        const o = objects.get(confirm[1]);
        if (refused.delete(o.name)) {
          sent.push(['refused', o.name]);
          return route.fulfill({ status: 422, contentType: 'application/problem+json', body: JSON.stringify({ status: 422, code: 'media.type_mismatch', params: { claimed: o.type } }) });
        }
        o.ready = true;
        sent.push(['confirm', o.name]);
        return route.fulfill({ json: recordOf(confirm[1]) });
      }
      const one = /^\/media\/([^/:]+)$/.exec(path);
      if (one && objects.has(one[1])) {
        return route.fulfill({ json: { ...recordOf(one[1]), download: { url: `${served.origin}/api/v1/media/${one[1]}:content?token=down`, method: 'GET', expires_at: later } } });
      }
      const place = new RegExp(`/whiteboards/${BOARD_ID}/media$`).exec(path);
      if (place && method === 'GET') {
        const url = new URL(request.url());
        const size = Number(url.searchParams.get('size') ?? 50);
        const from = Number(url.searchParams.get('cursor') ?? 0);
        const placed = [...objects.keys()].filter((id) => objects.get(id).placed).sort();
        const data = placed.slice(from, from + size).map((id) => {
          const record = recordOf(id);
          return record.status === 'READY' ? { ...record, download: { url: `${served.origin}/api/v1/media/${id}:content?token=down`, method: 'GET', expires_at: later } } : record;
        });
        const more = from + size < placed.length;
        return route.fulfill({ json: { data, page: { next_cursor: more ? String(from + size) : null, has_more: more } } });
      }
      if (place && method === 'POST') {
        const { media_id: id } = request.postDataJSON();
        if (placing.gate) await placing.gate;
        const o = objects.get(id);
        placings += 1;
        const problem = placingRefusals.get(placings);
        if (problem) {
          sent.push(['place refused', o?.name]);
          return route.fulfill({ status: problem.status, contentType: 'application/problem+json', body: JSON.stringify(problem) });
        }
        if (o) o.placed = true;
        sent.push(['place', o?.name]);
        return route.fulfill({ json: { media_id: id } });
      }
      return false;
    },
  };
}

async function open(browser, { elements = [NOTE], writable = true, clock = false, live, media = mediaStore(), width = 1440, height = 900 } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height);
  if (clock) await page.clock.install();
  const saved = [];
  const reads = [];
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    if (live) { live.connect(ws); return; }
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const method = request.method();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === `/whiteboards/${BOARD_ID}` && method === 'PATCH') {
      const body = request.postDataJSON();
      saved.push(body);
      return route.fulfill({ json: boardOf(body.elements ?? elements) });
    }
    if (path === `/whiteboards/${BOARD_ID}`) { reads.push(path); return route.fulfill({ json: { ...boardOf(elements, writable), file_count: media.placedCount() } }); }
    if (path === `/whiteboards/${BOARD_ID}/comments`) return route.fulfill({ json: { data: [] } });
    if (path === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(path)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if ((await media.answer(route, path, method)) === false) return stub(route);
    return undefined;
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.waitFor({ timeout: 20_000 });
  await page.waitForFunction((word) => document.querySelector('[data-board-status]')?.textContent.includes(word), writable ? 'Saved' : 'Read only', { timeout: 10_000 });
  return { page, context, failures, saved, reads, canvas, media };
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

/** The board point at a window point. */
async function boardOfPoint(page, x, y) {
  return page.getByRole('application').evaluate((svg, [cx, cy]) => {
    const [vx, vy, vw] = svg.getAttribute('viewBox').split(/\s+/u).map(Number);
    const rect = svg.getBoundingClientRect();
    const zoom = rect.width / vw;
    return { x: vx + (cx - rect.x) / zoom, y: vy + (cy - rect.y) / zoom };
  }, [x, y]);
}

/**
 * Files built in the page - a picture drawn on a canvas at its size, a PDF's or any file's bytes -
 * dragged over the element at a window point and let go there, as the browser hands a drop to the
 * page. Answers the drop outline's words while the files were over the board, and whether the
 * board took the drop (so the browser does not open the file).
 */
function dropFiles(page, specs, at, { isDropped = true } = {}) {
  return page.evaluate(async ({ specs, at, isDropped }) => {
    const files = [];
    for (const s of specs) {
      if (s.b64) {
        const raw = atob(s.b64);
        files.push(new File([Uint8Array.from(raw, (c) => c.charCodeAt(0))], s.name, { type: s.type }));
      } else if (s.width) {
        const canvas = document.createElement('canvas');
        canvas.width = s.width;
        canvas.height = s.height;
        canvas.getContext('2d').fillRect(0, 0, s.width, s.height);
        files.push(new File([await new Promise((done) => canvas.toBlob(done, s.type))], s.name, { type: s.type }));
      } else files.push(new File([new Uint8Array(s.size ?? 64)], s.name, { type: s.type }));
    }
    const transfer = new DataTransfer();
    for (const file of files) transfer.items.add(file);
    const target = document.elementFromPoint(at.x, at.y);
    const event = (type) => new DragEvent(type, { bubbles: true, cancelable: true, dataTransfer: transfer, clientX: at.x, clientY: at.y });
    target.dispatchEvent(event('dragenter'));
    const over = event('dragover');
    target.dispatchEvent(over);
    await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
    const said = document.querySelector('[data-board-drop]')?.textContent.replace(/\s+/gu, ' ').trim() ?? null;
    if (!isDropped) return { said, isTaken: over.defaultPrevented };
    const drop = event('drop');
    document.elementFromPoint(at.x, at.y).dispatchEvent(drop);
    return { said, isTaken: drop.defaultPrevented };
  }, { specs, at, isDropped });
}

/** Pastes clipboard data on the focused board: files, or strings by their type. */
const paste = (page, { files = [], data = {} }) => page.evaluate(async ({ files, data }) => {
  const transfer = new DataTransfer();
  for (const s of files) {
    const canvas = document.createElement('canvas');
    canvas.width = s.width;
    canvas.height = s.height;
    canvas.getContext('2d').fillRect(0, 0, s.width, s.height);
    transfer.items.add(new File([await new Promise((done) => canvas.toBlob(done, s.type))], s.name, { type: s.type }));
  }
  for (const [type, value] of Object.entries(data)) transfer.setData(type, value);
  window.dispatchEvent(new ClipboardEvent('paste', { clipboardData: transfer, bubbles: true, cancelable: true }));
}, { files, data });

/** Waits for a save whose scene the test accepts, registered before the act that causes it. */
function saveWhere(page, accepts) {
  return page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID) && accepts(request.postDataJSON().elements ?? []), { timeout: 20_000 });
}
const media = (elements) => elements.filter((e) => e.kind === 'IMAGE' || e.kind === 'FILE');
const centreOf = (e) => ({ x: e.x + e.width / 2, y: e.y + e.height / 2 });

test('chromium: two pictures and a HEIC dropped land in a grid at the drop point, each picture in its own proportion, as one step (UC-CNV-08 checks 5 and 6)', async (t) => {
  // An empty board: nothing at the drop point for the grid to step aside from.
  // The walk looks at the drawn pictures, whose streamed bytes never reach it.
  const { page, context, failures, reads, canvas, media: store } = await open(await sharedChromium(t), { elements: [], media: mediaStore({ pictureWhenUnseen: true }) });
  t.after(() => context.close());
  await canvas.focus();
  const readsBefore = reads.length;
  // The middle of the board, clear of its islands.
  const stage = await canvas.boundingBox();
  const at = { x: Math.round(stage.x + stage.width / 2), y: Math.round(stage.y + stage.height / 2) };
  const point = await boardOfPoint(page, at.x, at.y);
  const saving = saveWhere(page, (elements) => media(elements).length === 3);
  const { said, isTaken } = await dropFiles(page, [
    { name: 'Workshop.png', type: 'image/png', width: 600, height: 400 },
    { name: 'Wireframe.jpg', type: 'image/jpeg', width: 300, height: 400 },
    { name: 'Team.heic', type: 'image/heic', size: 2048 },
  ], at);
  // While over the board it says what lands and where; a browser names no file before the drop.
  assert.equal(said, 'Let go to put 3 files here 2 pictures and 1 file · side by side, where you let go');
  assert.ok(isTaken, 'the board took the drop');
  const elements = (await saving).postDataJSON().elements;
  // Each object by its file: the uploads run at once, so the list holds them in the order they ended.
  const byName = Object.fromEntries(media(elements).map((e) => [store.objects.get(e.media_id)?.name, e]));
  assert.deepEqual(Object.keys(byName).sort(), ['Team.heic', 'Wireframe.jpg', 'Workshop.png']);
  const { 'Workshop.png': workshop, 'Wireframe.jpg': wireframe, 'Team.heic': team } = byName;
  // The places in the order given; a picture as itself in its proportion, its longer side at most 480; a HEIC a card.
  assert.deepEqual([workshop.kind, workshop.width, workshop.height], ['IMAGE', 480, 320]);
  assert.deepEqual([wireframe.kind, wireframe.width, wireframe.height], ['IMAGE', 300, 400]);
  assert.equal(team.kind, 'FILE');
  // A grid of two columns at the drop point: the second beside the first, the third below them.
  assert.ok(Math.abs(centreOf(workshop).y - centreOf(wireframe).y) < 1 && centreOf(wireframe).x > centreOf(workshop).x + workshop.width / 2, 'the second picture stands beside the first');
  assert.ok(team.y >= Math.max(workshop.y + workshop.height, wireframe.y + wireframe.height), 'the card stands below the pictures');
  const all = [workshop, wireframe, team];
  const left = Math.min(...all.map((e) => e.x));
  const right = Math.max(...all.map((e) => e.x + e.width));
  const top = Math.min(...all.map((e) => e.y));
  const bottom = Math.max(...all.map((e) => e.y + e.height));
  assert.ok(Math.abs((left + right) / 2 - point.x) < 40 && Math.abs((top + bottom) / 2 - point.y) < 40, `the grid ${JSON.stringify([left, top, right, bottom])} is centred at the drop point ${JSON.stringify(point)}`);
  // Each file the board holds before its object is written; the board itself is not read again.
  assert.deepEqual(store.sent.filter(([what]) => what === 'place').map(([, name]) => name).sort(), ['Team.heic', 'Wireframe.jpg', 'Workshop.png']);
  assert.equal(reads.length, readsBefore, 'a drop read the board again');
  await canvas.locator('image').first().waitFor({ timeout: 5_000 });
  // One undo takes the whole drop back, one redo brings it again.
  const undone = saveWhere(page, (all2) => media(all2).length === 0);
  await page.keyboard.press('ControlOrMeta+z');
  await undone;
  const redone = saveWhere(page, (all2) => media(all2).length === 3);
  await page.keyboard.press('ControlOrMeta+Shift+z');
  await redone;
  assert.deepEqual(failures, []);
});

test('chromium: a placeholder says how far its file is and Cancel puts nothing; a failed upload says why, Try again puts it, Remove takes it away (UC-CNV-08 check 5)', async (t) => {
  const { page, context, failures, saved, canvas, media: store } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await canvas.focus();
  const release = store.hold('Review.mov');
  await dropFiles(page, [{ name: 'Review.mov', type: 'video/quicktime', size: 4096 }], { x: 700, y: 400 });
  const placeholder = page.getByRole('group', { name: 'Review.mov' });
  await placeholder.waitFor({ timeout: 5_000 });
  // Before the transport tells a share the bar is indeterminate, and no share is claimed.
  assert.equal(await placeholder.getByRole('progressbar', { name: 'Uploading Review.mov' }).getAttribute('value'), null);
  assert.doesNotMatch(await placeholder.textContent(), /%/u);
  await placeholder.getByRole('button', { name: 'Cancel Review.mov' }).click();
  await placeholder.waitFor({ state: 'detached', timeout: 5_000 });
  release();
  // Three more: one whose connection drops, one the server refuses for its type, one that lands; and
  // an empty one refused before a byte leaves. The cancelled file is in no save.
  const heal = store.cut('Clip.mp4');
  store.refuse('Other.mp4');
  const landing = saveWhere(page, (elements) => media(elements).length === 1);
  await dropFiles(page, [{ name: 'Clip.mp4', type: 'video/mp4', size: 2048 }, { name: 'Other.mp4', type: 'video/mp4', size: 2048 }, { name: 'Brief.txt', type: 'text/plain', size: 32 }, { name: 'Empty.txt', type: 'text/plain', size: 0 }], { x: 700, y: 400 });
  await landing;
  const failed = page.getByRole('group', { name: 'Clip.mp4' });
  await failed.getByText('Not uploaded: Hubtask cannot reach the server.', { exact: false }).waitFor({ timeout: 5_000 });
  assert.ok(saved.every((body) => (body.elements ?? []).every((e) => e.kind !== 'FILE' || store.objects.get(e.media_id)?.name === 'Brief.txt')), 'only the file that came up is on the board');
  // A refusal no try can pass offers Remove alone, in the placeholder's own words.
  const other = page.getByRole('group', { name: 'Other.mp4' });
  await other.getByText('Not uploaded: Its content does not match the type video/mp4.').waitFor({ timeout: 5_000 });
  assert.equal(await other.getByRole('button', { name: /Try again/ }).count(), 0);
  const empty = page.getByRole('group', { name: 'Empty.txt' });
  await empty.getByText('Not uploaded: The file is empty.').waitFor({ timeout: 5_000 });
  assert.equal(await empty.getByRole('button', { name: /Try again/ }).count(), 0);
  assert.equal(store.sent.filter(([, name]) => name === 'Empty.txt').length, 0, 'the empty file was staged');
  // Every failed placeholder keeps its words inside its box.
  const spill = await page.evaluate(() => [...document.querySelectorAll('[data-board-upload]')].flatMap((box) => {
    const outer = box.getBoundingClientRect();
    return [...box.querySelectorAll('span')].filter((s) => { const r = s.getBoundingClientRect(); return r.right > outer.right + 0.5 || r.bottom > outer.bottom + 0.5; }).map((s) => s.textContent);
  }));
  assert.deepEqual(spill, []);
  heal();
  const again = saveWhere(page, (elements) => media(elements).length === 2);
  await failed.getByRole('button', { name: /^Try again/ }).click();
  await again;
  await failed.waitFor({ state: 'detached', timeout: 5_000 });
  for (const gone of [other, empty]) {
    await gone.getByRole('button', { name: /^Remove/ }).click();
    await gone.waitFor({ state: 'detached', timeout: 5_000 });
  }
  assert.equal(store.sent.filter(([what, name]) => what === 'place' && name === 'Review.mov').length, 0, 'the cancelled file was placed');
  assert.deepEqual(failures, []);
});

test('chromium: a file up while another of its drop is still on its way stands as its placeholder, all sent, and both are put together (§8.3)', async (t) => {
  const { page, context, failures, saved, canvas, media: store } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await canvas.focus();
  const release = store.hold('Slow.mov');
  await dropFiles(page, [{ name: 'Quick.txt', type: 'text/plain', size: 32 }, { name: 'Slow.mov', type: 'video/quicktime', size: 4096 }], { x: 700, y: 400 });
  const quick = page.getByRole('group', { name: 'Quick.txt' });
  await page.waitForFunction(() => document.querySelector('[data-board-upload][aria-label="Quick.txt"] progress')?.value === 100, null, { timeout: 10_000 });
  assert.equal(await quick.count(), 1, 'the finished file is still shown');
  assert.deepEqual(saved, [], 'nothing is put while the drop is on its way');
  const both = saveWhere(page, (elements) => media(elements).length === 2);
  release();
  await both;
  await quick.waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: Escape on a PDF\'s small menu puts nothing and says that the PDF was not put (W-8)', async (t) => {
  const { page, context, failures, canvas, media: store } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await canvas.focus();
  await dropFiles(page, [{ name: 'Brief.pdf', type: 'application/pdf', b64: pdfOf(3) }], { x: 600, y: 300 });
  const menu = page.getByRole('menu', { name: 'Brief.pdf · 3 pages' });
  await menu.waitFor({ timeout: 10_000 });
  await page.keyboard.press('Escape');
  await menu.waitFor({ state: 'detached', timeout: 5_000 });
  await page.locator('.toast', { hasText: '“Brief.pdf” was not put on the whiteboard.' }).waitFor({ timeout: 5_000 });
  assert.equal(store.sent.filter(([what]) => what === 'stage').length, 0, 'the PDF was uploaded');
  assert.deepEqual(failures, []);
});

test('chromium: a PDF asks how it lands; as its pages each page is a picture in a frame of its own, in a row, as one step; a longer one says how many it has (UC-CNV-08 check 7)', async (t) => {
  const { page, context, failures, canvas, media: store } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await canvas.focus();
  await dropFiles(page, [{ name: 'Brief.pdf', type: 'application/pdf', b64: pdfOf(3) }], { x: 600, y: 300 });
  const menu = page.getByRole('menu', { name: 'Brief.pdf · 3 pages' });
  await menu.waitFor({ timeout: 10_000 });
  await menu.getByRole('menuitem', { name: /As its card/ }).waitFor();
  const saving = saveWhere(page, (elements) => elements.filter((e) => e.kind === 'FRAME').length === 3);
  await menu.getByRole('menuitem', { name: /As its pages/ }).click();
  const elements = (await saving).postDataJSON().elements;
  const frames = elements.filter((e) => e.kind === 'FRAME');
  const pictures = elements.filter((e) => e.kind === 'IMAGE');
  assert.deepEqual(frames.map((f) => f.text), ['Page 1', 'Page 2', 'Page 3']);
  assert.equal(pictures.length, 3);
  frames.forEach((frame, i) => {
    const picture = pictures[i];
    // The picture stands in its frame, 24 from every side; a page keeps its proportion (A4).
    assert.deepEqual([picture.x - frame.x, picture.y - frame.y, frame.width - picture.width, frame.height - picture.height], [24, 24, 48, 48]);
    assert.ok(Math.abs(picture.width / picture.height - 595 / 842) < 0.01, `page ${i + 1} keeps its proportion`);
    if (i > 0) assert.deepEqual([frame.y, frame.x - (frames[i - 1].x + frames[i - 1].width)], [frames[0].y, 40], 'the frames stand in a row, 40 apart');
  });
  // Each page uploaded as a picture named after the PDF.
  assert.deepEqual(store.sent.filter(([what]) => what === 'stage').map(([, name]) => name), ['Brief – 1.jpg', 'Brief – 2.jpg', 'Brief – 3.jpg']);
  // One undo takes every page and frame back.
  const undone = saveWhere(page, (all) => all.every((e) => e.kind !== 'FRAME' && e.kind !== 'IMAGE'));
  await page.keyboard.press('ControlOrMeta+z');
  await undone;
  const redone = saveWhere(page, (all) => all.filter((e) => e.kind === 'FRAME').length === 3 && all.filter((e) => e.kind === 'IMAGE').length === 3);
  await page.keyboard.press('ControlOrMeta+Shift+z');
  await redone;
  // A PDF of 60 pages says so, offers its first 50, and lands as its card when asked.
  await dropFiles(page, [{ name: 'Long.pdf', type: 'application/pdf', b64: pdfOf(60) }], { x: 600, y: 600 });
  const long = page.getByRole('menu', { name: 'Long.pdf · 60 pages' });
  await long.waitFor({ timeout: 10_000 });
  await long.getByRole('menuitem', { name: /The first 50 pages/ }).getByText('This file has 60 pages; the first 50 can be put as pages').waitFor();
  const card = saveWhere(page, (all) => all.some((e) => e.kind === 'FILE'));
  await long.getByRole('menuitem', { name: /As its card/ }).click();
  const file = media((await card).postDataJSON().elements).find((e) => e.kind === 'FILE');
  assert.equal(store.objects.get(file.media_id)?.name, 'Long.pdf');
  assert.deepEqual(failures, []);
});

test('chromium: a PDF\'s page whose upload fails stops the act with its reason, places nothing and throws nothing; Try again puts every page as one step (§8.4)', async (t) => {
  const { page, context, failures, saved, canvas, media: store } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await canvas.focus();
  const heal = store.cut('Plan – 2.jpg');
  await dropFiles(page, [{ name: 'Plan.pdf', type: 'application/pdf', b64: pdfOf(4) }], { x: 600, y: 300 });
  const menu = page.getByRole('menu', { name: 'Plan.pdf · 4 pages' });
  await menu.waitFor({ timeout: 10_000 });
  await menu.getByRole('menuitem', { name: /As its pages/ }).click();
  const failed = page.getByRole('group', { name: 'Plan.pdf' });
  await failed.getByText('Not uploaded: Hubtask cannot reach the server.', { exact: false }).waitFor({ timeout: 10_000 });
  assert.equal(store.sent.filter(([what]) => what === 'place').length, 0, 'a page was placed though nothing was put');
  assert.equal(await page.getByText('Something went wrong', { exact: false }).count(), 0, 'a crash was said');
  assert.deepEqual(saved, []);
  heal();
  const all = saveWhere(page, (elements) => elements.filter((e) => e.kind === 'FRAME').length === 4);
  await failed.getByRole('button', { name: /^Try again/ }).click();
  const elements = (await all).postDataJSON().elements;
  assert.equal(elements.filter((e) => e.kind === 'IMAGE').length, 4);
  assert.equal(store.sent.filter(([what]) => what === 'place').length, 4);
  assert.deepEqual(failures, []);
});

test('chromium: a placing that fails keeps what is up: Try again places the rest and uploads nothing again, so the board holds as many files as it draws; a full board offers no Try again (§8.4)', async (t) => {
  const { page, context, failures, canvas, media: store } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await canvas.focus();
  const fileCount = () => page.evaluate(async (id) => (await (await fetch(`/api/v1/whiteboards/${id}`)).json()).file_count, BOARD_ID);
  const count = (what, name) => store.sent.filter(([w, n]) => w === what && (name === undefined || n === name)).length;
  const busy = { status: 429, code: 'rate_limited' };
  // A PDF of four pages whose third placing is refused once.
  store.refusePlacing(3, busy);
  await dropFiles(page, [{ name: 'Plan.pdf', type: 'application/pdf', b64: pdfOf(4) }], { x: 600, y: 300 });
  const menu = page.getByRole('menu', { name: 'Plan.pdf · 4 pages' });
  await menu.waitFor({ timeout: 10_000 });
  await menu.getByRole('menuitem', { name: /As its pages/ }).click();
  const pdf = page.getByRole('group', { name: 'Plan.pdf' });
  await pdf.getByRole('button', { name: /^Try again/ }).waitFor({ timeout: 10_000 });
  assert.deepEqual([count('stage'), count('place'), count('place refused')], [4, 2, 1]);
  const pages = saveWhere(page, (elements) => elements.filter((e) => e.kind === 'IMAGE').length === 4);
  await pdf.getByRole('button', { name: /^Try again/ }).click();
  const drawn = (await pages).postDataJSON().elements.filter((e) => e.kind === 'IMAGE');
  assert.equal(count('stage'), 4, 'a page was uploaded again');
  assert.equal(new Set(drawn.map((e) => e.media_id)).size, 4);
  assert.equal(await fileCount(), drawn.length, 'the board holds files no object draws');
  // The one-time file hint and the pages' bar stand where the next placeholder will.
  await page.locator('[data-board-file-hint]').getByRole('button').click();
  await page.keyboard.press('Escape');

  // One file whose placing is refused once: tried again, the same upload is placed.
  store.refusePlacing(1, busy);
  await dropFiles(page, [{ name: 'Notes.txt', type: 'text/plain', size: 32 }], { x: 700, y: 600 });
  const notes = page.getByRole('group', { name: 'Notes.txt' });
  await notes.getByRole('button', { name: /^Try again/ }).waitFor({ timeout: 10_000 });
  const card = saveWhere(page, (elements) => elements.some((e) => e.kind === 'FILE'));
  await notes.getByRole('button', { name: /^Try again/ }).click();
  await card;
  assert.equal(count('stage', 'Notes.txt'), 1, 'the file was uploaded again');
  assert.equal(await fileCount(), 5);

  // A board full of files: no try can pass, so the placeholder offers Remove alone.
  store.refusePlacing(1, { status: 409, code: 'conflict', detail_code: 'whiteboards.media_full', params: { maximum: '200' } });
  await dropFiles(page, [{ name: 'Late.txt', type: 'text/plain', size: 32 }], { x: 700, y: 600 });
  const late = page.getByRole('group', { name: 'Late.txt' });
  await late.getByText('A whiteboard may hold at most 200 files.', { exact: false }).waitFor({ timeout: 10_000 });
  assert.equal(await late.getByRole('button', { name: /Try again/ }).count(), 0);
  await late.getByRole('button', { name: /^Remove/ }).click();
  await late.waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: files that finish while the person looks elsewhere land where their placeholders stood, and the view stays where the person panned (§8.1)', async (t) => {
  const { page, context, failures, canvas, media: store } = await open(await sharedChromium(t), { elements: [] });
  t.after(() => context.close());
  await canvas.focus();
  const stage = await canvas.boundingBox();
  const at = { x: Math.round(stage.x + stage.width / 2), y: Math.round(stage.y + stage.height / 2) };
  const point = await boardOfPoint(page, at.x, at.y);
  const release = store.hold('Away.png');
  await dropFiles(page, [{ name: 'Away.png', type: 'image/png', width: 400, height: 300 }], at);
  await page.getByRole('group', { name: 'Away.png' }).waitFor({ timeout: 10_000 });
  const viewBox = () => page.getByRole('application').getAttribute('viewBox');
  const start = await viewBox();
  // Beside the placeholder, which takes no wheel.
  await page.mouse.move(Math.round(stage.x + stage.width * 0.15), at.y);
  await page.mouse.wheel(2400, 0);
  await page.waitForFunction(([svg, before]) => svg.getAttribute('viewBox') !== before, [await page.getByRole('application').elementHandle(), start]);
  const away = await viewBox();
  const putting = saveWhere(page, (elements) => media(elements).length === 1);
  release();
  const [picture] = media((await putting).postDataJSON().elements);
  assert.ok(Math.abs(centreOf(picture).x - point.x) <= 1 && Math.abs(centreOf(picture).y - point.y) <= 1, `the picture ${JSON.stringify(centreOf(picture))} left its placeholder's place ${JSON.stringify(point)}`);
  assert.equal(await viewBox(), away, 'the view moved back to the picture');
  assert.deepEqual(failures, []);
});

test('chromium: a note put by its key where the visible room has no free place lands beside the room, and the view pans to it at the same zoom (§8.1)', async (t) => {
  // Notes edge to edge round the board's middle, wider and taller than the view at 100 %.
  const grid = [];
  for (let c = 0; c < 8; c += 1) for (let r = 0; r < 5; r += 1) grid.push({ id: `g${c}-${r}`, kind: 'STICKY', x: -800 + c * 200, y: -500 + r * 200, width: 200, height: 200, text: '', color_token: 'amber' });
  const { page, context, failures, canvas } = await open(await sharedChromium(t), { elements: grid });
  t.after(() => context.close());
  await canvas.focus();
  const zoom = () => page.getByRole('application').evaluate((svg) => svg.getBoundingClientRect().width / Number(svg.getAttribute('viewBox').split(/\s+/u)[2]));
  await page.keyboard.press('ControlOrMeta+0');
  await page.waitForFunction((svg) => Math.abs(svg.getBoundingClientRect().width / Number(svg.getAttribute('viewBox').split(/\s+/u)[2]) - 1) < 1e-6, await page.getByRole('application').elementHandle());
  const stage = await canvas.boundingBox();
  // Where it lands: the point last hovered, in the room, on the notes.
  const over = await screenOf(page, 0, -250);
  await page.mouse.move(over.x, over.y);
  const putting = saveWhere(page, (elements) => elements.some((e) => e.kind === 'STICKY' && !e.id.startsWith('g')));
  await page.keyboard.press('n');
  const note = (await putting).postDataJSON().elements.find((e) => e.kind === 'STICKY' && !e.id.startsWith('g'));
  const covers = grid.some((g) => note.x < g.x + g.width && g.x < note.x + note.width && note.y < g.y + g.height && g.y < note.y + note.height);
  assert.ok(!covers, `the note ${JSON.stringify(note)} stands on another`);
  assert.ok(Math.abs((await zoom()) - 1) < 1e-6, 'the view zoomed');
  const from = await screenOf(page, note.x, note.y);
  const to = await screenOf(page, note.x + note.width, note.y + note.height);
  assert.ok(from.x >= stage.x && to.x <= stage.x + stage.width && from.y >= stage.y && to.y <= stage.y + stage.height, `the note is out of view: ${JSON.stringify([from, to, stage])}`);
  assert.deepEqual(failures, []);
});

test('chromium: an act the board refuses as it is put, filled meanwhile, says so and moves the view nowhere (§8.4)', async (t) => {
  const full = Array.from({ length: 4997 }, (_, i) => ({ id: `s${i}`, kind: 'STICKY', x: (i % 100) * 200, y: Math.floor(i / 100) * 160, width: 160, height: 120, text: '' }));
  const { page, context, failures, canvas, media: store } = await open(await sharedChromium(t), { elements: full });
  t.after(() => context.close());
  await canvas.focus();
  let place;
  store.placing.gate = new Promise((resolve) => (place = resolve));
  const placing = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/media`), { timeout: 20_000 });
  await dropFiles(page, [{ name: 'Last.txt', type: 'text/plain', size: 32 }], { x: 700, y: 400 });
  await placing;
  // Three notes fill the board while the file is placed; they are chosen.
  const filled = saveWhere(page, (elements) => elements.length === 5000);
  await paste(page, { data: { 'text/plain': 'One\nTwo\nThree' } });
  await filled;
  const viewBox = () => page.getByRole('application').getAttribute('viewBox');
  const start = await viewBox();
  const stage = await canvas.boundingBox();
  await page.mouse.move(Math.round(stage.x + stage.width * 0.15), Math.round(stage.y + stage.height / 2));
  await page.mouse.wheel(0, 3000);
  await page.waitForFunction(([svg, before]) => svg.getAttribute('viewBox') !== before, [await page.getByRole('application').elementHandle(), start]);
  const away = await viewBox();
  place();
  await page.getByText('A whiteboard may hold at most 5,000 objects.').first().waitFor({ timeout: 10_000 });
  assert.equal(await viewBox(), away, 'a refused act moved the view');
  assert.deepEqual(failures, []);
});

test('chromium: an act past the board\'s room is refused in the board\'s words before anything is staged, a PDF\'s pages after the menu (§8.4, W-8)', async (t) => {
  const full = Array.from({ length: 4990 }, (_, i) => ({ id: `s${i}`, kind: 'STICKY', x: (i % 100) * 200, y: Math.floor(i / 100) * 160, width: 160, height: 120, text: '' }));
  const { page, context, failures, saved, canvas, media: store } = await open(await sharedChromium(t), { elements: full });
  t.after(() => context.close());
  await canvas.focus();
  const staged = [];
  page.on('request', (request) => { if (request.method() === 'POST' && new URL(request.url()).pathname.endsWith('/media')) staged.push(request.url()); });
  await dropFiles(page, Array.from({ length: 11 }, (_, i) => ({ name: `Shot ${i}.txt`, type: 'text/plain', size: 32 })), { x: 700, y: 400 });
  const said = page.getByText('A whiteboard may hold at most 5,000 objects.').first();
  await said.waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[data-board-upload]').count(), 0, 'a placeholder stood for a refused act');
  await dropFiles(page, [{ name: 'Long.pdf', type: 'application/pdf', b64: pdfOf(60) }], { x: 700, y: 400 });
  const menu = page.getByRole('menu', { name: 'Long.pdf · 60 pages' });
  await menu.waitFor({ timeout: 10_000 });
  await menu.getByRole('menuitem', { name: /The first 50 pages/ }).click();
  await page.getByText('A whiteboard may hold at most 5,000 objects.').nth(1).waitFor({ timeout: 5_000 });
  assert.deepEqual(staged, [], 'an upload was staged');
  assert.deepEqual(store.sent, []);
  assert.deepEqual(saved, []);
  assert.deepEqual(failures, []);
});

test('chromium: a PDF\'s pages cancelled while the last page goes up place nothing; cancelled while placing, they place no further and put nothing (§8.4)', async (t) => {
  const { page, context, failures, saved, canvas, media: store } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await canvas.focus();
  const release = store.hold('Deck – 12.jpg');
  await dropFiles(page, [{ name: 'Deck.pdf', type: 'application/pdf', b64: pdfOf(12) }], { x: 600, y: 300 });
  const menu = page.getByRole('menu', { name: 'Deck.pdf · 12 pages' });
  await menu.waitFor({ timeout: 10_000 });
  await menu.getByRole('menuitem', { name: /As its pages/ }).click();
  await page.waitForFunction(() => document.querySelector('[data-board-upload][aria-label="Deck.pdf"] progress')?.value >= 91, null, { timeout: 20_000 });
  const deck = page.getByRole('group', { name: 'Deck.pdf' });
  await deck.getByRole('button', { name: /^Cancel/ }).click();
  release();
  await deck.waitFor({ state: 'detached', timeout: 5_000 });
  // The cancelled act's bytes may still land; nothing of it is placed.
  await page.waitForFunction(() => !document.querySelector('[data-board-upload]'));
  assert.equal(store.sent.filter(([what]) => what === 'place').length, 0, 'a page was placed after the cancel');

  // Cancelled while its first page is being placed: that placing stands, no other follows, nothing is put.
  let open2;
  store.placing.gate = new Promise((resolve) => (open2 = resolve));
  await dropFiles(page, [{ name: 'Late.pdf', type: 'application/pdf', b64: pdfOf(12) }], { x: 600, y: 300 });
  const menu2 = page.getByRole('menu', { name: 'Late.pdf · 12 pages' });
  await menu2.waitFor({ timeout: 10_000 });
  const placing = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/media`), { timeout: 20_000 });
  await menu2.getByRole('menuitem', { name: /As its pages/ }).click();
  await placing;
  const late = page.getByRole('group', { name: 'Late.pdf' });
  await late.getByRole('button', { name: /^Cancel/ }).click();
  open2();
  await late.waitFor({ state: 'detached', timeout: 5_000 });
  await page.waitForFunction(() => !document.querySelector('[data-board-upload]'));
  assert.ok(store.sent.filter(([what]) => what === 'place').length <= 1, 'placing went on after the cancel');
  assert.ok(saved.every((body) => (body.elements ?? []).every((e) => e.kind !== 'FRAME')), 'a cancelled act was put');
  assert.deepEqual(failures, []);
});

test('chromium: at 390 and 820 a drop of six keeps the zoom, its placeholders stand on none of each other, the first in view with its Cancel under no island, and a second drop stands on none of them; a drop on a note steps aside from it (§8.1)', async (t) => {
  for (const [width, height] of [[390, 844], [820, 1180]]) {
    const { page, context, failures, canvas, media: store } = await open(await sharedChromium(t), { width, height });
    t.after(() => context.close());
    await canvas.focus();
    const zoom = async () => page.getByRole('application').evaluate((svg) => svg.getBoundingClientRect().width / Number(svg.getAttribute('viewBox').split(/\s+/u)[2]));
    const before = await zoom();
    const names = Array.from({ length: 6 }, (_, i) => `Photo ${i + 1}.png`);
    const releases = names.map((name) => store.hold(name));
    await dropFiles(page, names.map((name) => ({ name, type: 'image/png', width: 1200, height: 800 })), { x: Math.round(width / 2), y: Math.round(height / 2) });
    await page.locator('[data-board-upload]').nth(5).waitFor({ timeout: 10_000 });
    assert.ok(Math.abs((await zoom()) - before) < 1e-6, `${width}: the drop changed the zoom`);
    const seen = () => page.evaluate(() => {
      const boxes = [...document.querySelectorAll('[data-board-upload]')].map((each) => ({ name: each.getAttribute('aria-label'), r: each.getBoundingClientRect(), button: each.querySelector('button') }));
      const overlapping = [];
      boxes.forEach((a, i) => boxes.slice(i + 1).forEach((b) => { if (a.r.left < b.r.right - 1 && b.r.left < a.r.right - 1 && a.r.top < b.r.bottom - 1 && b.r.top < a.r.bottom - 1) overlapping.push(`${a.name} on ${b.name}`); }));
      const covered = boxes.map(({ name, button }) => {
        const r = button.getBoundingClientRect();
        const x = r.left + r.width / 2;
        const y = r.top + r.height / 2;
        const inView = r.left >= 0 && r.right <= innerWidth && r.top >= 0 && r.bottom <= innerHeight;
        return { name, isReached: inView && button.contains(document.elementFromPoint(x, y)) };
      });
      return { overlapping, first: covered[0], reached: covered.filter((each) => each.isReached).length };
    });
    const six = await seen();
    assert.deepEqual(six.overlapping, [], `${width}: placeholders on each other`);
    assert.ok(six.first?.isReached, `${width}: the first placeholder's Cancel is out of view or under an island`);
    // A second drop where the first stands: its placeholder stands on none of the first act's.
    const release7 = store.hold('Photo 7.png');
    await dropFiles(page, [{ name: 'Photo 7.png', type: 'image/png', width: 1200, height: 800 }], { x: Math.round(width / 2), y: Math.round(height / 2) });
    await page.locator('[data-board-upload]').nth(6).waitFor({ timeout: 10_000 });
    assert.deepEqual((await seen()).overlapping, [], `${width}: the second drop's placeholder stands on the first's`);
    release7();
    const putting = saveWhere(page, (elements) => media(elements).length >= 6);
    for (const release of releases) release();
    await putting;
    assert.deepEqual(failures, []);
    await context.close();
  }
  // Let go on the note: the picture lands beside it, never on it.
  const { page, context, failures, canvas } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await canvas.focus();
  const at = await screenOf(page, NOTE.x + NOTE.width / 2, NOTE.y + NOTE.height / 2);
  const putting = saveWhere(page, (elements) => media(elements).length === 1);
  await dropFiles(page, [{ name: 'On the note.png', type: 'image/png', width: 400, height: 300 }], { x: Math.round(at.x), y: Math.round(at.y) });
  const [picture] = media((await putting).postDataJSON().elements);
  const apart = picture.x >= NOTE.x + NOTE.width || picture.x + picture.width <= NOTE.x || picture.y >= NOTE.y + NOTE.height || picture.y + picture.height <= NOTE.y;
  assert.ok(apart, `the picture ${JSON.stringify(picture)} stands on the note`);
  assert.deepEqual(failures, []);
});

test('chromium: at 1440 and 390, far out, failed placeholders with long names and reasons stand on none of each other, each button in reach (§8.1)', async (t) => {
  for (const [width, height] of [[1440, 900], [390, 844]]) {
    const { page, context, failures, canvas, media: store } = await open(await sharedChromium(t), { elements: [], width, height });
    t.after(() => context.close());
    await canvas.focus();
    const zoom = () => page.getByRole('application').evaluate((svg) => svg.getBoundingClientRect().width / Number(svg.getAttribute('viewBox').split(/\s+/u)[2]));
    while ((await zoom()) > 0.21) await page.keyboard.press('ControlOrMeta+-');
    const stage = await canvas.boundingBox();
    // Empty files fail at once with Remove; two whose connection drops offer Try again beside it.
    const names = Array.from({ length: 6 }, (_, i) => `An empty file number ${i + 1} with a long name.txt`);
    for (const name of names.slice(4)) store.cut(name);
    await dropFiles(page, names.map((name, i) => ({ name, type: 'text/plain', size: i < 4 ? 0 : 32 })), { x: Math.round(stage.x + stage.width / 2), y: Math.round(stage.y + stage.height / 2) });
    await page.getByRole('button', { name: /^Try again/ }).nth(1).waitFor({ timeout: 10_000 });
    const seen = await page.evaluate(() => {
      const boxes = [...document.querySelectorAll('[data-board-upload]')].map((each) => ({ name: each.getAttribute('aria-label'), r: each.getBoundingClientRect(), buttons: [...each.querySelectorAll('button')] }));
      const overlapping = [];
      boxes.forEach((a, i) => boxes.slice(i + 1).forEach((b) => { if (a.r.left < b.r.right - 1 && b.r.left < a.r.right - 1 && a.r.top < b.r.bottom - 1 && b.r.top < a.r.bottom - 1) overlapping.push(`${a.name} on ${b.name}`); }));
      const unreached = boxes.flatMap(({ name, r, buttons }) => buttons.filter((button) => {
        const at = button.getBoundingClientRect();
        // Out of view or under the dock is the act's tail, shown by a pan; under another placeholder is not.
        const hit = document.elementFromPoint(at.left + at.width / 2, at.top + at.height / 2);
        return at.bottom > r.bottom + 0.5 || (!!hit?.closest('[data-board-upload]') && !button.contains(hit));
      }).map((button) => `${name}: ${button.textContent.trim()}`));
      return { overlapping, unreached };
    });
    assert.deepEqual(seen.overlapping, [], `${width}: failed placeholders on each other`);
    assert.deepEqual(seen.unreached, [], `${width}: a button out of its placeholder or under another one`);
    // The whole reason stays with its placeholder, where it is cut.
    assert.equal(await page.getByRole('group', { name: names[0] }).getByText('Not uploaded: The file is empty.').getAttribute('title'), 'Not uploaded: The file is empty.');
    assert.deepEqual(failures, []);
    await context.close();
  }
});

test('chromium: a picture pasted lands where things land, its name said in quotes as the other file messages name it; plain text pasted is one note per line; past the board\'s room it says so and puts nothing (UC-CNV-08 check 5, §8.2)', async (t) => {
  const { page, context, failures, canvas } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await canvas.focus();
  const picture = saveWhere(page, (elements) => elements.some((e) => e.kind === 'IMAGE'));
  await paste(page, { files: [{ name: 'image.png', type: 'image/png', width: 300, height: 200 }] });
  const image = (await picture).postDataJSON().elements.find((e) => e.kind === 'IMAGE');
  assert.deepEqual([image.width, image.height], [300, 200]);
  await page.waitForFunction((said) => document.querySelector('.announcement[role="status"]')?.textContent.trim() === said, '“image.png” put on the whiteboard.', { timeout: 5_000 });
  const notes = saveWhere(page, (elements) => elements.filter((e) => e.kind === 'STICKY').length === 4);
  await paste(page, { data: { 'text/plain': 'First line\nSecond line\n\nThird line' } });
  const pastedNotes = (await notes).postDataJSON().elements.filter((e) => e.kind === 'STICKY' && e.id !== 'n1');
  assert.deepEqual(pastedNotes.map((e) => e.text), ['First line', 'Second line', 'Third line']);
  // Three notes of one act: a grid of two columns, the third below the first (§8.1).
  const [first, second, third] = pastedNotes;
  assert.ok(first.y === second.y && second.x > first.x && third.y > first.y && third.x === first.x, `not a grid: ${JSON.stringify(pastedNotes.map((e) => [e.x, e.y]))}`);
  // One line past a note's words is said as a paste, not as typing.
  await paste(page, { data: { 'text/plain': 'x'.repeat(3000) } });
  await page.getByText('A pasted line holds more than 2,000 characters, more than a note takes; nothing was put.').first().waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: plain text pasted on a board with room for two objects says so and puts nothing (§8.2, W-8)', async (t) => {
  const full = Array.from({ length: 4998 }, (_, i) => ({ id: `s${i}`, kind: 'STICKY', x: (i % 100) * 200, y: Math.floor(i / 100) * 160, width: 160, height: 120, text: '' }));
  const { page, context, failures, saved, canvas } = await open(await sharedChromium(t), { elements: full });
  t.after(() => context.close());
  await canvas.focus();
  await paste(page, { data: { 'text/plain': 'One\nTwo\nThree' } });
  await page.getByText('One note per line would pass the whiteboard\'s limit: it has room for 2 more objects.').first().waitFor({ timeout: 5_000 });
  assert.deepEqual(saved, []);
  assert.deepEqual(failures, []);
});

test('chromium: a picture resized by its corner keeps its proportion (UC-CNV-08 check 6)', async (t) => {
  const picture = { id: 'p1', kind: 'IMAGE', x: 0, y: 0, width: 300, height: 200 };
  const { page, context, failures, canvas } = await open(await sharedChromium(t), { elements: [picture] });
  t.after(() => context.close());
  const middle = await screenOf(page, 150, 100);
  await page.mouse.click(middle.x, middle.y);
  const corner = await screenOf(page, 300, 200);
  const saving = saveWhere(page, (elements) => elements.find((e) => e.id === 'p1')?.width > 300);
  await page.mouse.move(corner.x, corner.y);
  await page.mouse.down();
  await page.mouse.move(corner.x + 60, corner.y + 10, { steps: 4 });
  await page.mouse.move(corner.x + 150, corner.y + 20, { steps: 4 });
  await page.mouse.up();
  const resized = (await saving).postDataJSON().elements.find((e) => e.id === 'p1');
  assert.ok(Math.abs(resized.width / resized.height - 1.5) < 0.02, `3:2 kept: ${resized.width} × ${resized.height}`);
  assert.ok(await canvas.isVisible());
  assert.deepEqual(failures, []);
});

test('chromium: Insert names its groups as scene dock does, chooses several files at once, and puts the emoji alone at size 48', async (t) => {
  const { page, context, failures, canvas } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await page.locator('[data-board-insert]').click();
  const menu = page.getByRole('menu');
  assert.deepEqual(await menu.getByRole('menuitem').evaluateAll((items) => items.map((i) => i.querySelector('.label')?.textContent)),
    ['Table', 'Picture or file', 'Web link', 'Entry', 'Page or whiteboard', 'Emoji', 'Template', 'Import…']);
  await menu.getByText('From Hubtask', { exact: true }).waitFor();
  const [chooser] = await Promise.all([page.waitForEvent('filechooser'), menu.getByRole('menuitem', { name: /Picture or file/ }).click()]);
  assert.ok(chooser.isMultiple(), 'the chooser takes several files');
  const chosen = saveWhere(page, (elements) => media(elements).length === 2);
  await chooser.setFiles([{ name: 'a.txt', mimeType: 'text/plain', buffer: Buffer.from('a') }, { name: 'b.csv', mimeType: 'text/csv', buffer: Buffer.from('a,b') }]);
  assert.deepEqual(media((await chosen).postDataJSON().elements).map((e) => e.kind), ['FILE', 'FILE']);
  // Nothing was dropped: the hint on dropping a file is not said.
  assert.equal(await page.locator('[data-board-file-hint]').count(), 0, 'the dropping hint opens after files chosen through Insert');
  await page.locator('[data-board-insert]').click();
  await menu.getByRole('menuitem', { name: 'Emoji' }).click();
  const dialog = page.getByRole('dialog', { name: 'Put an emoji on the whiteboard' });
  const emoji = dialog.getByRole('list', { name: 'Emoji' }).getByRole('button').first();
  await emoji.waitFor({ timeout: 10_000 });
  const character = await emoji.textContent();
  const putting = saveWhere(page, (elements) => elements.some((e) => e.kind === 'TEXT'));
  await emoji.click();
  const text = (await putting).postDataJSON().elements.find((e) => e.kind === 'TEXT');
  assert.deepEqual([text.text, text.text_size, text.width, text.height], [character, 48, 80, 80]);
  // The chosen emoji's bar names its buttons.
  await page.getByRole('toolbar').getByRole('button', { name: 'Bold' }).waitFor({ timeout: 5_000 });
  assert.ok(await canvas.isVisible());
  assert.deepEqual(failures, []);
});

// The Yjs the board package draws with, as its own module: a second copy would not read its documents.
const Y = await import(pathToFileURL(createRequire(import.meta.resolve('@hubtask/whiteboard')).resolve('yjs').replace(/\.cjs$/, '.mjs')).href);

function varUint(n) {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
}
const syncOf = (kind, bytes) => Buffer.from([0, kind, ...varUint(bytes.length), ...bytes]);

/** The realtime server two pages meet on: one live document, every update a page sends handed to the other. */
function relay(elements) {
  const doc = new Doc();
  new Board(doc).seed(elements);
  const sockets = [];
  return {
    connect(ws) {
      sockets.push(ws);
      ws.onMessage((message) => {
        const bytes = typeof message === 'string' ? Buffer.from(message) : message;
        if (bytes[0] !== 0 || (bytes[1] !== 1 && bytes[1] !== 2)) return;
        let at = 2;
        let length = 0;
        for (let shift = 1; ; shift *= 128) { const b = bytes[at++]; length += (b & 0x7f) * shift; if (b < 0x80) break; }
        const update = new Uint8Array(bytes.subarray(at, at + length));
        Y.applyUpdate(doc, update);
        for (const other of sockets) if (other !== ws) other.send(syncOf(2, update));
      });
      ws.send(syncOf(1, Y.encodeStateAsUpdate(doc)));
      ws.send(syncOf(0, Y.encodeStateVector(doc)));
    },
  };
}

test('chromium: a second page on the board sees a dropped picture only once the board holds its file (UC-CNV-08 check 5, §8.3)', async (t) => {
  const live = relay([NOTE]);
  const store = mediaStore({ pictureWhenUnseen: true });
  const browser = await sharedChromium(t);
  const anna = await open(browser, { live, media: store });
  t.after(() => anna.context.close());
  const bert = await open(browser, { live, media: store });
  t.after(() => bert.context.close());
  let place;
  store.placing.gate = new Promise((resolve) => (place = resolve));
  await anna.canvas.focus();
  await dropFiles(anna.page, [{ name: 'Photo.png', type: 'image/png', width: 300, height: 200 }], { x: 700, y: 400 });
  // The bytes are up and the board is asked to hold the file: no one else sees an object yet.
  await anna.page.waitForRequest((request) => request.url().endsWith(`/whiteboards/${BOARD_ID}/media`), { timeout: 10_000 });
  assert.equal(await bert.page.getByRole('application').locator('image').count(), 0);
  assert.equal(await anna.page.getByRole('group', { name: 'Photo.png' }).count(), 1, 'the placeholder stands while the board takes the file');
  place();
  await bert.page.getByRole('application').locator('image').waitFor({ timeout: 10_000 });
  assert.deepEqual(anna.failures, []);
  assert.deepEqual(bert.failures, []);
});

test('chromium: a reader drops nothing, and the file does not open in the tab (UC-CNV-08 check 2)', async (t) => {
  const { page, context, failures, saved, media: store } = await open(await sharedChromium(t), { writable: false });
  t.after(() => context.close());
  const { said, isTaken } = await dropFiles(page, [{ name: 'Photo.png', type: 'image/png', width: 300, height: 200 }], { x: 700, y: 400 });
  assert.equal(said, null, 'a reader sees no drop target');
  assert.ok(isTaken, 'the board took the drop, so the browser does not open the file');
  assert.deepEqual([store.sent, saved], [[], []]);
  assert.equal(await page.locator('[data-board-upload]').count(), 0);
  assert.deepEqual(failures, []);
});

test('chromium: a board of pictures, a PDF\'s pages and file cards opened and left alone writes nothing for 15 seconds (§3.5)', async (t) => {
  // In the order the board saves them: frames under everything else.
  const elements = [
    { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 260, height: 360, text: 'Page 1' },
    NOTE,
    { id: 'i1', kind: 'IMAGE', x: 24, y: 24, width: 212, height: 300, media_id: '01a0e2e0-0000-7000-8000-0000000000a1' },
    { id: 'i2', kind: 'IMAGE', x: 400, y: 0, width: 300, height: 200, media_id: '01a0e2e0-0000-7000-8000-0000000000a2' },
    { id: 'c1', kind: 'FILE', x: 400, y: 260, width: 240, height: 184, media_id: '01a0e2e0-0000-7000-8000-0000000000a3' },
  ];
  const { page, context, failures, saved } = await open(await sharedChromium(t), { elements, clock: true });
  t.after(() => context.close());
  const patches = [];
  page.on('request', (request) => { if (request.method() === 'PATCH' || request.url().endsWith('/media')) patches.push(request.url()); });
  await page.clock.runFor(15_000);
  await page.reload();
  await page.getByRole('application').waitFor({ timeout: 20_000 });
  await page.clock.runFor(15_000);
  assert.deepEqual([saved.length, patches.length], [0, 0], 'opening a board of pictures and files wrote it');
  assert.deepEqual(failures, []);
});

test('chromium: a board of many pictures reads their addresses in one list and them a few at a time, and the list and a picture refused 429 are asked again', async (t) => {
  const store = mediaStore();
  const ids = Array.from({ length: 40 }, (_, i) => `01a0e2e0-0000-7000-8000-0000000c${String(i).padStart(4, '0')}`);
  // Typed as JPEGs, which have no see-through area: the board reads no bytes of them for a plate,
  // so every download counted here is the picture's own.
  for (const [i, id] of ids.entries()) store.objects.set(id, { name: `p${i}.jpg`, type: 'image/jpeg', size: PNG.length, bytes: PNG, ready: true, placed: true });
  const elements = ids.map((id, i) => ({ id: `p${i}`, kind: 'IMAGE', x: (i % 8) * 120, y: Math.floor(i / 8) * 100, width: 100, height: 80, media_id: id }));
  const bytesRefused = ids[17];
  const asked = { records: new Map(), bytes: new Map(), lists: [] };
  // Every read of a picture's record or bytes is held until the reads that left with it have
  // arrived - the browser's next frames - and then answered together, so that the most held at
  // once is how many the board had in flight.
  let round;
  let most = 0;
  const media = {
    ...store,
    async answer(route, path, method) {
      if (method === 'GET' && path === `/whiteboards/${BOARD_ID}/media`) {
        asked.lists.push(new URL(route.request().url()).search);
        if (asked.lists.length === 1) {
          return route.fulfill({
            status: 429, headers: { 'Retry-After': '1' }, contentType: 'application/problem+json',
            body: JSON.stringify({ status: 429, code: 'rate_limited', detail_code: 'access.rate_limit_exceeded', params: { level: 'token' } }),
          });
        }
        return store.answer(route, path, method);
      }
      const record = /^\/media\/([^/:]+)$/.exec(path);
      const bytes = /^\/media\/([^/:]+):content$/.exec(path);
      const id = (record ?? bytes)?.[1];
      if (method !== 'GET' || !ids.includes(id)) return store.answer(route, path, method);
      const counts = record ? asked.records : asked.bytes;
      counts.set(id, (counts.get(id) ?? 0) + 1);
      if (counts.get(id) === 1 && id === bytesRefused && bytes) {
        return route.fulfill({
          status: 429, headers: { 'Retry-After': '1' }, contentType: 'application/problem+json',
          body: JSON.stringify({ status: 429, code: 'rate_limited', detail_code: 'access.rate_limit_exceeded', params: { level: 'token' } }),
        });
      }
      if (!round) {
        let open;
        round = { size: 0, gate: new Promise((resolve) => (open = resolve)) };
        const page = route.request().frame().page();
        void (async () => {
          for (let frame = 0; frame < 3; frame += 1) await page.evaluate(() => new Promise(requestAnimationFrame)).catch(() => {});
          most = Math.max(most, round.size);
          round = undefined;
          open();
        })();
      }
      round.size += 1;
      await round.gate;
      return store.answer(route, path, method);
    },
  };
  const { page, context, failures } = await open(await sharedChromium(t), { elements, media });
  t.after(() => context.close());
  await page.waitForFunction((n) => document.querySelectorAll('svg image').length === n && !document.querySelector('svg g.card path.pending'), ids.length, { timeout: 30_000 });
  assert.ok(most <= 4, `${most} pictures were in flight at once; four at most`);
  assert.deepEqual(asked.lists, ['?size=200', '?size=200'], 'the list is one page, asked again once after its refusal');
  assert.equal(asked.records.size, 0, `${asked.records.size} pictures read their own record; the list brings every address`);
  assert.equal(asked.bytes.get(bytesRefused), 2, 'a picture refused 429 is asked again once');
  assert.deepEqual(failures, []);
});

test('chromium: pictures refused by the address\'s budget, which no picture can read a time from, are all drawn in the end, a few at a time', async (t) => {
  // As a board of hundreds of pictures meets the server: every download is anonymous and counts
  // against one bucket of the client's address (level `credential`), refused 429 once it is spent.
  // Here it holds 4 and gains 1 a second of the page's clock, and its refusal names no time. For
  // the first four minutes another tab at the same address spends every token, as a board opened a
  // second time within the minute meets it: long enough that the picture asked after each pause
  // (1, 2, 4 … 60 s) is refused more than six times. The page's clock is run a second at a time,
  // so the rests pass without the walk waiting them out.
  const store = mediaStore();
  const ids = Array.from({ length: 40 }, (_, i) => `01a0e2e0-0000-7000-8000-0000000e${String(i).padStart(4, '0')}`);
  // Typed as JPEGs, as above: every download counted here is the picture's own.
  for (const [i, id] of ids.entries()) store.objects.set(id, { name: `q${i}.jpg`, type: 'image/jpeg', size: PNG.length, bytes: PNG, ready: true, placed: true });
  const elements = ids.map((id, i) => ({ id: `q${i}`, kind: 'IMAGE', x: (i % 10) * 120, y: Math.floor(i / 10) * 100, width: 100, height: 80, media_id: id }));
  const bucket = { tokens: 4, at: undefined, spentUntil: undefined };
  let inFlight = 0;
  let most = 0;
  const refused = new Map();
  const media = {
    ...store,
    async answer(route, path, method) {
      const bytes = /^\/media\/([^/:]+):content$/.exec(path);
      if (method !== 'GET' || !bytes || !ids.includes(bytes[1])) return store.answer(route, path, method);
      inFlight += 1;
      most = Math.max(most, inFlight);
      try {
        const now = await route.request().frame().page().evaluate(() => Date.now());
        bucket.spentUntil ??= now + 240_000;
        bucket.tokens = now < bucket.spentUntil ? 0 : Math.min(4, bucket.tokens + ((now - Math.max(bucket.at, bucket.spentUntil)) / 1000));
        bucket.at = now;
        if (bucket.tokens < 1) {
          refused.set(bytes[1], (refused.get(bytes[1]) ?? 0) + 1);
          return await route.fulfill({
            status: 429, contentType: 'application/problem+json',
            body: JSON.stringify({ status: 429, code: 'rate_limited', detail_code: 'access.rate_limit_exceeded', params: { level: 'credential' } }),
          });
        }
        bucket.tokens -= 1;
        return await store.answer(route, path, method);
      } finally {
        inFlight -= 1;
      }
    },
  };
  const { page, context, failures } = await open(await sharedChromium(t), { elements, media, clock: true });
  t.after(() => context.close());
  const isAllDrawn = () => page.evaluate((n) => document.querySelectorAll('svg image').length === n && !document.querySelector('svg g.card path.pending'), ids.length);
  // Twenty minutes of the page's clock: far more than forty pictures at one a second and their rests.
  // All drawn is all drawn five seconds later too: a picture refused meanwhile goes back to its place.
  for (let second = 0; second < 1200; second += 1) {
    if (await isAllDrawn()) {
      await page.clock.runFor(5000);
      if (await isAllDrawn()) break;
    }
    await page.clock.runFor(1000);
  }
  assert.ok(await isAllDrawn(), `${await page.locator('svg image').count()} of ${ids.length} pictures were drawn; a refused picture is tried again while it is on the board`);
  assert.ok([...refused.values()].some((n) => n > 6), 'the walk models a picture refused more often than the old six tries');
  assert.ok(most <= 4, `${most} pictures were asked for at once; four at most`);
  const asked = [...refused.values()].reduce((sum, n) => sum + n, 0);
  assert.ok(asked <= 60, `the spent budget was asked ${asked} times; after a refusal one picture is asked for a pause`);
  assert.deepEqual(failures, []);
});

test('chromium: a picture whose file the scanner still holds is read again after a pause that grows, and drawn once it is ready', async (t) => {
  const store = mediaStore();
  const id = '01a0e2e0-0000-7000-8000-0000000f0001';
  store.objects.set(id, { name: 'held.png', type: 'image/png', size: PNG.length, bytes: PNG, ready: true, placed: true });
  const elements = [{ id: 'h0', kind: 'IMAGE', x: 0, y: 0, width: 100, height: 80, media_id: id }];
  let isHeld = true;
  // When each read arrived; the fifth read lets the walk go on.
  const reads = [];
  let fifth;
  const fiveReads = new Promise((resolve) => (fifth = resolve));
  const media = {
    ...store,
    async answer(route, path, method) {
      store.objects.get(id).status = isHeld ? 'PENDING_SCAN' : undefined;
      if (method === 'GET' && path === `/media/${id}`) {
        reads.push(Date.now());
        if (reads.length === 5) fifth();
        if (isHeld) {
          return route.fulfill({ json: { id, usage: 'ATTACHMENT', status: 'PENDING_SCAN', file_name: 'held.png', content_type: 'image/png', size: PNG.length, ref_count: 1, created_by: ACCOUNT.id, created_at: '2026-12-02T09:00:00Z' } });
        }
      }
      return store.answer(route, path, method);
    },
  };
  const { page, context, failures } = await open(await sharedChromium(t), { elements, media });
  t.after(() => context.close());
  await Promise.race([fiveReads, new Promise((resolve) => page.waitForEvent('close', { timeout: 30_000 }).catch(resolve))]);
  const gaps = reads.slice(1).map((at, i) => at - reads[i]);
  assert.ok(reads.length >= 5, `the held record was read ${reads.length} times in 30 seconds; it is read again while it is held`);
  assert.ok(gaps.every((gap, i) => gap >= 300 && (i === 0 || gap >= gaps[i - 1] * 0.9)), `the pauses between reads (${gaps.join(', ')} ms) do not grow`);
  assert.ok(reads.filter((at) => at - reads[0] <= 10_000).length <= 7, 'a held record is read at most seven times in ten seconds');
  isHeld = false;
  await page.waitForFunction((m) => [...document.querySelectorAll('svg image')].some((image) => image.getAttribute('href')?.includes(m)), id, { timeout: 20_000 });
  assert.deepEqual(failures, []);
});
