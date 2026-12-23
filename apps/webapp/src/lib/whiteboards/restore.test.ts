// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { isMarkUnknown, keepThenReplace, shownName, versionWords, type Listed, type RestoreSteps } from './restore.ts';

function steps(listed: Listed[], isThere = false, marks?: boolean) {
  const done: string[] = [];
  const out: RestoreSteps & { done: string[] } = {
    done,
    isThere: () => isThere,
    save: async () => void done.push('save'),
    versions: async () => listed,
    name: async (seq: number, name: string) => void done.push(`name ${seq} ${name}`),
    replace: () => (done.push('replace'), true),
    replaced: () => void done.push('replaced'),
  };
  if (marks !== undefined) out.mark = async (seq: number, broughtBack: number, name: string) => (done.push(`mark ${seq} ${broughtBack} ${name}`), marks);
  return out;
}

test('what stands is saved, marked and named in one request before a version replaces it, so the history keeps it (UC-CNV-06 check 3)', async () => {
  const s = steps([{ seq: 7, name: null }, { seq: 3, name: null }], false, true);
  assert.equal(await keepThenReplace(s, 3, 'Before bringing back 3'), 'back');
  assert.deepEqual(s.done, ['save', 'mark 7 3 Before bringing back 3', 'replace', 'replaced', 'save']);
});

test('a server that announces no mark gets the kept version named in the restorer\'s words', async () => {
  const s = steps([{ seq: 7, name: null }, { seq: 3, name: null }]);
  assert.equal(await keepThenReplace(s, 3, 'Before bringing back 3'), 'back');
  assert.deepEqual(s.done, ['save', 'name 7 Before bringing back 3', 'replace', 'replaced', 'save']);
});

test('a server that refuses the mark as unknown gets the kept version named instead', async () => {
  const s = steps([{ seq: 7, name: null }, { seq: 3, name: null }], false, false);
  assert.equal(await keepThenReplace(s, 3, 'Before bringing back 3'), 'back');
  assert.deepEqual(s.done, ['save', 'mark 7 3 Before bringing back 3', 'name 7 Before bringing back 3', 'replace', 'replaced', 'save']);
});

test('only an older server\'s refusal of the mark is taken as unknown', () => {
  assert.equal(isMarkUnknown({ fieldErrors: [{ path: '/before_restore_of', code: 'usecase.field_unknown' }] }), true);
  assert.equal(isMarkUnknown({ fieldErrors: [{ path: '/name', code: 'usecase.field_unknown' }] }), false);
  assert.equal(isMarkUnknown({}), false);
});

test('a newest version the person already named keeps its name, and is neither marked nor named', async () => {
  const s = steps([{ seq: 7, name: 'After the workshop' }], false, true);
  await keepThenReplace(s, 3, 'Before bringing back 3');
  assert.deepEqual(s.done, ['save', 'replace', 'replaced', 'save']);
});

test('a version the board already shows changes nothing: nothing is saved, marked or replaced, and no step is made (D-16)', async () => {
  const s = steps([{ seq: 7, name: null }, { seq: 3, name: null }], true, true);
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

test('a marked version is read by its time, not by the name the restorer\'s app sent beside the mark (UC-CNV-06 check 3)', () => {
  const marked = { name: 'Before bringing back Dec 7, 2026, 11:14 PM', before_restore_of: 3 };
  assert.equal(shownName(marked), undefined, 'the app\'s own name of a marked version is shown');
  assert.deepEqual(versionWords(shownName(marked), 'Dec 7', 'by time', 'by name'), ['by time', { when: 'Dec 7' }], 'a restore of a marked version says "Before bringing back Before bringing back"');
  assert.equal(shownName({ name: 'Covered E', before_restore_of: null }), 'Covered E');
  assert.equal(shownName({ name: null }), undefined);
});
