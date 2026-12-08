// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A place's ladder in the Structure panel (UC-WRK-47 checks 5, 6 and 13): what the person changes,
// and what one save sends.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { EffectiveStructure, LadderLevel, Level } from '@hubtask/sync-engine';

import { addRung, belowOf, childrenOf, chooseBoard, ladderOfPreset, moveTargets, nameRung, removeRung, removedLevels, sourceOf, switchRung, withRemoved } from './ladderDraft.ts';
import { changeOf, setValue, startDraft } from './structureDraft.ts';

const level = (key: string, shape: string, extra: Partial<Level> = {}): Level =>
  ({ key, shape, system: false, name: key, plural_name: null, translations: {}, icon: 'tag', children: [], standalone: false, nests: 0, board: false, hub_id: null, archived: false, version: 1, ...extra }) as Level;

const RANK: Level[] = [
  level('epic', 'TASK', { children: ['story'], standalone: true }),
  level('story', 'TASK', { children: ['subtask'], standalone: true, board: true }),
  level('task', 'TASK', { system: true, name: null, standalone: true, children: ['work_package'] }),
  level('subtask', 'WORK_PACKAGE', { nests: 2 }),
];

const LADDER: LadderLevel[] = [
  { key: 'epic', shape: 'TASK', standalone: true, nests: 0, board: false },
  { key: 'story', shape: 'TASK', standalone: true, nests: 0, board: true },
];

test('a level added from the workspace takes its place in the rank order, with the workspace answers', () => {
  const ladder = addRung(LADDER, RANK[3]!, RANK);
  assert.deepEqual(ladder.map((rung) => rung.key), ['epic', 'story', 'subtask']);
  assert.deepEqual(ladder[2], { key: 'subtask', shape: 'WORK_PACKAGE', standalone: false, nests: 2, board: false });
  const above = addRung([LADDER[1]!], RANK[0]!, RANK);
  assert.deepEqual(above.map((rung) => rung.key), ['epic', 'story']);
});

test('a ninth level is not added', () => {
  const eight = Array.from({ length: 8 }, (_, index) => ({ key: `l${index}`, shape: 'TASK', board: index === 0 }) as LadderLevel);
  assert.equal(addRung(eight, RANK[0]!, RANK).length, 8);
});

test('a level taken out leaves the others its key, and the board moves to the first work level left', () => {
  const ladder = removeRung([...LADDER, { key: 'subtask', shape: 'WORK_PACKAGE', children: [] } as LadderLevel].map((rung) => (rung.key === 'story' ? { ...rung, children: ['subtask'] } : rung)), 'story');
  assert.deepEqual(ladder.map((rung) => rung.key), ['epic', 'subtask']);
  assert.equal(ladder[0]?.board, true);
  const kept = removeRung([{ ...LADDER[0]!, children: ['story'] }, LADDER[1]!], 'epic');
  assert.deepEqual(kept, [LADDER[1]]);
});

test('a name for this place is kept, and an empty one gives the level its own back', () => {
  assert.equal(nameRung(LADDER, 'story', 'Task')[1]?.name, 'Task');
  assert.equal(nameRung(LADDER, 'story', '  ')[1]?.name, null);
  const plural = nameRung(nameRung(LADDER, 'story', 'Teilaufgabe'), 'story', ' Teilaufgaben ', 'plural_name')[1];
  assert.deepEqual([plural?.name, plural?.plural_name], ['Teilaufgabe', 'Teilaufgaben'], 'the plural beside the name');
  assert.equal(nameRung(LADDER, 'story', '', 'plural_name')[1]?.plural_name, null);
});

test('the switches and the board level', () => {
  assert.equal(switchRung(LADDER, 'epic', 'standalone', false, RANK)[0]?.standalone, false);
  assert.equal(switchRung(LADDER, 'epic', 'nests', true, RANK)[0]?.nests, 1);
  assert.equal(switchRung([{ key: 'subtask', shape: 'WORK_PACKAGE', nests: 0 }], 'subtask', 'nests', true, RANK)[0]?.nests, 2);
  assert.deepEqual(chooseBoard(LADDER, 'epic').map((rung) => rung.board), [true, false]);
});

test('a preset without a ladder gives the ladder of its system levels, the board on the first work level', () => {
  const ladder = ladderOfPreset({ levels: [{ type: 'TASK', name: 'Item' }, { type: 'ACTIVITY' }] });
  assert.deepEqual(ladder, [
    { key: 'task', shape: 'TASK', name: 'Item', board: true },
    { key: 'activity', shape: 'ACTIVITY', name: null, board: false },
  ]);
  assert.deepEqual(ladderOfPreset({ ladder: LADDER }), LADDER);
});

