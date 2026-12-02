// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A board taken out (specification-client.md §9.2-§9.6, §15.2): UC-CNV-03 checks 7, 8, 9, 10, 11
// and 12. The export pane's SVG, PNG and PDF carry the board's picture in its own encoding and,
// opened in a browser that holds no session, show it; a picture whose bytes cannot be read is
// named in a toast and in the pane and drawn as its place and name; a PDF of every frame has a
// page per frame in the frames' order; the part, the scale and the background change the file and
// are kept on the device; the package holds the native document and the files' bytes under their
// hashes; the SVG carries the board it was drawn from; the notes as values come from the native
// export; copy as picture puts a PNG on the clipboard; a bold run is drawn in the board's own face.
// The server's reading back of the package and the SVG (convertWhiteboardFile) is not walked here.
// Mouse; Chromium.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';
import { crc32, deflateSync } from 'node:zlib';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000e2e1';
const RED = '01a0e2e0-0000-7000-8000-0000000e2001';
const LOST = '01a0e2e0-0000-7000-8000-0000000e2002';

/** A PNG of 4 × 4 red pixels. */
const RED_PNG = (() => {
  const chunk = (type, data) => {
    const body = Buffer.concat([Buffer.from(type, 'latin1'), data]);
    const out = Buffer.alloc(12 + data.length);
    out.writeUInt32BE(data.length, 0);
    body.copy(out, 4);
    out.writeUInt32BE(crc32(body), 8 + data.length);
    return out;
  };
  const head = Buffer.alloc(13);
  head.writeUInt32BE(4, 0); head.writeUInt32BE(4, 4); head[8] = 8; head[9] = 2;
  const rows = Buffer.concat(Array.from({ length: 4 }, () => Buffer.from([0, 255, 0, 0, 255, 0, 0, 255, 0, 0, 255, 0, 0])));
  return Buffer.concat([Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]), chunk('IHDR', head), chunk('IDAT', deflateSync(rows)), chunk('IEND', Buffer.alloc(0))]);
})();

const FRAME_A = { id: 'fa', kind: 'FRAME', x: 0, y: 0, width: 400, height: 300, text: 'Erster', slide: 2 };
const NOTE_A = { id: 'na', kind: 'STICKY', x: 20, y: 20, width: 360, height: 260, text: 'Ideen **sammeln** jetzt', color_token: 'amber' };
const FRAME_B = { id: 'fb', kind: 'FRAME', x: 500, y: 0, width: 400, height: 300, text: 'Zweiter', slide: 1 };
const NOTE_B = { id: 'nb', kind: 'STICKY', x: 520, y: 20, width: 360, height: 260, text: 'Blau, "zitiert"', color_token: 'blue' };
const PICTURE = { id: 'p1', kind: 'IMAGE', x: 0, y: 400, width: 200, height: 200, media_id: RED };
const ELEMENTS = [FRAME_A, NOTE_A, FRAME_B, NOTE_B, PICTURE];

const boardOf = (elements) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', element_count: elements.length, elements, writable: true, trashed_at: null,
  scene_bytes: JSON.stringify(elements).length, file_count: 1, created_by: ACCOUNT.id, created_at: '2026-12-02T09:00:00Z',
  updated_by: OTHER.id, updated_at: '2026-12-02T09:00:00Z', version: 1, scene_version: 2,
});
const later = new Date(Date.now() + 10 * 60_000).toISOString();
const recordOf = (id, name, size) => ({
  id, usage: 'ATTACHMENT', status: 'READY', file_name: name, content_type: 'image/png', size, ref_count: 1, created_by: ACCOUNT.id, created_at: '2026-12-02T09:00:00Z',
  download: { url: `${served.origin}/api/v1/media/${id}:content?token=down`, method: 'GET', expires_at: later },
});

