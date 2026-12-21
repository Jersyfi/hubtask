// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The import on the screen (specification-client.md §9.1, §15.2): UC-CNV-11 checks 1, 3, 5 and
// 10, UC-CNV-08 check 2.
// *Insert* › *Import…* opens the dialog, by the keyboard too; its first step offers the files
// Hubtask reads and the tools without an open file, and a tile and Next say its way; a file chosen
// is uploaded once as an import and read by the server, its objects drawn small with their number
// by kind and the report before anything is made; *Bring in* puts them on the open board as one
// step one undo takes back, the report kept in the pane; a picture and a PDF leave for the board's
// own placing; values read again as one note per row; a busy server said with Try again, which
// reads the upload again without sending its bytes; a confirmation the limiter refused for a second
// sent again by itself under its key with nothing said, and Cancel stopping it while it waits; one
// refused for longer than the app waits said with Try again, which asks the confirmation again
// under a new key without staging or sending again; a use case's own 429 said at once; a refusal
// said in the board's words; a file past the open board's room offers no *Bring in* and is made a
// new board; a file past what any board holds is refused with its numbers as the reader writes
// them; a reader is offered no *Import…*. A picture the file carried is placed before the put and
// drawn, on this board and on a new one, an office file placed as the board's own copy put naming
// the copy; values past a table's bounds are offered as notes; the
// report stays until its own pane is closed, and *Take back* says when nothing of the import is
// left. The files are the converter's own test files; what the server answers for them is stubbed,
// as every walk's answer is (e2e/AGENTS.md), and the conversion itself is proven against the server
// by test/integration/whiteboard_convert_test.go. Mouse and keyboard; Chromium.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { join, dirname } from 'node:path';

import { Board, Doc } from '@hubtask/whiteboard';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, signedIn, stub } from './fixture.mjs';
import { pdfOf } from './pdf.mjs';

const HERE = dirname(fileURLToPath(import.meta.url));
const DIST = join(HERE, '..', 'dist');
const TESTDATA = join(HERE, '..', '..', '..', 'infrastructure', 'boardfile', 'testdata');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000d1e1';
const MADE_ID = '01a0e2e0-0000-7000-8000-00000000d1e2';
const NOTE = { id: 'n1', kind: 'STICKY', x: -600, y: -400, width: 160, height: 120, text: 'Loose', color_token: 'amber' };
const boardOf = (id, elements, writable = true, title = 'Import') => ({
  id, hub_id: HUB.id, title, background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable, trashed_at: null,
  scene_bytes: JSON.stringify(elements).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-12-04T09:00:00Z',
  updated_by: OTHER.id, updated_at: '2026-12-04T09:00:00Z', version: 1, scene_version: 2,
});
/** A file of the converter's own tests, as the person chooses it. */
const fixture = (name, mimeType) => ({ name, mimeType, buffer: readFileSync(join(TESTDATA, name)) });

/** What the server answers for flow.drawio: two pages as frames, shapes, connectors, and the report. */
const shape = (id, x, y, text, extra = {}) => ({ id, kind: 'SHAPE', shape: 'RECTANGLE', x, y, width: 130, height: 52, text, ...extra });
const DRAWIO = {
  format: 'DRAWIO', title: 'Anmeldefluss', width: 880, height: 520, files: [],
  elements: [
    { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 420, height: 520, text: 'Page 1' },
    { id: 'f2', kind: 'FRAME', x: 460, y: 0, width: 420, height: 520, text: 'Page 2' },
    shape('s1', 140, 40, 'Start'), shape('s2', 140, 160, 'Offer a passkey'), shape('s3', 140, 280, 'Sign in'),
    shape('s4', 600, 40, 'Refused'), shape('s5', 600, 160, 'Offer a password'),
    { id: 'c1', kind: 'CONNECTOR', from: 's1', to: 's2', route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 },
    { id: 'c2', kind: 'CONNECTOR', from: 's2', to: 's3', route: 'ELBOW', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0, text: 'yes' },
  ],
  counts: [{ kind: 'SHAPE', count: 5 }, { kind: 'CONNECTOR', count: 2 }, { kind: 'FRAME', count: 2 }],
  report: {
    approximated: [{ code: 'outline_replaced', count: 2, sources: ['bpmn.task'] }, { code: 'route_points_dropped', count: 1 }, { code: 'page_as_frame', count: 2 }],
    left_out: [{ code: 'data_left_out', count: 1 }],
  },
};
const notesOf = (rows) => ({
  format: 'CSV', title: null, width: 400, height: 200, files: [],
  elements: rows.map((text, i) => ({ id: `cv${i + 1}`, kind: 'STICKY', x: i * 180, y: 0, width: 160, height: 120, text })),
  counts: [{ kind: 'STICKY', count: rows.length }], report: { approximated: [], left_out: [] },
});
const TABLE = {
  format: 'CSV', title: null, width: 320, height: 120, files: [],
  elements: [{ id: 'cv1', kind: 'TABLE', x: 0, y: 0, width: 320, height: 120, rows: 2, cols: 2, cells: [['name', 'votes'], ['Retro', '3']], col_widths: [160, 160], head: true }],
  counts: [{ kind: 'TABLE', count: 1 }], report: { approximated: [], left_out: [] },
};
const problem = (status, code, params = {}, requestId) => ({ status, contentType: 'application/problem+json', body: JSON.stringify({ status, code: status === 503 ? 'dependency_unavailable' : 'validation_failed', detail_code: code, params, ...(requestId ? { request_id: requestId } : {}) }) });
/** The server's answer while every reading slot stays taken (`ConvertWhiteboardFile.slot`). */
const BUSY = problem(503, 'whiteboards.convert_busy', { retry_after_seconds: '5' });
/** What the server answers for an Excalidraw drawing with one picture: the IMAGE names its stored upload. */
const PICTURED = {
  format: 'EXCALIDRAW', title: null, width: 320, height: 200,
  elements: [
    { id: 'p1', kind: 'IMAGE', x: 0, y: 0, width: 200, height: 160, media_id: 'PICTURE' },
    { id: 't1', kind: 'TEXT', x: 220, y: 60, width: 100, height: 40, text: 'Caption' },
  ],
  files: [{ media_id: 'PICTURE', element_ids: ['p1'], state: 'READY', placed: false }],
  counts: [{ kind: 'IMAGE', count: 1 }, { kind: 'TEXT', count: 1 }], report: { approximated: [], left_out: [] },
};

/**
 * The walk's server: uploads staged and confirmed, conversions answered by the file's name, the
 * board's placing and a board made. `convert` is the list of answers for each name, the last
 * repeated; every request that matters is written down in `sent`. A staging sent again under its
 * key answers the first one, as the server's idempotency record does; `refusing` answers the first
 * confirmations with `refusal`, the limiter's for a second unless named; `keys` holds each
 * confirmation's idempotency key. Bytes sent to a confirmed object are refused as the server refuses
 * them (`media.already_confirmed`). `working` stagings run on past the app's deadline: the first
 * answer never arrives, and the repeat under its key meets the request still running.
 */
