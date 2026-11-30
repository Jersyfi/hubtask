// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { KNOWN_KINDS, type ElementKind } from '@hubtask/whiteboard';

import { rendererOf } from './pick.ts';

const RENDERERS = Object.fromEntries(KNOWN_KINDS.map((kind) => [kind, `draws ${kind}`])) as Record<ElementKind, string>;

test('every known kind is drawn by its own renderer', () => {
  for (const kind of KNOWN_KINDS) assert.equal(rendererOf(kind, RENDERERS, 'unknown'), `draws ${kind}`);
});

test('a kind named after a key every object has, or any other word, is drawn as its place', () => {
  for (const kind of ['constructor', 'toString', '__proto__', 'hasOwnProperty', 'valueOf', 'HEXGRID', 'sticky', '']) {
    assert.equal(rendererOf(kind, RENDERERS, 'unknown'), 'unknown', kind);
  }
});
