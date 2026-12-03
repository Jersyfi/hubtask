// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A board's pictures load a few at a time, those in the view first; a failed one is read once
// more to learn why, rests by itself as the answer says or by a doubling rest to a minute, and
// never stops being tried while it is on the stage; what is gone or no picture shows as broken.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { FAILURES_BEFORE_BROKEN, LOADS_AT_ONCE, LONGEST_REST_MS, PictureQueue, restAfter, type Probe } from './pictures.ts';

function queueWith(answers: (id: string) => Probe | Promise<Probe>) {
  const clock = { now: 0 };
  const timers: { at: number; run: () => void }[] = [];
  const forgotten: string[] = [];
  let changes = 0;
  const probes: string[] = [];
  const queue = new PictureQueue({
    now: () => clock.now,
    after: (ms, run) => { timers.push({ at: clock.now + ms, run }); },
    probe: async (id) => { probes.push(id); return answers(id); },
    changed: () => { changes += 1; },
    forget: (url) => { forgotten.push(url); },
  });
  const advance = (ms: number) => {
    clock.now += ms;
    for (const timer of timers.filter((t) => t.at <= clock.now)) { timers.splice(timers.indexOf(timer), 1); timer.run(); }
  };
  const settle = () => new Promise((done) => setTimeout(done, 0));
  return { queue, clock, advance, settle, forgotten, probes, changes: () => changes };
}

const url = (id: string) => `https://media.test/${id}:content?token=t`;

test(`at most ${LOADS_AT_ONCE} load at once, and a loaded picture frees its place`, () => {
  const { queue } = queueWith(() => ({ kind: 'failed' }));
  const granted = ['a', 'b', 'c', 'd', 'e'].map((id) => queue.ask(id, url(id), true));
  assert.deepEqual(granted.map(Boolean), [true, true, true, true, false]);
  assert.equal(queue.inFlight, LOADS_AT_ONCE);
  queue.loaded('a');
  assert.equal(queue.ask('e', url('e'), true), url('e'));
  assert.equal(queue.ask('a', url('a'), true), url('a'), 'a drawn picture is drawn again at once');
});

test('a picture in the view loads before one beside it, and the order follows the view', () => {
  const { queue } = queueWith(() => ({ kind: 'failed' }));
  for (const id of ['a', 'b', 'c', 'd']) queue.ask(id, url(id), true);
  assert.equal(queue.ask('beside', url('beside'), false), undefined);
  assert.equal(queue.ask('seen', url('seen'), true), undefined);
  queue.loaded('a');
  assert.equal(queue.ask('beside', url('beside'), false), undefined, 'a place freed goes to the picture in the view');
  assert.equal(queue.ask('seen', url('seen'), true), url('seen'));
  // The view moves while every place is taken: each picture asks again with where it now stands.
  assert.equal(queue.ask('was-seen', url('was-seen'), true), undefined);
  queue.ask('was-seen', url('was-seen'), false);
  queue.ask('beside', url('beside'), true);
  queue.loaded('b');
  assert.equal(queue.ask('was-seen', url('was-seen'), false), undefined, 'what left the view waits behind');
  assert.equal(queue.ask('beside', url('beside'), true), url('beside'));
});

test('a refusal pauses every picture as long as the answer says, then one loads at a time until one is drawn', async () => {
  const { queue, advance, settle, probes } = queueWith(() => ({ kind: 'refused', retryAfterMs: 5000 }));
  for (const id of ['a', 'b', 'c', 'd']) queue.ask(id, url(id), true);
  queue.failed('a');
  await settle();
  assert.deepEqual(probes, ['a'], 'the failure is read once to learn why');
  assert.equal(queue.inFlight, 3, 'its place is free again');
  queue.loaded('b');
  assert.equal(queue.ask('e', url('e'), true), undefined, 'the budget every download shares is spent: nobody loads before its time');
  advance(5000);
  queue.loaded('c');
  queue.loaded('d');
  assert.equal(queue.ask('e', url('e'), true), url('e'));
  assert.equal(queue.ask('f', url('f'), true), url('f'), 'a picture drawn since the refusal opens the four places again');
  assert.equal(queue.isBroken('a'), false, 'a refusal is no broken picture');
});

test('while refusals go on, one picture is asked for at a time', async () => {
  const { queue, advance, settle } = queueWith(() => ({ kind: 'refused' }));
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await settle();
  advance(1000);
  assert.equal(queue.ask('b', url('b'), true), url('b'));
  assert.equal(queue.ask('c', url('c'), true), undefined);
  queue.loaded('b');
  assert.equal(queue.ask('c', url('c'), true), url('c'));
});

