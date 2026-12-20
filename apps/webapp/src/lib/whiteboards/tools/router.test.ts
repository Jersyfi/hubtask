// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { hit, type Element, type Point } from '@hubtask/whiteboard';

import { wheeled } from './hand.ts';
import { IDLE, doubleClicked, handleDown, held, longPressed, pointerCancel, pointerDown, pointerMove, pointerUp, type RouterState } from './router.ts';
import { pressedAt, wouldMove } from './select.ts';
import type { Effect, PointerInfo, Tool, World } from './types.ts';

const NOTE: Element = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100, text: 'One' };
const OTHER: Element = { id: 'n2', kind: 'STICKY', x: 300, y: 0, width: 100, height: 100 };
const FRAME: Element = { id: 'f1', kind: 'FRAME', x: -50, y: -50, width: 800, height: 400 };
const ELEMENTS = [FRAME, NOTE, OTHER];

function world(tool: Tool, extra: Partial<World> = {}): World {
  const byId = new Map(ELEMENTS.map((e) => [e.id, e]));
  return {
    tool, isWritable: true, spaceHeld: false, isSnapOn: false, view: { x: 0, y: 0, zoom: 1, width: 800, height: 600 }, selected: [], shown: ELEMENTS,
    hitAt: (p) => hit(ELEMENTS, p, byId), get: (id) => byId.get(id), all: () => ELEMENTS, carried: (ids) => ids, ...extra,
  };
}
const pointer = (at: Point, extra: Partial<PointerInfo> = {}): PointerInfo => ({ id: 1, type: 'mouse', client: at, screen: at, at, shift: false, ctrl: false, alt: false, button: 0, buttons: 1, time: 0, ...extra });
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

test('a pen draws with select and the hand; a finger presses, and moves only after the hold', () => {
  assert.equal(pointerDown(IDLE, pointer({ x: 50, y: 50 }, { type: 'pen' }), world('HAND')).state.gesture?.kind, 'draw');
  assert.equal(pointerDown(IDLE, pointer({ x: 50, y: 50 }, { type: 'pen' }), world('select')).state.gesture?.kind, 'draw');
  assert.equal(pointerDown(IDLE, pointer({ x: 50, y: 50 }, { type: 'touch' }), world('select')).state.gesture?.kind, 'press');
});

test('a stroke follows the pointer and is put when it lifts; the eraser takes off the strokes it touches', () => {
  let s: RouterState = pointerDown(IDLE, pointer({ x: 500, y: 500 }), world('STROKE')).state;
  s = pointerMove(s, pointer({ x: 510, y: 505 }), world('STROKE')).state;
  const up = pointerUp(s, pointer({ x: 510, y: 505 }), world('STROKE'));
  assert.deepEqual(up.effects.at(-1), { kind: 'command', id: 'strokes.add', args: { points: [{ x: 500, y: 500 }, { x: 505, y: 502.5 }, { x: 510, y: 505 }] } });
  assert.equal(up.state.gesture, undefined);
  const stroke: Element = { id: 's1', kind: 'STROKE', x: 600, y: 600, width: 20, height: 0, points: [0, 0, 20, 0] };
  const locked: Element = { ...stroke, id: 's2', locked: true };
  const erasing = pointerDown(IDLE, pointer({ x: 610, y: 600 }), world('ERASER', { shown: [stroke, locked] }));
  assert.deepEqual(erasing.state.gesture, { kind: 'erase', held: ['s1'] }, 'the eraser does not hold the unlocked stroke it touches');
  assert.equal(pointerDown(IDLE, pointer({ x: 610, y: 600 }), world('ERASER', { isWritable: false })).state.gesture?.kind, 'box', 'a reader erases nothing');
});

test('a stroke takes the browser\'s in-between points, each drawn point the mean of the last three, and ends where the pointer did (§17.1)', () => {
  const down = pointerDown(IDLE, pointer({ x: 0, y: 0 }), world('STROKE'));
  const moved = pointerMove(down.state, pointer({ x: 9, y: 0 }, { between: [{ x: 3, y: 0 }, { x: 6, y: 0 }] }), world('STROKE'));
  const g = moved.state.gesture;
  assert.deepEqual(g?.kind === 'draw' ? g.points.map((p) => p.x) : [], [0, 1.5, 3, 6], 'the in-between points are not taken, or not smoothed');
  assert.deepEqual(pointerUp(moved.state, pointer({ x: 9, y: 0 }), world('STROKE')).effects.at(-1), { kind: 'command', id: 'strokes.add', args: { points: [{ x: 0, y: 0 }, { x: 1.5, y: 0 }, { x: 3, y: 0 }, { x: 6, y: 0 }, { x: 9, y: 0 }] } });
});

