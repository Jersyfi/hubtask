// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

import { ALSO_HELD, FIELD_GATES, OPTION_GATES, isUnlocked, isViewUnlocked, viewNeeds } from './optionGates.ts';
import { homeTabs } from './home.ts';
import { PRODUCTS, administration, primary } from '../navigation.ts';
import { collectionViews, toolViews } from '../workspace/placeViews.ts';

const ALL_MODULES = ['WORKFLOWS', 'PLANNING', 'KNOWLEDGE', 'POSTS', 'WHITEBOARD', 'SERVICE_DESK', 'ASSETS', 'TIME', 'GOALS', 'INSIGHT', 'AGENTS'];
const ALL_OPTIONS = [...new Set(Object.values(OPTION_GATES))];

/**
 * The words that name an option-bound capability in a surface's id: a surface whose id carries
 * one is a surface of that capability, and the table must gate it.
 */
const WORDS: Readonly<Record<string, string>> = {
  release: 'planning.releases',
  sprint: 'planning.sprints',
  backlog: 'planning.sprints',
  workload: 'time.capacity',
  capacity: 'time.capacity',
  budget: 'time.rates_budgets',
  approvals: 'workflows.approvals | time.timesheets',
  portfolio: 'goals.portfolios',
  roadmap: 'goals.portfolios',
  levels: 'workflows.own_levels',
};

/** Every surface the web app draws an option-bound view on, by its gate id, with every option on or none. */
function surfaces(optionsOn: readonly string[] | undefined): readonly string[] {
  const out: string[] = [];
  for (const tool of ['plan', 'time', 'goals', 'inventory', 'insight']) {
    out.push(...toolViews('h', tool, { mayCost: true, runsSprints: true, optionsOn }).map((view) => `tool:${tool}/${view.id}`));
  }
  out.push(...collectionViews({ id: 'c', modulesOn: ALL_MODULES, runsSprints: true, optionsOn }).map((view) => `collection:${view.id}`));
  for (const row of PRODUCTS) out.push(...homeTabs(row.module, optionsOn).map((tab) => `home:${row.module}/${tab.id}`));
  // Without the modules that send a place something too, so only its option draws it.
  const alsoHeld = new Set(Object.values(ALSO_HELD).flat());
  out.push(...primary({ hasJumble: true, hasCapture: true, modulesOn: ALL_MODULES.filter((module) => !alsoHeld.has(module)), optionsOn }).map((destination) => `nav:${destination.id}`));
  out.push(...administration({ hasPrivateHubs: true, modulesOn: ALL_MODULES, optionsOn }).flatMap((group) => group.rows.map((row) => `admin:${row.id}`)));
  return out;
}

test('a surface naming an option-bound capability is gated by the option table (UC-WRK-50)', () => {
  const ungated = surfaces(ALL_OPTIONS).filter((surface) => {
    const id = surface.slice(surface.indexOf(':') + 1).toLowerCase();
    return Object.keys(WORDS).some((word) => id.includes(word)) && OPTION_GATES[surface] === undefined;
  });
  assert.deepEqual(ungated, [], 'add each to OPTION_GATES with the option it needs');
});

test('with no option in use nothing an option brings is drawn, with every option in use all of it is', () => {
  const none = surfaces([]);
  assert.deepEqual(none.filter((surface) => OPTION_GATES[surface] !== undefined), []);
  assert.deepEqual(surfaces(undefined), none, 'before the options are read nothing is shown as available');
  const all = surfaces(ALL_OPTIONS);
  assert.deepEqual(Object.keys(OPTION_GATES).filter((surface) => !all.includes(surface)), [], 'a gate names a surface no screen draws');
});

test('a hub without Releases has no Releases tab in its Plan', () => {
  const ids = (optionsOn: readonly string[]) => toolViews('h', 'plan', { optionsOn }).map((view) => view.id);
  assert.deepEqual(ids([]), ['schedule', 'table', 'dependencies']);
  assert.deepEqual(ids(['planning.releases']), ['schedule', 'table', 'dependencies', 'releases']);
  assert.equal(isUnlocked('tool:plan/schedule', []), true, 'a surface the table does not name needs nothing');
});

test('a saved view filtering, grouping or sorting by an option\'s field needs that option; a field it only shows does not', () => {
  const sprintBoard = { query: { filter: { op: 'AND', nodes: [{ field: 'level', op: 'EQ', value: 'task' }, { op: 'NOT', nodes: [{ field: 'sprint_id', op: 'IS_NULL' }] }] } } };
  assert.deepEqual(viewNeeds(sprintBoard), ['planning.sprints']);
  assert.deepEqual(viewNeeds({ query: { sort: [{ field: 'estimate' }] }, grouping: { field: 'release_id' } }), ['planning.estimates', 'planning.releases']);
  assert.deepEqual(viewNeeds({ query: { filter: { field: 'level', op: 'EQ', value: 'task' } }, grouping: { field: 'ancestor.epics' } }), []);
  assert.equal(isViewUnlocked(sprintBoard, []), false);
  assert.equal(isViewUnlocked(sprintBoard, ['planning.sprints']), true);
  const bar = (optionsOn: readonly string[]) => collectionViews({ id: 'c', modulesOn: ALL_MODULES, optionsOn, saved: [{ id: 's', name: 'Sprint board', ...sprintBoard }] }).map((view) => view.id);
  assert.ok(!bar([]).includes('view:s'));
  assert.ok(bar(['planning.sprints']).includes('view:s'));
});

test('every shipped template\'s view naming an option\'s field is gated by it', () => {
  const dir = join(import.meta.dirname, '..', '..', '..', '..', '..', 'core', 'application', 'service', 'config', 'shipped');
  const optionField = new RegExp(`"field":\\s*"(${Object.keys(FIELD_GATES).join('|')})"`);
  for (const file of readdirSync(dir).filter((name) => name.endsWith('.json'))) {
    const template = JSON.parse(readFileSync(join(dir, file), 'utf8')) as { document?: { views?: Record<string, unknown> }; hub?: { views?: Record<string, unknown> } };
    for (const [key, view] of Object.entries({ ...template.document?.views, ...template.hub?.views })) {
      const raw = JSON.stringify({ query: (view as { query?: unknown }).query, grouping: (view as { grouping?: unknown }).grouping });
      if (!optionField.test(raw)) continue;
      assert.notDeepEqual(viewNeeds(view as never), [], `${file} ${key} names an option's field and needs no option`);
    }
  }
});

// The place is also the one inbox for what agents hold and what pages wait on (ApprovalsView).
test('Waiting for your yes stays where agents or page reviews send it something, with no hub using approvals', () => {
  const drawn = (modulesOn: readonly string[], optionsOn: readonly string[] | undefined) => primary({ hasJumble: true, modulesOn, optionsOn }).some((destination) => destination.id === 'approvals');
  assert.equal(drawn(['WORKFLOWS'], []), false, 'approvals alone bring it');
  assert.equal(drawn(['WORKFLOWS'], ['workflows.approvals']), true);
  assert.equal(drawn(['WORKFLOWS', 'AGENTS'], []), true, 'an agent\'s held acts wait there');
  assert.equal(drawn(['WORKFLOWS', 'KNOWLEDGE'], undefined), true, 'page reviews wait there');
});
