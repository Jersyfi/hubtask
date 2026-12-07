// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import * as Y from 'yjs';

import { Board, Facilitation, type Element } from '../src/index.ts';

/**
 * Two devices' documents that exchange what each wrote only when synced - offline until then. What
 * arrives has the connection as its origin, as with the live connection: no device undoes it.
 */
function apart(): { a: Y.Doc; b: Y.Doc; sync: () => void } {
  const a = new Y.Doc();
  const b = new Y.Doc();
  return {
    a,
    b,
    sync: () => {
      Y.applyUpdate(b, Y.encodeStateAsUpdate(a, Y.encodeStateVector(b)), 'connection');
      Y.applyUpdate(a, Y.encodeStateAsUpdate(b, Y.encodeStateVector(a)), 'connection');
    },
  };
}

test('one voter on two devices at the same instant keeps both votes', () => {
  const { a, b, sync } = apart();
  new Facilitation(a).startVoting({ id: 's1', perPerson: 3, anonymous: false, startedBy: 'ana', shownAtEnd: false });
  sync();
  assert.equal(new Facilitation(a).vote('ana', 'sticky-1'), true);
  assert.equal(new Facilitation(b).vote('ana', 'sticky-2'), true);
  sync();
  const seen = new Facilitation(a);
  assert.deepEqual([...seen.votesOf('ana')].sort(), ['sticky-1', 'sticky-2']);
  assert.deepEqual([...seen.results().counts].sort(), [['sticky-1', 1], ['sticky-2', 1]]);
  assert.equal(seen.results().voters, 1);
});

test('votes given at once on two devices count no more than the voter has', () => {
  const { a, b, sync } = apart();
  new Facilitation(a).startVoting({ id: 's1', perPerson: 2, anonymous: false, startedBy: 'ana', shownAtEnd: false });
  sync();
  new Facilitation(a).vote('ana', 'x');
  new Facilitation(a).vote('ana', 'x');
  new Facilitation(b).vote('ana', 'y');
  sync();
  const total = [...new Facilitation(a).results().counts.values()].reduce((sum, n) => sum + n, 0);
  assert.equal(total, 2);
  assert.deepEqual([...new Facilitation(b).results().counts], [...new Facilitation(a).results().counts]);
});

test('a vote taken back is one vote, and a session started again clears them', () => {
  const doc = new Y.Doc();
  const session = new Facilitation(doc);
  session.startVoting({ id: 's1', perPerson: 3, anonymous: true, startedBy: 'ana', shownAtEnd: false });
  session.vote('device-key', 'x');
  session.vote('device-key', 'x');
  assert.equal(session.unvote('device-key', 'x'), true);
  assert.deepEqual(session.votesOf('device-key'), ['x']);
  session.startVoting({ id: 's2', perPerson: 3, anonymous: true, startedBy: 'ana', shownAtEnd: false });
  assert.deepEqual(session.votesOf('device-key'), []);
  assert.equal(session.results().voters, 0);
});

test('votes a board kept as one list per voter are still read and taken back', () => {
  const doc = new Y.Doc();
  const session = new Facilitation(doc);
  session.startVoting({ id: 's1', perPerson: 3, anonymous: false, startedBy: 'ana', shownAtEnd: false });
  doc.getMap<string[]>('votes').set('s1:ben', ['x', 'y']);
  assert.deepEqual([...session.votesOf('ben')].sort(), ['x', 'y']);
  assert.equal(session.vote('ben', 'z'), true);
  assert.equal(session.vote('ben', 'w'), false);
  assert.equal(session.unvote('ben', 'x'), true);
  assert.deepEqual([...session.votesOf('ben')].sort(), ['y', 'z']);
});

test('a minute more lengthens the timer, running, paused or run out', () => {
  const session = new Facilitation(new Y.Doc());
  session.startTimer(60_000, 0);
  session.extendTimer(60_000, 30_000);
  assert.deepEqual(session.remaining(30_000), { left: 90_000, running: true });
  session.pauseTimer(40_000);
  session.extendTimer(60_000, 40_000);
  assert.deepEqual(session.remaining(50_000), { left: 140_000, running: false });
  session.resumeTimer(50_000);
  session.extendTimer(60_000, 500_000);
  assert.deepEqual(session.remaining(500_000), { left: 60_000, running: true });
});

