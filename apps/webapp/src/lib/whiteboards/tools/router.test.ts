// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { hit, type Element, type Point } from '@hubtask/whiteboard';

import { wheeled } from './hand.ts';
import { IDLE, handleDown, pointerDown, pointerMove, pointerUp, type RouterState } from './router.ts';
import type { Effect, PointerInfo, Tool, World } from './types.ts';

const NOTE: Element = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'One' };
const OTHER: Element = { id: 'n2', kind: 'STICKY', x: 300, y: 0, width: 100, height: 100 };
const FRAME: Element = { id: 'f1', kind: 'FRAME', x: -50, y: -50, width: 800, height: 400 };
const ELEMENTS = [FRAME, NOTE, OTHER];

function world(tool: Tool, extra: Partial<World> = {}): World {
  const byId = new Map(ELEMENTS.map((e) => [e.id, e]));
  return {
    tool, isWritable: true, spaceHeld: false, isGridOn: false, view: { x: 0, y: 0, zoom: 1, width: 800, height: 600 }, selected: [], shown: ELEMENTS,
    hitAt: (p) => hit(ELEMENTS, p, byId), get: (id) => byId.get(id), ...extra,
  };
}
const pointer = (at: Point, extra: Partial<PointerInfo> = {}): PointerInfo => ({ id: 1, type: 'mouse', client: at, at, shift: false, time: 0, ...extra });
const ids = (effects: readonly Effect[]) => effects.map((e) => (e.kind === 'command' ? e.id : e.kind));

test('a press is captured, and select takes what no other tool takes', () => {
  const step = pointerDown(IDLE, pointer({ x: 50, y: 50 }), world('select'));
  assert.deepEqual(ids(step.effects), ['capture', 'select.choose']);
  assert.equal(step.state.gesture?.kind, 'move');
});

test('the hand and the held space bar move the board, by the pointer\'s way divided by the zoom', () => {
  for (const w of [world('HAND'), world('STICKY', { spaceHeld: true })]) {
    const down = pointerDown(IDLE, pointer({ x: 50, y: 50 }), w);
    assert.equal(down.state.gesture?.kind, 'pan');
    const moved = pointerMove(down.state, pointer({ x: 90, y: 30 }), { ...w, view: { ...w.view, zoom: 2 } });
    const view = moved.effects[0]?.kind === 'view' ? moved.effects[0].view : undefined;
    assert.deepEqual([view?.x, view?.y], [-20, 10]);
  }
});

test('a pen draws with select and the hand; a finger does not', () => {
  assert.equal(pointerDown(IDLE, pointer({ x: 50, y: 50 }, { type: 'pen' }), world('HAND')).state.gesture?.kind, 'draw');
  assert.equal(pointerDown(IDLE, pointer({ x: 50, y: 50 }, { type: 'pen' }), world('select')).state.gesture?.kind, 'draw');
  assert.equal(pointerDown(IDLE, pointer({ x: 50, y: 50 }, { type: 'touch' }), world('select')).state.gesture?.kind, 'move');
});

test('a stroke follows the pointer and is put when it lifts; the eraser takes off the strokes it touches', () => {
  let s: RouterState = pointerDown(IDLE, pointer({ x: 500, y: 500 }), world('STROKE')).state;
  s = pointerMove(s, pointer({ x: 510, y: 505 }), world('STROKE')).state;
  const up = pointerUp(s, pointer({ x: 510, y: 505 }), world('STROKE'));
  assert.deepEqual(up.effects.at(-1), { kind: 'command', id: 'strokes.add', args: { points: [{ x: 500, y: 500 }, { x: 510, y: 505 }] } });
  assert.equal(up.state.gesture, undefined);
  const stroke: Element = { id: 's1', kind: 'STROKE', x: 600, y: 600, width: 20, height: 0, points: [0, 0, 20, 0] };
  const locked: Element = { ...stroke, id: 's2', locked: true };
  const erasing = pointerDown(IDLE, pointer({ x: 610, y: 600 }), world('ERASER', { shown: [stroke, locked] }));
  assert.deepEqual(erasing.effects.at(-1), { kind: 'command', id: 'strokes.erase', args: { ids: ['s1'] } });
  assert.equal(pointerDown(IDLE, pointer({ x: 610, y: 600 }), world('ERASER', { isWritable: false })).state.gesture?.kind, 'pan', 'a reader erases nothing');
});

test('the connector tool joins the object pressed to the one let go on, and is used once', () => {
  const down = pointerDown(IDLE, pointer({ x: 50, y: 50 }), world('CONNECTOR'));
  assert.deepEqual(down.state.gesture, { kind: 'connect', from: 'n1', endX: 50, endY: 50 });
  const moved = pointerMove(down.state, pointer({ x: 350, y: 50 }), world('CONNECTOR'));
  assert.deepEqual(moved.state.gesture, { kind: 'connect', from: 'n1', endX: 350, endY: 50 });
  assert.deepEqual(ids(pointerUp(moved.state, pointer({ x: 350, y: 50 }), world('CONNECTOR')).effects), ['release', 'connector.add', 'tool.used']);
  assert.deepEqual(ids(pointerUp(moved.state, pointer({ x: 50, y: 50 }), world('CONNECTOR')).effects), ['release', 'tool.used'], 'an object is not joined to itself');
  assert.equal(pointerDown(IDLE, pointer({ x: 2000, y: 2000 }), world('CONNECTOR')).state.gesture?.kind, 'pan', 'a press on nothing is select\'s');
});

