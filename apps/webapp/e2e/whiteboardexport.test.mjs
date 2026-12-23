// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A board taken out (specification-client.md §9.2-§9.6, §15.2): UC-CNV-03 checks 2, 7, 8, 9, 12, 14 and 15.
// The export pane's SVG, PNG and PDF carry the board's picture in its own encoding and, opened in
// a browser that holds no session, show it; a picture or a PDF's first page whose bytes cannot be
// read is named in the pane and drawn as its place and name; words with characters XML does not
// allow still make a picture; a PDF of every frame has a page per frame in the frames' order; the
// part, the scale and the background change the file and are kept on the device, and the pane
// keeps them while the board's choice changes; a picture too large to draw says so; the package
// holds the native document and the files' bytes under their hashes, and the SVG the board it was
// drawn from (what checks 10 and 11 need from the screen; the server's reading back,
// convertWhiteboardFile, is a later stage and not walked here); the notes as values come from the
// native export, after the drawing is saved; copy as picture puts a PNG on the clipboard and says
// when another person's covered note shows without its words (D-24); a bold run is drawn in the
// board's own face, and without it the picture is saved and says so. An SVG on Light or Dark draws
// the plate a see-through picture stands on in that light, and one on None draws none
// (UC-CNV-03 check 15).
// Mouse; Chromium.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';
import { crc32, deflateSync } from 'node:zlib';

import { values } from '@hubtask/design-system';

import { sharedChromium } from './browser.mjs';
import { choose, chosenValue, offeredOptions } from './choose.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, plateArt, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000e2e1';
const RED = '01a0e2e0-0000-7000-8000-0000000e2001';
const LOST = '01a0e2e0-0000-7000-8000-0000000e2002';
const PLAN = '01a0e2e0-0000-7000-8000-0000000e2003';
const GONE = '01a0e2e0-0000-7000-8000-0000000e2004';

/** A PDF of one page with a word on it. */
const PLAN_PDF = (() => {
  const stream = 'BT /F1 96 Tf 150 450 Td (Plan) Tj ET';
  const objects = ['', '<< /Type /Catalog /Pages 2 0 R >>', '<< /Type /Pages /Kids [4 0 R] /Count 1 >>', '<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>',
    '<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R >> >> /Contents 5 0 R >>', `<< /Length ${stream.length} >>\nstream\n${stream}\nendstream`];
  let out = '%PDF-1.4\n';
  const offsets = [];
  for (let k = 1; k < objects.length; k += 1) { offsets[k] = out.length; out += `${k} 0 obj\n${objects[k]}\nendobj\n`; }
  const xref = out.length;
  out += `xref\n0 ${objects.length}\n0000000000 65535 f \n${offsets.slice(1).map((o) => `${String(o).padStart(10, '0')} 00000 n \n`).join('')}`;
  out += `trailer\n<< /Size ${objects.length} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`;
  return Buffer.from(out, 'latin1');
})();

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

const boardOf = (elements, writable = true, background = 'DOTS', colour = 'DEFAULT') => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background, background_color: colour, element_count: elements.length, elements, writable, trashed_at: null,
  scene_bytes: JSON.stringify(elements).length, file_count: 1, created_by: ACCOUNT.id, created_at: '2026-12-02T09:00:00Z',
  updated_by: OTHER.id, updated_at: '2026-12-02T09:00:00Z', version: 1, scene_version: 2,
});
const later = new Date(Date.now() + 10 * 60_000).toISOString();
const recordOf = (id, name, size, type = 'image/png') => ({
  id, usage: 'ATTACHMENT', status: 'READY', file_name: name, content_type: type, size, ref_count: 1, created_by: ACCOUNT.id, created_at: '2026-12-02T09:00:00Z',
  download: { url: `${served.origin}/api/v1/media/${id}:content?token=down`, method: 'GET', expires_at: later },
});

/**
 * The board open in a writer's tab, a reader's where `writable` is false; `lost` names uploads whose bytes never arrive, as a storage
 * that refuses the page's read (a walk may delete from it); `held` holds an upload's bytes until
 * the walk calls `release`; after `refuseSaves` every save is refused as too large. The server's
 * export answers the scene last saved; a file named `GONE` has no record. `files` answers further
 * uploads, each its name, type and bytes.
 */
async function open(browser, { elements = ELEMENTS, lost = [], held = [], width = 1440, height = 900, limits = {}, routes, writable = true, background = 'DOTS', colour = 'DEFAULT', files = {} } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height);
  const asked = [];
  let refusesSave = false;
  let saved = elements;
  let release;
  const holding = new Promise((resolve) => { release = resolve; });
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
      const named = new Set(saved.flatMap((e) => (e.media_id ? [e.media_id] : [])));
      return route.fulfill({ json: {
        format: 'hubtask.whiteboard', version: 2, title: 'Retro', exported_at: '2026-12-02T10:00:00Z', elements: saved,
        files: [
          { media_id: RED, name: 'rot.png', content_type: 'image/png', byte_size: RED_PNG.length }, { media_id: LOST, name: 'verloren.png', content_type: 'image/png', byte_size: 64 },
          { media_id: PLAN, name: 'plan.pdf', content_type: 'application/pdf', byte_size: PLAN_PDF.length },
        ].filter((f) => named.has(f.media_id)),
      } });
    }
    if (path === `/whiteboards/${BOARD_ID}` && method === 'PATCH') {
      asked.push(['save', request.postDataJSON().elements]);
      if (refusesSave) {
        return route.fulfill({ status: 422, contentType: 'application/problem+json', body: JSON.stringify({
          type: 'about:blank', title: 'validation.failed', status: 422, code: 'validation.failed', detail_code: 'whiteboards.scene_too_large',
          params: { maximum: '4194304', size: '4200311' }, field_errors: [{ path: '/elements', code: 'whiteboards.scene_too_large' }],
        }) });
      }
      saved = request.postDataJSON().elements ?? saved;
      return route.fulfill({ json: boardOf(saved, true, background, colour) });
    }
    if (path === `/whiteboards/${BOARD_ID}`) return route.fulfill({ json: boardOf(elements, writable, background, colour) });
    if (path === `/whiteboards/${BOARD_ID}/comments`) return route.fulfill({ json: { data: [] } });
    if (path === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, limits: { ...MANIFEST.limits, ...limits }, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(path)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    const own = /^\/media\/([^/:]+)(:content)?$/.exec(path);
    if (own && files[own[1]]) {
      const file = files[own[1]];
      return own[2] ? route.fulfill({ status: 200, contentType: file.type, body: file.bytes }) : route.fulfill({ json: recordOf(own[1], file.name, file.bytes.length, file.type) });
    }
    if (path === `/media/${RED}`) return route.fulfill({ json: recordOf(RED, 'rot.png', RED_PNG.length) });
    if (path === `/media/${LOST}`) return route.fulfill({ json: recordOf(LOST, 'verloren.png', 64) });
    if (path === `/media/${GONE}`) {
      return route.fulfill({ status: 404, contentType: 'application/problem+json', body: JSON.stringify({ type: 'about:blank', title: 'media.not_found', status: 404, code: 'media.not_found', params: {} }) });
    }
    if (path === `/media/${PLAN}`) return route.fulfill({ json: recordOf(PLAN, 'plan.pdf', PLAN_PDF.length, 'application/pdf') });
    const bytes = /^\/media\/([^/:]+):content$/.exec(path);
    if (bytes) {
      asked.push(['bytes', bytes[1]]);
      if (lost.includes(bytes[1])) return route.abort('failed');
      if (held.includes(bytes[1])) await holding;
      // A storage that answers a generic type: the picture keeps the type its upload names.
      return route.fulfill({ status: 200, contentType: 'application/octet-stream', body: bytes[1] === PLAN ? PLAN_PDF : RED_PNG });
    }
    return stub(route);
  });
  // A walk's own answers, asked before the shared ones.
  if (routes) await routes(page);
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.waitFor({ timeout: 20_000 });
  await page.waitForFunction((word) => document.querySelector('[data-board-status]')?.textContent.includes(word), writable ? 'Saved' : 'Read only', { timeout: 10_000 });
  return { page, context, failures, canvas, asked, release, refuseSaves: () => { refusesSave = true; } };
}

