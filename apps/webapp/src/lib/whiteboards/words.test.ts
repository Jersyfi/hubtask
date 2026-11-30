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

test('a count of one says its noun in the singular: a row\'s objects, the locked that stayed, what was put, chosen and arranged', () => {
  // Reported: "1 Objekte" in the frames pane and "1 gesperrte blieben".
  for (const [code, one, three] of [
    ['app.whiteboards.objects', '1 object', '3 objects'],
    ['app.whiteboards.locked_stayed', '1 locked object stayed on the board.', '3 locked objects stayed on the board.'],
    ['app.whiteboards.pasted', '1 object put on the whiteboard.', '3 objects put on the whiteboard.'],
    ['app.whiteboards.chose_all', '1 object chosen', '3 objects chosen'],
    ['app.whiteboards.arranged', '1 object arranged.', '3 objects arranged.'],
    ['app.whiteboards.votes_on', '1 vote', '3 votes'],
  ] as const) {
    assert.equal(messages.t(code, { count: '1' }), one);
    assert.equal(messages.t(code, { count: '3' }), three);
  }
});