function serverOf(convert = {}, { placing, copying, refusing = 0, refusal = limiterRefusal(1), working = 0 } = {}) {
  const sent = [];
  const keys = [];
  const objects = new Map();
  /** The staging answered for each idempotency key. */
  const staged = new Map();
  /** The keys whose first request still runs: their repeat is answered `idempotency.in_progress`. */
  const running = new Set();
  let refused = 0;
  const confirmed = new Set();
  const served = new Map();
  let next = 0;
  /** The picture a conversion stored as the caller's upload, made the first time an answer names it. */
  let picture;
  const stored = () => {
    if (!picture) {
      next += 1;
      picture = `01a0e2e0-0000-7000-8000-${String(next).padStart(12, '0')}`;
      objects.set(picture, { name: 'scan.png', type: 'image/png', size: 178, usage: 'ATTACHMENT' });
    }
    return picture;
  };
  const later = new Date(Date.now() + 10 * 60_000).toISOString();
  const recordOf = (id) => { const o = objects.get(id); return { id, usage: o.usage, status: 'READY', file_name: o.name, content_type: o.type, size: o.size, ref_count: 0, created_by: ACCOUNT.id, created_at: '2026-12-04T09:00:00Z' }; };
  /** The objects the last board made was made of: what it answers when it opens. */
  let made;
  return {
    sent,
    keys,
    get made() { return made; },
    async answer(route, path, method) {
      const request = route.request();
      if (path === '/media' && method === 'POST') {
        const body = request.postDataJSON();
        const key = request.headers()['idempotency-key'];
        if (running.delete(key)) {
          sent.push(['still working', body.file_name]);
          return route.fulfill({ status: 409, contentType: 'application/problem+json', body: JSON.stringify({ status: 409, code: 'conflict', detail_code: 'idempotency.in_progress' }) });
        }
        if (staged.has(key)) { sent.push(['staged again', body.file_name]); return route.fulfill({ status: 201, json: staged.get(key) }); }
        next += 1;
        const id = `01a0e2e0-0000-7000-8000-${String(next).padStart(12, '0')}`;
        objects.set(id, { name: body.file_name, type: body.content_type ?? 'application/octet-stream', size: body.size, usage: body.usage });
        sent.push(['stage', body.file_name, body.usage, ...(body.usage === 'IMPORT' ? [body.content_type] : [])]);
        const answer = { ...recordOf(id), status: 'PENDING', upload: { url: `${served.origin}/api/v1/media/${id}:content?token=up`, method: 'PUT', expires_at: later } };
        if (key) staged.set(key, answer);
        // A first attempt that runs on past the app's deadline: its answer never arrives, and the
        // repeat under the same key meets it still running; the one after, its stored answer.
        if (working > 0 && key) {
          working -= 1;
          running.add(key);
          return route.abort('timedout');
        }
        return route.fulfill({ status: 201, json: answer });
      }
      const bytes = /^\/media\/([^/:]+):content$/.exec(path);
      if (bytes && method === 'PUT' && confirmed.has(bytes[1])) { sent.push(['bytes refused', objects.get(bytes[1])?.name]); return route.fulfill({ status: 409, contentType: 'application/problem+json', body: JSON.stringify({ status: 409, code: 'conflict', detail_code: 'media.already_confirmed' }) }); }
      if (bytes && method === 'PUT') { sent.push(['bytes', objects.get(bytes[1])?.name]); return route.fulfill({ status: 204 }); }
      if (bytes) return route.fulfill({ status: 200, contentType: 'image/png', body: readFileSync(join(TESTDATA, 'small.png')) });
      const confirm = /^\/media\/([^/:]+):confirm$/.exec(path);
      if (confirm) keys.push(request.headers()['idempotency-key']);
      if (confirm && refused < refusing) {
        refused += 1;
        sent.push(['refused', objects.get(confirm[1])?.name]);
        return route.fulfill(refusal);
      }
      if (confirm) { confirmed.add(confirm[1]); sent.push(['confirm', objects.get(confirm[1])?.name]); return route.fulfill({ json: recordOf(confirm[1]) }); }
      const one = /^\/media\/([^/:]+)$/.exec(path);
      if (one && objects.has(one[1])) return route.fulfill({ json: { ...recordOf(one[1]), download: { url: `${served.origin}/api/v1/media/${one[1]}:content?token=down`, method: 'GET', expires_at: later } } });
      if (path === `/hubs/${HUB.id}/whiteboards:convert` && method === 'POST') {
        const body = request.postDataJSON();
        const name = objects.get(body.media_id)?.name;
        sent.push(['convert', name, body]);
        const answers = convert[name] ?? [problem(422, 'whiteboards.convert_format_unknown')];
        const k = served.get(name) ?? 0;
        served.set(name, k + 1);
        const given = answers[Math.min(k, answers.length - 1)];
        const answer = await (typeof given === 'function' ? given(body) : given);
        if (answer.status) return route.fulfill({ ...answer, headers: answer.status === 503 ? { 'Retry-After': '5' } : {} });
        const json = JSON.stringify(answer);
        return route.fulfill({ json: JSON.parse(json.includes('"PICTURE"') ? json.replaceAll('"PICTURE"', JSON.stringify(stored())) : json) });
      }
      const place = /^\/whiteboards\/([^/]+)\/media$/.exec(path);
      if (place && method === 'POST') {
        const { media_id: id } = request.postDataJSON();
        sent.push(['place', objects.get(id)?.name ?? id, place[1]]);
        if (placing) await placing(id);
        return route.fulfill({ json: { media_id: id, ...(copying ? { placed_media_id: copying(id, place[1]) } : {}) } });
      }
      if (path === `/hubs/${HUB.id}/whiteboards` && method === 'POST') {
        const body = request.postDataJSON();
        sent.push(['make', body.title, body.elements?.length ?? 0]);
        made = body.elements;
        return route.fulfill({ status: 201, json: boardOf(MADE_ID, body.elements ?? [], true, body.title) });
      }
      return false;
    },
  };
}

async function open(browser, { elements = [NOTE], writable = true, server = serverOf(), width = 1440, height = 900, made = [], locale = 'en', live, limits = {}, clock = false } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height);
  // Playwright's clock, where a walk moves the page's time on; it runs as the real one until then.
  if (clock) await page.clock.install();
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    if (live) { live.connect(ws); return; }
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const method = request.method();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    for (const [id, shown] of [[BOARD_ID, elements], [MADE_ID, server.made ?? made]]) {
      if (path === `/whiteboards/${id}` && method === 'PATCH') return route.fulfill({ json: boardOf(id, request.postDataJSON().elements ?? shown) });
      if (path === `/whiteboards/${id}`) return route.fulfill({ json: boardOf(id, shown, id === BOARD_ID ? writable : true, id === MADE_ID ? 'Anmeldefluss' : 'Import') });
      if (path === `/whiteboards/${id}/comments`) return route.fulfill({ json: { data: [] } });
    }
    if (path === '/accounts/me' && method === 'GET' && locale !== 'en') return route.fulfill({ json: { ...ACCOUNT, locale } });
    if (path === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, limits: { ...MANIFEST.limits, ...limits }, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(path)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if ((await server.answer(route, path, method)) === false) return stub(route);
    return undefined;
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.waitFor({ timeout: 20_000 });
  const status = locale === 'de' ? (writable ? 'Gespeichert' : 'Nur lesen') : writable ? 'Saved' : 'Read only';
  await page.waitForFunction((word) => document.querySelector('[data-board-status]')?.textContent.includes(word), status, { timeout: 10_000 });
  return { page, context, failures, canvas, server };
}

// The Yjs the board package draws with, as its own module: a second copy would not read its documents.
const Y = await import(pathToFileURL(createRequire(import.meta.resolve('@hubtask/whiteboard')).resolve('yjs').replace(/\.cjs$/, '.mjs')).href);

function varUint(n) {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
}
const syncOf = (kind, bytes) => Buffer.from([0, kind, ...varUint(bytes.length), ...bytes]);

/**
 * The live document the page meets someone else on: seeded with the board's objects; what the
 * other person does on `board` reaches the page, and the page's own updates are taken in.
 */
function liveOf(elements) {
  const doc = new Doc();
  const board = new Board(doc);
  board.seed(elements);
  const sockets = [];
  doc.on('update', (update, origin) => { if (origin !== 'page') for (const ws of sockets) ws.send(syncOf(2, update)); });
  return {
    board,
    connect(ws) {
      sockets.push(ws);
      ws.onMessage((message) => {
        const bytes = typeof message === 'string' ? Buffer.from(message) : message;
        if (bytes[0] !== 0 || (bytes[1] !== 1 && bytes[1] !== 2)) return;
        let at = 2;
        let length = 0;
        for (let shift = 1; ; shift *= 128) { const b = bytes[at++]; length += (b & 0x7f) * shift; if (b < 0x80) break; }
        Y.applyUpdate(doc, new Uint8Array(bytes.subarray(at, at + length)), 'page');
      });
      ws.send(syncOf(1, Y.encodeStateAsUpdate(doc)));
      ws.send(syncOf(0, Y.encodeStateVector(doc)));
    },
  };
}

/** Waits for a save whose scene the test accepts, registered before the act that causes it. */
function saveWhere(page, accepts) {
  return page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID) && accepts(request.postDataJSON().elements ?? []), { timeout: 20_000 });
}

/** Whether the dialog's title stands on one line in its bar: two lines are twice its line's height, less a rounding. */
const isOneLine = (dialog) => dialog.locator('h2').first().evaluate((h) => h.getBoundingClientRect().height < 1.5 * parseFloat(getComputedStyle(h).lineHeight));

/** *Insert* › *Import…*, by the mouse. */
/** The rate limiter's refusal as the server answers it (`presentation/rest/RateLimit.go`), naming its wait. */
function limiterRefusal(seconds) {
  return {
    status: 429, headers: { 'Retry-After': String(seconds) }, contentType: 'application/problem+json',
    body: JSON.stringify({ type: 'about:blank', title: 'rate_limited', status: 429, code: 'rate_limited', detail_code: 'access.rate_limit_exceeded', params: { level: 'credential' } }),
  };
}

/** Writes down every step the dialog shows, from now on: a step shown for one frame is kept too. */
async function watchSteps(page) {
  await page.evaluate(() => {
    window.importSteps = [];
    const note = () => {
      const step = document.querySelector('[data-board-import]')?.getAttribute('data-board-import');
      if (step && window.importSteps.at(-1) !== step) window.importSteps.push(step);
    };
    new MutationObserver(note).observe(document.body, { subtree: true, childList: true, attributes: true, attributeFilter: ['data-board-import'] });
  });
  return () => page.evaluate(() => window.importSteps);
}

async function openImport(page) {
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: /^Import…/u }).click();
  const dialog = page.getByRole('dialog', { name: 'Bring a whiteboard in' });
  await dialog.waitFor({ timeout: 5_000 });
  return dialog;
}

/**
 * What the page's one live region receives from here on: each sentence it is given, in order. A
 * region that receives a sentence is read; one inserted with its words already set is not.
 */
async function hearing(page) {
  await page.evaluate(() => {
    const region = document.querySelector('.announcement[role="status"]');
    window.heard = [];
    new MutationObserver(() => { const said = region.textContent.trim(); if (said) window.heard.push(said); }).observe(region, { childList: true, characterData: true, subtree: true });
  });
  return { said: () => page.evaluate(() => window.heard), count: (what) => page.evaluate((w) => window.heard.filter((s) => s === w).length, what) };
}

