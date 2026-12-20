// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The removal of a lost hub on a 60 MB copy, in a browser (open items, stage 4, step 1).
// Fills the engine's IndexedDB store with 66,867 entries of about 900 bytes (offline-sync.md SY-B)
// under ten hubs, with entry types, workflows, pages, boards and board comments beside them, then
// applies one ACCESS_REVOKED through the engine's own Replica and reads the whole time and the
// longest task on the main thread. Run from the repository root:
//
//   node docs/evidence/OI-S4-removal-2026-12-20/probe.mjs [share]
//
// `share` is the lost hub's part of the entries, 0.1 by default. Chromium only: the long-task
// entries are Chromium's.

import { readFileSync } from 'node:fs';
import { createRequire, stripTypeScriptTypes } from 'node:module';
import { join } from 'node:path';
const root = process.cwd();
// The web app's Playwright, which the walks use.
const { chromium } = createRequire(join(root, 'apps/webapp/package.json'))('playwright');
const share = Number(process.argv[2] ?? '0.1');
const source = (path) => stripTypeScriptTypes(readFileSync(join(root, 'packages/sync-engine/src', path), 'utf8'));

const browser = await chromium.launch();
const page = await browser.newPage();
await page.route('http://probe.test/**', (route) => {
  const path = new URL(route.request().url()).pathname.slice(1);
  if (path === '') return route.fulfill({ contentType: 'text/html', body: '<!doctype html><title>probe</title>' });
  return route.fulfill({ contentType: 'text/javascript', body: source(path) });
});
await page.goto('http://probe.test/');

const result = await page.evaluate(async ({ share }) => {
  const { IndexedDbStorage } = await import('/storage/IndexedDbStorage.ts');
  const { Replica } = await import('/replica.ts');
  const name = 'probe';
  await new Promise((resolve) => { const r = indexedDB.deleteDatabase(name); r.onsuccess = r.onerror = resolve; });
  const storage = new IndexedDbStorage(name);
  await storage.put('meta', 'touch', { id: 'touch' });

  const ENTRIES = 66867;
  const HUBS = 10;
  const filler = 'x'.repeat(700);
  const id = (kind, n) => `${kind}-${String(n).padStart(8, '0')}`;
  const rows = [];
  const lost = id('hub', 0);
  for (let h = 0; h < HUBS; h += 1) {
    rows.push(['containers', id('hub', h), { id: id('hub', h), kind: 'HUB', parent_id: null, name: `Hub ${h}` }]);
    rows.push(['containers', id('col', h), { id: id('col', h), kind: 'COLLECTION', parent_id: id('hub', h), name: `List ${h}` }]);
  }
  for (let n = 0; n < ENTRIES; n += 1) {
    const hub = n < ENTRIES * share ? 0 : 1 + (n % (HUBS - 1));
    rows.push(['items', id('item', n), {
      id: id('item', n), collection_id: id('col', hub), title: `Entry ${n}`, description: filler,
      order_key: String(n), version: 1, type: 'task', parent_id: null,
    }]);
  }
  for (let n = 0; n < 400; n += 1) {
    rows.push(['pages', id('page', n), { id: id('page', n), hub_id: id('hub', n % HUBS), title: `Page ${n}`, body: filler }]);
    rows.push(['whiteboards', id('board', n), { id: id('board', n), hub_id: id('hub', n % HUBS), title: `Board ${n}` }]);
    rows.push(['whiteboard_comment', id('wc', n), { id: id('wc', n), whiteboard_id: id('board', n), body: filler }]);
  }
  for (let n = 0; n < 50; n += 1) {
    rows.push(['entry_types', id('type', n), { id: id('type', n), key: `t${n}` }]);
    rows.push(['workflows', id('wf', n), { id: id('wf', n), key: `w${n}` }]);
  }
  // Written straight into the store's layout, in large transactions: a fill through `put` one by
  // one is not what is measured.
  const database = await new Promise((resolve, reject) => {
    const r = indexedDB.open(name, 1); r.onsuccess = () => resolve(r.result); r.onerror = () => reject(r.error);
  });
  let bytes = 0;
  for (let i = 0; i < rows.length; i += 5000) {
    await new Promise((resolve, reject) => {
      const tx = database.transaction('records', 'readwrite');
      const store = tx.objectStore('records');
      for (const [collection, key, document] of rows.slice(i, i + 5000)) {
        const value = { id: key, document, version: 1, seenAt: 0 };
        bytes += JSON.stringify(value).length;
        store.put({ collection, id: key, value });
      }
      tx.oncomplete = resolve; tx.onerror = () => reject(tx.error);
    });
  }
  database.close();

  const tasks = [];
  const observer = new PerformanceObserver((list) => { for (const entry of list.getEntries()) tasks.push(entry.duration); });
  observer.observe({ type: 'longtask', buffered: false });
  const replica = new Replica(new IndexedDbStorage(name), { now: () => Date.now() });
  // A second witness beside the long-task entries: the longest gap between two turns of a timer
  // that asks to run every millisecond, which no task on the main thread can hide.
  let last = performance.now();
  let gap = 0;
  const beat = setInterval(() => { const now = performance.now(); gap = Math.max(gap, now - last); last = now; }, 1);
  const started = performance.now();
  await replica.apply({ op: 'ACCESS_REVOKED', entity: 'container', entity_id: lost, container_id: lost });
  const total = performance.now() - started;
  await new Promise((resolve) => setTimeout(resolve, 200));
  observer.disconnect();
  clearInterval(beat);
  const left = await replica.store.all('items');
  return {
    rows: rows.length, megabytes: Math.round(bytes / 1e5) / 10, total: Math.round(total),
    observed: PerformanceObserver.supportedEntryTypes.includes('longtask'), longTasks: tasks.length,
    longestGap: Math.round(gap), longest: Math.round(Math.max(0, ...tasks)), entriesLeft: left.length,
  };
}, { share });

console.log(JSON.stringify({ browser: `chromium ${browser.version()}`, share, ...result }));
await browser.close();
