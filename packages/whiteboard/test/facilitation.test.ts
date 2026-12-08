// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import * as Y from 'yjs';

import { Board, Facilitation, type Element } from '../src/index.ts';

/**
 * Two devices' documents that exchange what each wrote only when synced - offline until then. What
 * arrives has the connection as its origin, as with the live connection: no device undoes it.
 * `clients`: the devices' client identifiers, which decide which of two values set at once on one
 * key stands.
 */
function apart(clients?: readonly [number, number]): { a: Y.Doc; b: Y.Doc; sync: () => void } {
  const a = new Y.Doc();
  const b = new Y.Doc();
  if (clients) [a.clientID, b.clientID] = clients;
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

test('UC-CNV-05 check 6: nobody undoes Reveal, and a covered note an undo brings back after it is covered again, with private mode on for everyone in the same change', () => {
  const { a, b, sync } = apart();
  const board = new Board(a);
  const session = new Facilitation(a);
  const history = board.history();
  session.startPrivate(board, 'ana', 1);
  sync();
  const there = new Board(b);
  there.add({ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'shown' }, 'bo', true);
  there.add({ id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'never revealed' }, 'bo', true);
  sync();
  board.remove(['n2']);
  history.stopCapturing();
  session.reveal(board);
  sync();
  let changes = 0;
  a.on('update', () => { changes += 1; });
  assert.equal(history.undo(7), true);
  sync();
  assert.equal(changes, 1, 'the note came back in one change and private mode in another');
  // The undo took back the removal, not Reveal: n1 stays shown, n2 is covered again for all but bo.
  assert.deepEqual([there.isCovered('n1'), there.isCovered('n2'), there.makerOf('n2')], [false, true, 'bo']);
  assert.deepEqual(new Facilitation(b).private, { by: 'bo', since: 7 });
  assert.equal(there.scene().find((e) => e.id === 'n2')?.covered_by, 'bo', 'the save showed the note\'s words');
  session.reveal(board);
  sync();
  assert.deepEqual([there.isCovered('n2'), new Facilitation(b).private], [false, undefined]);
});

test('UC-CNV-05 check 6: a covered note whose putting is redone after Reveal is covered again, with private mode on', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const session = new Facilitation(doc);
  const history = board.history();
  session.startPrivate(board, 'ana', 1);
  board.add({ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'never revealed' }, 'ana', true);
  history.stopCapturing();
  assert.equal(history.undo(), true);
  session.reveal(board);
  assert.equal(history.redo(8), true);
  assert.deepEqual([board.isCovered('n1'), session.private], [true, { by: 'ana', since: 8 }]);
});

test('UC-CNV-05 check 6: a cover that arrived after Reveal counts for nothing, and comes off when private mode is switched on by hand', () => {
  const { a, b, sync } = apart();
  const board = new Board(a);
  const session = new Facilitation(a);
  const history = board.history();
  session.startPrivate(board, 'ana', 1);
  sync();
  // Put offline while private mode was on there, and Reveal pressed here meanwhile.
  const there = new Board(b);
  there.add({ id: 'n3', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'late' }, 'bo', true);
  session.reveal(board);
  sync();
  assert.deepEqual([board.isCovered('n3'), board.carriesCover('n3')], [false, true]);
  board.add({ id: 'n4', kind: 'STICKY', x: 200, y: 0, width: 100, height: 100, text: 'mine' }, 'cy');
  history.stopCapturing();
  session.startPrivate(board, 'cy', 2);
  sync();
  // Everyone read n3 since Reveal; the new private mode covers only what is put from now on.
  assert.deepEqual([there.isCovered('n3'), there.carriesCover('n3')], [false, false]);
  assert.equal(JSON.stringify(there.scene()).includes('covered_by'), false);
  // Nobody's undo puts that cover back: the next undo takes back the note put before.
  assert.equal(history.undo(), true);
  sync();
  assert.equal(board.get('n4'), undefined, 'an undo brought the old cover back');
  assert.deepEqual([there.isCovered('n3'), there.carriesCover('n3')], [false, false]);
  assert.equal(JSON.stringify(there.scene()).includes('covered_by'), false);
});

