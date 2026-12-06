// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// One picture per mark (design-system.md §4, wave 1): the tick box, the radio, the filter chip, the
// done mark and the swatch, and the controls that draw them, read without a browser. Their sizes,
// hover and focus are measured in the built workbench by apps/webapp/e2e/workbench-marks.test.mjs.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const sourceDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'src');
const source = (name) => fs.readFileSync(path.join(sourceDir, name), 'utf8');
const markupOf = (text) => text.slice(text.lastIndexOf('</script>'), text.indexOf('<style>'));
const styleOf = (text) => text.slice(text.indexOf('<style>')).replace(/\/\*[\s\S]*?\*\//g, '');
const scriptOf = (text) => text.slice(text.indexOf('<script'), text.indexOf('</script>'));

for (const [name, root] of [['CheckMark.svelte', 'check-mark'], ['RadioMark.svelte', 'radio-mark']]) {
  test(`${name}: border-box, md as tall as a switch's track, sm the step under it`, () => {
    const style = styleOf(source(name));
    const base = style.slice(style.indexOf(`.${root} {`), style.indexOf('}', style.indexOf(`.${root} {`)));
    assert.match(base, /box-sizing: border-box;/);
    assert.match(base, /inline-size: var\(--layout-switch-height\);\s*block-size: var\(--layout-switch-height\);/);
    assert.match(style, new RegExp(`\\.${root}\\[data-size='sm'\\] \\{[^}]*inline-size: var\\(--sp-200\\);\\s*block-size: var\\(--sp-200\\);`));
  });

  test(`${name}: a picture, hidden from a reader; the host's hover and focus draw on it`, () => {
    const text = source(name);
    assert.match(markupOf(text), /aria-hidden="true"/);
    assert.doesNotMatch(markupOf(text), /<(input|button)\b/, 'a picture holds no control');
    const style = styleOf(text);
    assert.match(style, new RegExp(`:global\\(\\[data-check-host\\]:hover[^)]*\\)\\)? \\+ \\.${root}`));
    assert.match(style, new RegExp(`:global\\(\\[data-check-host\\]:focus-visible\\) \\.${root} \\{\\s*outline: var\\(--bw-ring\\) solid transparent;\\s*border-color: var\\(--focus-ring\\);`));
  });
}

test('CheckMark: partly is a bar, ticked a tick, busy a spinner - and the tick springs in only on a change', () => {
  const text = source('CheckMark.svelte');
  assert.match(markupOf(text), /\{#if isBusy\}\s*<Spinner size="sm" \/>\s*\{:else if isIndeterminate\}\s*<span class="tick" \{@attach tickIn\}><Icon name="minus"/);
  assert.match(markupOf(text), /data-on=\{checked \|\| isIndeterminate \? '' : undefined\}/);
  assert.match(text, /if \(hasMounted\) node\.dataset\['new'\] = '';/);
});

test('Checkbox, Radio and RadioItem draw the shared picture over a native input that hosts it', () => {
  for (const [name, picture] of [['Checkbox.svelte', 'CheckMark'], ['Radio.svelte', 'RadioMark'], ['RadioItem.svelte', 'RadioMark']]) {
    const markup = markupOf(source(name));
    assert.match(markup, new RegExp(`<${picture}\\b`), `${name} draws no ${picture}`);
    assert.match(markup, /<input[^>]*data-check-host=""/, `${name}'s input does not host its picture`);
    assert.doesNotMatch(source(name), /class="(box|dot)"/, `${name} still paints a box of its own`);
  }
});

test('Checkbox: the box may stand at the end of its row, as a switch\'s does', () => {
  const text = source('Checkbox.svelte');
  assert.match(text, /isControlAtEnd\?: boolean;/);
  assert.match(markupOf(text), /<div class="checkbox" class:at-end=\{isControlAtEnd\}>/);
  assert.match(styleOf(text), /\.at-end \.control \{ order: 1; margin-inline-start: auto; \}/);
});

test('Radio: small, its name hidden or with more beside it, and busy refusing a second choice', () => {
  const text = source('Radio.svelte');
  for (const prop of ['isLabelHidden?: boolean;', 'more?: string;', "density?: 'sm' | 'md';", 'busyLabel?: string;']) assert.ok(text.includes(prop), `Radio lacks ${prop}`);
  assert.match(markupOf(text), /<HelpTip subject=/);
  assert.match(text, /if \(!isBusy \|\| !group\) return;\s*return guard\(/);
  assert.match(markupOf(text), /isBusy=\{isBusy && value === option\.value\}/, 'busy turns in the chosen ring only');
});

test('RadioItem: one radio of a group across rows - the caller\'s name and group, unavailable focusable with its reason', () => {
  const text = source('RadioItem.svelte');
  const markup = markupOf(text);
  assert.match(markup, /type="radio"[\s\S]*\{name\}[\s\S]*bind:group/);
  assert.match(markup, /aria-disabled=\{unavailable \? 'true' : undefined\}/);
  assert.doesNotMatch(markup, /\sdisabled=/);
  assert.match(markup, /<Reason id=\{ownReasonId\}/);
});

test('Menu and its phone sheet: a choice is a menuitemradio or a menuitemcheckbox, checked, its mark at the end', () => {
  const overlay = source('overlay.ts');
  assert.match(overlay, /readonly kind\?: 'radio' \| 'checkbox';/);
  for (const name of ['Menu.svelte', 'Sheet.svelte']) {
    const text = source(name);
    assert.match(text, /role=\{menuItemRole\(item\)\}/);
    assert.match(text, /aria-checked=\{item\.kind \? item\.checked === true : undefined\}/);
    assert.match(text, /\{#if item\.kind === 'checkbox'\}\s*<span class="check" aria-hidden="true"><CheckMark/);
    assert.match(text, /if \(item\.kind === 'checkbox'\) \{\s*onselect\?\.\(item\.id\);\s*return;/, `${name} closes after a checkbox item`);
    assert.match(text, /querySelectorAll<HTMLElement>\(MENU_ROWS\)/, `${name}'s arrows skip a checkable item`);
  }
});

test('MultiSelect: an option of the open list draws the shared box and hosts it', () => {
  const markup = markupOf(source('MultiSelect.svelte'));
  assert.match(markup, /data-check-host=""\s*bind:this=\{rows\[option\.value\]\}\s*>\s*<span class="box"><CheckMark checked=\{isOn\} isUnavailable=\{isStuck\} \/><\/span>/);
});

test('FilterChips: one of them is a radio group, several or acting ones are pressed buttons; a chosen chip carries a tick', () => {
  const text = source('FilterChips.svelte');
  assert.match(scriptOf(text), /const isButtons = \$derived\(isMultiple \|\| isAction\);/);
  assert.match(scriptOf(text), /function onKeydown\(event: KeyboardEvent\) \{\s*if \(isButtons\) return;/);
  const markup = markupOf(text);
  assert.match(markup, /role=\{isButtons \? 'group' : 'radiogroup'\}/);
  assert.match(markup, /role=\{isButtons \? undefined : 'radio'\}/);
  assert.match(markup, /aria-pressed=\{isButtons \? isOn : undefined\}/);
  assert.match(markup, /\{#if isOn\}<span class="tick" aria-hidden="true"><Icon name="check"/);
  assert.match(markup, /\{#if chip\.mark\}<span class="mark" aria-hidden="true">\{chip\.mark\}<\/span>\{\/if\}/);
  const style = styleOf(text);
  assert.match(style, /\.chips\[data-one-line\] \{ flex-wrap: nowrap; overflow-x: auto;/);
  // A mouse without a wheel that scrolls sideways still has the product's thin bar to drag.
  assert.doesNotMatch(style, /\.chips\[data-one-line\] \{[^}]*scrollbar-width: none/, 'the one-line row hides its scrollbar');
  assert.match(style, /min-block-size: var\(--density-control-md-min\);/);
  assert.match(style, /min-block-size: var\(--density-control-sm-min\);/);
  assert.match(style, /\.chip:focus-visible \{[^}]*border-color: var\(--focus-ring\);\s*box-shadow: inset 0 0 0 var\(--bw-hairline\) var\(--focus-ring\);/);
});

test('DoneMark: read, never pressed - round, dashed while it waits, the success status when done', () => {
  const text = source('DoneMark.svelte');
  assert.doesNotMatch(markupOf(text), /<(input|button)\b|tabindex/);
  const style = styleOf(text);
  assert.match(style, /border: var\(--bw-thick\) dashed var\(--border-default\);\s*border-radius: var\(--r-full\);/);
  assert.match(style, /\.done-mark\[data-done\] \{[^}]*background: var\(--status-success-surface\);/);
});

test('Swatch: a native radio under the picture, one ring - the hairline edge in the accent - and none dashed', () => {
  const text = source('Swatch.svelte');
  assert.match(markupOf(text), /<input type="radio" class="native" \{name\} \{value\} aria-label=\{label\} bind:group \/>/);
  const style = styleOf(text);
  assert.match(style, /\.swatch:has\(\.native:checked\) \{ border-style: solid; border-color: var\(--accent-primary\);/);
  assert.match(style, /\.swatch\[data-none\] \{ border: var\(--bw-hairline\) dashed var\(--border-default\);/);
});
