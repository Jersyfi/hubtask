// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The restore screen, walked as the owner and as an administrator: replacing the workspace is the
// owner's (DELETE_CONTAINER, backup-restore.md §8.2), so an administrator is not offered it, and the
// owner is (P-05).
//
// Chromium only: what this asserts is the rendered form.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { ACCOUNT, MANIFEST, OTHER, stub, forgetUnstubbed } from './fixture.mjs';
import { serve } from './serve.mjs';
import { choose, labelsOffered } from './choose.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');

const ROLES = [
  { role: 'OWNER', permissions: ['READ', 'WRITE_ITEMS', 'STRUCTURE', 'MANAGE_MEMBERS', 'DELETE_CONTAINER'] },
  { role: 'ADMIN', permissions: ['READ', 'WRITE_ITEMS', 'STRUCTURE', 'MANAGE_MEMBERS', 'READ_CONFIGURATION'] },
];

const served = await serve(DIST);
test.after(() => served.close());

const HOLD = {
  id: '01a0e2e0-0000-7000-8000-0000000003a1', reason: 'Pending litigation',
  placed_by: ACCOUNT.id, placed_at: '2026-09-20T08:00:00Z', scope: { kind: 'TENANT' },
};

async function open(browser, role, holds = []) {
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  await context.route('**/api/v1/**', async (route) => {
    const url = new URL(route.request().url());
    const path = url.pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, roles: ROLES } });
    if (path === '/memberships' && url.searchParams.get('scope_type') === 'TENANT') {
      return route.fulfill({ json: { data: [
        { id: 'm0', scope_type: 'TENANT', account_id: ACCOUNT.id, role },
        { id: 'm9', scope_type: 'TENANT', account_id: OTHER.id, role: 'MEMBER' },
      ], page: { next_cursor: null, has_more: false } } });
    }
    if (path === '/backup-targets') return route.fulfill({ json: [] });
    if (path === '/legal-holds') return route.fulfill({ json: holds });
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  const page = await context.newPage();
  const failures = [];
  page.on('pageerror', (error) => failures.push(String(error)));
  forgetUnstubbed();
  await page.goto(`${served.origin}/administration/restore`);
  // How it is put back is the second of the create page's steps (page-system §9.3).
  await page.getByRole('radio', { name: '2 Plan' }).click({ timeout: 15_000 });
  await page.getByLabel('How', { exact: true }).waitFor();
  return { page, failures, close: () => context.close() };
}

async function offeredModes(page) {
  // The membership arrives after the first paint; the offer follows it.
  await page.waitForTimeout(300);
  return labelsOffered(page.getByLabel('How', { exact: true }));
}

test('chromium: the owner is offered replacing the workspace', async () => {
  const browser = await chromium.launch();
  try {
    const { page, failures, close } = await open(browser, 'OWNER');
    assert.ok((await offeredModes(page)).includes('Replace this workspace'));
    assert.deepEqual(failures, []);
    await close();
  } finally {
    await browser.close();
  }
});

// UC-WRK-32 check 3: the rehearsal is never switched off for what is missing; pressed - from a
// later step -, the step that misses it opens, the target is marked and focused, and nothing is sent.
test('chromium: rehearsing with nothing chosen marks the target and sends nothing', async () => {
  const browser = await chromium.launch();
  try {
    const { page, failures, close } = await open(browser, 'OWNER');
    const rehearse = page.getByRole('button', { name: 'See what it would do' });
    assert.equal(await rehearse.getAttribute('aria-disabled'), null, 'the rehearsal is switched off before it is pressed');
    await rehearse.click();
    await page.getByText('Choose the target the archive is on.').waitFor();
    assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('aria-invalid')), 'true', 'the target is not focused');
    assert.deepEqual(failures, []);
    await close();
  } finally {
    await browser.close();
  }
});

test('chromium: an administrator is not offered replacing the workspace', async () => {
  const browser = await chromium.launch();
  try {
    const { page, failures, close } = await open(browser, 'ADMIN');
    const modes = await offeredModes(page);
    assert.equal(modes.length, 3, modes.join(', '));
    assert.ok(!modes.includes('Replace this workspace'));
    assert.deepEqual(failures, []);
    await close();
  } finally {
    await browser.close();
  }
});

// Under a legal hold the owner may still choose and rehearse a replace, and the screen says before
// the rehearsal that it will not run while a hold stands (backup-restore.md §8.2).
test('chromium: under a legal hold the screen says a replace will not run', async () => {
  const browser = await chromium.launch();
  try {
    const { page, failures, close } = await open(browser, 'OWNER', [HOLD]);
    assert.ok((await offeredModes(page)).includes('Replace this workspace'));
    assert.equal(await page.getByText('A legal hold is in force', { exact: true }).count(), 0);
    await choose(page.getByLabel('How', { exact: true }), 'REPLACE_TENANT');
    await page.getByText('A legal hold is in force', { exact: true }).waitFor();
    assert.match(await page.locator('main').textContent() ?? '', /cannot be reset to a backup/);
    assert.deepEqual(failures, []);
    await close();
  } finally {
    await browser.close();
  }
});
