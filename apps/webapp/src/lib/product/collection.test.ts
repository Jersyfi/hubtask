// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { ModuleOption, Workflow, WorkflowList, WorkflowPreview } from '@hubtask/sync-engine';

import { collectionRows, collectionWrite, unmetHere, wayBack, workflowChoices } from './collection.ts';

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

const flow = (key: string, hub_id?: string): Workflow => ({ key, name: key, hub_id, version: 1 } as unknown as Workflow);

test('the row Workflow names what runs here and offers the workflows this hub may run, the hub\'s own row as the way out', () => {
  const list = {
    data: [flow('default'), flow('support', 'H1'), flow('other_hub', 'H2')],
    scheme: [{ container_id: 'C1', entry_type: null, workflow: 'support' }, { container_id: 'C2', entry_type: null, workflow: 'support' }],
  } as unknown as WorkflowList;
  const here = workflowChoices(list, 'C1', 'H1');
  assert.equal(here.own, 'support');
  assert.equal(here.hub, undefined);
  assert.deepEqual(here.usable.map((each) => each.key), ['default', 'support']);
  const underHub = workflowChoices({ ...list, scheme: [{ container_id: 'H1', entry_type: null, workflow: 'default' }] } as unknown as WorkflowList, 'C1', 'H1');
  assert.equal(underHub.own, undefined);
  assert.equal(underHub.hub?.key, 'default');
});

test('stopping the workflow shows the way back to columns first: the board\'s columns, the done one, what changes column (UC-WRK-50 check 16)', () => {
  const preview = {
    moves: [], entries: 3, removed: [], columns_before: [], columns_after: [],
    boards: [{
      collection_id: 'C1', level_before: 'WORKFLOW', level_after: 'COLUMNS', done_bucket_id: 'B3', moved: 1, column_only: 0, unmapped: [],
      columns: [
        { bucket_id: 'B1', name: 'To do', is_done_bucket: false, statuses: [], completes: false },
        { bucket_id: 'B2', name: 'Waiting for the customer', is_done_bucket: false, statuses: [], completes: false },
        { bucket_id: 'B3', name: 'Done', is_done_bucket: true, statuses: [], completes: true },
      ],
    }],
  } as unknown as WorkflowPreview;
  assert.deepEqual(wayBack(preview, 'C1', true), { columns: ['To do', 'Waiting for the customer', 'Done'], done: 'Done', moved: 1 });
  assert.deepEqual(wayBack({ ...preview, boards: [] }, 'C1', true), { columns: [], moved: 0 });
  assert.equal(wayBack({ ...preview, boards: [] }, 'C1', false), undefined);
  const stays = { ...preview, boards: [{ ...preview.boards![0]!, level_after: 'WORKFLOW' }] } as unknown as WorkflowPreview;
  assert.equal(wayBack(stays, 'C1', true), undefined);
});
