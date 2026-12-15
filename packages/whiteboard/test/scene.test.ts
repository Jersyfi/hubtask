// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import * as Y from 'yjs';

import { Board, DEFAULT_SIZE, MAX_ELEMENTS, SceneIndex, type Element, type HistoryStep } from '../src/index.ts';
import { lowestDeleting } from '../src/scene.ts';

const sticky = (id: string, x = 0): Element => ({ id, kind: 'STICKY', x, y: 0, width: 160, height: 160, text: id, color_token: 'amber' });

/** Two devices' documents kept in step, as the live document's connection does. */
function pair(): [Board, Board] {
  const a = new Y.Doc();
  const b = new Y.Doc();
  a.on('update', (update: Uint8Array) => Y.applyUpdate(b, update, 'remote'));
  b.on('update', (update: Uint8Array, origin: unknown) => {
    if (origin !== 'remote') Y.applyUpdate(a, update, 'remote');
  });
  return [new Board(a), new Board(b)];
}

test('objects are drawn in the order they were put on the board, and to the front on asking (UC-CNV-01 check 1)', () => {
  const board = new Board(new Y.Doc());
  board.add(sticky('a'));
  board.add({ id: 'b', kind: 'SHAPE', shape: 'DIAMOND', x: 300, y: 0, width: 120, height: 120 });
  board.add({ id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b', route: 'ELBOW', end: 'ARROW', x: 0, y: 0, width: 0, height: 0 });
  assert.deepEqual(board.elements().map((e) => e.id), ['a', 'b', 'l']);
  board.setZ('a', new SceneIndex(board.entries()).zFor('a', 'front') as number);
  assert.deepEqual(board.scene().map((e) => e.id), ['b', 'l', 'a']);
  assert.equal(board.get('b')?.shape, 'DIAMOND');
  assert.equal(board.get('l')?.from, 'a');
});

test('two people drawing at the same time both keep their objects and their changes (UC-CNV-01 check 4)', () => {
  const [anna, bert] = pair();
  anna.add(sticky('a'));
  bert.add(sticky('b', 300));
  anna.update('b', { text: 'Anna wrote here' });
  bert.move(['a'], 40, 0);
  for (const board of [anna, bert]) {
    assert.deepEqual(board.elements().map((e) => e.id).sort(), ['a', 'b']);
    assert.equal(board.get('a')?.x, 40);
    assert.equal(board.get('b')?.text, 'Anna wrote here');
  }
});

test('taking an object off the board takes the connectors attached to it; a locked one does not move', () => {
  const board = new Board(new Y.Doc());
  board.add(sticky('a'));
  board.add({ ...sticky('b', 300), locked: true });
  board.add({ id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 });
  board.move(['a', 'b'], 10, 10);
  assert.equal(board.get('a')?.x, 10);
  assert.equal(board.get('b')?.x, 300);
  board.remove(['a']);
  assert.deepEqual(board.elements().map((e) => e.id), ['b']);
});

test('a sticky note becomes the card of its entry in its place, its connectors still attached (UC-CNV-02 check 1)', () => {
  const board = new Board(new Y.Doc());
  board.add(sticky('a', 50));
  board.add(sticky('b', 400));
  board.add({ id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 });
  assert.equal(board.toCard('a', '0192f000-0000-7000-8000-000000000001'), true);
  const card = board.get('a');
  assert.equal(card?.kind, 'CARD');
  assert.deepEqual(card?.target, { kind: 'ENTRY', id: '0192f000-0000-7000-8000-000000000001' });
  assert.equal(card?.x, 50);
  assert.equal(card?.text, undefined);
  assert.equal(board.get('l')?.from, 'a');
  assert.equal(board.toCard('l', 'x'), false, 'only a sticky note or a shape becomes a card');
});

test('a shape with words becomes the card of its entry in its place (UC-CNV-02 check 8)', () => {
  const board = new Board(new Y.Doc());
  board.add({ id: 'd', kind: 'SHAPE', shape: 'DIAMOND', x: 70, y: 20, width: 120, height: 120, text: 'Approve?' });
  assert.equal(board.toCard('d', '0192f000-0000-7000-8000-000000000002'), true);
  const card = board.get('d');
  assert.equal(card?.kind, 'CARD');
  assert.equal(card?.shape, undefined);
  assert.equal(card?.x, 70);
});

test('a saved scene seeds an empty document only, and the board stops at its limit (UC-CNV-01 check 5)', () => {
  const board = new Board(new Y.Doc());
  assert.equal(board.seed([sticky('a'), sticky('b')]), true);
  assert.equal(board.seed([sticky('c')]), false);
  assert.deepEqual(board.scene().map((e) => e.id), ['a', 'b']);
  const full = new Board(new Y.Doc());
  full.seed(Array.from({ length: MAX_ELEMENTS }, (_, i) => sticky(`e${i}`)));
  assert.equal(full.add(sticky('one-more')), false);
  assert.equal(full.size, MAX_ELEMENTS);
});

test('a picture keeps the upload it draws through the live document (UC-CNV-08 check 1)', () => {
  const [a, b] = pair();
  a.add({ id: 'i', kind: 'IMAGE', x: 0, y: 0, width: 320, height: 200, media_id: 'm1' });
  assert.equal(b.scene()[0]?.media_id, 'm1');
});

test('a removal is undone and redone on the device that made it, and the seed is not undone', () => {
  const [anna, bert] = pair();
  anna.seed([sticky('s')]);
  const history = anna.history();
  assert.equal(history.canUndo, false, 'the seed is nobody\'s step');
  anna.add(sticky('a'));
  anna.add({ id: 'f', kind: 'FRAME', x: 0, y: 0, width: 400, height: 400 });
  history.stopCapturing();
  anna.remove(['a', 'f']);
  assert.equal(bert.get('a'), undefined);
  assert.equal(history.undo(), true);
  assert.equal(anna.get('a')?.text, 'a');
  assert.equal(bert.get('f')?.kind, 'FRAME', 'everyone gets the objects back');
  assert.equal(history.redo(), true);
  assert.equal(bert.get('a'), undefined);
  assert.equal(anna.get('s')?.text, 's');
});

test('undo takes back only this device\'s changes, never another participant\'s', () => {
  const [anna, bert] = pair();
  const history = anna.history();
  anna.add(sticky('a'));
  history.stopCapturing();
  bert.add(sticky('b', 300));
  bert.update('a', { x: 50 });
  assert.equal(history.undo(), true);
  assert.equal(anna.get('b')?.text, 'b', 'the other participant\'s object stays');
  assert.equal(history.undo(), false);
});

test('a step undone by name goes alone, later steps stay, and redo brings both back', () => {
  const [anna, bert] = pair();
  const history = anna.history();
  const before = history.size;
  history.stopCapturing();
  anna.add(sticky('imported'));
  anna.add(sticky('also', 300));
  history.stopCapturing();
  const put = history.mark(before);
  assert.ok(put, 'the put added a step');
  anna.add(sticky('mine', 600));
  history.stopCapturing();
  anna.update('mine', { text: 'typed words' });
  history.stopCapturing();

  assert.equal(history.undoStep(put), true);
  assert.deepEqual(bert.elements().map((e) => e.id), ['mine'], 'everyone sees the put gone');
  assert.equal(anna.get('mine')?.text, 'typed words', 'the later words stay');
  assert.equal(history.holds(put), false);
  assert.equal(history.undoStep(put), false, 'a step undone is not undone again');

  // Ctrl+Z goes on with the newest step that is left: the typed words.
  assert.equal(history.undo(), true);
  assert.equal(anna.get('mine')?.text, 'mine');
  assert.equal(history.redo(), true);
  assert.equal(history.redo(), true);
  assert.deepEqual(anna.elements().map((e) => e.id).sort(), ['also', 'imported', 'mine']);
  assert.equal(anna.get('mine')?.text, 'typed words');
});

// A message closes when its step is gone; one step undone by name must not look like every other
// step gone to the board's listeners.
test('a step undone by name tells listeners once, afterwards, and never that the others are gone', () => {
  const board = new Board(new Y.Doc());
  const history = board.history();
  const [a, b, c] = ['A', 'B', 'C'].map((id, i) => {
    const before = history.size;
    board.add(sticky(id, i * 300));
    history.stopCapturing();
    const step = history.mark(before);
    assert.ok(step);
    return step;
  }) as [HistoryStep, HistoryStep, HistoryStep];
  const seen: [boolean, boolean, boolean][] = [];
  history.observe(() => seen.push([history.holds(a), history.holds(b), history.holds(c)]));

  assert.equal(history.undoStep(b), true);
  assert.deepEqual(seen, [[true, false, true]], 'told once, with A and C still there');
  assert.deepEqual(board.elements().map((e) => e.id), ['A', 'C']);
});

test('an undo by name that fails is reported as its own failure, not as a listener\'s, and keeps the other steps', () => {
  const board = new Board(new Y.Doc());
  const history = board.history();
  board.add(sticky('A'));
  history.stopCapturing();
  const before = history.size;
  board.add(sticky('B', 300));
  history.stopCapturing();
  const step = history.mark(before);
  assert.ok(step);
  const stop = board.observe(() => {
    throw new Error('the undo failed');
  });
  history.observe(() => {
    throw new Error('a listener failed');
  });

  assert.throws(() => history.undoStep(step), /the undo failed/);
  stop();
  assert.equal(history.size, before, 'the step before stays');
});

// After a message's Undo, a later step that only touched what it took away changes nothing:
// Undo is not offered for it, and Redo still brings the later change back with the put.
test('a later step on what a step undone by name took away offers no undo, and redo brings it back', () => {
  const board = new Board(new Y.Doc());
  const history = board.history();
  const before = history.size;
  board.add(sticky('A'));
  history.stopCapturing();
  const put = history.mark(before);
  assert.ok(put);
  board.update('A', { text: 'edited' });
  history.stopCapturing();

  assert.equal(history.undoStep(put), true);
  assert.deepEqual(board.elements(), []);
  assert.equal(history.canUndo, false, 'Undo is not offered where Ctrl+Z would change nothing');
  assert.equal(history.undo(), false);
  assert.equal(history.redo(), true);
  assert.equal(board.get('A')?.text, 'edited', 'the words come back with the put');
});

test('Ctrl+Z after a message\'s Undo goes past a step that changes nothing to the one that does', () => {
  const board = new Board(new Y.Doc());
  const history = board.history();
  board.add(sticky('X'));
  history.stopCapturing();
  const before = history.size;
  board.add(sticky('A'));
  history.stopCapturing();
  const put = history.mark(before);
  assert.ok(put);
  board.update('A', { text: 'edited' });
  history.stopCapturing();

  history.undoStep(put);
  assert.equal(history.canUndo, true, 'the older step still changes something');
  assert.equal(history.undo(), true);
  assert.deepEqual(board.elements(), []);
  assert.equal(history.canUndo, false);
  assert.equal(history.redo(), true);
  assert.equal(history.redo(), true);
  assert.deepEqual(board.elements().map((e) => `${e.id}:${e.text}`).sort(), ['A:edited', 'X:X']);
});

test('an import undone by name after a move offers no undo, and redo brings the move back', () => {
  const board = new Board(new Y.Doc());
  const history = board.history();
  const before = history.size;
  board.addAll(Array.from({ length: 17 }, (_, i) => sticky(`i${i}`, i * 10)));
  history.stopCapturing();
  const put = history.mark(before);
  assert.ok(put);
  board.move(['i3'], 500, 0);
  history.stopCapturing();

  history.undoStep(put);
  assert.equal(board.elements().length, 0);
  assert.equal(history.canUndo, false);
  assert.equal(history.redo(), true);
  assert.equal(board.elements().length, 17);
  assert.equal(board.get('i3')?.x, 530, 'the move comes back with the put');
});

test('a step undone by name keeps another\'s words on its objects for redo, and the later step stays undoable', () => {
  const [anna, bert] = pair();
  const history = anna.history();
  const before = history.size;
  anna.add(sticky('A'));
  anna.add(sticky('B', 300));
  history.stopCapturing();
  const put = history.mark(before);
  assert.ok(put);
  bert.update('A', { text: 'Bert wrote' });
  anna.add(sticky('C', 600));
  history.stopCapturing();

  history.undoStep(put);
  assert.deepEqual(bert.elements().map((e) => e.id), ['C']);
  assert.equal(history.canUndo, true);
  assert.equal(history.undo(), true);
  assert.deepEqual(anna.elements(), []);
  assert.equal(history.redo(), true);
  assert.equal(history.redo(), true);
  assert.deepEqual(bert.elements().map((e) => `${e.id}:${e.text}`).sort(), ['A:Bert wrote', 'B:B', 'C:C']);
});

test('a step undone by name that another took away already undoes nothing older', () => {
  const [anna, bert] = pair();
  const history = anna.history();
  anna.add(sticky('older'));
  history.stopCapturing();
  const before = history.size;
  anna.add(sticky('A'));
  history.stopCapturing();
  const put = history.mark(before);
  assert.ok(put);
  bert.remove(['A']);

  assert.equal(history.undoStep(put), false);
  assert.deepEqual(anna.elements().map((e) => e.id), ['older'], 'the older step is not taken back in its place');
  assert.equal(history.holds(put), false);
});

// A later own step on the same key holds the step's undo back; a message's Undo then changes
// nothing, is not offered again, and never takes the later step in its place.
for (const [what, first, second] of [
  ['a version brought back twice', (b: Board) => b.replace([sticky('A', 1), sticky('X')]), (b: Board) => b.replace([sticky('A', 2), sticky('X')])],
  ['a colour changed twice', (b: Board) => b.update('A', { color_token: 'red' }), (b: Board) => b.update('A', { color_token: 'blue' })],
  ['an object moved twice', (b: Board) => b.move(['A'], 100, 0), (b: Board) => b.move(['A'], 100, 0)],
] as const) {
  test(`a message's Undo of ${what} undoes neither step, and Ctrl+Z still takes the later one`, () => {
    const board = new Board(new Y.Doc());
    const history = board.history();
    board.add(sticky('A'));
    history.stopCapturing();
    board.add(sticky('X'));
    history.stopCapturing();
    const before = history.size;
    first(board);
    history.stopCapturing();
    const step = history.mark(before);
    assert.ok(step);
    const middle = board.get('A');
    second(board);
    history.stopCapturing();
    const last = board.get('A');

    assert.equal(history.undoStep(step), false);
    assert.deepEqual(board.get('A'), last, 'the later step stays');
    assert.equal(history.holds(step), false, 'the step is not offered again');
    assert.equal(history.size, before + 1);
    assert.equal(history.canRedo, false);
    assert.equal(history.undo(), true);
    assert.deepEqual(board.get('A'), middle, 'Ctrl+Z takes the later step back');
  });
}

// The manager passes a step whose every key holds a later value: the step is known as gone
// before anybody presses its message's Undo, and Ctrl+Z is not offered for it alone.
for (const [what, first, second] of [
  ['a version brought back twice', (b: Board) => b.replace([sticky('A', 1), sticky('X')]), (b: Board) => b.replace([sticky('A', 2), sticky('X')])],
  ['a colour changed twice', (b: Board) => b.update('A', { color_token: 'red' }), (b: Board) => b.update('A', { color_token: 'blue' })],
  ['an object moved twice', (b: Board) => b.move(['A'], 100, 0), (b: Board) => b.move(['A'], 100, 0)],
] as const) {
  test(`${what}: the first step is no longer held once the second stands, and Ctrl+Z still takes the second`, () => {
    const board = new Board(new Y.Doc());
    const history = board.history();
    board.add(sticky('A'));
    board.add(sticky('X'));
    history.stopCapturing();
    const before = history.size;
    first(board);
    history.stopCapturing();
    const step = history.mark(before);
    assert.ok(step);
    assert.equal(history.holds(step), true, 'held while nothing later stands on its keys');
    second(board);
    history.stopCapturing();

    assert.equal(history.holds(step), false);
    assert.equal(history.canUndo, true, 'the later step and the put still change the board');
    const last = board.get('A');
    assert.equal(history.undo(), true);
    assert.notDeepEqual(board.get('A'), last, 'Ctrl+Z takes the second step back');
    assert.equal(history.holds(step), true, 'with the second step undone, the first changes the board again');
  });
}

test('a step another person changed over is no longer held, and Ctrl+Z is not offered for it', () => {
  const [anna, bert] = pair();
  const history = anna.history();
  bert.add(sticky('A'));
  const before = history.size;
  anna.update('A', { color_token: 'red' });
  history.stopCapturing();
  const step = history.mark(before);
  assert.ok(step);
  assert.equal(history.canUndo, true);
  bert.update('A', { color_token: 'blue' });

  assert.equal(history.holds(step), false);
  assert.equal(history.canUndo, false, 'the only step changes nothing');
  assert.equal(history.undo(), false);
  assert.equal(anna.get('A')?.color_token, 'blue');
});

// The manager tells of a popped step inside the change `#run` opens, before the step's redo is on
// the redo stack: a listener asked then would close another toast whose step is still held.
test('Ctrl+Z of a restore tells the listeners once its redo stands, and a removal\'s step stays held', () => {
  const board = new Board(new Y.Doc());
  const history = board.history();
  board.add(sticky('n1'));
  board.add(sticky('X', 300));
  history.stopCapturing();
  const before = history.size;
  board.remove(['n1']);
  history.stopCapturing();
  const removal = history.mark(before);
  assert.ok(removal);
  board.replace([sticky('n1'), sticky('X', 300)]);
  history.stopCapturing();
  const seen: boolean[] = [];
  history.observe(() => seen.push(history.holds(removal)));

  assert.equal(history.undo(), true);
  assert.equal(board.get('n1'), undefined, 'the restore is taken back');
  assert.equal(history.holds(removal), true);
  assert.ok(seen.length > 0, 'told');
  assert.deepEqual(seen.filter((held) => !held), [], 'never told while the removal looked gone');
});

// An own change merged into the step being captured adds no step: its listeners must still hear
// that a message's step was left with nothing to change.
test('an own change merged into a later step that leaves a step with nothing to change tells the listeners', () => {
  const board = new Board(new Y.Doc());
  const history = board.history();
  board.add(sticky('A'));
  board.add(sticky('B', 300));
  history.stopCapturing();
  const before = history.size;
  board.update('A', { color_token: 'red' });
  history.stopCapturing();
  const step = history.mark(before);
  assert.ok(step);
  board.move(['B'], 10, 0);
  const seen: boolean[] = [];
  history.observe(() => seen.push(history.holds(step)));

  board.update('A', { color_token: 'blue' });
  assert.equal(history.size, before + 2, 'the recolour joined the move\'s step');
  assert.equal(history.holds(step), false);
  assert.equal(seen.at(-1), false, 'told, and the step is no longer held');
});

test('a message\'s Undo of a version another brought back over it changes nothing and keeps the other steps', () => {
  const [anna, bert] = pair();
  const history = anna.history();
  anna.add(sticky('A'));
  history.stopCapturing();
  const before = history.size;
  anna.replace([{ ...sticky('A'), text: 'v1' }]);
  history.stopCapturing();
  const restored = history.mark(before);
  assert.ok(restored);
  bert.replace([{ ...sticky('A'), text: 'v2' }]);
  anna.add(sticky('later', 300));
  history.stopCapturing();

  assert.equal(history.undoStep(restored), false);
  assert.deepEqual(anna.elements().map((e) => `${e.id}:${e.text}`).sort(), ['A:v2', 'later:later']);
  assert.equal(history.holds(restored), false);
  assert.equal(history.canUndo, true, 'the later step is kept');
  assert.equal(history.undo(), true);
  assert.deepEqual(bert.elements().map((e) => `${e.id}:${e.text}`), ['A:v2']);
});

// Anna's undone removal puts a copy of A back offline; Bert puts another A on the same key. The
// sync drops Anna's copy and collects it with its members, so her older steps name members gone
// from the document: the manager (yjs 13.6) throws on such a step instead of undoing it.
function replacedOffline() {
  const anna = new Y.Doc();
  anna.clientID = 1;
  const bert = new Y.Doc();
  bert.clientID = 2;
  const toBert: Uint8Array[] = [];
  const toAnna: Uint8Array[] = [];
  let online = true;
  anna.on('update', (update: Uint8Array, origin: unknown) => {
    if (origin !== 'remote') online ? Y.applyUpdate(bert, update, 'remote') : toBert.push(update);
  });
  bert.on('update', (update: Uint8Array, origin: unknown) => {
    if (origin !== 'remote') online ? Y.applyUpdate(anna, update, 'remote') : toAnna.push(update);
  });
  const a = new Board(anna);
  const b = new Board(bert);
  const history = a.history();
  const steps: HistoryStep[] = [];
  const act = (change: () => void) => {
    const before = history.size;
    change();
    history.stopCapturing();
    const step = history.mark(before);
    if (step) steps.push(step);
  };
  act(() => a.add(sticky('A')));
  act(() => a.update('A', { color_token: 'red' }));
  act(() => a.replace([sticky('B'), sticky('C')]));
  online = false;
  history.undo();
  act(() => a.update('A', { color_token: 'green' }));
  b.add(sticky('A'));
  history.undo();
  act(() => a.move(['A'], 10, 0));
  online = true;
  for (const update of toBert.splice(0)) Y.applyUpdate(bert, update, 'remote');
  for (const update of toAnna.splice(0)) Y.applyUpdate(anna, update, 'remote');
  return { a, b, history, steps, told: (() => { const told: number[] = []; history.observe(() => told.push(history.size)); return told; })() };
}

test('steps on an object another person replaced offline are not offered, and reading them throws nothing', () => {
  const { history, steps } = replacedOffline();
  assert.equal(history.size, 3, 'the put, the recolour and the move');
  assert.deepEqual(steps.map((step) => history.holds(step)), [false, false, false, false, false]);
  assert.equal(history.canUndo, false);
});

test('Ctrl+Z on steps the manager cannot undo answers nothing to undo, drops them and tells the listeners', () => {
  const { a, b, history, told } = replacedOffline();
  const board = JSON.stringify(a.elements());
  assert.equal(history.undo(), false);
  assert.equal(history.size, 0);
  assert.equal(JSON.stringify(a.elements()), board);
  assert.equal(JSON.stringify(b.elements()), board);
  assert.deepEqual(told, [0]);
});

test('a message\'s Undo of a step the manager cannot undo answers false, drops it and keeps the others', () => {
  const { a, history, steps, told } = replacedOffline();
  const board = JSON.stringify(a.elements());
  assert.equal(history.undoStep(steps[1]!), false);
  assert.equal(history.size, 2);
  assert.equal(JSON.stringify(a.elements()), board);
  assert.deepEqual(told, [2]);
});

for (const where of ['board', 'history'] as const) {
  test(`a TypeError a ${where} listener throws during Ctrl+Z reaches the caller, not taken for a step the manager cannot undo; the next Ctrl+Z undoes the next step`, () => {
    const board = new Board(new Y.Doc());
    const history = board.history();
    board.add(sticky('A'));
    history.stopCapturing();
    board.add(sticky('B'));
    history.stopCapturing();
    let fail = false;
    const listener = () => {
      if (fail) throw new TypeError('listener');
    };
    if (where === 'board') board.observe(listener);
    else history.observe(listener);
    fail = true;
    assert.throws(() => history.undo(), (error: unknown) => error instanceof TypeError && error.message === 'listener');
    fail = false;
    assert.deepEqual(board.elements().map((e) => e.id), ['A']);
    assert.equal(history.undo(), true);
    assert.deepEqual(board.elements(), []);
  });
}

test('an act that added no step is marked as none, so no message names an older one', () => {
  const board = new Board(new Y.Doc());
  const history = board.history();
  board.add(sticky('a'));
  history.stopCapturing();
  const before = history.size;
  board.remove([]);
  history.stopCapturing();
  assert.equal(history.mark(before), undefined);
  assert.ok(history.mark(0), 'the earlier step is there to name');
});

test('a version brought back is undone in one step', () => {
  const board = new Board(new Y.Doc());
  const history = board.history();
  board.add(sticky('a'));
  board.add(sticky('b', 300));
  history.stopCapturing();
  board.replace([sticky('old')]);
  assert.deepEqual(board.elements().map((e) => e.id), ['old']);
  history.undo();
  assert.deepEqual(board.elements().map((e) => e.id).sort(), ['a', 'b']);
});

test('a connector attached, offline or at the same moment, to an object someone else took off is gone with it, so the scene still saves', () => {
  const anna = new Board(new Y.Doc());
  anna.add(sticky('a'));
  anna.add(sticky('b', 300));
  const bert = new Board(new Y.Doc());
  Y.applyUpdate(bert.doc, Y.encodeStateAsUpdate(anna.doc));
  anna.remove(['a']);
  bert.add({ id: 'l', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 });
  Y.applyUpdate(anna.doc, Y.encodeStateAsUpdate(bert.doc));
  Y.applyUpdate(bert.doc, Y.encodeStateAsUpdate(anna.doc));
  for (const board of [anna, bert]) {
    assert.deepEqual(board.scene().map((e) => e.id), ['b']);
    assert.equal(board.get('l'), undefined);
  }
});

test('an object knows who put it on the board on every device, outside the saved scene, and keeps it across a version brought back', () => {
  const [a, b] = pair();
  a.add(sticky('mine'), 'account-a');
  b.addAll([sticky('theirs', 300), sticky('also', 600)], 'account-b');
  a.add(sticky('nobody', 900));
  assert.equal(b.makerOf('mine'), 'account-a');
  assert.equal(a.makerOf('theirs'), 'account-b');
  assert.equal(a.makerOf('also'), 'account-b');
  assert.equal(a.makerOf('nobody'), undefined);
  assert.equal(a.scene().some((e) => 'by' in e), false);
  a.replace([sticky('mine'), sticky('old', 1200)]);
  assert.equal(b.makerOf('mine'), 'account-a');
  assert.equal(b.makerOf('old'), undefined);
  const seeded = new Board(new Y.Doc());
  seeded.seed([sticky('s')]);
  assert.equal(seeded.makerOf('s'), undefined);
});

// F-4 (scene `wbfiles`): a file put on a board is a card with room for its first page above its
// name and its pages and size, as tall as it is wide or nearly.
test('a file is put on the board as a card with room for its first page', () => {
  const { width, height } = DEFAULT_SIZE.FILE;
  assert.ok(height >= 160 && height <= width, `${width} × ${height}`);
});

/** An object written by a newer client: members and a kind this one does not know. */
const newer = {
  note: { id: 'n', kind: 'STICKY', x: 0, y: 0, width: 160, height: 160, text: 'Ship', rotation: 15, text_size: 24, text_align: 'CENTER', glow: 'soft' } as unknown as Element,
  table: {
    id: 't', kind: 'HEXGRID', x: 0, y: 300, width: 320, height: 80, rows: 1, cols: 2, cells: [['Risk', 'Owner']], col_widths: [160, 160], head: true,
  } as unknown as Element,
  card: { id: 'k', kind: 'CARD', x: 400, y: 0, width: 260, height: 112, target: { kind: 'WHITEBOARD', id: 'b1', anchor: 'f1' } } as Element,
};

const unknownOf = (element: Element | undefined): Record<string, unknown> => ({ ...element?.extra });

test('keeps members it does not know (specification-client.md §3.4): read, update, elements, replace, seed, copy and paste', async () => {
  const { copy, paste, readCopied } = await import('../src/index.ts');
  const seeded = new Board(new Y.Doc());
  assert.equal(seeded.seed([newer.note, newer.table, newer.card]), true);
  // Rotation, the size and the alignment are members this client knows (§5.1, §4); the others it keeps unread.
  assert.deepEqual(unknownOf(seeded.get('n')), { glow: 'soft' });
  assert.equal(seeded.get('n')?.rotation, 15);
  assert.equal(seeded.get('n')?.text_size, 24);
  assert.equal(seeded.get('n')?.text_align, 'CENTER');
  seeded.update('n', { text: 'Ship it', x: 10 });
  const saved = seeded.scene();
  assert.deepEqual(saved[0], { ...newer.note, text: 'Ship it', x: 10 });
  assert.deepEqual(saved[1], newer.table);
  assert.deepEqual(saved[2], newer.card, 'a card keeps its target as it was written, a frame of a board');
  assert.equal(JSON.stringify(saved).includes('"extra"'), false, 'the saved scene carries the members, not the client\'s envelope');

  const restored = new Board(new Y.Doc());
  restored.add(sticky('old'));
  assert.equal(restored.replace(saved), true);
  assert.deepEqual(restored.scene(), saved, 'a version brought back keeps every member');

  const [anna, bert] = pair();
  anna.seed(saved);
  assert.deepEqual(bert.scene(), saved, 'another device reads what it does not know as well');

  const text = JSON.stringify(copy(seeded.elements(), ['n', 't']));
  const copied = readCopied(text);
  assert.ok(copied);
  assert.deepEqual(copied.elements.map((e) => e.kind), ['STICKY', 'HEXGRID']);
  let next = 0;
  const pasted = paste(copied, { x: 1000, y: 1000 }, () => `p${(next += 1)}`);
  const target = new Board(new Y.Doc());
  assert.equal(target.addAll(pasted), true);
  const [note, grid] = target.scene();
  assert.equal(grid?.kind, 'HEXGRID');
  assert.deepEqual((grid as unknown as { cells: unknown }).cells, [['Risk', 'Owner']]);
  assert.equal((note as unknown as { text_size: unknown }).text_size, 24);
  assert.equal((note as unknown as { rotation: unknown }).rotation, 15);
  assert.equal((note as unknown as { glow: unknown }).glow, 'soft');
});

test('keeps a kind it does not know with all its members, and never changes them', () => {
  const board = new Board(new Y.Doc());
  board.seed([newer.table]);
  const read = board.get('t');
  assert.equal(read?.kind, 'HEXGRID');
  assert.deepEqual(unknownOf(read), { rows: 1, cols: 2, cells: [['Risk', 'Owner']], col_widths: [160, 160], head: true });
  board.move(['t'], 20, 0);
  board.update('t', { locked: true });
  assert.deepEqual(board.scene()[0], { ...newer.table, x: 20, locked: true });
  // Locked, it stays (W-10); unlocked, it goes.
  assert.deepEqual(board.remove(['t']), []);
  board.update('t', { locked: false });
  assert.deepEqual(board.remove(['t']), ['t']);
  assert.equal(board.size, 0);
});

test('a change is reported as this device\'s own unless another writer made it or a seed wrote it', () => {
  const [anna, bert] = pair();
  const seen: boolean[] = [];
  bert.observe((_ids, _structural, own) => seen.push(own));
  bert.seed([sticky('s')]);
  bert.add(sticky('b'));
  anna.add(sticky('a'));
  assert.deepEqual(seen, [false, true, false]);
});

test('refuses a locked object: update but its lock, remove, group leave it; a locked connector\'s end becomes free (W-10)', () => {
  const board = new Board(new Y.Doc());
  board.addAll([sticky('a'), { ...sticky('b', 400), locked: true }, sticky('c', 800)]);
  board.add({ id: 'l', kind: 'CONNECTOR', from: 'a', to: 'c', x: 0, y: 0, width: 0, height: 0, locked: true });
  assert.equal(board.update('b', { text: 'changed', rotation: 30 }), false);
  assert.equal(board.get('b')?.text, 'b');
  board.group(['a', 'b'], 'g1');
  assert.equal(board.get('a')?.group, 'g1');
  assert.equal(board.get('b')?.group, undefined, 'a locked object joined a group');
  assert.deepEqual(board.remove(['a', 'b']), ['a'], 'the locked one went, or the locked line with its end');
  assert.ok(board.get('b'));
  const line = board.get('l');
  // Its start was on the note's outline facing the other end: it stays there, free.
  assert.equal(line?.from, undefined);
  assert.equal(line?.to, 'c');
  assert.deepEqual([line?.x, line?.y], [160, 80]);
  assert.equal(board.update('b', { locked: false }), true);
  assert.equal(board.update('b', { rotation: 30 }), true);
  assert.equal(board.get('b')?.rotation, 30);
});

type Steps = Parameters<typeof lowestDeleting>[0];

/** Steps whose deletions are the given ranges, `[client, clock, length]`, unsorted as a step may hold them. */
function stepsOf(...steps: readonly (readonly [number, number, number])[][]): Steps {
  return steps.map((ranges) => {
    const deletions = Y.createDeleteSet();
    for (const [client, clock, len] of ranges) {
      const list = deletions.clients.get(client) ?? [];
      deletions.clients.set(client, list);
      list.push({ clock, len } as never);
    }
    return { deletions, insertions: Y.createDeleteSet(), meta: new Map() };
  }) as unknown as Steps;
}

/** The lowest step one of whose ranges holds the id, read range by range. */
function scanned(steps: Steps, client: number, clock: number): number {
  for (let at = 0; at < steps.length; at += 1) {
    for (const { clock: start, len } of steps[at]!.deletions.clients.get(client) ?? []) {
      if (start <= clock && clock < start + len) return at;
    }
  }
  return Infinity;
}

test('the lowest step that took an item away, at the edges of its ranges', () => {
  const cases: [string, Steps, [client: number, clock: number, want: number][]][] = [
    ['adjacent ranges', stepsOf([[1, 0, 3]], [[1, 3, 2]]), [[1, 0, 0], [1, 2, 0], [1, 3, 1], [1, 4, 1], [1, 5, Infinity]]],
    ['overlapping ranges', stepsOf([[1, 5, 10]], [[1, 2, 5]]), [[1, 1, Infinity], [1, 2, 1], [1, 4, 1], [1, 5, 0], [1, 6, 0], [1, 14, 0], [1, 15, Infinity]]],
    ['a range of no length', stepsOf([[1, 4, 0]], [[1, 4, 1]]), [[1, 3, Infinity], [1, 4, 1], [1, 5, Infinity]]],
    ['a long range under a short later one', stepsOf([[1, 10, 1]], [[1, 12, 1]], [[1, 0, 20]]), [[1, 10, 0], [1, 11, 2], [1, 12, 1], [1, 19, 2], [1, 20, Infinity]]],
    ['ranges out of order in one step', stepsOf([[1, 8, 2], [1, 0, 2]]), [[1, 1, 0], [1, 2, Infinity], [1, 9, 0], [1, 10, Infinity]]],
    ['several clients and an unknown one', stepsOf([[1, 0, 5], [2, 3, 1]], [[2, 0, 10]]), [[2, 3, 0], [2, 4, 1], [1, 4, 0], [1, 5, Infinity], [3, 0, Infinity]]],
    ['no steps', stepsOf(), [[1, 0, Infinity]]],
  ];
  for (const [what, steps, asked] of cases) {
    const lowest = lowestDeleting(steps);
    for (const [client, clock, want] of asked) {
      assert.equal(lowest(Y.createID(client, clock)), want, `${what}: client ${client}, clock ${clock}`);
      assert.equal(want, scanned(steps, client, clock), `${what}: the case agrees with a scan`);
    }
  }
});

test('the lowest step that took an item away is the one a scan of every range finds', () => {
  let state = 1;
  const next = (below: number) => {
    state = (state * 1664525 + 1013904223) >>> 0;
    return Math.floor((state / 2 ** 32) * below);
  };
  for (let round = 0; round < 2000; round += 1) {
    const steps = stepsOf(...Array.from({ length: 1 + next(8) }, () =>
      Array.from({ length: next(4) }, () => [1 + next(3), next(30), next(6)] as const)));
    const lowest = lowestDeleting(steps);
    for (let client = 0; client <= 4; client += 1) {
      for (let clock = 0; clock <= 40; clock += 1) {
        assert.equal(lowest(Y.createID(client, clock)), scanned(steps, client, clock), `round ${round}: client ${client}, clock ${clock}`);
      }
    }
  }
});
