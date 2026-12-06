// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The change records the replica holds for levels, entries and settings, as contract §16 writes
// them. The types are the subject: `pnpm typecheck` refuses a record these shapes do not admit.
// The assertions only read back the members a client draws from - nothing reads these records at
// run time yet, so a type change breaks the typecheck here, not a run. The replica's mapping of a
// level record, which will, comes with the levels' screens (the levels specification's clients.md §5).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { LevelRecord, SettingRecord, WorkItemRecord } from '../src/index.ts';

test('a level record carries its rank key in place of the rank', () => {
  const levels: LevelRecord[] = [
    {
      key: 'story', system: false, shape: 'TASK', name: 'Story', plural_name: 'Stories', translations: {},
      icon: 'bookmark', children: ['subtask'], standalone: true, nests: 0, board: true, hub_id: null,
      archived: false, version: 1, rank_key: 'b',
    },
    {
      key: 'epic', system: false, shape: 'TASK', name: 'Epic', plural_name: 'Epics', translations: {},
      icon: 'zap', children: ['story'], standalone: true, nests: 0, board: false, hub_id: null,
      archived: false, version: 1, rank_key: 'a',
    },
  ];
  const ordered = [...levels].sort((a, b) => (a.rank_key < b.rank_key ? -1 : 1)).map((level) => level.key);
  assert.deepEqual(ordered, ['epic', 'story']);
});

test('an entry record names a readable parent by id and an unreadable one as not available', () => {
  const readable: Pick<WorkItemRecord, 'id' | 'level' | 'part_of_id'> = { id: 'e-1', level: 'story', part_of_id: 'p-1' };
  const unreadable: Pick<WorkItemRecord, 'id' | 'part_of'> = { id: 'e-2', part_of: { available: false } };
  assert.equal(readable.part_of_id, 'p-1');
  assert.equal(unreadable.part_of?.available, false);
  assert.equal('id' in (unreadable.part_of ?? {}), false);
});

test('a setting record carries each module with its options and the collection it is filed under', () => {
  const record: SettingRecord = {
    hub_id: 'h-1',
    collection_id: 'c-1',
    modules: [{ module: 'KNOWLEDGE', on: true, options: [{ option: 'drafts', on: true }, { option: 'verification', on: false }] }],
  };
  assert.deepEqual(record.modules[0]?.options.map((option) => option.option), ['drafts', 'verification']);
  assert.equal(record.collection_id, 'c-1');
});