test('a refusal that names no time rests 1, 2, 4 … seconds, at most a minute, and the picture is never given up', async () => {
  assert.deepEqual([1, 2, 3, 6, 7, 30].map((n) => restAfter(n)), [1000, 2000, 4000, 32_000, LONGEST_REST_MS, LONGEST_REST_MS]);
  assert.equal(restAfter(1, 120_000), LONGEST_REST_MS);
  const { queue, advance, settle } = queueWith(() => ({ kind: 'refused' }));
  for (let n = 1; n <= 20; n += 1) {
    assert.equal(queue.ask('a', url('a'), true), url('a'), `try ${n}`);
    queue.failed('a');
    await settle();
    advance(restAfter(n));
  }
  assert.equal(queue.isBroken('a'), false);
  assert.equal(queue.ask('a', url('a'), true), url('a'), 'still tried after twenty refusals');
});

test('a picture that is gone is broken and asked no more until it leaves the stage and comes back', async () => {
  const { queue, advance, settle } = queueWith(() => ({ kind: 'gone' }));
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await settle();
  assert.equal(queue.isBroken('a'), true);
  advance(10 * LONGEST_REST_MS);
  assert.equal(queue.ask('a', url('a'), true), undefined);
  queue.left('a');
  assert.equal(queue.isBroken('a'), false);
  assert.equal(queue.ask('a', url('a'), true), url('a'), 'coming back tries at once');
});

test(`a server failing ${FAILURES_BEFORE_BROKEN} times in a row shows the broken state and is still tried after each rest`, async () => {
  const { queue, advance, settle } = queueWith(() => ({ kind: 'failed' }));
  for (let n = 1; n <= FAILURES_BEFORE_BROKEN; n += 1) {
    assert.equal(queue.isBroken('a'), false, `not broken before failure ${n}`);
    queue.ask('a', url('a'), true);
    queue.failed('a');
    await settle();
    advance(restAfter(n));
  }
  assert.equal(queue.isBroken('a'), true);
  assert.equal(queue.ask('a', url('a'), true), url('a'), 'tried again after its rest');
  queue.loaded('a');
  assert.equal(queue.isBroken('a'), false, 'drawn at last, it is whole again');
});

test('bytes the read brings are drawn from themselves; bytes that are no picture are broken and freed', async () => {
  const { queue, settle, forgotten } = queueWith(() => ({ kind: 'bytes', url: 'blob:a' }));
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await settle();
  assert.equal(queue.inFlight, 1, 'it keeps its place while it is drawn from the bytes');
  assert.equal(queue.ask('a', url('a'), true), 'blob:a');
  queue.failed('a');
  assert.equal(queue.isBroken('a'), true);
  assert.deepEqual(forgotten, ['blob:a']);
  assert.equal(queue.inFlight, 0);
});

test('leaving frees the place of the picture it names, and only that one', () => {
  const { queue } = queueWith(() => ({ kind: 'failed' }));
  for (const id of ['old', 'b', 'c', 'd']) queue.ask(id, url(id), true);
  // The object's file changed while its picture loaded: the old one leaves, the new one asks.
  queue.left('old');
  assert.equal(queue.inFlight, 3);
  assert.equal(queue.ask('new', url('new'), true), url('new'));
  queue.left('never-asked');
  assert.equal(queue.inFlight, 4, 'leaving an id that holds no place frees nobody else\'s');
});

test('a read that answers after the picture left is dropped and its bytes freed', async () => {
  let answer!: (probe: Probe) => void;
  const { queue, settle, forgotten } = queueWith(() => new Promise<Probe>((done) => (answer = done)));
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await settle();
  queue.left('a');
  answer({ kind: 'bytes', url: 'blob:late' });
  await settle();
  assert.deepEqual(forgotten, ['blob:late']);
  assert.equal(queue.inFlight, 0);
});

test('a picture frees the place of the file it loaded, read before its object names another', async () => {
  const { readFileSync } = await import('node:fs');
  const source = readFileSync(new URL('../stage/render/Picture.svelte', import.meta.url), 'utf8');
  assert.match(source, /\$effect\(\(\) => \{\s*const id = e\.media_id;\s*return \(\) => ctx\.coverLoaded\(id, 'left'\);\s*\}\);/u);
  assert.doesNotMatch(source, /=> \(\) => ctx\.coverLoaded\(e\.media_id/u, 'a cleanup that reads the object reads the next file\'s id');
});
