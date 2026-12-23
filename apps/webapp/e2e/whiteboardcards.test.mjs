// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Cards of an entry, a page and a board (UC-CNV-02 checks 2, 3, 10, 11, 12 and 13): a page's card with its
// icon and title, a board's with its title and how many objects it holds and no frame's name, each
// leading where it names; *Page or whiteboard* from *Insert*; a Hubtask address pasted alone made its
// card; several entries put at once side by side; *Make it a dependency* between two entry cards,
// made and undone, offered to nobody who may not change the start entry, a refusal said in words;
// the entry card's key opening it, by a press or by Enter on its focused link; a board of more cards
// than one resolve takes; an address naming a frame. A comment rewritten in
// place by its author, a person it names kept (UC-CNV-09 check 8); a thread asked for by the address
// shown above a phone's sheet, or said not to be found. The comments pane as scene comments draws
// it: open or resolved, only to me, each thread headed by its object's words unless covered. A
// version looked at before it is brought back (UC-CNV-06 check 6).
//
// The realtime socket is played by the test: an empty drawing and its state vector, so a writer
// turns live and seeds the saved objects. Chromium only: what this asserts is the rendered board.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, COLLECTION, HUB, INVITED, ITEMS, MANIFEST, OTHER, modulesAt, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000c0a1';
const PAGE_ID = '01a0e2e0-0000-7000-8000-00000000c0a2';
const OTHER_BOARD = '01a0e2e0-0000-7000-8000-00000000c0a3';
const START = '01a0e2e0-0000-7000-8000-00000000c0e1';
const END = '01a0e2e0-0000-7000-8000-00000000c0e2';
const LINK_ID = '01a0e2e0-0000-7000-8000-00000000c011';

const board = (elements, writable = true) => ({
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background: 'DOTS', background_color: 'DEFAULT', element_count: elements.length, elements, writable, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(elements).length, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
});
// As the server answers an entry: its collection, no hub (`ReferenceTarget.hub_id` is a page's, a board's, ...).
const entryTarget = (id, key, title) => ({
  kind: 'ENTRY', id, anchor: null, available: true, title, key, number: 1, level: 'TASK', entry_type: 'task', completed: false,
  archived: false, collection_id: COLLECTION.id, assignee_id: null, status_name: 'To do', status_category: 'TODO', start_at: null, due_at: null,
});
const TARGETS = [
  { kind: 'PAGE', id: PAGE_ID, anchor: null, available: true, title: 'Team rituals', icon: null, hub_id: HUB.id },
  { kind: 'WHITEBOARD', id: OTHER_BOARD, anchor: null, available: true, title: 'Roadmap 2027', element_count: 38, hub_id: HUB.id },
  entryTarget(START, 'TAMA-31', 'Move the UI tests to quarantine'),
  entryTarget(END, 'TAMA-10', 'Offline orders'),
];

// The server's hand-out of a document it holds nothing of: an empty update, then its empty state
// vector, which a writer answers and so turns live, seeding the saved scene.
const EMPTY_DRAWING = [Buffer.from([0, 1, 2, 0, 0]), Buffer.from([0, 0, 1, 0])];

async function open(browser, { elements, writable = true, width = 1280, height = 860, comments = [], versions = [], path = `/whiteboards/${BOARD_ID}`, targets = TARGETS, privateHub = false, failComments = false, connecting = false, resolving, unlisted = false, holdFonts, nameless = [], batch = false, pages }) {
  const { page, context, failures } = await signedIn(browser, width, height);
  if (holdFonts) await context.route(/\.woff2$/u, (route) => (holdFonts.isOpen ? route.fallback() : holdFonts.held.push(route)));
  // Connecting: the socket opens and the server hands nothing out, so the board stays read from its saved scene.
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => { if (!connecting) for (const message of EMPTY_DRAWING) ws.send(message); });
  const asked = [];
  /** Every request to the API, by its path, in the order asked. */
  const requested = [];
  /** The identifiers of each batch read of names, in the order asked. */
  const resolved = [];
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const request = route.request();
    const at = new URL(request.url()).pathname;
    requested.push(at);
    if (at.endsWith(`/whiteboards/${BOARD_ID}`) && request.method() === 'PATCH') return route.fulfill({ json: board(request.postDataJSON().elements ?? elements, writable) });
    if (at.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: board(elements, writable) });
    // The hub's pages, from the first read: the navigation reads them as the board opens.
    if (pages && at.endsWith(`/hubs/${HUB.id}/pages`) && request.method() === 'GET') return route.fulfill({ json: { data: pages } });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`) && request.method() === 'POST') {
      const made = { ...comment(`01a0e2e0-0000-7000-8000-00000000c0d${comments.length}`), element_id: null, ...request.postDataJSON() };
      comments.push(made);
      return route.fulfill({ status: 201, json: made });
    }
    // The read fails on the network: the contract declares no server failure for it.
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`) && failComments) return route.abort('internetdisconnected');
    if (at.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: comments } });
    if (at.endsWith(`/whiteboards/${BOARD_ID}/versions`)) return route.fulfill({ json: { data: versions.map(({ elements: _, ...each }) => each) } });
    const versioned = new RegExp(`/whiteboards/${BOARD_ID}/versions/(\\d+)$`).exec(at);
    if (versioned && request.method() === 'PATCH') return route.fulfill({ json: { seq: Number(versioned[1]), name: request.postDataJSON().name } });
    if (versioned) return route.fulfill({ json: versions.find((each) => each.seq === Number(versioned[1])) });
    const rewritten = /\/whiteboard-comments\/([^/]+)$/.exec(at);
    if (rewritten && request.method() === 'PATCH') {
      const at0 = comments.findIndex((each) => each.id === rewritten[1]);
      comments[at0] = { ...comments[at0], ...request.postDataJSON(), edited_at: '2026-12-05T10:12:00Z', version: comments[at0].version + 1 };
      return route.fulfill({ json: comments[at0] });
    }
    if (at.endsWith('/references:resolve')) {
      const refs = request.postDataJSON().references;
      // A walk may hold or fail a request of its own.
      if (resolving?.(route, refs)) return undefined;
      asked.push(refs);
      // Every reference answered, in the order asked; one the reader may not see as out of reach.
      return route.fulfill({ json: { data: refs.map((ref) => targets.find((target) => ref.id === target.id && ref.kind === target.kind) ?? { kind: ref.kind, id: ref.id, anchor: null, available: false }) } });
    }
    if (at.endsWith('/api/v1/search')) return route.fulfill({ json: { data: ITEMS.slice(0, 3), page: { next_cursor: null, has_more: false } } });
    if (at.endsWith(`/items/${START}/links`) && request.method() === 'POST') return route.fulfill({ status: 201, json: { id: LINK_ID, type: 'blocks', source_id: START, target_id: END, created_at: '2026-12-05T09:00:00Z' } });
    if (at.endsWith(`/links/${LINK_ID}`) && request.method() === 'DELETE') return route.fulfill({ status: 204 });
    // A private hub the reader holds only a viewer's role on, whatever the workspace grants them.
    if (privateHub && at.endsWith('/containers') && new URL(request.url()).searchParams.get('type') === 'HUB') return route.fulfill({ json: { data: [{ ...HUB, private: true }], page: { next_cursor: null, has_more: false } } });
    if (privateHub && at.endsWith('/memberships') && new URL(request.url()).searchParams.get('scope_type') === 'HUB') {
      return route.fulfill({ json: { data: [{ id: '01a0e2e0-0000-7000-8000-00000000c0b2', scope_type: 'HUB', scope_id: HUB.id, account_id: ACCOUNT.id, role: 'VIEWER' }], page: { next_cursor: null, has_more: false }, grantable_roles: [] } });
    }
    // The start entry's collection in none of the app's lists: only its own read names its hub.
    if (unlisted && at.endsWith('/containers') && new URL(request.url()).searchParams.get('parent_id') === HUB.id) return route.fulfill({ json: { data: [], page: { next_cursor: null, has_more: false } } });
    if (unlisted && at.endsWith(`/containers/${COLLECTION.id}`)) return route.fulfill({ json: COLLECTION });
    if (at.endsWith('/meta/capabilities')) return route.fulfill({ json: { ...MANIFEST, modules_on: [...(MANIFEST.modules_on ?? []), 'WHITEBOARD'] } });
    if (/\/containers\/[^/]+\/modules$/.test(at)) return route.fulfill({ json: modulesAt([...(MANIFEST.modules_on ?? []), 'WHITEBOARD']) });
    // The batch read of names as the contract has it: the accounts found, as another member sees
    // them; a list holding an identifier that is no UUID is refused whole, as the server does.
    if (batch && at.endsWith('/accounts:resolve')) {
      const { ids } = request.postDataJSON();
      resolved.push(ids);
      if (ids.some((id) => !/^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/u.test(id))) {
        return route.fulfill({ status: 400, contentType: 'application/problem+json', body: JSON.stringify({ status: 400, code: 'malformed_request' }) });
      }
      const found = [ACCOUNT, OTHER, INVITED].filter((each) => ids.includes(each.id));
      return route.fulfill({ json: { data: found.map(({ id, kind, display_name, status }) => ({ id, kind, display_name, status })) } });
    }
    // A person this device cannot name: the read of their account fails on the network, as offline.
    if (nameless.some((id) => at.endsWith(`/accounts/${id}`))) return route.abort('internetdisconnected');
    return stub(route);
  });
  /** Every request whose answer the page has read whole, by its URL, from the first. */
  const finished = [];
  page.on('requestfinished', (request) => finished.push(new URL(request.url())));
  await page.goto(`${served.origin}${path}`);
  const canvas = page.getByRole('application');
  await canvas.locator('[data-id]').first().waitFor({ timeout: 20_000 });
  // Before its live document arrives a writer's board takes no change: a person acts once it says it is saved.
  if (writable && !connecting) await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  return { page, context, failures, canvas, asked, comments, requested, resolved, finished };
}

/** Where a board point is on the screen, read from the canvas's viewBox. */
async function screenOf(page, x, y) {
  const canvas = page.getByRole('application');
  const [vx, vy, vw, vh] = (await canvas.getAttribute('viewBox')).split(/\s+/).map(Number);
  const area = await canvas.boundingBox();
  return { x: area.x + ((x - vx) / vw) * area.width, y: area.y + ((y - vy) / vh) * area.height };
}

function saveWhere(page, accepts) {
  return page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(BOARD_ID) && accepts(request.postDataJSON().elements ?? []), { timeout: 15_000 });
}

/** A hub's page as `GET /hubs/{hubId}/pages` answers it, every member the contract requires. */
const pageRow = (id, title, extra = {}) => ({
  id, hub_id: HUB.id, parent_id: null, title, icon: null, position: 'a0', template: false, content_language: null, owner_id: null,
  verified_until: null, verified_at: null, verified_by: null, due_for_review: false, archived: false, restricted: false, daily_for: null,
  trashed_at: null, created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
  ...extra,
});

const CARDS = [
  { id: 'p1', kind: 'CARD', x: 0, y: 0, width: 260, height: 52, target: { kind: 'PAGE', id: PAGE_ID } },
  { id: 'b1', kind: 'CARD', x: 320, y: 0, width: 260, height: 76, target: { kind: 'WHITEBOARD', id: OTHER_BOARD, anchor: 'q1' } },
];

test('chromium: a page\'s card shows its title and a board\'s its title and how many objects it holds, no frame\'s name; each leads where it names (UC-CNV-02 check 10)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas, asked } = await open(browser, { elements: CARDS });
  t.after(() => context.close());
  const pageCard = canvas.locator('g.card[data-id=p1]');
  const boardCard = canvas.locator('g.card[data-id=b1]');
  await boardCard.locator('text.count').waitFor({ timeout: 10_000 });
  assert.deepEqual(asked.flat().map((ref) => ref.kind).sort(), ['PAGE', 'WHITEBOARD'], 'the cards were not resolved by their kinds');
  assert.equal((await pageCard.locator('text.title').textContent()).trim(), 'Team rituals');
  assert.equal(await pageCard.locator('text.count').count(), 0, 'a page\'s card counts objects');
  assert.equal((await boardCard.locator('text.title').textContent()).trim(), 'Roadmap 2027');
  assert.equal((await boardCard.locator('text.count').textContent()).trim(), '38 objects');
  assert.doesNotMatch(await boardCard.textContent(), /q1/u, 'the board\'s card names a frame');
  assert.equal(await pageCard.getByRole('link', { name: 'Open “Team rituals”' }).getAttribute('href'), `/pages/${PAGE_ID}`);
  assert.equal(await boardCard.getByRole('link', { name: 'Open “Roadmap 2027”' }).getAttribute('href'), `/whiteboards/${OTHER_BOARD}#q1`);
  // The open mark takes a click: it leads to the board on its frame.
  await boardCard.getByRole('link', { name: 'Open “Roadmap 2027”' }).click();
  await page.waitForFunction((path) => location.pathname + location.hash === path, `/whiteboards/${OTHER_BOARD}#q1`, { timeout: 10_000 });
  assert.deepEqual(failures, []);
});

test('chromium: a card of an entry in the trash says *In the trash*, with no title, to a reader of its place; one out of reach says it is not available (scene live-trashed-card)', async (t) => {
  const browser = await sharedChromium(t);
  const trashed = '01a0e2e0-0000-7000-8000-00000000c0f1';
  const hidden = '01a0e2e0-0000-7000-8000-00000000c0f2';
  const elements = [
    { id: 't1', kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: trashed } },
    { id: 'h1', kind: 'CARD', x: 320, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: hidden } },
  ];
  // As the server answers: the trashed entry its address and the reason alone, the other its address.
  const targets = [{ kind: 'ENTRY', id: trashed, anchor: null, available: false, unavailable_reason: 'TRASHED' }];
  const { page, context, failures, canvas } = await open(browser, { elements, targets });
  t.after(() => context.close());
  const trashedCard = canvas.locator('g.card[data-id=t1]');
  const hiddenCard = canvas.locator('g.card[data-id=h1]');
  // The words drawn on the card; its title element says them too, as its name.
  await trashedCard.locator('text.words', { hasText: 'In the trash' }).waitFor({ timeout: 10_000 });
  assert.equal(await trashedCard.getAttribute('data-card-reach'), 'trashed');
  assert.equal((await trashedCard.locator('title').textContent()).trim(), 'In the trash', 'the card\'s name does not say it is in the trash');
  assert.equal(await trashedCard.getByText('Not available to you').count(), 0);
  assert.equal(await trashedCard.locator('.open-key').count(), 0, 'a trashed card opens its entry');
  assert.equal(await hiddenCard.getByText('Not available to you').count(), 1);
  assert.equal(await hiddenCard.getByText('In the trash').count(), 0, 'a card out of reach says it is in the trash');
  // The list a keyboard and a screen reader use says the same of each card (clients.md).
  await page.locator('[data-board-menu]').click();
  await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem', { name: 'Show as a list' }).click();
  const list = page.locator('[data-board-list]');
  await list.waitFor({ timeout: 5_000 });
  const rows = (await list.locator('.words').allTextContents()).map((each) => each.trim());
  assert.ok(rows.includes('In the trash'), `the list says ${JSON.stringify(rows)} of the trashed card`);
  assert.ok(rows.includes('Not available to you'), `the list says ${JSON.stringify(rows)} of the card out of reach`);
  assert.deepEqual(failures, []);
});

test('chromium: a card\'s open mark opens in a new tab with Ctrl or ⌘ (D-39), and a web link\'s ↗ opens on a plain click as a card\'s mark does', async (t) => {
  const browser = await sharedChromium(t);
  const elements = [...CARDS, { id: 'l1', kind: 'LINK', x: 0, y: 200, width: 260, height: 64, url: 'https://example.org/plan' }];
  const { page, context, failures, canvas } = await open(browser, { elements });
  t.after(() => context.close());
  const boardCard = canvas.locator('g.card[data-id=b1]');
  await boardCard.locator('text.count').waitFor({ timeout: 10_000 });
  await context.route('https://example.org/**', (route) => route.fulfill({ contentType: 'text/html', body: '<title>plan</title>' }));
  const at = page.url();
  const opened = context.waitForEvent('page');
  await boardCard.getByRole('link', { name: 'Open “Roadmap 2027”' }).click({ modifiers: ['ControlOrMeta'] });
  const tab = await opened;
  await tab.waitForLoadState();
  assert.equal(new URL(tab.url()).pathname + new URL(tab.url()).hash, `/whiteboards/${OTHER_BOARD}#q1`, 'Ctrl or ⌘ on the mark did not open the board in a new tab');
  assert.equal(page.url(), at, 'the board left its own tab');
  await tab.close();
  const out = context.waitForEvent('page');
  await canvas.getByRole('link', { name: 'Open example.org in a new tab' }).click();
  const outside = await out;
  assert.equal(outside.url(), 'https://example.org/plan', 'a plain click on ↗ opened nothing');
  await outside.close();
  assert.equal(page.url(), at);
  assert.deepEqual(failures, []);
});

