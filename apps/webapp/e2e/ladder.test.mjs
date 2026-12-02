// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A hub's and a collection's ladder in their settings (scene #s4): UC-WRK-47 checks 5, 6 and 13.
// The ladder starts from a preset or the workspace's levels, names a level for its place, and is
// sent whole as `ladder`; a level taken out first says what it reaches, then hides its entries or
// moves them, a move the server refuses is said and held, and the level can be put back; a change
// of the level in the columns says first which level leaves and which enters. The refusal of an
// old write is said under the ladder.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';
import { serve } from './serve.mjs';
import { COLLECTION, HUB } from './fixture.mjs';
import { productWalk } from './productwalk.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const level = (key, shape, extra = {}) => ({
  key, shape, system: false, name: key[0].toUpperCase() + key.slice(1).replace('_', '-'), plural_name: null, translations: {}, icon: 'flag',
  rank: 0, children: [], standalone: false, nests: 0, board: false, hub_id: null, archived: false, version: 1, ...extra,
});
const system = (key, shape) => level(key, shape, { system: true, name: null, version: 0 });
const LEVELS = [
  level('epic', 'TASK', { standalone: true, children: ['story'] }), level('feature', 'TASK'), level('story', 'TASK', { standalone: true, children: ['sub_task'] }),
  system('task', 'TASK'), system('work_package', 'WORK_PACKAGE'), level('sub_task', 'WORK_PACKAGE'), system('activity', 'ACTIVITY'),
].map((each, rank) => ({ ...each, rank }));
const type = (key, levelKey, icon, color, position) => ({
  key, level: 'TASK', level_key: levelKey, system: false, name: key[0].toUpperCase() + key.slice(1), icon, color_token: color, completable: true, workflow: true,
  record: false, schedulable: true, estimable: true, allowed_children: [], position, archived: false, version: 1, description: '', translations: {},
});
/** Story offers its own type and Bug; Epic its own alone. */
const TYPES = [type('epic', 'epic', 'zap', 'violet', 0), type('story', 'story', 'star', 'green', 1), type('bug', 'story', 'circle-alert', 'red', 2)];
const option = (name, on) => ({
  module: 'WORKFLOWS', option: name, setting: `module.workflows.${name}`, kind: 'CHOICE', collection: false, standard: false,
  needs: [], value: on ? 'ON' : 'OFF', on, source: 'WORKSPACE',
});
const problem = (code, params = {}) => ({
  status: 409, contentType: 'application/problem+json',
  json: { type: 'about:blank', title: code, status: 409, code: 'conflict', detail_code: code, params },
});

const HUB_LADDER = [
  { key: 'epic', shape: 'TASK', name: null, standalone: true, nests: 0, board: false },
  { key: 'story', shape: 'TASK', name: null, standalone: true, nests: 0, board: true },
  { key: 'sub_task', shape: 'WORK_PACKAGE', name: null, standalone: false, nests: 0, board: false },
];
const structureOf = (ladder, source = 'HUB', locks = {}) => ({
  preset: null,
  settings: {
    levels: [{ type: 'TASK', name: null }], fields: { TASK: { capabilities: ['COMPLETION'] } }, ladder,
    views: { offered: ['LIST_COLLAPSED', 'KANBAN'], default: 'LIST_COLLAPSED' }, counts: { figure: 'OPEN', field_key: null },
    completion: 'MANUAL', capture: [], celebration: 'ALL', automation: [],
  },
  sources: { levels: source }, locks, counts_clipped: null,
});

/**
 * A walk of one place's settings at *Types & forms*, its ladder kept by the walk: `preview` and
 * `save` answer the structure's preview and write, given what the client sent.
 */
