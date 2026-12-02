// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Container, WorkItem } from '@hubtask/sync-engine';

import { MINE_QUERY, ROWS_PER_COLUMN, TODAY_CARDS, TODAY_TILES, arrangeSections, breachedCount, capped, cardsOf, dayRows, hiddenSections, movedSection, timedCount, bandsOf, deskAnswerQuery, greetingOf, isDueByTonight, isListFigure, isProjectFigure, nextStepQuery, nearestFirst, productBandsOf, runningDue, sprintDaysLeft, timeTodayOf, todayRowCountOf, heldActRows } from './today.ts';

const BERLIN = 'Europe/Berlin';
const AUCKLAND = 'Pacific/Auckland';

function item(over: Partial<WorkItem> = {}): WorkItem {
  return { id: 'i-1', title: 'An entry', type: 'TASK', version: 1, collection_id: 'c-1', completion: { is_completed: false }, ...over } as WorkItem;
}

function collection(kind: string | undefined, over: Partial<Container> = {}): Container {
  return { id: 'c-1', type: 'COLLECTION', name: 'A place', version: 1, ...(kind ? { figure: { kind, today: '2026-10-23' } } : {}), ...over } as Container;
}

// 10:00 in Berlin on 23 October 2026 (summer time ends on the 25th).
const NOW = Date.parse('2026-10-23T08:00:00Z');

test('a timed date is due today until the reader\'s next day begins', () => {
  const cases: [string, string, string, boolean][] = [
    ['later this evening in Berlin', '2026-10-23T21:30:00Z', BERLIN, true],
    ['twenty minutes before midnight in Berlin', '2026-10-23T21:40:00Z', BERLIN, true],
    ['midnight in Berlin is tomorrow', '2026-10-23T22:00:00Z', BERLIN, false],
    ['the same instant is already tomorrow in Auckland', '2026-10-23T21:30:00Z', AUCKLAND, false],
  ];
  for (const [name, due, zone, expected] of cases) {
    assert.equal(isDueByTonight(item({ due_at: due }), zone, NOW), expected, name);
  }
});

test('an all-day date is due today on its own day and before it', () => {
  const day = (date: string) => item({ due_at: `${date}T00:00:00Z`, due_date_only: true, due_time_zone: 'UTC' });
  assert.equal(isDueByTonight(day('2026-10-23'), BERLIN, NOW), true, 'today');
  assert.equal(isDueByTonight(day('2026-10-22'), BERLIN, NOW), true, 'yesterday');
  assert.equal(isDueByTonight(day('2026-10-24'), BERLIN, NOW), false, 'tomorrow');
});

test('a finished entry or one without a date is not due', () => {
  assert.equal(isDueByTonight(item({ due_at: '2026-10-23T09:00:00Z', completion: { is_completed: true } } as Partial<WorkItem>), BERLIN, NOW), false);
  assert.equal(isDueByTonight(item(), BERLIN, NOW), false);
});

test('the bands keep the server\'s order and leave out the entries of a list', () => {
  const late = item({ id: 'late', due_at: '2026-10-22T08:00:00Z' });
  const morning = item({ id: 'morning', due_at: '2026-10-23T07:00:00Z' });
  const tonight = item({ id: 'tonight', due_at: '2026-10-23T18:00:00Z' });
  const listed = item({ id: 'listed', collection_id: 'groceries', due_at: '2026-10-23T18:00:00Z' });
  const nextWeek = item({ id: 'next', due_at: '2026-10-30T09:00:00Z' });
  const bands = bandsOf([late, morning, tonight, listed, nextWeek], BERLIN, NOW, (id) => id === 'groceries');
  assert.deepEqual(bands.earlier.map((each) => each.id), ['late', 'morning'], 'what is past is earlier, whenever it was due');
  assert.deepEqual(bands.today.map((each) => each.id), ['tonight']);
  assert.deepEqual(bands.later.map((each) => each.id), ['next']);
});

