// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { SOURCE } from './source.ts';
import { createMessages, humanise } from './messages.ts';

test('a code with parameters renders, in the reader’s language', () => {
  const messages = createMessages({ locale: 'en', catalogues: [SOURCE] });
  assert.equal(messages.t('errors.unauthenticated'), 'Please sign in.');
  assert.equal(
    messages.t('errors.internal', { request_id: '01J9Z2' }),
    'Something went wrong on our side. Reference: 01J9Z2',
  );
});

test('a translation is preferred, and a gap in it falls through to English', () => {
  const german = { 'errors.forbidden': 'Dazu fehlt dir die Berechtigung.' };
  const messages = createMessages({ locale: 'de', catalogues: [german, SOURCE] });
  assert.equal(messages.t('errors.forbidden'), 'Dazu fehlt dir die Berechtigung.');
  assert.equal(messages.t('errors.not_found'), 'This entry does not exist.');
});

test('a code the chain lacks asks for the source and reads meanwhile', () => {
  const missing: string[] = [];
  const messages = createMessages({ locale: 'de', catalogues: [{ 'a.b': 'c' }], onMissing: (code) => missing.push(code), onProblem: () => {} });
  assert.equal(messages.t('a.b'), 'c');
  assert.equal(messages.t('errors.not_found'), 'Not found');
  assert.deepEqual(missing, ['errors.not_found']);
});

test('an unknown code renders something a person can read', () => {
  const problems: string[] = [];
  const messages = createMessages({ locale: 'en', catalogues: [SOURCE], onProblem: (m) => problems.push(m) });
  assert.equal(messages.t('items.due_date_in_past'), 'Due date in past');
  assert.equal(messages.has('items.due_date_in_past'), false);
  // The code is not lost: it goes where somebody who can look it up will see it.
  assert.deepEqual(problems, ['no message for the code items.due_date_in_past']);
  // …once, not on every render.
  messages.t('items.due_date_in_past');
  assert.equal(problems.length, 1);
  assert.equal(humanise('errors.capability_not_supported'), 'Capability not supported');
});

test('a message that cannot be rendered does not take the page down', () => {
  // Only reachable from a translation that arrived after the build - catalogue.test.ts parses
  // every message in the source. The reader gets the sentence with its brace in it; the developer
  // gets the reason.
  const problems: string[] = [];
  const broken = { 'errors.not_found': 'Weg: {n, number}' };
  const messages = createMessages({ locale: 'de', catalogues: [broken], onProblem: (m) => problems.push(m) });
  assert.equal(messages.t('errors.not_found'), 'Weg: {n, number}');
  assert.match(problems[0]!, /cannot be rendered/);
});

test('has answers for the two codes a problem document carries', () => {
  const messages = createMessages({ locale: 'en', catalogues: [SOURCE] });
  assert.equal(messages.has('errors.validation_failed'), true);
  assert.equal(messages.has('errors.detail_that_does_not_exist'), false);
});

test('a verb from a newer server reads as words rather than as a key', () => {
  // The case that is normal rather than exceptional: the
  // client runs one release behind the server, so it *will* meet a verb its catalogue has not
  // got yet. `0.3.0`'s five are already in `locales/en.json`; the one after that is not, and it
  // still has to render.
  const messages = createMessages({ locale: 'en', catalogues: [SOURCE], onProblem: () => {} });
  assert.equal(messages.has('activity.item_delegated'), false);
  assert.equal(messages.t('activity.item_delegated', { actor: 'You' }), 'Item delegated');
  assert.ok(!messages.t('activity.item_delegated').includes('activity.'), 'a key reached a reader');
});

test('and the twelve verbs the history renders are all in the catalogue', () => {
  // The other half: what the history claims to render, it renders from the catalogue rather than from a
  // fallback that happens to read well.
  const messages = createMessages({ locale: 'en', catalogues: [SOURCE], onProblem: () => {} });
  for (const verb of [
    'created', 'updated', 'completed', 'reopened', 'moved', 'reordered',
    'archived', 'unarchived', 'trashed', 'restored', 'label_added', 'label_removed',
  ]) {
    const code = `activity.item_${verb}`;
    assert.ok(messages.has(code), `${code} is not in the catalogue`);
    const sentence = messages.t(code, { actor: 'You' });
    assert.ok(sentence.startsWith('You '), `${code} does not put the actor first: ${sentence}`);
    assert.ok(!sentence.includes('{'), `${code} left a placeholder in: ${sentence}`);
  }
});

test('the installation\'s clock counts in the plural form', () => {
  // The band reads "1 minute left" in its last minutes, not "1 minutes".
  const messages = createMessages({ locale: 'en', catalogues: [SOURCE] });
  assert.equal(messages.t('app.instance.remaining_minutes', { minutes: 1 }), '1 minute');
  assert.equal(messages.t('app.instance.remaining_minutes', { minutes: 2 }), '2 minutes');
  assert.equal(messages.t('app.instance.remaining_seconds', { seconds: 1 }), '1 second');
});

// A board's file card counts its pages as a count: one page is no "1 pages" (F-4).
test('a file card says one page and several pages', async () => {
  const { readFileSync } = await import('node:fs');
  const german = JSON.parse(readFileSync(new URL('../../../../../locales/de.json', import.meta.url), 'utf8'));
  for (const [locale, catalogues, one, many] of [['en', [SOURCE], '1 page', '3 pages'], ['de', [german, SOURCE], '1 Seite', '3 Seiten']] as const) {
    const messages = createMessages({ locale, catalogues: [...catalogues] });
    assert.equal(messages.t('app.whiteboards.file_pages', { count: '1' }), one);
    assert.equal(messages.t('app.whiteboards.file_pages', { count: '3' }), many);
  }
});

// The palette's foot counts its hits: one hit is no "Show all 1 hits".
test('the palette\'s foot says one hit and several hits', async () => {
  const { readFileSync } = await import('node:fs');
  const german = JSON.parse(readFileSync(new URL('../../../../../locales/de.json', import.meta.url), 'utf8'));
  for (const [locale, catalogues, one, many] of [['en', [SOURCE], 'Show the 1 hit in search', 'Show all 4 hits in search'], ['de', [german, SOURCE], 'Den 1 Treffer in der Suche zeigen', 'Alle 4 Treffer in der Suche zeigen']] as const) {
    const messages = createMessages({ locale, catalogues: [...catalogues] });
    assert.equal(messages.t('app.palette.all_hits', { count: 1 }), one);
    assert.equal(messages.t('app.palette.all_hits', { count: 4 }), many);
  }
});