async function place(t, { container, ladder, locks, preview = () => undefined, save = () => undefined, width, height, isMobile, types = TYPES, templates } = {}) {
  const browser = await sharedChromium(t);
  let shown = { ...container, structure: structureOf(ladder, container.type === 'HUB' ? 'HUB' : 'COLLECTION', locks) };
  const base = `/containers/${container.id}`;
  const walk = await productWalk(browser, {
    modules: ['WORKFLOWS'], width, height, isMobile,
    answer: (method, path, query, body) => {
      if (path === '/levels' && method === 'GET') return { json: { data: LEVELS, release_waiting: false } };
      if (path === '/entry-types' && method === 'GET') return { json: { data: types } };
      if (templates && path === '/config/templates' && method === 'GET' && query.get('hub_id') === container.id) return { json: { data: templates } };
      if (path === '/tenant/modules/WORKFLOWS/options' && method === 'GET') return { json: { data: [option('own_levels', true)] } };
      if (path === base && method === 'GET') return { json: shown };
      if (path === '/containers' && query.get('type') === 'HUB' && container.type === 'HUB') return { json: { data: [shown], items: [], page: { next_cursor: null, has_more: false } } };
      if (path === '/containers' && query.get('parent_id') === container.parent_id && container.type === 'COLLECTION') return { json: { data: [shown], items: [], page: { next_cursor: null, has_more: false } } };
      if (path === `${base}/structure:preview` && method === 'POST') {
        return preview(body) ?? { json: { narrows: false, relevel: [], levels: [], fields: [], views: [], automation: [], keeping: [], flatten: { entries: 0 } } };
      }
      if (path === `${base}/structure` && method === 'PATCH') {
        const own = save(body);
        if (own?.status === 409) return own;
        shown = { ...shown, version: shown.version + 1, structure: structureOf(body.settings?.ladder ?? ladder, shown.structure.sources.levels, locks) };
        return own ?? { json: shown };
      }
      return undefined;
    },
  });
  t.after(walk.close);
  const kind = container.type === 'HUB' ? 'hubs' : 'collections';
  await walk.page.goto(`${served.origin}/${kind}/${container.id}/settings/types`);
  const ladderBox = walk.page.locator('[data-ladder]');
  await ladderBox.getByRole('group', { name: ladder[0].name ?? LEVELS.find((each) => each.key === ladder[0].key).name ?? 'Task' }).waitFor({ timeout: 10_000 });
  return { ...walk, ladderBox };
}

const rungNames = async (ladderBox) => (await ladderBox.locator('ol > li[role="group"]').evaluateAll((rows) => rows.map((row) => row.getAttribute('aria-labelledby') && document.getElementById(row.getAttribute('aria-labelledby')).innerText.trim())));
/** Does `act` and waits for the structure's write it makes to be answered. */
async function saved(page, act) {
  const answered = page.waitForResponse((response) => response.request().method() === 'PATCH' && response.url().endsWith('/structure'), { timeout: 10_000 });
  await act();
  await answered;
}
const patches = (written, id) => written.filter((each) => each.method === 'PATCH' && each.path === `/containers/${id}/structure`);