test('chromium: Shift and a click on a card\'s open mark, an entry\'s key or a page\'s mark, add the card to the choice and open nothing, as on a web link\'s ↗', async (t) => {
  const browser = await sharedChromium(t);
  const elements = [...CARDS, { id: 'e1', kind: 'CARD', x: 0, y: 120, width: 260, height: 112, target: { kind: 'ENTRY', id: START } }];
  const { page, context, failures, canvas } = await open(browser, { elements });
  t.after(() => context.close());
  await canvas.locator('g.card[data-id=b1] text.count').waitFor({ timeout: 10_000 });
  const at = page.url();
  let opened = 0;
  context.on('page', () => { opened += 1; });
  // The page's card first: the bar of a chosen card stands above it and would cover the one above.
  await canvas.locator('g.card[data-id=p1]').getByRole('link', { name: 'Open “Team rituals”' }).click({ modifiers: ['Shift'] });
  await canvas.locator('g.card.chosen[data-id=p1]').waitFor({ timeout: 5_000 });
  await canvas.locator('g.card[data-id=e1]').getByRole('link', { name: 'Open “Move the UI tests to quarantine”' }).click({ modifiers: ['Shift'] });
  await page.getByRole('toolbar', { name: 'Several chosen · 2' }).waitFor({ timeout: 5_000 });
  assert.equal(page.url(), at, 'Shift on the mark left the board');
  assert.equal(opened, 0, 'Shift on the mark opened a tab or a window');
  assert.deepEqual(failures, []);
});

test('chromium: a long title stands in the lines its card holds, the last ended with an ellipsis, and whole in the card\'s title (UC-CNV-02 check 10)', async (t) => {
  const browser = await sharedChromium(t);
  const long = 'Handbook for everyone who joins the platform team this autumn';
  const entryLong = 'Move every flaky interface test of the sign-in flow to the quarantine run before the release';
  const targets = [{ ...TARGETS[0], title: long }, { ...TARGETS[1], title: long }, entryTarget(START, 'TAMA-31', entryLong)];
  const elements = [...CARDS, { id: 'e1', kind: 'CARD', x: 0, y: 120, width: 260, height: 112, target: { kind: 'ENTRY', id: START } }];
  const { context, failures, canvas } = await open(browser, { elements, targets });
  t.after(() => context.close());
  await canvas.locator('g.card[data-id=b1] text.count').waitFor({ timeout: 10_000 });
  for (const [id, most] of [['p1', 1], ['b1', 1], ['e1', 2]]) {
    const card = canvas.locator(`g.card[data-id=${id}]`);
    const rows = await card.locator('text.words').allTextContents();
    assert.equal(rows.length, most, `card ${id} draws ${rows.length} lines of its title`);
    assert.match(rows.at(-1), /…$/u, `card ${id} cuts its title without an ellipsis`);
    // Every line inside the card's box.
    const [outline, words] = [await card.locator('path').first().boundingBox(), await card.locator('text.words').evaluateAll((all) => all.map((each) => each.getBoundingClientRect().right))];
    for (const right of words) assert.ok(right <= outline.x + outline.width, `card ${id} draws words outside its box`);
    assert.equal(await card.locator(':scope > title').textContent(), id === 'e1' ? entryLong : long);
  }
  assert.deepEqual(failures, []);
});

test('chromium: the list view names each card by its kind: an entry\'s, a page\'s or a whiteboard\'s', async (t) => {
  const browser = await sharedChromium(t);
  const elements = [...CARDS, { id: 'e1', kind: 'CARD', x: 0, y: 120, width: 260, height: 112, target: { kind: 'ENTRY', id: START } }];
  const { page, context, failures, canvas } = await open(browser, { elements });
  t.after(() => context.close());
  await canvas.locator('g.card[data-id=b1] text.count').waitFor({ timeout: 10_000 });
  await page.locator('[data-board-menu]').click();
  await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem', { name: 'Show as a list' }).click();
  const list = page.locator('[data-board-list]');
  await list.waitFor({ timeout: 5_000 });
  const kinds = await list.locator('.kind').allTextContents();
  assert.deepEqual(kinds.map((each) => each.trim()).sort(), ['Entry card', 'Page card', 'Whiteboard card']);
  assert.deepEqual(failures, []);
});

for (const width of [1440, 820]) {
  test(`chromium: at ${width} the list starts below the islands, and a long title is cut at the list's edge, whole in its row's title`, async (t) => {
    const browser = await sharedChromium(t);
    const long = 'Check the overview page\'s resizing for screen readers and the focus order across all dialogs before the release';
    const elements = [{ id: 'e1', kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: START } }];
    const { page, context, failures, canvas } = await open(browser, { elements, width, targets: [entryTarget(START, 'TAMA-18', `${long} ${long}`)] });
    t.after(() => context.close());
    await canvas.locator('g.card[data-id=e1] g.state').waitFor({ timeout: 10_000 });
    await page.locator('[data-board-menu]').click();
    await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem', { name: 'Show as a list' }).click();
    const list = page.locator('[data-board-list]');
    await list.locator('h2').first().waitFor({ timeout: 5_000 });
    const at = await page.evaluate(() => {
      const box = (selector) => document.querySelector(selector)?.getBoundingClientRect();
      const words = document.querySelector('[data-board-list] .words');
      return {
        heading: box('[data-board-list] h2').top, islands: Math.max(box('[data-board-island="title"]').bottom, box('[data-board-island="people"]').bottom),
        row: box('[data-board-list] .row').right, list: box('[data-board-list]').right, cut: words.scrollWidth > words.clientWidth, title: words.title,
      };
    });
    assert.ok(at.heading >= at.islands, `the first heading stands under an island: ${JSON.stringify(at)}`);
    assert.ok(at.row <= at.list, `a long title runs past the list's edge: ${JSON.stringify(at)}`);
    assert.ok(at.cut, 'the long title is not cut');
    assert.equal(at.title, `TAMA-18 ${long} ${long}`);
    assert.deepEqual(failures, []);
  });
}

for (const width of [1440, 820]) {
  test(`chromium: at ${width} a kind's name in the list stands on one line beside a long title`, async (t) => {
    const browser = await sharedChromium(t);
    const long = 'Roadmap workshop for the coming financial year with every team and all who hold a stake in it';
    const elements = [
      { id: 'e1', kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: START } },
      { id: 'b1', kind: 'CARD', x: 320, y: 0, width: 260, height: 76, target: { kind: 'WHITEBOARD', id: OTHER_BOARD } },
    ];
    const targets = [entryTarget(START, 'TAMA-18', 'Short'), { ...TARGETS[1], title: long }];
    const { page, context, failures, canvas } = await open(browser, { elements, width, targets });
    t.after(() => context.close());
    await canvas.locator('g.card[data-id=b1] text.count').waitFor({ timeout: 10_000 });
    await page.locator('[data-board-menu]').click();
    await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem', { name: 'Show as a list' }).click();
    const kinds = page.locator('[data-board-list] .kind');
    await kinds.first().waitFor({ timeout: 5_000 });
    const heights = await kinds.evaluateAll((all) => all.map((each) => `${each.textContent.trim()}:${Math.round(each.getBoundingClientRect().height)}`));
    assert.equal(new Set(heights.map((each) => each.split(':')[1])).size, 1, `a kind's name breaks onto two lines: ${heights.join(' ')}`);
    assert.deepEqual(failures, []);
  });
}

test('chromium: the list says a connector as "A → B: label" under its start\'s frame, and an object\'s turn and lock in its row (specification-client §13)', async (t) => {
  const browser = await sharedChromium(t);
  const elements = [
    { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 800, height: 400, text: 'Plan' },
    { id: 's1', kind: 'STICKY', x: 40, y: 40, width: 180, height: 150, text: 'Idea', rotation: 90, locked: true },
    { id: 'e1', kind: 'CARD', x: 400, y: 40, width: 260, height: 112, target: { kind: 'ENTRY', id: START } },
    { id: 'c1', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0, from: 's1', to: 'e1', text: 'leads to' },
  ];
  const { page, context, failures, canvas } = await open(browser, { elements, targets: [entryTarget(START, 'TAMA-18', 'Launch')] });
  t.after(() => context.close());
  await canvas.locator('g.card[data-id=e1]').waitFor({ timeout: 10_000 });
  await page.locator('[data-board-menu]').click();
  await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem', { name: 'Show as a list' }).click();
  const plan = page.getByRole('region', { name: /^Plan/u });
  await plan.waitFor({ timeout: 5_000 });
  const rows = await plan.getByRole('listitem').evaluateAll((all) => all.map((row) => [...row.querySelectorAll('.kind, .words, .meta')].map((each) => each.textContent.trim()).join(' | ')));
  assert.deepEqual(rows, ['Sticky note | Idea | Rotated 90° | Locked', 'Entry card | TAMA-18 Launch', 'Connector | Idea → TAMA-18 Launch: leads to'], `the list's rows: ${rows.join(' / ')}`);
  assert.deepEqual(failures, []);
});

test('chromium: *Page or whiteboard* in *Insert* puts a page\'s card; a Hubtask address pasted alone becomes its card (UC-CNV-02 checks 10 and 11)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Retro', color_token: 'amber' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note], pages: [pageRow(PAGE_ID, 'Team rituals')] });
  t.after(() => context.close());
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: 'Page or whiteboard' }).click();
  const dialog = page.getByRole('dialog', { name: 'Page or whiteboard' });
  await dialog.getByRole('radio', { name: 'Team rituals' }).check();
  const putPage = saveWhere(page, (elements) => elements.some((e) => e.kind === 'CARD' && e.target?.kind === 'PAGE'));
  await dialog.getByRole('button', { name: 'Put it on the whiteboard' }).click();
  const pageCard = (await putPage).postDataJSON().elements.find((e) => e.kind === 'CARD');
  assert.deepEqual(pageCard.target, { kind: 'PAGE', id: PAGE_ID });
  await canvas.locator(`g.card[data-id="${pageCard.id}"] text.title`).filter({ hasText: 'Team rituals' }).waitFor({ timeout: 10_000 });

  // An address on its own, pasted on the board: the board's card, its frame kept as the anchor.
  await canvas.focus();
  const putBoard = saveWhere(page, (elements) => elements.some((e) => e.kind === 'CARD' && e.target?.kind === 'WHITEBOARD'));
  await page.evaluate((address) => {
    const transfer = new DataTransfer();
    transfer.setData('text/plain', address);
    window.dispatchEvent(new ClipboardEvent('paste', { clipboardData: transfer, bubbles: true, cancelable: true }));
  }, `hubtask:whiteboard/${OTHER_BOARD}#q1`);
  const boardCard = (await putBoard).postDataJSON().elements.find((e) => e.kind === 'CARD' && e.target?.kind === 'WHITEBOARD');
  assert.deepEqual(boardCard.target, { kind: 'WHITEBOARD', id: OTHER_BOARD, anchor: 'q1' });
  await canvas.locator(`g.card[data-id="${boardCard.id}"] text.count`).filter({ hasText: '38 objects' }).waitFor({ timeout: 10_000 });
  // Words around an address make notes, as any text does: no card.
  const putNote = saveWhere(page, (elements) => elements.some((e) => e.kind === 'STICKY' && e.text?.startsWith('See ')));
  await page.evaluate((address) => {
    const transfer = new DataTransfer();
    transfer.setData('text/plain', `See ${address}`);
    window.dispatchEvent(new ClipboardEvent('paste', { clipboardData: transfer, bubbles: true, cancelable: true }));
  }, `hubtask:page/${PAGE_ID}`);
  const saved = (await putNote).postDataJSON().elements;
  assert.equal(saved.filter((e) => e.kind === 'CARD').length, 2, 'words around an address made a card');
  assert.deepEqual(failures, []);
});

test('chromium: web addresses pasted alone become web links, one per line, and Ctrl/⌘ Z takes them back in one step (UC-CNV-01 check 8)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Retro', color_token: 'amber' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note] });
  t.after(() => context.close());
  const pasteText = (text) => page.evaluate((words) => {
    const transfer = new DataTransfer();
    transfer.setData('text/plain', words);
    window.dispatchEvent(new ClipboardEvent('paste', { clipboardData: transfer, bubbles: true, cancelable: true }));
  }, text);
  await canvas.focus();
  const putOne = saveWhere(page, (elements) => elements.some((e) => e.kind === 'LINK'));
  await pasteText('https://example.org/plan');
  const one = (await putOne).postDataJSON().elements.filter((e) => e.kind === 'LINK');
  assert.deepEqual(one.map((e) => e.url), ['https://example.org/plan']);
  assert.equal((await putOne).postDataJSON().elements.some((e) => e.kind === 'STICKY' && e.text !== note.text), false, 'no note of the address');
  await canvas.getByRole('link', { name: 'Open example.org in a new tab' }).waitFor({ timeout: 10_000 });

  const putTwo = saveWhere(page, (elements) => elements.filter((e) => e.kind === 'LINK').length === 3);
  await pasteText('https://example.com/a\nhttp://example.net/b\n');
  const three = (await putTwo).postDataJSON().elements.filter((e) => e.kind === 'LINK');
  assert.deepEqual(three.map((e) => e.url).sort(), ['http://example.net/b', 'https://example.com/a', 'https://example.org/plan']);
  await page.waitForFunction(() => [...document.querySelectorAll('[aria-live]')].some((region) => region.textContent.includes('2 web links put')), null, { timeout: 5_000 });

  // One step: the column of addresses goes back at once, the first link stays.
  const undone = saveWhere(page, (elements) => elements.filter((e) => e.kind === 'LINK').length === 1);
  await page.keyboard.press('ControlOrMeta+z');
  assert.deepEqual((await undone).postDataJSON().elements.filter((e) => e.kind === 'LINK').map((e) => e.url), ['https://example.org/plan']);
  await canvas.getByRole('link', { name: 'Open example.com in a new tab' }).waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await canvas.getByRole('link', { name: 'Open example.org in a new tab' }).count(), 1);
  assert.deepEqual(failures, []);
});

test('chromium: *Page or whiteboard* offers each page with its icon and the page it stands under, narrowed by its words (UC-CNV-02 check 10)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Retro', color_token: 'amber' };
  const CHILD = '01a0e2e0-0000-7000-8000-00000000c0a4';
  const { page, context, failures } = await open(browser, { elements: [note], pages: [pageRow(PAGE_ID, 'Team rituals', { icon: '📘' }), pageRow(CHILD, 'Retro notes', { parent_id: PAGE_ID, position: 'a1' })] });
  t.after(() => context.close());
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: 'Page or whiteboard' }).click();
  const dialog = page.getByRole('dialog', { name: 'Page or whiteboard' });
  await dialog.getByRole('radio', { name: '📘 Team rituals' }).waitFor({ timeout: 5_000 });
  const child = dialog.getByRole('radio', { name: 'Retro notes' });
  assert.equal(await child.getAttribute('aria-describedby').then((id) => dialog.locator(`[id="${id}"]`).textContent()), 'Under “Team rituals”');
  await dialog.getByRole('searchbox', { name: 'Find a page' }).fill('retro');
  await dialog.getByRole('radio', { name: '📘 Team rituals' }).waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await child.count(), 1, 'the page the words name is not offered');
  await dialog.getByRole('searchbox', { name: 'Find a page' }).fill('nothing like it');
  await dialog.getByText('No page\'s title holds these words.').waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: *Page or whiteboard* offers no card of the board on itself (UC-CNV-02 check 10)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Retro', color_token: 'amber' };
  const { page, context, failures } = await open(browser, { elements: [note] });
  t.after(() => context.close());
  await page.route(`**/api/v1/hubs/${HUB.id}/whiteboards*`, (route) => route.fulfill({ json: { data: [board([]), { ...board([]), id: OTHER_BOARD, title: 'Roadmap 2027' }], page: { next_cursor: null, has_more: false } } }));
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: 'Page or whiteboard' }).click();
  const dialog = page.getByRole('dialog', { name: 'Page or whiteboard' });
  await dialog.getByRole('radio', { name: 'Whiteboard' }).check();
  await dialog.getByRole('radio', { name: 'Roadmap 2027' }).waitFor({ timeout: 5_000 });
  assert.equal(await dialog.getByRole('radio', { name: 'Retro', exact: true }).count(), 0, 'the board itself is offered as its own card');
  assert.deepEqual(failures, []);
});

test('chromium: *Put entries* puts several ticked entries at once as cards side by side, chosen from what search answers (UC-CNV-02 checks 2 and 12)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Retro', color_token: 'amber' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note] });
  t.after(() => context.close());
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: /^Entry/u }).click();
  const dialog = page.getByRole('dialog', { name: 'Put entries' });
  await dialog.getByRole('textbox', { name: 'Find an entry' }).fill('tiles');
  await dialog.getByRole('checkbox', { name: ITEMS[0].title }).check();
  await dialog.getByRole('checkbox', { name: ITEMS[2].title }).check();
  await dialog.getByText('2 chosen').waitFor();
  const put = saveWhere(page, (elements) => elements.filter((e) => e.kind === 'CARD').length === 2);
  await dialog.getByRole('button', { name: 'Put 2 entries' }).click();
  const cards = (await put).postDataJSON().elements.filter((e) => e.kind === 'CARD');
  assert.deepEqual(cards.map((e) => e.target.id), [ITEMS[0].id, ITEMS[2].id]);
  const [a, b] = cards;
  const apart = a.x + a.width <= b.x || b.x + b.width <= a.x || a.y + a.height <= b.y || b.y + b.height <= a.y;
  assert.ok(apart, `the cards lie on each other: ${JSON.stringify(cards.map((e) => [e.x, e.y]))}`);
  assert.equal(a.y, b.y, 'two cards of one act do not stand side by side');
  for (const card of cards) await canvas.locator(`g.card[data-id="${card.id}"]`).waitFor({ timeout: 10_000 });
  assert.deepEqual(failures, []);
});

