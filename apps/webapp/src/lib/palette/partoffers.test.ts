// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The search answering a product's part with the offer to add it (concept §7.8, P-05): only to a
// person who may shape the hub, only for what the hub does not use and may use, only for the name
// typed, with what it also adds said before it acts (rule B-3).

import assert from 'node:assert/strict';
import { test } from 'node:test';

import type { Container, ModuleOption, ModuleState } from '@hubtask/sync-engine';

import { partOffers, type PartReach } from './partoffers.ts';

const NAMES: Record<string, string> = {
  'app.products.planning.name': 'Planning',
  'app.products.planning.estimates': 'Estimates',
  'app.products.planning.sprints': 'Sprints',
  'app.products.planning.releases': 'Releases',
  'app.products.posts.name': 'Posts',
  'app.products.workflows.name': 'Workflows',
  'app.products.service_desk.name': 'Service desk',
};
const t = (code: string, params?: Record<string, string>) => {
  if (code === 'app.palette.add_to') return `Add ${params?.['what']} to ${params?.['hub']}`;
  if (code === 'app.palette.product_with') return `${params?.['product']} with ${params?.['part']}`;
  if (code === 'app.products.add.also_adds') return `Also adds ${params?.['products']}`;
  return NAMES[code] ?? code;
};

const HUB = { id: 'h1', type: 'HUB', parent_id: null, name: 'Mobile app' } as unknown as Container;
const option = (key: string, extra: Partial<ModuleOption> = {}): ModuleOption => ({
  module: 'PLANNING', option: key, setting: `module.planning.${key}`, kind: 'CHOICE', collection: true, standard: false,
  needs: [], value: 'AVAILABLE', on: false, source: 'WORKSPACE', ...extra,
});
const PLANNING_OFF: ModuleState = {
  module: 'PLANNING', on: false, source: 'WORKSPACE',
  options: [option('estimates'), option('sprints', { needs: ['planning.estimates'] }), option('releases')],
};
const REACH: PartReach = {
  hub: HUB, mayShapeHub: true, states: [PLANNING_OFF, { module: 'POSTS', on: true, source: 'HUB' }],
  workspaceOn: ['PLANNING', 'POSTS'], mayOpenToOutsiders: false,
};

test('"sprints" answers Add Planning with Sprints, saying it also adds Estimates', () => {
  const offers = partOffers(REACH, 'sprints', t);
  assert.deepEqual(offers.map((each) => [each.label, each.context]), [['Add Planning with Sprints to Mobile app', 'Also adds Estimates']]);
  assert.deepEqual(offers[0]?.add, { hubId: 'h1', module: 'PLANNING', option: 'sprints', switchOn: true, needs: ['planning.estimates'] });
});

test('a product\'s name answers the product alone, never every part of it', () => {
  assert.deepEqual(partOffers(REACH, 'plan', t).map((each) => each.label), ['Add Planning to Mobile app']);
});

test('a person who may not shape the hub is offered nothing, nor before the hub is read', () => {
  assert.deepEqual(partOffers({ ...REACH, mayShapeHub: false }, 'sprints', t), []);
  assert.deepEqual(partOffers({ ...REACH, states: undefined }, 'sprints', t), []);
  assert.deepEqual(partOffers({ ...REACH, workspaceOn: undefined }, 'sprints', t), []);
  assert.deepEqual(partOffers({ ...REACH, hub: undefined }, 'sprints', t), []);
  assert.deepEqual(partOffers(REACH, '', t), [], 'nothing typed lists an offer');
});

test('nothing in use and nothing the levels above do not allow is offered', () => {
  assert.deepEqual(partOffers(REACH, 'posts', t), [], 'Posts is in use');
  assert.deepEqual(partOffers({ ...REACH, workspaceOn: ['POSTS'] }, 'sprints', t), [], 'Planning is off at the workspace');
  const barred: ModuleState = { ...PLANNING_OFF, on: true, options: [option('sprints', { value: 'OFF' })] };
  assert.deepEqual(partOffers({ ...REACH, states: [barred] }, 'sprints', t), [], 'Sprints is not allowed');
  const inUse: ModuleState = { ...PLANNING_OFF, on: true, options: [option('sprints', { on: true, value: 'ON' })] };
  assert.deepEqual(partOffers({ ...REACH, states: [inUse] }, 'sprints', t), [], 'Sprints is in use');
});

test('where the product is in use, the option alone is added and nothing switched on again', () => {
  const on: ModuleState = { ...PLANNING_OFF, on: true, options: [option('estimates', { on: true, value: 'ON' }), option('sprints', { needs: ['planning.estimates'] })] };
  const offers = partOffers({ ...REACH, states: [on] }, 'sprints', t);
  assert.deepEqual(offers.map((each) => [each.label, each.context]), [['Add Sprints to Mobile app', undefined]]);
  assert.equal(offers[0]?.add.switchOn, false);
});

test('a product that needs another says so (the desk adds Workflows)', () => {
  const states: ModuleState[] = [{ module: 'SERVICE_DESK', on: false, source: 'WORKSPACE' }, { module: 'WORKFLOWS', on: false, source: 'WORKSPACE' }];
  const offers = partOffers({ ...REACH, states, workspaceOn: ['SERVICE_DESK', 'WORKFLOWS'] }, 'service', t);
  assert.deepEqual(offers.map((each) => [each.label, each.context]), [['Add Service desk to Mobile app', 'Also adds Workflows']]);
});

test('an archived hub is offered nothing', () => {
  assert.deepEqual(partOffers({ ...REACH, hub: { ...HUB, archived_at: '2026-10-01T00:00:00Z' } as unknown as Container }, 'sprints', t), []);
});
