// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { LadderLevel, Level } from '@hubtask/sync-engine';

import type { EntryType } from '@hubtask/sync-engine';
import { boardColumnsBy, boardReadLevel, childRungsOf, columnsOf, entryMark, partMark, estimateSum, hasLevelAbove, levelColourIn, outlineLevelsOf, groupingLevel, holdsLevel, levelLooks, levelsAbove, namesOnlyLevel, portfolioLevelOf, showChoices, showLine, shownLevel } from './viewshow.ts';

const t = (code: string, params?: Record<string, string>) => `${code}${params ? JSON.stringify(params) : ''}`;
const rung = (key: string, shape: LadderLevel['shape'], extra: Partial<LadderLevel> = {}): LadderLevel => ({ key, shape, ...extra });
const level = (key: string, shape: Level['shape'], extra: Partial<Level> = {}): Level => ({
  key, shape, system: false, name: null, plural_name: null, translations: {}, icon: 'tag',
  children: [], standalone: true, nests: 0, board: false, hub_id: null, archived: false, version: 1, ...extra,
});

// UC-WRK-49 check 1: a view lists one chosen level, or everything as a tree.
test('the line shows the level of its one level piece, and none without one', () => {
  assert.equal(shownLevel('level: story is: open'), 'story');
  assert.equal(shownLevel('is: open -level: epic'), undefined);
  assert.equal(shownLevel('level: epic, story'), undefined);
  assert.equal(shownLevel('is: open'), undefined);
  assert.equal(shownLevel(''), undefined);
  // Two levels typed by hand are neither one level nor the tree.
  assert.equal(holdsLevel('level: epic, story'), true);
  assert.equal(holdsLevel('is: open -level: epic'), false);
});

test('a line names only a level where it holds the one level piece and nothing else', () => {
  assert.equal(namesOnlyLevel('', 'initiatives'), true);
  assert.equal(namesOnlyLevel('level:initiatives', 'initiatives'), true);
  assert.equal(namesOnlyLevel('level:initiatives status:open', 'initiatives'), false);
  assert.equal(namesOnlyLevel('level:epics', 'initiatives'), false);
  assert.equal(namesOnlyLevel('status:open', 'initiatives'), false);
});

test('choosing a level replaces the level piece and keeps the rest; the tree removes it', () => {
  assert.equal(showLine('is: open who: me', 'story'), 'level: story is: open who: me');
  assert.equal(showLine('is: open level: epic who: me', 'story'), 'level: story is: open who: me');
  assert.equal(showLine('level: epic, story is: open', undefined), 'is: open');
  assert.equal(showLine('', 'subtask'), 'level: subtask');
  assert.equal(showLine('level: story', undefined), '');
  // What is still being typed at the end stays where it is.
  assert.equal(showLine('is: open due', 'story'), 'level: story is: open due');
});

test('the choices are the ladder in its order, each by the plural the reader reads', () => {
  const ladder = [rung('epic', 'TASK'), rung('story', 'TASK', { name: 'Story here' }), rung('subtask', 'ACTIVITY'), rung('task', 'TASK')];
  const levels = [
    level('subtask', 'ACTIVITY', { name: 'Sub-task', plural_name: 'Sub-tasks' }),
    level('epic', 'TASK', { name: 'Epic', plural_name: 'Epics', translations: { de: { name: 'Epos', plural_name: 'Epen' } } }),
    level('story', 'TASK', { name: 'Story', plural_name: 'Stories' }),
    level('task', 'TASK', { system: true }),
  ];
  assert.deepEqual(showChoices(ladder, levels, 'de', t), [
    { key: 'epic', label: 'Epen' },
    { key: 'story', label: 'Story here' },
    { key: 'subtask', label: 'Sub-tasks' },
    { key: 'task', label: 'app.view.show_plural{"shape":"TASK"}' },
  ]);
  // A level named without a plural is named by its name; one nobody reads is named by its shape.
  assert.deepEqual(showChoices([rung('chore', 'TASK'), rung('gone', 'ACTIVITY')], [level('chore', 'TASK', { name: 'Chore' })], 'en', t), [
    { key: 'chore', label: 'Chore' },
    { key: 'gone', label: 'app.view.show_plural{"shape":"ACTIVITY"}' },
  ]);
});

