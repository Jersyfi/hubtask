// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { toSvg, type Element } from '../src/index.ts';

const OPTIONS = { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, title: 't', unavailable: '', colours: { paper: 'paper', surface: 'surface', ink: 'ink', line: 'line', label: () => undefined } };
const picture = (id: string, rotation?: number): Element => ({ id, kind: 'IMAGE', media_id: `m-${id}`, x: 40, y: 60, width: 300, height: 200, ...(rotation ? { rotation } : {}) });
const PLATE = { fill: 'plate-fill', radius: 4 };

test('UC-CNV-03 check 15: a picture given a plate draws it as a rect of its box, its radius and fill, before its image', () => {
  const svg = toSvg([picture('a')], { ...OPTIONS, media: () => ({ href: 'data:image/png;base64,AA', plate: PLATE }) });
  const rect = /<rect x="40" y="60" width="300" height="200" rx="4" fill="plate-fill"\/>/u.exec(svg);
  assert.ok(rect, 'no plate of the picture\'s box');
  const image = svg.indexOf('<image href="data:image/png;base64,AA"');
  assert.ok(image > rect.index, 'the plate is not drawn before the picture');
});

test('UC-CNV-03 check 15: a turned picture\'s plate turns with it', () => {
  const svg = toSvg([picture('b', 30)], { ...OPTIONS, media: () => ({ href: 'data:image/png;base64,AA', plate: PLATE }) });
  assert.match(svg, /<g transform="rotate\([^"]+\)"><rect [^>]*fill="plate-fill"\/><image /u, 'the plate stands outside the picture\'s turn');
});

test('UC-CNV-03 check 15: a picture without a plate, and one whose bytes are missing, draw none', () => {
  const plain = toSvg([picture('c')], { ...OPTIONS, media: () => ({ href: 'data:image/png;base64,AA' }) });
  assert.equal((plain.match(/<rect /gu) ?? []).length, 1, 'a picture without a plate draws a rect beside the paper');
  const missing = toSvg([picture('d')], { ...OPTIONS, media: () => ({ name: 'd.png', plate: PLATE }) });
  assert.ok(!missing.includes('plate-fill'), 'a picture drawn as its place draws a plate');
});
