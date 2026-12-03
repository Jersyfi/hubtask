// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The products and their options as a person shapes them (scenes #s10h, #s10f and #s10e):
// UC-WRK-50 checks 6, 7, 8, 9, 10, 11, 16 and 18. On *Administration → Products*: Lists and Notes first, *Always on*,
// without a switch; each product with how many hubs use it and the lock above with its reason as
// words; an option's own *Allowed* switch acting at once; the block *Standard set for new hubs*
// saved with its own *Save*. In a hub's *Settings → Products*: where it started, the base first,
// each product in use with its options, a need said before the switch acts, *Hide <option>?* with
// what it holds there before anything is saved, an option not allowed greyed with its reason, and
// the way back to the standard set. From the hub's ＋ Add: the products it may add, *Most used*
// first, what each brings along before *Add* acts, and no ＋ Add and no switch in the settings for a
// person who may not shape the hub. The backends below keep the options as the server does; the server's halves are
// setting/Modules_test.go, setting/StandardSet_test.go, setting/ModuleOptions_test.go,
// setting/PreviewModuleOptionReach_test.go, config/HubTemplate_test.go,
// test/integration/standard_set_test.go, test/integration/option_lock_doors_test.go,
// test/integration/option_reach_test.go, test/integration/option_off_keeps_data_test.go and
// test/integration/hubs_using_test.go. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { productWalk } from './productwalk.mjs';
import { ACCOUNT, HUB, PAGE } from './fixture.mjs';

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

/** The region a product's card stands in: its frame and its surface (SettingsSection, `content="cards"`). */
const regionOf = (page, name) => page.getByRole('article').filter({ has: page.getByRole('heading', { name, exact: true }) }).first()
  .evaluate((card) => { const region = card.closest('[data-content]'); const style = region ? getComputedStyle(region) : undefined; return { border: style?.borderTopWidth, background: style?.backgroundColor }; });

async function products(browser) {
  const walk = await productWalk(browser, { modules: ['WORKFLOWS', 'PLANNING', 'TIME'], answer: productsBackend() });
  await walk.page.goto(`${served.origin}/administration/modules`);
  assert.equal(await isShown(walk.page.locator('[data-module="PLANNING"]').getByRole('switch'), 10_000), true, 'the switch is not shown');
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
  // The cards stand on the canvas: the section draws no frame around them (#s10h).
  assert.deepEqual(await regionOf(page, 'Lists'), { border: '0px', background: 'rgba(0, 0, 0, 0)' }, 'the cards stand in a framed region');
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
  assert.equal(await isShown(page.locator('[data-module="TIME"]').getByText('In use in 1 hub', { exact: true })), true, '“In use in 1 hub” is not shown');
  const boards = page.locator('[data-module="WHITEBOARD"]');
  assert.equal(await isShown(boards.getByText('In use in no hub', { exact: true })), true, '“In use in no hub” is not shown');
  assert.equal(await isShown(boards.getByText('Locked by the plan', { exact: true })), true, '“Locked by the plan” is not shown');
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
  assert.equal(await isShown(sprints.getByText('— needs Estimates', { exact: true })), true, '“— needs Estimates” is not shown');
  const baselines = planning.locator('[data-option="baselines"]').getByRole('switch');
  assert.equal(await baselines.isChecked(), false);
  await baselines.focus();
  await page.keyboard.press('Space');
  assert.equal(await isShown(page.getByText('Baselines and tolerances is allowed.').first()), true, '“Baselines and tolerances is allowed.” is not shown');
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
  assert.equal(await isShown(block.getByRole('checkbox', { name: 'Estimates' })), true, 'the checkbox Estimates is not shown');
  assert.equal(await block.getByRole('switch').count(), 0, 'the block holds a switch');
  assert.equal(await isShown(block.getByText('Baselines and tolerances — not allowed', { exact: true })), true, '“Baselines and tolerances — not allowed” is not shown');
  // #s10h: the options stand in a framed table under a small-capitals head; the block is a dashed
  // frame of stacked boxes, and an option not allowed is a box that cannot be ticked.
  const table = await planning.getByRole('group', { name: /^Option/u }).evaluate((each) => {
    const head = getComputedStyle(each.firstElementChild);
    return { frame: getComputedStyle(each).borderTopStyle, head: head.textTransform };
  });
  assert.deepEqual(table, { frame: 'solid', head: 'uppercase' }, 'the options are not a framed table under small capitals');
  assert.equal(await block.evaluate((each) => getComputedStyle(each).borderTopStyle), 'dashed', 'the standard set is not a dashed frame');
  const [first, second] = await Promise.all(['Estimates', /^Sprints/u].map((name) => block.getByRole('checkbox', { name }).boundingBox()));
  assert.ok(second.y > first.y + first.height, 'the boxes do not stand one under another');
  assert.equal(await block.getByRole('checkbox', { name: /^Baselines and tolerances/u }).getAttribute('aria-disabled'), 'true', 'an option not allowed is not a box that cannot be ticked');
  assert.equal(await block.getByRole('button', { name: 'Save', exact: true }).count(), 0, 'Save is offered before a change');
  await block.getByRole('checkbox', { name: /^Sprints/u }).check();
  assert.equal(await isShown(block.getByText('Changed', { exact: true })), true, '“Changed” is not shown');
  assert.equal(await block.getByText('Changed', { exact: true }).evaluate((tag) => getComputedStyle(tag).textTransform), 'uppercase', 'Changed is not a tag');
  await block.getByRole('button', { name: 'Save', exact: true }).click();
  assert.equal(await isShown(page.getByText('The standard set of Planning is saved.').first()), true, '“The standard set of Planning is saved.” is not shown');
  const saves = walk.written.filter((each) => each.path.endsWith('/standard-set'));
  assert.deepEqual(saves.map((each) => each.body), [{ options: { estimates: 'ON', sprints: 'ON', releases: 'AVAILABLE' } }]);
  await block.getByRole('button', { name: 'Save', exact: true }).waitFor({ state: 'detached', timeout: 5_000 });
  assert.equal(await block.getByRole('checkbox', { name: /^Sprints/u }).isChecked(), true);
  assert.deepEqual(walk.errors(), []);
});

// A hub's Settings → Products (scene #s10f): UC-WRK-50 checks 6, 8, 9 and 18 for one hub. The
// backend keeps the hub's options as the server resolves them: a value the hub stored is its own
// (`source: HUB`), what the workspace holds off is off with the workspace's source. Switching a
// product on stores every option at the hub, so a change is a stored value other than the
// workspace's standard set: estimates is stored at it.
const HOUSE = '01a0e2e0-0000-7000-8000-000000000002';
const at = (module, key, value, extra = {}) => ({
  module, option: key, setting: `module.${module.toLowerCase()}.${key}`, kind: 'CHOICE', collection: false,
  standard: false, needs: [], value, on: value === 'ON' || value === true, source: 'WORKSPACE', ...extra,
});