test('UC-CNV-05 check 5: a vote shown at the end draws only the voter\'s own votes until it ends, then everyone\'s', () => {
  const { a, b, sync } = apart();
  new Facilitation(a).startVoting({ id: 's1', perPerson: 3, anonymous: false, startedBy: 'ana', shownAtEnd: true });
  sync();
  new Facilitation(a).vote('ana', 'n1');
  new Facilitation(b).vote('bo', 'n1');
  new Facilitation(b).vote('bo', 'n2');
  sync();
  const seen = new Facilitation(a);
  assert.equal(seen.voting?.shownAtEnd, true);
  assert.deepEqual(seen.shownTo('ana'), { counts: new Map([['n1', 1]]), isOwn: true });
  assert.deepEqual(seen.shownTo('bo'), { counts: new Map([['n1', 1], ['n2', 1]]), isOwn: true });
  assert.equal(seen.results().voters, 2, 'how many voted is told while the counts are not');
  seen.endVoting();
  assert.deepEqual(seen.shownTo('ana'), { counts: new Map([['n1', 2], ['n2', 1]]), isOwn: false });
});

test('a vote shown live draws everyone\'s counts while it runs', () => {
  const doc = new Y.Doc();
  const session = new Facilitation(doc);
  session.startVoting({ id: 's1', perPerson: 3, anonymous: false, startedBy: 'ana', shownAtEnd: false });
  session.vote('bo', 'n1');
  assert.deepEqual(session.shownTo('ana'), { counts: new Map([['n1', 1]]), isOwn: false });
});

test('UC-CNV-05 check 6: private mode covers the notes, shapes and texts put while it is on, and reveal uncovers all in one change', () => {
  const { a, b, sync } = apart();
  const board = new Board(a);
  const session = new Facilitation(a);
  board.add({ id: 'before', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'open' }, 'ana', false);
  session.startPrivate(board, 'ana', 1000);
  assert.deepEqual(session.private, { by: 'ana', since: 1000 });
  const covered = session.private !== undefined;
  board.add({ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'mine' }, 'ana', covered);
  board.addAll([
    { id: 's1', kind: 'SHAPE', x: 0, y: 0, width: 100, height: 100, text: 'a shape' },
    { id: 'l1', kind: 'LINK', x: 0, y: 0, width: 100, height: 100, url: 'https://example.org' },
  ], 'ana', covered);
  sync();
  const there = new Board(b);
  assert.deepEqual(['before', 'n1', 's1', 'l1'].map((id) => there.isCovered(id)), [false, true, true, false]);
  const coverOf = (scene: readonly { id: string; covered_by?: string }[]) => Object.fromEntries(scene.map((e) => [e.id, e.covered_by]));
  // The saved scene names the maker of each covered object, so it is drawn covered before the live document arrives.
  assert.deepEqual(coverOf(there.scene()), { before: undefined, n1: 'ana', s1: 'ana', l1: undefined });
  let changes = 0;
  a.on('update', () => { changes += 1; });
  session.reveal(board);
  sync();
  assert.equal(changes, 1, 'reveal was made as more than one change');
  assert.deepEqual(['n1', 's1'].map((id) => there.isCovered(id)), [false, false]);
  assert.equal(new Facilitation(b).private, undefined);
  assert.deepEqual(coverOf(there.scene()), { before: undefined, n1: undefined, s1: undefined, l1: undefined }, 'the save after reveal kept a cover');
});

test('a pasted object\'s covered_by is never written into an object of the live document', () => {
  const board = new Board(new Y.Doc());
  board.add({ id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'pasted', covered_by: 'ana' }, 'bo');
  assert.equal(JSON.stringify(board.scene()).includes('covered_by'), false);
  assert.equal(board.get('n2')?.extra, undefined);
});

