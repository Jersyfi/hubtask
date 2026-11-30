// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { endsOf, type Element, type Point } from '@hubtask/whiteboard';

import { boardSide, draftOf, endDown, endMoved, endUp, isFreeLine, labelDown, labelMoved, labelUp, targetAt, withEnd } from './ends.ts';
import type { Gesture, PointerInfo, World } from './types.ts';

const A: Element = { id: 'a', kind: 'SHAPE', x: 0, y: 0, width: 100, height: 60 };
const B: Element = { id: 'b', kind: 'SHAPE', x: 400, y: 0, width: 100, height: 60 };
const C: Element = { id: 'c', kind: 'STICKY', x: 200, y: 300, width: 100, height: 100 };
const LOCKED: Element = { id: 'l', kind: 'STICKY', x: 600, y: 300, width: 100, height: 100, locked: true };
const LINE: Element = { id: 'ab', kind: 'CONNECTOR', from: 'a', to: 'b', route: 'STRAIGHT', x: 0, y: 0, width: 0, height: 0 };
const FREE: Element = { id: 'f', kind: 'CONNECTOR', x: 100, y: 500, width: 200, height: 50 };
const all = [A, B, C, LOCKED, LINE, FREE];
const byId = new Map(all.map((e) => [e.id, e]));

function world(extra: Partial<World> = {}): World {
  return {
    tool: 'select', isWritable: true, spaceHeld: false, isGridOn: false, view: { x: 0, y: 0, zoom: 1, width: 1000, height: 800 }, selected: [], shown: all,
    hitAt: () => undefined, get: (id) => byId.get(id), all: () => all, carried: (ids) => ids, ...extra,
  };
}
const pointer = (at: Point, ctrl = false): PointerInfo => ({ id: 1, type: 'mouse', client: at, screen: at, at, shift: false, ctrl, alt: false, button: 0, time: 0 });

test('an end finds the object within 24 screen px and sets the side within 12 of its middle (§6.5, §6.1)', () => {
  assert.deepEqual(targetAt(world(), { x: 250, y: 350 }, false, []), { target: 'c', side: undefined }, 'inside, away from every side: automatic');
  assert.deepEqual(targetAt(world(), { x: 250, y: 290 }, false, []), { target: 'c', side: 'TOP' }, 'within 12 of the top side\'s middle');
  assert.deepEqual(targetAt(world(), { x: 180, y: 350 }, false, []), { target: 'c', side: undefined }, '20 outside the box rings it');
  assert.deepEqual(targetAt(world(), { x: 170, y: 350 }, false, []), {}, '30 outside is the empty board');
  assert.deepEqual(targetAt(world({ view: { x: 0, y: 0, zoom: 2, width: 1000, height: 800 } }), { x: 185, y: 350 }, false, []), {}, 'the reach is the screen\'s: 15 units are 30 px at 200 %');
  assert.deepEqual(targetAt(world(), { x: 250, y: 350 }, true, []), {}, 'Ctrl/⌘ keeps the end free');
  assert.deepEqual(targetAt(world(), { x: 250, y: 350 }, false, ['c']), {}, 'what is left out is not a target');
  assert.deepEqual(targetAt(world(), { x: 650, y: 350 }, false, []), { target: 'l', side: undefined, isLocked: true }, 'a locked object is found, and said to be locked');
  assert.deepEqual(targetAt(world(), { x: 150, y: 520 }, false, []), {}, 'a connector is no target');
});

test('a chosen connector\'s end is dragged: the target and side follow the pointer, the release re-attaches (§6.5)', () => {
  const start = endDown(pointer({ x: 400, y: 30 }), LINE, 'to');
  assert.deepEqual(start, { kind: 'end', id: 'ab', end: 'to', at: { x: 400, y: 30 }, startX: 400, startY: 30 });
  const near = endMoved(start as Extract<Gesture, { kind: 'end' }>, pointer({ x: 250, y: 290 }), world());
  assert.deepEqual([near.target, near.side], ['c', 'TOP']);
  assert.deepEqual(endUp(near, world()), [{ kind: 'command', id: 'connector.end', args: { id: 'ab', end: 'to', to: 'c', side: 'TOP', at: { x: 250, y: 290 } } }]);
  const away = endMoved(near, pointer({ x: 800, y: 700 }), world());
  assert.deepEqual([away.target, away.side], [undefined, undefined]);
  assert.deepEqual(endUp(away, world()), [{ kind: 'command', id: 'connector.end', args: { id: 'ab', end: 'to', to: null, side: null, at: { x: 800, y: 700 } } }], 'the empty board leaves a free end');
  const held = endMoved(near, pointer({ x: 250, y: 350 }, true), world());
  assert.equal(held.target, undefined, 'Ctrl/⌘ keeps it free');
  const own = endMoved(start as Extract<Gesture, { kind: 'end' }>, pointer({ x: 50, y: 30 }), world());
  assert.equal(own.target, undefined, 'the other end\'s object is not its target');
});

