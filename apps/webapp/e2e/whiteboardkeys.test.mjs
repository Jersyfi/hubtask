// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The board without a mouse (specification-client.md §11.4, §13), the part of UC-CNV-01 check 11
// built so far: the dock is one stop with the arrows inside and each tool names its key, the keys
// of today do their acts and the board saves what they did, no key outside the table acts, Help
// and shortcuts lists them, a pane takes the focus and gives it back on Escape, the map takes the
// arrows, a chosen text shows its box, and a reader keeps select and hand. Every family adds its
// own keys here; 2.4.11 on Tab comes with the selection bar's room in stage A.1. Keyboard only;
// Chromium.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, HUB, ITEMS, MANIFEST, OTHER, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0f9';
// The realtime socket hands out an empty drawing and then an empty state vector, which a writer
// answers and so turns live: the board seeds its saved objects and says it is saved.
const ELEMENTS = [
  { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Pairing worked', color_token: 'green' },
  { id: 't1', kind: 'TEXT', x: 240, y: 0, width: 220, height: 40, text: 'Sign-in with passkey' },
];
const board = { id: BOARD_ID, hub_id: HUB.id, title: 'Keys', element_count: ELEMENTS.length, elements: ELEMENTS, writable: true, trashed_at: null,
  scene_bytes: JSON.stringify(ELEMENTS).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: OTHER.id, updated_at: '2026-10-30T09:00:00Z', version: 1 };

// A task on the board as a card, which Enter opens.
const CARD = { id: 'c1', kind: 'CARD', x: 0, y: 220, width: 240, height: 140, target: { kind: 'ENTRY', id: ITEMS[0].id } };
const CARD_TARGET = {
  kind: 'ENTRY', id: ITEMS[0].id, anchor: null, available: true, title: ITEMS[0].title, key: 'TAMA-31', number: 31, level: 'TASK',
  entry_type: 'task', completed: false, archived: false, collection_id: ITEMS[0].collection_id, assignee_id: null,
  status_name: 'To do', status_category: 'TODO', start_at: null, due_at: null,
};

async function open(browser, { writable = true, elements = ELEMENTS } = {}) {
  const { page, context, failures } = await signedIn(browser, 1440, 900);
  const saved = [];
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => { ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0])); });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && route.request().method() === 'PATCH') {
      saved.push(route.request().postDataJSON());
      return route.fulfill({ json: { ...board, writable, elements: route.request().postDataJSON().elements ?? elements } });
    }
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: { ...board, writable, elements, element_count: elements.length, scene_bytes: JSON.stringify(elements).length } });
    if (at.endsWith('/references:resolve')) return route.fulfill({ json: { data: elements.some((e) => e.kind === 'CARD') ? [CARD_TARGET] : [] } });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  return { page, context, failures, saved };
}

const focused = (page) => page.evaluate(() => {
  const at = document.activeElement;
  return { tag: at?.tagName, role: at?.getAttribute('role'), name: at?.getAttribute('aria-label'), tool: at?.getAttribute('data-tool'), id: at?.id };
});
const tool = (page, id) => page.getByRole('toolbar', { name: 'Drawing tools' }).locator(`[data-tool=${id}]`);

