// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { tidyTree, type Element } from '../src/index.ts';

const node = (id: string, x: number, y: number): Element => ({ id, kind: 'SHAPE', x, y, width: 96, height: 40 });
const link = (from: string, to: string): Element => ({ id: `${from}-${to}`, kind: 'CONNECTOR', from, to, x: 0, y: 0, width: 0, height: 0 });

/** Where each object stands after the moves. */
function laid(elements: readonly Element[], root: string, direction: 'RIGHT' | 'DOWN' | 'BOTH'): Record<string, [number, number]> {
  const moves = tidyTree(root, elements, direction);
  return Object.fromEntries(elements.filter((e) => e.kind !== 'CONNECTOR').map((e) => [e.id, [e.x + (moves.get(e.id)?.x ?? 0), e.y + (moves.get(e.id)?.y ?? 0)]]));
}

const scattered = [node('r', 100, 100), node('a', 14, 40), node('b', 212, 26), node('c', 30, 222), node('d', 206, 204), link('r', 'a'), link('r', 'b'), link('c', 'r'), link('r', 'd')];

test('to the right: children a level beyond, one under another, centred on the root, in their order', () => {
  assert.deepEqual(laid(scattered, 'r', 'RIGHT'), {
    r: [100, 100], b: [276, 4], a: [276, 68], d: [276, 132], c: [276, 196],
  });
});

test('downwards: the same, turned', () => {
  const at = laid(scattered, 'r', 'DOWN');
  assert.deepEqual(at.r, [100, 100]);
  assert.deepEqual([at.a, at.c, at.d, at.b].map((p) => p?.[1]), [220, 220, 220, 220]);
  assert.deepEqual([at.a, at.c, at.d, at.b].map((p) => p?.[0]), [-80, 40, 160, 280]);
});

test('to both sides: half the children to the right, the rest to the left', () => {
  const at = laid(scattered, 'r', 'BOTH');
  assert.equal(at.b?.[0], 276);
  assert.equal(at.a?.[0], 276);
  assert.equal(at.d?.[0], 100 - 80 - 96);
  assert.equal(at.c?.[0], 100 - 80 - 96);
});

test('a grandchild follows its parent; a cycle and an object reached twice are placed once; the rest stays', () => {
  const elements = [node('r', 0, 0), node('a', 0, 300), node('g', 500, 500), node('x', 900, 900), link('r', 'a'), link('a', 'g'), link('g', 'r'), link('a', 'g')];
  const at = laid(elements, 'r', 'RIGHT');
  assert.deepEqual(at.x, [900, 900]);
  assert.equal(at.a?.[0], 176);
  assert.equal(at.g?.[0], 176, 'g is the root\'s child, reached first through the cycle');
  assert.equal(tidyTree('missing', elements, 'RIGHT').size, 0);
});

test('a locked object stays where it stands, and its children are laid out from there', () => {
  const elements = [node('r', 0, 0), node('a', 500, 700), node('k', 30, 600), link('r', 'a'), link('a', 'k')];
  const moves = tidyTree('r', elements, 'RIGHT', (id) => id === 'a');
  assert.equal(moves.get('a'), undefined, 'the locked object moved');
  const k = moves.get('k');
  assert.deepEqual([30 + (k?.x ?? 0), 600 + (k?.y ?? 0)], [500 + 96 + 80, 700], 'its child is not placed a level beyond where it stands');
});

test('a chain of 2,500 objects is laid out in linear time', () => {
  const elements: Element[] = [node('n0', 0, 0)];
  for (let i = 1; i < 2_500; i++) elements.push(node(`n${i}`, i * 3, i * 7), link(`n${i - 1}`, `n${i}`));
  const started = performance.now();
  tidyTree('n0', elements, 'RIGHT');
  assert.ok(performance.now() - started < 200, `${Math.round(performance.now() - started)} ms`);
});

test('a tidied tree\'s connectors face along its direction: the parent\'s side toward its children, the child\'s toward its parent', async () => {
  const { treeSides } = await import('../src/index.ts');
  assert.deepEqual(Object.fromEntries(treeSides('r', scattered, 'RIGHT')), {
    'r-a': { from_side: 'RIGHT', to_side: 'LEFT' }, 'r-b': { from_side: 'RIGHT', to_side: 'LEFT' }, 'r-d': { from_side: 'RIGHT', to_side: 'LEFT' },
    'c-r': { from_side: 'LEFT', to_side: 'RIGHT' },
  });
  assert.deepEqual(treeSides('r', scattered, 'DOWN').get('r-a'), { from_side: 'BOTTOM', to_side: 'TOP' });
  const both = treeSides('r', scattered, 'BOTH');
  assert.deepEqual([both.get('r-b'), both.get('r-d'), both.get('c-r')], [
    { from_side: 'RIGHT', to_side: 'LEFT' }, { from_side: 'LEFT', to_side: 'RIGHT' }, { from_side: 'RIGHT', to_side: 'LEFT' },
  ]);
});
