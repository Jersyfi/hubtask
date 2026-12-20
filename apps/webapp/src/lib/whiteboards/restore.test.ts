// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { keepThenReplace, versionWords, type Listed } from './restore.ts';

function steps(listed: Listed[], isThere = false) {
  const done: string[] = [];
  return {
    done,
    isThere: () => isThere,
    save: async () => void done.push('save'),
    versions: async () => listed,
    name: async (seq: number, name: string) => void done.push(`name ${seq} ${name}`),
    replace: () => (done.push('replace'), true),
    replaced: () => void done.push('replaced'),
  };
}

test('what stands is saved and named before a version replaces it, so the history keeps it (UC-CNV-06 check 3)', async () => {
  const s = steps([{ seq: 7, name: null }, { seq: 3, name: null }]);
  assert.equal(await keepThenReplace(s, 3, 'Before bringing back 3'), 'back');
  assert.deepEqual(s.done, ['save', 'name 7 Before bringing back 3', 'replace', 'replaced', 'save']);
});

test('a newest version the person already named keeps its name', async () => {
  const s = steps([{ seq: 7, name: 'After the workshop' }]);
  await keepThenReplace(s, 3, 'Before bringing back 3');
  assert.deepEqual(s.done, ['save', 'replace', 'replaced', 'save']);
});

test('a version the board already shows changes nothing: nothing is saved, named or replaced, and no step is made (D-16)', async () => {
  const s = steps([{ seq: 7, name: null }, { seq: 3, name: null }], true);
  assert.equal(await keepThenReplace(s, 3, 'Before bringing back 3'), 'already');
  assert.deepEqual(s.done, []);
});

test('a version past the board\'s limit is not brought back', async () => {
  const s = { ...steps([{ seq: 7, name: 'Kept' }]), replace: () => false };
  assert.equal(await keepThenReplace(s, 3, 'Before bringing back 3'), 'refused');
  assert.deepEqual(s.done, ['save'], 'a version not brought back was said to be back');
});

test('the restorer reads a version by its name where it has one, else by its time (D-28)', () => {
  assert.deepEqual(versionWords('Covered E', 'Dec 7, 2026, 11:14 PM', 'by time', 'by name'), ['by name', { version: 'Covered E' }]);
  assert.deepEqual(versionWords(null, 'Dec 7, 2026, 11:14 PM', 'by time', 'by name'), ['by time', { when: 'Dec 7, 2026, 11:14 PM' }]);
  assert.deepEqual(versionWords('  ', 'Dec 7', 'by time', 'by name'), ['by time', { when: 'Dec 7' }], 'a blank name names the version');
});
