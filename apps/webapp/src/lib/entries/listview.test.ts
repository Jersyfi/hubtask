// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import test from 'node:test';
import assert from 'node:assert/strict';

import {
  defaultArrangement,
  dueBandOf,
  groupRows,
  isParentGrouping,
  isServerGrouping,
  offeredFields,
  offeredGrouping,
  offeredGroupings,
  openingArrangement,
  rememberArrangement,
  rollupsAsked,
  toggleField,
  type ListOffer,
} from './listview.ts';

const project: ListOffer = { isSimple: false, isLevelled: true, offersAmount: false, hasColumns: true, carriesDue: true, carriesPeople: true, carriesLabels: true };
const shopping: ListOffer = { isSimple: true, isLevelled: false, offersAmount: true, hasColumns: false, carriesDue: false, carriesPeople: false, carriesLabels: true };

function memory() {
  const kept = new Map<string, string>();
  return { getItem: (key: string) => kept.get(key) ?? null, setItem: (key: string, value: string) => void kept.set(key, value) };
}

test('a template brings its arrangement: a list its amount by category, done at the end; a project its fields', () => {
  assert.deepEqual(defaultArrangement(shopping), { fields: ['amount'], grouping: 'category', done: 'bottom' });
  assert.deepEqual(defaultArrangement(project), { fields: ['due', 'people', 'labels', 'progress'], grouping: 'none', done: 'inline' });
});

test('only what the collection carries is offered, as a field and as a grouping', () => {
  assert.deepEqual(offeredFields(shopping), ['amount', 'labels']);
  assert.deepEqual(offeredGroupings(shopping), ['none', 'category']);
  assert.deepEqual(offeredFields(project), ['key', 'column', 'due', 'people', 'labels', 'progress', 'earliest', 'latest']);
  assert.deepEqual(offeredGroupings(project), ['none', 'category', 'column', 'assignee', 'due']);
});

// #s6: Story · Status · Points · Due - the estimate where the place uses Estimates, and only there.
test('the estimate is a column before the due date where the place uses estimates, and nowhere else', () => {
  assert.deepEqual(offeredFields({ ...project, offersEstimate: true }).slice(0, 4), ['key', 'column', 'estimate', 'due']);
  assert.equal(offeredFields(project).includes('estimate'), false);
});

test('a view of one level groups by its parent and by each level further up; the tree and the top level by neither', () => {
  assert.deepEqual(offeredGroupings({ ...project, levelsAbove: ['story', 'epic'] }).slice(-2), ['parent', 'ancestor.epic'], 'a sub-task: its story, then the epic above');
  assert.deepEqual(offeredGroupings({ ...project, levelsAbove: ['epic'] }).slice(-1), ['parent']);
  assert.deepEqual(offeredGroupings({ ...project, levelsAbove: [] }), offeredGroupings(project), 'the top level has no parent to group by');
  const store = memory();
  rememberArrangement(store, 'anna', 'app', { fields: [], grouping: 'ancestor.epic', done: 'inline' });
  assert.equal(openingArrangement({ store, accountId: 'anna', collectionId: 'app', offer: { ...project, levelsAbove: ['story', 'epic'] } }).grouping, 'ancestor.epic');
  assert.equal(openingArrangement({ store, accountId: 'anna', collectionId: 'app', offer: { ...project, levelsAbove: ['epic'] } }).grouping, 'parent', 'the epic is the stories\' parent, so by parent');
  assert.equal(openingArrangement({ store, accountId: 'anna', collectionId: 'app', offer: { ...project, levelsAbove: ['feature', 'capability'] } }).grouping, 'none', 'a level not above the shown one is not a grouping');
  assert.equal(offeredGrouping({ ...project, levelsAbove: ['epic'] }, 'ancestor.epic'), 'parent', 'a view by the parent level groups by parent (#s6)');
  assert.equal(offeredGrouping({ ...project, levelsAbove: ['story', 'epic'] }, 'ancestor.epic'), 'ancestor.epic');
  assert.equal(offeredGrouping({ ...project, levelsAbove: [] }, 'ancestor.epic'), undefined);
  assert.equal(offeredGrouping(project, 42), undefined);
  assert.equal(isParentGrouping('ancestor.epic'), true);
  assert.equal(isParentGrouping('assignee'), false);
});

