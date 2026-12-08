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

/** The weakest step an action's hover may stand above its row (design-system.md §11.3, the row's actions). */
const ACTION_STEP = 1.2;
/** A press stands above the hover by at least the product's visible step (contrast.test.js, VISIBLE_STEP). */
const PRESS_STEP = 1.08;

const channels = (value) => (value.match(/[\d.]+/g) ?? []).map(Number);
/** `colour` laid over the opaque `under`, as the screen shows it. */
function over(colour, under) {
  const [r, g, b, a = 1] = channels(colour);
  const [ur, ug, ub] = channels(under);
  return [r * a + ur * (1 - a), g * a + ug * (1 - a), b * a + ub * (1 - a)];
}
const luminance = (rgb) => {
  const [r, g, b] = rgb.map((each) => { const c = each / 255; return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4; });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
const ratio = (one, two) => { const [a, b] = [luminance(one), luminance(two)].sort((x, y) => y - x); return (a + 0.05) / (b + 0.05); };

/** The row's own background flattened on the plane under it, and the action's on the row. */
function backgrounds(row, act) {
  return row.evaluate((node, name) => {
    const button = [...node.querySelectorAll('button')].find((each) => each.getAttribute('aria-label') === name);
    let plane = node.parentElement;
    while (plane && ['rgba(0, 0, 0, 0)', 'transparent'].includes(getComputedStyle(plane).backgroundColor)) plane = plane.parentElement;
    return { plane: getComputedStyle(plane ?? document.body).backgroundColor, row: getComputedStyle(node).backgroundColor, act: getComputedStyle(button).backgroundColor };
  }, act);
}

for (const theme of ['light', 'dark']) {
  test(`chromium: ${theme} — a row's ⋯ and ＋ stand above their row on hover and press, at rest, hovered, selected and focused`, { timeout: 2 * 60_000 }, async () => {
    await withWorkbench(async (browser, origin) => {
      const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
      await page.goto(`${origin}/?story=${STORY}&theme=${theme}`);
      const measured = [];
      const step = async (state, rowName, actName, how) => {
        const row = page.getByRole('treeitem', { name: rowName });
        await row.waitFor();
        await how(row, row.getByRole('button', { name: actName }));
        // The row's colour eases in (motion.state): read it once it has settled.
        await page.waitForFunction(() => document.getAnimations().every((each) => each.playState !== 'running'));
        const seen = await backgrounds(row, actName);
        const rowColour = over(seen.row, channels(seen.plane).length ? `rgb(${channels(seen.plane).slice(0, 3).join(',')})` : 'rgb(255,255,255)');
        const actColour = over(seen.act, `rgb(${rowColour.join(',')})`);
        measured.push({ state, row: rowColour, act: actColour, step: ratio(rowColour, actColour) });
        return actColour;
      };
      const hover = async (row, act) => { await row.hover(); await act.hover(); };
      const presses = [];
      for (const [kind, rowName, name] of [['rest', 'Release notes', 'Release notes'], ['selected', 'Start', 'Start']]) {
        for (const actName of [`Manage ${name}`, `Create under ${name}`]) {
          const hovered = await step(`${kind} row, ${actName} hovered`, rowName, actName, hover);
          const pressed = await step(`${kind} row, ${actName} pressed`, rowName, actName, async (row, act) => { await hover(row, act); await page.mouse.down(); });
          await page.mouse.up();
          await page.keyboard.press('Escape');
          presses.push({ state: `${kind} row, ${actName}`, step: ratio(hovered, pressed) });
        }
      }
      // Keyboard focus on the row: the actions show, and the hovered one still stands above it.
      await page.mouse.move(0, 0);
      const focused = page.getByRole('treeitem', { name: 'Release notes' });
      await page.keyboard.press('Shift');
      await focused.focus();
      await step('focused row, Manage hovered', 'Release notes', 'Manage Release notes', async (_row, act) => { await act.hover(); });
      console.log(theme, [...measured, ...presses.map((each) => ({ ...each, state: `${each.state}, press over hover` }))].map((each) => `${each.state}: ${each.step.toFixed(3)}:1`).join('\n'));
      for (const each of presses) assert.ok(each.step >= PRESS_STEP, `${theme}: ${each.state}: the press stands ${each.step.toFixed(3)}:1 above the hover, under ${PRESS_STEP}`);
      for (const each of measured) {
        assert.ok(each.step >= ACTION_STEP, `${theme}: ${each.state}: the action stands ${each.step.toFixed(3)}:1 above its row (rgb ${each.row.map(Math.round)}), under ${ACTION_STEP}`);
      }
      await page.close();
    });
  });
}

test('chromium: forced colours — a hovered ⋯ is outlined in the system colours', { timeout: 2 * 60_000 }, async () => {
  await withWorkbench(async (browser, origin) => {
    const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
    await page.emulateMedia({ forcedColors: 'active' });
    await page.goto(`${origin}/?story=${STORY}`);
    for (const name of ['Start', 'Release notes']) {
      const row = page.getByRole('treeitem', { name });
      await row.hover();
      const act = row.getByRole('button', { name: `Manage ${name}` });
      await act.hover();
      const outline = await act.evaluate((node) => ({ style: getComputedStyle(node).outlineStyle, width: parseFloat(getComputedStyle(node).outlineWidth) }));
      assert.ok(outline.style !== 'none' && outline.width >= 1, `under forced colours the hovered ⋯ of “${name}” has no outline (${outline.style} ${outline.width})`);
    }
    await page.close();
  });
});
