// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { BARS, barKind, barOf, kindCode } from './bars.ts';

const all = () => true;

test('each kind\'s bar is §11.3\'s row, in its order, as far as its commands are built', () => {
  assert.deepEqual(barOf('STICKY', all), ['colour', 'text.size', 'text.bold', 'text.italic', 'text.list', 'text.align', '|', 'comment', 'lock', 'task.make', 'more']);
  assert.deepEqual(barOf('SHAPE', all), ['shape.outline', 'shape.fill', 'line.style', 'text.size', 'text.bold', 'text.italic', 'text.align', '|', 'comment', 'lock', 'task.make', 'more']);
  assert.deepEqual(barOf('TEXT', all), ['text.size', 'text.bold', 'text.italic', 'text.list', 'text.align', 'colour', '|', 'comment', 'lock', 'more']);
  assert.deepEqual(barOf('CONNECTOR', all), ['line.style', 'connector.route', 'connector.head.start', 'connector.head.end', 'connector.label', '|', 'comment', 'lock', 'more']);
  assert.deepEqual(barOf('FRAME', all), ['colour', 'line.style', 'task.make', '|', 'comment', 'lock', 'more']);
  assert.deepEqual(barOf('STROKE', all), ['colour', 'line.style', '|', 'comment', 'lock', 'more']);
  assert.deepEqual(barOf('TABLE', all), ['table.head', 'text.size', 'table.row.add', 'table.col.add', '|', 'comment', 'lock', 'more']);
  assert.deepEqual(barOf('SEVERAL', all), ['several.count', 'colour', 'arrange.align', 'arrange.distribute', 'group', 'task.make', '|', 'comment', 'lock', 'more']);
  assert.deepEqual(barOf('IMAGE', all), ['comment', 'lock', 'more'], 'a seam stands before nothing');
  assert.deepEqual(barOf('LINK', all), ['link.open', 'link.address', '|', 'comment', 'lock', 'more'], '*Open* stands first in a web link\'s bar');
  for (const row of Object.values(BARS)) assert.equal(row.at(-1), 'more', 'a bar does not end with ⋯');
});

test('what does not apply is left out, and seams only stand between items', () => {
  assert.deepEqual(barOf('STICKY', (id) => id !== 'task.make' && id !== 'colour' && !id.startsWith('text.')), ['comment', 'lock', 'more']);
});

test('the locked bar replaces a kind\'s when every chosen object is locked; an unknown kind has lock and ⋯ (W-10, specification-client.md §3.4)', () => {
  assert.equal(barKind([{ kind: 'STICKY', locked: true }, { kind: 'SHAPE', locked: true }]), 'LOCKED');
  assert.equal(barKind([{ kind: 'STICKY', locked: true }, { kind: 'SHAPE' }]), 'SEVERAL');
  assert.deepEqual(barOf('LOCKED', all), ['lock', '|', 'comment', 'more']);
  assert.equal(barKind([{ kind: 'HOLOGRAM' as never }]), 'UNKNOWN');
  assert.deepEqual(barOf('UNKNOWN', all), ['lock', 'more']);
  assert.equal(barKind([]), undefined);
  assert.equal(barKind([{ kind: 'FRAME' }]), 'FRAME');
});

test('while a vote runs one chosen object\'s bar starts with Vote and, where the person voted on it, Take back (§10.2)', () => {
  assert.deepEqual(barOf('STICKY', all, true).slice(0, 4), ['vote.give', 'vote.take', '|', 'colour']);
  assert.deepEqual(barOf('STICKY', (id) => id !== 'vote.take', true).slice(0, 3), ['vote.give', '|', 'colour']);
  assert.deepEqual(barOf('LOCKED', all, true), ['vote.give', 'vote.take', '|', 'lock', '|', 'comment', 'more'], 'a locked note takes votes: a vote changes nothing of it');
  assert.equal(barOf('SEVERAL', all, true)[0], 'several.count', 'several chosen take no vote');
  assert.equal(barOf('STICKY', all)[0], 'colour', 'without a vote no vote act');
});

test('D-29: an object of a kind this version does not know is named as one from a newer Hubtask, never by its raw kind', () => {
  assert.equal(kindCode('STICKY'), 'app.whiteboards.kind_sticky');
  assert.equal(kindCode('HOLOGRAM'), 'app.whiteboards.kind_unknown');
  assert.equal(kindCode('HOLOGRAM', true), 'app.whiteboards.kind_unknown_in_sentence', 'inside a sentence the unknown object is named as a label, with a capital');
  assert.equal(kindCode('STICKY', true), 'app.whiteboards.kind_sticky');
});
