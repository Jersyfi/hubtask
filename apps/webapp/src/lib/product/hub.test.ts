// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { ConfigTemplate, ModuleOption } from '@hubtask/sync-engine';

import { changesOf, heldWords, isChangedHere, notAllowedHere, startedFrom, unmetNeeds } from './hub.ts';

const option = (key: string, value: ModuleOption['value'], extra: Partial<ModuleOption> = {}): ModuleOption => ({
  module: 'PLANNING', option: key, setting: `module.planning.${key}`, kind: 'CHOICE', collection: false,
  standard: false, needs: [], value, on: value === 'ON', source: 'WORKSPACE', ...extra,
});

test('an option held off above the hub is not allowed here, with the level that decided it (UC-WRK-50 check 9)', () => {
  assert.deepEqual(notAllowedHere(option('baselines', 'OFF')), { tag: 'app.products.hub_not_allowed', reason: 'app.products.hub_not_allowed_reason' });
  assert.equal(notAllowedHere(option('baselines', 'OFF', { locked_by: 'PLAN', source: 'PLAN' }))?.tag, 'app.products.locked_plan');
  assert.deepEqual(notAllowedHere(option('public_links', false, { kind: 'FLAG', source: 'DEFAULT' }))?.tag, 'app.products.hub_not_allowed');
  assert.equal(notAllowedHere(option('sprints', 'OFF', { source: 'HUB' })), undefined, 'the hub left it out itself');
  assert.equal(notAllowedHere(option('sprints', 'AVAILABLE')), undefined);
});

test('a value the hub stored is a change only where it differs from the standard set (scene #s10f)', () => {
  const at = (value: ModuleOption['value'], extra: Partial<ModuleOption> = {}) => option('estimates', value, extra);
  const workspace = [at('ON'), option('sprints', 'AVAILABLE'), option('releases', 'OFF')];
  const hub = [
    at('ON', { source: 'HUB' }),
    option('sprints', 'OFF', { source: 'HUB' }),
    option('releases', 'ON', { source: 'HUB', on: true }),
    option('baselines', 'AVAILABLE'),
  ];
  assert.equal(isChangedHere(hub[0]!, workspace), false, 'stored when the product was switched on, at the standard set');
  assert.equal(isChangedHere(hub[1]!, workspace), false);
  assert.equal(isChangedHere(hub[2]!, workspace), true);
  assert.equal(isChangedHere(hub[3]!, workspace), false, 'not stored by the hub');
  assert.equal(changesOf(hub, workspace), 1);
  assert.equal(changesOf(undefined), 0);
  assert.equal(isChangedHere(option('sprints', 'ON', { source: 'HUB', standard: false })), true, 'before the workspace is read, against Hubtask\'s own set');
  assert.equal(isChangedHere(option('sprints', 'ON', { source: 'HUB', standard: true })), false);
});

test('switching an option on names what it needs that is not in use: an option of the hub, or a product (check 6)', () => {
  const sprints = option('sprints', 'AVAILABLE', { needs: ['planning.estimates'] });
  assert.deepEqual(unmetNeeds(sprints, [option('estimates', 'AVAILABLE')], ['PLANNING']), ['planning.estimates']);
  assert.deepEqual(unmetNeeds(sprints, [option('estimates', 'ON')], ['PLANNING']), []);
  const help = option('help_articles', 'AVAILABLE', { module: 'KNOWLEDGE', needs: ['SERVICE_DESK'] });
  assert.deepEqual(unmetNeeds(help, [], ['KNOWLEDGE']), ['SERVICE_DESK']);
  assert.deepEqual(unmetNeeds(help, [], ['KNOWLEDGE', 'SERVICE_DESK']), []);
});

test('the hub started from the template it took, the one a product names first', () => {
  const template = (key: string, taken: number | null) => ({ key, taken_version: taken } as unknown as ConfigTemplate);
  const templates = [template('scrum', null), template('kanban', 2), template('club', 1)];
  assert.equal(startedFrom(templates, [{ bundle: 'club@1' }])?.key, 'club');
  assert.equal(startedFrom(templates, [{ bundle: null }, {}])?.key, 'kanban');
  assert.equal(startedFrom([template('scrum', null)], []), undefined);
});

test('what an option holds is said kind by kind, and nothing where it holds nothing (check 8)', () => {
  const t = (code: string, params: { count: number }) => `${code}:${params.count}`;
  assert.equal(heldWords([{ kind: 'sprints', count: 3 }, { kind: 'entries', count: 0 }, { kind: 'releases', count: 1 }], t), 'app.products.held.sprints:3, app.products.held.releases:1');
  assert.equal(heldWords([{ kind: 'sprints', count: 0 }], t), undefined);
  assert.equal(heldWords(undefined, t), undefined);
});

test('a flag each hub decides alone is never barred for the workspace\'s reason (UC-WRK-50 check 17)', () => {
  assert.equal(notAllowedHere({ value: false, source: 'DEFAULT', hub_alone: true }), undefined);
  assert.deepEqual(notAllowedHere({ value: false, source: 'DEFAULT', hub_alone: false }), { tag: 'app.products.hub_not_allowed', reason: 'app.products.hub_not_allowed_reason' });
});
