// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { MAX_TEXT_RUNES, type Element } from '@hubtask/whiteboard';

import { backCode, besideCode, changedCode, isOwed, isWordKind, offerState, putBackOf, unkeptCode, wordsLeft } from './editgone.ts';

const note: Element = { id: 'n1', kind: 'STICKY', x: 10, y: 20, width: 180, height: 150, text: 'Before', color_token: 'green' };
const shape: Element = { id: 'h1', kind: 'SHAPE', x: 10, y: 20, width: 120, height: 80, text: 'Before', shape: 'ELLIPSE' };
const text: Element = { id: 't1', kind: 'TEXT', x: 10, y: 20, width: 200, height: 40, text: 'Before' };

test('D-28: an object being written in that is gone offers its words back: the object as it was, with the field\'s words, under a fresh id', () => {
  const offered = wordsLeft({ kept: note, draft: 'Before and after', isThere: false, newId: () => 'n2' });
  assert.deepEqual(offered, { ...note, id: 'n2', text: 'Before and after' });
});

test('D-28: nothing is offered while the object is there, or where the field holds the words it stores', () => {
  assert.equal(wordsLeft({ kept: note, draft: 'Before and after', isThere: true, newId: () => 'n2' }), undefined);
  assert.equal(wordsLeft({ kept: note, draft: 'Before', isThere: false, newId: () => 'n2' }), undefined, 'unchanged words are offered back');
  assert.equal(wordsLeft({ kept: undefined, draft: 'Words', isThere: false, newId: () => 'n2' }), undefined);
});

test('D-28: words that differ only as stored, not as read, are not offered back', () => {
  // `a\*` is stored escaped and reads as `a*`, as the object stores it.
  assert.equal(wordsLeft({ kept: { ...note, text: 'a*' }, draft: 'a\\*', isThere: false, newId: () => 'n2' }), undefined);
});

test('D-28: the offer stands while the object is gone or back without the words typed, and goes once it reads them', () => {
  const offer = { kept: note, text: 'Before and after' };
  assert.equal(isOwed(offer, undefined), true);
  assert.equal(isOwed(offer, { ...note, text: 'Before' }), true);
  assert.equal(isOwed(offer, { ...note, text: 'Before and after' }), false);
});

test('D-28: the warning says the object is gone, back as it left, or back with other words, for a note, a shape and a text alike', () => {
  for (const kept of [note, shape, text]) {
    const offer = { kept, text: 'Before and after' };
    assert.equal(offerState(offer, undefined), 'gone');
    assert.equal(offerState(offer, { ...kept, text: 'Before' }), 'back', `${kept.kind}: back as it left`);
    assert.equal(offerState(offer, { ...kept, text: '' }), 'back', `${kept.kind}: an emptied object is not one with other words`);
    assert.equal(offerState(offer, { ...kept, text: undefined }), 'back');
    assert.equal(offerState(offer, { ...kept, text: ' \n ' }), 'back', `${kept.kind}: whitespace alone was taken for other words`);
    assert.equal(offerState(offer, { ...kept, text: 'Before, says Ada' }), 'changed', `${kept.kind}: words written meanwhile are not seen`);
    assert.equal(offerState(offer, { ...kept, text: 'Before and after' }), undefined);
  }
  // Read alike, though stored apart: the words it left with.
  assert.equal(offerState({ kept: { ...note, text: 'a*' }, text: 'Typed' }, { ...note, text: 'a\\*' }), 'back');
});

test('D-28: Put back adds the object as it was under a fresh id while it is gone', () => {
  for (const kept of [note, shape, text]) {
    assert.deepEqual(putBackOf({ kept, text: 'Before and after' }, undefined, () => 'new'), { add: { ...kept, id: 'new', text: 'Before and after' } });
  }
});

test('D-28: Add my words writes the whole field into an object back as it left or emptied, and nothing where it reads the words already', () => {
  for (const kept of [note, shape, text]) {
    const offer = { kept, text: 'Before and after' };
    assert.deepEqual(putBackOf(offer, { ...kept, text: 'Before' }, () => 'new'), { write: { id: kept.id, text: 'Before and after' } });
    assert.deepEqual(putBackOf(offer, { ...kept, text: '  ' }, () => 'new'), { write: { id: kept.id, text: 'Before and after' } }, 'an emptied object got anything but the field');
    assert.equal(putBackOf(offer, { ...kept, text: 'Before and after' }, () => 'new'), undefined);
  }
  assert.equal(putBackOf({ kept: note, text: 'a\\*' }, { ...note, text: 'a*' }, () => 'new'), undefined, 'words read alike are written again');
});

