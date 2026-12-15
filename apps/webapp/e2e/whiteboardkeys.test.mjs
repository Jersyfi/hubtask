// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The board without a mouse (specification-client.md §11.4, §13), the part of UC-CNV-01 check 11
// built so far: the dock is one stop with the arrows inside and each tool names its key, the keys
// of today do their acts and the board saves what they did, no key outside the table acts, Help
// and shortcuts lists them, a pane takes the focus and gives it back on Escape, the map takes the
// arrows, a chosen text shows its box, and a reader keeps select and hand. Every family adds its
// own keys here: the zoom, fit and view keys, Alt+arrows resizing and Shift+F10's menu among
// them, the order keys and the group keys; snap to the grid's key is listed (UC-CNV-01 check 33),
// and Focus's (UC-CNV-01 check 34).
// Keyboard only; Chromium.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { ACCOUNT, DEFAULT_STRUCTURE, HUB, ITEMS, MANIFEST, OTHER, signedIn, stub } from './fixture.mjs';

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
const board = { id: BOARD_ID, hub_id: HUB.id, title: 'Keys', background: 'DOTS', background_color: 'DEFAULT', element_count: ELEMENTS.length, elements: ELEMENTS, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(ELEMENTS).length, file_count: 0, created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: OTHER.id, updated_at: '2026-10-30T09:00:00Z', version: 1 };

// A task on the board as a card, which Enter opens.
const CARD = { id: 'c1', kind: 'CARD', x: 0, y: 220, width: 240, height: 140, target: { kind: 'ENTRY', id: ITEMS[0].id } };
const CARD_TARGET = {
  kind: 'ENTRY', id: ITEMS[0].id, anchor: null, available: true, title: ITEMS[0].title, key: 'TAMA-31', number: 31, level: 'TASK',
  entry_type: 'task', completed: false, archived: false, collection_id: ITEMS[0].collection_id, assignee_id: null,
  status_name: 'To do', status_category: 'TODO', start_at: null, due_at: null,
};

// A page's card beside the task's, for the walks of the links drawn on the board.
const PAGE_ID = '01a0e2e0-0000-7000-8000-00000000b0fa';
const PAGE_TARGET = { kind: 'PAGE', id: PAGE_ID, anchor: null, available: true, title: 'Team rituals', icon: null, hub_id: HUB.id };

/**
 * The board opened and live, as a person sees it: drawn, and its title says it is saved (or read only).
 * `held`: the socket answers only once it settles, and the walk goes on while the board says it is connecting;
 * `'down'`: the socket is closed at once, as a lost network.
 */
async function open(browser, { writable = true, elements = ELEMENTS, held = undefined, path = `/whiteboards/${BOARD_ID}`, boardHeld = undefined, routes = undefined, hasTouch = false } = {}) {
  const { page, context, failures } = await signedIn(browser, 1440, 900, { hasTouch });
  const saved = [];
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {});
    const answer = () => { ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0])); };
    if (held === 'down') ws.close();
    else if (held) void held.then(answer);
    else answer();
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const at = new URL(route.request().url()).pathname;
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && route.request().method() === 'PATCH') {
      saved.push(route.request().postDataJSON());
      return route.fulfill({ json: { ...board, writable, elements: route.request().postDataJSON().elements ?? elements } });
    }
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) {
      const answer = () => route.fulfill({ json: { ...board, writable, elements, element_count: elements.length, scene_bytes: JSON.stringify(elements).length } });
      // `boardHeld`: the board's read is answered only once the walk lets it, as on a slow network.
      return boardHeld ? boardHeld.then(answer) : answer();
    }
    if (at.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [{ ...board, writable, elements, element_count: elements.length, scene_bytes: JSON.stringify(elements).length }] } });
    if (at.endsWith('/references:resolve')) {
      const refs = route.request().postDataJSON().references;
      return route.fulfill({ json: { data: refs.map((ref) => [CARD_TARGET, PAGE_TARGET].find((target) => target.id === ref.id) ?? { kind: ref.kind, id: ref.id, anchor: null, available: false }) } });
    }
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: { modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    return stub(route);
  });
  // A walk's own answers, asked before the shared ones.
  if (routes) await routes(context);
  await page.goto(`${served.origin}${path}`);
  if (path !== `/whiteboards/${BOARD_ID}` || boardHeld) return { page, context, failures, saved };
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  // Before the live document arrives a writer's board takes no change (§3): a person acts once the title says so.
  if (!held) await page.waitForFunction((word) => document.querySelector('[data-board-status]')?.textContent.includes(word), writable ? 'Saved' : 'Read only', { timeout: 10_000 });
  return { page, context, failures, saved };
}

const focused = (page) => page.evaluate(() => {
  const at = document.activeElement;
  return { tag: at?.tagName, role: at?.getAttribute('role'), name: at?.getAttribute('aria-label'), tool: at?.getAttribute('data-tool'), id: at?.id };
});
const tool = (page, id) => page.getByRole('toolbar', { name: 'Drawing tools' }).locator(`[data-tool=${id}]`);

/** The editing field's words, a line per paragraph, as the board stores them. */
const linesOf = (field) => field.evaluate((el) => [...el.querySelectorAll('p')].map((p) => p.textContent).join('\n'));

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
  const insert = page.getByRole('menu', { name: 'Insert' });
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

/** Waits until the board is drawn and says it is saved, as `open` does for a board opened by its address. */
async function drawn(page) {
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
}

// decisions.md D-38: the board takes the focus when it opens, and after *Insert* put something.
test('chromium: a board opened by its link takes the keys at once: C is the comment tool, no Create; after a reload Ctrl/⌘ V puts a note (§11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { path: '/whiteboards' });
  t.after(() => context.close());
  await page.getByRole('link', { name: /Keys/u }).first().click();
  await drawn(page);
  const canvas = page.getByRole('application');
  assert.equal(await canvas.evaluate((svg) => svg === document.activeElement), true, 'the opened board does not hold the focus');
  // The canvas's name is short; its keys are its one description.
  assert.equal(await canvas.getAttribute('aria-label'), 'Whiteboard “Keys”, 2 objects');
  const described = await canvas.evaluate((svg) => document.getElementById(svg.getAttribute('aria-describedby'))?.textContent ?? '');
  assert.match(described, /^Tab walks the objects.*N adds a sticky note.*Enter edits it or opens a card, a file or a web link.*Shift\+F10 opens its menu.*hold Ctrl or ⌘ and scroll to zoom\.$/u);
  assert.equal(described.match(/sticky note/gu)?.length, 1, 'the description says N once');
  await page.keyboard.press('c');
  assert.equal(await tool(page, 'COMMENT').getAttribute('aria-pressed'), 'true', 'C did not choose the comment tool');
  assert.equal(await page.getByRole('dialog').count(), 0, 'C opened a dialog');

  await page.reload();
  await drawn(page);
  await context.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: served.origin });
  await page.evaluate(() => navigator.clipboard.writeText('Pasted at once'));
  const pasted = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID) && (request.postDataJSON().elements ?? []).some((e) => e.kind === 'STICKY' && e.text === 'Pasted at once'), { timeout: 15_000 });
  await page.keyboard.press('ControlOrMeta+v');
  await canvas.locator('g.sticky', { hasText: 'Pasted at once' }).waitFor({ timeout: 5_000 });
  await pasted;
  assert.deepEqual(failures, []);
});

