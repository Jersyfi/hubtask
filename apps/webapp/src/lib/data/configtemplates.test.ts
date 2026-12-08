// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The *Templates* gallery: four origins in order, what each template offers, and an upgrade that
// never overwrites what the workspace changed itself without the person choosing it.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { SECTIONS, addsOnly, answersOf, asksMoreAcknowledgement, asksWorkspaceFirst, startsWithWorkspace, byOrigin, changeWords, galleryScope, modulesToSwitchOn, offerOf, openRequired, offersSamples, refusalWords, takenFirst, waitsForUpdate } from './configtemplates.ts';

test('the gallery draws the four origins in order and leaves an empty one out', () => {
  const groups = byOrigin([
    { key: 'agency', origin: 'WORKSPACE' as const },
    { key: 'list', origin: 'HUBTASK' as const },
    { key: 'mine', origin: 'OWN' as const },
  ]);
  assert.deepEqual(groups.map((group) => group.origin), ['HUBTASK', 'WORKSPACE', 'OWN']);
});

test('a template not taken is offered, a taken one only when a newer version exists', () => {
  assert.equal(offerOf({ origin: 'HUBTASK', taken_version: null, update_available: false }), 'TAKE');
  assert.equal(offerOf({ origin: 'WORKSPACE', taken_version: 2, update_available: true }), 'UPDATE');
  assert.equal(offerOf({ origin: 'WORKSPACE', taken_version: 3, update_available: false }), 'IN_USE');
});

test('a hub taking a template for the first time adds only what it lacks; an upgrade, a collection and the workspace plan whole (UC-WRK-50 check 12)', () => {
  const fresh = { origin: 'WORKSPACE' as const, taken_version: null, update_available: false };
  assert.equal(addsOnly(fresh, 'hub'), true);
  assert.equal(addsOnly({ ...fresh, taken_version: 1, update_available: true }, 'hub'), false);
  assert.equal(addsOnly(fresh, 'hub', 'collection'), false);
  assert.equal(addsOnly(fresh, undefined), false);
});

test('an upgrade takes what only the template changed and leaves every conflict and what it kept', () => {
  assert.deepEqual(
    takenFirst([
      { path: 'types.incident', state: 'TAKE' },
      { path: 'roles.lead', state: 'CONFLICT' },
      { path: 'types.bug', state: 'KEPT' },
      { path: 'structure.views', state: 'TAKE' },
    ]),
    ['types.incident', 'structure.views'],
  );
});

test('a plan is asked with each answer, a default where none was given, and nothing for an open question', () => {
  const questions = [{ key: 'first_group' }, { key: 'greeting', default: 'Hello' }, { key: 'tone', default: null }];
  assert.deepEqual(answersOf(questions, { first_group: 'g-1', tone: '  ' }), { first_group: 'g-1', greeting: 'Hello' });
  assert.deepEqual(answersOf(undefined, { first_group: 'g-1' }), {});
});

test('sample entries are offered to a hub taking a template that brings some, never on an upgrade', () => {
  const desk = { origin: 'HUBTASK' as const, taken_version: null, update_available: false, hub_document: { samples: { vpn: { title: 'VPN' } } } };
  assert.equal(offersSamples(desk, 'hub'), true);
  assert.equal(offersSamples(desk, undefined), false, 'the workspace takes no samples');
  assert.equal(offersSamples({ ...desk, taken_version: 7, update_available: true }, 'hub'), false, 'an upgrade offers none');
  assert.equal(offersSamples({ ...desk, hub_document: { samples: {} } }, 'hub'), false);
  assert.equal(offersSamples({ ...desk, hub_document: null }, 'hub'), false);
});

test("a collection's settings draw the collection's gallery, not its hub's", () => {
  assert.equal(galleryScope(undefined, 'collection'), 'collection');
  assert.equal(galleryScope('hub', 'collection'), 'collection');
  assert.equal(galleryScope('hub', undefined), 'hub');
  assert.equal(galleryScope(undefined, undefined), 'workspace');
});

test('a template refused only for modules that are off names them, and nothing else is one switch away', () => {
  const off = (module: string, path: string) => ({ path, code: 'module.off', params: { module } });
  assert.deepEqual(modulesToSwitchOn([off('WORKFLOWS', '/types'), off('WORKFLOWS', '/workflows'), off('SERVICE_DESK', '/sla_policies')]), ['WORKFLOWS', 'SERVICE_DESK']);
  assert.deepEqual(modulesToSwitchOn([off('WORKFLOWS', '/workflows'), { path: '/roles', code: 'config.section_withheld' }]), [], 'another refusal stays');
  assert.deepEqual(modulesToSwitchOn([]), []);
});

