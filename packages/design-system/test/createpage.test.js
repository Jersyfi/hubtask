// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A filled CreatePage on a phone, a Dialog that is a step of it and a Disclosure that is a row of
// its form (design-system.md §4), checked
// without a browser as a reading of their source - the bargain `conventions.test.js` makes. The
// walk that draws them is the webapp's `createhub` suite.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const read = (file) => fs.readFileSync(path.join(sourceDir, file), 'utf8');
const parts = (source) => ({
  markup: source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>')),
  style: source.slice(source.indexOf('<style>')),
});

test('a filled create page draws its primary once more in a bar at the foot, only below medium', () => {
  const { markup, style } = parts(read('CreatePage.svelte'));
  assert.match(markup, /\{#if isFilled && head\.primary\?\.onclick && !refused\}/, 'the foot is a filled page’s, and not over a refusal');
  assert.match(markup, /<div class="thumb"[^\n]*\n\s*<Button tone="primary" isFull onclick=\{head\.primary\.onclick\} disabledReason=\{head\.primary\.disabledReason\}/,
    'the foot holds the head’s primary across the width, with its reason');
  assert.match(style, /\.thumb \{ display: none; \}/, 'the foot is not drawn from medium up');
  const phone = style.slice(style.indexOf('@media (width < 600px)'));
  assert.match(phone, /\[data-page-kind\] > header \.actions\) \{ display: none; \}/, 'the head’s actions give way to ✕ and the foot');
  assert.match(phone, /\.thumb \{[^}]*position: sticky;[^}]*inset-block-end: 0;/, 'the foot stays at the bottom of the screen');
  assert.match(phone, /env\(safe-area-inset-bottom, 0\)/, 'the foot stands above the safe area');
  assert.match(phone, /env\(safe-area-inset-top, 0\)/, 'the bar stands under the safe area');
});

test('the foot of a filled create page rides above the on-screen keyboard', () => {
  const source = read('CreatePage.svelte');
  assert.match(source, /window\.innerHeight - seen\.height - seen\.offsetTop/, 'the keyboard is measured from the visual viewport');
  assert.match(source, /style:inset-block-end=\{keyboardInset > 0 \? `\$\{keyboardInset\}px` : undefined\}/, 'the foot stands on it');
});

test('a dialog that is a step goes back with ‹ and its own name; every other keeps ✕ and the one name', () => {
  const { markup } = parts(read('Dialog.svelte'));
  assert.match(markup, /\{#if isStep\}[\s\S]*?<IconButton icon="chevron-left" label=\{dismissLabel\}/, 'a step’s way out is ‹, named in words');
  assert.match(markup, /\{:else\}\s*<span class="dismiss"[^>]*><IconButton icon="x" label=\{closeName\(\) \?\? dismissLabel\}/, 'every other dialog keeps ✕');
});

test('✕ or Cancel, not both: a foot that draws a way out hides the head\'s ✕, but a full screen keeps it', () => {
  const { markup, style } = parts(read('Dialog.svelte'));
  assert.match(markup, /<span class="dismiss" data-foot-exit=\{actions && !hasCloseControl \? '' : undefined\}>/, 'the ✕ is not marked where the foot may hold the way out');
  assert.match(style, /\.panel:has\(\.actions :global\(\.button:not\(\[data-tone='primary'\], \[data-tone='danger'\]\)\)\) \.dismiss\[data-foot-exit\] \{ display: none; \}/, 'the ✕ stays beside a foot that draws a way out');
  assert.match(style, /\.dialog\[data-size='m'\] \.panel:has\(\.actions\) \.dismiss\[data-foot-exit\],\s*\.dialog\[data-size='l'\] \.panel:has\(\.actions\) \.dismiss\[data-foot-exit\] \{ display: inline-flex; \}/, 'a full-screen dialog loses its only way out');
});

test('a disclosure that is a row of a form stands the column’s width at a thumb’s height, its chevron at the end', () => {
  const { style } = parts(read('Disclosure.svelte'));
  const row = /\[data-tone='row'\] \.toggle \{([^}]*)\}/.exec(style)?.[1] ?? '';
  assert.match(row, /align-self: stretch;/, 'the row is not the column’s width');
  assert.match(row, /min-block-size: var\(--layout-target\);/, 'the row is below a thumb’s target');
  assert.match(row, /border: var\(--bw-hairline\) solid var\(--border-subtle\);/, 'the row has no edge');
  assert.match(style, /\[data-tone='row'\] \.chevron \{ order: 1; \}/, 'the chevron is not at the row’s end');
});

test('a row of a form shows what is chosen at its end, before the chevron', () => {
  const source = read('Disclosure.svelte');
  assert.match(source, /\{#if value\}<span class="value">\{@render value\(\)\}<\/span>\{\/if\}\s*<\/button>/, 'the value is not drawn in the row, after its label');
  assert.match(source, /\[data-tone='row'\] \.value \{[^}]*margin-inline-start: auto;/, 'the value does not stand at the row’s end');
});
