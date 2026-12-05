// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: the design system's CreatableSelect (design-system.md §4, wave 1), walked in
// the built workbench. It holds the editable combobox's keyboard (WAI-ARIA APG, list
// autocomplete): typing narrows the list with focus kept in the field, the create row stands last
// and only for a name no option has, case folded; Enter with no match creates and marks the name
// new, Enter in the open list never submits the form, Escape closes the list and then puts back
// what the field held, and the caller's rule for a name stands under the field.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { serve } from './serve.mjs';

const WORKBENCH = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'packages', 'design-system', 'dist', 'workbench');
const STORY = 'wave-1-forms-creatable-select';

const activeText = (field) =>
  field.evaluate((node) => {
    const id = node.getAttribute('aria-activedescendant');
    return id ? document.getElementById(id)?.textContent?.trim() : undefined;
  });

test('CreatableSelect chooses, or names a new option, by keyboard, in chromium', { timeout: 2 * 60_000 }, async () => {
  assert.ok(existsSync(join(WORKBENCH, 'index.html')), 'no built workbench: run `make workbench-build` first');
  const server = await serve(WORKBENCH);
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
    await page.goto(`${server.origin}/?story=${STORY}--resting`);
    const field = page.locator('.host').getByRole('combobox', { name: 'Group' });
    const chosen = page.locator('.host [data-chosen]');
    await field.waitFor();
    assert.equal(await field.inputValue(), 'Design');

    // Typing narrows the list; the matches come first and the keyboard is on the first of them.
    await field.fill('');
    await field.pressSequentially('de');
    const list = page.getByRole('listbox', { name: 'Group' });
    await list.waitFor();
    assert.deepEqual(await list.getByRole('option').allInnerTexts(), ['Design', 'Delivery', 'Support desk', 'Create “de”']);
    assert.equal(await activeText(field), 'Design', 'with matches, Enter would not create');
    assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('role')), 'combobox', 'focus stays in the field');

    // A case-only match is the existing option, with no create row.
    await field.fill('SUPPORT DESK');
    assert.deepEqual(await list.getByRole('option').allInnerTexts(), ['Support desk']);

    // No match: the create row is the only one, and Enter makes the name new.
    await field.fill('Operations');
    assert.deepEqual(await list.getByRole('option').allInnerTexts(), ['Create “Operations”']);
    assert.equal(await activeText(field), 'Create “Operations”');
    await page.keyboard.press('Enter');
    await list.waitFor({ state: 'detached' });
    assert.equal(await chosen.innerText(), 'new: Operations');
    assert.equal(await field.inputValue(), 'Operations');
    assert.equal(await page.locator('.host').getByText('New', { exact: true }).isVisible(), true, 'the new name is not marked New');

    // Escape closes the list first, then puts back what the field held.
    await field.fill('Desi');
    await list.waitFor();
    await page.keyboard.press('Escape');
    await list.waitFor({ state: 'detached' });
    assert.equal(await field.inputValue(), 'Desi', 'the first Escape only closes the list');
    await page.keyboard.press('Escape');
    assert.equal(await field.inputValue(), 'Operations', 'the second Escape puts back what the field held');

    // An option chosen by the arrows and Enter: emptied, the field lists every option, on the first.
    await field.fill('');
    await list.waitFor();
    await page.keyboard.press('ArrowDown');
    await page.keyboard.press('Enter');
    assert.equal(await chosen.innerText(), 'g-delivery');

    // The caller's rule stands under the field as the person types; the create row cannot be chosen.
    await page.goto(`${server.origin}/?story=${STORY}--refused`);
    const refused = page.locator('.host').getByRole('combobox', { name: 'Group' });
    await refused.fill('A name far too long for any group');
    await page.locator('.host').getByText('A group name has at most twenty characters.').waitFor();
    assert.equal(await refused.getAttribute('aria-invalid'), 'true');
    await page.keyboard.press('Enter');
    assert.equal(await page.locator('.host [data-chosen]').innerText(), 'g-design', 'a refused name was created');

    // Enter in the open list chooses and does not submit the form; on the closed field it does.
    await page.goto(`${server.origin}/?story=${STORY}--in-form`);
    const inForm = page.locator('.host').getByRole('combobox', { name: 'Group' }).first();
    await inForm.fill('Ops');
    await page.keyboard.press('Enter');
    assert.equal(await page.locator('.host [data-submitted]').innerText(), '', 'Enter in the open list submitted the form');
    await page.keyboard.press('Enter');
    assert.equal(await page.locator('.host [data-submitted]').innerText(), 'made “Ops”');

    // The field is as high as the button beside it, at both sizes.
    const heights = await page.locator('.host .row').evaluateAll((rows) => rows.map((row) => [
      Math.round(row.querySelector('[role="combobox"]').parentElement.getBoundingClientRect().height),
      Math.round(row.querySelector('button').getBoundingClientRect().height),
    ]));
    for (const [fieldHeight, buttonHeight] of heights) assert.equal(fieldHeight, buttonHeight, `field ${fieldHeight} beside button ${buttonHeight}`);
  } finally {
    await browser.close();
    await server.close();
  }
});

