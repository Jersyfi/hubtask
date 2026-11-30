// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A board of 5,000 objects, 300 of them turned, stays smooth (UC-CNV-01 check 10): the canvas draws only
// what the view shows, so panning and zooming over the largest board a scene holds keeps its frames
// coming. Measured in a real browser, because the frame rate is the browser's: requestAnimationFrame
// counts the frames painted while the view is carried across the board.
//
// A measure, not a check of function: no CI job and no local gate runs it (ci-cd.md §3.1);
// `test:performance` does, from time to time and alone - beside other walks a page stalls for
// 100 ms and more, at 40 objects drawn as at 2,270. Even alone a machine stalls now and then, so
// each gesture is measured up to three times and judged by its best: a slow board fails all
// three, one stall only one.

import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';

import { sharedChromium } from './browser.mjs';

import { serve } from './serve.mjs';
import { HUB, signedIn, stub } from './fixture.mjs';

const DIST = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const served = await serve(DIST);
test.after(() => served.close());

const BOARD_ID = '01a0e2e0-0000-7000-8000-00000000b0a1';
const COLOURS = ['amber', 'lime', 'green', 'teal', 'blue', 'violet', 'magenta', 'red', 'orange', 'slate'];

/**
 * The largest board a scene holds: 5,000 objects in a grid, notes, shapes, text and connectors;
 * 300 of the notes, shapes and texts turned, as the build plan's Z2 measures rotation's cost.
 */
function largestBoard() {
  const elements = [];
  let turned = 0;
  for (let i = 0; i < 5000; i += 1) {
    const x = (i % 100) * 220;
    const y = Math.floor(i / 100) * 220;
    const kind = i % 10 === 9 && i > 0 ? 'CONNECTOR' : i % 3 === 0 ? 'SHAPE' : i % 3 === 1 ? 'STICKY' : 'TEXT';
    if (kind === 'CONNECTOR') {
      elements.push({ id: `e${i}`, kind, x, y, width: 0, height: 0, from: `e${i - 1}`, to: `e${i - 2}`, route: 'STRAIGHT', start: 'NONE', end: 'ARROW' });
    } else {
      elements.push({
        id: `e${i}`, kind, x, y, width: 160, height: 120, text: `Idea ${i}`,
        ...(kind === 'SHAPE' ? { shape: 'ROUNDED' } : {}), ...(kind === 'STICKY' ? { color_token: COLOURS[i % COLOURS.length] } : {}),
        ...(i % 15 === 1 && turned < 300 ? { rotation: [15, 30, 45, 90, 330][(turned += 1) % 5] } : {}),
      });
    }
  }
  return {
    id: BOARD_ID, hub_id: HUB.id, title: 'Big retro', element_count: elements.length, elements, writable: false, trashed_at: null,
    scene_bytes: JSON.stringify(elements).length, file_count: 0,
    created_by: HUB.id, created_at: '2026-10-30T09:00:00Z', updated_by: HUB.id, updated_at: '2026-10-30T09:00:00Z', version: 1,
  };
}

