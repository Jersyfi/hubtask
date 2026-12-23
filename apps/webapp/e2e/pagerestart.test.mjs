// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A page's editor, connection and document torn down and built anew, fifty times: what a client
// does when the document it holds is no longer the server's. Over real sockets (`livesocket.mjs`),
// first with the editor's package alone, then with the web app opening one page after another.
//
// No use case check: these hold that a torn-down live document leaves nothing standing, and that
// words typed after the browser cleared the site's data are kept on the device again.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sharedChromium } from './browser.mjs';
import { editorPage } from './editorpage.mjs';
import { untilAnswered } from './fixture.mjs';
import { ACCOUNT, ALL, PD_PAGES, open, served } from './kompassstub.mjs';
import { liveServer } from './livesocket.mjs';

test.after(() => served.close());

const RESTARTS = 50;

/** The page's documents, nodes and listeners once what nothing holds is collected. */
async function counters(cdp) {
  for (let i = 0; i < 3; i += 1) await cdp.send('HeapProfiler.collectGarbage');
  return cdp.send('Memory.getDOMCounters');
}

/** Every live document of the page opens its socket at the stand-in. */
const speakTo = (page, address) => page.addInitScript((at) => {
  globalThis.WebSocket = class extends WebSocket {
    constructor(_, protocols) { super(at, protocols); }
  };
}, address);

test('fifty restarts leave no listener, socket, awareness state or object, and the caret in its block', async (t) => {
  const { page, context, failures } = await editorPage(await sharedChromium(t));
  const live = await liveServer();
  t.after(() => live.close());
  const cdp = await context.newCDPSession(page);
  await page.evaluate((address) => trials.join(address), live.address);

  await page.evaluate(() => trials.restart(1));
  const once = await counters(cdp);
  const after = await page.evaluate((times) => trials.restart(times), RESTARTS);
  assert.equal(live.opened, 1 + 1 + RESTARTS, 'a restart did not open a socket of its own');
  assert.deepEqual(after.carets, ['true Welcome to the team. 7'], 'the caret, by focus, line and offset');
  assert.equal(after.most, 2, 'the other person saw more than one of this one at a time');
  assert.equal(after.present, 1, 'the other person still sees a torn-down document');
  assert.deepEqual(after.standing, { 'window pagehide': 1, 'window pageshow': 1 }, 'more than the other person\'s own listeners stand');
  assert.deepEqual(await counters(cdp), once, 'nodes or listeners grew with the restarts');
  assert.equal(await page.evaluate(() => trials.held()), 0, 'torn-down editors, connections or documents are still held');
  assert.equal(live.open.size, 1, 'a torn-down document\'s socket is still open');
  assert.deepEqual(failures, []);
});

test('fifty pages opened one after another in the web app leave one socket, no growing tree and no listener', async (t) => {
  const { page, failures, close } = await open(await sharedChromium(t), { modulesOn: ALL, owner: true });
  t.after(close);
  const live = await liveServer();
  t.after(() => live.close());
  await speakTo(page, live.address);
  const cdp = await page.context().newCDPSession(page);
  const pages = [PD_PAGES[0], PD_PAGES[3]];
  const read = (at) => page.getByRole('textbox', { name: new RegExp(at.title) }).getByText('Welcome to the team.').waitFor({ timeout: 10_000 });
  await page.goto(new URL(`/pages/${pages[0].id}`, page.url()).href);
  await read(pages[0]);
  let early;
  for (let visit = 1; visit <= RESTARTS; visit += 1) {
    const at = pages[visit % 2];
    await page.evaluate((path) => {
      history.pushState({}, '', path);
      window.dispatchEvent(new PopStateEvent('popstate', { state: {} }));
    }, `/pages/${at.id}`);
    await read(at);
    if (visit === 20) early = await counters(cdp);
  }
  const late = await counters(cdp);
  t.diagnostic(`after 20 pages ${JSON.stringify(early)}, after ${RESTARTS} ${JSON.stringify(late)}`);
  assert.equal(live.opened, 1 + RESTARTS);
  assert.equal(live.open.size, 1, 'a page left behind keeps its socket');
  assert.ok(late.nodes < early.nodes + 100, `the tree grew from ${early.nodes} to ${late.nodes} nodes`);
  assert.equal(late.jsEventListeners, early.jsEventListeners, 'listeners grew with the pages opened');
  assert.deepEqual(failures, []);
});

test('words typed offline after the site\'s data was cleared are kept on the device like those before', async (t) => {
  const { page, failures, close } = await open(await sharedChromium(t), { modulesOn: ALL, owner: true });
  t.after(close);
  const live = await liveServer();
  await speakTo(page, live.address);
  const text = (at) => page.getByRole('textbox', { name: new RegExp(at.title) }).getByText('Welcome to the team.');
  await page.goto(new URL(`/pages/${PD_PAGES[0].id}`, page.url()).href);
  await text(PD_PAGES[0]).waitFor({ timeout: 10_000 });
  /** Whether the account's own database holds unsent words of a page. */
  const kept = (id) => untilAnswered(page, async ([owner, of]) => {
    const name = `hubtask:${location.origin}:${owner}`;
    if (!(await indexedDB.databases()).some((each) => each.name === name)) return false;
    return new Promise((resolve) => {
      const opening = indexedDB.open(name);
      opening.onerror = () => resolve(false);
      opening.onsuccess = () => {
        const all = opening.result.transaction('records', 'readonly').objectStore('records').getAll();
        all.onsuccess = () => { opening.result.close(); resolve(all.result.some((row) => row.collection === 'live_unsent' && row.id.startsWith(`page:${of}`))); };
      };
    });
  }, [ACCOUNT.id, id], { timeout: 10_000, what: `the store holding the unsent words of ${id}` });

  await live.close();
  await text(PD_PAGES[0]).click();
  await page.keyboard.type('typed before ');
  await kept(PD_PAGES[0].id);

  const cdp = await page.context().newCDPSession(page);
  await cdp.send('Storage.clearDataForOrigin', { origin: new URL(page.url()).origin, storageTypes: 'indexeddb' });
  await page.keyboard.type('and after ');
  await kept(PD_PAGES[0].id);
  assert.deepEqual(failures, []);
});