test('with Shift the pen and the marker draw the straight line from the stroke\'s first point in steps of 15°; let go, the stroke goes on freehand (UC-CNV-01/30)', () => {
  const degrees = (a: Point, b: Point) => Math.round((Math.atan2(b.y - a.y, b.x - a.x) * 180) / Math.PI);
  for (const tool of ['STROKE', 'HIGHLIGHTER'] as const) {
    let s = pointerDown(IDLE, pointer({ x: 0, y: 0 }), world(tool)).state;
    s = pointerMove(s, pointer({ x: 30, y: 40 }), world(tool)).state;
    s = pointerMove(s, pointer({ x: 86.6, y: 48 }, { shift: true }), world(tool)).state;
    const straight = s.gesture?.kind === 'draw' ? s.gesture.points : [];
    assert.equal(straight.length, 2, `${tool}: the freehand points stay beside the straight line`);
    assert.equal(degrees(straight[0] as Point, straight[1] as Point), 30, `${tool}: 29° is not drawn at 30°`);
    const shifted = pointerUp(s, pointer({ x: 86.6, y: 48 }, { shift: true }), world(tool)).effects.at(-1);
    assert.deepEqual(shifted?.kind === 'command' && shifted.id === 'strokes.add' ? shifted.args.points.length : 0, 2, `${tool}: the straight line does not leave as two points`);
    s = pointerMove(s, pointer({ x: 120, y: 60 }), world(tool)).state;
    const freehand = s.gesture?.kind === 'draw' ? s.gesture.points : [];
    assert.deepEqual(freehand.slice(0, 2), straight, `${tool}: letting Shift go does not go on from the line's end`);
    assert.equal(freehand.length, 3);
  }
});

test('the eraser holds what it crosses, takes it off when the press ends as one command and says how many; a cancel lets it go (UC-CNV-01/31)', () => {
  const at = (id: string, y: number): Element => ({ id, kind: 'STROKE', x: 600, y, width: 20, height: 0, points: [0, 0, 20, 0] });
  const shown = [at('s1', 600), at('s2', 700), { ...at('s3', 650), locked: true }];
  const w = world('ERASER', { shown });
  const down = pointerDown(IDLE, pointer({ x: 610, y: 600 }), w);
  assert.deepEqual(ids(down.effects), ['capture'], 'the eraser takes a stroke off at the press');
  const moved = pointerMove(down.state, pointer({ x: 610, y: 700 }, { between: [{ x: 610, y: 650 }] }), w);
  assert.deepEqual(moved.effects, [], 'the eraser takes strokes off while it moves');
  assert.deepEqual(moved.state.gesture, { kind: 'erase', held: ['s1', 's2'] }, 'what the eraser crossed is not held, or a locked stroke is');
  assert.deepEqual(pointerUp(moved.state, pointer({ x: 610, y: 700 }), w).effects, [
    { kind: 'release', pointer: 1, isTried: true },
    { kind: 'command', id: 'strokes.erase', args: { ids: ['s1', 's2'] } },
    { kind: 'announce', code: 'app.whiteboards.erased', params: { count: '2' } },
  ]);
  const cancelled = pointerCancel(moved.state, 1);
  assert.deepEqual([cancelled.state.gesture, cancelled.effects], [undefined, []], 'a cancelled press takes strokes off');
  const empty = pointerDown(IDLE, pointer({ x: 100, y: 900 }), w);
  assert.deepEqual(ids(pointerUp(empty.state, pointer({ x: 100, y: 900 }), w).effects), ['release'], 'a press that held nothing does or says something');
});

test('a pen\'s eraser end erases whatever tool is chosen, for a writer; a reader\'s does nothing new (UC-CNV-01/31)', () => {
  const stroke: Element = { id: 's1', kind: 'STROKE', x: 600, y: 600, width: 20, height: 0, points: [0, 0, 20, 0] };
  const eraserEnd = pointer({ x: 610, y: 600 }, { type: 'pen', buttons: 32 });
  for (const tool of ['STICKY', 'select', 'HAND', 'CONNECTOR', 'STROKE', 'COMMENT'] as const) {
    assert.deepEqual(pointerDown(IDLE, eraserEnd, world(tool, { shown: [stroke] })).state.gesture, { kind: 'erase', held: ['s1'] }, `the eraser end does not erase under ${tool}`);
  }
  assert.notEqual(pointerDown(IDLE, eraserEnd, world('STICKY', { shown: [stroke], isWritable: false })).state.gesture?.kind, 'erase', 'a reader\'s eraser end erases');
  assert.equal(pointerDown(IDLE, { ...eraserEnd, type: 'mouse' }, world('select', { shown: [stroke] })).state.gesture?.kind, 'box', 'a mouse with a fifth button erases');
});