test('D-28: back with other words, the whole field goes into a new object of the same kind beside it, never into the other\'s words', () => {
  for (const kept of [note, shape, text]) {
    const offer = { kept, text: 'Before and after' };
    assert.deepEqual(putBackOf(offer, { ...kept, text: 'Before, says Ada' }, () => 'new'), { beside: { of: kept.id, add: { ...kept, id: 'new', text: 'Before and after' } } });
  }
  // The reviewer's case: the other's words begin with the words the field opened with.
  const review = { ...note, text: 'Review' };
  assert.deepEqual(putBackOf({ kept: review, text: 'Review the plan' }, { ...note, text: 'Reviewed and done' }, () => 'new'), { beside: { of: 'n1', add: { ...review, id: 'new', text: 'Review the plan' } } }, 'her words were cut into the other\'s');
});

test('D-28: words past the server\'s bound are refused on every path; an object that held more already may stay as long where it comes back as it was', () => {
  const past = 'x'.repeat(MAX_TEXT_RUNES + 1);
  assert.deepEqual(putBackOf({ kept: note, text: past }, undefined, () => 'new'), { tooLong: true });
  assert.deepEqual(putBackOf({ kept: note, text: past }, { ...note, text: 'Before' }, () => 'new'), { tooLong: true });
  assert.deepEqual(putBackOf({ kept: note, text: past }, { ...note, text: 'Ada' }, () => 'new'), { tooLong: true }, 'a new object holds no more than the bound');
  assert.deepEqual(putBackOf({ kept: note, text: 'x'.repeat(MAX_TEXT_RUNES) }, { ...note, text: 'Ada' }, () => 'new'), { beside: { of: 'n1', add: { ...note, id: 'new', text: 'x'.repeat(MAX_TEXT_RUNES) } } }, 'words at the bound were refused');
  const held = { ...note, text: 'z'.repeat(MAX_TEXT_RUNES + 5) };
  assert.deepEqual(putBackOf({ kept: held, text: past }, undefined, () => 'new'), { add: { ...held, id: 'new', text: past } });
  assert.deepEqual(putBackOf({ kept: held, text: past }, held, () => 'new'), { write: { id: 'n1', text: past } });
  assert.deepEqual(putBackOf({ kept: held, text: past }, { ...note, text: 'Ada' }, () => 'new'), { tooLong: true });
  // A new object beside replaces no words, however many the other's holds.
  assert.deepEqual(putBackOf({ kept: note, text: past }, { ...note, text: 'y'.repeat(MAX_TEXT_RUNES + 10) }, () => 'new'), { tooLong: true }, 'the new object was measured against the other\'s words');
  // Written into an object back emptied, the words replace what it holds now, not what it left with.
  assert.deepEqual(putBackOf({ kept: held, text: past }, { ...held, text: '' }, () => 'new'), { tooLong: true }, 'the words were measured against the words it left with');
});

test('D-28: a field\'s words are offered as stored: a line break typed as CRLF is one LF', () => {
  assert.deepEqual(wordsLeft({ kept: note, draft: 'Before\r\nafter', isThere: false, newId: () => 'n2' }), { ...note, id: 'n2', text: 'Before\nafter' });
});

test('D-28: the warning and the act\'s answer name the object by its kind: a note, a shape, a text', () => {
  assert.deepEqual(['STICKY', 'SHAPE', 'TEXT'].map(backCode), ['app.whiteboards.editing_back_note', 'app.whiteboards.editing_back_shape', 'app.whiteboards.editing_back_text']);
  assert.deepEqual(['STICKY', 'SHAPE', 'TEXT'].map(changedCode), ['app.whiteboards.editing_changed_note', 'app.whiteboards.editing_changed_shape', 'app.whiteboards.editing_changed_text']);
  assert.deepEqual(['STICKY', 'SHAPE', 'TEXT'].map(besideCode), ['app.whiteboards.editing_beside_note', 'app.whiteboards.editing_beside_shape', 'app.whiteboards.editing_beside_text']);
});

test('D-28: only a note\'s, a shape\'s and a text\'s words are offered back; a frame\'s name and another kind\'s words are said not kept, by what they are', () => {
  assert.deepEqual(['STICKY', 'SHAPE', 'TEXT', 'FRAME', 'CONNECTOR', 'IMAGE', 'FILE'].map(isWordKind), [true, true, true, false, false, false, false]);
  assert.deepEqual(['FRAME', 'CONNECTOR', 'IMAGE'].map(unkeptCode), ['app.whiteboards.editing_gone_frame', 'app.whiteboards.editing_gone_unkept', 'app.whiteboards.editing_gone_unkept']);
});
