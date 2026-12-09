// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Dock (design-system.md §4, wave 7), checked without a browser as a reading of its source: a
// tool's tone, the dot that shows a pen's colour on its button.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const source = fs.readFileSync(path.join(sourceDir, 'Dock.svelte'), 'utf8');
const markup = source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>'));
const style = source.slice(source.indexOf('<style>'));

test('a tool\'s tone is a label colour or the ink, see-through or not', () => {
  assert.match(source, /readonly tone\?: \{ readonly colour: LabelToken \| 'ink'; readonly isSeeThrough\?: boolean \};/);
});

test('the tone is a dot hidden from a reader, its colour a data attribute and never an inline style', () => {
  assert.match(markup, /\{#if tool\.tone\}<span class="tone" data-tone=\{tool\.tone\.colour\} data-see-through=\{tool\.tone\.isSeeThrough \? '' : undefined\} aria-hidden="true"><\/span>\{\/if\}/);
  assert.doesNotMatch(markup, /style:/);
});

test('the dot stands at the top inline-end corner, ringed, see-through at the marker\'s token', () => {
  assert.match(style, /\.tone \{[^}]*inset-block-start: var\(--sp-050\);[^}]*inset-inline-end: var\(--sp-050\);[^}]*inline-size: var\(--sp-100\);[^}]*box-shadow: 0 0 0 var\(--bw-hairline\) var\(--border-default\);/s);
  assert.match(style, /\.tone\[data-see-through\] \{ opacity: var\(--opacity-marker\); \}/);
  for (const name of ['ink', 'slate', 'blue', 'teal', 'green', 'lime', 'amber', 'orange', 'red', 'magenta', 'violet']) {
    assert.match(style, new RegExp(`\\.tone\\[data-tone='${name}'\\] \\{ background: var\\(--${name === 'ink' ? 'text-primary' : `label-${name}-fg`}\\); \\}`), `the ${name} tone is not drawn`);
  }
});

test('under forced colours the dot keeps its colour inside a ring of the text colour', () => {
  assert.match(style, /@media \(forced-colors: active\) \{\s*\.tone \{ forced-color-adjust: none; box-shadow: 0 0 0 var\(--bw-hairline\) CanvasText; \}/);
});
