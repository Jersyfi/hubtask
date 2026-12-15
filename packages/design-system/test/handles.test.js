// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A selection box's grips (HandleSet): a press inside a small box moves it, never resizes it.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { gripAt, gripsOf } from '../src/handles.ts';

const all = { corners: true, sides: true };

test('a box with room has eight grips on its corners and sides; its middle is the box', () => {
  const box = { x: 100, y: 100, width: 200, height: 120 };
  const { grips, isSmall } = gripsOf(box, 24, all);
  assert.equal(isSmall, false);
  assert.equal(grips.length, 8);
  assert.equal(gripAt(grips, 24, { x: 200, y: 160 }), undefined);
  assert.equal(gripAt(grips, 24, { x: 105, y: 104 }), 'nw');
  assert.equal(gripAt(grips, 24, { x: 200, y: 222 }), 's');
});

test('a box too small for its grips keeps four corners outside it: a press anywhere inside moves it', () => {
  // A 160 × 100 shape at 10 % and a 100 × 64 one at 41 %.
  for (const box of [{ x: 300, y: 200, width: 16, height: 10 }, { x: 300, y: 200, width: 41, height: 26 }]) {
    for (const target of [24, 44]) {
      const { grips, isSmall } = gripsOf(box, target, all);
      assert.equal(isSmall, true);
      assert.deepEqual(grips.map((g) => g.id), ['nw', 'ne', 'se', 'sw']);
      for (let fx = 0; fx <= 1; fx += 0.125) {
        for (let fy = 0; fy <= 1; fy += 0.125) {
          const at = { x: box.x + fx * box.width, y: box.y + fy * box.height };
          const hit = gripAt(grips, target, at);
          // The box's own edge is shared with a corner's target; inside, no grip is reached.
          if (fx > 0 && fx < 1 && fy > 0 && fy < 1) assert.equal(hit, undefined, `${JSON.stringify(at)} in ${JSON.stringify(box)} reached ${hit}`);
        }
      }
      assert.equal(gripAt(grips, target, { x: box.x - target / 2, y: box.y - target / 2 }), 'nw');
      assert.equal(gripAt(grips, target, { x: box.x + box.width + target / 2, y: box.y + box.height + target / 2 }), 'se');
    }
  }
});
