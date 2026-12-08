// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: a part that shares a composite's reason is refused as one with its own
// reason is (design-system.md §4, "A control that cannot be used now"). A locked or not-allowed
// option's switch (`OptionRow`) does not flip on a click or on Space, and a full ladder's insert
// and add buttons (`LadderEditor`) add no rung on a click, Enter or Space. A rung's *Allowed below*
// answer is heard with its column's name, at a desk and on a phone. A product card locked by the
// plan (`ProductCard`) states its reason once, as a sentence its switch points at, and the switch
// does not flip. A numbered tree (`TaskRow`) keeps each title beside its marks at a phone's width,
// its first line and its number on the twist's line. Walked in the built
// workbench under the product's `style-src 'self'`. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { serve } from './serve.mjs';

const WORKBENCH = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'packages', 'design-system', 'dist', 'workbench');

/** The ids an element's description names, resolved to their text. */
async function description(locator) {
  return locator.evaluate((node) =>
    (node.getAttribute('aria-describedby') ?? '')
      .split(' ')
      .filter(Boolean)
      .map((id) => document.getElementById(id)?.textContent ?? '')
      .join(' '),
  );
}

test('a part under a composite’s reason does not change, in chromium', { timeout: 5 * 60_000 }, async () => {
  assert.ok(existsSync(join(WORKBENCH, 'index.html')), 'no built workbench: run `make workbench-build` first');
  const server = await serve(WORKBENCH, { headers: { 'content-security-policy': "style-src 'self'" } });
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1400, height: 1000 } });

    for (const story of ['locked-on', 'locked-off', 'not-allowed']) {
      await page.goto(`${server.origin}/?story=wave-3-domain-option-row--${story}`);
      const locked = page.locator('.host [role="switch"][aria-disabled="true"]');
      await locked.first().waitFor();
      assert.ok((await locked.count()) > 0, `${story}: no unavailable switch`);
      for (let index = 0; index < (await locked.count()); index += 1) {
        const each = locked.nth(index);
        const was = await each.isChecked();
        const rect = await each.boundingBox();
        await page.mouse.click(rect.x + rect.width / 2, rect.y + rect.height / 2);
        assert.equal(await each.isChecked(), was, `${story}: switch ${index} flipped on a click`);
        await each.focus();
        await page.keyboard.press(' ');
        assert.equal(await each.isChecked(), was, `${story}: switch ${index} flipped on Space`);
      }
      assert.equal(await page.locator('.host [role="tooltip"]:visible').count(), 0, `${story}: a switch drew a bubble beside its row's reason`);
    }

    await page.goto(`${server.origin}/?story=wave-3-domain-ladder-editor--eight`);
    const rungs = page.locator('.host .rung');
    await rungs.first().waitFor();
    assert.equal(await rungs.count(), 8);
    const refused = page.locator('.host button[aria-disabled="true"]');
    // Eight inserts and the foot's add.
    assert.equal(await refused.count(), 9, 'not every way to add a rung is unavailable');
    for (let index = 0; index < 9; index += 1) {
      const each = refused.nth(index);
      const rect = await each.boundingBox();
      await page.mouse.click(rect.x + rect.width / 2, rect.y + rect.height / 2);
      await each.focus();
      await page.keyboard.press('Enter');
      await page.keyboard.press(' ');
      assert.equal(await rungs.count(), 8, `button ${index} added a ninth rung`);
    }
    assert.equal(await page.locator('.host [role="tooltip"]:visible').count(), 0, 'a button drew a bubble beside the ladder’s reason');

    await page.goto(`${server.origin}/?story=wave-3-domain-product-card--locked`);
    const held = page.locator('.host [role="switch"][aria-disabled="true"]');
    await held.waitFor();
    assert.match(await description(held), /plan does not include Whiteboards/, 'the locked switch is not described by the card’s reason');
    const before = await held.isChecked();
    const box = await held.boundingBox();
    await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
    await held.focus();
    await page.keyboard.press(' ');
    assert.equal(await held.isChecked(), before, 'the locked product’s switch flipped');
    assert.equal(await page.locator('.host [role="tooltip"]:visible').count(), 0, 'the locked switch drew a bubble beside the card’s reason');

    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto(`${server.origin}/?story=wave-3-domain-task-row--numbered`);
    const numberedRows = page.locator('.host .task-row');
    await numberedRows.first().waitFor();
    // The rows arrive with the entrance motion; they are measured where they come to rest.
    await page.evaluate(() => Promise.all(document.getAnimations().map((animation) => animation.finished)));
    const lines = await numberedRows.evaluateAll((rows) =>
      rows.map((row) => {
        const box = (selector) => row.querySelector(selector).getBoundingClientRect();
        const lead = box('.leading');
        const title = row.querySelector('.title');
        const first = title.getClientRects()[0] ?? title.getBoundingClientRect();
        const middle = (rect) => rect.top + rect.height / 2;
        const lineHeight = Number.parseFloat(getComputedStyle(title).lineHeight) || first.height;
        return { title: title.textContent, beside: box('.content').left >= lead.right - 1, titleOff: Math.abs(first.top + lineHeight / 2 - middle(lead)), numberOff: Math.abs(middle(box('.number')) - middle(lead)) };
      }),
    );
    for (const line of lines) {
      assert.ok(line.beside, `“${line.title}” went under its marks`);
      assert.ok(line.titleOff <= 2, `“${line.title}”: its first line is ${line.titleOff} px off its marks`);
      assert.ok(line.numberOff <= 2, `“${line.title}”: its number is ${line.numberOff} px off its marks`);
    }
    await page.setViewportSize({ width: 1400, height: 1000 });

    // The answer below is a chip, no control that names itself: its column's name goes with it.
    for (const width of [1400, 390]) {
      await page.setViewportSize({ width, height: 1000 });
      await page.goto(`${server.origin}/?story=wave-3-domain-ladder-editor--four`);
      const below = page.locator('.host .cell[data-column="below"]').first();
      await below.waitFor();
      assert.match(await below.ariaSnapshot(), /Allowed below/, `at ${width}: the answer below is heard without its column`);
    }
  } finally {
    await browser.close();
    await server.close();
  }
});
