// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { Board, Doc, Facilitation, type Element } from '@hubtask/whiteboard';

import { beforeLive, copiedCount, coveredFor, coveredForOthers, leftOut, savedCovers, shownWords } from './cover.ts';

test('UC-CNV-05 check 6: another person\'s covered object is covered, the own one not, and every one before the account is known', () => {
  const board = { isCovered: (id: string) => id !== 'plain', makerOf: (id: string) => ({ mine: 'me', theirs: 'ada', plain: 'ada' })[id], mayCover: true };
  const elements = [{ id: 'mine' }, { id: 'theirs' }, { id: 'plain' }, { id: 'nobody' }];
  assert.deepEqual([...coveredFor(elements, board, 'me')], ['theirs', 'nobody']);
  assert.deepEqual([...coveredFor(elements, board, undefined)], ['mine', 'theirs', 'nobody']);
});

test('UC-CNV-05 check 6: before the live document, the saved scene covers what it names covered, for all but its maker', () => {
  const saved = [{ id: 'mine', covered_by: 'me' }, { id: 'theirs', covered_by: 'ada' }, { id: 'plain' }];
  assert.deepEqual([...coveredFor(saved, savedCovers(saved), 'me')], ['theirs']);
  assert.deepEqual([...coveredFor(saved, savedCovers(saved), undefined)], ['mine', 'theirs']);
});

test('UC-CNV-05 check 6: before the live document, a copy put covered is covered by its original\'s maker, though this document knows no private mode', () => {
  const saved = savedCovers([{ id: 'theirs', covered_by: 'ada' }]);
  const doc = { carriesCover: (id: string) => id === 'copy', makerOf: (id: string) => (id === 'copy' ? 'ada' : undefined) };
  const covers = beforeLive(saved, doc);
  assert.deepEqual([...coveredFor([{ id: 'copy' }, { id: 'own' }], covers, 'me')], ['copy']);
  assert.deepEqual([...coveredFor([{ id: 'copy' }], covers, 'ada')], []);
});

test('a board without a cover answers one and the same empty set, so nothing that reads it is drawn again', () => {
  const plain = [{ id: 'a' }, { id: 'b' }];
  assert.equal(coveredFor(plain, savedCovers(plain), 'me'), coveredFor([{ id: 'c' }], savedCovers([]), undefined));
  assert.equal(coveredFor(plain, savedCovers(plain), 'me').size, 0);
});

test('UC-CNV-05 check 6: what leaves the board leaves another person\'s covered objects out, the connectors to them too, and no cover', () => {
  const elements: Pick<Element, 'id' | 'kind' | 'text' | 'from' | 'to' | 'covered_by'>[] = [
    { id: 'a', kind: 'STICKY', text: 'mine', covered_by: 'me' },
    { id: 'b', kind: 'STICKY', text: 'theirs', covered_by: 'ada' },
    { id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b' },
    { id: 'm', kind: 'CONNECTOR', from: 'a' },
  ];
  assert.deepEqual(leftOut(elements, new Set(['b'])), [{ id: 'a', kind: 'STICKY', text: 'mine' }, { id: 'm', kind: 'CONNECTOR', from: 'a' }]);
});

test('UC-CNV-05 check 6: a line outside the board names a covered note\'s words to its maker alone, and to nobody before the account is known', () => {
  const theirs = { id: 'n', text: 'Secret plan', covered_by: 'ada' };
  assert.equal(shownWords(theirs, 'me'), undefined, 'another person\'s covered words were named');
  assert.equal(shownWords(theirs, undefined), undefined, 'covered words were named before the account was known');
  assert.equal(shownWords(theirs, 'ada'), 'Secret plan');
  assert.equal(shownWords({ id: 'p', text: 'Pairing worked' }, 'me'), 'Pairing worked');
  assert.equal(shownWords({ id: 'e', text: '' }, 'me'), undefined);
  assert.equal(shownWords(undefined, 'me'), undefined);
});

test('UC-CNV-05 check 6: a copy counts what it carries, never another person\'s covered note it left out', () => {
  const note = (id: string) => ({ id, kind: 'STICKY' as const });
  assert.equal(copiedCount([note('a'), note('b')], new Set()), 2);
  assert.equal(copiedCount([note('a'), note('theirs')], new Set(['theirs'])), 1);
  assert.equal(copiedCount([note('theirs')], new Set(['theirs'])), 0, 'a copy of nothing counted the chosen note');
  const line = { id: 'line', kind: 'CONNECTOR' as const, from: 'theirs', to: 'a' };
  assert.equal(copiedCount([line], new Set(['theirs'])), 0, 'a connector the copy leaves out with its covered end was counted');
  assert.equal(copiedCount([line], new Set(['theirs'])), leftOut([line], new Set(['theirs'])).length);
});

test('D-25: one\'s own covered object is covered for others, another\'s is not, and none is once private mode is off', () => {
  const doc = new Doc();
  const board = new Board(doc);
  const facilitation = new Facilitation(doc);
  facilitation.startPrivate(board, 'me', 1);
  const note = (id: string): Element => ({ id, kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: id });
  board.add(note('mine'), 'me', true);
  board.add(note('theirs'), 'ada', true);
  board.add(note('open'), 'me', false);
  assert.deepEqual([...coveredForOthers(board.elements(), board, 'me')], ['mine']);
  assert.deepEqual([...coveredForOthers(board.elements(), board, 'ada')], ['theirs']);
  assert.deepEqual([...coveredForOthers(board.elements(), board, undefined)], [], 'before the account is known nothing is one\'s own');
  // A covered object whose maker the board does not know is nobody's own, the unknown account's neither.
  const unmade = { isCovered: () => true, makerOf: () => undefined, mayCover: true };
  assert.deepEqual([...coveredForOthers([{ id: 'nobody' }], unmade, undefined)], [], 'before the account is known an object of no maker is one\'s own');
  facilitation.reveal(board);
  assert.deepEqual([...coveredForOthers(board.elements(), board, 'me')], [], 'a note is covered for others after Reveal');
});