test('what is on the reader counts every open entry assigned to them, with a date or without', () => {
  const nodes = JSON.stringify(MINE_QUERY.filter);
  assert.ok(nodes.includes('"assignee_id"') && nodes.includes('"is_completed"'), 'mine and open');
  assert.ok(!nodes.includes('due_at'), 'an undated entry is on the reader too ("0 on you", concept §10)');
  const undated = item({ id: 'undated' });
  const bands = bandsOf([item({ id: 'late', due_at: '2026-10-22T08:00:00Z' }), undated], BERLIN, NOW, () => false);
  assert.deepEqual(bands.later.map((each) => each.id), ['undated'], 'an entry without a date waits under upcoming');
  assert.equal(bands.earlier.length + bands.today.length + bands.later.length, 2);
});

test('a list counts what is open, a project its progress, and nothing else is either', () => {
  assert.equal(isListFigure(collection('OPEN')), true);
  assert.equal(isProjectFigure(collection('PROGRESS')), true);
  for (const kind of ['FIELD_SUM', 'DUE', 'RHYTHM', undefined]) {
    assert.equal(isListFigure(collection(kind)), false, `${kind} is a list`);
    assert.equal(isProjectFigure(collection(kind)), false, `${kind} is a project`);
  }
  assert.equal(isListFigure(collection('OPEN', { type: 'HUB' })), false, 'a hub is never a tile');
});

test('a project\'s next step is its soonest open dated entry, at any level', () => {
  const query = nextStepQuery('c-9');
  assert.deepEqual(query.scope, { container_id: 'c-9', include_descendants: true });
  assert.deepEqual(query.sort, [{ field: 'due_at', dir: 'ASC' }]);
  assert.equal(query.page.size, 1);
});

test('the greeting follows the hour where the person is, not where the device is', () => {
  // 2026-10-23 06:30 UTC: 08:30 in Berlin, 19:30 in Auckland.
  const at = Date.UTC(2026, 9, 23, 6, 30);
  assert.equal(greetingOf(BERLIN, at), 'morning');
  assert.equal(greetingOf(AUCKLAND, at), 'evening');
  assert.equal(greetingOf(BERLIN, Date.UTC(2026, 9, 23, 12, 0)), 'day');
  // The edges: five is morning, eleven the day, six in the evening the evening.
  assert.equal(greetingOf('UTC', Date.UTC(2026, 9, 23, 5, 0)), 'morning');
  assert.equal(greetingOf('UTC', Date.UTC(2026, 9, 23, 4, 59)), 'evening');
  assert.equal(greetingOf('UTC', Date.UTC(2026, 9, 23, 11, 0)), 'day');
  assert.equal(greetingOf('UTC', Date.UTC(2026, 9, 23, 18, 0)), 'evening');
});

test('a product band stands only where its module is on, and none before the modules are known', () => {
  assert.deepEqual(productBandsOf(undefined), []);
  assert.deepEqual(productBandsOf([]), []);
  assert.deepEqual(productBandsOf(['GOALS']), []);
  assert.deepEqual(productBandsOf(['TIME']), ['time']);
  assert.deepEqual(productBandsOf(['KNOWLEDGE']), ['reviews']);
  assert.deepEqual(productBandsOf(['PLANNING']), ['sprint']);
  // Approvals are Workflows', with or without the desk, which never stands without Workflows
  // (UC-WRK-50 check 15).
  assert.deepEqual(productBandsOf(['WORKFLOWS']), ['approvals']);
  assert.deepEqual(productBandsOf(['TIME', 'SERVICE_DESK', 'WORKFLOWS', 'PLANNING']), ['desk', 'approvals', 'time', 'sprint']);
  assert.deepEqual(productBandsOf(['AGENTS', 'TIME', 'SERVICE_DESK', 'WORKFLOWS', 'KNOWLEDGE']), ['desk', 'approvals', 'agent_acts', 'reviews', 'time']);
  assert.deepEqual(productBandsOf(['AGENTS']), ['agent_acts']);
});

