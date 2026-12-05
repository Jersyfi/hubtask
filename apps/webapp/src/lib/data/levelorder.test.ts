// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Level } from '@hubtask/sync-engine';

import { SHIPPED_LEVELS, canSwap, childChoices, levelColour, levelLabel, namedParams, shapesAt, typeLevel, typeLevels } from './levelorder.ts';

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

const PALETTE = ['slate', 'blue', 'teal', 'green', 'lime', 'amber', 'orange', 'red', 'magenta', 'violet'];

test('a level wears the colour of the first type on it, else one its key always picks', () => {
  assert.equal(levelColour(sys('work_package', 'WORK_PACKAGE'), [], PALETTE), 'teal', 'Hubtask\'s own levels keep the scene\'s colours');
  assert.equal(levelColour(sys('activity', 'ACTIVITY'), [], PALETTE), 'slate');
  assert.equal(levelColour(sys('task', 'TASK'), [{ color_token: 'slate', position: 0 }], PALETTE), 'blue', 'Hubtask\'s own level keeps its colour whatever types it holds (#s3)');
  assert.equal(levelColour(level('story', 'TASK'), [{ color_token: 'red', position: 3 }, { color_token: 'green', position: 2 }], PALETTE), 'green');
  assert.equal(levelColour(level('story', 'TASK'), [{ color_token: '', position: 0 }, { color_token: 'label.amber', position: 1 }], PALETTE), 'amber');
  const picked = levelColour(level('feature', 'TASK'), [], PALETTE);
  assert.ok(PALETTE.includes(picked));
  assert.equal(levelColour(level('feature', 'TASK'), [], PALETTE), picked, 'the same key, the same colour');
  assert.notEqual(new Set(['initiative', 'epic', 'feature', 'phase', 'capability'].map((key) => levelColour(level(key, 'TASK'), [], PALETTE))).size, 1, 'every level the same colour');
});

test('a new type is offered the workspace\'s levels in rank order, the shipped three until they are read', () => {
  const hubs = level('stream', 'TASK', { hub_id: '01a0e2e0-0000-7000-8000-000000000001' });
  const gone = level('phase', 'TASK', { archived: true });
  assert.deepEqual(typeLevels([...ranked.slice(0, 2), hubs, gone, ...ranked.slice(2)]).map((each) => each.key), ranked.map((each) => each.key));
  assert.deepEqual(typeLevels([]).map((each) => each.key), ['task', 'work_package', 'activity']);
  assert.equal(SHIPPED_LEVELS.every((each) => each.system && each.hub_id === null), true);
});

test('a type on a level of the workspace\'s own names it; on a system level only its shape', () => {
  assert.deepEqual(typeLevel(level('epic', 'TASK')), { level: 'TASK', level_key: 'epic' });
  assert.deepEqual(typeLevel(level('sub_task', 'WORK_PACKAGE')), { level: 'WORK_PACKAGE', level_key: 'sub_task' });
  assert.deepEqual(typeLevel(sys('task', 'TASK')), { level: 'TASK' });
});
