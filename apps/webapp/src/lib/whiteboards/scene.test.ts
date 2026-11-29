// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { sceneKey } from './scene.ts';

const shape = { id: 'a', kind: 'SHAPE', height: 70, locked: false, shape: 'ELLIPSE', text: 'Start', width: 160, x: 0, y: 0, color_token: null };
const line = { id: 'e', kind: 'CONNECTOR', from: 'a', to: 'b', text: '', x: 0, y: 0, width: 0, height: 0 };
const saved = [shape, line];

test('the scene the server holds and the same scene drawn again have one key, whatever the order of fields and the defaults', () => {
  const drawn = [
    { id: 'a', kind: 'SHAPE', x: 0, y: 0, width: 160, height: 70, text: 'Start', shape: 'ELLIPSE' },
    { id: 'e', kind: 'CONNECTOR', x: 0, y: 0, width: 0, height: 0, from: 'a', to: 'b' },
  ];
  assert.equal(sceneKey(drawn), sceneKey(saved));
});

test('a change of any kind changes the key: a moved, recoloured, locked, reordered or removed element', () => {
  const base = sceneKey(saved);
  for (const changed of [
    [{ ...shape, x: 10 }, line],
    [{ ...shape, color_token: 'red' }, line],
    [{ ...shape, locked: true }, line],
    [line, shape],
    [shape],
  ]) assert.notEqual(sceneKey(changed), base, JSON.stringify(changed));
});

/**
 * Each kind as the server answers it since scene version 2 (`ElementsOutput`): every member the
 * kind carries written, at its default, beside the bare object a live document of before holds.
 */
const answered: Record<string, [Record<string, unknown>, Record<string, unknown>]> = {
  STICKY: [{ rotation: 0, text_size: 14, text_align: 'LEFT' }, {}],
  SHAPE: [{ shape: 'RECTANGLE', stroke_token: null, fill: 'SOLID', rotation: 0, text_size: 14, text_align: 'CENTER', stroke_width: 'THIN', stroke_style: 'SOLID' }, {}],
  TEXT: [{ rotation: 0, text_size: 14, text_align: 'LEFT' }, {}],
  CONNECTOR: [{ from: null, to: null, route: 'STRAIGHT', start: 'NONE', end: 'ARROW', text_size: 14, stroke_width: 'MEDIUM', stroke_style: 'SOLID' }, {}],
  FRAME: [{ text_size: 14, stroke_width: 'THIN', stroke_style: 'SOLID' }, {}],
  CARD: [{}, { target: { kind: 'ENTRY', id: 'e1' } }],
  STROKE: [{ pen: 'PEN', stroke_width: 'MEDIUM', stroke_style: 'SOLID' }, { points: [0, 0, 1, 1] }],
  LINK: [{}, { url: 'https://example.org/' }],
  IMAGE: [{ rotation: 0 }, { media_id: 'm1' }],
  FILE: [{}, { media_id: 'm1' }],
  TABLE: [{ text_size: 14, text_align: 'LEFT', head: true }, { rows: 1, cols: 1, cells: [['Risk']] }],
};

test('per kind, an answer with every default of version 2 written and the bare object drawn from a live document have one key', () => {
  for (const [kind, [defaults, own]] of Object.entries(answered)) {
    const bare = { id: 'o', kind, x: 1, y: 2, width: 30, height: 40, ...own };
    const answer = { ...bare, text: '', color_token: null, locked: false, ...defaults };
    assert.equal(sceneKey([answer]), sceneKey([bare]), kind);
  }
});

test('a member away from its kind\'s default, a member no kind knows and a kind this client does not know still differ', () => {
  const differences: [Record<string, unknown>, Record<string, unknown>][] = [
    [{ kind: 'STICKY', text_size: 18 }, { kind: 'STICKY' }],
    [{ kind: 'STICKY', text_align: 'CENTER' }, { kind: 'STICKY' }],
    [{ kind: 'SHAPE', text_align: 'LEFT' }, { kind: 'SHAPE' }],
    [{ kind: 'SHAPE', fill: 'NONE' }, { kind: 'SHAPE' }],
    [{ kind: 'CONNECTOR', stroke_width: 'THIN' }, { kind: 'CONNECTOR' }],
    [{ kind: 'FRAME', stroke_width: 'MEDIUM' }, { kind: 'FRAME' }],
    [{ kind: 'TABLE', head: false }, { kind: 'TABLE' }],
    [{ kind: 'IMAGE', rotation: 90 }, { kind: 'IMAGE' }],
    [{ kind: 'STICKY', glow: 0 }, { kind: 'STICKY' }],
    [{ kind: 'STICKY', glow: false }, { kind: 'STICKY' }],
    [{ kind: 'HEXGRID', text_size: 14 }, { kind: 'HEXGRID' }],
    [{ kind: 'HEXGRID', text: '' }, { kind: 'HEXGRID' }],
  ];
  for (const [one, other] of differences) {
    assert.notEqual(sceneKey([{ id: 'o', ...one }]), sceneKey([{ id: 'o', ...other }]), JSON.stringify(one));
  }
});