/** The board open in a writer's tab; `lost` names uploads whose bytes never arrive, as a storage that refuses the page's read. */
async function open(browser, { elements = ELEMENTS, lost = [], width = 1440, height = 900 } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height);
  const asked = [];
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const method = request.method();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === `/whiteboards/${BOARD_ID}:export` && method === 'POST') {
      asked.push(['export', request.postDataJSON()]);
      const named = new Set(elements.flatMap((e) => (e.media_id ? [e.media_id] : [])));
      return route.fulfill({ json: {
        format: 'hubtask.whiteboard', version: 2, title: 'Retro', exported_at: '2026-12-02T10:00:00Z', elements,
        files: [{ media_id: RED, name: 'rot.png', content_type: 'image/png', byte_size: RED_PNG.length }, { media_id: LOST, name: 'verloren.png', content_type: 'image/png', byte_size: 64 }].filter((f) => named.has(f.media_id)),
      } });
    }
    if (path === `/whiteboards/${BOARD_ID}` && method === 'PATCH') return route.fulfill({ json: boardOf(request.postDataJSON().elements ?? elements) });
    if (path === `/whiteboards/${BOARD_ID}`) return route.fulfill({ json: boardOf(elements) });
    if (path === `/whiteboards/${BOARD_ID}/comments`) return route.fulfill({ json: { data: [] } });
    if (path === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(path)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (path === `/media/${RED}`) return route.fulfill({ json: recordOf(RED, 'rot.png', RED_PNG.length) });
    if (path === `/media/${LOST}`) return route.fulfill({ json: recordOf(LOST, 'verloren.png', 64) });
    const bytes = /^\/media\/([^/:]+):content$/.exec(path);
    if (bytes) {
      asked.push(['bytes', bytes[1]]);
      if (lost.includes(bytes[1])) return route.abort('failed');
      return route.fulfill({ status: 200, contentType: 'image/png', body: RED_PNG });
    }
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.waitFor({ timeout: 20_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), undefined, { timeout: 10_000 });
  return { page, context, failures, canvas, asked };
}

/** Opens the export pane from the board's menu. */
async function openPane(page) {
  await page.locator('[data-board-menu]').first().click();
  await page.getByRole('menuitem', { name: 'Export …' }).click();
  const pane = page.getByRole('complementary', { name: 'Export' });
  await pane.waitFor();
  return pane;
}

/** Chooses the options as a person does and presses the pane's primary act; answers the saved file's name and bytes. */
async function save(page, pane, { what, format, scale, background } = {}) {
  if (what) await pane.getByLabel('What').selectOption({ label: what });
  if (format) await pane.getByRole('radio', { name: format }).check();
  if (scale) await pane.getByRole('radio', { name: scale, exact: true }).click();
  if (background) await pane.getByRole('radio', { name: background, exact: true }).click();
  const downloading = page.waitForEvent('download', { timeout: 20_000 });
  await pane.locator('..').getByRole('button', { name: /^Export (PNG|SVG|PDF|package|CSV)$/ }).click();
  const download = await downloading;
  return { name: download.suggestedFilename(), bytes: await readFile(await download.path()) };
}

/** The colour at a share of a picture's width and height, opened in a browser that holds no session. */
async function pixelOf(browser, type, bytes, shares) {
  const page = await browser.newPage();
  try {
    return await page.evaluate(async ({ src, shares }) => {
      const image = new Image();
      await new Promise((resolve, reject) => { image.onload = resolve; image.onerror = reject; image.src = src; });
      const canvas = document.createElement('canvas');
      canvas.width = image.naturalWidth;
      canvas.height = image.naturalHeight;
      const context = canvas.getContext('2d');
      context.drawImage(image, 0, 0);
      return { width: image.naturalWidth, height: image.naturalHeight, at: shares.map(([x, y]) => [...context.getImageData(Math.floor(x * image.naturalWidth), Math.floor(y * image.naturalHeight), 1, 1).data]) };
    }, { src: `data:${type};base64,${bytes.toString('base64')}`, shares });
  } finally {
    await page.close();
  }
}

/** The JPEG pictures of a PDF's pages, in their order. */
function jpegsOf(pdf) {
  const text = pdf.toString('latin1');
  return [...text.matchAll(/\/Filter \/DCTDecode \/Length (\d+) >>\nstream\n/g)].map((m) => pdf.subarray(m.index + m[0].length, m.index + m[0].length + Number(m[1])));
}

/** A stored ZIP's entries, read by its central directory. */
function unzip(zip) {
  const end = zip.length - 22;
  assert.equal(zip.readUInt32LE(end), 0x06054b50, 'the package ends in its end record');
  const entries = new Map();
  let at = zip.readUInt32LE(end + 16);
  for (let i = 0; i < zip.readUInt16LE(end + 10); i += 1) {
    const size = zip.readUInt32LE(at + 20);
    const nameLength = zip.readUInt16LE(at + 28);
    const local = zip.readUInt32LE(at + 42);
    const name = zip.subarray(at + 46, at + 46 + nameLength).toString('utf8');
    const start = local + 30 + zip.readUInt16LE(local + 26);
    entries.set(name, zip.subarray(start, start + size));
    at += 46 + nameLength;
  }
  return entries;
}

