// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { values } from '@hubtask/design-system';

import { needsPlate, plateBases, platesOf, sampleOf } from './plate.ts';

const BASES = { light: values.light.bg.canvas, dark: values.dark.bg.canvas };

/** `count` pixels, each the same RGBA. */
const paint = (rgba: readonly number[], count = 4): number[] => Array.from({ length: count }, () => [...rgba]).flat();
const CLEAR = [0, 0, 0, 0];

// UC-CNV-08 check 9: each table row is a picture, and where it stands on a plate in each light.
const CASES: readonly { what: string; pixels: number[]; light: boolean; dark: boolean }[] = [
  { what: 'dark line art (a near-black grey on transparency)', pixels: [...paint(CLEAR, 12), ...paint([0x1f, 0x1f, 0x1f, 255])], light: false, dark: true },
  { what: 'light line art (a near-white grey on transparency)', pixels: [...paint(CLEAR, 12), ...paint([0xf5, 0xf5, 0xf5, 255])], light: true, dark: false },
  { what: 'an opaque dark picture, a photo', pixels: paint([0x1f, 0x1f, 0x1f, 255], 16), light: false, dark: false },
  { what: 'an opaque light picture', pixels: paint([0xf5, 0xf5, 0xf5, 255], 16), light: false, dark: false },
  { what: 'dark art whose only see-through pixel is half see-through', pixels: [...paint([0x1f, 0x1f, 0x1f, 255], 15), ...paint([0x1f, 0x1f, 0x1f, 128], 1)], light: false, dark: true },
  { what: 'see-through art that stands out in both lights (a mid grey)', pixels: [...paint(CLEAR, 12), ...paint([0x76, 0x76, 0x76, 255])], light: false, dark: false },
];

for (const { what, pixels, light, dark } of CASES) {
  test(`UC-CNV-08 check 9: ${what} stands on a plate ${[light && 'in light', dark && 'in dark'].filter(Boolean).join(' and ') || 'in neither light'}`, () => {
    const sample = sampleOf(pixels);
    assert.ok(sample, 'a picture that paints has a sample');
    assert.deepEqual(platesOf(sample, BASES), { light, dark });
  });
}

test('a picture is see-through where any pixel\'s opacity is under 255', () => {
  assert.equal(sampleOf(paint([0x1f, 0x1f, 0x1f, 255], 16))?.isSeeThrough, false);
  assert.equal(sampleOf([...paint([0x1f, 0x1f, 0x1f, 255], 15), ...paint([0x1f, 0x1f, 0x1f, 254], 1)])?.isSeeThrough, true);
});

test('the luminance is what the picture paints, each pixel weighed by its opacity', () => {
  // Transparent white counts for nothing: the dark art's luminance is the dark ink's alone.
  const art = sampleOf([...paint([255, 255, 255, 0], 12), ...paint([0x1f, 0x1f, 0x1f, 255])]);
  const ink = sampleOf(paint([0x1f, 0x1f, 0x1f, 255]));
  assert.ok(art && ink);
  assert.equal(art.luminance, ink.luminance);
});

test('a picture that paints nothing has no sample, and so no plate', () => {
  assert.equal(sampleOf(paint(CLEAR, 16)), undefined);
  assert.equal(sampleOf([]), undefined);
  assert.deepEqual(platesOf(undefined, BASES), { light: false, dark: false });
});

test('the floor is 3:1: a base the picture stands at least 3:1 against needs no plate', () => {
  const dark = sampleOf([...paint(CLEAR, 12), ...paint([0x1f, 0x1f, 0x1f, 255])]);
  assert.ok(dark);
  assert.equal(needsPlate(dark, values.light.bg.surface), false, 'dark art on white');
  assert.equal(needsPlate(dark, values.dark.bg.canvas), true, 'dark art on the dark board');
  // A base that is no `#rrggbb` is not measured, and gets no plate.
  assert.equal(needsPlate(dark, 'var(--bg-canvas)'), false);
});

test('UC-CNV-08 check 9 on a coloured board: the stage, the embed and an export measure against the colour\'s tone; Default keeps their bases', () => {
  assert.deepEqual(plateBases('stage', 'AMBER'), { light: values.light.board.paper.amber, dark: values.dark.board.paper.amber });
  assert.deepEqual(plateBases('embed', 'GREEN'), { light: values.light.board.paper.green, dark: values.dark.board.paper.green });
  assert.deepEqual(plateBases('export', 'BLUE'), { light: values.light.board.paper.blue, dark: values.dark.board.paper.blue });
  assert.deepEqual(plateBases('stage', 'DEFAULT'), plateBases('stage'));
  assert.deepEqual(plateBases('embed', 'DEFAULT'), { light: values.light.bg.surfaceSunken, dark: values.dark.bg.surfaceSunken });
  assert.deepEqual(plateBases('preview', 'VIOLET'), plateBases('preview'), 'the import preview takes no colour (D-72)');
});