// UC-WRK-49 check 2, UC-WRK-47 check 7: grouped by the parent or a level above, named by its level.
test('the levels above the shown one, nearest first, and the level that heads each grouping', () => {
  const ladder = [rung('epic', 'TASK'), rung('story', 'TASK'), rung('sub_task', 'WORK_PACKAGE')];
  assert.deepEqual(levelsAbove(ladder, 'sub_task'), ['story', 'epic']);
  assert.deepEqual(levelsAbove(ladder, 'epic'), [], 'the top level has nothing above it');
  assert.deepEqual(levelsAbove(ladder, undefined), [], 'the tree groups by none of them');
  assert.deepEqual(levelsAbove(ladder, 'gone'), []);
  assert.equal(groupingLevel('parent', ['story', 'epic']), 'story');
  assert.equal(groupingLevel('ancestor.epic', ['story', 'epic']), 'epic');
  assert.equal(groupingLevel('assignee', ['story']), undefined);
});

test('a level is drawn by the place\'s name, its own symbol, or its shape\'s', () => {
  const ladder = [rung('epic', 'TASK', { name: 'Theme' }), rung('story', 'TASK'), rung('sub_task', 'WORK_PACKAGE')];
  const levels = [level('epic', 'TASK', { name: 'Epic', plural_name: 'Epics', icon: 'flag' }), level('story', 'TASK', { name: 'Story', plural_name: 'Stories', icon: 'not-an-icon' })];
  const looks = levelLooks(ladder, levels, 'en', t, (each) => `c-${each.key}`);
  assert.deepEqual(looks.get('epic'), { name: 'Theme', plural: 'Theme', icon: 'flag', colorToken: 'c-epic' }, 'the place names it');
  assert.deepEqual(looks.get('story'), { name: 'Story', plural: 'Stories', icon: 'task', colorToken: 'c-story' });
  assert.equal(looks.get('sub_task')?.name, 'app.item.type_name{"type":"WORK_PACKAGE"}', 'a level not read yet by its shape\'s word');
  assert.equal(looks.get('sub_task')?.icon, 'work-package');
});


// A place that calls a level by the level's own name
// counts it by the level's plural; a place's own name, and a system level's word, stay plural too.
test('a level the place names by its own name is counted by its plural; a system level by its shape\'s', () => {
  const ladder = [rung('features', 'TASK', { name: 'Feature' }), rung('task', 'TASK', { name: 'Story' }), rung('work_package', 'WORK_PACKAGE')];
  const levels = [level('features', 'TASK', { name: 'Feature', plural_name: 'Features' }), level('task', 'TASK', { system: true }), level('work_package', 'WORK_PACKAGE', { system: true })];
  const looks = levelLooks(ladder, levels, 'en', t, (each) => `c-${each.key}`);
  assert.equal(looks.get('features')?.plural, 'Features', 'the level\'s plural, not its name twice');
  assert.equal(looks.get('task')?.plural, 'Story', 'a name of the place\'s own has no other plural');
  assert.equal(looks.get('work_package')?.plural, 'app.view.show_plural{"shape":"WORK_PACKAGE"}', 'a system level by its shape\'s plural');
  assert.deepEqual(showChoices(ladder, levels, 'en', t).map((each) => each.label), ['Features', 'Story', 'app.view.show_plural{"shape":"WORK_PACKAGE"}']);
});

// A place's own name carries its own plural (#s7 *Sub-tasks 2 of 3*), first over
// every other; without one it falls back as before.
test('a rung\'s own plural names the level here before any other', () => {
  const ladder = [rung('task', 'TASK', { name: 'Story', plural_name: 'Stories' }), rung('work_package', 'WORK_PACKAGE', { name: 'Teilaufgabe', plural_name: 'Teilaufgaben' }), rung('features', 'TASK', { name: 'Feature', plural_name: '  ' })];
  const levels = [level('features', 'TASK', { name: 'Feature', plural_name: 'Features' }), level('task', 'TASK', { system: true }), level('work_package', 'WORK_PACKAGE', { system: true })];
  const looks = levelLooks(ladder, levels, 'en', t, (each) => `c-${each.key}`);
  assert.equal(looks.get('task')?.plural, 'Stories');
  assert.equal(looks.get('work_package')?.plural, 'Teilaufgaben');
  assert.equal(looks.get('work_package')?.name, 'Teilaufgabe', 'the name stays singular');
  assert.equal(looks.get('features')?.plural, 'Features', 'a blank plural falls back to the level\'s');
  assert.deepEqual(showChoices(ladder, levels, 'en', t).map((each) => each.label), ['Stories', 'Teilaufgaben', 'Features']);
});

