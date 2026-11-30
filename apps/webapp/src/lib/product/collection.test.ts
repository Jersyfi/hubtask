// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { ModuleOption } from '@hubtask/sync-engine';

import { collectionRows, collectionWrite, unmetHere } from './collection.ts';

const option = (module: ModuleOption['module'], key: string, on: boolean, source: ModuleOption['source'], extra: Partial<ModuleOption> = {}): ModuleOption => ({
  module, option: key, setting: `module.${module.toLowerCase()}.${key}`, kind: 'CHOICE', collection: true, standard: false, needs: [],
  value: on ? 'ON' : 'OFF', on, source, ...extra,
});

test('a collection lists the options marked collection its hub uses, and one it left out (UC-WRK-50 check 7)', () => {
  const rows = collectionRows([
    option('PLANNING', 'estimates', true, 'HUB'),
    option('PLANNING', 'sprints', false, 'COLLECTION', { needs: ['planning.estimates'] }),
    option('PLANNING', 'releases', true, 'HUB', { collection: false }),
    option('WORKFLOWS', 'approvals', false, 'HUB'),
    option('WORKFLOWS', 'types_forms', true, 'WORKSPACE'),
  ]);
  assert.deepEqual(rows.map((row) => [row.option.option, row.isLeftOut]), [['estimates', false], ['sprints', true], ['types_forms', false]]);
});

test('leaving an option out stores OFF at the collection; taking it back hands it to the hub', () => {
  assert.deepEqual(collectionWrite(false, 'C1'), { value: 'OFF', collection_id: 'C1' });
  assert.deepEqual(collectionWrite(true, 'C1'), { value: 'INHERIT', collection_id: 'C1' });
});

test('an option needs what this collection leaves out, said before the switch acts (UC-WRK-50 check 6)', () => {
  const options = [option('PLANNING', 'estimates', false, 'COLLECTION'), option('PLANNING', 'sprints', false, 'COLLECTION', { needs: ['planning.estimates'] })];
  assert.deepEqual(unmetHere(options[1]!, options), ['planning.estimates']);
  assert.deepEqual(unmetHere(options[1]!, [{ ...options[0]!, on: true }, options[1]!]), []);
});
