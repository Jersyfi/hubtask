// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: the bar's marks on a whole text, which UC-CNV-01 check 19's walk drives.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { hasMark, withMark } from './marks.ts';

test('a mark is pressed only where every word carries it; a text without words carries none', () => {
  assert.equal(hasMark('**ganz fett**', 'bold'), true);
  assert.equal(hasMark('**halb** fett', 'bold'), false);
  assert.equal(hasMark('', 'bold'), false);
  assert.equal(hasMark('*a* und *b*', 'italic'), false);
  assert.equal(hasMark('- eins\n- zwei', 'list'), true);
  assert.equal(hasMark('- eins\nzwei', 'list'), false);
  assert.equal(hasMark('', 'list'), false);
});

test('bold, italic and list given to and taken from every word and line, the other words kept', () => {
  assert.equal(withMark('fett und `code`', 'bold', true), '**fett und `code`**');
  assert.equal(withMark('**fett**', 'bold', false), 'fett');
  assert.equal(withMark('snake_case', 'italic', true), '*snake_case*');
  assert.equal(withMark('eins\n2. zwei', 'list', true), '- eins\n- zwei');
  assert.equal(withMark('- eins\n- zwei', 'list', false), 'eins\nzwei');
  assert.equal(hasMark(withMark('a *b* c', 'italic', true), 'italic'), true);
});
