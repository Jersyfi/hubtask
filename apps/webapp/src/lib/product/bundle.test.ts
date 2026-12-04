// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { bundleFrom, bundleSheet, othersBySection } from './bundle.ts';

const change = (section: string, key: string, op: 'ADD' | 'CHANGE' | 'REMOVE', before: Record<string, unknown> | null, after: Record<string, unknown> | null) =>
  ({ path: `${section}.${key}`, section, key, op, fields: [], before, after });

/** A Scrum team's plan for a hub that uses Workflows' Types and forms already (#s10i). */
const plan = {
  changes: [
    change('modules', 'planning', 'CHANGE', { switch: 'OFF' }, { switch: 'ON', options: { estimates: 'ON', sprints: 'ON', releases: 'AVAILABLE' } }),
    change('modules', 'workflows', 'CHANGE', { switch: 'ON', options: { types_forms: 'ON' } }, { switch: 'ON', options: { types_forms: 'ON', own_levels: 'ON' } }),
    change('structure', 'ladder', 'ADD', null, { value: [{ key: 'epic' }, { key: 'story' }, { key: 'subtask' }] }),
    change('views', 'board_by_epic', 'ADD', null, { name: 'Board by epic' }),
    change('views', 'sprint_board', 'ADD', null, { name: 'Sprint board' }),
    change('types', 'story', 'ADD', null, { name: 'Story' }),
  ],
  document: { modules: { planning: { switch: 'ON' }, workflows: { switch: 'ON' }, time: { switch: 'ON' }, goals: { switch: 'OFF' } } },
  relevel: [{ from: 'task', to: 'story', entries: 12 }],
  upgrade: [{ path: 'types.bug', state: 'KEPT' as const, removed: false }, { path: 'views.mine', state: 'TAKE' as const, removed: false }],
};

test('a bundle lists what it adds: each product with the options it switches on, the ladder, the views and the rest (UC-WRK-50 check 12)', () => {
  const sheet = bundleSheet(plan);
  assert.deepEqual(sheet.products, [
    { module: 'PLANNING', options: ['estimates', 'sprints'] },
    { module: 'WORKFLOWS', options: ['own_levels'] },
  ]);
  assert.deepEqual(sheet.ladder, [{ key: 'epic' }, { key: 'story' }, { key: 'subtask' }]);
  assert.deepEqual(sheet.views, ['Board by epic', 'Sprint board']);
  assert.deepEqual(sheet.others.map((each) => each.path), ['types.story']);
});

test('a bundle names what is already here: the products it uses that the hub has, and none it switches off', () => {
  assert.deepEqual(bundleSheet(plan).already, ['TIME']);
});

test('a bundle says what becomes of existing entries and how many of this hub\'s own values it keeps', () => {
  const sheet = bundleSheet(plan);
  assert.deepEqual(sheet.relevel, [{ from: 'task', to: 'story', entries: 12 }]);
  assert.equal(sheet.kept, 1);
});

test('a bundle that adds nothing lists nothing', () => {
  const sheet = bundleSheet({ changes: [], document: {}, relevel: [], upgrade: [] });
  assert.deepEqual(sheet, { products: [], ladder: [], workflows: [], views: [], pages: [], others: [], already: [], relevel: [], kept: 0, overrides: [] });
});

test('the bundle a product came from is named by its template, or by its key where the list does not hold it', () => {
  const templates = [{ key: 'scrum', name: 'Scrum team', origin: 'WORKSPACE' as const }];
  const name = (template: { name: string }) => template.name;
  assert.equal(bundleFrom('scrum@3', templates, name), 'Scrum team');
  assert.equal(bundleFrom('gone@1', templates, name), 'gone');
  assert.equal(bundleFrom(null, templates, name), undefined);
  assert.equal(bundleFrom(undefined, templates, name), undefined);
});

test('a bundle reads as words: a product switched on with every option it brings, Types and forms for its workflows, the ladder by the template\'s names, its pages by title, no setting by its key (#s10i)', () => {
  const sheet = bundleSheet({
    changes: [
      change('modules', 'workflows', 'CHANGE', { switch: 'OFF' }, { switch: 'ON', options: { own_levels: 'ON' } }),
      change('modules', 'planning', 'CHANGE', { switch: 'OFF' }, { switch: 'ON', options: { estimates: 'ON', sprints: 'ON', releases: 'AVAILABLE' } }),
      change('structure', 'counts', 'ADD', null, { value: { figure: 'OPEN' } }),
      change('structure', 'ladder', 'ADD', null, { value: [{ key: 'epics', name: 'Epic' }, { key: 'task', name: 'Story' }, { key: 'work_package', name: 'Teilaufgabe' }] }),
      change('structure', 'views', 'ADD', null, { value: { default: 'KANBAN' } }),
      change('scheme', 'bug', 'ADD', null, { workflow: 'bug' }),
      change('scheme', 'story', 'ADD', null, { workflow: 'story' }),
      change('template_pages', 'how_we_work', 'ADD', null, { title: 'Wie dieses Team arbeitet', body: 'text' }),
    ],
    document: {}, relevel: [], upgrade: [],
  });
  assert.deepEqual(sheet.products, [
    { module: 'WORKFLOWS', options: ['types_forms', 'own_levels'] },
    { module: 'PLANNING', options: ['estimates', 'sprints'] },
  ]);
  assert.deepEqual(sheet.ladder, [{ key: 'epics', name: 'Epic' }, { key: 'task', name: 'Story' }, { key: 'work_package', name: 'Teilaufgabe' }]);
  assert.deepEqual(sheet.pages, ['Wie dieses Team arbeitet']);
  assert.deepEqual(sheet.others, [], 'a setting, a workflow assignment or a page was listed by its key');
});

test('a big bundle is summed up: its ladder\'s types colour its levels, its workflows by type, the rest by section', () => {
  const sheet = bundleSheet({
    changes: [
      change('structure', 'ladder', 'ADD', null, { value: [{ key: 'task', name: 'Ticket', entry_types: ['incident', 'change'] }, { key: 'work_package', name: 'Sub-task' }] }),
      change('scheme', 'incident', 'ADD', null, { workflow: 'incident' }),
      change('scheme', 'change', 'ADD', null, { workflow: 'change' }),
      change('rules', 'acknowledge', 'ADD', null, { name: 'Acknowledge' }),
      change('rules', 'close_resolved', 'ADD', null, { name: 'Close resolved incidents' }),
      change('roles', 'agent', 'ADD', null, {}),
    ],
    document: {}, relevel: [], upgrade: [],
  });
  assert.deepEqual(sheet.ladder, [{ key: 'task', name: 'Ticket', entryTypes: ['incident', 'change'] }, { key: 'work_package', name: 'Sub-task' }]);
  assert.deepEqual(sheet.workflows, ['incident', 'change']);
  assert.deepEqual(othersBySection(sheet.others), [
    { section: 'rules', names: ['Acknowledge', 'Close resolved incidents'] },
    { section: 'roles', names: ['agent'] },
  ]);
});

test('an option the hub had switched off on purpose and the bundle turns on is said, never "overwrites nothing" (UC-WRK-50 check 12)', () => {
  assert.deepEqual(bundleSheet(plan).overrides, [], 'an option the hub left to the workspace is no override');
  const own = { ...plan, changes: [change('modules', 'workflows', 'CHANGE', { switch: 'ON', options: { own_levels: 'OFF' } }, { switch: 'ON', options: { own_levels: 'ON' } })] };
  assert.deepEqual(bundleSheet(own).overrides, [{ module: 'WORKFLOWS', option: 'own_levels' }]);
});
