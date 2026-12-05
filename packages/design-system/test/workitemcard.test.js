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
  // Against the raised card `bg-recess` measures 1.16:1 in dark and the hairline 1.15:1; the sunken
  // surface 1.43:1, and 1.25:1 in light.
  assert.match(style, /\.meter :global\(\.bar\) \{ block-size: calc\(var\(--sp-050\) \+ var\(--sp-025\)\); background: var\(--bg-surface-sunken\); \}/);
  assert.match(style, /\.meter :global\(progress\.bar::-webkit-progress-bar\) \{ background: var\(--bg-surface-sunken\); \}/);
  assert.doesNotMatch(style, /\.meter[^}]*--bg-recess/);
});

test('a card draws the entry\'s state mark before its title, on the title\'s line (scene #s10c)', () => {
  const source = fs.readFileSync(path.join(sourceDir, 'WorkItemCard.svelte'), 'utf8');
  const head = source.split('<div class="head">')[1]?.split('</div>')[0] ?? '';
  assert.match(head, /\{#if state\}<span class="state">\{@render state\(\)\}<\/span>\{\/if\}/, 'the mark stands in the head');
  assert.ok(head.indexOf('render state()') < head.indexOf('class="title"'), 'before the title');
});

test('a card\'s parent takes its own line, and the bar stands under it before the count (scenes #s5, #s6e)', () => {
  const source = fs.readFileSync(path.join(sourceDir, 'WorkItemCard.svelte'), 'utf8');
  const markup = source.split('<style>')[0];
  assert.match(style, /\.parent \{[^}]*flex: 1 0 100%;/, 'the parent fills its line');
  assert.ok(markup.indexOf('class="meter"') < markup.indexOf('class="count"'), 'the bar first, then the count');
});
