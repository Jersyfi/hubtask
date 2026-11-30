// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// WorkItemCard (design-system.md §4, wave 3), checked without a browser: what a card's progress
// needs (scene #s5), as a reading of its source - the bargain `conventions.test.js` makes.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const style = fs.readFileSync(path.join(sourceDir, 'WorkItemCard.svelte'), 'utf8').split('<style>')[1];

test('a card\'s progress track stands apart from the card in both themes, at none done too', () => {
  // `bg-recess` is the raised card's own colour in dark; the hairline's colour is not.
  assert.match(style, /\.meter :global\(\.bar\) \{ block-size: calc\(var\(--sp-050\) \+ var\(--sp-025\)\); background: var\(--border-subtle\); \}/);
  assert.match(style, /\.meter :global\(progress\.bar::-webkit-progress-bar\) \{ background: var\(--border-subtle\); \}/);
  assert.doesNotMatch(style, /\.meter[^}]*--bg-recess/);
});