function hubBackend({ goalsOffHere = false } = {}) {
  const planning = [
    at('PLANNING', 'estimates', 'OFF', { collection: true, source: 'HUB' }),
    at('PLANNING', 'sprints', 'AVAILABLE', { collection: true, needs: ['planning.estimates'] }),
    at('PLANNING', 'releases', 'AVAILABLE'),
  ];
  const wiki = [
    at('KNOWLEDGE', 'comments', 'OFF', { source: 'HUB', standard: true }),
    at('KNOWLEDGE', 'verification', 'ON', { source: 'HUB' }),
    at('KNOWLEDGE', 'public_links', false, { kind: 'FLAG', source: 'DEFAULT' }),
    at('KNOWLEDGE', 'drafts', false, { kind: 'FLAG', source: 'DEFAULT', hub_alone: true }),
    at('KNOWLEDGE', 'help_articles', 'AVAILABLE', { needs: ['SERVICE_DESK'] }),
  ];
  const options = { PLANNING: planning, KNOWLEDGE: wiki };
  // The workspace's own values: its standard set holds comments and leaves the rest out.
  const workspace = [
    { module: 'PLANNING', on: true, source: 'WORKSPACE', options: planning.map((each) => ({ ...each, value: 'AVAILABLE', on: true, source: 'WORKSPACE' })) },
    { module: 'KNOWLEDGE', on: true, source: 'WORKSPACE', options: [
      at('KNOWLEDGE', 'comments', 'ON', { standard: true }), at('KNOWLEDGE', 'verification', 'AVAILABLE'),
    ] },
  ];
  const states = [
    { module: 'WORKFLOWS', on: true, source: 'WORKSPACE', options: [] },
    { module: 'PLANNING', on: true, source: 'WORKSPACE', options: planning },
    { module: 'KNOWLEDGE', on: true, source: 'WORKSPACE', options: wiki, bundle: 'kanban@2' },
    { module: 'TIME', on: false, source: 'WORKSPACE', options: [] },
    { module: 'GOALS', on: false, source: goalsOffHere ? 'HUB' : 'WORKSPACE', options: [] },
    { module: 'WHITEBOARD', on: false, source: 'PLAN', locked_by: 'PLAN', options: [] },
  ];
  const templates = [
    { key: 'kanban', version: 2, name: 'Kanban team', origin: 'WORKSPACE', provenance: 'kanban@2', document: {}, created_at: '2026-11-01T00:00:00Z', update_available: false, taken_version: 2 },
    { key: 'club', version: 1, name: 'Club', origin: 'WORKSPACE', provenance: 'club@1', document: {}, created_at: '2026-11-01T00:00:00Z', update_available: false, taken_version: null },
  ];
  return (method, path, query, body) => {
    if (path === '/tenant/modules' && method === 'GET') return { json: { modules: query.get('hub_id') ? states : workspace } };
    if (path === '/config/templates' && method === 'GET') return { json: { data: query.get('hub_id') === HOUSE ? templates : [] } };
    const reach = /^\/tenant\/modules\/([A-Z_]+)\/options\/([a-z_]+)\/reach$/.exec(path);
    if (reach && method === 'GET') {
      const held = reach[2] === 'sprints' ? [{ kind: 'entries', count: 12 }, { kind: 'sprints', count: 3 }] : [];
      return { json: { module: reach[1], option: reach[2], on: true, people: 4, hub_id: query.get('hub_id'), held } };
    }
    const one = /^\/tenant\/modules\/([A-Z_]+)\/options\/([a-z_]+)$/.exec(path);
    if (one && method === 'PUT') {
      const held = options[one[1]].find((each) => each.option === one[2]);
      if (body.value === 'INHERIT') Object.assign(held, { value: held.standard ? 'ON' : 'AVAILABLE', on: held.standard, source: 'WORKSPACE' });
      else Object.assign(held, { value: body.value, on: body.value === 'ON', source: 'HUB' });
      return { json: { data: options[one[1]] } };
    }
    return undefined;
  };
}

async function hubProducts(browser, backend = {}) {
  // The workspace allows Goals as well; the hub does not use it. Time is off at the workspace and
  // Whiteboards locked by the plan.
  const walk = await productWalk(browser, {
    modules: ['WORKFLOWS', 'PLANNING', 'KNOWLEDGE', 'GOALS'], answer: hubBackend(backend),
    placeModules: () => ['WORKFLOWS', 'PLANNING', 'KNOWLEDGE'],
  });
  await walk.page.goto(`${served.origin}/hubs/${HOUSE}/settings/modules`);
  assert.equal(await isShown(walk.page.locator('[data-module="PLANNING"]').getByRole('switch').first(), 10_000), true, 'the switch is not shown');
  assert.equal(await walk.page.locator('[data-module="PLANNING"]').getByRole('heading', { level: 3, name: 'Planning' }).count(), 1, 'Planning is not drawn as a card');
  return walk;
}

