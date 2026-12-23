// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Two signed-in clients of one workspace, one in-memory backend between them: what the first
// writes reaches the second as a change record on its stream, and the second draws it without a
// reload - a board's comment written and resolved (UC-CNV-09 check 6), and a product switched off
// leaving the navigation (UC-INS-21 check 12), the workspace's own name chosen for the header
// reaching the other's header (UC-INS-22 check 7), and a guest of one hub, who may not read the
// workspace's set-up, seeing its name and look all the same (UC-INS-22 checks 5 and 9), and
// another person's page saves reaching the count beside *Waiting for your yes* at a bounded cost. The
// stream is answered and closed with a short `retry`, so a client comes back for the records
// written since, the way it does after a drain.
// Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, HUB, MANIFEST, OTHER, WORKSPACE, lookOf, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b1f1';
const ELEMENTS = [{ id: 's1', kind: 'STICKY', x: 20, y: 30, width: 180, height: 150, text: 'Pairing worked', color_token: 'green' }];
const BOARD = {
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', background: 'DOTS', background_color: 'DEFAULT', element_count: ELEMENTS.length, elements: ELEMENTS, writable: true, trashed_at: null,
  scene_version: 2, scene_bytes: JSON.stringify(ELEMENTS).length, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: OTHER.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
};

function varUint(n) {
  const out = [];
  while (n > 0x7f) { out.push(0x80 | (n & 0x7f)); n = Math.floor(n / 128); }
  out.push(n);
  return out;
}
const EMPTY_DRAWING = Buffer.from([0, 1, ...varUint(2), 0, 0]);

