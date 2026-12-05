// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sureChoice } from './sure.ts';

const parts = { board: undefined, frame: 'no frame chosen', selection: undefined, frames: undefined };

test('an export of a version is made as a picture where the package cannot be made, and keeps the person\'s own package for next time', () => {
  const own = { what: 'frame', format: 'package', scale: 4, background: 'dark' } as const;
  const { made, kept } = sureChoice(own, parts, { package: 'Back to now', csv: 'Back to now' });
  assert.deepEqual(made, { what: 'board', format: 'png', scale: 4, background: 'dark' });
  assert.deepEqual(kept, own);
});

test('an export of the board now is made and kept as chosen', () => {
  const own = { what: 'selection', format: 'pdf', scale: 2, background: 'light' } as const;
  assert.deepEqual(sureChoice(own, parts, {}), { made: own, kept: own });
});
