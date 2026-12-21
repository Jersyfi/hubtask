// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// SyncStatus (design-system.md §11.6), read without a browser: a refused change's acts. A file kept
// for a full workspace is sent again or dismissed (offline-sync.md §1); a conflict only resolves.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const source = fs.readFileSync(path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src', 'SyncStatus.svelte'), 'utf8');
const markup = source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>'));

test('a refused change that resolves and may be dismissed draws both acts', () => {
  assert.match(source, /readonly dismissible\?: boolean;/, 'a refused change cannot say it may be dismissed beside its resolve');
  assert.match(markup, /\{#if onDismiss && dismissLabel && \(!change\.onResolve \|\| change\.dismissible\)\}/, 'Dismiss is drawn only without a resolve');
});

test('a resolve under way shows that it works, and keeps its place and its name', () => {
  assert.match(source, /readonly isResolving\?: boolean;/);
  assert.match(markup, /<Button size="sm" tone="primary" isBusy=\{change\.isResolving\} onclick=\{change\.onResolve\}>/);
});

test('Dismiss beside a resolve under way says why it cannot be pressed', () => {
  assert.match(source, /readonly dismissDisabledReason\?: string;/);
  assert.match(markup, /<Button size="sm" tone="secondary" disabledReason=\{change\.dismissDisabledReason\} onclick=\{\(\) => onDismiss\(change\.id\)\}>/);
});
