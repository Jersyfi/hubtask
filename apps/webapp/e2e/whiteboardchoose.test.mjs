// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Choosing on the board (specification-client.md §5.2, §11.2, §11.3, §15.2): UC-CNV-01 check 21
// (a drag on the empty board draws the selection box; the board moves with the wheel, the held
// space bar and the middle button), UC-CNV-01 check 24 (from four fifths of a limit the board
// says how full it is), UC-CNV-04 check 9 (the object's menu), UC-CNV-01 check 15 (rotation), UC-CNV-04
// checks 8, 11 and 12 (align, distribute and equal gaps; a frame that carries; a lock). Mouse and keyboard; Chromium.
// The looks of scenes select and states the walks hold: the locked mark and the Unlock word, a
// stroke's grips, a chosen connector's head in the accent, the saving state's words.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { join, dirname } from 'node:path';

import { Board, Doc } from '@hubtask/whiteboard';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, ITEMS, MANIFEST, OTHER, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0c1';
// Three notes in a row, a fourth below, and a frame round the first two.
const ELEMENTS = [
  { id: 'f1', kind: 'FRAME', x: -40, y: -60, width: 520, height: 260, text: 'Went well' },
  { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 160, height: 140, text: 'Pairing', color_token: 'green' },
  { id: 'n2', kind: 'STICKY', x: 220, y: 0, width: 160, height: 140, text: 'Dark mode', color_token: 'green' },
  { id: 'n3', kind: 'STICKY', x: 640, y: 0, width: 160, height: 140, text: 'Review demo', color_token: 'lime' },
  { id: 'n4', kind: 'STICKY', x: 0, y: 320, width: 160, height: 140, text: 'Flaky tests', color_token: 'red' },
];
// One object of each kind the bar knows, apart from each other.
const KINDS = [
  { id: 'k-frame', kind: 'FRAME', x: 1000, y: 0, width: 300, height: 220, text: 'Frame' },
  { id: 'k-inframe', kind: 'STICKY', x: 1040, y: 40, width: 120, height: 100, text: 'In the frame', color_token: 'blue' },
  { id: 'k-note', kind: 'STICKY', x: 0, y: 0, width: 160, height: 140, text: 'Note', color_token: 'amber' },
  { id: 'k-shape', kind: 'SHAPE', shape: 'RECTANGLE', x: 240, y: 0, width: 160, height: 100, text: 'Shape', color_token: 'blue' },
  { id: 'k-text', kind: 'TEXT', x: 480, y: 0, width: 200, height: 40, text: 'Text' },
  { id: 'k-line', kind: 'CONNECTOR', from: 'k-note', to: 'k-shape', route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 },
  { id: 'k-stroke', kind: 'STROKE', x: 0, y: 300, width: 200, height: 0, points: [0, 0, 200, 0], color_token: 'violet' },
  { id: 'k-image', kind: 'IMAGE', x: 240, y: 260, width: 160, height: 120, media_id: '01a0e2e0-0000-7000-8000-0000000f0001' },
  { id: 'k-file', kind: 'FILE', x: 480, y: 260, width: 200, height: 120, media_id: '01a0e2e0-0000-7000-8000-0000000f0002' },
  { id: 'k-card', kind: 'CARD', x: 0, y: 460, width: 240, height: 140, target: { kind: 'ENTRY', id: ITEMS[0].id } },
  { id: 'k-locked', kind: 'STICKY', x: 320, y: 460, width: 160, height: 140, text: 'Locked', color_token: 'violet', locked: true },
];
// Two objects of a kind this release does not know, one locked. Only a newer client puts them, into
// the live document: this release's server answers no such kind and refuses a save that holds one.
const NEWER = [
  { id: 'k-newer', kind: 'HOLOGRAM', x: 560, y: 460, width: 160, height: 120 },
  { id: 'k-newer-locked', kind: 'HOLOGRAM', x: 800, y: 460, width: 160, height: 120, locked: true },
];
// The kinds the server's scene check takes (`Scene.go`, `kinds`).
const SERVER_KINDS = ['STICKY', 'SHAPE', 'TEXT', 'CONNECTOR', 'FRAME', 'CARD', 'STROKE', 'LINK', 'IMAGE', 'FILE', 'TABLE'];
const CARD_TARGET = {
  kind: 'ENTRY', id: ITEMS[0].id, anchor: null, available: true, title: ITEMS[0].title, key: 'TAMA-31', number: 31, level: 'TASK',
  entry_type: 'task', completed: false, archived: false, collection_id: ITEMS[0].collection_id, assignee_id: null,
  status_name: 'To do', status_category: 'TODO', start_at: null, due_at: null,
};
const boardOf = (elements, writable = true) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Choose', background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable, trashed_at: null,
  scene_bytes: JSON.stringify(elements).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-11-29T09:00:00Z',
  updated_by: OTHER.id, updated_at: '2026-11-29T09:00:00Z', version: 1, scene_version: 2,
});

// The file card's record, which a double click on the card opens the viewer on.
const FILE_RECORD = {
  id: '01a0e2e0-0000-7000-8000-0000000f0002', file_name: 'survey.dwg', content_type: 'application/octet-stream', size: 2048, usage: 'ATTACHMENT',
  status: 'READY', ref_count: 1, created_by: OTHER.id, created_at: '2026-11-29T09:00:00Z', inline: false, office: false, editable: false,
};

function varUint(n) {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
}
// The Yjs the board package draws with, as its own module: a second copy would not read its documents.
const Y = await import(pathToFileURL(createRequire(import.meta.resolve('@hubtask/whiteboard')).resolve('yjs').replace(/\.cjs$/, '.mjs')).href);
/** A live document that already holds these objects, as the server hands it out: its updates, then its state vector. */
function drawingOf(elements) {
  const doc = new Doc();
  new Board(doc).seed(elements);
  const update = Y.encodeStateAsUpdate(doc);
  const vector = Y.encodeStateVector(doc);
  return [Buffer.from([0, 1, ...varUint(update.length), ...update]), Buffer.from([0, 0, ...varUint(vector.length), ...vector])];
}
// An empty drawing, then an empty state vector, which a writer answers and so turns live: the board seeds its saved objects.
const EMPTY_DRAWING = [Buffer.from([0, 1, 2, 0, 0]), Buffer.from([0, 0, 1, 0])];
/** Another client's awareness state at a clock, in y-protocols' encoding inside the editors' frame. */
function awareness(client, clock, state) {
  const body = [...Buffer.from(JSON.stringify(state))];
  const update = [...varUint(1), ...varUint(client), ...varUint(clock), ...varUint(body.length), ...body];
  return Buffer.from([...varUint(1), ...varUint(update.length), ...update]);
}

/**
 * `isLive: false`: the live document never answers, so the board stays drawn from the scene the server saved.
 * `drawing`: what the live document holds when it connects. `build`: every answer names this server build.
 */
