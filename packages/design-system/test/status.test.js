// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No status in a component is told by colour alone (design-system.md §6 rule 3). The rule and its
// reasons are in build/lint-status.js; the web app runs the same check over its own tree.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { DECLARED_PAIRS, findViolations, lint, selftest } from '../build/lint-status.js';

const sourceDir = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');

test('the status gate catches every planted shape before it is trusted', () => {
  assert.equal(selftest(), true);
});

test('no component tells a status by colour alone', () => {
  const found = lint(sourceDir).map((v) => `${path.relative(sourceDir, v.file)}:${v.line} ${v.what}`);
  assert.deepEqual(found, []);
});

test('a declared pair is a border in its own file and nothing else', () => {
  const css = (rule) => `<div></div>\n<style>\n${rule}\n</style>\n`;
  for (const [file, token] of DECLARED_PAIRS) {
    const variable = `var(--${token.replaceAll('.', '-')})`;
    assert.deepEqual(findViolations(file, css(`.a { border: 1px solid ${variable}; }`)), [], `${file} may draw ${token} as a border`);
    assert.notDeepEqual(findViolations(file, css(`.a { color: ${variable}; }`)), [], `${file} may not colour text with ${token}`);
  }
});

test('in SVG a fill with a status surface is the surface under the words drawn in the same group', () => {
  const svg = (rules) => `<svg></svg>\n<style>\n${rules}\n</style>\n`;
  const filled = `.state { fill: var(--status-info-surface); }\n.state .word { fill: var(--status-info-text); }`;
  assert.deepEqual(findViolations('Board.svelte', svg(filled)), [], 'a group filled with the info surface does not count as its surface');
  const bare = `.state .word { fill: var(--status-info-text); }`;
  assert.notDeepEqual(findViolations('Board.svelte', svg(bare)), [], 'words in a status colour without any surface pass');
  const accent = `.state { fill: var(--status-info-accent); }\n.state .word { fill: var(--status-info-text); }`;
  assert.notDeepEqual(findViolations('Board.svelte', svg(accent)), [], 'an accent fill counts as a surface');
});
