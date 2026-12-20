// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Tables (specification-client.md §7, §11.3, §11.4, §15.2): UC-CNV-01 checks 18 and 19 (a table
// put from Insert by a press or drawn by a drag, words written in its cells, Tab and the arrows
// between them, rows and columns added and removed at an end and in the middle, the head row
// switched, its text size, a bold word). Values from a spreadsheet pasted as a table, one note per
// row and one note per cell, Escape pasting nothing; cells copied out as values; the limits said
// before a write; the list view's table; a board left alone writing nothing; a locked table and a
// reader that change nothing; two people at once, one putting a row in while the other types
// below it, each keeping their words with their row (specification-client.md §3.2). Mouse and
// keyboard; Chromium.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { join, dirname } from 'node:path';

import { Board, Doc } from '@hubtask/whiteboard';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000d0d1';
const TABLE = {
  id: 't1', kind: 'TABLE', x: 0, y: 0, width: 480, height: 103, rows: 3, cols: 3, col_widths: [160, 160, 160],
  cells: [['Was', 'Wer', 'Bis'], ['Review', 'Jana', '2. Dez.'], ['', '', '']],
};
const ELEMENTS = [TABLE, { id: 'n1', kind: 'STICKY', x: 0, y: 400, width: 160, height: 120, text: 'Loose', color_token: 'amber' }];
const boardOf = (elements, writable = true) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Tables', background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable, trashed_at: null,
  scene_bytes: JSON.stringify(elements).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-11-30T09:00:00Z',
  updated_by: OTHER.id, updated_at: '2026-11-30T09:00:00Z', version: 1, scene_version: 2,
});

async function open(browser, elements = ELEMENTS, writable = true, drawn = true, clock = false, live = undefined, { width = 1440, height = 900, isMobile = false, connected = true } = {}) {
  const { page, context, failures } = await signedIn(browser, width, height, { isMobile });
  // The page's clock, where a walk waits out the save's pause: it runs the pause, not the wall clock.
  if (clock) await page.clock.install();
  const saved = [];
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    if (live) { live.connect(ws); return; }
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && route.request().method() === 'PATCH') {
      const body = route.request().postDataJSON();
      saved.push(body);
      return route.fulfill({ json: boardOf(body.elements ?? elements) });
    }
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: boardOf(elements, writable) });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  // A board whose objects lie far apart may open on none of them.
  await (drawn ? canvas.locator('g.object').first() : canvas).waitFor({ timeout: 20_000 });
  const state = writable ? 'Saved' : 'Read only';
  // A walk whose live document has not come yet sees the saved scene and no state.
  if (connected) await page.waitForFunction((word) => document.querySelector('[data-board-status]')?.textContent.includes(word), state, { timeout: 10_000 });
  return { page, context, failures, saved, canvas };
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

async function clickAt(page, x, y, options = {}) {
  const p = await screenOf(page, x, y);
  await page.mouse.click(p.x, p.y, options);
}

/** Drags from a window point to a board point in steps, Ctrl/⌘ held where asked. */
async function dragTo(page, from, x, y, { ctrl = false, before } = {}) {
  const to = await screenOf(page, x, y);
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  if (ctrl) await page.keyboard.down('ControlOrMeta');
  await page.mouse.move((from.x + to.x) / 2, (from.y + to.y) / 2, { steps: 4 });
  await page.mouse.move(to.x, to.y, { steps: 4 });
  const seen = before ? await before() : undefined;
  await page.mouse.up();
  if (ctrl) await page.keyboard.up('ControlOrMeta');
  return seen;
}


/** The middle of a table's cell on the screen, by its layout's row and column lines. */
async function cellPoint(page, id, row, col) {
  const box = await page.locator(`g.object.table[data-id="${id}"] .table-ground`).boundingBox();
  const rows = Number(await page.locator(`g.object.table[data-id="${id}"]`).getAttribute('data-rows'));
  const cols = Number(await page.locator(`g.object.table[data-id="${id}"]`).getAttribute('data-cols'));
  return { x: box.x + ((col + 0.5) * box.width) / cols, y: box.y + ((row + 0.5) * box.height) / rows };
}

/** Waits for a save whose scene the test accepts, registered before the act that causes it. */
function saveWhere(page, accepts) {
  return page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID) && accepts(request.postDataJSON().elements ?? []), { timeout: 15_000 });
}
const tableIn = (elements, id) => elements.find((e) => e.id === id);

// The Yjs the board package draws with, as its own module: a second copy would not read its documents.
const Y = await import(pathToFileURL(createRequire(import.meta.resolve('@hubtask/whiteboard')).resolve('yjs').replace(/\.cjs$/, '.mjs')).href);

function varUint(n) {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
}

/** A sync message of a kind (0 the state vector, 1 what the other lacks, 2 an update) holding bytes. */
const syncOf = (kind, bytes) => Buffer.from([0, kind, ...varUint(bytes.length), ...bytes]);

/**
 * The realtime server as two pages meet on it: one live document holding the elements, handed to
 * each page as it connects, and every update a page sends handed to the other. While `hold` stands,
 * the updates wait, as two devices offline at once; `release` hands them on.
 */
function relay(elements) {
  const doc = new Doc();
  new Board(doc).seed(elements);
  const sockets = [];
  const held = [];
  let holding = false;
  const deliver = (from, update) => { for (const ws of sockets) if (ws !== from) ws.send(syncOf(2, update)); };
  return {
    connect(ws) {
      sockets.push(ws);
      ws.onMessage((message) => {
        const bytes = typeof message === 'string' ? Buffer.from(message) : message;
        // A sync message of what the server lacks or of an update; awareness and a state vector are not relayed.
        if (bytes[0] !== 0 || (bytes[1] !== 1 && bytes[1] !== 2)) return;
        let at = 2;
        let length = 0;
        for (let shift = 1; ; shift *= 128) { const b = bytes[at++]; length += (b & 0x7f) * shift; if (b < 0x80) break; }
        const update = new Uint8Array(bytes.subarray(at, at + length));
        Y.applyUpdate(doc, update);
        if (holding) held.push([ws, update]);
        else deliver(ws, update);
      });
      ws.send(syncOf(1, Y.encodeStateAsUpdate(doc)));
      ws.send(syncOf(0, Y.encodeStateVector(doc)));
    },
    hold() { holding = true; },
    release() { holding = false; for (const [ws, update] of held.splice(0)) deliver(ws, update); },
  };
}

/** Frames held back, as on a busy machine: what the page asks to do at the next frame waits until released. */
const holdFrames = (page) => page.evaluate(() => {
  const held = [];
  const own = window.requestAnimationFrame;
  window.requestAnimationFrame = (callback) => held.push(callback);
  window.releaseFrames = () => { window.requestAnimationFrame = own; for (const callback of held.splice(0)) callback(performance.now()); };
});
const releaseFrames = (page) => page.evaluate(() => window.releaseFrames());

/** Pastes clipboard data on the focused board, as the browser hands a paste to the page. */
const pasteData = (page, data) => page.evaluate((items) => {
  const transfer = new DataTransfer();
  for (const [type, value] of Object.entries(items)) transfer.setData(type, value);
  window.dispatchEvent(new ClipboardEvent('paste', { clipboardData: transfer, bubbles: true, cancelable: true }));
}, data);

