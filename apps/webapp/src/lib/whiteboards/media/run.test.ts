// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { Placing, placeAll, uploadPages } from './run.ts';

const unhandled: unknown[] = [];
process.on('unhandledRejection', (reason) => unhandled.push(reason));

const wait = (ms: number) => new Promise<void>((done) => setTimeout(done, ms));

/** A run of four pages whose uploads take the given times and of which one may fail; it records what ran. */
function harness(options: { delays: readonly number[]; failing?: number; drawFailing?: number; drawMs?: number }) {
  const log = { drawn: [] as number[], started: [] as number[], active: 0, most: 0, afterStop: 0 };
  let stopped = false;
  const draw = async (n: number) => {
    if (stopped) log.afterStop += 1;
    await wait(options.drawMs ?? 1);
    if (n === options.drawFailing) throw new Error(`draw ${n}`);
    log.drawn.push(n);
    return { width: 100 + n, height: 200 };
  };
  const upload = (_: unknown, n: number, signal: AbortSignal) => new Promise<string>((done, refuse) => {
    if (stopped) log.afterStop += 1;
    log.started.push(n);
    log.active += 1;
    log.most = Math.max(log.most, log.active);
    const end = () => { log.active -= 1; };
    const timer = setTimeout(() => {
      end();
      signal.removeEventListener('abort', onAbort);
      if (n === options.failing) refuse(new Error(`upload ${n}`));
      else done(`media-${n}`);
    }, options.delays[n - 1] ?? 1);
    const onAbort = () => { clearTimeout(timer); end(); refuse(new Error('aborted')); };
    signal.addEventListener('abort', onAbort, { once: true });
  });
  return { log, draw, upload, stop: () => { stopped = true; } };
}

const timings: readonly (readonly number[])[] = [[1, 1, 1, 1], [30, 1, 1, 1], [1, 30, 1, 1], [1, 1, 30, 30], [30, 20, 10, 1]];

test('four pages all up: each in its place, two uploads at most at once', async () => {
  for (const delays of timings) {
    const h = harness({ delays });
    const outcome = await uploadPages(4, h.draw, h.upload, new AbortController().signal);
    assert.ok('done' in outcome);
    assert.deepEqual(outcome.done.map((p) => p.mediaId), ['media-1', 'media-2', 'media-3', 'media-4']);
    assert.equal(outcome.done[2]!.width, 103);
    assert.ok(h.log.most <= 2, `at most two at once, ${delays.join(',')}`);
    assert.equal(h.log.active, 0);
  }
  assert.deepEqual(unhandled, []);
});

test('a page whose upload fails: the act fails with that page\'s own error, the others are aborted, nothing runs on', async () => {
  for (let failing = 1; failing <= 4; failing += 1) {
    for (const delays of timings) {
      const h = harness({ delays, failing });
      const outcome = await uploadPages(4, h.draw, h.upload, new AbortController().signal);
      const said = `page ${failing} at ${delays.join(',')}`;
      assert.ok('failed' in outcome, said);
      assert.equal((outcome.failed as Error).message, `upload ${failing}`, said);
      assert.equal(h.log.active, 0, `every upload settled before the answer, ${said}`);
      h.stop();
      await wait(50);
      assert.equal(h.log.afterStop, 0, `nothing drawn or sent after the answer, ${said}`);
    }
  }
  assert.deepEqual(unhandled, []);
});

test('a page that cannot be drawn fails the act and aborts the uploads running', async () => {
  for (let drawFailing = 1; drawFailing <= 4; drawFailing += 1) {
    const h = harness({ delays: [40, 40, 40, 40], drawFailing });
    const outcome = await uploadPages(4, h.draw, h.upload, new AbortController().signal);
    assert.ok('failed' in outcome);
    assert.equal((outcome.failed as Error).message, `draw ${drawFailing}`);
    assert.deepEqual(h.log.started, Array.from({ length: drawFailing - 1 }, (_, i) => i + 1));
    assert.equal(h.log.active, 0);
  }
  assert.deepEqual(unhandled, []);
});

