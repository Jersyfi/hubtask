// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Callout (design-system.md §4, wave 4), read without a browser: the neutral tone is the scenes'
// quiet message, a note that reports no status.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const source = fs.readFileSync(path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src', 'Callout.svelte'), 'utf8');
const style = source.slice(source.indexOf('<style>'));

test('a callout takes the neutral tone beside the four status tones', () => {
  assert.match(source, /tone\?: StatusTone \| 'neutral'/);
});

test('the neutral tone draws the neutral surface and its text, with no rule at the start', () => {
  assert.match(style, /\.note\[data-tone='neutral'\] \{[^}]*--note-surface: var\(--status-neutral-surface\);[^}]*--note-accent: var\(--status-neutral-text\);[^}]*border-inline-start: 0;/);
  assert.match(style, /\.note\[data-tone='neutral'\] \.text \{ color: var\(--status-neutral-text\); \}/,
    'the prose of a neutral note is the scenes’ neutral text, not the secondary reading colour');
});