test('chromium: a hub adds a level of the workspace in its place and names one for itself, by the keyboard (UC-WRK-47 check 5)', async (t) => {
  const hub = { ...HUB, name: 'Mobile app' };
  const { page, ladderBox, written, errors } = await place(t, { container: hub, ladder: HUB_LADDER });
  assert.deepEqual(await rungNames(ladderBox), ['Epic', 'Story', 'Sub-task'], 'the ladder in the rank order');
  // Story offers two types, drawn as tiles beside it; Epic's one type adds nothing to its name.
  const story = ladderBox.getByRole('group', { name: 'Story' });
  assert.equal(await story.getByRole('img', { name: 'Story', exact: true }).count() + await story.getByRole('img', { name: 'Bug', exact: true }).count(), 2, 'Story shows its two types');
  assert.equal(await ladderBox.getByRole('group', { name: 'Epic' }).getByRole('img', { name: 'Epic', exact: true }).count(), 0);
  await ladderBox.getByText('This hub chose its own ladder. Another hub\'s ladder does not change.').waitFor({ timeout: 5_000 });
  assert.equal(await ladderBox.getByText('3 of 8 levels in this ladder').count(), 1);

  // Feature goes in between Epic and Story, where the rank puts it.
  await ladderBox.getByRole('button', { name: 'Add a level from the workspace' }).click();
  await page.getByRole('menuitem', { name: 'Feature' }).click();
  assert.deepEqual(await rungNames(ladderBox), ['Epic', 'Feature', 'Story', 'Sub-task']);

  // Story is called Ticket here: the grip's menu, by the keyboard.
  const grip = ladderBox.getByRole('button', { name: 'More for Story' });
  await grip.focus();
  await page.keyboard.press('Enter');
  const nameItem = page.getByRole('menuitem', { name: 'Name it here' });
  await nameItem.waitFor({ timeout: 5_000 });
  await nameItem.focus();
  await page.keyboard.press('Enter');
  const field = page.getByRole('textbox', { name: 'What Story is called here' });
  await field.waitFor({ timeout: 5_000 });
  assert.equal(await field.evaluate((element) => element === document.activeElement), true, 'the field takes the focus');
  await page.keyboard.type('Ticket');
  assert.deepEqual(await rungNames(ladderBox), ['Epic', 'Feature', 'Ticket', 'Sub-task']);
  // Its plural beside the name (S13 choice 893), for a child section and a group's count.
  await page.getByRole('textbox', { name: 'Plural of Ticket here' }).fill('Tickets');

  await saved(page, () => page.getByRole('button', { name: 'Save', exact: true }).click());
  const sent = patches(written, hub.id);
  assert.equal(sent.length, 1, 'one write of the hub, no other place');
  assert.deepEqual(sent[0].body.settings.ladder.map((rung) => [rung.key, rung.name ?? null, rung.plural_name ?? null]), [['epic', null, null], ['feature', null, null], ['story', 'Ticket', 'Tickets'], ['sub_task', null, null]]);
  assert.equal(sent[0].body.settings.levels, undefined, 'the old members are not sent beside the ladder');
  assert.equal(written.some((each) => each.method !== 'GET' && each.path.startsWith('/containers/') && !each.path.startsWith(`/containers/${hub.id}`)), false, 'another place is not written');
  assert.deepEqual(errors(), []);
});

test('chromium: the types table names each type\'s level as the ladder names it, and a level\'s own type by its shape\'s word, never twice (#s4, S13 finding 33)', async (t) => {
  // As Scrum's hub: the system task level is called Story here, and the type Story stands on it.
  const hub = { ...HUB, id: '01a0e2e0-0000-7000-8000-0000000048f1' };
  const ladder = [{ key: 'epic', shape: 'TASK', name: null, standalone: true, nests: 0, board: false }, { key: 'task', shape: 'TASK', name: 'Story', standalone: true, nests: 0, board: true }];
  const systemTask = { ...type('task', null, 'task', 'slate', 3), system: true, name: null };
  const { page, errors } = await place(t, { container: hub, ladder, types: [...TYPES, systemTask] });
  const rowOf = (key) => page.getByRole('row').filter({ has: page.locator(`[data-entry-type="${key}"]`) });
  await rowOf('epic').waitFor({ timeout: 10_000 });
  assert.match(await rowOf('epic').innerText(), /Epic\s+Epic/, 'the type Epic on the level Epic, as Administration → Levels puts it');
  assert.match(await rowOf('task').innerText(), /^\s*Task\s+Story/, 'the level\'s own type by the shape\'s word, on the level the place calls Story');
  assert.deepEqual(errors(), []);
});