test('UC-CNV-05 check 6: a board seeded from a saved scene keeps its covers and private mode', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  board.seed([
    { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'mine', covered_by: 'ana' },
    { id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'open' },
    { id: 'l1', kind: 'LINK', x: 0, y: 0, width: 100, height: 100, url: 'https://example.org', covered_by: 'ana' },
  ], 5);
  assert.deepEqual(new Facilitation(doc).private, { by: 'ana', since: 5 });
  assert.deepEqual([board.isCovered('n1'), board.makerOf('n1'), board.isCovered('n2'), board.isCovered('l1')], [true, 'ana', false, false]);
  assert.equal(board.get('n1')?.extra, undefined);
  const saved = Object.fromEntries(board.scene().map((e) => [e.id, e.covered_by]));
  assert.deepEqual(saved, { n1: 'ana', n2: undefined, l1: undefined }, 'the next save lost a cover');
  // A scene without covers starts no private mode.
  const plain = new Y.Doc();
  new Board(plain).seed([{ id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'open' }], 5);
  assert.equal(new Facilitation(plain).private, undefined);
});

test('UC-CNV-05 check 6: a seed after the server handed out nothing keeps what this device put before, and seeds the saved scene, its covers and private mode beside it', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const history = board.history();
  // A copy of the saved covered note, put before the live document arrived: covered by its maker.
  board.add({ id: 'copy', kind: 'STICKY', x: 24, y: 24, width: 100, height: 100, text: 'secret' }, 'ana', true);
  history.stopCapturing();
  assert.equal(board.seed([{ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'kept' }], 5), false, 'a seed over a document that holds objects');
  const saved = [
    { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'kept' },
    { id: 'c1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'secret', covered_by: 'ana' },
    { id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'last' },
  ] as const;
  assert.equal(board.seed(saved, 5, true), true);
  assert.deepEqual(new Facilitation(doc).private, { by: 'ana', since: 5 });
  assert.deepEqual([board.isCovered('c1'), board.isCovered('copy'), board.makerOf('copy'), board.isCovered('n1')], [true, true, 'ana', false]);
  assert.deepEqual(board.scene().map((e) => [e.id, e.covered_by]), [['n1', undefined], ['c1', 'ana'], ['n2', undefined], ['copy', 'ana']], 'the next save lost the saved scene, a cover or the copy on top');
  // The seed is nobody's step: an undo takes back the copy alone.
  assert.equal(history.undo(), true);
  assert.deepEqual(board.scene().map((e) => e.id), ['n1', 'c1', 'n2']);
});

test('UC-CNV-05 check 6: nobody undoes Reveal, and a cover an undo brings back covers nothing once private mode ended', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const session = new Facilitation(doc);
  const history = board.history();
  session.startPrivate(board, 'ana', 1);
  board.add({ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'mine' }, 'bo', true);
  board.add({ id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'gone' }, 'bo', true);
  history.stopCapturing();
  board.remove(['n2']);
  history.stopCapturing();
  session.reveal(board);
  assert.equal(history.undo(), true);
  // The undo took back the removal, not Reveal: n2 is back with its cover, which covers nothing now.
  assert.notEqual(board.get('n2'), undefined, 'the undo took back Reveal');
  assert.deepEqual([board.isCovered('n1'), board.isCovered('n2'), session.private], [false, false, undefined]);
  assert.equal(JSON.stringify(board.scene()).includes('covered_by'), false);
});

test('UC-CNV-05 check 6: a cover an undo brought back after Reveal covers nothing when private mode starts anew, nor is it saved', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const session = new Facilitation(doc);
  const history = board.history();
  session.startPrivate(board, 'ana', 1);
  board.add({ id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'gone' }, 'bo', true);
  history.stopCapturing();
  board.remove(['n2']);
  history.stopCapturing();
  session.reveal(board);
  assert.equal(history.undo(), true);
  session.startPrivate(board, 'cy', 2);
  // n2 was shown to everyone after Reveal; the new private mode covers only what is put from now on.
  assert.equal(board.isCovered('n2'), false);
  assert.equal(JSON.stringify(board.scene()).includes('covered_by'), false);
  // Nobody's undo puts that cover back: the next undo takes back the note's putting.
  history.stopCapturing();
  assert.equal(history.undo(), true);
  assert.equal(board.get('n2'), undefined, 'an undo brought the old cover back');
});

