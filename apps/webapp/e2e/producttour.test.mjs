// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A product's tour (user-experience.md §3.4): the first visit of a product's home points once at
// where to create there - the first of three steps -, ending it writes the product to the account's
// products_seen, an account that has seen it meets no mark, and the empty home offers the tour again.
//
// Chromium only; what the server keeps is its own tests'.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { ACCOUNT, MANIFEST, PAGE, forgetUnstubbed, stub } from './fixture.mjs';
import { serve } from './serve.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

async function open(browser, account, manifest = MANIFEST) {
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  forgetUnstubbed();
  const written = [];
  let me = account;
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/meta/capabilities') return route.fulfill({ json: { ...manifest, modules_on: ['WORKFLOWS', 'KNOWLEDGE'] } });
    if (path === '/accounts/me' || path === `/accounts/${ACCOUNT.id}`) return route.fulfill({ json: me });
    if (path === `/accounts/${ACCOUNT.id}/preferences` && request.method() === 'PATCH') {
      const body = request.postDataJSON();
      written.push(body);
      me = { ...me, ...body };
      return route.fulfill({ json: me });
    }
    if (path === '/containers') return route.fulfill({ json: { ...PAGE, data: [] } });
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const visited = [];
  page.on('framenavigated', (frame) => { if (frame === page.mainFrame()) visited.push(new URL(frame.url()).pathname); });
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));
  return { page, written, visited, failures, close: () => context.close() };
}

test('chromium: a product home\'s first visit is marked once, and ending it writes the product seen', async (t) => {
  const browser = await sharedChromium(t);
  const { products_seen: _seen, ...newcomer } = ACCOUNT;
  const { page, written, failures, close } = await open(browser, newcomer);
  t.after(close);

  await page.goto(`${served.origin}/pages`);
  const mark = page.getByRole('dialog').filter({ hasText: /Step \d of 3/u });
  await mark.waitFor({ timeout: 15_000 });
  // The first step points at the empty home's create act.
  assert.match((await mark.textContent()) ?? '', /Step 1 of 3.*Start here/su);
  assert.equal(await page.locator('[data-tour="product-create"]').count(), 1);
  await mark.getByRole('button', { name: 'Got it' }).click();
  await mark.waitFor({ state: 'detached', timeout: 10_000 });
  for (let tries = 0; tries < 50 && written.length === 0; tries++) await page.waitForTimeout(100);
  assert.deepEqual(written, [{ products_seen: ['KNOWLEDGE'] }]);

  // The empty home offers the tour again, and it walks from the same first step.
  const again = page.locator('[data-product-tour="KNOWLEDGE"]');
  await again.waitFor({ timeout: 10_000 });
  await again.click();
  await mark.waitFor({ timeout: 10_000 });
  await mark.getByRole('button', { name: 'Got it' }).click();
  await mark.waitFor({ state: 'detached', timeout: 10_000 });
  assert.equal(written.length, 1, 'a product already seen was written again');
  assert.deepEqual(failures, []);
});

test('chromium: an account that has seen the product meets no mark on its home', async (t) => {
  const browser = await sharedChromium(t);
  const { page, written, failures, close } = await open(browser, ACCOUNT);
  t.after(close);
  await page.goto(`${served.origin}/pages`);
  await page.locator('[data-product-tour="KNOWLEDGE"]').waitFor({ timeout: 15_000 });
  await page.waitForTimeout(500);
  assert.equal(await page.getByRole('dialog').filter({ hasText: /Step \d of 3/u }).count(), 0, 'a seen product was marked again');
  assert.deepEqual(written, []);
  assert.deepEqual(failures, []);
});

test('chromium: a person who does not reach the administration is never taken there: the tour ends after its last step they can open, as seen', async (t) => {
  const browser = await sharedChromium(t);
  const { products_seen: _seen, ...newcomer } = ACCOUNT;
  const { page, written, visited, failures, close } = await open(browser, newcomer, { ...MANIFEST, workspace_permissions: ['READ'] });
  t.after(close);
  await page.goto(`${served.origin}/pages`);
  // No step leads to *Modules*: the tour has two steps for this person, not three.
  const mark = page.getByRole('dialog').filter({ hasText: /Step \d of \d/u });
  await mark.waitFor({ timeout: 15_000 });
  assert.match((await mark.textContent()) ?? '', /Step 1 of 2/u);
  const write = page.waitForRequest((request) => request.method() === 'PATCH' && request.url().endsWith(`/accounts/${ACCOUNT.id}/preferences`), { timeout: 15_000 });
  // The second step's row is not pinned here: it is passed over, and the tour ends, written.
  await mark.getByRole('button', { name: 'Next' }).click();
  assert.deepEqual((await write).postDataJSON(), { products_seen: ['KNOWLEDGE'] });
  await mark.waitFor({ state: 'detached', timeout: 10_000 });
  assert.equal(new URL(page.url()).pathname, '/pages');
  assert.ok(visited.every((path) => !path.startsWith('/administration')), `the tour went to ${visited.join(', ')}`);
  assert.deepEqual(written, [{ products_seen: ['KNOWLEDGE'] }]);
  assert.deepEqual(failures, []);
});

// The base tour never taken holds no product's mark back, and Help offers the tour
// as a first one.
test('chromium: a newcomer who never took the base tour meets the product\'s mark, and Help says Take the tour', async (t) => {
  const browser = await sharedChromium(t);
  const { products_seen: _seen, ...known } = ACCOUNT;
  const { page, failures, close } = await open(browser, { ...known, onboarding_completed_at: null });
  t.after(close);
  await page.goto(`${served.origin}/pages`);
  const mark = page.getByRole('dialog').filter({ hasText: /Step \d of 3/u });
  await mark.waitFor({ timeout: 15_000 });
  await mark.getByRole('button', { name: 'Got it' }).click();
  await mark.waitFor({ state: 'detached', timeout: 10_000 });
  const help = page.getByRole('dialog', { name: 'Help and shortcuts' });
  for (let attempt = 0; attempt < 40 && !(await help.isVisible()); attempt += 1) {
    await page.keyboard.press('Shift+?');
    await help.waitFor({ timeout: 250 }).catch(() => undefined);
  }
  assert.equal(await help.getByRole('button', { name: 'Take the tour', exact: true }).count(), 1, 'a first tour');
  assert.equal(await help.getByRole('button', { name: 'Take the tour again' }).count(), 0);
  assert.deepEqual(failures, []);
});

test('chromium: Help offers the tour again to an account that took it', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, close } = await open(browser, ACCOUNT);
  t.after(close);
  await page.goto(`${served.origin}/pages`);
  await page.locator('[data-product-tour="KNOWLEDGE"]').waitFor({ timeout: 15_000 });
  const help = page.getByRole('dialog', { name: 'Help and shortcuts' });
  for (let attempt = 0; attempt < 40 && !(await help.isVisible()); attempt += 1) {
    await page.keyboard.press('Shift+?');
    await help.waitFor({ timeout: 250 }).catch(() => undefined);
  }
  assert.equal(await help.getByRole('button', { name: 'Take the tour again' }).count(), 1);
  assert.deepEqual(failures, []);
});
