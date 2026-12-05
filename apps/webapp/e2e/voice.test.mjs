// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Voice assistants (ADR-0093, UC-WRK-35), the administrator's page, walked against the shared
// fixture with the voice routes answered here:
//
// * check 1 - spoken entries are switched on and a default list chosen, and saved;
// * check 2 - a name people say is set for a list;
// * check 3 - a sentence is tried and the page says where its things would go, nothing added;
// * check 6 - connecting Alexa: the endpoint, the model and the account linking's values to copy,
//   PKCE among them, the linking's client made from the vendor ID with Alexa's three addresses;
// * the consent screen an Alexa request reaches with PKCE or scopes left off says what is missing
//   rather than that nobody asks.
//
// Chromium, large and compact.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { COLLECTION, signedIn, stub } from './fixture.mjs';
import { serve } from './serve.mjs';
import { choose } from './choose.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

for (const [width, size] of [[1280, 'large'], [375, 'compact']]) {
  test(`chromium: ${size} — a workspace switches voice on, names a list, tries a sentence and connects Alexa`, { timeout: 90_000 }, async () => {
    const browser = await chromium.launch();
    const { context, page, failures } = await signedIn(browser, width, 900);
    const writes = [];
    let settings = { enabled: false, aliases: [], installation_skill: false };
    await context.route('**/api/v1/**', async (route) => {
      const request = route.request();
      const path = new URL(request.url()).pathname.replace(/^.*\/api\/v1/, '');
      if (request.method() !== 'GET') writes.push({ call: `${request.method()} ${path}`, body: request.postDataJSON?.() ?? null });
      if (path === '/voice/settings' && request.method() === 'GET') return route.fulfill({ json: settings });
      if (path === '/voice/settings' && request.method() === 'PUT') {
        settings = { ...request.postDataJSON(), installation_skill: false };
        return route.fulfill({ json: settings });
      }
      if (path === '/voice:try') {
        return route.fulfill({ json: { things: [{ title: 'Milk', amount: '2 l' }, { title: 'Eggs' }], found: true, default: false, place: { collection_id: COLLECTION.id, name: 'Kitchen' }, ambiguous: [] } });
      }
      if (path === '/voice/alexa/model') return route.fulfill({ json: { interactionModel: { languageModel: { invocationName: 'hubtask' } } } });
      if (path === '/oauth/clients' && request.method() === 'POST') {
        return route.fulfill({ status: 201, json: { id: '01a0e2e0-0000-7000-8000-00000000a1e1', name: 'Alexa', redirect_uris: request.postDataJSON().redirect_uris, confidential: true, created_at: '2026-10-25T10:00:00Z', client_secret: 'hbt_ocs_once' } });
      }
      return stub(route);
    });
    try {
      // Each section at its own address, each with its own save (page-system §7.3, PS-10).
      // The head with its figure is the list's: on a phone a section's address shows the section.
      await page.goto(`${served.origin}/administration/voice`);
      const figure = page.locator('[data-voice-figure]');
      await figure.getByText('Spoken entries off').waitFor({ timeout: 15_000 });
      await figure.getByText('Alexa not connected yet').waitFor();
      await page.goto(`${served.origin}/administration/voice/on`);
      const on = page.locator('[data-voice-settings]');
      await on.waitFor({ timeout: 15_000 });

      await on.getByRole('switch', { name: 'Take spoken entries' }).check();
      await choose(on.getByLabel('Default list'), { value: COLLECTION.id });
      await on.getByRole('button', { name: 'Save', exact: true }).click();
      await page.getByText('The voice settings are saved.').waitFor({ state: 'attached', timeout: 5_000 }).catch(() => undefined);
      await page.goto(`${served.origin}/administration/voice`);
      await figure.getByText('Spoken entries on').waitFor({ timeout: 5_000 });
      const first = writes.find((each) => each.call === 'PUT /voice/settings');
      assert.equal(first?.body.enabled, true);
      assert.equal(first?.body.default_collection_id, COLLECTION.id);

      await page.goto(`${served.origin}/administration/voice/names`);
      const names = page.locator('[data-voice-names]');
      await names.getByRole('button', { name: 'Add a name' }).click();
      await names.getByLabel('Said as').fill('fridge');
      await names.getByRole('button', { name: 'Save', exact: true }).click();
      await page.waitForTimeout(300);
      const saved = writes.filter((each) => each.call === 'PUT /voice/settings').at(-1);
      assert.equal(saved?.body.enabled, true, 'a section save keeps what another saved');
      assert.equal(saved?.body.default_collection_id, COLLECTION.id);
      assert.deepEqual(saved?.body.aliases, [{ phrase: 'fridge', collection_id: COLLECTION.id }]);

      await page.goto(`${served.origin}/administration/voice/try`);
      const trying = page.locator('[data-voice-try]');
      await trying.getByRole('button', { name: 'Try' }).click();
      await trying.locator('[data-voice-result]').getByText('2 l Milk, Eggs would go on Kitchen.').waitFor({ timeout: 5_000 });

      await page.goto(`${served.origin}/administration/voice/alexa`);
      const alexa = page.locator('[data-voice-alexa]');
      await alexa.locator('[data-copy="endpoint"]').getByText(`${served.origin}/api/v1/voice/alexa`).waitFor();
      await alexa.locator('[data-copy="token"]').getByText(`${served.origin}/api/v1/oauth/token`).waitFor();
      // PKCE is a switch in Alexa's console; without it Alexa sends no challenge and linking fails.
      await alexa.locator('[data-copy="pkce"]').getByText('SHA-256').waitFor();
      // The invocation name: two plain words by default, the administrator's own once chosen.
      await alexa.locator('[data-copy="invocation"]').getByText('list helper').waitFor();
      await alexa.getByLabel('Invocation name').first().fill('Kitchen Lists');
      await alexa.getByRole('button', { name: 'Save' }).first().click();
      await alexa.locator('[data-copy="invocation"]').getByText('kitchen lists').waitFor({ timeout: 5_000 });
      // The last write naming the invocation, not the last write: another write may land after it.
      assert.equal(writes.findLast((each) => each.body && 'invocation_name' in each.body)?.body.invocation_name, 'kitchen lists');
      await alexa.getByLabel('Vendor ID').fill('M2AB3CD');
      await alexa.getByRole('button', { name: 'Make the linking' }).click();
      await alexa.locator('[data-copy="client"]').getByText('01a0e2e0-0000-7000-8000-00000000a1e1').waitFor({ timeout: 5_000 });
      const made = writes.find((each) => each.call === 'POST /oauth/clients');
      assert.deepEqual(made?.body.redirect_uris, [
        'https://pitangui.amazon.com/api/skill/link/M2AB3CD',
        'https://layla.amazon.com/api/skill/link/M2AB3CD',
        'https://alexa.amazon.co.jp/api/skill/link/M2AB3CD',
      ]);
      assert.equal(made?.body.confidential, true);
      assert.equal(writes.filter((each) => each.call.startsWith('POST /items')).length, 0, 'trying added something');
      assert.deepEqual(failures, []);
    } finally {
      await context.close();
      await browser.close();
    }
  });
}