test('chromium: a collection starts its ladder from a preset, and names the task level its own way (UC-WRK-47 check 5)', async (t) => {
  const ladder = [{ key: 'task', shape: 'TASK', name: 'Story', standalone: true, nests: 0, board: true }];
  const { page, ladderBox, written } = await place(t, { container: COLLECTION, ladder });
  assert.deepEqual(await rungNames(ladderBox), ['Story'], 'task reads Story in this collection');
  await ladderBox.getByText('This collection chose its own ladder. Another collection\'s ladder does not change.').waitFor({ timeout: 5_000 });

  await ladderBox.getByRole('button', { name: 'Project' }).click();
  await page.waitForFunction(() => document.querySelector('[data-ladder]')?.textContent?.includes('3 of 8'), null, { timeout: 5_000 });
  assert.deepEqual(await rungNames(ladderBox), ['Task', 'Work package', 'Activity'], 'the preset\'s ladder, its levels by the workspace\'s words');
  assert.equal(await ladderBox.getByRole('radio', { name: 'A preset' }).isChecked(), true);
  const brings = ladderBox.getByText('Project brings Task, Work package, and Activity.');
  assert.equal(await brings.count(), 1, 'the card names the preset\'s levels in the workspace\'s words');
  assert.equal(await ladderBox.getByRole('button', { name: 'Project, chosen' }).getAttribute('aria-describedby'), await brings.getAttribute('id'), 'the chosen preset is described by its levels');

  await saved(page, () => page.getByRole('button', { name: 'Save', exact: true }).click());
  const sent = patches(written, COLLECTION.id);
  assert.equal(sent.length, 1);
  assert.deepEqual(sent[0].body.settings.ladder.map((rung) => rung.key), ['task', 'work_package', 'activity']);
});

// S13 finding 32: the hub's ladder came from the template it took (the record *Started from* reads),
// so its source is that template, chosen; changed since, it is the hub's own.
const TEMPLATE_LADDER = [
  { key: 'epic', shape: 'TASK', name: null, done_name: null, children: ['story'], standalone: true, nests: 0, board: false },
  { key: 'story', shape: 'TASK', name: null, done_name: null, children: ['sub_task'], standalone: true, nests: 0, board: true },
  { key: 'sub_task', shape: 'WORK_PACKAGE', name: null, done_name: null, children: [], standalone: false, nests: 0, board: false },
];
const SCRUM_TEMPLATE = {
  key: 'scrum_team', version: 4, name: 'scrum_team', origin: 'HUBTASK', provenance: 'scrum_team@4', document: {}, created_at: '2026-11-01T09:00:00Z',
  taken_version: 4, update_available: false, hub_document: { structure: { ladder: { value: TEMPLATE_LADDER } } }, collection_document: null, questions: [],
};

test('chromium: a hub whose ladder came from a template names it as the ladder\'s source, chosen; changed since, the hub\'s own (#s4)', async (t) => {
  const hub = { ...HUB, name: 'Mobile app' };
  const { page, ladderBox, errors } = await place(t, { container: hub, ladder: TEMPLATE_LADDER, templates: [SCRUM_TEMPLATE] });
  await ladderBox.getByText('This hub\'s ladder comes from the template Scrum team. Another hub\'s ladder does not change.').waitFor({ timeout: 5_000 });
  assert.equal(await ladderBox.getByRole('radio', { name: 'From a template' }).isChecked(), true, 'the template\'s start is chosen');
  assert.equal(await ladderBox.getByRole('combobox', { name: 'From a template' }).evaluate((select) => select.selectedOptions[0]?.textContent.trim()), 'Scrum team');
  assert.equal(await ladderBox.getByText('This hub chose its own ladder.', { exact: false }).count(), 0);

  // Story renamed and saved: the ladder is the hub's own now.
  await ladderBox.getByRole('button', { name: 'More for Story' }).click();
  await page.getByRole('menuitem', { name: 'Name it here' }).click();
  await page.getByRole('textbox', { name: 'What Story is called here' }).fill('Ticket');
  await saved(page, () => page.getByRole('button', { name: 'Save', exact: true }).click());
  await ladderBox.getByText('This hub chose its own ladder. Another hub\'s ladder does not change.').waitFor({ timeout: 5_000 });
  assert.deepEqual(errors(), []);
});

