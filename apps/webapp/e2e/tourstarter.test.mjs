// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// One onboarding order (user-experience.md §3.1): at a fresh workspace's first sign-in nothing opens
// by itself (concept §7.8) - neither the starter nor the base tour; Today's first steps offer both,
// *Show me around* starts the tour, and an address opened stays where it is. After the starter the
// tour walks what it made. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { ACCOUNT, COLLECTION, HUB, PAGE, WORKSPACE, forgetUnstubbed, nothingWrittenYet, stub, takeTheTour } from './fixture.mjs';
import { serve } from './serve.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const FRESH = { ...ACCOUNT, id: '01a0e2e0-0000-7000-8000-0000000032b1', onboarding_completed_at: null };

for (const [width, height] of [[1440, 900], [390, 844]]) {
  test(`chromium: nothing opens by itself at the first sign-in, and Today offers the starter and the tour at ${width}x${height}`, async (t) => {
    const browser = await sharedChromium(t);
    const context = await browser.newContext({ viewport: { width, height } });
    t.after(() => context.close());
    forgetUnstubbed();
    await context.route('**/api/v1/**', async (route) => {
      const url = new URL(route.request().url());
      if (url.pathname.endsWith('/api/v1/accounts/me')) return route.fulfill({ json: FRESH });
      if (url.pathname.endsWith('/preferences') && route.request().method() === 'PATCH') return route.fulfill({ json: { ...FRESH, ...route.request().postDataJSON() } });
      if (url.pathname.endsWith('/api/v1/tenant') && route.request().method() === 'GET') {
        return route.fulfill({ json: { ...WORKSPACE, starter_offered: true } });
      }
      return stub(route);
    });
    await nothingWrittenYet(context, HUB.id);
    await context.addInitScript(() => {
      sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
      sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
    });
    const page = await context.newPage();
    const failures = [];
    page.on('pageerror', (error) => failures.push(String(error)));

    for (const path of ['/search', '/administration/people', '/trash']) {
      await page.goto(`${served.origin}${path}`);
      await page.waitForTimeout(2000);
      assert.equal(new URL(page.url()).pathname, path, `${path} was sent elsewhere at the first sign-in`);
      assert.equal(await page.locator('.spotlight').count(), 0, `the tour started by itself on ${path}`);
    }
    await page.goto(`${served.origin}/`);
    const steps = page.getByRole('region', { name: 'First steps' });
    await steps.waitFor({ timeout: 15_000 });
    await page.waitForTimeout(1500);
    assert.equal(await page.locator('[data-starter]').isVisible(), false, 'the starter opened by itself');
    assert.equal(await page.locator('.spotlight').count(), 0, 'the tour started by itself');
    assert.match(await steps.locator('[data-step-choose]').innerText(), /Choose what you use Hubtask for/u);
    const tourStep = steps.locator('[data-step-tour]');
    assert.match(await tourStep.innerText(), /Take a short tour/u);
    await tourStep.getByRole('button', { name: 'Show me around' }).click();
    await page.locator('.spotlight').waitFor({ state: 'attached', timeout: 15_000 });
    assert.deepEqual(failures, []);
  });
}

const MADE = { ...HUB, id: '01a0e2e0-0000-7000-8000-0000000032c1', name: 'Home', order_key: 'a1' };
const MADE_COLLECTION = { ...COLLECTION, id: '01a0e2e0-0000-7000-8000-0000000032c2', parent_id: MADE.id, name: 'Shopping', handle: 'shopping' };

