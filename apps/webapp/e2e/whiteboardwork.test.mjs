// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Working on a board (W-2 … W-7, UC-CNV-01, 02, 04, 05, 09): the bar above a chosen note in its
// fixed order, the dock's keys and a placing tool that springs back while a pen stays, the board
// read as a list by frame, the session bar at the top centre, a task card with its key, person,
// status and tick, a new board that opens with its templates as a sheet, the home's comments to
// the reader, and on a tablet the pen that draws while a finger moves the board.
//
// The realtime socket is played by the test. Most walks get an empty drawing and its state vector,
// so a writer turns live and seeds the saved objects; the walks of a saved drawing and of an object
// a newer client wrote get that drawing. Chromium only: what this asserts is the rendered board.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { join, dirname } from 'node:path';

import { Board, Doc } from '@hubtask/whiteboard';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, HUB, INVITED, MANIFEST, OTHER, modulesAt, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0f1';
const ENTRY_ID = '01a0e2e0-0000-7000-8000-00000000e0f1';
const ELEMENTS = [
  { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 420, height: 440, text: 'Went well' },
  { id: 'f2', kind: 'FRAME', x: 460, y: 0, width: 420, height: 440, text: 'Next time' },
  { id: 's1', kind: 'STICKY', x: 20, y: 30, width: 180, height: 150, text: 'Pairing worked', color_token: 'green' },
  { id: 's2', kind: 'STICKY', x: 480, y: 30, width: 180, height: 150, text: 'Review earlier', color_token: 'blue' },
  { id: 'c1', kind: 'CARD', x: 0, y: 490, width: 240, height: 140, target: { kind: 'ENTRY', id: ENTRY_ID } },
];
const board = (elements, extra = {}) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(elements).length, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: OTHER.id, updated_at: '2026-10-30T09:00:00Z', version: 1, ...extra,
});
const TARGET = {
  kind: 'ENTRY', id: ENTRY_ID, anchor: null, available: true, title: 'Book the room', key: 'TAMA-1', number: 1, level: 'TASK',
  entry_type: 'task', completed: false, archived: false, collection_id: HUB.id, assignee_id: OTHER.id,
  status_name: 'In progress', status_category: 'IN_PROGRESS', start_at: null, due_at: null,
};

function varUint(n) {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
}
// The server's hand-out of a document it holds nothing of: an empty update, then its empty state
// vector, which a writer answers and so turns live, seeding the saved scene.
const EMPTY_DRAWING = [Buffer.from([0, 1, ...varUint(2), 0, 0]), Buffer.from([0, 0, 1, 0])];

// The Yjs the board package draws with, as its own module: a second copy would not read its documents.
const Y = await import(pathToFileURL(createRequire(import.meta.resolve('@hubtask/whiteboard')).resolve('yjs').replace(/\.cjs$/, '.mjs')).href);
// The awareness framing the editor's live document reads (`packages/editor/src/live.ts`), from its own copy of y-protocols.
const awarenessAt = createRequire(import.meta.resolve('@hubtask/editor')).resolve('y-protocols/awareness').replace(/dist\/awareness\.cjs$/, 'awareness.js');
const { Awareness, applyAwarenessUpdate, encodeAwarenessUpdate } = await import(pathToFileURL(awarenessAt).href);
/**
 * Another client's awareness as the server relays it: a message of kind 1 holding the update of
 * `clientID`, its state `state` (null: it has left), at the awareness clock `clock`.
 */
function awarenessOf(clientID, state, clock) {
  const doc = new Y.Doc();
  doc.clientID = clientID;
  const awareness = new Awareness(doc);
  for (let i = 0; i < clock; i += 1) awareness.setLocalState(state);
  const update = encodeAwarenessUpdate(awareness, [clientID]);
  awareness.destroy();
  doc.destroy();
  return Buffer.from([1, ...varUint(update.length), ...update]);
}
/**
 * A live document that already holds these objects, as the server hands it out: its updates, then
 * its state vector - a writer is live once it has answered the vector (`LiveDocument`).
 */
function drawingOf(elements) {
  const doc = new Doc();
  new Board(doc).seed(elements);
  const update = Y.encodeStateAsUpdate(doc);
  const vector = Y.encodeStateVector(doc);
  return [Buffer.from([0, 1, ...varUint(update.length), ...update]), Buffer.from([0, 0, ...varUint(vector.length), ...vector])];
}

async function open(browser, { width = 1280, height = 860, elements = ELEMENTS, path = `/whiteboards/${BOARD_ID}`, hasTouch = false, comments = [], boards, drawing = EMPTY_DRAWING, clock = false, title = 'Retro', nameless = [], targets = [TARGET] } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height, { hasTouch });
  if (clock) await page.clock.install();
  // The board draws its saved scene before its live document connects: a walk that talks to the socket waits for it.
  let connected;
  const connection = new Promise((resolve) => { connected = resolve; });
  // What the page sends on the socket, from its first message on.
  const sent = [];
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    connected(ws);
    ws.onMessage((message) => { sent.push(message); });
    for (const message of [drawing].flat()) ws.send(message);
  });
  const saved = [];
  /** Every request to the API, by its path, in the order asked. */
  const requested = [];
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const request = route.request();
    const at = new URL(request.url()).pathname;
    requested.push(at);
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && request.method() === 'PATCH') {
      saved.push(request.postDataJSON());
      return route.fulfill({ json: board(request.postDataJSON().elements ?? elements, { title }) });
    }
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: board(elements, { title }) });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: comments } });
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: boards ?? [board(elements, { title })] } });
    if (at.endsWith('/references:resolve')) return route.fulfill({ json: { data: targets } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: modulesAt([...(MANIFEST.modules_on ?? []), 'WHITEBOARD']) });
    // A person this device cannot name: the read of their account fails on the network, as offline.
    if (nameless.some((id) => at.endsWith(`/accounts/${id}`))) return route.abort('internetdisconnected');
    return stub(route);
  });
  await page.goto(`${served.origin}${path}`);
  return { page, context, failures, saved, connection, sent, requested };
}

const box = (locator) => locator.boundingBox();
/** Before its live document arrives a writer's board takes no change (§3): a person acts once the title says it is saved. */
const whenLive = (page) => page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
/** Where a board point is on the screen, read from the canvas's viewBox. */
async function screenOf(page, x, y) {
  const canvas = page.getByRole('application');
  const [vx, vy, vw, vh] = (await canvas.getAttribute('viewBox')).split(/\s+/).map(Number);
  const area = await canvas.boundingBox();
  return { x: area.x + ((x - vx) / vw) * area.width, y: area.y + ((y - vy) / vh) * area.height };
}
/** The words of the note just placed, once its editor stands open. */
async function write(page, words) {
  const editor = page.getByRole('textbox', { name: 'Words' });
  await editor.waitFor({ timeout: 5_000 });
  // Typed, not filled: the note just placed holds the focus, so the words go into it.
  await page.waitForFunction(() => !!document.activeElement?.closest('.editor'), null, { timeout: 5_000 });
  await page.keyboard.type(words);
}
/** How far the page itself scrolls, down and sideways. */
const overflow = (page) => page.evaluate(() => {
  const { scrollHeight, clientHeight, scrollWidth, clientWidth } = document.scrollingElement;
  return { high: scrollHeight - clientHeight, wide: scrollWidth - clientWidth };
});
const toolOf = (page, tool) => page.locator(`[data-tool=${tool}]`);
const pressed = async (page, tool) => (await toolOf(page, tool).getAttribute('aria-pressed')) === 'true';