/** The SVG's carried board, decoded. */
const carried = (svg) => JSON.parse(Buffer.from(/<hubtask-board xmlns="urn:hubtask:whiteboard" version="2">([^<]+)<\/hubtask-board>/u.exec(svg)?.[1] ?? '', 'base64').toString('utf8'));

const isRed = ([r, g, b]) => r > 200 && g < 60 && b < 60;

test('chromium: an SVG, a PNG and a PDF of the board carry its picture in its own encoding, open without a session and show it (UC-CNV-03 checks 7 and 11)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, asked } = await open(browser);
  const pane = await openPane(page);

  const svg = await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×', background: 'Light' });
  assert.equal(svg.name, 'Retro.svg');
  const markup = svg.bytes.toString('utf8');
  const hrefs = [...markup.matchAll(/href="([^"]*)"/gu)].map((m) => m[1]);
  assert.ok(hrefs.length >= 1 && hrefs.every((href) => href.startsWith('data:')), `every address inside the file: ${hrefs.map((h) => h.slice(0, 40)).join(', ')}`);
  assert.doesNotMatch(markup, /token=|\/api\/v1\//u, 'no address that needs a session');
  assert.match(markup, new RegExp(`<image href="data:image/png;base64,${RED_PNG.toString('base64').replaceAll('+', '\\+')}" data-hubtask-id="p1"`), 'the picture\'s own bytes, a PNG kept a PNG');
  assert.ok(asked.some(([kind, id]) => kind === 'bytes' && id === RED), 'the picture\'s bytes were read');
  // The board it was drawn from (specification.md §2.9), version 2, without files.
  const board = carried(markup);
  assert.equal(board.format, 'hubtask.whiteboard');
  assert.equal(board.version, 2);
  assert.equal(board.files, undefined);
  assert.deepEqual(board.elements.map((e) => e.id).sort(), ELEMENTS.map((e) => e.id).sort());
  assert.deepEqual(board.elements.find((e) => e.id === 'na'), NOTE_A, 'an object read back as it is stored');

  const png = await save(page, pane, { format: 'PNG' });
  assert.equal(png.name, 'Retro.png');
  // The picture's middle: board (100, 500) in a picture of the bounds (0…900, 0…600) with a margin of 32.
  const shown = await pixelOf(browser, 'image/png', png.bytes, [[132 / 964, 532 / 664]]);
  assert.deepEqual([shown.width, shown.height], [964, 664]);
  assert.ok(isRed(shown.at[0]), `the picture is drawn in the PNG: ${shown.at[0]}`);

  const pdf = await save(page, pane, { format: 'PDF' });
  assert.equal(pdf.name, 'Retro.pdf');
  const pages = jpegsOf(pdf.bytes);
  assert.equal(pages.length, 1, 'the whole board on one page');
  const drawn = await pixelOf(browser, 'image/jpeg', pages[0], [[132 / 964, 532 / 664]]);
  assert.ok(isRed(drawn.at[0]), `the picture is drawn in the PDF: ${drawn.at[0]}`);
  assert.equal(await pane.getByRole('alert').count(), 0, 'nothing said where every picture went in');
  assert.deepEqual(failures, []);
});

test('chromium: a picture whose bytes cannot be read is named in a toast and in the pane, and drawn as its place and name (UC-CNV-03 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const lostPicture = { id: 'p2', kind: 'IMAGE', x: 300, y: 400, width: 200, height: 200, media_id: LOST };
  const { page, failures } = await open(browser, { elements: [...ELEMENTS, lostPicture], lost: [LOST] });
  const pane = await openPane(page);
  const svg = await save(page, pane, { format: 'SVG' });
  const markup = svg.bytes.toString('utf8');
  assert.doesNotMatch(markup, /data-hubtask-id="p2"/u, 'no picture where its bytes did not come');
  assert.match(markup, />verloren\.png<\/text>/u, 'its name stands in its place');
  assert.match(markup, /data-hubtask-id="p1"/u, 'the readable picture is in');
  const said = '1 picture could not be included: verloren.png. Its place and name stand where it was. The storage did not allow this page to read them.';
  await page.getByText(said).first().waitFor();
  assert.ok(await pane.getByText('1 picture could not be included:').isVisible(), 'the pane keeps it in view');
  assert.ok(await pane.getByText('verloren.png. Its place and name stand where it was. The storage did not allow this page to read them.').isVisible());
  assert.deepEqual(failures.filter((f) => !/Failed to fetch|net::/u.test(f)), []);
});