// A row adds what its own level holds on the ladder, not what its shape may.
test('the rungs below a level are its children on the ladder; a level the ladder names no children for keeps the shapes\' answer', () => {
  const ladder = [rung('epics', 'TASK', { children: ['task'] }), rung('task', 'TASK', { name: 'Story', children: ['work_package'] }), rung('work_package', 'WORK_PACKAGE', { children: [] })];
  assert.deepEqual(childRungsOf(ladder, 'epics')?.map((each) => each.key), ['task'], 'an epic holds stories, not sub-tasks');
  assert.deepEqual(childRungsOf(ladder, 'task')?.map((each) => each.key), ['work_package']);
  assert.deepEqual(childRungsOf(ladder, 'work_package'), [], 'the last rung holds nothing');
  assert.equal(childRungsOf([rung('task', 'TASK')], 'task'), undefined, 'a rung without children named');
  assert.equal(childRungsOf(ladder, 'gone'), undefined, 'a level not on the ladder');
  assert.equal(childRungsOf(ladder, undefined), undefined);
});

test('a board of a level other than the board\'s groups by status, or by done without a workflow', () => {
  const ladder = [rung('epic', 'TASK'), rung('story', 'TASK', { board: true }), rung('sub_task', 'WORK_PACKAGE')];
  const always = () => true;
  const never = () => false;
  assert.deepEqual(boardColumnsBy(ladder, 'epic', 'bucket_id', always), { field: 'status', ownsColumns: false });
  assert.deepEqual(boardColumnsBy(ladder, 'sub_task', 'bucket_id', never), { field: 'is_completed', ownsColumns: false });
  assert.deepEqual(boardColumnsBy(ladder, 'epic', 'assignee_id', always), { field: 'assignee_id', ownsColumns: false }, 'a grouping the reader chose stays');
  assert.deepEqual(boardColumnsBy(ladder, 'story', 'bucket_id', always), { field: 'bucket_id', ownsColumns: true }, 'the board\'s level keeps its columns');
  assert.deepEqual(boardColumnsBy(ladder, undefined, 'bucket_id', always), { field: 'bucket_id', ownsColumns: true }, 'everything keeps the columns');
  assert.deepEqual(boardColumnsBy([rung('task', 'TASK')], 'task', 'bucket_id', never), { field: 'bucket_id', ownsColumns: true }, 'a ladder without a board level keeps them');
});

// §3.5a: whether a board of another level groups by status is its own types' question - the
// risks of a log level run a workflow while the phases on the board level stand in columns.
test('a board of another level groups by status where its own types run a workflow', () => {
  const ladder = [rung('task', 'TASK', { board: true, entry_types: ['task', 'deliverable'] }), rung('log_entry', 'TASK', { entry_types: ['raid_item', 'risk'] })];
  const asked: (readonly string[] | undefined)[] = [];
  const risksRun = (types: readonly string[] | undefined) => {
    asked.push(types);
    return types?.includes('risk') ?? false;
  };
  assert.deepEqual(boardColumnsBy(ladder, 'log_entry', 'bucket_id', risksRun), { field: 'status', ownsColumns: false });
  assert.deepEqual(asked, [['raid_item', 'risk']], 'asked for the shown level\'s types');
  assert.deepEqual(boardColumnsBy([rung('task', 'TASK', { board: true }), rung('log_entry', 'TASK')], 'log_entry', 'bucket_id', (types) => types !== undefined), { field: 'is_completed', ownsColumns: false }, 'a level naming no types asks for every one');
});

// #s10c 2: a list's own board, like the one the ＋ adds, groups by open and done.
test('a board of a place without columns groups by done; with columns, a workflow or a chosen grouping it stays', () => {
  assert.equal(columnsOf('bucket_id', 'NONE'), 'is_completed');
  assert.equal(columnsOf('bucket_id', 'COLUMNS'), 'bucket_id');
  assert.equal(columnsOf('bucket_id', 'WORKFLOW'), 'bucket_id');
  assert.equal(columnsOf('bucket_id', undefined), 'bucket_id', 'unknown until the level is read');
  assert.equal(columnsOf('assignee_id', 'NONE'), 'assignee_id');
});