/** The workspace both clients see: its modules, the board's comments, and the change log. */
function workspace(modulesOn) {
  const state = {
    modulesOn: [...modulesOn], comments: [], log: [], toReview: 0,
    branding: { header: 'PRODUCT', logo_light_media_id: null, logo_dark_media_id: null, symbol_media_id: null, allowed: true },
  };
  const record = (entity, id, container, payload) => state.log.push({ op: 'UPSERT', entity, entity_id: id, container_id: container, payload });
  const states = () => ['PLANNING', 'KNOWLEDGE', 'WHITEBOARD'].map((module) => ({ module, on: state.modulesOn.includes(module), source: 'WORKSPACE' }));
  let made = 0;

  /**
   * One client: its own place in the log, and the routes the backend answers before the fixture.
   * `guest` is a member whose roles are all on one hub: no permission at the workspace, refused
   * its set-up as the server refuses it; `asked` holds every read of the set-up the client made.
   * `drained` is how far into the log a stream ended whose records the client has taken: it came
   * back for more. `hubLists` counts its reads of the hub list.
   */
  async function client(browser, { guest = false } = {}) {
    const asked = [];
    const seen = { drained: 0, hubLists: 0 };
    const { page, context, failures } = await signedIn(browser, 1280, 860);
    await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
      ws.onMessage(() => {});
      ws.send(EMPTY_DRAWING);
    });
    let delivered = 0;
    await context.unroute('**/api/v1/**');
    await context.route('**/api/v1/**', (route) => {
      const request = route.request();
      const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
      const method = request.method();
      if (path === '/stream') {
        seen.drained = delivered;
        const news = state.log.slice(delivered);
        delivered = state.log.length;
        const frames = news.map((each, i) => `id: c-${delivered - news.length + i + 1}\ndata: ${JSON.stringify(each)}\n\n`).join('');
        return route.fulfill({ status: 200, contentType: 'text/event-stream', body: `retry: 250\n\n${frames}` });
      }
      if (path === '/containers' && new URL(request.url()).searchParams.get('type') === 'HUB') {
        seen.hubLists += 1;
        return route.fulfill({ json: { data: [{ ...HUB, viewer: { role: 'OWNER', modules_on: state.modulesOn, pages_to_review: state.toReview } }], page: { next_cursor: null, has_more: false } } });
      }
      if (path === '/meta/capabilities') {
        return route.fulfill({ json: { ...MANIFEST, modules_on: state.modulesOn, ...(guest ? { workspace_permissions: [] } : {}) } });
      }
      if (path === '/tenant' && method === 'GET') asked.push(path);
      if (guest && path === '/tenant' && method === 'GET') {
        return route.fulfill({ status: 403, contentType: 'application/problem+json', body: JSON.stringify({ status: 403, code: 'access.forbidden' }) });
      }
      if (/^\/containers\/[^/]+\/modules$/.test(path)) return route.fulfill({ json: { modules_on: state.modulesOn } });
      if (path === '/tenant/modules' && method === 'GET') return route.fulfill({ json: { modules: states() } });
      const reach = /^\/tenant\/modules\/([A-Z_]+)\/reach$/.exec(path);
      if (reach) return route.fulfill({ json: { module: reach[1], on: state.modulesOn.includes(reach[1]), people: 0, rules: 0 } });
      const switched = /^\/tenant\/modules\/([A-Z_]+)$/.exec(path);
      if (switched && method === 'PUT') {
        const on = request.postDataJSON().switch === 'ON';
        state.modulesOn = state.modulesOn.filter((module) => module !== switched[1]).concat(on ? [switched[1]] : []);
        // The workspace's switches as a device holds them: keys and booleans, under no container.
        record('setting', WORKSPACE.id, null, { hub_id: null, modules: states().map(({ module, on: is }) => ({ module, on: is })) });
        return route.fulfill({ json: { modules: states() } });
      }
      if (path === '/tenant' && method === 'GET') return route.fulfill({ json: { ...WORKSPACE, branding: state.branding } });
      if (path === '/tenant/look' && method === 'GET') return route.fulfill({ json: lookOf({ ...WORKSPACE, branding: state.branding }) });
      if (path === '/tenant/branding' && method === 'PUT') {
        state.branding = { ...state.branding, header: request.postDataJSON().header };
        // The workspace's look changed: its switches' record, under no container (ADR-0112, O3).
        record('setting', WORKSPACE.id, null, { hub_id: null, modules: states().map(({ module, on: is }) => ({ module, on: is })) });
        return route.fulfill({ json: state.branding });
      }
      if (path === `/whiteboards/${BOARD_ID}`) return route.fulfill({ json: BOARD });
      if (path === `/hubs/${HUB.id}/whiteboards`) return route.fulfill({ json: { data: [BOARD] } });
      if (path === `/whiteboards/${BOARD_ID}/comments` && method === 'POST') {
        const comment = {
          id: `01a0e2e0-0000-7000-8000-00000000c1${String((made += 1)).padStart(2, '0')}`, whiteboard_id: BOARD_ID, parent_id: null,
          author_id: ACCOUNT.id, element_id: null, x: 0, y: 0, resolved: false, resolved_at: null, resolved_by: null,
          created_at: '2026-11-22T09:00:00Z', edited_at: null, deleted: false, version: 1, ...request.postDataJSON(),
        };
        state.comments.push(comment);
        record('whiteboard_comment', comment.id, HUB.id, comment);
        return route.fulfill({ status: 201, json: comment });
      }
      if (path === `/whiteboards/${BOARD_ID}/comments`) return route.fulfill({ json: { data: state.comments } });
      const changed = /^\/whiteboard-comments\/([^/]+)$/.exec(path);
      if (changed && method === 'PATCH') {
        const comment = state.comments.find((each) => each.id === changed[1]);
        const { resolved } = request.postDataJSON();
        Object.assign(comment, { resolved, resolved_at: resolved ? '2026-11-22T09:05:00Z' : null, resolved_by: resolved ? ACCOUNT.id : null, version: comment.version + 1 });
        record('whiteboard_comment', comment.id, HUB.id, comment);
        return route.fulfill({ json: comment });
      }
      return stub(route);
    });
    return { page, context, failures, asked, seen };
  }
  return { state, client, record };
}

/** The board with its comments open beside it. */
async function openComments(page) {
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  await page.locator('[data-board-sheet=comments]').click();
  await page.locator('[data-board-part=comments]').waitFor({ timeout: 15_000 });
}

