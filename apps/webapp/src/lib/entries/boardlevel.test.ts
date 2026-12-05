// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { UNMAPPED, columnPlan, columnRefusals, columnReorders, laneMayHoldMore, mappedColumns, stagesProblem, statusPlaces, unmappedStatuses } from './boardlevel.ts';

const step = (to: string, allowed = true) => ({ key: `to_${to}`, name: null, to, requires: [], asks: [], allowed, missing: [], checks: [] }) as never;

test('L1: only "no column" refuses, with the server code', () => {
  const refused = columnRefusals('COLUMNS', [{ id: 'a' }, { id: 'b' }], [], undefined, 'a');
  assert.deepEqual([...refused], [['none', 'board.column_required']]);
});

test('L0 and an unknown level dim nothing', () => {
  assert.equal(columnRefusals('NONE', [{ id: 'a' }], [], undefined, 'a').size, 0);
  assert.equal(columnRefusals(undefined, [{ id: 'a' }], [], undefined, 'a').size, 0);
});

test('L2: a column without status, a blocked step and no step each say their reason', () => {
  const columns = [
    { id: 'todo', statuses: ['open'] },
    { id: 'doing', statuses: ['doing', 'review'] },
    { id: 'empty', statuses: [] },
    { id: 'done', statuses: ['done'] },
    { id: 'approved', statuses: ['approved'] },
  ];
  const steps = { status: 'open', steps: [step('doing'), step('approved', false)], blocked: [] };
  const refused = columnRefusals('WORKFLOW', columns, ['parked'], steps, 'todo');
  assert.equal(refused.get('doing'), undefined, 'a step reaches one of its statuses');
  assert.equal(refused.get('empty'), 'board.column_without_status');
  assert.equal(refused.get('done'), 'board.no_step');
  assert.equal(refused.get('approved'), 'board.step_blocked');
  assert.equal(refused.get('none'), 'board.no_step', 'Ohne Spalte is judged by its unmapped statuses');
});

test('L2 before the steps arrive: only the structural refusals', () => {
  const refused = columnRefusals('WORKFLOW', [{ id: 'a', statuses: ['x'] }, { id: 'b', statuses: [] }], [], undefined, 'a');
  assert.deepEqual([...refused], [['b', 'board.column_without_status'], ['none', 'board.no_step']]);
});

test('unmapped statuses are the workflow statuses no column shows', () => {
  assert.deepEqual(unmappedStatuses([{ id: 'a', statuses: ['x', 'y'] }, { id: 'b' }], ['x', 'y', 'z']), ['z']);
});

test('a scheme preview\'s mapping: the proposal read, a status moved, sent per column', () => {
  const board = {
    columns: [
      { bucket_id: 'a', name: 'Offen', is_done_bucket: false, statuses: ['open'], completes: false },
      { bucket_id: 'b', name: 'Arbeit', is_done_bucket: false, statuses: ['doing'], completes: false },
    ],
    unmapped: [{ status: 'review', suggested_bucket_id: 'b' }],
  };
  const places = statusPlaces(board);
  assert.deepEqual(places, { open: 'a', doing: 'b', review: UNMAPPED });
  assert.deepEqual(mappedColumns(board, { ...places, review: 'b' }), [
    { bucket_id: 'a', statuses: ['open'] },
    { bucket_id: 'b', statuses: ['doing', 'review'] },
  ]);
});

const made = [
  { id: 'open', name: 'Open', is_done_bucket: false, version: 1 },
  { id: 'done', name: 'Done', is_done_bucket: true, version: 1 },
];

test('the stages take the two columns the server made: the done stage its done, the first other its open (#s10d)', () => {
  const plan = columnPlan([{ name: 'To do', isDone: false }, { name: 'Waiting for someone', isDone: false }, { name: 'Done', isDone: true }], made);
  assert.deepEqual(plan.renames, [{ id: 'open', name: 'To do', version: 1 }], 'a name the server already wrote is not renamed');
  assert.deepEqual(plan.creates, [{ index: 1, name: 'Waiting for someone' }]);
  assert.deepEqual(plan.taken, ['open', undefined, 'done']);
});

test('the stage chosen as done takes the done column wherever it stands', () => {
  const plan = columnPlan([{ name: 'Idea', isDone: false }, { name: 'Shipped', isDone: true }, { name: 'Later', isDone: false }], made);
  assert.deepEqual(plan.renames, [{ id: 'open', name: 'Idea', version: 1 }, { id: 'done', name: 'Shipped', version: 1 }]);
  assert.deepEqual(plan.creates, [{ index: 2, name: 'Later' }]);
  assert.deepEqual(plan.taken, ['open', 'done', undefined]);
});

test('the columns move only where they do not stand in the stages\' order', () => {
  assert.deepEqual(columnReorders(['open', 'done', 'wait'], ['open', 'wait', 'done']), [{ id: 'done', before: null }], 'one move puts the made column in place');
  assert.deepEqual(columnReorders(['a', 'b', 'c'], ['a', 'b', 'c']), []);
  assert.deepEqual(columnReorders(['done', 'open'], ['open', 'done']), [{ id: 'done', before: null }]);
});

test('every stage needs a name', () => {
  assert.equal(stagesProblem([{ name: 'To do', isDone: false }, { name: 'Done', isDone: true }]), undefined);
  assert.equal(stagesProblem([{ name: ' ', isDone: false }, { name: 'Done', isDone: true }]), 'app.view.columns_name_needed');
});

test('a lane may hold entries not read yet unless its group names every row and each is read', () => {
  const rows = [{ id: 'a' }, { id: 'b' }];
  // A lane by a field has no group of its own: what is not read may be in it.
  assert.equal(laneMayHoldMore(undefined, new Set(['a', 'b'])), true);
  // The group's whole page, every row read: nothing more.
  assert.equal(laneMayHoldMore({ data: rows, page: { has_more: false } }, new Set(['a', 'b'])), false);
  assert.equal(laneMayHoldMore({ count: 2, data: rows }, new Set(['a', 'b'])), false, 'a count the page holds whole');
  // A row of the group not read yet: more.
  assert.equal(laneMayHoldMore({ data: rows, page: { has_more: false } }, new Set(['a'])), true);
  // A card added here is read but no row of the group: it does not stand for the row not read.
  assert.equal(laneMayHoldMore({ count: 2, data: rows }, new Set(['a', 'new'])), true, 'a card added locally hid the plus');
});