test('a plan is said in words: no message code and no key path is shown', () => {
  assert.deepEqual(changeWords({ section: 'structure', key: 'automation', op: 'ADD' }),
    { code: 'app.templates.change_add', section: 'app.templates.section_structure', key: 'automation' });
  assert.equal(changeWords({ section: 'something_new', key: 'k', op: 'REMOVE' }).section, 'app.templates.section_other');
  // §5.4: a block with a name is named by it, a module by its product's word - never a key.
  assert.equal(changeWords({ section: 'roles', key: 'cab_member', op: 'ADD', after: { name: 'CAB member' } }).key, 'CAB member');
  assert.equal(changeWords({ section: 'fields', key: 'responding_group', op: 'REMOVE', before: { name: 'Responding group' }, after: null }).key, 'Responding group');
  assert.deepEqual(changeWords({ section: 'modules', key: 'knowledge', op: 'CHANGE', after: { switch: 'ON' } }),
    { code: 'app.templates.change_module_on', section: 'app.templates.section_modules', key: 'knowledge', module: 'app.products.knowledge.name' });
  assert.equal(changeWords({ section: 'modules', key: 'goals', op: 'ADD', after: { switch: 'OFF' } }).code, 'app.templates.change_module_off');
  assert.equal(changeWords({ section: 'modules', key: 'goals', op: 'REMOVE', before: { switch: 'ON' }, after: null }).code, 'app.templates.change_remove',
    'a module left to the level above is no switch either way');
  assert.deepEqual(refusalWords({ path: '/workflows', code: 'module.off', params: { module: 'WORKFLOWS' } }),
    { section: 'app.templates.section_workflows', code: 'app.templates.needs_module', module: 'app.products.workflows.name' });
  assert.deepEqual(refusalWords({ path: '/settings/ai.source', code: 'config.section_withheld' }),
    { section: 'app.templates.section_settings', code: 'config.section_withheld' });
});

test('every section a template may bring has its word in the catalogue', async () => {
  const { readFileSync } = await import('node:fs');
  const catalogue = JSON.parse(readFileSync(new URL('../../../../../locales/en.json', import.meta.url), 'utf8'));
  for (const section of [...SECTIONS, 'other']) assert.ok(catalogue[`app.templates.section_${section}`], `no word for ${section}`);
});

test('a plan is said in words, refusals first, without its path or its JSON', async () => {
  const { planLines } = await import('./configtemplates.ts');
  const said = (code: string, params: Readonly<Record<string, string | number>> = {}) =>
    `${code}(${Object.entries(params).map(([name, value]) => `${name}=${value}`).join(',')})`;
  const lines = planLines(
    {
      refusals: [{ path: '/roles/auditor', code: 'config.role_in_use', params: { holders: '2' } }],
      changes: [
        { section: 'types', key: 'incident', op: 'ADD', after: { name: 'Incident' } },
        { section: 'modules', key: 'PAGES', op: 'CHANGE', after: { switch: 'ON' } },
        { section: 'roles', key: 'auditor', op: 'REMOVE', before: { name: 'Auditor' } },
      ],
    },
    said,
  );
  assert.deepEqual(lines.map((line) => line.tone), ['refuse', 'add', 'change', 'remove']);
  assert.match(lines[1]!.text, /Incident/);
  assert.match(lines[2]!.text, /app\.products\.pages\.name/);
  for (const line of lines) assert.doesNotMatch(line.text, /\/roles\/|[{}"]/);
});

// user-experience.md §5.2: a place's template the workspace has not taken is planned for the
// workspace first - known from the list before choosing, and from the refusal's field as the
// server answers it (`config.refused` naming `config.template_workspace_first`).
test('a place takes the workspace part first where the workspace has not taken it', () => {
  const refused = { detailCode: 'config.refused', fieldErrors: [{ path: '/key', code: 'config.template_workspace_first' }] };
  assert.equal(asksWorkspaceFirst(refused), true);
  assert.equal(asksWorkspaceFirst({ detailCode: 'config.template_workspace_first', fieldErrors: [] }), true);
  assert.equal(asksWorkspaceFirst({ detailCode: 'config.refused', fieldErrors: [{ path: '/types', code: 'module.off' }] }), false);
  assert.equal(startsWithWorkspace({ workspace_first: true }, 'hub', true), true);
  assert.equal(startsWithWorkspace({ workspace_first: true }, undefined, true), false);
  assert.equal(startsWithWorkspace({ workspace_first: true }, 'hub', false), false);
  assert.equal(startsWithWorkspace({ workspace_first: false }, 'hub', true), false);
});

// Data §7, scene #s13: before the release gate opens the gallery offers a reworked template's
// previous version and says that the new one arrives with the next update.
test('a template whose new version waits for the next update says so', () => {
  assert.equal(waitsForUpdate({ update_waiting: true }), true);
  assert.equal(waitsForUpdate({ update_waiting: false }), false);
  assert.equal(waitsForUpdate({}), false);
});

test('a plan asked again asks the acknowledgement anew only for a flag the plan before did not raise', () => {
  const none = { hides_data: false, changes_permissions: false };
  const permissions = { hides_data: false, changes_permissions: true };
  const both = { hides_data: true, changes_permissions: true };
  assert.equal(asksMoreAcknowledgement(none, permissions), true);
  assert.equal(asksMoreAcknowledgement(undefined, permissions), true, 'no plan before acknowledged nothing');
  assert.equal(asksMoreAcknowledgement(permissions, permissions), false);
  assert.equal(asksMoreAcknowledgement(permissions, both), true, 'hiding data is a new flag');
  assert.equal(asksMoreAcknowledgement(both, permissions), false, 'a flag gone asks nothing');
  assert.equal(asksMoreAcknowledgement(undefined, none), false);
});

test('the questions a plan was refused for as required and open are named by key', () => {
  assert.deepEqual(openRequired({ fieldErrors: [
    { path: '/answers/first_group', code: 'config.answer_required' },
    { path: '/answers/team', code: 'config.answer_unknown' },
    { path: '/types', code: 'config.answer_required' },
  ] }), ['first_group']);
  assert.deepEqual(openRequired({}), []);
});
