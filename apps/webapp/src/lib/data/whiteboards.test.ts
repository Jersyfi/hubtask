// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { values } from '@hubtask/design-system';
import assert from 'node:assert/strict';
import { test } from 'node:test';

import {
  BOARD_COLOURS,
  BoardVersions,
  renameOnceMore,
  SWATCH_COLOURS,
  backlinkHref, chipLabel, linkAddress, placeCarried, boardFileName, boardInWords, chipEntries, clockOf, lengthOf, commentParts, entryOfNote, liveBoardPath, mentionOf, notesInFrame, peerColour, pictureColours, pinOf, readNative,
  mentionWord, mentionsBack, namesMe, openToYou, peopleNamed, rewritable, sceneChange, threadsOf, voterKey,
} from './whiteboards.ts';

test('a board lives at its own live document', () => {
  assert.equal(liveBoardPath('b1'), '/realtime/documents/whiteboard/b1');
});

test('a save of the scene names version 2, so the server never takes it for a client that drops what it does not know', () => {
  const elements = [{ id: 'a', kind: 'STICKY' as const, x: 0, y: 0, width: 160, height: 160 }];
  assert.deepEqual(sceneChange(elements), { elements, scene_version: 2 });
});

test('UC-CNV-01 check 32: the save carries the background where the live document holds one, and none otherwise', () => {
  const elements = [{ id: 'a', kind: 'STICKY' as const, x: 0, y: 0, width: 160, height: 160 }];
  assert.deepEqual(sceneChange(elements, 'LINES'), { elements, scene_version: 2, background: 'LINES' });
  assert.ok(!('background' in sceneChange(elements, undefined)), 'a save without a background names one');
});

test('UC-CNV-01 check 36: the save carries the colour where the live document holds one, and none otherwise', () => {
  const elements = [{ id: 'a', kind: 'STICKY' as const, x: 0, y: 0, width: 160, height: 160 }];
  assert.deepEqual(sceneChange(elements, undefined, 'AMBER'), { elements, scene_version: 2, background_color: 'AMBER' });
  assert.deepEqual(sceneChange(elements, 'LINES', 'VIOLET'), { elements, scene_version: 2, background: 'LINES', background_color: 'VIOLET' });
  assert.ok(!('background_color' in sceneChange(elements, 'LINES', undefined)), 'a save without a colour names one');
});

test('an exported picture is drawn in the design system values, a label by its name (rule 15)', () => {
  const colours = pictureColours();
  assert.ok(colours.label('amber'));
  assert.equal(colours.label('crimson'), undefined);
  assert.notEqual(colours.paper, colours.ink);
  const dark = pictureColours('dark');
  assert.notEqual(dark.paper, colours.paper, 'a dark background draws in the dark theme\'s values (UC-CNV-03 check 8)');
  assert.notEqual(dark.label('amber'), colours.label('amber'));
  assert.ok(colours.canvas && colours.edge && colours.recess, 'a frame\'s field and edge and a file card\'s field as the screen draws them');
});

test('UC-CNV-03 check 14: an export of a coloured board is drawn on that colour\'s tone, its frames\' field too; Default as before', () => {
  assert.equal(pictureColours('light', 'AMBER').paper, values.light.board.paper.amber);
  assert.equal(pictureColours('dark', 'AMBER').paper, values.dark.board.paper.amber);
  assert.equal(pictureColours('dark', 'AMBER').canvas, values.dark.board.paper.amber, 'a frame\'s field takes the colour');
  assert.equal(pictureColours('light', 'VIOLET').canvas, values.light.board.paper.violet);
  assert.equal(pictureColours('dark', 'DEFAULT').paper, values.dark.bg.surface);
  assert.equal(pictureColours('dark', 'DEFAULT').canvas, values.dark.bg.canvas);
  assert.deepEqual({ ...pictureColours('light', 'DEFAULT'), label: 0, labelInk: 0, product: 0 }, { ...pictureColours('light'), label: 0, labelInk: 0, product: 0 });
});

