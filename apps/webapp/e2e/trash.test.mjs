// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The trash says when an entry goes (UC-LIF-02 check 6): the days left are counted to the date the
// server gives the entry - the retention pass's own, the trash period and the offline window
// together - and not to the trash period alone, which the pass outlasts when the window is longer.
//
// A deletion a legal hold keeps says so instead of counting down: the pass does not take it while the
// hold stands, so no day is true of it (data-retention.md §4). Emptying the trash says its
// deletion as permanent, before and after, and what a legal hold kept (voice-and-tone.md §2.7).
//
// Chromium only: what this asserts is the sentence a reader reads.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { ACCOUNT, COLLECTION, HUB, stub } from './fixture.mjs';
import { serve } from './serve.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const DAY = 24 * 60 * 60 * 1000;

const served = await serve(DIST);
test.after(() => served.close());

test('chromium: the trash counts down to the day the automatic removal may take an entry', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());

  const deleted = new Date(Date.now() - 10 * DAY);
  const entry = {
    kind: 'ITEM', id: '01a0e2e0-0000-7000-8000-0000000009a1', trash_batch_id: '01a0e2e0-0000-7000-8000-0000000009b1',
    deleted_at: deleted.toISOString(),
    // A 30-day period and a 90-day offline window: the pass waits for the window.
    purge_after: new Date(deleted.getTime() + 90 * DAY).toISOString(),
    deleted_by: { type: 'USER', id: ACCOUNT.id }, title: 'Order the old tiles', subtype: 'TASK',
    hub_id: HUB.id, collection_id: COLLECTION.id, parent_id: null, version: 3, held: false,
  };
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/trash') return route.fulfill({ json: { data: [entry], page: { next_cursor: null, has_more: false } } });
    // The policy this reader may read says 30 days; the entry's own date is what counts.
    if (path === '/retention-policies') {
      return route.fulfill({ json: [{ id: 'p1', data_kind: 'TRASH', retain_days: 30, action: 'DELETE', enabled: true, scope: { kind: 'TENANT' } }] });
    }
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/trash`);
  await page.getByText(entry.title).first().waitFor({ timeout: 15_000 });
  await page.getByText('Days left before it is deleted permanently: 80.').waitFor({ timeout: 5_000 });
  assert.equal(await page.getByText('Days left before it is deleted permanently: 20.').count(), 0, 'the trash counted from the period alone');
  // The column of days to come is headed as a time to come, not as something done.
  assert.equal(await page.getByRole('columnheader', { name: 'When it is deleted permanently' }).count(), 1);
});

test('chromium: a deletion a legal hold keeps says so, and counts no days', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());

  const deleted = new Date(Date.now() - 40 * DAY);
  const row = (id, title, held) => ({
    kind: 'ITEM', id, trash_batch_id: id.replace(/a(\d)$/, 'b$1'), deleted_at: deleted.toISOString(),
    purge_after: new Date(deleted.getTime() + 90 * DAY).toISOString(), held,
    deleted_by: { type: 'USER', id: ACCOUNT.id }, title, subtype: 'TASK',
    hub_id: HUB.id, collection_id: COLLECTION.id, parent_id: null, version: 3,
  });
  const kept = row('01a0e2e0-0000-7000-8000-0000000009a2', 'Invoices from the builder', true);
  const free = row('01a0e2e0-0000-7000-8000-0000000009a3', 'Paint samples', false);
  const page0 = { ...row('01a0e2e0-0000-7000-8000-0000000009c2', 'Site diary', true), kind: 'PAGE', subtype: null, collection_id: null, version: 1 };
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/trash') return route.fulfill({ json: { data: [kept, free, page0], page: { next_cursor: null, has_more: false } } });
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/trash`);
  await page.getByText(kept.title).first().waitFor({ timeout: 15_000 });

  // One line each: the held deletions say they are kept, the other counts its fifty days.
  await page.getByText('Kept by a legal hold.').first().waitFor({ timeout: 5_000 });
  assert.equal(await page.getByText('Kept by a legal hold.').count(), 2, 'the hold is said on more or fewer than the held deletions');
  // A held page is not deleted when the trash is emptied or its retention runs out: not said so.
  await page.getByRole('row', { name: /Site diary/u }).getByText('Kept by a legal hold.').waitFor({ timeout: 5_000 });
  assert.equal(await page.getByText(/is deleted permanently when the trash is emptied/u).count(), 0, 'a held page says when it is deleted');
  assert.equal(await page.getByText(/Days left/).count(), 1, 'a held deletion counts down to a day it will not go');
  assert.equal(await page.getByText('Days left before it is deleted permanently: 50.').count(), 1, 'the other deletion stopped counting');
});

