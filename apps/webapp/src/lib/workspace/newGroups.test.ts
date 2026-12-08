// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { GROUP_NAME_MAX, isGroupNameTooLong, makeNewGroups } from './newGroups.ts';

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

test('a group name is measured as the server measures it: trimmed, composed, in characters', () => {
  assert.equal(GROUP_NAME_MAX, 200);
  assert.equal(isGroupNameTooLong('a'.repeat(200)), false);
  assert.equal(isGroupNameTooLong('a'.repeat(201)), true);
  // An emoji is two UTF-16 units and one character: 150 of them are 300 units and within the limit.
  assert.equal(isGroupNameTooLong('😀'.repeat(150)), false);
  assert.equal(isGroupNameTooLong('😀'.repeat(201)), true);
  assert.equal(isGroupNameTooLong(` ${'a'.repeat(200)} `), false, 'blanks around are trimmed');
  // e and a combining acute compose into one character.
  assert.equal(isGroupNameTooLong('e\u0301'.repeat(200)), false);
});