test('chromium: after Insert › Web link the dialog takes the focus in its field and the board has it with the link chosen once put, by the button or by Enter, and Delete takes it off; a cancelled dialog leaves the focus on Insert (§13 2.4.3)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const insert = page.getByRole('button', { name: 'Insert' });
  const openLink = async () => {
    await insert.click();
    await page.getByRole('menuitem', { name: 'Web link' }).click();
    // The tool waits for a place on the board: an empty spot below the notes.
    const area = await canvas.boundingBox();
    await page.mouse.click(area.x + area.width * 0.75, area.y + area.height * 0.7);
    const dialog = page.getByRole('dialog', { name: 'Put a web link on the whiteboard' });
    await dialog.waitFor({ timeout: 5_000 });
    // The dialog's field holds the focus, as every dialog's first field does: keys go into it, not to the board.
    await page.waitForFunction(() => document.activeElement?.closest('dialog') && document.activeElement.getAttribute('type') === 'url', null, { timeout: 5_000 });
    return dialog;
  };
  // Cancelled: the focus goes back to Insert, which opened it.
  const cancelled = await openLink();
  await cancelled.getByRole('button', { name: 'Cancel' }).click();
  await cancelled.waitFor({ state: 'detached', timeout: 5_000 });
  await page.waitForFunction(() => document.activeElement?.textContent?.trim().startsWith('Insert'), null, { timeout: 5_000 });

  const dialog = await openLink();
  await page.keyboard.type('https://example.org/plan');
  assert.equal(await dialog.getByRole('textbox', { name: 'Address' }).inputValue(), 'https://example.org/plan', 'the typed address did not reach the field');
  const linked = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID) && (request.postDataJSON().elements ?? []).some((e) => e.kind === 'LINK'), { timeout: 15_000 });
  await dialog.getByRole('button', { name: 'Put it on the whiteboard' }).click();
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  await page.waitForFunction(() => document.activeElement?.getAttribute('role') === 'application', null, { timeout: 5_000 });
  await canvas.getByRole('link', { name: 'Open example.org in a new tab' }).waitFor({ timeout: 5_000 });
  await linked;
  const removed = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID) && !(request.postDataJSON().elements ?? []).some((e) => e.kind === 'LINK'), { timeout: 15_000 });
  await page.keyboard.press('Delete');
  await canvas.getByRole('link', { name: 'Open example.org in a new tab' }).waitFor({ state: 'detached', timeout: 5_000 });
  await removed;

  // Enter in the field puts it as the button does, an address without its scheme too.
  const entered = await openLink();
  await page.keyboard.type('example.org/notes');
  const put = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID) && (request.postDataJSON().elements ?? []).some((e) => e.kind === 'LINK' && e.url === 'https://example.org/notes'), { timeout: 15_000 });
  await page.keyboard.press('Enter');
  await entered.waitFor({ state: 'detached', timeout: 5_000 });
  await page.waitForFunction(() => document.activeElement?.getAttribute('role') === 'application', null, { timeout: 5_000 });
  await canvas.getByRole('link', { name: 'Open example.org in a new tab' }).waitFor({ timeout: 5_000 });
  await put;
  assert.deepEqual(failures, []);
});

test('chromium: a board opened beneath the command palette leaves the focus in the palette (§11.4)', async (t) => {
  const browser = await sharedChromium(t);
  let release;
  const boardHeld = new Promise((resolve) => { release = resolve; });
  const { page, context, failures } = await open(browser, { boardHeld });
  t.after(() => context.close());
  await page.keyboard.press('ControlOrMeta+k');
  const field = page.getByRole('combobox').first();
  await field.waitFor({ timeout: 5_000 });
  await field.focus();
  release();
  await page.getByRole('application').locator('g.object').first().waitFor({ timeout: 20_000 });
  assert.equal(await field.evaluate((input) => input === document.activeElement), true, 'the board took the focus from the palette');
  assert.deepEqual(failures, []);
});

test('chromium: a board chosen in the command palette takes the focus once the palette closes, and C is the comment tool (§11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { path: '/whiteboards' });
  t.after(() => context.close());
  await context.route('**/api/v1/search:all', (route) => route.fulfill({ json: {
    data: [{ kind: 'WHITEBOARD', id: BOARD_ID, title: 'Keys', hub_id: HUB.id, collection_id: null, tile: null, snippet: null, state: null, key: null, updated_at: null, created_at: null, author_id: null, on: null }],
    facets: [{ kind: 'WHITEBOARD', count: 1, more: false }],
  } }));
  await page.getByRole('link', { name: /Keys/u }).first().waitFor({ timeout: 10_000 });
  await page.keyboard.press('ControlOrMeta+k');
  await page.keyboard.type('Keys');
  // The board's row stands first and is what Enter opens.
  await page.getByRole('option', { name: /^Keys/u }).waitFor({ timeout: 10_000 });
  await page.keyboard.press('Enter');
  await page.waitForURL(`**/whiteboards/${BOARD_ID}`, { timeout: 10_000 });
  await drawn(page);
  const canvas = page.getByRole('application');
  assert.equal(await canvas.evaluate((svg) => svg === document.activeElement), true, `the board chosen in the palette does not hold the focus: ${JSON.stringify(await focused(page))}`);
  await page.keyboard.press('c');
  assert.equal(await tool(page, 'COMMENT').getAttribute('aria-pressed'), 'true', 'C did not choose the comment tool');
  assert.equal(await page.getByRole('combobox').first().inputValue(), '', 'C was typed into the palette\'s field');
  assert.deepEqual(failures, []);
});

// A hub beside the board's: its screen shows its own level in the sidebar.
const GARDEN = { id: '01a0e2e0-0000-7000-8000-00000000b0fb', type: 'HUB', parent_id: null, name: 'Garden', order_key: 'a1', version: 1, structure: DEFAULT_STRUCTURE };
const KEYS_HIT = { data: [{ kind: 'WHITEBOARD', id: BOARD_ID, title: 'Keys', hub_id: HUB.id, collection_id: null, tile: null, snippet: null, state: null, key: null, updated_at: null, created_at: null, author_id: null, on: null }], facets: [{ kind: 'WHITEBOARD', count: 1, more: false }] };