test('chromium: the dock is one stop, the arrows walk it, and each tool names its key apart from its name (§11.1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const dock = page.getByRole('toolbar', { name: 'Drawing tools' });
  // One tool in the tab order, the rest reached by the arrows.
  assert.equal(await dock.locator('button[data-tool][tabindex="0"]').count(), 1);
  await dock.locator('button[data-tool][tabindex="0"]').focus();
  assert.equal((await focused(page)).tool, 'select');
  await page.keyboard.press('ArrowRight');
  assert.equal((await focused(page)).tool, 'HAND');
  await page.keyboard.press('ArrowRight');
  const note = await focused(page);
  assert.equal(note.tool, 'STICKY');
  assert.equal(note.name, 'Sticky note', 'the key is part of the tool\'s name');
  assert.equal(await tool(page, 'STICKY').getAttribute('aria-keyshortcuts'), 'N');
  // Focus shows the tooltip at once: the name, its key and a few words.
  const tip = page.getByRole('tooltip').filter({ hasText: 'Click places a note' });
  await tip.waitFor({ timeout: 5_000 });
  assert.match(await tip.textContent(), /Sticky note\s*N/u);
  // Enter picks the focused tool.
  await page.keyboard.press('Home');
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('Enter');
  assert.equal(await tool(page, 'HAND').getAttribute('aria-pressed'), 'true');
  // Insert's menu, opened from the dock, keeps its arrows: the toolbar does not take them.
  await dock.getByRole('button', { name: /^Insert/ }).focus();
  await page.keyboard.press('Enter');
  const insert = page.getByRole('menu', { name: 'Put on the board' });
  await insert.waitFor({ timeout: 5_000 });
  const inMenu = () => page.evaluate(() => (document.activeElement?.closest('[role="menu"]') ? document.activeElement.textContent.trim() : undefined));
  const first = await inMenu();
  assert.ok(first, 'the menu did not take the focus');
  for (const key of ['ArrowRight', 'ArrowLeft']) {
    await page.keyboard.press(key);
    assert.equal(await inMenu(), first, `${key} moved the focus in the open menu`);
  }
  await page.keyboard.press('ArrowDown');
  assert.notEqual(await inMenu(), first, 'ArrowDown did not walk the menu');
  await page.keyboard.press('Escape');
  await insert.waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: the keys of today act on the focused board, and Escape leads back (§11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  // A writer's saved board says so with the scene's cloud and the word.
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 5_000 });
  assert.equal(await page.locator('[data-board-status]').getAttribute('data-glyph'), 'cloud-check');
  // A note lifts off the board with the raised shadow (L-11).
  assert.match(await canvas.locator('g.sticky > path').first().evaluate((path) => getComputedStyle(path).filter), /drop-shadow\(.*\) drop-shadow\(/u);
  await canvas.focus();
  for (const [key, id] of [['r', 'SHAPE'], ['t', 'TEXT'], ['l', 'CONNECTOR'], ['f', 'FRAME'], ['p', 'STROKE'], ['m', 'HIGHLIGHTER'], ['e', 'ERASER'], ['v', 'select'], ['c', 'COMMENT'], ['h', 'HAND']]) {
    await page.keyboard.press(key);
    assert.equal(await tool(page, id).getAttribute('aria-pressed'), 'true', `${key} did not choose ${id}`);
  }
  // C on the board is the comment tool, not capture: no capture field opened.
  assert.equal(await page.getByRole('dialog').count(), 0, 'C opened a dialog');
  await page.keyboard.press('Escape');
  assert.equal(await tool(page, 'select').getAttribute('aria-pressed'), 'true', 'Escape did not lead back to select');

  // Tab walks the objects; a chosen text shows its box in the accent (L-11, 2.4.7).
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab');
  const outline = canvas.locator('[data-text-box]');
  await outline.waitFor({ timeout: 5_000 });
  const stroke = await outline.evaluate((box) => {
    const probe = document.createElementNS('http://www.w3.org/2000/svg', 'rect');
    box.after(probe);
    probe.style.stroke = 'var(--accent-primary)';
    const accent = getComputedStyle(probe).stroke;
    probe.remove();
    return { drawn: getComputedStyle(box).stroke, accent, width: getComputedStyle(box).strokeWidth };
  });
  assert.equal(stroke.drawn, stroke.accent, 'the chosen text\'s box is not in the accent');
  assert.equal(stroke.width, '2px');
  // Shift+Tab walks back: the note is chosen again, and the text's box goes.
  await page.keyboard.press('Shift+Tab');
  await outline.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await canvas.locator('g.sticky.chosen').count(), 1, 'Shift+Tab did not choose the note before the text');
  // Ctrl+A chooses everything: both objects, where Tab had chosen one; Escape chooses nothing.
  assert.equal(await canvas.locator('g.object.chosen').count(), 1);
  await page.keyboard.press('Control+a');
  assert.equal(await canvas.locator('g.object.chosen').count(), 2, 'Ctrl+A did not choose both objects');
  await page.keyboard.press('Escape');
  assert.equal(await canvas.locator('g.object.chosen').count(), 0, 'Escape did not choose nothing');
  assert.deepEqual(failures, []);
});

