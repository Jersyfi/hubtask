// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { TEMPLATES } from '@hubtask/whiteboard';

import { SHIPPED_SHOWN, boardDay, heldChoice, isDayName, shippedOf, shippedShown, startAsked, templateMatches, workspaceIdOf, workspaceStart } from './starts.ts';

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
  // Before the workspace's list is read, its template is kept: the sheet lets go of one that is gone.
  assert.equal(startAsked(`workspace:${id}`, undefined), `workspace:${id}`);
  assert.equal(startAsked('NOT_A_TEMPLATE', undefined), undefined);
  assert.equal(startAsked('NOT_A_TEMPLATE', []), undefined);
  assert.equal(startAsked(undefined, []), undefined);
});

test("an empty board's day is the day in the person's time zone", () => {
  const late = new Date(Date.UTC(2026, 10, 28, 23, 30));
  assert.equal(boardDay(late, 'en', 'Pacific/Auckland'), 'November 29');
  assert.equal(boardDay(late, 'en', 'America/New_York'), 'November 28');
});

test("an empty board's day is written in the language of its name", () => {
  const day = new Date(2026, 10, 28, 12);
  assert.equal(boardDay(day, 'en'), 'November 28');
  assert.equal(boardDay(day, 'de'), '28. November');
});

test('a board keeps the day it was made in its empty name, whenever its sheet is answered', () => {
  const named = (day: string) => `Whiteboard, ${day}`;
  const made = new Date(2026, 10, 28, 23, 59);
  const title = named(boardDay(made, 'en'));
  assert.equal(isDayName(title, made, 'en', named), true);
  assert.equal(isDayName(title, new Date(2026, 10, 29, 0, 1), 'en', named), false, 'the next day is not the day it was made');
  assert.equal(isDayName('Retro', made, 'en', named), false);
});

test('a template is found by its name or its line, case and accents set aside', () => {
  assert.equal(templateMatches('', 'Retro'), true, 'no words find every template');
  assert.equal(templateMatches('retro', 'Sprint-Retro Team Atlas'), true);
  assert.equal(templateMatches('ABLAUF', 'Sprint', 'Unser Ablauf mit Check-in'), true, 'the line is searched too');
  assert.equal(templateMatches('ubung', 'Übung'), true);
  assert.equal(templateMatches('strasse', 'Straßenfest'), true, '"ss" does not find "ß"');
  assert.equal(templateMatches('Straße', 'Strassenfest'), true, '"ß" does not find "ss"');
  assert.equal(templateMatches('kanban', 'Mind map', undefined), false);
});

test('a chosen template no longer offered gives way to the first card, unless a typed search hides it', () => {
  const gone = workspaceStart('0193a5b4-0000-7000-8000-000000000003');
  const kept = workspaceStart('0193a5b4-0000-7000-8000-000000000004');
  assert.equal(heldChoice(gone, [kept, 'KANBAN'], ''), kept, 'a removed template stays the choice');
  assert.equal(heldChoice(gone, ['KANBAN'], '  '), 'KANBAN', 'blanks are no search');
  assert.equal(heldChoice(gone, ['KANBAN'], 'kan'), gone, 'the search\'s hidden choice is given up');
  assert.equal(heldChoice('SWOT', ['KANBAN', 'SWOT'], ''), 'SWOT');
  assert.equal(heldChoice(gone, [], ''), gone, 'nothing offered yet is no choice to give it to');
});