test('chromium: a board of another hub chosen in the command palette keeps the focus while the sidebar turns to its hub; the sidebar\'s own change of hub still lands on All hubs (§11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { path: `/hubs/${GARDEN.id}`, routes: async (ctx) => {
    await ctx.route(/\/api\/v1\/containers(\?|$)/u, (route) => {
      const asked = new URL(route.request().url()).searchParams;
      if (asked.get('type') === 'HUB') return route.fulfill({ json: { data: [HUB, GARDEN], page: { next_cursor: null, has_more: false } } });
      if (asked.get('parent_id') === GARDEN.id) return route.fulfill({ json: { data: [], page: { next_cursor: null, has_more: false } } });
      return route.fallback();
    });
    await ctx.route(`**/api/v1/containers/${GARDEN.id}`, (route) => route.fulfill({ json: GARDEN }));
    await ctx.route('**/api/v1/search:all', (route) => route.fulfill({ json: KEYS_HIT }));
  } });
  t.after(() => context.close());
  const side = page.locator('aside.sidenav');
  await side.getByRole('region', { name: 'Garden' }).waitFor({ timeout: 10_000 });
  await page.keyboard.press('ControlOrMeta+k');
  await page.keyboard.type('Keys');
  await page.getByRole('option', { name: /^Keys/u }).waitFor({ timeout: 10_000 });
  await page.keyboard.press('Enter');
  await page.waitForURL(`**/whiteboards/${BOARD_ID}`, { timeout: 10_000 });
  await drawn(page);
  await side.getByRole('region', { name: 'House' }).waitFor({ timeout: 5_000 });
  const canvas = page.getByRole('application');
  assert.equal(await canvas.evaluate((svg) => svg === document.activeElement), true, `the sidebar took the focus from the board: ${JSON.stringify(await focused(page))}`);
  await page.keyboard.press('c');
  assert.equal(await tool(page, 'COMMENT').getAttribute('aria-pressed'), 'true', 'C did not choose the comment tool');
  assert.equal(await page.getByRole('dialog').count(), 0, 'C opened a dialog');
  // A hub chosen in the sidebar's quick switch moves the focus to the new level's way back, as before.
  await side.getByRole('button', { name: 'Switch hub' }).click();
  await page.getByRole('dialog', { name: 'Switch hub' }).getByRole('link', { name: 'Garden' }).click();
  await side.getByRole('region', { name: 'Garden' }).waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => document.activeElement?.closest('aside.sidenav') && document.activeElement.textContent?.includes('All hubs'), null, { timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: Escape from the command palette opened over the board gives the focus back to the board, and its keys act there (§11.4, §13 2.4.3)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  assert.equal(await canvas.evaluate((svg) => svg === document.activeElement), true, 'the opened board does not hold the focus');
  await page.keyboard.press('ControlOrMeta+k');
  const field = page.getByRole('combobox').first();
  await page.waitForFunction(() => document.activeElement?.getAttribute('role') === 'combobox', null, { timeout: 5_000 });
  await page.keyboard.type('Ke');
  await page.keyboard.press('Escape');
  await page.waitForFunction(() => document.activeElement?.getAttribute('role') === 'application', null, { timeout: 5_000 }).catch(() => {});
  assert.equal(await canvas.evaluate((svg) => svg === document.activeElement), true, `Escape did not give the focus back to the board: ${JSON.stringify(await focused(page))}`);
  await page.keyboard.press('c');
  assert.equal(await tool(page, 'COMMENT').getAttribute('aria-pressed'), 'true', 'C did not choose the comment tool');
  assert.equal(await field.inputValue(), 'Ke', 'C was typed into the palette\'s field');
  assert.equal(await page.getByRole('listbox').count(), 0, 'the palette opened again');
  assert.deepEqual(failures, []);
});

test('chromium: the board draws its focus ring for the keyboard only: none when opened or pressed by the mouse, one when Shift+Tab reaches it (§13 2.4.7)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { path: '/whiteboards' });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  /** The canvas's outline as drawn, and whether it holds the focus. */
  const ring = () => canvas.evaluate((svg) => ({ focused: svg === document.activeElement, outline: getComputedStyle(svg).outlineStyle }));
  await page.getByRole('link', { name: /Keys/u }).first().click();
  await drawn(page);
  assert.deepEqual(await ring(), { focused: true, outline: 'none' }, 'the board opened by the mouse draws a ring');
  const area = await canvas.boundingBox();
  const empty = [area.x + area.width * 0.8, area.y + area.height * 0.8];
  await page.mouse.click(...empty);
  assert.deepEqual(await ring(), { focused: true, outline: 'none' }, 'a mouse press on the board draws a ring');
  // Escape twice leads to the tools; Shift+Tab walks back until the board holds the focus.
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  for (let i = 0; i < 25 && !(await ring()).focused; i += 1) await page.keyboard.press('Shift+Tab');
  assert.deepEqual(await ring(), { focused: true, outline: 'solid' }, 'the board reached by Shift+Tab draws no ring');
  // A mouse press after the keyboard takes the ring away again.
  await page.mouse.click(...empty);
  assert.deepEqual(await ring(), { focused: true, outline: 'none' }, 'a mouse press after the keyboard keeps the ring');
  // A press on a handle of the chosen object takes it away as well.
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  for (let i = 0; i < 25 && !(await ring()).focused; i += 1) await page.keyboard.press('Shift+Tab');
  await page.keyboard.press('Tab');
  assert.deepEqual(await ring(), { focused: true, outline: 'solid' }, 'the board reached by the keyboard draws no ring');
  const grip = await canvas.locator('[data-handle-set] g.grip').first().boundingBox();
  await page.mouse.move(grip.x + grip.width / 2, grip.y + grip.height / 2);
  await page.mouse.down();
  await page.mouse.up();
  assert.deepEqual(await ring(), { focused: true, outline: 'none' }, 'a mouse press on a handle keeps the keyboard\'s ring');
  assert.deepEqual(failures, []);
});

test('chromium: a web link whose address is not http or https is drawn without a link to follow; one that is keeps its link (D-39)', async (t) => {
  const browser = await sharedChromium(t);
  const elements = [
    ELEMENTS[0],
    { id: 'l1', kind: 'LINK', x: 0, y: 200, width: 320, height: 64, url: 'https://example.org/plan' },
    { id: 'l2', kind: 'LINK', x: 0, y: 300, width: 320, height: 64, url: 'javascript:alert(1)' },
  ];
  const { page, context, failures } = await open(browser, { elements });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.getByRole('link', { name: 'Open example.org in a new tab' }).waitFor({ timeout: 5_000 });
  assert.equal(await canvas.getByText('↗', { exact: true }).count(), 2, 'both web links do not draw their arrow');
  assert.deepEqual(await canvas.locator('a[href]').evaluateAll((all) => all.map((a) => a.getAttribute('href'))), ['https://example.org/plan'], 'an address that is not http or https is drawn as a link');
  // A web link's drawing carries its object's id, as every other object's does.
  assert.equal(await canvas.locator('[data-id="l1"]').count(), 1, 'the web link draws no data-id');
  assert.deepEqual(failures, []);
});

