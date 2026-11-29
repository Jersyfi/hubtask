// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { wire, type Element } from '@hubtask/whiteboard';

import { SceneSize, bytesOf, fullnessOf, limitsOf } from './size.ts';

const scene = (all: ReadonlyMap<string, Element>) => Buffer.byteLength(JSON.stringify([...all.values()].map(wire)));

test('the size is a sum kept up to date: it equals the whole scene encoded after random changes', () => {
  let seed = 7;
  const random = () => { seed = (seed * 1103515245 + 12345) % 2147483648; return seed / 2147483648; };
  const all = new Map<string, Element>();
  const size = new SceneSize();
  assert.equal(size.bytes, scene(all), 'an empty scene is its brackets');
  for (let step = 0; step < 400; step += 1) {
    const id = `e${Math.floor(random() * 60)}`;
    if (all.has(id) && random() < 0.3) all.delete(id);
    else all.set(id, { id, kind: 'STICKY', x: Math.round(random() * 1e4) / 10, y: 3, width: 160, height: 160, text: 'Übermorgen 🚆'.repeat(Math.floor(random() * 4)) });
    size.apply([id], (each) => all.get(each));
    assert.equal(size.bytes, scene(all), `after step ${step}`);
  }
  assert.equal(size.count, all.size);
});

test('a change re-measures only its object; the server\'s measure holds until the next change', () => {
  const a: Element = { id: 'a', kind: 'TEXT', x: 0, y: 0, width: 10, height: 10, text: 'A' };
  const b: Element = { id: 'b', kind: 'TEXT', x: 0, y: 0, width: 10, height: 10, text: 'B' };
  const size = new SceneSize([a, b]);
  let asked: string[] = [];
  size.apply(['a'], (id) => { asked.push(id); return { ...a, text: 'AAAA' }; });
  assert.deepEqual(asked, ['a']);
  assert.equal(size.bytes, bytesOf({ ...a, text: 'AAAA' }) + bytesOf(b) + 3);
  size.tell(9_999);
  assert.equal(size.bytes, 9_999);
  asked = [];
  size.apply(['b'], () => undefined);
  assert.equal(size.bytes, bytesOf({ ...a, text: 'AAAA' }) + 2, 'a removal is measured again from the sum');
});

test('the board says how full it is from four fifths of its nearest limit (W-14)', () => {
  const limits = limitsOf({ max_board_elements: 5000, max_board_scene_bytes: 4_194_304, max_board_files: 200, other: 'x' });
  assert.deepEqual(limits, { elements: 5000, bytes: 4_194_304, files: 200 });
  assert.equal(fullnessOf(limits, { elements: 3999, bytes: 0, files: 0 }), undefined);
  assert.deepEqual(fullnessOf(limits, { elements: 4212, bytes: 0, files: 0 }), { of: 'elements', percent: 84, used: 4212, maximum: 5000 });
  assert.deepEqual(fullnessOf(limits, { elements: 4212, bytes: 3_900_000, files: 10 }), { of: 'bytes', percent: 92, used: 3_900_000, maximum: 4_194_304 }, 'the nearest limit speaks');
  assert.deepEqual(fullnessOf(limits, { elements: 0, bytes: 0, files: 200 }), { of: 'files', percent: 100, used: 200, maximum: 200 });
  assert.equal(fullnessOf(limitsOf(undefined), { elements: 5000, bytes: 0, files: 0 }), undefined, 'without the capabilities nothing is said');
});
