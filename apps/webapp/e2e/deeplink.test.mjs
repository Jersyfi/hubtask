// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// An address opened directly keeps its screen for an account that has not taken the tour yet -
// the owner of a fresh installation, whose `onboarding_completed_at` is null. The tour never starts
// by itself (concept §7.8), on an address or on the overview; *Help* starts it.
// Chromium: a set of addresses, with no engine-specific part.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { ACCOUNT, signedIn, takeTheTour } from './fixture.mjs';
import { serve } from './serve.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const UNTOURED = { ...ACCOUNT, id: '01a0e2f7-0000-7000-8000-000000000001', onboarding_completed_at: null };

test('chromium: a profile screen opened by its address stays, and the tour starts only from Help', async (t) => {
  const browser = await sharedChromium(t);
  const tab = await signedIn(browser, 1280, 900);
  t.after(() => tab.context.close());
  // Registered after the fixture's, so it answers first.
  await tab.context.route('**/api/v1/accounts/me', (route) => route.fulfill({ json: UNTOURED }));
  const { page } = tab;

  for (const path of ['/profile/security', '/profile/sessions']) {
    const read = page.waitForResponse((response) => response.url().endsWith('/api/v1/accounts/me'));
    await page.goto(`${served.origin}${path}`);
    await read;
    await page.locator('main h1').first().waitFor({ timeout: 15_000 });
    // A tour that started by itself would have navigated by now.
    await page.waitForTimeout(1_000);
    assert.equal(await page.evaluate(() => location.pathname), path, `${path} was replaced`);
    assert.equal(await page.locator('.spotlight').count(), 0, `the tour started over ${path}`);
  }

  // Nor on the overview; Help starts it.
  await page.goto(`${served.origin}/`);
  await page.locator('aside.sidenav').waitFor({ timeout: 15_000 });
  await page.locator('.spotlight').waitFor({ state: 'attached', timeout: 1_500 })
    .then(() => assert.fail('the tour started by itself on the overview'), () => undefined);
  await takeTheTour(page);
  await page.locator('.spotlight').waitFor({ state: 'attached', timeout: 15_000 })
    .catch(() => assert.fail('the tour did not start from Help'));
  assert.deepEqual(tab.failures, [], 'the bundle threw');
});