// decisions.md D-39: the board is one Tab stop; the links drawn on it are reached from their object.
const LINKED = [
  { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Pairing worked', color_token: 'green' },
  { ...CARD, x: 220, y: 0 },
  { id: 'c2', kind: 'CARD', x: 0, y: 200, width: 260, height: 52, target: { kind: 'PAGE', id: PAGE_ID } },
  { id: 'l1', kind: 'LINK', x: 300, y: 200, width: 320, height: 64, url: 'https://example.org/plan' },
  { id: 'n2', kind: 'STICKY', x: 0, y: 300, width: 220, height: 150, text: 'See [the plan](https://example.com/plan) first', color_token: 'amber' },
];

/** What holds the focus: a link or a quick grip inside the canvas, the canvas, the bar, or another place. */
const holder = (page) => page.evaluate(() => {
  const at = document.activeElement;
  const canvas = document.querySelector('[role="application"]');
  if (at === canvas) return 'canvas';
  if (at?.closest('[data-board-bar]')) return 'bar';
  if (canvas?.contains(at)) return at.closest('a[href]') ? 'link' : at.closest('[data-handle]') ? `grip ${at.closest('[data-handle]').getAttribute('data-handle')}` : `inside ${at.tagName}`;
  return `outside ${at?.tagName}`;
});
const chosenIds = (page) => page.getByRole('application').evaluate((svg) => [...svg.querySelectorAll('.chosen[data-id]')].map((each) => each.getAttribute('data-id')));

test('chromium: Tab chooses each object and then leaves the board for the chosen object\'s bar, never stopping on a link or a grip drawn inside it (D-39, §13 2.4.3)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: LINKED });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.locator('g.card[data-id="c2"] text.title').waitFor({ timeout: 10_000 });
  await canvas.focus();
  const held = [];
  for (let i = 0; i < 5; i += 1) {
    await page.keyboard.press('Tab');
    held.push(await holder(page));
  }
  assert.deepEqual(held, ['canvas', 'canvas', 'canvas', 'canvas', 'canvas'], 'Tab left the canvas before the last object');
  assert.deepEqual(await chosenIds(page), ['n2'], 'Tab did not choose the objects in drawing order up to the last');
  await page.keyboard.press('Tab');
  assert.equal(await holder(page), 'bar', 'the Tab after the last object did not land in the chosen object\'s bar');
  assert.deepEqual(await chosenIds(page), ['n2'], 'the last object is no longer chosen');
  await page.keyboard.press('Shift+Tab');
  assert.equal(await holder(page), 'canvas');
  assert.deepEqual(await chosenIds(page), ['n2'], 'Shift+Tab back changed the choice');
  assert.deepEqual(failures, []);
});

for (const writable of [true, false]) {
  test(`chromium: Enter on a chosen web link opens its address; Shift+F10 on a note lists the links in its words (D-39, ${writable ? 'a writer' : 'a reader'})`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, context, failures } = await open(browser, { elements: LINKED, writable });
    t.after(() => context.close());
    const canvas = page.getByRole('application');
    await canvas.locator('g.card[data-id="c2"] text.title').waitFor({ timeout: 10_000 });
    // Opening a tab is answered by the walk: no request leaves for the address.
    await context.route(/^https:\/\/example\.(org|com)\//u, (route) => route.fulfill({ body: 'away' }));
    await canvas.focus();
    for (let i = 0; i < 4; i += 1) await page.keyboard.press('Tab');
    assert.deepEqual(await chosenIds(page), ['l1'], 'Tab did not choose the web link');
    const opened = context.waitForEvent('page', { timeout: 5_000 });
    await page.keyboard.press('Enter');
    assert.equal((await opened).url(), 'https://example.org/plan');
    await page.bringToFront();
    // The next object, the note whose words hold a link: its menu lists it.
    await canvas.focus();
    await page.keyboard.press('Tab');
    assert.deepEqual(await chosenIds(page), ['n2']);
    await page.keyboard.press('Shift+F10');
    const menu = page.getByRole('menu');
    await menu.waitFor({ timeout: 5_000 });
    const row = menu.getByRole('menuitem', { name: 'Open example.com' });
    await row.waitFor({ timeout: 5_000 });
    if (!writable) assert.deepEqual(await menu.getByRole('menuitem').allInnerTexts().then((all) => all.map((each) => each.trim())), ['Open example.com'], 'a reader\'s menu holds more than the acts that look');
    const second = context.waitForEvent('page', { timeout: 5_000 });
    await row.click();
    assert.equal((await second).url(), 'https://example.com/plan');
    assert.deepEqual(failures, []);
  });
}

