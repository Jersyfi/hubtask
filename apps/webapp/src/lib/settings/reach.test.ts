// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The preview save bar (configuration/ui.md A3): before a save it says what the change reaches.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import type { StructurePreview } from '@hubtask/sync-engine';

import { reachOf } from './reach.ts';

const t = (code: string, params?: Record<string, string>) => (params ? `${code}:${params.count}` : code);

const NOTHING = {
  narrows: false,
  levels: [],
  fields: [],
  views: [],
  automation: [],
  keeping: [],
  flatten: { entries: 0 },
} as unknown as StructurePreview;

test('a change that hides nothing says so', () => {
  assert.equal(reachOf(NOTHING, t), 'app.settings.reach_nothing');
});

test('a narrowing change counts the entries, the values and the views it stops showing', () => {
  const preview = {
    ...NOTHING,
    narrows: true,
    levels: [
      { type: 'TASK', entries: 30 },
      { type: 'SUBTASK', entries: 7 },
    ],
    fields: [{ type: 'TASK', capability: 'due', entries: 4 }],
    views: ['KANBAN', 'TIMELINE'],
  } as unknown as StructurePreview;
  assert.equal(reachOf(preview, t), 'app.settings.reach_entries:37 · app.settings.reach_values:4 · app.settings.reach_views:2');
});

test('a level taken out of the ladder counts the entries on it, as the dialog hides them by default', () => {
  const shapeOf = (key: string) => ({ story: 'TASK', sub_task: 'WORK_PACKAGE' })[key];
  // The server keeps an own level's shape offered while another level of it stays: nothing narrows.
  const story = { ...NOTHING, relevel: [{ from: 'story', to: null, entries: 42, children: 12 }] } as unknown as StructurePreview;
  assert.equal(reachOf(story, t, shapeOf), 'app.settings.reach_entries:42');
  // The last level of its shape: the entries are counted once, under the shape the server hides.
  const last = {
    ...NOTHING, narrows: true, levels: [{ type: 'WORK_PACKAGE', entries: 5 }], relevel: [{ from: 'sub_task', to: null, entries: 5, children: 0 }],
  } as unknown as StructurePreview;
  assert.equal(reachOf(last, t, shapeOf), 'app.settings.reach_entries:5');
});