test('a cancel at any moment stops the drawing and the uploads, and the answer waits for them to settle', async () => {
  for (const at of [0, 1, 2, 3, 5, 8, 12, 20, 35, 60]) {
    for (const delays of timings) {
      const h = harness({ delays, drawMs: 2 });
      const controller = new AbortController();
      let isOver = false;
      const running = uploadPages(4, h.draw, h.upload, controller.signal).finally(() => { isOver = true; });
      await wait(at);
      const wasOver = isOver;
      controller.abort();
      h.stop();
      const outcome = await running;
      const said = `cancel at ${at} ms, ${delays.join(',')}`;
      // A run that answered before the cancel is the placing's to stop (placeAll).
      assert.ok(wasOver ? 'done' in outcome : 'cancelled' in outcome, said);
      assert.equal(h.log.active, 0, said);
      assert.equal(h.log.afterStop, 0, `nothing drawn or sent after the cancel, ${said}`);
    }
  }
  assert.deepEqual(unhandled, []);
});

test('a cancel before the start draws nothing; a failure after a cancel is no failure', async () => {
  const before = harness({ delays: [1, 1, 1, 1] });
  const gone = new AbortController();
  gone.abort();
  assert.deepEqual(await uploadPages(4, before.draw, before.upload, gone.signal), { cancelled: true });
  assert.deepEqual(before.log.drawn, []);

  const late = harness({ delays: [20, 20, 20, 20], failing: 1 });
  const controller = new AbortController();
  const running = uploadPages(4, late.draw, late.upload, controller.signal);
  await wait(5);
  controller.abort();
  assert.deepEqual(await running, { cancelled: true });
  assert.deepEqual(unhandled, []);
});

test('placing goes one after the other, stops at a cancel before the next, and says how many were placed', async () => {
  const placed: string[] = [];
  const place = async (id: string) => { await wait(2); placed.push(id); };
  assert.deepEqual(await placeAll(['a', 'b', 'c'], place, new AbortController().signal), { done: 3, placed: 3 });

  for (const after of [0, 1, 2, 3]) {
    placed.length = 0;
    const controller = new AbortController();
    const counting = async (id: string) => { await place(id); if (placed.length === after) controller.abort(); };
    if (after === 0) controller.abort();
    const outcome = await placeAll(['a', 'b', 'c'], counting, controller.signal);
    assert.ok('cancelled' in outcome, `cancel after ${after}`);
    assert.equal(outcome.placed, after);
    assert.equal(placed.length, after);
  }

  const refused = await placeAll(['a', 'b', 'c'], async (id) => { if (id === 'b') throw new Error('full'); }, new AbortController().signal);
  assert.ok('failed' in refused);
  assert.equal(refused.placed, 1);
});

test('a PDF of 50 pages whose 30th placing fails: placed again, the act starts at the 30th, so the board holds 50 files for 50 pages', async () => {
  const ids = Array.from({ length: 50 }, (_, i) => `page-${i + 1}`);
  // The server: a placing kept as long as the board, the same upload placed twice counted once.
  const held = new Set<string>();
  const sent: string[] = [];
  let isRefusing = true;
  const place = async (id: string) => {
    sent.push(id);
    if (id === 'page-30' && isRefusing) { isRefusing = false; throw new Error('rate limited'); }
    held.add(id);
  };
  const placing = new Placing(ids);
  const first = await placing.run(place, new AbortController().signal);
  assert.ok('failed' in first);
  assert.equal(placing.placed, 29);
  const again = await placing.run(place, new AbortController().signal);
  assert.ok('done' in again);
  assert.equal(placing.placed, 50);
  assert.equal(held.size, 50);
  // Nothing placed before the failure is sent again.
  assert.deepEqual(sent.slice(30), ids.slice(29));
  assert.equal(sent.filter((id) => id === 'page-1').length, 1);
  // Cancelled before its first placing, a run places nothing and keeps its count.
  const done = new Placing(ids);
  const gone = new AbortController();
  gone.abort();
  assert.ok('cancelled' in (await done.run(place, gone.signal)));
  assert.equal(done.placed, 0);
});
