// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// SettingsSection (design-system.md §4, L3), read without a browser: the only section of a page
// keeps its heading in the outline and out of sight, so the page's title is not said twice.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const read = (name) => fs.readFileSync(path.join(sourceDir, name), 'utf8');
const markupOf = (source) => source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>'));

test('a hidden title stays a heading of its level, read by assistive technology only', () => {
  const head = read('_RegionHead.svelte');
  assert.match(head, /isTitleHidden\?: boolean/);
  assert.match(markupOf(head), /<VisuallyHidden as=\{`h\$\{level\}`\} \{id\}>\{title\}<\/VisuallyHidden>/);
  assert.match(markupOf(head), /\{#if !isTitleHidden\}<svelte:element this=\{`h\$\{level\}`\} class="name"/,
    'the visible heading is drawn beside the hidden one');
});

test('the section hands the question to its heading, and its acts only when it has one', () => {
  const section = read('SettingsSection.svelte');
  assert.match(section, /isTitleHidden\?: boolean/);
  assert.match(markupOf(section), /<RegionHead \{title\} \{isTitleHidden\}/);
  assert.match(markupOf(section), /acts=\{viewAsFile \? file : undefined\}/,
    'an empty acts snippet would keep a line under a hidden title');
});

test('cards on the canvas stand in the region without its frame', () => {
  const section = read('SettingsSection.svelte');
  assert.match(section, /content\?: 'rows' \| 'cards'/);
  assert.match(markupOf(section), /<div class="region" data-content=\{content\}>/);
  const style = section.slice(section.indexOf('<style>'));
  assert.match(style, /\.region\[data-content='cards'\] \{[^}]*border: 0;[^}]*background: none;[^}]*overflow: visible;/,
    'the cards carry their own hairline; a frame around them would draw a second one');
});