/** A file chosen in the dialog's upload field, as the walks of the other imports choose theirs. */
async function choose(page, dialog, file) {
  await dialog.locator('input[type="file"]').setInputFiles(file);
}

test('chromium: Import… reads a file, shows it small with its counts and report before anything is made, and puts it as one step one undo takes back (UC-CNV-11 checks 1 and 3)', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO] });
  const { page, context, failures, canvas } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  // By the keyboard: Insert opens its menu, the arrows reach Import…, Enter opens the dialog.
  await page.getByRole('button', { name: 'Insert' }).focus();
  await page.keyboard.press('Enter');
  const item = page.getByRole('menuitem', { name: /^Import…/u });
  await item.waitFor({ timeout: 5_000 });
  for (let i = 0; i < 12 && !(await item.evaluate((el) => el === document.activeElement)); i += 1) await page.keyboard.press('ArrowDown');
  await page.keyboard.press('Enter');
  const dialog = page.getByRole('dialog', { name: 'Bring a whiteboard in' });
  await dialog.waitFor({ timeout: 5_000 });
  // Step one: where the board comes from, the files Hubtask reads with what arrives, and the tools
  // without an open format with their honest way.
  const first = (await dialog.textContent()).replace(/\s+/gu, ' ');
  assert.match(first, /Files Hubtask reads.*draw\.io Shapes, connectors with their labels, one frame per page Compressed or not \.drawio \+1 \.xml/u);
  assert.match(first, /From a tool without an open file.*Another online whiteboard.*There: Export → PDF, one frame per page/u);
  assert.equal(await dialog.getByRole('radio').count(), 9, 'six files Hubtask reads and three tools');
  const heard = await hearing(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await dialog.locator('[data-board-import="preview"]').waitFor({ timeout: 10_000 });
  // Uploaded once as an import, read once by its upload, for no board: nothing is placed before Put.
  // Without a claimed type: the server knows the file by its content.
  assert.deepEqual(server.sent.filter(([what]) => what === 'stage'), [['stage', 'flow.drawio', 'IMPORT', null]]);
  const converts = server.sent.filter(([what]) => what === 'convert');
  assert.equal(converts.length, 1);
  assert.deepEqual(Object.keys(converts[0][2]), ['media_id']);
  const text = (await dialog.textContent()).replace(/\s+/gu, ' ');
  assert.match(text, /Recognised from its content: draw\.io/u);
  // The kind recognised and the counts by kind as chips under the drawing, then the report's three parts.
  const chips = (await dialog.locator('[data-board-import-chips]').innerText()).replace(/\s+/gu, ' ');
  assert.match(chips, /Recognised from its content: draw\.io 5 shapes 2 connectors 2 frames/u);
  assert.match(text, /Brought in · 9 5 shapes, 2 connectors, 2 frames\./u);
  assert.match(text, /Approximated · 5 2 outlines the whiteboard lacks became rectangles; their words stay\. bpmn\.task/u);
  assert.match(text, /1 connector lost its bends and runs by its route\./u);
  assert.match(text, /Left out · 1 1 object's own attributes or tags\./u);
  assert.match(text, /Nothing is made until you bring it in\./u);
  assert.equal(await dialog.locator('[data-board-import-preview] g, [data-board-import-preview] rect').count() > 0, true, 'the objects are drawn small');
  // Bring in: the nine objects on the board at once, in one save, the report in the pane.
  const saving = saveWhere(page, (all) => all.length === 10);
  await dialog.getByRole('button', { name: 'Bring in 9 objects' }).click();
  const put = (await saving).postDataJSON().elements;
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  const ids = new Set(put.map((e) => e.id));
  assert.equal(ids.size, 10);
  assert.ok(!ids.has('s1'), 'the objects get new identifiers');
  const connector = put.find((e) => e.kind === 'CONNECTOR' && e.text === 'yes');
  assert.ok(ids.has(connector.from) && ids.has(connector.to), 'connectors stay attached to the objects put');
  const pane = page.locator('[data-board-side]');
  await pane.getByText('Import · flow.drawio').waitFor({ timeout: 5_000 });
  assert.match((await pane.textContent()).replace(/\s+/gu, ' '), /9 objects onto this whiteboard.*Brought in · 9/u);
  await page.locator('[role="presentation"]', { hasText: '9 objects brought in.' }).waitFor({ timeout: 5_000 });
  // The preview's arrival is said once, not again when the import is brought in.
  assert.equal(await heard.count('9 objects read; the preview shows them.'), 1, `said: ${JSON.stringify(await heard.said())}`);
  // One undo takes the whole import back; the note that stood before stays.
  await canvas.focus();
  const undone = saveWhere(page, (all) => all.length === 1);
  await page.keyboard.press('ControlOrMeta+z');
  assert.deepEqual((await undone).postDataJSON().elements.map((e) => e.id), ['n1']);
  assert.deepEqual(failures, []);
});

/**
 * Brings the draw.io file in at a window's size and answers the imported objects' boxes on the
 * screen, once the view holds still, with the pane's and the message's boxes.
 */
async function importedAt(t, width, height) {
  const server = serverOf({ 'flow.drawio': [DRAWIO] });
  const { page, context, failures, canvas } = await open(await sharedChromium(t), { server, width, height });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await dialog.locator('[data-board-import="preview"]').waitFor({ timeout: 10_000 });
  const saving = saveWhere(page, (all) => all.length === 10);
  await dialog.getByRole('button', { name: 'Bring in 9 objects' }).click();
  const put = (await saving).postDataJSON().elements.filter((e) => e.id !== 'n1');
  await page.locator('[data-board-side]').getByText('Import · flow.drawio').waitFor({ timeout: 5_000 });
  const message = page.locator('[role="presentation"]', { hasText: '9 objects brought in.' });
  await message.waitFor({ timeout: 5_000 });
  // Each object's box on the screen, from its place on the board and the canvas's view, once the view holds still.
  const boxes = () => canvas.evaluate((svg, all) => {
    const [vx, vy, vw] = svg.getAttribute('viewBox').split(/\s+/u).map(Number);
    const rect = svg.getBoundingClientRect();
    const zoom = rect.width / vw;
    return all.map((e) => ({ id: e.id, left: rect.x + (e.x - vx) * zoom, top: rect.y + (e.y - vy) * zoom, right: rect.x + (e.x + e.width - vx) * zoom, bottom: rect.y + (e.y + e.height - vy) * zoom }));
  }, put.filter((e) => e.kind !== 'CONNECTOR'));
  let drawn = await boxes();
  for (let i = 0; i < 20 && JSON.stringify(drawn) !== JSON.stringify(await boxes()); i += 1) drawn = await boxes();
  const [, , vw] = (await canvas.getAttribute('viewBox')).split(/\s+/u).map(Number);
  t.diagnostic(`fitted at ${Math.round(((await canvas.boundingBox()).width / vw) * 100)} %`);
  return { failures, drawn, pane: await page.locator('[data-board-side]').boundingBox(), said: await message.boundingBox() };
}

/** Whether a box on the screen meets a bounding box. */
const meets = (a, b) => a.left < b.x + b.width && a.right > b.x && a.top < b.y + b.height && a.bottom > b.y;

// decisions.md D-32: on a tablet a large import is fitted whole in the room beside the pane, its
// message an edge of that room: no object lies under the pane or the message.
test('chromium 820 px: a large import lies wholly beside the import pane and above its message, none under either (§9.1)', async (t) => {
  const { failures, drawn, pane, said } = await importedAt(t, 820, 1180);
  assert.equal(drawn.length, 7, 'two frames and five shapes');
  const under = drawn.filter((each) => meets(each, pane) || meets(each, said)).map((each) => each.id);
  assert.deepEqual(under, [], 'objects lie under the pane or the message');
  assert.deepEqual(failures, []);
});

// In a low wide window the fit is bounded by the room's height, so the message's band is the edge
// the import would otherwise reach.
test('chromium 1440 × 560: a large import fitted by the room\'s height stands above its message, none under it (§9.1)', async (t) => {
  const { failures, drawn, pane, said } = await importedAt(t, 1440, 560);
  assert.equal(drawn.length, 7, 'two frames and five shapes');
  const under = drawn.filter((each) => meets(each, pane) || meets(each, said)).map((each) => each.id);
  assert.deepEqual(under, [], 'objects lie under the pane or the message');
  assert.ok(Math.max(...drawn.map((each) => each.bottom)) <= said.y, 'the import reaches below the message\'s top');
  assert.deepEqual(failures, []);
});