/** The point on the screen of a point on the board. */
const screenOf = (page, x, y) => page.getByRole('application').evaluate((svg, [bx, by]) => {
  const [vx, vy, vw] = svg.getAttribute('viewBox').split(/\s+/u).map(Number);
  const rect = svg.getBoundingClientRect();
  const zoom = rect.width / vw;
  return { x: rect.x + (bx - vx) * zoom, y: rect.y + (by - vy) * zoom };
}, [x, y]);

/** The export button in the pane's foot. */
const exportButton = (pane) => pane.getByRole('button', { name: /^Export (PNG|SVG|PDF|package|CSV)/ });

/** Opens the export pane from the board's menu. */
async function openPane(page) {
  await page.locator('[data-board-menu]').first().click();
  await page.getByRole('menuitem', { name: 'Export…' }).click();
  const pane = page.getByRole('complementary', { name: 'Export' });
  await pane.waitFor();
  return pane;
}

/** Chooses the options as a person does and presses the pane's primary act; answers the saved file's name and bytes. */
async function save(page, pane, { what, format, scale, background } = {}) {
  if (what) await choose(pane.getByLabel('What'), { label: what });
  if (format) await pane.getByRole('radio', { name: format }).check();
  if (scale) await pane.getByRole('radio', { name: scale, exact: true }).click();
  if (background) await pane.getByRole('radio', { name: background, exact: true }).click();
  const downloading = page.waitForEvent('download', { timeout: 20_000 });
  await exportButton(pane).click();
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

test('chromium: an SVG, a PNG and a PDF of the board carry its picture in its own encoding, open without a session and show it (UC-CNV-03 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, asked } = await open(browser);
  const pane = await openPane(page);

  const svg = await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×', background: 'Light' });
  assert.equal(svg.name, 'Retro.svg');
  const markup = svg.bytes.toString('utf8');
  const hrefs = [...markup.matchAll(/href="([^"]*)"/gu)].map((m) => m[1]);
  assert.ok(hrefs.length >= 1 && hrefs.every((href) => href.startsWith('data:')), `every address inside the file: ${hrefs.map((h) => h.slice(0, 40)).join(', ')}`);
  assert.doesNotMatch(markup, /token=|\/api\/v1\//u, 'no address that needs a session');
  assert.match(markup, new RegExp(`<image href="data:image/png;base64,${RED_PNG.toString('base64').replaceAll('+', '\\+')}" data-hubtask-id="p1"`), 'the picture\'s own bytes, a PNG kept a PNG, typed as its upload says though the storage answered a generic type');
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

// decisions.md D-35: a page's and a board's card in a picture are drawn as the board draws them.
test('chromium: an SVG draws a page\'s card with its glyph and a board\'s with its glyph and how many objects it holds, without the open mark (UC-CNV-03 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const PAGE = '01a0e2e0-0000-7000-8000-00000000e0a2';
  const OTHER_BOARD = '01a0e2e0-0000-7000-8000-00000000e0a3';
  const cards = [
    { id: 'cp', kind: 'CARD', x: 0, y: 0, width: 260, height: 52, target: { kind: 'PAGE', id: PAGE } },
    { id: 'cb', kind: 'CARD', x: 320, y: 0, width: 260, height: 76, target: { kind: 'WHITEBOARD', id: OTHER_BOARD } },
  ];
  const { page, context, failures } = await open(browser, { elements: cards, routes: async (ctx) => {
    await ctx.route('**/api/v1/references:resolve', (route) => route.fulfill({ json: { data: [
      { kind: 'PAGE', id: PAGE, anchor: null, available: true, title: 'Team rituals', icon: null, hub_id: HUB.id },
      { kind: 'WHITEBOARD', id: OTHER_BOARD, anchor: null, available: true, title: 'Roadmap 2027', element_count: 38, hub_id: HUB.id },
    ] } }));
  } });
  t.after(() => context.close());
  await page.getByRole('application').locator('g.card[data-id="cb"] text.count').filter({ hasText: '38 objects' }).waitFor({ timeout: 10_000 });
  const pane = await openPane(page);
  const svg = (await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×', background: 'Light' })).bytes.toString('utf8');
  assert.match(svg, />Team rituals<\/text>/u);
  assert.match(svg, />Roadmap 2027<\/text>/u);
  assert.match(svg, />38 objects<\/text>/u, 'the board\'s card counts its objects');
  // The pages' and the boards' glyphs on their tiles, as their icons' own elements.
  assert.equal((svg.match(/<svg x="[\d.-]+" y="[\d.-]+" width="14" height="14" viewBox="0 0 24 24"/gu) ?? []).length, 2, 'a glyph on each card\'s tile');
  assert.doesNotMatch(svg, /<a[\s>]/u, 'a link in the picture');
  assert.deepEqual(failures, []);
});

test('chromium: an SVG breaks a card\'s long word as the board does: no card\'s words run past its edge (UC-CNV-03 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const PAGE = '01a0e2e0-0000-7000-8000-00000000e0a4';
  const ENTRY = '01a0e2e0-0000-7000-8000-00000000e0a5';
  const word = 'A'.repeat(200);
  const cards = [
    { id: 'cp', kind: 'CARD', x: 0, y: 0, width: 260, height: 52, target: { kind: 'PAGE', id: PAGE } },
    { id: 'ce', kind: 'CARD', x: 0, y: 100, width: 260, height: 112, target: { kind: 'ENTRY', id: ENTRY } },
  ];
  const { page, context, failures } = await open(browser, { elements: cards, routes: async (ctx) => {
    await ctx.route('**/api/v1/references:resolve', (route) => route.fulfill({ json: { data: [
      { kind: 'PAGE', id: PAGE, anchor: null, available: true, title: word, icon: null, hub_id: HUB.id },
      {
        kind: 'ENTRY', id: ENTRY, anchor: null, available: true, title: word, key: 'TAMA-7', number: 7, level: 'TASK', entry_type: 'task', completed: false,
        archived: false, collection_id: HUB.id, status_name: 'Open', status_category: 'TODO', start_at: null, due_at: null,
      },
    ] } }));
  } });
  t.after(() => context.close());
  await page.getByRole('application').locator('g.card[data-id="ce"]').getByText('TAMA-7').waitFor({ timeout: 10_000 });
  const pane = await openPane(page);
  const svg = (await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×', background: 'Light' })).bytes.toString('utf8');
  // The picture drawn in this page, each of its words measured where it stands on the board.
  const ends = await page.evaluate((source) => {
    const holder = document.createElement('div');
    holder.append(new DOMParser().parseFromString(source, 'image/svg+xml').documentElement);
    document.body.append(holder);
    const found = [...holder.querySelectorAll('text')].filter((text) => /A{3}/u.test(text.textContent ?? '')).map((text) => {
      const box = text.getBBox();
      return { words: text.textContent, right: box.x + box.width };
    });
    holder.remove();
    return found;
  }, svg);
  assert.ok(ends.length >= 2, `the cards' titles are drawn: ${JSON.stringify(ends)}`);
  for (const end of ends) assert.ok(end.right <= 260, `words run past the card's edge to ${end.right}: ${end.words.slice(0, 12)}…`);
  assert.ok(ends.every((end) => end.words.length < 200) && ends.some((end) => end.words.endsWith('…')), 'the long word is broken and cut with an ellipsis');
  assert.deepEqual(failures, []);
});

test('chromium: a ticked entry card keeps its tick in a writer\'s picture and has none in a reader\'s, as their boards draw it (UC-CNV-03 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const ENTRY = '01a0e2e0-0000-7000-8000-00000000e0a6';
  const cards = [{ id: 'ce', kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: ENTRY } }];
  const routes = async (ctx) => {
    await ctx.route('**/api/v1/references:resolve', (route) => route.fulfill({ json: { data: [{
      kind: 'ENTRY', id: ENTRY, anchor: null, available: true, title: 'Book the room', key: 'TAMA-8', number: 8, level: 'TASK', entry_type: 'task', completed: true,
      archived: false, collection_id: HUB.id, status_name: 'Done', status_category: 'DONE', start_at: null, due_at: null,
    }] } }));
  };
  for (const writable of [true, false]) {
    const { page, context, failures } = await open(browser, { elements: cards, routes, writable });
    const card = page.getByRole('application').locator('g.card[data-id="ce"]');
    await card.getByText('TAMA-8').waitFor({ timeout: 10_000 });
    assert.equal(await card.getByRole('checkbox').count(), writable ? 1 : 0, 'the board draws the tick only for a writer');
    const pane = await openPane(page);
    const svg = (await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×', background: 'Light' })).bytes.toString('utf8');
    assert.match(svg, /text-decoration="line-through"[^>]*>Book the room</u, 'the ticked card\'s words are struck through for both');
    // The tick as the board's check box draws it: a stroke, not a character of a font.
    assert.equal(/<path d="M[\d.]+ [\d.]+l3\.5 3\.5 7-7"/u.test(svg), writable, writable ? 'the writer\'s picture lost the tick' : 'the reader\'s picture draws a tick the board does not');
    assert.deepEqual(failures, []);
    await context.close();
  }
});

test('chromium: a picture made before the names of the people on its cards are read waits for them: an entry card keeps its person\'s initials (UC-CNV-03 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const ENTRY = '01a0e2e0-0000-7000-8000-00000000e0a7';
  const cards = [{ id: 'ce', kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: ENTRY } }];
  let release;
  const names = new Promise((resolve) => { release = resolve; });
  const { page, context, failures } = await open(browser, { elements: cards, routes: async (ctx) => {
    await ctx.route('**/api/v1/references:resolve', (route) => route.fulfill({ json: { data: [{
      kind: 'ENTRY', id: ENTRY, anchor: null, available: true, title: 'Book the room', key: 'TAMA-9', number: 9, level: 'TASK', entry_type: 'task', completed: false,
      archived: false, collection_id: HUB.id, assignee_id: OTHER.id, status_name: 'To do', status_category: 'TODO', start_at: null, due_at: null,
    }] } }));
    // The names are read once the walk lets them, as on a slow or busy server.
    await ctx.route('**/api/v1/accounts:resolve', async (route) => { await names; return route.fallback(); });
    await ctx.route(`**/api/v1/accounts/${OTHER.id}`, async (route) => { await names; return route.fallback(); });
  } });
  // The names let go before the context closes, also when the walk fails.
  t.after(async () => {
    release();
    await context.close();
  });
  await page.getByRole('application').locator('g.card[data-id="ce"]').getByText('TAMA-9').waitFor({ timeout: 10_000 });
  const pane = await openPane(page);
  await choose(pane.getByLabel('What'), { label: 'The whole whiteboard' });
  await pane.getByRole('radio', { name: 'SVG' }).check();
  const downloading = page.waitForEvent('download', { timeout: 20_000 });
  await exportButton(pane).click();
  await Promise.race([downloading, pane.locator('[aria-busy="true"]').waitFor()]);
  release();
  const svg = (await readFile(await (await downloading).path())).toString('utf8');
  assert.match(svg, />Book the room<\/text>/u);
  assert.match(svg, />ML<\/text>/u, 'the card in the picture has no initials of its person');
  assert.deepEqual(failures, []);
});