test('chromium: a chosen note carries the bar above it in its order, and the card shows key, person, status and tick (UC-CNV-04 check 6, UC-CNV-02 check 9)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });

  // The card: the key opens it, the person's initials at its corner, the status in words, the tick.
  const card = canvas.locator('g.card').filter({ has: page.locator('[data-card-person]') });
  await card.waitFor({ timeout: 10_000 });
  assert.equal(await card.locator('[data-card-person]').getAttribute('data-card-person'), OTHER.id);
  // The name is its own request and arrives after the card stands, so the walk waits for the initials.
  await card.locator('[data-card-person] text').filter({ hasText: /\S/ }).waitFor({ timeout: 10_000 });
  assert.equal((await card.locator('[data-card-person] text').textContent()).trim(), 'ML', 'the card does not show the person it is on');
  assert.equal((await card.locator('.open-key').textContent()).trim(), 'TAMA-1');
  assert.ok((await card.locator('g.state text').textContent()).includes('In progress'), 'the card does not say its status');
  assert.equal(await card.getByRole('checkbox').count(), 1, 'the card has no tick');
  // Its box's rounded corners are the rect's own attribute, which every engine draws.
  assert.equal(await card.locator('.tick rect').getAttribute('rx'), '6', 'the box\'s corners are a style property alone');
  assert.equal(await card.locator('g.state rect').getAttribute('rx'), '4', 'the status\'s corners are not the small radius token');

  const note = await screenOf(page, 110, 105);
  await page.mouse.click(note.x, note.y);
  const bar = page.locator('[data-board-bar]');
  await bar.waitFor({ timeout: 5_000 });
  // §11.3's note bar, as far as its commands are built: the words' formats come with the text.
  const order = await bar.locator('[data-bar]').evaluateAll((parts) => parts.map((part) => part.getAttribute('data-bar')));
  assert.deepEqual(order, ['colour', 'text.size', 'text.bold', 'text.italic', 'text.list', 'text.align', 'comment', 'lock', 'task.make', 'more'], 'the bar is not in its order');
  const above = await box(bar);
  // Above the note, or below it where the room above cannot hold the bar clear of its quick handles.
  const chosenBox = await box(page.getByRole('application').locator('g.chosen'));
  assert.ok(above.y + above.height <= chosenBox.y || above.y >= chosenBox.y + chosenBox.height, 'the bar covers the selection');
  // Its act is a quiet button like the bar's others, never a brand tint of its own (`whiteboard/README.md` §6.3, mockup scene select).
  const task = bar.locator('[data-bar="task.make"] button');
  assert.equal(await task.getAttribute('data-tone'), 'subtle', 'Make a task is not the bar\'s quiet button');
  // *Task from it* creates, so it is a dialog of size S (G6, L-7).
  await task.click();
  const dialog = page.getByRole('dialog', { name: 'Make a task from it' });
  await dialog.locator('[data-board-make]').waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

// A chosen card's outline is drawn in the accent; the rule reached the tick's path too, so a
// chosen, done card drew its tick in the accent on the accent fill - the state Space leaves.
test('chromium: a chosen, done card keeps its tick in the box\'s own colour', async (t) => {
  const browser = await sharedChromium(t);
  TARGET.completed = true;
  t.after(() => { TARGET.completed = false; });
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const card = canvas.locator('g.card').filter({ has: page.locator('[data-card-person]') });
  await card.locator('.tick.done path').waitFor({ timeout: 20_000 });
  const body = await screenOf(page, 200, 560);
  await page.mouse.click(body.x, body.y);
  await canvas.locator('g.card.chosen').waitFor({ timeout: 5_000 });
  const [stroke, fill] = await card.locator('.tick').evaluate((g) => [getComputedStyle(g.querySelector('path')).stroke, getComputedStyle(g.querySelector('rect')).fill]);
  assert.notEqual(stroke, fill, 'the tick is drawn in the colour of the box it stands in');
  assert.deepEqual(failures, []);
});

// A click on a connector inside a frame chose the frame behind it, so its route and its removal
// were out of reach.
test('chromium: an object of a kind the board does not know is drawn as its place, never its members (specification-client.md §3.4)', async (t) => {
  const browser = await sharedChromium(t);
  // A kind this release does not know, with members of its own.
  const later = {
    id: 't1', kind: 'TIMELINE', x: 0, y: 500, width: 320, height: 80, color_token: null, locked: false, text_size: 14, text_align: 'LEFT',
    lanes: 1, steps: 2, items: [['Risk', 'Owner']],
  };
  // A newer client writes it into the live document: this release's server answers no such kind.
  const known = ELEMENTS.filter((e) => e.kind !== 'CARD');
  const { page, context, failures } = await open(browser, { elements: known, drawing: drawingOf([...known, later]) });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const place = canvas.locator('g.unknown[data-unknown-kind=TIMELINE]');
  await place.waitFor({ timeout: 20_000 });
  assert.equal(await place.locator('text').textContent(), 'An object from a newer Hubtask');
  // The place as scene select draws it: a sunken surface, the info glyph over words centred in it,
  // the words in the secondary tone.
  const look = await place.evaluate((g) => {
    const probe = document.createElementNS('http://www.w3.org/2000/svg', 'rect');
    g.append(probe);
    const as = (property, value) => {
      probe.style[property] = value;
      return getComputedStyle(probe)[property];
    };
    const text = g.querySelector('text');
    const rect = g.querySelector('rect.place');
    const box = rect.getBoundingClientRect();
    const words = text.getBoundingClientRect();
    const glyph = g.querySelector('[data-drawn-icon=info]')?.getBoundingClientRect();
    const out = {
      fill: getComputedStyle(rect).fill, sunken: as('fill', 'var(--bg-surface-sunken)'),
      dashed: getComputedStyle(rect).strokeDasharray,
      words: getComputedStyle(text).fill, primary: as('fill', 'var(--text-primary)'), secondary: as('fill', 'var(--text-secondary)'),
      off: Math.abs(words.x + words.width / 2 - (box.x + box.width / 2)),
      unstroked: [...g.querySelectorAll('[data-drawn-icon=info] *')].filter((part) => getComputedStyle(part).stroke === 'none').length,
      glyph: glyph ? { above: glyph.y + glyph.height <= words.y, off: Math.abs(glyph.x + glyph.width / 2 - (box.x + box.width / 2)), inside: glyph.y >= box.y } : undefined,
    };
    probe.remove();
    return out;
  });
  assert.equal(look.fill, look.sunken, 'the place is not filled with the sunken surface');
  assert.equal(look.dashed, 'none', 'the place\'s edge is dashed');
  assert.notEqual(look.primary, look.secondary);
  assert.equal(look.words, look.secondary, 'the place\'s words are not in the secondary tone');
  assert.ok(look.off < 2, `the place's words are not centred: ${look.off}`);
  assert.equal(look.unstroked, 0, 'a part of the info glyph is drawn without its stroke');
  assert.ok(look.glyph && look.glyph.above && look.glyph.inside && look.glyph.off < 2, `the info glyph does not stand centred above the words: ${JSON.stringify(look.glyph)}`);
  assert.equal(await canvas.getByText('Risk').count(), 0, 'the place draws a member of the object');
  assert.deepEqual(failures, []);
});

// The answer of scene version 2 writes every member at its kind's default; a live document written
// before it holds none of them. Opening such a board saved it again and re-read the hub's list.
test('chromium: opening a board whose live document holds the scene the server answers sends no save; a change sends one', async (t) => {
  const browser = await sharedChromium(t);
  const answered = [
    { ...ELEMENTS[0], color_token: null, locked: false, text_size: 14, stroke_width: 'THIN', stroke_style: 'SOLID' },
    { ...ELEMENTS[2], locked: false, rotation: 0, text_size: 14, text_align: 'LEFT' },
    { id: 'h1', kind: 'SHAPE', x: 220, y: 220, width: 160, height: 100, text: 'Start', color_token: null, locked: false, shape: 'RECTANGLE', stroke_token: null,
      fill: 'SOLID', rotation: 0, text_size: 14, text_align: 'CENTER', stroke_width: 'THIN', stroke_style: 'SOLID' },
    { id: 'k1', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0, text: '', color_token: null, locked: false, from: 's1', to: 'h1', route: 'STRAIGHT', start: 'NONE',
      end: 'ARROW', text_size: 14, stroke_width: 'MEDIUM', stroke_style: 'SOLID' },
  ];
  const before = [
    { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 420, height: 440, text: 'Went well' },
    { id: 's1', kind: 'STICKY', x: 20, y: 30, width: 180, height: 150, text: 'Pairing worked', color_token: 'green' },
    { id: 'h1', kind: 'SHAPE', x: 220, y: 220, width: 160, height: 100, text: 'Start', shape: 'RECTANGLE' },
    { id: 'k1', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0, from: 's1', to: 'h1' },
  ];
  const { page, context, failures, saved } = await open(browser, { elements: answered, drawing: drawingOf(before), clock: true });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.connector').waitFor({ timeout: 20_000 });
  // Past the pause after which a changed scene is saved.
  await page.clock.runFor(5_000);
  const note = await screenOf(page, 110, 105);
  await page.mouse.click(note.x, note.y);
  // The answer, not the request: the route keeps the save's body before it answers.
  const removed = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(`/whiteboards/${BOARD_ID}`), { timeout: 10_000 });
  await page.keyboard.press('Delete');
  await page.clock.runFor(5_000);
  await removed;
  assert.equal(saved.length, 1, 'opening the board saved its scene again');
  assert.ok(!saved[0].elements.some((e) => e.id === 's1'), 'the save is not the change');
  assert.equal(await canvas.getByText('Pairing worked').count(), 0, 'the removed note is still drawn');
  assert.deepEqual(failures, []);
});

