// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: a gate on the size of a page load. A signed-in token's bucket takes a third
// of its minute at once, 200 in multi mode (`RateLimitConfig.TokenDepth`, `deployment.md`); a
// screen whose first load sends more is refused 429 in part on every real installation. In a
// workspace of 30 hubs each of six screens - home, a hub, a collection, an entry, a page and a
// board - is opened cold, its content and the network's falling idle awaited, and the signed-in
// requests of its load counted: each stays at or below that depth (decisions.md D-40). In a
// workspace of 70 hubs home's first load sends more than the depth; answered by a bucket of that
// depth that refills 10 a second, the reads it refuses are asked again after `Retry-After` and each
// screen completes without the person doing anything. A board whose cards' first read is refused
// draws them once it is asked again, without a word of the refusal. Each screen opened cold at 10
// and at 60 hubs sends the same requests, but for the reads still owed one per hub (`OWED`): the
// hub list's `viewer` carries each hub's role, modules and pages to review.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sharedChromium } from './browser.mjs';
import { ACCOUNT, ALL, COLLECTIONS, ENTRIES, HUBS, PD, PD_BOARDS, PD_PAGES, WEB, boardRead, hub, hubRows, served, stubFor } from './kompassstub.mjs';

test.after(() => served.close());

/** The token's depth in multi mode: a third of 600 a minute. */
const TOKEN_DEPTH = 200;

/** The navigation workspace's hubs and as many more, to `count`, their ids past every other the stand-in gives: one that is a collection's too hides that collection. */
const hubsOf = (count) => [...HUBS, ...Array.from({ length: count - HUBS.length }, (_, i) => hub(10_000 + i, `Team ${i + 1}`, 'blue'))];

/**
 * The server's limiter for one token: `TOKEN_DEPTH` at once, refilled at 600 a minute; past it a
 * request is refused with the answer `RateLimit.go` gives. Unlike the server, it spares the copy's
 * catch-up (`/sync:`) and the stream (`/stream`), which `load` never hands it: their loop asks
 * again by itself and then reads every failed read again, which would hide whether a screen's own
 * read is asked again. Answers whether the request was refused.
 */
function limiter() {
  let tokens = TOKEN_DEPTH;
  let at = Date.now();
  return async (route) => {
    const now = Date.now();
    tokens = Math.min(TOKEN_DEPTH, tokens + ((now - at) / 1000) * 10);
    at = now;
    if (tokens >= 1) {
      tokens -= 1;
      return false;
    }
    await tooMany(route);
    return true;
  };
}

/** The limiter's refusal as `RateLimit.go` answers it. */
const tooMany = (route) => route.fulfill({
  status: 429, contentType: 'application/problem+json', headers: { 'Retry-After': '1' },
  json: { type: 'about:blank', title: 'rate_limited', status: 429, code: 'rate_limited', detail_code: 'access.rate_limit_exceeded', params: { level: 'credential' }, request_id: 'e2e-limited' },
});

/** The server's answer to a new live document: sync step 2 with an empty update, then its step 1. */
const EMPTY_DOCUMENT = Buffer.from([0, 1, 2, 0, 0]);
const ASK_STATE = Buffer.from([0, 0, 1, 0]);

const SCREENS = [
  { name: 'home', path: '/', ready: (page) => page.getByRole('button', { name: ACCOUNT.display_name }) },
  { name: 'a hub', path: `/hubs/${PD.id}`, ready: (page) => page.getByRole('heading', { name: PD.name }).first() },
  { name: 'a collection', path: `/collections/${WEB.id}`, ready: (page) => page.getByRole('heading', { name: WEB.name }).first() },
  { name: 'an entry', path: `/items/${ENTRIES[0].id}`, ready: (page) => page.getByText(ENTRIES[0].title).first() },
  { name: 'a page', path: `/pages/${PD_PAGES[0].id}`, ready: (page) => page.getByText('Welcome to the team.').first() },
  { name: 'a board', path: `/whiteboards/${PD_BOARDS[1].id}`, ready: (page) => page.getByRole('application') },
];

/**
 * Opens a screen cold in a workspace of `hubs` hubs and answers the signed-in requests of its load,
 * through a token's limiter where `limited` asks for one. Each read the limiter refused is awaited
 * until it was asked again and answered.
 */