test('a finger is ignored while a pen is down, and only then (§17.1)', () => {
  const w = world('select');
  const pen = (at: Point) => pointer(at, { id: 1, type: 'pen' });
  const finger = (at: Point, id = 2) => pointer(at, { id, type: 'touch' });
  let s = pointerDown(IDLE, pen({ x: 500, y: 500 }), w).state;
  const palm = pointerDown(s, finger({ x: 700, y: 520 }), w);
  assert.deepEqual(palm, { state: s, effects: [] }, 'a palm on the board starts a gesture while the pen draws');
  s = pointerMove(s, pen({ x: 520, y: 500 }), w).state;
  assert.deepEqual(pointerMove(s, finger({ x: 720, y: 530 }), w).state, s, 'a palm\'s move draws');
  assert.deepEqual(pointerUp(s, finger({ x: 720, y: 530 }), w), { state: s, effects: [] }, 'a palm let go ends the pen\'s stroke');
  assert.deepEqual(pointerCancel(s, 2), { state: s, effects: [] }, 'a palm the browser took back ends the pen\'s stroke');
  const up = pointerUp(s, pen({ x: 520, y: 500 }), w);
  assert.equal(ids(up.effects).at(-1), 'strokes.add');
  assert.equal(pointerDown(up.state, finger({ x: 50, y: 50 }, 3), w).state.gesture?.kind, 'press', 'a finger does not count again once the pen is up');
  const cancelled = pointerCancel(pointerDown(IDLE, pen({ x: 500, y: 500 }), w).state, 1);
  assert.equal(pointerDown(cancelled.state, finger({ x: 50, y: 50 }, 3), w).state.gesture?.kind, 'press', 'a finger does not count again once the pen was taken back');
});

test('a palm that lands before the pen is a palm too: its cancel keeps the stroke, and after its lift one finger presses (§17.1)', () => {
  const w = world('select');
  const pen = (at: Point) => pointer(at, { id: 1, type: 'pen' });
  const finger = (at: Point, id = 2) => pointer(at, { id, type: 'touch' });
  let s = pointerDown(IDLE, finger({ x: 700, y: 520 }), w).state;
  s = pointerDown(s, pen({ x: 500, y: 500 }), w).state;
  s = pointerMove(s, pen({ x: 520, y: 500 }), w).state;
  assert.equal(pointerCancel(s, 2).state.gesture?.kind, 'draw', 'a palm the browser took back drops the pen\'s stroke');
  s = pointerUp(s, finger({ x: 700, y: 520 }), w).state;
  const up = pointerUp(s, pen({ x: 520, y: 500 }), w);
  assert.equal(ids(up.effects).at(-1), 'strokes.add');
  const next = pointerDown(up.state, finger({ x: 50, y: 50 }, 3), w).state;
  assert.equal(next.gesture?.kind, 'press', 'a finger after the palm\'s lift starts a pinch from the palm\'s place');
});

test('the line tool joins the object pressed to the one let go on, draws free ends on the empty board, and is used once (§6.5)', () => {
  const down = pointerDown(IDLE, pointer({ x: 50, y: 50 }), world('CONNECTOR'));
  assert.deepEqual(down.state.gesture, { kind: 'connect', from: 'n1', fromAt: { x: 50, y: 50 }, endX: 50, endY: 50, startX: 50, startY: 50 });
  const moved = pointerMove(down.state, pointer({ x: 350, y: 50 }), world('CONNECTOR'));
  assert.deepEqual(moved.state.gesture, { kind: 'connect', from: 'n1', fromAt: { x: 50, y: 50 }, endX: 350, endY: 50, startX: 50, startY: 50, target: 'n2', toSide: undefined });
  assert.deepEqual(pointerUp(moved.state, pointer({ x: 350, y: 50 }), world('CONNECTOR')).effects.slice(1), [
    { kind: 'command', id: 'connector.add', args: { from: 'n1', fromSide: null, fromAt: { x: 50, y: 50 }, to: 'n2', toSide: null, toAt: { x: 350, y: 50 }, announce: false } },
    { kind: 'command', id: 'tool.used', args: {} },
  ]);
  const back = pointerMove(moved.state, pointer({ x: 60, y: 50 }), world('CONNECTOR'));
  assert.equal(back.state.gesture?.kind === 'connect' && back.state.gesture.target, undefined, 'an object is not joined to itself');
  const free = pointerDown(IDLE, pointer({ x: 2000, y: 2000 }), world('CONNECTOR'));
  assert.equal(free.state.gesture?.kind === 'connect' && free.state.gesture.from, undefined, 'a press on nothing starts a free line');
  const drawn = pointerMove(free.state, pointer({ x: 2300, y: 2100 }), world('CONNECTOR'));
  assert.deepEqual(pointerUp(drawn.state, pointer({ x: 2300, y: 2100 }), world('CONNECTOR')).effects[1], {
    kind: 'command', id: 'connector.add', args: { from: null, fromSide: null, fromAt: { x: 2000, y: 2000 }, to: null, toSide: null, toAt: { x: 2300, y: 2100 }, announce: false },
  });
  assert.deepEqual(ids(pointerUp(free.state, pointer({ x: 2001, y: 2000 }), world('CONNECTOR')).effects), ['release'], 'a click draws nothing and keeps the tool');
  // A line may start on a locked object, which it does not change (§5.4).
  assert.deepEqual(ids(pointerDown(IDLE, pointer({ x: 50, y: 50 }), world('CONNECTOR', { get: () => undefined, hitAt: () => ({ ...NOTE, locked: true }) })).effects), ['capture']);
});