test('chromium: *Put entries* where the pointer last stood at the board\'s end puts the card whole in view (UC-CNV-02 check 12, §8.1)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Retro', color_token: 'amber' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note], width: 1440, height: 900 });
  t.after(() => context.close());
  const area = await canvas.boundingBox();
  await page.mouse.move(area.x + area.width - 12, area.y + area.height / 2);
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: /^Entry/u }).click();
  const dialog = page.getByRole('dialog', { name: 'Put entries' });
  await dialog.getByRole('textbox', { name: 'Find an entry' }).fill('tiles');
  await dialog.getByRole('checkbox', { name: ITEMS[0].title }).check();
  const put = saveWhere(page, (elements) => elements.some((e) => e.kind === 'CARD'));
  await dialog.getByRole('button', { name: 'Put 1 entry' }).click();
  const card = (await put).postDataJSON().elements.find((e) => e.kind === 'CARD');
  const drawn = canvas.locator(`g.card[data-id="${card.id}"]`);
  await drawn.waitFor({ timeout: 10_000 });
  const box = await drawn.boundingBox();
  assert.ok(box.x + box.width <= area.x + area.width && box.x >= area.x, `the card stands past the board's edge: ${box.x} to ${box.x + box.width}, the board ${area.x} to ${area.x + area.width}`);
  assert.ok(box.y >= area.y && box.y + box.height <= area.y + area.height, `the card stands past the board's top or foot: ${box.y} to ${box.y + box.height}`);
  assert.deepEqual(failures, []);
});

test('chromium: *Put entries* says truly where the entries land (UC-CNV-02 check 12)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Retro', color_token: 'amber' };
  const { page, context, failures } = await open(browser, { elements: [note] });
  t.after(() => context.close());
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: /^Entry/u }).click();
  const dialog = page.getByRole('dialog', { name: 'Put entries' });
  await dialog.getByText('Choose several; they land in a grid where you last pointed on the whiteboard, else in the view\'s middle.').waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: each row of *Put entries* draws its tile, key and status, and an entry already on the board says so (UC-CNV-02 check 12, scene cards)', async (t) => {
  const browser = await sharedChromium(t);
  const placed = { id: 'c1', kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: ITEMS[0].id } };
  const { page, context, failures } = await open(browser, { elements: [placed], targets: [entryTarget(ITEMS[0].id, 'TAMA-31', ITEMS[0].title)] });
  t.after(() => context.close());
  await page.route('**/api/v1/search', (route) => route.fulfill({ json: { data: [{ ...ITEMS[0], status: 'in_progress' }, ITEMS[4]], page: { next_cursor: null, has_more: false } } }));
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: /^Entry/u }).click();
  const dialog = page.getByRole('dialog', { name: 'Put entries' });
  await dialog.getByRole('textbox', { name: 'Find an entry' }).fill('tiles');
  const first = dialog.locator(`[data-entry-row="${ITEMS[0].id}"]`);
  const done = dialog.locator(`[data-entry-row="${ITEMS[4].id}"]`);
  await first.waitFor();
  assert.equal(await first.locator('[data-entry-key]').count(), 1, 'the row draws no key');
  assert.equal(await first.locator('[data-product], [data-token]').count(), 1, 'the row draws no tile');
  assert.match(await first.textContent(), /On the whiteboard/u, 'an entry already on the board is not marked');
  assert.match(await first.textContent(), /In progress/u, 'the row draws no status');
  assert.doesNotMatch(await done.textContent(), /On the whiteboard/u);
  assert.match(await done.textContent(), /Done/u);
  // Marked, it may still be put: a card is the entry, never a copy (P-19).
  await dialog.getByRole('checkbox', { name: ITEMS[0].title }).check();
  await dialog.getByRole('button', { name: 'Put 1 entry' }).waitFor();
  assert.deepEqual(failures, []);
});

test('chromium: a row of *Put entries* names and tones the status the card it puts shows: one with no status as to do, work under way in the info tone on both (scene cards)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Retro', color_token: 'amber' };
  // As `references:resolve` answers them: no workflow runs for the first, the second is under way.
  const targets = [
    { ...entryTarget(ITEMS[0].id, 'TAMA-31', ITEMS[0].title), status_name: null, status_category: null },
    { ...entryTarget(ITEMS[1].id, 'TAMA-32', ITEMS[1].title), status_name: null, status_category: 'IN_PROGRESS' },
  ];
  const { page, context, failures, canvas } = await open(browser, { elements: [note], targets });
  t.after(() => context.close());
  await page.route('**/api/v1/search', (route) => route.fulfill({ json: { data: [{ ...ITEMS[0], status: null }, { ...ITEMS[1], status: 'in_progress' }], page: { next_cursor: null, has_more: false } } }));
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: /^Entry/u }).click();
  const dialog = page.getByRole('dialog', { name: 'Put entries' });
  await dialog.getByRole('textbox', { name: 'Find an entry' }).fill('tiles');
  const rowOf = async (item) => {
    const status = dialog.locator(`[data-entry-row="${item.id}"] [data-entry-status]`);
    await status.waitFor();
    return { word: (await status.textContent()).trim(), tone: await status.locator('[data-tone]').getAttribute('data-tone') };
  };
  const rows = [await rowOf(ITEMS[0]), await rowOf(ITEMS[1])];
  assert.deepEqual(rows, [{ word: 'To do', tone: 'neutral' }, { word: 'In progress', tone: 'info' }]);
  await dialog.getByRole('checkbox', { name: ITEMS[0].title }).check();
  await dialog.getByRole('checkbox', { name: ITEMS[1].title }).check();
  const put = saveWhere(page, (elements) => elements.filter((e) => e.kind === 'CARD').length === 2);
  await dialog.getByRole('button', { name: 'Put 2 entries' }).click();
  const cards = (await put).postDataJSON().elements.filter((e) => e.kind === 'CARD');
  for (const [i, card] of cards.entries()) {
    const state = canvas.locator(`g.card[data-id="${card.id}"] g.state`);
    await state.waitFor({ timeout: 10_000 });
    assert.deepEqual({ word: (await state.textContent()).trim(), tone: await state.getAttribute('data-tone') }, rows[i], `the card of ${card.target.id} shows another status than its row`);
  }
  assert.deepEqual(failures, []);
});

test('chromium: a board of more cards than one resolve takes names every card it may show, asked a hundred at a time (UC-CNV-02 check 3)', async (t) => {
  const browser = await sharedChromium(t);
  const many = Array.from({ length: 112 }, (_, at) => `01a0e2e0-0000-7000-8000-0000000d${String(at).padStart(4, '0')}`);
  const elements = many.map((id, at) => ({ id: `c${at}`, kind: 'CARD', x: (at % 14) * 300, y: Math.floor(at / 14) * 150, width: 260, height: 112, target: { kind: 'ENTRY', id } }));
  const { page, context, failures, canvas, asked } = await open(browser, { elements, writable: false, targets: many.map((id, at) => entryTarget(id, `TAMA-${at + 100}`, `Entry ${at}`)) });
  t.after(() => context.close());
  await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.card .open-key').length === 112, null, { timeout: 15_000 }).catch(() => {});
  assert.equal(await canvas.getByText('Not available to you').count(), 0, 'a card the reader may see says it is not available');
  assert.ok(asked.every((refs) => refs.length <= 100), `a resolve asked for more than a hundred: ${asked.map((refs) => refs.length)}`);
  assert.equal(new Set(asked.flat().map((ref) => ref.id)).size, 112);
  assert.deepEqual(failures, []);
});

test('chromium: a card\'s title is broken again when the fonts arrive, as the board\'s other words are (specification-client §4.2)', async (t) => {
  const browser = await sharedChromium(t);
  const id = '01a0e2e0-0000-7000-8000-0000000e0001';
  const title = 'Wire up the kitchen island lights with a dimmer and two separate circuits';
  const card = { id: 'k', kind: 'CARD', x: 0, y: 0, width: 260, height: 148, target: { kind: 'ENTRY', id } };
  // The fonts are held until the card stands, measured with the fallback.
  const fonts = { held: [], isOpen: false };
  const { page, context, failures, canvas } = await open(browser, { elements: [card], writable: false, targets: [entryTarget(id, 'TAMA-77', title)], holdFonts: fonts });
  t.after(() => context.close());
  await canvas.locator('g.card[data-id=k] text.words').first().waitFor({ timeout: 10_000 });
  fonts.isOpen = true;
  for (const route of fonts.held.splice(0)) await route.fallback();
  await page.evaluate(() => document.fonts.ready);
  // Each line broken greedily under the loaded font: it fits, and with the next line's first word it would not.
  const broken = await page.waitForFunction((width) => {
    const rows = [...document.querySelectorAll('[role="application"] g.card[data-id="k"] text.words')];
    if (rows.length < 2) return false;
    const probe = rows[0].cloneNode();
    rows[0].parentNode.append(probe);
    const wide = (text) => { probe.textContent = text; return probe.getComputedTextLength(); };
    const greedy = rows.every((row, i) => wide(row.textContent) <= width && (i === rows.length - 1 || wide(`${row.textContent} ${rows[i + 1].textContent.split(' ')[0]}`) > width));
    probe.remove();
    return greedy;
  }, 260 - 36, { timeout: 5_000 }).then(() => true, () => false);
  assert.ok(broken, 'the title stands as the fallback font broke it');
  assert.deepEqual(failures, []);
});

test('chromium: on a phone the first request of a board\'s cards holds those the opening view shows (UC-CNV-02 check 3)', async (t) => {
  const browser = await sharedChromium(t);
  const many = Array.from({ length: 150 }, (_, at) => `01a0e2e0-0000-7000-8000-0000000d${String(at).padStart(4, '0')}`);
  const elements = many.map((id, at) => ({ id: `c${at}`, kind: 'CARD', x: (at % 15) * 300, y: Math.floor(at / 15) * 150, width: 260, height: 112, target: { kind: 'ENTRY', id } }));
  const { page, context, failures, canvas, asked } = await open(browser, { width: 390, height: 844, elements, writable: false, targets: many.map((id, at) => entryTarget(id, `TAMA-${at + 100}`, `Entry ${at}`)) });
  t.after(() => context.close());
  await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.card .open-key').length === 150, null, { timeout: 15_000 });
  const shown = await canvas.locator('g.card').evaluateAll((all) => all.filter((g) => {
    const at = g.getBoundingClientRect();
    return at.right > 0 && at.bottom > 0 && at.left < innerWidth && at.top < innerHeight;
  }).map((g) => g.dataset.id));
  const first = new Set(asked[0].map((ref) => ref.id));
  const inFirst = shown.filter((id) => first.has(many[Number(id.slice(1))]));
  assert.equal(inFirst.length, Math.min(100, shown.length), `the first request held ${inFirst.length} of the ${shown.length} cards the opening shows`);
  assert.deepEqual(failures, []);
});

test('chromium: cards past the first hundred read nothing until resolved, a failed read is said once and leaves them so, and *Try again* names them (UC-CNV-02 check 3)', async (t) => {
  const browser = await sharedChromium(t);
  const many = Array.from({ length: 112 }, (_, at) => `01a0e2e0-0000-7000-8000-0000000d${String(at).padStart(4, '0')}`);
  const elements = many.map((id, at) => ({ id: `c${at}`, kind: 'CARD', x: (at % 14) * 300, y: Math.floor(at / 14) * 150, width: 260, height: 112, target: { kind: 'ENTRY', id } }));
  // The second request, of the twelve past the first hundred, is held.
  const held = [];
  const resolving = (route, refs) => refs.length < 100 && held.length === 0 && held.push(route) > 0;
  const { page, context, failures, canvas } = await open(browser, { elements, writable: false, targets: many.map((id, at) => entryTarget(id, `TAMA-${at + 100}`, `Entry ${at}`)), resolving });
  t.after(() => context.close());
  await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.card .open-key').length === 100, null, { timeout: 15_000 });
  const waiting = canvas.locator('g.card[data-card-reach=pending]');
  assert.equal(await waiting.count(), 12, 'the cards past the first hundred do not wait without words');
  assert.equal(await canvas.getByText('Not available to you').count(), 0, 'a card not resolved yet says it is not available');
  // Refused (a network failure is answered from the device's copy instead), with a wait longer than the
  // engine asks again after by itself: said once, the cards still without words.
  await held[0].fulfill({ status: 429, contentType: 'application/problem+json', headers: { 'Retry-After': '60' }, json: { type: 'about:blank', title: 'rate_limited', status: 429, code: 'rate_limited' } });
  const said = page.locator('.toast').filter({ hasText: 'The cards could not be read' });
  await said.waitFor({ timeout: 10_000 });
  assert.equal(await said.count(), 1);
  assert.equal(await waiting.count(), 12, 'a failed read changed the cards');
  assert.equal(await canvas.getByText('Not available to you').count(), 0, 'a failed read says the cards are not available');
  // *Try again*: their titles.
  await said.getByRole('button', { name: 'Try again' }).click();
  await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.card .open-key').length === 112, null, { timeout: 15_000 });
  assert.equal(await waiting.count(), 0);
  assert.deepEqual(failures, []);
});

test('chromium: a failed read of cards is said once until a later read resolves them, then its message closes; a read that fails after the board was left says nothing (specification-client §8.7)', async (t) => {
  const browser = await sharedChromium(t);
  const many = Array.from({ length: 112 }, (_, at) => `01a0e2e0-0000-7000-8000-0000000d${String(at).padStart(4, '0')}`);
  const elements = many.map((id, at) => ({ id: `c${at}`, kind: 'CARD', x: (at % 14) * 300, y: Math.floor(at / 14) * 150, width: 260, height: 112, target: { kind: 'ENTRY', id } }));
  // A wait longer than the engine asks again after by itself, so the read fails at once.
  const RATE_LIMITED = { status: 429, contentType: 'application/problem+json', headers: { 'Retry-After': '60' }, json: { type: 'about:blank', title: 'rate_limited', status: 429, code: 'rate_limited' } };
  const targets = many.map((id, at) => entryTarget(id, `TAMA-${at + 100}`, `Entry ${at}`));
  {
    // The second request, of the twelve past the first hundred, fails.
    const held = [];
    const resolving = (route, refs) => refs.length < 100 && held.length === 0 && held.push(route) > 0;
    const { page, context, failures, canvas } = await open(browser, { elements, targets, resolving });
    t.after(() => context.close());
    await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.card .open-key').length === 100, null, { timeout: 15_000 });
    await held[0].fulfill(RATE_LIMITED);
    const said = page.locator('.toast').filter({ hasText: 'The cards could not be read' });
    await said.waitFor({ timeout: 10_000 });
    // An entry put asks for the cards still without words with it: they resolve, and the message closes.
    await page.getByRole('button', { name: 'Insert' }).click();
    await page.getByRole('menuitem', { name: /^Entry/u }).click();
    const dialog = page.getByRole('dialog', { name: 'Put entries' });
    await dialog.getByRole('textbox', { name: 'Find an entry' }).fill('tiles');
    await dialog.getByRole('checkbox', { name: ITEMS[0].title }).check();
    await dialog.getByRole('button', { name: 'Put 1 entry' }).click();
    await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.card .open-key').length >= 112, null, { timeout: 15_000 });
    await said.waitFor({ state: 'detached', timeout: 5_000 });
    assert.deepEqual(failures, []);
  }
  {
    // The first request is held; the board is left; then it fails.
    const held = [];
    const resolving = (route) => held.length === 0 && held.push(route) > 0;
    const { page, context, failures } = await open(browser, { elements, targets, resolving, writable: false });
    t.after(() => context.close());
    await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.card[data-card-reach="pending"]').length === 112, null, { timeout: 15_000 });
    await page.getByRole('button', { name: 'Back to the whiteboards' }).click();
    await page.getByRole('application').waitFor({ state: 'detached', timeout: 10_000 });
    await held[0].fulfill(RATE_LIMITED);
    // Two frames for the answer to be handled.
    await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));
    assert.equal(await page.locator('.toast').filter({ hasText: 'The cards could not be read' }).count(), 0, 'a read that failed after the board was left is said on another screen');
    assert.deepEqual(failures, []);
  }
});

test('chromium: a card not resolved yet draws its kind\'s glyph and quiet bars where its words will stand (specification-client §8.7)', async (t) => {
  const browser = await sharedChromium(t);
  const held = [];
  const resolving = (route) => held.push(route) > 0;
  const elements = [...CARDS, { id: 'e1', kind: 'CARD', x: 0, y: 200, width: 260, height: 112, target: { kind: 'ENTRY', id: START } }];
  const { page, context, failures, canvas } = await open(browser, { elements, writable: false, resolving });
  t.after(() => context.close());
  await page.waitForFunction(() => document.querySelectorAll('[role="application"] g.card[data-card-reach="pending"]').length === 3, null, { timeout: 10_000 });
  for (const id of ['p1', 'b1', 'e1']) {
    const card = canvas.locator(`g.card[data-id=${id}]`);
    assert.equal(await card.locator('.card-glyph').count(), 1, `the pending card ${id} draws no glyph of its kind`);
    assert.ok(await card.locator('.card-placeholder').count() > 0, `the pending card ${id} draws nothing where its words will stand`);
  }
  assert.deepEqual(failures, []);
});

