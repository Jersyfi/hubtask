// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Button (design-system.md §4, wave 1), read without a browser: an icon after the label, where the
// press unfolds what it controls (#s10h, the chevron after *Options*).

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const source = fs.readFileSync(path.join(sourceDir, 'Button.svelte'), 'utf8');
const markup = source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>'));

test('an icon after the label is drawn after it, whatever stands before it', () => {
  assert.match(source, /iconEnd\?: IconName;/);
  const label = markup.indexOf('<span class="label">');
  const after = markup.indexOf('{#if iconEnd}<Icon name={iconEnd} size="sm" />{/if}');
  assert.ok(label > 0 && after > label, 'the icon after the label is not drawn after it');
});