test('chromium: Help and shortcuts lists the board\'s keys by where they act, from ? and from the corner, snap to the grid and Focus among them (W-12, UC-CNV-01 checks 33 and 34)', async (t) => {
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
  assert.deepEqual(headings, ['Tools', 'On the board', 'Chosen objects', 'A chosen table cell', 'In the find field', 'While writing', 'In the frames pane', 'While presenting']);
  // Every key of today, in the order of the places they act; the keys of each row a key at a time.
  const rows = await dialog.locator('[data-help-board] .row').evaluateAll((all) => all.map((row) => [
    row.querySelector('dt').textContent.trim(), [...row.querySelectorAll('dd kbd')].map((key) => key.textContent.trim()).join(' '),
  ]));
  assert.deepEqual(rows, [
    ['Select', 'V'], ['Hand', 'H'], ['Note', 'N'], ['Shape', 'R'], ['Text', 'T'], ['Line', 'L'], ['Frame', 'F'], ['Pen', 'P'], ['Marker', 'M'], ['Eraser', 'E'], ['Comment', 'C'],
    ['Hand, while held', 'Space'],
    ['End a gesture, back to select', 'Esc'], ['From object to object', 'Tab Shift Tab'], ['Select all', '⌘ A Ctrl A'], ['Copy', '⌘ C Ctrl C'], ['Cut', '⌘ X Ctrl X'],
    ['Paste', '⌘ V Ctrl V'], ['Duplicate', '⌘ D Ctrl D'], ['Undo', '⌘ Z Ctrl Z'], ['Redo', '⌘ Shift Z Ctrl Shift Z ⌘ Y Ctrl Y'],
    ['Zoom in', '⌘ + Ctrl +'], ['Zoom out', '⌘ − Ctrl −'], ['Zoom to 100 %', '⌘ 0 Ctrl 0'], ['Fit the board', 'Shift 1'], ['Fit the chosen objects', 'Shift 2'],
    ['Find on the whiteboard', '⌘ F Ctrl F'],
    ['Snap to the grid', '⌘ \' Ctrl \''],
    ['Focus: hide the app around the whiteboard', '⌘ . Ctrl .'],
    ['With nothing chosen, move the board by 50 or 250 pixels', '←↑↓→ Shift ←↑↓→'],
    ['Edit the words, open a card or a file, a table\'s first cell', 'Enter'], ['Delete', 'Delete Backspace'], ['Move by 10', '←↑↓→'], ['Move by 50', 'Shift ←↑↓→'],
    ['Resize by 10', 'Alt ←↑↓→'], ['Resize by 50', 'Alt Shift ←↑↓→'], ['Lock or unlock', '⌘ Shift L Ctrl Shift L'], ['The object\'s menu', 'Shift F10 Menu'],
    ['Give a vote, while a vote runs', '+'], ['Take a vote back', '−'],
    ['One layer forward', ']'], ['One layer back', '['], ['To the very front', 'Shift ]'], ['To the very back', 'Shift ['],
    ['Group', '⌘ G Ctrl G'], ['Ungroup', '⌘ Shift G Ctrl Shift G'],
    ['The next cell', '←↑↓→'], ['A range of cells', 'Shift ←↑↓→'], ['The next or the previous cell, from its field too; in the last, a new row', 'Tab Shift Tab'],
    ['Edit the cell; typing does too', 'Enter'], ['Empty the chosen cells', 'Delete Backspace'], ['Back to the table', 'Esc'],
    ['The cell\'s column narrower or wider, by 8 or with Shift by 40', 'Alt ← Alt → Alt Shift ← Alt Shift →'],
    ['Next hit', 'Enter'], ['Previous hit', 'Shift Enter'], ['Close', 'Esc'],
    ['New line', 'Enter'], ['Done, the object stays chosen', 'Esc'], ['Bold', '⌘ B Ctrl B'], ['Italic', '⌘ I Ctrl I'], ['Strike through', '⌘ Shift S Ctrl Shift S'],
    ['Bulleted list', '⌘ Shift 8 Ctrl Shift 8'], ['Numbered list', '⌘ Shift 7 Ctrl Shift 7'], ['Link', '⌘ K Ctrl K'], ['Done, and a connected child, in a note or a shape', 'Tab'], ['Done, and a connected sibling, in a note or a shape', '⌘ Enter Ctrl Enter'],
    ['Frame up', 'Alt ↑'], ['Frame down', 'Alt ↓'],
    ['Next frame', '→ Space Page Down'], ['Previous frame', '← Page Up'], ['First frame', 'Home'], ['Last frame', 'End'], ['End', 'Esc'],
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
  // The status says the reader may look, in the short word with the eye, not the writer's saved glyph (scene states).
  const status = page.locator('[data-board-status]');
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.trim() === 'Read only', null, { timeout: 5_000 });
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

test('chromium: the keys of a chosen object and of the board do their acts, and the board saves them (§11.4, §15.2, UC-CNV-01 check 7)', async (t) => {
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

  // Tab chooses the note, which is announced with its words; the arrows move it by 10, with Shift by 50.
  await page.keyboard.press('Tab');
  await page.locator('#announcer, [aria-live]').filter({ hasText: 'Pairing worked' }).first().waitFor({ state: 'attached', timeout: 5_000 });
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

  // N puts a note and opens its words.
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
  assert.equal(await linesOf(field), 'One\ntwo', 'Enter in the field did not start a new line');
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
  assert.equal(await linesOf(field), 'One\ntwo', 'Enter did not open the chosen note\'s words');
  // Tab in a note's field commits and puts a connected child, its words open (§5.6).
  await field.focus();
  await page.keyboard.press('Tab');
  assert.equal(await objects(), 4, 'Tab in a note\'s field did not put a child');
  assert.equal(await canvas.locator('g.connector').count(), 1, 'Tab in a note\'s field did not connect the child');
  await field.waitFor({ timeout: 5_000 });
  assert.equal(await linesOf(field), '', 'the field open after Tab is not the new note\'s');
  await field.focus();
  await page.keyboard.type('Next');
  // Ctrl/⌘ Enter in the child's field puts a connected sibling under the same parent.
  await page.keyboard.press('ControlOrMeta+Enter');
  assert.equal(await objects(), 5, 'Ctrl/⌘ Enter in a note\'s field did not put a sibling');
  assert.equal(await canvas.locator('g.connector').count(), 2, 'Ctrl/⌘ Enter in a note\'s field did not connect the sibling');
  await field.waitFor({ timeout: 5_000 });
  assert.equal(await linesOf(field), '', 'the field open after Ctrl/⌘ Enter is not the new note\'s');
  await field.focus();
  await page.keyboard.type('Sibling');
  await page.keyboard.press('Escape');
  await field.waitFor({ state: 'detached', timeout: 5_000 });

  // The board saves what the keys did. Each save that leaves is read until the last one carries
  // the board as the keys left it: the note and the text it opened with, the note N put, its child and sibling.
  const last = () => saved.at(-1)?.elements ?? [];
  const notes = () => last().filter((e) => e.kind === 'STICKY').map((e) => e.text ?? '').sort();
  const asLeft = () => last().length === 7 && notes().join('|') === ['Next', 'One\ntwo', 'Pairing worked', 'Sibling'].join('|');
  for (let more = 0; more < 5 && !asLeft(); more += 1) {
    await page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID), { timeout: 10_000 });
    await page.waitForResponse((response) => response.request().method() === 'PATCH', { timeout: 10_000 }).catch(() => undefined);
  }
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  const ids = last().map((e) => e.id);
  assert.equal(new Set(ids).size, 7, `the last save carries ${ids.length} objects, ${new Set(ids).size} of them apart`);
  assert.ok(ids.includes('s1') && ids.includes('t1'), `the last save lost an object the board opened with: ${ids.join(', ')}`);
  assert.deepEqual(notes(), ['Next', 'One\ntwo', 'Pairing worked', 'Sibling'], 'the last save does not carry the notes as the keys left them');
  const lines = last().filter((e) => e.kind === 'CONNECTOR');
  const textOf = (id) => last().find((e) => e.id === id)?.text;
  assert.equal(new Set(lines.map((e) => e.from)).size, 1, 'the child and the sibling do not hang from one parent');
  assert.deepEqual(lines.map((e) => textOf(e.to)).sort(), ['Next', 'Sibling'], 'the connectors do not lead to the child and the sibling');
  assert.ok(lines.every((e) => e.route === 'ELBOW' && (e.end ?? 'ARROW') === 'ARROW'), 'a tree\'s connector is not angled with an arrow');
  assert.deepEqual(failures, []);
});

test('chromium: Ctrl or ⌘ with + − 0 zoom, Shift+1 and Shift+2 fit, the arrows move the board, Alt+arrows resize (§11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const percent = async () => Number.parseInt((await page.locator('.zoom').textContent()) ?? '0', 10);
  const view = async () => (await canvas.getAttribute('viewBox')).split(/\s+/u).map(Number);
  await canvas.focus();
  // The browser keeps its own zoom: the board's changes, the page's stays.
  const pageZoom = await page.evaluate(() => window.devicePixelRatio);
  await page.keyboard.press('ControlOrMeta+0');
  assert.equal(await percent(), 100, 'Ctrl/⌘ 0 did not go to 100 %');
  await page.keyboard.press('ControlOrMeta+=');
  const zoomedIn = await percent();
  assert.ok(zoomedIn > 100, `Ctrl/⌘ + left the zoom at ${zoomedIn} %`);
  await page.keyboard.press('ControlOrMeta+-');
  await page.keyboard.press('ControlOrMeta+-');
  assert.ok(await percent() < 100, 'Ctrl/⌘ − did not zoom out');
  assert.equal(await page.evaluate(() => window.devicePixelRatio), pageZoom, 'the browser zoomed the page');
  // With nothing chosen the arrows move the board by 50 screen pixels, with Shift by 250.
  await page.keyboard.press('ControlOrMeta+0');
  const [x0, y0] = await view();
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('Shift+ArrowDown');
  const [x1, y1] = await view();
  assert.deepEqual([Math.round(x1 - x0), Math.round(y1 - y0)], [50, 250], 'the arrows did not move the board');
  // Shift+2 fits the chosen note, Shift+1 the whole board.
  await page.keyboard.press('Tab');
  await page.keyboard.press('Shift+Digit2');
  const [, , w2] = await view();
  await page.keyboard.press('Shift+Digit1');
  const [, , w1] = await view();
  assert.ok(w2 < w1, `Shift+2 showed ${w2} board units across, Shift+1 ${w1}: the note is not fitted closer than the board`);
  // Alt+arrows resize the chosen note by 10, with Shift by 50; the board saves the size.
  const size = () => canvas.locator('g.sticky > path').first().evaluate((path) => { const b = path.getBBox(); return [Math.round(b.width), Math.round(b.height)]; });
  const before = await size();
  await page.keyboard.press('Alt+ArrowRight');
  await page.keyboard.press('Alt+Shift+ArrowDown');
  assert.deepEqual(await size(), [before[0] + 10, before[1] + 50], 'Alt+arrows did not resize the note');
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  const note = saved.at(-1)?.elements?.find((e) => e.id === 's1') ?? {};
  assert.deepEqual([note.width, note.height], [190, 200], 'the save does not carry the new size');
  // Shift+F10 and the context-menu key open the chosen object's menu.
  for (const key of ['Shift+F10', 'ContextMenu']) {
    await page.keyboard.press(key);
    const menu = page.getByRole('menu', { name: 'Sticky note' });
    await menu.waitFor({ timeout: 5_000 });
    await page.keyboard.press('Escape');
    await menu.waitFor({ state: 'detached', timeout: 5_000 });
  }
  assert.deepEqual(failures, []);
});