async function open(browser, { elements = ELEMENTS, limits = {}, width = 1440, height = 900, refuses = false, isLive = true, clock = false, writable = true, drawing = EMPTY_DRAWING, build } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height);
  // The page's clock, where a walk waits out the save's pause: it runs the pause, not the wall clock.
  if (clock) await page.clock.install();
  const saved = [];
  // The live document's socket; `isDown` keeps it closed, as a lost network would.
  // `sent`: the board's own messages, `send` one to it.
  const socket = { isDown: false, close: () => {}, send: () => {}, sent: [] };
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    if (socket.isDown) { ws.close(); return; }
    if (!isLive) { ws.onMessage(() => {}); return; }
    socket.close = () => ws.close();
    socket.send = (message) => ws.send(message);
    ws.onMessage((message) => socket.sent.push(Buffer.from(message)));
    for (const message of drawing) ws.send(message);
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (asked) => {
    const route = build ? new Proxy(asked, {
      get(target, name) {
        if (name === 'fulfill') return (options = {}) => target.fulfill({ ...options, headers: { ...(options.headers ?? {}), 'X-Hubtask-Build': build } });
        const value = Reflect.get(target, name);
        return typeof value === 'function' ? value.bind(target) : value;
      },
    }) : asked;
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && route.request().method() === 'PATCH') {
      const body = route.request().postDataJSON();
      saved.push(body);
      // The server measures the stored scene; past its limit it refuses the save whole.
      // As `Scene.go` does: a stroke's point outside its box is refused.
      const outside = (body.elements ?? []).some((e) => e.kind === 'STROKE' && (e.points ?? []).some((v, i) => v < 0 || v > (i % 2 === 0 ? e.width : e.height)));
      // As `Scene.go` does: a rotation outside [0, 360) and a slide that is not a whole number from 1 are refused.
      const turn = (body.elements ?? []).some((e) => e.rotation !== undefined && !(e.rotation >= 0 && e.rotation < 360));
      const slide = (body.elements ?? []).some((e) => e.slide !== undefined && !(Number.isInteger(e.slide) && e.slide >= 1 && e.slide <= 5000));
      // As `Scene.go` does: an object of a kind it does not know is refused, named by its place.
      const unknown = (body.elements ?? []).findIndex((e) => !SERVER_KINDS.includes(e.kind));
      if (unknown >= 0) {
        return route.fulfill({ status: 422, contentType: 'application/problem+json', body: JSON.stringify({
          type: 'about:blank', title: 'validation.failed', status: 422, code: 'validation.failed', detail_code: 'whiteboards.element_kind_unknown',
          params: {}, field_errors: [{ path: `/elements/${unknown}/kind`, code: 'whiteboards.element_kind_unknown' }],
        }) });
      }
      if (turn || slide) {
        const code = turn ? 'whiteboards.element_rotation_invalid' : 'whiteboards.frame_slide_invalid';
        return route.fulfill({ status: 422, contentType: 'application/problem+json', body: JSON.stringify({
          type: 'about:blank', title: 'validation.failed', status: 422, code: 'validation.failed', detail_code: code, params: {}, field_errors: [{ path: '/elements', code }],
        }) });
      }
      if (outside) {
        return route.fulfill({ status: 422, contentType: 'application/problem+json', body: JSON.stringify({
          type: 'about:blank', title: 'validation.failed', status: 422, code: 'validation.failed', detail_code: 'whiteboards.stroke_points_invalid',
          params: { maximum: '1000' }, field_errors: [{ path: '/elements', code: 'whiteboards.stroke_points_invalid' }],
        }) });
      }
      if (refuses) {
        return route.fulfill({ status: 422, contentType: 'application/problem+json', body: JSON.stringify({
          type: 'about:blank', title: 'validation.failed', status: 422, code: 'validation.failed', detail_code: 'whiteboards.scene_too_large',
          params: { maximum: '4194304', size: '4200311' }, field_errors: [{ path: '/elements', code: 'whiteboards.scene_too_large' }],
        }) });
      }
      return route.fulfill({ json: boardOf(body.elements ?? elements) });
    }
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: boardOf(elements, writable) });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/media`)) return route.fulfill({ json: { data: [], page: { next_cursor: null, has_more: false } } });
    if (at.endsWith(`/media/${FILE_RECORD.id}`)) {
      return route.fulfill({ json: { ...FILE_RECORD, download: { url: `${served.origin}/api/v1/e2e-content/${FILE_RECORD.id}`, method: 'GET', expires_at: '2099-01-01T00:00:00Z' } } });
    }
    if (at.endsWith('/references:resolve')) return route.fulfill({ json: { data: elements.some((e) => e.kind === 'CARD') ? [CARD_TARGET] : [] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, limits: { ...MANIFEST.limits, ...limits }, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  if (isLive) await page.waitForFunction((word) => document.querySelector('[data-board-status]')?.textContent.includes(word), writable ? 'Saved' : 'Read only', { timeout: 10_000 });
  return { page, context, failures, saved, canvas, socket };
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

async function drag(page, from, to, modifier) {
  const a = await screenOf(page, from.x, from.y);
  const b = await screenOf(page, to.x, to.y);
  if (modifier) await page.keyboard.down(modifier);
  await page.mouse.move(a.x, a.y);
  await page.mouse.down();
  await page.mouse.move((a.x + b.x) / 2, (a.y + b.y) / 2, { steps: 4 });
  await page.mouse.move(b.x, b.y, { steps: 4 });
  return async () => {
    await page.mouse.up();
    if (modifier) await page.keyboard.up(modifier);
  };
}

const chosen = (canvas) => canvas.locator('g.chosen').evaluateAll((all) => all.map((g) => g.textContent.trim()).sort());

test('chromium: a drag on the empty board draws the selection box and chooses what lies wholly in it; Ctrl what it touches; Shift adds (W-11)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  const view = await canvas.getAttribute('viewBox');

  // From the empty board inside the frame round the first two notes: the box is drawn while the pointer moves.
  let release = await drag(page, { x: -20, y: -20 }, { x: 400, y: 160 });
  assert.equal(await canvas.locator('[data-board-marquee]').count(), 1, 'no selection box is drawn while dragging');
  // Its tint lies under the notes, its line over them (scene arrange).
  assert.ok(await canvas.evaluate((svg) => {
    const tint = svg.querySelector('.marquee-tint');
    const note = svg.querySelector('g.object.sticky');
    return !!tint && !!note && !!(tint.compareDocumentPosition(note) & Node.DOCUMENT_POSITION_FOLLOWING);
  }), 'the selection box\'s tint lies over the notes');
  await release();
  assert.equal(await canvas.locator('[data-board-marquee]').count(), 0, 'the box stays after the release');
  assert.deepEqual(await chosen(canvas), ['Dark mode', 'Pairing'], 'the box did not choose the two notes wholly inside it');
  assert.equal(await canvas.getAttribute('viewBox'), view, 'the drag moved the board');

  // Only touched, a note is not chosen; with Ctrl or ⌘ it is.
  release = await drag(page, { x: 600, y: 300 }, { x: 680, y: 60 });
  await release();
  assert.deepEqual(await chosen(canvas), [], 'a note the box only touched was chosen');
  release = await drag(page, { x: 600, y: 300 }, { x: 680, y: 60 }, 'ControlOrMeta');
  await release();
  assert.deepEqual(await chosen(canvas), ['Review demo'], 'with Ctrl or ⌘ the box did not choose what it touches');

  // Shift adds to the choice.
  release = await drag(page, { x: -20, y: 300 }, { x: 200, y: 480 }, 'Shift');
  await release();
  assert.deepEqual(await chosen(canvas), ['Flaky tests', 'Review demo'], 'Shift did not add what the box holds');
  assert.equal(await page.getByRole('toolbar', { name: 'Several chosen · 2' }).count(), 1, 'the bar does not say how many are chosen');
  assert.deepEqual(failures, []);
});

test('chromium: the board moves with the wheel, the held space bar and the middle button, never with a plain drag (W-11)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser);
  t.after(() => context.close());
  const x = async () => Number((await canvas.getAttribute('viewBox')).split(/\s+/u)[0]);
  // Below the notes, on the empty board.
  const area = await canvas.boundingBox();
  const start = { x: area.x + area.width / 2, y: area.y + area.height - 160 };
  const before = await x();
  await page.mouse.move(start.x, start.y);
  await page.mouse.wheel(120, 0);
  const wheeled = await x();
  assert.ok(wheeled > before, 'the wheel did not move the board');

  await page.mouse.down({ button: 'middle' });
  await page.mouse.move(start.x - 100, start.y, { steps: 4 });
  await page.mouse.up({ button: 'middle' });
  const middled = await x();
  assert.ok(middled > wheeled + 50, 'the middle button did not move the board');

  await canvas.focus();
  await page.keyboard.down(' ');
  await page.mouse.down();
  await page.mouse.move(start.x - 200, start.y, { steps: 4 });
  await page.mouse.up();
  await page.keyboard.up(' ');
  const spaced = await x();
  assert.ok(spaced > middled + 50, 'the held space bar did not move the board');
  assert.deepEqual(failures, []);
});

test('chromium: from four fifths of a limit the board says how full it is, in words, and stops once below (W-14)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, canvas } = await open(browser, { limits: { max_board_elements: 6 } });
  t.after(() => context.close());
  const note = page.locator('[data-board-fullness]');
  await note.waitFor({ timeout: 5_000 });
  assert.match(await note.textContent(), /This whiteboard is 83 % full\.\s*5 of 6 objects\./u);
  // One line, its first sentence bold (scene states).
  assert.equal((await note.locator('strong').textContent()).trim(), 'This whiteboard is 83 % full.');
  assert.ok(Number(await note.locator('strong').evaluate((b) => getComputedStyle(b).fontWeight)) >= 700, 'the first sentence is not bold');
  const words = await note.locator('strong').evaluate((b) => { const p = b.parentElement; return { h: p.getBoundingClientRect().height, line: Number.parseFloat(getComputedStyle(p).lineHeight) || Number.parseFloat(getComputedStyle(p).fontSize) * 1.6 }; });
  assert.ok(words.h < words.line * 1.5, `the note wraps onto a second line: ${words.h} for a line of ${words.line}`);
  // Two notes off: 3 of 6 is below four fifths, and the board says nothing.
  await canvas.focus();
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab');
  await page.keyboard.press('Delete');
  await page.keyboard.press('Tab');
  await page.keyboard.press('Delete');
  await note.waitFor({ state: 'detached', timeout: 5_000 });
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  assert.equal(saved.at(-1).elements.length, 3, 'the save does not carry the board without the two notes');
  assert.deepEqual(failures, []);
});

test('chromium: a right click and Shift+F10 open the object\'s menu, each act with its key, and an act runs and is saved (UC-CNV-04 check 9)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, canvas } = await open(browser);
  t.after(() => context.close());
  const objects = await canvas.locator('g.object').count();
  const at = await screenOf(page, 80, 70);
  await page.mouse.click(at.x, at.y, { button: 'right' });
  const menu = page.getByRole('menu', { name: 'Sticky note' });
  await menu.waitFor({ timeout: 5_000 });
  assert.deepEqual(await chosen(canvas), ['Pairing'], 'the right click did not choose the note it pressed');
  assert.equal(await page.locator('[data-board-bar]').count(), 0, 'the bar stands behind the open menu');
  const items = await menu.getByRole('menuitem').evaluateAll((all) => all.map((item) => [item.querySelector('.label').textContent, item.getAttribute('aria-keyshortcuts')]));
  const named = Object.fromEntries(items);
  // The scene's order and groups (scene arrange); Add to the selection closes the second group,
  // the note's own act stands before the order.
  assert.deepEqual(items.map(([label]) => label), [
    'Copy', 'Duplicate', 'Task from it', 'Comment', 'Connect to…', 'Add to the selection', 'Edit the words',
    'Add after: to the right', 'Add after: below', 'Add after: to the left', 'Add after: above',
    'One layer forward', 'One layer back', 'To the very front', 'To the very back', 'Rotate by 90°', 'Lock in place', 'Delete',
  ]);
  // The order acts carry their keys; Rotate by 90° and Add after have none (§5.8, §11.4).
  assert.deepEqual([named['One layer forward'], named['One layer back'], named['To the very front'], named['To the very back']], [']', '[', 'Shift+]', 'Shift+[']);
  assert.equal(named['Rotate by 90°'], null);
  for (const side of ['to the right', 'below', 'to the left', 'above']) assert.equal(named[`Add after: ${side}`], null, `Add after ${side} carries a key`);
  assert.equal(await menu.getByRole('separator').count(), 4, 'the menu is not in its five groups');
  assert.equal(named.Copy, 'Meta+C Control+C', 'Copy does not carry its keys');
  // The keys drawn once, key by key, as the palette draws a row's: the list's first way (scene arrange).
  assert.deepEqual(await menu.getByRole('menuitem', { name: /^Copy/u }).locator('kbd').allTextContents(), ['⌘', 'C']);
  assert.deepEqual(await menu.getByRole('menuitem', { name: /^Delete/u }).locator('kbd').allTextContents(), ['Delete']);
  assert.equal(named['Lock in place'], 'Meta+Shift+L Control+Shift+L', 'Lock does not carry its keys');
  assert.ok('Task from it' in named, `the menu lacks Task from it: ${Object.keys(named).join(', ')}`);
  assert.equal(named.Duplicate, 'Meta+D Control+D');
  assert.equal(named.Delete, 'Delete Backspace');
  for (const act of ['Comment', 'Connect to…', 'Lock in place']) assert.ok(act in named, `the menu lacks ${act}: ${Object.keys(named).join(', ')}`);
  assert.ok(await menu.getByRole('menuitem').first().evaluate((item) => item === document.activeElement), 'the first item is not focused');
  await menu.getByRole('menuitem', { name: 'Duplicate' }).click();
  await menu.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await canvas.locator('g.object').count(), objects + 1, 'Duplicate from the menu did not put a copy');
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  assert.equal(saved.at(-1).elements.length, ELEMENTS.length + 1, 'the save does not carry the copy');

  // The keyboard's way: Shift+F10 on the chosen object, Escape closes it and the board keeps the focus.
  await canvas.focus();
  await page.keyboard.press('Shift+F10');
  await menu.waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await menu.waitFor({ state: 'detached', timeout: 5_000 });
  assert.ok(await canvas.evaluate((surface) => surface === document.activeElement), 'Escape did not give the focus back to the board');
  // A right click on the empty board opens no menu, also while something is chosen (§5.3).
  const empty = await screenOf(page, 500, 400);
  await page.mouse.click(empty.x, empty.y, { button: 'right' });
  assert.equal(await page.getByRole('menu').count(), 0, 'a right click on the empty board opened a menu');
  assert.deepEqual(failures, []);
});

test('chromium: a click that jitters 3 px on a note moves nothing and saves nothing (§2.5)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, canvas } = await open(browser);
  t.after(() => context.close());
  const at = await screenOf(page, 80, 70);
  await page.mouse.move(at.x, at.y);
  await page.mouse.down();
  await page.mouse.move(at.x + 3, at.y, { steps: 3 });
  await page.mouse.up();
  assert.deepEqual(await chosen(canvas), ['Pairing'], 'the click did not choose the note');
  // Another note taken off makes a save: it carries the first where it stood, and one step undoes the taking off.
  const other = await screenOf(page, 80, 390);
  await page.mouse.click(other.x, other.y);
  await page.keyboard.press('Delete');
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  const first = saved.at(-1).elements.find((e) => e.id === 'n1');
  assert.deepEqual([first.x, first.y], [0, 0], 'the click that jittered moved the note');
  assert.deepEqual(failures, []);
});

test('chromium: a note put by its key lands where the pointer last was, and a second never stands on the first (§8.1, L-5)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, canvas } = await open(browser);
  t.after(() => context.close());
  // The pointer rests on the empty board below the notes; N puts a note there, twice.
  const rest = await screenOf(page, 500, 400);
  await page.mouse.move(rest.x, rest.y);
  await canvas.focus();
  const before = await canvas.locator('g.object.sticky').count();
  for (const words of ['One', 'Two']) {
    await canvas.focus();
    await page.keyboard.press('n');
    await page.getByRole('textbox', { name: 'Words' }).fill(words);
    await page.keyboard.press('Escape');
    await page.getByRole('textbox', { name: 'Words' }).waitFor({ state: 'detached', timeout: 5_000 });
  }
  await page.waitForFunction((n) => document.querySelectorAll('svg[role=application] g.object.sticky').length === n, before + 2, { timeout: 5_000 });
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  const put = saved.at(-1).elements.filter((e) => !ELEMENTS.some((each) => each.id === e.id));
  assert.equal(put.length, 2, 'the save does not carry the two notes');
  const [first, second] = put;
  // The first is centred on the pointer's board point, the second stands clear of it to its right.
  assert.equal(first.x + first.width / 2, 500, 'the first note is not where the pointer rested');
  assert.equal(first.y + first.height / 2, 400);
  assert.ok(second.x >= first.x + first.width, `the second note stands on the first: ${first.x} and ${second.x}`);
  assert.equal(second.y, first.y);
  // Near the room's end, three notes put by the key stay in the visible room: no step aside leaves it (§8.1).
  const svg = await canvas.boundingBox();
  const dock = await page.getByRole('toolbar').filter({ has: page.getByRole('button', { name: /^Sticky note/u }) }).first().boundingBox();
  await page.mouse.move(svg.x + svg.width - 100, svg.y + svg.height / 2);
  for (let i = 0; i < 3; i += 1) {
    await canvas.focus();
    await page.keyboard.press('n');
    await page.getByRole('textbox', { name: 'Words' }).fill(`Edge ${i + 1}`);
    await page.keyboard.press('Escape');
    await page.getByRole('textbox', { name: 'Words' }).waitFor({ state: 'detached', timeout: 5_000 });
    const note = await canvas.locator('g.object.sticky.chosen').boundingBox();
    assert.ok(note.x >= svg.x && note.x + note.width <= svg.x + svg.width + 1 && note.y + note.height <= dock.y, `note ${i + 1} landed out of the visible room: ${JSON.stringify(note)}`);
  }
  // The board moved until the chosen note stands beyond either edge: its bar stays inside its room.
  for (const dx of [-1600, 3200]) {
    await page.mouse.move(svg.x + svg.width / 2, svg.y + svg.height / 2);
    await page.mouse.wheel(dx, 0);
    await page.waitForFunction(() => { const b = document.querySelector('[data-board-bar]')?.getBoundingClientRect(); const r = document.querySelector('[data-board-room]')?.getBoundingClientRect(); return b && r && b.x >= r.x - 1 && b.right <= r.right + 1; }, null, { timeout: 5_000 })
      .catch(async () => assert.fail(`the bar left its room: ${JSON.stringify([await page.locator('[data-board-bar]').boundingBox(), await page.locator('[data-board-room]').boundingBox()])}`));
  }
  assert.deepEqual(failures, []);
});

test('chromium: several chosen have one box with eight grips; a grip sizes them together from the opposite side; a quick handle puts a neighbour (§5.2)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, canvas } = await open(browser);
  t.after(() => context.close());
  // One note: eight grips, the turn above, and three quick handles: the top side's middle is the turn's (§5.8).
  let at = await screenOf(page, 80, 70);
  await page.mouse.click(at.x, at.y);
  const set = canvas.locator('[data-handle-set]');
  await set.waitFor({ timeout: 5_000 });
  assert.equal(await set.count(), 1);
  assert.deepEqual(await set.locator('[data-handle]').evaluateAll((all) => all.map((h) => h.getAttribute('data-handle')).sort()),
    ['e', 'n', 'ne', 'nw', 'quick-e', 'quick-s', 'quick-w', 'rotate', 's', 'se', 'sw', 'w']);
  // The outline stands 2 px outside the note's edge, clear of it; the grips stand on the edge (scene select).
  const corner = await screenOf(page, 0, 0);
  const outline = await set.locator('rect.outline').boundingBox();
  // Its box holds half its 2 px stroke: the line's middle stands 2 px out, its outer edge 3 px.
  assert.ok(Math.abs(outline.x - (corner.x - 3)) < 0.6 && Math.abs(outline.y - (corner.y - 3)) < 0.6, `the outline does not stand 2 px outside the note: ${outline.x},${outline.y} against ${corner.x},${corner.y}`);
  const nw = await set.locator('[data-handle=nw] .mark').boundingBox();
  assert.ok(Math.abs(nw.x + nw.width / 2 - corner.x) < 0.6, 'the corner grip does not stand on the note\'s corner');

  // Two notes boxed: one box round both, its grips and the turn, and no quick handle (§5.2).
  // From below the end of the two, where the bar above the first does not stand.
  const release = await drag(page, { x: 400, y: 160 }, { x: -20, y: -20 });
  await release();
  assert.equal(await set.count(), 1, 'several chosen do not share one box');
  assert.deepEqual(await set.locator('[data-handle]').evaluateAll((all) => all.map((h) => h.getAttribute('data-handle')).sort()), ['e', 'n', 'ne', 'nw', 'rotate', 's', 'se', 'sw', 'w']);
  // The end grip of the box 0–380 dragged to 760: both double in width, the second moves out to 440.
  const grip = await set.locator('[data-handle=e]').boundingBox();
  const to = await screenOf(page, 760, 70);
  await page.mouse.move(grip.x + grip.width / 2, grip.y + grip.height / 2);
  await page.mouse.down();
  await page.mouse.move(to.x, to.y, { steps: 6 });
  await page.mouse.up();
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  const byId = Object.fromEntries(saved.at(-1).elements.map((e) => [e.id, e]));
  assert.deepEqual([byId.n1.x, byId.n1.width], [0, 320], 'the first note was not sized from the held side');
  assert.deepEqual([byId.n2.x, byId.n2.width], [440, 320], 'the second note did not keep its share of the box');
  assert.deepEqual([byId.n1.height, byId.n2.height], [140, 140], 'a side grip changed the height');

  // A quick handle pressed and let go without a drag puts the note's neighbour on that side.
  at = await screenOf(page, 80, 400);
  await page.mouse.click(at.x, at.y);
  const objects = await canvas.locator('g.object').count();
  const quick = await set.locator('[data-handle=quick-s]').boundingBox();
  await page.mouse.click(quick.x + quick.width / 2, quick.y + quick.height / 2);
  await page.waitForFunction((n) => document.querySelectorAll('svg[role=application] g.object').length === n, objects + 1, { timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: a stroke sized by a grip keeps its points inside its box, and the board saves it', async (t) => {
  const browser = await sharedChromium(t);
  const stroke = { id: 's1', kind: 'STROKE', x: 300, y: 520, width: 100, height: 50, points: [0, 0, 33.3, 10, 100, 50], color_token: 'violet' };
  const { page, context, failures, saved, canvas } = await open(browser, { elements: [...ELEMENTS, stroke] });
  t.after(() => context.close());
  // Clear of the dock: a box this small keeps its corner grips outside it (U1).
  const on = await screenOf(page, 350, 545);
  await page.mouse.click(on.x, on.y);
  const grip = await canvas.locator('[data-handle-set] [data-handle=se]').boundingBox();
  // A point between pixels: the box rounds to whole units, the points must stay inside it.
  const to = await screenOf(page, 581.06, 660.4);
  await page.mouse.move(grip.x + grip.width / 2, grip.y + grip.height / 2);
  await page.mouse.down();
  await page.mouse.move(to.x + 0.37, to.y + 0.41, { steps: 6 });
  await page.mouse.up();
  const answer = await page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  assert.equal(answer.status(), 200, 'the server refused the sized stroke');
  const sized = saved.at(-1).elements.find((e) => e.id === 's1');
  assert.ok(sized.width > 200, `the stroke was not sized: ${sized.width}`);
  sized.points.forEach((v, i) => assert.ok(v >= 0 && v <= (i % 2 === 0 ? sized.width : sized.height), `point ${v} lies outside ${sized.width}×${sized.height}`));
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  assert.deepEqual(failures, []);
});

test('chromium: Alt and a drag put a copy and move it, the original stays; a double click on the empty board puts a note there, editing (§5.3)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, canvas } = await open(browser);
  t.after(() => context.close());
  // The lone note below, dragged 300 to the end with Alt held.
  const release = await drag(page, { x: 80, y: 400 }, { x: 380, y: 400 }, 'Alt');
  await release();
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  let elements = saved.at(-1).elements;
  assert.equal(elements.length, ELEMENTS.length + 1, 'Alt and a drag did not put a copy');
  const original = elements.find((e) => e.id === 'n4');
  const copied = elements.find((e) => !ELEMENTS.some((each) => each.id === e.id));
  assert.deepEqual([original.x, original.y], [0, 320], 'the original moved');
  assert.deepEqual([copied.text, copied.x, copied.y], ['Flaky tests', 300, 320], 'the copy was not moved by the drag');
  // The copy names its maker, who made it now.
  const choice = await chosen(canvas);
  assert.ok(choice.length === 1 && choice[0].startsWith('Flaky tests') && choice[0] !== 'Flaky tests', `the copy is not the choice: ${choice}`);

  // A double click on the empty board: a note at that point, its field open.
  const at = await screenOf(page, 600, 500);
  await page.mouse.dblclick(at.x, at.y);
  const field = page.getByRole('textbox', { name: 'Words' });
  await field.waitFor({ timeout: 5_000 });
  await field.fill('Double');
  await page.keyboard.press('Escape');
  await field.waitFor({ state: 'detached', timeout: 5_000 });
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && (response.request().postData() ?? '').includes('"Double"'), { timeout: 10_000 });
  elements = saved.at(-1).elements;
  const note = elements.find((e) => e.text === 'Double');
  assert.ok(note, 'the double click put no note');
  assert.equal(note.kind, 'STICKY');
  assert.deepEqual([note.x + note.width / 2, note.y + note.height / 2], [600, 500], 'the note is not where the double click was');
  assert.deepEqual(failures, []);
});

test('chromium: a double click on a file card opens the viewer on its file, before the live document holds the board too (§5.3)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: KINDS, isLive: false });
  t.after(() => context.close());
  await canvas.locator('g.card.file').getByText('survey.dwg').waitFor({ state: 'attached', timeout: 10_000 });
  const at = await screenOf(page, 580, 320);
  await page.mouse.dblclick(at.x, at.y);
  const viewer = page.getByRole('dialog', { name: 'File viewer' });
  await viewer.waitFor({ timeout: 5_000 });
  assert.equal((await viewer.getByRole('heading', { level: 2 }).textContent()).trim(), 'survey.dwg');
  assert.equal(await page.getByRole('textbox', { name: 'Words' }).count(), 0, 'the double click put a note as well');
  assert.deepEqual(failures, []);
});

test('chromium: a save the server refuses as too large is said on the screen, and the board keeps the change (UC-CNV-01 check 24)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, canvas } = await open(browser, { refuses: true, clock: true });
  t.after(() => context.close());
  await canvas.focus();
  await page.keyboard.press('Tab');
  const answered = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 5_000 });
  await page.keyboard.press('Delete');
  // The save leaves after its pause, run on the page's clock.
  await page.clock.runFor(2_000);
  const refused = await answered;
  assert.equal(refused.status(), 422);
  assert.equal(saved.at(-1).elements.length, ELEMENTS.length - 1, 'the save did not carry the change');
  assert.equal(await canvas.locator('g.object').count(), ELEMENTS.length - 1, 'the board lost the change the server refused');
  // The title island says the save failed, on its surface; the note below names the consequence and offers Try again (scene states).
  const status = page.locator('[data-board-status]');
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.trim() === 'Not saved', null, { timeout: 5_000 });
  assert.equal(await status.getAttribute('data-tone'), 'danger');
  const note = page.locator('[data-board-save-failed]');
  // Said once, in the note, the sizes as a person reads them; no toast says it again (scene states).
  assert.match(await note.textContent(), /Saving failed\.\s*A whiteboard's objects may take at most 4\.2 MB; these take 6 kB more\.\s*Your changes stay on this device/u);
  assert.equal(await page.locator('.toast[data-tone=danger]').count(), 0, 'a toast says the failed save a second time');
  const asked = saved.length;
  // Waited for before the press: the save leaves at once, and its answer can arrive before the click returns.
  const retried = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  await note.getByRole('button', { name: 'Try again' }).click();
  await retried;
  assert.equal(saved.length, asked + 1, 'Try again sent no save');
  await status.waitFor();
  assert.equal(await page.locator('.toast[data-tone=danger]').count(), 0, 'Try again\'s refusal was said as a toast');
  assert.deepEqual(failures, []);
});

test('chromium: offline, the title island counts the changes not sent yet, on its warning surface (scene states)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas, socket } = await open(browser);
  t.after(() => context.close());
  socket.isDown = true;
  socket.close();
  await page.waitForFunction(() => /Not connected/u.test(document.querySelector('[data-board-status]')?.textContent ?? ''), null, { timeout: 10_000 });
  await canvas.focus();
  await page.keyboard.press('Tab');
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('ArrowRight');
  const status = page.locator('[data-board-status]');
  await page.waitForFunction(() => /^\d+ changes? not sent yet$/u.test(document.querySelector('[data-board-status]')?.textContent.trim() ?? ''), null, { timeout: 5_000 });
  assert.equal(await status.getAttribute('data-tone'), 'warning');
  assert.equal(await status.getAttribute('data-glyph'), 'cloud-off');
  assert.deepEqual(failures.filter((each) => !/WebSocket/u.test(each)), []);
});

test('chromium 390 px: on a phone the bar\'s line says how full the board is, and the banner its title alone (W-14, scene states)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { limits: { max_board_elements: 6 }, width: 390, height: 844 });
  t.after(() => context.close());
  const line = page.locator('[data-bar=note]');
  await page.waitForFunction(() => document.querySelector('[data-bar=note]')?.textContent.includes('full'), null, { timeout: 10_000 });
  assert.match(await line.textContent(), /^Saved · 83 % full$/u);
  const note = page.locator('[data-board-fullness]');
  assert.equal((await note.textContent()).trim(), 'This whiteboard is 83 % full.', 'the phone\'s banner carries more than its title');
  const box = await note.boundingBox();
  const stage = await page.getByRole('application').boundingBox();
  assert.ok(box.width > stage.width - 40, `the banner does not stand across the top: ${box.width} of ${stage.width}`);
  // It stands below the top islands, never over one (scene states).
  for (const island of await page.locator('[data-board-island]').all()) {
    const at = await island.boundingBox();
    if (at && at.height > 0) assert.ok(box.y >= at.y + at.height, `the banner covers an island: ${JSON.stringify([box, at])}`);
  }
  // A chosen note has its grips and its three quick handles on a phone too, each a thumb's press (§5.8, §13 2.5.8).
  const on = await screenOf(page, 80, 100);
  await page.mouse.click(on.x, on.y);
  await page.getByRole('application').locator('[data-handle-set]').waitFor({ timeout: 5_000 });
  assert.deepEqual(await page.getByRole('application').locator('[data-handle^=quick]').evaluateAll((all) => all.map((e) => e.dataset.handle)), ['quick-e', 'quick-s', 'quick-w'], 'a phone draws no quick handles');
  const press = await page.locator('[data-handle="quick-e"] .hit').boundingBox();
  assert.ok(press && press.width >= 44 - 0.5, `a quick handle's press is ${press?.width} px wide on a phone`);
  assert.deepEqual(failures, []);
});

