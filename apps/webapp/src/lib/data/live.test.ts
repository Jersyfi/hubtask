// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { matchesPath, type ChangeRecord } from '@hubtask/sync-engine';

import { pathsFor, revokedContainerOf, unaffected } from './live.ts';

const record = (over: Partial<ChangeRecord>): ChangeRecord =>
  ({ op: 'UPSERT', entity: 'item', entity_id: 'i-1', ...over }) as ChangeRecord;

test('an entry makes its lists, its own document, its history and its status stale - and nothing under it', () => {
  const paths = pathsFor(record({ entity_id: 'i-1', container_id: 'c-1' }));
  // Its steps and clocks too: somebody else's tick or step moves a workflow entry's status.
  assert.deepEqual(paths, ['/items:query', '/items/i-1$', '/items/i-1/activity', '/items/i-1/steps', '/items/i-1/sla']);
  // Naming `/items` would cover the thread, the reminders and the series of a retitled entry.
  assert.equal(paths.some((name) => matchesPath(name, '/items/i-1/comments')), false);
  assert.equal(paths.some((name) => matchesPath(name, '/items/i-1?expand=labels')), true, 'the document, as the page reads it');
  // A deletion is a row of the trash as well.
  assert.ok(pathsFor(record({ op: 'DELETE', entity_id: 'i-1' })).includes('/trash'));
});

test('an entry is recognised under both names the server writes', () => {
  // The change log records one as `item` and the purge records one as `work_item`. Guessing would
  // go blind for whichever writer was guessed against.
  assert.deepEqual(pathsFor(record({ entity: 'work_item' })), pathsFor(record({ entity: 'item' })));
});

test('a record this client does not draw makes nothing stale', () => {
  // Empty is a real answer and the common one. Reloading everything "to be safe" would turn one
  // person's edit into a reload of every screen in the workspace.
  assert.deepEqual(pathsFor(record({ entity: 'something_newer' })), []);
  assert.deepEqual(pathsFor(record({ entity: 'outbox_event' })), []);
});

test('each entity names what it is actually drawn on', () => {
  // A container's record makes its entries stale too: a change of its structure moves what each
  // of them is marked hidden, and the record cannot say whether the structure is what moved.
  assert.deepEqual(pathsFor(record({ entity: 'container', entity_id: 'c-1' })), ['/containers$', '/containers/c-1$', '/items:query', '/items/*$']);
  // The record names the reminder, not its entry: every open entry's reminders, and only those.
  assert.deepEqual(pathsFor(record({ entity: 'reminder', entity_id: 'r-9' })), ['/items/*/reminders']);
  assert.deepEqual(pathsFor(record({ entity: 'comment', entity_id: 'k-1', container_id: 'c-1' })), ['/items/*/comments']);
  assert.deepEqual(pathsFor(record({ entity: 'recurrence_rule', entity_id: 'q-1' })), ['/items/*/recurrence', '/items/*$']);
  assert.deepEqual(pathsFor(record({ entity: 'saved_view' })), ['/views']);
  assert.deepEqual(pathsFor(record({ entity: 'template' })), ['/templates']);
  assert.deepEqual(pathsFor(record({ entity: 'account', entity_id: 'a-1' })), ['/accounts/a-1']);
  // A label belongs to a collection and is drawn, expanded, on the entries in it.
  assert.deepEqual(pathsFor(record({ entity: 'label', container_id: 'c-1' })), ['/containers/c-1/labels', '/items:query', '/items/*$']);
  assert.deepEqual(pathsFor(record({ entity: 'bucket', container_id: 'c-1' })), ['/containers/c-1/buckets', '/items:query']);
});

test('a page or a board makes its hub\'s tree and the trash stale, its own document only when it is gone', () => {
  // The record of a body save is the writer's own too: re-reading the open page or board on it
  // would draw the saved body over the one being typed (pages.saveBody, whiteboards.saveScene).
  assert.deepEqual(pathsFor(record({ entity: 'page', entity_id: 'p-1', container_id: 'h-1' })), ['/hubs/h-1/pages', '/trash', '/containers$']);
  assert.deepEqual(pathsFor(record({ op: 'DELETE', entity: 'page', entity_id: 'p-1', container_id: 'h-1' })), ['/hubs/h-1/pages', '/trash', '/containers$', '/pages/p-1$']);
  assert.ok(pathsFor(record({ entity: 'page', container_id: 'h-1' })).some((name) => matchesPath(name, '/hubs/h-1/pages?templates=true')));
  assert.deepEqual(pathsFor(record({ entity: 'whiteboard', entity_id: 'w-1', container_id: 'h-1' })), ['/hubs/h-1/whiteboards', '/trash']);
  assert.deepEqual(pathsFor(record({ op: 'DELETE', entity: 'whiteboard', entity_id: 'w-1', container_id: 'h-1' })), ['/hubs/h-1/whiteboards', '/trash', '/whiteboards/w-1$']);
});

test('the workspace vocabulary makes its own lists stale', () => {
  assert.deepEqual(pathsFor(record({ entity: 'entry_type' })), ['/entry-types']);
  assert.deepEqual(pathsFor(record({ entity: 'link_type' })), ['/link-types']);
  // An open entry's step choices are read from its own steps, not from the workflow list.
  assert.deepEqual(pathsFor(record({ entity: 'workflow' })), ['/workflows', '/items/*/steps']);
  assert.ok(pathsFor(record({ entity: 'workflow' })).some((name) => matchesPath(name, '/items/i-1/steps')));
});

