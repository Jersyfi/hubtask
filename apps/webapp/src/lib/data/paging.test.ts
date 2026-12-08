// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { columnCards, columnRequest, continuedGroup, groupLeaf, reachOf, rowsOfGroups } from './paging.ts';

const rows = (n: number) => Array.from({ length: n }, (_, i) => ({ id: `i-${i}` }));

test('a collection of 250 read 200 at a time says there is more, and how much', () => {
  assert.deepEqual(reachOf({ data: rows(200), total: 250, page: { next_cursor: 'c1', has_more: true } }), { shown: 200, total: 250, hasMore: true });
});

test('the appended second page reaches the end', () => {
  assert.deepEqual(reachOf({ data: rows(250), total: 250, page: { next_cursor: null, has_more: false } }), { shown: 250, total: 250, hasMore: false });
});

test('an answer without has_more but with a cursor still has more', () => {
  assert.equal(reachOf({ data: rows(200), page: { next_cursor: 'c1' } }).hasMore, true);
  assert.equal(reachOf({ data: rows(200), page: { next_cursor: null } }).hasMore, false);
});

test('a list answers its total inside the page', () => {
  assert.deepEqual(reachOf({ data: rows(50), page: { next_cursor: 'c1', has_more: true, total: 1240 } }), { shown: 50, total: 1240, hasMore: true });
  assert.equal(reachOf({ data: rows(50), page: { next_cursor: null, has_more: false } }).total, undefined);
});

test('an answer not yet there holds nothing', () => {
  assert.deepEqual(reachOf(undefined), { shown: 0, total: undefined, hasMore: false });
});

test('a column is continued by its key and its cursor, without the grouping', () => {
  const board = {
    scope: { container_id: 'c-1', include_descendants: false }, include_archived: true,
    group_by: { field: 'bucket_id', limit_per_group: 50 }, sort: [{ field: 'order_key', dir: 'ASC' }],
    filter: { op: 'EQ', field: 'is_completed', value: false }, expand: ['labels', 'counts'], count: 'exact',
  };
  assert.deepEqual(columnRequest(board, 'b-1', 'cur-1'), {
    scope: { container_id: 'c-1', include_descendants: false }, include_archived: true,
    sort: [{ field: 'order_key', dir: 'ASC' }], expand: ['labels', 'counts'],
    filter: { op: 'AND', nodes: [{ op: 'EQ', field: 'is_completed', value: false }, { field: 'bucket_id', op: 'EQ', value: 'b-1' }] },
    page: { cursor: 'cur-1', size: 50 }, count: 'none',
  });
  // The cards with no column are the ones whose value is absent.
  assert.deepEqual(columnRequest({ scope: {}, group_by: { field: 'entry_type' } }, null, 'cur-2')?.filter, { field: 'entry_type', op: 'IS_NULL' });
});

test('a column of 120 cards draws each of them once', () => {
  const first = rows(50);
  const more = rows(120).slice(48);
  const cards = columnCards(first, more);
  assert.equal(cards.length, 120);
  assert.equal(new Set(cards.map((card) => card.id)).size, 120);
});

test('a list\'s group by a parent is continued by the parent, the group without one by none', () => {
  const list = { scope: { container_id: 'c-1' }, group_by: { field: 'parent', limit_per_group: 50 }, filter: { field: 'level', op: 'EQ', value: 'story' } };
  assert.deepEqual(columnRequest(list, 'e-1', 'cur-1')?.filter, { op: 'AND', nodes: [{ field: 'level', op: 'EQ', value: 'story' }, { field: 'parent', op: 'EQ', value: 'e-1' }] });
  assert.deepEqual(groupLeaf('ancestor.epic', null), { field: 'ancestor.epic', op: 'IS_NULL' });
  assert.deepEqual(groupLeaf('goals', 'g-1'), { field: 'goals', op: 'CONTAINS', value: 'g-1' });
});

test('no leaf names the parents out of sight or the entries serving no goal, so neither group is continued', () => {
  assert.equal(groupLeaf('parent', 'UNAVAILABLE'), undefined);
  assert.equal(groupLeaf('ancestor.epic', 'UNAVAILABLE'), undefined);
  assert.equal(groupLeaf('goals', null), undefined);
  assert.equal(columnRequest({ group_by: { field: 'parent' } }, 'UNAVAILABLE', 'cur-1'), undefined);
  // A column's key is a value like any other.
  assert.deepEqual(groupLeaf('status', 'UNAVAILABLE'), { field: 'status', op: 'EQ', value: 'UNAVAILABLE' });
});

test('a continued group holds its first rows and the next ones once, and says whether more follow', () => {
  const group = { key: 'e-1', head: null, data: rows(50), page: { next_cursor: 'cur-1', has_more: true } };
  const continued = continuedGroup(group, { data: rows(60).slice(49), page: { next_cursor: null, has_more: false } });
  assert.equal(continued.data.length, 60);
  assert.equal(reachOf(continued).hasMore, false);
  assert.equal(continued.head, null, 'the head stays the server\'s');
  assert.equal(continuedGroup(group, undefined), group);
});

test('the rows of every page of groups, in the groups\' order, each once', () => {
  const first = [{ key: 'e-1', data: [{ id: 'a' }, { id: 'b' }] }];
  const later = [{ key: 'e-2', data: [{ id: 'c' }, { id: 'a' }] }];
  assert.deepEqual(rowsOfGroups([...first, ...later]).map((row) => row.id), ['a', 'b', 'c']);
});