test('chromium: Ctrl or ⌘ with Shift+L locks the chosen and unlocks it; the lock is marked and saved (§11.4, W-10)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await canvas.focus();
  await page.keyboard.press('Tab');
  await page.keyboard.press('ControlOrMeta+Shift+L');
  await canvas.getByRole('img', { name: 'Locked' }).waitFor({ timeout: 5_000 });
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  assert.equal(saved.at(-1).elements.find((e) => e.id === 's1')?.locked, true, 'the save does not carry the lock');
  // The locked bar's word says what the key does next.
  assert.equal(await page.locator('[data-board-bar]').getByRole('button', { name: 'Unlock' }).getAttribute('aria-keyshortcuts'), 'Meta+Shift+L Control+Shift+L');
  await page.keyboard.press('ControlOrMeta+Shift+L');
  await canvas.getByRole('img', { name: 'Locked' }).waitFor({ state: 'detached', timeout: 5_000 });
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && (response.request().postData() ?? '').includes('"s1"') && !(response.request().postData() ?? '').includes('"locked":true'), { timeout: 10_000 });
  assert.deepEqual(failures, []);
});

test('chromium: before the live document arrives a writer\'s board stays the saved scene and takes no change, and its menu says why; once it arrives the lock key locks and the save holds it (§3, §11.4)', async (t) => {
  const browser = await sharedChromium(t);
  let release = () => {};
  const held = new Promise((resolve) => { release = resolve; });
  const { page, context, failures, saved } = await open(browser, { held });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const drawn = () => canvas.locator('g.object').evaluateAll((all) => all.map((g) => g.getAttribute('data-id')));
  const status = page.locator('[data-board-status]').first();
  assert.match(await status.textContent(), /Connecting/u);
  assert.deepEqual(await drawn(), ['s1', 't1']);
  await canvas.focus();
  await page.keyboard.press('Tab');
  await canvas.locator('g.object.chosen[data-id=s1]').waitFor({ timeout: 5_000 });
  const before = await canvas.locator('g.object[data-id=s1]').boundingBox();

  // The lock key, an arrow, Delete, N and a paste: each does nothing, and the saved scene stays drawn.
  await page.keyboard.press('ControlOrMeta+Shift+L');
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('Delete');
  await page.keyboard.press('n');
  await page.evaluate(() => {
    const transfer = new DataTransfer();
    transfer.setData('text/plain', 'Pasted early');
    window.dispatchEvent(new ClipboardEvent('paste', { clipboardData: transfer, bubbles: true, cancelable: true }));
  });
  assert.deepEqual(await drawn(), ['s1', 't1'], 'an act before the live document changed the board or hid the saved scene');
  assert.equal(await canvas.getByRole('img', { name: 'Locked' }).count(), 0, 'the lock key locked before the live document arrived');
  assert.deepEqual(await canvas.locator('g.object[data-id=s1]').boundingBox(), before, 'the arrow moved the note');
  assert.equal(await page.getByRole('textbox', { name: 'Words' }).count(), 0, 'N opened a field');
  assert.match(await status.textContent(), /Connecting/u);

  // The object's menu says why a change waits, once, in its first row.
  await canvas.focus();
  await page.keyboard.press('Shift+F10');
  const lock = page.getByRole('menu').getByRole('menuitem', { name: /Lock in place/u });
  await lock.waitFor({ timeout: 5_000 });
  assert.equal(await lock.getAttribute('aria-disabled'), 'true');
  assert.match(await page.getByRole('menu').getByRole('menuitem').first().textContent(), /Connecting…/u);
  assert.doesNotMatch(await lock.textContent(), /Connecting…/u);
  await page.keyboard.press('Escape');
  await page.getByRole('menu').waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(saved.length, 0, 'a save left before the live document arrived');

  // The live document arrives: the same key locks, and the save holds the lock and nothing of before.
  release();
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  await canvas.focus();
  if (await canvas.locator('g.object.chosen[data-id=s1]').count() === 0) await page.keyboard.press('Tab');
  await page.keyboard.press('ControlOrMeta+Shift+L');
  await canvas.getByRole('img', { name: 'Locked' }).waitFor({ timeout: 5_000 });
  await page.waitForResponse((response) => response.request().method() === 'PATCH' && (response.request().postData() ?? '').includes('"locked":true'), { timeout: 10_000 });
  const kept = saved.at(-1).elements;
  assert.deepEqual(kept.map((e) => e.id).sort(), ['s1', 't1'], 'the save holds an object put before the live document arrived');
  assert.equal(kept.find((e) => e.id === 's1')?.locked, true);
  assert.equal(kept.find((e) => e.id === 's1')?.x, 0, 'the save holds the arrow\'s move from before');
  assert.deepEqual(failures, []);
});

test('chromium: a writer\'s board that cannot connect says why a change waits in the title\'s words: not connected (§3)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, saved } = await open(browser, { held: 'down' });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Not connected'), null, { timeout: 10_000 });
  await canvas.focus();
  await page.keyboard.press('Tab');
  await canvas.locator('g.object.chosen[data-id=s1]').waitFor({ timeout: 5_000 });
  await page.keyboard.press('Shift+F10');
  const menu = page.getByRole('menu');
  await menu.getByRole('menuitem', { name: /Lock in place/u }).waitFor({ timeout: 5_000 });
  assert.equal((await menu.getByRole('menuitem').first().textContent()).trim(), 'Not connected – trying again.', 'the menu does not give the title\'s reason');
  assert.equal(await menu.getByText('Connecting…').count(), 0, 'the menu says it connects while the title says it is not connected');
  await page.keyboard.press('Escape');
  assert.equal(saved.length, 0);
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
  // the page's (the conflicts table).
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