// UC-PRV-04 check 8: a deletion a restriction of processing keeps says that it is the restriction,
// not a legal hold, and counts no days either.
test('chromium: a deletion a restriction keeps says so, and counts no days', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());

  const deleted = new Date(Date.now() - 40 * DAY);
  const row = (id, title, heldBy) => ({
    kind: 'ITEM', id, trash_batch_id: id.replace(/a(\d)$/, 'b$1'), deleted_at: deleted.toISOString(),
    purge_after: new Date(deleted.getTime() + 90 * DAY).toISOString(), held: true, held_by: heldBy,
    deleted_by: { type: 'USER', id: ACCOUNT.id }, title, subtype: 'TASK',
    hub_id: HUB.id, collection_id: COLLECTION.id, parent_id: null, version: 3,
  });
  const restricted = row('01a0e2e0-0000-7000-8000-0000000009a4', 'Shift notes', 'restriction');
  const held = row('01a0e2e0-0000-7000-8000-0000000009a5', 'Invoices from the builder', 'legal_hold');
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/trash') return route.fulfill({ json: { data: [restricted, held], page: { next_cursor: null, has_more: false } } });
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/trash`);
  await page.getByText(restricted.title).first().waitFor({ timeout: 15_000 });

  const sentence = "Kept because the person's data is restricted.";
  await page.getByText(sentence).first().waitFor({ timeout: 5_000 });
  assert.equal(await page.getByText(sentence).count(), 1, 'the restriction is said on more than its deletion');
  assert.equal(await page.getByText('Kept by a legal hold.').count(), 1, 'the hold lost its own sentence');
  assert.equal(await page.getByText(/Days left/).count(), 0, 'a kept deletion counts down to a day it will not go');
});

// One trash (user-experience.md §5.9): a hub's *Trash* is a link into /trash narrowed to its kind,
// so the address carries the kind, the list is asked for it, and the filter says it.
test('chromium: /trash?kind=PAGE asks for pages only and the filter says so', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());

  const asked = [];
  const trashed = {
    kind: 'PAGE', id: '01a0e2e0-0000-7000-8000-0000000009c1', trash_batch_id: '01a0e2e0-0000-7000-8000-0000000009c1',
    deleted_at: new Date(Date.now() - DAY).toISOString(), purge_after: new Date(Date.now() + 29 * DAY).toISOString(),
    deleted_by: { type: 'USER', id: ACCOUNT.id }, title: 'Old onboarding notes', subtype: null,
    hub_id: HUB.id, collection_id: null, parent_id: null, version: 1, held: false,
  };
  await context.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url());
    const path = url.pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/trash' && route.request().method() === 'GET') {
      asked.push(url.searchParams.get('kind'));
      return route.fulfill({ json: { data: url.searchParams.get('kind') === 'PAGE' ? [trashed] : [], page: { next_cursor: null, has_more: false } } });
    }
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/trash?kind=PAGE`);
  await page.getByText(trashed.title).first().waitFor({ timeout: 15_000 });
  // The kind is a chip of the filter bar (page-system PS-7): it names the address's kind.
  const chip = page.getByRole('button', { name: /^Show: Pages/ });
  await chip.waitFor({ timeout: 5_000 });
  assert.deepEqual([...new Set(asked)], ['PAGE']);
  // A page is deleted permanently with the trash or its retention, never alone: its row offers no
  // menu whose one act is unavailable.
  assert.equal(await page.getByRole('button', { name: /^More for Old onboarding notes/u }).count(), 0, 'the page\'s row offers a menu of nothing to do');
  // The row says why instead, beside when it is deleted.
  await page.getByRole('row', { name: /Old onboarding notes/u }).getByText('A page or a whiteboard is deleted permanently when the trash is emptied, or when the retention period runs out.').waitFor({ timeout: 5_000 });

  await chip.click();
  await page.getByRole('radio', { name: 'Everything', exact: true }).check();
  await page.waitForURL((address) => address.pathname === '/trash' && !address.searchParams.has('kind'), { timeout: 5_000 });
  await page.waitForFunction(() => !document.body.innerText.includes('Old onboarding notes'), undefined, { timeout: 5_000 });
});

test('chromium: emptying the trash says what is deleted permanently, before and after, and what a legal hold kept', async (t) => {
  const browser = await sharedChromium(t);
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  t.after(() => context.close());
  const entry = {
    kind: 'ITEM', id: '01a0e2e0-0000-7000-8000-0000000009a4', trash_batch_id: '01a0e2e0-0000-7000-8000-0000000009b4',
    deleted_at: new Date(Date.now() - DAY).toISOString(), purge_after: new Date(Date.now() + 29 * DAY).toISOString(),
    deleted_by: { type: 'USER', id: ACCOUNT.id }, title: 'Order the old tiles', subtype: 'TASK',
    hub_id: HUB.id, collection_id: COLLECTION.id, parent_id: null, version: 3, held: false,
  };
  const emptied = [];
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/trash:empty' && route.request().method() === 'POST') {
      emptied.push(path);
      return route.fulfill({ json: { matched: 3, removed: 2, blocked: { legal_hold: 1 } } });
    }
    if (path === '/trash') return route.fulfill({ json: { data: emptied.length ? [] : [entry], page: { next_cursor: null, has_more: false } } });
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  await page.goto(`${served.origin}/trash`);
  await page.getByText(entry.title).first().waitFor({ timeout: 15_000 });
  await page.getByRole('button', { name: 'More for the trash', exact: true }).click();
  await page.getByRole('menu').getByRole('menuitem', { name: 'Empty the trash', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Delete everything in the trash permanently?' });
  await dialog.waitFor({ timeout: 5_000 });
  assert.match(await dialog.textContent(), /Nothing under a legal hold is deleted\./u);
  await dialog.getByRole('button', { name: 'Delete everything permanently' }).click();
  const said = page.locator('.summary[role="status"]');
  await said.waitFor({ timeout: 5_000 });
  assert.deepEqual(emptied, ['/trash:empty']);
  assert.match(await said.textContent(), /2 of 3 deleted permanently\./u);
  assert.match(await said.textContent(), /Kept: 1, because a legal hold is in force on them\./u);
});
