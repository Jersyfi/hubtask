// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Level } from '@hubtask/sync-engine';

import { canSwap, childChoices, levelLabel, namedParams, shapesAt } from './levelorder.ts';

const level = (key: string, shape: Level['shape'], extra: Partial<Level> = {}): Level => ({
  key, shape, system: false, name: key[0]?.toUpperCase() + key.slice(1), plural_name: null, translations: {}, icon: 'tag',
  children: [], standalone: false, nests: 0, board: false, hub_id: null, archived: false, version: 1, ...extra,
});
const sys = (key: string, shape: Level['shape']) => level(key, shape, { system: true, name: null, version: 0 });

// #s3's ladder: Initiative, Epic (Work), Task (Work, system), Work package (Part, system), Sub-task
// (Part), Activity (Step, system).
const ranked: Level[] = [
  level('initiative', 'TASK'), level('epic', 'TASK'), sys('task', 'TASK'),
  sys('work_package', 'WORK_PACKAGE'), level('subtask', 'WORK_PACKAGE'), sys('activity', 'ACTIVITY'),
];
const words = (code: string, params?: Record<string, string>) => `${code}${params ? JSON.stringify(params) : ''}`;

test('a level is named in the reader\'s language, else by its name, else by the system word', () => {
  assert.equal(levelLabel(level('epic', 'TASK', { translations: { de: { name: 'Vorhaben' } } }), 'de', words), 'Vorhaben');
  assert.equal(levelLabel(level('epic', 'TASK', { translations: { de: { name: 'Vorhaben' } } }), 'en', words), 'Epic');
  assert.equal(levelLabel(sys('work_package', 'WORK_PACKAGE'), 'en', words), 'app.item.type_name{"type":"WORK_PACKAGE"}');
});

test('a new level takes a shape between the shapes above and below it (UC-WRK-47 check 3)', () => {
  assert.deepEqual(shapesAt(ranked, 0), ['TASK']);
  assert.deepEqual(shapesAt(ranked, 3), ['TASK', 'WORK_PACKAGE']);
  assert.deepEqual(shapesAt(ranked, 5), ['WORK_PACKAGE', 'ACTIVITY']);
  assert.deepEqual(shapesAt(ranked, 6), ['ACTIVITY']);
  assert.deepEqual(shapesAt([], 0), ['TASK', 'WORK_PACKAGE', 'ACTIVITY']);
});

test('a level moves only past a level of its own shape (UC-WRK-47 check 15)', () => {
  assert.equal(canSwap(ranked, 'epic', -1), true);
  assert.equal(canSwap(ranked, 'task', 1), false, 'Task would stand under a Part level');
  assert.equal(canSwap(ranked, 'work_package', 1), true);
  assert.equal(canSwap(ranked, 'initiative', -1), false, 'nothing is above the first');
  assert.equal(canSwap(ranked, 'activity', 1), false, 'nothing is below the last');
});

test('a level may hold only levels below it that carry no more than it, and a step none', () => {
  assert.deepEqual(childChoices(ranked, 'epic').map((each) => each.key), ['task', 'work_package', 'subtask', 'activity']);
  assert.deepEqual(childChoices(ranked, 'subtask').map((each) => each.key), ['activity']);
  assert.deepEqual(childChoices(ranked, 'activity'), []);
});

test('a refusal names its levels by their names, never by their keys (UC-WRK-47 check 7)', () => {
  assert.deepEqual(namedParams({ level: 'work_package', child_level: 'epic', maximum: '8' }, ranked, 'en', words), {
    level: 'app.item.type_name{"type":"WORK_PACKAGE"}', child_level: 'Epic', maximum: '8',
  });
  assert.deepEqual(namedParams({ level: 'unknown' }, ranked, 'en', words), { level: 'unknown' });
});
