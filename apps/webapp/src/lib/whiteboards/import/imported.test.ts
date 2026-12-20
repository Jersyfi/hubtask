// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { forgetAllHanded, forgetHanded, handTo, handedTo, type Imported } from './imported.ts';

/** The tab's session storage, as a page load keeps it. */
const kept = new Map<string, string>();
Object.assign(globalThis, {
  sessionStorage: {
    getItem: (k: string) => kept.get(k) ?? null,
    setItem: (k: string, v: string) => void kept.set(k, v),
    removeItem: (k: string) => void kept.delete(k),
    key: (i: number) => [...kept.keys()][i] ?? null,
    get length() { return kept.size; },
  },
});

const REPORT: Imported = {
  name: 'flow.drawio', at: '2026-12-04T08:00:00Z', target: 'new', ids: ['a', 'b'], unplaced: 0,
  report: { brought: 2, counts: [{ kind: 'SHAPE', count: 2 }], approximated: [], leftOut: [] },
};
const AMELIA = 'acc-amelia';
const BRUNO = 'acc-bruno';

// §9.1, done: a board made of a file opens with the report in its pane, even where the navigation
// to it is a page load (a newer release), and as often as its screen is made, until it is closed.
test('a report handed to a new board is there each time it opens, until its pane is closed', () => {
  handTo(AMELIA, 'b1', REPORT);
  assert.deepEqual(handedTo(AMELIA, 'b1'), REPORT);
  assert.deepEqual(handedTo(AMELIA, 'b1'), REPORT, 'a second screen of the same board gets it too');
  assert.equal(handedTo(AMELIA, 'b2'), undefined);
  forgetHanded(AMELIA, 'b1');
  assert.equal(handedTo(AMELIA, 'b1'), undefined);
});

// A report names a person's file and what it held: another account signing in on the same tab
// never sees it, and sign-out leaves none behind.
test('a report handed by one account is never shown to another, and sign-out removes every one', () => {
  handTo(AMELIA, 'b1', REPORT);
  assert.equal(handedTo(BRUNO, 'b1'), undefined, 'another account opening the same board');
  assert.equal(handedTo(undefined, 'b1'), undefined, 'nobody signed in');
  handTo(undefined, 'b3', REPORT);
  assert.equal([...kept.keys()].length, 1, 'nothing is kept for nobody');
  kept.set('hubtask.other', 'stays');
  forgetAllHanded();
  assert.equal(handedTo(AMELIA, 'b1'), undefined);
  assert.deepEqual([...kept.keys()], ['hubtask.other'], 'only the reports are removed');
});
