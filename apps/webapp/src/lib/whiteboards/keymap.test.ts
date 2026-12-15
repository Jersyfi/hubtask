// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { DOCK } from './dock.ts';
import { NUDGE, PAN_STEP, isFocusKey, isModifiedLetter, keyAct, type KeyContext, type KeyInfo } from './keymap.ts';
import { cellKeyAct } from './tablekeys.ts';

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

test('the space bar is the hand, a chosen card too: §11.4 holds no key that ticks one', () => {
  assert.deepEqual(act(key(' ')), { id: 'hand.hold' });
  assert.deepEqual(act(key(' '), board({ chosen: 'CARD' })), { id: 'hand.hold' });
  assert.deepEqual(act(key(' '), board({ chosen: 'CARD', isWritable: false })), { id: 'hand.hold' });
});

test('while a vote runs + and − give and take back a vote on the chosen object; otherwise ] orders (§10.2, §11.4)', () => {
  const voting = board({ isVoting: true });
  assert.deepEqual(act(key('+', { shift: true, code: 'Equal' }), voting), { id: 'vote.give' });
  assert.deepEqual(act(key('-', { code: 'Minus' }), voting), { id: 'vote.take' });
  // A German layout: + is the key at BracketRight, - the one at Slash.
  assert.deepEqual(act(key('+', { code: 'BracketRight' }), voting), { id: 'vote.give' }, 'a German + ordered during a vote');
  assert.deepEqual(act(key('-', { code: 'Slash' }), voting), { id: 'vote.take' });
  assert.deepEqual(act(key('+', { code: 'BracketRight' })), { id: 'order', how: 'forward' }, 'a German + did not order outside a vote');
  assert.equal(act(key('+', { shift: true, code: 'Equal' })), undefined, '+ acted outside a vote');
  assert.equal(act(key('+', { shift: true, code: 'Equal' }), board({ isVoting: true, selected: [], chosen: undefined })), undefined, '+ voted with nothing chosen');
  assert.deepEqual(act(key('+', { ctrl: true })), { id: 'view.zoom_in' }, 'Ctrl + stopped zooming');
  assert.deepEqual(act(key('-', { meta: true }), voting), { id: 'view.zoom_out' }, '⌘ − voted');
  assert.equal(act(key('+', { shift: true, code: 'Equal' }), board({ isVoting: true, isWritable: false })), undefined, 'a reader voted');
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

test('a writer looking at a version keeps undo and redo, which say why they do nothing; a reader has neither', () => {
  const looking = board({ isWritable: false, isLooking: true });
  assert.deepEqual(act(key('z', { ctrl: true }), looking), { id: 'history.undo' });
  assert.deepEqual(act(key('Z', { meta: true, shift: true }), looking), { id: 'history.redo' });
  assert.deepEqual(act(key('y', { ctrl: true }), looking), { id: 'history.redo' });
  assert.equal(act(key('d', { ctrl: true }), looking), undefined, 'a key that changes the board acts while looking');
  assert.equal(act(key('z', { ctrl: true }), board({ isWritable: false })), undefined, 'a reader undoes');
});

test('a reader keeps the select and hand tools and no other (§11.6)', () => {
  const reader = board({ isWritable: false });
  assert.deepEqual(act(key('v'), reader), { id: 'tool.pick', tool: 'select' });
  assert.deepEqual(act(key('H'), reader), { id: 'tool.pick', tool: 'HAND' });
  assert.equal(act(key('v', { ctrl: true }), reader), undefined, 'Ctrl+V pastes nothing for a reader');
  assert.equal(act(key('h', { alt: true }), reader), undefined);
  assert.deepEqual(act(key('v'), board({ isWritable: false, isVoting: true })), { id: 'tool.pick', tool: 'select' });
});

test('a writer undoes, redoes, duplicates, locks, nudges, removes and edits', () => {
  assert.deepEqual(act(key('z', { ctrl: true })), { id: 'history.undo' });
  assert.deepEqual(act(key('Z', { meta: true, shift: true })), { id: 'history.redo' });
  assert.deepEqual(act(key('y', { ctrl: true })), { id: 'history.redo' });
  assert.deepEqual(act(key('y', { meta: true })), { id: 'history.redo' });
  assert.equal(act(key('Y', { ctrl: true, shift: true })), undefined, 'Ctrl+Shift+Y is not in §11.4\'s table');
  assert.deepEqual(act(key('d', { ctrl: true })), { id: 'duplicate' });
  assert.equal(act(key('d', { ctrl: true }), board({ selected: [], chosen: undefined })), undefined);
  assert.deepEqual(act(key('L', { ctrl: true, shift: true })), { id: 'lock' });
  assert.deepEqual(act(key('L', { meta: true, shift: true })), { id: 'lock' });
  assert.equal(act(key('l', { ctrl: true })), undefined, 'Ctrl+L without Shift is not in §11.4\'s table');
  assert.equal(act(key('L', { ctrl: true, shift: true }), board({ selected: [], chosen: undefined })), undefined, 'nothing chosen is locked');
  assert.deepEqual(act(key('ArrowLeft')), { id: 'move.by', dx: -NUDGE, dy: 0 });
  assert.deepEqual(act(key('ArrowDown', { shift: true })), { id: 'move.by', dx: 0, dy: NUDGE * 5 });
  assert.deepEqual(act(key('Backspace')), { id: 'remove' });
  assert.deepEqual(act(key('Enter')), { id: 'edit' });
  assert.equal(act(key('Enter'), board({ selected: ['a', 'b'], chosen: undefined })), undefined, 'several chosen are not edited');
});

test('before the live document arrives a writer\'s changing keys only say that the board waits, and stay the board\'s; choosing, the view and the tools still act', () => {
  const connecting = (extra: Partial<KeyContext> = {}) => board({ isConnecting: true, ...extra });
  for (const each of [key('z', { ctrl: true }), key('y', { ctrl: true }), key('d', { ctrl: true }), key('L', { ctrl: true, shift: true }), key('ArrowLeft'), key('ArrowLeft', { alt: true }), key('Delete'), key('Enter'), key('n'), key('g', { ctrl: true, shift: true }), key(']', { code: 'BracketRight' })]) {
    assert.deepEqual(keyAct(each, connecting()), { act: { id: 'waits' }, prevents: true }, each.key);
  }
  assert.deepEqual(act(key('+'), connecting({ isVoting: true })), { id: 'waits' }, 'no vote is given');
  assert.deepEqual(act(key('Tab'), connecting()), { id: 'choose.next', target: 'b' });
  assert.deepEqual(act(key('a', { ctrl: true }), connecting()), { id: 'choose.all' });
  assert.deepEqual(act(key('ArrowLeft'), connecting({ selected: [], chosen: undefined })), { id: 'view.pan', dx: -PAN_STEP, dy: 0 });
  assert.deepEqual(act(key('r'), connecting()), { id: 'tool.pick', tool: 'SHAPE' });
});

test('V chooses select, during a vote too (S-13); N puts a note; a tool\'s letter chooses it; nothing while editing', () => {
  assert.deepEqual(act(key('v'), board({ isVoting: true })), { id: 'tool.pick', tool: 'select' });
  assert.deepEqual(act(key('v')), { id: 'tool.pick', tool: 'select' });
  assert.deepEqual(act(key('N')), { id: 'note.put' });
  for (const each of DOCK.flatMap((group) => group.tools).filter((tool) => tool.key !== 'N' && tool.key !== 'V')) {
    assert.deepEqual(act(key(each.key.toLowerCase())), { id: 'tool.pick', tool: each.tool });
  }
  assert.equal(act(key('r', { ctrl: true })), undefined, 'a key with Ctrl is no tool');
  assert.equal(act(key('r', { alt: true })), undefined, 'a key with Alt is no tool');
  assert.equal(act(key('N', { shift: true })), undefined, 'Shift+N is not in §11.4\'s table');
  assert.equal(act(key('n', { alt: true })), undefined, 'Alt+N is not in §11.4\'s table');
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

test('the arrows move the choice without Ctrl or ⌘; Alt+arrows resize it; with nothing chosen they move the board (§11.4)', () => {
  assert.equal(act(key('ArrowLeft', { ctrl: true })), undefined, 'Ctrl+arrow is no key of §11.4\'s table');
  assert.equal(act(key('ArrowUp', { meta: true, shift: true })), undefined, '⌘+Shift+arrow is no key of §11.4\'s table');
  assert.deepEqual(act(key('ArrowRight', { alt: true })), { id: 'resize.by', dw: NUDGE, dh: 0 });
  assert.deepEqual(act(key('ArrowUp', { alt: true, shift: true })), { id: 'resize.by', dw: 0, dh: -5 * NUDGE });
  assert.deepEqual(act(key('ArrowLeft'), board({ selected: [], chosen: undefined })), { id: 'view.pan', dx: -PAN_STEP, dy: 0 });
  assert.deepEqual(act(key('ArrowDown', { shift: true }), board({ selected: [], chosen: undefined, isWritable: false })), { id: 'view.pan', dx: 0, dy: 5 * PAN_STEP }, 'a reader moves the board too');
  assert.equal(act(key('ArrowLeft', { alt: true }), board({ selected: [], chosen: undefined })), undefined, 'Alt+arrow with nothing chosen is no key');
});

test('Ctrl or ⌘ with + − 0 zoom, Shift+1 and Shift+2 fit by the key\'s place, for a reader too (§11.4)', () => {
  for (const s of [board(), board({ isWritable: false })]) {
    assert.deepEqual(act(key('+', { ctrl: true }), s), { id: 'view.zoom_in' });
    assert.deepEqual(act(key('=', { meta: true }), s), { id: 'view.zoom_in' });
    assert.deepEqual(act(key('-', { ctrl: true }), s), { id: 'view.zoom_out' });
    assert.deepEqual(act(key('0', { meta: true }), s), { id: 'view.zoom_reset' });
    assert.deepEqual(act(key('!', { shift: true, code: 'Digit1' }), s), { id: 'view.fit' });
    assert.deepEqual(act(key('"', { shift: true, code: 'Digit2' }), s), { id: 'view.fit_chosen' }, 'a German Shift+2 types a quote');
  }
  assert.equal(act(key('"', { shift: true, code: 'Digit2' }), board({ selected: [], chosen: undefined })), undefined, 'nothing chosen, nothing to fit');
  assert.equal(act(key('+')), undefined, '+ alone is no zoom');
  assert.equal(act(key('1', { code: 'Digit1' })), undefined);
});

test('Shift+F10 and the context-menu key open the menu of the choice, a reader\'s too', () => {
  assert.deepEqual(act(key('F10', { shift: true })), { id: 'menu.open' });
  assert.deepEqual(act(key('ContextMenu')), { id: 'menu.open' });
  assert.equal(act(key('F10', { shift: true }), board({ selected: [], chosen: undefined })), undefined);
  assert.deepEqual(act(key('F10', { shift: true }), board({ isWritable: false })), { id: 'menu.open' }, 'a reader\'s menu holds the acts that look');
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

test('] and [ order the choice by the key\'s place, with Shift to the front and the back; never with Ctrl, which is the sidebar\'s (§11.4)', () => {
  assert.deepEqual(act(key(']', { code: 'BracketRight' })), { id: 'order', how: 'forward' });
  assert.deepEqual(act(key('[', { code: 'BracketLeft' })), { id: 'order', how: 'backward' });
  assert.deepEqual(act(key('}', { code: 'BracketRight', shift: true })), { id: 'order', how: 'front' });
  assert.deepEqual(act(key('{', { code: 'BracketLeft', shift: true })), { id: 'order', how: 'back' });
  // On a German keyboard the key at BracketRight types +: it still orders.
  assert.deepEqual(act(key('+', { code: 'BracketRight' })), { id: 'order', how: 'forward' });
  assert.equal(act(key('[', { code: 'BracketLeft', ctrl: true })), undefined, 'Ctrl [ ordered on the board');
  assert.equal(act(key(']', { code: 'BracketRight' }), board({ selected: [] })), undefined, 'nothing chosen was ordered');
  assert.equal(act(key(']', { code: 'BracketRight' }), board({ isWritable: false })), undefined, 'a reader ordered');
});

test('Ctrl or ⌘ G groups several, with Shift ungroups; a reader does neither (§11.4)', () => {
  const two = board({ selected: ['a', 'b'], chosen: undefined });
  assert.deepEqual(act(key('g', { ctrl: true }), two), { id: 'group' });
  assert.deepEqual(act(key('G', { meta: true, shift: true }), two), { id: 'ungroup' });
  assert.deepEqual(act(key('g', { ctrl: true })), { id: 'none' }, 'one object grouped with itself, or the key left to the browser\'s find next');
  assert.deepEqual(keyAct(key('G', { ctrl: true, shift: true }), board({ selected: [] })), { act: { id: 'none' }, prevents: true }, 'Shift+G with nothing chosen was left to the browser\'s find previous');
  assert.equal(act(key('g', { ctrl: true }), board({ selected: ['a', 'b'], isWritable: false })), undefined);
  assert.equal(act(key('g', { ctrl: true, alt: true }), two), undefined);
});

test('a chosen cell: the arrows go to the next cell and with Shift stretch a range, Tab walks, Enter or a character edits, Delete clears, Escape goes back (§7.3)', () => {
  const press = (key: string, mods: Partial<KeyInfo> = {}, writable = true) => cellKeyAct({ key, shift: false, ctrl: false, meta: false, alt: false, ...mods }, writable);
  assert.deepEqual(press('ArrowRight'), { id: 'cell.move', dRow: 0, dCol: 1, extend: false });
  assert.deepEqual(press('ArrowUp', { shift: true }), { id: 'cell.move', dRow: -1, dCol: 0, extend: true });
  assert.deepEqual(press('Tab'), { id: 'cell.next', back: false });
  assert.deepEqual(press('Tab', { shift: true }), { id: 'cell.next', back: true });
  assert.deepEqual(press('Enter'), { id: 'cell.edit', typed: '' });
  assert.deepEqual(press('x'), { id: 'cell.edit', typed: 'x' });
  assert.deepEqual(press('Ü', { shift: true }), { id: 'cell.edit', typed: 'Ü' });
  assert.deepEqual(press('@', { ctrl: true, alt: true }), { id: 'cell.edit', typed: '@' }, 'AltGr types a character');
  assert.deepEqual(press('Delete'), { id: 'cell.clear' });
  assert.deepEqual(press('Backspace'), { id: 'cell.clear' });
  assert.deepEqual(press('Escape'), { id: 'cell.leave' });
  assert.equal(press(' '), undefined, 'the space bar is the board\'s hand, never a cell\'s first character');
  // Alt with ← or → narrows or widens the column by its step (§7.4), with Shift by five steps, as the
  // board's resize goes by 10 and by 50; with ↑ or ↓ it does nothing on a cell, nor resizes the table.
  assert.deepEqual(press('ArrowLeft', { alt: true }), { id: 'cell.width', by: -1 });
  assert.deepEqual(press('ArrowRight', { alt: true }), { id: 'cell.width', by: 1 });
  assert.deepEqual(press('ArrowLeft', { alt: true, shift: true }), { id: 'cell.width', by: -5 });
  assert.deepEqual(press('ArrowRight', { alt: true, shift: true }), { id: 'cell.width', by: 5 });
  for (const shift of [false, true]) {
    assert.deepEqual(press('ArrowUp', { alt: true, shift }), { id: 'cell.none' }, 'Alt+↑ on a cell is the table\'s, and does nothing');
    assert.deepEqual(press('ArrowDown', { alt: true, shift }), { id: 'cell.none' });
  }
  // Ctrl or ⌘ with a letter is the board's: copy, cut, paste and undo go on as they do.
  for (const letter of ['c', 'x', 'v', 'z']) assert.equal(press(letter, { meta: true }), undefined, letter);
  // A reader looks: moves and ranges, never edits, clears or widens.
  assert.deepEqual(press('ArrowDown', {}, false), { id: 'cell.move', dRow: 1, dCol: 0, extend: false });
  for (const [key, mods] of [['Enter', {}], ['x', {}], ['Delete', {}]] as const) assert.equal(press(key, mods, false), undefined, key);
  assert.deepEqual(press('ArrowLeft', { alt: true }, false), { id: 'cell.none' }, 'a reader\'s Alt+← widens nothing and resizes nothing');
});

test('Enter on a chosen table chooses its first cell, by the board\'s edit (§11.4)', () => {
  const act = keyAct({ key: 'Enter', shift: false, ctrl: false, meta: false, alt: false }, { isWritable: true, isEditing: false, order: ['t'], selected: ['t'], chosen: 'TABLE', tool: 'select', isVoting: false });
  assert.equal(act?.act.id, 'edit');
});

test('Enter on a chosen web link opens its address, for a reader too', () => {
  assert.deepEqual(act(key('Enter'), board({ chosen: 'LINK' })), { id: 'link.open' });
  assert.deepEqual(act(key('Enter'), board({ chosen: 'LINK', isWritable: false })), { id: 'link.open' });
});

test('Ctrl or ⌘ with F opens find on the board, for a reader as for a writer; with Shift or Alt it is not the board\'s (§12.4)', () => {
  assert.deepEqual(keyAct(key('f', { ctrl: true }), board()), { act: { id: 'view.find' }, prevents: true });
  assert.deepEqual(act(key('f', { meta: true }), board({ isWritable: false })), { id: 'view.find' });
  assert.equal(act(key('F', { ctrl: true, shift: true })), undefined);
  assert.equal(act(key('f', { ctrl: true, alt: true })), undefined);
  assert.equal(act(key('f', { ctrl: true }), board({ isEditing: true })), undefined, 'a field\'s own keys');
});

test('UC-CNV-01 check 33: Ctrl or ⌘ with \' switches snap to the grid, with Shift or without, for a writer only, and while connecting', () => {
  for (const mods of [{ ctrl: true }, { meta: true }, { ctrl: true, shift: true }, { meta: true, shift: true }]) {
    assert.deepEqual(keyAct(key('\'', mods), board()), { act: { id: 'snap' }, prevents: true }, JSON.stringify(mods));
  }
  assert.deepEqual(act(key('\'', { ctrl: true }), board({ selected: [], isConnecting: true })), { id: 'snap' }, 'snap is the device\'s, not a change of the board');
  assert.equal(act(key('\'', { ctrl: true }), board({ isWritable: false })), undefined, 'a reader places nothing');
  assert.notDeepEqual(act(key('\'', { ctrl: true, alt: true })), { id: 'snap' }, 'AltGr is a character, not the key');
  assert.notDeepEqual(act(key('\'')), { id: 'snap' });
});

test('UC-CNV-01 check 34: Ctrl or ⌘ with . enters and leaves Focus, for a reader as for a writer; the canvas does nothing else with it', () => {
  for (const mods of [{ ctrl: true }, { meta: true }]) assert.equal(isFocusKey(key('.', mods)), true, JSON.stringify(mods));
  assert.equal(isFocusKey(key('.')), false, 'the full stop alone is a character');
  assert.equal(isFocusKey(key('.', { ctrl: true, alt: true })), false, 'AltGr is a character, not the key');
  assert.equal(isFocusKey(key(',', { ctrl: true })), false);
  assert.equal(isFocusKey(key('.', { ctrl: true, repeat: true })), false, 'a held key toggles Focus over and over');
  for (const s of [board(), board({ isWritable: false }), board({ isConnecting: true })]) assert.equal(keyAct(key('.', { ctrl: true }), s), undefined, 'the board\'s element takes the key, wherever its focus is');
});
