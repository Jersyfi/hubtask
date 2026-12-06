// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { MAX_TEXT_RUNES, type Element } from '@hubtask/whiteboard';

import { backCode, besideCode, isOwed, offerState, putBackOf, wordsLeft } from './editgone.ts';

const note: Element = { id: 'n1', kind: 'STICKY', x: 10, y: 20, width: 180, height: 150, text: 'Before', color_token: 'green' };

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

test('D-28: Put back adds the object under a fresh id while it is gone; once it is back with the words it left with, it writes the words typed into it, and nothing where it reads them already', () => {
  const offer = { kept: note, text: 'Before and after' };
  assert.deepEqual(putBackOf(offer, undefined, () => 'n2'), { add: { ...note, id: 'n2', text: 'Before and after' } });
  assert.deepEqual(putBackOf(offer, { ...note, text: 'Before' }, () => 'n2'), { write: { id: 'n1', text: 'Before and after', isAfter: false } });
  assert.equal(putBackOf(offer, { ...note, text: 'Before and after' }, () => 'n2'), undefined);
  assert.equal(putBackOf({ kept: note, text: 'a\\*' }, { ...note, text: 'a*' }, () => 'n2'), undefined, 'words read alike are written again');
});

test('D-28: the offer stands while the object is gone or back with other words, and goes once it is back with the words typed', () => {
  const offer = { kept: note, text: 'Before and after' };
  assert.equal(isOwed(offer, undefined), true);
  assert.equal(isOwed(offer, { ...note, text: 'Before' }), true);
  assert.equal(isOwed(offer, { ...note, text: 'Before and after' }), false);
});

test('D-28: back with words someone wrote meanwhile, Add my words never overwrites them: the words typed go after them, said so', () => {
  const offer = { kept: { ...note, text: 'Before and' }, text: 'Before and after' };
  assert.deepEqual(putBackOf(offer, { ...note, text: 'Before and, says Ada,' }, () => 'n2'), { write: { id: 'n1', text: 'Before and, says Ada,\n\nafter', isAfter: true } });
  assert.deepEqual(putBackOf(offer, { ...note, text: 'Before and\\' }, () => 'n2'), { write: { id: 'n1', text: 'Before and\\\n\nafter', isAfter: true } }, 'words that read apart were overwritten');
  assert.deepEqual(putBackOf({ kept: { ...note, text: undefined }, text: 'New' }, { ...note, text: undefined }, () => 'n2'), { write: { id: 'n1', text: 'New', isAfter: false } }, 'a note without words got an empty line before the words typed');
});

test('D-28: Add my words after words written meanwhile adds only what was typed beyond the words the field opened with', () => {
  const kept = { ...note, text: 'Review clashed with release' };
  const ada = { ...note, text: 'Review clashed with release plus owner text' };
  // Typed at the end: the words the field opened with stand in Ada's words already, and only the rest goes after them.
  assert.deepEqual(putBackOf({ kept, text: 'Review clashed with release (mine)' }, ada, () => 'n2'), { write: { id: 'n1', text: 'Review clashed with release plus owner text\n\n(mine)', isAfter: true } }, 'the words the field opened with were written twice');
  assert.deepEqual(putBackOf({ kept, text: 'Review clashed with release\n\nMine below' }, ada, () => 'n2'), { write: { id: 'n1', text: 'Review clashed with release plus owner text\n\nMine below', isAfter: true } });
  // Typed in the middle: no rest to tell apart, so the whole field goes after them, as before.
  assert.deepEqual(putBackOf({ kept, text: 'Review (mine) clashed with release' }, ada, () => 'n2'), { write: { id: 'n1', text: 'Review clashed with release plus owner text\n\nReview (mine) clashed with release', isAfter: true } });
  // Read alike though stored apart, the words the field opened with are still recognised.
  const starred = { ...note, text: 'a* says Ada' };
  assert.deepEqual(putBackOf({ kept: { ...note, text: 'a*' }, text: 'a\\* and more' }, starred, () => 'n2'), { write: { id: 'n1', text: 'a* says Ada\n\nand more', isAfter: true } });
  // Only whitespace typed: nothing to add, the offer closes.
  assert.equal(putBackOf({ kept, text: 'Review clashed with release \n' }, ada, () => 'n2'), undefined);
  // The bound counts what is written: the words the field opened with are not counted twice.
  const long = 'x'.repeat(MAX_TEXT_RUNES - 20);
  assert.deepEqual(putBackOf({ kept: { ...note, text: long }, text: `${long} more` }, { ...note, text: `${long} by Ada` }, () => 'n2'), { write: { id: 'n1', text: `${long} by Ada\n\nmore`, isAfter: true } }, 'words that fit were refused');
});

