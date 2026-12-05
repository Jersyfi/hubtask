// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { childLevelOf, childrenProgressOf, parentFieldOf, type ParentField } from './parentfield.ts';

const marks = (field: ParentField | undefined) => (field?.variant === 'parent' ? { isTrashed: field.isTrashed, isHidden: field.isHidden } : undefined);

const EPIC = { id: 'e1', title: 'Checkout redesign', level: 'epic', type: 'TASK' as const, deleted_at: null };
const placeOf = (collectionId: string, hubId?: string) => (collectionId === 'c9' && hubId === 'h9' ? 'Portfolio › Initiatives 2027' : undefined);

// UC-WRK-48 check 1 and scene #s7: one field, the tree parent or the parent in another place.
test('the tree parent reads as itself, without a place', () => {
  assert.deepEqual(parentFieldOf({ parent_id: 'e1' }, EPIC, placeOf), {
    variant: 'parent', id: 'e1', title: 'Checkout redesign', level: 'epic', type: 'TASK', isTrashed: false, isHidden: false,
  });
});

test('a tree parent not read yet is unknown, never guessed', () => {
  assert.equal(parentFieldOf({ parent_id: 'e1' }, undefined, placeOf), undefined);
});

test('a parent in another place carries its hub and collection', () => {
  const part_of = { id: 'i1', available: true, title: 'Faster checkout everywhere', level: 'initiative', type: 'TASK' as const, collection_id: 'c9', hub_id: 'h9', trashed: false };
  assert.deepEqual(parentFieldOf({ parent_id: null, part_of }, undefined, placeOf), {
    variant: 'parent', id: 'i1', title: 'Faster checkout everywhere', level: 'initiative', type: 'TASK', place: 'Portfolio › Initiatives 2027', isTrashed: false, isHidden: false,
  });
});

// UC-WRK-48 check 2: nothing but the words, no link and no id.
test('a parent out of reach is Not available and carries no id', () => {
  const shown = parentFieldOf({ part_of: { available: false } }, undefined, placeOf);
  assert.deepEqual(shown, { variant: 'not-available' });
});

// UC-WRK-48 check 4: trashed it reads as trashed; on a hidden level with the hidden mark.
test('a trashed parent in another place reads as trashed', () => {
  const part_of = { id: 'i1', available: true, title: 'Old', collection_id: 'c9', hub_id: 'h9', trashed: true };
  assert.equal(marks(parentFieldOf({ part_of }, undefined, placeOf))?.isTrashed, true);
});

test('a tree parent in the trash or on a hidden level says so', () => {
  const shown = parentFieldOf({ parent_id: 'e1' }, { ...EPIC, deleted_at: '2027-01-02T00:00:00Z', hidden: { level: true, capabilities: [], below: 0 } }, placeOf);
  assert.deepEqual(marks(shown), { isTrashed: true, isHidden: true });
});

test('an entry without a parent has no field', () => {
  assert.equal(parentFieldOf({ parent_id: null, part_of: null }, undefined, placeOf), undefined);
});

test('a parent in another place on a hidden level reads with the hidden mark', () => {
  const part_of = { id: 'i1', available: true, title: 'Faster checkout everywhere', collection_id: 'c9', hub_id: 'h9', trashed: false, hidden: true };
  assert.deepEqual(marks(parentFieldOf({ part_of }, undefined, placeOf)), { isTrashed: false, isHidden: true });
});

// UC-WRK-48 check 3 and scene #s7: the children as a checklist, headed by their level, counted.
test('the children are counted as the server counted them for this reader', () => {
  const children = [{ completion: { is_completed: true } }, { completion: { is_completed: false } }];
  assert.deepEqual(childrenProgressOf({ progress: { done: 5, total: 8 } }, children), { done: 5, total: 8 });
});

test('without the server\'s count, the children held are counted', () => {
  const children = [{ completion: { is_completed: true } }, { completion: { is_completed: true } }, { completion: { is_completed: false } }];
  assert.deepEqual(childrenProgressOf({}, children), { done: 2, total: 3 });
  assert.equal(childrenProgressOf({}, []), undefined, 'nothing to count');
});

test('the children are headed by the one level the entry\'s level holds', () => {
  const levels = [{ key: 'epic', children: ['story'] }, { key: 'task', children: ['work_package', 'activity'] }];
  assert.equal(childLevelOf('epic', levels), 'story');
  assert.equal(childLevelOf('task', levels), undefined, 'two levels: no one name');
  assert.equal(childLevelOf('unknown', levels), undefined);
  assert.equal(childLevelOf(undefined, levels), undefined);
});