test('chromium: a failed search in *Put entries* says why and offers to try again, never that nothing matches (UC-CNV-02 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Retro', color_token: 'amber' };
  const { page, context, failures } = await open(browser, { elements: [note] });
  t.after(() => context.close());
  let isDown = true;
  await page.route('**/api/v1/search*', (route) => (isDown
    ? route.abort('internetdisconnected')
    : route.fallback()));
  await page.getByRole('button', { name: 'Insert' }).click();
  await page.getByRole('menuitem', { name: /^Entry/u }).click();
  const dialog = page.getByRole('dialog', { name: 'Put entries' });
  await dialog.getByRole('textbox', { name: 'Find an entry' }).fill('tiles');
  const retry = dialog.getByRole('button', { name: 'Try again' });
  await retry.waitFor({ timeout: 10_000 });
  assert.equal(await dialog.getByText('Nothing you can see matches.').count(), 0, 'a failed search says nothing matches');
  isDown = false;
  await retry.click();
  await dialog.getByRole('checkbox', { name: ITEMS[0].title }).waitFor({ timeout: 10_000 });
  assert.deepEqual(failures, []);
});

/** Waits until *Make it a dependency* says this reason: inline in the object's menu, its description in the bar's ⋯ (a bubble there). */
const dependencySays = (page, reason) => page.waitForFunction((text) => [...document.querySelectorAll('[role=menuitem]')].some((each) => /Make it a dependency/u.test(each.textContent)
  && [each.textContent, ...(each.getAttribute('aria-describedby') ?? '').split(' ').map((id) => (id ? document.getElementById(id)?.textContent ?? '' : ''))].some((said) => said.includes(text))), reason, { timeout: 10_000 });
const dependencyOffered = (page) => page.waitForFunction(() => [...document.querySelectorAll('[role=menuitem]')].some((each) => /Make it a dependency/u.test(each.textContent) && !each.matches('[aria-disabled=true], :disabled')), null, { timeout: 10_000 });

const JOINED = [
  { id: 'a', kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: START } },
  { id: 'b', kind: 'CARD', x: 500, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: END } },
  { id: 'l1', kind: 'CONNECTOR', from: 'a', to: 'b', route: 'STRAIGHT', start: 'NONE', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 },
];

test('chromium: *Make it a dependency* is offered once the board has read the start entry\'s collection the app\'s lists lack (UC-CNV-02 check 13)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: JOINED, unlisted: true });
  t.after(() => context.close());
  await canvas.getByRole('link', { name: 'Open “Move the UI tests to quarantine”' }).waitFor({ timeout: 10_000 });
  const read = page.waitForRequest((request) => request.method() === 'GET' && new URL(request.url()).pathname.endsWith(`/containers/${COLLECTION.id}`), { timeout: 10_000 });
  const between = await screenOf(page, 380, 56);
  await page.mouse.click(between.x, between.y);
  await read;
  await page.mouse.click(between.x, between.y, { button: 'right' });
  await page.getByRole('menuitem', { name: /Make it a dependency/u }).waitFor({ timeout: 10_000 });
  assert.deepEqual(failures, []);
});

test('chromium: a connector between two entry cards makes a dependency and undoes it, and stays a line (UC-CNV-02 check 13)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: JOINED });
  t.after(() => context.close());
  await canvas.getByRole('link', { name: 'Open “Move the UI tests to quarantine”' }).waitFor({ timeout: 10_000 });
  // The line between the two entries: its menu names which blocks which. (A line to a note offers
  // none: `cards.test.ts`, "only a connector between two entry cards joins two entries".)
  const between = await screenOf(page, 380, 56);
  await page.mouse.click(between.x, between.y, { button: 'right' });
  const act = page.getByRole('menuitem', { name: /Make it a dependency/u });
  // Offered once the start's role is read; while read, the row says what it waits for instead.
  await dependencyOffered(page);
  assert.match(await act.textContent(), /TAMA-31 blocks TAMA-10/u);
  const made = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/items/${START}/links`));
  await act.click();
  assert.deepEqual((await made).postDataJSON(), { target_id: END, type: 'blocks' });
  const toast = page.getByText('TAMA-31 blocks TAMA-10 now. The connector stays a line.').first();
  await toast.waitFor({ timeout: 10_000 });
  const undone = page.waitForRequest((request) => request.method() === 'DELETE' && request.url().endsWith(`/links/${LINK_ID}`));
  await page.locator('.toast').getByRole('button', { name: 'Undo' }).click();
  await undone;
  // The connector stays a line: the board holds the same objects.
  assert.equal(await canvas.locator('g.connector[data-id=l1]').count(), 1);
  assert.deepEqual(failures, []);
});

test('chromium: a board writer who may not change the start entry - a viewer of its private hub, whatever the workspace grants - is offered no dependency (UC-CNV-02 check 13)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas, finished } = await open(browser, { elements: JOINED, privateHub: true });
  t.after(() => context.close());
  await canvas.getByRole('link', { name: 'Open “Move the UI tests to quarantine”' }).waitFor({ timeout: 10_000 });
  const between = await screenOf(page, 380, 56);
  // Chosen first, so its role is mostly known before the menu opens.
  // The role is known once the hub's standing and the memberships of the hub and of the collection
  // have arrived, in whatever order: the board's own reads of the hub may still be out when the
  // connector is chosen.
  const reads = [
    (url) => url.pathname.endsWith('/containers') && url.searchParams.get('type') === 'HUB',
    (url) => url.pathname.endsWith('/memberships') && url.searchParams.get('scope_type') === 'HUB',
    (url) => url.pathname.endsWith('/memberships') && url.searchParams.get('scope_type') === 'COLLECTION',
  ];
  const known = Promise.all(reads.map((read) => (finished.some(read) ? undefined : page.waitForEvent('requestfinished', { predicate: (request) => read(new URL(request.url())), timeout: 10_000 }))));
  await page.mouse.click(between.x, between.y);
  await known;
  await page.mouse.click(between.x, between.y, { button: 'right' });
  await page.getByRole('menuitem', { name: /Swap ends/u }).waitFor({ timeout: 5_000 });
  const act = page.getByRole('menuitem', { name: /Make it a dependency/u });
  // A finished read is not yet a known role: the page still reads the answers. A menu opened in
  // that gap holds the row until it is refused (the walk after); the next opening is the check.
  if (await act.count() > 0) {
    await dependencySays(page, 'You may not change TAMA-31.');
    // A press on the empty board closes it: the right press on the chosen line opened its words, which take Escape.
    const away = await screenOf(page, 380, 400);
    await page.mouse.click(away.x, away.y);
    await act.waitFor({ state: 'detached', timeout: 5_000 });
    await page.mouse.click(between.x, between.y, { button: 'right' });
    await page.getByRole('menuitem', { name: /Swap ends/u }).waitFor({ timeout: 5_000 });
  }
  assert.equal(await act.count(), 0, 'a viewer of the start entry\'s private hub is offered a dependency');
  assert.deepEqual(failures, []);
});

for (const [menu, refused] of [['object', false], ['object', true], ['bar', true]]) {
  test(`chromium: a connector's ${menu === 'bar' ? 'bar\'s ⋯ menu' : 'menu'} opened while the role is read keeps *Make it a dependency* in its place, saying what it waits for, then ${refused ? 'refused with its reason' : 'offered'}: no row moves (UC-CNV-02 check 13)`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, context, failures, canvas } = await open(browser, { elements: JOINED, privateHub: refused });
    t.after(() => context.close());
    await canvas.getByRole('link', { name: 'Open “Move the UI tests to quarantine”' }).waitFor({ timeout: 10_000 });
    // The role's read held until the menu stands open.
    const held = [];
    let isHeld = true;
    await page.route('**/api/v1/memberships**', (route) => (isHeld ? held.push(route) : route.fallback()));
    const between = await screenOf(page, 380, 56);
    if (menu === 'bar') {
      await page.mouse.click(between.x, between.y);
      await page.locator('[data-board-bar]').getByRole('button', { name: 'More' }).click();
    } else await page.mouse.click(between.x, between.y, { button: 'right' });
    const act = page.getByRole('menuitem', { name: /Make it a dependency/u });
    await act.waitFor({ timeout: 5_000 });
    assert.equal(await act.isDisabled(), true, 'the row waiting for the role is not disabled');
    await dependencySays(page, 'Checking whether you may change TAMA-31…');
    const rows = page.getByRole('menuitem');
    // The menu may grow wider for a longer reason; no row moves up or down.
    const places = async () => (await rows.evaluateAll((all) => all.map((each) => { const box = each.getBoundingClientRect(); return `${each.textContent.trim().slice(0, 12)} ${box.y} ${box.height}`; })));
    const before = await places();
    assert.ok(held.length > 0, 'the role was not read while the connector was chosen');
    isHeld = false;
    for (const route of held) await route.fallback();
    if (refused) await dependencySays(page, 'You may not change TAMA-31.');
    else await dependencyOffered(page);
    assert.deepEqual((await places()).map((each) => each.replace(/^.{0,12} /u, '')), before.map((each) => each.replace(/^.{0,12} /u, '')), 'a row moved under the pointer');
    assert.equal(await act.isDisabled(), refused, refused ? 'a refused dependency is offered' : 'the dependency is not offered once its role is known');
    assert.deepEqual(failures, []);
  });
}

test('chromium: where the role\'s read failed, *Make it a dependency* says it could not be checked, and the next opening asks again (UC-CNV-02 check 13)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: JOINED });
  t.after(() => context.close());
  await canvas.getByRole('link', { name: 'Open “Move the UI tests to quarantine”' }).waitFor({ timeout: 10_000 });
  let isDown = true;
  await page.route('**/api/v1/memberships**', (route) => (isDown
    ? route.fulfill({ status: 429, contentType: 'application/problem+json', json: { type: 'about:blank', title: 'rate_limited', status: 429, code: 'rate_limited' } })
    : route.fallback()));
  const between = await screenOf(page, 380, 56);
  await page.mouse.click(between.x, between.y, { button: 'right' });
  const act = page.getByRole('menuitem', { name: /Make it a dependency/u });
  await dependencySays(page, 'Whether you may change TAMA-31 could not be checked. Open the menu again to try again.');
  assert.equal(await act.isDisabled(), true, 'a row whose role could not be checked is offered');
  await page.keyboard.press('Escape');
  await act.waitFor({ state: 'detached', timeout: 5_000 });
  isDown = false;
  // The opening asks: no reconnect of the live stream, which reads failed reads again too, comes first.
  const since = [];
  const seen = (request) => since.push(new URL(request.url()).pathname.split('/').pop());
  page.on('request', seen);
  const asked = page.waitForRequest((request) => new URL(request.url()).pathname.endsWith('/memberships'), { timeout: 10_000 });
  await page.mouse.click(between.x, between.y, { button: 'right' });
  await asked;
  page.off('request', seen);
  assert.deepEqual(since.slice(0, since.indexOf('memberships')).filter((each) => each === 'stream' || each === 'sync:pull'), [], 'the next opening did not ask again');
  await dependencyOffered(page);
  assert.deepEqual(failures, []);
});

test('chromium: a dependency the server refuses is said in words (UC-CNV-02 check 13)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: JOINED });
  t.after(() => context.close());
  await page.route(`**/api/v1/items/${START}/links`, (route) => route.fulfill({
    status: 409, contentType: 'application/problem+json',
    json: { type: 'about:blank', title: 'conflict', status: 409, code: 'conflict', detail_code: 'links.exists' },
  }));
  await canvas.getByRole('link', { name: 'Open “Move the UI tests to quarantine”' }).waitFor({ timeout: 10_000 });
  const between = await screenOf(page, 380, 56);
  await page.mouse.click(between.x, between.y, { button: 'right' });
  await page.getByRole('menuitem', { name: /Make it a dependency/u }).click();
  await page.getByText(/^The dependency was not made: That link is already there\./u).first().waitFor({ timeout: 10_000 });
  assert.deepEqual(failures, []);
});

test('chromium: a writer\'s press on an entry card\'s key opens the entry', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: JOINED });
  t.after(() => context.close());
  const key = canvas.getByRole('link', { name: 'Open “Move the UI tests to quarantine”' });
  await key.waitFor({ timeout: 10_000 });
  await key.click();
  await page.waitForFunction((path) => location.pathname === path, `/items/${START}`, { timeout: 10_000 });
  assert.deepEqual(failures, []);
});

for (const writable of [true, false]) {
  // D-39: a card's link takes no Tab stop; a press on it opens its own card's entry, whichever is chosen.
  test(`chromium: a press on a card's link opens that card's entry, not the one chosen, and Tab never stops on it (${writable ? 'a writer' : 'a reader'})`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, context, failures, canvas } = await open(browser, { elements: JOINED, writable });
    t.after(() => context.close());
    await canvas.getByRole('link', { name: 'Open “Offline orders”' }).waitFor({ timeout: 10_000 });
    // Tab chooses the objects in turn - the second card last - and never holds a link drawn on the board.
    await canvas.focus();
    for (let at = 0; at < 12; at += 1) {
      await page.keyboard.press('Tab');
      assert.equal(await page.evaluate(() => !!document.activeElement?.closest('[role="application"] a[href]')), false, 'Tab stopped on a link inside the board');
    }
    await canvas.focus();
    await page.keyboard.press('Escape');
    await page.keyboard.press('Tab');
    await page.keyboard.press('Tab');
    assert.match(await canvas.locator(`g.card[data-id="${JOINED[1].id}"]`).getAttribute('class'), /\bchosen\b/u, 'Tab did not choose the second card');
    await canvas.getByRole('link', { name: 'Open “Move the UI tests to quarantine”' }).click();
    await page.waitForFunction((path) => location.pathname === path, `/items/${START}`, { timeout: 10_000 });
    assert.deepEqual(failures, []);
  });
}

for (const writable of [true, false]) {
  test(`chromium: an address naming a frame opens on it, the frame and its name inside the room the islands and the dock leave, nothing chosen (${writable ? 'a writer' : 'a reader'})`, async (t) => {
    const browser = await sharedChromium(t);
    const elements = [
      { id: 'n0', kind: 'STICKY', x: -3000, y: -2000, width: 180, height: 150, text: 'Far away', color_token: 'yellow' },
      { id: 'q1', kind: 'FRAME', x: 1200, y: 900, width: 1600, height: 900, text: 'Quarter one' },
      { id: 'n1', kind: 'STICKY', x: 1300, y: 1000, width: 180, height: 150, text: 'In the frame', color_token: 'green' },
    ];
    const { page, context, failures, canvas } = await open(browser, { elements, writable, path: `/whiteboards/${BOARD_ID}#q1` });
    t.after(() => context.close());
    const inRoom = () => {
      const frame = document.querySelector('[role="application"] g.frame')?.getBoundingClientRect();
      const title = document.querySelector('[data-board-island="title"]')?.getBoundingClientRect();
      const dock = document.querySelector('[data-board-tools]')?.getBoundingClientRect();
      if (!frame || !title || !dock) return undefined;
      return { frame: [frame.left, frame.top, frame.right, frame.bottom].map(Math.round), titleBottom: Math.round(title.bottom), dockTop: Math.round(dock.top), width: window.innerWidth };
    };
    await page.waitForFunction(() => document.querySelector('[data-board-island="title"]') && document.querySelector('[data-board-tools]'), null, { timeout: 10_000 });
    const at = await page.evaluate(inRoom);
    assert.ok(at, 'the frame, the title island or the dock is not drawn');
    const [left, top, right, bottom] = at.frame;
    assert.ok(left >= 0 && right <= at.width && top >= at.titleBottom && bottom <= at.dockTop, `the frame does not lie in the room: ${JSON.stringify(at)}`);
    assert.ok(right - left > at.width / 3, `the frame is not fitted: ${JSON.stringify(at)}`);
    assert.equal(await canvas.locator('.chosen').count(), 0, 'the frame is chosen');
    assert.deepEqual(failures, []);
  });
}

test('chromium: at 390 an address naming the second frame opens on it, and the frame pager names it: its name and 2 of 2', async (t) => {
  const browser = await sharedChromium(t);
  const elements = [
    { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 800, height: 600, text: 'Goals' },
    { id: 'f2', kind: 'FRAME', x: 1200, y: 900, width: 800, height: 600, text: 'Risks' },
    { id: 'n2', kind: 'STICKY', x: 1300, y: 1000, width: 180, height: 150, text: 'In the second frame', color_token: 'green' },
  ];
  const { page, context, failures } = await open(browser, { elements, writable: false, width: 390, height: 844, path: `/whiteboards/${BOARD_ID}#f2` });
  t.after(() => context.close());
  const pager = page.locator('[data-board-pager]');
  await pager.waitFor({ timeout: 10_000 });
  assert.match(await pager.locator('.pager-name').textContent(), /Risks.*2 of 2/su, 'the pager names another frame than the one shown');
  assert.equal(await pager.getByRole('button', { name: 'Next frame' }).getAttribute('aria-disabled'), 'true', 'the last frame offers a next one');
  assert.deepEqual(failures, []);
});

const comment = (id, extra = {}) => ({
  id, whiteboard_id: BOARD_ID, parent_id: null, author_id: ACCOUNT.id, body: 'The flaky tests run at night now.', element_id: 'n1', x: 0, y: 0,
  resolved: false, resolved_at: null, resolved_by: null, created_at: '2026-12-05T10:05:00Z', edited_at: null, deleted: false, version: 1, ...extra,
});
const THREAD = '01a0e2e0-0000-7000-8000-00000000c0c1';
const REPLY = '01a0e2e0-0000-7000-8000-00000000c0c2';