test('chromium: Help and shortcuts lists the board\'s keys by where they act, from ? and from the corner (W-12)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  await page.getByRole('application').focus();
  await page.keyboard.press('Shift+?');
  const dialog = page.getByRole('dialog', { name: 'Help and shortcuts' });
  await dialog.waitFor({ timeout: 5_000 });
  const section = dialog.getByRole('region', { name: 'On a whiteboard' }).or(dialog.locator('[data-help-board]'));
  await section.first().waitFor();
  const headings = await dialog.locator('[data-help-board] h4').allTextContents();
  assert.deepEqual(headings, ['Tools', 'On the board', 'Chosen objects', 'While writing']);
  // Every key of today, in the order of the places they act; the keys of each row a key at a time.
  const rows = await dialog.locator('[data-help-board] .row').evaluateAll((all) => all.map((row) => [
    row.querySelector('dt').textContent.trim(), [...row.querySelectorAll('dd kbd')].map((key) => key.textContent.trim()).join(' '),
  ]));
  assert.deepEqual(rows, [
    ['Select', 'V'], ['Hand', 'H'], ['Note', 'N'], ['Shape', 'R'], ['Text', 'T'], ['Line', 'L'], ['Frame', 'F'], ['Pen', 'P'], ['Marker', 'M'], ['Eraser', 'E'], ['Comment', 'C'],
    ['Hand, while held', 'Space'],
    ['End a gesture, back to select', 'Esc'], ['From object to object', 'Tab Shift Tab'], ['Select all', '⌘ A Ctrl A'], ['Copy', '⌘ C Ctrl C'], ['Cut', '⌘ X Ctrl X'],
    ['Paste', '⌘ V Ctrl V'], ['Duplicate', '⌘ D Ctrl D'], ['Undo', '⌘ Z Ctrl Z'], ['Redo', '⌘ Shift Z Ctrl Shift Z ⌘ Y Ctrl Y'],
    ['Edit the words, open a card or a file', 'Enter'], ['Delete', 'Delete Backspace'], ['Move by 10', '←↑↓→'], ['Move by 50', 'Shift ←↑↓→'],
    ['New line', 'Enter'], ['Done, the object stays chosen', 'Esc'], ['Done, and a note beside it, in a note or a shape', 'Tab'],
  ]);
  assert.ok((await dialog.locator('[data-help-board]').textContent()).includes('On a whiteboard, C is the comment tool.'));
  assert.ok((await dialog.locator('[data-help-board]').textContent()).includes('In the words of a note, a shape or a text.'));
  // A key at a time: Select all is ⌘ and A, or Ctrl and A (the keys scene).
  const selectAll = dialog.locator('[data-help-board] dt', { hasText: /^Select all$/ }).locator('xpath=following-sibling::dd[1]');
  assert.deepEqual(await selectAll.locator('kbd').allTextContents(), ['⌘', 'A', 'Ctrl', 'A']);
  assert.match(await dialog.locator('[data-help-without-key]').textContent(), /Export, and everything under Insert\.$/u);
  await page.keyboard.press('Escape');
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });

  // The corner's button opens the same list, and the focus comes back to it.
  const helpButton = page.getByRole('button', { name: 'Help and shortcuts' });
  await helpButton.focus();
  await page.keyboard.press('Enter');
  await dialog.waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  assert.ok(await helpButton.evaluate((button) => button === document.activeElement), 'focus did not return to the corner');

  // Asked again while the closed dialog's own close event is still on its way: that event belongs
  // to the dialog that closed and does not close the one that opened.
  await page.keyboard.press('Enter');
  await dialog.waitFor({ timeout: 5_000 });
  const stays = await helpButton.evaluate(async (button) => {
    const closing = document.querySelector('dialog[open]');
    const closed = new Promise((resolve) => closing.addEventListener('close', resolve, { once: true }));
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    for (let i = 0; i < 5 && document.querySelector('dialog[open]'); i += 1) await Promise.resolve();
    if (document.querySelector('dialog[open]')) return 'the dialog did not close';
    button.click();
    await closed;
    for (let i = 0; i < 5; i += 1) await Promise.resolve();
    return document.querySelector('dialog[open]') ? 'open' : 'closed by the old close event';
  });
  assert.equal(stays, 'open');
  assert.deepEqual(failures, []);
});

