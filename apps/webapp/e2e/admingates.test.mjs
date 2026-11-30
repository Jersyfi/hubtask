// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The writes the administration offered to readers the server refuses (ux-inventory §E8, P-05):
//
// * renaming a group asks MANAGE_MEMBERS - an auditor reads the groups and is not offered *Rename*;
// * emptying the trash asks the owner's DELETE_CONTAINER - an administrator is not offered it;
// * a service account's tokens are listed, minted and revoked under MANAGE_MEMBERS - an auditor
//   reads the accounts and is not offered their tokens.
//
// * a product's switches on *Administration → Products* ask STRUCTURE - an auditor reads which
//   products are allowed in words and is offered no switch (P-05; UC-WRK-50 checks 9 and 11).
//
// Each refusal itself is the application layer's (rule 2) and tested there; this proves the screen
// does not offer what would be refused. Against a stubbed API. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { ACCOUNT, COLLECTION, HUB, MANIFEST, PAGE, PERMISSIONS, stub } from './fixture.mjs';
import { serve } from './serve.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');

const served = await serve(DIST);
/** Whether the locator comes into sight, so a walk fails on its assertion rather than a timeout. */
const isShown = (locator, timeout = 5_000) => locator.waitFor({ timeout }).then(() => true, () => false);
test.after(() => served.close());

const GROUP = { id: '01a0e2e0-0000-7000-8000-00000000c501', name: 'Gate keepers', version: 1 };
const MACHINE = { id: '01a0e2e0-0000-7000-8000-00000000c502', display_name: 'Gate nightly export', kind: 'SERVICE' };
const TRASHED = {
  kind: 'ITEM', id: '01a0e2e0-0000-7000-8000-00000000c503', trash_batch_id: '01a0e2e0-0000-7000-8000-00000000c504',
  deleted_at: new Date().toISOString(), purge_after: new Date(Date.now() + 30 * 864e5).toISOString(),
  deleted_by: { type: 'USER', id: ACCOUNT.id }, title: 'Gate old tiles', subtype: 'TASK',
  hub_id: HUB.id, collection_id: COLLECTION.id, parent_id: null, version: 1, held: false,
};

const PLANNING = {
  module: 'PLANNING', on: true, source: 'WORKSPACE', hubs_using: 2,
  options: [{ module: 'PLANNING', option: 'sprints', setting: 'module.planning.sprints', kind: 'CHOICE', collection: true, standard: false, needs: [], value: 'ON', on: true, source: 'WORKSPACE' }],
};

async function as(browser, permissions) {
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  await context.route('**/api/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/meta/capabilities') return route.fulfill({ json: { ...MANIFEST, workspace_permissions: permissions } });
    if (path === '/groups') return route.fulfill({ json: { ...PAGE, data: [GROUP] } });
    if (path === `/groups/${GROUP.id}`) return route.fulfill({ json: { ...GROUP, members: [], members_changeable: permissions.includes('MANAGE_MEMBERS') } });
    if (path === '/auth/service-accounts') return route.fulfill({ json: [MACHINE] });
    if (path === '/trash') return route.fulfill({ json: { data: [TRASHED], page: { next_cursor: null, has_more: false } } });
    if (path === '/tenant/modules') return route.fulfill({ json: { modules: [PLANNING] } });
    return stub(route);
  });
  await context.addInitScript(() => {
    sessionStorage.setItem('hubtask.bearer', 'e2e-bearer');
    sessionStorage.setItem('hubtask.refresh', 'e2e-refresh');
  });
  return { context, page: await context.newPage() };
}

async function offered(browser, permissions, address, waitFor, button) {
  const { context, page } = await as(browser, permissions);
  try {
    await page.goto(`${served.origin}${address}`);
    await page.getByText(waitFor).first().waitFor({ timeout: 15_000 });
    // The manifest decides; give it its answer before counting.
    await page.waitForLoadState('networkidle');
    return await page.getByRole('button', { name: button, exact: true }).count();
  } finally {
    await context.close();
  }
}

/** What a group's row offers in its ⋯ (page-system PS-6), and *Edit* in the head of its own page. */
async function groupEdit(browser, permissions) {
  const { context, page } = await as(browser, permissions);
  try {
    await page.goto(`${served.origin}/administration/people?tab=groups`);
    await page.getByRole('link', { name: GROUP.name, exact: true }).waitFor({ timeout: 15_000 });
    await page.waitForLoadState('networkidle');
    await page.getByRole('button', { name: `More for ${GROUP.name}` }).click();
    await page.getByRole('menu').waitFor();
    const inMenu = await page.getByRole('menu').getByRole('menuitem', { name: 'Edit…', exact: true }).count();
    await page.keyboard.press('Escape');
    await page.goto(`${served.origin}/administration/groups/${GROUP.id}`);
    await page.getByRole('heading', { name: GROUP.name, level: 1 }).waitFor({ timeout: 15_000 });
    await page.waitForLoadState('networkidle');
    return { inMenu, inHead: await page.getByRole('button', { name: 'Edit', exact: true }).count() };
  } finally {
    await context.close();
  }
}

