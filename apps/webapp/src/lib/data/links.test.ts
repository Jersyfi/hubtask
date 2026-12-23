// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// UC-PLN-01 on the client: check 1 (each end names the link from its own side), check 4 (a
// reference out of sight reads as nothing, and the text holds no title), check 5 (an archived type
// draws no new link), check 6 (a dependency points from the entry waited for to the waiting one,
// early when it starts before the other is due) and check 7 (a text's mentions and cards, read
// the way the server keeps them).

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { EntryLink, EntryLinks, LinkType, ReferenceTarget } from '@hubtask/sync-engine';

import {
  dependenciesAmong, drawableTypes, groupLinks, inChunks, inserted, MAX_LABEL_LENGTH, referenceState, referenceText, referencesIn, sideName, targetLabel, unavailableWords,
} from './links.ts';

const t = (code: string) => `<${code}>`;

const shipped = (key: string, position: number, waits: LinkType['waits'] = 'NONE'): LinkType => ({
  key, system: true, name: null, inverse_name: null, direction: 'DIRECTED', cardinality: 'MANY',
  cycles: 'FORBIDDEN', waits, position, archived: false, version: 0,
});

const types: LinkType[] = [
  shipped('blocks', 0, 'TARGET'),
  shipped('depends_on', 1, 'SOURCE'),
  { ...shipped('relates', 7), system: false, name: 'relates to', direction: 'SYMMETRIC', cycles: 'ALLOWED', version: 1 },
  { ...shipped('tests', 6), system: false, name: 'tests', inverse_name: 'is tested by', version: 1 },
  { ...shipped('old', 8), system: false, name: 'old', inverse_name: 'old by', archived: true, version: 2 },
];

const A = '00000000-0000-4000-8000-00000000000a';
const B = '00000000-0000-4000-8000-00000000000b';
const C = '00000000-0000-4000-8000-00000000000c';

test('a shipped link is worded by the catalogue from each end, its own by its names (check 1)', () => {
  assert.equal(sideName(types[0], 'blocks', true, t), '<app.links.out.blocks>');
  assert.equal(sideName(types[0], 'blocks', false, t), '<app.links.in.blocks>');
  assert.equal(sideName(types[3], 'tests', true, t), 'tests');
  assert.equal(sideName(types[3], 'tests', false, t), 'is tested by');
  assert.equal(sideName(types[2], 'relates', false, t), 'relates to', 'a symmetric type reads the same from both ends');
  assert.equal(sideName(undefined, 'implements', false, t), '<app.links.in.implements>', 'a registry not read yet');
});

test('an archived type draws no new link; the rest in the registry order (check 5)', () => {
  assert.deepEqual(drawableTypes(types).map((type) => type.key), ['blocks', 'depends_on', 'tests', 'relates']);
});

test('the links are grouped by what they are called from this entry (check 1)', () => {
  const other = (id: string, available = true): ReferenceTarget => ({ kind: 'ENTRY', id, anchor: null, available });
  const links: EntryLinks['links'] = [
    { id: 'l1', type: 'blocks', source_id: A, target_id: B, created_at: '', outward: true, other: other(B) },
    { id: 'l2', type: 'blocks', source_id: C, target_id: A, created_at: '', outward: false, other: other(C, false) },
    { id: 'l3', type: 'blocks', source_id: A, target_id: C, created_at: '', outward: true, other: other(C) },
  ];
  const groups = groupLinks(links, types, t);
  assert.deepEqual(groups.map((group) => [group.name, group.rows.map((row) => row.id)]), [
    ['<app.links.out.blocks>', ['l1', 'l3']],
    ['<app.links.in.blocks>', ['l2']],
  ]);
});

