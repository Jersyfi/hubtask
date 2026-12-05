// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { makeNewGroups } from './newGroups.ts';

test('each group named new is made once, in order, and answers its question as it is made', async () => {
  const made: string[] = [];
  const answered: [string, string][] = [];
  await makeNewGroups({ first_group: 'First line', second_group: 'Second line' }, async (name) => {
    made.push(name);
    return { id: `id-${made.length}` };
  }, (key, id) => answered.push([key, id]));
  assert.deepEqual(made, ['First line', 'Second line']);
  assert.deepEqual(answered, [['first_group', 'id-1'], ['second_group', 'id-2']]);
});

test('a refusal stops the rest, and the group made before it stays answered, so a retry does not make it twice', async () => {
  const answered: [string, string][] = [];
  await assert.rejects(makeNewGroups({ a: 'One', b: 'Two' }, async (name) => {
    if (name === 'Two') throw new Error('refused');
    return { id: 'id-one' };
  }, (key, id) => answered.push([key, id])), /refused/);
  assert.deepEqual(answered, [['a', 'id-one']]);
});

test('nothing named new makes nothing', async () => {
  await makeNewGroups({}, async () => assert.fail('made a group'), () => assert.fail('answered'));
});