test('an end let go on a locked object, or of a locked connector, refuses (W-10); a still press changes nothing', () => {
  const start = endDown(pointer({ x: 400, y: 30 }), LINE, 'to') as Extract<Gesture, { kind: 'end' }>;
  const onLocked = endMoved(start, pointer({ x: 650, y: 350 }), world());
  assert.deepEqual(endUp(onLocked, world()), [{ kind: 'command', id: 'locked.refused', args: {} }]);
  assert.equal(endDown(pointer({ x: 400, y: 30 }), { ...LINE, locked: true }, 'to'), undefined);
  assert.deepEqual(endUp(start, world()), [], 'not moved');
});

test('withEnd keeps the other end where it is drawn and the free vector within the server\'s size', () => {
  const free = withEnd(LINE, 'to', null, null, { x: 300, y: 200 }, byId);
  const [a] = endsOf(LINE, byId);
  assert.deepEqual(free, { to: null, to_side: null, x: a.at.x, y: a.at.y, width: 300 - a.at.x, height: 200 - a.at.y });
  const ends = endsOf({ ...LINE, ...free }, byId);
  assert.deepEqual(ends[1].at, { x: 300, y: 200 });
  const attached = withEnd(FREE, 'from', 'a', 'RIGHT', { x: 100, y: 30 }, byId);
  assert.deepEqual(attached, { from: 'a', from_side: 'RIGHT', x: 100, y: 30, width: 200, height: 520 }, 'the free end stays at its point');
  const far = withEnd(FREE, 'to', null, null, { x: 1e9, y: 0 }, byId);
  assert.ok(far.width !== undefined && far.width <= 100_000);
});

test('a free line is dragged by its middle; an attached one is not, and a still press on the label edits it', () => {
  assert.equal(isFreeLine(FREE, world()), true);
  assert.equal(isFreeLine(LINE, world()), false);
  assert.equal(isFreeLine({ ...FREE, from: 'gone' }, world()), true, 'an end whose object left is free');
  const press = labelDown(pointer({ x: 200, y: 525 }), FREE);
  assert.deepEqual(labelUp(press, pointer({ x: 201, y: 526 })), [{ kind: 'command', id: 'object.edit', args: { id: 'f' } }]);
  const moving = labelMoved(press, pointer({ x: 240, y: 525 }), world({ selected: ['f'] }));
  assert.equal(moving.state?.kind, 'move');
  assert.deepEqual(moving.effects, [{ kind: 'command', id: 'move.by', args: { ids: ['f'], dx: 40, dy: 0 } }]);
  const attached = labelDown(pointer({ x: 250, y: 30 }), LINE);
  const still = labelMoved(attached, pointer({ x: 300, y: 30 }), world({ selected: ['ab'] }));
  assert.deepEqual([still.state?.kind, still.effects], ['label', []], 'an attached line stays where its objects hold it');
  assert.deepEqual(labelUp(still.state as Extract<Gesture, { kind: 'label' }>, pointer({ x: 251, y: 30 })), [], 'a drag is no press, even let go where it began');
  const lockedWorld = world({ get: (id) => (id === 'f' ? { ...FREE, locked: true } : byId.get(id)) });
  assert.deepEqual(labelMoved(labelDown(pointer({ x: 200, y: 525 }), FREE), pointer({ x: 240, y: 525 }), lockedWorld).effects, [{ kind: 'command', id: 'locked.refused', args: {} }]);
});

test('the draft is the line as it would be stored: ringed where it attaches, never on a locked object', () => {
  const g: Gesture = { kind: 'connect', from: 'a', fromAt: { x: 100, y: 30 }, endX: 250, endY: 290, side: 'e', target: 'c', toSide: 'TOP' };
  const draft = draftOf(g, undefined, byId);
  assert.deepEqual([draft?.line.from, draft?.line.from_side, draft?.line.to, draft?.line.to_side, draft?.ring?.id, draft?.side], ['a', 'RIGHT', 'c', 'TOP', 'c', 'TOP']);
  assert.equal(draftOf({ ...g, target: 'l', isLocked: true }, undefined, byId)?.ring, undefined);
  const end: Gesture = { kind: 'end', id: 'ab', end: 'to', at: { x: 800, y: 700 }, startX: 0, startY: 0, isMoved: true };
  assert.deepEqual(endsOf(draftOf(end, undefined, byId)?.line as Element, byId)[1].at, { x: 800, y: 700 });
  assert.equal(draftOf(undefined, undefined, byId), undefined);
  assert.equal(draftOf(undefined, { from: 'a', fromSide: 'BOTTOM', at: { x: 50, y: 300 } }, byId)?.line.to, null, 'waiting on the small menu, the end is free');
});

test('a turned object\'s own side is the board\'s side it faces most', () => {
  assert.deepEqual([boardSide('RIGHT', 0), boardSide('RIGHT', 90), boardSide('RIGHT', 30), boardSide('RIGHT', 50), boardSide('LEFT', 270), boardSide('TOP', -90)], ['RIGHT', 'BOTTOM', 'RIGHT', 'BOTTOM', 'BOTTOM', 'LEFT']);
});
