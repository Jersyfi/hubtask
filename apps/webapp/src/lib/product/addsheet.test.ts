// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { ModuleState } from '@hubtask/sync-engine';

import { alsoAdds, isOffered, sheetGroups } from './addsheet.ts';

const state = (module: ModuleState['module'], on: boolean, extra: Partial<ModuleState> = {}): ModuleState => ({ module, on, source: 'WORKSPACE', ...extra });
const WORKSPACE_ON = ['WORKFLOWS', 'PLANNING', 'POSTS', 'WHITEBOARD', 'SERVICE_DESK', 'TIME', 'GOALS'];

test('the sheet offers what the hub does not use and the levels above allow (UC-WRK-50 checks 6 and 9)', () => {
  assert.equal(isOffered(state('POSTS', false), WORKSPACE_ON), true);
  assert.equal(isOffered(state('TIME', true), WORKSPACE_ON), false, 'a product in use is offered');
  assert.equal(isOffered(state('WHITEBOARD', false, { locked_by: 'PLAN' }), WORKSPACE_ON), false, 'a product the plan locks is offered');
  assert.equal(isOffered(state('KNOWLEDGE', false), WORKSPACE_ON), false, 'a product the workspace has off is offered');
  assert.equal(isOffered(state('POSTS', false), undefined), false, 'before the workspace is read, something is offered');
});

test('Most used is the fixed order Posts, Whiteboards, Planning; the rest follow in the catalogue order (UC-WRK-50 check 6)', () => {
  const groups = sheetGroups(['GOALS', 'PLANNING', 'SERVICE_DESK', 'POSTS', 'WORKFLOWS'], () => true);
  assert.deepEqual(groups, { mostUsed: ['POSTS', 'PLANNING'], more: ['WORKFLOWS', 'SERVICE_DESK', 'GOALS'] });
});

test('a search narrows both groups by the name a reader sees', () => {
  const groups = sheetGroups(['POSTS', 'PLANNING', 'SERVICE_DESK'], (module) => module === 'SERVICE_DESK');
  assert.deepEqual(groups, { mostUsed: [], more: ['SERVICE_DESK'] });
});

test('the desk also adds Workflows while the hub does not use it, and nothing once it does (UC-WRK-50 check 6)', () => {
  assert.deepEqual(alsoAdds('SERVICE_DESK', [state('WORKFLOWS', false)]), ['WORKFLOWS']);
  assert.deepEqual(alsoAdds('SERVICE_DESK', [state('WORKFLOWS', true)]), []);
  assert.deepEqual(alsoAdds('POSTS', [state('WORKFLOWS', false)]), [], 'posts need nothing but the base');
});