test('UC-CNV-06: a version brought back is covered as its scene says, whether private mode is on or was revealed since', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const session = new Facilitation(doc);
  session.startPrivate(board, 'ana', 1);
  board.add({ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'secret' }, 'bo', true);
  board.add({ id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'now covered' }, 'cy', true);
  const version = [
    { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'secret', covered_by: 'bo' },
    { id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'open then' },
  ] as const;
  board.replace(version.map((e) => ({ ...e })));
  assert.deepEqual([board.isCovered('n1'), board.makerOf('n1'), board.isCovered('n2'), board.makerOf('n2')], [true, 'bo', false, 'cy']);
  assert.deepEqual(board.scene().map((e) => e.covered_by), ['bo', undefined]);

  // The maker changes the words before *Reveal*: the version's words were never shown to anyone else.
  board.update('n1', { text: 'changed' });
  session.reveal(board);
  board.replace(version.map((e) => ({ ...e })), 5);
  assert.deepEqual([board.isCovered('n1'), board.makerOf('n1'), board.isCovered('n2')], [true, 'bo', false], 'a version brought back after Reveal showed words never revealed');
  assert.deepEqual(board.scene().map((e) => e.covered_by), ['bo', undefined]);
  assert.deepEqual(session.private, { by: 'bo', since: 5 }, 'private mode is on again, as a seed of the same scene turns it on');
});

/** A version naming bo's covered note beside an open one, as a saved scene holds them. */
function coveredVersion(): Element[] {
  return [
    { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'secret', covered_by: 'bo' },
    { id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'open then' },
  ];
}

test('UC-CNV-06: one undo takes back a restore with the private mode it switched on', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const session = new Facilitation(doc);
  const history = board.history();
  board.add({ id: 'n0', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'now' }, 'ana');
  history.stopCapturing();
  board.replace(coveredVersion(), 5);
  history.stopCapturing();
  assert.deepEqual(session.private, { by: 'bo', since: 5 });
  assert.equal(history.undo(), true);
  assert.deepEqual(board.elements().map((e) => e.id), ['n0']);
  assert.equal(session.private, undefined, 'the undo of the restore left private mode on');
  assert.equal(history.redo(), true);
  assert.deepEqual([board.isCovered('n1'), session.private], [true, { by: 'bo', since: 5 }]);
  assert.equal(history.undo(), true);
  assert.equal(session.private, undefined, 'the undo of a redone restore left private mode on');
});

test('UC-CNV-06: one undo of a restore leaves on the private mode that was on before it', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const session = new Facilitation(doc);
  const history = board.history();
  session.startPrivate(board, 'ana', 1);
  board.add({ id: 'n3', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'cy\'s' }, 'cy', true);
  history.stopCapturing();
  board.replace(coveredVersion(), 5);
  history.stopCapturing();
  assert.equal(history.undo(), true);
  assert.deepEqual(session.private, { by: 'ana', since: 1 });
  assert.equal(board.isCovered('n3'), true);
});

test('UC-CNV-06: a restore redone after Reveal covers the version\'s never revealed words again', () => {
  for (const wasPrivate of [false, true]) {
    const doc = new Y.Doc();
    const board = new Board(doc);
    const session = new Facilitation(doc);
    const history = board.history();
    if (wasPrivate) session.startPrivate(board, 'ana', 1);
    board.add({ id: 'n0', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'now' }, 'ana', wasPrivate);
    history.stopCapturing();
    board.replace(coveredVersion(), 5);
    history.stopCapturing();
    assert.equal(history.undo(), true);
    session.reveal(board);
    assert.equal(history.redo(), true);
    assert.equal(board.get('n1')?.text, 'secret');
    assert.equal(board.isCovered('n1'), true, `bo's note showed after a redo past Reveal (private before: ${wasPrivate})`);
    assert.notEqual(session.private, undefined);
  }
});

