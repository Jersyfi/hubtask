// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { BOARD_SHORTCUTS, type BoardPlace } from '../shortcuts.ts';
import { COMMANDS, ZOOM_STEP, boardRows, command, offeredActs, toolCommand, type CommandHost } from './commands.ts';
import { DOCK } from './dock.ts';
import { keyAct, type KeyContext, type KeyInfo } from './keymap.ts';

function host(over: Partial<CommandHost> = {}): CommandHost & { calls: string[] } {
  const calls: string[] = [];
  return {
    writable: true, canUndo: true, canRedo: false, isMapShown: false, calls,
    pickTool: (tool, byKeyboard, hold) => calls.push(`pick ${tool} ${byKeyboard} ${hold}`),
    undo: () => calls.push('undo'), redo: () => calls.push('redo'),
    zoomBy: (factor) => calls.push(`zoom ${factor}`), zoomReset: () => calls.push('reset'),
    fitAll: () => calls.push('fit'), toggleMap: () => calls.push('map'), openFind: () => calls.push('find'),
    ...over,
  };
}

test('every tool of the dock is a command with the dock\'s key, a name and a few words', () => {
  for (const { tool, key } of DOCK.flatMap((group) => group.tools)) {
    const it = command(toolCommand(tool));
    assert.deepEqual(it.keys, [key], tool);
    assert.equal(it.aria, key, tool);
    assert.match(it.label, /^app\.whiteboards\.tool_/);
    assert.match(it.detail ?? '', /^app\.whiteboards\.tool_.*_detail$/);
  }
});

test('before the live document arrives undo and redo say why they wait, and the palette offers neither; every tool is still offered', () => {
  const connecting = host({ canUndo: true, canRedo: true, connectingReason: 'app.whiteboards.status_connecting' });
  assert.equal(command('history.undo').reason?.(connecting), 'app.whiteboards.status_connecting');
  assert.equal(command('history.redo').reason?.(connecting), 'app.whiteboards.status_connecting');
  assert.equal(command('history.undo').reason?.(host({ canUndo: false, connectingReason: 'app.whiteboards.status_unreachable' })), 'app.whiteboards.status_unreachable');
  const ids = offeredActs(connecting, (code) => code).map((each) => each.id);
  assert.ok(!ids.includes('history.undo') && !ids.includes('history.redo'), ids.join());
  assert.equal(COMMANDS.filter((each) => each.id.startsWith('tool.') && each.applies(connecting)).length, DOCK.flatMap((group) => group.tools).length, 'the dock keeps its tools: nothing shifts');
});

test('a reader is offered what only looks: select and hand (§11.6)', () => {
  const reader = host({ writable: false });
  const offered = COMMANDS.filter((each) => each.id.startsWith('tool.') && each.applies(reader)).map((each) => each.id);
  assert.deepEqual(offered, ['tool.select', 'tool.hand']);
  assert.equal(command('history.undo').applies(reader), false);
});

test('a tool picked by a double press holds; by the keyboard it is placed without a pointer', () => {
  const s = host();
  command('tool.sticky').run(s, 'hold');
  command('tool.frame').run(s, 'keyboard');
  command('tool.select').run(s);
  assert.deepEqual(s.calls, ['pick STICKY false true', 'pick FRAME true false', 'pick select false false']);
});

test('a step that cannot be taken says why; the view\'s commands act on the view', () => {
  const s = host();
  assert.equal(command('history.undo').reason?.(s), undefined);
  assert.equal(command('history.redo').reason?.(s), 'app.whiteboards.nothing_to_redo');
  for (const id of ['view.zoom_in', 'view.zoom_out', 'view.zoom_reset', 'view.fit', 'view.map', 'view.find']) command(id).run(s);
  assert.deepEqual(s.calls, [`zoom ${ZOOM_STEP}`, `zoom ${1 / ZOOM_STEP}`, 'reset', 'fit', 'map', 'find']);
  // Find is offered to a reader too, with its key (§12.4).
  assert.equal(command('view.find').applies(host({ writable: false })), true);
  assert.deepEqual(command('view.find').keys, ['⌘ F', 'Ctrl F']);
  assert.throws(() => command('nothing'));
  // Fit is drawn as the scene's corner frame.
  assert.equal(command('view.fit').icon, 'scan');
});

