// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: a part that shares a composite's reason is refused as one with its own
// reason is (design-system.md §4, "A control that cannot be used now"). A locked or not-allowed
// option's switch (`OptionRow`) does not flip on a click or on Space. Walked in the built
// workbench under the product's `style-src 'self'`. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { serve } from './serve.mjs';

const WORKBENCH = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'packages', 'design-system', 'dist', 'workbench');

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
  } finally {
    await browser.close();
    await server.close();
  }
});