test('a dependency points from the entry waited for to the waiting one, early when it starts first (check 6)', () => {
  const links: EntryLink[] = [
    // B depends on A: B waits.
    { id: 'd1', type: 'depends_on', source_id: B, target_id: A, created_at: '', waits: 'SOURCE' },
    // A blocks C: C waits.
    { id: 'd2', type: 'blocks', source_id: A, target_id: C, created_at: '', waits: 'TARGET' },
    // Not a dependency.
    { id: 'n1', type: 'relates', source_id: A, target_id: B, created_at: '', waits: 'NONE' },
    // An end not on the timeline.
    { id: 'd3', type: 'blocks', source_id: A, target_id: '00000000-0000-4000-8000-0000000000ff', created_at: '', waits: 'TARGET' },
  ];
  const dated = [
    { id: A, start: '2026-11-01', due: '2026-11-10' },
    { id: B, start: '2026-11-05', due: '2026-11-20' },
    { id: C, start: '2026-11-10', due: '2026-11-12' },
  ];
  assert.deepEqual(dependenciesAmong(links, dated), [
    { id: 'd1', waitedFor: A, waiting: B, isEarly: true },
    { id: 'd2', waitedFor: A, waiting: C, isEarly: false },
  ]);
  assert.equal(dependenciesAmong(links.slice(0, 1), [{ id: A }, { id: B, due: '2026-11-01' }])[0]?.isEarly, false, 'nothing due, nothing early');
});

test('a text names its references once each, a card over a mention, a view embedded (check 7)', () => {
  const text = `See [](hubtask:entry/${A}) and ![](hubtask:entry/${A}), the board ![](hubtask:view/${B}#done), ` +
    `[x](hubtask:spreadsheet/${C}) and bare hubtask:entry/${C}.`;
  assert.deepEqual(referencesIn(text), [
    { reference: { kind: 'ENTRY', id: A }, strength: 'CARD' },
    { reference: { kind: 'VIEW', id: B, anchor: 'done' }, strength: 'EMBED' },
  ]);
  assert.deepEqual(referencesIn('no address here'), []);
});

test('a mention is written as an address with no title, and lands between words (check 4)', () => {
  assert.equal(referenceText(A, 'MENTION'), `[](hubtask:entry/${A})`);
  assert.equal(referenceText(A, 'CARD'), `![](hubtask:entry/${A})`);
  const at = inserted('waits forthe design', 9, 9, '[](x)');
  assert.equal(at.text, 'waits for [](x) the design');
  assert.equal(at.caret, 'waits for [](x) '.length);
  assert.deepEqual(inserted('', 0, 0, '[](x)'), { text: '[](x)', caret: 5 });
});

test('a reference out of sight reads as nothing - never a title (check 4)', () => {
  assert.equal(targetLabel({ kind: 'ENTRY', id: A, anchor: null, available: false, title: 'leaked' }), undefined);
  assert.equal(targetLabel({ kind: 'ENTRY', id: A, anchor: null, available: true, title: 'Approve', key: 'des-4' }), 'des-4 Approve');
  assert.equal(targetLabel(undefined), undefined);
});

test('an escaped bracket neither starts nor ends a reference, as the server reads it (specification.md §2.4)', () => {
  const id = '00000000-0000-0000-0000-0000000000b1';
  const other = '00000000-0000-0000-0000-0000000000b2';
  const found = (text: string) => referencesIn(text).map(({ reference, strength }) => `${reference.kind}/${reference.id}#${reference.anchor ?? ''}/${strength}`);
  assert.deepEqual(found(`[](hubtask:entry/${id})`), [`ENTRY/${id}#/MENTION`]);
  assert.deepEqual(found(`![](hubtask:view/${id})`), [`VIEW/${id}#/EMBED`]);
  assert.deepEqual(found(`[\\](hubtask:entry/${id})`), []);
  assert.deepEqual(found(`\\[](hubtask:entry/${id})`), []);
  assert.deepEqual(found(`\\[\\](hubtask:entry/${id})`), []);
  assert.deepEqual(found(`\\\\[](hubtask:entry/${id})`), [`ENTRY/${id}#/MENTION`]);
  assert.deepEqual(found(`[](hubtask:entry/${id})[](hubtask:view/${other})`), [`ENTRY/${id}#/MENTION`, `VIEW/${other}#/MENTION`]);
  assert.deepEqual(found(`[a\\]b](hubtask:page/${id}#intro)`), [`PAGE/${id}#intro/MENTION`]);
  assert.deepEqual(found(`[x\\](hubtask:entry/${id})`), []);
  for (const end of ['\n', '\r', '\u2028', '\u2029']) assert.deepEqual(found(`[a\\${end}b](hubtask:entry/${id})`), [`ENTRY/${id}#/MENTION`]);
});