test('chromium: the author rewrites a comment in place; it then says it was edited, and another\'s comment offers no rewrite (UC-CNV-09 check 8)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const comments = [comment(THREAD), comment(REPLY, { parent_id: THREAD, author_id: OTHER.id, body: 'Which ones?', x: 0, y: 0, element_id: null })];
  const { page, context, failures } = await open(browser, { elements: [note], comments, path: `/whiteboards/${BOARD_ID}?comment=${THREAD}` });
  t.after(() => context.close());
  const pane = page.locator('[data-board-side]');
  const thread = pane.locator(`[data-board-thread="${THREAD}"]`);
  await thread.getByText('The flaky tests run at night now.').waitFor({ timeout: 10_000 });
  assert.equal(await thread.getByRole('button', { name: 'Edit' }).count(), 1, 'the author\'s own comment alone offers a rewrite');
  await thread.getByRole('button', { name: 'Edit' }).click();
  const field = thread.getByRole('textbox', { name: 'Edit' });
  assert.equal(await field.inputValue(), 'The flaky tests run at night now.');
  await field.fill('The flaky tests run in a lane of their own at night.');
  const sent = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(`/whiteboard-comments/${THREAD}`));
  await thread.getByRole('button', { name: 'Save' }).click();
  const request = await sent;
  assert.deepEqual(request.postDataJSON(), { body: 'The flaky tests run in a lane of their own at night.' });
  assert.equal(request.headers()['if-match'], '"1"');
  await thread.getByText('The flaky tests run in a lane of their own at night.').waitFor({ timeout: 10_000 });
  await thread.getByText('edited').waitFor({ timeout: 10_000 });
  assert.match(await thread.locator('.meta').first().textContent(), /\S · edited$/u, 'the moment and "edited" run together');
  // The comments button is named by its count once.
  assert.equal(await page.getByRole('button', { name: '1 comment', exact: true }).count(), 1, 'the comments button is not named "1 comment"');
  assert.equal(await thread.getByRole('textbox', { name: 'Edit' }).count(), 0, 'the field stays open after the save');
  assert.deepEqual(failures, []);
});

test('chromium: *Cancel* in a comment\'s rewrite gives the focus back to *Edit*; after a version is brought back the focus is on the board', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, comments: [comment(THREAD)], versions: VERSIONS.map((each) => ({ ...each })), path: `/whiteboards/${BOARD_ID}?comment=${THREAD}` });
  t.after(() => context.close());
  const pane = page.locator('[data-board-side]');
  const thread = pane.locator(`[data-board-thread="${THREAD}"]`);
  await thread.getByRole('button', { name: 'Edit' }).click();
  await thread.getByRole('textbox', { name: 'Edit' }).waitFor();
  await thread.getByRole('button', { name: 'Cancel' }).click();
  const edit = thread.getByRole('button', { name: 'Edit' });
  await edit.waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => document.activeElement?.tagName === 'BUTTON', null, { timeout: 5_000 }).catch(() => {});
  assert.ok(await edit.evaluate((button) => button === document.activeElement), 'the focus did not go back to *Edit*');

  await page.locator('[data-board-sheet=history]').click();
  await pane.getByRole('radio', { name: /Before the retro/ }).check();
  const band = page.getByRole('status').filter({ hasText: 'read only. Nothing here changes the whiteboard.' });
  await band.getByRole('button', { name: 'Bring this back' }).click();
  const dialog = page.getByRole('dialog', { name: 'Bring this version back for everyone?' });
  await dialog.getByRole('button', { name: 'Bring it back' }).click();
  await band.waitFor({ state: 'detached', timeout: 5_000 });
  await page.waitForFunction(() => document.activeElement?.getAttribute('role') === 'application', null, { timeout: 5_000 }).catch(() => {});
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('role') ?? document.activeElement?.tagName), 'application', 'the focus fell out of the board');
  assert.deepEqual(failures, []);
});

test('chromium: at 390 a thread asked for by the address opens with its note above the sheet, on a board whose first frame lies elsewhere', async (t) => {
  const browser = await sharedChromium(t);
  // A phone opens on the first frame (an import brings frames): the commented note lies far from it.
  const elements = [
    { id: 'f1', kind: 'FRAME', x: -2000, y: -1200, width: 800, height: 600, text: 'Imported' },
    { id: 'n1', kind: 'STICKY', x: 1400, y: 900, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' },
  ];
  const { page, context, failures, canvas } = await open(browser, { elements, comments: [comment(THREAD)], path: `/whiteboards/${BOARD_ID}?comment=${THREAD}`, width: 390, height: 800 });
  t.after(() => context.close());
  const sheet = page.locator('[data-board-side]');
  await sheet.locator(`[data-board-thread="${THREAD}"]`).waitFor({ timeout: 10_000 });
  const note = canvas.locator('g.object[data-id=n1]');
  await page.waitForFunction(() => {
    const at = document.querySelector('[role="application"] g.object[data-id="n1"]')?.getBoundingClientRect();
    const top = document.querySelector('[data-board-side]')?.getBoundingClientRect().top ?? 0;
    return !!at && at.left >= 0 && at.right <= window.innerWidth && at.top >= 0 && at.bottom <= top;
  }, null, { timeout: 10_000 }).catch(() => {});
  const [shown, sheetTop] = [await note.boundingBox(), (await sheet.boundingBox()).y];
  assert.ok(shown.x >= 0 && shown.x + shown.width <= 390, `the note stands off the screen: x ${Math.round(shown.x)}`);
  assert.ok(shown.y >= 0 && shown.y + shown.height <= sheetTop, `the note stands under the sheet: ${Math.round(shown.y)}-${Math.round(shown.y + shown.height)} against ${Math.round(sheetTop)}`);
  assert.deepEqual(failures, []);
});

const mention = (id, name) => `[@${name}](hubtask:person/${id})`;
const DONE = '01a0e2e0-0000-7000-8000-00000000c0c3';
const TO_ME = '01a0e2e0-0000-7000-8000-00000000c0c4';

test('chromium: the comments pane shows open or resolved threads, those naming the reader alone if asked, each headed by its object, its replies folded until opened', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const comments = [
    comment(THREAD, { author_id: OTHER.id }),
    comment(REPLY, { parent_id: THREAD, body: 'Which ones?', element_id: null, created_at: '2026-12-05T10:12:00Z' }),
    comment(TO_ME, { author_id: OTHER.id, element_id: null, x: 400, y: 0, body: `${mention(ACCOUNT.id, 'Jérôme Winkel')} the roadmap goes here` }),
    comment(DONE, { author_id: OTHER.id, element_id: null, x: 600, y: 0, body: 'Booked the room.', resolved: true, resolved_at: '2026-12-05T11:00:00Z', resolved_by: OTHER.id }),
  ];
  const { page, context, failures } = await open(browser, { elements: [note], comments });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=comments]').click();
  const pane = page.locator('[data-board-side]');
  const threads = pane.locator('[data-board-thread]');
  await threads.first().waitFor({ timeout: 10_000 });

  const shown = pane.getByRole('radiogroup', { name: 'Which comments' });
  assert.equal(await shown.getByRole('radio', { name: 'Open · 2' }).getAttribute('aria-checked'), 'true');
  assert.equal(await shown.getByRole('radio', { name: 'Resolved · 1' }).count(), 1);
  assert.deepEqual(await threads.evaluateAll((all) => all.map((each) => each.dataset.boardThread)), [THREAD, TO_ME]);

  // Headed by what it is pinned to: the note's words, or a place.
  const first = pane.locator(`[data-board-thread="${THREAD}"]`);
  await first.getByRole('button', { name: 'on “Flaky tests”' }).waitFor({ timeout: 5_000 });
  await pane.locator(`[data-board-thread="${TO_ME}"]`).getByRole('button', { name: 'at a place on the whiteboard' }).waitFor({ timeout: 5_000 });
  // The reply folded under its count; opened, it shows and the thread's verbs with it.
  assert.equal(await first.getByText('Which ones?').count(), 0, 'a closed thread shows its replies');
  assert.equal(await first.getByRole('button', { name: 'Resolve' }).count(), 0, 'a closed thread shows its verbs');
  await first.getByRole('button', { name: '1 reply' }).click();
  await first.getByText('Which ones?').waitFor({ timeout: 5_000 });
  await first.getByRole('button', { name: 'Resolve' }).waitFor({ timeout: 5_000 });
  assert.match(await first.textContent(), /You · /, 'the reader\'s own comment is not named "You"');
  assert.equal(await first.getByText('JW', { exact: true }).count(), 1, 'the reader\'s own face does not show their initials');

  // Only the threads that name the reader.
  const toMe = pane.getByRole('button', { name: 'Only to me' });
  await toMe.click();
  assert.equal(await toMe.getAttribute('aria-pressed'), 'true');
  await page.waitForFunction(() => document.querySelectorAll('[data-board-side] [data-board-thread]').length === 1, null, { timeout: 5_000 });
  assert.equal(await threads.first().getAttribute('data-board-thread'), TO_ME);
  await toMe.click();

  // The resolved ones, alone.
  await shown.getByRole('radio', { name: 'Resolved · 1' }).click();
  await page.waitForFunction((id) => [...document.querySelectorAll('[data-board-side] [data-board-thread]')].map((each) => each.dataset.boardThread).join() === id, DONE, { timeout: 5_000 });
  // The composer at the pane's foot says how a comment is pinned at a place.
  await pane.getByPlaceholder('Pin a comment to a place with C…').waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

/** Two frames' turn of the page: what a shown thread does on arrival has been done by then. */
const settled = (page) => page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));

for (const width of [1440, 820, 390]) {
  test(`chromium: at ${width} a thread asked for by the address opens its object shown, not chosen; so does a thread opened in the pane (scene comments)`, async (t) => {
    const browser = await sharedChromium(t);
    const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
    const other = { id: 'n2', kind: 'STICKY', x: 600, y: 300, width: 180, height: 150, text: 'Elsewhere', color_token: 'blue' };
    const comments = [comment(THREAD), comment(TO_ME, { element_id: 'n2' })];
    const { page, context, failures, canvas } = await open(browser, { elements: [note, other], comments, width, height: 860, path: `/whiteboards/${BOARD_ID}?comment=${THREAD}` });
    t.after(() => context.close());
    const pane = page.locator('[data-board-side]');
    await pane.locator(`[data-board-thread="${THREAD}"]`).getByText('The flaky tests run at night now.').waitFor({ timeout: 10_000 });
    await settled(page);
    assert.equal(await canvas.locator('g.object.chosen').count(), 0, 'the address chose the thread\'s object');
    await pane.locator(`[data-board-thread="${TO_ME}"]`).getByRole('button', { name: 'on “Elsewhere”' }).click();
    await settled(page);
    assert.equal(await canvas.locator('g.object.chosen').count(), 0, 'opening a thread in the pane chose its object');
    assert.deepEqual(failures, []);
  });
}

test('chromium: *Comment* in a chosen note\'s bar keeps the note in the room beside the pane (scene comments)', async (t) => {
  const browser = await sharedChromium(t);
  const near = { id: 'n0', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Near', color_token: 'yellow' };
  const note = { id: 'n1', kind: 'STICKY', x: 1100, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const { page, context, failures, canvas } = await open(browser, { elements: [near, note], width: 1280 });
  t.after(() => context.close());
  await canvas.locator('g.object[data-id=n1]').click();
  await page.locator('[data-board-bar]').getByRole('button', { name: 'Comment', exact: true }).click();
  const pane = page.locator('[data-board-side]');
  await pane.getByRole('textbox', { name: 'New comment' }).waitFor({ timeout: 5_000 });
  const beside = () => {
    const at = document.querySelector('[role="application"] g.object[data-id="n1"]')?.getBoundingClientRect();
    const side = document.querySelector('[data-board-side]')?.getBoundingClientRect();
    return !!at && !!side && at.left >= 0 && at.right <= side.left;
  };
  await page.waitForFunction(beside, null, { timeout: 5_000 }).catch(() => {});
  assert.equal(await page.evaluate(beside), true, 'the note commented on lies under the pane');
  assert.deepEqual(failures, []);
});

/** The comments pane opened on a board of one note with the threads given. */
async function openComments(browser, comments) {
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const opened = await open(browser, { elements: [note], comments });
  await opened.page.locator('[data-board-sheet=comments]').click();
  const pane = opened.page.locator('[data-board-side]');
  // Read once the counts name the threads given.
  await pane.getByRole('radio', { name: `Resolved · ${comments.filter((each) => each.resolved).length}` }).waitFor({ timeout: 10_000 });
  await opened.page.waitForFunction((count) => document.querySelectorAll('[data-board-side] [data-board-thread]').length === count, comments.filter((each) => !each.resolved && !each.parent_id).length, { timeout: 10_000 });
  return { ...opened, pane };
}

test('chromium: a folded thread opens on a press on its first comment\'s words, not where the words were dragged across to select them (scene comments)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, pane } = await openComments(browser, [comment(THREAD, { author_id: OTHER.id, body: 'Please look at the lane' })]);
  t.after(() => context.close());
  const thread = pane.locator(`[data-board-thread="${THREAD}"]`);
  assert.equal(await thread.getByRole('button', { name: 'Reply' }).count(), 0);
  const words = thread.getByText('Please look at the lane');
  const box = await words.boundingBox();
  await page.mouse.move(box.x + 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width - 2, box.y + box.height / 2, { steps: 5 });
  await page.mouse.up();
  assert.notEqual(await page.evaluate(() => getSelection().toString()), '', 'the drag selected no words');
  assert.equal(await thread.getByRole('button', { name: 'Reply' }).count(), 0, 'a drag that selected the words opened the thread');
  await words.click();
  await thread.getByRole('button', { name: 'Reply' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: under *Open* the pane says none is open while resolved threads stand, not that the board has none (scene comments)', async (t) => {
  const browser = await sharedChromium(t);
  const { context, failures, pane } = await openComments(browser, [
    comment(DONE, { author_id: OTHER.id, element_id: null, x: 600, y: 0, body: 'Booked the room.', resolved: true, resolved_at: '2026-12-05T11:00:00Z', resolved_by: OTHER.id }),
  ]);
  t.after(() => context.close());
  await pane.getByText('No open comments.').waitFor({ timeout: 10_000 });
  assert.equal(await pane.getByText('No comments yet.').count(), 0);
  assert.deepEqual(failures, []);
});

test('chromium: a person named in a comment stands as one chip on one line where the name fits one (scene comments)', async (t) => {
  const browser = await sharedChromium(t);
  // Words of every length before each chip, so some chip meets a line's end.
  const chips = Array.from({ length: 24 }, (_, i) => `${'x'.repeat(i + 1)} ${mention(OTHER.id, 'Mara Lind')}`).join(' ');
  const { context, failures, pane } = await openComments(browser, [comment(THREAD, { author_id: OTHER.id, body: `Please look ${chips}` })]);
  t.after(() => context.close());
  const thread = pane.locator(`[data-board-thread="${THREAD}"]`);
  const broken = await thread.getByText('@Mara Lind', { exact: true }).evaluateAll((all) => all.filter((each) => each.getClientRects().length > 1).length);
  assert.equal(broken, 0, 'a chip broke inside its name');
  assert.deepEqual(failures, []);
});

test('chromium: a comment rewritten in place shows a person it names as @Name and sends their address back (UC-CNV-09 check 8)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const comments = [comment(THREAD, { body: `${mention(OTHER.id, 'Mara Lind')} can you list them?` })];
  const { page, context, failures } = await open(browser, { elements: [note], comments, path: `/whiteboards/${BOARD_ID}?comment=${THREAD}` });
  t.after(() => context.close());
  const thread = page.locator(`[data-board-side] [data-board-thread="${THREAD}"]`);
  await thread.getByText('@Mara Lind').waitFor({ timeout: 10_000 });
  await thread.getByRole('button', { name: 'Edit' }).click();
  const field = thread.getByRole('textbox', { name: 'Edit' });
  assert.equal(await field.inputValue(), '@Mara Lind can you list them?');
  await field.fill('@Mara Lind can you list all twelve by Friday?');
  const sent = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(`/whiteboard-comments/${THREAD}`));
  await thread.getByRole('button', { name: 'Save' }).click();
  assert.deepEqual((await sent).postDataJSON(), { body: `${mention(OTHER.id, 'Mara Lind')} can you list all twelve by Friday?` });
  await thread.getByText('can you list all twelve by Friday?').waitFor({ timeout: 10_000 });
  assert.equal(await thread.getByText('hubtask:person').count(), 0, 'the address shows as words');
  assert.deepEqual(failures, []);
});

test('chromium: a person chosen into a rewrite is sent as their address beside those it named (UC-CNV-09 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const comments = [comment(THREAD, { body: 'Can you list them?' })];
  const { page, context, failures } = await open(browser, { elements: [note], comments, path: `/whiteboards/${BOARD_ID}?comment=${THREAD}` });
  t.after(() => context.close());
  const thread = page.locator(`[data-board-side] [data-board-thread="${THREAD}"]`);
  await thread.getByRole('button', { name: 'Edit' }).click();
  const field = thread.getByRole('textbox', { name: 'Edit' });
  await thread.getByRole('button', { name: /Name someone/u }).click();
  await page.getByRole('option', { name: /Mara Lind/u }).click();
  assert.equal(await field.inputValue(), 'Can you list them? @Mara Lind ', 'the rewrite shows the person by name');
  const sent = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(`/whiteboard-comments/${THREAD}`));
  await thread.getByRole('button', { name: 'Save' }).click();
  assert.deepEqual((await sent).postDataJSON(), { body: `Can you list them? ${mention(OTHER.id, 'Mara Lind')}` });
  await thread.getByText('@Mara Lind', { exact: true }).waitFor({ timeout: 10_000 });
  assert.deepEqual(failures, []);
});