test('a quick handle draws a connector from its side, puts the neighbour when let go still, and asks what to put on the empty board (§5.8); a grip sizes', () => {
  const connecting = handleDown(IDLE, pointer({ x: 100, y: 50 }), 'quick-e', [NOTE]);
  assert.deepEqual(connecting.effects, [{ kind: 'capture', pointer: 1, isTried: false }]);
  const toOther = pointerMove(connecting.state, pointer({ x: 350, y: 50 }), world('select'));
  const up = pointerUp(toOther.state, pointer({ x: 350, y: 50 }), world('select'));
  assert.deepEqual(up.effects.at(-1), { kind: 'command', id: 'connector.add', args: { from: 'n1', fromSide: 'RIGHT', fromAt: { x: 100, y: 50 }, to: 'n2', toSide: null, toAt: { x: 350, y: 50 }, announce: true } });
  assert.deepEqual(pointerUp(connecting.state, pointer({ x: 102, y: 51 }), world('select')).effects.at(-1), { kind: 'command', id: 'neighbour.put', args: { of: 'n1', side: 'e' } });
  const toEmpty = pointerMove(connecting.state, pointer({ x: 250, y: 500 }), world('select'));
  assert.deepEqual(pointerUp(toEmpty.state, pointer({ x: 250, y: 500 }), world('select')).effects.at(-1), {
    kind: 'command', id: 'drop.menu', args: { from: 'n1', fromSide: 'RIGHT', at: { x: 250, y: 500 }, client: { x: 250, y: 500 } },
  });
  const sizing = handleDown(IDLE, pointer({ x: 100, y: 100 }), 'se', [NOTE]);
  // A corner scales a note and its words by one factor, the larger of the two (§4.4, W-9).
  assert.deepEqual(pointerMove(sizing.state, pointer({ x: 10, y: 133.4 }), world('select')).effects, [{ kind: 'command', id: 'resize.boxes', args: { boxes: [{ id: 'n1', x: 0, y: 0, width: 133, height: 133, text_size: 19 }] } }]);
  assert.deepEqual(pointerMove(sizing.state, pointer({ x: 131, y: 109 }), world('select', { isSnapOn: true })).effects, [{ kind: 'command', id: 'resize.boxes', args: { boxes: [{ id: 'n1', x: 0, y: 0, width: 140, height: 140, text_size: 20 }] } }]);
  // The top start grip holds the bottom end corner.
  const fromNw = handleDown(IDLE, pointer({ x: 0, y: 0 }), 'nw', [NOTE]);
  assert.deepEqual(pointerMove(fromNw.state, pointer({ x: -50, y: 20 }), world('select')).effects, [{ kind: 'command', id: 'resize.boxes', args: { boxes: [{ id: 'n1', x: -50, y: -50, width: 150, height: 150, text_size: 21 }] } }]);
  // A side changes the width alone; the words keep their size.
  const fromE = handleDown(IDLE, pointer({ x: 100, y: 50 }), 'e', [NOTE]);
  assert.deepEqual(pointerMove(fromE.state, pointer({ x: 160, y: 80 }), world('select')).effects, [{ kind: 'command', id: 'resize.boxes', args: { boxes: [{ id: 'n1', x: 0, y: 0, width: 160, height: 100 }] } }]);
  // The size stops at 144, and the box with it.
  const huge = pointerMove(sizing.state, pointer({ x: 5000, y: 5000 }), world('select')).effects[0];
  assert.ok(huge?.kind === 'command' && huge.id === 'resize.boxes');
  assert.deepEqual((huge.args as { boxes: unknown[] }).boxes[0], { id: 'n1', x: 0, y: 0, width: Math.round(100 * 144 / 14), height: Math.round(100 * 144 / 14), text_size: 144 });
});

test('a grip sizes several together from the common opposite side; a locked one stays (§5.2, W-10)', () => {
  // NOTE 0–100 and OTHER 300–400: their common box is 0–400 wide, its end side doubled to 800.
  const sizing = handleDown(IDLE, pointer({ x: 400, y: 50 }), 'e', [NOTE, OTHER, { ...FRAME, locked: true }]);
  assert.deepEqual(pointerMove(sizing.state, pointer({ x: 800, y: 70 }), world('select')).effects, [{ kind: 'command', id: 'resize.boxes', args: { boxes: [
    { id: 'n1', x: 0, y: 0, width: 200, height: 100 },
    { id: 'n2', x: 600, y: 0, width: 200, height: 100 },
  ] } }]);
  assert.deepEqual(handleDown(IDLE, pointer({ x: 0, y: 0 }), 'se', [{ ...NOTE, locked: true }]).effects, [], 'a locked object is sized');
});

