// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { RetentionPolicy } from '@hubtask/sync-engine';

import { HISTORY_DEFAULT_DAYS, boardLimitsOf, historyDays } from './settings.ts';

const rule = (data_kind: string, retain_days: number, enabled = true, kind = 'TENANT') => ({ scope: { kind, id: null }, data_kind, retain_days, enabled }) as unknown as RetentionPolicy;

test('the history is the workspace\'s rule, else the default', () => {
  assert.deepEqual(historyDays(undefined), { days: HISTORY_DEFAULT_DAYS, isDefault: true });
  assert.deepEqual(historyDays([rule('TRASH', 30)]), { days: HISTORY_DEFAULT_DAYS, isDefault: true });
  assert.deepEqual(historyDays([rule('WHITEBOARD_HISTORY', 30, false)]), { days: HISTORY_DEFAULT_DAYS, isDefault: true }, 'a rule switched off holds nothing');
  assert.deepEqual(historyDays([rule('WHITEBOARD_HISTORY', 30, true, 'HUB')]), { days: HISTORY_DEFAULT_DAYS, isDefault: true }, 'a hub\'s rule is not the workspace\'s');
  assert.deepEqual(historyDays([rule('TRASH', 30), rule('WHITEBOARD_HISTORY', 180)]), { days: 180, isDefault: false });
});

test('a board\'s limits are the manifest\'s; a limit it does not name is not said', () => {
  assert.deepEqual(boardLimitsOf({ max_board_elements: 5000, max_board_scene_bytes: 4194304, max_board_files: 500, max_upload_bytes: 67108864 }), { elements: 5000, sceneBytes: 4194304, files: 500, uploadBytes: 67108864 });
  assert.deepEqual(boardLimitsOf({ max_board_elements: '5000', max_board_files: 0 }), { elements: undefined, sceneBytes: undefined, files: undefined, uploadBytes: undefined });
  assert.deepEqual(boardLimitsOf(undefined), { elements: undefined, sceneBytes: undefined, files: undefined, uploadBytes: undefined });
});