test('chromium: a PDF of every frame has one page per frame, in the frames\' order (UC-CNV-03 check 9)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures } = await open(browser);
  const pane = await openPane(page);
  await pane.getByLabel('What').selectOption({ label: 'Every frame · 2' });
  await pane.getByRole('radio', { name: 'PDF' }).check();
  await pane.getByText('Each frame becomes a page of the PDF, in the order of the Frames pane.').waitFor();
  const pdf = await save(page, pane, { scale: '1×' });
  const text = pdf.bytes.toString('latin1');
  assert.match(text, /\/Type \/Pages \/Kids \[3 0 R 6 0 R\] \/Count 2/u, 'two pages');
  const pages = jpegsOf(pdf.bytes);
  assert.equal(pages.length, 2);
  // Each page is its frame's picture: the note fills its middle. "Zweiter" is slide 1, so it comes first.
  const [first, second] = await Promise.all(pages.map((jpeg) => pixelOf(browser, 'image/jpeg', jpeg, [[0.5, 0.5]])));
  const [r1, , b1] = first.at[0];
  const [r2, , b2] = second.at[0];
  assert.ok(b1 > r1, `the first page is the frame of slide 1, the blue note: ${first.at[0]}`);
  assert.ok(r2 > b2, `the second page is the frame of slide 2, the amber note: ${second.at[0]}`);
  assert.deepEqual([first.width, first.height], [464, 364], 'a frame\'s page is the frame with its margin');
  assert.deepEqual(failures, []);
});

test('chromium: the part, the scale and the background change what is saved, and are kept on this device (UC-CNV-03 check 8)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, canvas } = await open(browser);
  let pane = await openPane(page);
  const what = pane.getByLabel('What');
  assert.deepEqual(await what.locator('option').evaluateAll((options) => options.map((o) => [o.textContent.trim(), o.disabled])), [
    ['The whole whiteboard', false], ['The chosen frame', true], ['The chosen objects', true], ['Every frame · 2', false],
  ], 'what can be exported now');

  const four = await save(page, pane, { what: 'The whole whiteboard', format: 'PNG', scale: '4×', background: 'Dark' });
  const dark = await pixelOf(browser, 'image/png', four.bytes, [[0.005, 0.005]]);
  assert.deepEqual([dark.width, dark.height], [964 * 4, 664 * 4], 'four times the size');
  assert.ok(dark.at[0][0] < 80 && dark.at[0][3] === 255, `the paper dark: ${dark.at[0]}`);
  const none = await save(page, pane, { scale: '1×', background: 'None' });
  const clear = await pixelOf(browser, 'image/png', none.bytes, [[0.005, 0.005]]);
  assert.equal(clear.width, 964);
  assert.equal(clear.at[0][3], 0, 'no paper: the corner is transparent');

  // A frame chosen: the pane offers it, and what is saved is the frame and what it holds.
  await page.getByRole('button', { name: 'Close' }).first().click().catch(() => undefined);
  await canvas.focus();
  await page.keyboard.press('Escape');
  const at = await page.getByRole('application').evaluate((svg) => {
    const [vx, vy, vw] = svg.getAttribute('viewBox').split(/\s+/u).map(Number);
    const rect = svg.getBoundingClientRect();
    const zoom = rect.width / vw;
    return { x: rect.x + (550 - vx) * zoom, y: rect.y + (-8 - vy) * zoom };
  });
  await page.mouse.click(at.x, at.y);
  pane = await openPane(page);
  assert.equal(await pane.getByLabel('What').inputValue(), 'frame', 'a chosen frame is what the pane offers first');
  const frame = await save(page, pane, { format: 'SVG' });
  const board = carried(frame.bytes.toString('utf8'));
  assert.deepEqual(board.elements.map((e) => e.id).sort(), ['fb', 'nb'], 'the frame and what it holds');

  // Kept on this device: a new tab opens the pane on the format, scale and background chosen last.
  await page.reload();
  await page.getByRole('application').waitFor();
  pane = await openPane(page);
  assert.ok(await pane.getByRole('radio', { name: 'SVG' }).isChecked());
  assert.equal(await pane.getByRole('radio', { name: '1×', exact: true }).getAttribute('aria-checked'), 'true');
  assert.equal(await pane.getByRole('radio', { name: 'None', exact: true }).getAttribute('aria-checked'), 'true');
  assert.deepEqual(JSON.parse(await page.evaluate(() => localStorage.getItem('hubtask.board.export'))), { format: 'svg', scale: 1, background: 'none' });
  assert.deepEqual(failures, []);
});