test('chromium: a table put from Insert, its cells written across with Enter and Tab at once, Tab in the last cell adding a row (UC-CNV-01 check 18)', async (t) => {
  const { page, context, failures, canvas } = await open(await sharedChromium(t), [ELEMENTS[1]]);
  t.after(() => context.close());
  await page.locator('[data-board-insert]').click();
  await page.getByRole('menuitem', { name: 'Table' }).click();
  // Insert's table waits for the board: a press puts it three by three there (§2.5 place).
  await clickAt(page, 400, 150);
  const table = canvas.locator('g.object.table');
  await table.waitFor({ timeout: 5_000 });
  assert.equal(await table.getAttribute('data-rows'), '3');
  assert.equal(await table.getAttribute('data-cols'), '3');
  const id = await table.getAttribute('data-id');
  // Enter chooses the first cell; typing edits it; Tab writes it and opens the next, every key at once.
  await canvas.focus();
  await page.keyboard.press('Enter');
  await page.locator('[data-board-cells="0:0-0:0"]').waitFor({ timeout: 5_000 });
  const saving = saveWhere(page, (elements) => tableIn(elements, id)?.rows === 4 && tableIn(elements, id)?.cells?.[3]?.[0] === 'Last');
  await holdFrames(page);
  await page.keyboard.type('Was', { delay: 0 });
  await page.keyboard.press('Tab');
  await page.keyboard.type('Wer', { delay: 0 });
  await page.keyboard.press('Tab');
  await page.keyboard.type('Bis', { delay: 0 });
  await releaseFrames(page);
  // Down to the last cell by Tab from the field, then Tab past it adds a row.
  for (let i = 0; i < 7; i++) await page.keyboard.press('Tab');
  await page.keyboard.type('Last', { delay: 0 });
  await page.keyboard.press('Escape');
  const saved = tableIn((await saving).postDataJSON().elements, id);
  assert.deepEqual(saved.cells[0], ['Was', 'Wer', 'Bis'], 'a key typed across the cells was lost');
  assert.equal(saved.rows, 4);
  assert.equal(saved.cells.length, 4);
  assert.ok(saved.cells.every((row) => row.length === 3));
  assert.ok(saved.height >= 4 * 34, 'the saved height is not the rows\' height');
  // Drawn: the head row bold, the words in their cells.
  assert.equal(await table.locator('tspan.bold', { hasText: 'Wer' }).count(), 1, 'the head row is not drawn bold');
  assert.equal(await table.getAttribute('data-rows'), '4');
  assert.deepEqual(failures, []);
});

test('chromium: a table drawn by dragging a rectangle with Insert\'s table takes the rows and columns it holds (§2.5 place, §7.1)', async (t) => {
  const { page, context, failures, canvas } = await open(await sharedChromium(t), [ELEMENTS[1]]);
  t.after(() => context.close());
  await page.locator('[data-board-insert]').click();
  await page.getByRole('menuitem', { name: 'Table' }).click();
  const saving = saveWhere(page, (elements) => elements.some((e) => e.kind === 'TABLE'));
  // 640 wide and five rows of the least height (34.2 at size 14) high: four columns, five rows.
  const drawn = await dragTo(page, await screenOf(page, 100, 150), 740, 321, { before: () => canvas.locator('[data-board-framing]').count() });
  assert.equal(drawn, 1, 'the rectangle is not drawn while it is dragged');
  const saved = (await saving).postDataJSON().elements.find((e) => e.kind === 'TABLE');
  assert.ok(Math.abs(saved.x - 100) <= 1 && Math.abs(saved.y - 150) <= 1, `put at ${saved.x}, ${saved.y}, not at the rectangle's corner`);
  assert.deepEqual([saved.rows, saved.cols], [5, 4]);
  assert.deepEqual(saved.col_widths, [160, 160, 160, 160]);
  assert.equal(saved.cells.length, 5);
  const table = canvas.locator('g.object.table');
  assert.equal(await table.getAttribute('data-cols'), '4');
  // The tool springs back: the next press chooses, it puts no second table.
  await clickAt(page, 600, 700);
  assert.equal(await canvas.locator('g.object.table').count(), 1);
  assert.deepEqual(failures, []);
});

test('chromium: rows and columns added at the end and in the middle, removed, the head row switched and the text size set from the bar and the menus (UC-CNV-01 checks 18, 19)', async (t) => {
  const { page, context, failures, canvas } = await open(await sharedChromium(t));
  t.after(() => context.close());
  const table = canvas.locator('g.object.table[data-id="t1"]');
  const first = await cellPoint(page, 't1', 1, 1);
  await page.mouse.click(first.x, first.y);
  // The bar's Row and Column add at the end while no cell is chosen.
  let saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.rows === 4);
  await page.getByRole('button', { name: 'Row', exact: true }).click();
  assert.equal(tableIn((await saving).postDataJSON().elements, 't1').cells[3].join(''), '');
  saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.cols === 4);
  await page.getByRole('button', { name: 'Column', exact: true }).click();
  const wider = tableIn((await saving).postDataJSON().elements, 't1');
  assert.deepEqual(wider.col_widths.length, 4);
  assert.equal(wider.width, wider.col_widths.reduce((a, b) => a + b, 0));
  // A cell chosen, the row's menu by its grip puts a row above it, in the middle.
  const cell = await cellPoint(page, 't1', 1, 0);
  await page.mouse.click(cell.x, cell.y);
  await page.locator('[data-board-cells="1:0-1:0"]').waitFor({ timeout: 5_000 });
  saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.rows === 5);
  await page.locator('[data-board-row-grip="1"]').dispatchEvent('pointerdown', { button: 0, clientX: 0, clientY: 0 });
  await page.getByRole('menuitem', { name: 'Insert row above' }).click();
  const middle = tableIn((await saving).postDataJSON().elements, 't1');
  assert.deepEqual(middle.cells.map((row) => row[0]), ['Was', '', 'Review', '', ''], 'the row was not put in the middle');
  // The column's menu takes a column out: its grip stands at the chosen cell's column.
  const second = await cellPoint(page, 't1', 0, 1);
  await page.mouse.click(second.x, second.y);
  await page.locator('[data-board-cells="0:1-0:1"]').waitFor({ timeout: 5_000 });
  saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.cols === 3);
  await page.locator('[data-board-col-grip="1"]').dispatchEvent('pointerdown', { button: 0, clientX: 0, clientY: 0 });
  await page.getByRole('menuitem', { name: 'Remove column' }).click();
  assert.deepEqual(tableIn((await saving).postDataJSON().elements, 't1').cells[0], ['Was', 'Bis', '']);
  // The head row off from the bar, and the text size.
  saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.head === false);
  await page.getByRole('button', { name: 'Head row' }).click();
  await saving;
  assert.equal(await table.locator('.table-head').count(), 0, 'the head row is still drawn');
  // The table's text size from the bar's size control: stored as a whole number, every cell drawn at it,
  // the rows as tall as the larger words (UC-CNV-01 check 19).
  const drawnSize = () => table.locator('text').first().evaluate((words) => getComputedStyle(words).fontSize);
  assert.equal(await drawnSize(), '14px');
  saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.text_size === 18);
  await page.getByRole('button', { name: 'Size: M' }).click();
  await page.locator('[data-board-sizes] [data-size="18"]').click();
  const larger = tableIn((await saving).postDataJSON().elements, 't1');
  assert.equal(await drawnSize(), '18px', 'the cells are not drawn at the table\'s size');
  assert.ok(larger.height >= larger.rows * (16 + 1.3 * 18) - 1, `the rows did not grow with the size: ${larger.height} for ${larger.rows} rows`);
  // A cell's words bold by the field's key, stored as Markdown (UC-CNV-01 check 19).
  const cellAt = await cellPoint(page, 't1', 4, 1);
  await page.mouse.click(cellAt.x, cellAt.y);
  await page.locator('[data-board-cells="4:1-4:1"]').waitFor({ timeout: 5_000 });
  saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.cells?.[4]?.[1] === '**Fett**');
  await page.keyboard.press('Enter');
  await page.locator('[data-board-field]').waitFor({ timeout: 5_000 });
  await page.keyboard.press('ControlOrMeta+b');
  await page.keyboard.type('Fett', { delay: 0 });
  await page.keyboard.press('Escape');
  await saving;
  assert.equal(await table.locator('tspan.bold', { hasText: 'Fett' }).count(), 1, 'the bold word is not drawn bold');
  assert.deepEqual(failures, []);
});