test('an edge handle draws a connector that says it connected; the corner sizes the object', () => {
  const connecting = handleDown(IDLE, pointer({ x: 100, y: 50 }), 'connect', NOTE);
  assert.deepEqual(connecting.effects, [{ kind: 'capture', pointer: 1, isTried: false }]);
  const up = pointerUp(connecting.state, pointer({ x: 350, y: 50 }), world('select'));
  assert.deepEqual(up.effects.at(-1), { kind: 'command', id: 'connector.add', args: { from: 'n1', to: 'n2', announce: true } });
  const sizing = handleDown(IDLE, pointer({ x: 100, y: 100 }), 'resize', NOTE);
  assert.deepEqual(pointerMove(sizing.state, pointer({ x: 10, y: 133.4 }), world('select')).effects, [{ kind: 'command', id: 'resize.to', args: { id: 'n1', width: 24, height: 133 } }]);
  assert.deepEqual(pointerMove(sizing.state, pointer({ x: 131, y: 109 }), world('select', { isGridOn: true })).effects, [{ kind: 'command', id: 'resize.to', args: { id: 'n1', width: 140, height: 100 } }]);
});

test('a placing tool puts its object at the press and keeps the focus; a reader\'s press is select\'s', () => {
  const step = pointerDown(IDLE, pointer({ x: 500, y: 500 }), world('STICKY'));
  assert.deepEqual(step.effects.slice(1), [{ kind: 'keep-focus' }, { kind: 'command', id: 'object.put', args: { kind: 'STICKY', at: { x: 500, y: 500 } } }, { kind: 'command', id: 'tool.used', args: {} }]);
  assert.deepEqual(ids(pointerDown(IDLE, pointer({ x: 500, y: 500 }), world('LINK')).effects), ['capture', 'link.ask', 'tool.used']);
  assert.deepEqual(ids(pointerDown(IDLE, pointer({ x: 500, y: 500 }), world('STICKY', { isWritable: false })).effects), ['capture', 'select.set']);
});

test('the comment tool opens a thread on the object pressed or at the press, for a reader too', () => {
  const reader = world('COMMENT', { isWritable: false });
  assert.deepEqual(pointerDown(IDLE, pointer({ x: 50, y: 50 }), reader).effects.slice(1), [
    { kind: 'command', id: 'select.choose', args: { ids: ['n1'] } }, { kind: 'command', id: 'comment.place', args: { at: undefined } }, { kind: 'command', id: 'tool.used', args: {} },
  ]);
  assert.deepEqual(pointerDown(IDLE, pointer({ x: 2000, y: 9 }), reader).effects.slice(1, 3), [
    { kind: 'command', id: 'select.set', args: { ids: [] } }, { kind: 'command', id: 'comment.place', args: { at: { x: 2000, y: 9 } } },
  ]);
});

test('two fingers that lift still undo, once both are up; moved apart they do nothing', () => {
  const first = pointer({ x: 10, y: 10 }, { id: 1, type: 'touch', time: 0 });
  const second = pointer({ x: 60, y: 10 }, { id: 2, type: 'touch', time: 20 });
  let s = pointerDown(IDLE, first, world('select')).state;
  const two = pointerDown(s, second, world('select'));
  assert.deepEqual([two.state.twoFinger, two.state.gesture, two.effects], [true, undefined, []]);
  s = pointerUp(two.state, { ...first, time: 200 }, world('select')).state;
  assert.equal(s.twoFinger, true, 'one finger still down');
  const last = pointerUp(s, { ...second, time: 250 }, world('select'));
  assert.deepEqual([last.state.twoFinger, ids(last.effects)], [false, ['history.undo']]);
  const apart = pointerUp(pointerUp(two.state, { ...first, time: 100 }, world('select')).state, { ...second, client: { x: 90, y: 40 }, time: 120 }, world('select'));
  assert.deepEqual(apart.effects, [], 'the finger that lifts last moved, so the tap is no tap');
  const slow = pointerUp(pointerUp(two.state, { ...first, time: 500 }, world('select')).state, { ...second, time: 520 }, world('select'));
  assert.deepEqual(slow.effects, [], 'a slow lift is no tap');
});

test('the wheel moves the board, and zooms at the pointer with Ctrl or ⌘', () => {
  const view = { x: 0, y: 0, zoom: 2, width: 800, height: 600 };
  assert.deepEqual(wheeled(view, { x: 0, y: 0 }, { deltaX: 20, deltaY: 40, zooms: false }), { ...view, x: 10, y: 20 });
  assert.equal(wheeled(view, { x: 0, y: 0 }, { deltaX: 0, deltaY: -1, zooms: true }).zoom, 2.2);
});
