// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: a navigation row's ⋯ and ＋ (design-system.md §4, NavItem), walked in the
// built workbench. The ＋ menu of a page with a long name keeps its heading inside the menu - the
// words wrap, nothing scrolls sideways - at 1280 and 390. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { serve } from './serve.mjs';

const WORKBENCH = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'packages', 'design-system', 'dist', 'workbench');
const STORY = 'wave-5-shell-nav-item--actions';
const LONG = 'Onboarding für neue Entwicklerinnen und Entwickler – Laptop, Zugänge und der erste Pull-Request in drei Tagen';

/** The workbench served under the product's style policy, one browser; `walk` gets both. */
async function withWorkbench(walk) {
  assert.ok(existsSync(join(WORKBENCH, 'index.html')), 'no built workbench: run `make workbench-build` first');
  const server = await serve(WORKBENCH, { headers: { 'content-security-policy': "style-src 'self'" } });
  const browser = await chromium.launch().catch(async (error) => { await server.close(); throw error; });
  try {
    await walk(browser, server.origin);
  } finally {
    await browser.close();
    await server.close();
  }
}

for (const [width, height] of [[1280, 800], [390, 844]]) {
  test(`chromium: ${width} × ${height} — the ＋ menu of a page with a long name wraps its heading and does not scroll sideways`, { timeout: 2 * 60_000 }, async () => {
    await withWorkbench(async (browser, origin) => {
      const page = await browser.newPage({ viewport: { width, height } });
      await page.goto(`${origin}/?story=${STORY}`);
      const row = page.getByRole('treeitem', { name: LONG });
      await row.waitFor();
      await row.hover();
      await row.getByRole('button', { name: `Create under ${LONG}` }).click();
      const menu = page.getByRole('menu', { name: `Create under ${LONG}` });
      await menu.waitFor();
      await menu.getByRole('menuitem', { name: 'Page' }).waitFor();
      const measured = await menu.evaluate((list) => {
        const surface = list.closest('.surface');
        const head = surface.querySelector('.head');
        const heading = head.querySelector('[data-menu-label]');
        const box = surface.getBoundingClientRect();
        const words = heading.getBoundingClientRect();
        return {
          text: heading.textContent,
          // An inline run of words has one box per line it takes.
          lines: heading.getClientRects().length,
          headOverflow: head.scrollWidth - head.clientWidth,
          surfaceOverflow: surface.scrollWidth - surface.clientWidth,
          wordsEnd: Math.round(words.right),
          wordsStart: Math.round(words.left),
          surfaceStart: Math.round(box.left),
          surfaceEnd: Math.round(box.right),
          pageOverflow: document.documentElement.scrollWidth - window.innerWidth,
          windowWidth: window.innerWidth,
        };
      });
      assert.equal(measured.text, `Create under “${LONG}”`, 'the heading lost its words');
      assert.ok(measured.lines >= 2, `the heading stays on one line at ${width}`);
      assert.ok(measured.headOverflow <= 1, `the heading runs ${measured.headOverflow} px past its head at ${width}`);
      assert.ok(measured.surfaceOverflow <= 1, `the menu scrolls sideways by ${measured.surfaceOverflow} px at ${width}`);
      assert.ok(measured.wordsStart >= measured.surfaceStart && measured.wordsEnd <= measured.surfaceEnd,
        `the heading's words (${measured.wordsStart}–${measured.wordsEnd}) leave the menu (${measured.surfaceStart}–${measured.surfaceEnd}) at ${width}`);
      assert.ok(measured.surfaceStart >= 0 && measured.surfaceEnd <= measured.windowWidth, `the menu leaves the window at ${width}`);
      assert.ok(measured.pageOverflow <= 0, `the page scrolls sideways by ${measured.pageOverflow} px at ${width}`);
      await page.waitForFunction(() => document.getAnimations().every((each) => each.playState !== 'running'));
      if (process.env.WALK_SHOTS) await page.screenshot({ path: join(process.env.WALK_SHOTS, `rowadd-heading-${width}.png`) });
      await page.close();
    });
  });
}