test('chromium: renaming a group is offered only to whom may manage members', async (t) => {
  const browser = await sharedChromium(t);
  assert.deepEqual(await groupEdit(browser, PERMISSIONS.ADMIN), { inMenu: 1, inHead: 1 });
  assert.deepEqual(await groupEdit(browser, PERMISSIONS.AUDITOR), { inMenu: 0, inHead: 0 });
});

test('chromium: a reader who may not manage members is not told the group is above their own role', async (t) => {
  const browser = await sharedChromium(t);
  const { context, page } = await as(browser, PERMISSIONS.AUDITOR);
  t.after(() => context.close());
  await page.goto(`${served.origin}/administration/groups/${GROUP.id}`);
  await page.getByText(GROUP.name).first().waitFor({ timeout: 15_000 });
  await page.waitForLoadState('networkidle');
  // Their role cannot change any group; the page's read-only notice says so once, and "a role you
  // do not hold yourself" would name the wrong reason.
  assert.equal(await page.getByText('a role you do not hold yourself', { exact: false }).count(), 0);
});

/** Whether the trash's head ⋯ offers *Empty the trash* - destructive, so in the menu (page-system §7.3). */
async function emptyOffered(browser, permissions) {
  const { context, page } = await as(browser, permissions);
  try {
    await page.goto(`${served.origin}/trash`);
    await page.getByText(TRASHED.title).first().waitFor({ timeout: 15_000 });
    await page.waitForLoadState('networkidle');
    const more = page.getByRole('button', { name: 'More for the trash', exact: true });
    if ((await more.count()) === 0) return 0;
    await more.click();
    await page.getByRole('menu').waitFor();
    return await page.getByRole('menu').getByRole('menuitem', { name: 'Empty the trash', exact: true }).count();
  } finally {
    await context.close();
  }
}

test('chromium: emptying the trash is offered only to whom may delete a hub', async (t) => {
  const browser = await sharedChromium(t);
  assert.equal(await emptyOffered(browser, PERMISSIONS.OWNER), 1);
  assert.equal(await emptyOffered(browser, PERMISSIONS.ADMIN), 0);
});

test('chromium: a service account\'s tokens are offered only to whom may manage members', async (t) => {
  const browser = await sharedChromium(t);
  // The tokens are a list of the account's record page, with *New token* as its add (page-system §7.2).
  assert.equal(await offered(browser, PERMISSIONS.ADMIN, `/administration/machines/${MACHINE.id}`, MACHINE.display_name, 'New token'), 1);
  assert.equal(await offered(browser, PERMISSIONS.AUDITOR, `/administration/machines/${MACHINE.id}`, MACHINE.display_name, 'New token'), 0);
});

/** What *Administration → Products* offers on Planning's card: its switches, and the words without them. */
async function productSwitches(browser, permissions) {
  const { context, page } = await as(browser, permissions);
  try {
    await page.goto(`${served.origin}/administration/modules`);
    const card = page.locator('[data-module="PLANNING"]');
    await card.waitFor({ timeout: 15_000 });
    await page.waitForLoadState('networkidle');
    assert.equal(await card.getByRole('heading', { name: 'Planning', level: 3 }).count(), 1, 'Planning is not drawn as a card');
    await card.getByRole('button', { name: 'Options', exact: true }).click();
    assert.equal(await isShown(card.locator('[data-standard-set="PLANNING"]')), true, 'Planning\'s standard set is not shown');
    return {
      switches: await card.getByRole('switch').count(),
      boxes: await card.getByRole('checkbox').count(),
      words: await page.getByText('Only someone who may shape the workspace changes what is allowed.', { exact: true }).count(),
    };
  } finally {
    await context.close();
  }
}

test('chromium: a product\'s switches are offered only to whom may shape the workspace; an auditor reads them as words (P-05)', async (t) => {
  const browser = await sharedChromium(t);
  assert.deepEqual(await productSwitches(browser, PERMISSIONS.ADMIN), { switches: 2, boxes: 1, words: 0 });
  assert.deepEqual(await productSwitches(browser, PERMISSIONS.AUDITOR), { switches: 0, boxes: 0, words: 1 });
});