test('an export is saved under the board title, and a native document is read back (UC-CNV-03 check 1)', () => {
  assert.equal(boardFileName('Retro: Q4 / Team', 'svg'), 'Retro-Q4-Team.svg');
  assert.equal(boardFileName('***', 'json'), 'whiteboard.json');
  assert.equal(boardFileName('Retro', 'whiteboard.zip'), 'Retro.whiteboard.zip', 'the package as specification.md §2.9 names it');
  const doc = JSON.stringify({ format: 'hubtask.whiteboard', version: 1, title: 'Retro', elements: [{ id: 'a', kind: 'STICKY', x: 0, y: 0, width: 1, height: 1 }] });
  assert.equal(readNative(doc)?.elements.length, 1);
  const second = JSON.stringify({
    format: 'hubtask.whiteboard', version: 2, title: 'Retro', files: [],
    elements: [{ id: 't', kind: 'TABLE', x: 0, y: 0, width: 100, height: 40, rows: 1, cols: 1, cells: [['Risk']] }],
  });
  assert.deepEqual(readNative(second)?.elements[0], { id: 't', kind: 'TABLE', x: 0, y: 0, width: 100, height: 40, rows: 1, cols: 1, cells: [['Risk']] },
    'version 2 is read with the members this client does not know');
  assert.equal(readNative(JSON.stringify({ format: 'hubtask.whiteboard', version: 3, elements: [] })), undefined);
  assert.equal(readNative('{"format":"other"}'), undefined);
  assert.equal(readNative('not json'), undefined);
});

test('the entries a note names as chips are read from their addresses', () => {
  const words = (text: string) => ({ id: 'w', kind: 'STICKY' as const, x: 0, y: 0, width: 1, height: 1, text });
  assert.deepEqual(chipEntries(words('[TAMA-1](hubtask:entry/01A0E2E0-0000-7000-8000-00000000E0F1) and [x](hubtask:page/01a0e2e0-0000-7000-8000-00000000e0f2)')), ['01a0e2e0-0000-7000-8000-00000000e0f1']);
  assert.deepEqual(chipEntries(words('no chip')), []);
});

test('a frame made entries turns the sticky notes with words inside it (UC-CNV-02 check 7)', () => {
  const frame = { id: 'f', kind: 'FRAME' as const, x: 0, y: 0, width: 500, height: 500 };
  const note = (id: string, x: number, text: string) => ({ id, kind: 'STICKY' as const, x, y: 10, width: 100, height: 100, text });
  const shape = { id: 's', kind: 'SHAPE' as const, x: 10, y: 10, width: 50, height: 50, text: 'not a note' };
  assert.deepEqual(notesInFrame([frame, note('a', 10, 'Book'), note('b', 450, 'Half out'), note('c', 200, '  '), shape], frame).map((e) => e.id), ['a']);
});

test('an anonymous vote is kept under a minted key, an open one under the account (UC-CNV-05 check 1)', () => {
  assert.equal(voterKey(false, 'anna', () => 'k'), 'anna');
  assert.equal(voterKey(true, 'anna', () => 'k'), 'k');
  assert.equal(voterKey(true, 'anna', () => 'k', 'kept'), 'kept');
});

test('a timer reads as minutes and seconds, and a cursor colour is the same on every device', () => {
  assert.equal(clockOf(5 * 60 * 1000), '05:00');
  assert.equal(clockOf(61_001), '01:02');
  assert.equal(lengthOf(5 * 60 * 1000), '5:00');
  assert.equal(lengthOf(30 * 60 * 1000), '30:00');
  assert.equal(clockOf(-1), '00:00');
  assert.equal(clockOf(4 * 60 * 60 * 1000), '240:00', 'the longest timer, four hours, in minutes');
  assert.equal(peerColour(12), peerColour(12));
});

