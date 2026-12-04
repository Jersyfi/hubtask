// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { forgetHanded, handTo, handedTo, type Imported } from './imported.ts';

/** The tab's session storage, as a page load keeps it. */
const kept = new Map<string, string>();
Object.assign(globalThis, {
  sessionStorage: { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v), removeItem: (k: string) => void kept.delete(k) },
});

const REPORT: Imported = {
  name: 'flow.drawio', at: '2026-12-04T08:00:00Z', target: 'new', ids: ['a', 'b'], unplaced: 0,
  report: { brought: 2, counts: [{ kind: 'SHAPE', count: 2 }], approximated: [], leftOut: [] },
};

// §9.1, done: a board made of a file opens with the report in its pane, even where the navigation
// to it is a page load (a newer release), and as often as its screen is made, until it is closed.
test('a report handed to a new board is there each time it opens, until its pane is closed', () => {
  handTo('b1', REPORT);
  assert.deepEqual(handedTo('b1'), REPORT);
  assert.deepEqual(handedTo('b1'), REPORT, 'a second screen of the same board gets it too');
  assert.equal(handedTo('b2'), undefined);
  forgetHanded('b1');
  assert.equal(handedTo('b1'), undefined);
});
