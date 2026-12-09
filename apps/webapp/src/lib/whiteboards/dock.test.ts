// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { PEN_DEFAULTS } from '../pens.ts';
import { DOCK, afterUse, dockGroups, opensOptions, penTool, phoneDock, toolOfKey } from './dock.ts';

test('is grouped move · create · draw · conversation with the concept shortcuts', () => {
  assert.deepEqual(DOCK.map((g) => g.group), ['move', 'create', 'draw', 'conversation']);
  assert.equal(DOCK.flatMap((g) => g.tools.map((each) => each.key)).join(''), 'VHNRTLFPMEC');
});

test('chooses a tool by its key, never with a modifier', () => {
  assert.equal(toolOfKey('n', false), 'STICKY');
  assert.equal(toolOfKey('H', false), 'HAND');
  assert.equal(toolOfKey('c', true), undefined);
  assert.equal(toolOfKey('x', false), undefined);
  assert.equal(toolOfKey('Enter', false), undefined);
});

test('springs back to select after one use unless held', () => {
  assert.equal(afterUse('STICKY', false), 'select');
  assert.equal(afterUse('STICKY', true), 'STICKY');
  assert.equal(afterUse('COMMENT', false), 'select');
  assert.equal(afterUse('STROKE', false), 'STROKE');
  assert.equal(afterUse('HAND', false), 'HAND');
});

test('a phone\'s dock holds select, note, text and comment for a writer, select and the hand for a reader (§11.5, §11.6)', () => {
  assert.deepEqual(phoneDock(true), ['select', 'STICKY', 'TEXT', 'COMMENT']);
  assert.deepEqual(phoneDock(false), ['select', 'HAND']);
});

test('a phone\'s dock holds the chosen pen, marker or eraser after select, in select\'s group (UC-CNV-01/28)', () => {
  assert.deepEqual(phoneDock(true, 'STROKE'), ['select', 'STROKE', 'STICKY', 'TEXT', 'COMMENT']);
  assert.deepEqual(phoneDock(true, 'ERASER'), ['select', 'ERASER', 'STICKY', 'TEXT', 'COMMENT']);
  assert.deepEqual(phoneDock(true, 'SHAPE'), ['select', 'STICKY', 'TEXT', 'COMMENT']);
  assert.deepEqual(phoneDock(false, 'STROKE'), ['select', 'HAND']);
  const groups = dockGroups(true, true, 'HIGHLIGHTER').map((group) => [group.group, group.tools.map((each) => `${each.tool}:${each.key}`)]);
  assert.deepEqual(groups, [['move', ['select:V', 'HIGHLIGHTER:M']], ['create', ['STICKY:N', 'TEXT:T']], ['draw', []], ['conversation', ['COMMENT:C']]]);
  assert.deepEqual(dockGroups(false, true, 'HIGHLIGHTER'), DOCK.map((group) => ({ group: group.group, tools: [...group.tools] })), 'a wider dock is moved about');
});

test('a second press of the chosen pen or marker opens its options; a double click\'s second press, another tool and the eraser do not (UC-CNV-01/28)', () => {
  assert.equal(opensOptions('STROKE', 'STROKE', false), true);
  assert.equal(opensOptions('HIGHLIGHTER', 'HIGHLIGHTER', false), true);
  assert.equal(opensOptions('STROKE', 'STROKE', true), false);
  assert.equal(opensOptions('select', 'STROKE', false), false);
  assert.equal(opensOptions('ERASER', 'ERASER', false), false);
});

test('the pens carry their colour as a tone, the options mark, and their colour and width in words (UC-CNV-01/28)', () => {
  const t = (code: string, params?: Readonly<Record<string, string>>) => (params ? `${code}${JSON.stringify(params)}` : code.split('.').pop() ?? code);
  const pens = { ...PEN_DEFAULTS, PEN: { color: 'blue', width: 'THICK', style: 'DASHED' } } as const;
  assert.deepEqual(penTool('STROKE', pens, t), {
    hasFan: true, tone: { colour: 'blue', isSeeThrough: false }, detail: 'app.whiteboards.tool_detail_pen{"colour":"blue","width":"line_width_thick"}',
    summary: 'app.whiteboards.pen_summary{"colour":"blue","width":"line_width_thick","style":"line_style_dashed"}',
  });
  assert.deepEqual(penTool('HIGHLIGHTER', pens, t), {
    hasFan: true, tone: { colour: 'amber', isSeeThrough: true }, detail: 'app.whiteboards.tool_detail_marker{"colour":"amber","width":"line_width_medium"}',
    summary: 'app.whiteboards.marker_summary{"colour":"amber","width":"line_width_medium"}',
  });
});
