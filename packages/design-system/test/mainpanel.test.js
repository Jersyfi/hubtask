// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// MainPanel (design-system.md §4, wave 5), read without a browser: a panel over the main area,
// raised beside a sidebar that stays usable - a region with its heading and its close, not a
// dialog - whose first field takes the focus once it is drawn.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const file = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src', 'MainPanel.svelte');
const source = fs.existsSync(file) ? fs.readFileSync(file, 'utf8') : '';
const markup = source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>'));
const style = source.slice(source.indexOf('<style>'));

test('the panel is a named region with its heading and a close, never a modal dialog', () => {
  assert.match(markup, /<section class="main-panel" aria-labelledby=\{titleId\}/);
  assert.match(markup, /<h2 class="title" id=\{titleId\}[^>]*>\{title\}<\/h2>/);
  assert.match(markup, /<IconButton icon="x" label=\{dismissLabel\}[^>]*onclick=\{onClose\}/);
  assert.doesNotMatch(source, /showModal|role="dialog"|aria-modal/, 'the sidebar beside it stays usable');
});

test('where its opener is gone, the focus goes to the control the caller names in its place', () => {
  assert.match(source, /returnTo\?: string;/);
  assert.match(source, /const opener = document\.activeElement === document\.body \? null : document\.activeElement;/);
  assert.match(source, /queueMicrotask\(\(\) => \{[^}]*if \(focusReturn\(opener\)\) return;\s*if \(returnTo\) document\.querySelector<HTMLElement>\(returnTo\)\?\.focus\(\);/);
});

test('without a field it takes the focus on its heading, and hands it to a field drawn later', () => {
  assert.match(markup, /<h2 class="title" id=\{titleId\} tabindex="-1" bind:this=\{heading\}>\{title\}<\/h2>/);
  assert.match(source, /if \(!focusField\(\)\) \{\s*heading\?\.focus\(\);/);
  assert.match(source, /active !== heading && panel\.contains\(active\)/);
});

test('Escape closes it as the weakest layer, after a menu opened inside it', () => {
  assert.match(source, /layers\.open\('overlay', onClose\)/);
});

test('its first field takes the focus once it is drawn, and the focus goes back on close', () => {
  assert.match(source, /const FIELD = 'input:not\(\[type="hidden"\]\), textarea, select'/);
  assert.match(source, /focusReturn\(opener\)/);
});

test('it stands raised on the surface: a hairline, the large corner and the overlay shadow', () => {
  assert.match(style, /\.main-panel \{[^}]*background: var\(--bg-surface\);[^}]*border: var\(--bw-hairline\) solid var\(--border-subtle\);[^}]*border-radius: var\(--r-lg\);[^}]*box-shadow: var\(--shadow-overlay\);/);
  assert.match(style, /\.head \{[^}]*border-block-end: var\(--bw-hairline\) solid var\(--border-subtle\);/);
});
