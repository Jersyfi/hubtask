// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element, Point } from '@hubtask/whiteboard';

import { boxed, down, moved, resized, resizeFrom, scaledPoints, takesFrame } from './select.ts';
import type { PointerInfo, World } from './types.ts';

const NOTE: Element = { id: 'n1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100 };
const NEAR: Element = { id: 'n2', kind: 'STICKY', x: 300, y: 3, width: 100, height: 100 };
const LINE: Element = { id: 'c1', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0, from: 'n1', to: 'n2' };
const FRAME: Element = { id: 'f1', kind: 'FRAME', x: -50, y: -50, width: 800, height: 400 };
const byId = new Map([NOTE, NEAR, LINE, FRAME].map((e) => [e.id, e]));

function world(extra: Partial<World> = {}): World {
  return {
    tool: 'select', isWritable: true, spaceHeld: false, isGridOn: false, view: { x: 0, y: 0, zoom: 1, width: 800, height: 600 }, selected: [], shown: [FRAME, NOTE, NEAR],
    hitAt: () => undefined, get: (id) => byId.get(id), all: () => [...byId.values()], ...extra,
  };
}
const pointer = (at: Point, shift = false): PointerInfo => ({ id: 1, type: 'mouse', client: at, screen: at, at, shift, ctrl: false, alt: false, button: 0, time: 0 });

test('a press on an object chooses it, Shift adds it or takes it out, and the choice is dragged', () => {
  assert.deepEqual(down(pointer({ x: 5, y: 5 }), world(), NOTE).effects, [{ kind: 'command', id: 'select.choose', args: { ids: ['n1'] } }]);
  assert.deepEqual(down(pointer({ x: 5, y: 5 }), world({ selected: ['n1'] }), NOTE).effects, [], 'a chosen object stays chosen with the rest');
  assert.deepEqual(down(pointer({ x: 5, y: 5 }, true), world({ selected: ['n2'] }), NOTE).effects[0], { kind: 'command', id: 'select.choose', args: { ids: ['n2', 'n1'] } });
  assert.deepEqual(down(pointer({ x: 5, y: 5 }, true), world({ selected: ['n1', 'n2'] }), NOTE).effects[0], { kind: 'command', id: 'select.choose', args: { ids: ['n2'] } });
  assert.deepEqual(down(pointer({ x: 5, y: 5 }), world(), NOTE).state, { kind: 'move', startX: 5, startY: 5, anchor: 'n1', originX: 0, originY: 0, guides: [], isStill: true });
});

test('a connector is chosen, not dragged; a reader drags nothing', () => {
  assert.equal(down(pointer({ x: 5, y: 5 }), world(), LINE).state, undefined);
  assert.equal(down(pointer({ x: 5, y: 5 }), world({ isWritable: false }), NOTE).state, undefined);
});

test('a frame is taken by its name or its edge band; its body and the empty board draw the selection box', () => {
  const onBody = down(pointer({ x: 500, y: 300 }), world(), FRAME);
  assert.deepEqual([onBody.state?.kind, onBody.effects], ['box', []]);
  const onEdge = down(pointer({ x: -47, y: 100 }), world(), FRAME);
  assert.deepEqual([onEdge.state?.kind, onEdge.effects], ['move', [{ kind: 'command', id: 'select.choose', args: { ids: ['f1'] } }]]);
  const onName = down(pointer({ x: 10, y: -60 }), world(), undefined);
  assert.deepEqual([onName.state?.kind, onName.effects[0]], ['move', { kind: 'command', id: 'select.choose', args: { ids: ['f1'] } }], 'the name above the frame takes it');
  const empty = down(pointer({ x: 900, y: 900 }), world({ selected: ['n1'] }), undefined);
  assert.deepEqual([empty.state?.kind, empty.effects], ['box', [{ kind: 'command', id: 'select.set', args: { ids: [] } }]]);
  const added = down(pointer({ x: 900, y: 900 }, true), world({ selected: ['n1'] }), undefined);
  assert.deepEqual([added.state, added.effects], [{ kind: 'box', from: { x: 900, y: 900 }, to: { x: 900, y: 900 }, base: ['n1'] }, []], 'Shift keeps the choice to add to');
});

test('a finger on the empty board moves it; on an object it chooses and waits for the hold', () => {
  const touch = (at: Point): PointerInfo => ({ ...pointer(at), type: 'touch' });
  const empty = down(touch({ x: 900, y: 900 }), world({ selected: ['n1'] }), undefined);
  assert.deepEqual([empty.state?.kind, empty.state?.kind === 'pan' && empty.state.still, empty.effects], ['pan', { at: { x: 900, y: 900 } }, []]);
  const onNote = down(touch({ x: 5, y: 5 }), world(), NOTE);
  assert.deepEqual([onNote.state, onNote.effects], [
    { kind: 'press', target: 'n1', startX: 5, startY: 5, at: { x: 5, y: 5 }, isArmed: false },
    [{ kind: 'command', id: 'select.choose', args: { ids: ['n1'] } }],
  ]);
});

test('the box chooses what lies wholly in it, with Ctrl what it touches; a connector with both its ends or, with Ctrl, its line', () => {
  const box = (from: Point, to: Point, base: readonly string[] = []) => ({ kind: 'box' as const, from, to, base });
  const chosen = (effects: readonly unknown[]) => (effects[0] as { args?: { ids: string[] } } | undefined)?.args?.ids;
  assert.deepEqual(chosen(boxed(box({ x: -10, y: -10 }, { x: 150, y: 150 }), false, world())), ['n1']);
  assert.deepEqual(chosen(boxed(box({ x: -10, y: -10 }, { x: 410, y: 150 }), false, world())), ['n1', 'n2', 'c1'], 'both ends chosen take their connector');
  assert.deepEqual(chosen(boxed(box({ x: 50, y: 50 }, { x: 150, y: 150 }), false, world())), undefined, 'a note only touched is not chosen');
  assert.deepEqual(chosen(boxed(box({ x: 50, y: 50 }, { x: 150, y: 150 }), true, world())), ['n1', 'f1', 'c1'], 'with Ctrl it is, and the frame and the line it touches');
  assert.deepEqual(chosen(boxed(box({ x: 200, y: 40 }, { x: 250, y: 60 }), true, world())), ['f1', 'c1'], 'the line between the notes crosses the box');
  assert.deepEqual(chosen(boxed(box({ x: 290, y: 0 }, { x: 410, y: 110 }, ['n1']), false, world())), ['n1', 'n2', 'c1'], 'Shift adds to what was chosen');
  assert.deepEqual(boxed(box({ x: 5, y: 5 }, { x: 6, y: 6 }), false, world()), [], 'a click without a drag chooses nothing');
  assert.equal(chosen(boxed(box({ x: -10, y: -10 }, { x: 150, y: 150 }), false, world({ all: () => [{ ...NOTE, locked: true }] })))?.[0], 'n1', 'a locked object is chosen');
});

test('a frame\'s name and edge band take it, its inside does not', () => {
  assert.equal(takesFrame(FRAME, { x: 100, y: -60 }, 1), true);
  assert.equal(takesFrame(FRAME, { x: -45, y: 100 }, 1), true);
  assert.equal(takesFrame(FRAME, { x: -40, y: 100 }, 1), false);
  assert.equal(takesFrame(FRAME, { x: -40, y: 100 }, 0.5), true, 'the band is screen pixels wide');
  assert.equal(takesFrame(FRAME, { x: 100, y: -100 }, 1), false);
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

test('a resized stroke keeps every point inside its box, as the server asks', () => {
  // Reported: a box rounded to 281 wide while its last point scaled to 281.1.
  assert.deepEqual(scaledPoints([0, 0, 100, 50], { width: 100, height: 50 }, { width: 281, height: 140 }), [0, 0, 281, 140]);
  const stroke: Element = { id: 's1', kind: 'STROKE', x: 0, y: 0, width: 100, height: 50, points: [0, 0, 33.3, 10, 100, 50] };
  const g = resizeFrom('se', [stroke]);
  assert.ok(g && g.kind === 'resize');
  for (const at of [{ x: 281.06, y: 140.4 }, { x: 98.7, y: 47.35 }, { x: 1000.49, y: 3.3 }]) {
    const [effect] = resized(g, at, world());
    assert.ok(effect?.kind === 'command' && effect.id === 'resize.boxes');
    for (const b of effect.args.boxes) {
      (b.points ?? []).forEach((v, i) => assert.ok(v >= 0 && v <= (i % 2 === 0 ? b.width : b.height), `point ${v} lies in ${b.width}×${b.height}`));
    }
  }
});
