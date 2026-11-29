// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { revealed } from './reveal.ts';

const VIEW = { x: 0, y: 0, zoom: 2, width: 1000, height: 800 };
// The room between the top islands (64 px) and the dock (720 px), the full width.
const ROOM = { left: 0, top: 64, right: 1000, bottom: 720 };

test('an object inside the room leaves the view as it stands', () => {
  assert.equal(revealed(VIEW, { left: 100, top: 100, right: 200, bottom: 200 }, ROOM), undefined);
});

test('an object under the dock is moved up the least way into the room; under the top islands, down (2.4.11)', () => {
  // Its bottom at 760 px stands 40 px below the room's: the view moves 20 board units down.
  assert.deepEqual(revealed(VIEW, { left: 100, top: 300, right: 200, bottom: 380 }, ROOM), { ...VIEW, y: 20 });
  assert.deepEqual(revealed(VIEW, { left: 100, top: 0, right: 200, bottom: 50 }, ROOM), { ...VIEW, y: -32 });
  assert.deepEqual(revealed(VIEW, { left: -50, top: 100, right: 0, bottom: 150 }, ROOM), { ...VIEW, x: -50 });
});

test('an object taller than the room shows its top at the room\'s top', () => {
  assert.deepEqual(revealed(VIEW, { left: 100, top: 100, right: 200, bottom: 500 }, ROOM), { ...VIEW, y: 68 });
});
