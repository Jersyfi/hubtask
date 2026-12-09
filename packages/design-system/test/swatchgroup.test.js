// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// SwatchGroup (design-system.md §4, wave 7), checked without a browser as a reading of its source:
// its look, a fill's pale tone or the deep tone a line and a marker are drawn in.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const source = fs.readFileSync(path.join(sourceDir, 'SwatchGroup.svelte'), 'utf8');
const markup = source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>'));
const style = source.slice(source.indexOf('<style>'));
const LABELS = ['slate', 'blue', 'teal', 'green', 'lime', 'amber', 'orange', 'red', 'magenta', 'violet'];

test('the look is a fill unless a line or a marker is asked, and reaches the group as a data attribute', () => {
  assert.match(source, /look\?: 'fill' \| 'line' \| 'marker';/);
  assert.match(source, /look = 'fill'/);
  assert.match(markup, /data-look=\{look\}/);
});

test('a line\'s and a marker\'s swatch is the label\'s deep tone, ink the primary text colour', () => {
  for (const name of LABELS) {
    assert.match(style, new RegExp(`\\.swatches:not\\(\\[data-look='fill'\\]\\) \\.swatch\\[data-token='${name}'\\] \\{ --swatch-bg: var\\(--label-${name}-fg\\); \\}`), `${name} is not its deep tone`);
  }
  assert.match(style, /\.swatch\[data-token='ink'\] \{ --swatch-bg: var\(--text-primary\);/);
});

test('the tick stays readable: inverse on a line\'s deep tone, primary over a marker\'s see-through', () => {
  assert.match(style, /\.swatches\[data-look='line'\] \.swatch \{ --swatch-fg: var\(--text-inverse\); \}/);
  assert.match(style, /\.swatches\[data-look='marker'\] \.swatch \{ --swatch-fg: var\(--text-primary\); \}/);
});

test('a marker\'s colour is drawn at the marker\'s see-through under an opaque tick', () => {
  assert.match(style, /\.swatches\[data-look='marker'\] \.fill::before \{[^}]*background: var\(--swatch-bg\);[^}]*opacity: var\(--opacity-marker\);/s);
  assert.match(style, /\.swatches\[data-look='marker'\] \.fill \{[^}]*background: none;/s);
});
