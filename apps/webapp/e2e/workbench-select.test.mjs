// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: the design system's Select (design-system.md §4, wave 1), walked in the built
// workbench. It holds the select-only combobox's keyboard (WAI-ARIA APG): the keys that open the
// list, the arrows, Home, End and type-ahead with focus kept on the field, Enter choosing and the
// change it fires, Tab closing without choosing; the filter past ten options; the list at least as
// wide as its field and inside the window; `Escape` closing the list before the dialog around it;
// an unavailable field that opens nothing; the bottom sheet at a phone's width; Enter in a form
// that saves on Enter; and the events a choice fires, counted in the page.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium, firefox, webkit } from 'playwright';

import { serve } from './serve.mjs';

const WORKBENCH = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'packages', 'design-system', 'dist', 'workbench');
const STORY = 'wave-1-forms-select';
const ENGINES = { chromium, firefox, webkit };

async function story(page, origin, name) {
  await page.goto(`${origin}/?story=${STORY}--${name}`);
  await page.locator('.host').waitFor();
}

/** The label of the option the field's `aria-activedescendant` names. */
const activeLabel = (field) =>
  field.evaluate((node) => {
    const id = node.getAttribute('aria-activedescendant');
    return id ? document.getElementById(id)?.querySelector('.name')?.textContent?.trim() : undefined;
  });

const focusedRole = (page) => page.evaluate(() => document.activeElement?.getAttribute('role') ?? document.activeElement?.tagName.toLowerCase());

for (const engine of (process.env.ENGINES ?? 'chromium').split(',')) {
  test(`Select is a select-only combobox operable by keyboard, in ${engine}`, { timeout: 2 * 60_000 }, async () => {
    assert.ok(existsSync(join(WORKBENCH, 'index.html')), 'no built workbench: run `make workbench-build` first');
    const server = await serve(WORKBENCH);
    const browser = await ENGINES[engine].launch().catch(async (error) => { await server.close(); throw error; });
    try {
      const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
      await story(page, server.origin, 'resting');
      const field = page.getByRole('combobox', { name: 'Type' }).first();
      await field.focus();
      assert.equal(await field.getAttribute('aria-expanded'), 'false');

      await page.keyboard.press('ArrowDown');
      const list = page.getByRole('listbox', { name: 'Type' });
      await list.waitFor();
      assert.equal(await field.getAttribute('aria-expanded'), 'true');
      assert.equal(await focusedRole(page), 'combobox', 'focus stays on the field');
      assert.equal(await activeLabel(field), 'Task', 'the keyboard starts on the chosen option');
      await page.keyboard.press('End');
      assert.equal(await activeLabel(field), 'Activity');
      await page.keyboard.press('ArrowDown');
      assert.equal(await activeLabel(field), 'Activity', 'the arrows stop at the end');
      await page.keyboard.press('Home');
      assert.equal(await activeLabel(field), 'Task');
      await page.keyboard.press('w');
      assert.equal(await activeLabel(field), 'Work package', 'a typed letter finds a label');

      const box = await field.boundingBox();
      // The raised surface the listbox stands in, its padding included.
      const surface = await list.evaluate((node) => {
        const rect = node.closest('[data-hbt-anchored]').getBoundingClientRect();
        return { y: rect.y, width: rect.width };
      });
      assert.ok(surface.width >= box.width - 1, `the list (${surface.width}) is at least as wide as its field (${box.width})`);
      assert.ok(surface.y >= box.y + box.height - 1, 'the list opens under the field');

      await page.keyboard.press('Enter');
      await list.waitFor({ state: 'detached' });
      assert.equal(await field.textContent().then((text) => text.trim()), 'Work package');
      assert.equal(await focusedRole(page), 'combobox');

      // Tab closes the list without choosing, and focus goes on.
      await page.keyboard.press('ArrowDown');
      await list.waitFor();
      await page.keyboard.press('ArrowDown');
      await page.keyboard.press('Tab');
      await list.waitFor({ state: 'detached' });
      assert.equal(await field.textContent().then((text) => text.trim()), 'Work package', 'Tab chooses nothing');

      // Past ten options the filter takes focus; a letter typed on the closed field starts it.
      await story(page, server.origin, 'long');
      const country = page.getByRole('combobox', { name: 'Country' }).first();
      await country.focus();
      await page.keyboard.press('s');
      const filter = page.getByRole('combobox', { name: 'Filter Country' });
      await filter.waitFor();
      assert.equal(await filter.inputValue(), 's');
      await page.keyboard.type('w');
      const shown = await page.getByRole('listbox', { name: 'Country' }).getByRole('option').allTextContents();
      assert.deepEqual(shown.map((each) => each.trim()), ['Sweden']);
      await page.keyboard.press('Enter');
      await page.getByRole('listbox', { name: 'Country' }).waitFor({ state: 'detached' });
      assert.equal(await country.textContent().then((text) => text.trim()), 'Sweden');

      // An unavailable field opens nothing.
      await story(page, server.origin, 'states');
      const held = page.getByRole('combobox', { name: 'Unavailable' });
      await held.click({ force: true });
      await held.press('ArrowDown');
      assert.equal(await page.getByRole('listbox').count(), 0, 'an unavailable field opens no list');
    } finally {
      await browser.close();
      await server.close();
    }
  });

  test(`Select's first Escape closes the list, the second the dialog; on a phone the list is a sheet, in ${engine}`, { timeout: 2 * 60_000 }, async () => {
    const server = await serve(WORKBENCH);
    const browser = await ENGINES[engine].launch().catch(async (error) => { await server.close(); throw error; });
    try {
      const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
      await story(page, server.origin, 'in-dialog');
      await page.getByRole('button', { name: 'Move entry…' }).click();
      const dialog = page.getByRole('dialog', { name: 'Move entry' });
      await dialog.waitFor();
      const kind = dialog.getByRole('combobox', { name: 'Type' });
      await kind.click();
      const list = page.getByRole('listbox', { name: 'Type' });
      await list.waitFor();
      const inside = await list.evaluate((node) => {
        const box = node.getBoundingClientRect();
        return box.top >= 0 && box.bottom <= window.innerHeight;
      });
      assert.ok(inside, 'the list stands inside the window');
      await page.keyboard.press('Escape');
      await list.waitFor({ state: 'detached' });
      assert.ok(await dialog.isVisible(), 'the first Escape leaves the dialog open');
      assert.equal(await focusedRole(page), 'combobox', 'and focus on the field');
      await page.keyboard.press('Escape');
      await dialog.waitFor({ state: 'hidden' });

      const phone = await browser.newPage({ viewport: { width: 390, height: 800 } });
      await story(phone, server.origin, 'long');
      await phone.getByRole('combobox', { name: 'Country' }).first().click();
      const sheet = phone.getByRole('dialog', { name: 'Country' });
      await sheet.waitFor();
      await sheet.getByRole('option', { name: 'Malta' }).click();
      await sheet.waitFor({ state: 'hidden' });
      assert.equal(await phone.getByRole('combobox', { name: 'Country' }).first().textContent().then((text) => text.trim()), 'Malta');
    } finally {
      await browser.close();
      await server.close();
    }
  });
}

