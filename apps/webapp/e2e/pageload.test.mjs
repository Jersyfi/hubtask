// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: a gate on the size of a page load. A signed-in token's bucket takes a third
// of its minute at once, 200 in multi mode (`RateLimitConfig.TokenDepth`, `deployment.md`); a
// screen whose first load sends more is refused 429 in part on every real installation. In a
// workspace of 30 hubs each of six screens - home, a hub, a collection, an entry, a page and a
// board - is opened cold, its content and the network's falling idle awaited, and the signed-in
// requests of its load counted: each stays at or below that depth (decisions.md D-40).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sharedChromium } from './browser.mjs';
import { ACCOUNT, ALL, COLLECTIONS, ENTRIES, HUBS, PD, PD_BOARDS, PD_PAGES, WEB, hub, served, stubFor } from './kompassstub.mjs';

test.after(() => served.close());

/** The token's depth in multi mode: a third of 600 a minute. */
const TOKEN_DEPTH = 200;

/** The navigation workspace's hubs and as many more, to thirty. */
const THIRTY = [...HUBS, ...Array.from({ length: 30 - HUBS.length }, (_, i) => hub(150 + i, `Team ${i + 1}`, 'blue'))];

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

/** Opens a screen cold in a workspace of thirty hubs and answers the signed-in requests of its load. */
async function load(browser, screen) {
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const { handler } = stubFor({
    modulesOn: ALL, owner: true,
    // The hubs are thirty, in the hub list and in the replica, beside the navigation workspace's
    // collections.
    extra: async (route, request, url) => {
      if (url.pathname.endsWith('/api/v1/containers') && url.searchParams.get('type') === 'HUB') {
        await route.fulfill({ json: { data: THIRTY, page: { next_cursor: null, has_more: false } } });
        return true;
      }
      if (!url.pathname.endsWith('/api/v1/sync:snapshot')) return false;
      const records = [...THIRTY, ...COLLECTIONS].map((each) => JSON.stringify({ op: 'UPSERT', entity: 'container', entity_id: each.id, container_id: each.parent_id, payload: each }));
      await route.fulfill({ status: 200, contentType: 'application/x-ndjson', body: `${records.join('\n')}\n{"cursor":"c-e2e"}\n` });
      return true;
    },
  });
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
  const counted = [...signedIn];
  await context.close();
  return { counted, failures };
}

for (const screen of SCREENS) {
  test(`chromium: the first load of ${screen.name} in a workspace of 30 hubs sends at most the token's depth of signed-in requests`, async (t) => {
    const { counted, failures } = await load(await sharedChromium(t), screen);
    assert.ok(counted.length <= TOKEN_DEPTH, `${screen.name} sent ${counted.length} signed-in requests in its load; the token's bucket takes ${TOKEN_DEPTH} at once`);
    t.diagnostic(`${screen.name}: ${counted.length} signed-in requests`);
    assert.deepEqual(failures, []);
  });
}