// Offline the names cannot come: their reads would fail and be asked again for about 15 s.
for (const when of ['before the export', 'while the export waits for the names']) {
  test(`chromium: a picture made offline does not wait for names that cannot come: gone offline ${when}, it is saved at once without the unknown person's initials (UC-CNV-03 check 2)`, async (t) => {
    const browser = await sharedChromium(t);
    const ENTRY = '01a0e2e0-0000-7000-8000-00000000e0a8';
    const cards = [{ id: 'ce', kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: ENTRY } }];
    let release;
    const names = new Promise((resolve) => { release = resolve; });
    const { page, context, failures } = await open(browser, { elements: cards, routes: async (ctx) => {
      await ctx.route('**/api/v1/references:resolve', (route) => route.fulfill({ json: { data: [{
        kind: 'ENTRY', id: ENTRY, anchor: null, available: true, title: 'Book the hall', key: 'TAMA-10', number: 10, level: 'TASK', entry_type: 'task', completed: false,
        archived: false, collection_id: HUB.id, assignee_id: OTHER.id, status_name: 'To do', status_category: 'TODO', start_at: null, due_at: null,
      }] } }));
      // The names' read is never answered while the walk runs.
      await ctx.route('**/api/v1/accounts:resolve', async (route) => { await names; return route.fallback(); });
      await ctx.route(`**/api/v1/accounts/${OTHER.id}`, async (route) => { await names; return route.fallback(); });
    } });
    t.after(async () => {
      release();
      await context.close();
    });
    await page.getByRole('application').locator('g.card[data-id="ce"]').getByText('TAMA-10').waitFor({ timeout: 10_000 });
    const pane = await openPane(page);
    await choose(pane.getByLabel('What'), { label: 'The whole whiteboard' });
    await pane.getByRole('radio', { name: 'SVG' }).check();
    const offline = async () => {
      await context.setOffline(true);
      await page.waitForFunction(() => navigator.onLine === false);
    };
    if (when === 'before the export') await offline();
    const downloading = page.waitForEvent('download', { timeout: 10_000 });
    await exportButton(pane).click();
    if (when !== 'before the export') {
      await pane.locator('[aria-busy="true"]').waitFor();
      await offline();
    }
    const svg = (await readFile(await (await downloading).path())).toString('utf8');
    assert.match(svg, />Book the hall<\/text>/u);
    assert.doesNotMatch(svg, />ML<\/text>/u, 'initials of a name never read');
    assert.deepEqual(failures.filter((f) => !/Failed to fetch|net::|faces-|dynamically imported/u.test(f)), []);
  });
}

