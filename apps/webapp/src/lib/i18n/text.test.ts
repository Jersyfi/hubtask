// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import test from 'node:test';
import assert from 'node:assert/strict';

import { nounInPhrase } from './text.ts';

test('a name inside a phrase is lower case in English, as it is in German, and an abbreviation stays', () => {
  assert.equal(nounInPhrase('Story', 'en'), 'story');
  assert.equal(nounInPhrase('Stories', 'en-GB'), 'stories');
  assert.equal(nounInPhrase('Story', 'de'), 'Story');
  assert.equal(nounInPhrase('Teilaufgaben', 'de-DE'), 'Teilaufgaben');
  assert.equal(nounInPhrase('KPI', 'en'), 'KPI');
  assert.equal(nounInPhrase('', 'en'), '');
});
