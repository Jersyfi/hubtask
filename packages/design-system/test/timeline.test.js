// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Timeline (design-system.md §4), checked without a browser: what a tree nested by level needs of
// the axis (scene #s9), as a reading of its source - the bargain `conventions.test.js` makes.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const source = fs.readFileSync(path.join(sourceDir, 'Timeline.svelte'), 'utf8');
const markup = source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>'));
const style = source.slice(source.indexOf('<style>'));

test('a row may carry its outline number, its level symbol and colour, and a strong title', () => {
  assert.match(source, /readonly outlineNumber\?: string;/);
  assert.match(source, /readonly icon\?: IconName;/);
  assert.match(source, /readonly colorToken\?: string;/);
  assert.match(source, /readonly hasStrongTitle\?: boolean;/);
  assert.match(source, /numberHead\?: string;/);
});

test('a numbered tree draws the number before the indent, on every row, under its head', () => {
  assert.match(markup, /\{#if isNumbered\}<span class="number" title=\{entry\.row\.outlineNumber\}>/);
  assert.match(markup, /<span class="head-number">\{numberHead\}<\/span>/);
  assert.match(style, /\.lead\[data-numbered\] \{ padding-inline-start: 0; \}/);
  assert.match(style, /\.lead\[data-numbered\]\[data-depth='4'\] \.number \{ margin-inline-end: var\(--sp-500\); \}/);
});

test('in the light look a bar takes its level colour, and a span without dates is hatched and dashed', () => {
  assert.match(markup, /data-color=\{isFilled && !entry\.row\.tone && entry\.row\.colorToken \? entry\.row\.colorToken : undefined\}/);
  assert.match(style, /\.cell\[data-color='amber'\] \{ --bar-bg: var\(--label-amber-bg\); --bar-fg: var\(--label-amber-fg\); \}/);
  assert.match(style, /\.cell\[data-filled\]\[data-summary\]\[data-color\] \{[^}]*repeating-linear-gradient\(135deg[^}]*border-block: var\(--bw-thick\) dashed var\(--bar-fg\);/);
});

test('a row with parts folds by its twist and by the arrow keys on its title', () => {
  assert.match(source, /readonly isOpen\?: boolean;/);
  assert.match(source, /readonly foldLabel\?: string;/);
  assert.match(source, /onFold\?: \(id: string\) => void;/);
  assert.match(markup, /<button type="button" class="fold" tabindex="-1" aria-label=\{entry\.row\.foldLabel\} aria-expanded=\{entry\.row\.isOpen\}/);
  assert.match(source, /event\.key === opens \? row\.isOpen === false : event\.key === folds && row\.isOpen === true/);
});

test('a row may carry a tag after its title', () => {
  assert.match(source, /readonly tag\?: string;/);
  assert.match(markup, /\{#if entry\.row\.tag\}<span class="tag">\{entry\.row\.tag\}<\/span>\{\/if\}/);
});

test('on a phone a numbered tree keeps its number narrow and drops the indent the number already says', () => {
  const phone = style.slice(style.lastIndexOf('@media (width < 600px)'));
  assert.match(phone, /\.lead\[data-numbered\] \.number \{ inline-size: auto; margin-inline-end: var\(--sp-100\); \}/);
  assert.match(phone, /\.lead\[data-depth='4'\] \{ padding-inline-start: var\(--sp-300\); \}/);
});

test('a numbered tree widens each title step by the number and the twist, and a tag gives way before the title', () => {
  assert.match(markup, /data-numbered=\{isNumbered \? '' : undefined\} bind:this=\{section\}/);
  assert.match(style, /\.timeline\[data-numbered\]\[data-title='1'\] \{ --title: calc\(var\(--sp-1600\) \+ var\(--layout-level-number\) \+ var\(--sp-300\)\); \}/);
  // The tag grows from nothing up to its own width into what the title leaves, so it gives way first.
  assert.match(style, /\.tag \{\n    flex: 1 1 0;\n    max-inline-size: max-content;\n    min-inline-size: 0;\n    overflow: hidden;\n    text-overflow: ellipsis;/);
  assert.match(style, /\.title:has\(\+ \.tag\) \{ flex: 0 1 auto; \}/);
});

test('in the light look a dated bar is filled in its level colour, its end marks drawn only under the pointer', () => {
  assert.match(style, /\.timeline\[data-look='light'\] \.cell\[data-filled\]\[data-color\]:not\(\[data-summary\]\):not\(\[data-milestone\]\):not\(\[data-done\]\):not\(\[data-point\]\) \{\n    background: var\(--bar-fg\);\n    box-shadow: none;\n  \}/);
  assert.match(style, /\.timeline\[data-look='light'\] \.cell\[data-filled\]\[data-color\] \.end::before \{ background: var\(--bg-surface\); visibility: hidden; \}/);
  assert.match(style, /\.timeline\[data-look='light'\] \.cell\[data-filled\]\[data-color\]:hover \.end::before \{ visibility: visible; \}/);
});

test('in the light look a date alone is a ring in its level colour, and only the Gantt bands a summary row', () => {
  // As specific as the outlined one-day bar it must win over, or the ring is drawn in the accent.
  assert.match(style, /\.timeline\[data-look='light'\] \.cell\[data-filled\]\[data-first\]\[data-last\]\[data-color\]\[data-point\]:not\(\[data-done\]\) \{ background: var\(--bg-surface\); box-shadow: inset 0 0 0 var\(--bw-thick\) var\(--bar-fg\); \}/);
  assert.match(style, /\.timeline\[data-look='light'\] \.cell\[data-filled\]\[data-first\]\[data-last\]\[data-color\]\[data-point\]\[data-done\] \{ background: var\(--bar-fg\); box-shadow: none; \}/);
  assert.match(style, /\.timeline\[data-look='gantt'\] \.row\[data-kind='summary'\] \{ background: var\(--bg-surface-sunken\);/);
  assert.doesNotMatch(style, /\n  \.row\[data-kind='summary'\] \{ background/);
});

test('a row\'s menu shows for its own open menu, not for a row whose parts are open', () => {
  assert.match(style, /\.row:not\(:hover, :focus-within, :has\(\.action \[aria-expanded='true'\]\)\) \.action:not\(:has\(button:not\(\[aria-haspopup\]\)\)\) \{/);
});

test('a numbered tree opens at its widest title step, as the scene\'s entry column, and the chart scrolls', () => {
  assert.match(source, /let fitting = isNumbered \? TITLE_STEPS - 1 : 1;/);
  assert.match(source, /for \(let step = TITLE_STEPS - 1; step > fitting; step -= 1\) \{/);
});

test('the word on the today line keeps a line of the axis to itself, under the ticks\' labels', () => {
  assert.match(markup, /<div class="axis" bind:this=\{axis\} data-marked=\{todayMark \? '' : undefined\}>/);
  assert.match(style, /\.axis\[data-marked\] \.tick \{ padding-block-end: calc\(var\(--sp-025\) \+ var\(--fs-075\) \* var\(--lh-normal\)\); \}/);
  assert.match(style, /\.today-mark \{[^}]*inset-block-end: var\(--sp-025\);/);
});