test('chromium: a pane takes the focus to its heading and gives it back on Escape; the map takes the arrows (§13 2.4.3)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const history = page.getByRole('button', { name: 'History' });
  await history.focus();
  await page.keyboard.press('Enter');
  const pane = page.getByRole('complementary', { name: 'History' });
  await pane.waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => document.activeElement?.id === 'board-sheet-title', null, { timeout: 5_000 });
  await page.keyboard.press('Escape');
  await pane.waitFor({ state: 'detached', timeout: 5_000 });
  assert.ok(await history.evaluate((button) => button === document.activeElement), 'focus did not return to the pane\'s button');

  // The map, shown and focused, moves the view by its arrows.
  await page.getByRole('button', { name: 'Map of the whiteboard' }).first().focus();
  await page.keyboard.press('Enter');
  const map = page.locator('button[data-board-map]');
  await map.waitFor({ timeout: 5_000 });
  await map.focus();
  const canvas = page.getByRole('application');
  const before = (await canvas.getAttribute('viewBox')).split(/\s+/).map(Number);
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('ArrowDown');
  const after = (await canvas.getAttribute('viewBox')).split(/\s+/).map(Number);
  assert.ok(after[0] > before[0] && after[1] > before[1], 'the arrows on the map did not move the view');

  // The zoom's menu is reached and chosen by the keyboard.
  const zoom = page.getByRole('button', { name: /^Zoom: / });
  const percent = async () => Number.parseInt(/(\d+) %/u.exec(await zoom.getAttribute('aria-label'))[1], 10);
  const was = await percent();
  await zoom.focus();
  await page.keyboard.press('ArrowDown');
  const menu = page.getByRole('menu', { name: 'Zoom' });
  await menu.waitFor({ timeout: 5_000 });
  await page.keyboard.press('Enter');
  await menu.waitFor({ state: 'detached', timeout: 5_000 });
  assert.ok(await percent() > was, 'Zoom in from the menu did not zoom');
  assert.deepEqual(failures, []);
});

test('chromium: a reader\'s dock holds select and hand and ends there (§11.6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { writable: false });
  t.after(() => context.close());
  const dock = page.getByRole('toolbar', { name: 'Drawing tools' });
  await dock.waitFor({ timeout: 5_000 });
  assert.deepEqual(await dock.locator('button[data-tool]').evaluateAll((tools) => tools.map((each) => each.dataset.tool)), ['select', 'HAND']);
  // Nothing after hand: no Insert, and no seam before nothing.
  assert.equal(await dock.locator('[data-bar-seam]').count(), 0, 'a seam stands in a reader\'s dock');
  assert.equal(await dock.getByRole('button', { name: 'Insert' }).count(), 0);
  // The status says the reader may look, with the eye, not the writer's saved glyph (scene states).
  const status = page.locator('[data-board-status]');
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('You can look at this whiteboard.'), null, { timeout: 5_000 });
  assert.equal(await status.getAttribute('data-glyph'), 'eye');
  // The two tools the dock holds answer their keys; another tool's letter does nothing.
  await page.getByRole('application').focus();
  await page.keyboard.press('h');
  assert.equal(await tool(page, 'HAND').getAttribute('aria-pressed'), 'true', 'H did not choose the hand');
  await page.keyboard.press('n');
  assert.equal(await page.getByRole('application').locator('g.object').count(), 2, 'N put a note for a reader');
  await page.keyboard.press('v');
  assert.equal(await tool(page, 'select').getAttribute('aria-pressed'), 'true', 'V did not choose select');
  assert.deepEqual(failures, []);
});