test('chromium: a level taken out says what it reaches, refuses a move its children do not allow, and hides them (UC-WRK-47 check 6)', async (t) => {
  const hub = { ...HUB, name: 'Mobile app' };
  const asked = [];
  const { page, ladderBox, written, errors } = await place(t, {
    container: hub, ladder: HUB_LADDER,
    preview: (body) => {
      asked.push(body);
      if (body.removed_levels?.story === 'epic') return problem('levels.move_refuses_children', { level: 'epic' });
      return { json: { narrows: true, relevel: [{ from: 'story', to: null, entries: 42, children: 12 }], levels: [], fields: [], views: [], automation: [], keeping: [], flatten: { entries: 0 } } };
    },
  });
  await ladderBox.getByRole('button', { name: 'Take Story out of this ladder' }).click();
  assert.deepEqual(await rungNames(ladderBox), ['Epic', 'Sub-task']);
  await page.getByRole('button', { name: 'Save', exact: true }).click();

  const dialog = page.getByRole('dialog', { name: 'Take the level Story out of this hub?' });
  await dialog.waitFor({ timeout: 5_000 });
  await dialog.getByText('42 entries on Story are reached.').waitFor();
  await dialog.getByText('12 of them have entries below.').waitFor();
  await dialog.getByText('Nothing is deleted.').waitFor();
  assert.equal(await dialog.getByRole('note').filter({ hasText: 'Nothing is deleted.' }).count(), 1, 'said as a message of its own, as the scene draws it');
  assert.equal(await dialog.getByRole('radio', { name: 'Hide' }).isChecked(), true, 'Hide is the default');

  // Moving them to Epic is asked first, and refused: said, and the save held.
  await dialog.getByRole('radio', { name: 'Move to …' }).check();
  await dialog.getByRole('list', { name: 'Before saving' }).getByText('Epic does not allow the entries below them. Hide them instead, or choose another level.').waitFor({ timeout: 5_000 });
  // The save bar's own preview, asked once the draft rests, may land after the move's: the move is
  // found among the previews, not taken as the last.
  assert.equal(asked.find((body) => body.removed_levels)?.removed_levels.story, 'epic', 'the move was asked of the server');
  assert.equal(await dialog.getByRole('button', { name: 'Move and save' }).getAttribute('aria-disabled'), 'true');

  await dialog.getByRole('button', { name: 'Hide them instead' }).click();
  await saved(page, () => dialog.getByRole('button', { name: 'Hide the level' }).click());
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  const sent = patches(written, hub.id);
  assert.equal(sent.length, 1);
  assert.deepEqual(sent[0].body.removed_levels, { story: 'HIDE' });
  assert.deepEqual(sent[0].body.settings.ladder.map((rung) => rung.key), ['epic', 'sub_task']);
  assert.deepEqual(await rungNames(ladderBox), ['Epic', 'Sub-task']);
  // The refused move's 409 is the walk's own answer; nothing else may fail.
  assert.deepEqual(errors().filter((row) => !String(row.message).includes('Conflict')), []);
});

test('chromium: a level taken out moves its entries to a level of its shape, or is put back (UC-WRK-47 check 6)', async (t) => {
  const hub = { ...HUB, name: 'Mobile app' };
  const ladder = [...HUB_LADDER.slice(0, 2), { key: 'task', shape: 'TASK', name: null, standalone: true, nests: 0, board: false }, HUB_LADDER[2]];
  const { page, ladderBox, written } = await place(t, {
    container: hub, ladder,
    preview: () => ({ json: { narrows: true, relevel: [{ from: 'story', to: null, entries: 1, children: 0 }], levels: [], fields: [], views: [], automation: [], keeping: [], flatten: { entries: 0 } } }),
  });
  // Put back: the dialog closes, the level is in the ladder again as it was, nothing is written.
  await ladderBox.getByRole('button', { name: 'Take Story out of this ladder' }).click();
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  let dialog = page.getByRole('dialog', { name: 'Take the level Story out of this hub?' });
  await dialog.getByRole('button', { name: 'Put Story back' }).click();
  await dialog.waitFor({ state: 'detached', timeout: 5_000 });
  assert.deepEqual(await rungNames(ladderBox), ['Epic', 'Story', 'Task', 'Sub-task']);
  assert.equal(await ladderBox.getByRole('group', { name: 'Story' }).getByText('Board level').count(), 1, 'in the columns again');
  assert.equal(patches(written, hub.id).length, 0);

  // Move to Task.
  await ladderBox.getByRole('button', { name: 'Take Story out of this ladder' }).click();
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  dialog = page.getByRole('dialog', { name: 'Take the level Story out of this hub?' });
  await dialog.getByRole('radio', { name: 'Move to …' }).check();
  await dialog.getByRole('combobox', { name: 'The level the entries on Story move to' }).selectOption('task');
  await dialog.getByText('1 entry moves to Task.').waitFor({ timeout: 5_000 });
  await saved(page, () => dialog.getByRole('button', { name: 'Move and save' }).click());
  assert.deepEqual(patches(written, hub.id)[0].body.removed_levels, { story: 'task' });
});