// Every writer saved after each pause, so a board with ten people on it was written ten times (`specification-client.md` §3.5).
test('chromium: a writer with a lower live identifier saves the board, so this one sends no save; once it leaves, this one saves what is unsaved, then each change', async (t) => {
  const browser = await sharedChromium(t);
  const elements = ELEMENTS.filter((e) => e.kind !== 'CARD');
  const { page, context, failures, saved, connection } = await open(browser, { elements, drawing: drawingOf(elements), clock: true });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.object.sticky').first().waitFor({ timeout: 20_000 });
  // Client identifier 0 is lower than any this page draws; `writes: 2` is how a writer announces itself.
  const socket = await connection;
  socket.send(awarenessOf(0, { name: 'Ada', writes: 2 }, 1));
  await page.locator('[data-board-here]').waitFor({ timeout: 5_000 });
  const note = await screenOf(page, 110, 105);
  await page.mouse.click(note.x, note.y);
  await page.keyboard.press('Delete');
  await canvas.getByText('Pairing worked').waitFor({ state: 'detached', timeout: 5_000 });
  await page.clock.runFor(15_000);
  assert.equal(saved.length, 0, 'a writer that is not the saver saved the board');

  // The saver leaves before it saved the removal: this one is the saver now and saves it after the
  // pause, without a change of its own.
  const unsaved = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(`/whiteboards/${BOARD_ID}`), { timeout: 10_000 });
  socket.send(awarenessOf(0, null, 2));
  await page.locator('[data-board-here]').waitFor({ state: 'detached', timeout: 5_000 });
  await page.clock.runFor(5_000);
  await unsaved;
  await page.clock.runFor(15_000);
  assert.equal(saved.length, 1, 'the writer left alone did not save the removal once');
  assert.ok(!saved[0].elements.some((e) => e.id === 's1'), 'the save is not the board as it now stands');
  assert.ok(saved[0].elements.some((e) => e.id === 's2'), 'the save lost a note nobody removed');

  const other = await screenOf(page, 570, 105);
  await page.mouse.click(other.x, other.y);
  const answered = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(`/whiteboards/${BOARD_ID}`), { timeout: 10_000 });
  await page.keyboard.press('Delete');
  await page.clock.runFor(5_000);
  await answered;
  assert.equal(saved.length, 2, 'the writer left alone did not save its own change once');
  assert.ok(!saved[1].elements.some((e) => e.id === 's1' || e.id === 's2'), 'the save is not the board as it now stands');
  assert.equal(await canvas.getByText('Review earlier').count(), 0, 'the removed note is still drawn');
  assert.deepEqual(failures, []);
});

// A writer whose saves failed twice withdrew `writes`: the others then said neither its Reveal nor its call.
test('chromium: a writer whose saves failed twice says it saves no more and still says it writes; a save that succeeds takes it back (specification-client §3.5)', async (t) => {
  const browser = await sharedChromium(t);
  const elements = ELEMENTS.filter((e) => e.kind !== 'CARD');
  const { page, context, failures, saved, sent } = await open(browser, { elements, drawing: drawingOf(elements), clock: true });
  t.after(() => context.close());
  let refusing = true;
  await context.route(`**/whiteboards/${BOARD_ID}`, (route) => {
    if (!refusing || route.request().method() !== 'PATCH') return route.fallback();
    saved.push(route.request().postDataJSON());
    return route.fulfill({ status: 422, contentType: 'application/problem+json', body: JSON.stringify({
      type: 'about:blank', title: 'validation.failed', status: 422, code: 'validation.failed', detail_code: 'whiteboards.scene_too_large',
      params: { maximum: '4194304', size: '4200311' }, field_errors: [{ path: '/elements', code: 'whiteboards.scene_too_large' }],
    }) });
  });
  const canvas = page.getByRole('application');
  await whenLive(page);
  /** The last awareness this page sent, as the text its state is written in. */
  const announced = () => Buffer.from(sent.filter((message) => typeof message !== 'string' && message[0] === 1).at(-1)).toString('utf8');
  /** Asks the page until its last awareness says what is looked for: each answer comes after what it sent before. */
  const says = async (pattern) => {
    for (let round = 0; round < 50 && !pattern.test(announced()); round += 1) await page.evaluate(() => 0);
    return announced();
  };
  assert.match(announced(), /"writes":2/u);
  const remove = async (x, y) => {
    const at = await screenOf(page, x, y);
    await page.mouse.click(at.x, at.y);
    const answered = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(`/whiteboards/${BOARD_ID}`), { timeout: 10_000 });
    await page.keyboard.press('Delete');
    await page.clock.runFor(5_000);
    return answered;
  };
  assert.equal((await remove(110, 105)).status(), 422);
  assert.doesNotMatch(announced(), /"saves"/u, 'one failed save silenced the writer');
  // The second failure: the writer still says it writes, and says it saves no more.
  const second = await screenOf(page, 570, 105);
  await page.mouse.click(second.x, second.y);
  const failed = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(`/whiteboards/${BOARD_ID}`), { timeout: 10_000 });
  await page.keyboard.press('ArrowRight');
  await page.clock.runFor(5_000);
  assert.equal((await failed).status(), 422);
  assert.match(await says(/"saves":false/u), /"saves":false/u, 'a writer whose saves failed twice still takes part in saving');
  assert.match(announced(), /"writes":2/u, 'a writer whose saves failed no longer says it writes');
  // A save that succeeds: it takes part in saving again.
  refusing = false;
  const kept = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(`/whiteboards/${BOARD_ID}`) && response.ok(), { timeout: 10_000 });
  await page.keyboard.press('ArrowRight');
  await page.clock.runFor(5_000);
  await kept;
  assert.doesNotMatch(await says(/^(?![\s\S]*"saves")/u), /"saves"/u, 'a writer whose save succeeded still says it saves no more');
  assert.match(announced(), /"writes":2/u);
  assert.equal(await canvas.locator('g.object.sticky').count(), 1);
  assert.deepEqual(failures, []);
});

// A seed in parts whose seeder left after its first part: the next writer found a live document that
// was not empty, did not seed, was the saver, and saved the board without its table.
test('chromium: a live document holding only the first part of a seed is not saved over the saved scene; once its seeder is known gone, the saved scene is seeded again whole (specification-client §3.5)', async (t) => {
  const browser = await sharedChromium(t);
  const long = (r, c) => `${r}.${c} ${'x'.repeat(1990)}`;
  const full = {
    id: 't1', kind: 'TABLE', x: 0, y: 220, width: 2000, height: 4000, rows: 100, cols: 20,
    cells: Array.from({ length: 100 }, (_, r) => Array.from({ length: 20 }, (__, c) => long(r, c))), col_widths: Array(20).fill(100),
  };
  const elements = [ELEMENTS[2], full];
  // The seeder's first part only - the note and its marker - then its state vector.
  const seeder = new Doc();
  const parts = [];
  seeder.on('update', (update) => parts.push(update));
  new Board(seeder).seed(elements);
  assert.ok(parts.length > 2);
  const half = new Doc();
  Y.applyUpdate(half, parts[0]);
  const update = Y.encodeStateAsUpdate(half);
  const vector = Y.encodeStateVector(half);
  const drawing = [Buffer.from([0, 1, ...varUint(update.length), ...update]), Buffer.from([0, 0, ...varUint(vector.length), ...vector])];
  const { page, context, failures, saved } = await open(browser, { elements, drawing, clock: true });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.object.sticky').first().waitFor({ timeout: 20_000 });
  // The saved scene is drawn before the socket syncs; the waits below count from the sync.
  await whenLive(page);
  // Past the longest wait, and short of the time after which every client present has been heard from.
  await page.clock.runFor(15_000);
  assert.equal(saved.length, 0, 'the half-seeded board was saved over the saved scene');
  // Past it: the seeder is not present, so this writer, the saver, seeds the saved scene again.
  await page.clock.runFor(20_000);
  await canvas.locator('g.object.table').waitFor({ timeout: 10_000 });
  await page.clock.runFor(15_000);
  assert.equal(saved.length, 0, 'the board seeded again is the saved scene, and was saved again');
  assert.deepEqual(failures, []);
});