test('chromium: with the space bar held a drag that starts on a chosen table\'s column line moves the board, never the column (§2.5 hand)', async (t) => {
  const { page, context, failures, saved, canvas } = await open(await sharedChromium(t));
  t.after(() => context.close());
  const inside = await cellPoint(page, 't1', 1, 1);
  await page.mouse.click(inside.x, inside.y);
  const line = await page.locator('[data-board-col-width="0"]').boundingBox();
  const view = await canvas.getAttribute('viewBox');
  await canvas.focus();
  await page.keyboard.down(' ');
  await page.mouse.move(line.x + line.width / 2, line.y + 20);
  await page.mouse.down();
  for (let step = 1; step <= 8; step += 1) await page.mouse.move(line.x + line.width / 2 + step * 20, line.y + 20 + step * 5);
  await page.mouse.up();
  await page.keyboard.up(' ');
  assert.notEqual(await canvas.getAttribute('viewBox'), view, 'the board did not move');
  assert.equal(saved.filter((body) => (body.elements ?? []).some((e) => e.id === 't1' && e.col_widths?.[0] !== 160)).length, 0, 'the column was dragged');
  assert.deepEqual(failures, []);
});

test('chromium: on a chosen cell the held space bar\'s drag moves the board and types nothing; a space tapped there does nothing (§2.5 hand, §11.4)', async (t) => {
  const { page, context, failures, saved, canvas } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await chooseCell(page, 2, 1);
  const view = await canvas.getAttribute('viewBox');
  const at = await cellPoint(page, 't1', 2, 1);
  await page.keyboard.down(' ');
  await page.mouse.move(at.x, at.y);
  await page.mouse.down();
  for (let step = 1; step <= 8; step += 1) await page.mouse.move(at.x + step * 20, at.y + step * 5);
  await page.mouse.up();
  await page.keyboard.up(' ');
  assert.notEqual(await canvas.getAttribute('viewBox'), view, 'the board did not move');
  // A tap on its own opens no field and writes nothing.
  await page.keyboard.press(' ');
  assert.equal(await page.locator('[data-board-field]').count(), 0, 'the space opened the cell\'s field');
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  assert.equal(saved.filter((body) => (body.elements ?? []).some((e) => e.id === 't1' && e.cells?.[2]?.[1] !== '')).length, 0, 'a space was written into the cell');
  assert.deepEqual(failures, []);
});

test('chromium: values from a spreadsheet land as a table, a note per row or a note per cell; Escape pastes nothing (§7.5)', async (t) => {
  const { page, context, failures, canvas } = await open(await sharedChromium(t), [ELEMENTS[1]]);
  t.after(() => context.close());
  const tsv = 'Was\tWer\tBis\r\nReview\tJana\t2. Dez.\r\n"Mit\tTab"\t\tSven\r\n';
  const html = '<table><tr><th colspan="2">Kopf</th><th>C</th></tr><tr><td>a</td><td>b</td><td>c</td></tr></table>';
  await canvas.focus();
  // Escape: the menu closes and nothing is pasted.
  await pasteData(page, { 'text/plain': tsv });
  await page.getByRole('menuitem', { name: 'As a table' }).waitFor({ timeout: 5_000 });
  assert.ok(await page.getByText('3 rows × 3 columns').isVisible(), 'the menu does not say what was pasted');
  await page.keyboard.press('Escape');
  assert.equal(await canvas.locator('g.object.table').count(), 0);
  // As a table: the head row on, a quoted tab kept in its cell.
  await canvas.focus();
  let saving = saveWhere(page, (elements) => elements.some((e) => e.kind === 'TABLE'));
  await pasteData(page, { 'text/plain': tsv });
  await page.getByRole('menuitem', { name: 'As a table' }).click();
  const made = (await saving).postDataJSON().elements.find((e) => e.kind === 'TABLE');
  assert.deepEqual([made.rows, made.cols, made.head ?? true], [3, 3, true]);
  assert.equal(made.cells[2][0], 'Mit\tTab');
  assert.equal(made.cells[1][2], '2\\. Dez.', 'a value that would read as a numbered item is written escaped, so it is drawn as it was');
  // An HTML table: a spanning cell repeats its words; one note per cell, as the grid.
  await canvas.focus();
  saving = saveWhere(page, (elements) => elements.filter((e) => e.kind === 'STICKY').length >= 7);
  await pasteData(page, { 'text/plain': 'Kopf\tKopf\tC', 'text/html': html });
  await page.getByRole('menuitem', { name: 'One note per cell' }).click();
  const notes = (await saving).postDataJSON().elements.filter((e) => e.kind === 'STICKY' && e.id !== 'n1');
  assert.deepEqual(notes.map((e) => e.text).sort(), ['C', 'Kopf', 'Kopf', 'a', 'b', 'c']);
  // One note per row: its filled cells as lines.
  await canvas.focus();
  saving = saveWhere(page, (elements) => elements.some((e) => e.kind === 'STICKY' && e.text === 'Review\nJana\n2\\. Dez.'));
  await pasteData(page, { 'text/plain': tsv });
  await page.getByRole('menuitem', { name: 'One note per row' }).click();
  await saving;
  assert.deepEqual(failures, []);
});

test('chromium: a range of cells copied out as values, pasted into a chosen cell from there, cleared by Delete (§7.3, §7.5)', async (t) => {
  const { page, context, failures } = await open(await sharedChromium(t));
  t.after(() => context.close());
  const first = await cellPoint(page, 't1', 0, 0);
  await page.mouse.click(first.x, first.y);
  await page.mouse.click(first.x, first.y);
  await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Shift+ArrowDown');
  await page.locator('[data-board-cells="0:0-1:1"]').waitFor({ timeout: 5_000 });
  const copied = await page.evaluate(() => {
    const transfer = new DataTransfer();
    window.dispatchEvent(new ClipboardEvent('copy', { clipboardData: transfer, bubbles: true, cancelable: true }));
    return { plain: transfer.getData('text/plain'), html: transfer.getData('text/html') };
  });
  assert.equal(copied.plain, 'Was\tWer\nReview\tJana');
  assert.match(copied.html, /<table><tr><td>Was<\/td><td>Wer<\/td><\/tr>/u);
  // Pasted into the last row's second cell, the values fill from there and the table grows a row.
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('ArrowDown');
  let saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.rows === 4);
  await pasteData(page, { 'text/plain': copied.plain });
  const grown = tableIn((await saving).postDataJSON().elements, 't1');
  assert.deepEqual(grown.cells.slice(2), [['', 'Was', 'Wer'], ['', 'Review', 'Jana']]);
  // Delete empties the chosen cell.
  saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.cells?.[2]?.[1] === '');
  await page.keyboard.press('Delete');
  await saving;
  assert.deepEqual(failures, []);
});

