// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A bundle added to an existing hub (scene #s10i): UC-WRK-50 check 12. From the hub's templates, a
// template it never took opens as *Add a bundle to this hub*: the plan is asked with `add_only`,
// and before *Add* the sheet lists each product with the options it adds, the levels, the views,
// what becomes of the entries on a level the ladder leaves out, what is already here and that it
// overwrites nothing. Afterwards *Settings → Products* names the bundle each product came from.
// The server's half is config/Plan_test.go (add_only adds what the place lacks and keeps the
// rest) and config/HubTemplate_test.go (the bundle a product came from). Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { productWalk } from './productwalk.mjs';
import { HUB, SCRUM_LEVELS } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
/** Whether the locator comes into sight, so a walk fails on its assertion rather than a timeout. */
const isShown = (locator, timeout = 5_000) => locator.waitFor({ timeout }).then(() => true, () => false);
test.after(() => served.close());

const TASK = {
  key: 'task', shape: 'TASK', system: true, name: null, plural_name: null, translations: {}, icon: 'check-square', rank: 3,
  children: [], standalone: true, nests: 0, board: true, hub_id: null, archived: false, version: 0,
};
const template = (key, name, taken) => ({
  key, version: 1, name, origin: 'WORKSPACE', provenance: `${key}@1`, created_at: '2026-11-01T00:00:00Z',
  update_available: false, taken_version: taken, hub_document: {}, document: { modules: {} },
});
const SCRUM = template('scrum', 'Scrum team', null);
const KANBAN = template('kanban', 'Kanban team', 1);

const change = (section, key, op, before, after) => ({ path: `${section}.${key}`, section, key, op, fields: [], before, after });
/** The plan the server answers with add_only for a hub that uses Workflows' Types and forms and Time. */
const PLAN = {
  template: 'scrum@1', base_hash: 'b1', plan_hash: 'p1', mode: 'MERGE', refusals: [], operations: [], from_version: null,
  hub_id: HUB.id, collection_id: null,
  flags: { hides_data: false, changes_permissions: false }, counts: { added: 4, changed: 2, removed: 0 },
  changes: [
    change('modules', 'planning', 'CHANGE', { switch: 'OFF' }, { switch: 'ON', options: { estimates: 'ON', sprints: 'ON' } }),
    change('modules', 'workflows', 'CHANGE', { switch: 'ON', options: { types_forms: 'ON' } }, { switch: 'ON', options: { types_forms: 'ON', own_levels: 'ON' } }),
    change('structure', 'ladder', 'ADD', null, { value: [{ key: 'epic' }, { key: 'story' }, { key: 'sub_task' }] }),
    change('views', 'board_by_epic', 'ADD', null, { name: 'Board by epic' }),
    change('views', 'backlog_by_epic', 'ADD', null, { name: 'Backlog by epic' }),
    change('views', 'roadmap', 'ADD', null, { name: 'Epics as a roadmap' }),
    change('views', 'sprint_board', 'ADD', null, { name: 'Sprint board' }),
  ],
  adds: [{ section: 'structure', key: 'ladder' }, { section: 'views', key: 'board_by_epic' }, { section: 'views', key: 'backlog_by_epic' }, { section: 'views', key: 'roadmap' }, { section: 'views', key: 'sprint_board' }],
  relevel: [{ from: 'task', to: 'story', entries: 12 }],
  upgrade: [{ path: 'types.bug', state: 'KEPT', removed: false }],
  document: { modules: { planning: { switch: 'ON' }, workflows: { switch: 'ON' }, time: { switch: 'ON' } } },
};

function backend() {
  let taken = false;
  const states = () => [
    { module: 'WORKFLOWS', on: true, source: 'WORKSPACE', options: [], bundle: taken ? 'scrum@1' : null },
    { module: 'PLANNING', on: taken, source: taken ? 'HUB' : 'WORKSPACE', options: [], bundle: taken ? 'scrum@1' : null },
    { module: 'TIME', on: true, source: 'WORKSPACE', options: [], bundle: null },
  ];
  return (method, path, query) => {
    if (path === '/levels' && method === 'GET') return { json: { data: [...SCRUM_LEVELS, TASK], release_waiting: false } };
    if (path === '/config/templates' && method === 'GET') {
      return { json: { data: query.get('hub_id') === HUB.id ? [{ ...SCRUM, taken_version: taken ? 1 : null }, KANBAN] : [] } };
    }
    if (path === `/config/templates/${SCRUM.key}:plan` && method === 'POST') return { json: PLAN };
    if (path === '/config:apply' && method === 'POST') {
      taken = true;
      return { json: { state: 'APPLIED' } };
    }
    if (path === '/tenant/modules' && method === 'GET') return { json: { modules: states() } };
    return undefined;
  };
}

async function sheet(browser, size = {}) {
  const walk = await productWalk(browser, { modules: ['WORKFLOWS', 'PLANNING', 'TIME'], answer: backend(), ...size });
  await walk.page.goto(`${served.origin}/hubs/${HUB.id}/settings/template`);
  const planned = walk.page.waitForResponse((response) => response.url().endsWith(`/config/templates/${SCRUM.key}:plan`), { timeout: 10_000 });
  // A phone shows no verb in the row: the row itself opens the template (PS-6).
  if ((size.width ?? 1280) < 600) await walk.page.getByRole('button', { name: 'Scrum team', exact: true }).filter({ visible: true }).first().click({ timeout: 10_000 });
  else await walk.page.getByRole('button', { name: 'Use', exact: true }).filter({ visible: true }).first().click({ timeout: 10_000 });
  await planned;
  const dialog = walk.page.getByRole('dialog');
  assert.equal(await isShown(dialog), true, 'the bundle sheet does not open');
  return { ...walk, dialog };
}