test('chromium: panning and zooming a board of 5,000 objects keeps its frames coming', async (t) => {
  const browser = await sharedChromium(t);
  const { page, context, failures } = await signedIn(browser, 1440, 900);
  t.after(() => context.close());
  const board = largestBoard();
  await context.unroute('**/api/v1/**');
  await context.route('**/api/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path.endsWith(`/whiteboards/${BOARD_ID}`)) return route.fulfill({ json: board });
    if (path.endsWith(`/whiteboards/${BOARD_ID}/comments`)) return route.fulfill({ json: { data: [] } });
    if (path.endsWith(`/hubs/${HUB.id}/whiteboards`)) return route.fulfill({ json: { data: [] } });
    return stub(route);
  });
  const opening = Date.now();
  await page.goto(`${served.origin}/whiteboards/${BOARD_ID}`);
  const canvas = page.getByRole('application');
  await canvas.locator('g.object').first().waitFor({ timeout: 20_000 });
  const opened = Date.now() - opening;
  t.diagnostic(`opened with its objects drawn in ${opened} ms`);
  assert.ok(opened < 3000, `the board took ${opened} ms to open`);
  await page.waitForTimeout(500);

  const box = await canvas.boundingBox();
  assert.ok(box, 'the canvas is drawn');
  const centre = { x: box.x + box.width / 2, y: box.y + box.height / 2 };

  /** The hand carries the view across the board by a drag with the space bar held (a drag alone draws a box, W-11). */
  async function drag() {
    await canvas.focus();
    await page.keyboard.down(' ');
    await page.mouse.move(centre.x, centre.y);
    await page.mouse.down();
    for (let step = 1; step <= 60; step += 1) await page.mouse.move(centre.x - step * 6, centre.y - step * 3);
    await page.mouse.up();
    await page.keyboard.up(' ');
  }
  /** The hand's drag, then the wheel moves the view. */
  async function dragAndWheel() {
    await drag();
    for (let step = 0; step < 10; step += 1) await page.mouse.wheel(0, step < 5 ? 120 : -120);
  }
  /** The frames painted while the gesture moves the view. */
  async function measured(gesture) {
    await page.evaluate(() => {
      const probe = { frames: [], running: true };
      const tick = (at) => {
        probe.frames.push(at);
        if (probe.running) requestAnimationFrame(tick);
      };
      requestAnimationFrame(tick);
      globalThis.__frames = probe;
    });
    await gesture();
    await page.waitForTimeout(300);
    const frames = await page.evaluate(() => {
      globalThis.__frames.running = false;
      return globalThis.__frames.frames;
    });
    const gaps = frames.slice(1).map((at, i) => at - frames[i]).sort((a, b) => a - b);
    return {
      frames: gaps.length,
      median: gaps[Math.floor(gaps.length / 2)] ?? Number.POSITIVE_INFINITY,
      worst: gaps[Math.floor(gaps.length * 0.95)] ?? Number.POSITIVE_INFINITY,
    };
  }
  const said = (name, drawn, m) =>
    t.diagnostic(`${name}, ${drawn} groups drawn: ${m.frames} frames, median ${m.median.toFixed(1)} ms (${(1000 / m.median).toFixed(0)} fps), 95th percentile ${m.worst.toFixed(1)} ms`);
  // Smooth is a frame at least every 20 ms in the middle of the gesture (50 fps), with no stall of
  // more than a tenth of a second in its slowest twentieth. Six frames at 60 Hz are that tenth, and
  // their timestamps jitter by a fraction of a millisecond either side of it.
  const STALL = 100 + 0.5;
  const smooth = (m, least) => m.frames >= least && m.median <= 1000 / 50 && m.worst <= STALL;
  /** The best of up to three measurements, each said. */
  async function best(name, drawn, least, gesture = dragAndWheel) {
    let chosen;
    for (let round = 1; round <= 3; round += 1) {
      const m = await measured(gesture);
      said(`${name} (${round})`, drawn, m);
      if (!chosen || m.worst < chosen.worst) chosen = m;
      if (smooth(m, least)) return m;
    }
    return chosen;
  }

  // The board opens showing everything it holds (user-experience.md §7.2); at its own size only
  // what the view shows is drawn. The view is brought to 100 % the way a person does, step by step.
  assert.match((await canvas.getAttribute('aria-label')) ?? '', /5,000 objects/u);
  const opensWhole = await canvas.locator('g').count();
  // Zoom in is a row of the zoom's menu in the view's corner (I-29).
  const zoomIn = async () => {
    await page.getByRole('button', { name: /^Zoom: / }).click();
    await page.getByRole('menu', { name: 'Zoom' }).getByRole('menuitem', { name: 'Zoom in' }).click();
  };
  for (let step = 0; step < 30 && Number.parseInt((await page.locator('.zoom').textContent()) ?? '0', 10) < 100; step += 1) await zoomIn();
  await page.mouse.move(centre.x, centre.y);
  await page.waitForTimeout(300);
  const near = await canvas.locator('g').count();
  assert.ok(near < opensWhole, 'the board did not open on everything it holds');
  assert.ok(near < 1000, `${near} groups are drawn at 100 %`);
  const close = await best('At 100 %', near, 20);
  assert.ok(close.frames >= 20, `only ${close.frames} frames were painted while the board moved`);
  assert.ok(close.median <= 1000 / 50, `the median frame took ${close.median.toFixed(1)} ms`);
  assert.ok(close.worst <= STALL, `the slowest frames took ${close.worst.toFixed(1)} ms`);

  // The drag alone, the notes keeping their shadow while the hand carries the view: at 100 % and
  // at the farthest step of the zoom's menu where notes are still lifted, the most shadows at once.
  const percent = async () => Number.parseInt((await page.locator('.zoom').textContent()) ?? '0', 10);
  async function dragLifted(name) {
    await page.mouse.move(centre.x, centre.y);
    const drawn = await canvas.locator('g').count();
    await canvas.focus();
    await page.keyboard.down(' ');
    await page.mouse.down();
    await page.mouse.move(centre.x - 30, centre.y - 15);
    const carried = await canvas.locator('g.sticky > path').first().evaluate((shape) => getComputedStyle(shape).filter);
    await page.mouse.up();
    await page.keyboard.up(' ');
    assert.match(carried, /drop-shadow/u, `${name}, a note is drawn with ${carried} while the view is carried`);
    const panned = await best(name, drawn, 20, drag);
    assert.ok(panned.frames >= 20, `${name}, only ${panned.frames} frames were painted while the drag carried the board`);
    assert.ok(panned.median <= 1000 / 50, `${name}, the median frame of the drag took ${panned.median.toFixed(1)} ms`);
    assert.ok(panned.worst <= STALL, `${name}, the slowest frames of the drag took ${panned.worst.toFixed(1)} ms`);
  }
  await dragLifted(`Dragged at ${await percent()} %`);
  const zoomOut = async () => {
    await page.getByRole('button', { name: /^Zoom: / }).click();
    await page.getByRole('menu', { name: 'Zoom' }).getByRole('menuitem', { name: 'Zoom out' }).click();
  };
  // Notes are flat below the zoom at which their default words, 14 px, are under 6 (§4.7): 43 %.
  for (let step = 0; step < 30 && await percent() > 50; step += 1) await zoomOut();
  await dragLifted(`Dragged at ${await percent()} %`);

  // The board zoomed out as far as the view goes: the most of it drawn at once, the worst a board of
  // 5,000 asks.
  await page.getByRole('button', { name: 'Show everything' }).click();
  await page.waitForTimeout(500);
  const whole = await canvas.locator('g').count();
  assert.ok(whole > near, 'showing everything draws more of the board');
  const far = await best('Zoomed out', whole, 10);
  assert.ok(far.frames >= 10, `only ${far.frames} frames were painted while the whole board moved`);
  assert.ok(far.median <= 1000 / 50, `the median frame zoomed out took ${far.median.toFixed(1)} ms`);
  assert.ok(far.worst <= STALL, `the slowest frames zoomed out took ${far.worst.toFixed(1)} ms`);
  assert.deepEqual(failures, []);
});
