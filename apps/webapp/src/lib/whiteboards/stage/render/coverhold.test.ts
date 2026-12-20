// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { CoverHold } from './coverhold.ts';

/** A picture's hold, with the places it freed written down. */
function holding() {
  const freed: string[] = [];
  return { hold: new CoverHold((id) => freed.push(id)), freed };
}

// The board hands a picture's object anew with every change; a place freed then was given again to
// the same element, whose load or failure had already been said, and was never freed after.
test('a picture handed anew with the same file keeps its place', () => {
  const { hold, freed } = holding();
  hold.follow('m1');
  hold.follow('m1');
  hold.follow('m1');
  assert.deepEqual(freed, []);
  assert.equal(hold.held, 'm1');
});

test('a picture that takes another file frees the place of the one before and holds the new one', () => {
  const { hold, freed } = holding();
  hold.follow('m1');
  hold.follow('m2');
  assert.deepEqual(freed, ['m1']);
  assert.equal(hold.held, 'm2');
});

test('a picture leaving the stage, or losing its file, frees its place once', () => {
  const { hold, freed } = holding();
  hold.follow('m1');
  hold.leave();
  hold.leave();
  assert.deepEqual(freed, ['m1']);
  const other = holding();
  other.hold.follow('m3');
  other.hold.follow(undefined);
  assert.deepEqual(other.freed, ['m3']);
  assert.equal(other.hold.held, undefined);
});