test('D-28: the warning says the object is gone while it is, says it is back without the words typed once it is, and goes once it reads them', () => {
  const offer = { kept: note, text: 'Before and after' };
  assert.equal(offerState(offer, undefined), 'gone');
  assert.equal(offerState(offer, { ...note, text: 'Before' }), 'back', 'the warning says the note is gone after it came back');
  assert.equal(offerState(offer, { ...note, text: 'Changed' }), 'back');
  assert.equal(offerState(offer, { ...note, text: 'Before and after' }), undefined);
});

test('D-28: the object that is back is named by its kind: a note, a shape, a text, else an object', () => {
  assert.deepEqual(['STICKY', 'SHAPE', 'TEXT', 'FRAME', 'HOLOGRAM'].map(backCode), ['app.whiteboards.editing_back_note', 'app.whiteboards.editing_back_shape', 'app.whiteboards.editing_back_text', 'app.whiteboards.editing_back', 'app.whiteboards.editing_back']);
});

test('D-28: words that stand beside the object are named by its kind as well', () => {
  assert.deepEqual(['STICKY', 'SHAPE', 'TEXT', 'FRAME'].map(besideCode), ['app.whiteboards.editing_beside_note', 'app.whiteboards.editing_beside_shape', 'app.whiteboards.editing_beside_text', 'app.whiteboards.editing_beside']);
});

test('D-28: words that read alike though stored apart are the words the object left with: Add my words writes over them, not after them', () => {
  assert.deepEqual(putBackOf({ kept: { ...note, text: 'a*' }, text: 'Typed' }, { ...note, text: 'a\\*' }, () => 'n2'), { write: { id: 'n1', text: 'Typed', isAfter: false } });
});

test('D-28: what was typed is added only where it starts at a boundary of the words the field opened with, and where those words still stand', () => {
  const kept = { ...note, text: 'Review the plan' };
  const ada = { ...note, text: 'Review the plan, Ada says' };
  // Typed on inside the last word: the rest alone would read as nonsense.
  assert.deepEqual(putBackOf({ kept, text: 'Review the planning doc' }, ada, () => 'n2'), { write: { id: 'n1', text: 'Review the plan, Ada says\n\nReview the planning doc', isAfter: true } }, 'only the rest inside a word was added');
  const three = { ...note, text: 'Meeting at 3' };
  assert.deepEqual(putBackOf({ kept: three, text: 'Meeting at 30' }, { ...note, text: 'Meeting at 3 in room B' }, () => 'n2'), { write: { id: 'n1', text: 'Meeting at 3 in room B\n\nMeeting at 30', isAfter: true } }, 'only a digit was added');
  // The opening words ended with a space: the rest starts at a boundary.
  assert.deepEqual(putBackOf({ kept: { ...note, text: 'Plan: ' }, text: 'Plan: ship' }, { ...note, text: 'Plan: by Ada' }, () => 'n2'), { write: { id: 'n1', text: 'Plan: by Ada\n\nship', isAfter: true } });
  // The other person replaced the opening words: the whole field goes after theirs.
  assert.deepEqual(putBackOf({ kept, text: 'Review the plan today' }, { ...note, text: 'Something else' }, () => 'n2'), { write: { id: 'n1', text: 'Something else\n\nReview the plan today', isAfter: true } }, 'the tail was added though the opening words are gone');
  // The other person emptied it: the field's words alone, without an empty line before them.
  assert.deepEqual(putBackOf({ kept, text: 'Review the plan today' }, { ...note, text: '' }, () => 'n2'), { write: { id: 'n1', text: 'Review the plan today', isAfter: false } }, 'an emptied note got an empty line first');
  // The rest is written as stored: an escaped mark stays escaped, read alike or stored alike.
  assert.deepEqual(putBackOf({ kept: { ...note, text: 'a*' }, text: 'a\\* and 1\\. x' }, { ...note, text: 'a* by Ada' }, () => 'n2'), { write: { id: 'n1', text: 'a* by Ada\n\nand 1\\. x', isAfter: true } }, 'the rest was written in its read form');
  assert.deepEqual(putBackOf({ kept: { ...note, text: 'Plan' }, text: 'Plan and 1\\. x' }, { ...note, text: 'Plan by Ada' }, () => 'n2'), { write: { id: 'n1', text: 'Plan by Ada\n\nand 1\\. x', isAfter: true } }, 'the rest was written in its read form');
});