test('chromium 390 px: a note\'s ⋯ on a phone\'s bar lists the folded acts by their names, each with its glyph, and no More inside More (scene select)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { width: 390, height: 844 });
  t.after(() => context.close());
  const on = await screenOf(page, 80, 70);
  await page.mouse.click(on.x, on.y);
  await page.getByRole('button', { name: 'Properties' }).click();
  await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
  const items = page.getByRole('menuitem');
  await items.first().waitFor({ timeout: 5_000 });
  const rows = await items.evaluateAll((all) => all.map((each) => ({ name: each.textContent.trim(), glyph: !!each.querySelector('svg') })));
  assert.deepEqual(rows.slice(0, 3).map((row) => row.name), ['Italic', 'Bulleted list', 'Align'], `the folded acts: ${JSON.stringify(rows)}`);
  assert.ok(rows.every((row) => row.name !== 'More'), `More stands inside More: ${JSON.stringify(rows)}`);
  assert.ok(rows.slice(0, 3).every((row) => row.glyph), `a folded act has no glyph: ${JSON.stringify(rows)}`);
  assert.deepEqual(failures, []);
});

/** The bar's items in their order, as `data-bar` names them; those folded under ⋯ apart. */
const barOf = (page) => page.locator('[data-board-bar]').evaluate((bar) => {
  const all = [...bar.querySelectorAll('[data-bar]')];
  return { shown: all.filter((e) => !e.closest('[hidden]')).map((e) => e.dataset.bar), folded: all.filter((e) => e.closest('[hidden]')).map((e) => e.dataset.bar), name: bar.querySelector('[role=toolbar]')?.getAttribute('aria-label') };
});

