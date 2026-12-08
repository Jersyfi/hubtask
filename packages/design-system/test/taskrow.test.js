// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// TaskRow (design-system.md §4, wave 2), checked without a browser: what a list of levels needs of
// a row (scenes #s6 and #s6c), as a reading of its source - the bargain `conventions.test.js` makes.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const source = fs.readFileSync(path.join(sourceDir, 'TaskRow.svelte'), 'utf8');

test('a row of a level draws the level\'s own symbol in its coloured tile, on every row', () => {
  assert.match(source, /icon\?: IconName;/);
  assert.match(source, /\{#if colorToken\}<span class="tile"><ProductTile icon=\{icon \?\? mark\} color=\{colorToken\} \/><\/span>/);
});