test('chromium: a cell holding a web address, copied and pasted into another cell, fills that cell and puts no web link (§7.5, §8.2)', async (t) => {
  const address = 'https://example.org/plan';
  const table = { ...TABLE, cells: [TABLE.cells[0], ['Review', 'Jana', address], ['', '', '']] };
  const { page, context, failures } = await open(await sharedChromium(t), [table, ELEMENTS[1]]);
  t.after(() => context.close());
  const from = await cellPoint(page, 't1', 1, 2);
  await page.mouse.click(from.x, from.y);
  await page.mouse.click(from.x, from.y);
  await page.locator('[data-board-cells="1:2-1:2"]').waitFor({ timeout: 5_000 });
  const copied = await page.evaluate(() => {
    const transfer = new DataTransfer();
    window.dispatchEvent(new ClipboardEvent('copy', { clipboardData: transfer, bubbles: true, cancelable: true }));
    return { plain: transfer.getData('text/plain'), html: transfer.getData('text/html') };
  });
  // One cell's values hold no tab: only the HTML says they are a table's.
  assert.equal(copied.plain, address);
  await page.keyboard.press('ArrowDown');
  await page.locator('[data-board-cells="2:2-2:2"]').waitFor({ timeout: 5_000 });
  const saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.cells?.[2]?.[2] === address);
  await pasteData(page, { 'text/plain': copied.plain, 'text/html': copied.html });
  const elements = (await saving).postDataJSON().elements;
  assert.deepEqual(elements.filter((e) => e.kind === 'LINK'), [], 'the paste put a web link');
  assert.equal(await page.getByRole('link', { name: /Open example\.org/u }).count(), 0, 'a web link is drawn');
  assert.deepEqual(failures, []);
});

test('chromium: the list view reads a table as a table, its head row as column headers, each table named so two are told apart (I-24, §7.6)', async (t) => {
  const plain = { id: 't2', kind: 'TABLE', x: 0, y: 700, width: 160, height: 70, rows: 2, cols: 1, head: false, cells: [[`Frag [@Mara Lind](hubtask:person/${OTHER.id})`], ['zwei']] };
  const { page, context, failures } = await open(await sharedChromium(t), [...ELEMENTS, plain]);
  t.after(() => context.close());
  await page.locator('[data-board-menu]').first().click();
  await page.getByRole('menuitem', { name: 'Show as a list' }).click();
  const table = page.getByRole('table', { name: 'Table: Was, Wer, Bis · 3 rows × 3 columns' });
  await table.waitFor({ timeout: 5_000 });
  assert.deepEqual(await table.getByRole('columnheader').allTextContents(), ['Was', 'Wer', 'Bis']);
  assert.deepEqual(await table.getByRole('row').nth(1).getByRole('cell').allTextContents(), ['Review', 'Jana', '2. Dez.']);
  // A table without a head row is named by its size; a mention in a cell reads as its name, never its address.
  const other = page.getByRole('table', { name: 'Table: 2 rows × 1 column' });
  const mention = await other.getByRole('cell').first().textContent();
  assert.ok(mention.includes('Mara Lind') && !mention.includes('hubtask:'), mention);
  assert.deepEqual(failures, []);
});

test('chromium: the limits are said on the screen before anything is written: 100 rows, 20 columns, 2,000 characters in a cell, a paste past them (§7.4, §7.5, W-8)', async (t) => {
  const grid = (rows, cols, word = '') => Array.from({ length: rows }, () => Array.from({ length: cols }, () => word));
  const full = { id: 'full', kind: 'TABLE', x: 0, y: 0, width: 20 * 60, height: 100 * 35, rows: 100, cols: 20, col_widths: Array(20).fill(60), cells: grid(100, 20, 'v') };
  const { page, context, failures, saved, canvas } = await open(await sharedChromium(t), [full, { ...TABLE, x: 1400 }]);
  t.after(() => context.close());
  const table = canvas.locator('g.object.table[data-id="full"]');
  await clickAt(page, 30, 17);
  await page.locator('[data-board-bar]').waitFor({ timeout: 5_000 });
  // The bar's Row and Column stand disabled with their reason, which a pointer on them shows; a press adds nothing.
  for (const [name, reason] of [['Row', 'A table holds at most 100 rows.'], ['Column', 'A table holds at most 20 columns.']]) {
    const button = page.getByRole('button', { name, exact: true });
    assert.equal(await button.getAttribute('aria-disabled'), 'true', `the bar's ${name} is offered at the limit`);
    await button.hover();
    await page.getByRole('tooltip').filter({ hasText: reason }).waitFor({ timeout: 5_000 });
    await button.click({ force: true });
  }
  assert.deepEqual([await table.getAttribute('data-rows'), await table.getAttribute('data-cols')], ['100', '20']);
  // The menu says why it offers no more: the row's insert disabled with its reason.
  await canvas.focus();
  await page.keyboard.press('Enter');
  await page.locator('[data-board-cells="0:0-0:0"]').waitFor({ timeout: 5_000 });
  await page.locator('[data-board-row-grip="0"]').dispatchEvent('pointerdown', { button: 0, clientX: 0, clientY: 0 });
  const above = page.getByRole('menuitem', { name: /Insert row above/u });
  assert.equal(await above.getAttribute('aria-disabled'), 'true', 'the row menu offers a row past the limit');
  await page.keyboard.press('Escape');
  // A paste into the chosen cells - the row its menu chose - that would grow the table past its limits pastes nothing and says so.
  await canvas.focus();
  await page.locator('[data-board-cells="0:0-0:19"]').waitFor({ timeout: 5_000 });
  await pasteData(page, { 'text/plain': Array.from({ length: 101 }, (_, i) => `p${i}\tq`).join('\n') });
  await page.getByText('The values do not fit', { exact: false }).first().waitFor({ timeout: 5_000 });
  assert.equal(await table.getAttribute('data-rows'), '100');
  // A grid of 140 rows on the empty board: the menu says why it offers no table, and the notes still.
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  await canvas.focus();
  await pasteData(page, { 'text/plain': Array.from({ length: 140 }, (_, i) => `r${i}\tx`).join('\n') });
  await page.getByText('This holds 140 rows; a table takes 100.').first().waitFor({ timeout: 5_000 });
  assert.equal(await page.getByText('This holds 140 rows; a table takes 100.').count(), 1, 'the reason is said twice');
  assert.equal(await page.getByRole('menuitem', { name: /^As a table/u }).getAttribute('aria-disabled'), 'true', 'a table past the limit is offered');
  assert.equal(await page.getByRole('menuitem', { name: /^One note per row/u }).count(), 1);
  await page.keyboard.press('Escape');
  // Past the reading bound: its size as the locale groups it, and nothing offered.
  await canvas.focus();
  await pasteData(page, { 'text/plain': Array.from({ length: 1200 }, (_, i) => `c${i}`).join('\t') });
  await page.getByText('This holds more than 1,000 columns; a table takes 20.').first().waitFor({ timeout: 5_000 });
  assert.equal(await page.getByText('Pasted: 1 row × more than 1,000 columns', { exact: true }).count(), 1, 'the heading does not say the paste is past the bound');
  assert.equal(await page.getByRole('menuitem', { name: /^One note per/u }).count(), 0, 'notes of a grid read only to its bound are offered');
  await page.keyboard.press('Escape');
  // 2,001 characters in a cell's field: refused before they are written, the field says the limit.
  const small = await cellPoint(page, 't1', 2, 0);
  await page.mouse.click(small.x, small.y);
  await page.mouse.click(small.x, small.y);
  await page.locator('[data-board-cells="2:0-2:0"]').waitFor({ timeout: 5_000 });
  await page.keyboard.press('Enter');
  const field = page.locator('[data-board-field]');
  await field.waitFor({ timeout: 5_000 });
  await page.keyboard.insertText('w'.repeat(2001));
  await page.getByText('2,000 characters', { exact: false }).first().waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  // The ends' "+" stand disabled too, each saying its reason as its bubble (§7.4).
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  await canvas.focus();
  await page.keyboard.press('Tab');
  await page.keyboard.press('Shift+2');
  await page.locator('[data-board-col-plus]').waitFor({ timeout: 5_000 });
  // The paste's notes are put away, so none stands over a "+".
  for (const close of await page.getByRole('button', { name: 'Dismiss' }).all()) await close.click();
  for (const [end, reason] of [['col', 'A table holds at most 20 columns.'], ['row', 'A table holds at most 100 rows.']]) {
    const plus = page.locator(`[data-board-${end}-plus]`);
    assert.equal(await plus.getAttribute('aria-disabled'), 'true', `the ${end} end's "+" is offered at the limit`);
    const box = await plus.boundingBox();
    // On its disc, which stands at the start of its box, before its word.
    await page.mouse.move(box.x + box.height / 2, box.y + box.height / 2);
    await page.getByRole('tooltip').filter({ hasText: reason }).waitFor({ timeout: 5_000 });
    await page.mouse.down();
    await page.mouse.up();
  }
  assert.deepEqual([await table.getAttribute('data-rows'), await table.getAttribute('data-cols')], ['100', '20']);
  assert.ok(saved.every((body) => (body.elements ?? []).every((e) => (e.cells ?? []).flat().every((c) => [...c].length <= 2000))), 'a cell past 2,000 characters was saved');
  assert.equal(saved.filter((body) => (body.elements ?? []).find((e) => e.id === 'full')?.rows !== 100).length, 0, 'a row past the limit was saved');
  assert.deepEqual(failures, []);
});