/** A click on a board point that waits for the bar. */
const clickFor = (page) => async (x, y, modifiers, what = '') => {
  const at = await screenOf(page, x, y);
  if (modifiers) await page.keyboard.down(modifiers);
  await page.mouse.click(at.x, at.y);
  if (modifiers) await page.keyboard.up(modifiers);
  await page.locator('[data-board-bar]').waitFor({ timeout: 5_000 }).catch(() => assert.fail(`${what}: no bar after the click at ${x},${y}`));
};

/**
 * Whether a bar's control whose menu is open takes the pressed look, the accent's tint and edge, as
 * the scene draws the size control and the newer kind's ⋯ (scene select).
 */
const openLook = async (page, control) => {
  await control.click();
  // A menu (⋯) or a popover (the size control's, with its samples) stands open.
  await page.waitForFunction((button) => button.getAttribute('aria-expanded') === 'true', await control.elementHandle(), { timeout: 5_000 });
  const look = await control.evaluate((button) => {
    const probe = document.createElement('i');
    button.after(probe);
    probe.style.background = 'var(--accent-primary-subtle)';
    probe.style.borderColor = 'var(--accent-primary)';
    const want = getComputedStyle(probe);
    const got = getComputedStyle(button);
    const out = { background: got.backgroundColor === want.backgroundColor, edge: got.borderTopColor === want.borderTopColor };
    probe.remove();
    return out;
  });
  await page.keyboard.press('Escape');
  return look;
};

/** The acts of a menu, in their order. */
const labelsOf = (menu) => menu.getByRole('menuitem').evaluateAll((all) => all.map((item) => item.querySelector('.label')?.textContent.trim()));

