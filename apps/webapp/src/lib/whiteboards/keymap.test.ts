// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { DOCK } from './dock.ts';
import { NUDGE, isModifiedLetter, keyAct, type KeyContext, type KeyInfo } from './keymap.ts';

const key = (k: string, extra: Partial<KeyInfo> = {}): KeyInfo => ({ key: k, shift: false, ctrl: false, meta: false, alt: false, ...extra });
const board = (extra: Partial<KeyContext> = {}): KeyContext => ({
  isWritable: true, isEditing: false, order: ['a', 'b'], selected: ['a'], chosen: 'STICKY', tool: 'select', isVoting: false, ...extra,
});
const act = (k: KeyInfo, s: KeyContext = board()) => keyAct(k, s)?.act;

test('Tab walks the objects and leaves the board past either end', () => {
  assert.deepEqual(act(key('Tab')), { id: 'choose.next', target: 'b' });
  assert.equal(act(key('Tab'), board({ selected: ['b'] })), undefined, 'past the last object the page takes Tab');
  assert.equal(act(key('Tab', { shift: true })), undefined, 'before the first object the page takes Shift+Tab');
  assert.deepEqual(act(key('Tab'), board({ selected: [] })), { id: 'choose.next', target: 'a' });
});

test('Escape leads back and keeps the browser\'s act; out of the board once nothing is chosen with select', () => {
  assert.deepEqual(keyAct(key('Escape'), board()), { act: { id: 'escape', leavesBoard: false }, prevents: false });
  assert.deepEqual(act(key('Escape'), board({ selected: [] })), { id: 'escape', leavesBoard: true });
  assert.deepEqual(act(key('Escape'), board({ selected: [], tool: 'STICKY' })), { id: 'escape', leavesBoard: false });
});

test('the space bar is the hand, except on a writer\'s chosen card, which it ticks', () => {
  assert.deepEqual(act(key(' ')), { id: 'hand.hold' });
  assert.deepEqual(act(key(' '), board({ chosen: 'CARD' })), { id: 'card.tick' });
  assert.deepEqual(act(key(' '), board({ chosen: 'CARD', isWritable: false })), { id: 'hand.hold' });
});

test('a reader chooses all, opens a card or a file, and changes nothing', () => {
  const reader = board({ isWritable: false });
  assert.deepEqual(act(key('a', { ctrl: true }), reader), { id: 'choose.all' });
  assert.deepEqual(act(key('A', { meta: true }), reader), { id: 'choose.all' });
  assert.equal(act(key('a', { ctrl: true }), board({ order: [] })), undefined, 'an empty board has nothing to choose');
  assert.deepEqual(act(key('Enter'), board({ isWritable: false, chosen: 'CARD' })), { id: 'card.open' });
  assert.deepEqual(act(key('Enter'), board({ isWritable: false, chosen: 'FILE' })), { id: 'file.open' });
  for (const each of [key('z', { ctrl: true }), key('d', { ctrl: true }), key('ArrowLeft'), key('Delete'), key('Enter'), key('n'), key('r'), key('t'), key('c'), key('e')]) {
    assert.equal(act(each, reader), undefined, `a reader's ${each.key} changed the board`);
  }
});

test('a reader keeps the select and hand tools and no other (§11.6)', () => {
  const reader = board({ isWritable: false });
  assert.deepEqual(act(key('v'), reader), { id: 'tool.pick', tool: 'select' });
  assert.deepEqual(act(key('H'), reader), { id: 'tool.pick', tool: 'HAND' });
  assert.equal(act(key('v', { ctrl: true }), reader), undefined, 'Ctrl+V pastes nothing for a reader');
  assert.equal(act(key('h', { alt: true }), reader), undefined);
  assert.deepEqual(act(key('v'), board({ isWritable: false, isVoting: true })), { id: 'tool.pick', tool: 'select' }, 'a reader does not vote');
});

test('a writer undoes, redoes, duplicates, nudges, removes and edits', () => {
  assert.deepEqual(act(key('z', { ctrl: true })), { id: 'history.undo' });
  assert.deepEqual(act(key('Z', { meta: true, shift: true })), { id: 'history.redo' });
  assert.deepEqual(act(key('y', { ctrl: true })), { id: 'history.redo' });
  assert.deepEqual(act(key('y', { meta: true })), { id: 'history.redo' });
  assert.equal(act(key('Y', { ctrl: true, shift: true })), undefined, 'Ctrl+Shift+Y is not in §11.4\'s table');
  assert.deepEqual(act(key('d', { ctrl: true })), { id: 'duplicate' });
  assert.equal(act(key('d', { ctrl: true }), board({ selected: [], chosen: undefined })), undefined);
  assert.deepEqual(act(key('ArrowLeft')), { id: 'move.by', dx: -NUDGE, dy: 0 });
  assert.deepEqual(act(key('ArrowDown', { shift: true })), { id: 'move.by', dx: 0, dy: NUDGE * 5 });
  assert.deepEqual(act(key('Backspace')), { id: 'remove' });
  assert.deepEqual(act(key('Enter')), { id: 'edit' });
  assert.equal(act(key('Enter'), board({ selected: ['a', 'b'], chosen: undefined })), undefined, 'several chosen are not edited');
});