test('chromium: an old write that meets a ladder with levels of the workspace\'s own is said under the ladder (structure.ladder_required)', async (t) => {
  const hub = { ...HUB, name: 'Mobile app' };
  const { page, ladderBox } = await place(t, { container: hub, ladder: HUB_LADDER, save: () => problem('structure.ladder_required') });
  await ladderBox.getByRole('switch', { name: 'Under itself' }).first().click();
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  await ladderBox.getByText('This place works with levels of its own. Change its levels in the ladder.').waitFor({ timeout: 5_000 });
});

test('chromium: changing the level in the columns says which level leaves and which enters, then saves (UC-WRK-47 check 13)', async (t) => {
  const hub = { ...HUB, name: 'Mobile app' };
  // More entries than one request places: the write is answered by a job (202).
  const job = { status: 202, json: { job_id: '01a0e2e0-0000-7000-8000-0000000000f2', status: 'QUEUED', progress: null, result_url: null } };
  const { page, ladderBox, written } = await place(t, { container: hub, ladder: HUB_LADDER, save: () => job });
  await ladderBox.getByRole('group', { name: 'Epic' }).getByRole('radio', { name: 'In the columns' }).check();
  assert.equal(await ladderBox.getByRole('group', { name: 'Epic' }).getByText('Board level').count(), 1);
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Change the level in the columns?' });
  await dialog.waitFor({ timeout: 5_000 });
  await dialog.getByText('Story leaves the columns; its entries keep whether they are done and their status.').waitFor();
  await dialog.getByText('Epic enters the columns', { exact: false }).waitFor();
  assert.equal(patches(written, hub.id).length, 0, 'nothing is written before the preview is confirmed');
  await saved(page, () => dialog.getByRole('button', { name: 'Change and save' }).click());
  assert.deepEqual(patches(written, hub.id)[0].body.settings.ladder.map((rung) => [rung.key, rung.board]), [['epic', true], ['story', false], ['sub_task', false]]);
  // The job's answer carries no structure: the panel starts again from the one read after it.
  await ladderBox.getByRole('group', { name: 'Epic' }).getByText('Board level').waitFor({ timeout: 5_000 });
  assert.equal(await page.getByText('The settings were changed meanwhile').count(), 0, 'the own write is not taken for one made elsewhere');
  assert.equal(await page.getByText('1 change').count(), 0, 'nothing is left to save');
});