test('chromium: the bar holds each kind\'s row in the concept\'s order, the locked bar, and several\'s (§11.3)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: KINDS });
  t.after(() => context.close());
  const click = clickFor(page);
  const rows = [
    ['a note', 80, 70, 'Sticky note', ['colour', 'text.size', 'text.bold', 'text.italic', 'text.list', 'text.align', 'comment', 'lock', 'task.make', 'more']],
    ['a shape', 320, 50, 'Shape', ['shape.outline', 'shape.fill', 'line.style', 'text.size', 'text.bold', 'text.italic', 'text.align', 'comment', 'lock', 'task.make', 'more']],
    ['a text', 580, 20, 'Text', ['text.size', 'text.bold', 'text.italic', 'text.list', 'text.align', 'colour', 'comment', 'lock', 'more']],
    ['a connector', 200, 60, 'Connector', ['line.style', 'connector.route', 'connector.head.start', 'connector.head.end', 'connector.label', 'comment', 'lock', 'more']],
    ['a frame by its name', 1100, -12, 'Frame', ['colour', 'line.style', 'task.make', 'comment', 'lock', 'more']],
    ['a stroke', 100, 300, 'Drawing', ['colour', 'line.style', 'comment', 'lock', 'more']],
    ['a picture', 320, 320, 'Picture', ['comment', 'lock', 'more']],
    ['a file', 580, 320, 'File', ['file.open', 'comment', 'lock', 'more']],
    ['a card', 120, 530, 'Card', ['card.open', 'comment', 'lock', 'more']],
    ['a locked note', 400, 530, 'Sticky note', ['lock', 'comment', 'more']],
  ];
  for (const [what, x, y, name, row] of rows) {
    await page.keyboard.press('Escape');
    await click(x, y, undefined, what);
    const bar = await barOf(page);
    assert.deepEqual(bar.shown, row, `${what}: the bar's row`);
    assert.deepEqual(bar.folded, [], `${what}: something folded at 1440 px`);
    assert.equal(bar.name, name, `${what}: the bar is not named by its object`);
  }
  // A bar's control whose menu is open takes the pressed look; the newer kind's ⋯ is walked below.
  await page.keyboard.press('Escape');
  await click(80, 70);
  assert.deepEqual(await openLook(page, page.locator('[data-bar="text.size"]').getByRole('button', { name: /^Size: /u })), { background: true, edge: true }, 'the size control open is not pressed');
  // A chosen frame: one line, the selection's, and its name in the accent (scene select).
  await page.keyboard.press('Escape');
  await click(1100, -12);
  assert.equal(await canvas.locator('g.frame.chosen path').evaluate((p) => getComputedStyle(p).stroke), 'none', 'a chosen frame draws two lines');
  // A file's and a card's open act reads Open, as the scene draws it; its name keeps the object.
  await page.keyboard.press('Escape');
  await click(580, 320);
  const opens = page.locator('[data-bar="file.open"] button');
  assert.deepEqual([(await opens.textContent()).trim(), await opens.getAttribute('aria-label')], ['Open', 'Open the file']);
  // Enter opens a file (§11.4), so its menu draws the key on that act alone; its caption is edited from the menu, without a key.
  const fileAt = await screenOf(page, 580, 320);
  await page.mouse.click(fileAt.x, fileAt.y, { button: 'right' });
  const fileMenu = page.getByRole('menu', { name: 'File' });
  await fileMenu.waitFor({ timeout: 5_000 });
  const fileActs = await fileMenu.getByRole('menuitem').evaluateAll((all) => all.map((item) => [item.querySelector('.label').textContent, item.getAttribute('aria-keyshortcuts')]));
  assert.deepEqual(fileActs.filter(([, keys]) => keys === 'Enter').map(([label]) => label), ['Open the file'], 'the file\'s menu draws Enter on another act');
  assert.deepEqual(fileActs.filter(([label]) => label === 'Edit the words'), [['Edit the words', null]], 'a file\'s menu does not offer its caption to edit without a key');
  await fileMenu.getByRole('menuitem', { name: 'Edit the words' }).click();
  await page.getByRole('textbox', { name: 'Words' }).waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await page.getByRole('textbox', { name: 'Words' }).waitFor({ state: 'detached', timeout: 5_000 });
  // A note's bar stands clear of its quick handles; a text has its own three.
  await page.keyboard.press('Escape');
  await click(80, 70);
  const bar = await page.locator('[data-board-bar]').boundingBox();
  for (const quick of await canvas.locator('[data-handle^=quick] .disc').all()) {
    const q = await quick.boundingBox();
    assert.ok(q.y + q.height <= bar.y || q.y >= bar.y + bar.height || q.x + q.width <= bar.x || q.x >= bar.x + bar.width, 'the bar covers a quick handle');
  }
  await page.keyboard.press('Escape');
  await click(580, 20);
  // A text turns: three quick handles, its top side's middle the turn's (§5.8).
  assert.equal(await canvas.locator('[data-handle^=quick]').count(), 3, 'a text has not its three quick handles');
  assert.equal(await canvas.locator('[data-handle="quick-n"]').count(), 0, 'a text\'s top quick handle stands on its turn');
  // The locked bar: its lock pressed, reading Unlock in a word; the locked note carries its mark, named Locked (scene select).
  await page.keyboard.press('Escape');
  await click(400, 530);
  const unlock = page.locator('[data-board-bar]').getByRole('button', { name: 'Unlock' });
  assert.equal(await unlock.getAttribute('aria-pressed'), 'true', 'the locked bar\'s lock is not pressed');
  assert.equal((await unlock.textContent()).trim(), 'Unlock', 'the locked bar does not say Unlock');
  const lockMark = canvas.getByRole('img', { name: 'Locked' }).first();
  const mark = await lockMark.locator('circle').boundingBox();
  const glyph = await lockMark.locator('svg').boundingBox();
  const corner = await screenOf(page, 480, 460);
  const centred = (b) => Math.abs(b.x + b.width / 2 - corner.x) < 2 && Math.abs(b.y + b.height / 2 - corner.y) < 2;
  assert.ok(centred(mark) && centred(glyph) && glyph.width < mark.width, `the lock mark does not stand at the top end corner: ${JSON.stringify({ mark, glyph, corner })}`);
  // The bar keeps the scene's air above the box: it covers neither the mark nor the box's top (scene select).
  const lockedBar = await page.locator('[data-board-bar]').boundingBox();
  assert.ok(lockedBar.y + lockedBar.height <= mark.y, `the bar covers the lock mark: ${JSON.stringify([lockedBar, mark])}`);
  assert.ok(corner.y - (lockedBar.y + lockedBar.height) >= 18, `the bar stands ${corner.y - (lockedBar.y + lockedBar.height)} px above the box`);
  // Hovered, the mark says its name and what a lock does in the design system's bubble, under the
  // mark, and keeps its own name (scenes select and states).
  await page.mouse.move(mark.x + mark.width / 2, mark.y + mark.height / 2);
  const bubble = page.getByRole('tooltip').filter({ hasText: 'Not moved, changed or deleted until someone unlocks it.' });
  await bubble.waitFor();
  assert.match(await bubble.textContent(), /^Locked/u);
  const said = await bubble.boundingBox();
  assert.ok(said.y >= mark.y + mark.height - 1 && Math.abs(said.x + said.width / 2 - corner.x) < 2, `the lock's bubble does not stand under its mark: ${JSON.stringify([said, mark])}`);
  assert.equal(await lockMark.getAttribute('aria-describedby'), await bubble.getAttribute('id'));
  assert.equal(await canvas.locator('[data-lock-mark] title').count(), 0, 'the mark keeps a native title beside its bubble');
  // Pressed, the mark takes no focus from the board and draws no outline of the browser's own.
  await page.mouse.click(mark.x + mark.width / 2, mark.y + mark.height / 2);
  const pressed = await lockMark.evaluate((node) => ({ onMark: node.contains(document.activeElement), onBoard: document.activeElement?.getAttribute('role'), outline: getComputedStyle(node).outlineStyle }));
  assert.deepEqual(pressed, { onMark: false, onBoard: 'application', outline: 'none' }, 'a press on the lock mark focuses the mark, not the board');
  // The chosen box's dashed line stops at the mark's disc: the mark is drawn over it.
  assert.ok(await canvas.evaluate((svg) => {
    const box = svg.querySelector('[data-handle-set]');
    const lock = svg.querySelector('[data-lock-mark]');
    return !!box && !!lock && !!(box.compareDocumentPosition(lock) & Node.DOCUMENT_POSITION_FOLLOWING);
  }), 'the chosen box\'s line runs over the lock mark');
  // A flat stroke has its four corner grips outside its box (a box too small for eight keeps its corners, U1),
  // and keeps its ink; a chosen connector draws its head in the accent, as its line.
  await page.keyboard.press('Escape');
  await click(100, 300);
  assert.deepEqual(await canvas.locator('[data-handle]').evaluateAll((all) => all.map((e) => e.dataset.handle)), ['nw', 'ne', 'se', 'sw'], 'a stroke has no grips');
  await page.keyboard.press('Escape');
  await click(200, 60);
  // The connector's bar stands clear of the objects it joins, over neither's words (scene select).
  const lineBar = await page.locator('[data-board-bar]').boundingBox();
  for (const [x0, y0, x1, y1] of [[0, 0, 160, 140], [240, 0, 400, 100]]) {
    const a = await screenOf(page, x0, y0);
    const b = await screenOf(page, x1, y1);
    assert.ok(lineBar.y + lineBar.height <= a.y || lineBar.y >= b.y || lineBar.x + lineBar.width <= a.x || lineBar.x >= b.x, `the connector's bar covers an end at ${x0},${y0}`);
  }
  const line = canvas.locator('g.connector.chosen path').first();
  // One marker per head kind and colour (§6.3): the chosen arrow's, an open head drawn by its line.
  assert.equal(await line.getAttribute('marker-end'), 'url(#wb-head-arrow-chosen)');
  assert.equal(await canvas.locator('#wb-head-arrow-chosen path').evaluate((p) => getComputedStyle(p).stroke), await line.evaluate((p) => getComputedStyle(p).stroke), 'the head is not drawn in the line\'s accent');
  // The route item carries a caret and its menu marks the route that holds.
  await page.locator('[data-bar="connector.route"] button').click();
  const routes = page.getByRole('menu', { name: 'Route' });
  await routes.waitFor({ timeout: 5_000 });
  assert.equal(await routes.getByRole('menuitemradio', { name: 'Straight' }).getAttribute('aria-checked'), 'true');
  await page.keyboard.press('Escape');
  // A text's colour is its words': choosing one colours them.
  await page.keyboard.press('Escape');
  await click(580, 20);
  await page.locator('[data-bar="colour"] button').click();
  const colours = page.locator('[data-board-colours]');
  await colours.waitFor({ timeout: 5_000 });
  assert.match(await colours.textContent(), /^\s*Colour Ink/u, 'the colour popover has no heading naming the colour');
  assert.deepEqual(await colours.getByRole('radio').evaluateAll((all) => all.map((r) => r.getAttribute('aria-label'))), ['Amber', 'Orange', 'Red', 'Magenta', 'Violet', 'Blue', 'Teal', 'Green', 'Lime', 'Slate']);
  await colours.getByRole('radio', { name: 'Blue' }).click();
  await page.waitForFunction(() => document.querySelector('[role=application] g.text.chosen .words')?.style.fill.includes('label-blue'), null, { timeout: 5_000 });
  await page.keyboard.press('Escape');
  // The size item carries a caret; its popover draws S, M, L and XL with their samples, the title
  // steps, Larger and Smaller, and marks the size that holds (scene select, panel 14).
  await page.keyboard.press('Escape');
  await click(80, 70);
  assert.equal(await page.locator('[data-bar="text.size"] .caret').count(), 1, 'the size item has no caret');
  await page.locator('[data-bar="text.size"] button').click();
  const sizes = page.locator('[data-board-sizes]');
  await sizes.waitFor({ timeout: 5_000 });
  assert.deepEqual(await sizes.locator('.named button').evaluateAll((all) => all.map((item) => item.textContent.trim())), ['Aa S · small', 'Aa M · normal', 'Aa L · large', 'Aa XL · title'], 'the size rows (scene select)');
  assert.deepEqual(await sizes.locator('.titles button').evaluateAll((all) => all.map((item) => item.textContent.trim())), ['32', '48', '64', '96', '144'], 'the title steps');
  assert.deepEqual(await sizes.locator('.steps button').evaluateAll((all) => all.map((item) => item.textContent.trim())), ['Larger', 'Smaller']);
  assert.equal(await sizes.locator('[data-size="14"]').getAttribute('aria-pressed'), 'true', 'the size that holds is not marked');
  const samples = await sizes.locator('.sample').evaluateAll((all) => all.map((each) => Number.parseFloat(getComputedStyle(each).fontSize)));
  assert.ok(samples.every((each, i) => i === 0 || each > (samples[i - 1] ?? 0)), `each sample is drawn larger than the one before: ${samples}`);
  await page.keyboard.press('Escape');
  // ⋯ opens the object's menu whole, the same list a right click opens (§11.3).
  await page.keyboard.press('Escape');
  await click(80, 70);
  const more = page.getByRole('menu', { name: 'More' });
  await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
  await more.waitFor({ timeout: 5_000 });
  const fromBar = await labelsOf(more);
  await page.keyboard.press('Escape');
  const noteAt = await screenOf(page, 80, 70);
  await page.mouse.click(noteAt.x, noteAt.y, { button: 'right' });
  const noteMenu = page.locator('[role=menu]').last();
  await noteMenu.waitFor({ timeout: 5_000 });
  assert.deepEqual(fromBar, await labelsOf(noteMenu), 'a note: ⋯ and the object\'s menu differ');
  await page.keyboard.press('Escape');
  // Several: the note, Shift and the shape.
  await page.keyboard.press('Escape');
  await click(80, 70);
  await click(320, 50, 'Shift');
  const several = await barOf(page);
  assert.deepEqual(several.shown, ['several.count', 'colour', 'arrange.align', 'group', 'task.make', 'comment', 'lock', 'more'], 'several: the bar\'s row');
  assert.equal(several.name, 'Several chosen · 2');
  // The count in the secondary tone, a seam after it (scene select).
  const count = page.locator('[data-bar="several.count"]');
  assert.equal((await count.textContent()).trim(), '2 chosen');
  assert.equal(await count.locator('.seam').count(), 1, 'no seam after the count');
  assert.equal(await count.locator('.bar-words').evaluate((e) => getComputedStyle(e).color), await page.evaluate(() => { const probe = document.createElement('span'); probe.style.color = 'var(--text-secondary)'; document.body.append(probe); const c = getComputedStyle(probe).color; probe.remove(); return c; }), 'the count is not in the secondary tone');
  // Shift and a click choose; they select none of the words drawn as the page's text.
  assert.equal(await page.evaluate(() => String(window.getSelection()).trim()), '', 'choosing selected the words as text');
  assert.equal(await canvas.locator('[data-handle-set]').count(), 1);
  assert.deepEqual(failures, []);
});

// A newer client wrote two objects of a kind this release does not know into the live document;
// the server's scene holds neither. The board keeps and draws them (specification-client.md §3.4),
// and the save it owes is refused, as the server refuses an unknown kind (specification.md §2.10):
// the note says the true cause in the information tone, with *Show the object* (D-29).
test('chromium: an object from a newer Hubtask has its bar and its menu and no handle; the save that holds it is refused, said in a quiet note, and the board keeps it (§11.3, §3.4, §3.5)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, canvas, socket } = await open(browser, { elements: KINDS, drawing: drawingOf([...KINDS, ...NEWER]), clock: true });
  t.after(() => context.close());
  const click = clickFor(page);
  const places = canvas.locator('g.unknown[data-unknown-kind=HOLOGRAM]');
  assert.equal(await places.count(), 2, 'the live document\'s objects of a newer kind are not drawn');
  // The note's status stands mounted and empty before the refusal, and takes its sentence then.
  const region = page.locator('[data-board-held-region]');
  assert.equal((await region.textContent()).trim(), '', 'the status mounted before the refusal holds words');
  const mounted = await region.getByRole('status').elementHandle();

  // The live document holds what the server's scene does not: past the pause the saver saves it,
  // carrying both objects as the newer client wrote them, and the server refuses it.
  await page.clock.runFor(2_000);
  const note = page.locator('[data-board-held]');
  await note.waitFor({ timeout: 10_000 });
  assert.ok(await mounted.evaluate((status) => status.isConnected && status.textContent.includes('newer version of Hubtask')), 'the sentence came in a status inserted with it');
  const sent = saved.at(-1).elements.filter((e) => e.kind === 'HOLOGRAM');
  assert.deepEqual(sent.map((e) => [e.id, e.locked === true]), [['k-newer', false], ['k-newer-locked', true]], 'the save does not carry the newer objects as they stand');
  assert.equal(saved.length, 1, 'more than one save before the note');
  // Said once, below the title island, as a status in the information tone; the title takes no danger tone.
  assert.equal((await note.textContent()).replace(/\s+/gu, ' ').trim(), 'This whiteboard holds an object from a newer version of Hubtask, which this version cannot save. Your changes reach the others live and are saved as soon as someone with the newer version has the board open. Show the object');
  assert.equal(await note.getByRole('status').count(), 1, 'the note is not a status');
  assert.equal(await note.locator('[data-tone=info]').count(), 1, 'the note is not in the information tone');
  assert.equal(await page.locator('[data-board-save-failed]').count(), 0, 'the save is said as failed');
  assert.equal(await page.locator('[data-board-status]').textContent().then((text) => text.trim()), 'Not saved');
  assert.equal(await page.locator('[data-board-status]').getAttribute('data-tone'), null, 'the title says it in the danger tone');
  assert.equal(await page.locator('.toast[data-tone=danger]').count(), 0, 'a toast says the failed save a second time');
  assert.equal(await note.getByRole('button', { name: 'Reload' }).count(), 0, 'Reload without a newer build');
  // The refused writer steps aside at once, so a newer writer saves.
  assert.ok(socket.sent.some((message) => message.includes('"saves":false')), 'the writer did not say it saves no more');
  assert.equal(await places.count(), 2, 'the board dropped the objects the server refused');

  // *Show the object* chooses the object the refusal names; its bar offers Remove.
  await note.getByRole('button', { name: 'Show the object' }).click();
  assert.equal((await barOf(page)).name, 'An object from a newer Hubtask', 'Show the object chose nothing of a newer kind');
  // Said as what it draws, never by its raw kind.
  await page.waitForFunction(() => [...document.querySelectorAll('[aria-live]')].some((region) => region.textContent.includes('An object from a newer Hubtask chosen')), null, { timeout: 5_000 });
  await page.keyboard.press('Escape');

  // Its bar: the lock and ⋯, named by what it is; no handle; ⋯ open is pressed and holds Remove alone.
  await click(640, 520, undefined, 'an object from a newer Hubtask');
  const bar = await barOf(page);
  assert.deepEqual([bar.shown, bar.folded, bar.name], [['lock', 'more'], [], 'An object from a newer Hubtask'], 'the newer kind\'s bar');
  assert.equal(await canvas.locator('[data-handle]').count(), 0, 'an object from a newer Hubtask has handles');
  assert.deepEqual(await openLook(page, page.locator('[data-board-bar]').getByRole('button', { name: 'More' })), { background: true, edge: true }, 'the newer kind\'s ⋯ open is not pressed');
  await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
  const more = page.getByRole('menu', { name: 'More' });
  await more.waitFor({ timeout: 5_000 });
  assert.deepEqual((await more.getByRole('menuitem').allTextContents()).map((each) => each.trim()), ['Remove']);
  await page.keyboard.press('Escape');

  // A locked one has the locked bar's acts in ⋯ and in the right click's menu alike, as LOCKED replaces a kind's bar.
  await page.keyboard.press('Escape');
  await click(880, 520, undefined, 'a locked object from a newer Hubtask');
  await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
  await more.waitFor({ timeout: 5_000 });
  const fromBar = await labelsOf(more);
  await page.keyboard.press('Escape');
  const at = await screenOf(page, 880, 520);
  await page.mouse.click(at.x, at.y, { button: 'right' });
  const menu = page.locator('[role=menu]').last();
  await menu.waitFor({ timeout: 5_000 });
  assert.deepEqual(fromBar, await labelsOf(menu), 'a locked object from a newer Hubtask: ⋯ and the object\'s menu differ');
  assert.deepEqual(fromBar, ['Unlock', 'Copy', 'Comment'], 'a locked object from a newer Hubtask: the menu\'s acts');
  await page.keyboard.press('Escape');
  assert.equal(saved.filter((body) => !body.elements.some((e) => e.kind === 'HOLOGRAM')).length, 0, 'a save left the newer objects out');
  assert.deepEqual(failures, []);
});

