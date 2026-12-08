// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The history of a goal, a dashboard, a sprint, a release, a time record and a post's settings,
// in words (concept §7.3): who, when, the act, each field moved and its values by their names -
// never a code, a key or an identifier.

import { readdirSync, readFileSync } from 'node:fs';
import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { ObjectHistoryStep } from '@hubtask/sync-engine';

import { createMessages } from '../i18n/messages.ts';
import { SOURCE } from '../i18n/source.ts';
import { HISTORY_ACTS, HISTORY_FIELDS, historyPath, historyStep, peopleOf, type HistoryWords } from './objecthistory.ts';

const repository = new URL('../../../../../', import.meta.url);
const german = JSON.parse(readFileSync(new URL('locales/de.json', repository), 'utf8')) as Record<string, string>;

const words = (extra: Partial<HistoryWords> = {}, locale = 'en'): HistoryWords => ({
  messages: createMessages({ locale, catalogues: locale === 'de' ? [german, SOURCE] : [SOURCE] }),
  selfId: 'me',
  personOf: (id) => ({ mara: 'Mara Beispiel' })[id],
  nameOf: () => undefined,
  ...extra,
});

const step = (action: string, changes: ObjectHistoryStep['changes'], actor = 'mara'): ObjectHistoryStep => ({
  id: `s-${action}`, action, actor: { type: 'USER', id: actor }, occurred_at: '2026-11-02T09:30:00Z', changes,
});

test('each history is read from its own operation', () => {
  assert.equal(historyPath('goal', 'g1'), '/goals/g1/history');
  assert.equal(historyPath('dashboard', 'd1'), '/dashboards/d1/history');
  assert.equal(historyPath('sprint', 's1'), '/sprints/s1/history');
  assert.equal(historyPath('release', 'r1'), '/releases/r1/history');
  assert.equal(historyPath('time_record', 't1'), '/time-records/t1/history');
  assert.equal(historyPath('post', 'p1'), '/posts/p1/history');
});

test('a step says who did what, and the reader’s own step says you', () => {
  assert.equal(historyStep(step('sprint.started', []), words()).sentence, 'Mara Beispiel started the sprint');
  assert.equal(historyStep(step('sprint.started', [], 'me'), words()).sentence, 'You started the sprint');
  assert.equal(historyStep(step('sprint.started', [], 'me'), words({}, 'de')).sentence, 'Du hast den Sprint gestartet');
  // A person whose name has not arrived is somebody, never an identifier.
  assert.equal(historyStep(step('goal.created', [], 'ben'), words()).sentence, 'Somebody created the goal');
  const automation = { ...step('release.published', []), actor: { type: 'AUTOMATION' as const, id: null } };
  assert.equal(historyStep(automation, words()).sentence, 'An automation published the release');
});

test('an act this client does not know reads as a change, never as its code', () => {
  const said = historyStep(step('sprint.renamed_somehow', [{ field: 'colour', to: 'red' }]), words());
  assert.equal(said.sentence, 'Mara Beispiel made a change');
  assert.ok(!said.sentence.includes('sprint.'));
});

test('values are named: statuses, states, units, days, time, yes and no', () => {
  const checkIn = historyStep(step('goal.checked_in', [{ field: 'confidence', to: '7' }, { field: 'status', to: 'ON_TRACK' }]), words());
  assert.deepEqual(checkIn.changes, [{ field: 'Confidence', detail: 'set to 7 of 10' }, { field: 'Status', detail: 'set to On track' }]);
  const published = historyStep(step('release.published', [{ field: 'state', from: 'PLANNED', to: 'RELEASED' }]), words());
  assert.deepEqual(published.changes, [{ field: 'State', detail: 'Planned → Released' }]);
  const unit = historyStep(step('sprint.updated', [{ field: 'unit', from: 'POINTS', to: 'HOURS' }]), words({}, 'de'));
  assert.deepEqual(unit.changes, [{ field: 'Zählt', detail: 'Punkte → Stunden' }]);
  const record = historyStep(step('time_record.updated', [
    { field: 'minutes', from: '90', to: '105' }, { field: 'billable', from: 'true', to: 'false' }, { field: 'day', from: '2026-11-02', to: '2026-11-03' },
  ]), words());
  assert.equal(record.changes[0]?.detail, '1:30 → 1:45');
  assert.equal(record.changes[1]?.detail, 'yes → no');
  assert.ok(!record.changes[2]?.detail.includes('2026-11-0'), record.changes[2]?.detail);
});

test('another object is named as the screen knows it, else as out of view, never by its identifier', () => {
  const id = '0192f000-0000-7000-8000-0000000000c1';
  const known = words({ nameOf: (field, value) => (field === 'collection_id' && value === id ? 'Team Backlog' : undefined) });
  assert.deepEqual(historyStep(step('sprint.created', [{ field: 'collection_id', to: id }]), known).changes, [{ field: 'Collection', detail: 'set to Team Backlog' }]);
  const unknown = historyStep(step('time_record.corrected', [{ field: 'corrects', to: id }]), words());
  assert.deepEqual(unknown.changes, [{ field: 'Corrects', detail: 'set to something you cannot see' }]);
});