test('the device keeps an arrangement, and a kept value the collection no longer offers falls back', () => {
  const store = memory();
  rememberArrangement(store, 'anna', 'kitchen', { fields: ['labels', 'due', 'amount'], grouping: 'column', done: 'hidden' });
  const opened = openingArrangement({ store, accountId: 'anna', collectionId: 'kitchen', offer: project });
  assert.deepEqual(opened, { fields: ['due', 'labels'], grouping: 'column', done: 'hidden' }, 'amount is not offered; the order is the columns\'');
  const elsewhere = openingArrangement({ store, accountId: 'anna', collectionId: 'kitchen', offer: shopping });
  assert.equal(elsewhere.grouping, 'category', 'a grouping the list does not offer falls back to the template\'s');
  store.setItem('hubtask.list.anna.garden', '{not json');
  assert.deepEqual(openingArrangement({ store, accountId: 'anna', collectionId: 'garden', offer: shopping }), defaultArrangement(shopping));
});

test('a field toggles in and out and the columns keep their order', () => {
  assert.deepEqual(toggleField(['labels'], 'due'), ['due', 'labels']);
  assert.deepEqual(toggleField(['due', 'labels'], 'due'), ['labels']);
});

interface R { id: string; depth: number; key: string | null; done: boolean }
const r = (id: string, depth: number, key: string | null, done = false): R => ({ id, depth, key, done });
const ids = (rows: readonly R[]) => rows.map((row) => row.id);

test('groups take whole blocks - a row with what is open under it - in the given order, the rest last', () => {
  const rows = [r('a', 0, 'doing'), r('a1', 1, null), r('b', 0, null), r('c', 0, 'todo'), r('d', 0, 'doing')];
  const { groups, done } = groupRows(rows, { depthOf: (x) => x.depth, keyOf: (x) => x.key, isDone: (x) => x.done, order: ['todo', 'doing'], done: 'inline', grouping: 'column' });
  assert.deepEqual(groups.map((group) => [group.key, ids(group.rows)]), [['todo', ['c']], ['doing', ['a', 'a1', 'd']], [null, ['b']]]);
  assert.deepEqual(done, []);
});

test('what is done is gathered at the end, left out, or left where it stands', () => {
  const rows = [r('a', 0, null), r('b', 0, null, true), r('b1', 1, null), r('c', 0, null)];
  const options = { depthOf: (x: R) => x.depth, keyOf: (x: R) => x.key, isDone: (x: R) => x.done, order: [], grouping: 'none' as const };
  const bottom = groupRows(rows, { ...options, done: 'bottom' });
  assert.deepEqual(ids(bottom.groups[0]!.rows), ['a', 'c']);
  assert.deepEqual(ids(bottom.done), ['b', 'b1']);
  assert.deepEqual(groupRows(rows, { ...options, done: 'hidden' }).done, []);
  assert.deepEqual(ids(groupRows(rows, { ...options, done: 'inline' }).groups[0]!.rows), ['a', 'b', 'b1', 'c']);
});

test('a date falls in its band on the reader\'s day', () => {
  assert.equal(dueBandOf('2026-10-20', '2026-10-24', '2026-10-30'), 'overdue');
  assert.equal(dueBandOf('2026-10-24', '2026-10-24', '2026-10-30'), 'today');
  assert.equal(dueBandOf('2026-10-28', '2026-10-24', '2026-10-30'), 'week');
  assert.equal(dueBandOf('2026-11-12', '2026-10-24', '2026-10-30'), 'later');
  assert.equal(dueBandOf(undefined, '2026-10-24', '2026-10-30'), null);
});

test('the entry type is a column and a grouping only where the workspace shows types (UC-FLW-01 check 6)', () => {
  const typed: ListOffer = { ...project, showsTypes: true };
  assert.deepEqual(offeredFields(typed), ['key', 'type', 'column', 'due', 'people', 'labels', 'progress', 'earliest', 'latest']);
  assert.deepEqual(offeredGroupings(typed), ['none', 'type', 'category', 'column', 'assignee', 'due']);
  assert.equal(offeredFields(project).includes('type'), false);
  assert.equal(offeredGroupings(project).includes('type'), false);
  assert.deepEqual(toggleField(['due'], 'type'), ['type', 'due']);
  const store = memory();
  rememberArrangement(store, 'anna', 'kitchen', { fields: ['type'], grouping: 'type', done: 'inline' });
  assert.deepEqual(openingArrangement({ store, accountId: 'anna', collectionId: 'kitchen', offer: typed }), { fields: ['type'], grouping: 'type', done: 'inline' });
  assert.deepEqual(openingArrangement({ store, accountId: 'anna', collectionId: 'kitchen', offer: project }), { fields: [], grouping: 'none', done: 'inline' }, 'without the workflows module the type falls back');
});