test('chromium: an Alexa request without PKCE and scope names what it lacks', { timeout: 60_000 }, async () => {
  const browser = await chromium.launch();
  const { context, page } = await signedIn(browser, 1280, 900);
  await context.route('**/api/v1/**', (route) => stub(route));
  try {
    const query = new URLSearchParams({
      client_id: '01a0e2e0-0000-7000-8000-00000000a1e1', response_type: 'code', state: 'alexa-state',
      redirect_uri: 'https://pitangui.amazon.com/api/skill/link/M1VENDOR',
    });
    await page.goto(`${served.origin}/oauth/consent?${query}`);
    await page.getByText('The PKCE proof (code_challenge)', { exact: false }).waitFor({ timeout: 15_000 });
    await page.getByText('The permissions (scope)', { exact: false }).waitFor();
    assert.equal(await page.getByText('No app is asking', { exact: false }).count(), 0);
  } finally {
    await browser.close();
  }
});

// UC-WRK-35 check 6: with the operator's published skill the page says to enable and link it, and
// asks for no vendor ID.
test('chromium: an installation that publishes its skill says to enable and link it', { timeout: 60_000 }, async () => {
  const browser = await chromium.launch();
  const { context, page, failures } = await signedIn(browser, 1280, 900);
  await context.route('**/api/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname.replace(/^.*\/api\/v1/, '');
    if (path === '/voice/settings') return route.fulfill({ json: { enabled: true, aliases: [], installation_skill: true } });
    if (path === '/voice/alexa/model') return route.fulfill({ json: { interactionModel: { languageModel: { invocationName: 'hubtask' } } } });
    return stub(route);
  });
  try {
    await page.goto(`${served.origin}/administration/voice/alexa`);
    const alexa = page.locator('[data-voice-alexa]');
    await alexa.getByText('This installation publishes a Hubtask skill', { exact: false }).waitFor({ timeout: 15_000 });
    assert.equal(await alexa.getByLabel('Vendor ID').count(), 0, 'a published skill still asks for a vendor ID');
    assert.deepEqual(failures, []);
  } finally {
    await context.close();
    await browser.close();
  }
});
