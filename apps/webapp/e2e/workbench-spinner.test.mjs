// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: the design system's Spinner (design-system.md §4, wave 1), walked in the
// built workbench. It holds that a spinner standing in a grid track or a flex column keeps its own
// size: stretched to the track, its turning box swept across the whole column.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { serve } from './serve.mjs';

const WORKBENCH = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'packages', 'design-system', 'dist', 'workbench');

test('a spinner in a grid track or a flex column keeps its own size, in chromium', async () => {
  assert.ok(existsSync(join(WORKBENCH, 'index.html')), 'no built workbench: run `make workbench-build` first');
  const server = await serve(WORKBENCH);
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
    await page.goto(`${server.origin}/?story=wave-1-feedback-spinner--in-track`);
    const spinners = page.locator('.host [role="status"]');
    await spinners.first().waitFor();
    const boxes = await spinners.evaluateAll((nodes) => nodes.map((node) => {
      const box = node.getBoundingClientRect();
      const parent = node.parentElement.getBoundingClientRect();
      return { width: box.width, height: box.height, column: parent.width };
    }));
    assert.equal(boxes.length, 2);
    for (const box of boxes) {
      assert.ok(Math.abs(box.width - box.height) < 2, `the spinner is ${box.width} wide and ${box.height} high`);
      assert.ok(box.width < box.column / 4, 'the spinner is stretched across its column');
    }
  } finally {
    await browser.close();
    await server.close();
  }
});
