// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { MAX_ELEMENTS, type Element } from '@hubtask/whiteboard';

import { inChunks } from '../data/links.ts';

import { AskedReferences, UnresolvedCards, cardOfPaste, webLinksOfPaste, cardPath, cardReferences, cardState, cardStatus, dependencyRowState, entryPath, joinedEntries, titleLines, visibleFirst } from './cards.ts';

const ORIGIN = 'https://acme.example.org';
const ID = '01a0e2e0-0000-7000-8000-00000000AB01';
const id = ID.toLowerCase();

test('a pasted address alone becomes the card of its entry, page or board; a frame is kept for a board only (UC-CNV-02 check 11)', () => {
  const cases: [string, ReturnType<typeof cardOfPaste>][] = [
    [`hubtask:entry/${ID}`, { kind: 'ENTRY', id }],
    [`hubtask:page/${ID}`, { kind: 'PAGE', id }],
    [`hubtask:whiteboard/${ID}#q1`, { kind: 'WHITEBOARD', id, anchor: 'q1' }],
    [`  hubtask:whiteboard/${ID}\n`, { kind: 'WHITEBOARD', id }],
    [`${ORIGIN}/items/${ID}`, { kind: 'ENTRY', id }],
    [`${ORIGIN}/pages/${ID}#heading`, { kind: 'PAGE', id }],
    [`${ORIGIN}/whiteboards/${ID}#frame_2`, { kind: 'WHITEBOARD', id, anchor: 'frame_2' }],
    [`${ORIGIN}/whiteboards/${ID}/`, { kind: 'WHITEBOARD', id }],
    // Not one address of this installation: no card.
    [`see hubtask:entry/${ID}`, undefined],
    [`hubtask:hub/${ID}`, undefined],
    [`hubtask:entry/not-an-id`, undefined],
    [`https://elsewhere.example.org/items/${ID}`, undefined],
    [`${ORIGIN}/items/${ID}/links`, undefined],
    [`${ORIGIN}/collections/${ID}`, undefined],
    ['', undefined],
  ];
  for (const [text, want] of cases) assert.deepEqual(cardOfPaste(text, ORIGIN), want, text);
});

const card = (eid: string, kind: string, target: string, anchor?: string): Element =>
  ({ id: eid, kind: 'CARD', x: 0, y: 0, width: 260, height: 112, target: { kind, id: target, ...(anchor ? { anchor } : {}) } });

test('a card leads to its entry, its page, or its board on the frame it names', () => {
  assert.equal(cardPath(card('a', 'ENTRY', 'e1')), '/items/e1');
  assert.equal(cardPath(card('b', 'PAGE', 'p1')), '/pages/p1');
  assert.equal(cardPath(card('c', 'WHITEBOARD', 'b1', 'f2')), '/whiteboards/b1#f2');
  assert.equal(cardPath(card('d', 'WHITEBOARD', 'b1')), '/whiteboards/b1');
});

test('the cards and the words name what is resolved, once each and of its kind', () => {
  const words = { id: 'w', kind: 'STICKY', x: 0, y: 0, width: 1, height: 1, text: 'x' } as Element;
  const refs = cardReferences([card('a', 'ENTRY', 'E1'), card('b', 'PAGE', 'p1'), card('c', 'WHITEBOARD', 'b1'), card('d', 'ENTRY', 'e1'), words],
    (e) => (e.id === 'w' ? ['e2', 'p1'] : []));
  assert.deepEqual(refs, [{ kind: 'ENTRY', id: 'e1' }, { kind: 'PAGE', id: 'p1' }, { kind: 'WHITEBOARD', id: 'b1' }, { kind: 'ENTRY', id: 'e2' }]);
});

test('the references named in the view are resolved first, the rest after them in their order', () => {
  const at = (id: string, target: string, x: number) => ({ ...card(id, 'ENTRY', target), x, y: 0, width: 10, height: 10 });
  const elements = [at('a', 'e1', 1000), at('b', 'e2', 0), at('c', 'e3', 2000), at('d', 'e4', 50)];
  const refs = cardReferences(elements, () => []);
  assert.deepEqual(visibleFirst(refs, elements, () => [], { left: 0, top: 0, right: 100, bottom: 100 }).map((each) => each.id), ['e2', 'e4', 'e1', 'e3']);
});