test('chromium: a thread at a note private mode covers names no words of it to someone else', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'A secret idea', color_token: 'red', covered_by: OTHER.id };
  const { page, context, failures } = await open(browser, { elements: [note], comments: [comment(THREAD, { author_id: OTHER.id })], writable: false, path: `/whiteboards/${BOARD_ID}?comment=${THREAD}` });
  t.after(() => context.close());
  const thread = page.locator(`[data-board-side] [data-board-thread="${THREAD}"]`);
  await thread.getByRole('button', { name: 'Sticky note' }).waitFor({ timeout: 10_000 });
  assert.equal(await page.locator('[data-board-side]').getByText('A secret idea').count(), 0, 'the pane shows the covered words');
  assert.deepEqual(failures, []);
});

test('chromium: a thread asked for that the board does not hold is said not to be found, and the board opens showing what it holds', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 2400, y: 1600, width: 180, height: 150, text: 'Far away', color_token: 'red' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note], comments: [comment(THREAD)], path: `/whiteboards/${BOARD_ID}?comment=${DONE}` });
  t.after(() => context.close());
  await page.locator('[data-board-side]').getByText('This comment could not be found, or you may not see it.').waitFor({ timeout: 10_000 });
  await page.waitForFunction(() => {
    const at = document.querySelector('[role="application"] g.object[data-id="n1"]')?.getBoundingClientRect();
    return !!at && at.left >= 0 && at.right <= window.innerWidth && at.top >= 0 && at.bottom <= window.innerHeight;
  }, null, { timeout: 10_000 }).catch(() => {});
  const shown = await canvas.locator('g.object[data-id=n1]').boundingBox();
  assert.ok(shown && shown.x >= 0 && shown.x + shown.width <= 1280 && shown.y >= 0 && shown.y + shown.height <= 860, `the board did not open on what it holds: ${JSON.stringify(shown)}`);
  assert.deepEqual(failures, []);
});

test('chromium: a thread asked for whose comments cannot be read: the pane says so, and the board opens showing what it holds', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 2400, y: 1600, width: 180, height: 150, text: 'Far away', color_token: 'red' };
  const near = { id: 'n0', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Near', color_token: 'yellow' };
  const { page, context, failures, canvas, requested } = await open(browser, { elements: [near, note], writable: false, path: `/whiteboards/${BOARD_ID}?comment=${THREAD}`, failComments: true });
  t.after(() => context.close());
  await page.locator('[data-board-side]').getByText(/^This needs a connection\./u).first().waitFor({ timeout: 10_000 });
  // The stream asked to be come back to in an hour: no reconnect - its catch-up, then the comments
  // read again - takes the *Try again* away from under the person's pointer.
  const isComments = (at) => at.endsWith(`/whiteboards/${BOARD_ID}/comments`);
  const step = (at) => (at.endsWith('/api/v1/stream') ? 'stream' : at.endsWith('/api/v1/sync:pull') ? 'pull' : isComments(at) ? 'comments' : undefined);
  const steps = () => requested.map(step).filter(Boolean).join(',');
  const afterReconnect = /stream,(?:[a-z]+,)*pull,(?:[a-z]+,)*comments/u;
  const isReadAgain = afterReconnect.test(steps()) || await page.waitForRequest((request) => isComments(new URL(request.url()).pathname) && /stream,(?:[a-z]+,)*pull/u.test(steps()), { timeout: 2_000 })
    .then(() => true, () => false);
  assert.equal(isReadAgain, false, `the comments were read again after a reconnect: ${steps()}`);
  assert.equal(await page.locator('[data-board-side]').getByText('No comments yet.').count(), 0, 'a failed read reads as a board without comments');
  // No counts while the read has failed: nothing is known to count.
  const views = page.locator('[data-board-side]').getByRole('radiogroup', { name: 'Which comments' });
  assert.deepEqual((await views.getByRole('radio').allTextContents()).map((each) => each.trim()), ['Open', 'Resolved'], 'the failed read is counted as no comments');
  await page.waitForFunction(() => {
    const at = document.querySelector('[role="application"] g.object[data-id="n1"]')?.getBoundingClientRect();
    return !!at && at.left >= 0 && at.right <= window.innerWidth && at.top >= 0 && at.bottom <= window.innerHeight;
  }, null, { timeout: 10_000 }).catch(() => {});
  const shown = await canvas.locator('g.object[data-id=n1]').boundingBox();
  assert.ok(shown && shown.x >= 0 && shown.x + shown.width <= 1280 && shown.y >= 0 && shown.y + shown.height <= 860, `the board did not open on what it holds: ${JSON.stringify(shown)}`);
  // A list that could not be read offers to read it again; read, the threads stand.
  await page.route(`**/api/v1/whiteboards/${BOARD_ID}/comments`, (route) => route.fulfill({ json: { data: [comment(THREAD)] } }));
  await page.locator('[data-board-side]').getByRole('button', { name: 'Try again' }).click();
  await page.locator(`[data-board-thread="${THREAD}"]`).waitFor({ timeout: 10_000 });
  // Read, the board goes to the thread asked for: its note in the middle of the room beside the pane.
  const inMiddle = () => {
    const at = document.querySelector('[role="application"] g.object[data-id="n1"]')?.getBoundingClientRect();
    const pane = document.querySelector('[data-board-side]')?.getBoundingClientRect();
    if (!at || !pane) return false;
    const [x, y] = [at.left + at.width / 2, at.top + at.height / 2];
    return x > pane.left * 0.3 && x < pane.left * 0.7 && y > window.innerHeight * 0.3 && y < window.innerHeight * 0.7;
  };
  await page.waitForFunction(inMiddle, null, { timeout: 10_000 }).catch(() => {});
  assert.equal(await page.evaluate(inMiddle), true, 'the board did not go to the thread once its comments were read');
  assert.deepEqual(failures, []);
});

const version = (seq, elements, extra = {}) => ({ seq, title: 'Retro', author_id: OTHER.id, name: null, element_count: elements.length, created_at: `2026-11-2${seq}T16:05:00Z`, elements, ...extra });
const NOW = [
  { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Words of now', color_token: 'yellow' },
  { id: 'n2', kind: 'STICKY', x: 240, y: 0, width: 180, height: 150, text: 'Added later', color_token: 'green' },
];
const OLD = [
  { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Words of then', color_token: 'yellow' },
  { id: 'n3', kind: 'STICKY', x: 0, y: 240, width: 180, height: 150, text: 'Gone since', color_token: 'blue' },
];
const VERSIONS = [version(2, NOW), version(1, OLD, { name: 'Before the retro' })];

/** The words the canvas draws, in its order. */
const drawnWords = (page) => page.getByRole('application').locator('g.object[data-id]').evaluateAll((all) => all.map((each) => `${each.dataset.id}:${each.textContent.trim()}`));

test('chromium: a version looked at is drawn read-only with a band across the board, and Escape and *Back to now* leave it (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  const writes = [];
  page.on('request', (request) => { if (request.method() !== 'GET' && request.url().includes('/whiteboards/')) writes.push(request.url()); });
  await page.locator('[data-board-sheet=history]').click();
  const pane = page.locator('[data-board-side]');
  const looked = pane.getByRole('radio', { name: /Before the retro/ });
  await looked.check();
  const band = page.getByRole('status').filter({ hasText: 'read only. Nothing here changes the whiteboard.' });
  await band.waitFor({ timeout: 10_000 });
  assert.match(await band.textContent(), /As of /);
  await page.waitForFunction(() => document.querySelector('[role="application"] g.object[data-id="n3"]'), null, { timeout: 5_000 });
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of then', 'n3:Gone since']);
  assert.equal(await looked.isChecked(), true);
  assert.equal(await band.getByRole('button', { name: 'Bring this back' }).count(), 1, 'a writer is not offered Bring this back');
  // The dock holds only what does not write; a key that writes writes nothing.
  assert.equal(await page.locator('[data-board-tools] button').count(), 2, 'the dock offers more than choosing and the hand');
  // An object the live board holds too: deleted and taken back while looked at, it must stand live after.
  await canvas.locator('g.object[data-id=n1]').click();
  await page.keyboard.press('Delete');
  await page.keyboard.press('ControlOrMeta+z');
  await page.keyboard.press('n');
  await page.keyboard.press('ArrowRight');
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of then', 'n3:Gone since'], 'a key changed the version looked at');
  assert.match(await page.locator('[data-board-status]').textContent(), /As of /, 'the title island does not say a version is looked at');

  // Escape on the board: the board as it stands again.
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  await band.waitFor({ state: 'detached', timeout: 5_000 });
  await page.waitForFunction(() => document.querySelector('[role="application"] g.object[data-id="n2"]'), null, { timeout: 5_000 });
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of now', 'n2:Added later']);
  assert.equal(await pane.getByRole('radio', { name: 'Now' }).isChecked(), true);

  // And by the band's *Back to now*.
  await looked.check();
  await band.waitFor({ timeout: 10_000 });
  await band.getByRole('button', { name: 'Back to now' }).click();
  await band.waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of now', 'n2:Added later']);
  assert.deepEqual(writes, [], 'looking at a version wrote');
  // The next save, of a change made now, holds the live objects as they stood: the keys pressed while
  // looking reached neither the live document nor its history.
  const next = saveWhere(page, (elements) => elements.length > 2);
  await canvas.focus();
  await page.keyboard.press('n');
  // Where they stand too: a move reaches no drawn word, only the saved place.
  const kept = (await next).postDataJSON().elements.filter((e) => e.id === 'n1' || e.id === 'n2').map((e) => `${e.id}:${e.text}@${e.x},${e.y}`).sort();
  assert.deepEqual(kept, ['n1:Words of now@0,0', 'n2:Added later@240,0'], 'what was done while looking changed the live board');
  assert.deepEqual(failures, []);
});

test('chromium: at 390 choosing a version closes the history sheet, so the version is seen under the band; reopened, the sheet has it chosen, and *Now* keeps the sheet (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })), width: 390, height: 844 });
  t.after(() => context.close());
  const sheet = page.locator('[data-board-side]');
  // On a phone the history is under the title bar's ⋯.
  const openHistory = async () => {
    await page.locator('[data-opener="board-menu"]').click();
    await page.getByRole('menu', { name: 'More on this whiteboard' }).getByRole('menuitem', { name: 'History' }).click();
  };
  await openHistory();
  // A click, not a check: the radio leaves with the sheet.
  await sheet.getByRole('radio', { name: /Before the retro/ }).click();
  const band = page.getByRole('status').filter({ hasText: 'read only. Nothing here changes the whiteboard.' });
  await band.waitFor({ timeout: 10_000 });
  await sheet.getByRole('radio', { name: 'Now' }).waitFor({ state: 'detached', timeout: 5_000 });
  // The version's objects stand in the room between the band and the dock, none under the sheet.
  await page.waitForFunction(() => document.querySelector('[role="application"] g.object[data-id="n3"]'), null, { timeout: 5_000 });
  const room = { top: (await band.boundingBox()).y, bottom: (await page.locator('[data-board-tools]').boundingBox()).y };
  for (const id of ['n1', 'n3']) {
    const at = await page.locator(`[role="application"] g.object[data-id="${id}"]`).boundingBox();
    assert.ok(at.y + at.height > room.top && at.y < room.bottom && at.width > 0, `${id} of the version is not seen: ${JSON.stringify(at)} in ${JSON.stringify(room)}`);
  }
  await openHistory();
  assert.equal(await sheet.getByRole('radio', { name: /Before the retro/ }).isChecked(), true, 'the sheet reopened does not have the version chosen');
  await sheet.getByRole('radio', { name: 'Now' }).check();
  await band.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await sheet.getByRole('radio', { name: 'Now' }).isChecked(), true, 'choosing *Now* closed the sheet');
  assert.deepEqual(failures, []);
});

test('chromium: Ctrl+Z while a version is looked at takes back nothing on the live board, and the board\'s *Undo* toast closes as looking starts (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  // A live note removed: its toast offers *Undo*.
  await canvas.locator('g.object[data-id=n2]').click();
  await page.keyboard.press('Delete');
  const removed = page.locator('.toast').filter({ has: page.getByRole('button', { name: 'Undo' }) });
  await removed.waitFor({ timeout: 5_000 });
  await page.locator('[data-board-sheet=history]').click();
  await page.locator('[data-board-side]').getByRole('radio', { name: /Before the retro/ }).check();
  await looked(page).waitFor({ timeout: 10_000 });
  // The key is pressed on the board, where its handler is, as after a click on it.
  await canvas.focus();
  await page.keyboard.press('ControlOrMeta+z');
  await page.locator('.toast').filter({ hasText: 'Back to now to change the whiteboard.' }).waitFor({ timeout: 5_000 });
  assert.equal(await removed.count(), 0, 'a toast offers an *Undo* that would change the live board unseen');
  await looked(page).getByRole('button', { name: 'Back to now' }).click();
  await looked(page).waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of now'], 'the key took the removal back while a version was looked at');
  // The next save, of a change made now, still lacks the removed note.
  const next = saveWhere(page, (elements) => elements.some((e) => e.id !== 'n1' && e.id !== 'n2'));
  await canvas.focus();
  await page.keyboard.press('n');
  assert.deepEqual((await next).postDataJSON().elements.filter((e) => e.id === 'n2'), [], 'the live board got the removed note back');
  assert.deepEqual(failures, []);
});

test('chromium: a version brought back over another closes the first one\'s message, whose *Undo* could change nothing; the second\'s *Undo* takes it back', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  const pane = page.locator('[data-board-side]');
  // From a version's own menu, without looking at it: looking would close every message itself.
  // The pane lists the newest first: version 2 (as the board stands), then version 1.
  const bringBack = async (row) => {
    await pane.getByRole('button', { name: 'More for this version' }).nth(row).click();
    await page.getByRole('menuitem', { name: 'Bring back' }).click();
    await page.getByRole('dialog', { name: 'Bring this version back for everyone?' }).getByRole('button', { name: 'Bring it back' }).click();
  };
  const said = page.locator('.toast').filter({ hasText: 'is back on the whiteboard' });
  await page.locator('[data-board-sheet=history]').click();
  await bringBack(1);
  await said.getByRole('button', { name: 'Undo' }).waitFor({ timeout: 5_000 });
  await page.waitForFunction(() => document.querySelector('[role="application"] g.object[data-id="n3"]'), null, { timeout: 5_000 });
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of then', 'n3:Gone since']);

  // The other version over it: every object the first one changed holds a later value. Its saves
  // are held, as on a slow network: the board shows the version before they are answered.
  const held = { routes: [], isOpen: false };
  await page.route(`**/api/v1/whiteboards/${BOARD_ID}`, (route) => (held.isOpen || route.request().method() !== 'PATCH' ? route.fallback() : held.routes.push(route)));
  await bringBack(0);
  await page.waitForFunction(() => document.querySelector('[role="application"] g.object[data-id="n2"]'), null, { timeout: 5_000 });
  // Once the board shows the version, its message stands, and the first one's is gone. The walk
  // proves that only while a save is held: one answered already would let the message wait on it.
  assert.ok(held.routes.length >= 1, 'no save was held, so the walk proved nothing about the version before its save');
  assert.equal(await said.count(), 1, 'the board shows the version with no message, or the first version\'s message still offers an *Undo* that changes nothing');
  assert.match(await said.textContent(), /The version of .+ is back on the whiteboard/u, 'the message standing is not the brought-back version\'s');
  held.isOpen = true;
  await Promise.all(held.routes.map((route) => route.fallback()));
  await said.getByRole('button', { name: 'Undo' }).click();
  await page.waitForFunction(() => document.querySelector('[role="application"] g.object[data-id="n3"]'), null, { timeout: 5_000 });
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of then', 'n3:Gone since'], 'the second version\'s *Undo* did not take it back');
  assert.deepEqual(failures, []);
});

test('chromium: a version brought back that the whiteboard already shows says so, offers no *Undo* and names no version', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  const named = [];
  page.on('request', (request) => { if (request.method() === 'PATCH' && /\/versions\/\d+$/u.test(new URL(request.url()).pathname)) named.push(request.url()); });
  await page.locator('[data-board-sheet=history]').click();
  // Version 2, the newest, holds the whiteboard as it stands.
  await page.locator('[data-board-side]').getByRole('button', { name: 'More for this version' }).first().click();
  await page.getByRole('menuitem', { name: 'Bring back' }).click();
  // Nothing would change, so nothing is asked.
  const said = page.locator('.toast').filter({ hasText: 'already shows the version of' });
  await said.waitFor({ timeout: 5_000 });
  assert.match(await said.textContent(), /Nothing changed\./u);
  assert.equal(await said.getByRole('button', { name: 'Undo' }).count(), 0, 'the message offers an *Undo* that changes nothing');
  assert.equal(await page.locator('.toast').filter({ hasText: 'is back on the whiteboard' }).count(), 0);
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of now', 'n2:Added later']);
  assert.deepEqual(named, [], 'a version was named "Before bringing back" though nothing was brought back');
  assert.equal(await page.getByRole('dialog', { name: 'Bring this version back for everyone?' }).count(), 0, 'the version the board shows was asked for');
  assert.deepEqual(failures, []);
});

