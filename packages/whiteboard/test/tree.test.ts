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

test('a locked sibling stays, and the others are not laid on top of it', () => {
  // Four children of r; the second one is locked just where the fourth would go.
  const elements = [node('r', 0, 0), node('a', 300, -500), node('b', 176, 54), node('c', 300, 500), node('d', 300, 900),
    link('r', 'a'), link('r', 'b'), link('r', 'c'), link('r', 'd')];
  const moves = tidyTree('r', elements, 'RIGHT', (id) => id === 'b');
  assert.equal(moves.get('b'), undefined);
  const boxes = ['a', 'b', 'c', 'd'].map((id) => {
    const e = elements.find((each) => each.id === id) as Element;
    const m = moves.get(id) ?? { x: 0, y: 0 };
    return { id, top: e.y + m.y, bottom: e.y + m.y + e.height, left: e.x + m.x, right: e.x + m.x + e.width };
  });
  for (const p of boxes) for (const q of boxes) {
    if (p.id >= q.id) continue;
    const apart = p.right <= q.left || q.right <= p.left || p.bottom <= q.top || q.bottom <= p.top;
    assert.ok(apart, `${p.id} and ${q.id} overlap: ${JSON.stringify([p, q])}`);
  }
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
