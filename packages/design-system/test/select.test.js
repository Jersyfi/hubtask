// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Select (design-system.md §4, wave 1), checked without a browser: the arithmetic of the open list
// in select.ts, and the roles the component promises (WAI-ARIA APG select-only combobox), as a
// reading of its source. The keyboard, the dialog and the sheet are walked in
// apps/webapp/e2e/workbench-select.test.mjs.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { FILTER_FROM, createOffered, creatableRowsOf, hasFilter, isChoosable, isRowChoosable, keptOf, moveIn, moveInEditable, opensOn, rowsOf, startOf, startOfTyped, typeAhead } from '../src/select.ts';

const option = (value, extra = {}) => ({ value, label: value[0].toUpperCase() + value.slice(1), ...extra });

test('a filter stands above a list of more than ten', () => {
  assert.equal(FILTER_FROM, 11);
  assert.equal(hasFilter(10), false);
  assert.equal(hasFilter(11), true);
});

test('the rows are the ungrouped options first, then each group, and a filter narrows both', () => {
  const rows = rowsOf([option('apple')], [{ label: 'Fruit', options: [option('banana'), option('cherry')] }, { label: 'Empty', options: [] }]);
  assert.deepEqual(rows.map((row) => [row.option.value, row.group, row.section]), [
    ['apple', undefined, 0],
    ['banana', 'Fruit', 1],
    ['cherry', 'Fruit', 1],
  ]);
  assert.deepEqual(rowsOf([option('apple')], [{ label: 'Fruit', options: [option('banana')] }], 'AN').map((row) => row.option.value), ['banana']);
  assert.deepEqual(rowsOf([option('apple')], [], 'zzz'), []);
});

test('an option with a reason stays in the list and cannot be chosen', () => {
  const [open, held] = rowsOf([option('a'), option('b', { disabledReason: 'Not here.' })], []);
  assert.equal(isChoosable(open), true);
  assert.equal(isChoosable(held), false);
  assert.equal(isChoosable(undefined), false);
});

test('the keyboard starts on the chosen option, or on the first', () => {
  const rows = rowsOf([option('a'), option('b'), option('c')], []);
  assert.equal(startOf(rows, 'b'), 1);
  assert.equal(startOf(rows, ''), 0);
});

test('the arrows stop at the ends; Home, End and the page keys jump', () => {
  assert.equal(moveIn('ArrowDown', 2, 3), 2);
  assert.equal(moveIn('ArrowUp', 0, 3), 0);
  assert.equal(moveIn('ArrowDown', 0, 3), 1);
  assert.equal(moveIn('Home', 2, 3), 0);
  assert.equal(moveIn('End', 0, 3), 2);
  assert.equal(moveIn('PageDown', 0, 30), 10);
  assert.equal(moveIn('PageUp', 5, 30), 0);
  assert.equal(moveIn('x', 0, 3), null);
  assert.equal(moveIn('ArrowDown', 0, 0), null);
});

test('the keys that open the closed field are the APG’s', () => {
  for (const key of ['ArrowDown', 'ArrowUp', 'Enter', ' ', 'Home', 'End']) assert.equal(opensOn(key), true, key);
  assert.equal(opensOn('Tab'), false);
  assert.equal(opensOn('Escape'), false);
});

test('type-ahead: a repeated letter walks the options that share it; a word finds its option', () => {
  const labels = ['Belgium', 'Bulgaria', 'Croatia', 'Cyprus', 'Czechia'];
  assert.equal(typeAhead('c', 0, labels), 2);
  assert.equal(typeAhead('cc', 2, labels), 3, 'the same letter again moves on');
  assert.equal(typeAhead('cz', 2, labels), 4);
  assert.equal(typeAhead('cr', 2, labels), 2, 'a word may stay on the row it is on');
  assert.equal(typeAhead('x', 0, labels), null);
  assert.equal(typeAhead(' ', 0, labels), null);
  assert.equal(typeAhead('İ', 0, ['ırmak', 'iz'], 'tr'), 1, 'folded under the reader’s locale');
});

// --- the component, read ------------------------------------------------------------------------

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const source = fs.readFileSync(path.join(sourceDir, 'Select.svelte'), 'utf8');
const markup = source.slice(source.lastIndexOf('</script>'), source.indexOf('<style>'));

test('the field is a select-only combobox that controls a listbox', () => {
  const field = markup.slice(markup.indexOf('class="trigger"') - 200, markup.indexOf('class="trigger"') + 900);
  assert.match(field, /role="combobox"/);
  assert.match(field, /aria-haspopup="listbox"/);
  assert.match(field, /aria-expanded=\{isOpen\}/);
  assert.match(field, /aria-controls=\{isOpen \? listId : undefined\}/, 'only while the list is drawn: an id nothing holds is a dangling reference');
  assert.match(field, /aria-activedescendant=/);
  assert.match(markup, /role="listbox"[^>]*\n?[^>]*id=\{listId\}|id=\{listId\}/);
  assert.match(markup, /role="option"/);
  assert.match(markup, /aria-selected=\{isChosen\}/);
  assert.match(markup, /role="group" aria-labelledby=/, 'a group is named by its heading');
});