test('UC-CNV-06: the undo of a restore keeps private mode on while a cover put after it stands', () => {
  const { a, b, sync } = apart();
  const board = new Board(a);
  const history = board.history();
  board.replace(coveredVersion(), 5);
  history.stopCapturing();
  sync();
  const there = new Board(b);
  there.add({ id: 'n4', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'cy\'s own' }, 'cy', true);
  sync();
  assert.equal(history.undo(), true);
  sync();
  assert.equal(board.get('n1'), undefined);
  assert.equal(there.isCovered('n4'), true, 'the undo of a restore showed words put covered after it');
});

test('UC-CNV-06: a restore\'s undo after Reveal leaves private mode off, and Reveal and the timer stay nobody\'s step', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const session = new Facilitation(doc);
  const history = board.history();
  board.replace(coveredVersion(), 5);
  history.stopCapturing();
  session.reveal(board);
  session.startTimer(60_000, 10);
  assert.equal(history.undo(), true);
  assert.equal(session.private, undefined);
  assert.notEqual(session.timer, undefined, 'the undo stopped the timer');
  assert.equal(history.undo(), false);
  session.startPrivate(board, 'cy', 20);
  history.stopCapturing();
  assert.equal(history.undo(), false, 'private mode switched on by hand was undone');
  assert.deepEqual(session.private, { by: 'cy', since: 20 });
});

test('UC-CNV-06: a version without a cover brought back leaves private mode as it is', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const session = new Facilitation(doc);
  board.replace([{ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'open' }], 3);
  assert.equal(session.private, undefined);
});

test('UC-CNV-05 check 6: a note put covered before the person was known gets them as its maker, the save names them, and no undo takes that back', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const history = board.history();
  new Facilitation(doc).startPrivate(board, 'ana', 1);
  board.add({ id: 'early', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'mine' }, undefined, true);
  board.add({ id: 'theirs', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'theirs' }, 'cy', true);
  history.stopCapturing();
  assert.equal(board.scene().find((e) => e.id === 'early')?.covered_by, undefined);
  board.claim(['early', 'theirs'], 'bo');
  assert.deepEqual([board.makerOf('early'), board.makerOf('theirs')], ['bo', 'cy']);
  assert.equal(board.scene().find((e) => e.id === 'early')?.covered_by, 'bo');
  assert.equal(history.undo(), true);
  assert.equal(board.get('early'), undefined, 'the undo took back the maker, not the putting');
});

test('UC-CNV-05 check 6: a note put covered under the last account of a shared device is named the person\'s once their account is known; another\'s is not', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  new Facilitation(doc).startPrivate(board, 'ana', 1);
  board.add({ id: 'early', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'mine' }, 'last', true);
  board.add({ id: 'theirs', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'theirs' }, 'cy', true);
  board.claim(['early', 'theirs'], 'bo', 'last');
  assert.deepEqual([board.makerOf('early'), board.makerOf('theirs')], ['bo', 'cy']);
  assert.equal(board.scene().find((e) => e.id === 'early')?.covered_by, 'bo');
});

test('a copy of a covered object put with its maker stays covered for the same people', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  new Facilitation(doc).startPrivate(board, 'ana', 1);
  board.addAll([{ id: 'c', kind: 'STICKY', x: 0, y: 0, width: 10, height: 10, text: 'theirs' }, { id: 'd', kind: 'STICKY', x: 0, y: 0, width: 10, height: 10, text: 'mine' }], 'bo', false, new Map([['c', 'ana']]));
  assert.deepEqual([board.isCovered('c'), board.makerOf('c'), board.get('c')?.text], [true, 'ana', 'theirs']);
  assert.deepEqual([board.isCovered('d'), board.makerOf('d')], [false, 'bo']);
});