async function load(browser, screen, { hubs = 30, limited = false, refuses: refusing, extra: more } = {}) {
  const HUB_LIST = hubsOf(hubs);
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const refuses = refusing ?? (limited ? limiter() : async () => false);
  /** Each request the limiter refused, by method and address, until the same is answered. */
  const waiting = new Set();
  const refused = [];
  const { handler: answer } = stubFor({
    modulesOn: ALL, owner: true,
    // The hubs are `hubs`, in the hub list and in the replica, beside the navigation workspace's
    // collections.
    extra: async (route, request, url) => {
      if (more && (await more(route, request, url))) return true;
      if (url.pathname.endsWith('/api/v1/containers') && url.searchParams.get('type') === 'HUB') {
        await route.fulfill({ json: { data: hubRows(HUB_LIST, url, ALL), page: { next_cursor: null, has_more: false } } });
        return true;
      }
      if (!url.pathname.endsWith('/api/v1/sync:snapshot')) return false;
      const records = [...HUB_LIST, ...COLLECTIONS].map((each) => JSON.stringify({ op: 'UPSERT', entity: 'container', entity_id: each.id, container_id: each.parent_id, payload: each }));
      await route.fulfill({ status: 200, contentType: 'application/x-ndjson', body: `${records.join('\n')}\n{"cursor":"c-e2e"}\n` });
      return true;
    },
  });
  const handler = async (route) => {
    const request = route.request();
    const key = `${request.method()} ${request.url()} ${request.postData() ?? ''}`;
    // The copy's catch-up and the stream are not refused: their loop asks again by itself, and its
    // next turn reads every failed read again, which would hide whether a screen's read is.
    const isSync = /\/api\/v1\/(sync:|stream$)/.test(new URL(request.url()).pathname);
    if (!isSync && (request.headers().authorization ?? '').startsWith('Bearer ') && (await refuses(route))) {
      refused.push(key);
      waiting.add(key);
      return;
    }
    waiting.delete(key);
    await answer(route);
  };
  await context.route('**/api/v1/**', handler);
  await context.routeWebSocket(/\/realtime\/documents\//, (ws) => {
    ws.onMessage(() => {});
    ws.send(EMPTY_DOCUMENT);
    ws.send(ASK_STATE);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));
  const signedIn = [];
  page.on('request', (request) => {
    if ((request.headers().authorization ?? '').startsWith('Bearer ')) signedIn.push(`${request.method()} ${new URL(request.url()).pathname}`);
  });
  await page.goto(`${served.origin}${screen.path}`);
  await screen.ready(page).waitFor({ timeout: 20_000 });
  await page.waitForLoadState('networkidle');
  // A read asked again after its wait comes after the network fell idle once.
  if (waiting.size > 0) await page.waitForResponse(() => waiting.size === 0, { timeout: 30_000 }).catch(() => {});
  await page.waitForLoadState('networkidle');
  const counted = [...signedIn];
  const refusal = await page.getByText(/Too many requests/).count();
  const cardsFailed = await page.getByText(/cards could not be read/).count();
  const cardDrawn = (await screen.ready(page).count()) > 0;
  await context.close();
  return { counted, failures, refused, unanswered: [...waiting.keys()], refusal, cardsFailed, cardDrawn };
}

for (const screen of SCREENS) {
  test(`chromium: the first load of ${screen.name} in a workspace of 30 hubs sends at most the token's depth of signed-in requests`, async (t) => {
    const { counted, failures } = await load(await sharedChromium(t), screen);
    assert.ok(counted.length <= TOKEN_DEPTH, `${screen.name} sent ${counted.length} signed-in requests in its load; the token's bucket takes ${TOKEN_DEPTH} at once`);
    t.diagnostic(`${screen.name}: ${counted.length} signed-in requests`);
    assert.deepEqual(failures, []);
  });
}

for (const screen of SCREENS) {
  test(`chromium: the first load of ${screen.name} in a workspace of 70 hubs completes though the token's bucket refuses reads`, async (t) => {
    const { counted, failures, refused, unanswered, refusal } = await load(await sharedChromium(t), screen, { hubs: 70, limited: true });
    t.diagnostic(`${screen.name}: ${counted.length} signed-in requests, ${refused.length} refused`);
    assert.deepEqual(unanswered, [], 'a refused read was not asked again');
    assert.equal(refusal, 0, `${screen.name} shows the refusal`);
    assert.deepEqual(failures, []);
    // Home sends more than the depth at 70 hubs (decisions.md D-40), so the limiter bites there: at
    // 40, since the hub list's `viewer`, it no longer does.
    if (screen.name === 'home') assert.ok(refused.length > 0, `home sent ${counted.length} and none was refused: the walk proves nothing`);
  });
}