test('chromium: a board comment written and resolved on one client appears on the other without a reload (UC-CNV-09 check 6)', async (t) => {
  const browser = await sharedChromium(t);
  const shared = workspace([...(MANIFEST.modules_on ?? []), 'WHITEBOARD']);
  const writer = await shared.client(browser);
  const reader = await shared.client(browser);
  t.after(() => Promise.all([writer.context.close(), reader.context.close()]));
  await Promise.all([openComments(writer.page), openComments(reader.page)]);
  const threads = (page) => page.locator('[data-board-part=comments] [data-board-thread]');
  assert.equal(await threads(reader.page).count(), 0, 'the board starts without a comment');
  let reloads = 0;
  reader.page.on('load', () => (reloads += 1));

  // The composer stands at the pane's foot (scene comments).
  await writer.page.locator('[data-board-side]').getByRole('textbox', { name: 'New comment' }).fill('Move this to the left');
  await writer.page.locator('[data-board-side]').getByRole('button', { name: 'Send', exact: true }).click();
  await threads(writer.page).first().waitFor({ timeout: 10_000 });

  // The other client was told by the record alone: nothing there asked for the thread.
  const arrived = threads(reader.page).first();
  await arrived.waitFor({ timeout: 15_000 });
  assert.match((await arrived.textContent()) ?? '', /Move this to the left/);

  // A thread's verbs stand on the thread open in the pane: its head opens it.
  await threads(writer.page).first().getByRole('button', { name: 'at a place on the whiteboard' }).click();
  await threads(writer.page).first().getByRole('button', { name: 'Resolve', exact: true }).click();
  await reader.page.waitForFunction(() => document.querySelectorAll('[data-board-part=comments] [data-board-thread]:not(.resolved)').length === 0, null, { timeout: 15_000 });
  assert.equal(reloads, 0, 'the other client reloaded');
  assert.deepEqual(shared.state.log.map((each) => each.entity), ['whiteboard_comment', 'whiteboard_comment']);
  assert.deepEqual([...writer.failures, ...reader.failures], []);
});

test('chromium: a product switched off on one client leaves the other\'s navigation without a reload (UC-INS-21 check 12)', async (t) => {
  const browser = await sharedChromium(t);
  const shared = workspace(['PLANNING', 'KNOWLEDGE', 'WHITEBOARD']);
  const admin = await shared.client(browser);
  const other = await shared.client(browser);
  t.after(() => Promise.all([admin.context.close(), other.context.close()]));

  await other.page.goto(`${served.origin}/`);
  // The products are a tree in the sidebar, each row by its name.
  const pages = other.page.getByRole('treeitem', { name: 'Wiki', exact: true });
  await pages.first().waitFor({ timeout: 15_000 });
  let reloads = 0;
  other.page.on('load', () => (reloads += 1));

  await admin.page.goto(`${served.origin}/administration/modules`);
  const row = admin.page.locator('[data-module="KNOWLEDGE"]');
  await row.getByRole('switch').waitFor({ timeout: 15_000 });
  assert.equal(await row.getByRole('switch').isChecked(), true, 'Pages starts on');
  await row.getByRole('switch').click();
  await admin.page.getByRole('dialog').getByRole('button', { name: 'Switch off', exact: true }).click();

  await pages.first().waitFor({ state: 'detached', timeout: 15_000 });
  assert.ok(await other.page.getByRole('treeitem', { name: 'Whiteboards', exact: true }).count() > 0, 'a product still on left the navigation too');
  assert.equal(reloads, 0, 'the other client reloaded');
  assert.deepEqual(shared.state.log.map((each) => [each.entity, each.container_id]), [['setting', null]]);
  assert.deepEqual([...admin.failures, ...other.failures], []);
});