test('chromium 390 px: Show the object brings the whole object from a newer Hubtask into the room the note leaves (D-29)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: KINDS, drawing: drawingOf([...KINDS, ...NEWER]), clock: true, width: 390, height: 844 });
  t.after(() => context.close());
  await page.clock.runFor(2_000);
  const note = page.locator('[data-board-held]');
  await note.waitFor({ timeout: 10_000 });
  await note.getByRole('button', { name: 'Show the object' }).click();
  const shown = await page.evaluate(() => {
    const box = (el) => { const r = el.getBoundingClientRect(); return { left: r.left, top: r.top, right: r.right, bottom: r.bottom }; };
    return { object: box(document.querySelector('g.unknown.chosen[data-unknown-kind=HOLOGRAM]')), note: box(document.querySelector('[data-board-held]')), stage: box(document.querySelector('[role=application]')) };
  });
  // Whole, with air on every side: its chosen ring is drawn outside its box.
  assert.ok(shown.object.left > shown.stage.left && shown.object.right < shown.stage.right, `the object stands at a side: ${JSON.stringify(shown)}`);
  assert.ok(shown.object.top > shown.note.bottom && shown.object.bottom < shown.stage.bottom, `the object is under the note or below the stage: ${JSON.stringify(shown)}`);
  assert.deepEqual(failures, []);
});

// While a writer of the newer version is present, the note names who saves; where the app has heard
// a newer build named on three answers in a row, the note offers *Reload* (D-29).
test('chromium: the note of an object from a newer Hubtask names the newer writer who saves it, and offers Reload once a newer build is out (§3.5)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, socket } = await open(browser, { elements: KINDS, drawing: drawingOf([...KINDS, ...NEWER]), clock: true, build: '/assets/index-newer.js' });
  t.after(() => context.close());
  await page.clock.runFor(2_000);
  const note = page.locator('[data-board-held]');
  await note.waitFor({ timeout: 10_000 });
  assert.equal(await note.getByRole('button', { name: 'Reload' }).count(), 1, 'no Reload with a newer build out');
  assert.equal((await note.textContent()).replace(/\s+/gu, ' ').trim(), 'This whiteboard holds an object from a newer version of Hubtask, which this version cannot save. A newer version is out: reload to get it. Show the object Reload');

  // Ada opens the board with the newer version: she saves it, and this writer sends no save of its own.
  socket.send(awareness(7, 1, { name: 'Ada', writes: 3 }));
  await page.waitForFunction(() => document.querySelector('[data-board-held]')?.textContent.includes('Ada'), null, { timeout: 10_000 });
  // One state at a time: the newer writer's, which says once that the whiteboard is saved; Reload stays offered.
  assert.equal((await note.textContent()).replace(/\s+/gu, ' ').trim(), 'This whiteboard holds an object from a newer version of Hubtask. Ada has the newer version open; it saves the whiteboard with your changes. Show the object Reload');
  const before = saved.length;
  await clickFor(page)(80, 70, undefined, 'the note');
  await page.keyboard.press('ArrowRight');
  await page.clock.runFor(12_000);
  assert.equal(saved.length, before, 'this release saved beside the newer writer');

  // Reload loads the page again.
  await Promise.all([page.waitForEvent('load'), note.getByRole('button', { name: 'Reload' }).click()]);
  assert.deepEqual(failures, []);
});

const patched = (page) => page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
const savedOf = (saved) => Object.fromEntries(saved.at(-1).elements.map((e) => [e.id, e]));

// A table's bar and menu (§7.4, §11.3, scene table): the table's bar, the same bar on a chosen cell,
// ⋯ holding what the right click's menu holds - the table's acts at its ends, or around the chosen
// cell -, a locked table's bar and menu without them, and a reader without a bar or a menu.
test('chromium: a table\'s bar and a cell\'s, ⋯ as the right click\'s menu, a locked table\'s and a reader\'s (§11.3, §7.4)', async (t) => {
  const browser = await sharedChromium(t);
  const table = (id, x, extra = {}) => ({
    id, kind: 'TABLE', x, y: 0, width: 480, height: 103, rows: 3, cols: 3, col_widths: [160, 160, 160],
    cells: [['Was', 'Wer', 'Bis'], ['Review', 'Jana', 'Fr'], ['', '', '']], ...extra,
  });
  const elements = [table('tb', 0), table('tl', 600, { locked: true })];
  const { page, context, failures, canvas } = await open(browser, { elements });
  t.after(() => context.close());
  const TABLE_ROW = ['table.head', 'text.size', 'table.row.add', 'table.col.add', 'comment', 'lock', 'more'];
  const labels = (menu) => menu.locator('[role=menuitem], [role=menuitemradio]').evaluateAll((all) => all.map((item) => item.querySelector('.label').textContent));
  const moreMenu = async () => {
    await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
    const menu = page.getByRole('menu').last();
    await menu.waitFor({ timeout: 5_000 });
    const items = await labels(menu);
    await page.keyboard.press('Escape');
    await menu.waitFor({ state: 'detached', timeout: 5_000 });
    return items;
  };
  const rightMenu = async (x, y) => {
    const at = await screenOf(page, x, y);
    await page.mouse.click(at.x, at.y, { button: 'right' });
    const menu = page.getByRole('menu', { name: 'Table' });
    await menu.waitFor({ timeout: 5_000 });
    const items = await labels(menu);
    await page.keyboard.press('Escape');
    await menu.waitFor({ state: 'detached', timeout: 5_000 });
    return items;
  };
  // The table chosen: its bar as scene table draws it, Kopfzeile pressed, its words named.
  const at = await screenOf(page, 240, 50);
  await page.mouse.click(at.x, at.y);
  await page.locator('[data-board-bar]').waitFor({ timeout: 5_000 });
  let bar = await barOf(page);
  assert.deepEqual([bar.shown, bar.folded, bar.name], [TABLE_ROW, [], 'Table']);
  const head = page.locator('[data-bar="table.head"] button');
  assert.deepEqual([(await head.textContent()).trim(), await head.getAttribute('aria-pressed')], ['Head row', 'true']);
  for (const [id, word] of [['table.row.add', 'Row'], ['table.col.add', 'Column']]) {
    assert.equal((await page.locator(`[data-bar="${id}"] button`).textContent()).trim(), word);
  }
  const tableActs = ['Head row', 'Add a row', 'Add a column'];
  const more = await moreMenu();
  for (const act of tableActs) assert.ok(more.includes(act), `⋯ of a table lacks ${act}: ${more.join(', ')}`);
  assert.deepEqual(await rightMenu(240, 50), more, 'the right click\'s menu is not ⋯\'s');
  // A cell chosen: the same bar; ⋯ and the menu hold the acts around the cell instead.
  const cell = await screenOf(page, 240, 50);
  await page.mouse.click(cell.x, cell.y);
  await page.locator('[data-board-cells="1:1-1:1"]').waitFor({ timeout: 5_000 });
  bar = await barOf(page);
  assert.deepEqual([bar.shown, bar.name], [TABLE_ROW, 'Table'], 'a chosen cell changes the bar');
  const around = await moreMenu();
  for (const act of ['Head row', 'Insert row above', 'Insert row below', 'Insert column left', 'Insert column right', 'Remove row', 'Remove column']) {
    assert.ok(around.includes(act), `⋯ of a chosen cell lacks ${act}: ${around.join(', ')}`);
  }
  assert.ok(!around.includes('Add a row'), 'a chosen cell\'s menu adds at the end');
  assert.deepEqual(await rightMenu(240, 50), around, 'the right click\'s menu on a cell is not ⋯\'s');
  // A locked table: the locked bar, and no act of its rows, columns or head in ⋯ or the menu.
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  const locked = await screenOf(page, 840, 50);
  await page.mouse.click(locked.x, locked.y);
  await page.locator('[data-board-bar]').waitFor({ timeout: 5_000 });
  assert.deepEqual((await barOf(page)).shown, ['lock', 'comment', 'more']);
  const lockedMore = await moreMenu();
  for (const act of [...tableActs, 'Insert row above', 'Remove row']) assert.ok(!lockedMore.includes(act), `⋯ of a locked table holds ${act}`);
  assert.deepEqual(await rightMenu(840, 50), lockedMore);
  assert.equal(await canvas.locator('[data-board-row-grip], [data-board-col-grip]').count(), 0, 'a locked table offers its grips');
  assert.deepEqual(failures, []);
  // A reader: a cell may be chosen; no bar, no menu, no grip.
  const reader = await open(browser, { elements, writable: false });
  t.after(() => reader.context.close());
  const read = await screenOf(reader.page, 240, 50);
  await reader.page.mouse.click(read.x, read.y);
  await reader.page.mouse.click(read.x, read.y);
  await reader.page.locator('[data-board-cells="1:1-1:1"]').waitFor({ timeout: 5_000 });
  assert.equal(await reader.page.locator('[data-board-bar]').count(), 0, 'a reader has a bar');
  await reader.page.mouse.click(read.x, read.y, { button: 'right' });
  assert.equal(await reader.page.getByRole('menu').count(), 0, 'a reader\'s right click opens a menu');
  assert.equal(await reader.canvas.locator('[data-board-row-grip], [data-board-col-grip]').count(), 0, 'a reader is offered the grips');
  assert.deepEqual(reader.failures, []);
});