// decisions.md D-16: a toast's Undo takes back the act it names, wherever that act stands in the
// history; a later note and its words stay. A toast whose act Ctrl+Z took back closes.
test('chromium: the put\'s toast takes back the import after a later note, which stays; a toast whose act Ctrl+Z took closes', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO] });
  const { page, context, failures, canvas } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  const putting = saveWhere(page, (all) => all.length === 10);
  await dialog.getByRole('button', { name: 'Bring in 9 objects' }).click();
  const imported = new Set((await putting).postDataJSON().elements.map((e) => e.id).filter((id) => id !== 'n1'));
  const toastSaid = page.locator('[role="presentation"]', { hasText: '9 objects brought in.' });
  await toastSaid.first().waitFor({ timeout: 5_000 });
  // A note put by N and words typed into it, after the import.
  await canvas.focus();
  const typing = saveWhere(page, (all) => all.some((e) => e.kind === 'STICKY' && e.text === 'typed words'));
  await page.keyboard.press('n');
  const editor = page.getByRole('textbox', { name: 'Words' });
  await editor.waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  await page.keyboard.type('typed words');
  await page.keyboard.press('Escape');
  const typed = (await typing).postDataJSON().elements.find((e) => e.text === 'typed words');
  // The toast's Undo: the nine imported objects go, the typed note stays with its words.
  const undone = saveWhere(page, (all) => all.length === 2);
  await toastSaid.first().getByRole('button', { name: 'Undo' }).click();
  const left = (await undone).postDataJSON().elements;
  assert.deepEqual(left.map((e) => e.id).sort(), ['n1', typed.id].sort());
  assert.equal(left.find((e) => e.id === typed.id).text, 'typed words', 'the toast\'s Undo took the later words');
  assert.ok(left.every((e) => !imported.has(e.id)));
  // A removal's toast, its act then taken by Ctrl+Z: the toast closes, it would undo nothing.
  await canvas.locator(`g.object[data-id="${typed.id}"]`).click();
  const removing = saveWhere(page, (all) => all.length === 1);
  await page.keyboard.press('Delete');
  await removing;
  const removedSaid = page.locator('[role="presentation"]', { hasText: 'Taken off the whiteboard.' });
  await removedSaid.first().waitFor({ timeout: 5_000 });
  const back = saveWhere(page, (all) => all.length === 2);
  await page.keyboard.press('ControlOrMeta+z');
  await back;
  await removedSaid.first().waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual(failures, []);
});

// decisions.md D-16: one toast's Undo leaves every other toast whose act is still there open, and
// its Undo still takes that act back.
test('chromium: the put\'s toast taking back the import leaves a later removal\'s toast, whose Undo still brings the note back', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO] });
  const { page, context, failures, canvas } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  const putting = saveWhere(page, (all) => all.length === 10);
  await dialog.getByRole('button', { name: 'Bring in 9 objects' }).click();
  await putting;
  const toastSaid = page.locator('[role="presentation"]', { hasText: '9 objects brought in.' });
  await toastSaid.first().waitFor({ timeout: 5_000 });
  // A note put by N with words, then taken off: a second toast with its own Undo.
  await canvas.focus();
  const typing = saveWhere(page, (all) => all.some((e) => e.kind === 'STICKY' && e.text === 'kept words'));
  await page.keyboard.press('n');
  await page.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  await page.keyboard.type('kept words');
  await page.keyboard.press('Escape');
  const typed = (await typing).postDataJSON().elements.find((e) => e.text === 'kept words');
  await canvas.locator(`g.object[data-id="${typed.id}"]`).click();
  const removing = saveWhere(page, (all) => all.length === 10);
  await page.keyboard.press('Delete');
  await removing;
  const removedSaid = page.locator('[role="presentation"]', { hasText: 'Taken off the whiteboard.' });
  await removedSaid.first().waitFor({ timeout: 5_000 });
  // The put's toast takes the import back; the removal's toast stays.
  const undone = saveWhere(page, (all) => all.length === 1);
  await toastSaid.first().getByRole('button', { name: 'Undo' }).click();
  assert.deepEqual((await undone).postDataJSON().elements.map((e) => e.id), ['n1']);
  await toastSaid.first().waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await removedSaid.count(), 1, 'the removal\'s toast stays open');
  // Its Undo brings the note back with its words.
  const back = saveWhere(page, (all) => all.length === 2);
  await removedSaid.first().getByRole('button', { name: 'Undo' }).click();
  const returned = (await back).postDataJSON().elements.find((e) => e.id === typed.id);
  assert.equal(returned?.text, 'kept words');
  assert.deepEqual(failures, []);
});

// decisions.md D-16: an imported object moved and then the import taken back by the put's toast
// leaves the move nothing to undo, so Undo is no longer offered; Redo brings the move back.
test('chromium: after the put\'s toast takes back a moved import, Undo is no longer offered and Redo brings the move back', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO] });
  const { page, context, failures, canvas } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  const putting = saveWhere(page, (all) => all.length === 10);
  await dialog.getByRole('button', { name: 'Bring in 9 objects' }).click();
  const refused = (await putting).postDataJSON().elements.find((e) => e.text === 'Refused');
  const toastSaid = page.locator('[role="presentation"]', { hasText: '9 objects brought in.' });
  await toastSaid.first().waitFor({ timeout: 5_000 });
  const undo = page.getByRole('group', { name: 'Undo and redo' }).getByRole('button', { name: 'Undo' });
  // One imported shape moved by the keyboard.
  await canvas.locator(`g.object[data-id="${refused.id}"]`).click();
  const moving = saveWhere(page, (all) => all.some((e) => e.id === refused.id && e.x > refused.x));
  await page.keyboard.press('ArrowRight');
  const movedX = (await moving).postDataJSON().elements.find((e) => e.id === refused.id).x;
  assert.equal(await undo.getAttribute('aria-disabled'), null, 'the move is there to undo');
  // The toast's Undo takes the import back; the move touched only what went.
  const undone = saveWhere(page, (all) => all.length === 1);
  await toastSaid.first().getByRole('button', { name: 'Undo' }).click();
  await undone;
  await undo.and(page.locator('[aria-disabled="true"]')).waitFor({ timeout: 5_000 });
  // Redo brings the import back with the shape where it was moved to.
  const back = saveWhere(page, (all) => all.length === 10);
  await page.getByRole('group', { name: 'Undo and redo' }).getByRole('button', { name: 'Redo' }).click();
  assert.equal((await back).postDataJSON().elements.find((e) => e.id === refused.id).x, movedX);
  assert.deepEqual(failures, []);
});

test('chromium: a picture and a PDF chosen in the dialog are placed by the board, not converted (UC-CNV-11 check 1)', async (t) => {
  const server = serverOf();
  const { page, context, failures } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  const saving = saveWhere(page, (all) => all.some((e) => e.kind === 'IMAGE'));
  await choose(page, dialog, fixture('picture.png', 'image/png'));
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  await saving;
  assert.deepEqual(server.sent.filter(([what]) => what === 'stage'), [['stage', 'picture.png', 'ATTACHMENT']]);
  assert.equal(server.sent.filter(([what]) => what === 'convert').length, 0, 'a picture is not converted');
  // A PDF asks its small menu, as one dropped does (§8.4).
  const again = await openImport(page);
  await choose(page, again, { name: 'Brief.pdf', mimeType: 'application/pdf', buffer: Buffer.from(pdfOf(2), 'base64') });
  await again.waitFor({ state: 'detached', timeout: 5_000 });
  const menu = page.getByRole('menu', { name: 'Brief.pdf · 2 pages' });
  await menu.waitFor({ timeout: 10_000 });
  assert.equal(await menu.getByRole('menuitem').count() >= 2, true, 'as its card and as its pages');
  await page.keyboard.press('Escape');
  await menu.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(server.sent.filter(([what]) => what === 'convert').length, 0, 'a PDF is not converted');
  // An SVG is read by the server, and claims its type: passed through as a picture, it is stored as
  // what it claims, since its bytes sniff as text.
  const svg = await openImport(page);
  await choose(page, svg, fixture('picture.svg', 'image/svg+xml'));
  await svg.locator('[data-board-import="failed"]').waitFor({ timeout: 10_000 });
  assert.deepEqual(server.sent.filter(([what, name]) => what === 'stage' && name === 'picture.svg'), [['stage', 'picture.svg', 'IMPORT', 'image/svg+xml']]);
  assert.equal(server.sent.filter(([what]) => what === 'convert').length, 1);
  assert.deepEqual(failures, []);
});

test('chromium: values are read again as one note per row from the same upload', async (t) => {
  const server = serverOf({ 'values.csv': [(body) => (body.values_as === 'NOTE_PER_ROW' ? notesOf(['Retro', 'Plan']) : TABLE)] });
  const { page, context, failures } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('values.csv', 'text/csv'));
  await dialog.locator('[data-board-import="preview"]').waitFor({ timeout: 10_000 });
  assert.match(await dialog.textContent(), /1 table/u);
  await dialog.getByRole('radio', { name: 'One note per row' }).click();
  await dialog.getByText('2 notes', { exact: true }).waitFor({ timeout: 10_000 });
  const converts = server.sent.filter(([what]) => what === 'convert');
  assert.deepEqual(converts.map(([, , body]) => body.values_as ?? 'TABLE'), ['TABLE', 'NOTE_PER_ROW']);
  assert.equal(new Set(converts.map(([, , body]) => body.media_id)).size, 1, 'the same upload is read again');
  assert.equal(server.sent.filter(([what]) => what === 'stage').length, 1, 'the bytes are sent once');
  assert.deepEqual(failures, []);
});