test('Needs your answer asks a hub for the open entries on the reader or their groups\' queue with an SLA running, the nearest first', () => {
  assert.deepEqual(deskAnswerQuery('h-1', 5), {
    scope: { container_id: 'h-1', include_descendants: true },
    filter: {
      op: 'AND',
      nodes: [
        { op: 'EQ', field: 'is_completed', value: false },
        {
          op: 'OR',
          nodes: [
            { op: 'EQ', field: 'assignee_id', value: '@me' },
            { op: 'AND', nodes: [{ op: 'IS_NULL', field: 'assignee_id' }, { op: 'EQ', field: 'group_queue_of', value: '@me' }] },
          ],
        },
        { op: 'NOT', nodes: [{ op: 'IS_NULL', field: 'sla_due' }] },
      ],
    },
    sort: [{ field: 'sla_due', dir: 'ASC', nulls: 'LAST' }],
    page: { size: 5 },
  });
});

test('a sprint has the days left counted with today, none once its last day is past', () => {
  assert.equal(sprintDaysLeft('2026-11-13', '2026-11-04'), 10);
  assert.equal(sprintDaysLeft('2026-11-04', '2026-11-04'), 1);
  assert.equal(sprintDaysLeft('2026-11-03', '2026-11-04'), 0);
  assert.equal(sprintDaysLeft('2026-11-30', '2026-10-31'), 31);
});

test('time today is the day\'s recorded minutes against the week, with the running timer beside', () => {
  const week = { minutes: 600, days: [{ day: '2026-11-02', minutes: 240, locked: false }, { day: '2026-11-03', minutes: 360, locked: false }] };
  assert.deepEqual(timeTodayOf(week, '2026-11-03', { running: false }), { today: 360, week: 600, running: undefined });
  assert.deepEqual(timeTodayOf(week, '2026-11-04', { running: true, elapsed_minutes: 25, entry_id: 'e1' }), { today: 0, week: 600, running: { minutes: 25, entryId: 'e1' } });
  // The timer's entry by name, where the server answers it (user-experience.md §7.6).
  assert.deepEqual(timeTodayOf(week, '2026-11-04', { running: true, elapsed_minutes: 25, entry_id: 'e1', entry_title: 'Checkout form' })?.running, { minutes: 25, entryId: 'e1', entryTitle: 'Checkout form' });
  assert.equal(timeTodayOf(undefined, '2026-11-04', { running: false }), undefined, 'not drawn before the week is read');
});

// user-experience.md §3.3: the products' bands carry their count on the Today row.
test('the Today row counts the approvals and held acts waiting for the reader\'s yes, and nothing before they are known', () => {
  assert.equal(todayRowCountOf(undefined), undefined, 'not drawn before the approvals are read');
  assert.equal(todayRowCountOf([]), undefined, 'nothing waiting draws no count');
  assert.equal(todayRowCountOf([{ state: 'PENDING' }, { state: 'APPROVED' }, { state: 'PENDING' }]), 2);
  assert.equal(todayRowCountOf([{ state: 'DECLINED' }]), undefined);
  assert.equal(todayRowCountOf(undefined, [{ status: 'PENDING' }]), 1, 'an agent\'s held act waits too');
  assert.equal(todayRowCountOf([{ state: 'PENDING' }], [{ status: 'PENDING' }, { status: 'FAILED' }]), 2);
  assert.equal(todayRowCountOf([], [], false, 1), 1, 'a page waiting for review waits too');
  assert.equal(todayRowCountOf([{ state: 'PENDING' }], undefined, false, 2), 3);
  // The reader's approvals come a page at a time: a first page with more behind it is a floor.
  const page = Array.from({ length: 50 }, () => ({ state: 'PENDING' }));
  assert.equal(todayRowCountOf(page, undefined, true), '50+', 'a first page was counted as all');
  assert.equal(todayRowCountOf([], undefined, true), undefined, 'nothing pending on the first page says nothing');
});

