// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { ADDABLE_LAYOUTS, collectionViews, freeName, isInBar, viewsOfPlace, hubPlaceOf, hubPlaces, layoutOfView, newViewOf, toolViews, viewOfLayout } from './placeViews.ts';
import { placeMenu } from './placeMenu.ts';
import { HUB_TOOLS } from '../navigation.ts';
import { OPTION_GATES } from '../product/optionGates.ts';

const ALL = ['WORKFLOWS', 'PLANNING', 'KNOWLEDGE', 'POSTS', 'WHITEBOARD', 'SERVICE_DESK', 'ASSETS', 'TIME', 'GOALS', 'AGENTS'];
const OPTIONS = Object.values(OPTION_GATES);
const ids = (views: readonly { id: string }[]) => views.map((view) => view.id);

test('a collection draws one view bar: list, board, timeline, time and its saved views (UC-WRK-36 check 9)', () => {
  const saved = [{ id: 'v1', name: 'My open ones' }];
  assert.deepEqual(ids(collectionViews({ id: 'c', modulesOn: ALL, saved })), ['list', 'board', 'timeline', 'time', 'view:v1']);
  // Its *Timeline* has one address, the plan's schedule where the plan is on and the timeline
  // presentation where it is off - no layout of the collection's screen (§6.3, E-16).
  assert.equal(collectionViews({ id: 'c', modulesOn: ALL }).find((view) => view.id === 'timeline')?.href, '/collections/c/timeline');
  assert.equal(collectionViews({ id: 'c', modulesOn: [] }).find((view) => view.id === 'timeline')?.href, '/collections/c/timeline');
  assert.deepEqual(ids(collectionViews({ id: 'c', modulesOn: [], layouts: ['LIST_COLLAPSED'] })), ['list']);
  assert.equal(collectionViews({ id: 'c', modulesOn: ALL, saved }).at(-1)?.href, '/collections/c?view=v1');
});

test('the ＋ offers every layout in the order scene #s10c draws them, each by its mark (UC-WRK-50 check 2)', () => {
  assert.deepEqual(ADDABLE_LAYOUTS.map((each) => each.layout), ['LIST_COLLAPSED', 'KANBAN', 'TIMELINE', 'CALENDAR', 'LIST_EXPANDED']);
  assert.deepEqual(ADDABLE_LAYOUTS.map((each) => each.icon), ['list', 'columns-3', 'gantt', 'calendar', 'tree']);
});

test('a saved view in the bar carries its layout\'s mark, as the scenes draw them', () => {
  const views = collectionViews({ id: 'c', modulesOn: [], layouts: ['LIST_COLLAPSED'], saved: [{ id: 'b', name: 'Board', layout: 'KANBAN' }, { id: 'o', name: 'Old', layout: 'GALLERY' }] });
  assert.deepEqual(views.map((view) => view.icon), ['list', 'columns-3', 'star']);
});

test('a view added is named by its layout\'s word, numbered where the name is taken', () => {
  const numbered = (n: number) => `Board ${n}`;
  assert.equal(freeName('Board', ['List'], numbered), 'Board');
  assert.equal(freeName('Board', ['List', 'Board'], numbered), 'Board 2');
  assert.equal(freeName('Board', ['Board', 'Board 2'], numbered), 'Board 3');
});

test('a board added to a list without columns is grouped by open and done; with columns by them', () => {
  const plain = newViewOf({ collectionId: 'c', layout: 'KANBAN', name: 'Board', sharing: 'PRIVATE', hasColumns: false });
  assert.deepEqual(plain, {
    scope_type: 'COLLECTION', scope_id: 'c', name: 'Board', layout: 'KANBAN', sharing: 'PRIVATE',
    query: { scope_container_id: 'c', include_descendants: false }, grouping: { field: 'is_completed', limit_per_group: 50 },
  });
  assert.deepEqual(newViewOf({ collectionId: 'c', layout: 'KANBAN', name: 'Board', sharing: 'SCOPE', hasColumns: true }).grouping, { field: 'bucket_id', limit_per_group: 50 });
  assert.deepEqual(newViewOf({ collectionId: 'c', layout: 'CALENDAR', name: 'Calendar', sharing: 'SCOPE', hasColumns: false }).grouping, {});
  assert.equal(newViewOf({ collectionId: 'c', layout: 'CALENDAR', name: 'Calendar', sharing: 'SCOPE', hasColumns: false }).sharing, 'SCOPE');
});