test('a grip sizes a stroke as a box and scales its points with it (scene select, a pen stroke)', () => {
  const STROKE = { id: 's1', kind: 'STROKE' as const, x: 0, y: 0, width: 200, height: 100, points: [0, 0, 100, 100, 200, 50] };
  const sizing = handleDown(IDLE, pointer({ x: 200, y: 100 }), 'se', [STROKE]);
  assert.deepEqual(pointerMove(sizing.state, pointer({ x: 100, y: 200 }), world('select')).effects, [{ kind: 'command', id: 'resize.boxes', args: { boxes: [
    { id: 's1', x: 0, y: 0, width: 100, height: 200, points: [0, 0, 50, 200, 100, 100] },
  ] } }]);
});

test('a placing tool puts its object, or asks a web link\'s address, at the press and keeps the focus; a reader\'s press is select\'s', () => {
  const step = pointerDown(IDLE, pointer({ x: 500, y: 500 }), world('STICKY'));
  assert.deepEqual(step.effects.slice(1), [{ kind: 'keep-focus' }, { kind: 'command', id: 'object.put', args: { kind: 'STICKY', at: { x: 500, y: 500 } } }, { kind: 'command', id: 'tool.used', args: {} }]);
  assert.deepEqual(pointerDown(IDLE, pointer({ x: 500, y: 500 }), world('LINK')).effects, [
    { kind: 'capture', pointer: 1, isTried: true }, { kind: 'keep-focus' },
    { kind: 'command', id: 'link.ask', args: { at: { x: 500, y: 500 } } }, { kind: 'command', id: 'tool.used', args: {} },
  ]);
  assert.deepEqual(ids(pointerDown(IDLE, pointer({ x: 500, y: 500 }), world('STICKY', { isWritable: false })).effects), ['capture']);
  assert.equal(pointerDown(IDLE, pointer({ x: 500, y: 500 }), world('STICKY', { isWritable: false })).state.gesture?.kind, 'box');
});

test('the comment tool opens a thread on the object pressed or at the press, for a reader too', () => {
  const reader = world('COMMENT', { isWritable: false });
  assert.deepEqual(pointerDown(IDLE, pointer({ x: 50, y: 50 }), reader).effects.slice(1), [
    { kind: 'keep-focus' },
    { kind: 'command', id: 'select.choose', args: { ids: ['n1'] } }, { kind: 'command', id: 'comment.place', args: { at: undefined, on: 'n1' } }, { kind: 'command', id: 'tool.used', args: {} },
  ]);
  assert.deepEqual(pointerDown(IDLE, pointer({ x: 2000, y: 9 }), reader).effects.slice(2, 4), [
    { kind: 'command', id: 'select.set', args: { ids: [] } }, { kind: 'command', id: 'comment.place', args: { at: { x: 2000, y: 9 }, on: undefined } },
  ]);
});

