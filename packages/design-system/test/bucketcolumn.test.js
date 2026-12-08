// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// BucketColumn (design-system.md §4, wave 3), checked without a browser: what a board split into
// lanes needs of a column, as a reading of its source - the bargain `conventions.test.js` makes.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const source = fs.readFileSync(path.join(sourceDir, 'BucketColumn.svelte'), 'utf8');
const markup = source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>'));
const style = source.slice(source.indexOf('<style>'));

test('a column is drawn whole, as its head alone, or as its cards in one lane', () => {
  assert.match(source, /part\?: 'column' \| 'head' \| 'cell';/);
  assert.match(source, /part = 'column',/);
});

test('a cell draws no head: its cards, its foot and why a carried card may not enter', () => {
  const cell = markup.slice(markup.indexOf("{#if part === 'cell'}"), markup.indexOf('{:else if isFolded}'));
  assert.ok(cell.length > 0, 'no cell form');
  assert.doesNotMatch(cell, /<header/);
  assert.match(cell, /<section class="column" data-part="cell" aria-label=\{name\}/);
  assert.match(cell, /class="refusal" role="status"/);
  assert.match(cell, /class="cards"/);
});

test('a head draws no cards and is no region of its own', () => {
  assert.match(markup, /aria-label=\{part === 'head' \? undefined : name\}/);
  assert.match(markup, /\{#if part === 'column'\}\s*<div class="cards"/);
});

test('split across lanes, a head and a cell take the width the board gives them', () => {
  assert.match(style, /\.column\[data-part\] \{ inline-size: auto; \}/);
});

test('a head may draw its name as the caller does, and a reader still hears the name', () => {
  assert.match(source, /title\?: Snippet;/);
  assert.match(markup, /\{#if title\}<VisuallyHidden>\{name\}<\/VisuallyHidden><span aria-hidden="true">\{@render title\(\)\}<\/span>\{:else\}\{name\}\{\/if\}/);
});

test('the done column can say in words that it means done, in its head and folded', () => {
  assert.match(source, /doneTag\?: string;/);
  const tags = markup.match(/\{#if isDoneBucket && doneTag\}\s*<Badge tone="success" size="sm">\{doneTag\}<\/Badge>/g) ?? [];
  assert.equal(tags.length, 2, 'the tag stands in the folded head and in the head');
});