/** A fresh workspace whose starter makes MADE; `seen` holds the note and the switches that follow it. */
async function starting(browser, t) {
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  t.after(() => context.close());
  forgetUnstubbed();
  let offered = true;
  const seen = { notes: [], switches: [] };
  await context.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url());
    const method = route.request().method();
    if (url.pathname.endsWith(`/api/v1/hubs/${MADE.id}/pages`) && method === 'POST') {
      const body = route.request().postDataJSON();
      seen.notes.push(body);
      return route.fulfill({ status: 201, json: {
        id: '01a0e2e0-0000-7000-8000-0000000032c3', hub_id: MADE.id, parent_id: null, title: body.title, body: body.body, icon: null, position: 0, template: false,
        content_language: 'en', owner_id: null, verified_until: null, verified_at: null, verified_by: null, due_for_review: false, archived: false, restricted: false,
        daily_for: null, trashed_at: null, created_by: ACCOUNT.id, created_at: '2026-11-01T08:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-11-01T08:00:00Z',
        labels: [], drafts: false, unpublished: false, draft: null, shared: false, writable: true, ancestors: [], version: 1,
      } });
    }
    const switched = /\/api\/v1\/tenant\/modules\/([A-Z_]+)$/.exec(url.pathname);
    if (switched && method === 'PUT') {
      seen.switches.push({ module: switched[1], ...route.request().postDataJSON() });
      return route.fulfill({ json: { modules: [{ module: switched[1], on: true, source: 'WORKSPACE', options: [] }] } });
    }
    if (url.pathname.endsWith('/api/v1/accounts/me')) return route.fulfill({ json: FRESH });
    if (url.pathname.endsWith('/preferences') && route.request().method() === 'PATCH') return route.fulfill({ json: { ...FRESH, ...route.request().postDataJSON() } });
    if (url.pathname.endsWith('/api/v1/tenant') && method === 'GET') return route.fulfill({ json: { ...WORKSPACE, starter_offered: offered } });
    if (url.pathname.endsWith('/api/v1/tenant/starter:apply') && method === 'POST') {
      offered = false;
      return route.fulfill({ status: 201, json: MADE });
    }
    if (url.pathname.endsWith('/api/v1/containers') && url.searchParams.get('type') === 'HUB') {
      return route.fulfill({ json: { ...PAGE, data: [HUB, MADE] } });
    }
    if (url.pathname.endsWith('/api/v1/containers') && url.searchParams.get('parent_id') === MADE.id) {
      return route.fulfill({ json: { ...PAGE, data: [MADE_COLLECTION] } });
    }
    if (url.pathname.endsWith(`/api/v1/containers/${MADE.id}`)) return route.fulfill({ json: MADE });
    if (url.pathname.endsWith(`/api/v1/containers/${MADE_COLLECTION.id}`)) return route.fulfill({ json: MADE_COLLECTION });
    return stub(route);
  });
  await nothingWrittenYet(context, HUB.id);
  await nothingWrittenYet(context, MADE.id);
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));
  await page.goto(`${served.origin}/`);
  await page.locator('[data-step-choose]').getByRole('button', { name: 'Choose' }).click({ timeout: 15_000 });
  const starter = page.locator('[data-starter]');
  await starter.locator('[data-starter-family="simple"] button').click({ timeout: 15_000 });
  return { page, failures, seen, starter };
}

// The tour walks what the starter made (§3.1): its collection steps point at the new hub's
// collection, not at the workspace's default hub listed first. Before, the purpose's card lists
// what it adds as a bundle does, and its note follows the set (concept §7.9).
test('chromium: after the starter the tour walks the hub it made', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, seen, starter } = await starting(browser, t);
  // A purpose is a bundle (concept §7.9): its card says what it adds before it is set up.
  const household = starter.locator('[data-starter-purpose="HOUSEHOLD"]');
  await household.locator('[data-starter-parts]').waitFor({ timeout: 5_000 });
  assert.deepEqual(await household.locator('[data-starter-parts] li').allInnerTexts(), [
    'Adds the hub Home with 3 lists: Shopping, Chores, and Projects.',
    'Adds the note “House notes”.',
    'Adds no product: Lists and Notes are in every hub.',
  ]);
  await household.getByRole('button').click();
  await page.waitForURL(`**/hubs/${MADE.id}`, { timeout: 10_000 });
  assert.deepEqual(seen.notes.map((each) => each.title), ['House notes'], 'the purpose\'s note is not written');
  assert.deepEqual(seen.switches, [], 'Our household adds a product');
  await page.goto(`${served.origin}/`);
  await page.locator('aside.sidenav').waitFor({ timeout: 10_000 });
  await takeTheTour(page);

  const mark = page.locator('[role="dialog"][aria-labelledby^="coach-"]');
  let collection;
  for (let step = 0; step < 8 && !collection; step += 1) {
    await mark.waitFor({ state: 'visible', timeout: 15_000 });
    collection = /\/collections\/([^/?]+)/.exec(new URL(page.url()).pathname)?.[1];
    if (!collection) {
      await mark.getByRole('button').first().click();
      await page.waitForTimeout(300);
    }
  }
  assert.equal(collection, MADE_COLLECTION.id, 'the tour walked another hub than the one the starter made');
  assert.deepEqual(failures, []);
});

// *My clients* adds Time and *Our team* Posts, each switched on for the workspace and the new hub
// in one request, beside the purpose's note (concept §7.9).
for (const [purpose, product, word, note] of [['CLIENTS', 'TIME', 'Time', 'Client brief'], ['TEAM', 'POSTS', 'Posts', 'How we work']]) {
  test(`chromium: ${purpose} adds its note and ${word}`, async (t) => {
    const browser = await sharedChromium(t);
    const { page, failures, seen, starter } = await starting(browser, t);
    const card = starter.locator(`[data-starter-purpose="${purpose}"]`);
    await card.locator('[data-starter-parts]').waitFor({ timeout: 5_000 });
    const parts = await card.locator('[data-starter-parts] li').allInnerTexts();
    assert.equal(parts[1], `Adds the note “${note}”.`);
    assert.match(parts[2], new RegExp(`^Adds ${word} to the workspace and the hub, for `, 'u'));
    assert.equal(parts.length, 3);
    await card.getByRole('button').click();
    await page.waitForURL(`**/hubs/${MADE.id}`, { timeout: 10_000 });
    assert.deepEqual(seen.notes.map((each) => each.title), [note]);
    assert.deepEqual(seen.switches, [{ module: product, switch: 'ON', hub_ids: [MADE.id] }]);
    assert.deepEqual(failures, []);
  });
}
