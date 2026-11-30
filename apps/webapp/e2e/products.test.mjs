// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The products and their options as a person shapes them (scene #s10h): UC-WRK-50 checks 9, 10
// and 18 on *Administration → Products* - Lists and Notes first, *Always on*, without a switch;
// each product with how many hubs use it and the lock above with its reason as words; an option's
// own *Allowed* switch acting at once; the block *Standard set for new hubs* saved with its own
// *Save*. The backend below keeps the options as the server does; the server's halves are
// setting/StandardSet_test.go, test/integration/standard_set_test.go,
// test/integration/option_lock_doors_test.go and test/integration/hubs_using_test.go. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const option = (key, value, extra = {}) => ({
  module: 'PLANNING', option: key, setting: `module.planning.${key}`, kind: 'CHOICE', collection: false,
  standard: false, needs: [], value, on: value !== 'OFF', source: 'WORKSPACE', ...extra,
});

/** The workspace's products and Planning's options, kept in memory as the server keeps them. */
function productsBackend() {
  const options = [
    option('estimates', 'ON', { collection: true }),
    option('sprints', 'AVAILABLE', { collection: true, needs: ['planning.estimates'] }),
    option('releases', 'AVAILABLE'),
    option('baselines', 'OFF', { on: false }),
  ];
  const states = [
    { module: 'WORKFLOWS', on: true, source: 'WORKSPACE', hubs_using: 6, options: [] },
    { module: 'PLANNING', on: true, source: 'WORKSPACE', hubs_using: 3, options },
    { module: 'WHITEBOARD', on: false, source: 'PLAN', locked_by: 'PLAN', hubs_using: 0, options: [] },
    { module: 'TIME', on: true, source: 'WORKSPACE', hubs_using: 1, options: [] },
  ];
  return (method, path, _query, body) => {
    if (path === '/tenant/modules' && method === 'GET') return { json: { modules: states } };
    const one = /^\/tenant\/modules\/PLANNING\/options\/([a-z_]+)$/.exec(path);
    if (one && method === 'PUT') {
      const held = options.find((each) => each.option === one[1]);
      Object.assign(held, { value: body.value, on: body.value !== 'OFF' });
      return { json: { data: options } };
    }
    if (path === '/tenant/modules/PLANNING/standard-set' && method === 'PUT') {
      for (const [key, value] of Object.entries(body.options)) Object.assign(options.find((each) => each.option === key), { value });
      return { json: { data: options } };
    }
    return undefined;
  };
}

async function products(browser) {
  const walk = await productWalk(browser, { modules: ['WORKFLOWS', 'PLANNING', 'TIME'], answer: productsBackend() });
  await walk.page.goto(`${served.origin}/administration/modules`);
  await walk.page.locator('[data-module="PLANNING"]').getByRole('switch').waitFor({ timeout: 10_000 });
  return walk;
}

