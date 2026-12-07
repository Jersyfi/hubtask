// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { TEMPLATES } from '@hubtask/whiteboard';

import { SHIPPED_SHOWN, boardDay, shippedOf, shippedShown, startAsked, workspaceIdOf, workspaceStart } from './starts.ts';

test('a workspace template is told apart from the shipped ones and from blank', () => {
  const id = '0193a5b4-0000-7000-8000-000000000001';
  assert.equal(workspaceIdOf(workspaceStart(id)), id);
  assert.equal(shippedOf(workspaceStart(id)), undefined);
  assert.equal(workspaceIdOf('KANBAN'), undefined);
  assert.equal(shippedOf('KANBAN'), 'KANBAN');
  assert.equal(shippedOf('BLANK'), undefined);
});

test('the sheet draws the first shipped cards until all are asked, and keeps the chosen one drawn', () => {
  assert.deepEqual(shippedShown('BLANK', false), TEMPLATES.slice(0, SHIPPED_SHOWN));
  assert.deepEqual(shippedShown('BLANK', true), [...TEMPLATES]);
  const last = TEMPLATES[TEMPLATES.length - 1]!;
  assert.deepEqual(shippedShown(last, false), [...TEMPLATES.slice(0, SHIPPED_SHOWN), last]);
});

test('a start asked by address is kept only where its card exists', () => {
  const id = '0193a5b4-0000-7000-8000-000000000002';
  assert.equal(startAsked('KANBAN', []), 'KANBAN');
  assert.equal(startAsked(`workspace:${id}`, [id]), `workspace:${id}`);
  assert.equal(startAsked(`workspace:${id}`, []), undefined);
  assert.equal(startAsked('NOT_A_TEMPLATE', []), undefined);
  assert.equal(startAsked(undefined, []), undefined);
});

test("an empty board's day is written in the language of its name", () => {
  const day = new Date(2026, 10, 28, 12);
  assert.equal(boardDay(day, 'en'), 'November 28');
  assert.equal(boardDay(day, 'de'), '28. November');
});