// An irreversible act is approved where its preview is read, never from a row on Today.
test('a held act is approved at Today\'s row only where it can be undone', () => {
  const acts = [
    { id: 'r1', agent_id: 'a1', class: 'REVERSIBLE', status: 'PENDING', created_at: '2026-11-03T08:00:00Z' },
    { id: 'r2', agent_id: 'a2', class: 'IRREVERSIBLE', status: 'PENDING', created_at: '2026-11-03T09:00:00Z' },
    { id: 'r3', agent_id: 'a1', class: 'REVERSIBLE', status: 'APPROVED', created_at: '2026-11-03T10:00:00Z' },
  ];
  const agents = [{ id: 'a1', name: 'Request sorter', owner_id: 'me' }, { id: 'a2', name: 'Duplicate finder', owner_id: 'other' }];
  assert.deepEqual(heldActRows(acts, agents, 'me', true), [
    { id: 'r1', name: 'Request sorter', at: '2026-11-03T08:00:00Z', mayApproveHere: true, path: '/agents?tab=requests&agent=a1' },
    { id: 'r2', name: 'Duplicate finder', at: '2026-11-03T09:00:00Z', mayApproveHere: false, path: '/agents?tab=requests&agent=a2' },
  ]);
  assert.deepEqual(heldActRows(acts, [], 'me', false).map((row) => [row.name, row.path]), [['', undefined], ['', undefined]], 'an agent not read yet has no name and no way there');
  assert.deepEqual(heldActRows(undefined, agents, 'me', true), []);
});

// §3.3: *Needs your answer* across hubs is nearest first - the due moment the server sorts by is the
// earliest of the goals still running, and an entry not read yet keeps its place behind the rest.
test('Needs your answer merges the hubs by the moment each entry is due', () => {
  const goal = (standing: string, due_at: string | null) => ({ standing, due_at }) as never;
  assert.equal(runningDue([goal('RUNNING', '2026-11-05T12:00:00Z'), goal('RUNNING', '2026-11-05T10:00:00Z'), goal('BREACHED', '2026-11-04T10:00:00Z')]), Date.parse('2026-11-05T10:00:00Z'));
  assert.equal(runningDue([goal('PAUSED', '2026-11-05T10:00:00Z'), goal('RUNNING', null)]), undefined);
  const rows = [{ id: 'a1' }, { id: 'a2' }, { id: 'b1' }, { id: 'b2' }];
  assert.deepEqual(nearestFirst(rows, { a1: 30, a2: 40, b1: 10 }).map((row) => row.id), ['b1', 'a1', 'a2', 'b2']);
  assert.deepEqual(nearestFirst(rows, {}).map((row) => row.id), ['a1', 'a2', 'b1', 'b2']);
});

test('a card stands only where the person\'s modules give it; the day\'s two always', () => {
  assert.deepEqual(cardsOf(undefined), ['OVERDUE', 'DUE_TODAY']);
  assert.deepEqual(cardsOf([]), ['OVERDUE', 'DUE_TODAY']);
  assert.deepEqual(cardsOf(['TIME']), ['OVERDUE', 'DUE_TODAY', 'TIME']);
  assert.deepEqual(cardsOf(['SERVICE_DESK', 'WORKFLOWS']), ['OVERDUE', 'DUE_TODAY', 'REPLY', 'APPROVALS']);
  assert.deepEqual(cardsOf(['WORKFLOWS']), ['OVERDUE', 'DUE_TODAY', 'APPROVALS']);
  assert.deepEqual(cardsOf(['KNOWLEDGE']), ['OVERDUE', 'DUE_TODAY', 'APPROVALS']);
  assert.deepEqual(cardsOf(['AGENTS', 'TIME', 'SERVICE_DESK', 'WORKFLOWS']), ['OVERDUE', 'DUE_TODAY', 'REPLY', 'TIME', 'APPROVALS']);
});