test('chromium: the turn turns a note a quarter, with Shift in steps of 15°, and Rotate by 90° adds a quarter; the turned note is hit where it is drawn (UC-CNV-01 check 15)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, canvas } = await open(browser);
  t.after(() => context.close());
  // Review demo stands at 640–800 × 0–140, its centre (720, 70).
  let at = await screenOf(page, 720, 70);
  await page.mouse.click(at.x, at.y);
  const turn = canvas.locator('[data-handle=rotate]');
  await turn.waitFor({ timeout: 5_000 });
  const knob = await turn.boundingBox();
  const right = await screenOf(page, 900, 70);
  await page.mouse.move(knob.x + knob.width / 2, knob.y + knob.height / 2);
  await page.mouse.down();
  await page.mouse.move((knob.x + right.x) / 2, (knob.y + right.y) / 2, { steps: 4 });
  await page.mouse.move(right.x, right.y, { steps: 4 });
  await page.mouse.up();
  await patched(page);
  assert.equal(Math.round(savedOf(saved).n3.rotation), 90, 'the drag from above the centre to its end side was no quarter turn');
  assert.deepEqual([savedOf(saved).n3.x, savedOf(saved).n3.y], [640, 0], 'a turn moved the note');
  const note = canvas.locator('g.object.sticky', { hasText: 'Review demo' });
  assert.match(await note.getAttribute('transform'), /^rotate\(90(\.\d+)? 720 70\)$/u, 'the note is not drawn turned about its centre');
  // Turned, the box and its grips turn with it.
  assert.match(await canvas.locator('[data-handle-set]').getAttribute('transform'), /^rotate\(90/u, 'the selection box did not turn with the note');
  // A quick handle's plus stays upright, so it never reads as a cross (§5.8).
  assert.match(await canvas.locator('[data-handle="quick-e"] [data-upright]').getAttribute('transform'), /^rotate\(-90(\.\d+)?\)$/u, 'a quick handle\'s plus turned with the note');

  // A press below its unturned foot, inside the turned note, chooses it; one beside its unturned side does not.
  await page.keyboard.press('Escape');
  at = await screenOf(page, 720, 148);
  await page.mouse.click(at.x, at.y);
  assert.deepEqual(await chosen(canvas), ['Review demo'], 'the turned note was not hit where it is drawn');
  at = await screenOf(page, 795, 10);
  await page.mouse.click(at.x, at.y);
  assert.deepEqual(await chosen(canvas), [], 'a press outside the turned note chose it');

  // With Shift the turn snaps to 15°.
  at = await screenOf(page, 720, 70);
  await page.mouse.click(at.x, at.y);
  const knob2 = await turn.boundingBox();
  const aside = await screenOf(page, 700, 300);
  await page.mouse.move(knob2.x + knob2.width / 2, knob2.y + knob2.height / 2);
  await page.keyboard.down('Shift');
  await page.mouse.down();
  await page.mouse.move(aside.x, aside.y, { steps: 6 });
  await page.mouse.up();
  await page.keyboard.up('Shift');
  await patched(page);
  const snapped = savedOf(saved).n3.rotation;
  assert.ok(snapped % 15 === 0 && snapped >= 0 && snapped < 360, `with Shift the turn stood at ${snapped}`);

  // Rotate by 90° from the object's menu.
  await page.mouse.click(at.x, at.y, { button: 'right' });
  await page.getByRole('menuitem', { name: 'Rotate by 90°' }).click();
  await patched(page);
  assert.equal(savedOf(saved).n3.rotation, (snapped + 90) % 360, 'Rotate by 90° did not add a quarter');
  assert.deepEqual(failures, []);
});

test('chromium: a locked note is not taken off, dragged or moved by key, and says so; taken with another, it stays and the toast counts it (W-10, UC-CNV-04 check 12)', async (t) => {
  const browser = await sharedChromium(t);
  const locked = ELEMENTS.map((e) => (e.id === 'n4' ? { ...e, locked: true } : e));
  const { page, context, failures, saved, canvas } = await open(browser, { elements: locked });
  t.after(() => context.close());
  const flaky = canvas.locator('g.object.sticky', { hasText: 'Flaky tests' });
  const place = () => flaky.locator('path').first().evaluate((path) => { const b = path.getBBox(); return [b.x, b.y]; });
  assert.equal(await canvas.locator('[data-lock-mark]').count(), 1, 'the lock is not marked');
  let at = await screenOf(page, 80, 390);
  await page.mouse.click(at.x, at.y);
  await canvas.focus();
  await page.keyboard.press('Delete');
  await page.getByText('Locked: unlock it first to change it.').first().waitFor({ timeout: 5_000 });
  assert.equal(await flaky.count(), 1, 'Delete took the locked note off');
  await page.keyboard.press('ControlOrMeta+x');
  assert.equal(await flaky.count(), 1, 'Cut took the locked note off');
  // Its words are not opened to change.
  await page.mouse.dblclick(at.x, at.y);
  assert.equal(await page.getByRole('textbox', { name: 'Words' }).count(), 0, 'a double click opened the locked note\'s words');
  await page.keyboard.press('ArrowRight');
  assert.deepEqual(await place(), [0, 320], 'an arrow moved the locked note');
  const release = await drag(page, { x: 80, y: 390 }, { x: 300, y: 500 });
  await release();
  assert.deepEqual(await place(), [0, 320], 'a drag moved the locked note');

  // With another chosen, Delete takes the other and leaves the locked one, and says how many stayed.
  at = await screenOf(page, 720, 70);
  await page.keyboard.down('Shift');
  await page.mouse.click(at.x, at.y);
  await page.keyboard.up('Shift');
  await canvas.focus();
  await page.keyboard.press('Delete');
  await page.getByText('1 locked object stayed on the whiteboard.').first().waitFor({ timeout: 5_000 });
  await patched(page);
  const ids = saved.at(-1).elements.map((e) => e.id);
  assert.ok(ids.includes('n4') && !ids.includes('n3'), `the save holds ${ids.join(', ')}`);
  assert.deepEqual(failures, []);
});

test('chromium: a frame dragged by its name carries what lies wholly in it; a frame drawn by dragging keeps its size and lies under the note in it (UC-CNV-04 check 11, L-6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved, canvas } = await open(browser);
  t.after(() => context.close());
  // The frame's name stands above its box at -40, -60.
  const release = await drag(page, { x: 0, y: -72 }, { x: 100, y: -22 });
  // While dragged (scene frames): the frame drawn at its new place with its edge, it and its notes
  // lifted, its old place dashed.
  const moving = await canvas.evaluate((svg) => {
    const carried = [...svg.querySelectorAll('[data-board-carried]')];
    const frame = carried.map((g) => g.querySelector('g.frame > path')).find(Boolean);
    const left = svg.querySelector('[data-board-left-place]');
    return {
      edge: frame ? getComputedStyle(frame).stroke : 'none',
      lifted: carried.map((g) => getComputedStyle(g.querySelector('path')).filter).filter((f) => f && f !== 'none').length,
      count: carried.length,
      left: left ? [Number(left.getAttribute('x')), Number(left.getAttribute('y')), Number(left.getAttribute('width'))] : undefined,
    };
  });
  assert.notEqual(moving.edge, 'none', 'the dragged frame draws no edge');
  assert.equal(moving.count, 3, 'the frame and its two notes are not drawn as carried');
  assert.equal(moving.lifted, 3, 'what the frame carries is not lifted');
  assert.deepEqual(moving.left, [-40, -60, 520], 'the frame\'s old place is not drawn dashed');
  await release();
  assert.equal(await canvas.locator('[data-board-left-place]').count(), 0, 'the old place stayed after the drop');
  await patched(page);
  let byId = savedOf(saved);
  assert.deepEqual([byId.f1.x, byId.f1.y], [60, -10], 'the frame did not move with its name');
  assert.deepEqual([byId.n1.x, byId.n1.y, byId.n2.x, byId.n2.y], [100, 50, 320, 50], 'the notes in the frame did not move with it');
  assert.deepEqual([byId.n3.x, byId.n4.x], [640, 0], 'what lies outside the frame moved');

  // F, then a drag round the note at 0–160 × 320–460.
  await canvas.focus();
  await page.keyboard.press('Escape');
  await page.keyboard.press('f');
  const draw = await drag(page, { x: -30, y: 290 }, { x: 300, y: 520 });
  assert.equal(await canvas.locator('[data-board-framing]').count(), 1, 'the frame being drawn is not shown');
  await draw();
  await patched(page);
  byId = savedOf(saved);
  const made = saved.at(-1).elements.find((e) => e.kind === 'FRAME' && e.id !== 'f1');
  assert.deepEqual([made.x, made.y, made.width, made.height], [-30, 290, 330, 230], 'the frame did not keep the size it was drawn to');
  const order = saved.at(-1).elements.map((e) => e.id);
  assert.ok(order.indexOf(made.id) < order.indexOf('n4'), 'the new frame is saved over the note it holds');
  assert.ok(await canvas.evaluate((svg, id) => {
    const frames = [...svg.querySelectorAll('g.frame')];
    const note = [...svg.querySelectorAll('g.object.sticky')].find((g) => g.textContent.includes('Flaky tests'));
    return frames.length === 2 && !!note && frames.every((frame) => !!(frame.compareDocumentPosition(note) & Node.DOCUMENT_POSITION_FOLLOWING));
  }, made.id), 'a frame is drawn over the note it holds');
  assert.deepEqual(failures, []);
});

test('chromium: a locked frame dragged by its name moves nothing, not the notes in it, and says so (W-10, UC-CNV-04 check 12)', async (t) => {
  const browser = await sharedChromium(t);
  const lockedFrame = ELEMENTS.map((e) => (e.id === 'f1' ? { ...e, locked: true } : e));
  const { page, context, failures, saved, canvas } = await open(browser, { elements: lockedFrame });
  t.after(() => context.close());
  const placeOf = (text) => canvas.locator('g.object.sticky', { hasText: text }).locator('path').first().evaluate((path) => { const b = path.getBBox(); return [b.x, b.y]; });
  const before = saved.length;
  // Reported: a drag of 60 on the locked frame's name threw the notes in it 330 away.
  const release = await drag(page, { x: 0, y: -72 }, { x: 60, y: -72 });
  const said = page.getByText('Locked: unlock it first to change it.').first();
  await said.waitFor({ timeout: 5_000 });
  await release();
  assert.deepEqual([await placeOf('Pairing'), await placeOf('Dark mode')], [[0, 0], [220, 0]], 'a note in the locked frame moved');
  // The toast stands above the dock, over none of the board's islands (scene board).
  const toastBox = await page.locator('[data-tone]', { hasText: 'Locked: unlock it first to change it.' }).first().boundingBox();
  for (const island of [page.locator('[data-board-tools]'), ...(await page.locator('[data-board-island]').all())]) {
    const b = await island.boundingBox();
    if (!b) continue;
    const apart = toastBox.y + toastBox.height <= b.y || b.y + b.height <= toastBox.y || toastBox.x + toastBox.width <= b.x || b.x + b.width <= toastBox.x;
    assert.ok(apart, `the toast covers an island: ${JSON.stringify([toastBox, b])}`);
  }
  // Something else changed and saved, so a save would carry a move had there been one.
  await canvas.focus();
  await page.keyboard.press('Escape');
  const at = await screenOf(page, 720, 70);
  await page.mouse.click(at.x, at.y);
  await page.keyboard.press('ArrowDown');
  await patched(page);
  assert.ok(saved.length > before);
  const byId = savedOf(saved);
  assert.deepEqual([byId.f1.x, byId.n1.x, byId.n2.x, byId.n3.y], [-40, 0, 220, 10], 'the save does not hold the frame and its notes where they stood');
  assert.deepEqual(failures, []);
});