test('UC-CNV-05 check 6: a cover that counted for nothing counts again once an undo brings its note back, until Reveal', () => {
  const { a, b, sync } = apart();
  const board = new Board(a);
  const session = new Facilitation(a);
  const history = board.history();
  session.startPrivate(board, 'ana', 1);
  sync();
  new Board(b).add({ id: 'n3', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'late' }, 'bo', true);
  session.reveal(board);
  sync();
  board.remove(['n3']);
  history.stopCapturing();
  assert.equal(history.undo(4), true);
  // Everyone read n3 after Reveal; its cover comes back with it and counts, the cost of covering
  // every cover an undo brings back (§10.2).
  assert.deepEqual([board.isCovered('n3'), session.private], [true, { by: 'bo', since: 4 }]);
  session.reveal(board);
  assert.equal(board.isCovered('n3'), false);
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

test('UC-CNV-06: the undo of a restore that switched private mode on brings the earlier objects back and leaves private mode on; its redo covers again', () => {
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
  assert.deepEqual(session.private, { by: 'bo', since: 5 }, 'the undo of the restore ended private mode');
  assert.equal(history.redo(), true);
  assert.deepEqual([board.isCovered('n1'), session.private], [true, { by: 'bo', since: 5 }]);
  assert.equal(history.undo(), true);
  assert.deepEqual(session.private, { by: 'bo', since: 5 }, 'the undo of a redone restore ended private mode');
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
});

test('UC-CNV-05 check 6: private mode switched on by hand is nobody\'s step, and no writer\'s undo ends it', () => {
  const { a, b, sync } = apart();
  const board = new Board(a);
  const session = new Facilitation(a);
  const history = board.history();
  board.add({ id: 'n0', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'open' }, 'ana');
  history.stopCapturing();
  session.startPrivate(board, 'ana', 1);
  history.stopCapturing();
  assert.equal(history.undo(), true);
  assert.equal(board.get('n0'), undefined, 'the undo took back the switch, not the note put before it');
  assert.deepEqual(session.private, { by: 'ana', since: 1 }, 'private mode switched on by hand was undone');
  session.reveal(board);
  assert.deepEqual([history.canUndo, history.undo(), session.private], [false, false, undefined], 'Reveal or the switch was undone');

  // A second writer's private mode: neither this device's undo nor theirs ends it.
  board.add({ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'ana\'s' }, 'ana');
  history.stopCapturing();
  sync();
  const there = new Board(b);
  const theirs = new Facilitation(b);
  const theirHistory = there.history();
  theirs.startPrivate(there, 'bo', 2);
  there.add({ id: 'n2', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'bo\'s' }, 'bo', true);
  theirHistory.stopCapturing();
  sync();
  assert.equal(history.undo(), true);
  assert.equal(theirHistory.undo(), true);
  sync();
  assert.deepEqual([board.get('n1'), there.get('n2')], [undefined, undefined]);
  assert.deepEqual([session.private, theirs.private], [{ by: 'bo', since: 2 }, { by: 'bo', since: 2 }]);
});

test('UC-CNV-05 check 6: a session\'s change is told as this device\'s own where it made it, as arrived where another device did, an undo\'s included', () => {
  const { a, b, sync } = apart();
  const board = new Board(a);
  const session = new Facilitation(a);
  const history = board.history();
  const told: boolean[] = [];
  const stop = new Facilitation(b).observe((isOwn) => told.push(isOwn));
  const toldHere: boolean[] = [];
  const stopHere = session.observe((isOwn) => toldHere.push(isOwn));
  session.startPrivate(board, 'ana', 1);
  sync();
  // An undo that brings a covered note back after Reveal switches private mode on: this device's own.
  board.add({ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'covered' }, 'ana', true);
  history.stopCapturing();
  board.remove(['n1']);
  history.stopCapturing();
  session.reveal(board);
  toldHere.length = 0;
  told.length = 0;
  assert.equal(history.undo(), true);
  sync();
  stop();
  stopHere();
  assert.deepEqual(session.private?.by, 'ana', 'the undo did not switch private mode on');
  assert.ok(toldHere.length > 0 && toldHere.every((isOwn) => isOwn), `the undo was told as arrived here: ${toldHere.join(', ')}`);
  assert.ok(told.length > 0 && told.every((isOwn) => !isOwn), `the undo was told as made there: ${told.join(', ')}`);
});

test('UC-CNV-06: a restore undone while another writer switched private mode on and put a covered note leaves it covered, whichever device\'s value stands', () => {
  for (const clients of [[1, 2], [2, 1]] as const) {
    const { a, b, sync } = apart(clients);
    const board = new Board(a);
    const history = board.history();
    // Offline from each other: bo switches private mode on and puts a note; ana restores and undoes.
    const there = new Board(b);
    new Facilitation(b).startPrivate(there, 'bo', 1);
    there.add({ id: 'n9', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'never revealed' }, 'bo', true);
    board.replace(coveredVersion(), 5);
    history.stopCapturing();
    assert.equal(history.undo(), true);
    sync();
    for (const [doc, seen] of [[a, board], [b, there]] as const) {
      assert.equal(seen.isCovered('n9'), true, `bo's note showed (clients ${clients.join(', ')})`);
      assert.notEqual(new Facilitation(doc).private, undefined);
    }
  }
});

test('UC-CNV-06: the undo of a restore another writer emptied takes back what is left of it, and no older step in the same press', () => {
  const { a, b, sync } = apart();
  const board = new Board(a);
  const history = board.history();
  board.add({ id: 'y', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'before' }, 'ana');
  history.stopCapturing();
  board.add({ id: 'x', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'gone before' }, 'ana');
  history.stopCapturing();
  board.remove(['x']);
  history.stopCapturing();
  board.replace(coveredVersion(), 5);
  history.stopCapturing();
  sync();
  const there = new Board(b);
  there.remove(['n1', 'n2']);
  there.add({ id: 'n9', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'never revealed' }, 'bo', true);
  sync();
  assert.equal(history.undo(), true);
  assert.deepEqual(board.elements().map((e) => e.id).sort(), ['n9', 'y'], 'the press brought back more or less than the restore\'s earlier note');
  sync();
  assert.deepEqual([there.isCovered('n9'), new Facilitation(b).private], [true, { by: 'bo', since: 5 }]);
});

test('UC-CNV-06: a restore another writer emptied wholly has nothing left to undo: its Undo is not offered, and Ctrl+Z goes past it', () => {
  const { a, b, sync } = apart();
  const board = new Board(a);
  const history = board.history();
  board.add({ id: 'x', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'gone before' }, 'ana');
  history.stopCapturing();
  board.remove(['x']);
  history.stopCapturing();
  const before = history.size;
  board.replace(coveredVersion(), 5);
  history.stopCapturing();
  const step = history.mark(before);
  sync();
  const there = new Board(b);
  there.remove(['n1', 'n2']);
  there.add({ id: 'n9', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'never revealed' }, 'bo', true);
  sync();
  // Private mode is not the restore's to take back (§10.2): what it switched on is no change its undo makes.
  assert.equal(history.holds(step!), false, 'the emptied restore\'s message offers an Undo that changes nothing');
  assert.equal(history.undo(), true);
  assert.notEqual(board.get('x'), undefined);
  sync();
  assert.deepEqual([there.isCovered('n9'), new Facilitation(b).private], [true, { by: 'bo', since: 5 }]);
});

test('UC-CNV-06: an emptied restore stays on the undo stack while a later step is undone, and leaves it only when Ctrl+Z goes past it', () => {
  const { a, b, sync } = apart();
  const board = new Board(a);
  const history = board.history();
  const before = history.size;
  board.replace(coveredVersion(), 5);
  history.stopCapturing();
  const step = history.mark(before)!;
  sync();
  new Board(b).remove(['n1', 'n2']);
  sync();
  board.add({ id: 'later', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'later' }, 'ana');
  history.stopCapturing();
  // Its undo would change nothing, yet it is there: the others' message of it still stands.
  assert.deepEqual([history.holds(step), history.has(step)], [false, true]);
  assert.equal(history.undo(), true);
  assert.equal(history.has(step), true, 'the undo of a later step took the restore off the stack');
  history.undo();
  assert.equal(history.has(step), false, 'Ctrl+Z went past the emptied restore and kept it');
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