// UC-PLN-02 check 10: what a collection runs decides its views, as it decides the hub plan's Sprints.
test('a collection that runs sprints opens with the board and the sprint; a desk keeps to its lists', () => {
  assert.deepEqual(ids(collectionViews({ id: 'c', modulesOn: ALL, optionsOn: OPTIONS, runsSprints: true })), ['board', 'sprint', 'backlog', 'list', 'timeline', 'time']);
  // The sprint view names the running sprint (the mockup's *Sprint 42*), the backlog a view of its own.
  const named = collectionViews({ id: 'c', modulesOn: ALL, optionsOn: OPTIONS, runsSprints: true, sprintName: 'Sprint 42' });
  assert.equal(named.find((view) => view.id === 'sprint')?.name, 'Sprint 42');
  assert.equal(named.find((view) => view.id === 'sprint')?.code, undefined);
  assert.equal(named.find((view) => view.id === 'backlog')?.href, '/collections/c/backlog');
  assert.equal(collectionViews({ id: 'c', modulesOn: ALL, optionsOn: OPTIONS, runsSprints: true }).find((view) => view.id === 'sprint')?.code, 'app.nav.view_sprint');
  assert.deepEqual(ids(collectionViews({ id: 'c', modulesOn: ALL.filter((each) => each !== 'PLANNING'), runsSprints: true })), ['list', 'board', 'timeline', 'time']);
  assert.deepEqual(ids(collectionViews({ id: 'c', modulesOn: ALL, isDesk: true, saved: [{ id: 'v', name: 'Mine' }] })), ['list', 'board', 'view:v']);
  assert.equal(viewOfLayout('LIST_EXPANDED'), 'list');
  assert.equal(viewOfLayout('KANBAN'), 'board');
  assert.equal(layoutOfView('list', 'LIST_EXPANDED'), 'LIST_EXPANDED');
  assert.equal(layoutOfView('sprint', 'LIST_COLLAPSED'), undefined);
});

test('a hub tool with tabs of its own holds them in one bar; a hub itself has none', () => {
  assert.deepEqual(ids(toolViews('h', 'plan', { optionsOn: OPTIONS })), ['schedule', 'table', 'dependencies', 'releases']);
  assert.deepEqual(ids(toolViews('h', 'plan', { runsSprints: true, optionsOn: OPTIONS })), ['schedule', 'table', 'dependencies', 'releases', 'sprints']);
  assert.deepEqual(ids(toolViews('h', 'time', { optionsOn: OPTIONS })), ['actuals', 'workload']);
  assert.deepEqual(ids(toolViews('h', 'time', { mayCost: true, optionsOn: OPTIONS })), ['actuals', 'workload', 'budget']);
  assert.deepEqual(ids(toolViews('h', 'goals')), ['goals'], 'the dashboards are Insight\'s');
  assert.deepEqual(ids(toolViews('h', 'insight')), []);
  assert.deepEqual(toolViews('h', 'plan', { runsSprints: true, optionsOn: OPTIONS }).map((view) => view.href), ['/hubs/h/plan', '/hubs/h/plan/table', '/hubs/h/plan/dependencies', '/hubs/h/plan/releases', '/hubs/h/plan/sprints']);
  assert.deepEqual(ids(toolViews('h', 'overview')), []);
});

test('the palette reaches a hub\'s tools only where their module is on there, its notes always', () => {
  assert.deepEqual(ids(hubPlaces('h', ALL)), ['plan', 'inventory', 'time', 'goals', 'contents', 'posts']);
  assert.deepEqual(ids(hubPlaces('h', [])), ['contents'], 'notes are the base\'s (UC-DOC-19 check 1)');
  assert.equal(hubPlaceOf('h', 'PLANNING')?.href, '/hubs/h/plan');
  assert.equal(hubPlaceOf('h', 'KNOWLEDGE')?.href, '/hubs/h/contents');
  assert.equal(hubPlaceOf('h', 'POSTS')?.href, '/hubs/h/posts');
  assert.equal(hubPlaceOf('h', 'AGENTS'), undefined, 'agents are the workspace\'s only');
  assert.equal(hubPlaceOf('h', 'INSIGHT')?.href, '/hubs/h/insight', 'Insight adds its row (#s10e)');
});

