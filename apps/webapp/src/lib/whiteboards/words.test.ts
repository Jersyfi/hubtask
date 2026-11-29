// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { createMessages } from '../i18n/messages.ts';
import { SOURCE } from '../i18n/source.ts';

const messages = createMessages({ locale: 'en', catalogues: [SOURCE], onProblem: () => {} });

test('the title island counts one change and several in their own forms', () => {
  assert.equal(messages.t('app.whiteboards.status_unsent_short', { count: '1' }), '1 change not sent yet');
  assert.equal(messages.t('app.whiteboards.status_unsent_short', { count: '3' }), '3 changes not sent yet');
  assert.match(messages.t('app.whiteboards.status_unsent', { count: '1' }), /– 1 change is waiting/u);
});

test('several chosen and a frame offer n tasks from it, as the bar and the menu say it (§5.3)', () => {
  assert.equal(messages.t('app.whiteboards.make_entries', { count: '3' }), '3 tasks from it');
});