test('Select: letters typed in a run on a closed field find one label, and Enter in the open list never submits the form, in chromium', { timeout: 2 * 60_000 }, async () => {
  const server = await serve(WORKBENCH);
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
    // "ta" in one run is Task: a run that restarted after its first letter would land on Activity.
    await story(page, server.origin, 'resting');
    const field = page.getByRole('combobox', { name: 'Type' }).first();
    await field.focus();
    // A key's time is counted from the page's start: past the pause, a restarted run shows.
    await page.waitForFunction(() => performance.now() > 1000);
    await page.keyboard.type('ta', { delay: 40 });
    await page.getByRole('listbox', { name: 'Type' }).waitFor();
    assert.equal(await activeLabel(field), 'Task', 'the second letter started a new run');

    // The form saves on Enter in a text field; the filter's Enter chooses and saves nothing.
    await story(page, server.origin, 'in-form');
    const country = page.getByRole('combobox', { name: 'Country' }).first();
    await country.click();
    await page.keyboard.type('malt');
    await page.keyboard.press('Enter');
    await page.getByRole('listbox', { name: 'Country' }).waitFor({ state: 'detached' });
    assert.equal(await page.locator('.host [data-saved]').innerText(), '', 'Enter in the filter submitted the form');
    assert.equal((await country.textContent()).trim(), 'Malta');
    await page.locator('.host').getByRole('textbox', { name: 'Note' }).press('Enter');
    assert.equal(await page.locator('.host [data-saved]').innerText(), 'malta', 'the form did not save the chosen value');

    // Enter that ends an input method's composition in the filter chooses nothing.
    await country.click();
    const filter = page.getByRole('combobox', { name: 'Filter Country' });
    await filter.waitFor();
    await page.keyboard.type('swe');
    await filter.evaluate((node) => node.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', keyCode: 229, isComposing: true, bubbles: true, cancelable: true })));
    assert.equal(await page.getByRole('listbox', { name: 'Country' }).isVisible(), true, 'Enter in a composition closed the list');
    assert.equal((await country.textContent()).trim(), 'Malta', 'Enter in a composition chose');
    await page.keyboard.press('Escape');
  } finally {
    await browser.close();
    await server.close();
  }
});

test('Select: one change and one input per choice, none on mount, on the same choice or from outside, in chromium', async () => {
  const server = await serve(WORKBENCH);
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
    await story(page, server.origin, 'events');
    const said = page.locator('.host [data-events]');
    const field = page.getByRole('combobox', { name: 'Type' }).first();
    await field.waitFor();
    assert.equal(await said.innerText(), '0 change, 0 input', 'a select fired on mount');
    await field.click();
    await page.getByRole('option', { name: 'Work package' }).click();
    assert.equal(await said.innerText(), '1 change, 1 input');
    await field.click();
    await page.getByRole('option', { name: 'Work package' }).click();
    assert.equal(await said.innerText(), '1 change, 1 input', 'choosing the chosen option again fired');
    await page.locator('.host').getByRole('button', { name: 'Set Activity from outside' }).click();
    assert.equal((await field.textContent()).trim(), 'Activity');
    assert.equal(await said.innerText(), '1 change, 1 input', 'a value set from outside fired');
  } finally {
    await browser.close();
    await server.close();
  }
});