/** The resting story, served and open, for one walk. */
async function resting(run) {
  assert.ok(existsSync(join(WORKBENCH, 'index.html')), 'no built workbench: run `make workbench-build` first');
  const server = await serve(WORKBENCH);
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
    await page.goto(`${server.origin}/?story=${STORY}--resting`);
    const field = page.locator('.host').getByRole('combobox', { name: 'Group' });
    await field.waitFor();
    await run({ page, origin: server.origin, field, chosen: page.locator('.host [data-chosen]'), list: page.getByRole('listbox', { name: 'Group' }) });
  } finally {
    await browser.close();
    await server.close();
  }
}

test('CreatableSelect keeps a name typed and left, and shows "none" as a placeholder, in chromium', { timeout: 2 * 60_000 }, () => resting(async ({ page, origin, field, chosen, list }) => {
  // A name typed and left by Tab is kept as the new name, not dropped.
  await field.fill('Ops');
  await list.waitFor();
  await page.keyboard.press('Tab');
  await list.waitFor({ state: 'detached' });
  assert.equal(await chosen.innerText(), 'new: Ops', 'Tab dropped the typed name');
  assert.equal(await field.inputValue(), 'Ops');

  // Typed in another case, left by a press elsewhere: the option it names.
  await field.fill('delivery');
  await list.waitFor();
  await page.mouse.click(1200, 760);
  await list.waitFor({ state: 'detached' });
  assert.equal(await chosen.innerText(), 'g-delivery', 'a press elsewhere dropped the typed name');
  assert.equal(await field.inputValue(), 'Delivery');

  // A name the rule refuses stays typed with its reason; nothing is chosen.
  await page.goto(`${origin}/?story=${STORY}--refused`);
  const refused = page.locator('.host').getByRole('combobox', { name: 'Group' });
  await refused.fill('A name far too long for any group');
  await page.keyboard.press('Tab');
  assert.equal(await page.locator('.host [data-chosen]').innerText(), 'g-design', 'a refused name was taken');
  assert.equal(await refused.inputValue(), 'A name far too long for any group', 'the refused name was dropped unsaid');
  assert.equal(await page.locator('.host').getByText('A group name has at most twenty characters.').isVisible(), true, 'the reason left with the focus');

  // The form's button takes the name typed in the open list.
  await page.goto(`${origin}/?story=${STORY}--in-form`);
  const inForm = page.locator('.host').getByRole('combobox', { name: 'Group' }).first();
  await inForm.fill('Ops');
  await page.locator('.host').getByRole('button', { name: 'Save' }).first().click();
  assert.equal(await page.locator('.host [data-submitted]').innerText(), 'made “Ops”', 'the button dropped the typed name');

  // "None" is the placeholder, not text: typing starts the name.
  await page.goto(`${origin}/?story=${STORY}--open`);
  const open = page.locator('.host').getByRole('combobox', { name: 'Group' });
  await open.waitFor();
  assert.equal(await open.inputValue(), '', 'the answer "none" stands as text');
  assert.equal(await open.getAttribute('placeholder'), 'Not now');
  await open.click();
  await page.keyboard.type('Ops');
  assert.equal(await open.inputValue(), 'Ops');
  assert.deepEqual(await page.getByRole('listbox', { name: 'Group' }).getByRole('option').allInnerTexts(), ['Create “Ops”']);
  await page.keyboard.press('Escape');
  await page.keyboard.press('Escape');
  assert.equal(await open.inputValue(), '');
}));