test('chromium: a board with a table opened and left alone writes nothing for 15 seconds (§3.5)', async (t) => {
  const { page, context, failures, saved } = await open(await sharedChromium(t), ELEMENTS, true, true, true);
  t.after(() => context.close());
  const patches = [];
  page.on('request', (request) => { if (request.method() === 'PATCH') patches.push(request.url()); });
  await page.clock.runFor(15_000);
  await page.reload();
  await page.getByRole('application').locator('g.object.table').waitFor({ timeout: 20_000 });
  await page.clock.runFor(15_000);
  assert.deepEqual([saved.length, patches.length], [0, 0], 'opening a board with a table wrote it');
  assert.deepEqual(failures, []);
});

test('chromium: a locked table refuses every change; a reader chooses cells and changes nothing (W-10, §11.6)', async (t) => {
  const browser = await sharedChromium(t);
  const locked = await open(browser, [{ ...TABLE, locked: true }]);
  t.after(() => locked.context.close());
  const cell = await cellPoint(locked.page, 't1', 1, 0);
  await locked.page.mouse.click(cell.x, cell.y);
  await locked.page.mouse.click(cell.x, cell.y);
  await locked.page.keyboard.press('x');
  await locked.page.getByText('unlock it first', { exact: false }).first().waitFor({ timeout: 5_000 });
  assert.equal(await locked.page.getByRole('textbox', { name: 'Words' }).count(), 0, 'a locked cell opened its field');
  assert.equal(locked.saved.length, 0);
  const reader = await open(browser, [TABLE], false);
  t.after(() => reader.context.close());
  const at = await cellPoint(reader.page, 't1', 1, 1);
  await reader.page.mouse.click(at.x, at.y);
  await reader.page.mouse.dblclick(at.x, at.y);
  await reader.page.keyboard.press('Enter');
  await reader.page.keyboard.press('Delete');
  assert.equal(await reader.page.getByRole('textbox', { name: 'Words' }).count(), 0, 'a reader opened a cell');
  assert.equal(await reader.page.locator('[data-board-table-edges]').count(), 0, 'a reader sees the table\'s edges');
  assert.equal(reader.saved.length, 0);
  assert.deepEqual([...locked.failures, ...reader.failures], []);
});

test('chromium: two people at once, one putting a row in above while the other types below it: both keep the words with their row (§3.2)', async (t) => {
  const live = relay(ELEMENTS);
  const browser = await sharedChromium(t);
  const anna = await open(browser, ELEMENTS, true, true, false, live);
  t.after(() => anna.context.close());
  const bert = await open(browser, ELEMENTS, true, true, false, live);
  t.after(() => bert.context.close());
  // Neither hears the other while both change the table.
  live.hold();
  const above = await cellPoint(anna.page, 't1', 1, 0);
  await anna.page.mouse.click(above.x, above.y);
  await anna.page.mouse.click(above.x, above.y);
  await anna.page.locator('[data-board-cells="1:0-1:0"]').waitFor({ timeout: 5_000 });
  await anna.page.locator('[data-board-row-grip="1"]').dispatchEvent('pointerdown', { button: 0, clientX: 0, clientY: 0 });
  await anna.page.getByRole('menuitem', { name: 'Insert row above' }).click();
  await anna.page.locator('g.object.table[data-id="t1"][data-rows="4"]').waitFor({ timeout: 5_000 });
  const below = await cellPoint(bert.page, 't1', 2, 1);
  await bert.page.mouse.click(below.x, below.y);
  await bert.page.mouse.click(below.x, below.y);
  await bert.page.locator('[data-board-cells="2:1-2:1"]').waitFor({ timeout: 5_000 });
  await bert.page.keyboard.press('Enter');
  await bert.page.locator('[data-board-field]').waitFor({ timeout: 5_000 });
  await bert.page.keyboard.type('Bert', { delay: 0 });
  await bert.page.keyboard.press('Escape');
  await bert.page.locator('g.object.table[data-id="t1"]').getByText('Bert', { exact: true }).waitFor({ timeout: 5_000 });
  // They meet: each saves the same table, Bert's words in the row they were typed in, below the row put in.
  const merged = [['Was', 'Wer', 'Bis'], ['', '', ''], ['Review', 'Jana', '2. Dez.'], ['', 'Bert', '']];
  const sameTable = (elements) => JSON.stringify(tableIn(elements, 't1')?.cells) === JSON.stringify(merged);
  const saves = [saveWhere(anna.page, sameTable), saveWhere(bert.page, sameTable)];
  live.release();
  await Promise.all(saves);
  for (const { page } of [anna, bert]) {
    const table = page.locator('g.object.table[data-id="t1"]');
    assert.equal(await table.getAttribute('data-rows'), '4');
    // Bert's words are drawn in the fourth row, beside no other words of the second.
    const words = await table.getByText('Bert', { exact: true }).boundingBox();
    const fourth = await cellPoint(page, 't1', 3, 1);
    assert.ok(Math.abs(words.y + words.height / 2 - fourth.y) < 20, `Bert's words are drawn at ${words.y}, the fourth row's middle is ${fourth.y}`);
  }
  assert.deepEqual(anna.failures, []);
  assert.deepEqual(bert.failures, []);
});

/** Two pages on one board, meeting on one live document. */
async function twoPages(t, elements = ELEMENTS) {
  const live = relay(elements);
  const browser = await sharedChromium(t);
  const anna = await open(browser, elements, true, true, false, live);
  t.after(() => anna.context.close());
  const bert = await open(browser, elements, true, true, false, live);
  t.after(() => bert.context.close());
  return { live, anna, bert };
}

/** Chooses a cell: the first press chooses the table, the second the cell. */
async function chooseCell(page, row, col, id = 't1') {
  const at = await cellPoint(page, id, row, col);
  await page.mouse.click(at.x, at.y);
  await page.mouse.click(at.x, at.y);
  await page.locator(`[data-board-cells="${row}:${col}-${row}:${col}"]`).waitFor({ timeout: 5_000 });
}

/** Opens a row's or a column's menu by its grip, at the chosen cell's row or column. */
const openLineMenu = (page, axis, index) => page.locator(`[data-board-${axis}-grip="${index}"]`).dispatchEvent('pointerdown', { button: 0, clientX: 0, clientY: 0 });

const rowsOf = (page) => page.locator('g.object.table[data-id="t1"]').getAttribute('data-rows');