// UC-WRK-48 check 3, #s8: the portfolio's level, whose parts stand in other places.
test('a ladder of one level that tops the rank or names children is #s8\'s level, unless the line names more', () => {
  const ladder = [rung('initiative', 'TASK')];
  const ranked = [level('initiative', 'TASK'), level('epic', 'TASK')];
  assert.equal(portfolioLevelOf(ladder, ranked, ''), 'initiative', 'the top of the rank with levels below');
  assert.equal(portfolioLevelOf(ladder, ranked, 'level: initiative'), 'initiative');
  assert.equal(portfolioLevelOf(ladder, ranked, 'level: initiative is: open'), undefined, 'a line naming more is the query\'s');
  assert.equal(portfolioLevelOf(ladder, [level('epic', 'TASK'), level('initiative', 'TASK')], ''), undefined, 'a level below another, without children');
  assert.equal(portfolioLevelOf(ladder, [level('epic', 'TASK'), level('initiative', 'TASK', { children: ['epic'] })], ''), 'initiative', 'a level with children');
  assert.equal(portfolioLevelOf([rung('task', 'TASK')], [level('task', 'TASK')], ''), undefined, 'a list of tasks alone');
  const own = { system: true, children: ['work_package'] };
  assert.equal(portfolioLevelOf([rung('task', 'TASK', { name: 'Card' })], [level('task', 'TASK', own), level('work_package', 'WORK_PACKAGE', { system: true })], ''), undefined, 'Kanban\'s one rung of cards');
  assert.equal(portfolioLevelOf([...ladder, rung('epic', 'TASK')], ranked, ''), undefined, 'a ladder of two');
});

test('a board that shows no level reads the ladder\'s board level; a list, a chosen level and a ladder of one read as they are', () => {
  const ladder = [{ key: 'epics', board: false }, { key: 'task', board: true }, { key: 'work_package', board: false }] as unknown as LadderLevel[];
  assert.equal(boardReadLevel(ladder, undefined, 'KANBAN'), 'task');
  assert.equal(boardReadLevel(ladder, 'epics', 'KANBAN'), undefined);
  assert.equal(boardReadLevel(ladder, undefined, 'LIST_COLLAPSED'), undefined);
  assert.equal(boardReadLevel(ladder.slice(1, 2), undefined, 'KANBAN'), undefined);
});

// The classic project's log stands beside the plan's outline.
test('the outline numbers the levels from a nesting rung down, never a level beside it', () => {
  const ladder = [
    rung('task', 'TASK', { name: 'Phase', nests: 3, children: ['work_package'] }),
    rung('log_entry', 'TASK', { children: [] }),
    rung('work_package', 'WORK_PACKAGE', { children: ['activity'] }),
    rung('activity', 'ACTIVITY', { children: [] }),
  ];
  assert.deepEqual([...outlineLevelsOf(ladder)].sort(), ['activity', 'task', 'work_package']);
  assert.equal(outlineLevelsOf([rung('task', 'TASK', { children: [] })]).size, 0, 'a ladder that nests nowhere numbers nothing');
});

// A plain list's cards carry no *No parent*, its top level has none above.
test('a level has one above where a rung holds it; a level unknown to the ladder is left to the answer', () => {
  const plain = [rung('task', 'TASK', { children: ['work_package', 'activity'] }), rung('work_package', 'WORK_PACKAGE', { children: ['activity'] }), rung('activity', 'ACTIVITY', { children: [] })];
  assert.equal(hasLevelAbove(plain, 'task'), false, 'the top level of a plain list');
  assert.equal(hasLevelAbove(plain, 'activity'), true);
  assert.equal(hasLevelAbove([rung('task', 'TASK', { nests: 2, children: [] })], 'task'), false, 'a level that only nests in itself is a top level');
  assert.equal(hasLevelAbove([rung('epic', 'TASK', { children: ['phase'] }), rung('phase', 'TASK', { nests: 2, children: [] })], 'phase'), true);
  assert.equal(hasLevelAbove(plain, 'gone'), true);
  assert.equal(hasLevelAbove(plain, undefined), true);
});

// The group head's sum of points (#s6).
test('a group\'s estimates add up in their one unit, and sizes or mixed units add up to nothing', () => {
  const points = (value: number) => ({ estimate: { unit: 'POINTS', value } });
  assert.deepEqual(estimateSum([points(5), points(8), { estimate: null }, {}]), { unit: 'POINTS', value: 13 });
  assert.deepEqual(estimateSum([{ estimate: { unit: 'HOURS', value: 1.5 } }, { estimate: { unit: 'HOURS', value: 2 } }]), { unit: 'HOURS', value: 3.5 });
  assert.equal(estimateSum([{ estimate: { unit: 'SIZE', value: 3 } }]), undefined, 'a size has no sum');
  assert.equal(estimateSum([points(5), { estimate: { unit: 'HOURS', value: 2 } }]), undefined, 'points and hours do not add up');
  assert.equal(estimateSum([{}, { estimate: null }]), undefined, 'nothing estimated');
});