test('a sticky note becomes an entry of the type chosen, its words the title (UC-CNV-02 check 6)', () => {
  assert.deepEqual(entryOfNote('c1', '  Book the room ', { key: 'bug', system: false }), { type: 'TASK', collection_id: 'c1', title: 'Book the room', entry_type: 'bug' });
  assert.deepEqual(entryOfNote('c1', 'Book', { key: 'task', system: true }), { type: 'TASK', collection_id: 'c1', title: 'Book' });
  assert.equal(entryOfNote('c1', '   '), undefined, 'a note without words is not turned');
});

test('a backlink of a board leads to its page, its entry or the other board (UC-CNV-07 check 1)', () => {
  assert.equal(backlinkHref({ page_id: 'p1', entry_id: null, whiteboard_id: null }), '/pages/p1');
  assert.equal(backlinkHref({ page_id: null, entry_id: 'e1', whiteboard_id: null }), '/items/e1');
  assert.equal(backlinkHref({ page_id: null, entry_id: null, whiteboard_id: 'b2' }), '/whiteboards/b2');
});

test('a thread is pinned at its object while it stands and at its place once it is gone (UC-CNV-09 check 1)', () => {
  const note = { id: 'n', kind: 'STICKY' as const, x: 10, y: 20, width: 160, height: 160 };
  const pinned = { id: 'c', parent_id: null, element_id: 'n', x: 1, y: 2, resolved: false, deleted: false };
  assert.deepEqual(pinOf(pinned, new Map([['n', note]])), { x: 170, y: 20 });
  assert.deepEqual(pinOf(pinned, new Map()), { x: 1, y: 2 });
  assert.deepEqual(pinOf({ ...pinned, element_id: null }, new Map([['n', note]])), { x: 1, y: 2 });
});

test('threads gather their replies; resolved ones only when asked, a taken-back one only while answered', () => {
  const base = { element_id: null, x: 0, y: 0, resolved: false, deleted: false };
  const comments = [
    { ...base, id: 'a', parent_id: null },
    { ...base, id: 'b', parent_id: null, resolved: true },
    { ...base, id: 'r', parent_id: 'a' },
    { ...base, id: 'gone', parent_id: null, deleted: true },
  ];
  assert.deepEqual(threadsOf(comments, false).map((each) => [each.thread.id, each.replies.map((r) => r.id)]), [['a', ['r']]]);
  assert.deepEqual(threadsOf(comments, true).map((each) => each.thread.id), ['a', 'b']);
});

test('a person is named by their address and drawn by their name (UC-CNV-09 check 2)', () => {
  const id = '0190a000-0000-7000-8000-0000000000d1';
  const body = `Ask ${mentionOf(id, 'Bert [B]')} today`;
  assert.equal(body, `Ask [@Bert B](hubtask:person/${id}) today`);
  assert.deepEqual(commentParts(body), [{ text: 'Ask ' }, { person: id, name: 'Bert B' }, { text: ' today' }]);
  assert.deepEqual(commentParts('plain'), [{ text: 'plain' }]);
  // The server's shape only (Comment.go): a malformed address is the text it stores.
  const malformed = '[@x](hubtask:person/------------------------------------)';
  assert.deepEqual(commentParts(`see ${malformed}`), [{ text: `see ${malformed}` }]);
  const unshaped = '[@x](hubtask:person/0190a0000-000-7000-8000-0000000000d1)';
  assert.deepEqual(commentParts(unshaped), [{ text: unshaped }]);
});

