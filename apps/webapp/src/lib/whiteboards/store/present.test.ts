// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { between, passesWhilePresenting, placeAfter, placeKept, presentKey } from './present.ts';

test('UC-CNV-05 check 7: presenting is stepped by →, Space and Page Down, back by ← and Page Up, Home and End, and Escape ends it', () => {
  for (const key of ['ArrowRight', ' ', 'PageDown']) assert.equal(presentKey(key, 1, 4), 2, key);
  for (const key of ['ArrowLeft', 'PageUp']) assert.equal(presentKey(key, 1, 4), 0, key);
  assert.equal(presentKey('ArrowRight', 3, 4), 3, 'past the last frame');
  assert.equal(presentKey('ArrowLeft', 0, 4), 0, 'before the first frame');
  assert.equal(presentKey('Home', 2, 4), 0);
  assert.equal(presentKey('End', 0, 4), 3);
  assert.equal(presentKey('Escape', 2, 4), 'end');
  assert.equal(presentKey('v', 2, 4), undefined, 'a key the table does not hold for presenting');
});

test('the glide runs from one view to the next', () => {
  const from = { x: 0, y: 0, zoom: 1, width: 800, height: 600 };
  const to = { x: 100, y: 50, zoom: 3, width: 800, height: 600 };
  assert.deepEqual(between(from, to, 0.5), { x: 50, y: 25, zoom: 2, width: 800, height: 600 });
  assert.deepEqual(between(from, to, 1), to);
});

test('while presenting the board\'s own keys reach nothing; Tab, a modifier, a function key and Enter on the counter do', () => {
  for (const key of ['/', '?', 'q', 's', 'c', 'Delete', 'Enter']) assert.equal(passesWhilePresenting(key, false), false, key);
  for (const key of ['Tab', 'Shift', 'Meta', 'F11']) assert.equal(passesWhilePresenting(key, false), true, key);
  assert.equal(passesWhilePresenting('Enter', true), true, 'Enter on the counter\'s button');
});

test('a frame deleted while presenting: the next one is shown in its place, the last where it was the last; none left ends presenting', () => {
  assert.equal(placeAfter(1, 3), 1);
  assert.equal(placeAfter(3, 3), 2);
  assert.equal(placeAfter(0, 0), 'end');
});

test('the frames changed while presenting: the frame shown stays shown at its new place; only where it is gone the next one shows, and with none left presenting ends', () => {
  // A frame added, removed or moved before the one shown.
  assert.deepEqual(placeKept(1, 'b', ['new', 'a', 'b', 'c']), { at: 2, isNew: false });
  assert.deepEqual(placeKept(1, 'b', ['b', 'c']), { at: 0, isNew: false });
  assert.deepEqual(placeKept(2, 'c', ['c', 'a', 'b']), { at: 0, isNew: false });
  // The frame shown removed: the one in its place, the last where it was the last.
  assert.deepEqual(placeKept(1, 'b', ['a', 'c']), { at: 1, isNew: true });
  assert.deepEqual(placeKept(2, 'c', ['a', 'b']), { at: 1, isNew: true });
  // The last frame removed.
  assert.equal(placeKept(0, 'a', []), 'end');
});