test('chromium: a hub\'s Settings → Products says where it started, Lists and Notes first, each product in use with its options (UC-WRK-50 checks 6 and 18)', async (t) => {
  const walk = await hubProducts(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  assert.equal(await isShown(page.locator('[data-started-from]').getByText('Started from: Kanban team · 2 changes since')), true, '“Started from: Kanban team · 2 changes since” is not shown');
  // Started from is the scene's neutral message: the neutral surface, no rule at its start (#s10f).
  const started = await page.locator('[data-started-from]').getByRole('note').evaluate((note) => {
    const probe = document.createElement('span');
    probe.style.background = 'var(--status-neutral-surface)';
    note.append(probe);
    const want = getComputedStyle(probe).backgroundColor;
    probe.remove();
    const style = getComputedStyle(note);
    return { isNeutral: style.backgroundColor === want, rule: style.borderInlineStartWidth };
  });
  assert.deepEqual(started, { isNeutral: true, rule: '0px' }, 'Started from is not the neutral message');
  // The section's heading names it, and the cards stand on the canvas without a frame (#s10f).
  assert.equal(await page.getByRole('heading', { level: 2, name: 'Products', exact: true }).count(), 1, 'the section has no heading');
  assert.deepEqual(await regionOf(page, 'Lists'), { border: '0px', background: 'rgba(0, 0, 0, 0)' }, 'the cards stand in a framed region');
  const names = await page.getByRole('article').getByRole('heading', { level: 3 }).allTextContents();
  assert.deepEqual(names.slice(0, 5), ['Lists', 'Notes', 'Workflows', 'Planning', 'Wiki'], 'the base does not stand first, or a product not in use stands among those in use');
  const base = page.locator('[data-base]');
  assert.equal(await base.getByText('Always on', { exact: true }).count(), 2);
  assert.equal(await base.getByRole('switch').count(), 0, 'the base offers a switch');
  const planning = page.locator('[data-module="PLANNING"]');
  assert.equal(await planning.getByRole('switch', { name: 'On in this hub' }).isChecked(), true);
  assert.equal(await isShown(planning.getByText('Standard set', { exact: true })), true, '“Standard set” is not shown');
  assert.equal(await isShown(planning.getByText('Needs Estimates.', { exact: true })), true, '“Needs Estimates.” is not shown');
  const wiki = page.locator('[data-module="KNOWLEDGE"]');
  assert.equal(await isShown(wiki.getByText('2 changes', { exact: true })), true, '“2 changes” is not shown');
  assert.equal(await isShown(wiki.locator('[data-option="comments"]').getByText('Changed: off here', { exact: true })), true, '“Changed: off here” is not shown');
  assert.equal(await isShown(wiki.locator('[data-option="verification"]').getByText('Changed: on here', { exact: true })), true, '“Changed: on here” is not shown');
  assert.equal(await isShown(wiki.locator('[data-option="help_articles"]').getByText('Needs the Service desk.', { exact: true })), true, 'a product the option needs is not named as #s10f names it');
  // Back to the standard set stands at the foot's start (#s10f), before the bundle's note.
  const back = await wiki.getByRole('button', { name: 'Back to the standard set', exact: true }).boundingBox();
  const note = await wiki.getByText('From Kanban team', { exact: true }).boundingBox();
  assert.ok(back.x < note.x, 'Back to the standard set does not stand at the foot\'s start');
  const goals = page.locator('[data-not-in-use] [data-module="GOALS"]').getByRole('switch', { name: 'On in this hub' });
  assert.equal(await isShown(goals), true, 'a product the workspace allows is not offered under Not in use here');
  assert.equal(await goals.getAttribute('aria-disabled'), null, 'a product the workspace allows cannot be switched on here');
  assert.deepEqual(walk.errors(), []);
});

// #s10f draws no *Reset* on a product the hub does not use: there it would only switch the product
// on, which its switch does (S13 finding 6). Reset stays where it changes what the hub uses (choice 903).
test('chromium: a product switched off here and allowed by the workspace offers its switch, no Reset', async (t) => {
  const walk = await hubProducts(await sharedChromium(t), { goalsOffHere: true });
  t.after(walk.close);
  const { page } = walk;
  const goals = page.locator('[data-not-in-use] [data-module="GOALS"]');
  assert.equal(await isShown(goals.getByRole('switch', { name: 'On in this hub' })), true, 'Goals is not offered under Not in use here');
  assert.equal(await goals.getByRole('button', { name: 'Reset', exact: true }).count(), 0, 'a product not in use offers Reset, which only switches it on');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: a hub\'s Settings → Products does not offer a product the workspace does not allow (UC-WRK-50 check 9)', async (t) => {
  const walk = await hubProducts(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  assert.equal(await isShown(page.locator('[data-not-in-use] [data-module="GOALS"]')), true, '[data-not-in-use] [data-module="GOALS"] is not shown');
  const names = await page.getByRole('article').getByRole('heading', { level: 3 }).allTextContents();
  assert.deepEqual(names, ['Lists', 'Notes', 'Workflows', 'Planning', 'Wiki', 'Goals'], 'a product off at the workspace or locked by the plan is offered in the hub');
  assert.equal(await page.locator('[data-module="TIME"], [data-module="WHITEBOARD"]').count(), 0, 'a product the workspace does not allow is drawn in the hub');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: an option the workspace does not allow stays visible in the hub, greyed, with its reason as words (UC-WRK-50 check 9)', async (t) => {
  const walk = await hubProducts(await sharedChromium(t));
  t.after(walk.close);
  const row = walk.page.locator('[data-module="KNOWLEDGE"] [data-option="public_links"]');
  assert.equal(await isShown(row.getByText('Not allowed in this workspace — the administrator decided.', { exact: true })), true, '“Not allowed in this workspace — the administrator decided.” is not shown');
  assert.equal(await row.getByRole('switch').getAttribute('aria-disabled'), 'true', 'an option not allowed can be switched');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: a flag each hub decides alone is a switch in the hub, never greyed for the workspace\'s reason (UC-WRK-50 check 17)', async (t) => {
  const walk = await hubProducts(await sharedChromium(t));
  t.after(walk.close);
  const row = walk.page.locator('[data-module="KNOWLEDGE"] [data-option="drafts"]');
  await row.getByRole('switch').waitFor({ timeout: 10_000 });
  assert.notEqual(await row.getByRole('switch').getAttribute('aria-disabled'), 'true', 'the hub cannot switch its own drafts');
  assert.equal(await row.getByText('Not allowed in this workspace — the administrator decided.', { exact: true }).count(), 0, 'greyed for a decision nobody took');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: Sprints says it also adds Estimates before it acts, and Add both writes both, by the keyboard (UC-WRK-50 check 6)', async (t) => {
  const walk = await hubProducts(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const sprints = page.locator('[data-module="PLANNING"] [data-option="sprints"]');
  await sprints.getByRole('switch').focus();
  await page.keyboard.press('Space');
  assert.equal(await isShown(sprints.getByText('Sprints also adds Estimates.', { exact: true })), true, '“Sprints also adds Estimates.” is not shown');
  // The question is #s10f's message: the info surface, no rule at its start.
  const asked = await sprints.locator('[data-needing]').evaluate((box) => {
    const surface = box.firstElementChild;
    const probe = document.createElement('span');
    probe.style.background = 'var(--status-info-surface)';
    probe.style.color = 'var(--status-info-text)';
    box.append(probe);
    const want = getComputedStyle(probe);
    const [surfaceWanted, textWanted] = [want.backgroundColor, want.color];
    probe.remove();
    const style = getComputedStyle(surface);
    const words = getComputedStyle(surface.querySelector('b'));
    return { isInfo: style.backgroundColor === surfaceWanted, isInfoText: words.color === textWanted, rule: style.borderInlineStartWidth };
  });
  assert.deepEqual(asked, { isInfo: true, isInfoText: true, rule: '0px' }, 'the also adds note is not the scene\'s message');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT'), [], 'the switch acted before the need was said');
  assert.equal(await sprints.getByRole('switch').isChecked(), false, 'Sprints is drawn on before it was added');
  await sprints.getByRole('button', { name: 'Add both', exact: true }).focus();
  await page.keyboard.press('Enter');
  assert.equal(await isShown(page.getByText('Sprints is on in this hub.').first()), true, '“Sprints is on in this hub.” is not shown');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT').map((each) => [each.path, each.body]), [
    ['/tenant/modules/PLANNING/options/estimates', { value: 'ON', hub_id: HOUSE }],
    ['/tenant/modules/PLANNING/options/sprints', { value: 'ON', hub_id: HOUSE }],
  ]);
  assert.equal(await isShown(sprints.getByText('Changed: on here', { exact: true })), true, '“Changed: on here” is not shown');
  assert.equal(await sprints.getByRole('switch').isChecked(), true);
  assert.deepEqual(walk.errors(), []);
});

test('chromium: switching an option off asks Hide <option>? with what it holds there, and saves nothing before the answer (UC-WRK-50 check 8)', async (t) => {
  const walk = await hubProducts(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const verification = page.locator('[data-module="KNOWLEDGE"] [data-option="verification"]').getByRole('switch');
  await verification.click();
  const dialog = page.getByRole('dialog', { name: 'Hide Verification?' });
  assert.equal(await isShown(dialog.getByText('Nothing is deleted; switch it on again to see all of it.')), true, '“Nothing is deleted; switch it on again to see all of it.” is not shown');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT'), [], 'something was saved before the answer');
  assert.equal(await verification.isChecked(), true, 'the switch is drawn off before the answer');
  await dialog.getByRole('button', { name: 'Hide Verification', exact: true }).click();
  assert.equal(await isShown(page.getByText('Verification is hidden in this hub.').first()), true, '“Verification is hidden in this hub.” is not shown');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT').map((each) => [each.path, each.body]), [['/tenant/modules/KNOWLEDGE/options/verification', { value: 'OFF', hub_id: HOUSE }]]);
  // Sprints holds sprints and entries here: the question names them.
  const sprints = page.locator('[data-module="PLANNING"] [data-option="sprints"]');
  await sprints.getByRole('switch').click();
  await page.getByRole('button', { name: 'Add both', exact: true }).click();
  assert.equal(await isShown(page.getByText('Sprints is on in this hub.').first()), true, '“Sprints is on in this hub.” is not shown');
  await sprints.getByRole('switch').click();
  assert.equal(await isShown(page.getByRole('dialog', { name: 'Hide Sprints?' }).getByText('12 entries, 3 sprints stay; switch it on again to see them.')), true, 'the dialog Hide Sprints? is not shown');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: Back to the standard set asks first where an option in use would hide, then hands each change back (UC-WRK-50 checks 6 and 8)', async (t) => {
  const walk = await hubProducts(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const wiki = page.locator('[data-module="KNOWLEDGE"]');
  await wiki.getByRole('button', { name: 'Back to the standard set', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Back to the standard set of Wiki?' });
  assert.equal(await isShown(dialog.getByText('Nothing is deleted; switch it on again to see all of it.')), true, '“Nothing is deleted; switch it on again to see all of it.” is not shown');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT'), [], 'something was saved before the answer');
  await dialog.getByRole('button', { name: 'Back to the standard set', exact: true }).click();
  assert.equal(await isShown(page.getByText('Wiki is back to the standard set.').first()), true, '“Wiki is back to the standard set.” is not shown');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT').map((each) => [each.path, each.body]), [
    ['/tenant/modules/KNOWLEDGE/options/comments', { value: 'INHERIT', hub_id: HOUSE }],
    ['/tenant/modules/KNOWLEDGE/options/verification', { value: 'INHERIT', hub_id: HOUSE }],
  ]);
  assert.equal(await isShown(wiki.getByText('Standard set', { exact: true })), true, '“Standard set” is not shown');
  assert.deepEqual(walk.errors(), []);
});

// The hub's ＋ Add (scene #s10e): UC-WRK-50 checks 6, 9, 11 and 18. The workspace allows five
// products; the hub uses Time alone; the plan locks Whiteboards and the workspace has the Wiki off.
const WORKSPACE_ON = ['WORKFLOWS', 'PLANNING', 'POSTS', 'SERVICE_DESK', 'TIME'];

function addBackend() {
  const states = [
    { module: 'WORKFLOWS', on: false, source: 'WORKSPACE', options: [] },
    { module: 'PLANNING', on: false, source: 'WORKSPACE', options: [] },
    { module: 'KNOWLEDGE', on: false, source: 'WORKSPACE', options: [] },
    { module: 'POSTS', on: false, source: 'WORKSPACE', options: [] },
    { module: 'WHITEBOARD', on: false, source: 'PLAN', locked_by: 'PLAN', options: [] },
    { module: 'SERVICE_DESK', on: false, source: 'WORKSPACE', options: [] },
    { module: 'TIME', on: true, source: 'HUB', options: [] },
  ];
  const answer = (method, path, query, body) => {
    if (path === '/tenant/modules' && method === 'GET') return { json: { modules: states } };
    const one = /^\/tenant\/modules\/([A-Z_]+)$/.exec(path);
    if (one && method === 'PUT' && query.get('hub_id') === null && body?.hub_id === HOUSE) {
      // The server switches on what the product needs with it (`module.Key.Needs`).
      for (const module of one[1] === 'SERVICE_DESK' ? ['WORKFLOWS', 'SERVICE_DESK'] : [one[1]]) Object.assign(states.find((each) => each.module === module), { on: true, source: 'HUB' });
      return { json: { modules: states } };
    }
    return undefined;
  };
  return { states, answer };
}

async function addSheet(browser, { role = 'OWNER', width, isEverythingInUse = false } = {}) {
  const backend = addBackend();
  if (isEverythingInUse) for (const each of backend.states) if (WORKSPACE_ON.includes(each.module)) each.on = true;
  const walk = await productWalk(browser, {
    modules: WORKSPACE_ON,
    ...(width ? { width } : {}),
    placeModules: () => backend.states.filter((each) => each.on).map((each) => each.module),
    answer: (method, path, query, body) => {
      if (path === '/memberships' && role !== 'OWNER') {
        const rows = query.get('scope_type') === 'TENANT' ? [{ id: 'm0', scope_type: 'TENANT', account_id: ACCOUNT.id, role }] : [];
        return { json: { ...PAGE, data: rows, grantable_roles: [] } };
      }
      return backend.answer(method, path, query, body);
    },
  });
  // The reader's roles decide whether the row is drawn: the walk goes on once they are read.
  const roles = walk.page.waitForResponse((response) => response.url().includes('/api/v1/memberships'));
  await walk.page.goto(`${served.origin}/hubs/${HOUSE}`);
  await roles;
  assert.equal(await isShown(walk.page.getByRole('link', { name: 'Overview', exact: true }).first(), 10_000), true, 'the link Overview is not shown');
  return walk;
}

// The row's list has no name of its own; the level holds other buttons named Add.
const addRow = (page) => page.locator('[data-add-product]').getByRole('button', { name: 'Add', exact: true });
/** Whether the locator comes into sight, so a walk fails on its assertion rather than a timeout. */
const isShown = (locator, timeout = 5_000) => locator.waitFor({ timeout }).then(() => true, () => false);

test('chromium: the hub\'s ＋ Add lists the products it does not use and may add, Most used first, without Lists and Notes (UC-WRK-50 checks 6, 9 and 18)', async (t) => {
  const walk = await addSheet(await sharedChromium(t), { width: 1440 });
  t.after(walk.close);
  const { page } = walk;
  assert.equal(await isShown(addRow(page)), true, 'the hub\'s last row offers no ＋ Add');
  await addRow(page).click();
  // A panel over the main area beside a sidebar that stays usable (#s10e), not a dialog over a scrim.
  const sheet = page.getByRole('region', { name: 'Add to House' });
  assert.equal(await isShown(sheet), true, 'the ＋ Add is not a panel over the main area');
  assert.equal(await page.getByRole('dialog').count(), 0, 'the ＋ Add opens a dialog');
  assert.equal(await isShown(sheet.getByRole('heading', { name: 'Most used' })), true, 'the heading Most used is not shown');
  assert.equal(await addRow(page).getAttribute('aria-current'), 'page', 'the row does not say the panel is open');
  assert.equal(await sheet.getByRole('searchbox', { name: 'Search products' }).evaluate((field) => field === document.activeElement), true, 'the search is not focused when the panel opens');
  const names = await sheet.getByRole('article').getByRole('heading').allTextContents();
  assert.deepEqual(names, ['Posts', 'Planning', 'Workflows', 'Service desk'], 'the sheet offers a product in use, a locked one, one the workspace has off, or the base');
  assert.equal(await isShown(sheet.getByText('Lists and Notes are already in every hub.', { exact: true })), true, '“Lists and Notes are already in every hub.” is not shown');
  const card = (name) => sheet.getByRole('article').filter({ has: page.getByRole('heading', { name, exact: true }) });
  assert.equal(await card('Service desk').getByText('Also adds Workflows', { exact: true }).count(), 1, 'the desk does not say it also adds Workflows');
  assert.equal(await card('Posts').getByText('Needs nothing more', { exact: true }).count(), 1, 'the focal card does not say it needs nothing more');
  assert.match(await card('Posts').locator('footer').innerText(), /Adds to the sidebar:\s+Posts/);
  // A product has one colour wherever it stands: Posts' card draws its sidebar row's red.
  assert.equal(await card('Posts').locator('header [data-token]').getAttribute('data-token'), 'red', 'Posts\' card is not drawn in its sidebar row\'s colour');
  // Each card names the product it adds to the sidebar, Workflows included (#s10e).
  for (const name of ['Planning', 'Workflows', 'Service desk']) {
    assert.match(await card(name).locator('footer').innerText(), new RegExp(`Adds to the sidebar:\\s+${name}`), `${name}'s sidebar line`);
  }
  // At the panel's width a card of More products keeps Add beside its sidebar line (#s10e).
  const [line, add] = await Promise.all([card('Service desk').locator('footer').getByText('Adds to the sidebar:').boundingBox(), card('Service desk').getByRole('button', { name: 'Add', exact: true }).boundingBox()]);
  assert.ok(Math.abs((line.y + line.height / 2) - (add.y + add.height / 2)) < add.height / 2, 'Add stands under the sidebar line');
  const edges = await Promise.all(['Posts', 'Planning'].map((name) => card(name).evaluate((each) => getComputedStyle(each).borderTopColor)));
  assert.notEqual(edges[0], edges[1], 'Posts is not the focal card');
  await sheet.getByRole('searchbox', { name: 'Search products' }).fill('desk');
  assert.deepEqual(await sheet.getByRole('article').getByRole('heading').allTextContents(), ['Service desk']);
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT'), [], 'something was switched before Add');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: Add switches the product on in this hub, by the keyboard, and says where to find it (UC-WRK-50 check 6)', async (t) => {
  const walk = await addSheet(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  assert.equal(await isShown(addRow(page)), true, 'the hub\'s last row offers no ＋ Add');
  await addRow(page).focus();
  await page.keyboard.press('Enter');
  const sheet = page.getByRole('region', { name: 'Add to House' });
  assert.equal(await isShown(sheet), true, 'the ＋ Add is not a panel over the main area');
  const desk = sheet.getByRole('article').filter({ has: page.getByRole('heading', { name: 'Service desk', exact: true }) });
  await desk.getByRole('button', { name: 'Add', exact: true }).focus();
  await page.keyboard.press('Enter');
  assert.equal(await isShown(desk.getByText('Added', { exact: true })), true, '“Added” is not shown');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT').map((each) => [each.path, each.body]), [['/tenant/modules/SERVICE_DESK', { switch: 'ON', hub_id: HOUSE }]]);
  assert.match(await sheet.locator('[data-product-added]').innerText(), /Service desk is in House\./);
  // What it brought along is in use now and no longer offered.
  assert.equal(await sheet.getByRole('article').filter({ has: page.getByRole('heading', { name: 'Workflows', exact: true }) }).count(), 0, 'Workflows is still offered');
  // Escape leaves the panel, and the focus goes back to the row that opened it.
  await page.keyboard.press('Escape');
  assert.equal(await sheet.count(), 0, 'Escape does not close the panel');
  assert.equal(await addRow(page).evaluate((row) => row === document.activeElement), true, 'the focus does not go back to ＋ Add');
  assert.deepEqual(walk.errors(), []);
});

/** The hub's step of the phone's Browse, at 390×844, which ends in ＋ Add. */
async function addSheetOnPhone(browser) {
  const backend = addBackend();
  const walk = await productWalk(browser, {
    modules: WORKSPACE_ON, width: 390, height: 844, isMobile: true,
    placeModules: () => backend.states.filter((each) => each.on).map((each) => each.module),
    answer: backend.answer,
  });
  await walk.page.goto(`${served.origin}/hubs/${HOUSE}`);
  await walk.page.getByRole('link', { name: 'Browse', exact: true }).click();
  await walk.page.getByRole('link', { name: 'House', exact: true }).last().click();
  return walk;
}

const isFocused = (locator) => locator.evaluate((element) => element === document.activeElement);

test('chromium: at 390×844 the focus moves into the ＋ Add panel, and back to ＋ Add once it closes (UC-WRK-50 check 6)', async (t) => {
  const walk = await addSheetOnPhone(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  assert.equal(await isShown(addRow(page)), true, 'the phone\'s hub step does not end in ＋ Add');
  await addRow(page).focus();
  await page.keyboard.press('Enter');
  const sheet = page.getByRole('region', { name: 'Add to House' });
  const search = sheet.getByRole('searchbox', { name: 'Search products' });
  assert.equal(await isShown(search), true, 'the panel offers no search');
  assert.equal(await isFocused(search), true, 'the focus does not move into the panel when it opens');
  await page.keyboard.press('Escape');
  assert.equal(await sheet.count(), 0, 'Escape does not close the panel');
  assert.equal(await isShown(addRow(page)), true, 'the hub\'s step is not back after the panel');
  assert.equal(await isFocused(addRow(page)), true, 'the focus is lost when the panel closes');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: with nothing to offer, the ＋ Add panel still takes the focus and says so (UC-WRK-50 check 6)', async (t) => {
  // Every product the workspace allows is in use in the hub.
  const walk = await addSheet(await sharedChromium(t), { width: 1440, isEverythingInUse: true });
  t.after(walk.close);
  const { page } = walk;
  assert.equal(await isShown(addRow(page)), true, 'the hub\'s last row offers no ＋ Add');
  await addRow(page).focus();
  await page.keyboard.press('Enter');
  const sheet = page.getByRole('region', { name: 'Add to House' });
  const said = sheet.getByRole('status').getByText('Every product this workspace allows is in use in House.', { exact: true });
  assert.equal(await isShown(said), true, 'the panel does not say that nothing is offered');
  assert.equal(await sheet.getByRole('searchbox').count(), 0, 'a search is drawn where nothing is offered');
  assert.equal(await isFocused(sheet.getByRole('heading', { name: 'Add to House', exact: true })), true, 'the panel does not take the focus');
  await page.keyboard.press('Escape');
  assert.equal(await isFocused(addRow(page)), true, 'the focus does not go back to ＋ Add');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: a person who may not shape the hub sees no ＋ Add (UC-WRK-50 check 11)', async (t) => {
  const walk = await addSheet(await sharedChromium(t), { role: 'MEMBER' });
  t.after(walk.close);
  const { page } = walk;
  await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => done(undefined))));
  assert.equal(await addRow(page).count(), 0, 'a member is offered ＋ Add');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: at 390 px a hub with every product in use stands, and its step in Browse ends in ＋ Add (UC-WRK-50 check 6)', async (t) => {
  const every = ['WORKFLOWS', 'PLANNING', 'KNOWLEDGE', 'POSTS', 'WHITEBOARD', 'SERVICE_DESK', 'ASSETS', 'TIME', 'GOALS', 'INSIGHT', 'AGENTS'];
  const states = every.map((module) => ({ module, on: true, source: 'HUB', options: [] }));
  const walk = await productWalk(await sharedChromium(t), {
    modules: every, width: 390, height: 844, isMobile: true,
    answer: (method, path) => (path === '/tenant/modules' && method === 'GET' ? { json: { modules: states } } : undefined),
  });
  t.after(walk.close);
  const { page } = walk;
  // The hub's figures arrive after its rows: the walk looks once the inventory's has been read.
  const figures = page.waitForResponse((response) => response.url().includes(`/hubs/${HOUSE}/cmdb-health`));
  await page.goto(`${served.origin}/hubs/${HOUSE}`);
  await figures;
  await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => done(undefined))));
  assert.equal(await page.getByText('This screen stopped working').count(), 0, 'the hub stopped working');
  await page.getByRole('link', { name: 'Browse', exact: true }).click();
  await page.getByRole('link', { name: 'House', exact: true }).last().click();
  assert.equal(await isShown(addRow(page)), true, 'the phone\'s hub step does not end in ＋ Add');
  assert.equal(await page.getByText('This screen stopped working').count(), 0, 'the phone\'s hub step stopped working');
  assert.deepEqual(walk.errors(), []);
});

// A collection's From this hub's products (scene #s10j): UC-WRK-50 checks 6, 7 and 16. House
// uses Workflows with Types and forms and Planning with Estimates and Sprints, not Approvals;
// Kitchen leaves Sprints out and runs the hub's own Support flow. The server's halves are
// config/CollectionOptions_test.go, setting/ModuleOptions_test.go,
// test/integration/collection_options_test.go and, for the way back to columns,
// test/integration/scheme_leaves_test.go.
const KITCHEN = '01a0e2e0-0000-7000-8000-000000000003';
const BUCKET_TODO = '01a0e2e0-0000-7000-8000-0000000000b1';
const BUCKET_WAITING = '01a0e2e0-0000-7000-8000-0000000000b2';
const BUCKET_DONE = '01a0e2e0-0000-7000-8000-0000000000b3';

function collectionBackend() {
  const at = (module, key, on, source, extra = {}) => ({
    module, option: key, setting: `module.${module.toLowerCase()}.${key}`, kind: 'CHOICE', collection: true,
    standard: false, needs: [], value: on ? 'ON' : 'OFF', on, source, ...extra,
  });
  const here = {
    WORKFLOWS: [at('WORKFLOWS', 'types_forms', true, 'HUB'), at('WORKFLOWS', 'approvals', false, 'HUB')],
    PLANNING: [at('PLANNING', 'estimates', true, 'HUB'), at('PLANNING', 'sprints', false, 'COLLECTION', { needs: ['planning.estimates'] }), at('PLANNING', 'releases', true, 'HUB', { collection: false })],
  };
  const states = [
    { module: 'WORKFLOWS', on: true, source: 'HUB', options: here.WORKFLOWS },
    { module: 'PLANNING', on: true, source: 'HUB', options: here.PLANNING },
    { module: 'TIME', on: true, source: 'HUB', options: [] },
  ];
  // Kitchen runs the hub's own Support flow; the hub runs none, so stopping it goes back to columns.
  const shape = (statuses) => ({ statuses: statuses.map(([key, category]) => ({ key, name: null, category, color_token: 'label-blue' })), steps: [] });
  const flows = [
    { key: 'default', system: true, name: null, published: shape([['todo', 'TODO'], ['done', 'DONE']]), draft: null, published_at: null, version: 1 },
    { key: 'support', system: false, name: 'Support flow', hub_id: HUB.id, published: shape([['new', 'TODO'], ['waiting', 'IN_PROGRESS'], ['solved', 'DONE']]), draft: null, published_at: null, version: 1 },
  ];
  const scheme = [{ container_id: KITCHEN, entry_type: null, workflow: 'support' }];
  const column = (bucket_id, name, done) => ({ bucket_id, name, is_done_bucket: done, statuses: [], completes: done });
  return (method, path, query, body) => {
    if (path === '/tenant/modules' && method === 'GET') return { json: { modules: states } };
    if (path === '/workflows' && method === 'GET') return { json: { data: flows, scheme } };
    if (path === '/workflow-scheme:preview' && method === 'POST' && body?.container_id === KITCHEN && body.workflow === undefined) {
      return { json: { moves: [], entries: 3, removed: [], columns_before: [], columns_after: [], boards: [{
        collection_id: KITCHEN, level_before: 'WORKFLOW', level_after: 'COLUMNS', done_bucket_id: BUCKET_DONE, unmapped: [], moved: 1, column_only: 0,
        columns: [column(BUCKET_TODO, 'To do', false), column(BUCKET_WAITING, 'Waiting for the customer', false), column(BUCKET_DONE, 'Done', true)],
      }] } };
    }
    if (path === '/workflow-scheme' && method === 'PUT' && body?.container_id === KITCHEN && body.workflow === undefined) {
      scheme.splice(0, scheme.length);
      return { json: { container_id: KITCHEN, entry_type: null, workflow: null, entries_moved: 1 } };
    }
    const read = /^\/tenant\/modules\/([A-Z_]+)\/options$/.exec(path);
    if (read && method === 'GET' && query.get('collection_id') === KITCHEN) return { json: { data: here[read[1]] ?? [] } };
    const one = /^\/tenant\/modules\/([A-Z_]+)\/options\/([a-z_]+)$/.exec(path);
    if (one && method === 'PUT' && body?.collection_id === KITCHEN) {
      const held = here[one[1]].find((each) => each.option === one[2]);
      const on = body.value !== 'OFF';
      Object.assign(held, { on, value: on ? 'ON' : 'OFF', source: on ? 'HUB' : 'COLLECTION' });
      return { json: { data: here[one[1]] } };
    }
    return undefined;
  };
}

async function collectionProducts(browser) {
  const walk = await productWalk(browser, { modules: ['WORKFLOWS', 'PLANNING', 'TIME'], answer: collectionBackend() });
  await walk.page.goto(`${served.origin}/collections/${KITCHEN}/settings/products`);
  return walk;
}

// The section has no role of its own; its rows are found by their switches' names.
const productsSection = (page) => page.locator('[data-collection-options]');

test('chromium: a collection lists the options marked collection its hub uses, Sprints left out here, Approvals not at all (UC-WRK-50 check 7)', async (t) => {
  const walk = await collectionProducts(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const section = productsSection(page);
  assert.equal(await isShown(section.getByRole('switch', { name: 'Estimates' })), true, 'the collection does not list its hub\'s options');
  assert.deepEqual(await section.getByRole('switch').evaluateAll((all) => all.map((each) => [each.closest('[data-option]')?.getAttribute('data-option'), each.checked])),
    [['WORKFLOWS.types_forms', true], ['PLANNING.estimates', true], ['PLANNING.sprints', false]]);
  assert.equal(await isShown(section.getByText('Planning · this list leaves it out; the hub keeps it')), true, '“Planning · this list leaves it out; the hub keeps it” is not shown');
  assert.equal(await isShown(section.getByText('Only the options House uses are listed here.')), true, '“Only the options House uses are listed here.” is not shown');
  assert.deepEqual(walk.errors(), []);
});

test('chromium: taking Sprints back says it also adds Estimates first; Add both writes both at the collection, by the keyboard (UC-WRK-50 checks 6 and 7)', async (t) => {
  const walk = await collectionProducts(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const section = productsSection(page);
  const estimates = section.getByRole('switch', { name: 'Estimates' });
  assert.equal(await isShown(estimates), true, 'the collection does not list its hub\'s options');
  // Estimates left out first, so that Sprints needs it.
  await estimates.focus();
  await page.keyboard.press('Space');
  assert.equal(await isShown(section.locator('[data-option="PLANNING.estimates"]').getByText('Planning · this list leaves it out; the hub keeps it')), true, '“Planning · this list leaves it out; the hub keeps it” is not shown');
  await section.getByRole('switch', { name: 'Sprints' }).focus();
  await page.keyboard.press('Space');
  assert.equal(await isShown(section.getByText('Sprints also adds Estimates.')), true, '“Sprints also adds Estimates.” is not shown');
  const puts = () => walk.written.filter((each) => each.method === 'PUT').map((each) => [each.path, each.body]);
  assert.deepEqual(puts(), [['/tenant/modules/PLANNING/options/estimates', { value: 'OFF', collection_id: KITCHEN }]], 'Sprints was written before the answer');
  await section.getByRole('button', { name: 'Add both' }).focus();
  await page.keyboard.press('Enter');
  assert.equal(await isShown(section.locator('[data-option="PLANNING.sprints"]').getByText('Planning', { exact: true })), true, '“Planning” is not shown');
  assert.deepEqual(puts().slice(1), [
    ['/tenant/modules/PLANNING/options/estimates', { value: 'INHERIT', collection_id: KITCHEN }],
    ['/tenant/modules/PLANNING/options/sprints', { value: 'INHERIT', collection_id: KITCHEN }],
  ]);
  assert.deepEqual(walk.errors(), []);
});

test('chromium: leaving out Types and forms says first that every entry keeps its type, marked hidden (UC-WRK-50 check 16)', async (t) => {
  const walk = await collectionProducts(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const section = productsSection(page);
  const types = section.getByRole('switch', { name: 'Types and forms' });
  assert.equal(await isShown(types), true, 'the collection does not list Types and forms');
  await types.click();
  assert.equal(await isShown(section.getByText('Left out here, every entry keeps its type, marked hidden, and new entries take the system type.')), true, '“Left out here, every entry keeps its type, marked hidden, and new entries take the system type.” is not shown');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT'), [], 'Types and forms was left out before the answer');
  await section.getByRole('button', { name: 'Leave out' }).click();
  assert.equal(await isShown(section.locator('[data-option="WORKFLOWS.types_forms"]').getByText('Workflows · this list leaves it out; the hub keeps it')), true, '“Workflows · this list leaves it out; the hub keeps it” is not shown');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT').map((each) => [each.path, each.body]), [['/tenant/modules/WORKFLOWS/options/types_forms', { value: 'OFF', collection_id: KITCHEN }]]);
  assert.deepEqual(walk.errors(), []);
});

test('chromium: the row Workflow names what runs here, and stopping it shows the way back to columns first, by the keyboard (UC-WRK-50 check 16)', async (t) => {
  const walk = await collectionProducts(await sharedChromium(t));
  t.after(walk.close);
  const { page } = walk;
  const row = productsSection(page).locator('[data-option="WORKFLOWS.workflow"]');
  assert.equal(await isShown(row.getByText('Workflows · Support flow — statuses and steps')), true, 'the row Workflow does not name what runs here');
  await row.getByRole('button', { name: 'Change' }).focus();
  await page.keyboard.press('Enter');
  const runs = row.getByRole('combobox', { name: 'Runs in this list' });
  await runs.focus();
  await runs.selectOption({ label: 'Columns, without a workflow' });
  assert.equal(await isShown(row.getByText('Without a workflow the board keeps its columns: To do · Waiting for the customer · Done. Done means done. 1 entry changes column.')), true, '“Without a workflow the board keeps its columns: To do · Waiting for the customer · Done. Done means done. 1 entry changes column.” is not shown');
  const sent = () => walk.written.filter((each) => each.path.startsWith('/workflow-scheme')).map((each) => [each.method, each.path, each.body]);
  assert.deepEqual(sent(), [['POST', '/workflow-scheme:preview', { container_id: KITCHEN }]], 'the workflow stopped before the way back was shown');
  await row.getByRole('button', { name: 'Back to columns' }).focus();
  await page.keyboard.press('Enter');
  assert.equal(await isShown(row.getByText('Workflows · none runs here; the columns are the states')), true, '“Workflows · none runs here; the columns are the states” is not shown');
  assert.deepEqual(sent().slice(1), [['PUT', '/workflow-scheme', { container_id: KITCHEN, confirm: true }]]);
  assert.deepEqual(walk.errors(), []);
});

// A person who may not shape (UC-WRK-50 check 11): a member opens the hub's Settings → Products and
// the collection's From this hub's products by their addresses and is told the settings are not
// theirs; no switch stands there, none greyed, and nothing is written.
async function memberSettings(browser, path, answer) {
  const walk = await productWalk(browser, {
    modules: ['WORKFLOWS', 'PLANNING', 'KNOWLEDGE', 'GOALS'], placeModules: () => ['WORKFLOWS', 'PLANNING', 'KNOWLEDGE'],
    answer: (method, at, query, body) => {
      if (at === '/memberships') {
        const rows = query.get('scope_type') === 'TENANT' ? [{ id: 'm0', scope_type: 'TENANT', account_id: ACCOUNT.id, role: 'MEMBER' }] : [];
        return { json: { ...PAGE, data: rows, grantable_roles: [] } };
      }
      return answer(method, at, query, body);
    },
  });
  const roles = walk.page.waitForResponse((response) => response.url().includes('/api/v1/memberships'));
  await walk.page.goto(`${served.origin}${path}`);
  await roles;
  return walk;
}

async function assertNoSwitch(walk) {
  const { page } = walk;
  assert.equal(await isShown(page.getByText('Only someone who may change how this place is set up sees its settings.'), 10_000), true, 'the member is not told the settings are not theirs');
  assert.equal(await page.getByRole('switch').count(), 0, 'a member is shown a switch');
  assert.equal(await page.locator('[data-module], [data-option], [data-collection-options]').count(), 0, 'a member is shown a product or an option');
  assert.equal(await page.locator('main [aria-disabled="true"]').count(), 0, 'a member is shown something greyed');
  assert.deepEqual(walk.written.filter((each) => each.path.startsWith('/tenant/modules')), [], 'a product or an option was written');
  assert.deepEqual(walk.errors(), []);
}

test('chromium: a person who may not shape the hub sees no switch in its Settings → Products, and nothing greyed (UC-WRK-50 check 11)', async (t) => {
  const walk = await memberSettings(await sharedChromium(t), `/hubs/${HOUSE}/settings/modules`, hubBackend());
  t.after(walk.close);
  await assertNoSwitch(walk);
});

test('chromium: a person who may not shape the collection sees no switch in its From this hub\'s products, and nothing greyed (UC-WRK-50 check 11)', async (t) => {
  const walk = await memberSettings(await sharedChromium(t), `/collections/${KITCHEN}/settings/products`, collectionBackend());
  t.after(walk.close);
  await assertNoSwitch(walk);
});

// The search's offer (concept §7.8): typed "sprints", the palette answers a person who may shape the
// hub with *Add Planning with Sprints to House*, says before it acts that it also adds Estimates,
// and adds Planning, then Estimates, then Sprints in this hub; a member is offered nothing.
// No use case carries the rule; the writes are the ones the server's halves above prove.
function partBackend() {
  const options = [
    option('estimates', 'AVAILABLE', { on: false, collection: true }),
    option('sprints', 'AVAILABLE', { on: false, collection: true, needs: ['planning.estimates'] }),
  ];
  const states = [
    { module: 'PLANNING', on: false, source: 'WORKSPACE', options },
    { module: 'TIME', on: true, source: 'HUB', options: [] },
  ];
  return (method, path, query, body) => {
    if (path === '/tenant/modules' && method === 'GET') return { json: { modules: states } };
    if (path === '/tenant/modules/PLANNING' && method === 'PUT' && body?.hub_id === HOUSE) {
      Object.assign(states[0], { on: true, source: 'HUB' });
      return { json: { modules: states } };
    }
    const one = /^\/tenant\/modules\/PLANNING\/options\/([a-z_]+)$/.exec(path);
    if (one && method === 'PUT' && body?.hub_id === HOUSE) {
      Object.assign(options.find((each) => each.option === one[1]), { value: body.value, on: body.value === 'ON', source: 'HUB' });
      return { json: { data: options } };
    }
    return undefined;
  };
}

async function partWalk(browser, role) {
  const backend = partBackend();
  const walk = await productWalk(browser, {
    modules: ['PLANNING', 'TIME'],
    answer: (method, path, query, body) => {
      if (path === '/memberships' && role !== 'OWNER') {
        const rows = query.get('scope_type') === 'TENANT' ? [{ id: 'm0', scope_type: 'TENANT', account_id: ACCOUNT.id, role }] : [];
        return { json: { ...PAGE, data: rows, grantable_roles: [] } };
      }
      return backend(method, path, query, body);
    },
  });
  const roles = walk.page.waitForResponse((response) => response.url().includes('/api/v1/memberships'));
  await walk.page.goto(`${served.origin}/hubs/${HOUSE}`);
  await roles;
  assert.equal(await isShown(walk.page.getByRole('link', { name: 'Overview', exact: true }).first(), 10_000), true, 'the link Overview is not shown');
  await walk.page.keyboard.press('Control+k');
  const field = walk.page.getByRole('combobox', { name: 'Search everything' });
  assert.equal(await isShown(field), true, 'the palette does not open');
  await field.fill('sprints');
  return walk;
}

test('chromium: the search answers "sprints" with Add Planning with Sprints to the hub, saying what it also adds, and adds it (concept §7.8)', async (t) => {
  const walk = await partWalk(await sharedChromium(t), 'OWNER');
  t.after(walk.close);
  const { page } = walk;
  const row = page.locator('#search-menu').getByRole('option').filter({ hasText: 'Add Planning with Sprints to House' });
  assert.equal(await isShown(row), true, '“Add Planning with Sprints to House” is not offered');
  assert.equal(await isShown(row.getByText('Also adds Estimates')), true, '“Also adds Estimates” is not said before it acts');
  await row.click();
  assert.equal(await isShown(page.getByText('Planning with Sprints is in House.').first()), true, '“Planning with Sprints is in House.” is not shown');
  assert.deepEqual(walk.written.filter((each) => each.method === 'PUT').map((each) => [each.path, each.body]), [
    ['/tenant/modules/PLANNING', { switch: 'ON', hub_id: HOUSE }],
    ['/tenant/modules/PLANNING/options/estimates', { value: 'ON', hub_id: HOUSE }],
    ['/tenant/modules/PLANNING/options/sprints', { value: 'ON', hub_id: HOUSE }],
  ]);
  assert.deepEqual(walk.errors(), []);
});

test('chromium: a person who may not shape the hub is not offered to add Planning with Sprints (concept §7.8, P-05)', async (t) => {
  const walk = await partWalk(await sharedChromium(t), 'MEMBER');
  t.after(walk.close);
  const { page } = walk;
  // The hits arrive a beat after the typing: the offer would stand among them by then.
  await page.waitForResponse((response) => response.url().includes('/api/v1/search'), { timeout: 10_000 }).catch(() => undefined);
  assert.equal(await isShown(page.locator('#search-menu').getByRole('option').first()), true, 'the palette lists nothing');
  assert.equal(await page.locator('#search-menu').getByText(/^Add Planning/u).count(), 0, 'a member is offered to add Planning');
  assert.deepEqual(walk.written.filter((each) => each.path.startsWith('/tenant/modules')), [], 'a product or an option was written');
  assert.deepEqual(walk.errors(), []);
});