test('a comment rewritten in its plain field shows each person as @Name and keeps their address (UC-CNV-09 check 8)', () => {
  const ann = '0190a000-0000-7000-8000-0000000000d1';
  const annLee = '0190a000-0000-7000-8000-0000000000d2';
  const body = `${mentionOf(ann, 'Ann')} and ${mentionOf(annLee, 'Ann Lee')}, see ${mentionOf(ann, 'Ann')}`;
  const { words, named } = rewritable(body);
  assert.equal(words, '@Ann and @Ann Lee, see @Ann');
  assert.deepEqual(named, [{ person: ann, name: 'Ann', stored: 'Ann' }, { person: annLee, name: 'Ann Lee', stored: 'Ann Lee' }]);
  assert.equal(mentionsBack(words, named), body, 'words left as they were come back as they were');
  assert.equal(mentionsBack('@Ann Lee, by Friday', named), `${mentionOf(annLee, 'Ann Lee')}, by Friday`, 'the longer name is not taken for the shorter');
  assert.equal(mentionsBack('mail @Bo or ann@x', named), 'mail @Bo or ann@x', 'a name nobody was named by stays words');
  assert.equal(mentionsBack('@An and @Annette', named), '@An and @Annette', 'a name edited by hand, or one only begun, stays words');
});

test('a name counts only whole, a nameless person is never found in words, and people of one name keep the order they were chosen in (UC-CNV-09)', () => {
  const a = '0190a000-0000-7000-8000-0000000000d1';
  const b = '0190a000-0000-7000-8000-0000000000d2';
  assert.equal(mentionsBack('@Ann Leeds and @Ann Lee_x', [{ person: a, name: 'Ann Lee' }]), '@Ann Leeds and @Ann Lee_x');
  assert.equal(mentionsBack('@Ann Lee. @Ann Lee', [{ person: a, name: 'Ann Lee' }]), `${mentionOf(a, 'Ann Lee')}. ${mentionOf(a, 'Ann Lee')}`);
  assert.equal(mentionsBack('@ write to x@y.de', [{ person: a, name: '' }]), '@ write to x@y.de');
  assert.equal(mentionsBack('@Ann Lee and @Ann Lee', [{ person: a, name: 'Ann Lee' }, { person: b, name: 'Ann Lee' }]), `${mentionOf(a, 'Ann Lee')} and ${mentionOf(b, 'Ann Lee')}`);
  assert.equal(mentionsBack('@Ann [x] hi', [{ person: a, name: 'Ann [x]' }]), `${mentionOf(a, 'Ann [x]')} hi`, 'brackets in a name');
});

test('a person whose name the writer\'s device does not know is stored as a bare @, and a rewrite keeps the address', () => {
  const a = '0190a000-0000-7000-8000-0000000000d1';
  const b = '0190a000-0000-7000-8000-0000000000d2';
  const bob = '0190a000-0000-7000-8000-0000000000d3';
  // The composer shows the reader's word for the nameless person and stores nothing as the name.
  assert.equal(mentionsBack('Ask @Somebody today', [{ person: a, name: 'Somebody', stored: '' }]), `Ask ${mentionOf(a, '')} today`);
  assert.equal(mentionOf(a, ''), `[@](hubtask:person/${a})`);
  const body = `Look ${mentionOf(a, '')} and ${mentionOf(bob, 'Bob')}`;
  const wordFor = (person: string, stored: string) => (person === bob ? 'Bob' : stored || 'Somebody');
  const { words, named } = rewritable(body, wordFor);
  assert.equal(words, 'Look @Somebody and @Bob', 'the field shows the reader\'s word for the nameless mention');
  assert.equal(mentionsBack(words, named), body, 'the nameless mention comes back as its address');
  const two = `${mentionOf(a, '')} then ${mentionOf(b, '')}`;
  const again = rewritable(two, (_person, stored) => stored || 'Somebody');
  assert.equal(again.words, '@Somebody then @Somebody');
  assert.equal(mentionsBack(again.words, again.named), two, 'two nameless people come back in their order');
  assert.equal(namesMe([{ body: two, deleted: false }], b), true, 'a nameless mention still names its person');
});