test('chromium: a picture whose bytes cannot be read is named in the open pane, not in a toast over it, and drawn as its place and name; the pane holds its fullest state without scrolling (UC-CNV-03 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const lostPicture = { id: 'p2', kind: 'IMAGE', x: 300, y: 400, width: 200, height: 200, media_id: LOST };
  const { page, failures } = await open(browser, { elements: [...ELEMENTS, lostPicture], lost: [LOST] });
  const pane = await openPane(page);
  const svg = await save(page, pane, { format: 'SVG' });
  const markup = svg.bytes.toString('utf8');
  assert.doesNotMatch(markup, /data-hubtask-id="p2"/u, 'no picture where its bytes did not come');
  assert.match(markup, />verloren\.png<\/text>/u, 'its name stands in its place');
  assert.match(markup, /data-hubtask-id="p1"/u, 'the readable picture is in');
  await pane.getByText('1 picture could not be included:').waitFor();
  assert.ok(await pane.getByText('verloren.png. Its place and name stand where it was. The storage did not release them, or the connection failed.').isVisible(), 'the pane keeps it in view');
  assert.equal(await page.getByText('1 picture could not be included:').count(), 1, 'no toast over the pane that says it already');
  // The scene's fullest state: the note, every frame as a PDF and its hint, at 1440 × 900.
  await choose(pane.getByLabel('What'), { label: 'Every frame · 2' });
  await pane.getByRole('radio', { name: 'PDF' }).check();
  await pane.getByText('Each frame becomes a page of the PDF, in the order of the Frames pane.').waitFor();
  const scrolled = await pane.evaluate((aside) => [...aside.querySelectorAll('*')].filter((e) => /auto|scroll/u.test(getComputedStyle(e).overflowY) && e.scrollHeight > e.clientHeight + 1).map((e) => [e.scrollHeight, e.clientHeight]));
  assert.deepEqual(scrolled, [], 'nothing in the pane scrolls');
  assert.ok(await exportButton(pane).isVisible());
  assert.deepEqual(failures.filter((f) => !/Failed to fetch|net::/u.test(f)), []);
});

test('chromium: the SVG and the PNG of a board drawn with lines hold no pattern: the paper between the objects is one colour (UC-CNV-03 check 14)', async (t) => {
  const browser = await sharedChromium(t);
  const elements = [{ ...NOTE_A, x: 0, y: 0, width: 200, height: 160 }, { ...NOTE_B, x: 400, y: 300, width: 200, height: 160 }];
  const { page, failures, canvas } = await open(browser, { elements, background: 'LINES' });
  t.after(() => page.context().close());
  await canvas.locator('[data-board-background=LINES]').waitFor({ timeout: 10_000 });
  const pane = await openPane(page);
  const svg = await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×', background: 'Light' });
  const markup = svg.bytes.toString('utf8');
  assert.doesNotMatch(markup, /<pattern\b|data-board-background/u, 'the SVG draws the board\'s pattern');
  const png = await save(page, pane, { format: 'PNG' });
  // The objects span (0…600, 0…460) with a margin of 32; board x 300 to 340 and y 240 to 260 are
  // paper alone, crossed by the lines at x 300, 320, 340 and y 240, 260 had the pattern been drawn.
  const [width, height] = [664, 524];
  const shares = [];
  for (let x = 300; x <= 340; x += 1) shares.push([(x + 32 + 0.5) / width, (250 + 32 + 0.5) / height]);
  for (let y = 236; y <= 264; y += 1) shares.push([(310 + 32 + 0.5) / width, (y + 32 + 0.5) / height]);
  const shown = await pixelOf(browser, 'image/png', png.bytes, shares);
  assert.deepEqual([shown.width, shown.height], [width, height]);
  const colours = new Set(shown.at.map((rgba) => rgba.join(',')));
  assert.equal(colours.size, 1, `the paper between the objects holds ${colours.size} colours: ${[...colours].join(' ')}`);
  assert.deepEqual(failures, []);
});