test('chromium: Ctrl+Z and redo on the board while a version is looked at say why once, seen and heard, and change nothing (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  // A live note removed before looking: there is something to take back.
  await canvas.locator('g.object[data-id=n2]').click();
  await page.keyboard.press('Delete');
  await canvas.locator('g.object[data-id=n2]').waitFor({ state: 'detached', timeout: 5_000 });
  await page.locator('[data-board-sheet=history]').click();
  await page.locator('[data-board-side]').getByRole('radio', { name: /Before the retro/ }).check();
  await looked(page).waitFor({ timeout: 10_000 });
  const reason = page.locator('.toast').filter({ hasText: 'Back to now to change the whiteboard.' });
  await canvas.focus();
  await page.keyboard.press('ControlOrMeta+z');
  await reason.waitFor({ timeout: 5_000 });
  await page.locator('#announcer, [aria-live]').filter({ hasText: 'Back to now to change the whiteboard.' }).first().waitFor({ state: 'attached', timeout: 5_000 });
  // Pressed again while it stands, and as redo: still the one message.
  await page.keyboard.press('ControlOrMeta+z');
  await page.keyboard.press('ControlOrMeta+Shift+z');
  await page.keyboard.press('ControlOrMeta+y');
  assert.equal(await reason.count(), 1, 'a second message was added while the first stood');
  await looked(page).getByRole('button', { name: 'Back to now' }).click();
  await looked(page).waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of now'], 'undo or redo changed the live board while a version was looked at');
  assert.deepEqual(failures, []);
});

const FRAMED = [...NOW, { id: 'f1', kind: 'FRAME', x: -40, y: -60, width: 500, height: 260, text: 'Sprint' }];
const looked = (page) => page.getByRole('status').filter({ hasText: 'read only. Nothing here changes the whiteboard.' });

test('chromium: Bring back on the version the board already shows asks nothing and says that nothing changed (UC-CNV-06)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  await canvas.locator('g.object').first().waitFor({ timeout: 10_000 });
  await page.locator('[data-board-sheet=history]').click();
  const sheet = page.locator('[data-board-side]');
  await sheet.getByRole('button', { name: 'More for this version' }).first().click();
  await page.getByRole('menuitem', { name: 'Bring back' }).click();
  await page.locator('.toast', { hasText: 'The whiteboard already shows the version of' }).waitFor({ timeout: 5_000 });
  assert.equal(await page.getByRole('dialog', { name: 'Bring this version back for everyone?' }).count(), 0, 'the version the board shows was asked for');
  // An older version is still asked for.
  await sheet.getByRole('button', { name: 'More for this version' }).nth(1).click();
  await page.getByRole('menuitem', { name: 'Bring back' }).click();
  await page.getByRole('dialog', { name: 'Bring this version back for everyone?' }).waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: while a version is looked at, nothing offered acts on the board now: no *Present*, no rename or trash, no comment pins; exports hold the version or wait (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: FRAMED, comments: [comment(THREAD)], versions: [version(2, FRAMED), version(1, [...OLD, FRAMED[2]], { name: 'Before the retro' })] });
  t.after(() => context.close());
  const pin = canvas.getByRole('button', { name: 'Comment, 1 in the thread' });
  await pin.waitFor({ timeout: 10_000 });
  const present = page.locator('[data-board-present]');
  assert.equal(await present.isDisabled(), false, 'Present is not offered on a board with frames');
  await page.locator('[data-board-sheet=history]').click();
  await page.locator('[data-board-side]').getByRole('radio', { name: /Before the retro/ }).check();
  await looked(page).waitFor({ timeout: 10_000 });
  // a: *Present* waits, with its reason.
  assert.equal(await present.isDisabled(), true, 'Present is offered on a version looked at');
  await page.getByText('Back to now to present.').first().waitFor({ state: 'attached', timeout: 5_000 });
  // c: today's pins are not drawn over the version.
  assert.equal(await pin.count(), 0, 'today\'s comment pin is drawn over the version');
  // d: the board's own verbs wait, with their reason.
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  for (const name of ['Rename', 'Move to the trash']) assert.equal(await page.getByRole('menuitem', { name }).getAttribute('aria-disabled'), 'true', `${name} is offered on a version looked at`);
  await page.getByText('Back to now to change the whiteboard.').first().waitFor({ state: 'attached', timeout: 5_000 });
  await page.keyboard.press('Escape');
  // b: the export pane says what a picture holds; what the server builds from the live board waits.
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Export…' }).click();
  const pane = page.locator('[data-board-side]');
  await pane.locator('[data-export-looking]').filter({ hasText: /^As of / }).waitFor({ timeout: 5_000 });
  for (const name of [/Hubtask package/u, /Notes as CSV/u]) assert.equal(await pane.getByRole('radio', { name }).isDisabled(), true, `${name} is offered on a version looked at`);
  await pane.getByText('Back to now to export the whiteboard itself.').first().waitFor({ state: 'attached', timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: an SVG exported while a version is looked at carries that version, not the board now (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=history]').click();
  await page.locator('[data-board-side]').getByRole('radio', { name: /Before the retro/ }).check();
  await looked(page).waitFor({ timeout: 10_000 });
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Export…' }).click();
  const pane = page.locator('[data-board-side]');
  await pane.getByRole('radio', { name: /^SVG/u }).check();
  const download = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Export SVG' }).click();
  const svg = await (await (await download).createReadStream()).toArray().then((chunks) => Buffer.concat(chunks).toString('utf8'));
  assert.ok(svg.includes('Gone since') && !svg.includes('Added later'), 'the picture does not draw the version');
  // The board the picture carries, for an import, is the version too.
  const carried = JSON.parse(Buffer.from(/<hubtask-board[^>]*>([^<]+)<\/hubtask-board>/u.exec(svg)[1], 'base64').toString('utf8'));
  assert.deepEqual(carried.elements.map((e) => `${e.id}:${e.text}`).sort(), ['n1:Words of then', 'n3:Gone since'], 'the board the picture carries is the board now');
  assert.deepEqual(failures, []);
});

test('chromium: a writer whose save fails learns it while a version is looked at (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures, canvas } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  await page.route(`**/api/v1/whiteboards/${BOARD_ID}`, (route) => (route.request().method() === 'PATCH'
    ? route.fulfill({ status: 422, contentType: 'application/problem+json', json: {
      type: 'about:blank', title: 'validation.failed', status: 422, code: 'validation.failed', detail_code: 'whiteboards.scene_too_large',
      params: { maximum: '4194304', size: '4200311' }, field_errors: [{ path: '/elements', code: 'whiteboards.scene_too_large' }],
    } })
    : route.fallback()));
  await canvas.focus();
  await page.keyboard.press('n');
  const status = page.locator('[data-board-status]').first();
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Not saved'), null, { timeout: 20_000 });
  await page.locator('[data-board-sheet=history]').click();
  await page.locator('[data-board-side]').getByRole('radio', { name: /Before the retro/ }).check();
  await looked(page).waitFor({ timeout: 10_000 });
  assert.match(await status.textContent(), /Not saved/u, 'a failed save is not said while a version is looked at');
  assert.deepEqual(failures, []);
});

test('chromium: a writer looking at a version still counts among those who may vote (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=session]').click();
  await page.locator('[data-board-part=session]').getByRole('button', { name: 'Start a vote' }).click();
  await page.locator('[data-board-session]').waitFor({ timeout: 10_000 });
  await page.locator('[data-board-sheet=history]').click();
  await page.locator('[data-board-side]').getByRole('radio', { name: /Before the retro/ }).check();
  await looked(page).waitFor({ timeout: 10_000 });
  await page.locator('[data-board-session]').getByText('0\u00a0of\u00a01 voted').waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: a version whose answer arrives after *Now* was chosen is not drawn (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=history]').click();
  const pane = page.locator('[data-board-side]');
  // The version's answer is held until *Now* has been chosen.
  let release;
  const held = new Promise((resolve) => { release = resolve; });
  const asked = page.waitForRequest((request) => /\/versions\/1$/u.test(new URL(request.url()).pathname));
  await page.route(/\/versions\/1$/u, async (route) => { await held; await route.fallback(); });
  await pane.getByRole('radio', { name: /Before the retro/ }).check();
  await asked;
  await pane.getByRole('radio', { name: 'Now' }).check();
  const answered = page.waitForResponse((response) => /\/versions\/1$/u.test(new URL(response.url()).pathname));
  release();
  await answered;
  // The late answer has been handed over; the board, the band and the radios still say *Now*.
  await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  assert.equal(await page.getByRole('status').filter({ hasText: 'read only. Nothing here changes the whiteboard.' }).count(), 0, 'the late version reopened');
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of now', 'n2:Added later']);
  assert.equal(await pane.getByRole('radio', { name: 'Now' }).isChecked(), true);
  assert.deepEqual(failures, []);
});

test('chromium: a version that cannot be read leaves the radios on *Now* (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=history]').click();
  const pane = page.locator('[data-board-side]');
  await page.route(/\/versions\/1$/u, (route) => route.abort('internetdisconnected'));
  const older = pane.getByRole('radio', { name: /Before the retro/ });
  // A click, not `check()`: the app puts the radios back on *Now*, and `check()` fails where it
  // does so before the driver reads the radio. What the radios say afterwards is asserted below.
  await older.click();
  await page.locator('.toast').first().waitFor({ timeout: 10_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-version="now"]')?.checked === true, null, { timeout: 5_000 }).catch(() => {});
  assert.equal(await pane.getByRole('radio', { name: 'Now' }).isChecked(), true, 'the radios do not say what the board shows');
  assert.equal(await older.isChecked(), false);
  assert.deepEqual(failures, []);
});

test('chromium: back to now, a card resolved before keeps its title while the board\'s cards are read again', async (t) => {
  const browser = await sharedChromium(t);
  const live = [JOINED[0], JOINED[1]];
  const { page, context, failures, canvas } = await open(browser, { elements: live, versions: [version(1, [JOINED[0]], { name: 'Only one card' })] });
  t.after(() => context.close());
  const later = canvas.locator('g.card[data-id=b]');
  // The drawn words, not the card's `<title>`, which holds the same text.
  const words = later.locator('text.words');
  await words.filter({ hasText: 'Offline orders' }).first().waitFor({ timeout: 10_000 });
  await page.locator('[data-board-sheet=history]').click();
  await page.locator('[data-board-side]').getByRole('radio', { name: /Only one card/ }).check();
  await later.waitFor({ state: 'detached', timeout: 10_000 });
  // The read of the board's cards after *Back to now* is held: what was resolved stands meanwhile.
  const held = [];
  await page.route('**/api/v1/references:resolve', (route) => { held.push(route); });
  await page.getByRole('status').getByRole('button', { name: 'Back to now' }).click();
  await later.waitFor({ timeout: 5_000 });
  assert.match((await words.allTextContents()).join(' '), /Offline orders/u, 'the card reads as not available until it is resolved again');
  assert.ok(held.length > 0, 'the board\'s cards were not read again');
  for (const route of held) await route.fallback();
  assert.deepEqual(failures, []);
});

test('chromium: *Bring this back* on a version looked at asks, then puts it on the board for everyone (UC-CNV-06 checks 3 and 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=history]').click();
  await page.locator('[data-board-side]').getByRole('radio', { name: /Before the retro/ }).check();
  const band = page.getByRole('status').filter({ hasText: 'read only. Nothing here changes the whiteboard.' });
  await band.getByRole('button', { name: 'Bring this back' }).click();
  const dialog = page.getByRole('dialog', { name: 'Bring this version back for everyone?' });
  await dialog.waitFor({ timeout: 5_000 });
  const saved = saveWhere(page, (elements) => elements.some((e) => e.id === 'n3'));
  await dialog.getByRole('button', { name: 'Bring it back' }).click();
  const sent = (await saved).postDataJSON().elements.map((e) => `${e.id}:${e.text}`).sort();
  assert.deepEqual(sent, ['n1:Words of then', 'n3:Gone since']);
  await band.waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual((await drawnWords(page)).sort(), ['n1:Words of then', 'n3:Gone since']);
  assert.deepEqual(failures, []);
});

test('chromium: a version\'s row names who saved it last, as its author member means, and how many objects it held (UC-CNV-06 checks 1 and 2)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })) });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=history]').click();
  const row = page.locator('[data-board-side] .row').filter({ has: page.getByRole('radio', { name: /Before the retro/ }) });
  await row.getByText('Saved by Mara Lind · 2 objects').waitFor({ timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: a reader looks at a version and is offered *Back to now* alone (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await open(browser, { elements: NOW, versions: VERSIONS.map((each) => ({ ...each })), writable: false });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=history]').click();
  await page.locator('[data-board-side]').getByRole('radio', { name: /Before the retro/ }).check();
  const band = page.getByRole('status').filter({ hasText: 'read only. Nothing here changes the whiteboard.' });
  await band.getByRole('button', { name: 'Back to now' }).waitFor({ timeout: 10_000 });
  assert.equal(await band.getByRole('button', { name: 'Bring this back' }).count(), 0, 'a reader is offered Bring this back');
  assert.equal(await page.locator('[data-board-side]').getByRole('button', { name: 'More for this version' }).count(), 0);
  await page.waitForFunction(() => document.querySelector('[role="application"] g.object[data-id="n3"]'), null, { timeout: 5_000 });
  assert.deepEqual(failures, []);
});

test('chromium: a version saved under private mode draws another\'s covered words covered, one\'s own readable (UC-CNV-06 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const covered = [
    { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Mine to read', color_token: 'yellow', covered_by: ACCOUNT.id },
    { id: 'n3', kind: 'STICKY', x: 0, y: 240, width: 180, height: 150, text: 'Not for you', color_token: 'blue', covered_by: OTHER.id },
  ];
  const { page, context, failures } = await open(browser, { elements: NOW, versions: [version(1, covered)] });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=history]').click();
  await page.locator('[data-board-side]').getByRole('radio').nth(1).check();
  await page.waitForFunction(() => document.querySelector('[role="application"] g.object[data-id="n3"]'), null, { timeout: 10_000 });
  const words = (await drawnWords(page)).join(' | ');
  assert.ok(words.includes('Mine to read'), `one's own covered words are not shown: ${words}`);
  assert.ok(!words.includes('Not for you'), `another's covered words are shown: ${words}`);
  assert.deepEqual(failures, []);
});

test('chromium: the pane\'s heading, focused as the pane opens from the keyboard, draws no focus ring: it is no field and no Tab stop', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const { page, context, failures } = await open(browser, { elements: [note] });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=comments]').focus();
  await page.keyboard.press('Enter');
  await page.waitForFunction(() => document.activeElement?.id === 'board-sheet-title', null, { timeout: 5_000 });
  assert.equal(await page.evaluate(() => getComputedStyle(document.activeElement).outlineStyle), 'none', 'the focused heading draws a ring');
  assert.deepEqual(failures, []);
});

test('chromium: a comment pinned with C stands where the board was clicked, and the composer says so (scene comments)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note] });
  t.after(() => context.close());
  await canvas.focus();
  await page.keyboard.press('c');
  const place = await screenOf(page, 400, 300);
  await page.mouse.click(place.x, place.y);
  const pane = page.locator('[data-board-side]');
  await pane.getByRole('textbox', { name: 'New comment' }).fill('The roadmap goes here');
  await pane.getByText('Pinned where you clicked.').waitFor({ timeout: 5_000 });
  const sent = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/comments`));
  await pane.getByRole('button', { name: 'Send', exact: true }).click();
  const body = (await sent).postDataJSON();
  assert.ok(Math.abs(body.x - 400) <= 2 && Math.abs(body.y - 300) <= 2 && body.element_id === undefined, `the comment is pinned at ${JSON.stringify(body)}`);
  await pane.locator('[data-board-thread]').getByText('The roadmap goes here').waitFor({ timeout: 10_000 });
  assert.deepEqual(failures, []);
});

test('chromium: the new thread\'s pin stands with the writer\'s initials where the board was clicked, until it is sent, Escape, another tool or the pane closes (scene comments)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note] });
  t.after(() => context.close());
  const pending = canvas.locator('[data-board-pending-pin]');
  const pane = page.locator('[data-board-side]');
  const pinAt = async () => {
    await canvas.focus();
    await page.keyboard.press('c');
    const place = await screenOf(page, 400, 300);
    await page.mouse.click(place.x, place.y);
    await pending.waitFor({ timeout: 5_000 });
  };
  await pinAt();
  assert.equal((await pending.locator('text').textContent()).trim(), 'JW', 'the pin does not carry the writer\'s initials');
  const drawn = await pending.locator('path').boundingBox();
  assert.equal((await pending.textContent()).replace('JW', '').trim(), 'Pinned where you clicked.');
  // Escape gives it up.
  await page.keyboard.press('Escape');
  await pending.waitFor({ state: 'detached', timeout: 5_000 });
  // Another tool gives it up, and the composer's line says it pins at the view again.
  await pinAt();
  await page.locator('[data-board-tools]').getByRole('button', { name: /^Pen/u }).click();
  await pending.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await pane.getByText('Pinned where you clicked.').count(), 0, 'the composer still says the pin stands where the board was clicked');
  await canvas.focus();
  await page.keyboard.press('Escape');
  // Closing the pane gives it up.
  await pinAt();
  await pane.getByRole('button', { name: 'Close' }).click();
  await pending.waitFor({ state: 'detached', timeout: 5_000 });
  // Opened again, the comments hold no pin given up.
  await page.getByRole('button', { name: 'Comments', exact: true }).click();
  await pane.getByRole('textbox', { name: 'New comment' }).waitFor({ timeout: 5_000 });
  assert.equal(await pending.count(), 0, 'a pin given up stands again');
  await pane.getByRole('button', { name: 'Close' }).click();
  // Sent, it is the thread's own pin.
  await pinAt();
  await pane.getByRole('textbox', { name: 'New comment' }).fill('The roadmap goes here');
  const sent = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/comments`));
  await pane.getByRole('button', { name: 'Send', exact: true }).click();
  const body = (await sent).postDataJSON();
  assert.ok(Math.abs(body.x - 400) <= 2 && Math.abs(body.y - 300) <= 2, `the comment is pinned at ${JSON.stringify(body)}`);
  await pending.waitFor({ state: 'detached', timeout: 10_000 });
  // The thread's own pin stands where the pending one stood: at the click.
  const own = await canvas.getByRole('button', { name: 'Comment, 1 in the thread' }).locator('path').boundingBox();
  assert.ok(Math.abs(own.x - drawn.x) <= 2 && Math.abs(own.y - drawn.y) <= 2, `the pending pin stood at ${JSON.stringify(drawn)}, the thread's at ${JSON.stringify(own)}`);
  assert.deepEqual(failures, []);
});

