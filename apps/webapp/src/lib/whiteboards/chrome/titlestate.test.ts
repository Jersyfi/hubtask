// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { titleState, type BoardSavingState } from './titlestate.ts';

const saved: BoardSavingState = {
  status: 'connected', refusedFor: undefined, mayWrite: true, writable: true, unsent: 0, isUnreachable: false,
  lookingWhen: undefined, isLive: true, saveFailed: false, heldByNewer: false, heldSaver: false, keepFailed: false,
};

test('a change too large to send says "Not saved" in the danger tone, its sentence as the detail, with Try again, before the changes kept (UC-CNV-01 check 4)', () => {
  assert.deepEqual(titleState({ ...saved, status: 'refused', refusedFor: 'too_large', unsent: 3 }), {
    word: { code: 'app.whiteboards.status_failed' }, detail: { code: 'app.live.too_large' }, tone: 'danger', glyph: 'circle-alert', isRetry: true,
  });
});

test('a right that ended is a refusal with no act', () => {
  assert.deepEqual(titleState({ ...saved, status: 'refused', unsent: 2 }), { word: { code: 'app.whiteboards.status_refused' } });
});

test('the island says the first state that holds', () => {
  const cases: [string, Partial<BoardSavingState>, string][] = [
    ['saved', {}, 'app.whiteboards.status_saved'],
    ['changes kept', { status: 'offline', unsent: 3 }, 'app.whiteboards.status_unsent_short'],
    ['a reader\'s board does not count', { mayWrite: false, writable: false, status: 'offline', unsent: 3 }, 'app.whiteboards.status_offline'],
    ['out of reach', { status: 'offline', isUnreachable: true }, 'app.whiteboards.status_unreachable'],
    ['a version looked at', { lookingWhen: '3 May' }, 'app.whiteboards.looking_when'],
    ['a version looked at after a failed save', { lookingWhen: '3 May', saveFailed: true }, 'app.whiteboards.status_failed'],
    ['connecting', { isLive: false, status: 'connecting' }, 'app.whiteboards.status_connecting'],
    ['a reader', { writable: false, mayWrite: false }, 'app.whiteboards.status_read_only'],
    ['a failed save', { saveFailed: true }, 'app.whiteboards.status_failed'],
    ['held by a newer object', { heldByNewer: true }, 'app.whiteboards.status_failed'],
    ['held, a newer writer saves', { heldByNewer: true, heldSaver: true }, 'app.whiteboards.status_saved'],
  ];
  for (const [what, state, code] of cases) assert.equal(titleState({ ...saved, ...state }).word.code, code, what);
  assert.equal(titleState({ ...saved, saveFailed: true }).isRetry, undefined, 'a failed save offers its Try again in its note');
});

test('changes the device would not store say so in the danger tone, as the too-large change does', () => {
  assert.deepEqual(titleState({ ...saved, status: 'offline', unsent: 2, keepFailed: true }), {
    word: { code: 'app.whiteboards.status_unsent_short', params: { count: '2' } }, detail: { code: 'app.live.kept_in_tab' }, tone: 'danger', glyph: 'circle-alert',
  });
});