test('only a connector between two entry cards joins two entries, start to end (UC-CNV-02 check 13)', () => {
  const byId = new Map<string, Element>([
    ['a', card('a', 'ENTRY', 'E1')], ['b', card('b', 'ENTRY', 'e2')], ['p', card('p', 'PAGE', 'p1')],
    ['n', { id: 'n', kind: 'STICKY', x: 0, y: 0, width: 1, height: 1 }], ['s', card('s', 'ENTRY', 'e1')],
  ]);
  const line = (from: string | undefined, to: string | undefined) => ({ id: 'l', kind: 'CONNECTOR', x: 0, y: 0, width: 1, height: 1, from, to }) as Element;
  assert.deepEqual(joinedEntries(line('a', 'b'), byId), { start: 'e1', end: 'e2' });
  assert.deepEqual(joinedEntries(line('b', 'a'), byId), { start: 'e2', end: 'e1' });
  assert.equal(joinedEntries(line('a', 'p'), byId), undefined, 'a page is no entry');
  assert.equal(joinedEntries(line('a', 'n'), byId), undefined, 'a note is no entry');
  assert.equal(joinedEntries(line('a', undefined), byId), undefined, 'a free end joins nothing');
  assert.equal(joinedEntries(line('a', 's'), byId), undefined, 'an entry does not wait for itself');
});

test('an entry\'s role is read along its hub, found from its collection where the answer names none, else not at all', () => {
  const hubOf = (id: string) => (id === 'private-col' ? 'private-hub' : undefined);
  // The resolve answer names an entry's collection alone: without the hub a private hub's workspace roles would count.
  assert.deepEqual(entryPath({ collection_id: 'private-col' }, hubOf), { hubId: 'private-hub', collectionId: 'private-col' });
  assert.deepEqual(entryPath({ hub_id: 'h', collection_id: 'c' }, hubOf), { hubId: 'h', collectionId: 'c' });
  assert.equal(entryPath({ collection_id: 'unknown' }, hubOf), undefined);
  assert.equal(entryPath({}, hubOf), undefined);
});

test("a card's title stands in the lines its kind holds, cut between words, the last line ended with an ellipsis", () => {
  // Ten board units a character: a line of 100 holds ten.
  const measure = { epoch: 0, width: (text: string) => [...text].length * 10 };
  const font = { size: 14 };
  assert.deepEqual(titleLines('Handbuch', 100, 1, font, measure), ['Handbuch']);
  assert.deepEqual(titleLines('Handbuch für neue Leute', 100, 1, font, measure), ['Handbuch…']);
  assert.deepEqual(titleLines('Anmeldefluss mit Passkey', 100, 1, font, measure), ['Anmeldefl…']);
  assert.deepEqual(titleLines('UI-Tests in Quarantäne', 100, 2, font, measure), ['UI-Tests', 'in…']);
  assert.deepEqual(titleLines('Lokale Tests', 100, 2, font, measure), ['Lokale', 'Tests']);
  // A word wider than a line is broken between graphemes and goes on on the next line, as a note's.
  assert.deepEqual(titleLines('Quarantänelauf heute', 100, 2, font, measure), ['Quarantäne', 'lauf heute']);
  assert.deepEqual(titleLines('Supercalifragilisticexpialidocious and more', 100, 2, font, measure), ['Supercalif', 'ragilisti…']);
  assert.deepEqual(titleLines('Supercalifragilisticexpialidocious', 100, 1, font, measure), ['Supercali…']);
  for (const row of titleLines('ein sehr langer Titel einer Karte auf dem Board', 100, 2, font, measure)) assert.ok(measure.width(row) <= 100, row);
  assert.deepEqual(titleLines('', 100, 1, font, measure), []);
});

test('a card is pending until its target is resolved, then available or out of reach: a read under way never says "not available"', () => {
  assert.equal(cardState(undefined), 'pending');
  assert.equal(cardState({ available: false }), 'unavailable');
  assert.equal(cardState({ available: true }), 'available');
});

test('a card the server says is in the trash is trashed; any other refusal stays out of reach', () => {
  assert.equal(cardState({ available: false, unavailable_reason: 'TRASHED' }), 'trashed');
  assert.equal(cardState({ available: false }), 'unavailable');
  // A reason beside an answer that is available changes nothing.
  assert.equal(cardState({ available: true, unavailable_reason: 'TRASHED' }), 'available');
});

test('a change of the board\'s references asks only for those not asked yet, a request of a hundred each', () => {
  const asked = new AskedReferences();
  const refs = Array.from({ length: 250 }, (_, i) => ({ kind: 'ENTRY' as const, id: `id-${i}` }));
  const requests = (each: readonly { id: string }[]) => inChunks(asked.take(each)).length;
  assert.equal(requests(refs), 3, 'opening with 250 cards');
  // One card added: one request, for it alone.
  const added = [...refs, { kind: 'ENTRY' as const, id: 'id-new' }];
  assert.deepEqual(inChunks(asked.take(added)), [[{ kind: 'ENTRY', id: 'id-new' }]]);
  // One removed: no request; it is asked again when it comes back.
  const fewer = added.filter((each) => each.id !== 'id-7');
  assert.equal(requests(fewer), 0);
  assert.deepEqual(asked.take(added).map((each) => each.id), ['id-7']);
  // A read that failed is asked again at the next change.
  asked.forget(['ID-3']);
  assert.deepEqual(asked.take(added).map((each) => each.id), ['id-3']);
});

