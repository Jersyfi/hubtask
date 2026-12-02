// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// UC-WRK-49 check 8 at the gallery (scene #s13): a method template's tile reads its ladder and
// views from the shipped file - Scrum's typed Story, scaled agile's Capability that may be skipped,
// the classic project's phases that nest with the log kept beside them.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

import { holdsTemplateLadder, ladderOf, viewsOf, type LadderWords } from './templateLadder.ts';

const shipped = (key: string) => {
  const file = JSON.parse(readFileSync(new URL(`../../../../../core/application/service/config/shipped/${key}.json`, import.meta.url), 'utf8'));
  return { document: file.document, hub_document: file.hub };
};
const words: LadderWords = {
  word: (text) => text, systemName: (shape) => `[${shape}]`, nests: 'nests', skippable: 'may be skipped',
};

test('Scrum shows Epic, a Story offering story and bug, and Sub-task, with its four views', () => {
  const ladder = ladderOf(shipped('scrum_team'), words);
  assert.deepEqual(ladder.map((rung) => rung.name), ['Epic', 'Story', 'Sub-task']);
  assert.deepEqual(ladder[1]?.types, ['Story', 'Bug']);
  assert.equal(ladder[0]?.colorToken, 'violet', 'a level takes its first type’s colour');
  assert.equal(ladder[2]?.shape, 'WORK_PACKAGE');
  assert.deepEqual(viewsOf(shipped('scrum_team'), (text) => text), ['Board by epic', 'Backlog by epic', 'Epics as a roadmap', 'Sprint board']);
});

test('scaled agile says its capability may be skipped', () => {
  const ladder = ladderOf(shipped('scaled_agile'), words);
  assert.deepEqual(ladder.map((rung) => rung.name), ['Epic', 'Capability', 'Feature', 'Story', 'Sub-task']);
  assert.equal(ladder[1]?.note, 'may be skipped');
  assert.equal(ladder.filter((rung) => rung.note).length, 1);
});

test('the classic project’s phases nest, and its log stands apart from the chain', () => {
  const ladder = ladderOf(shipped('classic_project'), words);
  assert.deepEqual(ladder.map((rung) => [rung.name, rung.isApart ?? false]), [
    ['Phase', false], ['Work package', false], ['Activity', false], ['Log entry', true],
  ]);
  assert.equal(ladder[0]?.note, 'nests');
  assert.equal(ladder[0]?.nests, true);
  assert.deepEqual(ladder[3]?.types, ['RAID item', 'Risk', 'Issue', 'Change request']);
});

test('a template without a ladder draws none, and an unnamed system level takes the reader’s word', () => {
  assert.deepEqual(ladderOf(shipped('household'), words), []);
  assert.equal(ladderOf(shipped('bug_tracking'), words)[0]?.name, '[TASK]');
});

// S13 finding 32: a hub's ladder reads *From a template: Scrum team* while it is the ladder Scrum's
// hub part gave it - in the workspace's words or the template's - and the hub's own once changed.
test('a hub holds a template\'s ladder while nothing in it changed since', () => {
  const scrum = shipped('scrum_team');
  const given = (scrum.hub_document.structure.ladder.value as Record<string, unknown>[]).map((rung) => ({ ...rung })) as unknown as { key: string; name?: string | null; plural_name?: string | null; children?: string[]; standalone?: boolean; nests?: number; board?: boolean }[];
  const german: Record<string, string> = { 'Sub-task': 'Teilaufgabe', 'Sub-tasks': 'Teilaufgaben' };
  const word = (text: string) => german[text] ?? text;
  const words = (text: string) => [text, word(text)];
  assert.equal(holdsTemplateLadder(scrum, given, words), true, 'as the template writes it');
  const inGerman = given.map((rung) => ({ ...rung, name: rung.name ? word(rung.name) : rung.name, plural_name: rung.plural_name ? word(rung.plural_name) : rung.plural_name }));
  assert.equal(holdsTemplateLadder(scrum, inGerman, words), true, 'in the words it was taken in');
  assert.equal(holdsTemplateLadder(scrum, given.map((rung, at) => (at === 2 ? { ...rung, name: 'Step' } : rung)), words), false, 'a rung renamed since');
  assert.equal(holdsTemplateLadder(scrum, given.slice(0, 2), words), false, 'a rung taken out');
  assert.equal(holdsTemplateLadder(scrum, given.map((rung, at) => (at === 0 ? { ...rung, standalone: false } : rung)), words), false, 'a switch changed');
  assert.equal(holdsTemplateLadder({ hub_document: null }, given, words), false, 'a template without a ladder');
});