test('D-28: words that would pass the server\'s bound after the others stand beside the object, in one of their own; words past it alone are too long', () => {
  const long = 'x'.repeat(MAX_TEXT_RUNES - 10);
  // After words written meanwhile: together past the bound, though each fits - her words stand beside them.
  assert.deepEqual(putBackOf({ kept: note, text: long }, { ...note, text: 'y'.repeat(20) }, () => 'n2'), { beside: { of: 'n1', add: { ...note, id: 'n2', text: long } } });
  // Exactly at the bound, the empty line between counted, they still fit.
  assert.deepEqual(putBackOf({ kept: note, text: 'x'.repeat(8) }, { ...note, text: long }, () => 'n2'), { write: { id: 'n1', text: `${long}\n\n${'x'.repeat(8)}`, isAfter: true } }, 'words that fit after the others were put beside');
  assert.deepEqual(putBackOf({ kept: note, text: 'x'.repeat(9) }, { ...note, text: long }, () => 'n2'), { beside: { of: 'n1', add: { ...note, id: 'n2', text: 'x'.repeat(9) } } }, 'one character past the bound was written');
  // The bound is the present words': an object that held more when the field opened changes nothing.
  const heldLong = { ...note, text: 'z'.repeat(MAX_TEXT_RUNES + 100) };
  const shortened = 'z'.repeat(MAX_TEXT_RUNES - 950);
  assert.deepEqual(putBackOf({ kept: heldLong, text: shortened }, { ...note, text: 'y'.repeat(990) }, () => 'n2'), { beside: { of: 'n1', add: { ...heldLong, id: 'n2', text: shortened } } }, 'words past the bound with the present ones were written');
  // Over the words it left with, and under a fresh id: past the bound and longer than the object held.
  const past = 'x'.repeat(MAX_TEXT_RUNES + 1);
  assert.deepEqual(putBackOf({ kept: note, text: past }, { ...note, text: 'Before' }, () => 'n2'), { tooLong: { isAfter: false } });
  assert.deepEqual(putBackOf({ kept: note, text: past }, undefined, () => 'n2'), { tooLong: { isAfter: false } });
  // An object that held more already keeps the rule of every other write: it may stay as long.
  const held = { ...note, text: 'z'.repeat(MAX_TEXT_RUNES + 5) };
  assert.deepEqual(putBackOf({ kept: held, text: past }, held, () => 'n2'), { write: { id: 'n1', text: past, isAfter: false } });
  assert.deepEqual(putBackOf({ kept: held, text: past }, undefined, () => 'n2'), { add: { ...held, id: 'n2', text: past } });
});
