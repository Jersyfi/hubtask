// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Two controls that were offered and did nothing, or were refused (UC-WRK-07 check 1, UC-WRK-17
// check 7):
//
// * *Duplicate* in an entry page's subtree opens the copy dialog, as it does in the collection.
// * A view saved at hub scope names the hub - the server refuses one naming the collection with
//   `views.scope_container_mismatched`.
// * At 1440 beside the rail the subtree's column head names *People* whole.
//
// Against the shared fixture. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { CHILDREN, COLLECTION, HUB, ITEMS, signedIn } from './fixture.mjs';
import { serve } from './serve.mjs';
import { reveal } from './reveal.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');

const served = await serve(DIST);
test.after(() => served.close());

test('chromium: Duplicate in an entry page’s subtree opens the copy of that entry', async (t) => {
  const browser = await sharedChromium(t);
  const { context, page, failures } = await signedIn(browser, 1280);
  t.after(() => context.close());

  await page.goto(`${served.origin}/items/${ITEMS[0].id}`);
  const child = CHILDREN[ITEMS[0].id][0];
  await reveal(page.getByRole('button', { name: `Actions for ${child.title}` }));
  await page.getByRole('menuitem', { name: 'Duplicate' }).click();
  await page.getByRole('dialog', { name: `Duplicate ${child.title}` }).waitFor();
  assert.deepEqual(failures, []);
});

test('chromium: a view saved at hub scope names the hub', async (t) => {
  const browser = await sharedChromium(t);
  const { context, page, failures } = await signedIn(browser, 1280);
  t.after(() => context.close());
  const saved = [];
  await page.route('**/api/v1/views', async (route) => {
    if (route.request().method() !== 'POST') return route.fallback();
    saved.push(route.request().postDataJSON());
    return route.fulfill({ status: 201, json: { id: 'v1', version: 1, ...route.request().postDataJSON() } });
  });

  await page.goto(`${served.origin}/collections/${COLLECTION.id}`);
  // Saved from the panel *View* (work-surface §6.2): its name, where it lives, saved as new.
  await page.locator('[data-opener="view"]').click();
  const panel = page.locator('[data-view-panel]');
  await panel.waitFor({ timeout: 5_000 });
  await panel.getByLabel('Name').fill('Everything in the house');
  await panel.locator('[data-scope="HUB"]').click();
  await panel.locator('[data-view-save]').click();
  for (let waited = 0; saved.length === 0 && waited < 50; waited++) await page.waitForTimeout(100);

  assert.equal(saved.length, 1, 'nothing was saved');
  assert.equal(saved[0].scope_type, 'HUB');
  assert.equal(saved[0].scope_id, HUB.id, 'the view names something other than the hub');
  assert.deepEqual(failures, []);
});

test('chromium: the subtree’s column head names People whole at 1440 beside the rail', async (t) => {
  const browser = await sharedChromium(t);
  const { context, page, failures } = await signedIn(browser, 1440);
  t.after(() => context.close());

  await page.goto(`${served.origin}/items/${ITEMS[0].id}`);
  const people = page.locator('.fields-head .cell[data-field="people"]');
  await people.waitFor();
  assert.equal((await people.textContent())?.trim(), 'People');
  const { scroll, client } = await people.evaluate((cell) => ({ scroll: cell.scrollWidth, client: cell.clientWidth }));
  assert.ok(scroll <= client, `People is cut: its text needs ${scroll} px and has ${client}`);
  // The wider column leaves the others standing beside the title.
  assert.equal(await page.locator('.fields-head .cell[data-overflow]').count(), 0);
  assert.deepEqual(failures, []);
});