test('chromium: an Amber board\'s SVG on Light is drawn on amber.100, its frame\'s field too, on Dark on amber.1000, on None on nothing; a Default board\'s on the surface (UC-CNV-03 check 14)', async (t) => {
  const browser = await sharedChromium(t);
  const elements = [FRAME_A, NOTE_A];
  const ground = (markup) => /<\/defs><rect x="[^"]+" y="[^"]+" width="[^"]+" height="[^"]+" fill="([^"]+)"\/>/u.exec(markup)?.[1];
  const field = (markup) => /<path [^>]*fill="([^"]+)" fill-opacity="[^"]+"/u.exec(markup)?.[1];
  const amber = await open(browser, { elements, colour: 'AMBER' });
  t.after(() => amber.page.context().close());
  const pane = await openPane(amber.page);
  const light = (await save(amber.page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×', background: 'Light' })).bytes.toString('utf8');
  assert.equal(ground(light)?.toLowerCase(), values.light.board.paper.amber.toLowerCase(), 'the light export is not on Amber\'s light tone');
  assert.equal(field(light)?.toLowerCase(), values.light.board.paper.amber.toLowerCase(), 'the frame\'s field is not the board\'s colour');
  const dark = (await save(amber.page, pane, { background: 'Dark' })).bytes.toString('utf8');
  assert.equal(ground(dark)?.toLowerCase(), values.dark.board.paper.amber.toLowerCase(), 'the dark export is not on Amber\'s dark tone');
  assert.equal(field(dark)?.toLowerCase(), values.dark.board.paper.amber.toLowerCase());
  const none = (await save(amber.page, pane, { background: 'None' })).bytes.toString('utf8');
  assert.equal(ground(none), undefined, 'None draws a ground');
  assert.equal(field(none)?.toLowerCase(), values.light.bg.canvas.toLowerCase(), 'None\'s frame field is not as before');
  for (const markup of [light, dark, none]) assert.doesNotMatch(markup, /<pattern\b|data-board-background/u);
  assert.deepEqual(amber.failures, []);

  const plain = await open(browser, { elements });
  t.after(() => plain.page.context().close());
  const paneOfPlain = await openPane(plain.page);
  const plainLight = (await save(plain.page, paneOfPlain, { what: 'The whole whiteboard', format: 'SVG', scale: '1×', background: 'Light' })).bytes.toString('utf8');
  assert.equal(ground(plainLight)?.toLowerCase(), values.light.bg.surface.toLowerCase(), 'a Default board\'s light export left the surface');
  const plainDark = (await save(plain.page, paneOfPlain, { background: 'Dark' })).bytes.toString('utf8');
  assert.equal(ground(plainDark)?.toLowerCase(), values.dark.bg.surface.toLowerCase(), 'a Default board\'s dark export left the surface');
  assert.deepEqual(plain.failures, []);
});

test('chromium: an SVG on Dark draws the dark plate before the dark line art and none before the light art or the photo; on Light the reverse; on None none (UC-CNV-03 check 15)', async (t) => {
  const browser = await sharedChromium(t);
  const art = await plateArt(browser);
  const [DARK_ART, LIGHT_ART, PHOTO] = ['01a0e2e0-0000-7000-8000-0000000e2011', '01a0e2e0-0000-7000-8000-0000000e2012', '01a0e2e0-0000-7000-8000-0000000e2013'];
  const elements = [
    { id: 'da', kind: 'IMAGE', x: 0, y: 0, width: 160, height: 160, media_id: DARK_ART },
    { id: 'la', kind: 'IMAGE', x: 200, y: 0, width: 160, height: 160, media_id: LIGHT_ART },
    { id: 'ph', kind: 'IMAGE', x: 400, y: 0, width: 160, height: 160, media_id: PHOTO },
  ];
  const files = {
    [DARK_ART]: { name: 'dark.png', type: 'image/png', bytes: art.dark },
    [LIGHT_ART]: { name: 'light.png', type: 'image/png', bytes: art.light },
    [PHOTO]: { name: 'photo.jpg', type: 'image/jpeg', bytes: art.photo },
  };
  const { page, failures, canvas } = await open(browser, { elements, files });
  t.after(() => page.context().close());
  await canvas.locator(`image[href*="${PHOTO}"]`).waitFor({ timeout: 10_000 });
  const pane = await openPane(page);
  for (const [background, plated, theme] of [['Dark', 'da', 'dark'], ['Light', 'la', 'light'], ['None', undefined, undefined]]) {
    const markup = (await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×', background })).bytes.toString('utf8');
    // A plate is the rect of the picture's box just before its image.
    const plates = [...markup.matchAll(/<rect x="(-?[\d.]+)" y="(-?[\d.]+)" width="160" height="160" rx="[\d.]+" fill="([^"]+)"\/><image [^>]*data-hubtask-id="([^"]+)"/gu)]
      .map((m) => [m[4], m[3], `${m[1]},${m[2]}`]);
    const box = (id) => { const e = elements.find((each) => each.id === id); return `${e.x},${e.y}`; };
    assert.deepEqual(plates, plated ? [[plated, values[theme].board.picturePlate, box(plated)]] : [], `the SVG on ${background} draws plates ${JSON.stringify(plates)}`);
    assert.equal((markup.match(/<image /gu) ?? []).length, 3, `the SVG on ${background} does not draw the three pictures`);
  }
  assert.deepEqual(failures, []);
});

test('chromium: a PDF of every frame has one page per frame, in the frames\' order (UC-CNV-03 check 9)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures } = await open(browser);
  const pane = await openPane(page);
  await choose(pane.getByLabel('What'), { label: 'Every frame · 2' });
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
  assert.deepEqual((await offeredOptions(what)).map((option) => [option.label, option.isDisabled]), [
    ['The whole whiteboard', false], ['The chosen frame — No frame is chosen.', true], ['The chosen objects — Nothing is chosen.', true], ['Every frame · 2', false],
  ], 'what can be exported now, and why not');
  // Escape closes the open list alone: the pane around it stays (layers.ts).
  assert.equal(await pane.isVisible(), true, 'Escape in the list closed the pane too');
  // The format's mark is a round dot, as wide as it is high.
  const mark = await pane.getByRole('radio', { name: 'PDF' }).evaluate((input) => { const box = input.nextElementSibling.getBoundingClientRect(); return [box.width, box.height]; });
  assert.equal(mark[0], mark[1], `the mark is round: ${mark}`);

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
  assert.equal(await chosenValue(pane.getByLabel('What')), 'frame', 'a chosen frame is what the pane offers first');
  const frame = await save(page, pane, { format: 'SVG' });
  const board = carried(frame.bytes.toString('utf8'));
  assert.deepEqual(board.elements.map((e) => e.id).sort(), ['fb', 'nb'], 'the frame and what it holds');

  // The chosen objects at 2×: the note alone, twice its size with its margin.
  const note = await screenOf(page, 200, 150);
  await page.mouse.click(note.x, note.y);
  const chosen = await save(page, pane, { what: 'The chosen objects', format: 'PNG', scale: '2×', background: 'Light' });
  const two = await pixelOf(browser, 'image/png', chosen.bytes, [[0.5, 0.5]]);
  assert.deepEqual([two.width, two.height], [(360 + 64) * 2, (260 + 64) * 2], 'the chosen note at twice its size');

  // A package and the notes hold no picture: scale and background say so and choose nothing.
  await pane.getByRole('radio', { name: 'Notes as CSV' }).check();
  for (const name of ['1×', '2×', '4×', 'Light', 'Dark', 'None']) assert.equal(await pane.getByRole('radio', { name, exact: true }).getAttribute('aria-disabled'), 'true', `${name} is unavailable for the notes`);
  await pane.getByRole('radio', { name: 'PNG' }).check();
  assert.equal(await pane.getByRole('radio', { name: '2×', exact: true }).getAttribute('aria-disabled'), null);

  // Kept on this device: a new tab opens the pane on the format, scale and background chosen last.
  await page.reload();
  await page.getByRole('application').waitFor();
  pane = await openPane(page);
  assert.ok(await pane.getByRole('radio', { name: 'PNG' }).isChecked());
  assert.equal(await pane.getByRole('radio', { name: '2×', exact: true }).getAttribute('aria-checked'), 'true');
  assert.equal(await pane.getByRole('radio', { name: 'Light', exact: true }).getAttribute('aria-checked'), 'true');
  assert.deepEqual(JSON.parse(await page.evaluate(() => localStorage.getItem('hubtask.board.export'))), { format: 'png', scale: 2, background: 'light' });
  assert.deepEqual(failures, []);
});

test('chromium: the package holds the native document and each file\'s bytes under its hash, as specification.md §2.9 lays the package out', async (t) => {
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
  const lastSaved = asked.filter(([kind]) => kind === 'save').at(-1)?.[1] ?? ELEMENTS;
  assert.deepEqual(document.elements, lastSaved, 'the board as last saved, in the order it was saved');
  assert.deepEqual(new Set(document.elements.map((e) => e.id)), new Set(ELEMENTS.map((e) => e.id)), 'the same objects as the board');
  assert.deepEqual(document.files, [{ media_id: RED, name: 'rot.png', content_type: 'image/png', byte_size: RED_PNG.length, path: `files/${sha}`, sha256: sha }]);
  assert.deepEqual(failures, []);
});

test('chromium: a package the installation could not read back is refused in the pane before any file is read, by the bounds the capabilities name', async (t) => {
  const browser = await sharedChromium(t);
  for (const limits of [{ max_package_entries: 1 }, { max_package_bytes: 100 }]) {
    const { page, failures, asked } = await open(browser, { limits });
    const pane = await openPane(page);
    await pane.getByRole('radio', { name: 'Hubtask package · .whiteboard.zip' }).check();
    let saved = false;
    page.on('download', () => { saved = true; });
    const before = asked.length;
    await exportButton(pane).click();
    const said = pane.getByRole('alert').filter({ hasText: 'The package is not saved.' });
    await said.waitFor();
    const text = await said.textContent();
    assert.match(text, limits.max_package_entries ? /at most 1 files, and this part holds 2\./ : /up to 100 B, and this part comes to /);
    assert.match(text, /Export a frame or the chosen objects, each as a package of its own\./);
    // The banner stands once the export has returned: nothing is saved after it.
    assert.equal(saved, false, 'nothing is saved');
    assert.deepEqual(asked.slice(before).filter(([kind]) => kind === 'bytes'), [], 'no file is read for the package');
    assert.ok(asked.slice(before).some(([kind]) => kind === 'export'), 'the refusal follows the native export\'s file records');
    assert.equal(await page.getByRole('status').filter({ hasText: 'The package is not saved.' }).count(), 0, 'no toast over the pane');
    assert.deepEqual(failures, []);
    await page.context().close();
  }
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

  // The chosen note alone keeps the frame that holds it, though the frame is not chosen.
  const note = await screenOf(page, 540, 150);
  await page.mouse.click(note.x, note.y);
  const chosen = await save(page, pane, { what: 'The chosen objects' });
  assert.equal(chosen.bytes.toString('utf8').slice(1), 'Words,Colour,Frame\r\n"Blau, ""zitiert""",Blue,Zweiter\r\n');
  assert.deepEqual(failures, []);
});

test('chromium: a note just put is in the notes as values: the drawing is saved before the server is asked (UC-CNV-03 check 12)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, asked, canvas } = await open(browser);
  const pane = await openPane(page);
  await choose(pane.getByLabel('What'), { label: 'The whole whiteboard' });
  await pane.getByRole('radio', { name: 'Notes as CSV' }).check();
  await canvas.focus();
  const inside = await screenOf(page, 60, 200);
  await page.mouse.move(inside.x, inside.y);
  await page.keyboard.press('n');
  const downloading = page.waitForEvent('download', { timeout: 20_000 });
  await exportButton(pane).click();
  const csv = await readFile(await (await downloading).path());
  // The saver may save the board as opened before the note is put (a scene stored in another
  // order than the board draws it is saved once in its own): the last save before the first
  // export is the one that has to hold the note.
  const firstExport = asked.findIndex(([kind]) => kind === 'export');
  const savedBefore = asked.slice(0, Math.max(firstExport, 0)).filter(([kind]) => kind === 'save').at(-1)?.[1] ?? [];
  assert.ok(firstExport > 0 && savedBefore.some((e) => e.kind === 'STICKY' && !ELEMENTS.some((o) => o.id === e.id)),
    `the drawing with the new note was saved before the server was asked: ${JSON.stringify(asked.map(([kind]) => kind))}`);
  assert.equal(csv.toString('utf8').slice(1).split('\r\n').filter(Boolean).length, 4, `the new note is a row: ${csv}`);
  assert.deepEqual(failures, []);
});

