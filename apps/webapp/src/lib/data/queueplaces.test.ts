// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

import { ENTITY_PLACES, PLACE_KINDS, QUEUEABLE_ENTITIES, draftFields, fieldRefusals, fileRefusalWords, opensAsDraft, placeRefusalCode, refusalActs, refusedRowActs, refusedMovesToSay, sendsFileAgain } from './queueplaces.ts';

const catalogue = (name: string): Record<string, string> =>
  JSON.parse(readFileSync(new URL(`../../../../../locales/${name}`, import.meta.url), 'utf8')) as Record<string, string>;

test('every queueable entity says what changed in each catalogue and where it is opened', () => {
  for (const name of ['en.json', 'de.json']) {
    const messages = catalogue(name);
    for (const entity of QUEUEABLE_ENTITIES) {
      for (const act of ['write', 'delete']) {
        assert.ok(messages[`app.sync.what.entity.${entity}.${act}`], `${name} has no app.sync.what.entity.${entity}.${act}`);
      }
    }
  }
  for (const entity of QUEUEABLE_ENTITIES) {
    // A link opens the entry it is drawn from; every other entity names its screen.
    if (entity !== 'entry_link') assert.ok(ENTITY_PLACES[entity].href, `${entity} opens nowhere`);
  }
});

test('a draft offers the text a refused change carried, nothing else', () => {
  assert.deepEqual(draftFields({ title: 'far too long', due_at: '2026-11-04', order_key: 3 }), { title: 'far too long' });
  assert.deepEqual(draftFields({ name: 'Incident', notes: 'x' }), { name: 'Incident', notes: 'x' });
  assert.deepEqual(draftFields(undefined), {});
  assert.deepEqual(draftFields(['title']), {});
});

test('a refusal names the draft fields it is about, read from their JSON Pointer', () => {
  const refusals = fieldRefusals([
    { path: '/title', code: 'items.title_too_long', params: { max: '500' } },
    { path: '/fields/notes', code: 'items.nested' },
    { path: '/a~1b', code: 'items.escaped' },
    { path: '', code: 'items.whole' },
  ]);
  assert.deepEqual(refusals, {
    title: { code: 'items.title_too_long', params: { max: '500' } },
    'a/b': { code: 'items.escaped', params: {} },
  });
  assert.deepEqual(fieldRefusals(undefined), {});
});

test('UC-WRK-38 check 8: a moved page, board or container says what changed in each catalogue, by its title, and where it opens', () => {
  for (const name of ['en.json', 'de.json']) {
    const messages = catalogue(name);
    for (const kind of ['PAGE_MOVE', 'WHITEBOARD_MOVE', 'CONTAINER_REORDER'] as const) {
      assert.ok(messages[`app.sync.what.${kind.toLowerCase()}`], `${name} has no app.sync.what.${kind.toLowerCase()}`);
    }
    assert.ok(messages['app.sync.where.unavailable'], `${name} has no app.sync.where.unavailable`);
  }
  assert.deepEqual(PLACE_KINDS.PAGE_MOVE.collection, 'pages');
  assert.equal(PLACE_KINDS.PAGE_MOVE.nameOf({ title: 'Release notes' }), 'Release notes');
  assert.equal(PLACE_KINDS.PAGE_MOVE.hrefOf('p-1', {}), '/pages/p-1');
  assert.equal(PLACE_KINDS.WHITEBOARD_MOVE.hrefOf('w-1', {}), '/whiteboards/w-1');
  assert.equal(PLACE_KINDS.CONTAINER_REORDER.nameOf({ name: 'Product Studio' }), 'Product Studio');
  assert.equal(PLACE_KINDS.CONTAINER_REORDER.hrefOf('h-1', { type: 'HUB' }), '/hubs/h-1');
  assert.equal(PLACE_KINDS.CONTAINER_REORDER.hrefOf('c-1', { type: 'COLLECTION' }), '/collections/c-1');
});