test('chromium: the header\'s choice saved on one client reaches the other\'s header without a reload (UC-INS-22 check 7)', async (t) => {
  const browser = await sharedChromium(t);
  const shared = workspace(MANIFEST.modules_on ?? []);
  const admin = await shared.client(browser);
  const other = await shared.client(browser);
  t.after(() => Promise.all([admin.context.close(), other.context.close()]));

  await other.page.goto(`${served.origin}/`);
  const bar = other.page.getByRole('banner');
  await bar.getByRole('link', { name: 'Hubtask', exact: true }).waitFor({ timeout: 15_000 });
  let reloads = 0;
  other.page.on('load', () => (reloads += 1));

  await admin.page.goto(`${served.origin}/administration/workspace/name`);
  await admin.page.getByRole('group', { name: 'What the app bar shows' }).getByRole('radio', { name: 'Workspace name' }).check({ timeout: 15_000 });
  await admin.page.getByRole('button', { name: 'Save', exact: true }).click();

  // The other device read the workspace again on its record: its own name, two letters beside it.
  await bar.getByRole('link', { name: WORKSPACE.display_name, exact: true }).waitFor({ timeout: 15_000 });
  assert.equal(await bar.getByRole('link', { name: 'Hubtask', exact: true }).count(), 0);
  assert.equal(reloads, 0, 'the other client reloaded');
  assert.deepEqual(shared.state.log.map((each) => [each.entity, each.container_id]), [['setting', null]]);
  assert.deepEqual([...admin.failures, ...other.failures], []);
});

test("chromium: a guest of one hub sees the workspace's name, and the choice saved elsewhere, without reading its set-up (UC-INS-22 checks 5, 7 and 9)", async (t) => {
  const browser = await sharedChromium(t);
  const shared = workspace(MANIFEST.modules_on ?? []);
  shared.state.branding = { ...shared.state.branding, header: 'WORKSPACE_NAME' };
  const admin = await shared.client(browser);
  const guest = await shared.client(browser, { guest: true });
  t.after(() => Promise.all([admin.context.close(), guest.context.close()]));

  await guest.page.goto(`${served.origin}/`);
  const bar = guest.page.getByRole('banner');
  // Every member sees the workspace's name in the header and the tab (checks 5 and 9).
  await bar.getByRole('link', { name: WORKSPACE.display_name, exact: true }).waitFor({ timeout: 15_000 });
  await guest.page.waitForFunction((name) => document.title.endsWith(`– ${name}`), WORKSPACE.display_name, { timeout: 15_000 });

  await admin.page.goto(`${served.origin}/administration/workspace/name`);
  await admin.page.getByRole('group', { name: 'What the app bar shows' }).getByRole('radio', { name: 'Product name' }).check({ timeout: 15_000 });
  await admin.page.getByRole('button', { name: 'Save', exact: true }).click();

  // The guest's client read the look again on the workspace's record, and never the set-up.
  await bar.getByRole('link', { name: 'Hubtask', exact: true }).waitFor({ timeout: 15_000 });
  assert.deepEqual(shared.state.log.map((each) => [each.entity, each.container_id]), [['setting', null]]);
  // Nor does their hub's own page ask for it.
  await guest.page.goto(`${served.origin}/hubs/${HUB.id}`);
  await guest.page.getByRole('heading', { name: HUB.name, level: 1 }).waitFor({ timeout: 15_000 });
  assert.deepEqual(guest.asked, [], "the guest's client asked for the workspace's set-up");
  assert.deepEqual([...admin.failures, ...guest.failures], []);
});

