// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { pageStatus, type PageLiveState } from './pagestatus.ts';

const live: PageLiveState = { writable: true, status: 'connected', refusedFor: undefined, isLive: true, isSaving: false, unsent: 0, isUnreachable: false, keepFailed: false };

test('a change too large to send says so with Try again, before the changes it keeps waiting (UC-CNV-01 check 4)', () => {
  const refused = pageStatus({ ...live, status: 'refused', refusedFor: 'too_large', unsent: 3 });
  assert.deepEqual(refused, { code: 'app.live.too_large', isRetry: true });
});

test('a right that ended is a refusal with no act: Try again would not get past it', () => {
  assert.deepEqual(pageStatus({ ...live, status: 'refused', unsent: 2 }), { code: 'app.pages.status_refused' });
});

test('the line says one state of the live document, the first that holds', () => {
  const cases: [string, Partial<PageLiveState>, string][] = [
    ['a reader reads', { writable: false, status: 'reading' }, 'app.pages.status_reading'],
    ['live and quiet', {}, 'app.pages.status_live'],
    ['live and saving', { isSaving: true }, 'app.pages.status_saving'],
    ['changes kept while offline', { status: 'offline', unsent: 3 }, 'app.pages.status_unsent'],
    ['out of reach', { status: 'offline', isUnreachable: true }, 'app.pages.status_unreachable'],
    ['offline', { status: 'offline' }, 'app.pages.status_offline'],
    ['connecting', { status: 'connecting', isLive: false }, 'app.pages.status_connecting'],
  ];
  for (const [what, state, code] of cases) assert.equal(pageStatus({ ...live, ...state }).code, code, what);
  assert.deepEqual(pageStatus({ ...live, status: 'offline', unsent: 3 }).params, { count: '3' });
});

test('words the device would not store are said in the danger tone while they wait, and a too-large change still comes first', () => {
  assert.deepEqual(pageStatus({ ...live, status: 'offline', unsent: 2, keepFailed: true }), { code: 'app.live.kept_in_tab', isDanger: true });
  assert.equal(pageStatus({ ...live, status: 'refused', refusedFor: 'too_large', unsent: 2, keepFailed: true }).code, 'app.live.too_large');
  assert.equal(pageStatus({ ...live, status: 'offline', unsent: 0, keepFailed: true }).code, 'app.pages.status_offline');
});