test('an entry\'s status is worded and toned one way for its card and for *Put entries*: the name, else the category, else the tick; each in the design system\'s category vocabulary', () => {
  const t = (code: string) => `<${code}>`;
  assert.deepEqual(cardStatus({ status_name: 'Genehmigt', status_category: 'IN_PROGRESS', completed: false }, t), { label: 'Genehmigt', category: 'in_progress', state: 'progress' });
  assert.deepEqual(cardStatus({ status_name: 'Neu', status_category: 'TODO', completed: false }, t), { label: 'Neu', category: 'todo', state: 'todo' });
  assert.deepEqual(cardStatus({ status_name: null, status_category: 'BACKLOG' }, t), { label: '<app.whiteboards.card_state_backlog>', category: 'backlog', state: 'todo' });
  // No workflow runs: no category, and the tick says which.
  assert.deepEqual(cardStatus({ status_name: null, status_category: null, completed: false }, t), { label: '<app.whiteboards.card_state_todo>', category: 'todo', state: 'todo' });
  assert.deepEqual(cardStatus({ status_name: null, status_category: null, completed: true }, t), { label: '<app.whiteboards.card_state_done>', category: 'done', state: 'done' });
});

test('*Make it a dependency* is offered where the reader may, waits or says it could not check while unknown, and is refused only in the opening that drew it (UC-CNV-02 check 13)', () => {
  assert.equal(dependencyRowState(true, false, false), 'offered');
  assert.equal(dependencyRowState(undefined, false, false), 'waiting');
  assert.equal(dependencyRowState(undefined, true, false), 'unchecked', 'a failed read leaves the row waiting for ever');
  assert.equal(dependencyRowState(undefined, true, true), 'unchecked');
  assert.equal(dependencyRowState(false, false, true), 'refused', 'a row drawn in this opening moves away');
  assert.equal(dependencyRowState(false, false, false), undefined, 'a row the reader may never use is drawn');
});

test('a failed read of cards is said by one message while any of its cards waits, closed once all are resolved (specification-client §8.7)', () => {
  const unresolved = new UnresolvedCards();
  assert.equal(unresolved.failed(['A', 'b']), true, 'the first failure is not said');
  assert.equal(unresolved.resolved(['c']), false, 'another chunk resolved closes the message');
  assert.equal(unresolved.failed(['d']), false, 'a second failure is said twice');
  assert.equal(unresolved.resolved(['a', 'b']), false, 'the message closes while a card it names waits');
  assert.equal(unresolved.resolved(['D']), true, 'the message stays once every card resolved');
  assert.equal(unresolved.failed(['e']), true, 'a failure after the message closed is not said');
  unresolved.reset();
  assert.equal(unresolved.resolved([]), false);
  assert.equal(unresolved.failed(['e']), true, 'a failure after *Try again* is not said');
});

test('a web address pasted alone, or one per line, becomes a web link each; anything else stays words', () => {
  assert.deepEqual(webLinksOfPaste('https://example.org/plan'), ['https://example.org/plan']);
  assert.deepEqual(webLinksOfPaste('  HTTP://Example.org/a?b=1#c  '), ['http://example.org/a?b=1#c'], 'an upper-case scheme and spaces around');
  assert.deepEqual(webLinksOfPaste('https://example.org/a\r\n\nhttp://example.com/b.png\n'), ['https://example.org/a', 'http://example.com/b.png'], 'one per line, blank lines skipped');
  assert.deepEqual(webLinksOfPaste('https://bücher.example/'), ['https://xn--bcher-kva.example/'], 'an international host');
  assert.deepEqual(webLinksOfPaste('https://example.org/\u202Eabc'), ['https://example.org/%E2%80%AEabc'], 'a hidden character in the path is written out');
  const long = `https://example.org/${'a'.repeat(2048 - 'https://example.org/'.length)}`;
  assert.deepEqual(webLinksOfPaste(long), [long], 'an address of 2,048 characters');
  for (const text of [
    '', 'see https://example.org', 'https://example.org and more', 'example.org/plan', 'v1.2', 'notes.txt', 'mailto:a@example.org',
    'javascript:alert(1)', 'ftp://example.org/file', 'https://exa mple.org', `${long}b`, 'https://example.org\nplain words', 'https://',
  ]) assert.equal(webLinksOfPaste(text), undefined, JSON.stringify(text.slice(0, 40)));
});

test('web addresses pasted are taken up to as many as a board holds; one more goes on to the plain paste', () => {
  const column = (count: number) => Array.from({ length: count }, (_, i) => `https://example.org/${i}`).join('\n');
  assert.equal(webLinksOfPaste(column(MAX_ELEMENTS))?.length, MAX_ELEMENTS);
  assert.equal(webLinksOfPaste(column(MAX_ELEMENTS + 1)), undefined);
});