// Every save of a page's body is a change record, and a record does not say whether a page to review
// is among what moved: an open client reads the hub list again once per interval, not once per save.
test("chromium: another person's page saves cost an open client one read of the hub list, and the page to review among them is counted", async (t) => {
  const browser = await sharedChromium(t);
  const shared = workspace(['PLANNING', 'KNOWLEDGE', 'WORKFLOWS']);
  const reader = await shared.client(browser);
  t.after(() => reader.context.close());
  await reader.page.clock.install();
  await reader.page.goto(`${served.origin}/`);
  const row = reader.page.getByRole('list', { name: 'For you' }).getByRole('link', { name: /^Waiting for your yes/ });
  await row.waitFor({ timeout: 15_000 });
  const taken = async () => {
    const deadline = Date.now() + 15_000;
    while (reader.seen.drained < shared.state.log.length && Date.now() < deadline) await reader.page.waitForResponse(/\/stream/);
    assert.equal(reader.seen.drained, shared.state.log.length, 'the client did not take the records');
  };
  await taken();
  const before = reader.seen.hubLists;

  // Five saves, each in a stream of its own, so that no batch gathers them.
  for (let i = 0; i < 5; i += 1) {
    shared.record('page', '01a0e2e0-0000-7000-8000-0000000000a1', HUB.id, null);
    await taken();
  }
  shared.state.toReview = 2;
  await reader.page.clock.runFor(1_000);
  assert.equal(reader.seen.hubLists - before, 0, 'the saves read the hub list at once');

  await reader.page.clock.runFor(30_000);
  await row.locator('.figure', { hasText: /^2$/ }).waitFor({ timeout: 15_000 });
  assert.equal(reader.seen.hubLists - before, 1, 'the saves read the hub list more than once');
  assert.deepEqual(reader.failures, []);
});

// Without a copy on the device a read that fails replaces what the screen shows, so the interval's
// end reads nothing while the device is offline: the count is read when the network is back.
test('chromium: a page saved before the network went leaves the hubs in the sidebar while offline, and its count follows once back', async (t) => {
  const browser = await sharedChromium(t);
  const shared = workspace(['PLANNING', 'KNOWLEDGE', 'WORKFLOWS']);
  const reader = await shared.client(browser);
  t.after(() => reader.context.close());
  const { page, seen } = reader;
  let isOffline = false;
  await reader.context.route('**/api/v1/**', (route) => (isOffline ? route.abort('internetdisconnected') : route.fallback()));
  await page.addInitScript(() => {
    Object.defineProperty(window, 'indexedDB', { get() { throw new Error('no store in this browser'); } });
    // Counted where the request is made: its route is told of it only later.
    window.askedOffline = 0;
    const send = window.fetch;
    window.fetch = (...args) => {
      if (!navigator.onLine && /\/containers\?.*type=HUB/.test(String(args[0]?.url ?? args[0]))) window.askedOffline += 1;
      return send(...args);
    };
  });
  await page.clock.install();
  await page.goto(`${served.origin}/`);
  const row = page.getByRole('list', { name: 'For you' }).getByRole('link', { name: /^Waiting for your yes/ });
  await row.waitFor({ timeout: 15_000 });
  await page.getByRole('tree', { name: 'Hubs' }).getByRole('treeitem', { name: HUB.name }).waitFor({ timeout: 15_000 });

  shared.record('page', '01a0e2e0-0000-7000-8000-0000000000a1', HUB.id, null);
  const deadline = Date.now() + 15_000;
  while (seen.drained < shared.state.log.length && Date.now() < deadline) await page.waitForResponse(/\/stream/);
  assert.equal(seen.drained, shared.state.log.length, 'the client did not take the record');
  const before = seen.hubLists;

  isOffline = true;
  await reader.context.setOffline(true);
  await page.evaluate((name) => {
    const isShown = () => [...document.querySelectorAll('aside.sidenav [role=treeitem]')].some((each) => each.textContent?.includes(name));
    window.wereHubsShown = isShown();
    new MutationObserver(() => { window.wereHubsShown &&= isShown(); }).observe(document.body, { childList: true, subtree: true, characterData: true });
  }, HUB.name);
  await page.clock.runFor(31_000);
  assert.equal(await page.evaluate(() => window.askedOffline), 0, 'the hub list was read while the device was offline');

  shared.state.toReview = 2;
  isOffline = false;
  await reader.context.setOffline(false);
  await row.locator('.figure', { hasText: /^2$/ }).waitFor({ timeout: 15_000 });
  assert.equal(await page.evaluate(() => window.wereHubsShown), true, 'the sidebar lost its hubs while the device was offline');
  assert.equal(seen.hubLists - before, 1, 'the network back read the hub list more than once');
  assert.deepEqual(reader.failures, []);
});