test('chromium: a busy server is said with Try again, which reads the upload again; a refusal is said in the board\'s words, its reference folded', async (t) => {
  const server = serverOf({
    'flow.drawio': [BUSY, DRAWIO],
    'doctype.opml': [problem(422, 'whiteboards.convert_file_unsafe', {}, 'req-unsafe-1')],
  });
  const { page, context, failures } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await dialog.locator('[data-board-import="failed"]').waitFor({ timeout: 10_000 });
  assert.match(await dialog.textContent(), /Another file is being read on the server\. Try again in a few seconds\./u);
  await dialog.getByRole('button', { name: 'Try again' }).click();
  await dialog.locator('[data-board-import="preview"]').waitFor({ timeout: 10_000 });
  assert.equal(server.sent.filter(([what]) => what === 'convert').length, 2);
  assert.equal(server.sent.filter(([what]) => what === 'bytes').length, 1, 'Try again sends the bytes once');
  // Back to the file; a file the server refuses as unsafe says why and offers no Try again.
  await dialog.getByRole('button', { name: 'Back' }).click();
  await choose(page, dialog, fixture('doctype.opml', 'text/x-opml'));
  await dialog.locator('[data-board-import="failed"]').waitFor({ timeout: 10_000 });
  assert.match(await dialog.textContent(), /doctype\.opml could not be brought in.*declares a document type or entities/u);
  assert.equal(await dialog.getByRole('button', { name: 'Try again' }).count(), 0);
  // The person's own file refused: the sentence says what to do, the reference is behind the fold
  // (decisions.md D-11, user-experience.md §5.8) and in Help's details.
  const unsafe = dialog.locator('[data-board-import="failed"]');
  assert.doesNotMatch(await unsafe.innerText(), /Referen[cz]|req-unsafe-1/u);
  await unsafe.getByRole('button', { name: 'Details for support' }).click();
  assert.match(await unsafe.getByRole('region', { name: 'Details for support' }).innerText(), /req-unsafe-1/u);
  await dialog.getByRole('button', { name: 'Choose another file' }).click();
  await dialog.getByRole('button', { name: 'Choose a file' }).waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  await page.getByRole('button', { name: 'Help' }).first().click();
  const help = page.getByRole('dialog', { name: 'Help and shortcuts' });
  await help.getByRole('button', { name: 'Copy details' }).click();
  await page.getByText('Details copied').first().waitFor({ timeout: 5_000 });
  assert.match(await page.evaluate(() => navigator.clipboard.readText()), /^References: .*req-unsafe-1/mu);
  assert.deepEqual(failures, []);
});

test('chromium: a staging that runs on past the deadline fails, its repeat says the server still works on it, and Try again reads the finished staging under the same key', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO] }, { working: 1 });
  const { page, context, failures } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  const failed = dialog.locator('[data-board-import="failed"]');
  await failed.waitFor({ timeout: 10_000 });
  assert.doesNotMatch(await failed.innerText(), /still working/u, 'the first attempt failed on the way, not as still working');
  await dialog.getByRole('button', { name: 'Try again' }).click();
  await failed.getByText('The server is still working on this file.', { exact: false }).waitFor({ timeout: 10_000 });
  assert.match(await failed.innerText(), /The server is still working on this file\. Try again in a moment to get its answer\./u);
  assert.equal(await failed.getByRole('button', { name: 'Details for support' }).count(), 0, 'no refusal to report');
  await dialog.getByRole('button', { name: 'Try again' }).click();
  await dialog.locator('[data-board-import="preview"]').waitFor({ timeout: 10_000 });
  assert.deepEqual(server.sent.filter(([what]) => what.startsWith('stage') || what === 'still working').map(([what]) => what), ['stage', 'still working', 'staged again']);
  assert.equal(server.sent.filter(([what]) => what === 'bytes').length, 1, 'the bytes go once, after the finished staging');
  assert.deepEqual(failures, []);
});

test('chromium: a confirmation the limiter refused for a second is sent again by itself under its key and read: nothing pressed, no refusal said', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO] }, { refusing: 1 });
  const { page, context, failures } = await open(await sharedChromium(t), { server, clock: true });
  t.after(() => context.close());
  const dialog = await openImport(page);
  const steps = await watchSteps(page);
  const refused = page.waitForResponse((response) => response.url().endsWith(':confirm') && response.status() === 429);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await refused;
  await dialog.locator('[data-board-import="converting"]').waitFor({ timeout: 5_000 });
  // The page's clock past the wait the refusal names (`Retry-After: 1`), spread up to twice that.
  await page.clock.runFor(2_100);
  await dialog.locator('[data-board-import="preview"]').waitFor({ timeout: 10_000 });
  assert.deepEqual(server.sent.map(([what]) => what), ['stage', 'bytes', 'refused', 'confirm', 'convert'], 'staged or sent again, or not confirmed again');
  assert.equal(server.keys.length, 2);
  assert.equal(server.keys[1], server.keys[0], 'the confirmation was sent again under another key');
  assert.deepEqual(await steps(), ['converting', 'preview'], 'the refusal was shown');
  assert.doesNotMatch(await dialog.textContent(), /Too many requests/u);
  assert.deepEqual(failures, []);
});

test('chromium: Cancel while a confirmation the limiter refused waits stops it: it is not sent again, and the file step stands', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO] }, { refusing: 1 });
  const { page, context, failures } = await open(await sharedChromium(t), { server, clock: true });
  t.after(() => context.close());
  const dialog = await openImport(page);
  const refused = page.waitForResponse((response) => response.url().endsWith(':confirm') && response.status() === 429);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await refused;
  await dialog.getByRole('button', { name: 'Cancel', exact: true }).click();
  await dialog.locator('[data-board-import="file"]').waitFor({ timeout: 5_000 });
  await page.clock.runFor(3_000);
  assert.deepEqual(server.sent.map(([what]) => what), ['stage', 'bytes', 'refused'], 'the stopped confirmation was sent again');
  assert.deepEqual(failures, []);
});

test('chromium: a confirmation refused with a use case\'s own 429 says its sentence at once and is not sent again', async (t) => {
  // No media route answers a 429 of its own; the code stands for any use case's, which the app tells
  // from the limiter's by the code alone.
  const own = {
    status: 429, headers: { 'Retry-After': '1' }, contentType: 'application/problem+json',
    body: JSON.stringify({ type: 'about:blank', title: 'rate_limited', status: 429, code: 'rate_limited', detail_code: 'accounts.address_requested_recently', params: { retry_after_seconds: '30' }, request_id: 'req-own-1' }),
  };
  const server = serverOf({ 'flow.drawio': [DRAWIO] }, { refusing: 1, refusal: own });
  const { page, context, failures } = await open(await sharedChromium(t), { server, clock: true });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await dialog.locator('[data-board-import="failed"]').waitFor({ timeout: 10_000 });
  assert.match(await dialog.textContent(), /flow\.drawio could not be brought in.*A confirmation was sent a moment ago\. Try again in 30 seconds\./u);
  await page.clock.runFor(2_100);
  assert.deepEqual(server.sent.map(([what]) => what), ['stage', 'bytes', 'refused'], 'the refusal was sent again by itself');
  assert.deepEqual(failures, []);
});

test('chromium: a confirmation the limiter refused for longer than the app waits offers Try again beside Choose another file and Close; the same upload is confirmed again under a new key and read', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO] }, { refusing: 1, refusal: limiterRefusal(60) });
  const { page, context, failures } = await open(await sharedChromium(t), { server, clock: true });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await dialog.locator('[data-board-import="failed"]').waitFor({ timeout: 10_000 });
  assert.match(await dialog.textContent(), /flow\.drawio could not be brought in.*Too many requests/u);
  // The foot's ways out stand beside the way on; with them the head draws no ✕ (design-system.md §11.8).
  const offered = await dialog.getByRole('button').evaluateAll((all) => all.filter((b) => b.checkVisibility()).map((b) => b.getAttribute('aria-label') ?? b.textContent.trim()));
  assert.deepEqual(offered, ['Choose another file', 'Close', 'Try again']);
  // The app waits out no minute: the refusal is said at once, and the page's clock run on sends
  // nothing by itself before Try again's confirmation.
  await page.clock.runFor(1_500);
  assert.deepEqual(server.sent, [['stage', 'flow.drawio', 'IMPORT', null], ['bytes', 'flow.drawio'], ['refused', 'flow.drawio']], 'something was sent again by itself');
  await dialog.getByRole('button', { name: 'Try again' }).click();
  await dialog.locator('[data-board-import="preview"]').waitFor({ timeout: 10_000 });
  // The bytes were accepted: only the confirmation is asked again, and nothing was sent between.
  assert.deepEqual(server.sent.slice(3).map(([what]) => what), ['confirm', 'convert'], 'something was sent again by itself, or staged or sent again');
  assert.notEqual(server.keys[1], server.keys[0], 'Try again asked the confirmation under the refused one\'s key');
  assert.deepEqual(failures, []);
});

