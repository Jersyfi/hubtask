// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { LadderLevel, Level } from '@hubtask/sync-engine';

import { holdsLevel, showChoices, showLine, shownLevel } from './viewshow.ts';

const t = (code: string, params?: Record<string, string>) => `${code}${params ? JSON.stringify(params) : ''}`;
const rung = (key: string, shape: LadderLevel['shape'], extra: Partial<LadderLevel> = {}): LadderLevel => ({ key, shape, ...extra });
const level = (key: string, shape: Level['shape'], extra: Partial<Level> = {}): Level => ({
  key, shape, system: false, name: null, plural_name: null, translations: {}, icon: 'tag',
  children: [], standalone: true, nests: 0, board: false, hub_id: null, archived: false, version: 1, ...extra,
});

// UC-WRK-49 check 1: a view lists one chosen level, or everything as a tree.
test('the line shows the level of its one level piece, and none without one', () => {
  assert.equal(shownLevel('level: story is: open'), 'story');
  assert.equal(shownLevel('is: open -level: epic'), undefined);
  assert.equal(shownLevel('level: epic, story'), undefined);
  assert.equal(shownLevel('is: open'), undefined);
  assert.equal(shownLevel(''), undefined);
  // Two levels typed by hand are neither one level nor the tree.
  assert.equal(holdsLevel('level: epic, story'), true);
  assert.equal(holdsLevel('is: open -level: epic'), false);
});

test('choosing a level replaces the level piece and keeps the rest; the tree removes it', () => {
  assert.equal(showLine('is: open who: me', 'story'), 'level: story is: open who: me');
  assert.equal(showLine('is: open level: epic who: me', 'story'), 'level: story is: open who: me');
  assert.equal(showLine('level: epic, story is: open', undefined), 'is: open');
  assert.equal(showLine('', 'subtask'), 'level: subtask');
  assert.equal(showLine('level: story', undefined), '');
  // What is still being typed at the end stays where it is.
  assert.equal(showLine('is: open due', 'story'), 'level: story is: open due');
});

test('the choices are the ladder in its order, each by the plural the reader reads', () => {
  const ladder = [rung('epic', 'TASK'), rung('story', 'TASK', { name: 'Story here' }), rung('subtask', 'ACTIVITY'), rung('task', 'TASK')];
  const levels = [
    level('subtask', 'ACTIVITY', { name: 'Sub-task', plural_name: 'Sub-tasks' }),
    level('epic', 'TASK', { name: 'Epic', plural_name: 'Epics', translations: { de: { name: 'Epos', plural_name: 'Epen' } } }),
    level('story', 'TASK', { name: 'Story', plural_name: 'Stories' }),
    level('task', 'TASK', { system: true }),
  ];
  assert.deepEqual(showChoices(ladder, levels, 'de', t), [
    { key: 'epic', label: 'Epen' },
    { key: 'story', label: 'Story here' },
    { key: 'subtask', label: 'Sub-tasks' },
    { key: 'task', label: 'app.view.show_plural{"shape":"TASK"}' },
  ]);
  // A level named without a plural is named by its name; one nobody reads is named by its shape.
  assert.deepEqual(showChoices([rung('chore', 'TASK'), rung('gone', 'ACTIVITY')], [level('chore', 'TASK', { name: 'Chore' })], 'en', t), [
    { key: 'chore', label: 'Chore' },
    { key: 'gone', label: 'app.view.show_plural{"shape":"ACTIVITY"}' },
  ]);
});