test('a name or a description says only that it changed', () => {
  const changed = historyStep(step('release.updated', [{ field: 'name', changed: true }, { field: 'description', changed: true }]), words({}, 'de'));
  assert.deepEqual(changed.changes, [{ field: 'Name', detail: 'geändert' }, { field: 'Beschreibung', detail: 'geändert' }]);
});

test('entries moved are counted in the sentence, and a step to the trash and back names no field', () => {
  const added = historyStep(step('sprint.entries_added', [{ field: 'entries', to: '3' }]), words());
  assert.equal(added.sentence, 'Mara Beispiel added 3 entries to the sprint');
  assert.deepEqual(added.changes, []);
  const one = historyStep(step('release.entries_removed', [{ field: 'entries', to: '1' }]), words({}, 'de'));
  assert.equal(one.sentence, 'Mara Beispiel hat 1 Eintrag aus dem Release genommen');
  const trashed = historyStep(step('time_record.deleted', [{ field: 'minutes', from: '90', to: '' }]), words());
  assert.deepEqual(trashed.changes, []);
});

test('a figure a step reports stands alone, and a field without a value is left out', () => {
  const started = historyStep(step('sprint.started', [{ field: 'committed_count', to: '8' }, { field: 'committed_value', to: '21' }]), words());
  assert.deepEqual(started.changes, [{ field: 'Entries planned', detail: '8' }, { field: 'Estimate planned', detail: '21' }]);
  const created = historyStep(step('post.created', [{ field: 'audience', to: 'HUB' }, { field: 'publish_at', to: null }, { field: 'carry_to', to: '00000000-0000-0000-0000-000000000000' }]), words());
  assert.deepEqual(created.changes, [{ field: 'Who sees it', detail: 'set to Everyone who reads the hub' }]);
});

test('the people a page names are asked once each', () => {
  assert.deepEqual(peopleOf([step('goal.created', []), step('goal.updated', []), step('goal.updated', [], 'ben')]), ['mara', 'ben']);
});

// --- Every act and field the server records reaches a reader in words -------------------------

function sources(directory: URL): string {
  return readdirSync(directory).filter((name) => name.endsWith('.go') && !name.endsWith('_test.go'))
    .map((name) => readFileSync(new URL(name, directory), 'utf8')).join('\n');
}

const SERVICES = ['planning', 'goal', 'timekeeping', 'knowledge'].map((name) => sources(new URL(`core/application/service/${name}/`, repository))).join('\n');

/**
 * The acts of these kinds the trail holds that no history shows, each with its reason: reads and a
 * reader's own acts on a post or a dashboard (`PostHistory.go`, `History.go` narrow to the
 * settings), and the velocity read.
 */
const NOT_IN_A_HISTORY = new Set([
  'sprint.read', 'sprint.velocity_read', 'release.read', 'goal.read', 'dashboard.read', 'time_record.read',
  'time_record.exported', 'dashboard.digest_set', 'dashboard.digest_removed', 'post.read', 'post.seen',
  'post.confirmed', 'post.reminded', 'post.followed',
]);

test('every act the server records on these kinds has its sentence in each catalogue', () => {
  const recorded = [...SERVICES.matchAll(/audit\.Action = "((?:sprint|release|goal|dashboard|time_record|post)\.\w+)"/g)].map((m) => m[1] ?? '');
  assert.ok(recorded.includes('sprint.entries_added') && recorded.includes('post.published'), 'the source was read');
  for (const action of recorded) {
    if (NOT_IN_A_HISTORY.has(action)) continue;
    const act = HISTORY_ACTS[action];
    assert.ok(act, `${action} has no sentence`);
    for (const code of [act.sentence, `${act.sentence}_you`]) {
      assert.ok(SOURCE[code] && german[code], `${code} is missing from a catalogue`);
    }
  }
  for (const action of Object.keys(HISTORY_ACTS)) assert.ok(recorded.includes(action), `${action} is recorded nowhere`);
});

test('every field the server records for these kinds has its word in each catalogue', () => {
  const files = [
    'planning/Sprints.go', 'planning/Releases.go', 'goal/Goals.go', 'goal/Copy.go', 'goal/Dashboards.go',
    'timekeeping/Records.go', 'knowledge/Posts.go',
  ].map((path) => readFileSync(new URL(`core/application/service/${path}`, repository), 'utf8')).join('\n');
  // `reminded` belongs to post.reminded, which the post's settings history leaves out.
  const recorded = new Set([...files.matchAll(/\{Field: "(\w+)", Classification: audit\./g)].map((m) => m[1] ?? ''));
  recorded.delete('reminded');
  assert.ok(recorded.has('committed_count') && recorded.has('work_type') && recorded.has('confirm_by'), 'the source was read');
  for (const field of recorded) {
    const shape = HISTORY_FIELDS[field];
    assert.ok(shape, `${field} has no word`);
    assert.ok(SOURCE[shape.word] && german[shape.word], `${shape.word} is missing from a catalogue`);
  }
});
