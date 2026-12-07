// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { TEMPLATES, TEMPLATE_WORDS } from '@hubtask/whiteboard';

import english from '../../../../../locales/en.json' with { type: 'json' };
import german from '../../../../../locales/de.json' with { type: 'json' };

import { withoutMetadata } from '../i18n/catalogue.ts';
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
    ['app.whiteboards.locked_stayed', '1 locked object stayed on the whiteboard.', '3 locked objects stayed on the whiteboard.'],
    ['app.whiteboards.pasted', '1 object put on the whiteboard.', '3 objects put on the whiteboard.'],
    ['app.whiteboards.chose_all', '1 object chosen', '3 objects chosen'],
    ['app.whiteboards.arranged', '1 object arranged.', '3 objects arranged.'],
    ['app.whiteboards.votes_on', '1 vote', '3 votes'],
  ] as const) {
    assert.equal(messages.t(code, { count: '1' }), one);
    assert.equal(messages.t(code, { count: '3' }), three);
  }
});

test('a vote\'s counts join their two numbers with no-break spaces, so the bar never breaks between them', () => {
  const inGerman = createMessages({ locale: 'de', catalogues: [withoutMetadata(german), SOURCE], onProblem: () => {} });
  const counts = { remaining: '2', count: '3', voters: '1', eligible: '4' };
  for (const [said, of] of [[messages, 'of'], [inGerman, 'von']] as const) {
    for (const code of ['app.whiteboards.vote_bar_left', 'app.whiteboards.vote_bar_left_short', 'app.whiteboards.voted_of']) {
      const words = said.t(code, counts);
      assert.match(words, new RegExp(`\\d\u00a0${of}\u00a0\\d`, 'u'), `${code} breaks between its numbers: ${words}`);
      assert.doesNotMatch(words, new RegExp(`\\d ${of} \\d`, 'u'), `${code} holds a plain space between its numbers: ${words}`);
    }
  }
});

test('*More boards* says how many are listed, one in the singular, in English and German', () => {
  const inGerman = createMessages({ locale: 'de', catalogues: [withoutMetadata(german), SOURCE], onProblem: () => {} });
  assert.equal(messages.t('app.whiteboards.card_more_arrived', { count: 1 }), '1 is listed.');
  assert.equal(messages.t('app.whiteboards.card_more_arrived', { count: 30 }), '30 are listed.');
  assert.equal(inGerman.t('app.whiteboards.card_more_arrived', { count: 1 }), '1 ist aufgeführt.');
  assert.equal(inGerman.t('app.whiteboards.card_more_arrived', { count: 30 }), '30 sind aufgeführt.');
});

test('every shipped template has its name, its hint, its title and its words in English and German (UC-CNV-04 check 13)', () => {
  for (const name of TEMPLATES) {
    const id = name.toLowerCase();
    const codes = [`app.whiteboards.start_${id}`, `app.whiteboards.start_${id}_hint`, `app.whiteboards.template_${id}`, ...TEMPLATE_WORDS[name].map((word) => `app.whiteboards.word_${word}`)];
    for (const code of codes) {
      assert.ok((english as Record<string, string>)[code], `en lacks ${code}`);
      assert.ok((german as Record<string, string>)[code], `de lacks ${code}`);
    }
  }
});