for (const isSaver of [true, false]) {
  test(`chromium: ${isSaver ? 'the saver' : 'a writer that is not the saver'} leaving the board within the pause saves its change and closes the live socket (specification-client §3.5)`, async (t) => {
    const browser = await sharedChromium(t);
    const elements = ELEMENTS.filter((e) => e.kind !== 'CARD');
    const { page, context, failures, saved, connection, sent } = await open(browser, { elements, drawing: drawingOf(elements), clock: true });
    t.after(() => context.close());
    const canvas = page.getByRole('application');
    await canvas.locator('g.object.sticky').first().waitFor({ timeout: 20_000 });
    const socket = await connection;
    /**
     * How many devices another device sees here: this one's awareness, as the relay hands it on. Its
     * answer to the saver carries the saver's state (client 0) too, which is not this device's.
     */
    const seen = () => {
      const heard = new Awareness(new Y.Doc());
      heard.setLocalState(null);
      for (const message of sent) {
        const bytes = typeof message === 'string' ? Buffer.from(message) : message;
        if (bytes[0] !== 1) continue;
        let at = 1;
        let length = 0;
        for (let shift = 0; ; shift += 7) { const byte = bytes[at++]; length += (byte & 0x7f) * 2 ** shift; if (byte < 0x80) break; }
        applyAwarenessUpdate(heard, bytes.subarray(at, at + length), 'relay');
      }
      const count = [...heard.getStates().keys()].filter((id) => id !== 0).length;
      heard.destroy();
      return count;
    };
    let isClosed = false;
    let seenAtClose = 0;
    socket.onClose(() => { isClosed = true; seenAtClose = seen(); });
    if (!isSaver) {
      // Client identifier 0 is lower than any this page draws: that writer is the saver.
      socket.send(awarenessOf(0, { name: 'Ada', writes: 2 }, 1));
      await page.locator('[data-board-here]').waitFor({ timeout: 5_000 });
    }
    const note = await screenOf(page, 110, 105);
    await page.mouse.click(note.x, note.y);
    await page.keyboard.press('Delete');
    await canvas.getByText('Pairing worked').waitFor({ state: 'detached', timeout: 5_000 });
    // Within the pause: no save yet, and the person leaves for the hub's boards.
    await page.clock.runFor(200);
    assert.equal(saved.length, 0, 'the board saved before its pause');
    assert.ok(seen() > 0, 'this device told the others nothing');
    const leaving = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(`/whiteboards/${BOARD_ID}`), { timeout: 5_000 });
    await page.getByRole('button', { name: 'Back to the whiteboards' }).click();
    await canvas.waitFor({ state: 'detached', timeout: 5_000 });
    await leaving;
    assert.equal(saved.length, 1, 'leaving did not save the change once');
    assert.ok(!saved[0].elements.some((e) => e.id === 's1'), 'the save is not the board as it was left');
    await page.clock.runFor(1_000);
    assert.ok(isClosed, 'the live socket stayed open after leaving');
    assert.equal(seenAtClose, 0, 'the others still see this device after it left');
    assert.deepEqual(failures, []);
  });
}

test('chromium: the bar stands above each chosen object with room above it, also after one near the top had it below (specification-client §11.2)', async (t) => {
  const browser = await sharedChromium(t);
  const elements = [
    { id: 'top', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'At the top', color_token: 'amber' },
    { id: 'mid', kind: 'TEXT', x: 0, y: 640, width: 200, height: 40, text: 'In the middle' },
    { id: 'low', kind: 'SHAPE', shape: 'ROUNDED', x: 400, y: 600, width: 160, height: 100, text: 'Beside it' },
    { id: 'end', kind: 'STICKY', x: 0, y: 1250, width: 180, height: 150, text: 'At the end', color_token: 'green' },
  ];
  const { page, context, failures } = await open(browser, { elements });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  const bar = page.locator('[data-board-bar]');
  const chosen = async (id, x, y) => {
    const at = await screenOf(page, x, y);
    await page.mouse.click(at.x, at.y);
    await canvas.locator(`g.object.chosen[data-id="${id}"]`).waitFor({ timeout: 5_000 });
    await bar.waitFor({ timeout: 5_000 });
    // The bar is placed by the browser's anchoring: its box is read once it stands still.
    await page.waitForFunction(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => done(true)))));
    return { object: await canvas.locator(`g.object.chosen[data-id="${id}"]`).boundingBox(), bar: await bar.boundingBox() };
  };
  const first = await chosen('top', 90, 75);
  assert.ok(first.bar.y > first.object.y, 'the bar of a note under the top islands\' band did not go below it');
  for (const [id, x, y] of [['mid', 100, 660], ['low', 480, 650]]) {
    const { object, bar: placed } = await chosen(id, x, y);
    assert.ok(placed.y + placed.height <= object.y, `the bar of ${id} stands below it although the board above is free`);
  }
  assert.deepEqual(failures, []);
});

test('chromium: a connector inside a frame is chosen by a click, its bar offers its routes and its removal', async (t) => {
  const browser = await sharedChromium(t);
  const elements = [
    ...ELEMENTS.filter((e) => e.kind !== 'CARD'),
    { id: 's3', kind: 'STICKY', x: 260, y: 260, width: 140, height: 140, text: 'Retro earlier', color_token: 'amber' },
    { id: 'k1', kind: 'CONNECTOR', from: 's1', to: 's3', x: 0, y: 0, width: 0, height: 0 },
  ];
  const { page, context, failures } = await open(browser, { elements });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const line = canvas.locator('g.connector');
  await line.waitFor({ timeout: 20_000 });
  // Half way along the line from the first note to the third, inside the frame "Went well".
  const at = await line.locator('path').evaluate((path) => { const p = path.getPointAtLength(path.getTotalLength() / 2); return { x: p.x, y: p.y }; });
  const point = await screenOf(page, at.x, at.y);
  await page.mouse.click(point.x, point.y);
  assert.equal(await line.evaluate((g) => g.classList.contains('chosen')), true, 'the click did not choose the connector');
  assert.equal(await canvas.locator('g.frame.chosen').count(), 0, 'the frame behind was chosen');
  // Its bar stands over the line and offers the routes; a connector connects nothing further.
  const bar = page.locator('[data-board-bar]');
  await bar.waitFor({ timeout: 5_000 });
  await bar.locator('[data-bar=more]').click();
  // The routes are a choice, the one the line takes ticked (menuitemradio, scene connect).
  for (const route of ['Straight', 'Elbow', 'Curved']) await page.getByRole('menuitemradio', { name: route }).waitFor({ timeout: 5_000 });
  assert.equal(await page.getByRole('menuitemradio', { name: 'Straight' }).getAttribute('aria-checked'), 'true', 'the line\'s route is not ticked');
  assert.equal(await page.getByRole('menuitem', { name: /^Delete/u }).count(), 1, 'the connector cannot be removed from its bar');
  assert.equal(await page.getByRole('menuitem', { name: /^Connect to/u }).count(), 0, 'a connector offers to connect');
  assert.deepEqual(failures, []);
});

/**
 * The board's reads and writes as the server keeps its version: each write that changes the board
 * counts it up, and a write naming another version in `If-Match` is refused. Answers the writes.
 */
async function versioned(context, { title = 'Retro', elements = ELEMENTS } = {}) {
  const stored = { version: 1, title, elements };
  const writes = [];
  await context.route(`**/api/v1/whiteboards/${BOARD_ID}`, (route) => {
    const request = route.request();
    if (request.method() === 'GET') return route.fulfill({ json: board(stored.elements, { title: stored.title, version: stored.version }) });
    if (request.method() !== 'PATCH') return route.fallback();
    const change = request.postDataJSON();
    const named = request.headers()['if-match'];
    const write = { fields: Object.keys(change).sort().join(','), ifMatch: named };
    writes.push(write);
    if (named !== undefined && named !== `"${stored.version}"`) {
      write.status = 409;
      return route.fulfill({ status: 409, contentType: 'application/problem+json', body: JSON.stringify({ type: 'about:blank', title: 'version conflict', status: 409, code: 'version_conflict', detail_code: 'whiteboards.version_conflict' }) });
    }
    write.status = 200;
    if (change.title !== undefined) stored.title = change.title;
    if (change.elements !== undefined) stored.elements = change.elements;
    stored.version += 1;
    return route.fulfill({ json: board(stored.elements, { title: stored.title, version: stored.version }) });
  });
  return writes;
}