test('a module switch makes the switches, every place\'s set and the manifest stale', () => {
  // UC-INS-21 check 12: what the switching client invalidates itself (modules.switch), so a
  // product switched off leaves every other device's navigation without a reload.
  const names = ['/tenant/modules', '/meta/capabilities', '/containers/*/modules', '/containers$'];
  assert.deepEqual(pathsFor(record({ entity: 'setting', entity_id: 'h-1', container_id: 'h-1' })), names);
  for (const read of ['/meta/capabilities', '/tenant/modules', '/tenant/modules?hub_id=h-1', '/containers/h-1/modules', '/containers/c-9/modules']) {
    assert.ok(names.some((name) => matchesPath(name, read)), read);
  }
});

test('the workspace\'s own record makes the workspace stale too, so its name and look follow', () => {
  // UC-INS-22 check 7: a change of the name, a picture, the choice or the switch is the workspace's
  // `setting` record under no hub (ADR-0112), and the header reads `/tenant/look` again on it -
  // the read every member may make - and the workspace where this reader holds it.
  const names = pathsFor(record({ entity: 'setting', entity_id: 't-1' }));
  assert.deepEqual(names, ['/tenant/modules', '/meta/capabilities', '/containers/*/modules', '/containers$', '/tenant$', '/tenant/look']);
  assert.ok(names.some((name) => matchesPath(name, '/tenant')));
  assert.ok(names.some((name) => matchesPath(name, '/tenant/look')));
  // A hub's switch is not the workspace's: neither is read again for it.
  const hubs = pathsFor(record({ entity: 'setting', entity_id: 'h-1', container_id: 'h-1' }));
  assert.equal(hubs.some((name) => matchesPath(name, '/tenant') || matchesPath(name, '/tenant/look')), false);
});

test('a board comment makes the boards\' threads stale, and not the board', () => {
  // UC-CNV-09 check 6: the record names the comment, so every thread being read - the open
  // board's panel and the home's - and never the scene, which somebody may be drawing.
  const names = pathsFor(record({ entity: 'whiteboard_comment', entity_id: 'k-1', container_id: 'h-1' }));
  assert.deepEqual(names, ['/whiteboards/*/comments']);
  assert.ok(names.some((name) => matchesPath(name, '/whiteboards/w-1/comments')));
  assert.equal(names.some((name) => matchesPath(name, '/whiteboards/w-1')), false);
  assert.equal(names.some((name) => matchesPath(name, '/hubs/h-1/whiteboards')), false);
});

test('every entity the server records and this client draws makes something stale', () => {
  // The server has no closed set of entity names - `sync.Change.Entity` is a string each service
  // names - so this is the list of those this client draws; a name missing from `pathsFor` would
  // fall into `default` and be dropped without a word.
  const drawn = [
    'item', 'work_item', 'container', 'comment', 'label', 'bucket', 'reminder', 'recurrence_rule', 'media_object',
    'membership', 'group', 'custom_field', 'custom_field_definition', 'saved_view', 'template', 'account',
    'page', 'whiteboard', 'entry_type', 'link_type', 'workflow', 'setting', 'whiteboard_comment',
  ];
  for (const entity of drawn) {
    assert.notDeepEqual(pathsFor(record({ entity, entity_id: 'x-1', container_id: 'c-1' })), [], entity);
  }
});

test('a revocation names the container that was lost', () => {
  // §6 and §9 rule 3 bind a client to delete what it holds for a container it lost. A cache is all
  // this client holds, so "delete" is "drop it" — but it is the same obligation.
  assert.equal(
    revokedContainerOf(record({ op: 'ACCESS_REVOKED', entity: 'container', entity_id: 'c-1' })),
    'c-1',
  );
  // A record about something *inside* a lost container names the container beside it.
  assert.equal(
    revokedContainerOf(record({ op: 'ACCESS_REVOKED', entity: 'item', entity_id: 'i-1', container_id: 'c-2' })),
    'c-2',
  );
  assert.equal(revokedContainerOf(record({ op: 'UPSERT' })), undefined);
  assert.equal(revokedContainerOf(record({ op: 'DELETE' })), undefined);
});

test('an entry of another collection leaves a collection level or board alone, unless it was on it', () => {
  const level = (container: string, descendants: boolean) =>
    ({ path: '/items:query', body: { scope: { container_id: container, include_descendants: descendants } } });
  const empty = { data: [], groups: [] };
  const elsewhere = record({ entity_id: 'i-9', container_id: 'c-a' });

  assert.equal(unaffected(elsewhere, level('c-b', false), empty), true, 'a move in A reloads the board of B');
  assert.equal(unaffected(elsewhere, level('c-a', false), empty), false, 'its own collection is not reloaded');
  assert.equal(unaffected(elsewhere, level('c-b', true), empty), false, 'a subtree may span collections');
  // Moved out of B into A: B shows it, so B reloads - in a list or in a board's column.
  assert.equal(unaffected(elsewhere, level('c-b', false), { data: [{ id: 'i-9' }], groups: [] }), false);
  assert.equal(unaffected(elsewhere, level('c-b', false), { data: [], groups: [{ data: [{ id: 'i-9' }] }] }), false);
  assert.equal(unaffected(record({ entity_id: 'i-9' }), level('c-b', false), empty), false, 'a record without a container');
  assert.equal(unaffected(record({ entity: 'label', container_id: 'c-a' }), level('c-b', false), empty), false);
});