test('chromium: after C and a click the composer\'s field holds what is typed - no board key runs - and Escape there gives the pin up (scene comments)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note] });
  t.after(() => context.close());
  const pane = page.locator('[data-board-side]');
  const field = pane.getByRole('textbox', { name: 'New comment' });
  const pending = canvas.locator('[data-board-pending-pin]');
  const pinAt = async () => {
    await canvas.focus();
    await page.keyboard.press('c');
    const place = await screenOf(page, 400, 300);
    await page.mouse.click(place.x, place.y);
    await pending.waitFor({ timeout: 5_000 });
  };
  // The pane opens with the pin; once it stands open, a second pin goes into the field too.
  for (const round of ['pane closed', 'pane open']) {
    await pinAt();
    await page.waitForFunction(() => document.activeElement?.closest('[data-board-composer]') !== null, null, { timeout: 5_000 });
    const written = [];
    // A read that is a POST (`accounts:resolve`, `references:resolve`, the engine's catch-up
    // `sync:snapshot` and `sync:pull`, which may land while the keys are typed) writes nothing.
    const writes = (request) => { if (request.method() !== 'GET' && !/(?::resolve|\/sync:(?:snapshot|pull))$/u.test(request.url())) written.push(`${request.method()} ${new URL(request.url()).pathname}`); };
    page.on('request', writes);
    // L, F, S and N are the board's and the page's keys: the connector, the frame, the star, a note.
    await page.keyboard.type('Looks fine, sign it now');
    page.off('request', writes);
    assert.equal(await field.inputValue(), 'Looks fine, sign it now', `the field does not hold what was typed (${round})`);
    assert.equal(await canvas.locator('[data-id]').count(), 1, `a board key made an object (${round})`);
    assert.equal(await page.getByRole('toolbar', { name: 'Drawing tools' }).locator('[data-tool=select]').getAttribute('aria-pressed'), 'true', `a board key chose a tool (${round})`);
    assert.deepEqual(written, [], `a key wrote somewhere (${round})`);
    assert.equal(await pending.count(), 1, `the pin was given up while typing (${round})`);
    if (round === 'pane closed') {
      // Escape in the field gives the pin up, keeps the pane, and the board takes the keys again.
      await page.keyboard.press('Escape');
      await pending.waitFor({ state: 'detached', timeout: 5_000 });
      assert.equal(await pane.count(), 1, 'Escape in the field closed the pane');
      assert.equal(await canvas.evaluate((el) => el === document.activeElement || el.contains(document.activeElement)), true, 'the focus is not on the board after Escape');
      await field.fill('');
    }
  }
  const sent = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/comments`));
  await pane.getByRole('button', { name: 'Send', exact: true }).click();
  const body = (await sent).postDataJSON();
  assert.equal(body.body, 'Looks fine, sign it now');
  assert.ok(Math.abs(body.x - 400) <= 2 && Math.abs(body.y - 300) <= 2, `the comment is pinned at ${JSON.stringify(body)}`);
  await canvas.getByRole('button', { name: 'Comment, 1 in the thread' }).waitFor({ timeout: 10_000 });
  assert.deepEqual(failures, []);
});

test('chromium: C and a click on an object draw the pending pin where the thread\'s pin will stand, with its line, and the field takes the words (scene comments)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note] });
  t.after(() => context.close());
  const pane = page.locator('[data-board-side]');
  const pending = canvas.locator('[data-board-pending-pin]');
  await canvas.focus();
  await page.keyboard.press('c');
  const on = await screenOf(page, 90, 75);
  await page.mouse.click(on.x, on.y);
  await pending.waitFor({ timeout: 5_000 });
  assert.equal((await pending.textContent()).replace('JW', '').trim(), 'Pinned to the chosen object (Sticky note).');
  const drawn = await pending.locator('path').boundingBox();
  await page.waitForFunction(() => document.activeElement?.closest('[data-board-composer]') !== null, null, { timeout: 5_000 });
  await page.keyboard.type('Needs an owner');
  const sent = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/comments`));
  await pane.getByRole('button', { name: 'Send', exact: true }).click();
  const body = (await sent).postDataJSON();
  assert.equal(body.element_id, 'n1', `the comment is pinned at ${JSON.stringify(body)}`);
  assert.equal(body.body, 'Needs an owner');
  await pending.waitFor({ state: 'detached', timeout: 10_000 });
  const own = await canvas.getByRole('button', { name: 'Comment, 1 in the thread' }).locator('path').boundingBox();
  assert.ok(Math.abs(own.x - drawn.x) <= 2 && Math.abs(own.y - drawn.y) <= 2, `the pending pin stood at ${JSON.stringify(drawn)}, the thread's at ${JSON.stringify(own)}`);
  assert.deepEqual(failures, []);
});

test('chromium: while the board connects, C and a click still pin a new comment there: a comment is no change of the drawing (scene comments)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note], connecting: true });
  t.after(() => context.close());
  await page.locator('[data-board-status]').filter({ hasText: 'Connecting' }).waitFor({ timeout: 10_000 });
  await canvas.focus();
  await page.keyboard.press('c');
  const place = await screenOf(page, 400, 300);
  await page.mouse.click(place.x, place.y);
  await canvas.locator('[data-board-pending-pin]').waitFor({ timeout: 5_000 });
  const pane = page.locator('[data-board-side]');
  await pane.getByRole('textbox', { name: 'New comment' }).fill('Asked while connecting');
  const sent = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/comments`));
  await pane.getByRole('button', { name: 'Send', exact: true }).click();
  const body = (await sent).postDataJSON();
  assert.ok(Math.abs(body.x - 400) <= 2 && Math.abs(body.y - 300) <= 2, `the comment is pinned at ${JSON.stringify(body)}`);
  assert.deepEqual(failures, []);
});

test('chromium: a person chosen into a new comment or a reply shows as @Name and is sent as their address (UC-CNV-09)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note], comments: [comment(THREAD)] });
  t.after(() => context.close());
  await canvas.focus();
  await page.keyboard.press('c');
  const place = await screenOf(page, 400, 300);
  await page.mouse.click(place.x, place.y);
  const pane = page.locator('[data-board-side]');
  const field = pane.getByRole('textbox', { name: 'New comment' });
  await field.fill('Ask');
  const composer = pane.locator('[data-board-composer]');
  await composer.getByRole('button', { name: /Name someone/u }).click();
  await page.getByRole('option', { name: /Mara Lind/u }).click();
  assert.equal(await field.inputValue(), 'Ask @Mara Lind ', 'the new comment shows the address, not the name');
  await field.fill(`${await field.inputValue()}about the lane`);
  const sent = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/comments`));
  await pane.getByRole('button', { name: 'Send', exact: true }).click();
  assert.equal((await sent).postDataJSON().body, `Ask ${mention(OTHER.id, 'Mara Lind')} about the lane`);

  // A reply, the same way.
  const thread = pane.locator(`[data-board-thread="${THREAD}"]`);
  await thread.getByRole('button', { name: 'on “Flaky tests”' }).click();
  await thread.getByRole('button', { name: 'Reply' }).click();
  const reply = thread.getByRole('textbox', { name: 'Reply' });
  await reply.fill('Thanks');
  await thread.getByRole('button', { name: /Name someone/u }).click();
  await page.getByRole('option', { name: /Mara Lind/u }).click();
  assert.equal(await reply.inputValue(), 'Thanks @Mara Lind ', 'the reply shows the address, not the name');
  const replied = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/comments`));
  await thread.getByRole('button', { name: 'Send', exact: true }).click();
  assert.equal((await replied).postDataJSON().body, `Thanks ${mention(OTHER.id, 'Mara Lind')}`);
  assert.deepEqual(failures, []);
});

test('chromium: a person this device cannot name, chosen into a new comment or a reply, is stored as @ alone with their address (UC-CNV-09)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note], comments: [comment(THREAD)], nameless: [OTHER.id] });
  t.after(() => context.close());
  await canvas.focus();
  await page.keyboard.press('c');
  const place = await screenOf(page, 400, 300);
  await page.mouse.click(place.x, place.y);
  const pane = page.locator('[data-board-side]');
  const field = pane.getByRole('textbox', { name: 'New comment' });
  await field.fill('Ask');
  const composer = pane.locator('[data-board-composer]');
  await composer.getByRole('button', { name: /Name someone/u }).click();
  await page.getByRole('option', { name: /Somebody in this workspace/u }).click();
  // The field shows this device's word for the person; the comment stores none.
  assert.equal(await field.inputValue(), 'Ask @Somebody in this workspace ');
  await field.fill(`${await field.inputValue()}about the lane`);
  const sent = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/comments`));
  await pane.getByRole('button', { name: 'Send', exact: true }).click();
  assert.equal((await sent).postDataJSON().body, `Ask [@](hubtask:person/${OTHER.id}) about the lane`);

  // A reply, the same way.
  const thread = pane.locator(`[data-board-thread="${THREAD}"]`);
  await thread.getByRole('button', { name: 'on “Flaky tests”' }).click();
  await thread.getByRole('button', { name: 'Reply' }).click();
  const reply = thread.getByRole('textbox', { name: 'Reply' });
  await reply.fill('Thanks');
  await thread.getByRole('button', { name: /Name someone/u }).click();
  await page.getByRole('option', { name: /Somebody in this workspace/u }).click();
  assert.equal(await reply.inputValue(), 'Thanks @Somebody in this workspace ');
  const replied = page.waitForRequest((request) => request.method() === 'POST' && request.url().endsWith(`/whiteboards/${BOARD_ID}/comments`));
  await thread.getByRole('button', { name: 'Send', exact: true }).click();
  assert.equal((await replied).postDataJSON().body, `Thanks [@](hubtask:person/${OTHER.id})`);
  assert.deepEqual(failures, []);
});

// A person who is only named in a comment, stored as @ alone: the reader's app asks for their account
// with the authors' and words the mention itself.
for (const answers of [true, false]) {
  test(`chromium: a person named only as @ in another's comment reads, in the pane, ${answers ? 'as their name once their account is read' : 'as the unnamed word when their account cannot be read'} (UC-CNV-09)`, async (t) => {
    const browser = await sharedChromium(t);
    const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
    const body = `Ask [@](hubtask:person/${INVITED.id}) about the lane`;
    const { page, context, failures } = await open(browser, { elements: [note], comments: [comment(THREAD, { author_id: OTHER.id, body })], nameless: answers ? [] : [INVITED.id] });
    t.after(() => context.close());
    const asked = page.waitForRequest((request) => request.url().endsWith(`/accounts/${INVITED.id}`), { timeout: 10_000 });
    await page.locator('[data-board-sheet=comments]').click();
    await asked;
    const thread = page.locator(`[data-board-side] [data-board-thread="${THREAD}"]`);
    await thread.getByText('Mara Lind').first().waitFor({ timeout: 10_000 });
    await thread.getByText(`Ask @${answers ? INVITED.display_name : 'Somebody in this workspace'} about the lane`).waitFor({ timeout: 10_000 });
    assert.deepEqual(failures, []);
  });
}

test('chromium: a comment whose person address is malformed reads as its words and keeps every name of the pane from the batch read (UC-CNV-09)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const malformed = '[@x](hubtask:person/------------------------------------)';
  const comments = [
    comment(THREAD, { author_id: OTHER.id, body: `Ask ${mention(INVITED.id, '')} about the lane` }),
    comment(TO_ME, { author_id: OTHER.id, element_id: null, x: 400, y: 0, body: `see ${malformed}` }),
  ];
  const { page, context, failures, resolved } = await open(browser, { elements: [note], comments, batch: true });
  t.after(() => context.close());
  await page.locator('[data-board-sheet=comments]').click();
  const pane = page.locator('[data-board-side]');
  const first = pane.locator(`[data-board-thread="${THREAD}"]`);
  await first.getByText(`Ask @${INVITED.display_name} about the lane`).waitFor({ timeout: 10_000 });
  await first.getByText(OTHER.display_name).first().waitFor({ timeout: 5_000 });
  const second = pane.locator(`[data-board-thread="${TO_ME}"]`);
  await second.getByText(`see ${malformed}`).waitFor({ timeout: 5_000 });
  await second.getByText(OTHER.display_name).first().waitFor({ timeout: 5_000 });
  assert.ok(resolved.flat().includes(INVITED.id), 'the named person was not asked in the batch');
  assert.ok(!resolved.flat().some((id) => id.startsWith('-')), 'the malformed address was asked in the batch');
  assert.deepEqual(failures, []);
});

test('chromium: Escape in the person picker closes the picker only - the pending pin, the words and the pane stay; Escape again gives the pin up (UC-CNV-09)', async (t) => {
  const browser = await sharedChromium(t);
  const note = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Flaky tests', color_token: 'red' };
  const { page, context, failures, canvas } = await open(browser, { elements: [note], comments: [comment(THREAD)] });
  t.after(() => context.close());
  await canvas.focus();
  await page.keyboard.press('c');
  const place = await screenOf(page, 400, 300);
  await page.mouse.click(place.x, place.y);
  const pending = canvas.locator('[data-board-pending-pin]');
  await pending.waitFor({ timeout: 5_000 });
  const pane = page.locator('[data-board-side]');
  const field = pane.getByRole('textbox', { name: 'New comment' });
  await field.fill('Ask');
  const composer = pane.locator('[data-board-composer]');
  await composer.getByRole('button', { name: /Name someone/u }).click();
  const list = page.getByRole('option', { name: /Mara Lind/u });
  await list.waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await list.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await pending.count(), 1, 'Escape in the picker gave the pending pin up');
  assert.equal(await field.inputValue(), 'Ask', 'Escape in the picker lost the words');
  assert.equal(await pane.count(), 1, 'Escape in the picker closed the pane');
  // The picker is closed: Escape now gives the pin up, and the board takes the keys again.
  await page.keyboard.press('Escape');
  await pending.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await canvas.evaluate((el) => el === document.activeElement || el.contains(document.activeElement)), true, 'the focus is not on the board after the second Escape');

  // In a reply, the picker's Escape keeps the pane and the words too.
  const thread = pane.locator(`[data-board-thread="${THREAD}"]`);
  await thread.getByRole('button', { name: 'on “Flaky tests”' }).click();
  await thread.getByRole('button', { name: 'Reply' }).click();
  const reply = thread.getByRole('textbox', { name: 'Reply' });
  await reply.fill('Thanks');
  await thread.getByRole('button', { name: /Name someone/u }).click();
  await list.waitFor({ timeout: 5_000 });
  await page.keyboard.press('Escape');
  await list.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await pane.count(), 1, 'Escape in the reply\'s picker closed the pane');
  assert.equal(await reply.inputValue(), 'Thanks', 'Escape in the reply\'s picker lost the words');
  assert.deepEqual(failures, []);
});

test('chromium: a picture exported for others names a card out of the exporter\'s reach without "to you"', async (t) => {
  const browser = await sharedChromium(t);
  const hidden = { id: 'h1', kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind: 'ENTRY', id: '01a0e2e0-0000-7000-8000-00000000c0f9' } };
  const { page, context, failures, canvas } = await open(browser, { elements: [hidden] });
  t.after(() => context.close());
  await canvas.getByText('Not available to you').waitFor({ timeout: 10_000 });
  await page.getByRole('button', { name: 'More on this whiteboard' }).click();
  await page.getByRole('menuitem', { name: 'Export…' }).click();
  await page.locator('[data-board-side]').getByRole('radio', { name: /^SVG/u }).check();
  const download = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Export SVG' }).click();
  const svg = await (await (await download).createReadStream()).toArray().then((chunks) => Buffer.concat(chunks).toString('utf8'));
  assert.ok(svg.includes('>Not available<'), 'the picture does not name the card as not available');
  assert.ok(!svg.includes('to you'), 'the picture speaks to its reader as "you"');
  assert.deepEqual(failures, []);
});
