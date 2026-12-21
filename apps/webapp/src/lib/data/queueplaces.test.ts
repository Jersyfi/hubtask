// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

import { ENTITY_PLACES, PLACE_KINDS, QUEUEABLE_ENTITIES, draftFields, fieldRefusals, opensAsDraft, placeRefusalCode, refusedMovesToSay } from './queueplaces.ts';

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