test('a refused move opens no draft: it has no text to edit, and sent again it is refused again', () => {
  const page = { kind: 'PAGE_MOVE', mutation: { op_id: 'o', kind: 'PAGE_MOVE', payload: { parent_id: 'p' } } } as const;
  assert.equal(opensAsDraft(page, '/pages/x'), false);
  assert.equal(opensAsDraft({ ...page, kind: 'WHITEBOARD_MOVE' }, '/whiteboards/x'), false);
  assert.equal(opensAsDraft({ ...page, kind: 'CONTAINER_REORDER' }, '/hubs/x'), false);
  assert.equal(opensAsDraft({ kind: 'ITEM_PATCH', mutation: { op_id: 'o', kind: 'ITEM_PATCH' } }, '/items/x'), true);
  assert.equal(opensAsDraft({ kind: 'ITEM_PATCH', mutation: { op_id: 'o', kind: 'ITEM_PATCH' } }, ''), false, 'a subject the copy lost opens nothing');
  assert.equal(opensAsDraft({ kind: 'ITEM_PATCH' }, '/items/x'), false, 'a refusal kept without its mutation');
});

test('a move an older server does not know reads as a sentence of its own: the person is online, and moving again is the way', () => {
  for (const kind of Object.keys(PLACE_KINDS)) {
    assert.equal(placeRefusalCode(kind, 'sync.kind_unknown'), 'app.nav.move_server_behind', kind);
  }
  assert.equal(placeRefusalCode('PAGE_MOVE', 'pages.parent_cycle'), undefined);
  assert.equal(placeRefusalCode('ITEM_PATCH', 'sync.kind_unknown'), undefined);
});

test('two moves refused in one answer are said in one sentence, each once, and only those refused since the start', () => {
  const refusal = (id: string, kind: string, at: number, reason: string) => ({ id, reason, record: { kind, at } });
  const refused = [
    refusal('r-old', 'PAGE_MOVE', 5, 'Before this load.'),
    refusal('r-1', 'PAGE_MOVE', 20, 'The page cannot go under itself.'),
    refusal('r-edit', 'ITEM_PATCH', 20, 'Not a move.'),
    refusal('r-2', 'CONTAINER_REORDER', 21, 'You may not change the order here.'),
  ];
  const said = refusedMovesToSay(refused, new Set(), 10);
  assert.deepEqual(said.ids, ['r-1', 'r-2']);
  assert.equal(said.sentence, 'The page cannot go under itself. You may not change the order here.');
  assert.deepEqual(refusedMovesToSay(refused, new Set(['r-1', 'r-2']), 10), { ids: [], sentence: '' }, 'said once');
});

// A refused file says whether it is still on this device: only one refused for the workspace's
// storage keeps its bytes (the sync engine's `RejectedMutation.file`), and only that one is sent
// again. Every other refused file is gone, and its words must not say "kept".
test('a refused file says whether it is still on this device, and only a kept one is sent again', () => {
  const capture = { kind: 'ATTACHMENT_CAPTURE' } as const;
  const file = { fileName: 'big.mov', contentType: 'video/quicktime', size: 10 };
  const known = (code: string) => code === 'media.too_large';
  const cases = [
    [{ ...capture, messageCode: 'capacity.media_bytes', file }, 'app.sync.refused.media_bytes', true],
    [{ ...capture, messageCode: 'capacity.media_bytes' }, 'app.sync.refused.media_bytes_lost', false],
    [{ ...capture, messageCode: 'media.too_large' }, 'app.sync.refused.file_named', false],
    [{ ...capture, messageCode: 'media.infected' }, 'app.sync.refused.file_other', false],
    [{ ...capture }, 'app.sync.refused.file_other', false],
  ] as const;
  for (const [record, code, again] of cases) {
    assert.equal(fileRefusalWords(record, known)?.code, code, JSON.stringify(record));
    assert.equal(sendsFileAgain(record), again, JSON.stringify(record));
    for (const name of ['en.json', 'de.json']) {
      const words = catalogue(name)[code];
      assert.ok(words, `${name} has no ${code}`);
      if (!again) assert.doesNotMatch(words, /kept|bleibt/, `${name}'s ${code} says a deleted file is kept`);
    }
  }
  assert.equal(fileRefusalWords({ kind: 'ITEM_PATCH', messageCode: 'capacity.media_bytes' }, known), undefined, 'not a file');
  // A captured file whose attachment was refused after its upload: its bytes left with the upload.
  for (const messageCode of ['sync.gone', 'access.forbidden', undefined]) {
    const attach = { kind: 'SET_ADD', mutation: { set: 'attachments' }, ...(messageCode ? { messageCode } : {}) } as const;
    assert.equal(fileRefusalWords(attach, known)?.code, 'app.sync.refused.file_other', `a refused attachment (${messageCode}) says the file is kept`);
  }
  assert.equal(fileRefusalWords({ kind: 'SET_ADD', mutation: { set: 'labels' }, messageCode: 'sync.gone' }, known), undefined, 'a label is no file');
  assert.deepEqual(fileRefusalWords({ ...capture, messageCode: 'media.too_large' }, known)?.reason, 'media.too_large');
});

