// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import test from 'node:test';
import assert from 'node:assert/strict';

import { figureOf, groupFigures, headFigures, rolledColumn } from './rollup.ts';

const asked = [
  { function: 'MIN', field: 'due_at' },
  { function: 'MAX', field: 'due_at' },
  { function: 'SUM', field: 'custom_fields.points' },
] as const;

test('a rolled-up column is named by its figure and read from the answer by its name (UC-WRK-49 check 7)', () => {
  assert.deepEqual(rolledColumn('sum.points'), { code: 'app.view.rollup_sum', key: 'points' });
  assert.deepEqual(rolledColumn('earliest'), { code: 'app.view.rollup_earliest' });
  assert.deepEqual(rolledColumn('latest'), { code: 'app.view.rollup_latest' });
  assert.equal(rolledColumn('cf.points'), undefined);
  const rollup = { 'SUM:custom_fields.points': '13', 'MIN:due_at': '2027-01-12T12:00:00Z', 'MAX:due_at': null };
  assert.equal(figureOf(rollup, 'sum.points'), '13');
  assert.equal(figureOf(rollup, 'earliest'), '2027-01-12T12:00:00Z');
  assert.equal(figureOf(rollup, 'latest'), null);
  assert.equal(figureOf(undefined, 'latest'), null);
});

test('a head says the sums asked and the span of the dates below it, nothing where none below holds a value', () => {
  assert.deepEqual(headFigures({ 'SUM:custom_fields.points': '13', 'MIN:due_at': 'a', 'MAX:due_at': 'b' }, asked), { sums: [{ key: 'points', value: '13' }], earliest: 'a', latest: 'b' });
  assert.deepEqual(headFigures({ 'SUM:custom_fields.points': null, 'MIN:due_at': null, 'MAX:due_at': null }, asked), { sums: [], earliest: null, latest: null });
  assert.equal(headFigures(undefined, asked), undefined);
});

test('a group without a head adds up what it holds: each row\'s own value and what lies below it', () => {
  const rows = [
    { custom_fields: { points: 2 }, due_at: '2027-03-01T12:00:00Z', rollup: { 'SUM:custom_fields.points': '3', 'MIN:due_at': '2027-02-01T12:00:00Z', 'MAX:due_at': null } },
    { custom_fields: {}, due_at: null, rollup: { 'SUM:custom_fields.points': null, 'MIN:due_at': null, 'MAX:due_at': null } },
  ];
  assert.deepEqual(groupFigures(rows, asked), { 'SUM:custom_fields.points': '5', 'MIN:due_at': '2027-02-01T12:00:00Z', 'MAX:due_at': '2027-03-01T12:00:00Z' });
  assert.deepEqual(groupFigures([{ custom_fields: {} }], asked), { 'SUM:custom_fields.points': null, 'MIN:due_at': null, 'MAX:due_at': null });
});