test('chromium: a file past the open board\'s room offers no Bring in; nothing is cut, and it is made a new board that opens with the report (UC-CNV-11 check 1)', async (t) => {
  // 4,995 objects on the board: the drawing's nine do not fit.
  const full = Array.from({ length: 4995 }, (_, i) => ({ id: `o${i}`, kind: 'STICKY', x: (i % 80) * 200, y: Math.floor(i / 80) * 160, width: 160, height: 120, text: '' }));
  const server = serverOf({ 'flow.drawio': [DRAWIO], 'values.csv': [notesOf(['Retro', 'Plan'])] });
  const { page, context, failures } = await open(await sharedChromium(t), { server, elements: full, made: DRAWIO.elements });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await dialog.locator('[data-board-import="preview"]').waitFor({ timeout: 10_000 });
  assert.match(await dialog.textContent(), /This file makes 9 objects; this whiteboard has room for 5\. Nothing is cut and nothing is brought in\./u);
  assert.equal(await dialog.getByRole('button', { name: 'Bring in 9 objects' }).isDisabled() || await dialog.getByRole('button', { name: 'Bring in 9 objects' }).getAttribute('aria-disabled') === 'true', true);
  await dialog.getByRole('radio', { name: 'A new whiteboard' }).click();
  await dialog.getByRole('button', { name: 'Make the whiteboard' }).click();
  await page.waitForURL(new RegExp(`/whiteboards/${MADE_ID}`), { timeout: 10_000 });
  assert.deepEqual(server.sent.filter(([what]) => what === 'make'), [['make', 'Anmeldefluss', 9]]);
  const pane = page.locator('[data-board-side]');
  await pane.getByText('Import · flow.drawio').waitFor({ timeout: 10_000 });
  assert.match(await pane.textContent(), /9 objects onto the new whiteboard/u);
  // The new board says the put as this board's put does (scene import, step 4): the toast itself.
  // Its action takes the import back, so it carries the pane's word, not Undo (Ctrl+Z does the opposite).
  const newSaid = page.locator('[role="presentation"]', { hasText: '9 objects brought in.' });
  await newSaid.waitFor({ timeout: 5_000 });
  assert.equal(await newSaid.getByRole('button', { name: 'Take back' }).count(), 1, 'the new board\'s toast offers Take back');
  assert.equal(await newSaid.getByRole('button', { name: 'Undo' }).count(), 0, 'the new board\'s toast offers no Undo');
  // Another pane over the report gives way to it again when it closes; a page load keeps it.
  await page.getByRole('button', { name: 'Comments' }).click();
  await pane.getByText('Import · flow.drawio').waitFor({ state: 'detached', timeout: 5_000 });
  await page.getByRole('button', { name: 'Comments' }).click();
  await pane.getByText('Import · flow.drawio').waitFor({ timeout: 5_000 });
  // On a page load the account may answer after the board stands: the report is still shown to it.
  const held = (route) => page.getByRole('application').waitFor({ timeout: 20_000 }).then(() => route.fallback());
  await context.route('**/api/v1/accounts/me', held);
  await page.reload();
  await pane.getByText('Import · flow.drawio').waitFor({ timeout: 20_000 });
  await context.unroute('**/api/v1/accounts/me', held);
  assert.equal(await page.locator('[role="presentation"]', { hasText: '9 objects brought in.' }).count(), 0, 'the put is said once, not at every opening');
  // Another file brought onto this board: its report is the one a page load shows.
  const again = await openImport(page);
  await choose(page, again, fixture('values.csv', 'text/csv'));
  await again.getByRole('button', { name: 'Bring in 2 objects' }).click();
  await pane.getByText('Import · values.csv').waitFor({ timeout: 10_000 });
  await page.reload();
  await pane.getByText('Import · values.csv').waitFor({ timeout: 20_000 });
  assert.equal(await page.getByText('Import · flow.drawio').count(), 0, 'the first import\'s report is not shown again');
  // Closing the report's own pane forgets it: the next opening has no pane.
  await pane.getByRole('button', { name: 'Close' }).last().click();
  await pane.getByText('Import · values.csv').waitFor({ state: 'detached', timeout: 5_000 });
  await page.reload();
  await page.getByRole('application').waitFor({ timeout: 20_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), undefined, { timeout: 10_000 });
  assert.equal(await page.getByText(/Import · /u).count(), 0);
  assert.deepEqual(failures, []);
});

// A waiting report names the person's file and what it held: sign-out leaves none in the tab.
test('chromium: sign-out removes a new board\'s report waiting in the tab', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO] });
  const { page, context, failures } = await open(await sharedChromium(t), { server, made: DRAWIO.elements });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await dialog.getByRole('radio', { name: 'A new whiteboard' }).click();
  await dialog.getByRole('button', { name: 'Make the whiteboard' }).click();
  await page.waitForURL(new RegExp(`/whiteboards/${MADE_ID}`), { timeout: 10_000 });
  await page.locator('[data-board-side]').getByText('Import · flow.drawio').waitFor({ timeout: 10_000 });
  const waiting = () => page.evaluate(() => Object.keys(sessionStorage).filter((key) => key.startsWith('hubtask.whiteboard.import.')).length);
  assert.equal(await waiting(), 1, 'the report waits in the tab');
  await page.goto(`${served.origin}/`);
  await page.getByRole('button', { name: ACCOUNT.display_name }).click();
  await page.getByRole('menuitem', { name: 'Sign out' }).click();
  await page.waitForFunction(() => !Object.keys(sessionStorage).some((key) => key.startsWith('hubtask.whiteboard.import.')), undefined, { timeout: 10_000 })
    .catch(() => assert.fail('the report outlived the sign-out'));
  assert.deepEqual(failures, []);
});

test('chromium: the report stays until its own pane is closed; Take back takes the import off, says when nothing is left, and the put\'s toast leaves with it', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO] });
  const { page, context, failures, canvas } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  const putting = saveWhere(page, (all) => all.length === 10);
  await dialog.getByRole('button', { name: 'Bring in 9 objects' }).click();
  await putting;
  const pane = page.locator('[data-board-side]');
  await pane.getByText('Import · flow.drawio').waitFor({ timeout: 5_000 });
  // The toast itself, not the announcer's record of what it said.
  const toastSaid = page.locator('[role="presentation"]', { hasText: '9 objects brought in.' });
  await toastSaid.first().waitFor({ timeout: 5_000 });
  // On this board the toast's action is the undo of the put, and says so.
  assert.equal(await toastSaid.first().getByRole('button', { name: 'Undo' }).count(), 1, 'this board\'s toast offers Undo');
  assert.equal(await toastSaid.first().getByRole('button', { name: 'Take back' }).count(), 0, 'this board\'s toast offers no Take back');
  // Comments open over the report; closed, the report shows again.
  await page.getByRole('button', { name: 'Comments' }).click();
  await pane.getByText('Import · flow.drawio').waitFor({ state: 'detached', timeout: 5_000 });
  await pane.getByRole('button', { name: 'Close' }).first().click();
  await pane.getByText('Import · flow.drawio').waitFor({ timeout: 5_000 });
  // Take back: the nine objects off as one save; the put's toast goes, the action has nothing left.
  const takeBack = pane.getByRole('button', { name: 'Take back' });
  const taken = saveWhere(page, (all) => all.length === 1);
  await takeBack.click();
  assert.deepEqual((await taken).postDataJSON().elements.map((e) => e.id), ['n1']);
  await toastSaid.first().waitFor({ state: 'detached', timeout: 5_000 });
  await pane.getByRole('paragraph').filter({ hasText: 'None of these objects are on the whiteboard any more.' }).waitFor({ timeout: 5_000 });
  assert.equal(await takeBack.getAttribute('aria-disabled'), 'true');
  // Undo brings them back, and Take back with them; a second undo takes the put back, as Ctrl+Z.
  await canvas.focus();
  const back = saveWhere(page, (all) => all.length === 10);
  await page.keyboard.press('ControlOrMeta+z');
  await back;
  await pane.getByRole('paragraph').filter({ hasText: 'None of these objects are on the whiteboard any more.' }).waitFor({ state: 'detached', timeout: 5_000 });
  assert.notEqual(await takeBack.getAttribute('aria-disabled'), 'true');
  const undone = saveWhere(page, (all) => all.length === 1);
  await page.keyboard.press('ControlOrMeta+z');
  await undone;
  await pane.getByRole('paragraph').filter({ hasText: 'None of these objects are on the whiteboard any more.' }).waitFor({ timeout: 5_000 });
  // Only closing the report's own pane ends it.
  await pane.getByRole('button', { name: 'Close' }).last().click();
  await pane.getByText('Import · flow.drawio').waitFor({ state: 'detached', timeout: 5_000 });
  await page.getByRole('button', { name: 'Comments' }).click();
  await page.getByRole('button', { name: 'Comments' }).click();
  assert.equal(await page.getByText('Import · flow.drawio').count(), 0);
  assert.deepEqual(failures, []);
});