test('no product appears in the place menu: it holds only verbs on the place', () => {
  const products = new Set(HUB_TOOLS.map((tool) => tool.code));
  const menu = placeMenu({ type: 'HUB', mayShape: true, mayDelete: true, archival: 'active', privacy: 'make_private' }, (code) => code);
  assert.deepEqual(menu.map((item) => item.id), ['settings', 'import', 'position', 'archive', 'privacy', 'trash']);
  assert.ok(menu.every((item) => !products.has(item.label)));
});

test('a saved view that can show no entry of the collection\'s levels is not in its bar', () => {
  const level = (value: string) => ({ field: 'level', op: 'EQ', value });
  const saved = [
    { id: 'phases', name: 'Timeline', layout: 'TIMELINE', query: { filter: level('task') } },
    { id: 'packages', name: 'By phase', layout: 'LIST_COLLAPSED', query: { filter: level('work_package') } },
    { id: 'tree', name: 'Tree', layout: 'LIST_COLLAPSED', query: { filter: { op: 'NOT', nodes: [level('log_entry')] } } },
    { id: 'risks', name: 'Open risks', layout: 'LIST_EXPANDED', query: { filter: { op: 'AND', nodes: [level('log_entry'), { field: 'entry_type', op: 'EQ', value: 'risk' }] } } },
    { id: 'mine', name: 'Mine', layout: 'LIST_EXPANDED', query: { filter: { op: 'NOT', nodes: [{ field: 'assignee_id', op: 'IS_NULL' }] } } },
    { id: 'any', name: 'Either', layout: 'LIST_EXPANDED', query: { filter: { op: 'OR', nodes: [level('task'), level('log_entry')] } } },
    { id: 'all', name: 'All' },
  ];
  // A RAID log whose ladder is its log level alone: the plan's phase views show nothing there.
  assert.deepEqual(ids(collectionViews({ id: 'c', modulesOn: [], layouts: ['LIST_COLLAPSED'], levels: ['log_entry'], saved })), ['list', 'view:risks', 'view:mine', 'view:any', 'view:all']);
  // The plan, whose ladder holds every level, keeps them all.
  assert.deepEqual(ids(collectionViews({ id: 'c', modulesOn: [], layouts: ['LIST_COLLAPSED'], levels: ['task', 'work_package', 'activity', 'log_entry'], saved })).length, 8);
  // Where the levels are not known, nothing is left out.
  assert.equal(ids(collectionViews({ id: 'c', modulesOn: [], layouts: ['LIST_COLLAPSED'], saved })).length, 8);
  // The views menu opens the same views the bar shows: the phases' views stay in Manage alone.
  assert.deepEqual(saved.filter((view) => isInBar(view, [], ['log_entry'])).map((view) => view.id), ['risks', 'mine', 'any', 'all']);
});

test('a collection\'s bar holds the views of the collection, its hub and the workspace, not the reader\'s own views of other places; the reader\'s own view saved here stays', () => {
  const views = [
    { id: 'here', scope_type: 'COLLECTION', scope_id: 'c' },
    { id: 'hub', scope_type: 'HUB', scope_id: 'h' },
    { id: 'workspace', scope_type: 'TENANT', scope_id: null },
    { id: 'other-hub', scope_type: 'HUB', scope_id: 'h2' },
    { id: 'other-list', scope_type: 'COLLECTION', scope_id: 'c2' },
    { id: 'mine', scope_type: 'ACCOUNT', scope_id: 'a', query: { scope_container_id: 'c2' } },
    { id: 'mine-here', scope_type: 'ACCOUNT', scope_id: 'a', query: { scope_container_id: 'c' } },
  ];
  assert.deepEqual(ids(viewsOfPlace(views, 'c', 'h')), ['here', 'hub', 'workspace', 'mine-here']);
  assert.deepEqual(ids(viewsOfPlace(views, 'c', null)), ['here', 'workspace', 'mine-here']);
});