test('the people a screen asks names for are those the comments name, each once, beside their authors', () => {
  const [a, b] = ['0190a000-0000-7000-8000-0000000000a1', '0190a000-0000-7000-8000-0000000000b2'];
  const comments = [
    { body: `Ask ${mentionOf(a, '')} and ${mentionOf(b, 'Bob')}` },
    { body: `Thanks ${mentionOf(a.toUpperCase(), 'Ann')}` },
    { body: 'No one named' },
  ];
  assert.deepEqual(peopleNamed(comments), [a, b], 'a nameless mention is asked for too, and a person once');
  assert.deepEqual(peopleNamed([]), []);
  // A 36-character address of another shape would make the server refuse the whole batch.
  assert.deepEqual(peopleNamed([{ body: '[@x](hubtask:person/------------------------------------)' }, ...comments]), [a, b], 'a malformed address is asked for');
});

test('"only to me" keeps the threads that name the reader in a comment not taken back', () => {
  const me = '0190a000-0000-7000-8000-0000000000d1';
  assert.equal(namesMe([{ body: 'hello', deleted: false }, { body: `ask ${mentionOf(me, 'Me')}`, deleted: false }], me.toUpperCase()), true);
  assert.equal(namesMe([{ body: `ask ${mentionOf(me, 'Me')}`, deleted: true }], me), false);
  assert.equal(namesMe([{ body: 'hello', deleted: false }], me), false);
});

test('a board is said in reading order, frame by frame, and then what lies in no frame (SC 1.1.1)', () => {
  const at = (id: string, kind: string, x: number, y: number, text?: string, size = 100) =>
    ({ id, kind, x, y, width: size, height: size, ...(text === undefined ? {} : { text }) }) as never;
  const elements = [
    at('f2', 'FRAME', 0, 400, 'Stop', 300),
    at('f1', 'FRAME', 0, 0, 'Start', 300),
    at('b', 'STICKY', 150, 20, 'Pair more'),
    at('a', 'STICKY', 20, 20, 'Demo weekly'),
    at('c', 'STICKY', 20, 420, 'Late merges'),
    at('empty', 'STICKY', 150, 420, '  '),
    at('loose', 'TEXT', 900, 900, 'Parking lot'),
    at('pen', 'STROKE', 30, 30),
    { id: 'line', kind: 'CONNECTOR', from: 'a', to: 'b', x: 0, y: 0, width: 0, height: 0 } as never,
  ];
  assert.deepEqual(boardInWords(elements, (e) => e.text ?? ''), [
    { frame: 'Start', key: 'f1', words: ['Demo weekly', 'Pair more'] },
    { frame: 'Stop', key: 'f2', words: ['Late merges'] },
    { key: '', words: ['Parking lot'] },
  ]);
});

test('pictures and files carried onto a board - pasted, imported or a template\'s - are placed on it once each, and the objects name what the board holds: an office file its own copy (UC-CNV-08 check 2)', async () => {
  const placed: string[] = [];
  const { elements, failed } = await placeCarried(
    [
      { id: 'i1', kind: 'IMAGE', x: 0, y: 0, width: 10, height: 10, media_id: 'logo' },
      { id: 'f1', kind: 'FILE', x: 0, y: 0, width: 10, height: 10, media_id: 'plan' },
      { id: 'f2', kind: 'FILE', x: 0, y: 0, width: 10, height: 10, media_id: 'plan' },
      { id: 'i2', kind: 'IMAGE', x: 0, y: 0, width: 10, height: 10, media_id: 'logo' },
      { id: 'f3', kind: 'FILE', x: 0, y: 0, width: 10, height: 10, media_id: 'gone' },
      { id: 's1', kind: 'STICKY', x: 0, y: 0, width: 10, height: 10, text: 'plan' },
    ],
    async (id) => {
      placed.push(id);
      if (id === 'gone') throw new Error('not found');
      return { media_id: id, placed_media_id: id === 'plan' ? 'own-plan' : id };
    },
  );
  assert.deepEqual(placed, ['logo', 'plan', 'gone']);
  assert.deepEqual(elements.map((e) => e.media_id), ['logo', 'own-plan', 'own-plan', 'logo', 'gone', undefined]);
  assert.deepEqual(failed, ['gone']);
});

