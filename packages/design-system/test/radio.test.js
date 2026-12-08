// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Radio (design-system.md §4, wave 1), checked without a browser: what a panel's section needs of
// the group, as a reading of its source - the bargain `conventions.test.js` makes.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const source = fs.readFileSync(path.join(sourceDir, 'Radio.svelte'), 'utf8');
const markup = source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>'));
const style = source.slice(source.indexOf('<style>'));

test('a heading already on the page names the group, and then no legend is drawn', () => {
  assert.match(markup, /aria-labelledby=\{labelledBy \?\? \(isNamedBeside \? nameId : undefined\)\}/);
  assert.match(markup, /\{:else if !labelledBy\}<legend class="legend" class:is-hidden=\{isLabelHidden\}>\{label\}<\/legend>\{\/if\}/);
  assert.match(source, /const isNamedBeside = \$derived\(!labelledBy && /);
});

test('an answer may carry a symbol before its label, hidden from a reader', () => {
  assert.match(markup, /\{#if option\.icon\}<Icon name=\{option\.icon\} size="sm" \/>\{\/if\}\{option\.label\}/);
});

test('the chosen answer reads in semibold, not only by its dot', () => {
  assert.match(style, /\.row:has\(\.native:checked\) \.label \{ font-weight: var\(--fw-semibold\); \}/);
});
