// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { AT_ONCE, kindOfLetter, kindsHere, lastHere, noteLast } from './kinds.ts';

const all = ['KNOWLEDGE', 'WHITEBOARD', 'GOALS', 'INSIGHT', 'ASSETS', 'TIME'];

test('in a hub one writes and shapes, every kind whose module is on (C-1)', () => {
  assert.deepEqual(kindsHere({ mayCapture: true, hubId: 'h', modulesOn: all, mayWrite: true, mayShape: true }), ['entry', 'note', 'whiteboard', 'goal', 'dashboard', 'asset', 'time', 'collection']);
});

test('a dashboard is Insight\'s, a goal Goals\' (UC-WRK-50 check 15)', () => {
  const at = (modulesOn: string[]) => kindsHere({ mayCapture: false, hubId: 'h', modulesOn, mayWrite: true, mayShape: false });
  assert.deepEqual(at(['INSIGHT']), ['note', 'dashboard']);
  assert.deepEqual(at(['GOALS']), ['note', 'goal']);
});

test('a kind one may not create here is absent, not grey (C-2, P-05)', () => {
  assert.deepEqual(kindsHere({ mayCapture: true, hubId: 'h', modulesOn: ['WHITEBOARD'], mayWrite: false, mayShape: false }), ['entry']);
  assert.deepEqual(kindsHere({ mayCapture: false, modulesOn: ['KNOWLEDGE', 'GOALS', 'INSIGHT', 'ASSETS', 'TIME'], mayWrite: true, mayShape: true }), []);
});

test('outside a hub a whiteboard is offered wherever the module is on; its sheet asks for the hub', () => {
  assert.deepEqual(kindsHere({ mayCapture: true, modulesOn: ['WHITEBOARD'], mayWrite: true, mayShape: true }), ['entry', 'whiteboard']);
  assert.deepEqual(kindsHere({ mayCapture: true, modulesOn: ['KNOWLEDGE'], mayWrite: true, mayShape: true }), ['entry']);
});

test('a hub named but not read yet is no place outside a hub: no whiteboard until its role is known', () => {
  assert.deepEqual(kindsHere({ mayCapture: true, isPlaced: true, modulesOn: ['WHITEBOARD'], mayWrite: false, mayShape: false }), ['entry']);
});

test('a note is offered in every hub one writes in, with nothing switched on (UC-DOC-19 check 1)', () => {
  assert.deepEqual(kindsHere({ mayCapture: true, hubId: 'h', modulesOn: [], mayWrite: true, mayShape: false }), ['entry', 'note']);
  assert.deepEqual(kindsHere({ mayCapture: true, hubId: 'h', modulesOn: [], mayWrite: false, mayShape: false }), ['entry']);
});

test('large kinds open at once, small ones in their dialog (C-3)', () => {
  assert.deepEqual(['note', 'whiteboard', 'dashboard', 'entry', 'goal', 'asset', 'time'].filter((kind) => AT_ONCE.has(kind as never)), ['note', 'whiteboard', 'dashboard']);
});

test('the last created kinds come first, only where they may be created (C-1)', () => {
  const last = noteLast(noteLast(noteLast([], 'note'), 'entry'), 'note');
  assert.deepEqual(last, ['note', 'entry']);
  assert.deepEqual(lastHere(['asset', 'note', 'entry'], ['entry', 'note']), ['note', 'entry']);
});

test('the letter beside a kind jumps to it, where it is offered (C-5)', () => {
  assert.equal(kindOfLetter('n', ['entry', 'note']), 'note');
  assert.equal(kindOfLetter('w', ['entry', 'note']), undefined);
});