// A table's cell keys (§7.3, §11.4): Enter on the chosen table chooses its first cell; the arrows
// go to the next, Shift stretches a range, Delete empties it, Enter and a typed character edit, Tab
// writes and goes on, Escape goes back; Alt with ← or → sizes the column by 8, with Shift by 40,
// Alt with ↑ or ↓ does nothing; no other key acts on a chosen cell.
const TABLE = {
  id: 'tb', kind: 'TABLE', x: 0, y: 220, width: 480, height: 103, rows: 3, cols: 3, col_widths: [160, 160, 160],
  cells: [['Was', 'Wer', 'Bis'], ['Review', 'Jana', 'Fr'], ['', '', '']],
};
test('chromium: the keys of a chosen table cell do their acts and no other key acts on it (§7.3, §11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: [ELEMENTS[0], TABLE] });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const cells = () => canvas.locator('[data-board-cells]').getAttribute('data-board-cells', { timeout: 5_000 });
  const tableSaved = (accepts) => page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID)
    && accepts((request.postDataJSON().elements ?? []).find((e) => e.id === 'tb')), { timeout: 15_000 });
  await canvas.focus();
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab');
  assert.equal(await canvas.locator('g.object.chosen').getAttribute('data-id'), 'tb');
  await page.keyboard.press('Enter');
  assert.equal(await cells(), '0:0-0:0', 'Enter on a chosen table does not choose its first cell');
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('ArrowDown');
  assert.equal(await cells(), '1:1-1:1');
  await page.keyboard.press('Shift+ArrowRight');
  assert.equal(await cells(), '1:1-1:2', 'Shift+→ does not stretch the range');
  let saving = tableSaved((tb) => tb?.cells?.[1]?.[1] === '' && tb.cells[1][2] === '');
  await page.keyboard.press('Delete');
  assert.equal((await saving).postDataJSON().elements.find((e) => e.id === 'tb').cells[1][0], 'Review', 'Delete emptied more than the range');
  // An arrow ends the range at the cell the keys moved; a typed character opens the field with it,
  // Tab writes it and goes to the next cell's field.
  await page.keyboard.press('ArrowLeft');
  assert.equal(await cells(), '1:1-1:1');
  saving = tableSaved((tb) => tb?.cells?.[1]?.[1] === 'Ole' && tb.cells[1][2] === 'Mo');
  await page.keyboard.type('Ole', { delay: 0 });
  await page.keyboard.press('Tab');
  await page.keyboard.type('Mo', { delay: 0 });
  await page.keyboard.press('Escape');
  await saving;
  assert.equal(await cells(), '1:2-1:2', 'Escape in the field does not choose its cell');
  // Shift+Tab goes back; Escape returns to the table.
  await page.keyboard.press('Shift+Tab');
  assert.equal(await cells(), '1:1-1:1');
  // The column's width: Alt+→ by 8, Alt+Shift+← by 40.
  saving = tableSaved((tb) => tb?.col_widths?.[1] === 168);
  await page.keyboard.press('Alt+ArrowRight');
  await saving;
  saving = tableSaved((tb) => tb?.col_widths?.[1] === 128);
  await page.keyboard.press('Alt+Shift+ArrowLeft');
  const narrowed = (await saving).postDataJSON().elements.find((e) => e.id === 'tb');
  assert.equal(narrowed.width, 160 + 128 + 160);
  // Alt with ↑ or ↓ and every key the cell's row does not hold change nothing and leave the cell chosen.
  const look = () => canvas.locator('g.object.table[data-id="tb"] .table-ground').evaluate((r) => `${r.getAttribute('x')} ${r.getAttribute('y')} ${r.getAttribute('width')} ${r.getAttribute('height')}`);
  const before = { look: await look(), view: await canvas.getAttribute('viewBox'), cells: await cells(), objects: await canvas.locator('g.object').count() };
  for (const key of ['Alt+ArrowUp', 'Alt+ArrowDown', 'Alt+Shift+ArrowUp', 'Alt+Shift+ArrowDown', 'Home', 'End', 'PageDown', 'ControlOrMeta+ArrowRight', 'ControlOrMeta+Shift+a']) {
    await page.keyboard.press(key);
    assert.equal(await page.locator('[data-board-field]').count(), 0, `${key} opened the cell's field`);
    assert.equal(await page.getByRole('menu').count(), 0, `${key} opened a menu`);
  }
  assert.deepEqual({ look: await look(), view: await canvas.getAttribute('viewBox'), cells: await cells(), objects: await canvas.locator('g.object').count() }, before);
  await page.keyboard.press('Escape');
  assert.equal(await canvas.locator('[data-board-cells]').count(), 0, 'Escape does not go back to the table');
  assert.equal(await canvas.locator('g.object.chosen').getAttribute('data-id'), 'tb');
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

test('chromium: Tab to an object under the dock moves the board so the object lies in the room, under no island (§13 2.4.11)', async (t) => {
  const browser = await sharedChromium(t);
  const under = { id: 's2', kind: 'STICKY', x: 0, y: 260, width: 180, height: 150, text: 'Under the dock', color_token: 'amber' };
  const { page, context, failures } = await open(browser, { elements: [...ELEMENTS, under] });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const note = canvas.locator('g.object', { hasText: 'Under the dock' });
  const dock = await page.getByRole('toolbar', { name: 'Drawing tools' }).boundingBox();
  // The wheel moves the board until the note's top stands inside the dock's band.
  const before = await note.boundingBox();
  const area = await canvas.boundingBox();
  await page.mouse.move(area.x + 40, area.y + area.height / 2);
  await page.mouse.wheel(0, before.y - (dock.y + 8));
  await page.waitForFunction(([y]) => {
    const box = [...document.querySelectorAll('svg[role=application] g.object')].find((g) => g.textContent.includes('Under the dock'))?.getBoundingClientRect();
    return box && Math.abs(box.y - y) < 2;
  }, [dock.y + 8], { timeout: 5_000 });
  await canvas.focus();
  for (let i = 0; i < 3; i += 1) await page.keyboard.press('Tab');
  assert.equal(await canvas.locator('g.chosen').textContent(), 'Under the dock', 'Tab did not reach the note');
  const shown = await note.boundingBox();
  const title = await page.locator('[data-board-island=title]').boundingBox();
  assert.ok(shown.y + shown.height <= dock.y, `the note still lies under the dock: its foot ${shown.y + shown.height}, the dock's top ${dock.y}`);
  assert.ok(shown.y >= title.y + title.height, 'the note lies under the title island');
  // With the comments' pane open, Tab to a note under it moves the board so the note stands beside it.
  await page.locator('[data-board-sheet=comments]').click();
  const side = await page.locator('[data-board-side]').boundingBox();
  const first = canvas.locator('g.object', { hasText: 'Pairing worked' });
  const at = await first.boundingBox();
  await page.mouse.move(area.x + 40, area.y + area.height / 2);
  await page.mouse.wheel(at.x - (side.x + 20), 0);
  await page.waitForFunction(([x]) => {
    const b = [...document.querySelectorAll('svg[role=application] g.object')].find((g) => g.textContent.includes('Pairing worked'))?.getBoundingClientRect();
    return b && b.x > x;
  }, [side.x], { timeout: 5_000 });
  await canvas.focus();
  await page.keyboard.press('Escape');
  await page.keyboard.press('Tab');
  assert.equal(await canvas.locator('g.chosen').textContent(), 'Pairing worked', 'Tab did not reach the first note');
  const beside = await first.boundingBox();
  assert.ok(beside.x + beside.width <= side.x, `the note still lies under the pane: its end ${beside.x + beside.width}, the pane's start ${side.x}`);
  assert.deepEqual(failures, []);
});