test('chromium: words typed and not yet written while another person puts a row in above go into the cell they were typed in, its field moving with it (§3.2)', async (t) => {
  const { anna, bert } = await twoPages(t);
  await chooseCell(anna.page, 2, 1);
  await anna.page.keyboard.press('Enter');
  const field = anna.page.locator('[data-board-field]');
  await field.waitFor({ timeout: 5_000 });
  await anna.page.keyboard.type('Bert', { delay: 0 });
  await chooseCell(bert.page, 1, 0);
  await openLineMenu(bert.page, 'row', 1);
  await bert.page.getByRole('menuitem', { name: 'Insert row above' }).click();
  await anna.page.locator('g.object.table[data-id="t1"][data-rows="4"]').waitFor({ timeout: 5_000 });
  // The field stands over the cell it was opened in, now the fourth row.
  const box = await field.boundingBox();
  const fourth = await cellPoint(anna.page, 't1', 3, 1);
  await anna.page.waitForFunction(([y]) => { const r = document.querySelector('[data-board-field]')?.getBoundingClientRect(); return r && Math.abs(r.y + r.height / 2 - y) < 20; }, [fourth.y], { timeout: 5_000 })
    .catch(() => assert.fail(`the field stands at ${box.y}, the fourth row's middle is ${fourth.y}`));
  const merged = [['Was', 'Wer', 'Bis'], ['', '', ''], ['Review', 'Jana', '2. Dez.'], ['', 'Bert', '']];
  const saving = saveWhere(anna.page, (elements) => JSON.stringify(tableIn(elements, 't1')?.cells) === JSON.stringify(merged));
  await anna.page.keyboard.press('Escape');
  await saving;
  assert.deepEqual(anna.failures, []);
  assert.deepEqual(bert.failures, []);
});

test('chromium: a row another person takes out while its cell is typed in closes the field, the words going with the row and said; no other row takes them (§3.2)', async (t) => {
  const { anna, bert } = await twoPages(t);
  await chooseCell(anna.page, 2, 1);
  await anna.page.keyboard.press('Enter');
  await anna.page.locator('[data-board-field]').waitFor({ timeout: 5_000 });
  await anna.page.keyboard.type('Bert', { delay: 0 });
  await chooseCell(bert.page, 2, 0);
  await openLineMenu(bert.page, 'row', 2);
  const removed = [['Was', 'Wer', 'Bis'], ['Review', 'Jana', '2. Dez.']];
  const saving = saveWhere(bert.page, (elements) => JSON.stringify(tableIn(elements, 't1')?.cells) === JSON.stringify(removed));
  await bert.page.getByRole('menuitem', { name: 'Remove row' }).click();
  await saving;
  await anna.page.getByText('removed by another person', { exact: false }).first().waitFor({ timeout: 5_000 });
  assert.equal(await anna.page.locator('[data-board-field]').count(), 0, 'the field stayed open over a row that is gone');
  // A key typed now writes nothing anywhere.
  await anna.page.keyboard.press('Escape');
  await anna.page.keyboard.press('Escape');
  assert.equal(await rowsOf(anna.page), '2');
  assert.equal(await anna.page.locator('g.object.table[data-id="t1"]').getByText('Bert').count(), 0, 'the words landed in another row');
  assert.ok(anna.saved.every((body) => !JSON.stringify(tableIn(body.elements ?? [], 't1')?.cells ?? []).includes('Bert')), 'the words were saved into another row');
  assert.deepEqual(anna.failures, []);
  assert.deepEqual(bert.failures, []);
});

test('chromium: a row\'s menu open while another person puts a row in above acts on the row it was opened for (§3.2, §7.4)', async (t) => {
  const { anna, bert } = await twoPages(t);
  await chooseCell(anna.page, 2, 0);
  await openLineMenu(anna.page, 'row', 2);
  await anna.page.getByRole('menuitem', { name: 'Remove row' }).waitFor({ timeout: 5_000 });
  await chooseCell(bert.page, 1, 0);
  await openLineMenu(bert.page, 'row', 1);
  await bert.page.getByRole('menuitem', { name: 'Insert row above' }).click();
  await anna.page.locator('g.object.table[data-id="t1"][data-rows="4"]').waitFor({ timeout: 5_000 });
  const kept = [['Was', 'Wer', 'Bis'], ['', '', ''], ['Review', 'Jana', '2. Dez.']];
  const saving = saveWhere(anna.page, (elements) => JSON.stringify(tableIn(elements, 't1')?.cells) === JSON.stringify(kept));
  await anna.page.getByRole('menuitem', { name: 'Remove row' }).click();
  await saving;
  assert.deepEqual(anna.failures, []);
  assert.deepEqual(bert.failures, []);
});

test('chromium: a range chosen while another person puts a column in before it is cleared by Delete where its words are, the new column untouched (§3.2, §7.3)', async (t) => {
  const { anna, bert } = await twoPages(t);
  await chooseCell(anna.page, 1, 0);
  await anna.page.keyboard.press('Shift+ArrowRight');
  await anna.page.locator('[data-board-cells="1:0-1:1"]').waitFor({ timeout: 5_000 });
  await chooseCell(bert.page, 0, 0);
  await openLineMenu(bert.page, 'col', 0);
  await bert.page.getByRole('menuitem', { name: 'Insert column left' }).click();
  // The range moves with its cells.
  await anna.page.locator('[data-board-cells="1:1-1:2"]').waitFor({ timeout: 5_000 });
  const cleared = [['', 'Was', 'Wer', 'Bis'], ['', '', '', '2. Dez.'], ['', '', '', '']];
  const saving = saveWhere(anna.page, (elements) => JSON.stringify(tableIn(elements, 't1')?.cells) === JSON.stringify(cleared));
  await anna.page.keyboard.press('Delete');
  await saving;
  assert.deepEqual(anna.failures, []);
  assert.deepEqual(bert.failures, []);
});

test('chromium: at 99 rows both add a row at once: 100 stand, the one whose row did not stay is told, words typed in it are not dropped unsaid (§3.2, §7.4)', async (t) => {
  const cells = Array.from({ length: 99 }, (_, r) => [`r${r}`, '']);
  const tall = { id: 't1', kind: 'TABLE', x: 0, y: 0, width: 320, height: 99 * 34, rows: 99, cols: 2, col_widths: [160, 160], cells };
  const { live, anna, bert } = await twoPages(t, [tall]);
  // Anna's last cell: Tab past it adds a row and opens its first cell, where she types.
  await chooseCell(anna.page, 0, 1);
  for (let i = 0; i < 98; i++) await anna.page.keyboard.press('ArrowDown');
  await anna.page.locator('[data-board-cells="98:1-98:1"]').waitFor({ timeout: 5_000 });
  await chooseCell(bert.page, 0, 0);
  await bert.page.keyboard.press('Escape');
  const notes = await limitNotes(anna.page);
  live.hold();
  await anna.page.keyboard.press('Enter');
  await anna.page.locator('[data-board-field]').waitFor({ timeout: 5_000 });
  await anna.page.keyboard.press('Tab');
  await anna.page.locator('g.object.table[data-id="t1"][data-rows="100"]').waitFor({ timeout: 5_000 });
  await anna.page.keyboard.type('Anna', { delay: 0 });
  await bert.page.getByRole('button', { name: 'Row', exact: true }).click();
  await bert.page.locator('g.object.table[data-id="t1"][data-rows="100"]').waitFor({ timeout: 5_000 });
  live.release();
  // Each page settles on one order: either Anna's row stands, her words with it, and Bert's empty
  // row is gone and said; or hers stands past the limit, her words kept there and said.
  const lost = bert.page.getByText('The row you added did not stay', { exact: false }).first();
  const past = anna.page.getByText('took this table past 100 rows', { exact: false }).first();
  const which = await Promise.race([lost.waitFor({ timeout: 10_000 }).then(() => 'bert'), past.waitFor({ timeout: 10_000 }).then(() => 'anna')]);
  if (which === 'bert') {
    const saving = saveWhere(anna.page, (elements) => tableIn(elements, 't1')?.rows === 100 && tableIn(elements, 't1')?.cells[99][0] === 'Anna');
    await anna.page.keyboard.press('Escape');
    await saving;
  } else {
    assert.equal(await anna.page.locator('[data-board-field]').count(), 0, 'the field stayed open over a row past the limit');
    assert.equal(await anna.page.getByText('The row you added did not stay', { exact: false }).count(), 0);
    assert.equal((await notes()).length, 1, `the limit was said more than once: ${JSON.stringify(await notes())}`);
  }
  for (const { page } of [anna, bert]) assert.equal(await rowsOf(page), '100');
  assert.ok([...anna.saved, ...bert.saved].every((body) => (tableIn(body.elements ?? [], 't1')?.rows ?? 100) <= 100), 'a row past the limit was saved');
  assert.deepEqual(anna.failures, []);
  assert.deepEqual(bert.failures, []);
});