test('what stands below a rung: its own children here, else the workspace answer among the ladder', () => {
  assert.equal(belowOf(LADDER[0]!, LADDER, RANK), 'story');
  assert.equal(belowOf({ ...LADDER[0]!, children: [] }, LADDER, RANK), undefined);
  assert.equal(belowOf(LADDER[1]!, LADDER, RANK), undefined);
});

test('a value equal to the workspace answer comes from the workspace, any other is decided here', () => {
  assert.equal(sourceOf(LADDER[0]!, 'standalone', LADDER, RANK), 'workspace');
  assert.equal(sourceOf({ ...LADDER[0]!, standalone: false }, 'standalone', LADDER, RANK), 'here');
  assert.equal(sourceOf(LADDER[0]!, 'board', LADDER, RANK), 'workspace');
  assert.equal(sourceOf(LADDER[1]!, 'board', LADDER, RANK), 'workspace');
  assert.equal(sourceOf({ ...LADDER[0]!, children: [] }, 'below', LADDER, RANK), 'here');
});

test('the levels a new ladder leaves out', () => {
  assert.deepEqual(removedLevels(LADDER, [LADDER[0]!]), ['story']);
  assert.deepEqual(removedLevels(LADDER, LADDER), []);
});

const STRUCTURE = {
  preset: null,
  settings: { levels: [{ type: 'TASK' }], fields: { TASK: { capabilities: ['COMPLETION'] } }, ladder: LADDER },
  sources: { levels: 'COLLECTION' },
  locks: {},
} as unknown as EffectiveStructure;

test('a changed ladder is sent instead of the old members, the system levels fields carried in their rung', () => {
  let draft = startDraft(STRUCTURE);
  draft = setValue(draft, 'fields', { TASK: { capabilities: ['COMPLETION', 'DUE_DATE'] } });
  draft = setValue(draft, 'ladder', [...LADDER, { key: 'task', shape: 'TASK' }]);
  const change = changeOf(draft, STRUCTURE, undefined);
  assert.deepEqual(change?.settings, { ladder: [...LADDER, { key: 'task', shape: 'TASK', fields: { capabilities: ['COMPLETION', 'DUE_DATE'] } }] });
});

test('an unchanged ladder is not sent, and a locked one never', () => {
  assert.equal(changeOf(startDraft(STRUCTURE), STRUCTURE, undefined), undefined);
  const locked = { ...STRUCTURE, locks: { levels: { origin: 'WORKSPACE', locked_by: 'x' } } } as unknown as EffectiveStructure;
  assert.equal(changeOf(setValue(startDraft(locked), 'ladder', [LADDER[0]!]), locked, undefined), undefined);
});

test('a removed level offers a move only to a level of its shape the new ladder keeps', () => {
  const before: LadderLevel[] = [...LADDER, { key: 'task', shape: 'TASK' }, { key: 'subtask', shape: 'WORK_PACKAGE' }];
  const after = before.filter((rung) => rung.key !== 'story');
  assert.deepEqual(moveTargets('story', before, after), ['epic', 'task']);
  assert.deepEqual(moveTargets('subtask', before, after.filter((rung) => rung.key !== 'subtask')), []);
});

test('a removed level whose entries hold entries offers a move only to a level that allows those below it', () => {
  const before: LadderLevel[] = [
    { key: 'epic', shape: 'TASK', children: ['story'] }, { key: 'story', shape: 'TASK', children: ['subtask'] },
    { key: 'task', shape: 'TASK', children: ['subtask'] }, { key: 'subtask', shape: 'WORK_PACKAGE', children: [] },
  ];
  const after = removeRung(before, 'story');
  assert.deepEqual(moveTargets('story', before, after, RANK, true), ['task'], 'Epic allows nothing below once Story is out');
  assert.deepEqual(moveTargets('story', before, after, RANK, false), ['epic', 'task'], 'without entries below every level of its shape');
  const fromRank = removeRung([...LADDER, { key: 'subtask', shape: 'WORK_PACKAGE' }], 'story');
  assert.deepEqual(moveTargets('story', [...LADDER, { key: 'subtask', shape: 'WORK_PACKAGE' }], fromRank, RANK, true), [], 'the workspace\'s children where the rung names none');
  assert.deepEqual(childrenOf('story', before, RANK), ['subtask']);
});

test('the change names each removed level, hidden or moved', () => {
  const change = withRemoved({ settings: { ladder: [LADDER[0]!] } }, { story: 'epic', bug: 'HIDE' });
  assert.deepEqual(change.removed_levels, { story: 'epic', bug: 'HIDE' });
  assert.deepEqual(withRemoved({ preset: 'LIST' }, {}), { preset: 'LIST' });
});