test('CreatableSelect: Enter that ends an input method composition chooses nothing, in chromium', { timeout: 2 * 60_000 }, () => resting(async ({ field, chosen, list }) => {
  await field.fill('Op');
  await list.waitFor();
  await field.evaluate((node) => node.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', keyCode: 229, isComposing: true, bubbles: true, cancelable: true })));
  assert.equal(await list.isVisible(), true, 'Enter in a composition closed the list');
  assert.equal(await chosen.innerText(), 'g-design', 'Enter in a composition chose');
}));

test('CreatableSelect: a click in the text moves the caret and keeps the list; the chevron opens and closes it, in chromium', { timeout: 2 * 60_000 }, () => resting(async ({ page, field, list }) => {
  await field.fill('Op');
  await list.waitFor();
  await field.click({ position: { x: 4, y: 8 } });
  assert.equal(await list.isVisible(), true, 'a click in the text closed the list');
  assert.equal(await field.evaluate((node) => node.selectionStart), 0, 'the click did not move the caret');
  const chevron = page.locator('.host .chevron');
  await chevron.click();
  await list.waitFor({ state: 'detached' });
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('role')), 'combobox', 'the chevron took the focus');
  await chevron.click();
  await list.waitFor();
}));

test('CreatableSelect: a partly typed name left takes the option it heads for, as list autocomplete does, in chromium', { timeout: 2 * 60_000 }, () => resting(async ({ page, field, chosen, list }) => {
  // Tab takes the highlighted row, the first match - not a near-duplicate beside it.
  await field.fill('Deli');
  await list.waitFor();
  await page.keyboard.press('Tab');
  await list.waitFor({ state: 'detached' });
  assert.equal(await chosen.innerText(), 'g-delivery', 'Tab made a new name beside the option that matches');
  assert.equal(await field.inputValue(), 'Delivery');

  // A press elsewhere takes it too.
  await field.fill('Supp');
  await list.waitFor();
  await page.mouse.click(1200, 760);
  await list.waitFor({ state: 'detached' });
  assert.equal(await chosen.innerText(), 'g-support', 'a press elsewhere made a new name beside the option that matches');

  // The create row, when the keyboard went to it, is what Tab takes.
  await field.fill('Deli');
  await list.waitFor();
  await page.keyboard.press('ArrowDown');
  assert.equal(await activeText(field), 'Create “Deli”');
  await page.keyboard.press('Tab');
  assert.equal(await chosen.innerText(), 'new: Deli');
}));

test('CreatableSelect: a cleared field left means nothing, in chromium', { timeout: 2 * 60_000 }, () => resting(async ({ page, field, chosen }) => {
  assert.equal(await chosen.innerText(), 'g-design');
  await field.fill('');
  await page.keyboard.press('Tab');
  assert.equal(await chosen.innerText(), '', 'the cleared field put back the group it held');
  assert.equal(await field.inputValue(), '');
}));

test('CreatableSelect: the chevron of a field without focus opens the list and moves the focus in, in chromium', { timeout: 2 * 60_000 }, () => resting(async ({ page, field, list }) => {
  assert.notEqual(await page.evaluate(() => document.activeElement?.getAttribute('role')), 'combobox');
  await page.locator('.host .chevron').click();
  await list.waitFor();
  assert.equal(await page.evaluate(() => document.activeElement?.getAttribute('role')), 'combobox', 'the chevron opened a list the keys cannot reach');
  await page.keyboard.press('ArrowDown');
  assert.equal(await activeText(field), 'Delivery');
}));