// Before the live document arrives a writer's board takes no change (specification-client.md §3.3):
// a field opened then could be closed before it, and its words would be lost. The cell chosen on the
// saved scene is held by its place and must stay chosen when the document comes.
test('chromium: before the live document arrives Enter and typing on a chosen cell open no field and write nothing; the cell stays chosen when it arrives, and Enter then writes its words (§3.2, §3.3)', async (t) => {
  const live = relay(ELEMENTS);
  let socket;
  const late = { connect(ws) { socket = ws; } };
  const { page, context, failures, saved } = await open(await sharedChromium(t), ELEMENTS, true, true, false, late, { connected: false });
  t.after(() => context.close());
  await chooseCell(page, 1, 1);
  const field = page.locator('[data-board-field]');
  await page.keyboard.press('Enter');
  await page.keyboard.type('Früh', { delay: 0 });
  assert.equal(await field.count(), 0, 'a field opened before the live document arrived');
  assert.equal(await page.locator('[data-board-cells="1:1-1:1"]').count(), 1, 'the chosen cell is no longer chosen before the live document arrived');
  // The live document arrives, holding the same scene; the title says so.
  live.connect(socket);
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  assert.equal(await page.locator('[data-board-cells="1:1-1:1"]').count(), 1, 'the chosen cell is no longer chosen when the live document arrived');
  const saving = saveWhere(page, (elements) => tableIn(elements, 't1')?.cells[1][1] === 'JanaNeu');
  await page.keyboard.press('Enter');
  await field.waitFor({ timeout: 5_000 });
  await page.keyboard.type('Neu', { delay: 0 });
  await page.keyboard.press('Escape');
  await saving;
  assert.equal(await page.locator('[data-board-cells="1:1-1:1"]').count(), 1, 'the written cell is no longer chosen');
  assert.ok(saved.every((body) => !JSON.stringify(body.elements ?? []).includes('Früh')), 'words typed before the live document arrived were saved');
  assert.deepEqual(failures, []);
});

/** Every note about a table's limit the page shows from now on, as it appears: a later toast replaces an earlier one. */
async function limitNotes(page) {
  await page.evaluate(() => {
    window.limitNotes = [];
    new MutationObserver((records) => {
      for (const record of records) for (const node of record.addedNodes) {
        const text = node.textContent ?? '';
        if (/did not stay|took this table past/u.test(text)) window.limitNotes.push(text);
      }
    }).observe(document.body, { childList: true, subtree: true });
  });
  return () => page.evaluate(() => window.limitNotes);
}

test('chromium: at 99 rows both open a field in a row added at once and type nothing: the one whose row did not stay is told that once, never that it stands past the limit (§3.2, §7.4)', async (t) => {
  const cells = Array.from({ length: 99 }, (_, r) => [`r${r}`, '']);
  const tall = { id: 't1', kind: 'TABLE', x: 0, y: 0, width: 320, height: 99 * 34, rows: 99, cols: 2, col_widths: [160, 160], cells };
  const { live, anna, bert } = await twoPages(t, [tall]);
  for (const { page } of [anna, bert]) {
    await chooseCell(page, 0, 1);
    for (let i = 0; i < 98; i++) await page.keyboard.press('ArrowDown');
    await page.locator('[data-board-cells="98:1-98:1"]').waitFor({ timeout: 5_000 });
  }
  const notes = await Promise.all([anna, bert].map(({ page }) => limitNotes(page)));
  live.hold();
  for (const { page } of [anna, bert]) {
    await page.keyboard.press('Enter');
    await page.locator('[data-board-field]').waitFor({ timeout: 5_000 });
    await page.keyboard.press('Tab');
    await page.locator('g.object.table[data-id="t1"][data-rows="100"]').waitFor({ timeout: 5_000 });
  }
  live.release();
  const lost = (page) => page.getByText('The row you added did not stay', { exact: false }).first();
  const loser = await Promise.race([anna, bert].map((each, i) => lost(each.page).waitFor({ timeout: 10_000 }).then(() => i)));
  const page = [anna, bert][loser].page;
  await page.locator('[data-board-field]').waitFor({ state: 'detached', timeout: 5_000 });
  const said = await notes[loser]();
  assert.deepEqual(said.map((text) => (/did not stay/u.test(text) ? 'lost' : 'past')), ['lost'], `the page said: ${JSON.stringify(said)}`);
  for (const each of [anna, bert]) assert.equal(await rowsOf(each.page), '100');
  assert.deepEqual(anna.failures, []);
  assert.deepEqual(bert.failures, []);
});

test('chromium: a column added at the limit that stood, later taken out by another person who adds one, is not said to have not stayed (§3.2, §7.4)', async (t) => {
  const wide = { id: 't1', kind: 'TABLE', x: 0, y: 0, width: 19 * 60, height: 68, rows: 2, cols: 19, col_widths: Array(19).fill(60), cells: [Array.from({ length: 19 }, (_, c) => `c${c}`), Array(19).fill('')] };
  const { anna, bert } = await twoPages(t, [wide]);
  const colsOf = (page) => page.locator('g.object.table[data-id="t1"]').getAttribute('data-cols');
  const notes = await limitNotes(anna.page);
  await chooseCell(anna.page, 0, 18);
  await anna.page.getByRole('button', { name: 'Column', exact: true }).click();
  await bert.page.locator('g.object.table[data-id="t1"][data-cols="20"]').waitFor({ timeout: 5_000 });
  // Bert takes Anna's column out and adds one of his own.
  await chooseCell(bert.page, 0, 19);
  await openLineMenu(bert.page, 'col', 19);
  await bert.page.getByRole('menuitem', { name: 'Remove column' }).click();
  await anna.page.locator('g.object.table[data-id="t1"][data-cols="19"]').waitFor({ timeout: 5_000 });
  await chooseCell(bert.page, 0, 18);
  await bert.page.getByRole('button', { name: 'Column', exact: true }).click();
  await chooseCell(bert.page, 1, 0);
  await bert.page.keyboard.press('Enter');
  await bert.page.locator('[data-board-field]').waitFor({ timeout: 5_000 });
  await bert.page.keyboard.type('Bert', { delay: 0 });
  await bert.page.keyboard.press('Escape');
  await anna.page.locator('g.object.table[data-id="t1"]').getByText('Bert', { exact: true }).waitFor({ timeout: 5_000 });
  assert.equal(await colsOf(anna.page), '20');
  assert.deepEqual(await notes(), [], 'Anna was told her column did not stay');
  assert.deepEqual(anna.failures, []);
  assert.deepEqual(bert.failures, []);
});