test('carried objects whose placing answered no copy keep the upload they drew', async () => {
  const { elements, failed } = await placeCarried(
    [{ id: 'f1', kind: 'FILE', x: 0, y: 0, width: 10, height: 10, media_id: 'plan' }],
    async () => ({}),
  );
  assert.deepEqual(elements.map((e) => e.media_id), ['plan']);
  assert.deepEqual(failed, []);
});

test('a web link is kept as an address the server takes: a space in it encoded, anything but http(s) or too long refused; a host alone taken as https', () => {
  assert.equal(linkAddress(' https://example.com/our plan '), 'https://example.com/our%20plan');
  assert.equal(linkAddress('http://example.com'), 'http://example.com/');
  assert.equal(linkAddress('javascript:alert(1)'), undefined);
  // An address without a scheme is a web address (as the sign-in takes a workspace's); words are none.
  assert.equal(linkAddress('example.org'), 'https://example.org/');
  assert.equal(linkAddress('de.wikipedia.org/wiki/Kafka_(Begriffsklärung)'), 'https://de.wikipedia.org/wiki/Kafka_(Begriffskl%C3%A4rung)');
  assert.equal(linkAddress('kein link'), undefined);
  assert.equal(linkAddress('localhost'), undefined);
  assert.equal(linkAddress('mailto:a@example.org'), undefined);
  assert.equal(linkAddress(''), undefined);
  assert.equal(linkAddress(`https://example.com/${'a'.repeat(2048)}`), undefined);
});


test('the home lists the open threads in which someone else names you, the newest first (UC-CNV-09 check 5)', () => {
  const me = '0192F000-0000-7000-8000-0000000000A1';
  const a1 = '0192f000-0000-7000-8000-0000000000a1';
  const other = '0192f000-0000-7000-8000-0000000000b2';
  const at = (n: number) => `2026-11-1${n}T09:00:00Z`;
  const base = { element_id: null, x: 0, y: 0, resolved: false, deleted: false };
  const comments = [
    { ...base, id: 't1', parent_id: null, author_id: other, body: `Hi [@Ann](hubtask:person/${a1}), can you book it?`, created_at: at(1) },
    { ...base, id: 't2', parent_id: null, author_id: other, body: 'No one named', created_at: at(2) },
    { ...base, id: 'r2', parent_id: 't2', author_id: other, body: `[@Ann](hubtask:person/${a1}) look`, created_at: at(4) },
    { ...base, id: 't3', parent_id: null, author_id: a1, body: `I name [@Ann](hubtask:person/${a1}) myself`, created_at: at(3) },
    { ...base, id: 't4', parent_id: null, author_id: other, body: `[@Ann](hubtask:person/${a1}) done`, created_at: at(5), resolved: true },
  ];
  const listed = openToYou(comments, me);
  assert.deepEqual(listed.map((each) => [each.thread.id, each.said.id]), [['t2', 'r2'], ['t1', 't1']]);
  assert.equal(listed[1]?.words, 'Hi @Ann, can you book it?');
  const nameless = [{ ...base, id: 't5', parent_id: null, author_id: other, body: `Ask [@](hubtask:person/${a1})`, created_at: at(6) }];
  assert.equal(openToYou(nameless, me, (_person, stored) => stored || 'Somebody')[0]?.words, 'Ask @Somebody', 'a nameless mention is worded by the reader\'s app');
});

