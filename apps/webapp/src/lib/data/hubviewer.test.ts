// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { hubsReadAlone, hubsToReview, pagesToReviewIn, roleFromViewer } from './hubviewer.ts';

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