test('chromium: on a phone a row\'s and a column\'s grip open their menus at a tap, and the ends draw no "+" (scene table at 390, §7.4)', async (t) => {
  const { page, context, failures, canvas } = await open(await sharedChromium(t), ELEMENTS, true, true, false, undefined, { width: 390, height: 800, isMobile: true });
  t.after(() => context.close());
  // A tap chooses the table; a second at once would open the cell's field, so the keys go to the cell.
  const at = await cellPoint(page, 't1', 1, 1);
  await page.touchscreen.tap(at.x, at.y);
  await page.locator('[data-board-table-edges]').waitFor({ timeout: 5_000 });
  await page.keyboard.press('Enter');
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('ArrowRight');
  await page.locator('[data-board-cells="1:1-1:1"]').waitFor({ timeout: 5_000 });
  assert.equal(await canvas.locator('[data-board-row-plus], [data-board-col-plus]').count(), 0, 'an end\'s "+" is drawn on a phone');
  for (const [axis, item] of [['row', 'Insert row above'], ['col', 'Insert column left']]) {
    const grip = await page.locator(`[data-board-${axis}-grip="1"]`).boundingBox();
    await page.touchscreen.tap(grip.x + grip.width / 2, grip.y + grip.height / 2);
    await page.getByRole('menuitem', { name: item }).waitFor({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await page.getByRole('menuitem', { name: item }).waitFor({ state: 'detached', timeout: 5_000 });
  }
  assert.deepEqual(failures, []);
});

test('chromium: at 820 a chosen table fitted by Shift+2 keeps its ends\' "+" and their words on the screen (§7.4, §11.4)', async (t) => {
  const { page, context, failures, canvas } = await open(await sharedChromium(t), ELEMENTS, true, true, false, undefined, { width: 820, height: 1000 });
  t.after(() => context.close());
  const at = await cellPoint(page, 't1', 1, 1);
  await page.mouse.click(at.x, at.y);
  await page.locator('[data-board-table-edges]').waitFor({ timeout: 5_000 });
  const view = await canvas.getAttribute('viewBox');
  await page.keyboard.press('Shift+Digit2');
  await page.waitForFunction((was) => document.querySelector('svg[role=application]')?.getAttribute('viewBox') !== was, view, { timeout: 5_000 });
  const stage = await canvas.boundingBox();
  for (const end of ['[data-board-col-plus]', '[data-board-row-plus]']) {
    const box = await page.locator(end).boundingBox();
    assert.ok(box.x + box.width <= stage.x + stage.width && box.y + box.height <= stage.y + stage.height, `${end} stands past the screen: ${JSON.stringify(box)} in ${JSON.stringify(stage)}`);
  }
  assert.deepEqual(failures, []);
});

test('chromium: an HTML table pasted keeps a cell\'s line breaks and paragraphs as lines, and a table nested in a cell as that cell\'s words (§7.5)', async (t) => {
  const { page, context, failures, canvas } = await open(await sharedChromium(t), [ELEMENTS[1]]);
  t.after(() => context.close());
  const html = '<table><tr><td>Line1<br>Line2</td><td><p>P1</p><p>P2</p></td></tr>'
    + '<tr><td>Outer <table><tr><td>in1</td></tr><tr><td>in2</td><td>in3</td></tr></table></td><td>  spaced\n   words </td></tr><tr><td>last</td><td></td></tr></table>';
  await canvas.focus();
  const saving = saveWhere(page, (elements) => elements.some((e) => e.kind === 'TABLE'));
  await pasteData(page, { 'text/html': html, 'text/plain': 'x' });
  await page.getByRole('menuitem', { name: 'As a table' }).click();
  const made = (await saving).postDataJSON().elements.find((e) => e.kind === 'TABLE');
  assert.deepEqual([made.rows, made.cols], [3, 2], 'the nested table\'s rows became rows of the pasted one');
  assert.deepEqual(made.cells[0], ['Line1\nLine2', 'P1\nP2']);
  assert.deepEqual(made.cells[1], ['Outer\nin1\nin2 in3', 'spaced words'], 'a nested table\'s cells run together');
  assert.deepEqual(made.cells[2], ['last', '']);
  assert.deepEqual(failures, []);
});

test('chromium: a chosen cell of 2,000 characters is said by its place and its start, not all its words (§7.3)', async (t) => {
  const full = { ...TABLE, cells: [['Was', 'Wer', 'Bis'], ['w'.repeat(2000), 'Jana', '2. Dez.'], ['', '', '']] };
  const { page, context, failures } = await open(await sharedChromium(t), [full]);
  t.after(() => context.close());
  await chooseCell(page, 1, 0);
  const said = page.locator('p.announcement');
  await page.waitForFunction(() => document.querySelector('p.announcement')?.textContent?.startsWith('Row 2, column 1'), undefined, { timeout: 5_000 });
  const words = await said.textContent();
  assert.ok(words.length < 200, `the live region says ${words.length} characters`);
  assert.ok(words.endsWith('…'), words);
  assert.deepEqual(failures, []);
});

test('chromium: far out a press where a cell is drawn chooses that cell, though its words are drawn as bars by an estimate (§4.7, §7.3)', async (t) => {
  // Wide letters wrap to more lines when measured than the bars' estimate gives them, so the rows
  // the board draws far out and the rows it measures differ unless both come from one layout.
  const wide = 'WWWW WWWW WWWW WWWW';
  const rows = Array.from({ length: 14 }, (_, i) => [i === 0 ? 'Was' : wide, `r${i}`, '']);
  const tall = { ...TABLE, rows: rows.length, height: 34 * rows.length, cells: rows };
  const { page, context, failures, canvas } = await open(await sharedChromium(t), [tall]);
  t.after(() => context.close());
  await canvas.focus();
  await page.keyboard.press('Tab');
  await page.keyboard.press('Shift+2');
  for (let i = 0; i < 6; i++) await page.keyboard.press('Control+-');
  await page.waitForFunction(() => document.querySelector('g.object.table[data-id="t1"] rect.bar') !== null, undefined, { timeout: 5_000 });
  // The drawn rows: the grid's horizontal lines as the screen places them.
  const drawn = await canvas.evaluate((svg) => {
    const g = svg.querySelector('g.object.table[data-id="t1"]');
    const ground = g.querySelector('.table-ground');
    const box = ground.getBoundingClientRect();
    const h = Number(ground.getAttribute('height'));
    const y0 = Number(ground.getAttribute('y'));
    const ys = [...g.querySelector('.table-lines').getAttribute('d').matchAll(/M[-\d.]+ ([-\d.]+)H/gu)].map((m) => Number(m[1]));
    const tops = [y0, ...ys, y0 + h].map((y) => box.y + ((y - y0) / h) * box.height);
    return { x: box.x + box.width / 6, tops };
  });
  const row = drawn.tops.length - 3;
  const y = (drawn.tops[row] + drawn.tops[row + 1]) / 2;
  await page.mouse.click(drawn.x, y);
  await page.mouse.click(drawn.x, y);
  await page.locator('[data-board-cells]').waitFor({ timeout: 5_000 });
  assert.equal(await page.locator('[data-board-cells]').getAttribute('data-board-cells'), `${row}:0-${row}:0`, 'the press chose another cell than the one drawn there');
  assert.deepEqual(failures, []);
});

test('chromium: a chosen table\'s corner grip scales every column, its rows still following their words, and no chosen cell is drawn while it does (§7.1, §7.2)', async (t) => {
  const { page, context, failures } = await open(await sharedChromium(t));
  t.after(() => context.close());
  await chooseCell(page, 1, 2);
  const grip = await page.locator('[data-handle="se"]').boundingBox();
  const from = { x: grip.x + grip.width / 2, y: grip.y + grip.height / 2 };
  const done = saveWhere(page, (elements) => tableIn(elements, 't1')?.col_widths?.[0] !== 160);
  const seen = await dragTo(page, from, 720, 300, { before: () => page.locator('.cell-focus, .cell-range').count() });
  assert.equal(seen, 0, 'a chosen cell is drawn while the table is scaled');
  const table = tableIn((await done).postDataJSON().elements, 't1');
  assert.ok(table.col_widths.every((w) => w > 160) && new Set(table.col_widths).size === 1, `the columns ${table.col_widths} are not scaled together`);
  assert.equal(table.height, TABLE.height, 'the rows took the drag\'s height rather than their words\'');
  assert.deepEqual(failures, []);
});