test('chromium: Administration → Products shows Lists and Notes first, Always on, without a switch (UC-WRK-50 check 18)', async (t) => {
  const walk = await products(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const names = await page.getByRole('article').getByRole('heading', { level: 3 }).allTextContents();
  assert.deepEqual(names.slice(0, 3), ['Lists', 'Notes', 'Workflows'], 'the base does not stand first');
  const base = page.locator('[data-base]');
  assert.equal(await base.getByText('Always on', { exact: true }).count(), 2);
  assert.equal(await base.getByText('In every hub', { exact: true }).count(), 2);
  assert.equal(await base.getByRole('switch').count(), 0, 'the base offers a switch');
  // The page's title names it once on screen; the section keeps its heading for assistive technology (#s10h).
  const drawn = await page.getByRole('heading', { name: 'Products', exact: true }).evaluateAll((all) => all.filter((each) => each.getBoundingClientRect().width > 1).length);
  assert.equal(drawn, 1, 'the page says Products twice on screen');
  assert.equal(await page.getByRole('heading', { level: 2, name: 'Products', exact: true }).count(), 1, 'the section lost its heading');
  // The chevron stands after the word Options (#s10h).
  const last = await page.locator('[data-module="PLANNING"]').getByRole('button', { name: 'Options', exact: true }).evaluate((button) => button.lastElementChild?.tagName.toLowerCase());
  assert.equal(last, 'svg', 'the chevron does not stand after Options');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: each product says how many hubs use it, and a lock says its level and reason in words (UC-WRK-50 check 9)', async (t) => {
  const walk = await products(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const planning = page.locator('[data-module="PLANNING"]');
  assert.equal(await planning.getByText('In use in 3 hubs', { exact: true }).count(), 1, 'Planning does not say how many hubs use it');
  await page.locator('[data-module="TIME"]').getByText('In use in 1 hub', { exact: true }).waitFor();
  const boards = page.locator('[data-module="WHITEBOARD"]');
  await boards.getByText('In use in no hub', { exact: true }).waitFor();
  await boards.getByText('Locked by the plan', { exact: true }).waitFor();
  const reason = "Your provider's plan does not include Whiteboards. To use it, ask the provider for a plan that does.";
  assert.equal(await boards.getByText(reason, { exact: true }).isVisible(), true, 'the reason is not drawn as words');
  assert.equal(await boards.getByRole('switch').getAttribute('aria-disabled'), 'true', 'a locked product can be switched');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: an option\'s Allowed switch acts at once, by the keyboard (UC-WRK-50 check 9)', async (t) => {
  const walk = await products(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const planning = page.locator('[data-module="PLANNING"]');
  const unfold = planning.getByRole('button', { name: 'Options', exact: true });
  assert.equal(await unfold.count(), 1, 'Planning offers no Options');
  await unfold.focus();
  await page.keyboard.press('Enter');
  assert.equal(await unfold.getAttribute('aria-expanded'), 'true');
  const sprints = planning.locator('[data-option="sprints"]');
  await sprints.getByText('— needs Estimates', { exact: true }).waitFor();
  const baselines = planning.locator('[data-option="baselines"]').getByRole('switch');
  assert.equal(await baselines.isChecked(), false);
  await baselines.focus();
  await page.keyboard.press('Space');
  await page.getByText('Baselines and tolerances is allowed.').first().waitFor({ timeout: 5_000 });
  const writes = walk.written.filter((each) => each.path.startsWith('/tenant/modules/PLANNING/options/'));
  assert.deepEqual(writes, [{ method: 'PUT', path: '/tenant/modules/PLANNING/options/baselines', body: { value: 'AVAILABLE' } }]);
  assert.equal(await baselines.isChecked(), true, 'the switch is drawn off after its write');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: the standard set for new hubs is saved with its own Save (UC-WRK-50 check 10)', async (t) => {
  const walk = await products(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const planning = page.locator('[data-module="PLANNING"]');
  assert.equal(await planning.getByRole('button', { name: 'Options', exact: true }).count(), 1, 'Planning offers no Options');
  await planning.getByRole('button', { name: 'Options', exact: true }).click();
  const block = planning.locator('[data-standard-set="PLANNING"]');
  await block.getByRole('checkbox', { name: 'Estimates' }).waitFor();
  assert.equal(await block.getByRole('switch').count(), 0, 'the block holds a switch');
  await block.getByText('Baselines and tolerances — not allowed', { exact: true }).waitFor();
  assert.equal(await block.getByRole('button', { name: 'Save', exact: true }).count(), 0, 'Save is offered before a change');
  await block.getByRole('checkbox', { name: /^Sprints/u }).check();
  await block.getByText('Changed', { exact: true }).waitFor();
  await block.getByRole('button', { name: 'Save', exact: true }).click();
  await page.getByText('The standard set of Planning is saved.').first().waitFor({ timeout: 5_000 });
  const saves = walk.written.filter((each) => each.path.endsWith('/standard-set'));
  assert.deepEqual(saves.map((each) => each.body), [{ options: { estimates: 'ON', sprints: 'ON', releases: 'AVAILABLE' } }]);
  await block.getByRole('button', { name: 'Save', exact: true }).waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await block.getByRole('checkbox', { name: /^Sprints/u }).isChecked(), true);
  assert.deepEqual(walk.errors(), []);
});
