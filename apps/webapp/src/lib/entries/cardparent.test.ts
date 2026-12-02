// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { cardParentOf, parentOnLevel } from './cardparent.ts';

const EPIC = 'e1';
const heads = [
  { key: EPIC, head: { id: EPIC, available: true, title: 'Checkout redesign', level: 'epic' } },
  { key: 'UNAVAILABLE', head: null },
];

// UC-WRK-49 check 4: a card shows its parent, as the reader may read it.
test('a card names its tree parent by the head the server answered', () => {
  assert.deepEqual(cardParentOf({ parent_id: EPIC }, heads, false), { variant: 'parent', id: EPIC, title: 'Checkout redesign', level: 'epic', type: undefined });
});

test('a tree parent among no head read is Not available once every head is read, unknown before', () => {
  assert.deepEqual(cardParentOf({ parent_id: 'hidden' }, heads, true), { variant: 'not-available' });
  assert.equal(cardParentOf({ parent_id: 'hidden' }, heads, false), undefined);
});

test('a head answered as not available is Not available, without its id', () => {
  assert.deepEqual(cardParentOf({ parent_id: 'x' }, [{ key: 'x', head: { available: false } }], false), { variant: 'not-available' });
});

test('without a tree parent the parent in another place, else none', () => {
  assert.deepEqual(cardParentOf({ parent_id: null, part_of: { id: 'i1', available: true, title: 'Faster checkout', level: 'initiative', type: 'TASK' } }, [], false),
    { variant: 'parent', id: 'i1', title: 'Faster checkout', level: 'initiative', type: 'TASK' });
  assert.deepEqual(cardParentOf({ parent_id: null, part_of: { available: false } }, [], false), { variant: 'not-available' });
  assert.deepEqual(cardParentOf({ parent_id: null }, [], false), { variant: 'none' });
});

// Finding 38 of S13's coherence review: a column named by a level shows a parent of that level; a
// feature whose capability was skipped names no epic under CAPABILITY.
test('a parent of another level than the column\'s is not shown in it', () => {
  const epic = cardParentOf({ parent_id: EPIC }, heads, false);
  assert.equal(parentOnLevel(epic, 'capabilities'), undefined);
  assert.deepEqual(parentOnLevel(epic, 'epic'), epic);
  assert.deepEqual(parentOnLevel(epic, undefined), epic, 'a column without a level shows any parent');
  assert.deepEqual(parentOnLevel({ variant: 'none' }, 'capabilities'), { variant: 'none' });
  assert.deepEqual(parentOnLevel({ variant: 'not-available' }, 'capabilities'), { variant: 'not-available' });
});