// A push meets one more quota than the file's: an entry created offline past the workspace's
// entries (`CreateWorkItem`, `InstantiateTemplate`). Its words exist in both catalogues.
test('every quota a push can meet has its words', () => {
  for (const name of ['en.json', 'de.json']) {
    for (const code of ['capacity.items', 'capacity.media_bytes', 'app.sync.send_again']) {
      assert.ok(catalogue(name)[code], `${name} has no ${code}`);
    }
  }
});

// The panel's acts on a refused change (scene `sync-queue-panel`): a file kept for a full
// workspace is sent again or dismissed, which deletes it from the device - both are offered; a
// change that opens as a draft is resolved there; any other is dismissed.
test('a file kept for a full workspace offers Send again and Dismiss, a draft opens, any other is dismissed', () => {
  const file = { fileName: 'big.mov', contentType: 'video/quicktime', size: 10 };
  assert.deepEqual(refusalActs({ kind: 'ATTACHMENT_CAPTURE', file }, ''), { resolve: 'send_again', dismiss: true });
  assert.deepEqual(refusalActs({ kind: 'ATTACHMENT_CAPTURE' }, ''), { dismiss: true });
  assert.deepEqual(refusalActs({ kind: 'ITEM_PATCH', mutation: { kind: 'ITEM_PATCH' } as never }, '/items/1'), { resolve: 'open_as_draft', dismiss: false });
  assert.deepEqual(refusalActs({ kind: 'ITEM_PATCH' }, '/items/1'), { dismiss: true });
});

// What the panel's row of a refused change is given (`SyncLine`), from `refusalActs`.
const words = { sendAgain: 'Send again', openAsDraft: 'Open as draft', dismissWhileSending: 'Being sent again' };
const noop = { sendAgain: () => {}, openAsDraft: () => {} };

test('the panel\'s row of a kept file offers both acts, a draft only its own, any other only Dismiss', () => {
  const file = { fileName: 'big.mov', contentType: 'video/quicktime', size: 10 };
  const kept = refusedRowActs(refusalActs({ kind: 'ATTACHMENT_CAPTURE', file }, ''), false, words, noop);
  assert.equal(kept.resolveLabel, 'Send again');
  assert.equal(kept.dismissible, true, 'a kept file offers no Dismiss beside Send again');
  assert.equal(kept.dismissDisabledReason, undefined);
  const draft = refusedRowActs(refusalActs({ kind: 'ITEM_PATCH', mutation: { kind: 'ITEM_PATCH' } as never }, '/items/1'), false, words, noop);
  assert.equal(draft.resolveLabel, 'Open as draft');
  assert.equal(draft.dismissible, false);
  assert.deepEqual(refusedRowActs(refusalActs({ kind: 'ITEM_PATCH' }, '/items/1'), false, words, noop), {});
});

test('a kept file being sent again cannot be dismissed meanwhile, and says why', () => {
  const file = { fileName: 'big.mov', contentType: 'video/quicktime', size: 10 };
  const row = refusedRowActs(refusalActs({ kind: 'ATTACHMENT_CAPTURE', file }, ''), true, words, noop);
  assert.equal(row.isResolving, true);
  assert.equal(row.dismissDisabledReason, 'Being sent again');
});