test('a choice is the change event a native select fires, with the value on its target', () => {
  assert.match(markup, /<input type="hidden" \{name\} value=\{value \?\? ''\} bind:this=\{carrier\} \{onchange\} \{oninput\} \/>/);
  assert.match(source, /carrier\.dispatchEvent\(new Event\('change', \{ bubbles: true \}\)\)/);
});

test('Escape belongs to the layer register, so it closes the list before the dialog', () => {
  assert.match(source, /openOverlay\(\{\s*layer: 'popover'/);
  assert.match(markup, /<Sheet[^>]*layer="popover"/);
  assert.doesNotMatch(source, /key === 'Escape'/, 'no Escape of its own');
});

test('a creatable field offers to create what was typed only when no option is named so', () => {
  const options = [option('design'), option('delivery')];
  assert.equal(createOffered('', options), undefined, 'nothing typed, nothing to create');
  assert.equal(createOffered('   ', options), undefined, 'blanks are nothing typed');
  assert.equal(createOffered('DESIGN', options), undefined, 'a case-only match is the existing option');
  assert.equal(createOffered(' design ', options), undefined, 'the typed text is trimmed before it is compared');
  assert.equal(createOffered('des', options), 'des', 'a prefix of an option is a new name');
  assert.equal(createOffered('  Support  ', options), 'Support', 'the new name is the trimmed text');
});

test('the create row stands last, after the matches, and carries the reason it cannot be created', () => {
  const options = [option('design'), option('delivery'), option('support')];
  const rows = creatableRowsOf(options, 'de');
  assert.deepEqual(rows.map((row) => (row.kind === 'create' ? `+${row.text}` : row.option.value)), ['design', 'delivery', '+de']);
  assert.equal(isRowChoosable(rows[0]), true);
  assert.equal(isRowChoosable(rows.at(-1)), true);
  // With no match the create row is the only row, so the keyboard is on it at once and Enter creates.
  assert.deepEqual(creatableRowsOf(options, 'Ops').map((row) => row.kind), ['create']);
  // A case-only match offers the existing option and no create row: no near-duplicates.
  assert.deepEqual(creatableRowsOf(options, 'SUPPORT').map((row) => row.kind), ['option']);
  // The caller's rule refuses the name: the row stays, unavailable, and says why.
  const refused = creatableRowsOf(options, 'x', undefined, (text) => (text.length < 2 ? 'Too short' : undefined));
  assert.equal(refused.at(-1).disabledReason, 'Too short');
  assert.equal(isRowChoosable(refused.at(-1)), false);
  assert.equal(isRowChoosable(undefined), false);
});

test('a name typed and left takes the row the keyboard is on: an option that matches before a new name', () => {
  const options = [{ value: '', label: 'Not now' }, option('design'), option('delivery')];
  assert.deepEqual(keptOf(creatableRowsOf(options, ''), 0, ''), { kind: 'none' }, 'cleared text is the answer "none"');
  assert.deepEqual(keptOf(creatableRowsOf(options, '   '), 0, '   '), { kind: 'none' });
  const partly = creatableRowsOf(options, 'deli');
  assert.equal(keptOf(partly, 0, 'deli').option.value, 'delivery', 'a partly typed name takes the option it heads for');
  assert.deepEqual(keptOf(partly, 1, 'deli'), { kind: 'create', text: 'deli' }, 'the create row, when the keyboard is on it');
  assert.equal(keptOf(partly, 7, 'deli').option.value, 'delivery', 'a row out of reach is the first row');
  assert.deepEqual(keptOf(creatableRowsOf(options, '  Ops '), 0, '  Ops '), { kind: 'create', text: 'Ops' }, 'a new name only when no option matches');
  const refused = keptOf(creatableRowsOf(options, 'x', undefined, () => 'Too short'), 0, 'x');
  assert.equal(refused.disabledReason, 'Too short', 'a refused name is kept with its reason');
  assert.equal(isRowChoosable(refused), false);
});

test('typing puts the keyboard on the option the text names, case folded, else on the first row', () => {
  const options = [option('design system'), option('design')];
  assert.equal(startOfTyped(creatableRowsOf(options, 'DESIGN'), 'DESIGN'), 1);
  assert.equal(startOfTyped(creatableRowsOf(options, 'des'), 'des'), 0);
  assert.equal(startOfTyped(creatableRowsOf(options, 'Ops'), 'Ops'), 0);
});

test('in an editable field Home and End move the caret, not the list', () => {
  assert.equal(moveInEditable('Home', 2, 5), null);
  assert.equal(moveInEditable('End', 2, 5), null);
  assert.equal(moveInEditable('ArrowDown', 2, 5), 3);
  assert.equal(moveInEditable('ArrowUp', 0, 5), 0);
});
