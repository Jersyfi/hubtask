// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { toSvg, type Element } from '../src/index.ts';

const OPTIONS = { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, title: 't', unavailable: '', colours: { paper: 'paper', surface: 'surface', ink: 'ink', line: 'line', label: () => undefined } };
const GLYPH = { inner: '<path d="M1 1"/>', side: 12, air: 4, stroke: 2 };
const note = (id: string, text: string): Element => ({ id, kind: 'STICKY', x: 0, y: 0, width: 200, height: 160, text });

test('D-24: a covered note is drawn as bars, one per laid line, with the eye-off mark and "Covered" at its foot, and holds no character of its words', () => {
  const words = 'Secret plan for the next quarter and the one after it';
  const svg = toSvg([note('a', words)], { ...OPTIONS, covered: (e) => (e.id === 'a' ? 'Covered' : undefined), coverGlyph: GLYPH, maker: () => 'Mara' });
  for (const word of words.split(' ')) assert.ok(!new RegExp(`>[^<]*\\b${word}\\b`, 'u').test(svg), `the picture holds "${word}"`);
  assert.ok(!svg.includes('█'), 'the picture holds a block character');
  assert.ok(!svg.includes('Mara'), 'a covered note names its maker');
  const bars = svg.match(/<rect [^>]*fill-opacity="0\.35"[^>]*\/>/gu) ?? [];
  assert.ok(bars.length >= 2, `a covered note of two lines or more draws ${bars.length} bars`);
  assert.ok(bars.every((bar) => /fill="ink"/u.test(bar)), 'a bar is not in the note\'s ink');
  assert.match(svg, />Covered<\/text>/u, 'the foot does not say "Covered"');
  assert.ok(svg.includes(GLYPH.inner), 'the foot does not draw the eye-off glyph');
});

test('D-24: a note that is not covered draws its words and its maker, and no bar', () => {
  const svg = toSvg([note('b', 'Pairing worked')], { ...OPTIONS, covered: () => undefined, coverGlyph: GLYPH, maker: () => 'Mara' });
  assert.match(svg, /Pairing/u);
  assert.match(svg, />Mara</u);
  assert.ok(!svg.includes('fill-opacity="0.35"'), 'a note that is not covered draws bars');
  assert.ok(!svg.includes('Covered'));
});

test('D-24: a covered shape and a covered text draw bars and the glyph alone, as the screen does', () => {
  const shape: Element = { id: 's', kind: 'SHAPE', shape: 'RECTANGLE', x: 0, y: 0, width: 200, height: 120, text: 'Hidden idea' };
  const text: Element = { id: 't', kind: 'TEXT', x: 300, y: 0, width: 200, height: 40, text: 'Hidden line' };
  const svg = toSvg([shape, text], { ...OPTIONS, covered: () => 'Covered', coverGlyph: GLYPH });
  assert.ok(!svg.includes('Hidden'), 'a covered shape or text holds its words');
  assert.equal((svg.match(/fill-opacity="0\.35"/gu) ?? []).length, 2, 'each draws one bar for its one line');
  assert.equal(svg.split(GLYPH.inner).length - 1, 2, 'each draws the glyph');
  assert.ok(!svg.includes('>Covered<'), 'a shape or a text writes the word');
});