test('two fingers that lift still undo, once both are up; moved apart they do nothing', () => {
  const first = pointer({ x: 10, y: 10 }, { id: 1, type: 'touch', time: 0 });
  const second = pointer({ x: 60, y: 10 }, { id: 2, type: 'touch', time: 20 });
  let s = pointerDown(IDLE, first, world('select')).state;
  const two = pointerDown(s, second, world('select'));
  assert.deepEqual([two.state.twoFinger, two.state.gesture?.kind, two.effects], [true, 'pinch', []]);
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

const touch = (at: Point, id = 1, time = 0) => pointer(at, { id, type: 'touch', time });

test('two fingers zoom by their distance and keep the board point under their midpoint; a third is ignored', () => {
  let s = pointerDown(IDLE, touch({ x: 100, y: 100 }), world('STROKE')).state;
  s = pointerDown(s, touch({ x: 200, y: 100 }, 2), world('STROKE')).state;
  assert.equal(s.gesture?.kind, 'pinch', 'a stroke begun gives way to the pinch');
  assert.equal(pointerDown(s, touch({ x: 400, y: 400 }, 3), world('STROKE')).state, s);
  const step = pointerMove(s, touch({ x: 250, y: 150 }, 2), world('STROKE'));
  const view = step.effects[0]?.kind === 'view' ? step.effects[0].view : undefined;
  // Distance 100 → 158.1: the zoom grows by that; the start midpoint (150, 100) stands under the new one (175, 125).
  assert.ok(view && Math.abs(view.zoom - Math.hypot(150, 50) / 100) < 1e-9, `zoom ${view?.zoom}`);
  assert.ok(view && Math.abs(view.x + 175 / view.zoom - 150) < 1e-9 && Math.abs(view.y + 125 / view.zoom - 100) < 1e-9, 'the midpoint\'s board point moved');
  const one = pointerUp(step.state, touch({ x: 250, y: 150 }, 2, 600), world('STROKE')).state;
  assert.deepEqual([one.gesture, pointerMove(one, touch({ x: 300, y: 300 }), world('STROKE')).effects], [undefined, []], 'the finger left starts nothing');
});

test('a third finger down and up leaves the pinch running (§5.3)', () => {
  let s = pointerDown(IDLE, touch({ x: 100, y: 100 }), world('select')).state;
  s = pointerDown(s, touch({ x: 200, y: 100 }, 2), world('select')).state;
  s = pointerDown(s, touch({ x: 400, y: 400 }, 3), world('select')).state;
  for (const lift of [pointerUp(s, touch({ x: 400, y: 400 }, 3, 100), world('select')).state, pointerCancel(s, 3).state]) {
    assert.equal(lift.gesture?.kind, 'pinch', 'the third finger ended the pinch');
    const step = pointerMove(lift, touch({ x: 250, y: 100 }, 2), world('select'));
    assert.equal(step.effects[0]?.kind, 'view', 'the two fingers left no longer move the board');
  }
});

test('a long press on the empty board starts the box there; a drag first moves the board', () => {
  let s = pointerDown(IDLE, touch({ x: 900, y: 900 }), world('select')).state;
  const boxing = longPressed(s, world('select'));
  assert.deepEqual([boxing.state.gesture?.kind, ids(boxing.effects)], ['box', ['announce']]);
  const grown = pointerMove(boxing.state, touch({ x: 1000, y: 1000 }), world('select'));
  assert.deepEqual(grown.state.gesture?.kind === 'box' && grown.state.gesture.to, { x: 1000, y: 1000 });
  s = pointerMove(s, touch({ x: 910, y: 900 }), world('select')).state;
  assert.deepEqual(ids(longPressed(s, world('select')).effects), [], 'moved more than 4 px, it is a pan');
});

test('a finger on an object moves the board until the hold, then the object; a long press opens its menu', () => {
  const s = pointerDown(IDLE, touch({ x: 50, y: 50 }), world('select')).state;
  const panning = pointerMove(s, touch({ x: 80, y: 50 }), world('select'));
  assert.deepEqual([panning.state.gesture?.kind, ids(panning.effects)], ['pan', ['view']]);
  const moving = pointerMove(held(s), touch({ x: 80, y: 50 }), world('select', { selected: ['n1'] }));
  assert.deepEqual([moving.state.gesture?.kind, ids(moving.effects)], ['move', ['move.by']]);
  assert.deepEqual(longPressed(s, world('select')).effects, [{ kind: 'menu', at: { x: 50, y: 50 }, target: 'n1' }]);
});

test('the middle button moves the board with any tool; the secondary button chooses what it presses', () => {
  assert.equal(pointerDown(IDLE, pointer({ x: 50, y: 50 }, { button: 1 }), world('STICKY')).state.gesture?.kind, 'pan');
  const right = pointerDown(IDLE, pointer({ x: 50, y: 50 }, { button: 2 }), world('select'));
  assert.deepEqual([right.state.gesture, ids(right.effects)], [undefined, ['select.choose']]);
});

test('the mouse drags a selection box on the empty board and chooses on release (W-11)', () => {
  let s = pointerDown(IDLE, pointer({ x: 290, y: -10 }), world('select')).state;
  s = pointerMove(s, pointer({ x: 450, y: 150 }), world('select')).state;
  assert.deepEqual(s.gesture, { kind: 'box', from: { x: 290, y: -10 }, to: { x: 450, y: 150 }, base: [] });
  assert.deepEqual(pointerUp(s, pointer({ x: 450, y: 150 }), world('select')).effects.slice(1, 2), [{ kind: 'command', id: 'select.choose', args: { ids: ['n2'] } }]);
});

test('a cancelled pointer ends the gesture where it stands and drops what it drew', () => {
  for (const tool of ['select', 'STROKE'] as const) {
    const s = pointerDown(IDLE, pointer({ x: 500, y: 500 }), world(tool)).state;
    assert.ok(s.gesture);
    const cancelled = pointerCancel(s, 1);
    assert.deepEqual([cancelled.state.gesture, cancelled.effects], [undefined, []], `${tool}: nothing is put`);
  }
});

test('Alt and a drag put a copy of the choice and move the copy; Alt and a click put nothing (§5.3)', () => {
  const w = world('select', { selected: ['n1'] });
  const down = pointerDown(IDLE, pointer({ x: 50, y: 50 }, { alt: true }), w);
  assert.equal(down.state.gesture?.kind === 'move' && down.state.gesture.copies, true);
  assert.deepEqual(ids(down.effects), ['capture'], 'the press alone puts a copy');
  assert.deepEqual(ids(pointerUp(down.state, pointer({ x: 50, y: 50 }, { alt: true }), w).effects), ['release'], 'a click with Alt put a copy');
  const near = pointerMove(down.state, pointer({ x: 52, y: 51 }, { alt: true }), w);
  assert.deepEqual(near.effects, [], 'a move within the still reach put a copy');
  const away = pointerMove(down.state, pointer({ x: 80, y: 50 }, { alt: true }), w);
  assert.deepEqual(away.effects, [{ kind: 'command', id: 'choice.copy', args: { ids: ['n1'] } }]);
  assert.equal(away.state.gesture?.kind === 'move' && away.state.gesture.copies, undefined, 'the copy is put once');
  assert.equal(pointerDown(IDLE, pointer({ x: 50, y: 50 }, { alt: true }), world('select', { isWritable: false })).state.gesture, undefined, 'a reader copies');
});

test('a double click on the empty board puts a note there; on an object it edits it or opens its file (§5.3, S-12)', () => {
  assert.deepEqual(doubleClicked(pointer({ x: 2000, y: 2000 }), world('select')), [{ kind: 'command', id: 'object.put', args: { kind: 'STICKY', at: { x: 2000, y: 2000 } } }]);
  // A frame's empty body is the empty board; its name is the frame.
  assert.deepEqual(doubleClicked(pointer({ x: 200, y: 300 }), world('select')), [{ kind: 'command', id: 'object.put', args: { kind: 'STICKY', at: { x: 200, y: 300 } } }]);
  assert.deepEqual(doubleClicked(pointer({ x: 200, y: -60 }), world('select')), [{ kind: 'command', id: 'object.edit', args: { id: 'f1' } }]);
  assert.deepEqual(doubleClicked(pointer({ x: 50, y: 50 }), world('select')), [{ kind: 'command', id: 'object.edit', args: { id: 'n1' } }]);
  assert.deepEqual(doubleClicked(pointer({ x: 2000, y: 2000 }), world('select', { isWritable: false })), [], 'a reader put a note');
  assert.deepEqual(doubleClicked(pointer({ x: 2000, y: 2000 }), world('STROKE')), [], 'a pen put a note');
});

test('a double click on each kind: a file and a picture open the viewer, a card what it names, every other object its words (§5.3)', () => {
  const kinds: readonly [Element, Effect[]][] = [
    [{ id: 'd1', kind: 'FILE', x: 0, y: 0, width: 100, height: 100, media_id: 'm1' }, [{ kind: 'command', id: 'file.open', args: { mediaId: 'm1' } }]],
    [{ id: 'p1', kind: 'IMAGE', x: 0, y: 0, width: 100, height: 100, media_id: 'm2' }, [{ kind: 'command', id: 'file.open', args: { mediaId: 'm2' } }]],
    [{ id: 'd2', kind: 'FILE', x: 0, y: 0, width: 100, height: 100 }, []],
    [{ id: 'c1', kind: 'CARD', x: 0, y: 0, width: 100, height: 100 }, [{ kind: 'command', id: 'card.open', args: { id: 'c1' } }]],
    [{ id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100 }, [{ kind: 'command', id: 'object.edit', args: { id: 'n1' } }]],
    [{ id: 's1', kind: 'SHAPE', x: 0, y: 0, width: 100, height: 100 }, [{ kind: 'command', id: 'object.edit', args: { id: 's1' } }]],
    [{ id: 't1', kind: 'TEXT', x: 0, y: 0, width: 100, height: 100 }, [{ kind: 'command', id: 'object.edit', args: { id: 't1' } }]],
  ];
  for (const [element, effects] of kinds) {
    // The object is drawn from the saved scene and the live document holds nothing yet: `get` finds nothing.
    const drawn = world('select', { shown: [element], hitAt: (p) => hit([element], p, new Map([[element.id, element]])), get: () => undefined, all: () => [element] });
    assert.deepEqual(doubleClicked(pointer({ x: 50, y: 50 }), drawn), effects, element.kind);
    assert.deepEqual(doubleClicked(pointer({ x: 50, y: 50 }), { ...drawn, isWritable: false }), effects, `a reader's ${element.kind}`);
  }
});

test('a mouse press on an object moves it only past 4 screen px; a click that jitters moves nothing (§2.5)', () => {
  const w = world('select', { selected: ['n1'], view: { x: 0, y: 0, zoom: 2, width: 800, height: 600 } });
  const down = pointerDown(IDLE, pointer({ x: 50, y: 50 }), w);
  // At zoom 2 a board step of 1.5 is 3 screen px: still a click.
  const jitter = pointerMove(down.state, pointer({ x: 51.5, y: 50 }), w);
  assert.deepEqual(ids(jitter.effects), [], 'a jitter of 3 px moved the object');
  assert.deepEqual(ids(pointerUp(jitter.state, pointer({ x: 51.5, y: 50 }), w).effects), ['release']);
  const drag = pointerMove(down.state, pointer({ x: 53, y: 50 }), w);
  assert.deepEqual(ids(drag.effects), ['move.by'], 'a drag of 6 px did not move the object');
  const back = pointerMove(drag.state, pointer({ x: 51, y: 50 }), w);
  assert.deepEqual(ids(back.effects), ['move.by'], 'once moving, a step back within 4 px stopped the move');
});

test('a drag on a locked object, a frame by its name included, moves nothing and is refused (W-10, §5.4)', () => {
  const lockedFrame: Element = { ...FRAME, locked: true };
  const lockedNote: Element = { ...NOTE, locked: true };
  const byId = new Map([lockedFrame, lockedNote, OTHER].map((e) => [e.id, e]));
  const w = world('select', { shown: [lockedFrame, lockedNote, OTHER], get: (id) => byId.get(id), hitAt: () => undefined, selected: ['f1'], carried: (each) => [...each, 'n2'] });
  const onName = pointerDown(IDLE, pointer({ x: 10, y: -60 }), w);
  assert.equal(onName.state.gesture?.kind, 'move');
  const dragged = pointerMove(onName.state, pointer({ x: 70, y: -60 }), w);
  assert.deepEqual(ids(dragged.effects), ['locked.refused']);
  assert.equal(dragged.state.gesture, undefined, 'the drag goes on');
  assert.deepEqual(ids(pointerMove(dragged.state, pointer({ x: 130, y: -60 }), w).effects), [], 'a later move sends anything');
  // A finger held on a locked note and then dragged.
  const wn = world('select', { shown: [lockedNote, OTHER], get: (id) => byId.get(id), hitAt: () => lockedNote, selected: ['n1'] });
  const pressed = held(pointerDown(IDLE, pointer({ x: 50, y: 50 }, { type: 'touch' }), wn).state);
  assert.deepEqual(ids(pointerMove(pressed, pointer({ x: 90, y: 50 }, { type: 'touch' }), wn).effects), ['locked.refused']);
});

test('a finger on a frame\'s name pans when it drags at once, and moves the frame with what it holds after a hold of 300 ms (§5.3)', () => {
  const touch = (at: Point) => pointer(at, { type: 'touch' });
  const w = world('select', { hitAt: () => undefined, selected: ['f1'], carried: (each) => [...each, 'n1'] });
  const down = pointerDown(IDLE, touch({ x: 10, y: -60 }), w);
  assert.equal(down.state.gesture?.kind, 'press');
  assert.deepEqual(ids(pointerMove(down.state, touch({ x: 60, y: -60 }), w).effects), ['view'], 'a drag at once did not pan');
  const moved = pointerMove(held(down.state), touch({ x: 60, y: -60 }), w);
  assert.deepEqual(moved.effects.find((e) => e.kind === 'command'), { kind: 'command', id: 'move.by', args: { ids: ['f1', 'n1'], dx: 50, dy: 0 } });
});

test('D-30: a finger held on an object and dragged while the board takes no change says it waits and moves the board; a plain drag, a locked object and a connector say nothing', () => {
  const touch = (at: Point) => pointer(at, { type: 'touch' });
  const waiting = world('select', { isWritable: false, hitAt: () => NOTE, selected: ['n1'] });
  const held_ = held(pointerDown(IDLE, touch({ x: 50, y: 50 }), waiting).state);
  const dragged = pointerMove(held_, touch({ x: 90, y: 50 }), waiting);
  assert.deepEqual(ids(dragged.effects), ['waiting.refused', 'view'], 'a held drag while connecting falls through to a pan with no sign');
  assert.equal(dragged.state.gesture?.kind, 'pan');
  assert.deepEqual(ids(pointerMove(dragged.state, touch({ x: 120, y: 50 }), waiting).effects), ['view'], 'the wait is said again at each step');
  // A plain drag on an object moves the board by design: nothing is refused.
  const plain = pointerMove(pointerDown(IDLE, touch({ x: 50, y: 50 }), waiting).state, touch({ x: 90, y: 50 }), waiting);
  assert.deepEqual(ids(plain.effects), ['view']);
  // What would not move once connected is not said to wait.
  const lockedNote: Element = { ...NOTE, locked: true };
  const line: Element = { id: 'c1', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0, from: 'n1', to: 'n2' };
  for (const target of [lockedNote, line]) {
    const w = world('select', { isWritable: false, hitAt: () => target, get: (id) => (id === target.id ? target : undefined), selected: [target.id] });
    const step = pointerMove(held(pointerDown(IDLE, touch({ x: 50, y: 50 }), w).state), touch({ x: 90, y: 50 }), w);
    assert.deepEqual(ids(step.effects), ['view'], `a held drag on a ${target.kind} that would not move says the board waits`);
  }
});

test('D-30: what a mouse press would drag is the object pressed, a frame by its name or edge; a locked object and a connector between two objects would not move', () => {
  const w = world('select', { isWritable: false });
  assert.equal(pressedAt({ x: 50, y: 50 }, w)?.id, 'n1');
  assert.equal(pressedAt({ x: 10, y: -60 }, w)?.id, 'f1', 'a frame\'s name is not what is pressed');
  assert.equal(pressedAt({ x: 200, y: 200 }, w), undefined, 'a frame\'s body is what is pressed');
  assert.equal(wouldMove(NOTE, w), true);
  assert.equal(wouldMove({ ...NOTE, locked: true }, w), false, 'a locked note would move');
  assert.equal(wouldMove({ id: 'c1', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0, from: 'n1', to: 'n2' }, w), false, 'a joined connector would move by its middle');
});