test('chromium: a refusal of the ladder names its levels by their names, at the preview and at the write (UC-WRK-47 check 7)', async (t) => {
  const hub = { ...HUB, name: 'Mobile app' };
  let refusedAt = 'preview';
  const { page, ladderBox, written } = await place(t, {
    container: hub, ladder: HUB_LADDER,
    preview: () => (refusedAt === 'preview' ? problem('levels.shape_order', { level: 'sub_task', child_level: 'story' }) : undefined),
    save: () => (refusedAt === 'save' ? problem('levels.shape_order', { level: 'epic', child_level: 'sub_task' }) : undefined),
  });
  await ladderBox.getByRole('switch', { name: 'Under itself' }).first().click();
  await page.getByRole('button', { name: 'Save', exact: true }).click();
  const refusal = ladderBox.getByText('cannot stand under', { exact: false });
  await refusal.waitFor({ timeout: 5_000 });
  assert.match(await refusal.textContent(), /^Story cannot stand under Sub-task: a level below carries no more than the one above/, 'the preview\'s refusal names its levels');
  assert.equal(patches(written, hub.id).length, 0, 'a refused preview writes nothing');

  refusedAt = 'save';
  await saved(page, () => page.getByRole('button', { name: 'Save', exact: true }).click());
  await page.waitForFunction(() => /cannot stand under/.test(document.querySelector('[data-ladder]')?.textContent ?? '') && !/Story cannot stand under Sub-task|story cannot stand under sub_task/.test(document.querySelector('[data-ladder]')?.textContent ?? ''), null, { timeout: 5_000 }).catch(() => undefined);
  assert.match(await refusal.textContent(), /^Sub-task cannot stand under Epic: a level below carries no more than the one above/, 'the write\'s refusal names its levels');
  assert.equal(patches(written, hub.id).length, 1, 'the write was sent and refused');
  assert.equal(await ladderBox.getByText(/sub_task|\bepic\b|\bstory\b/).count(), 0, 'a level is said by its key');
});

test('chromium: the last level of a ladder is not taken out, and the remove mark says why in words', async (t) => {
  const hub = { ...HUB, name: 'Mobile app' };
  const { page, ladderBox, written } = await place(t, { container: hub, ladder: [HUB_LADDER[1]] });
  const remove = ladderBox.getByRole('button', { name: 'Take Story out of this ladder' });
  assert.equal(await remove.getAttribute('aria-disabled'), 'true', 'the last rung\'s remove mark is held');
  // Drawn in the foot, beside the remove mark's own bubble that shows on focus.
  const said = ladderBox.getByText('A ladder keeps at least one level.').filter({ visible: true });
  assert.equal(await said.count(), 1, 'the reason is drawn as text');
  await remove.click({ force: true });
  assert.deepEqual(await rungNames(ladderBox), ['Story']);
  assert.equal(await page.getByText('1 change').count(), 0, 'nothing to save');
  assert.equal(patches(written, hub.id).length, 0);
});

test('chromium: the workspace\'s lock holds the ladder, every control held and the reason said (UC-WRK-47 check 9)', async (t) => {
  const hub = { ...HUB, name: 'Mobile app' };
  const { page, ladderBox, written } = await place(t, { container: hub, ladder: HUB_LADDER, locks: { levels: { origin: 'WORKSPACE', locked_by: null } } });
  const reason = 'Locked by an administrator of this workspace';
  assert.equal(await ladderBox.getByText('locked', { exact: true }).count(), 1, 'the workspace\'s step says locked');
  const held = [
    ladderBox.getByRole('switch', { name: 'Under itself' }).first(),
    ladderBox.getByRole('switch', { name: 'Stands alone' }).first(),
    ladderBox.getByRole('radio', { name: 'In the columns' }).first(),
    ladderBox.getByRole('button', { name: 'Take Story out of this ladder' }),
    ladderBox.getByRole('button', { name: 'Add a level from the workspace' }),
    ladderBox.getByRole('button', { name: 'Project' }),
  ];
  for (const control of held) assert.equal(await control.getAttribute('aria-disabled'), 'true', `${await control.getAttribute('aria-label') ?? await control.textContent()} is held`);
  assert.equal(await ladderBox.getByText(reason, { exact: true }).filter({ visible: true }).count(), 1, 'the lock\'s reason is said as text');
  await held[0].click({ force: true });
  await held[3].click({ force: true });
  await held[5].click({ force: true });
  assert.deepEqual(await rungNames(ladderBox), ['Epic', 'Story', 'Sub-task'], 'the ladder did not change');
  assert.equal(await page.getByText('1 change').count(), 0, 'nothing to save');
  assert.equal(patches(written, hub.id).length, 0);
});