test('chromium: a picture the file carried is placed before the objects are put, and drawn, on this board and on a new one (UC-CNV-11 check 3)', async (t) => {
  const server = serverOf({ 'drawing.excalidraw': [PICTURED] });
  const { page, context, failures, canvas } = await open(await sharedChromium(t), { server, made: PICTURED.elements });
  t.after(() => context.close());
  const order = [];
  page.on('request', (request) => {
    const path = new URL(request.url()).pathname;
    if (/\/whiteboards\/[^/]+\/media$/.test(path) && request.method() === 'POST') order.push('place');
    if (path.endsWith(`/whiteboards/${BOARD_ID}`) && request.method() === 'PATCH') order.push('save');
  });
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('drawing.excalidraw', ''));
  await dialog.locator('[data-board-import="preview"]').waitFor({ timeout: 10_000 });
  const saving = saveWhere(page, (all) => all.some((e) => e.kind === 'IMAGE'));
  await dialog.getByRole('button', { name: 'Bring in 2 objects' }).click();
  const put = (await saving).postDataJSON().elements;
  const image = put.find((e) => e.kind === 'IMAGE');
  assert.deepEqual(server.sent.filter(([what]) => what === 'place'), [['place', 'scan.png', BOARD_ID]]);
  assert.equal(order.indexOf('place') >= 0 && order.indexOf('place') < order.indexOf('save'), true, `placed before the put: ${order}`);
  assert.match(image.media_id, /^01a0e2e0-/u, 'the IMAGE names the upload the conversion stored');
  await canvas.locator('image').first().waitFor({ timeout: 10_000 });
  // The same file made a new board: the board is made, its picture placed on it, and drawn there.
  const again = await openImport(page);
  await choose(page, again, fixture('drawing.excalidraw', ''));
  await again.getByRole('radio', { name: 'A new whiteboard' }).click();
  await again.getByRole('button', { name: 'Make the whiteboard' }).click();
  await page.waitForURL(new RegExp(`/whiteboards/${MADE_ID}`), { timeout: 10_000 });
  assert.deepEqual(server.sent.filter(([what]) => what === 'place').at(-1), ['place', 'scan.png', MADE_ID]);
  const made = server.sent.findIndex(([what]) => what === 'make');
  assert.ok(made >= 0 && made < server.sent.findLastIndex(([what]) => what === 'place'), 'made first, then placed');
  await page.getByRole('application').locator('image').first().waitFor({ timeout: 20_000 });
  assert.deepEqual(failures, []);
});

test('chromium: an office file the file carried, placed as the board\'s own copy, is put naming the copy, on this board and on a new one (UC-CNV-08 check 2)', async (t) => {
  const copyOf = (board) => `01a0e2e0-0000-7000-8000-c0${board.slice(-10)}`;
  const server = serverOf({ 'drawing.excalidraw': [PICTURED] }, { copying: (_id, board) => copyOf(board) });
  const { page, context, failures } = await open(await sharedChromium(t), { server, made: PICTURED.elements });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('drawing.excalidraw', ''));
  await dialog.locator('[data-board-import="preview"]').waitFor({ timeout: 10_000 });
  const saving = saveWhere(page, (all) => all.some((e) => e.kind === 'IMAGE'));
  await dialog.getByRole('button', { name: 'Bring in 2 objects' }).click();
  const put = (await saving).postDataJSON().elements;
  assert.equal(put.find((e) => e.kind === 'IMAGE').media_id, copyOf(BOARD_ID), 'the put names the board\'s copy');
  // A new board is made of the export, its file placed, and its scene saved again naming its copy.
  const again = await openImport(page);
  await choose(page, again, fixture('drawing.excalidraw', ''));
  await again.getByRole('radio', { name: 'A new whiteboard' }).click();
  const resaved = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(`/whiteboards/${MADE_ID}`), { timeout: 20_000 });
  await again.getByRole('button', { name: 'Make the whiteboard' }).click();
  const scene = (await resaved).postDataJSON().elements;
  assert.equal(scene.find((e) => e.kind === 'IMAGE').media_id, copyOf(MADE_ID));
  await page.waitForURL(new RegExp(`/whiteboards/${MADE_ID}`), { timeout: 10_000 });
  assert.deepEqual(failures, []);
});

test('chromium: values past a table\'s bounds are offered as one note per row from the same upload; a refused re-read keeps the preview', async (t) => {
  const server = serverOf({
    'values.csv': [(body) => (body.values_as === 'NOTE_PER_ROW' ? notesOf(['Retro', 'Plan'])
      : problem(422, 'whiteboards.convert_table_too_large', { rows: '1200', cols: '3', max_rows: '1000', max_cols: '100' }))],
    'values.tsv': [(body) => (body.values_as === 'NOTE_PER_CELL' ? problem(422, 'whiteboards.convert_too_many_elements', { found: '6000', room: '5000', maximum: '5000' }) : TABLE)],
  });
  const { page, context, failures } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  const heard = await hearing(page);
  await choose(page, dialog, fixture('values.csv', 'text/csv'));
  await dialog.locator('[data-board-import="failed"]').waitFor({ timeout: 10_000 });
  assert.match(await dialog.textContent(), /a table holds at most 1,000 rows/u);
  assert.equal(await heard.count('Reading…'), 1, 'the first reading is said');
  await dialog.getByRole('button', { name: 'Read as one note per row' }).click();
  await dialog.getByText('2 notes', { exact: true }).waitFor({ timeout: 10_000 });
  assert.equal(await heard.count('Reading…'), 2, 'the re-read as notes is said');
  const converts = server.sent.filter(([what]) => what === 'convert');
  assert.deepEqual(converts.map(([, , body]) => body.values_as ?? 'TABLE'), ['TABLE', 'NOTE_PER_ROW']);
  assert.equal(new Set(converts.map(([, , body]) => body.media_id)).size, 1, 'the same upload is read again');
  assert.equal(server.sent.filter(([what]) => what === 'stage').length, 1, 'the bytes are sent once');
  // A table, then one note per cell refused: the table's preview stands, and the refusal is said there.
  await dialog.getByRole('button', { name: 'Back' }).first().click();
  await choose(page, dialog, fixture('values.tsv', 'text/tab-separated-values'));
  await dialog.getByText('1 table', { exact: true }).waitFor({ timeout: 10_000 });
  const before = await heard.count('Reading…');
  await dialog.getByRole('radio', { name: 'One note per cell' }).click();
  await dialog.getByText(/This file makes 6,000 objects/u).waitFor({ timeout: 10_000 });
  assert.equal(await heard.count('Reading…'), before + 1, 'the re-read from the preview is said');
  assert.equal(await dialog.locator('[data-board-import="preview"]').count(), 1);
  await dialog.getByText('1 table', { exact: true }).waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByRole('radio', { name: 'A table' }).isChecked(), true);
  assert.deepEqual(failures, []);
});

test('chromium: the file step goes back to the sources; the reading row leaves the file out; the reading is said as it starts', async (t) => {
  let release;
  const server = serverOf({ 'flow.drawio': [() => new Promise((done) => { release = () => done(DRAWIO); })] });
  const { page, context, failures } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await dialog.getByRole('radio', { name: 'draw.io Shapes, connectors with their labels, one frame per page Compressed or not .drawio .xml', exact: true }).check();
  await dialog.getByRole('button', { name: 'Next' }).click();
  await dialog.locator('[data-board-import="file"]').waitFor({ timeout: 5_000 });
  await dialog.getByRole('button', { name: 'Back' }).first().click();
  await dialog.locator('[data-board-import="source"]').waitFor({ timeout: 5_000 });
  const heard = await hearing(page);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await dialog.getByRole('progressbar', { name: 'Reading…' }).waitFor({ timeout: 10_000 });
  // Said once, by the page's region receiving it as the reading starts; the bar beside the words
  // is no second live region.
  await page.waitForFunction(() => window.heard.includes('Reading…'), null, { timeout: 5_000 });
  assert.equal(await heard.count('Reading…'), 1);
  assert.equal(await page.locator('[aria-live]:not(.announcement)', { hasText: 'Reading…' }).count(), 0, 'no second live region says the reading');
  assert.equal(await dialog.getByText('Reading…', { exact: true }).isVisible(), true, 'the reading is written beside its bar');
  await dialog.getByRole('button', { name: 'Leave flow.drawio out' }).click();
  await dialog.locator('[data-board-import="file"]').waitFor({ timeout: 5_000 });
  release();
  assert.equal(await dialog.locator('[data-board-import="preview"]').count(), 0, 'the answer that comes later is let fall');
  assert.deepEqual(failures, []);
});

test('chromium: a file of no kind a board reads is refused in a sentence the page\'s one region says once', async (t) => {
  const server = serverOf({});
  const { page, context, failures } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  const heard = await hearing(page);
  await choose(page, dialog, { name: 'notes.xyz', mimeType: 'application/octet-stream', buffer: Buffer.from('not a drawing') });
  await dialog.locator('[data-board-import="failed"]').waitFor({ timeout: 10_000 });
  const refusal = 'This file is none of the kinds a whiteboard can bring in. Choose one of a kind listed under “Files Hubtask reads”.';
  await page.waitForFunction((text) => window.heard.includes(text), refusal, { timeout: 5_000 });
  assert.equal(await heard.count(refusal), 1, 'the refusal is said more than once');
  assert.deepEqual(failures, []);
});