/** Each request's address with its identifiers and query left out, counted. */
const shapes = (counted) => counted.reduce((all, each) => {
  const shape = each.replace(/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/g, '{id}');
  all.set(shape, (all.get(shape) ?? 0) + 1);
  return all;
}, new Map());

/**
 * The reads a page load still sends per hub, one each, which the hub list's `viewer` does not
 * replace: every screen asks each hub's options in use, which
 * `viewer` does not carry; home asks each hub for the desk's entries due and for its collections,
 * whose figures sort Today's lists and projects, as no read answers either across the hubs.
 */
const OWED = { all: ['GET /api/v1/containers/{id}/modules'], home: ['POST /api/v1/items:query', 'GET /api/v1/containers'] };

for (const screen of SCREENS) {
  test(`chromium: the first load of ${screen.name} sends as many signed-in requests in a workspace of 60 hubs as in one of 10, but for the reads still owed per hub`, async (t) => {
    const few = await load(await sharedChromium(t), screen, { hubs: 10 });
    const many = await load(await sharedChromium(t), screen, { hubs: 60 });
    t.diagnostic(`${screen.name}: ${few.counted.length} at 10 hubs, ${many.counted.length} at 60`);
    const [small, large] = [shapes(few.counted), shapes(many.counted)];
    const owed = [...OWED.all, ...(screen.name === 'home' ? OWED.home : [])];
    const grown = [...large].filter(([shape, count]) => count > (small.get(shape) ?? 0)).map(([shape, count]) => `${shape} ${small.get(shape) ?? 0} → ${count}`);
    const beyond = [...large].filter(([shape, count]) => count - (small.get(shape) ?? 0) > (owed.includes(shape) ? 50 : 0));
    assert.deepEqual(beyond.map(([shape]) => shape), [], `${screen.name} reads more with more hubs: ${grown.join('; ')}`);
    assert.deepEqual([...few.failures, ...many.failures], []);
  });
}

test('chromium: a board whose cards\' first read is refused draws the cards once it is asked again, and shows no refusal', async (t) => {
  const BOARD = PD_BOARDS[1];
  const PAGE = PD_PAGES[0];
  const card = { id: 'c1', kind: 'CARD', x: 80, y: 300, width: 260, height: 52, target: { kind: 'PAGE', id: PAGE.id } };
  let resolves = 0;
  const { failures, refused, unanswered, refusal, cardDrawn, cardsFailed } = await load(await sharedChromium(t), {
    name: 'a board with a card',
    path: `/whiteboards/${BOARD.id}`,
    // The card's drawn title: SVG text has no role.
    ready: (page) => page.getByRole('application').locator('text', { hasText: PAGE.title }),
  }, {
    // The first `references:resolve` is refused, as a bucket emptied by the load before it would.
    refuses: async (route) => {
      if (!route.request().url().endsWith('/references:resolve') || (resolves += 1) > 1) return false;
      await tooMany(route);
      return true;
    },
    extra: async (route, request, url) => {
      if (url.pathname.endsWith(`/whiteboards/${BOARD.id}`) && request.method() === 'GET') {
        const read = boardRead(BOARD, true);
        const elements = [...read.elements, card];
        await route.fulfill({ json: { ...read, elements, element_count: elements.length, scene_bytes: JSON.stringify(elements).length } });
        return true;
      }
      if (!url.pathname.endsWith('/references:resolve')) return false;
      await route.fulfill({ json: { data: [{ kind: 'PAGE', id: PAGE.id, anchor: null, available: true, title: PAGE.title, icon: null, hub_id: PD.id }] } });
      return true;
    },
  });
  assert.equal(refused.length, 1, 'the cards\' read was not refused: the walk proves nothing');
  assert.deepEqual(unanswered, [], 'the refused read of the cards was not asked again');
  assert.equal(cardDrawn, true, 'the card was not drawn with its page\'s title');
  assert.equal(cardsFailed, 0, 'the board says the cards could not be read');
  assert.equal(refusal, 0, 'the board shows the refusal');
  assert.deepEqual(failures, []);
});
