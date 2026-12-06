// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A team's Matrix room subscribed on Administration → Webhooks (UC-INT-12 check 1): the form sends
// the format, the homeserver, the room, the token and the language as the contract spells them, no
// secret is shown for a room that signs nothing, and a stored room says its format and room and
// offers no new secret. Against the stubbed API; Chromium only, as the other walks.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { MANIFEST, signedIn, stub } from './fixture.mjs';
import { choose } from './choose.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');

const served = await serve(DIST);
test.after(() => served.close());

const CREATED = 'de.hubtask.work.item.created.v1';
const ROOM = '!kitchen:matrix.example.org';

const STORED = {
  id: '01a0e2e0-0000-7000-8000-000000001901',
  target_url: 'https://matrix.example.org',
  event_types: [CREATED],
  state: 'ACTIVE',
  failure_count: 0,
  format: 'MATRIX',
  room: ROOM,
  locale: 'de',
  created_at: '2026-10-01T08:00:00Z',
  version: 1,
};

test('chromium: a Matrix room is subscribed by homeserver, room and token, and shows no secret', async (t) => {
  const browser = await sharedChromium(t);
  const { page, failures, context } = await signedIn(browser, 1280, 1400);
  t.after(() => context.close());

  let sent;
  let listed = [];
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    if (url.pathname.endsWith('/meta/capabilities')) {
      return route.fulfill({ json: { ...MANIFEST, event_types: [CREATED] } });
    }
    if (url.pathname.endsWith('/integrations/webhooks') && request.method() === 'POST') {
      sent = request.postDataJSON();
      // The contract answers a chat room without a secret and without the token.
      listed = [STORED];
      return route.fulfill({ status: 201, json: STORED });
    }
    if (url.pathname.endsWith('/integrations/webhooks')) return route.fulfill({ json: listed });
    return stub(route);
  });

  await page.goto(`${served.origin}/administration/webhooks`);

  await page.getByRole('button', { name: 'Add a webhook' }).first().click();
  const dialog = page.locator('dialog[open]');
  await choose(dialog.getByLabel('Delivered as'), { label: 'Matrix room' });
  await dialog.getByLabel('Where to deliver').fill('https://matrix.example.org');
  await dialog.getByLabel('Room', { exact: true }).fill(ROOM);
  await dialog.getByLabel('Access token').fill('syt_e2e_token');
  await dialog.getByLabel('Language').fill('de');
  await dialog.getByRole('button', { name: /^Advanced/ }).click();
  await dialog.getByLabel('An entry is created', { exact: true }).check();
  const posted = page.waitForResponse((response) => response.request().method() === 'POST' && response.url().endsWith('/integrations/webhooks'), { timeout: 5_000 });
  await dialog.getByRole('button', { name: 'Subscribe', exact: true }).last().click();
  await posted;

  assert.deepEqual(sent, {
    target_url: 'https://matrix.example.org',
    event_types: [CREATED],
    format: 'MATRIX',
    room: ROOM,
    credential: 'syt_e2e_token',
    locale: 'de',
  });

  // A room signs nothing, so no secret is shown; the form starts over, the token not left in it.
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await page.getByText('The signing secret').filter({ visible: true }).count(), 0, 'a secret is shown for a chat room');
  assert.equal(await page.getByLabel('Access token').filter({ visible: true }).count(), 0, 'the token stays in the form');
  // The stored room says what it is on its record page, which offers no new secret.
  await page.getByRole('link', { name: STORED.target_url }).first().click({ timeout: 5_000 });
  await page.getByText(`Room ${ROOM}`, { exact: false }).waitFor({ timeout: 5_000 });
  assert.match(await page.locator('main').innerText(), /Matrix room/, 'the format is not shown');
  const more = page.getByRole('button', { name: /^More for/ });
  if (await more.count() > 0) {
    await more.first().click();
    assert.equal(await page.getByRole('menuitem', { name: 'New secret…' }).count(), 0, 'a chat room offers a new secret');
    await page.keyboard.press('Escape');
  }
  assert.deepEqual(failures, []);
});
