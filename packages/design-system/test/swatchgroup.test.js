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

test('the look is a fill unless a line, a marker or a board is asked, and reaches the group as a data attribute', () => {
  assert.match(source, /look\?: 'fill' \| 'line' \| 'marker' \| 'board';/);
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

// A board's colour (D-63, D-69): each of the four draws its board paper, canvas the board's Default.
const PAPERS = { amber: 'amber', blue: 'blue', green: 'green', violet: 'violet' };

test('a board\'s swatch is the board\'s paper of its colour, canvas the canvas', () => {
  assert.match(source, /export type SwatchColour = LabelToken \| 'paper' \| 'ink' \| 'none' \| 'canvas';/);
  for (const [token, paper] of Object.entries(PAPERS)) {
    assert.match(style, new RegExp(`\\.swatches\\[data-look='board'\\] \\.swatch\\[data-token='${token}'\\] \\{ --swatch-bg: var\\(--board-paper-${paper}\\); \\}`), `${token} is not its board paper`);
  }
  assert.match(style, /\.swatch\[data-token='canvas'\] \{ --swatch-bg: var\(--bg-canvas\);/);
  assert.match(style, /\.swatches\[data-look='board'\] \.swatch \{ --swatch-fg: var\(--text-primary\); \}/);
});

test('a board\'s words stand apart: the board look has a column gap', () => {
  assert.match(style, /\.swatches\[data-look='board'\] \{ column-gap: var\(--sp-[0-9]+\); \}/);
});

test('a board\'s rules come after the line\'s, so its paper wins over the deep tone', () => {
  assert.ok(style.indexOf("[data-look='board'] .swatch[data-token='amber']") > style.indexOf(":not([data-look='fill']) .swatch[data-token='amber']"));
});
