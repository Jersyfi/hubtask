// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { aboutWords, actionWords, type Catalogue } from './words.ts';

const ENTRIES: Record<string, string> = {
  'app.audit.what': '{thing} {verb}',
  'app.audit.what_other': 'Something done to: {thing}',
  'app.audit.thing_other': 'Something',
  'app.audit.verb.read': 'read',
  'app.audit.verb.created': 'created',
  'app.audit.verb.signed_in': 'signed in',
  'app.audit.thing.approval': 'Approval',
  'app.audit.thing.access_token': 'Access token',
  'app.audit.thing.auth': 'Person',
  'app.audit.thing.data_subject_request': 'Privacy request',
};
const words: Catalogue = {
  t: (code, params) => Object.entries(params ?? {}).reduce((text, [key, value]) => text.replace(`{${key}}`, value), ENTRIES[code] ?? code),
  has: (code) => code in ENTRIES,
};

test('an action reads as its thing and its verb, never as its code', () => {
  assert.equal(actionWords('approval.read', 'approval', words), 'Approval read');
  assert.equal(actionWords('access.token_created', 'access_token', words), 'Access token created');
});

test('a two-word verb is read whole, and a missing target falls back to the code\'s first part', () => {
  assert.equal(actionWords('auth.passkey_signed_in', null, words), 'Person signed in');
});

test('an unknown verb or thing still reads as words', () => {
  assert.equal(actionWords('approval.frobnicated', 'approval', words), 'Something done to: Approval');
  assert.equal(actionWords('mystery.read', 'mystery', words), 'Something read');
});

// A privacy case the job set waiting reads as stopped in the trail, in both languages.
test('a privacy request that waits reads as stopped', async () => {
  const { readFileSync } = await import('node:fs');
  const { format } = await import('../i18n/format.ts');
  for (const [language, want] of [['en', 'Privacy request stopped'], ['de', 'Datenschutzanfrage angehalten']]) {
    const catalogue = JSON.parse(readFileSync(new URL(`../../../../../locales/${language}.json`, import.meta.url), 'utf8')) as Record<string, string>;
    const real: Catalogue = { t: (code, params) => format(catalogue[code]!, params ?? {}, language!), has: (code) => code in catalogue };
    assert.equal(actionWords('dsr.blocked', 'data_subject_request', real), want);
  }
});

// A privacy entry names no label: the person is not written into the trail (rule 10).
test('an entry is about its target\'s label; a privacy case without one is about the privacy request', () => {
  assert.equal(aboutWords({ type: 'approval', label: 'TAMA-1' }, words), 'TAMA-1');
  assert.equal(aboutWords({ type: 'data_subject_request', label: null }, words), 'Privacy request');
  assert.equal(aboutWords({ type: 'data_subject_request' }, words), 'Privacy request');
  assert.equal(aboutWords({ type: 'approval', label: null }, words), '');
  assert.equal(aboutWords(undefined, words), '');
});