test('V votes during a vote and chooses select otherwise; N puts a note; a tool\'s letter chooses it; nothing while editing', () => {
  assert.deepEqual(act(key('v'), board({ isVoting: true })), { id: 'vote' });
  assert.deepEqual(act(key('v')), { id: 'tool.pick', tool: 'select' });
  assert.deepEqual(act(key('N')), { id: 'note.put' });
  for (const each of DOCK.flatMap((group) => group.tools).filter((tool) => tool.key !== 'N' && tool.key !== 'V')) {
    assert.deepEqual(act(key(each.key.toLowerCase())), { id: 'tool.pick', tool: each.tool });
  }
  assert.equal(act(key('r', { ctrl: true })), undefined, 'a key with Ctrl is no tool');
  assert.equal(act(key('r', { alt: true })), undefined, 'a key with Alt is no tool');
  assert.equal(act(key('N', { shift: true })), undefined, 'Shift+N is not in §11.4\'s table');
  assert.equal(act(key('n', { alt: true })), undefined, 'Alt+N is not in §11.4\'s table');
  assert.equal(act(key('V', { shift: true }), board({ isVoting: true })), undefined, 'Shift+V does not vote');
  assert.equal(act(key('Delete'), board({ isEditing: true })), undefined, 'the field takes the keys');
});

test('Ctrl or ⌘ with a letter acts only with the modifiers §11.4\'s table gives it', () => {
  const reader = board({ isWritable: false });
  for (const [each, name] of [
    [key('A', { ctrl: true, shift: true }), 'Ctrl+Shift+A'], [key('A', { meta: true, shift: true }), '⌘+Shift+A'], [key('a', { ctrl: true, alt: true }), 'Ctrl+Alt+A'],
    [key('D', { ctrl: true, shift: true }), 'Ctrl+Shift+D'], [key('D', { meta: true, shift: true }), '⌘+Shift+D'], [key('d', { meta: true, alt: true }), '⌘+Alt+D'],
    [key('z', { ctrl: true, alt: true }), 'Ctrl+Alt+Z'], [key('Z', { ctrl: true, alt: true, shift: true }), 'Ctrl+Alt+Shift+Z'], [key('y', { ctrl: true, alt: true }), 'Ctrl+Alt+Y'],
  ] as const) {
    assert.equal(act(each), undefined, `${name} acts on a writer's board`);
    assert.equal(act(each, reader), undefined, `${name} acts on a reader's board`);
  }
});

test('the arrows move the choice without Ctrl or ⌘; Alt+arrows move it until they resize (§11.4)', () => {
  assert.equal(act(key('ArrowLeft', { ctrl: true })), undefined, 'Ctrl+arrow is no key of §11.4\'s table');
  assert.equal(act(key('ArrowUp', { meta: true, shift: true })), undefined, '⌘+Shift+arrow is no key of §11.4\'s table');
  assert.deepEqual(act(key('ArrowRight', { alt: true })), { id: 'move.by', dx: NUDGE, dy: 0 });
});

test('the guard on a letter with a modifier refuses letters only, never another character key', () => {
  assert.equal(isModifiedLetter(key('N', { shift: true })), true);
  assert.equal(isModifiedLetter(key('r', { alt: true })), true);
  assert.equal(isModifiedLetter(key('ä', { ctrl: true })), true);
  assert.equal(isModifiedLetter(key('n')), false, 'a letter alone passes');
  // `+` needs Shift on a US keyboard, `]` and `[` AltGr (Ctrl and Alt) on a German one, `?` Shift.
  assert.equal(isModifiedLetter(key('+', { shift: true })), false);
  assert.equal(isModifiedLetter(key(']', { ctrl: true, alt: true })), false);
  assert.equal(isModifiedLetter(key('[', { ctrl: true, alt: true })), false);
  assert.equal(isModifiedLetter(key('?', { shift: true })), false);
  assert.equal(isModifiedLetter(key('ArrowLeft', { alt: true })), false, 'a named key is no letter');
});
