// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A template is chosen, then put (UC-CNV-04 check 5, SC 3.2.2): a template put on each change of a
// choice filled the shared board with stacked copies for everyone drawing. In the gallery of
// *Put a template on the whiteboard…* (user-experience.md §7.2) choosing cards puts nothing; the
// dialog's own button puts the one chosen, once. The gallery offers the workspace's templates
// first, then the fifteen shipped (UC-CNV-12 check 2).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { ACCOUNT, HUB, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0c1';
const BOARD = {
  id: BOARD_ID, hub_id: HUB.id, title: 'Retro', element_count: 0, elements: [], writable: true, trashed_at: null, scene_version: 2, scene_bytes: 2, file_count: 0,
  created_by: ACCOUNT.id, created_at: '2026-10-30T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
};

test('chromium: choosing templates in the gallery puts nothing; the button puts the one chosen, once', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context } = await signedIn(browser, 1440, 900);
  t.after(() => context.close());
  // The realtime server's answer for an empty board: no update, and its state vector.
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: BOARD });
    if (path.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (path.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [] } });
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.waitFor({ timeout: 20_000 });
  // Before the live document arrives a writer's board takes no change (specification-client.md §3.3): a person acts once the title says so.
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });
  const objects = () => canvas.locator('g.object, g.frame').count();
  assert.equal(await objects(), 0);

  await page.locator('[data-board-insert]').click();
  await page.getByRole('menuitem', { name: 'Template' }).click();
  const dialog = page.getByRole('dialog', { name: 'Put a template on the whiteboard…' });
  await dialog.waitFor({ timeout: 5_000 });
  // The gallery is a choice: radios, one checked at a time.
  assert.equal(await dialog.getByRole('radio', { name: 'Blank' }).count(), 0, 'a board already open offers no blank start');
  for (const each of ['Brainstorm', 'Flowchart', 'User story map']) {
    await dialog.getByRole('radio', { name: each }).check();
    assert.equal(await dialog.getByRole('radio', { name: each }).isChecked(), true);
    assert.equal(await dialog.getByRole('radio', { checked: true }).count(), 1, 'more than one template is chosen');
  }
  await page.waitForTimeout(300);
  assert.equal(await objects(), 0, 'choosing in the gallery put a template on the board');

  await dialog.getByRole('button', { name: 'Put on the whiteboard', exact: true }).click();
  await canvas.locator('g.frame').first().waitFor({ timeout: 5_000 });
  assert.equal(await dialog.count(), 0, 'the dialog stays open after putting');
  const put = await objects();
  assert.ok(put > 0, 'the button put nothing');
  await page.waitForTimeout(300);
  assert.equal(await objects(), put, 'one choice put two templates');
});

test('chromium: Insert › Template offers the workspace\'s templates first, then the fifteen shipped; one put is read and drawn (UC-CNV-12 check 2)', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context } = await signedIn(browser, 1440, 900);
  t.after(() => context.close());
  await context.routeWebSocket(/\/realtime\/documents\/whiteboard\//, (ws) => {
    ws.onMessage(() => {}); ws.send(Buffer.from([0, 1, 2, 0, 0])); ws.send(Buffer.from([0, 0, 1, 0]));
  });
  const OWN = { id: '01a0e2e0-0000-7000-8000-00000000b0d1', name: 'Release planning', description: 'Goals, risks, dates', element_count: 1, created_by: ACCOUNT.id, created_at: '2026-11-20T09:00:00Z', updated_by: ACCOUNT.id, updated_at: '2026-11-20T09:00:00Z', version: 1 };
  const read = [];
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: BOARD });
    if (path.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (path.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [] } });
    if (path.endsWith('/whiteboard-templates')) return route.fulfill({ json: { data: [OWN], page: { next_cursor: null, has_more: false, total: 1 } } });
    if (path.endsWith(`/whiteboard-templates/${OWN.id}`)) {
      read.push(OWN.id);
      return route.fulfill({ json: { ...OWN, scene_version: 2, elements: [{ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 180, height: 150, text: 'Goals', color_token: 'amber' }] } });
    }
    return stub(route);
  });
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.waitFor({ timeout: 20_000 });
  await page.waitForFunction(() => document.querySelector('[data-board-status]')?.textContent.includes('Saved'), null, { timeout: 10_000 });

  await page.locator('[data-board-insert]').click();
  await page.getByRole('menuitem', { name: 'Template' }).click();
  const dialog = page.getByRole('dialog', { name: 'Put a template on the whiteboard…' });
  await dialog.getByRole('radio', { name: /^Release planning/ }).waitFor({ timeout: 5_000 });
  const radios = dialog.getByRole('radio');
  assert.equal(await radios.count(), 16, 'not the workspace\'s one and the fifteen shipped');
  assert.match(await radios.first().ariaSnapshot(), /Release planning/u, 'the workspace\'s template is not first');
  for (const shipped of ['Mind map', 'SWOT', 'Icebreaker']) {
    assert.equal(await dialog.getByRole('radio', { name: new RegExp(`^${shipped}`, 'u') }).count(), 1, `${shipped} is not offered`);
  }
  await dialog.getByRole('radio', { name: /^Release planning/ }).check();
  const drawn = read.length;
  await dialog.getByRole('button', { name: 'Put on the whiteboard', exact: true }).click();
  await canvas.locator('g.object').first().waitFor({ timeout: 5_000 });
  assert.equal(read.length, drawn + 1, 'the template was not read once to be put');
  assert.equal(await canvas.locator('g.object').count(), 1, 'not the template\'s one note');
});