test('a label past its bound makes no reference, a shorter one inside it does, as the server reads it', () => {
  const id = '00000000-0000-0000-0000-0000000000b1';
  const address = `](hubtask:entry/${id})`;
  const at = 'a'.repeat(MAX_LABEL_LENGTH);
  const count = (text: string) => referencesIn(text).length;
  assert.equal(count(`[${at}${address}`), 1);
  assert.equal(count(`[${at}b${address}`), 0);
  assert.equal(count(`[${'\\x'.repeat(MAX_LABEL_LENGTH)}${address}`), 1);
  assert.equal(count(`[${'😀'.repeat(MAX_LABEL_LENGTH)}${address}`), 1);
  assert.equal(count(`[${'😀'.repeat(MAX_LABEL_LENGTH + 1)}${address}`), 0);
  assert.equal(count(`[${at}[bbb${address}`), 1);
  assert.equal(count(`[${at}\\[bbb${address}`), 0);
  assert.equal(count(`${'['.repeat(3 * MAX_LABEL_LENGTH)}${address}`), 1);
});

// The unbounded grammar took 1.4 s for 40,000 `[` here, as every bracket read to the text's end,
// so eight times the brackets take sixty-four times as long; bounded, eight times takes about eight.
// The process's own CPU time is measured, not the clock, so that other processes on a loaded machine
// do not count; each size is judged by its best of seven runs, taken in turn, and the bar of
// twenty-four leaves three times the room either way.
test('a text of brackets is read in linear time', () => {
  const took = (brackets: number) => {
    const started = process.cpuUsage().user;
    referencesIn(`${'['.repeat(brackets)}](hubtask:`);
    return (process.cpuUsage().user - started) / 1000;
  };
  let small = Number.POSITIVE_INFINITY;
  let large = Number.POSITIVE_INFINITY;
  for (let run = 0; run < 7; run += 1) {
    small = Math.min(small, took(10_000));
    large = Math.min(large, took(80_000));
  }
  assert.ok(large < 24 * small, `80,000 brackets took ${large} ms of CPU, 10,000 took ${small} ms`);
});

test('a whiteboard drawn in place is a live view, as the server reads it (reference.Kind.Viewable)', () => {
  const id = '00000000-0000-0000-0000-0000000000b1';
  assert.deepEqual(referencesIn(`![](hubtask:whiteboard/${id})`), [{ reference: { kind: 'WHITEBOARD', id }, strength: 'EMBED' }]);
});

test('a linked entry reads its status by its workflow\'s name, else its category, else done or to do (§6.9 links)', () => {
  assert.deepEqual(referenceState({ completed: false, status_name: 'In review', status_category: 'IN_PROGRESS' }, t), { label: 'In review', state: 'progress' });
  assert.deepEqual(referenceState({ completed: false, status_name: null, status_category: 'BACKLOG' }, t), { label: '<workflows.category.backlog>', state: 'todo' });
  assert.deepEqual(referenceState({ completed: true }, t), { label: '<workflows.category.done>', state: 'done' });
  assert.deepEqual(referenceState({ completed: false, status_category: null }, t), { label: '<workflows.category.todo>', state: 'todo' });
});

test('references past what one resolve takes are asked in chunks of a hundred, in their order', () => {
  const refs = Array.from({ length: 212 }, (_, at) => at);
  const chunks = inChunks(refs);
  assert.deepEqual(chunks.map((chunk) => chunk.length), [100, 100, 12]);
  assert.deepEqual(chunks.flat(), refs);
  assert.deepEqual(inChunks([]), []);
});

// A reference the server says is in the trash reads "In the trash" in a chip, the links list
// and a page, with no title; any other refusal reads "not available to you" (UC-PLN-01 check 4).
test('a reference in the trash says so, and only where the server said it', () => {
  const at = (target: Partial<ReferenceTarget>) => ({ kind: 'ENTRY', id: 'x', anchor: null, available: false, ...target }) as ReferenceTarget;
  assert.deepEqual(unavailableWords(at({ unavailable_reason: 'TRASHED' }), 'app.links.unavailable', t), { words: '<app.links.trashed>', trashed: true });
  assert.deepEqual(unavailableWords(at({}), 'app.pages.reference_unavailable', t), { words: '<app.pages.reference_unavailable>', trashed: false });
  assert.deepEqual(unavailableWords(undefined, 'app.links.unavailable', t), { words: '<app.links.unavailable>', trashed: false });
  assert.equal(targetLabel(at({ unavailable_reason: 'TRASHED' })), undefined, 'no title is made up for a trashed target');
});
