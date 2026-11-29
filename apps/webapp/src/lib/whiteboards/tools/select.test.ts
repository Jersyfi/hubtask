// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element, Point } from '@hubtask/whiteboard';

import { down, moved } from './select.ts';
import type { PointerInfo, World } from './types.ts';

const NOTE: Element = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100 };
const NEAR: Element = { id: 'n2', kind: 'STICKY', x: 300, y: 3, width: 100, height: 100 };
const LINE: Element = { id: 'c1', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0, from: 'n1', to: 'n2' };
const FRAME: Element = { id: 'f1', kind: 'FRAME', x: -50, y: -50, width: 800, height: 400 };
const byId = new Map([NOTE, NEAR, LINE, FRAME].map((e) => [e.id, e]));

function world(extra: Partial<World> = {}): World {
  return {
    tool: 'select', isWritable: true, spaceHeld: false, isGridOn: false, view: { x: 0, y: 0, zoom: 1, width: 800, height: 600 }, selected: [], shown: [FRAME, NOTE, NEAR],
    hitAt: () => undefined, get: (id) => byId.get(id), ...extra,
  };
}
const pointer = (at: Point, shift = false): PointerInfo => ({ id: 1, type: 'mouse', client: at, at, shift, time: 0 });

test('a press on an object chooses it, Shift adds it or takes it out, and the choice is dragged', () => {
  assert.deepEqual(down(pointer({ x: 5, y: 5 }), world(), NOTE).effects, [{ kind: 'command', id: 'select.choose', args: { ids: ['n1'] } }]);
  assert.deepEqual(down(pointer({ x: 5, y: 5 }), world({ selected: ['n1'] }), NOTE).effects, [], 'a chosen object stays chosen with the rest');
  assert.deepEqual(down(pointer({ x: 5, y: 5 }, true), world({ selected: ['n2'] }), NOTE).effects[0], { kind: 'command', id: 'select.choose', args: { ids: ['n2', 'n1'] } });
  assert.deepEqual(down(pointer({ x: 5, y: 5 }, true), world({ selected: ['n1', 'n2'] }), NOTE).effects[0], { kind: 'command', id: 'select.choose', args: { ids: ['n2'] } });
  assert.deepEqual(down(pointer({ x: 5, y: 5 }), world(), NOTE).state, { kind: 'move', startX: 5, startY: 5, anchor: 'n1', originX: 0, originY: 0, guides: [] });
});

test('a connector is chosen, not dragged; a reader drags nothing', () => {
  assert.equal(down(pointer({ x: 5, y: 5 }), world(), LINE).state, undefined);
  assert.equal(down(pointer({ x: 5, y: 5 }), world({ isWritable: false }), NOTE).state, undefined);
});

test('a press on a frame chooses it and moves the board; on nothing it clears the choice and moves the board', () => {
  const onFrame = down(pointer({ x: 500, y: 300 }), world(), FRAME);
  assert.deepEqual([onFrame.state?.kind, onFrame.effects], ['pan', [{ kind: 'command', id: 'select.choose', args: { ids: ['f1'] } }]]);
  assert.deepEqual(down(pointer({ x: 500, y: 300 }, true), world(), FRAME).effects, [], 'Shift on a frame keeps the choice');
  assert.deepEqual(down(pointer({ x: 900, y: 900 }), world({ selected: ['n1'] }), undefined).effects, [{ kind: 'command', id: 'select.set', args: { ids: [] } }]);
});

test('a dragged note lines up with a near one and draws its guide; on the grid it lands on the grid', () => {
  const start = { kind: 'move' as const, startX: 5, startY: 5, anchor: 'n1', originX: 0, originY: 0, guides: [] };
  const aligned = moved(start, { x: 15, y: 6 }, world({ selected: ['n1'] }));
  assert.deepEqual(aligned.effects, [{ kind: 'command', id: 'move.by', args: { ids: ['n1'], dx: 10, dy: 3 } }], 'the top edge does not line up with the near note');
  assert.ok(aligned.state.kind === 'move' && aligned.state.guides.length > 0, 'no guide is drawn');
  const gridded = moved(start, { x: 18, y: 16 }, world({ selected: ['n1'], isGridOn: true }));
  assert.deepEqual(gridded.effects, [{ kind: 'command', id: 'move.by', args: { ids: ['n1'], dx: 20, dy: 20 } }]);
  assert.deepEqual(moved(start, { x: 5, y: 5 }, world({ selected: ['n1'], isGridOn: true })).effects, [], 'a move that lands where it stands writes nothing');
});
