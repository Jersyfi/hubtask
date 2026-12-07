// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Element } from '@hubtask/whiteboard';

import { connectorLine, frameOrder, listOfBoard } from './list.ts';

const at = (id: string, kind: Element['kind'], x: number, y: number, width = 100, height = 100): Element => ({ id, kind, x, y, width, height });

test('reads each frame in reading order, then the loose objects; strokes are not read', () => {
  const frames = [at('right', 'FRAME', 600, 0, 500, 500), at('left', 'FRAME', 0, 0, 500, 500)];
  const elements = [
    ...frames,
    at('b', 'STICKY', 200, 10), at('a', 'STICKY', 20, 30), at('c', 'STICKY', 20, 200),
    at('d', 'CARD', 700, 50), at('ink', 'STROKE', 0, 0, 10, 10), at('loose', 'TEXT', 50, 900),
  ];
  const groups = listOfBoard(elements, frames);
  assert.deepEqual(groups.map((g) => g.frame?.id), ['left', 'right', undefined]);
  assert.deepEqual(groups.map((g) => g.items.map((e) => e.id)), [['a', 'b', 'c'], ['d'], ['loose']]);
});

test('reads a connector after the objects of the frame its start stands in, and one without a start outside the frames (§13)', () => {
  const frames = [at('left', 'FRAME', 0, 0, 500, 500), at('right', 'FRAME', 600, 0, 500, 500)];
  const elements = [
    ...frames,
    at('a', 'STICKY', 20, 30), at('d', 'CARD', 700, 50),
    { ...at('back', 'CONNECTOR', 0, 0, 0, 0), from: 'd', to: 'a' },
    { ...at('there', 'CONNECTOR', 0, 0, 0, 0), from: 'a', to: 'd', text: 'then' },
    { ...at('free', 'CONNECTOR', 0, 0, 0, 0), to: 'a' },
  ];
  const groups = listOfBoard(elements, frames);
  assert.deepEqual(groups.map((g) => g.items.map((e) => e.id)), [['a', 'there'], ['d', 'back'], ['free']]);
});

test('presents the frames by their slide, equal slides in reading order, then the frames without one in reading order (§10.3)', () => {
  const frames = [
    at('late', 'FRAME', 0, 0), at('first', 'FRAME', 900, 900), { ...at('two-b', 'FRAME', 600, 0), slide: 2 },
    { ...at('one', 'FRAME', 900, 0), slide: 1 }, { ...at('two-a', 'FRAME', 300, 0), slide: 2 },
  ];
  assert.deepEqual(frameOrder(frames).map((e) => e.id), ['one', 'two-a', 'two-b', 'late', 'first']);
});

test('says a connector as "A → B: label", a free or lost end as "—"', () => {
  const names: Record<string, string> = { a: 'Idea', d: 'PRJ-1 Launch' };
  const nameOf = (id: string) => names[id];
  assert.equal(connectorLine({ from: 'a', to: 'd', text: ' then ' }, nameOf), 'Idea → PRJ-1 Launch: then');
  assert.equal(connectorLine({ from: 'gone', to: 'a' }, nameOf), '— → Idea');
  assert.equal(connectorLine({ to: 'a', text: '' }, nameOf), '— → Idea');
});
