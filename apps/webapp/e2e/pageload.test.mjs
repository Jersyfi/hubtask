// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: a gate on the size of a page load. A signed-in token's bucket takes a third
// of its minute at once, 200 in multi mode (`RateLimitConfig.TokenDepth`, `deployment.md`); a
// screen whose first load sends more is refused 429 in part on every real installation. In a
// workspace of 30 hubs each of six screens - home, a hub, a collection, an entry, a page and a
// board - is opened cold, its content and the network's falling idle awaited, and the signed-in
// requests of its load counted: each stays at or below that depth (decisions.md D-40). In a
// workspace of 40 hubs a first load sends more than the depth; answered by a bucket of that depth
// that refills 10 a second, the reads it refuses are asked again after `Retry-After` and each
// screen completes without the person doing anything.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sharedChromium } from './browser.mjs';
import { ACCOUNT, ALL, COLLECTIONS, ENTRIES, HUBS, PD, PD_BOARDS, PD_PAGES, WEB, hub, served, stubFor } from './kompassstub.mjs';

test.after(() => served.close());

/** The token's depth in multi mode: a third of 600 a minute. */
const TOKEN_DEPTH = 200;

/** The navigation workspace's hubs and as many more, to `count`. */
const hubsOf = (count) => [...HUBS, ...Array.from({ length: count - HUBS.length }, (_, i) => hub(150 + i, `Team ${i + 1}`, 'blue'))];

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
    await route.fulfill({
      status: 429, contentType: 'application/problem+json', headers: { 'Retry-After': '1' },
      json: { type: 'about:blank', title: 'rate_limited', status: 429, code: 'rate_limited', detail_code: 'access.rate_limit_exceeded', params: { level: 'credential' }, request_id: 'e2e-limited' },
    });
    return true;
  };
}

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
async function load(browser, screen, { hubs = 30, limited = false } = {}) {
  const HUB_LIST = hubsOf(hubs);
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const refuses = limited ? limiter() : async () => false;
  /** Each request the limiter refused, by method and address, until the same is answered. */
  const waiting = new Set();
  const refused = [];
  const { handler: answer } = stubFor({
    modulesOn: ALL, owner: true,
    // The hubs are `hubs`, in the hub list and in the replica, beside the navigation workspace's
    // collections.
    extra: async (route, request, url) => {
      if (url.pathname.endsWith('/api/v1/containers') && url.searchParams.get('type') === 'HUB') {
        await route.fulfill({ json: { data: HUB_LIST, page: { next_cursor: null, has_more: false } } });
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
  await context.close();
  return { counted, failures, refused, unanswered: [...waiting.keys()], refusal };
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
  test(`chromium: the first load of ${screen.name} in a workspace of 40 hubs completes though the token's bucket refuses reads`, async (t) => {
    const { counted, failures, refused, unanswered, refusal } = await load(await sharedChromium(t), screen, { hubs: 40, limited: true });
    t.diagnostic(`${screen.name}: ${counted.length} signed-in requests, ${refused.length} refused`);
    assert.deepEqual(unanswered, [], 'a refused read was not asked again');
    assert.equal(refusal, 0, `${screen.name} shows the refusal`);
    assert.deepEqual(failures, []);
    // Home sends more than the depth at 40 hubs (decisions.md D-40), so the limiter bites there.
    if (screen.name === 'home') assert.ok(refused.length > 0, `home sent ${counted.length} and none was refused: the walk proves nothing`);
  });
}