test('chromium: the keys of a chosen object and of the board do their acts, and the board saves them (§11.4, §15.2)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved } = await open(browser);
  t.after(() => context.close());
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
  const canvas = page.getByRole('application');
  const objects = () => canvas.locator('g.object').count();
  const note = () => canvas.locator('g.sticky > path').first().evaluate((path) => { const b = path.getBBox(); return { x: b.x, y: b.y }; });
  /** Nothing chosen, the board focused, then Tab: the first object chosen. Escape with nothing chosen leaves the board. */
  const chooseFirst = async () => {
    await canvas.focus();
    if (await canvas.locator('g.object.chosen').count() > 0) await page.keyboard.press('Escape');
    await canvas.focus();
    await page.keyboard.press('Tab');
  };
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 5_000 });
  await canvas.focus();

  // Space held is the hand, let go it is not.
  await page.keyboard.down(' ');
  assert.match(await canvas.getAttribute('class'), /\bpanning\b/u, 'Space held is not the hand');
  await page.keyboard.up(' ');
  assert.doesNotMatch(await canvas.getAttribute('class'), /\bpanning\b/u, 'the hand stayed after Space');

  // Tab chooses the note; the arrows move it by 10, with Shift by 50.
  await page.keyboard.press('Tab');
  const at = await note();
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('Shift+ArrowDown');
  assert.deepEqual(await note(), { x: at.x + 10, y: at.y + 50 }, 'the arrows did not move the chosen note');

  // Duplicate, undo, redo by both keys.
  await page.keyboard.press('ControlOrMeta+d');
  assert.equal(await objects(), 3, 'Ctrl/⌘ D did not duplicate');
  await page.keyboard.press('ControlOrMeta+z');
  assert.equal(await objects(), 2, 'Ctrl/⌘ Z did not undo the duplicate');
  await page.keyboard.press('ControlOrMeta+Shift+z');
  assert.equal(await objects(), 3, 'Ctrl/⌘ Shift+Z did not redo');
  await page.keyboard.press('ControlOrMeta+z');
  await page.keyboard.press('ControlOrMeta+y');
  assert.equal(await objects(), 3, 'Ctrl/⌘ Y did not redo');
  await page.keyboard.press('ControlOrMeta+z');
  assert.equal(await objects(), 2);

  // Copy and paste put a copy; cut takes the chosen off and paste brings it back.
  await chooseFirst();
  await page.keyboard.press('ControlOrMeta+c');
  await page.keyboard.press('ControlOrMeta+v');
  await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.object').length === 3, null, { timeout: 5_000 });
  await page.keyboard.press('ControlOrMeta+x');
  await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.object').length === 2, null, { timeout: 5_000 });
  await page.keyboard.press('ControlOrMeta+v');
  await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.object').length === 3, null, { timeout: 5_000 });

  // Delete and Backspace take the chosen off.
  await page.keyboard.press('Delete');
  assert.equal(await objects(), 2, 'Delete did not take the chosen off');
  await chooseFirst();
  await page.keyboard.press('Backspace');
  assert.equal(await objects(), 1, 'Backspace did not take the chosen off');
  await page.keyboard.press('ControlOrMeta+z');
  assert.equal(await objects(), 2);

  // N puts a note and opens its words. The field opens without the focus, as Enter's does (stage B
  // puts that right), so the walk focuses it.
  await canvas.focus();
  await page.keyboard.press('n');
  assert.equal(await objects(), 3, 'N did not put a note');
  const field = page.getByRole('textbox', { name: 'Words' });
  await field.waitFor({ timeout: 5_000 });
  await field.focus();
  // In the field Enter is a new line.
  await page.keyboard.type('One');
  await page.keyboard.press('Enter');
  await page.keyboard.type('two');
  assert.equal(await field.inputValue(), 'One\ntwo', 'Enter in the field did not start a new line');
  // Escape commits the words, leaves the field and keeps the note chosen, the board focused.
  await page.keyboard.press('Escape');
  await field.waitFor({ state: 'detached', timeout: 5_000 });
  const written = canvas.locator('g.sticky.chosen');
  assert.equal(await written.count(), 1, 'Escape in the field did not leave the note chosen');
  assert.match(await written.textContent(), /One\s*two/u, 'Escape in the field did not keep the words');
  assert.ok(await canvas.evaluate((surface) => surface === document.activeElement), 'Escape in the field did not return to the board');
  // Enter on the chosen note opens its words.
  await page.keyboard.press('Enter');
  await field.waitFor({ timeout: 5_000 });
  assert.equal(await field.inputValue(), 'One\ntwo', 'Enter did not open the chosen note\'s words');
  // Tab in a note's field commits and puts a note beside it, its words open.
  await field.focus();
  await page.keyboard.press('Tab');
  assert.equal(await objects(), 4, 'Tab in a note\'s field did not put a note beside it');
  await field.waitFor({ timeout: 5_000 });
  assert.equal(await field.inputValue(), '', 'the field open after Tab is not the new note\'s');
  await field.focus();
  await page.keyboard.type('Next');
  await page.keyboard.press('Escape');
  await field.waitFor({ state: 'detached', timeout: 5_000 });

  // The board saves what the keys did. Each save that leaves is read until the last one carries
  // the board as the keys left it: the note and the text it opened with, the note N put and its neighbour.
  const last = () => saved.at(-1)?.elements ?? [];
  const notes = () => last().filter((e) => e.kind === 'STICKY').map((e) => e.text ?? '').sort();
  const asLeft = () => last().length === 4 && notes().join('|') === ['Next', 'One\ntwo', 'Pairing worked'].join('|');
  for (let more = 0; more < 5 && !asLeft(); more += 1) {
    await page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID), { timeout: 10_000 });
    await page.waitForResponse((response) => response.request().method() === 'PATCH', { timeout: 10_000 }).catch(() => undefined);
  }
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  const ids = last().map((e) => e.id);
  assert.equal(new Set(ids).size, 4, `the last save carries ${ids.length} objects, ${new Set(ids).size} of them apart`);
  assert.ok(ids.includes('s1') && ids.includes('t1'), `the last save lost an object the board opened with: ${ids.join(', ')}`);
  assert.deepEqual(notes(), ['Next', 'One\ntwo', 'Pairing worked'], 'the last save does not carry the notes as the keys left them');
  assert.deepEqual(failures, []);
});

