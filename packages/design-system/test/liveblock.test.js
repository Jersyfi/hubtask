// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// LiveBlock (design-system.md §4, wave 7), read without a browser: a head whose original could not
// be read says so in words beside a mark, and offers to read it again (scene `live-embed-failed`).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const source = fs.readFileSync(path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src', 'LiveBlock.svelte'), 'utf8');
const markup = source.slice(source.indexOf('</script>'), source.indexOf('<style>'));
const style = source.slice(source.indexOf('<style>'));

test('a failed head takes its words and the way to read again as props', () => {
  assert.match(source, /failedLabel\?: string;/);
  assert.match(source, /retryLabel\?: string;/);
  assert.match(source, /onretry\?: \(\) => void;/);
});

test('a failed head says so in words beside a mark, in the danger text, and shows no Live', () => {
  assert.match(markup, /\{#if failedLabel\}[\s\S]*class="failed"[\s\S]*<Icon name="triangle-alert"[\s\S]*\{failedLabel\}/);
  assert.match(markup, /\{#if failedLabel\}[^]*\{:else\}[^]*\{#if liveLabel\}[^]*\{\/if\}\s*\{\/if\}/, 'a failed head still shows Live');
  assert.match(style, /\.failed \{[^}]*color: var\(--text-danger\);/);
});

test('Try again is a button with its words and a mark, shown only with its action', () => {
  assert.match(markup, /\{#if retryLabel && onretry\}[\s\S]*<Button[^>]*icon="rotate-cw"[^>]*onclick=\{onretry\}[^>]*>\{retryLabel\}<\/Button>/);
});

// A failed head shows no name, only "…" while unread: the region is named by the failure's words,
// so a screen reader hears it (scene `live-embed-failed`, its accessibility note).
test('a failed head names its region by the failure', () => {
  assert.match(markup, /<section class="live" aria-label=\{failedLabel \?\? title\}/);
});