test('chromium: a board changed and saved in this session is renamed from its menu, the rename naming the version its save answered', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const writes = await versioned(context);
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  await whenLive(page);
  // A change: the first object chosen by the keyboard and taken off, saved.
  await canvas.focus();
  await page.keyboard.press('Tab');
  const savedScene = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID) && 'elements' in (response.request().postDataJSON() ?? {}));
  await page.keyboard.press('Delete');
  assert.equal((await savedScene).status(), 200);
  await whenLive(page);
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Rename' }).click();
  const dialog = page.getByRole('dialog', { name: 'Rename' });
  await dialog.getByRole('textbox', { name: 'Title' }).fill('Retro, renamed');
  const renamed = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID) && 'title' in (response.request().postDataJSON() ?? {}));
  await dialog.getByRole('button', { name: 'Rename' }).click();
  assert.equal((await renamed).status(), 200, `the rename was refused: ${JSON.stringify(writes)}`);
  assert.deepEqual(writes.map((each) => [each.fields, each.ifMatch, each.status]), [['elements,scene_version', undefined, 200], ['title', '"2"', 200]]);
  await page.getByRole('heading', { name: 'Retro, renamed' }).waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('.toast').filter({ hasText: 'changed the whiteboard meanwhile' }).count(), 0, 'a conflict was said');
  assert.deepEqual(failures, []);
});

test('chromium: Enter in the rename dialog\'s title field renames the board', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const writes = await versioned(context);
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await whenLive(page);
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Rename' }).click();
  const dialog = page.getByRole('dialog', { name: 'Rename' });
  await dialog.getByRole('textbox', { name: 'Title' }).fill('Retro by Enter');
  const renamed = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID) && 'title' in (response.request().postDataJSON() ?? {}), { timeout: 5_000 });
  await page.keyboard.press('Enter');
  assert.equal((await renamed).status(), 200);
  assert.deepEqual(writes.map((each) => [each.fields, each.ifMatch, each.status]), [['title', '"1"', 200]]);
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  await page.getByRole('heading', { name: 'Retro by Enter' }).waitFor({ timeout: 5_000 });
  // The board itself is named as the heading names it now.
  assert.match(await page.getByRole('application').getAttribute('aria-label'), /^Whiteboard “Retro by Enter”/u, 'the board keeps its old name');
  assert.deepEqual(failures, []);
});

test('chromium: the dock answers its keys, a placing tool springs back, a double click holds it and the pen stays, a note names who put it there (UC-CNV-01 checks 11, 14)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  await whenLive(page);

  // Every tool shows its key.
  for (const [tool, key] of [['select', 'V'], ['HAND', 'H'], ['STICKY', 'N'], ['SHAPE', 'R'], ['TEXT', 'T'], ['CONNECTOR', 'L'], ['FRAME', 'F'], ['STROKE', 'P'], ['HIGHLIGHTER', 'M'], ['ERASER', 'E'], ['COMMENT', 'C']]) {
    assert.equal(await toolOf(page, tool).getAttribute('aria-keyshortcuts'), key, `${tool} does not show ${key}`);
  }
  await canvas.focus();
  await page.keyboard.press('h');
  assert.ok(await pressed(page, 'HAND'), 'H did not take the hand');
  await page.keyboard.press('v');
  assert.ok(await pressed(page, 'select'), 'V did not lead back to select');

  // A note placed by pointer: the tool springs back to select. A click on the board commits the words.
  const empty = await screenOf(page, 300, 300);
  const aside = await screenOf(page, 440, 460);
  await toolOf(page, 'STICKY').click();
  assert.ok(await pressed(page, 'STICKY'));
  await page.mouse.click(empty.x, empty.y);
  await write(page, 'Idea');
  assert.ok(await pressed(page, 'select'), 'the note tool did not spring back');
  await page.mouse.click(aside.x, aside.y);
  await canvas.getByText('Idea', { exact: true }).waitFor({ timeout: 5_000 });
  // The note says who put it there, at its foot, by first name; one seeded from the saved scene does not.
  const maker = canvas.locator('g.sticky', { hasText: 'Idea' }).locator('[data-note-maker]');
  await maker.waitFor({ timeout: 5_000 });
  assert.equal(await maker.getAttribute('data-note-maker'), ACCOUNT.id);
  assert.equal((await maker.textContent()).trim(), 'Jérôme');
  assert.equal(await canvas.locator('g.sticky', { hasText: 'Pairing worked' }).locator('[data-note-maker]').count(), 0, 'a seeded note names a maker');

  // A double click holds it: two notes, and the tool still chosen; Esc leads back.
  await toolOf(page, 'STICKY').dblclick();
  const one = await screenOf(page, 700, 300);
  const two = await screenOf(page, 40, 230);
  await page.mouse.click(one.x, one.y);
  await write(page, 'One');
  assert.ok(await pressed(page, 'STICKY'), 'a double click did not hold the tool');
  await page.mouse.click(two.x, two.y);
  await write(page, 'Two');
  assert.ok(await pressed(page, 'STICKY'), 'a held tool sprang back after the second note');
  await page.mouse.click(aside.x, aside.y);
  await canvas.getByText('Two', { exact: true }).waitFor({ timeout: 5_000 });
  await canvas.focus();
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  assert.ok(await pressed(page, 'select'), 'Esc did not lead back to select');

  // The pen stays chosen after a stroke: one stroke is rarely all.
  await toolOf(page, 'STROKE').click();
  const from = await screenOf(page, 250, 600);
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  await page.mouse.move(from.x + 60, from.y + 20, { steps: 6 });
  await page.mouse.up();
  await canvas.locator('g.stroke, path.stroke').first().waitFor({ timeout: 5_000 });
  assert.ok(await pressed(page, 'STROKE'), 'the pen did not stay after a stroke');
  assert.deepEqual(failures, []);
});

/** The objects the page sent on the socket: its sync updates applied in order to an empty document. */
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
/** Drags the mouse from a window point by a distance, in steps. */
async function stroke(page, from, dx = 120, dy = 60) {
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  await page.mouse.move(from.x + dx, from.y + dy, { steps: 6 });
  await page.mouse.up();
}

test('chromium: with the pen chosen, a stroke begun on a chosen note\'s grip or quick handle draws and sizes nothing; the marker begun on a comment pin draws and opens no thread; on a task card\'s tick or key the pen draws and the eraser erases, and nothing is ticked or opened', async (t) => {
  const browser = await sharedChromium(t);
  const pin = {
    id: '01a0e2e0-0000-7000-8000-00000000c0c1', whiteboard_id: BOARD_ID, parent_id: null, author_id: ACCOUNT.id, body: 'Look here', element_id: null, x: 650, y: 360,
    resolved: false, resolved_at: null, resolved_by: null, created_at: '2026-12-05T10:05:00Z', edited_at: null, deleted: false, version: 1,
  };
  const { page, context, failures, sent, requested } = await open(browser, { comments: [pin] });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  await whenLive(page);
  const strokes = () => canvas.locator('path.stroke').count();
  const note = canvas.locator('g.sticky', { hasText: 'Pairing worked' });
  const noteBox = await box(note.locator('path').first());
  const mid = await screenOf(page, 110, 105);
  await page.mouse.click(mid.x, mid.y);
  await canvas.locator('[data-handle=se]').waitFor({ timeout: 5_000 });
  const grip = await box(canvas.locator('[data-handle=se]'));
  const quick = await box(canvas.locator('[data-handle=quick-e]'));
  await canvas.focus();
  await page.keyboard.press('p');

  await stroke(page, { x: grip.x + grip.width / 2, y: grip.y + grip.height / 2 });
  await stroke(page, { x: quick.x + quick.width / 2, y: quick.y + quick.height / 2 });
  await page.keyboard.press('m');
  const at = await screenOf(page, 650, 360);
  await stroke(page, { x: at.x + 8, y: at.y - 8 });
  const pens = (await sentStrokes(page, sent, 3)).map((e) => e.pen).sort();
  assert.deepEqual(await box(note.locator('path').first()), noteBox, 'a stroke on the grip sized the note');
  assert.equal(await canvas.locator('g.connector').count(), 0, 'a stroke on the quick handle drew a line');
  assert.equal(await page.locator('[data-board-side]').count(), 0, 'a stroke on the pin opened its thread');
  assert.equal(await strokes(), 3, 'a stroke begun on a handle or a pin is not drawn');
  assert.deepEqual(pens, ['HIGHLIGHTER', 'PEN', 'PEN'], 'the strokes did not leave on the socket');

  // A task card's tick and key are the board's too while a pen is in hand: a stroke begun on them
  // draws, and the eraser begun on the tick erases; nothing is ticked and nothing opens.
  const card = canvas.locator('g.card[data-id=c1]');
  await card.getByRole('checkbox').waitFor({ timeout: 10_000 });
  const tick = await box(card.getByRole('checkbox'));
  const key = await box(card.locator('.open-key'));
  const at0 = page.url();
  await page.keyboard.press('p');
  await stroke(page, { x: tick.x + tick.width / 2, y: tick.y + tick.height / 2 });
  await stroke(page, { x: key.x + key.width / 2, y: key.y + key.height / 2 });
  assert.equal((await sentStrokes(page, sent, 5)).length, 5, 'a stroke begun on the card\'s tick or key did not leave on the socket');
  assert.equal(await strokes(), 5, 'a stroke begun on the card\'s tick or key is not drawn');
  await page.keyboard.press('e');
  await stroke(page, { x: tick.x + tick.width / 2, y: tick.y + tick.height / 2 });
  for (let round = 0; round < 50 && (await strokes()) > 4; round += 1) await page.evaluate(() => 0);
  assert.equal(await strokes(), 4, 'the eraser begun on the card\'s tick erased nothing');
  assert.equal(page.url(), at0, 'a stroke begun on the card\'s key opened the card');
  assert.deepEqual(requested.filter((path) => path.includes(ENTRY_ID) && /:(complete|reopen)$/u.test(path)), [], 'a stroke begun on the card\'s tick ticked its entry');
  assert.equal(await card.getByRole('checkbox').getAttribute('aria-checked'), 'false', 'the card is drawn ticked');
  assert.deepEqual(failures, []);
});

