// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import { test } from 'node:test';

import type { Element } from '@hubtask/whiteboard';

import { isOpenable, openActsOf, wordLinks, type OpenReading } from './openacts.ts';

test('the links of an object\'s words are listed each once, at most five, in reading order', () => {
  const link = (n: number) => `[${n}](https://a${n}.example/)`;
  const cases: [string | undefined, string[]][] = [
    [undefined, []],
    ['no link here', []],
    // A bare address is words, not a link the board draws.
    ['see https://b.example/x and [c](https://a.example/)', ['https://a.example/']],
    ['[c](https://a.example/) [d](https://a.example/)\nagain [e](https://a.example/)', ['https://a.example/']],
    [[1, 2, 3, 4, 5, 6, 7].map(link).join(' '), [1, 2, 3, 4, 5].map((n) => `https://a${n}.example/`)],
    [`${link(3)}\n${link(1)} ${link(2)}`, ['https://a3.example/', 'https://a1.example/', 'https://a2.example/']],
  ];
  for (const [text, want] of cases) assert.deepEqual(wordLinks(text), want, JSON.stringify(text));
});

const reading = (over: Partial<OpenReading> = {}): OpenReading => ({
  card: () => ({ available: true, title: 'Roadmap' }),
  isCovered: () => false,
  say: (code, params) => (params ? `${code} ${JSON.stringify(params)}` : code),
  shortcut: { drawn: ['Enter'], aria: 'Enter' },
  ...over,
});
const at = { x: 0, y: 0, width: 100, height: 100 };

test('the acts that only look - the one list a reader\'s menu is made of - hold an open row per kind and a row per link in the words', () => {
  const cases: [string, Element, Partial<OpenReading>, string[]][] = [
    ['an entry card', { id: 'e', kind: 'CARD', ...at, target: { kind: 'ENTRY', id: 'x' } }, {}, ['open app.whiteboards.card_open_entry']],
    ['a board card', { id: 'b', kind: 'CARD', ...at, target: { kind: 'WHITEBOARD', id: 'x' } }, {}, ['open app.whiteboards.card_open {"title":"Roadmap"}']],
    ['a card out of reach', { id: 'u', kind: 'CARD', ...at, target: { kind: 'PAGE', id: 'x' } }, { card: () => ({ available: false }) }, []],
    ['a file', { id: 'f', kind: 'FILE', ...at, media_id: 'm' }, {}, ['file app.whiteboards.file_open_button']],
    ['a web link', { id: 'l', kind: 'LINK', ...at, url: 'https://example.org/' }, {}, ['link app.whiteboards.link_open_button']],
    ['a note with two links', { id: 'n', kind: 'STICKY', ...at, text: '[a](https://a.example/) and [b](https://b.example/)' }, {}, [
      'wordlink:0 app.whiteboards.words_link_open {"host":"a.example"}', 'wordlink:1 app.whiteboards.words_link_open {"host":"b.example"}',
    ]],
    ['a note whose words are covered to this person', { id: 'c', kind: 'STICKY', ...at, text: '[a](https://a.example/)' }, { isCovered: (id) => id === 'c' }, []],
    ['a note without links', { id: 'p', kind: 'STICKY', ...at, text: 'plain' }, {}, []],
  ];
  for (const [name, chosen, over, want] of cases) {
    const acts = openActsOf(chosen, 1, reading(over));
    assert.deepEqual(acts.map((act) => `${act.id} ${act.label}`), want, name);
    // Nothing that changes the board: no edit, copy, lock or remove among them.
    assert.ok(acts.every((act) => /^(open|file|link|wordlink:\d)$/u.test(act.id)), name);
  }
  const note: Element = { id: 'n', kind: 'STICKY', ...at, text: 'https://a.example/' };
  assert.deepEqual(openActsOf(note, 2, reading()), [], 'several chosen: none');
  assert.deepEqual(openActsOf(undefined, 0, reading()), [], 'nothing chosen: none');
});

test('only an http or https address is opened from the board', () => {
  const cases: [string, boolean][] = [
    ['https://example.org/plan', true],
    ['HTTP://example.org/', true],
    ['javascript:alert(1)', false],
    ['data:text/html,hi', false],
    ['mailto:a@example.org', false],
    ['hubtask:entry/x', false],
    ['not an address', false],
    ['', false],
  ];
  for (const [url, want] of cases) assert.equal(isOpenable(url), want, url);
});