test('chromium: the package holds the native document and each file\'s bytes under its hash (UC-CNV-03 check 10)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, asked } = await open(browser);
  const pane = await openPane(page);
  const saved = await save(page, pane, { what: 'The whole whiteboard', format: 'Hubtask package · .whiteboard.zip' });
  assert.equal(saved.name, 'Retro.whiteboard.zip');
  assert.deepEqual(asked.filter(([kind]) => kind === 'export'), [['export', {}]], 'the document is the server\'s native export');
  const entries = unzip(saved.bytes);
  const sha = createHash('sha256').update(RED_PNG).digest('hex');
  assert.deepEqual([...entries.keys()], ['hubtask-board.json', `files/${sha}`]);
  assert.deepEqual(entries.get(`files/${sha}`), RED_PNG, 'the picture\'s own bytes');
  const document = JSON.parse(entries.get('hubtask-board.json').toString('utf8'));
  assert.equal(document.version, 2);
  assert.deepEqual(document.elements, ELEMENTS, 'the same board');
  assert.deepEqual(document.files, [{ media_id: RED, name: 'rot.png', content_type: 'image/png', byte_size: RED_PNG.length, path: `files/${sha}`, sha256: sha }]);
  assert.deepEqual(failures, []);
});

test('chromium: the notes as values are the native export\'s notes, each with its words, colour and frame (UC-CNV-03 check 12)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, asked } = await open(browser);
  const pane = await openPane(page);
  const saved = await save(page, pane, { what: 'The whole whiteboard', format: 'Notes as CSV' });
  assert.equal(saved.name, 'Retro.csv');
  assert.ok(asked.some(([kind]) => kind === 'export'), 'read from the native export');
  const text = saved.bytes.toString('utf8');
  assert.ok(text.startsWith('﻿'), 'with a byte-order mark');
  assert.equal(text.slice(1), 'Words,Colour,Frame\r\nIdeen sammeln jetzt,Amber,Erster\r\n"Blau, ""zitiert""",Blue,Zweiter\r\n');
  assert.deepEqual(failures, []);
});

test('chromium: copy as picture puts the board as a PNG on the clipboard', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
  const pane = await openPane(page);
  await pane.getByLabel('What').selectOption({ label: 'The whole whiteboard' });
  await pane.getByRole('radio', { name: '1×', exact: true }).click();
  await pane.locator('..').getByRole('button', { name: 'Copy as picture' }).click();
  await page.getByText('The picture is on the clipboard.').first().waitFor();
  const copied = await page.evaluate(async () => {
    const [item] = await navigator.clipboard.read();
    const blob = await item.getType('image/png');
    const bitmap = await createImageBitmap(blob);
    return { types: item.types, width: bitmap.width, height: bitmap.height };
  });
  assert.deepEqual(copied, { types: ['image/png'], width: 964, height: 664 });
  assert.deepEqual(failures, []);
});

test('chromium: a bold run inside words keeps the board\'s own bold face in the export, wherever it is opened', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures } = await open(browser);
  const pane = await openPane(page);
  const svg = await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×' });
  const markup = svg.bytes.toString('utf8');
  assert.match(markup, /@font-face\{font-family:'IBM Plex Sans';font-style:normal;font-weight:100 700;src:url\(data:font\/woff2;base64,/u, 'the face inside the file');
  // Opened as its own document in a browser that holds no session and has no face of the app.
  const other = await browser.newPage();
  t.after(() => other.close());
  await other.setContent(markup);
  const drawn = await other.evaluate(async () => {
    await document.fonts.ready;
    const bold = [...document.querySelectorAll('tspan')].find((span) => span.textContent === 'sammeln');
    const after = bold.nextElementSibling;
    return {
      faces: [...document.fonts].filter((face) => face.family.replaceAll('"', '').replaceAll("'", '') === 'IBM Plex Sans' && face.status === 'loaded').length,
      weight: bold.getAttribute('font-weight'),
      end: bold.getEndPositionOfChar(bold.textContent.length - 1).x,
      next: after.getStartPositionOfChar(0).x,
    };
  });
  assert.ok(drawn.faces >= 1, 'the board\'s face is loaded from the file');
  assert.equal(drawn.weight, '600');
  assert.ok(drawn.end <= drawn.next + 0.5, `the bold run ends before the next word starts: ${drawn.end} against ${drawn.next}`);
  assert.deepEqual(failures, []);
});