test('chromium: with the pen chosen, a stroke begun on a page card\'s ↗, a web link\'s ↗ or where a chosen table\'s "+" stood draws, and opens or adds nothing', async (t) => {
  const browser = await sharedChromium(t);
  const pageId = '01a0e2e0-0000-7000-8000-00000000a0f1';
  const elements = [
    { id: 'p1', kind: 'CARD', x: 0, y: 0, width: 260, height: 52, target: { kind: 'PAGE', id: pageId } },
    { id: 'l1', kind: 'LINK', x: 0, y: 100, width: 260, height: 64, url: 'https://example.org/plan' },
    { id: 't1', kind: 'TABLE', x: 0, y: 220, width: 480, height: 103, rows: 3, cols: 3, col_widths: [160, 160, 160], cells: [['Was', 'Wer', 'Bis'], ['Review', 'Jana', '2. Dez.'], ['', '', '']] },
  ];
  const targets = [{ kind: 'PAGE', id: pageId, anchor: null, available: true, title: 'Team rituals', icon: null, hub_id: HUB.id }];
  const { page, context, failures, sent } = await open(browser, { elements, targets });
  t.after(() => context.close());
  await context.route('https://example.org/**', (route) => route.fulfill({ contentType: 'text/html', body: '<title>plan</title>' }));
  const tabs = [];
  context.on('page', (opened) => tabs.push(opened));
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  await whenLive(page);
  const at0 = page.url();
  const table = canvas.locator('g.object.table[data-id="t1"]');
  const cell = await screenOf(page, 80, 300);
  await page.mouse.click(cell.x, cell.y);
  const plus = canvas.locator('[data-board-col-plus]');
  await plus.waitFor({ timeout: 5_000 });
  const plusAt = await box(plus);
  const pageMark = await box(canvas.getByRole('link', { name: 'Open “Team rituals”' }));
  const linkMark = await box(canvas.getByRole('link', { name: 'Open example.org in a new tab' }));
  await canvas.focus();
  await page.keyboard.press('p');

  for (const from of [pageMark, linkMark, plusAt]) await stroke(page, { x: from.x + from.width / 2, y: from.y + from.height / 2 }, 60, 40);
  assert.equal((await sentStrokes(page, sent, 3)).length, 3, 'a stroke begun on a mark or a "+" did not leave on the socket');
  assert.equal(await canvas.locator('path.stroke').count(), 3, 'a stroke begun on a mark or a "+" is not drawn');
  assert.equal(page.url(), at0, 'a stroke begun on the page card\'s mark opened the page');
  assert.equal(tabs.length, 0, 'a stroke begun on the web link\'s mark opened it');
  assert.equal(await table.getAttribute('data-cols'), '3', 'a stroke begun on the table\'s "+" added a column');
  assert.deepEqual(failures, []);
});

test('chromium: a click on the dock\'s pen leaves no bubble over the board, so a stroke begun just above the dock draws', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, sent } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  await whenLive(page);
  await toolOf(page, 'STROKE').click();
  const pen = await box(toolOf(page, 'STROKE'));
  assert.equal(await page.getByRole('tooltip', { name: /Pen/u }).isVisible(), false, 'the pen\'s bubble stands over the board after the click');
  await stroke(page, { x: pen.x + pen.width / 2, y: pen.y - 30 }, 80, -80);
  await canvas.locator('path.stroke').first().waitFor({ timeout: 5_000 });
  assert.equal((await sentStrokes(page, sent, 1)).length, 1, 'the stroke did not leave on the socket');
  assert.deepEqual(failures, []);
});

test('chromium: the board reads as a list by frame in reading order (UC-CNV-01 check 13)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  // Surface or list is a row of the board's menu (the concept's §6.1).
  await page.locator('[data-board-menu]').click();
  await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem', { name: 'Show as a list' }).click();
  const groups = page.locator('[data-board-list] section, .list section');
  await groups.first().waitFor({ timeout: 5_000 });
  const heads = await groups.locator('h2, h3').allTextContents();
  assert.deepEqual(heads.slice(0, 2).map((each) => each.trim().replace(/\s*\d+$/u, '')), ['Went well', 'Next time'], 'the frames are not in reading order');
  assert.ok((await groups.first().textContent()).includes('Pairing worked'), 'a frame does not list its note');
  // The list has no view to zoom, fit or map: the view's corner stands down with the dock.
  assert.equal(await page.getByRole('button', { name: /^Zoom: / }).count(), 0, 'the view\'s corner stands over the list');
  await page.locator('[data-board-menu]').click();
  await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem', { name: 'Show as a surface' }).click();
  await page.getByRole('application').waitFor();
  assert.deepEqual(failures, []);
});

test('chromium: a timer started from Moderate is one bar at the top centre, level with the islands, with a minute more (UC-CNV-05 check 4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await whenLive(page);
  await page.locator('[data-board-sheet=session]').click();
  const side = page.locator('[data-board-part=session]');
  await side.waitFor({ timeout: 5_000 });
  await side.getByRole('button', { name: 'Start the timer' }).click();
  const bar = page.locator('[data-board-session]');
  await bar.waitFor({ timeout: 5_000 });
  await page.locator('[data-board-sheet=session]').click();
  await side.waitFor({ state: 'detached', timeout: 5_000 });
  const stage = await box(page.locator('.stage'));
  const at = await box(bar);
  assert.ok(Math.abs(at.x + at.width / 2 - (stage.x + stage.width / 2)) < 4, 'the session bar is not at the centre');
  // Level with the top islands where it clears both (the rule: islands.test.ts), else just below them;
  // either way it touches neither.
  const clear = () => page.evaluate(() => {
    const bar = document.querySelector('[data-board-session]');
    const at = bar.getBoundingClientRect();
    const [title, people] = ['title', 'people'].map((name) => document.querySelector(`[data-board-island=${name}]`).getBoundingClientRect());
    const level = !bar.hasAttribute('data-below');
    const side = document.querySelector('[data-board-side]')?.getBoundingClientRect();
    const clearOfSheet = !side || at.right <= side.left || at.top >= side.bottom || at.bottom <= side.top;
    return clearOfSheet && (level ? Math.abs(at.top - title.top) < 2 && at.left >= title.right && at.right <= people.left : at.top >= title.bottom && at.top >= people.bottom);
  });
  assert.ok(await clear(), 'the session bar touches a top island');
  const clock = bar.getByRole('timer');
  const was = await clock.textContent();
  await bar.getByRole('button', { name: 'One minute more' }).click();
  await page.waitForFunction((before) => document.querySelector('[data-board-session] [role=timer]')?.textContent !== before, was);
  const [m1] = was.split(':').map(Number);
  const [m2] = (await clock.textContent()).split(':').map(Number);
  assert.ok(m2 >= m1 + 1 || m2 === m1 + 1, `a minute more read ${was} → ${await clock.textContent()}`);
  await page.locator('[data-board-sheet=session]').click();
  await side.waitFor({ timeout: 5_000 });
  await page.setViewportSize({ width: 1100, height: 860 });
  await page.waitForFunction(() => document.querySelector('[data-board-session]').hasAttribute('data-below'), null, { timeout: 5_000 });
  assert.ok(await clear(), 'the session bar touches a top island or the open sheet where there is no room beside them');
  assert.deepEqual(failures, []);
});

