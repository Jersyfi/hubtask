// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: the design system's ChoiceCards as tiles (design-system.md §4, wave 1), walked
// in the built workbench at the create-hub widths. It holds that a tile keeps its lines - the views
// and chips on one line each, a level's types on one line - that nothing in a tile runs past its
// edge, and that the tiles of one row share one height.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { serve } from './serve.mjs';

const WORKBENCH = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'packages', 'design-system', 'dist', 'workbench');

test('a template tile keeps its lines and its row shares one height, in chromium', async () => {
  assert.ok(existsSync(join(WORKBENCH, 'index.html')), 'no built workbench: run `make workbench-build` first');
  const server = await serve(WORKBENCH);
  const browser = await chromium.launch();
  try {
    for (const width of [1280, 1024, 390]) {
      const page = await browser.newPage({ viewport: { width, height: 900 } });
      await page.goto(`${server.origin}/?story=wave-1-forms-choice-cards--ladders`);
      await page.locator('.host .card').first().waitFor();
      const tiles = await page.locator('.host .card').evaluateAll((cards) => cards.map((card) => {
        const box = card.getBoundingClientRect();
        const lineOf = (selector) => {
          const line = card.querySelector(selector);
          if (!line) return undefined;
          const first = line.firstElementChild?.getBoundingClientRect();
          return { height: line.getBoundingClientRect().height, item: first?.height ?? 0 };
        };
        const spills = [...card.querySelectorAll('*')].some((node) => node.getBoundingClientRect().right > box.right + 1 || node.getBoundingClientRect().left < box.left - 1);
        return { top: Math.round(box.top), height: Math.round(box.height), views: lineOf('.views'), chips: lineOf('.chips'), types: card.querySelector('.types')?.getBoundingClientRect().height, spills };
      }));
      for (const tile of tiles) {
        assert.equal(tile.spills, false, `at ${width}, something in a tile runs past its edge`);
        for (const line of [tile.views, tile.chips].filter(Boolean)) assert.ok(line.height <= line.item + 1, `at ${width}, a tile's chips take ${line.height} for one of ${line.item}`);
      }
      const typed = tiles.find((tile) => tile.types !== undefined && tile.views?.height);
      assert.ok(typed, 'the story lost its typed level');
      const rows = new Map();
      for (const tile of tiles) rows.set(tile.top, [...(rows.get(tile.top) ?? []), tile.height]);
      for (const heights of rows.values()) assert.equal(new Set(heights).size, 1, `at ${width}, the tiles of one row differ in height: ${heights}`);
      await page.close();
    }
  } finally {
    await browser.close();
    await server.close();
  }
});