test('the board\'s keys: unique ids, a place each, and no key bound twice in one place', () => {
  const ids = BOARD_SHORTCUTS.map((each) => each.id);
  assert.equal(new Set(ids).size, ids.length);
  const places = new Map<BoardPlace | undefined, string[]>();
  for (const each of BOARD_SHORTCUTS) {
    assert.equal(each.scope, 'board', each.id);
    assert.ok(each.place, each.id);
    assert.match(each.code, /^app\.shortcuts\.board_/, each.id);
    places.set(each.place, [...(places.get(each.place) ?? []), ...each.aria]);
  }
  for (const [place, keys] of places) assert.equal(new Set(keys).size, keys.length, `a key is bound twice in ${place}`);
});

const at = (key: string, mods: Partial<KeyInfo> = {}): KeyInfo => ({ key, shift: false, ctrl: false, meta: false, alt: false, ...mods });
const BOARD: KeyContext = { isWritable: true, isEditing: false, order: ['a', 'b'], selected: [], chosen: undefined, tool: 'select', isVoting: false };
const CHOSEN: KeyContext = { ...BOARD, selected: ['a'], chosen: 'STICKY' };

/** Each listed key of the canvas, pressed, does the act its line names (W-12: the list and the keys agree). */
const AGREES: readonly [string, KeyInfo, KeyContext, string][] = [
  ['board.hand.hold', at(' '), BOARD, 'hand.hold'],
  ['board.escape', at('Escape'), CHOSEN, 'escape'],
  ['board.choose.next', at('Tab'), BOARD, 'choose.next'],
  ['board.choose.next', at('Tab', { shift: true }), { ...CHOSEN, selected: ['b'] }, 'choose.next'],
  ['board.choose.all', at('a', { ctrl: true }), BOARD, 'choose.all'],
  ['board.choose.all', at('a', { meta: true }), BOARD, 'choose.all'],
  ['board.duplicate', at('d', { ctrl: true }), CHOSEN, 'duplicate'],
  ['board.lock', at('L', { ctrl: true, shift: true }), CHOSEN, 'lock'],
  ['board.lock', at('L', { meta: true, shift: true }), CHOSEN, 'lock'],
  ['board.history.undo', at('z', { meta: true }), BOARD, 'history.undo'],
  ['board.history.redo', at('z', { meta: true, shift: true }), BOARD, 'history.redo'],
  ['board.history.redo', at('y', { ctrl: true }), BOARD, 'history.redo'],
  ['board.history.redo', at('y', { meta: true }), BOARD, 'history.redo'],
  ['board.edit', at('Enter'), CHOSEN, 'edit'],
  ['board.remove', at('Delete'), CHOSEN, 'remove'],
  ['board.remove', at('Backspace'), CHOSEN, 'remove'],
  ['board.move.step', at('ArrowRight'), CHOSEN, 'move.by'],
  ['board.move.far', at('ArrowDown', { shift: true }), CHOSEN, 'move.by'],
  ['board.view.zoom_in', at('+', { ctrl: true }), BOARD, 'view.zoom_in'],
  ['board.view.zoom_out', at('-', { meta: true }), BOARD, 'view.zoom_out'],
  ['board.view.zoom_reset', at('0', { ctrl: true }), BOARD, 'view.zoom_reset'],
  ['board.view.fit', at('!', { shift: true, code: 'Digit1' }), BOARD, 'view.fit'],
  ['board.view.fit_chosen', at('@', { shift: true, code: 'Digit2' }), CHOSEN, 'view.fit_chosen'],
  ['board.view.pan', at('ArrowUp'), BOARD, 'view.pan'],
  ['board.resize.step', at('ArrowRight', { alt: true }), CHOSEN, 'resize.by'],
  ['board.resize.far', at('ArrowRight', { alt: true, shift: true }), CHOSEN, 'resize.by'],
  ['board.menu.open', at('F10', { shift: true }), CHOSEN, 'menu.open'],
];

