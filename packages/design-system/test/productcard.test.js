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

test('Add keeps the foot\'s end where no sidebar line stands before it, as #s10e draws it', () => {
  assert.doesNotMatch(style, /\.act:first-child \{/, 'every act alone in the foot stands at its start');
  assert.match(style, /\.act\[data-caller\]:first-child \{ margin-inline-start: 0; \}/, 'the caller\'s act alone no longer stands at the start');
  assert.match(source, /<span class="act" data-caller>\{@render footAct\(\)\}<\/span>/);
});

test('a long sidebar line wraps inside itself and Add keeps its place beside it, as #s10e draws it', () => {
  assert.match(style, /\.adds \{ flex: 1 1 0; min-inline-size: 0; \}/);
});