test('the key is a column of every list with levels, shown first where the workspace runs workflows', () => {
  assert.equal(offeredFields(shopping).includes('key'), false, 'a shopping list draws no keys');
  assert.equal(defaultArrangement(project).fields.includes('key'), false);
  assert.deepEqual(defaultArrangement({ ...project, showsTypes: true }).fields, ['key', 'due', 'people', 'labels', 'progress']);
  assert.deepEqual(toggleField(['due'], 'key'), ['key', 'due']);
});

// UC-WRK-45 check 1, E-21: a desk's own list carries the queue's columns, and the custom fields in
// force are offered as `cf.<key>` columns after the collection's own.
test('a desk collection offers and shows requester, priority and SLA; custom fields follow', () => {
  const desk: ListOffer = {
    isSimple: false, isLevelled: false, offersAmount: false, hasColumns: true,
    carriesDue: true, carriesPeople: true, carriesLabels: true, showsTypes: true, isDesk: true, customKeys: ['impact'],
  };
  assert.deepEqual(offeredFields(desk), ['key', 'type', 'requester', 'priority', 'sla', 'column', 'due', 'people', 'labels', 'cf.impact']);
  assert.deepEqual(defaultArrangement(desk).fields, ['key', 'type', 'requester', 'priority', 'sla', 'people']);
  assert.ok(!offeredFields({ ...desk, isDesk: false }).includes('sla'));
});

// UC-SVC-03 check 12, scene queue: a desk's own list is its queue - the key, type, requester,
// priority, SLA and assignee, grouped by status where a workflow runs.
test('a desk collection under a workflow opens grouped by status; status is offered only under one', () => {
  const desk: ListOffer = {
    isSimple: false, isLevelled: false, offersAmount: false, hasColumns: false,
    carriesDue: true, carriesPeople: true, carriesLabels: true, showsTypes: true, isDesk: true, runsWorkflow: true,
  };
  assert.equal(defaultArrangement(desk).grouping, 'status');
  assert.equal(defaultArrangement(desk).done, 'inline');
  assert.equal(defaultArrangement({ ...desk, runsWorkflow: false }).grouping, 'none');
  assert.ok(offeredGroupings({ ...desk, isDesk: false }).includes('status'));
  assert.ok(!offeredGroupings({ ...desk, runsWorkflow: false }).includes('status'));
});

test('a levelled list offers the sum of each number field and the earliest and latest due of what is below (UC-WRK-49 check 7)', () => {
  const scrum: ListOffer = { ...project, customKeys: ['points', 'note'], rollupKeys: ['points'] };
  const offered = offeredFields(scrum);
  assert.deepEqual(offered.slice(-3), ['sum.points', 'earliest', 'latest'], 'after the fields, the rolled-up columns');
  assert.ok(!offered.includes('sum.note'), 'a field that holds no number is not added up');
  assert.ok(!offeredFields({ ...shopping, rollupKeys: ['points'] }).some((field) => field.startsWith('sum.') || field === 'earliest'), 'a list of one level has nothing below');
  assert.deepEqual(toggleField(['due', 'latest'], 'sum.points'), ['due', 'sum.points', 'latest'], 'the rolled-up columns keep their order too');
});

test('the read asks the rolled-up columns, and grouped by the parent the heads\' sums and dates too, at most four', () => {
  const keys = ['points', 'cost'];
  assert.deepEqual(rollupsAsked(['sum.points', 'latest'], 'none', keys), [
    { function: 'SUM', field: 'custom_fields.points' },
    { function: 'MAX', field: 'due_at' },
  ]);
  assert.deepEqual(rollupsAsked(['due', 'cf.points', 'cf.note'], 'none', keys), [], 'a list\'s own fields ask nothing');
  assert.deepEqual(rollupsAsked(['due', 'cf.points', 'cf.note'], 'parent', keys), [
    { function: 'MIN', field: 'due_at' },
    { function: 'MAX', field: 'due_at' },
    { function: 'SUM', field: 'custom_fields.points' },
  ], 'grouped by the parent, the head sums the number shown and spans the dates (#s6 a)');
  assert.equal(rollupsAsked(['cf.points', 'cf.cost', 'sum.points', 'earliest', 'latest'], 'ancestor.epic', keys).length, 4, 'the server takes four');
});

test('a list groups by goals where Goals is on, and the server makes those groups (UC-WRK-49 check 8)', () => {
  assert.ok(!offeredGroupings(project).includes('goals'));
  assert.deepEqual(offeredGroupings({ ...project, offersGoals: true }).slice(-1), ['goals']);
  assert.equal(isServerGrouping('goals'), true);
  assert.equal(isServerGrouping('parent'), true);
  assert.equal(isServerGrouping('category'), false);
  assert.equal(isParentGrouping('goals'), false, 'a goal heads no group as a parent does');
});
