// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// No use case check: the design system's Switch (design-system.md §4, wave 1), walked in the built
// workbench. Its knob stands as far from the track's edge on the start as on the end and on top,
// off and on, left to right and right to left; the track is as tall as a Checkbox's box; focus
// turns the track's own edge into the focus colour (§6 rule 5); under a thumb its target is
// layout.target tall and wide, at the end of its row too; reduced motion stops the knob's travel. Chromium only.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { chromium } from 'playwright';

import { serve } from './serve.mjs';

const WORKBENCH = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'packages', 'design-system', 'dist', 'workbench');
const STORY = 'wave-1-forms-switch--states';

async function withStory(options, walk, query = '') {
  assert.ok(existsSync(join(WORKBENCH, 'index.html')), 'no built workbench: run `make workbench-build` first');
  const server = await serve(WORKBENCH, { headers: { 'content-security-policy': "style-src 'self'" } });
  const browser = await chromium.launch().catch(async (error) => { await server.close(); throw error; });
  try {
    const page = await browser.newPage({ viewport: { width: 1280, height: 900 }, ...options });
    await page.goto(`${server.origin}/?story=${STORY}${query}`);
    await page.getByRole('switch', { name: 'Off', exact: true }).waitFor();
    await walk(page);
  } finally {
    await browser.close();
    await server.close();
  }
}

/** The knob's distance from each edge of the track, the track's size, and the box it sits with. */
const geometry = (control) => control.evaluate((input) => {
  const track = input.parentElement.querySelector('.track').getBoundingClientRect();
  const knob = input.parentElement.querySelector('.knob').getBoundingClientRect();
  const round = (value) => Math.round(value * 100) / 100;
  return {
    start: round(knob.left - track.left),
    end: round(track.right - knob.right),
    top: round(knob.top - track.top),
    bottom: round(track.bottom - knob.bottom),
    width: round(track.width),
    height: round(track.height),
  };
});

for (const dir of ['ltr', 'rtl']) {
  test(`chromium: ${dir} — the knob stands as far from the track's edge on every side, off and on`, { timeout: 2 * 60_000 }, async () => {
    await withStory({}, async (page) => {
      // The knob's travel eases (motion.state): read it once it has arrived. A busy spinner turns for
      // good, so only the transitions are waited for.
      const settled = () => page.waitForFunction(() => document.getAnimations().filter((each) => each instanceof CSSTransition).every((each) => each.playState !== 'running'));
      for (const name of ['Off', 'On']) {
        const control = page.getByRole('switch', { name, exact: true });
        await settled();
        const at = await geometry(control);
        // Off, the knob is at the line's start: in RTL at the right. The near side and the far side
        // are what differ; the near side must equal the top, and so must the far side's when on.
        const near = Math.min(at.start, at.end);
        assert.ok(Math.abs(near - at.top) <= 0.5 && Math.abs(at.top - at.bottom) <= 0.5,
          `${dir}, ${name}: the knob stands ${near} px from its near edge and ${at.top}/${at.bottom} px from the top/bottom`);
        const isAtEnd = dir === 'ltr' ? at.end < at.start : at.start < at.end;
        assert.equal(isAtEnd, name === 'On', `${dir}, ${name}: the knob is at the wrong end`);
      }
      const off = await geometry(page.getByRole('switch', { name: 'Off', exact: true }));
      const on = await geometry(page.getByRole('switch', { name: 'On', exact: true }));
      assert.equal(Math.min(off.start, off.end), Math.min(on.start, on.end), `${dir}: the inset off (${JSON.stringify(off)}) differs from on (${JSON.stringify(on)})`);
    }, `&dir=${dir}`);
  });
}

test('chromium: the track is as tall as a checkbox\'s box, and focus turns its own edge into the focus colour', { timeout: 2 * 60_000 }, async () => {
  await withStory({}, async (page) => {
    const track = await geometry(page.getByRole('switch', { name: 'A switch' }));
    const box = await page.getByRole('checkbox', { name: 'A box' }).evaluate((input) => input.parentElement.querySelector('.check-mark').getBoundingClientRect().height);
    assert.equal(track.height, Math.round(box * 100) / 100, `the track is ${track.height} px tall, the box ${box} px`);
    assert.ok(track.width > track.height * 1.5 && track.width < track.height * 2.1, `the track's proportion ${track.width}×${track.height} is not a switch's`);

    // Reached by the keyboard, as focus is made visible.
    await page.getByRole('switch', { name: 'On', exact: true }).focus();
    await page.keyboard.press('Shift+Tab');
    // The edge's colour eases (motion.state): read it once it has changed.
    await page.waitForFunction(() => document.getAnimations().filter((each) => each instanceof CSSTransition).every((each) => each.playState !== 'running'));
    const focused = await page.getByRole('switch', { name: 'Off', exact: true }).evaluate((input) => {
      const track = getComputedStyle(input.parentElement.querySelector('.track'));
      const ring = getComputedStyle(document.documentElement).getPropertyValue('--focus-ring').trim();
      const probe = document.createElement('i');
      probe.style.color = ring;
      document.body.append(probe);
      const colour = getComputedStyle(probe).color;
      probe.remove();
      return { edge: track.borderTopColor, width: parseFloat(track.borderTopWidth), inset: track.boxShadow, outline: track.outlineColor, offset: parseFloat(track.outlineOffset), ring: colour };
    });
    assert.equal(focused.edge, focused.ring, `focused, the track's edge is ${focused.edge}, not the focus colour ${focused.ring}`);
    assert.ok(focused.width + (focused.inset.includes('inset') ? 1 : 0) >= 2, `focused, the edge is not doubled to the ring's width: ${focused.width} ${focused.inset}`);
    assert.ok(focused.outline === 'rgba(0, 0, 0, 0)' || focused.offset <= 0, `focused, a ring still stands a gap outside the track: ${focused.outline} ${focused.offset}`);
  });
});

test('chromium: under a thumb the switch is a target a layout.target tall and wide, at the end of its row too', { timeout: 2 * 60_000 }, async () => {
  await withStory({ hasTouch: true, isMobile: true, viewport: { width: 390, height: 844 } }, async (page) => {
    for (const name of ['Off', 'At the end of its row']) {
      const target = await page.getByRole('switch', { name, exact: true }).evaluate((input) => ({
        width: input.getBoundingClientRect().width,
        height: input.getBoundingClientRect().height,
        want: parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--layout-target')),
      }));
      assert.ok(target.height >= target.want, `${name}: the switch's target is ${target.height} px tall under a thumb, not ${target.want}`);
      assert.ok(target.width >= target.want, `${name}: the switch's target is ${target.width} px wide under a thumb, not ${target.want}`);
    }
  });
});

test('chromium: reduced motion — the knob does not travel', { timeout: 2 * 60_000 }, async () => {
  await withStory({ reducedMotion: 'reduce' }, async (page) => {
    const duration = await page.getByRole('switch', { name: 'Off', exact: true }).evaluate((input) => getComputedStyle(input.parentElement.querySelector('.knob')).transitionDuration);
    assert.ok(duration.split(',').every((each) => parseFloat(each) <= 0.001), `the knob still travels for ${duration}`);
  });
});