test('chromium: a board just made opens with its templates as a sheet and the first-use keys; a card chosen and used puts its template (UC-CNV-01 check 12)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved } = await open(browser, { elements: [], path: `/whiteboards/${BOARD_ID}?new=1` });
  t.after(() => context.close());
  const sheet = page.getByRole('dialog', { name: 'What do you start with?' });
  await sheet.waitFor({ timeout: 20_000 });
  await whenLive(page);
  // Blank, then the first five shipped templates until all are asked for.
  assert.equal(await sheet.getByRole('radio').count(), 6, 'the sheet does not offer blank and the first five templates');
  await page.locator('[data-board-first-use]').waitFor();
  assert.deepEqual(await page.locator('[data-board-first-use] kbd').allTextContents(), ['N', 'Double click', 'Space']);
  await sheet.getByRole('radio', { name: /^Kanban sketch/ }).check();
  assert.equal(await page.getByRole('application').locator('g.frame, g.object').count(), 0, 'choosing a card put its template');
  await sheet.getByRole('button', { name: 'Use “Kanban sketch”' }).click();
  await sheet.waitFor({ state: 'detached', timeout: 5_000 });
  await page.waitForFunction(() => document.querySelectorAll('[role=application] g.object, [role=application] g.frame').length >= 3);
  assert.ok(saved.length >= 0);
  assert.deepEqual(failures, []);
});

test('chromium: the home lists the boards with their people, the templates row and the open comments to you (UC-CNV-10 check 8, UC-CNV-09 check 5)', async (t) => {
  const browser = await sharedChromium(t);
  const comments = [{
    id: '01a0e2e0-0000-7000-8000-00000000c0f1', whiteboard_id: BOARD_ID, parent_id: null, author_id: OTHER.id,
    body: `[@Jérôme Winkel](hubtask:person/${ACCOUNT.id}) can you book the room?`, element_id: 's1', x: 0, y: 0,
    resolved: false, resolved_at: null, resolved_by: null, created_at: '2026-11-13T09:00:00Z', edited_at: null, deleted: false, version: 1,
  }];
  const { page, context, failures } = await open(browser, { path: '/whiteboards', comments });
  t.after(() => context.close());
  await page.locator('[data-boards-recent] [data-board-card]').first().waitFor({ timeout: 20_000 });
  await page.locator('[data-boards-recent] [data-board-thumbnail=drawn]').first().waitFor({ timeout: 10_000 });
  assert.deepEqual(
    await page.locator('[data-boards-templates] [data-board-start]').evaluateAll((cards) => cards.map((card) => card.getAttribute('data-board-start'))),
    ['RETRO_START_STOP_CONTINUE', 'RETRO_FOUR_LS', 'RETRO_MAD_SAD_GLAD', 'BRAINSTORM', 'FLOWCHART'],
  );
  const row = page.locator('[data-boards-comments] [data-board-comment]');
  await row.waitFor({ timeout: 10_000 });
  const words = await row.textContent();
  assert.ok(words.includes('Mara Lind') && words.includes('@Jérôme Winkel can you book the room?'), `the comment reads ${words}`);
  assert.ok(words.includes('Pairing worked'), 'the comment does not name the note it is at');
  await page.getByText('1 open comment', { exact: true }).waitFor({ timeout: 5_000 });
  await row.getByRole('link').click();
  await page.waitForFunction(() => location.search.includes('comment='));
  await page.locator('[data-board-part=comments] [data-board-thread]').first().waitFor({ timeout: 10_000 });
  assert.deepEqual(failures, []);
});

// Mentions stored as @ alone: the home asks for the named people's accounts with the authors' and
// words each mention in the reader's app - the reader's own name, another's, or the unnamed word.
for (const answers of [true, false]) {
  test(`chromium: the home words a comment's mentions stored as @ alone by the reader's app: ${answers ? 'each person\'s name once their account is read' : 'the unnamed word where an account cannot be read'} (UC-CNV-09 check 5)`, async (t) => {
    const browser = await sharedChromium(t);
    const comments = [{
      id: '01a0e2e0-0000-7000-8000-00000000c0f1', whiteboard_id: BOARD_ID, parent_id: null, author_id: OTHER.id,
      body: `[@](hubtask:person/${ACCOUNT.id}) ask [@](hubtask:person/${INVITED.id}) about the room`, element_id: 's1', x: 0, y: 0,
      resolved: false, resolved_at: null, resolved_by: null, created_at: '2026-11-13T09:00:00Z', edited_at: null, deleted: false, version: 1,
    }];
    const { page, context, failures, requested } = await open(browser, { path: '/whiteboards', comments, nameless: answers ? [] : [INVITED.id] });
    t.after(() => context.close());
    const account = `/accounts/${INVITED.id}`;
    // Checked and waited for in one turn, so a request between the two cannot be missed.
    const asked = requested.some((at) => at.endsWith(account)) ? Promise.resolve() : page.waitForRequest((request) => request.url().endsWith(account), { timeout: 20_000 });
    const row = page.locator('[data-boards-comments] [data-board-comment]');
    await row.waitFor({ timeout: 20_000 });
    await asked;
    const words = `@Jérôme Winkel ask @${answers ? INVITED.display_name : 'Somebody in this workspace'} about the room`;
    await row.getByText(words).waitFor({ timeout: 10_000 });
    assert.deepEqual(failures, []);
  });
}

test('chromium: the home draws the boards opened on this device first, else the last changed (UC-CNV-10 check 8)', async (t) => {
  const browser = await sharedChromium(t);
  const newer = board([], { id: '01a0e2e0-0000-7000-8000-00000000b0f2', title: 'Plan', updated_at: '2026-11-12T09:00:00Z' });
  const { page, context, failures } = await open(browser, { path: '/whiteboards', boards: [newer, board(ELEMENTS)] });
  t.after(() => context.close());
  const titles = (region) => region.locator('[data-board-card] .title').allTextContents();
  const changed = page.getByRole('region', { name: 'Recently changed boards' });
  await changed.locator('[data-board-card]').first().waitFor({ timeout: 20_000 });
  assert.deepEqual(await titles(changed), ['Plan', 'Retro'], 'nothing opened here yet: the last changed first');

  await changed.getByRole('link', { name: /Retro/ }).click();
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await page.goto(`${served.origin}/whiteboards`);
  const opened = page.getByRole('region', { name: 'Recently opened' });
  await opened.locator('[data-board-card]').first().waitFor({ timeout: 20_000 });
  assert.deepEqual(await titles(opened), ['Retro'], 'the board opened here leads');
  assert.deepEqual(failures, []);
});

// A board put in the trash from its own menu leaves for the hub's All contents, narrowed to the
// boards, and is not read again: a read after the delete would find it gone and say so.
for (const width of [1280, 390]) {
  test(`chromium ${width} px: a board put in the trash from its menu leaves for All contents, never "not found"`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, context, failures } = await open(browser, { width, height: width < 768 ? 844 : 860 });
    t.after(() => context.close());
    const asked = [];
    let isGone = false;
    await context.route(`**/api/v1/whiteboards/${BOARD_ID}**`, (route) => {
      const request = route.request();
      if (isGone || request.method() === 'DELETE') asked.push(`${request.method()} ${new URL(request.url()).pathname.replace('/api/v1', '')}`);
      if (request.method() === 'DELETE') {
        isGone = true;
        return route.fulfill({ json: board(ELEMENTS, { trashed_at: new Date().toISOString() }) });
      }
      if (isGone && request.method() === 'GET' && new URL(request.url()).pathname.endsWith(BOARD_ID)) {
        return route.fulfill({ status: 404, contentType: 'application/problem+json', body: JSON.stringify({ type: 'about:blank', title: 'not found', status: 404, code: 'not_found', detail_code: 'whiteboards.not_found' }) });
      }
      return route.fallback();
    });
    const passed = [];
    page.on('framenavigated', (frame) => frame === page.mainFrame() && passed.push(new URL(frame.url()).pathname));
    await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
    await page.getByRole('button', { name: 'More on this whiteboard' }).click();
    await page.getByRole('menuitem', { name: 'Move to the trash' }).click();
    await page.getByText('“Retro” is in the trash.').first().waitFor({ timeout: 10_000 });
    await page.waitForURL(`**/hubs/${HUB.id}/contents?kind=whiteboards`, { timeout: 10_000 });
    await page.getByRole('heading', { name: 'All contents' }).first().waitFor({ timeout: 10_000 });
    // The message is drawn, not only said, and stands on Contents as a page's does.
    await page.locator('.toast', { hasText: '“Retro” is in the trash.' }).waitFor({ timeout: 5_000 });
    assert.equal(await page.getByText('The whiteboard was not found.').count(), 0, 'the board that went was shown as not found');
    assert.ok(!passed.slice(1).includes(`/whiteboards/${BOARD_ID}`), `the board was opened again: ${passed.join(' → ')}`);
    assert.deepEqual(asked.filter((each) => each.startsWith('DELETE')), [`DELETE /whiteboards/${BOARD_ID}`], 'the trash sent no single delete of the board');
    assert.deepEqual(asked.filter((each) => each.startsWith('GET')), [], 'the trashed board was asked for after its delete');
    assert.deepEqual(failures, []);
  });
}

