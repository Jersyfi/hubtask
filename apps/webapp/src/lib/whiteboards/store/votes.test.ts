// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element } from '@hubtask/whiteboard';

import { RESULTS_SHOWN, eligibleVoters, mostVoted, sharingTheMost, shortWords, topResults } from './votes.ts';

const note = (id: string): Element => ({ id, kind: 'STICKY', x: 0, y: 0, width: 10, height: 10 });

test('the pane lists the first ten counts with their objects, and leaves out what is gone', () => {
  const counts = new Map(Array.from({ length: 12 }, (_, i) => [`n${i}`, 12 - i] as const));
  const byId = new Map([...counts.keys()].filter((id) => id !== 'n1').map((id) => [id, note(id)]));
  const rows = topResults(counts, byId);
  assert.equal(RESULTS_SHOWN, 10);
  assert.deepEqual(rows.map((row) => [row.id, row.count]), [['n0', 12], ...Array.from({ length: 8 }, (_, i) => [`n${i + 2}`, 10 - i])]);
  assert.equal(rows[0]?.element.id, 'n0');
});

test('UC-CNV-05 check 5: how many may vote is the writers here, never fewer than voted', () => {
  assert.equal(eligibleVoters(5, 7), 7);
  assert.equal(eligibleVoters(3, 2), 3, 'one who voted and left still counts');
});

test('the objects with the most votes are ringed at the end, ties together, none without votes', () => {
  assert.deepEqual([...mostVoted(new Map([['a', 2], ['b', 6], ['c', 6]]))], ['b', 'c']);
  assert.deepEqual([...mostVoted(new Map())], []);
  const standing = (...ids: string[]) => new Map(ids.map((id) => [id, { id } as Element]));
  assert.equal(sharingTheMost(new Map([['a', 2], ['b', 6], ['c', 6]]), standing('a', 'b', 'c')), 2);
  assert.equal(sharingTheMost(new Map([['a', 2], ['b', 6]]), standing('a', 'b')), 1);
});

test('a tie counts only the objects still on the board, as the line names only those', () => {
  const counts = new Map([['gone', 6], ['b', 6], ['c', 4], ['d', 4]]);
  const byId = new Map(['b', 'c', 'd'].map((id) => [id, { id } as Element]));
  assert.equal(sharingTheMost(counts, byId), 1);
  byId.delete('b');
  assert.equal(sharingTheMost(counts, byId), 2);
});

test('a line names an object by its first words', () => {
  assert.equal(shortWords('Flaky UI-Tests kosten uns einen halben Tag'), 'Flaky UI-Tests kosten …', 'a word is cut');
  assert.equal(shortWords('Flaky UI-Tests kosten ab heute'), 'Flaky UI-Tests kosten ab …');
  // A thread's head takes a few more, cut at a word as well.
  assert.equal(shortWords('Flaky UI-Tests kosten uns einen halben Tag', 28), 'Flaky UI-Tests kosten uns …');
  assert.equal(shortWords('Donaudampfschifffahrtsgesellschaft'), 'Donaudampfschifffahrtsge …');
  assert.equal(shortWords('  Pairing\nworked '), 'Pairing worked');
});