test('chromium: the frames pane presents the frames in order and reorders them by Move up, by Alt+↓ on a row and by dragging a row\'s grip, writing each slide (§10.3)', async (t) => {
  const browser = await sharedChromium(t);
  const frames = [
    { id: 'fa', kind: 'FRAME', x: 0, y: 0, width: 400, height: 300, text: 'Alpha' },
    { id: 'fb', kind: 'FRAME', x: 600, y: 0, width: 400, height: 300, text: 'Beta' },
    { id: 'fc', kind: 'FRAME', x: 1200, y: 0, width: 400, height: 300, text: 'Gamma' },
    { id: 'in-b', kind: 'STICKY', x: 640, y: 40, width: 160, height: 140, text: 'In Beta', color_token: 'green' },
  ];
  const { page, context, failures, saved } = await open(browser, { elements: frames });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=frames]').click();
  const pane = page.locator('[data-board-part=frames]');
  await pane.waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('#board-sheet-title').textContent(), 'Frames · 3');
  // The frame glyph stands before the heading, as scene frames draws it.
  assert.equal(await page.locator('[data-board-side] .head .glyph svg').count(), 1, 'the frames pane\'s head has no glyph');
  const names = () => pane.locator('.row-name').allTextContents();
  assert.deepEqual(await names(), ['Alpha', 'Beta', 'Gamma'], 'without slides the frames are not in reading order');
  assert.ok((await pane.locator('[data-board-frame-row=fb]').textContent()).trim().endsWith('1 object'), 'a row does not count what its frame holds, in the singular');

  await pane.getByRole('button', { name: 'More for Gamma' }).click();
  // The open row's ⋯ is pressed, in the accent (scene frames).
  const more = pane.getByRole('button', { name: 'More for Gamma' });
  assert.notEqual(await more.evaluate((b) => getComputedStyle(b).backgroundColor), await pane.getByRole('button', { name: 'More for Alpha' }).evaluate((b) => getComputedStyle(b).backgroundColor), 'the open row\'s ⋯ is not pressed');
  await page.getByRole('menuitem', { name: /^Move up/u }).click();
  await patched(page);
  assert.deepEqual(await names(), ['Alpha', 'Gamma', 'Beta']);
  let byId = savedOf(saved);
  assert.deepEqual([byId.fa.slide, byId.fc.slide, byId.fb.slide], [1, 2, 3], 'Move up did not write the slides');

  // By the keyboard, as a ring is drawn for it: from the pane's heading past its close button.
  await page.locator('#board-sheet-title').focus();
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab');
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('data-board-frame-row')), 'fa');
  // The ring rounds the whole row, its ⋯ included; the numbers stand in one column.
  assert.notEqual(await pane.locator('li', { has: page.locator('[data-board-frame-row=fa]') }).evaluate((li) => getComputedStyle(li).outlineStyle), 'none', 'the focused row\'s ring does not round the row');
  assert.equal(new Set(await pane.locator('.number').evaluateAll((all) => all.map((n) => n.getBoundingClientRect().width))).size, 1, 'the numbers differ in width');
  await page.keyboard.press('Alt+ArrowDown');
  await page.waitForFunction(() => document.querySelector('[data-board-part=frames] .row-name')?.textContent === 'Gamma', null, { timeout: 5_000 });
  assert.deepEqual(await names(), ['Gamma', 'Alpha', 'Beta']);
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('data-board-frame-row')), 'fa', 'the focus did not stay on the moved row');
  await patched(page);
  byId = savedOf(saved);
  assert.deepEqual([byId.fc.slide, byId.fa.slide, byId.fb.slide], [1, 2, 3], 'Alt+↓ did not write the slides');
  // Alt with an arrow in the pane resizes nothing on the board.
  assert.deepEqual([byId.fa.width, byId.fa.height], [400, 300]);

  // Beta's row dragged by its grip above Gamma's: one step that writes every slide.
  const grip = await pane.locator('[data-board-frame-grip=fb]').boundingBox();
  const first = await pane.locator('li').first().boundingBox();
  await page.mouse.move(grip.x + grip.width / 2, grip.y + grip.height / 2);
  await page.mouse.down();
  await page.mouse.move(grip.x + grip.width / 2, first.y + 4, { steps: 8 });
  assert.equal(await pane.locator('li.dragged').count(), 1, 'the dragged row is not drawn lifted');
  await page.mouse.up();
  await page.waitForFunction(() => document.querySelector('[data-board-part=frames] .row-name')?.textContent === 'Beta', null, { timeout: 5_000 });
  assert.deepEqual(await names(), ['Beta', 'Gamma', 'Alpha']);
  await patched(page);
  byId = savedOf(saved);
  assert.deepEqual([byId.fb.slide, byId.fc.slide, byId.fa.slide], [1, 2, 3], 'the drag did not write the slides');
  // One undo on the board takes the whole drag back.
  await page.getByRole('application').focus();
  await page.keyboard.press('ControlOrMeta+z');
  await page.waitForFunction(() => document.querySelector('[data-board-part=frames] .row-name')?.textContent === 'Gamma', null, { timeout: 5_000 });
  assert.deepEqual(await names(), ['Gamma', 'Alpha', 'Beta']);
  assert.deepEqual(failures, []);
});

test('chromium: renaming a locked frame in the frames pane offers no field and says the lock refuses it; a rename gives the focus back to its row, and Escape closes one layer (W-10)', async (t) => {
  const browser = await sharedChromium(t);
  const frames = [
    { id: 'fa', kind: 'FRAME', x: 0, y: 0, width: 400, height: 300, text: 'Alpha', locked: true },
    { id: 'fb', kind: 'FRAME', x: 600, y: 0, width: 400, height: 300, text: 'Beta' },
    { id: 'in-b', kind: 'STICKY', x: 640, y: 40, width: 160, height: 140, text: 'In Beta', color_token: 'green' },
  ];
  const { page, context, failures, saved } = await open(browser, { elements: frames });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=frames]').click();
  const pane = page.locator('[data-board-part=frames]');
  await pane.waitFor({ timeout: 5_000 });
  await pane.getByRole('button', { name: 'More for Alpha' }).click();
  await page.getByRole('menuitem', { name: /^Rename/u }).click();
  await page.getByText('Locked: unlock it first to change it.').first().waitFor({ timeout: 5_000 });
  assert.equal(await pane.getByRole('textbox').count(), 0, 'a field to rename the locked frame is offered');
  // The unlocked frame is renamed in its row.
  await pane.getByRole('button', { name: 'More for Beta' }).click();
  await page.getByRole('menuitem', { name: /^Rename/u }).click();
  await pane.getByRole('textbox', { name: 'Name of the frame' }).waitFor({ timeout: 5_000 });
  // The row keeps its number, its count and its ⋯ while renamed, and shows no label above the field (scene frames).
  const renamingRow = pane.locator('li', { has: page.getByRole('textbox') });
  assert.ok((await renamingRow.textContent()).includes('1 object'), 'the renamed row lost its count');
  assert.equal(await renamingRow.getByRole('button', { name: 'More for Beta' }).count(), 1, 'the renamed row lost its ⋯');
  const label = await renamingRow.getByText('Name of the frame', { exact: true }).boundingBox();
  assert.ok(!label || label.height <= 2, `a label stands above the field: ${JSON.stringify(label)}`);
  // The field takes the focus, so the new name is typed at once and Escape ends the rename only.
  await page.waitForFunction(() => document.activeElement?.closest('[data-board-part=frames]') && document.activeElement.tagName === 'INPUT', null, { timeout: 5_000 });
  await page.keyboard.press('Escape');
  await pane.getByRole('textbox').waitFor({ state: 'detached', timeout: 5_000 });
  assert.ok(await pane.isVisible(), 'Escape in the field closed the pane');
  await pane.getByRole('button', { name: 'More for Beta' }).click();
  await page.getByRole('menuitem', { name: /^Rename/u }).click();
  await page.waitForFunction(() => document.activeElement?.tagName === 'INPUT', null, { timeout: 5_000 });
  await page.keyboard.press('ControlOrMeta+a');
  await page.keyboard.type('Gamma');
  await page.keyboard.press('Enter');
  await patched(page);
  assert.equal(savedOf(saved).fb.text, 'Gamma', 'the new name was not saved');
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('data-board-frame-row')), 'fb', 'the focus did not go back to the renamed row');
  // One Escape closes the open row menu and leaves the pane open; the next closes the pane.
  await pane.getByRole('button', { name: 'More for Gamma' }).click();
  await page.getByRole('menuitem', { name: /^Rename/u }).waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await page.getByRole('menuitem', { name: /^Rename/u }).waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await pane.count(), 1, 'Escape on the row menu closed the pane too');
  await page.keyboard.press('Escape');
  await pane.waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: with the frames pane open the bar of a frame beside it ends where the pane starts, never under it (§11.2, 2.4.11)', async (t) => {
  const browser = await sharedChromium(t);
  const frames = [
    { id: 'fa', kind: 'FRAME', x: 0, y: 0, width: 400, height: 300, text: 'Alpha' },
    { id: 'fc', kind: 'FRAME', x: 1200, y: 0, width: 900, height: 300, text: 'Gamma', locked: true },
    { id: 'in-a', kind: 'STICKY', x: 40, y: 40, width: 160, height: 140, text: 'In Alpha', color_token: 'green' },
  ];
  const { page, context, failures } = await open(browser, { elements: frames });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=frames]').click();
  const pane = page.locator('[data-board-side]');
  await pane.waitFor({ timeout: 5_000 });
  const side = await pane.boundingBox();
  // Gamma's name, left of the pane; the frame runs on under it.
  const at = await screenOf(page, 1210, -12);
  assert.ok(at.x < side.x, `Gamma's name stands under the pane: ${JSON.stringify([at, side])}`);
  await page.mouse.click(at.x, at.y);
  const bar = page.locator('[data-board-bar]');
  await bar.waitFor({ timeout: 5_000 });
  const b = await bar.boundingBox();
  assert.ok(b.x + b.width <= side.x, `the bar runs under the pane: ${JSON.stringify([b, side])}`);
  assert.equal(await bar.getByRole('button', { name: 'Unlock' }).count(), 1, 'the locked frame\'s bar lost its Unlock');
  assert.deepEqual(failures, []);
});

test('chromium: several are distributed and aligned from the bar\'s popover; a dragged note snaps to equal gaps and shows them (UC-CNV-04 check 8)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved } = await open(browser);
  t.after(() => context.close());
  // The three notes of the first row, wholly in the box; the frame round two of them is not.
  const release = await drag(page, { x: 820, y: 170 }, { x: -20, y: -20 });
  await release();
  const bar = page.getByRole('toolbar', { name: 'Several chosen · 3' });
  await bar.waitFor({ timeout: 5_000 });
  await bar.getByRole('button', { name: 'Distribute' }).click();
  const panel = page.locator('[data-board-arrange]');
  await panel.waitFor({ timeout: 5_000 });
  assert.deepEqual(await panel.getByRole('button').evaluateAll((all) => all.map((each) => each.getAttribute('aria-label') ?? each.textContent.trim())), [
    'Align left', 'Align centres', 'Align right', 'Align top', 'Align middles', 'Align bottom', 'Distribute across', 'Distribute down',
  ]);
  // The arrows walk the eight controls, as a toolbar's do.
  await panel.getByRole('button', { name: 'Align left' }).focus();
  await page.keyboard.press('ArrowRight');
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('title')), 'Align centres');
  await page.keyboard.press('End');
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('title')), 'Distribute down');
  await page.keyboard.press('ArrowRight');
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('title')), 'Align left', 'the arrows do not wrap');
  await panel.getByRole('button', { name: 'Distribute across' }).click();
  await patched(page);
  assert.equal(savedOf(saved).n2.x, 320, 'the middle note does not stand with equal gaps between the first and the last');
  await bar.getByRole('button', { name: 'Align' }).click();
  await panel.getByRole('button', { name: 'Align right' }).click();
  await patched(page);
  const byId = savedOf(saved);
  assert.deepEqual([byId.n1.x, byId.n2.x, byId.n3.x], [640, 640, 640], 'Align right did not line up the ends');
  assert.deepEqual(failures, []);
});

test('chromium: a note dragged beside two others snaps to the gap between them and draws both gaps with their measure (UC-CNV-04 check 8)', async (t) => {
  const browser = await sharedChromium(t);
  const row = [
    { id: 'a', kind: 'STICKY', x: 0, y: 0, width: 100, height: 80, text: 'One', color_token: 'green' },
    { id: 'b', kind: 'STICKY', x: 124, y: 0, width: 100, height: 80, text: 'Two', color_token: 'green' },
    { id: 'm', kind: 'STICKY', x: 400, y: 200, width: 100, height: 80, text: 'Three', color_token: 'lime' },
  ];
  const { page, context, failures, saved, canvas } = await open(browser, { elements: row });
  t.after(() => context.close());
  // Dropped 3 past a gap of 24 after Two, and 2 below the row: it snaps to x 248.
  const release = await drag(page, { x: 450, y: 240 }, { x: 301, y: 42 });
  // The moving note is lifted, higher than the resting notes (scene arrange).
  const moving = await canvas.locator('[data-board-carried] path').first().evaluate((p) => getComputedStyle(p).filter);
  assert.notEqual(moving, 'none', 'the moving note is not lifted');
  assert.notEqual(moving, await canvas.locator('g.sticky > path').first().evaluate((p) => getComputedStyle(p).filter), 'the moving note is lifted no higher than a resting one');
  const marks = await canvas.locator('[data-board-gap]').evaluateAll((all) => all.map((g) => g.getAttribute('data-board-gap')));
  assert.deepEqual(marks, ['24', '24'], 'the equal gaps are not drawn while moving');
  await release();
  assert.equal(await canvas.locator('[data-board-gap]').count(), 0, 'the gaps stayed after the drop');
  await patched(page);
  assert.equal(savedOf(saved).m.x, 248, 'the note did not snap to the equal gap');
  assert.deepEqual(failures, []);
});