test('chromium: no key outside the table acts on the board (§11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.focus();
  await page.keyboard.press('Tab');
  // A move to undo, so a key that undid would show.
  await page.keyboard.press('ArrowRight');
  const note = () => canvas.locator('g.sticky > path').first().evaluate((path) => { const b = path.getBBox(); return `${b.x} ${b.y}`; });
  const before = { view: await canvas.getAttribute('viewBox'), objects: await canvas.locator('g.object').count(), chosen: await canvas.locator('g.object.chosen').count(), note: await note() };
  // Letters and figures the table does not hold, alone and with Shift or Alt. Q, S, / and ? stay
  // the page's (the conflicts table); V votes and Space ticks a card are stage G's (build-plan.md §4).
  // Ctrl or ⌘ with a letter of the table, with a modifier the table does not give it, and Ctrl or ⌘
  // with an arrow, which no row of §11.4 holds.
  for (const key of ['b', 'g', 'i', 'j', 'k', 'o', 'u', 'w', 'x', 'y', 'z', '1', '2', 'Shift+N', 'Alt+R', 'Home', 'End', 'PageDown',
    'ControlOrMeta+Shift+a', 'ControlOrMeta+Shift+d', 'Control+Alt+z', 'ControlOrMeta+ArrowRight']) {
    await page.keyboard.press(key);
    assert.equal(await tool(page, 'select').getAttribute('aria-pressed'), 'true', `${key} changed the tool`);
    assert.equal(await page.getByRole('dialog').count(), 0, `${key} opened a dialog`);
  }
  assert.deepEqual({ view: await canvas.getAttribute('viewBox'), objects: await canvas.locator('g.object').count(), chosen: await canvas.locator('g.object.chosen').count(), note: await note() }, before);
  assert.deepEqual(failures, []);
});

test('chromium: Enter on a chosen card opens its entry (§11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: [...ELEMENTS, CARD] });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const card = canvas.locator('g.card');
  await card.filter({ hasText: 'TAMA-31' }).waitFor({ timeout: 10_000 });
  await canvas.focus();
  for (let step = 0; step < 3; step += 1) await page.keyboard.press('Tab');
  assert.match(await card.getAttribute('class'), /\bchosen\b/u, 'Tab did not reach the card');
  await page.keyboard.press('Enter');
  await page.waitForURL((url) => url.pathname === `/items/${ITEMS[0].id}`, { timeout: 5_000 });
  assert.deepEqual(failures, []);
});
