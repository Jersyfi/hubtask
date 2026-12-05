// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// ProductCard (design-system.md §4, wave 3), read without a browser: where the foot's act stands.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const source = fs.readFileSync(path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src', 'ProductCard.svelte'), 'utf8');
const style = source.slice(source.indexOf('<style>'));

test('the act keeps the foot\'s end beside a note, and stands at its start alone, as #s10f draws it', () => {
  assert.match(style, /\.act \{ display: inline-flex;[^}]*margin-inline-start: auto; \}/);
  assert.match(style, /\.act:first-child \{ margin-inline-start: 0; \}/);
  assert.match(source, /<span class="act">\{@render footAct\(\)\}<\/span>/);
});

test('a long note wraps inside itself and the act keeps its place beside it', () => {
  assert.match(style, /\.note \{ flex: 1 1 0; min-inline-size: 0;[^}]*\}/);
});

test('a foot with a note alone stands as tall as one with an act: the area under the hairline is one height', () => {
  assert.match(style, /\.note \{[^}]*min-block-size: var\(--density-control-sm-min\); \}/);
  assert.match(style, /\.act \{[^}]*min-block-size: var\(--density-control-sm-min\);[^}]*\}/);
});