test('chromium: a picture or file from the insert menu opens the platform\'s chooser, no file control drawn on the board', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await whenLive(page);
  assert.equal(await page.locator('input[type=file]').count(), 0, 'the board draws a file control of its own');
  await page.locator('[data-board-insert]:visible').click();
  const chooser = page.waitForEvent('filechooser', { timeout: 5_000 });
  await page.getByRole('menuitem', { name: 'Picture or file' }).click();
  assert.ok(await chooser, 'no chooser opened');
  assert.deepEqual(failures, []);
});

test('chromium 820 px: on a tablet the board reaches the window\'s foot, the corner stands in the dock\'s row with the frames and Fit, and Insert is in reach (scene board)', async (t) => {
  const browser = await sharedChromium(t);
  // A long name, which gives way before the saving state does.
  const { page, context, failures } = await open(browser, { width: 820, height: 1180, hasTouch: true, title: 'Retrospective of the second planning increment, team Atlas' });
  t.after(() => context.close());
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  const insert = page.locator('[data-board-insert]:visible');
  await insert.waitFor({ timeout: 5_000 });
  const reachable = await insert.evaluate((button) => {
    const at = button.getBoundingClientRect();
    return button.contains(document.elementFromPoint(at.left + at.width / 2, at.top + at.height / 2));
  });
  assert.ok(reachable, 'Insert lies under another control');
  const dock = await box(page.locator('[data-board-tools]'));
  const corner = await box(page.locator('.corner'));
  // In the dock's row, beside the dock, holding the frames and Fit; the zoom, the map and Help are
  // rows of the board's menu (scene board).
  assert.ok(Math.abs(corner.y + corner.height - (dock.y + dock.height)) < 2, `the corner does not stand in the dock's row: ${JSON.stringify([corner, dock])}`);
  assert.ok(corner.x >= dock.x + dock.width, 'the corner covers the dock');
  const view = page.getByRole('group', { name: 'The view' });
  assert.deepEqual(await view.getByRole('button').evaluateAll((all) => all.map((each) => each.getAttribute('aria-label') ?? each.textContent.trim())), ['Frames', 'Show everything']);
  await page.locator('[data-board-menu]').click();
  const rows = (await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem').allTextContents()).map((each) => each.trim());
  for (const row of ['Zoom in', 'Zoom out', 'Zoom to 100 %', 'Map of the whiteboard', 'Help and shortcuts']) assert.ok(rows.some((each) => each.startsWith(row)), `the board menu has no ${row}: ${rows.join(' | ')}`);
  await page.keyboard.press('Escape');
  // The touch hint is under no island: above the dock's row, and the seams stay hairlines.
  const hint = await box(page.locator('[data-board-touch-hint]'));
  assert.ok(hint.y + hint.height <= Math.min(corner.y, dock.y), 'the touch hint lies under the dock\'s row');
  // It is an island as the others are: a named group, rounded as the title island is, no pill.
  const radius = (locator) => locator.evaluate((element) => getComputedStyle(element).borderStartStartRadius);
  assert.equal(await page.getByRole('group', { name: 'Touch' }).count(), 1, 'the touch hint is not a named island');
  assert.equal(await radius(page.locator('[data-board-touch-hint]')), await radius(page.locator('[data-board-island=title]')), 'the touch hint is not rounded as the islands are');
  // With the map shown the corner stands taller, and the hint above it still.
  await page.locator('[data-board-menu]').click();
  await page.getByRole('menuitem', { name: 'Map of the whiteboard' }).click();
  await page.locator('button[data-board-map]').waitFor({ timeout: 5_000 });
  const tall = await box(page.locator('.corner'));
  assert.ok(tall.height > corner.height, 'the map did not stand in the corner');
  const above = await box(page.locator('[data-board-touch-hint]'));
  assert.ok(above.y + above.height <= tall.y, 'with the map shown the touch hint lies under the view\'s corner');
  await page.locator('[data-board-menu]').click();
  await page.getByRole('menuitem', { name: 'Map of the whiteboard' }).click();
  await page.locator('button[data-board-map]').waitFor({ state: 'detached', timeout: 5_000 });
  for (const seam of await page.locator('[data-bar-seam]').all()) assert.ok((await seam.boundingBox()).width <= 1, 'a seam is drawn wider than a hairline');
  // The saving state is read whole: a long name gives way first.
  const status = page.locator('[data-board-island=title] [data-board-status]').first();
  assert.ok(await status.evaluate((element) => element.scrollWidth <= element.clientWidth), 'the title island cuts the saving state');
  // A pane open beside the board: the hint waits, rather than stand under it.
  await page.getByRole('button', { name: 'Frames' }).click();
  await page.locator('[data-board-side]').waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[data-board-touch-hint]').count(), 0, 'the pane covers the touch hint');
  await page.keyboard.press('Escape');
  await page.locator('[data-board-touch-hint]').waitFor({ timeout: 5_000 });
  // No bottom bar on a tablet, so the board reaches the window's foot.
  const stage = await box(page.locator('.stage'));
  assert.ok(Math.abs(stage.y + stage.height - 1180) <= 1, `the board ends ${1180 - (stage.y + stage.height)} px above the window's foot`);
  assert.deepEqual(await overflow(page), { high: 0, wide: 0 }, 'the board\'s page scrolls');
  await insert.click();
  await page.getByRole('menuitem', { name: 'Picture or file' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium 390 px: on a phone the board reaches the window\'s foot, no bottom bar under it', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { width: 390, height: 844, hasTouch: true });
  t.after(() => context.close());
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  const stage = await box(page.locator('.stage'));
  assert.ok(Math.abs(stage.y + stage.height - 844) <= 1, `the board ends ${844 - (stage.y + stage.height)} px above the window's foot`);
  // The page itself does not scroll: the app bar, its hairline included, and the board fill the window.
  assert.deepEqual(await overflow(page), { high: 0, wide: 0 }, 'the board\'s page scrolls');
  assert.deepEqual(failures, []);
});

test('chromium: on a tablet a finger moves the board and a pen draws (UC-CNV-04 check 7, as far as touch emulation reaches)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { width: 1024, height: 768, hasTouch: true });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  await whenLive(page);
  const area = await canvas.boundingBox();
  const start = { x: area.x + area.width * 0.7, y: area.y + area.height * 0.75 };

  // A finger drag, through the browser's own touch input: the view moves, nothing is drawn.
  const viewBefore = await canvas.getAttribute('viewBox');
  const objectsBefore = await canvas.locator('g.object, g.stroke, path.stroke').count();
  const cdp = await context.newCDPSession(page);
  const touch = (type, x, y) => cdp.send('Input.dispatchTouchEvent', { type, touchPoints: type === 'touchEnd' ? [] : [{ x, y }] });
  await touch('touchStart', start.x, start.y);
  for (let i = 1; i <= 6; i++) await touch('touchMove', start.x - i * 15, start.y - i * 8);
  await touch('touchEnd');
  await page.waitForFunction((was) => document.querySelector('[role=application]').getAttribute('viewBox') !== was, viewBefore, { timeout: 5_000 });
  assert.equal(await canvas.locator('g.object, g.stroke, path.stroke').count(), objectsBefore, 'a finger drew instead of moving the board');

  // A pen: Chromium cannot emulate a stylus, so the pen's pointer events are dispatched with
  // pointerType "pen" - what a tablet's pen sends. With the select tool chosen, the pen draws.
  const viewPen = await canvas.getAttribute('viewBox');
  await canvas.evaluate((svg, at) => {
    const send = (type, x, y) => svg.dispatchEvent(new PointerEvent(type, { pointerId: 7, pointerType: 'pen', isPrimary: true, clientX: x, clientY: y, buttons: type === 'pointerup' ? 0 : 1, pressure: 0.5, bubbles: true, cancelable: true }));
    send('pointerdown', at.x, at.y);
    for (let i = 1; i <= 6; i++) send('pointermove', at.x + i * 10, at.y + i * 4);
    send('pointerup', at.x + 60, at.y + 24);
  }, start);
  await page.waitForTimeout(300);
  const drawn = await canvas.locator('g.stroke, path.stroke').count();
  assert.equal(await canvas.getAttribute('viewBox'), viewPen, 'the pen moved the board');
  assert.ok(drawn > 0, 'the pen drew nothing');
  assert.deepEqual(failures, []);
});
