// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { matchesPath, type Page } from '@hubtask/sync-engine';

import { engine } from './engine.ts';
import { hubsReadAlone, hubsToReview, pagesToReviewIn, roleFromViewer } from './hubviewer.ts';
import { pathsFor } from './live.ts';
import { pages } from './pages.svelte.ts';
import { changeTouches, pageTouches, reviewTouches, trashInvalidates } from './pages.ts';
import { GROUP_TOUCHES, MEMBERSHIP_TOUCHES, MODULE_TOUCHES } from './touches.ts';

const viewers = new Map([
  ['h-1', { role: 'ADMIN' as const, modules_on: ['KNOWLEDGE' as const], pages_to_review: 2 }],
  ['h-2', { role: null, modules_on: [], pages_to_review: 0 }],
  ['h-3', { role: 'MEMBER' as const, modules_on: ['KNOWLEDGE' as const], pages_to_review: 1 }],
]);

test('the hub list\'s viewer counts the pages to review across the hubs, and names the hubs that hold any', () => {
  assert.equal(pagesToReviewIn(viewers, ['h-1', 'h-2', 'h-3']), 3);
  assert.deepEqual(hubsToReview(viewers, ['h-1', 'h-2', 'h-3']), ['h-1', 'h-3']);
});

test('a hub whose viewer names a role is read alone for nothing; one without, or a server without viewer, reads its memberships as before', () => {
  assert.deepEqual(hubsReadAlone(viewers, ['h-1', 'h-2', 'h-3']), ['h-2']);
  assert.deepEqual(hubsReadAlone(undefined, ['h-1', 'h-2']), ['h-1', 'h-2']);
  assert.equal(roleFromViewer(viewers, 'h-1'), 'ADMIN');
  assert.equal(roleFromViewer(viewers, 'h-2'), undefined);
  assert.equal(roleFromViewer(undefined, 'h-1'), undefined);
});

const HUBS = '/containers?type=HUB&page_size=200&expand=viewer';
const page = { id: 'p-1', hub_id: 'h-1' };
const recordOf = (entity: string, container: string | null) => pathsFor({ entity, entity_id: 'x-1', container_id: container, op: 'UPSERT' } as Parameters<typeof pathsFor>[0]);

// Each name a write or a record gives that changes what `viewer` says: the reader's role, the
// modules on, the pages to review.
for (const [what, names] of [
  ['a membership written', MEMBERSHIP_TOUCHES],
  ['a group written', GROUP_TOUCHES],
  ['a module or an option switched', MODULE_TOUCHES],
  ['a page reviewed, restored, moved to another hub or restricted', reviewTouches(page)],
  ['a page archived', changeTouches(page, { archived: true })],
  ['a page made a template', changeTouches(page, { template: true })],
  ['a page trashed, the screen left', trashInvalidates(page, true)],
  ['a page trashed, the screen kept', trashInvalidates(page, false)],
  ["a membership's record", recordOf('membership', 'h-1')],
  ["a group's record", recordOf('group', null)],
  ["a hub's setting", recordOf('setting', 'h-1')],
  ["the workspace's setting", recordOf('setting', null)],
  ["a hub's record", recordOf('container', null)],
] as const) {
  test(`the hub list is read again for ${what}, and no hub's options with it`, () => {
    assert.ok(names.some((name) => matchesPath(name, HUBS)), 'the hub list keeps the older viewer');
    assert.equal(names.includes('/containers'), false, 'the prefix reads every hub again');
  });
}

test('a title changed, a board drawn on and a page\'s record read no hub list again at once', () => {
  for (const names of [changeTouches(page, { title: 'New' }), pageTouches('h-1', 'p-1'), recordOf('whiteboard', 'h-1'), recordOf('page', 'h-1')]) {
    assert.equal(names.some((name) => matchesPath(name, HUBS)), false);
  }
});

test('a page moved in its hub reads the hub list again: under or out of a restricted page, its owner may read it or not', async (t) => {
  const mutate = t.mock.method(engine, 'mutate', async () => ({}));
  await pages.move(page as Page, { parent_id: 'p-2' });
  const names = mutate.mock.calls[0]?.arguments[3]?.invalidates ?? [];
  assert.ok(names.some((name) => matchesPath(name, HUBS)), 'the hub list keeps the older count');
  assert.ok(names.includes('/pages/p-1') && names.includes('/hubs/h-1/pages'), 'the page and its lists are read again as before');
});