test('chromium: copy as picture puts the board as a PNG on the clipboard and changes nothing the device keeps', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
  const pane = await openPane(page);
  await choose(pane.getByLabel('What'), { label: 'The whole whiteboard' });
  await pane.getByRole('radio', { name: '1×', exact: true }).click();
  await save(page, pane, { format: 'SVG' });
  await pane.getByRole('button', { name: 'Copy as picture' }).click();
  await page.getByText('The picture is on the clipboard.').first().waitFor();
  assert.equal(JSON.parse(await page.evaluate(() => localStorage.getItem('hubtask.board.export'))).format, 'svg', 'copying keeps the format the device kept');
  const copied = await page.evaluate(async () => {
    const [item] = await navigator.clipboard.read();
    const blob = await item.getType('image/png');
    const bitmap = await createImageBitmap(blob);
    return { types: item.types, width: bitmap.width, height: bitmap.height };
  });
  assert.deepEqual(copied, { types: ['image/png'], width: 964, height: 664 });
  assert.deepEqual(failures, []);
});

// While the picture is drawn and written, *Copy as picture* says it is busy, as *Export* does.
test('chromium: copy as picture is busy until the picture is on the clipboard', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
  // The clipboard answers only once the walk lets it, as a slow picture would.
  await page.evaluate(() => {
    const write = navigator.clipboard.write.bind(navigator.clipboard);
    navigator.clipboard.write = (items) => new Promise((resolve, reject) => { window.letCopyGo = () => write(items).then(resolve, reject); });
  });
  const pane = await openPane(page);
  const copy = pane.getByRole('button', { name: 'Copy as picture' });
  await copy.click();
  await page.waitForFunction(() => typeof window.letCopyGo === 'function');
  assert.equal(await copy.getAttribute('aria-busy'), 'true', 'copying shows no busy sign');
  await page.evaluate(() => window.letCopyGo());
  await page.getByText('The picture is on the clipboard.').first().waitFor();
  await page.waitForFunction(() => document.querySelector('[aria-busy="true"]') === null);
  assert.deepEqual(failures, []);
});