// The server holds a file placed twice on a board once (`AttachWhiteboardMedia`). A put the board
// refuses after its pictures were placed - someone else filled the board meanwhile - and pressed
// again places them again; the board counts each once, so the room it offers the next import is
// the room the server gives.
test('chromium: a put refused after its picture was placed and pressed again counts the picture once', async (t) => {
  const notes = Array.from({ length: 4996 }, (_, i) => ({ ...NOTE, id: `b${i}`, x: (i % 100) * 200, y: Math.floor(i / 100) * 160, text: `${i}` }));
  const live = liveOf(notes);
  const theirs = ['p1', 'p2', 'p3'].map((id, i) => ({ ...NOTE, id, x: -2000 - i * 200, y: -2000, text: 'Theirs' }));
  let page;
  let isFirst = true;
  const server = serverOf({ 'drawing.excalidraw': [PICTURED] }, {
    placing: async () => {
      if (!isFirst) return;
      isFirst = false;
      // While the picture is placed, three objects of someone else fill the board but one place.
      live.board.addAll(theirs);
      await page.getByText('4,999 of 5,000 objects.').first().waitFor({ timeout: 10_000 });
    },
  });
  const opened = await open(await sharedChromium(t), { server, elements: notes, live, limits: { max_board_elements: 5000, max_board_files: 2 } });
  ({ page } = opened);
  t.after(() => opened.context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('drawing.excalidraw', ''));
  const bring = dialog.getByRole('button', { name: 'Bring in 2 objects' });
  await bring.waitFor({ timeout: 10_000 });
  await bring.click();
  await page.getByText('A whiteboard may hold at most 5,000 objects.').first().waitFor({ timeout: 10_000 });
  assert.equal(await dialog.locator('[data-board-import="preview"]').count(), 1, 'the preview stands after the refused put');
  live.board.remove(theirs.map((e) => e.id));
  await page.getByText('4,996 of 5,000 objects.').first().waitFor({ timeout: 10_000 });
  await bring.click();
  await page.getByText('2 objects brought in.').first().waitFor({ timeout: 10_000 });
  assert.equal(server.sent.filter(([what]) => what === 'place').length, 2, 'the picture is placed again');
  // One file on the board of two, as the server holds it: the same file brought in again still fits.
  const again = await openImport(page);
  await choose(page, again, fixture('drawing.excalidraw', ''));
  await again.getByText('1 picture', { exact: true }).waitFor({ timeout: 10_000 });
  assert.equal(await again.getByText(/there is room for 0/u).count(), 0, 'no room said taken by the picture counted twice');
  assert.equal(await again.getByRole('button', { name: 'Bring in 2 objects' }).isEnabled(), true);
  assert.deepEqual(opened.failures, []);
});

test('chromium: a tile and Next say the tile\'s way above the file field', async (t) => {
  const { page, context, failures } = await open(await sharedChromium(t));
  t.after(() => context.close());
  const dialog = await openImport(page);
  await dialog.getByRole('radio', { name: /^Outline/u }).check();
  await dialog.getByRole('button', { name: 'Next' }).click();
  await dialog.locator('[data-board-import="file"]').waitFor({ timeout: 5_000 });
  assert.match((await dialog.textContent()).replace(/\s+/gu, ' '), /Outline A tree, laid out to the right/u);
  await dialog.getByRole('button', { name: 'Choose a file' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: a file past what any board holds is refused with its numbers as the reader writes them; nothing is cut (UC-CNV-11 check 5)', async (t) => {
  const server = serverOf({ 'drawing.excalidraw': [problem(422, 'whiteboards.convert_too_many_elements', { found: '7412', room: '5000', maximum: '5000' })] });
  const { page, context, failures } = await open(await sharedChromium(t), { server });
  t.after(() => context.close());
  const dialog = await openImport(page);
  await choose(page, dialog, fixture('drawing.excalidraw', ''));
  const refusal = page.getByRole('dialog', { name: 'This file is too large for a whiteboard' });
  await refusal.waitFor({ timeout: 10_000 });
  const text = (await refusal.textContent()).replace(/\s+/gu, ' ');
  assert.match(text, /7,412 objects are in “drawing\.excalidraw”\. A whiteboard holds 5,000\. Nothing was brought in\./u);
  assert.match(text, /Split the drawing into two files and bring each in on a whiteboard of its own\. Nothing is cut\./u);
  await refusal.getByRole('button', { name: 'Close' }).last().waitFor({ timeout: 5_000 });
  await refusal.getByRole('button', { name: 'Choose another file' }).click();
  await page.getByRole('dialog', { name: 'Bring a whiteboard in' }).getByRole('button', { name: 'Choose a file' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: a reader is offered no Import… (UC-CNV-11 check 10)', async (t) => {
  const { page, context, failures } = await open(await sharedChromium(t), { writable: false });
  t.after(() => context.close());
  assert.equal(await page.getByRole('button', { name: 'Insert' }).count(), 0);
  assert.equal(await page.getByRole('menuitem', { name: /^Import…/u }).count(), 0);
  assert.deepEqual(failures, []);
});

test('chromium: on a phone Import… is under ＋, and the dialog fills the screen (UC-CNV-11 check 1)', async (t) => {
  const server = serverOf({ 'flow.drawio': [DRAWIO], 'drawing.excalidraw': [PICTURED] });
  const { page, context, failures } = await open(await sharedChromium(t), { server, width: 390, height: 844 });
  t.after(() => context.close());
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: /^Import…/u }).click();
  const dialog = page.getByRole('dialog', { name: 'Bring a whiteboard in' });
  await dialog.waitFor({ timeout: 5_000 });
  const box = await dialog.boundingBox();
  assert.ok(box.width >= 380, `the dialog is ${box.width} wide on a phone`);
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  // On a phone the primary stands in the bar beside the title: its short label keeps the title on one line.
  await dialog.getByRole('button', { name: 'Bring in', exact: true }).waitFor({ timeout: 10_000 });
  assert.equal(await isOneLine(dialog), true, 'the title stays on one line');
  await dialog.getByText('Nothing is made until you bring it in.').filter({ visible: true }).waitFor({ timeout: 5_000 });
  // A full-screen dialog has no foot: the way back of the step stands in its body.
  await dialog.getByRole('button', { name: 'Back', exact: true }).click();
  await dialog.locator('[data-board-import="file"]').waitFor({ timeout: 5_000 });
  // Brought in, with a picture the board cannot place: the sheet says the put, the picture and the
  // take-back, and no toast stands over its words.
  await context.route(/\/whiteboards\/[^/]+\/media$/u, (route) => route.fulfill(problem(422, 'whiteboards.media_not_placeable')));
  await choose(page, dialog, fixture('drawing.excalidraw', ''));
  await dialog.getByRole('button', { name: 'Bring in', exact: true }).click();
  const sheet = page.locator('[data-board-side]');
  await sheet.getByText('1 picture or file could not be brought along and show as placeholders.').waitFor({ timeout: 10_000 });
  assert.match(await sheet.textContent(), /2 objects onto this whiteboard/u);
  assert.deepEqual(await page.locator('[role="presentation"]').allInnerTexts(), [], 'no toast over the sheet');
  await sheet.getByRole('button', { name: 'Take back' }).click();
  await sheet.getByRole('paragraph').filter({ hasText: 'None of these objects are on the whiteboard any more.' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(await page.locator('[role="presentation"]').allInnerTexts(), [], 'no toast over the sheet');
  assert.deepEqual(failures, []);
});

// The bar holds the title and the step's primary: in German, whose words run longest, no primary
// the dialog can put there breaks the title onto a second line.
test('chromium: on a phone in German the title keeps one line beside every primary of the bar', async (t) => {
  const server = serverOf({
    'flow.drawio': [BUSY, DRAWIO],
    'values.csv': [problem(422, 'whiteboards.convert_table_too_large', { rows: '1200', cols: '3', max_rows: '1000', max_cols: '100' })],
    'doctype.opml': [problem(422, 'whiteboards.convert_file_unsafe')],
  });
  const { page, context, failures } = await open(await sharedChromium(t), { server, width: 390, height: 844, locale: 'de' });
  t.after(() => context.close());
  await page.getByRole('button', { name: 'Einfügen' }).click();
  await page.getByRole('menuitem', { name: /^Importieren/u }).click();
  const dialog = page.getByRole('dialog', { name: 'Whiteboard importieren' });
  await dialog.waitFor({ timeout: 5_000 });
  // The bar's primary: the first of its buttons; the ✕ follows it and is drawn first.
  const primary = dialog.locator('header').getByRole('button').first();
  const said = [];
  const at = async (step) => {
    await dialog.locator(`[data-board-import="${step}"]`).waitFor({ timeout: 10_000 });
    said.push([(await primary.innerText()).trim(), await isOneLine(dialog)]);
  };
  await at('source');
  await choose(page, dialog, fixture('flow.drawio', 'application/xml'));
  await at('failed');
  await primary.click();
  await at('preview');
  await dialog.getByRole('radio', { name: 'Ein neues Whiteboard' }).click();
  await dialog.getByText(/^Im Hub /u).waitFor({ timeout: 5_000 });
  await at('preview');
  await dialog.getByRole('button', { name: 'Zurück', exact: true }).click();
  await choose(page, dialog, fixture('values.csv', 'text/csv'));
  await at('failed');
  await dialog.getByRole('button', { name: 'Andere Datei wählen', exact: true }).click();
  await choose(page, dialog, fixture('doctype.opml', 'text/x-opml'));
  await dialog.getByText(/doctype\.opml/u).first().waitFor({ timeout: 10_000 });
  await at('failed');
  assert.deepEqual(said, [['Weiter', true], ['Wiederholen', true], ['Übernehmen', true], ['Anlegen', true], ['Als Notizen', true], ['Schließen', true]]);
  assert.deepEqual(failures, []);
});