test('a stored mention is worded by the reader\'s own name for the person first, then the stored name, then the word for somebody unnamed', () => {
  const known = '0192f000-0000-7000-8000-0000000000a1';
  const unknown = '0192f000-0000-7000-8000-0000000000b2';
  const word = mentionWord((person) => (person === known ? 'Ann Berg' : undefined), 'Somebody');
  const cases: [string, string, string][] = [
    [known, 'Ann', 'Ann Berg'],
    [known, '', 'Ann Berg'],
    [unknown, 'Bob', 'Bob'],
    [unknown, '', 'Somebody'],
  ];
  for (const [person, stored, want] of cases) assert.equal(word(person, stored), want, `${person} ${JSON.stringify(stored)}`);
  // The home and the comments pane word the same body the same way.
  const me = '0192f000-0000-7000-8000-0000000000c3';
  const body = `[@Ann](hubtask:person/${known}) and [@](hubtask:person/${unknown}) for [@Me](hubtask:person/${me})`;
  const said = { id: 't', parent_id: null, author_id: known, body, created_at: '2026-11-11T09:00:00Z', element_id: null, x: 0, y: 0, resolved: false, deleted: false };
  assert.equal(openToYou([said], me, word)[0]?.words, rewritable(body, word).words);
  assert.equal(rewritable(body, word).words, '@Ann Berg and @Somebody for @Me');
});

test('the colour popover lays out the ten label colours once each, warm to cool, slate last (scene select)', () => {
  assert.deepEqual([...SWATCH_COLOURS].sort(), [...BOARD_COLOURS].sort());
  assert.deepEqual(SWATCH_COLOURS, ['amber', 'orange', 'red', 'magenta', 'violet', 'blue', 'teal', 'green', 'lime', 'slate']);
});

test('a chip is named by the person, the mention\'s label, the entry\'s key or title, else as out of reach', () => {
  const entries = new Map([['e1', { available: true, key: 'TAMA-31', title: 'Retro' }], ['e2', { available: true, key: null, title: 'Plan' }], ['e3', { available: false }]]);
  const name = (ref: Parameters<typeof chipLabel>[0]) => chipLabel(ref, (id) => entries.get(id), (id) => (id === 'p1' ? 'Clara Neumann' : undefined), '–');
  assert.equal(name({ kind: 'person', id: 'p1', anchor: null }), '@Clara Neumann');
  assert.equal(name({ kind: 'person', id: 'p2', anchor: null, label: '@Clara' }), '@Clara');
  assert.equal(name({ kind: 'entry', id: 'E1', anchor: null }), 'TAMA-31');
  assert.equal(name({ kind: 'entry', id: 'e2', anchor: null }), 'Plan');
  assert.equal(name({ kind: 'entry', id: 'e3', anchor: null }), '–');
});

test('a write of the board names the newest version known: the one read, or a later one its own save answered', () => {
  const versions = new BoardVersions();
  const read = { id: 'b1', version: 3 };
  assert.equal(versions.of(read), 3);
  versions.saw({ id: 'b1', version: 4 });
  versions.saw({ id: 'b2', version: 9 });
  assert.equal(versions.of(read), 4, 'a save counted the version up');
  versions.saw({ id: 'b1', version: 2 });
  assert.equal(versions.of(read), 4, 'an older answer does not take the version back');
  assert.equal(versions.of({ id: 'b1', version: 6 }), 6, 'a newer read wins');
});

test('a rename refused as changed meanwhile reads the board again and sends once more where its title is still the one read', async () => {
  const conflict = Object.assign(new Error('version_conflict'), { isVersionConflict: true });
  const sent: number[] = [];
  const send = async (version: number) => {
    sent.push(version);
    if (sent.length === 1) throw conflict;
    return { version: version + 1 };
  };
  assert.deepEqual(await renameOnceMore('Retro', 4, send, async () => ({ title: 'Retro', version: 9 })), { version: 10 });
  assert.deepEqual(sent, [4, 9], 'not sent once more with the fresh version');

  sent.length = 0;
  await assert.rejects(renameOnceMore('Retro', 4, send, async () => ({ title: 'Retro 2027', version: 9 })), conflict, 'a title another changed meanwhile is overwritten');
  assert.deepEqual(sent, [4]);

  const refusedTwice = async (version: number) => { sent.push(version); throw conflict; };
  sent.length = 0;
  await assert.rejects(renameOnceMore('Retro', 4, refusedTwice, async () => ({ title: 'Retro', version: 9 })), conflict);
  assert.deepEqual(sent, [4, 9], 'sent more than once more');
});