test('chromium: copy as picture says that another person\'s covered note shows without its words, and says nothing of one\'s own (D-24)', async (t) => {
  const browser = await sharedChromium(t);
  const covered = (by) => ({ id: 'nc', kind: 'STICKY', x: 520, y: 400, width: 200, height: 160, text: 'Geheim', color_token: 'green', covered_by: by });
  const sentence = 'The picture is on the clipboard. Covered notes of others show without their words; copy again after Reveal to include them.';
  const announced = (page) => page.locator('.announcement[role="status"]');
  const copy = async (by) => {
    const opened = await open(browser, { elements: [...ELEMENTS, covered(by)] });
    await opened.context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
    const pane = await openPane(opened.page);
    await choose(pane.getByLabel('What'), { label: 'The whole whiteboard' });
    await pane.getByRole('button', { name: 'Copy as picture' }).click();
    return opened;
  };

  // Another person's note: one message confirms the copy and says what covering does to it, shown
  // and heard whole.
  const other = await copy(OTHER.id);
  t.after(() => other.context.close());
  await other.page.locator('.toast', { hasText: sentence }).waitFor();
  await announced(other.page).getByText(sentence, { exact: true }).waitFor();
  assert.equal(await other.page.locator('.toast', { hasText: 'Export again after Reveal' }).count(), 0, 'the export\'s sentence was said for a copy');
  const types = await other.page.evaluate(async () => (await navigator.clipboard.read())[0].types);
  assert.deepEqual(types, ['image/png'], 'the picture is not on the clipboard');
  assert.deepEqual(other.failures, []);

  // One's own covered note shows its words to oneself: the copy says nothing of it.
  const own = await copy(ACCOUNT.id);
  t.after(() => own.context.close());
  await announced(own.page).getByText('The picture is on the clipboard.', { exact: true }).waitFor();
  assert.equal(await own.page.getByText(sentence).count(), 0, 'one\'s own covered note was said to show without its words');
  assert.deepEqual(own.failures, []);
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

test('chromium: the pane keeps its choices while the board\'s choice changes, and one export runs at a time', async (t) => {
  const browser = await sharedChromium(t);
  // The picture typed as a JPEG, which has no see-through area: the board reads no bytes of it for
  // a plate, so every read counted here is an export's.
  const asJpeg = (page) => page.route(`**/api/v1/media/${RED}`, (route) => route.fulfill({ json: recordOf(RED, 'rot.jpg', RED_PNG.length, 'image/jpeg') }));
  const { page, failures, release, asked } = await open(browser, { held: [RED], routes: asJpeg });
  const pane = await openPane(page);
  await pane.getByRole('radio', { name: 'SVG' }).check();
  await pane.getByRole('radio', { name: '4×', exact: true }).click();
  const note = await screenOf(page, 200, 150);
  await page.mouse.click(note.x, note.y);
  assert.ok(await pane.getByRole('radio', { name: 'SVG' }).isChecked(), 'the format stands');
  assert.equal(await pane.getByRole('radio', { name: '4×', exact: true }).getAttribute('aria-checked'), 'true', 'the scale stands');

  const downloads = [];
  page.on('download', (download) => downloads.push(download));
  await choose(pane.getByLabel('What'), { label: 'The whole whiteboard' });
  const button = exportButton(pane);
  const before = asked.length;
  await button.click();
  await page.waitForFunction(() => document.querySelector('[aria-busy="true"]') !== null);
  const empty = await screenOf(page, 450, 650);
  await page.mouse.click(empty.x, empty.y);
  assert.equal(await button.getAttribute('aria-busy'), 'true', 'the button stays busy while the board\'s choice changes');
  assert.equal(await pane.getByRole('button', { name: 'Copy as picture' }).getAttribute('aria-disabled'), 'true', 'nothing else is made meanwhile');
  await button.click();
  release();
  await page.waitForEvent('download', { timeout: 20_000 });
  await page.waitForFunction(() => document.querySelector('[aria-busy="true"]') === null);
  // One export more: a second export the busy press had started saves its file and reads its picture before this one ends.
  await save(page, pane);
  assert.equal(downloads.length, 2, 'the busy press saved no file of its own');
  assert.equal(asked.slice(before).filter(([kind, id]) => kind === 'bytes' && id === RED).length, 2, 'the busy press read no picture of its own');
  assert.deepEqual(failures, []);
});

test('chromium: an export goes on while its pane is closed; opened again, the pane is busy with it and says what it could not carry', async (t) => {
  const browser = await sharedChromium(t);
  const gone = { ...PICTURE, id: 'p2', x: 300, media_id: LOST };
  const { page, failures, release } = await open(browser, { elements: [...ELEMENTS, gone], held: [RED], lost: [LOST] });
  let pane = await openPane(page);
  await choose(pane.getByLabel('What'), { label: 'The whole whiteboard' });
  await pane.getByRole('radio', { name: 'SVG' }).check();
  await exportButton(pane).click();
  await page.waitForFunction(() => document.querySelector('[aria-busy="true"]') !== null);
  await pane.getByRole('button', { name: 'Close' }).click();
  await pane.waitFor({ state: 'hidden' });
  pane = await openPane(page);
  assert.equal(await exportButton(pane).getAttribute('aria-busy'), 'true', 'the pane opens on the export under way');
  assert.equal(await pane.getByRole('button', { name: 'Copy as picture' }).getAttribute('aria-disabled'), 'true', 'and nothing else is made meanwhile');
  const downloading = page.waitForEvent('download', { timeout: 20_000 });
  release();
  const saved = await downloading;
  assert.equal(saved.suggestedFilename(), 'Retro.svg');
  await pane.getByText('1 picture could not be included:').waitFor();
  assert.ok(await pane.getByText(/included: verloren\.png\./u).isVisible(), 'the picture is named in the pane opened again');
  assert.equal(await page.locator('.toast').filter({ hasText: 'could not be included' }).count(), 0, 'no toast over the open pane');
  assert.deepEqual(failures.filter((f) => !/Failed to fetch|net::/u.test(f)), []);
});

test('chromium: where the clipboard refuses, the toast saves a PNG as the pane\'s export does, busy meanwhile, and the device keeps no format', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, release } = await open(browser, { held: [RED] });
  const pane = await openPane(page);
  await choose(pane.getByLabel('What'), { label: 'The whole whiteboard' });
  await page.evaluate(() => Object.defineProperty(navigator.clipboard, 'write', { value: () => Promise.reject(new DOMException('refused', 'NotAllowedError')) }));
  await pane.getByRole('button', { name: 'Copy as picture' }).click();
  const toast = page.locator('.toast').filter({ hasText: 'The picture could not be copied to the clipboard.' });
  await toast.waitFor();
  const downloading = page.waitForEvent('download', { timeout: 20_000 });
  await toast.getByRole('button', { name: 'Save as PNG' }).click();
  await page.waitForFunction(() => document.querySelector('[aria-busy="true"]') !== null);
  assert.equal(await exportButton(pane).getAttribute('aria-busy'), 'true', 'the pane\'s export is busy with it');
  assert.equal(await pane.getByRole('button', { name: 'Copy as picture' }).getAttribute('aria-disabled'), 'true', 'and nothing else is made meanwhile');
  release();
  assert.equal((await downloading).suggestedFilename(), 'Retro.png');
  await page.waitForFunction(() => document.querySelector('[aria-busy="true"]') === null);
  assert.equal(await page.evaluate(() => localStorage.getItem('hubtask.board.export')), null, 'copying keeps no choice, its PNG neither');
  assert.deepEqual(failures, []);
});