test('Abschnitte orders the sections as the person gave them, the rest in the product\'s order after, the hidden left out', () => {
  const cards = ['OVERDUE', 'DUE_TODAY', 'REPLY', 'TIME', 'APPROVALS'] as const;
  assert.deepEqual(arrangeSections(cards, undefined, undefined), { shown: [...cards], hidden: [] });
  assert.deepEqual(arrangeSections(cards, ['TIME', 'OVERDUE'], ['REPLY']), { shown: ['TIME', 'OVERDUE', 'DUE_TODAY', 'APPROVALS'], hidden: ['REPLY'] });
  // A section stored but not given here (its module off) stays absent, hidden or not (P-17).
  assert.deepEqual(arrangeSections(['OVERDUE', 'DUE_TODAY'], ['TIME', 'DUE_TODAY'], ['TIME']), { shown: ['DUE_TODAY', 'OVERDUE'], hidden: [] });
});

test('moving a section writes the whole order, and hiding it the whole hidden list', () => {
  const all = ['OVERDUE', 'DUE_TODAY', 'TIME'] as const;
  assert.deepEqual(movedSection(all, undefined, 'TIME', -1), ['OVERDUE', 'TIME', 'DUE_TODAY']);
  assert.deepEqual(movedSection(all, ['TIME', 'OVERDUE'], 'OVERDUE', -1), ['OVERDUE', 'TIME', 'DUE_TODAY']);
  // At the edge nothing moves.
  assert.deepEqual(movedSection(all, undefined, 'OVERDUE', -1), ['OVERDUE', 'DUE_TODAY', 'TIME']);
  assert.deepEqual(movedSection(all, undefined, 'TIME', 1), ['OVERDUE', 'DUE_TODAY', 'TIME']);
  assert.deepEqual(hiddenSections(['INBOX'], 'RECENT', true), ['INBOX', 'RECENT']);
  assert.deepEqual(hiddenSections(['INBOX', 'RECENT'], 'INBOX', false), ['RECENT']);
});

test('a column draws at most eight rows and says how many it held back', () => {
  const rows = Array.from({ length: 11 }, (_, at) => at);
  assert.deepEqual(capped(rows), { shown: rows.slice(0, 8), rest: 3 });
  assert.deepEqual(capped(rows.slice(0, 5)), { shown: rows.slice(0, 5), rest: 0 });
  assert.equal(ROWS_PER_COLUMN, 8);
});

test('the day\'s rows fill eight across its bands, the soonest first', () => {
  const rows = (prefix: string, n: number) => Array.from({ length: n }, (_, at) => item({ id: `${prefix}${at}` }));
  const out = dayRows({ earlier: rows('e', 3), today: rows('t', 4), later: rows('l', 5) });
  assert.deepEqual([out.earlier.length, out.today.length, out.later.length], [3, 4, 1]);
  assert.equal(out.rest, 4);
});

test('the due-today card counts the timed entries apart, and the reply card the breached', () => {
  assert.equal(timedCount([item({ due_at: '2026-10-23T14:00:00Z' }), item({ due_at: '2026-10-23T00:00:00Z', due_date_only: true }), item()]), 1);
  assert.equal(breachedCount(['a', 'b', 'c'], { a: NOW - 1, b: NOW + 60_000 }, NOW), 1);
});

test('nothing on Today keeps points, streaks or rankings (UC-WRK-29)', () => {
  // The sections are the person's figures of the day, never a score: no key names one.
  for (const key of [...TODAY_CARDS, ...TODAY_TILES]) assert.doesNotMatch(key, /POINT|STREAK|RANK|SCORE|LEADER/u);
});