test('chromium: Ctrl/⌘ D on a note at the room\'s edge moves the board as little as shows the copy, at the same zoom (§8.1)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const area = await canvas.boundingBox();
  const note = canvas.locator('g.object', { hasText: 'Pairing worked' });
  // The wheel moves the board until the note's end stands 10 pixels inside the board's.
  const before = await note.boundingBox();
  const end = area.x + area.width - 10;
  await page.mouse.move(area.x + 40, area.y + area.height / 2);
  await page.mouse.wheel(before.x + before.width - end, 0);
  await page.waitForFunction((x) => {
    const box = [...document.querySelectorAll('svg[role=application] g.object')].find((g) => g.textContent.includes('Pairing worked'))?.getBoundingClientRect();
    return box && Math.abs(box.right - x) < 2;
  }, end, { timeout: 5_000 });
  const span = async () => (await canvas.getAttribute('viewBox')).split(/\s+/u).map(Number)[2];
  const zoom = await span();
  await note.click();
  await page.keyboard.press('ControlOrMeta+d');
  await page.waitForFunction(() => document.querySelectorAll('svg[role=application] g.object').length === 3, null, { timeout: 5_000 });
  const copy = await canvas.locator('g.object.chosen').boundingBox();
  assert.ok(copy.x + copy.width <= area.x + area.width, `the copy stands past the board's end: its end ${copy.x + copy.width}, the board's ${area.x + area.width}`);
  assert.ok(copy.x >= area.x, `the board moved past the copy's start: ${copy.x}`);
  assert.equal(await span(), zoom, 'the duplicate zoomed the board');
  assert.deepEqual(failures, []);
});

test('chromium: the palette lists the board\'s acts with their keys, and a row runs its act (§11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const zoom = async () => Number((await canvas.getAttribute('viewBox')).split(/\s+/u)[2]);
  const before = await zoom();
  await canvas.focus();
  await page.keyboard.press('ControlOrMeta+k');
  const field = page.getByRole('combobox').first();
  await field.waitFor({ timeout: 5_000 });
  await page.keyboard.type('zoom in');
  const group = page.getByRole('group', { name: 'On this whiteboard' });
  await group.waitFor({ timeout: 5_000 });
  const row = group.getByRole('option', { name: /Zoom in/u });
  assert.equal(await row.getAttribute('aria-keyshortcuts'), 'Meta+Plus Control+Plus');
  assert.equal((await row.locator('kbd').allTextContents()).join(' ').trim(), '⌘ +');
  await row.click();
  await page.waitForFunction((was) => Number(document.querySelector('[role=application]').getAttribute('viewBox').split(/\s+/u)[2]) < was, before, { timeout: 5_000 });
  // With a note chosen, its acts are rows too, the lock among them with its key.
  await canvas.focus();
  await page.keyboard.press('Tab');
  await page.keyboard.press('ControlOrMeta+k');
  await field.waitFor({ timeout: 5_000 });
  await page.keyboard.type('lock');
  const lock = page.getByRole('group', { name: 'On this whiteboard' }).getByRole('option', { name: /Lock in place/u });
  await lock.waitFor({ timeout: 5_000 });
  assert.equal(await lock.getAttribute('aria-keyshortcuts'), 'Meta+Shift+L Control+Shift+L');
  await page.keyboard.press('Escape');
  assert.deepEqual(failures, []);
});

test('chromium: ] and [ order the chosen note past the one it overlaps, Shift to either end; Ctrl or ⌘ G groups and Shift+G ungroups; the board saves each (§11.4)', async (t) => {
  const browser = await sharedChromium(t);
  const stack = [
    { id: 'low', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Under', color_token: 'green' },
    { id: 'high', kind: 'STICKY', x: 90, y: 60, width: 180, height: 150, text: 'Over', color_token: 'amber' },
  ];
  const { page, context, failures, saved } = await open(browser, { elements: stack });
  t.after(() => context.close());
  const canvas = page.getByRole('application');
  const order = () => canvas.locator('g.object.sticky').allTextContents().then((all) => all.map((each) => each.trim()));
  const savedOrder = () => saved.at(-1).elements.map((e) => e.id);
  const patched = () => page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith(BOARD_ID), { timeout: 10_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 5_000 });
  await canvas.focus();
  await page.keyboard.press('Tab');
  assert.deepEqual(await order(), ['Under', 'Over']);
  await page.keyboard.press(']');
  assert.deepEqual(await order(), ['Over', 'Under'], '] did not bring the note one layer forward');
  await patched();
  assert.deepEqual(savedOrder(), ['high', 'low'], 'the save is not in the new order');
  await page.keyboard.press('[');
  assert.deepEqual(await order(), ['Under', 'Over'], '[ did not take the note one layer back');
  await page.keyboard.press('Shift+]');
  assert.deepEqual(await order(), ['Over', 'Under'], 'Shift+] did not bring it to the front');
  await page.keyboard.press('Shift+[');
  assert.deepEqual(await order(), ['Under', 'Over'], 'Shift+[ did not take it to the back');
  // Ctrl or ⌘ [ is the sidebar's: it does not order the board.
  await page.keyboard.press('Control+[');
  assert.deepEqual(await order(), ['Under', 'Over']);
  await patched();
  assert.deepEqual(savedOrder(), ['low', 'high']);

  await page.keyboard.press('ControlOrMeta+a');
  await page.keyboard.press('ControlOrMeta+g');
  await patched();
  const groups = saved.at(-1).elements.map((e) => e.group);
  assert.ok(groups[0] && groups[0] === groups[1], `Ctrl/⌘ G did not group the two: ${groups.join(', ')}`);
  await page.keyboard.press('ControlOrMeta+Shift+g');
  await patched();
  assert.deepEqual(saved.at(-1).elements.map((e) => e.group ?? null), [null, null], 'Ctrl/⌘ Shift+G did not undo the group');
  assert.deepEqual(failures, []);
});

// One act's keys are drawn one way in every menu: its first way, key by key, as the object's menu
// draws them (`objectacts.ts` keys). The board's menu takes the same keys for its view rows.
test('chromium: the zoom\'s menu draws an act\'s keys one way, as the object\'s menu does', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser);
  t.after(() => context.close());
  await page.getByRole('button', { name: /^Zoom: / }).click();
  const zoomIn = page.getByRole('menu', { name: 'Zoom' }).getByRole('menuitem', { name: /^Zoom in/u });
  await zoomIn.waitFor({ timeout: 5_000 });
  assert.equal((await zoomIn.innerText()).includes('Ctrl'), false, `the zoom row draws two ways: ${await zoomIn.innerText()}`);
  assert.match(await zoomIn.innerText(), /⌘/u, 'the zoom row draws no key');
  assert.deepEqual(failures, []);
});

// The canvas's description names the keys for each person, and how to move around for the device:
// a reader's names Tab and Enter, a finger's speaks of no scrolling and no Ctrl or ⌘.
test('chromium: a reader\'s canvas description names the keys a reader has; a touch screen\'s names no mouse or Ctrl (§13 4.1.2)', async (t) => {
  const browser = await sharedChromium(t);
  const described = (page) => page.getByRole('application').evaluate((svg) => document.getElementById(svg.getAttribute('aria-describedby'))?.textContent ?? '');
  const reader = await open(browser, { writable: false });
  t.after(() => reader.context.close());
  const read = await described(reader.page);
  assert.match(read, /^Tab walks the objects/u, `a reader's description names no keys: ${read}`);
  assert.match(read, /Enter opens a card, a file or a web link/u);
  assert.match(read, /hold Ctrl or ⌘ and scroll to zoom\.$/u);
  const touch = await open(browser, { hasTouch: true });
  t.after(() => touch.context.close());
  const said = await described(touch.page);
  assert.match(said, /^Tab walks the objects/u);
  assert.equal(/scroll|Ctrl/u.test(said), false, `a touch screen's description speaks of the mouse: ${said}`);
  assert.deepEqual([...reader.failures, ...touch.failures], []);
});