for (const [id, press, where, act] of AGREES) {
  test(`keys: ${id} (${press.key}) does ${act}`, () => {
    assert.ok(BOARD_SHORTCUTS.some((each) => each.id === id), `${id} is not listed`);
    assert.equal(keyAct(press, where)?.act.id, act);
  });
}

test('keys: a reader\'s V and H choose the tools the reader\'s dock holds, and no other letter acts (§11.6)', () => {
  const reader = { ...BOARD, isWritable: false };
  const offered = COMMANDS.filter((each) => each.id.startsWith('tool.') && each.applies(host({ writable: false })));
  for (const { tool, key } of DOCK.flatMap((group) => group.tools)) {
    const act = keyAct(at(key.toLowerCase()), reader)?.act;
    if (offered.some((each) => each.id === toolCommand(tool))) assert.deepEqual(act, { id: 'tool.pick', tool }, key);
    else assert.equal(act, undefined, `a reader's ${key} acted`);
  }
});

test('keys: an arrow moves by 10 and with Shift by 50, as the list says', () => {
  assert.deepEqual(keyAct(at('ArrowRight'), CHOSEN)?.act, { id: 'move.by', dx: 10, dy: 0 });
  assert.deepEqual(keyAct(at('ArrowUp', { shift: true }), CHOSEN)?.act, { id: 'move.by', dx: 0, dy: -50 });
});

test('keys: every tool letter listed chooses its tool on the board', () => {
  for (const { tool, key } of DOCK.flatMap((group) => group.tools)) {
    assert.ok(BOARD_SHORTCUTS.some((each) => each.id === `board.${toolCommand(tool)}` && each.drawn[0] === key), tool);
    const act = keyAct(at(key.toLowerCase()), BOARD)?.act;
    // N puts a note at once, as the dock's note tool does from the keyboard.
    if (tool === 'STICKY') assert.equal(act?.id, 'note.put');
    else assert.deepEqual(act, { id: 'tool.pick', tool });
  }
});

test('the palette lists the board\'s acts that apply now whose name holds the words, each with its first key (§11.4)', () => {
  const ran: string[] = [];
  const label = (code: string) => ({ 'app.whiteboards.tool_sticky': 'Sticky note', 'app.whiteboards.zoom_in': 'Zoom in', 'app.whiteboards.undo': 'Undo' } as Record<string, string>)[code] ?? code;
  const acts = offeredActs(host({ canUndo: false }), label);
  assert.ok(acts.some((each) => each.id === 'tool.sticky'));
  assert.ok(!acts.some((each) => each.id === 'history.undo'), 'an act that waits for a reason is listed');
  const rows = boardRows([...acts, { id: 'lock', label: 'Lock in place', keys: ['⌘ Shift L', 'Ctrl Shift L'], aria: 'Meta+Shift+L Control+Shift+L', run: () => ran.push('lock') }], 'LOCK', 'On this whiteboard');
  assert.deepEqual(rows.map((row) => [row.id, row.keys, row.aria, row.group?.heading]), [['lock', ['⌘ Shift L'], 'Meta+Shift+L Control+Shift+L', 'On this whiteboard']]);
  rows[0]?.run('LOCK');
  assert.deepEqual(ran, ['lock']);
  assert.deepEqual(boardRows(acts, 'zoom in', 'x').map((row) => [row.id, row.keys]), [['view.zoom_in', ['⌘ +']]]);
  assert.deepEqual(boardRows(acts, '  ', 'x'), [], 'no words, no rows');
  assert.deepEqual(boardRows([{ id: 'n', label: 'Notiz löschen', run: () => {} }], 'LOSCHEN', 'x').map((row) => row.id), ['n'], 'accents are folded');
});