test('chromium: where the save before the notes as values is refused, nothing is exported, and the toast and the board give the save\'s reason', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, asked, canvas, refuseSaves } = await open(browser);
  refuseSaves();
  const pane = await openPane(page);
  await choose(pane.getByLabel('What'), { label: 'The whole whiteboard' });
  await pane.getByRole('radio', { name: 'Notes as CSV' }).check();
  const downloads = [];
  page.on('download', (download) => downloads.push(download));
  await canvas.focus();
  const inside = await screenOf(page, 60, 200);
  await page.mouse.move(inside.x, inside.y);
  await page.keyboard.press('n');
  const before = asked.length;
  await exportButton(pane).click();
  const toast = page.locator('.toast[data-tone=danger]');
  await toast.waitFor();
  assert.match(await toast.textContent(), /could not be saved, and the export would leave them out\. A whiteboard's objects may take at most 4\.2 MB; these take 6 kB more\. Nothing was exported/u);
  assert.ok(asked.slice(before).some(([kind]) => kind === 'save'), 'the save was asked');
  assert.ok(!asked.slice(before).some(([kind]) => kind === 'export'), 'the server\'s export was not asked');
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.trim() === 'Not saved');
  assert.match(await page.locator('[data-board-save-failed]').textContent(), /Saving failed\.\s*A whiteboard's objects may take at most 4\.2 MB; these take 6 kB more\./u, 'the board says the failed save as an ordinary one');
  assert.equal(downloads.length, 0, 'nothing saved');
  assert.deepEqual(failures.filter((f) => !/422/u.test(f)), []);
});

test('chromium: words holding a character XML does not allow still make an SVG and a PNG (UC-CNV-03 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const odd = { ...NOTE_A, text: 'Zeile\u000Bzwei' };
  const { page, failures } = await open(browser, { elements: [FRAME_A, odd] });
  const pane = await openPane(page);
  const svg = await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×' });
  const other = await browser.newPage();
  t.after(() => other.close());
  const parsed = await other.evaluate((markup) => {
    const document = new DOMParser().parseFromString(markup, 'image/svg+xml');
    return { broken: document.getElementsByTagName('parsererror').length, words: [...document.querySelectorAll('tspan')].map((span) => span.textContent).join(' ') };
  }, svg.bytes.toString('utf8'));
  assert.equal(parsed.broken, 0, 'the SVG is a document');
  assert.match(parsed.words, /Zeilezwei/u);
  const png = await save(page, pane, { format: 'PNG' });
  assert.equal(png.name, 'Retro.png');
  assert.deepEqual(failures, []);
});

test('chromium: a PDF card\'s first page that cannot be read is named, a later export reads it again, and the package reads each file once (UC-CNV-03 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const plan = { id: 'f1', kind: 'FILE', x: 0, y: 700, width: 240, height: 184, media_id: PLAN };
  const lost = [PLAN];
  const gone = { ...plan, id: 'f2', x: 300, media_id: GONE };
  const { page, failures, asked } = await open(browser, { elements: [...ELEMENTS, plan, gone], lost });
  const pane = await openPane(page);
  await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×' });
  await pane.getByText('2 files could not be read:').waitFor();
  assert.ok(await pane.getByText(/read: (plan\.pdf, Not available to you|Not available to you, plan\.pdf)\. Their cards stand without their first pages\./u).isVisible(), 'the PDF and the file without a record are named, their cards standing');

  lost.length = 0;
  const before = asked.length;
  const zip = await save(page, pane, { format: 'Hubtask package · .whiteboard.zip' });
  assert.equal(asked.slice(before).filter(([kind, id]) => kind === 'bytes' && id === PLAN).length, 1, 'the package reads the PDF once, not its page besides');
  const sha = createHash('sha256').update(PLAN_PDF).digest('hex');
  assert.deepEqual(unzip(zip.bytes).get(`files/${sha}`), PLAN_PDF);

  const again = await save(page, pane, { format: 'SVG' });
  assert.match(again.bytes.toString('utf8'), /<image href="data:image\/png;base64,[^"]+" x="72"/u, 'the first page is in');
  assert.equal(await pane.getByText('1 file could not be read:').count(), 1, 'the file without a record is still named');
  assert.equal(await pane.getByText(/plan\.pdf/u).count(), 0, 'the PDF is no longer named');
  assert.deepEqual(failures.filter((f) => !/Failed to fetch|net::/u.test(f)), []);
});

test('chromium: a picture too large to draw at the scale says so and names a smaller one; the SVG is saved', async (t) => {
  const browser = await sharedChromium(t);
  const far = { ...NOTE_B, id: 'far', x: 9000, y: 9000 };
  const { page, failures } = await open(browser, { elements: [NOTE_A, far] });
  const pane = await openPane(page);
  const downloads = [];
  page.on('download', (download) => downloads.push(download));
  await pane.getByRole('radio', { name: 'PNG' }).check();
  await pane.getByRole('radio', { name: '4×', exact: true }).click();
  await exportButton(pane).click();
  await page.getByText('The picture is too large to draw at 4×. Choose 1×, or save it as SVG.').first().waitFor();
  assert.equal(downloads.length, 0, 'nothing saved');
  await pane.getByRole('button', { name: 'Copy as picture' }).click();
  await page.getByText('The picture is too large to draw at 4×. Choose 1×.', { exact: true }).first().waitFor();
  const svg = await save(page, pane, { format: 'SVG' });
  assert.match(svg.bytes.toString('utf8'), /^<svg [^>]*width="37616" height="37216"/u, 'the SVG at 4×');
  assert.deepEqual(failures, []);
});

test('chromium: where the board\'s faces cannot be loaded, the picture is saved without them and the pane says so', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  await context.route(/\/assets\/faces-[^/]*\.js$/u, (route) => route.abort('internetdisconnected'));
  const pane = await openPane(page);
  const svg = await save(page, pane, { what: 'The whole whiteboard', format: 'SVG', scale: '1×' });
  assert.doesNotMatch(svg.bytes.toString('utf8'), /@font-face/u);
  await pane.getByText('The whiteboard\'s own type could not be included.').waitFor();
  assert.deepEqual(failures.filter((f) => !/Failed to fetch|net::|faces-|dynamically imported/u.test(f)), []);
});
