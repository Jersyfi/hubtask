// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { toSvg, type Element } from '../src/index.ts';

const OPTIONS = { widths: { THIN: 1.5, MEDIUM: 1.75, THICK: 3 }, title: 't', unavailable: '', colours: { paper: 'paper', surface: 'surface', ink: 'ink', line: 'line', label: () => undefined } };

test('UC-CNV-03 check 14: a picture of a board draws no background pattern, on paper or without it', () => {
  const elements: Element[] = [
    { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 200, height: 160, text: 'Lines behind me' },
    { id: 'f1', kind: 'FRAME', x: -40, y: -40, width: 400, height: 300, text: 'Plan' },
  ];
  for (const isPaperless of [false, true]) {
    const svg = toSvg(elements, { ...OPTIONS, isPaperless });
    assert.ok(!/<pattern\b/u.test(svg), 'the picture holds a pattern');
    assert.ok(!svg.includes('wb-dots') && !svg.includes('wb-lines') && !svg.includes('wb-grid'), 'the picture names the board\'s pattern');
  }
});