test('chromium: a bundle on an existing hub lists what it adds, adds only what is missing and overwrites nothing (UC-WRK-50 check 12)', async (t) => {
  const walk = await sheet(await sharedChromium(t));
  t.after(walk.close);
  const { page, dialog } = walk;
  const plans = walk.written.filter((each) => each.path === `/config/templates/${SCRUM.key}:plan`);
  assert.equal(plans.length, 1, 'the plan was asked once');
  assert.deepEqual({ hub: plans[0].body.hub_id, addOnly: plans[0].body.add_only }, { hub: HUB.id, addOnly: true }, 'a hub\'s first take is not asked with add_only');
  assert.equal(await dialog.getByRole('heading', { level: 2 }).first().innerText(), 'Add a bundle to this hub');

  const adds = dialog.getByRole('region', { name: 'Adds' });
  assert.equal(await isShown(adds.getByRole('listitem').filter({ hasText: 'Planning' }).getByText('Estimates and Sprints')), true, '“Estimates and Sprints” is not shown');
  assert.equal(await isShown(adds.getByRole('listitem').filter({ hasText: 'Workflows' }).getByText('Own levels')), true, '“Own levels” is not shown');
  assert.equal(await adds.getByRole('listitem').filter({ hasText: /^\s*Levels/u }).innerText().then((text) => text.replace(/\s+/g, ' ').trim()), 'Levels Epic Story Sub-task');
  assert.equal(await isShown(adds.getByText('12 existing entries on Task become: Story')), true, '“12 existing entries on Task become: Story” is not shown');
  assert.equal(await isShown(adds.getByText('4 views')), true, '“4 views” is not shown');
  assert.equal(await isShown(adds.getByText('Board by epic · Backlog by epic · Epics as a roadmap · Sprint board')), true, '“Board by epic · Backlog by epic · Epics as a roadmap · Sprint board” is not shown');
  assert.equal(await adds.getByRole('checkbox').count(), 0, 'a row the take cannot leave out is drawn as a checkbox');
  // The tick is a mark, not a box: no filled square that reads as a ticked checkbox (choice 688).
  const tick = await adds.locator('[data-bundle-product] [data-tick]').first().evaluate((mark) => getComputedStyle(mark).backgroundColor);
  assert.equal(tick, 'rgba(0, 0, 0, 0)', 'the tick looks like a ticked checkbox');

  const here = dialog.getByRole('region', { name: 'Already here' });
  assert.deepEqual(await here.getByRole('listitem').allInnerTexts(), ['Lists', 'Notes', 'Time']);
  assert.equal(await isShown(dialog.getByText('Overwrites nothing. This hub keeps 1 value of its own as it is.')), true, '“Overwrites nothing. This hub keeps 1 value of its own as it is.” is not shown');
  assert.equal(await isShown(dialog.locator('[data-bundle-from]').getByText('Settings → Products will name Scrum team as where each came from.')), true, '“Settings → Products will name Scrum team as where each came from.” is not shown');

  await dialog.getByRole('button', { name: 'Add', exact: true }).click();
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  const applies = walk.written.filter((each) => each.path === '/config:apply');
  assert.deepEqual(applies.map((each) => ({ hub: each.body.hub_id, hash: each.body.plan_hash, template: each.body.template })), [{ hub: HUB.id, hash: 'p1', template: 'scrum@1' }]);

  await page.goto(`${served.origin}/hubs/${HUB.id}/settings/modules`);
  const planning = page.locator('[data-module="PLANNING"]');
  assert.equal(await isShown(planning.getByText('From Scrum team', { exact: true }), 10_000), true, '“From Scrum team” is not shown');
  assert.equal(await isShown(page.locator('[data-module="WORKFLOWS"]').getByText('From Scrum team', { exact: true })), true, '“From Scrum team” is not shown');
  assert.equal(await page.locator('[data-module="TIME"]').getByText(/^From /u).count(), 0, 'a product no bundle switched on names one');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: 390 × 844, the bundle\'s sheet keeps the note on where each came from in its body', async (t) => {
  const walk = await sheet(await sharedChromium(t), { width: 390, height: 844, isMobile: true });
  t.after(walk.close);
  assert.equal(await walk.dialog.getByRole('heading', { level: 2 }).first().innerText(), 'Add a bundle to this hub');
  const note = walk.dialog.getByText('Settings → Products will name Scrum team as where each came from.');
  assert.equal(await isShown(note.filter({ visible: true })), true, 'the note is not shown');
  assert.equal(await note.filter({ visible: true }).count(), 1, 'the note on where each came from is drawn twice or not at all');
  assert.equal(await walk.dialog.getByRole('button', { name: 'Add', exact: true }).first().isVisible(), true, 'Add is out of reach on a phone');
  assert.deepEqual(walk.errors(), []);
});
