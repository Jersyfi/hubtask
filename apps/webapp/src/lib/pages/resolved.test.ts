// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The references a page or a text resolved, and the ones whose read failed: an embed's head says
// so and offers to read them again (scene `live-embed-failed`).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { ReferenceTarget } from '@hubtask/sync-engine';

import { Resolved, embedHead } from './resolved.ts';

const board = { kind: 'WHITEBOARD', id: 'B-1' } as const;
const words = { loading: '…', failed: 'Could not be read' };

test('a reference of a failed chunk is failed, and its embed\'s head says so instead of "…"', () => {
  const resolved = new Resolved();
  let told = 0;
  resolved.subscribe(() => void (told += 1));
  resolved.failedChunk([board]);
  assert.equal(resolved.isFailed({ kind: 'whiteboard', id: 'b-1' }), true, 'a key is read as the resolver keys it');
  assert.equal(told, 1, 'the embed was not told');
  assert.deepEqual(embedHead(undefined, resolved.isFailed(board), words), { title: '…', failed: 'Could not be read' });
  assert.deepEqual(resolved.failedReferences(), [board], 'the reference to read again was lost');
});

test('an answer clears the failure; a failed chunk keeps a target already read', () => {
  const resolved = new Resolved();
  resolved.failedChunk([board]);
  resolved.answered([{ kind: 'WHITEBOARD', id: 'B-1', available: true, title: 'Flow' } as unknown as ReferenceTarget]);
  assert.equal(resolved.isFailed(board), false);
  resolved.failedChunk([board]);
  assert.equal(resolved.isFailed(board), false, 'a target read before is shown as failed');
  assert.equal(resolved.get(board)?.id, 'B-1');
  assert.deepEqual(embedHead('Flow', false, words), { title: 'Flow', failed: undefined });
});