// A level's look and an entry's mark each come from one function, so the list, the board, the
// entry's head and its Details agree, and none wears a colour hashed from a key a type is offered on.
const typeBase = {
  completable: true, workflow: false, record: false, schedulable: true, estimable: false,
  allowed_children: [] as string[], archived: false, version: 1, system: false,
};
const initiativeType: EntryType = { ...typeBase, key: 'initiative', level: 'TASK', name: 'Initiative', icon: 'rocket', color_token: 'violet', position: 0 };
const taskType: EntryType = { ...typeBase, key: 'task', level: 'TASK', system: true, name: null, icon: 'square-check', color_token: 'slate', position: 0, version: 0 };
const PALETTE = ['slate', 'blue', 'teal', 'green', 'lime', 'amber', 'orange', 'red', 'magenta', 'violet'];

test('a level no type stands on wears the colour of the first type its rung offers, never a hashed one', () => {
  const initiatives = level('initiatives', 'TASK', { name: 'Initiative', icon: 'compass' });
  const offered = rung('initiatives', 'TASK', { entry_types: ['initiative'] });
  assert.equal(levelColourIn([initiativeType, taskType], PALETTE)(initiatives, offered), 'violet', 'the portfolio\'s type is offered on the level by the ladder');
  const looks = levelLooks([offered], [initiatives], 'en', t, levelColourIn([initiativeType, taskType], PALETTE));
  assert.deepEqual(looks.get('initiatives'), { name: 'Initiative', plural: 'Initiative', icon: 'compass', colorToken: 'violet' }, 'the level\'s own symbol, drawable');
  const standing = { ...initiativeType, key: 'theme', level_key: 'initiatives', color_token: 'label.teal' };
  assert.equal(levelColourIn([initiativeType, standing], PALETTE)(initiatives, offered), 'teal', 'a type that stands on the level comes first');
});

test('without a rung of its own a level wears what another place\'s ladder offers on it, never a hashed colour', () => {
  const initiatives = level('initiatives', 'TASK', { name: 'Initiative', icon: 'compass' });
  const portfolio = { structure: { settings: { ladder: [rung('initiatives', 'TASK', { entry_types: ['initiative'] })] } } };
  assert.equal(levelColourIn([initiativeType, taskType], PALETTE, [portfolio] as never)(initiatives), 'violet', 'the parent\'s place offers the type on the level');
  assert.equal(levelColourIn([initiativeType, taskType], PALETTE)(initiatives), 'orange', 'with no place read, the key picks the colour');
});

test('an entry\'s mark is its type\'s own where the type has one, else its level\'s, the same for every surface', () => {
  const look = { name: 'Initiative', plural: 'Initiatives', icon: 'compass' as const, colorToken: 'violet' };
  assert.deepEqual(entryMark([initiativeType, taskType], { type: 'TASK', entry_type: 'initiative' }, look), { icon: 'rocket', colorToken: 'violet' });
  assert.deepEqual(entryMark([initiativeType, taskType], { type: 'TASK', entry_type: null }, look), { icon: 'compass', colorToken: 'violet' }, 'the level\'s own type marks nothing');
  assert.deepEqual(entryMark([{ ...initiativeType, color_token: 'label.amber' }], { type: 'TASK', entry_type: 'initiative' }, look), { icon: 'rocket', colorToken: 'amber' });
  assert.equal(entryMark([initiativeType], { type: 'TASK', entry_type: 'initiative' }, undefined), undefined, 'a place without levels draws none');
});

test('a timeline part whose level has no look at hand still wears its own type\'s tile', () => {
  const look = { name: 'Initiative', plural: 'Initiatives', icon: 'compass' as const, colorToken: 'violet' };
  assert.deepEqual(partMark([initiativeType], { type: 'TASK', entry_type: 'initiative' }, undefined), { icon: 'rocket', colorToken: 'violet' });
  assert.equal(partMark([initiativeType], { type: 'TASK', entry_type: null }, undefined), undefined, 'a part of the level\'s own type with no look draws none');
  assert.deepEqual(partMark([initiativeType], { type: 'TASK', entry_type: null }, look), { icon: 'compass', colorToken: 'violet' });
});
