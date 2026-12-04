// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A board's pictures load a few at a time, those in the view first, each from an address read when
// its turn comes; a refusal pauses them all and lets one through the read per pause; any other
// failure is read once more to learn why, rests by itself, and is never given up while on the
// stage; what is gone or no picture shows as broken.

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { FAILURES_BEFORE_BROKEN, LOADS_AT_ONCE, LONGEST_REST_MS, PACED_BEFORE_TRIAL, PictureQueue, READ_PACE_MS, ReadPace, boardHolders, isPictureType, restAfter, type Probe } from './pictures.ts';

function queueWith(answers: (id: string) => Probe | Promise<Probe>) {
  const clock = { now: 0 };
  const timers: { at: number; run: () => void }[] = [];
  const forgotten: string[] = [];
  let changes = 0;
  const probes: string[] = [];
  const reads: string[] = [];
  const queue = new PictureQueue({
    now: () => clock.now,
    after: (ms, run) => { timers.push({ at: clock.now + ms, run }); },
    probe: async (id) => { probes.push(id); return answers(id); },
    read: (id) => { reads.push(id); },
    changed: () => { changes += 1; },
    forget: (url) => { forgotten.push(url); },
  });
  const advance = (ms: number) => {
    clock.now += ms;
    for (const timer of timers.filter((t) => t.at <= clock.now)) { timers.splice(timers.indexOf(timer), 1); timer.run(); }
  };
  const settle = () => new Promise((done) => setTimeout(done, 0));
  return { queue, clock, advance, settle, forgotten, probes, reads, changes: () => changes };
}

const url = (id: string) => `https://media.test/${id}:content?token=t`;

/** Fills every place with a picture element that loads, so the next one waits. */
const fill = (queue: PictureQueue, ids: string[]) => ids.map((id) => queue.ask(id, url(id), true));

test(`at most ${LOADS_AT_ONCE} load at once, and a loaded picture frees its place`, () => {
  const { queue } = queueWith(() => ({ kind: 'failed' }));
  const granted = fill(queue, ['a', 'b', 'c', 'd', 'e']);
  assert.deepEqual(granted.map(Boolean), [true, true, true, true, false]);
  assert.equal(queue.inFlight, LOADS_AT_ONCE);
  queue.loaded('a');
  assert.equal(queue.ask('e', url('e'), true), url('e'));
  assert.equal(queue.ask('a', url('a'), true), url('a'), 'a drawn picture is drawn again at once');
});

test('a pause whose timer runs a moment early by the clock still ends', async () => {
  const clock = { now: 0 };
  const timers: (() => void)[] = [];
  const probes: string[] = [];
  const queue: PictureQueue = new PictureQueue({
    now: () => clock.now,
    after: (_ms, run) => { timers.push(run); },
    probe: async (id) => { probes.push(id); return { kind: 'refused', retryAfterMs: 1000 }; },
    read: () => {},
    changed: () => { queue.ask('b', url('b'), true); },
    forget: () => {},
  });
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await new Promise((done) => setTimeout(done, 0));
  clock.now += 999;
  timers.shift()?.();
  assert.deepEqual(probes, ['a'], 'not yet');
  clock.now += 1;
  timers.shift()?.();
  assert.deepEqual(probes, ['a', 'b'], 'the pause ended: one loads');
});

test('a picture whose address is not known holds its place while its record is read', () => {
  const { queue, reads } = queueWith(() => ({ kind: 'failed' }));
  for (const id of ['a', 'b', 'c', 'd', 'e']) queue.ask(id, undefined, true);
  assert.deepEqual(reads, ['a', 'b', 'c', 'd'], 'only a picture given a place has its record read');
  assert.equal(queue.ask('a', undefined, true), undefined);
  assert.deepEqual(reads, ['a', 'b', 'c', 'd'], 'asking again reads nothing again');
  queue.arrived('a', url('a'));
  assert.equal(queue.ask('a', url('a'), true), url('a'), 'its address arrived: it loads');
  queue.arrived('b', undefined);
  assert.equal(queue.inFlight, 3, 'a record without an address frees the place');
  assert.equal(queue.ask('e', undefined, true), undefined);
  assert.deepEqual(reads, ['a', 'b', 'c', 'd', 'e']);
});

test('a drawn picture keeps the address it was drawn from, and takes no place when it comes back', () => {
  const { queue } = queueWith(() => ({ kind: 'failed' }));
  queue.ask('a', url('a'), true);
  queue.loaded('a');
  assert.equal(queue.ask('a', undefined, true), url('a'), 'its address expired: it is not loaded again');
  assert.equal(queue.ask('a', 'https://media.test/a:content?token=new', true), url('a'), 'a new address loads nothing again');
  queue.left('a');
  assert.equal(queue.ask('a', url('a'), true), url('a'), 'back on the stage it is drawn from the same address');
  assert.equal(queue.inFlight, 0, 'and holds no place, whose load event the browser may never send');
  queue.failed('a');
  assert.equal(queue.drawnFrom('a'), undefined, 'its element failed: the address no longer opens');
  assert.equal(queue.ask('a', undefined, true), undefined);
  assert.equal(queue.inFlight, 1, 'it asks again for a place and an address');
});

test('a picture in the view loads before one beside it, and the order follows the view', () => {
  const { queue } = queueWith(() => ({ kind: 'failed' }));
  fill(queue, ['a', 'b', 'c', 'd']);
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

test('a refusal pauses every picture as long as the answer says; then one loads through the read', async () => {
  const { queue, advance, settle, probes } = queueWith(() => ({ kind: 'refused', retryAfterMs: 5000 }));
  fill(queue, ['a', 'b', 'c', 'd']);
  queue.failed('a');
  await settle();
  assert.deepEqual(probes, ['a'], 'the first failure is read once to learn why');
  assert.equal(queue.inFlight, 3, 'its place is free again');
  queue.loaded('b');
  assert.equal(queue.ask('e', url('e'), true), undefined, 'the budget every download shares is spent: nobody loads before its time');
  advance(5000);
  queue.loaded('c');
  queue.loaded('d');
  assert.equal(queue.ask('e', url('e'), true), undefined, 'no picture element: it loads through the read');
  assert.equal(queue.ask('f', url('f'), true), undefined, 'one at a time');
  assert.deepEqual(probes, ['a', 'e']);
  assert.equal(queue.isBroken('a'), false, 'a refusal is no broken picture');
});

test('a picture element failing a moment after a refusal is taken for one: nothing more is asked', async () => {
  const { queue, settle, probes } = queueWith(() => ({ kind: 'refused' }));
  fill(queue, ['a', 'b', 'c', 'd']);
  queue.failed('a');
  await settle();
  for (const id of ['b', 'c', 'd']) queue.failed(id);
  await settle();
  assert.deepEqual(probes, ['a'], 'one read for four failures');
  assert.equal(queue.inFlight, 0);
  assert.equal(queue.ask('e', url('e'), true), undefined, 'paused');
});

test('while refusals go on, one request a pause, and the picture is never given up', async () => {
  assert.deepEqual([1, 2, 3, 6, 7, 30].map((n) => restAfter(n)), [1000, 2000, 4000, 32_000, LONGEST_REST_MS, LONGEST_REST_MS]);
  assert.equal(restAfter(1, 120_000), LONGEST_REST_MS);
  const { queue, advance, settle, probes } = queueWith(() => ({ kind: 'refused', retryAfterMs: 1000 }));
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await settle();
  for (let n = 1; n <= 20; n += 1) {
    assert.equal(queue.ask('a', url('a'), true), undefined, `paused before try ${n}`);
    advance(1000);
    queue.ask('a', url('a'), true);
    queue.ask('b', url('b'), true);
    await settle();
  }
  assert.equal(probes.length, 21, 'one read a pause, none beside it');
  assert.equal(queue.isBroken('a'), false);
});

test(`drawn through the read, one a pause; after ${PACED_BEFORE_TRIAL} the next is tried at once, and drawn opens the places`, async () => {
  let refuse = true;
  let made = 0;
  const { queue, advance, settle, probes } = queueWith(() => (refuse ? { kind: 'refused', retryAfterMs: 1000 } : { kind: 'bytes', url: `blob:${made += 1}` }));
  queue.ask('first', url('first'), true);
  queue.failed('first');
  await settle();
  refuse = false;
  const ids = Array.from({ length: 40 }, (_, i) => `p${i}`);
  const drawThrough = async () => {
    for (const id of ids) queue.ask(id, url(id), true);
    await settle();
    for (const id of ids) if (queue.ask(id, url(id), true)?.startsWith('blob:')) queue.loaded(id);
  };
  for (let n = 1; n < PACED_BEFORE_TRIAL; n += 1) {
    advance(1000);
    await drawThrough();
    await drawThrough();
    assert.equal(probes.length, 1 + n, `drawn ${n}: none more before the pause ends`);
  }
  advance(1000);
  await drawThrough();
  await drawThrough();
  assert.equal(probes.length, 2 + PACED_BEFORE_TRIAL, `after the ${PACED_BEFORE_TRIAL}th the next is tried at once`);
  const ready = ids.filter((id) => queue.drawnFrom(id) === undefined).slice(0, LOADS_AT_ONCE + 1).map((id) => queue.ask(id, url(id), true));
  assert.deepEqual(ready.map((each) => each === undefined), [false, false, false, false, true], 'drawn at once: four load as picture elements again');
});

test('refusals that name no time pause 1, 2, 4 … seconds; the first picture drawn after them paces the next by a second', async () => {
  let refuse = true;
  const { queue, advance, settle, probes } = queueWith(() => (refuse ? { kind: 'refused' } : { kind: 'bytes', url: 'blob:x' }));
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await settle();
  for (const [i, pause] of [1000, 2000, 4000].entries()) {
    advance(pause - 1);
    queue.ask('a', url('a'), true);
    assert.equal(probes.length, 1 + i, `paused ${pause} ms`);
    advance(1);
    queue.ask('a', url('a'), true);
    await settle();
  }
  refuse = false;
  advance(8000);
  queue.ask('a', url('a'), true);
  await settle();
  queue.loaded('a');
  advance(1000);
  queue.ask('b', url('b'), true);
  assert.equal(probes.length, 6, 'the next goes a second later, not after the last doubled pause');
});

test('a picture that is gone is broken and asked no more until it leaves the stage and comes back', async () => {
  const { queue, advance, settle, probes } = queueWith(() => ({ kind: 'gone' }));
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await settle();
  assert.equal(queue.isBroken('a'), true);
  advance(10 * LONGEST_REST_MS);
  assert.equal(queue.ask('a', url('a'), true), undefined);
  queue.left('a');
  assert.equal(queue.isBroken('a'), false);
  assert.equal(queue.ask('a', url('a'), true), undefined, 'its address is read, not given to a new element');
  await settle();
  assert.equal(probes.length, 2, 'coming back tries at once');
});

test(`a server failing ${FAILURES_BEFORE_BROKEN} times in a row shows the broken state and is still tried after each rest`, async () => {
  let asked = 0;
  const { queue, advance, settle } = queueWith(() => (++asked <= FAILURES_BEFORE_BROKEN ? { kind: 'failed' } : { kind: 'bytes', url: 'blob:a' }));
  // The element fails and the read says why; after each rest the address is read again.
  queue.ask('a', url('a'), true);
  queue.failed('a');
  for (let n = 1; n <= FAILURES_BEFORE_BROKEN; n += 1) {
    await settle();
    advance(restAfter(n));
    if (n < FAILURES_BEFORE_BROKEN) {
      assert.equal(queue.isBroken('a'), false, `not broken after failure ${n}`);
      assert.equal(queue.ask('a', url('a'), true), undefined);
    }
  }
  assert.equal(queue.isBroken('a'), true);
  assert.equal(queue.ask('a', url('a'), true), undefined, 'tried again after its rest');
  await settle();
  assert.equal(queue.ask('a', url('a'), true), 'blob:a');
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

test('a picture drawn from the bytes read keeps them when it leaves and comes back, until the board is left', async () => {
  const { queue, settle, forgotten, probes } = queueWith(() => ({ kind: 'bytes', url: 'blob:a' }));
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await settle();
  queue.loaded('a');
  // Two objects draw the same file: one leaves the stage, the other still draws its bytes.
  queue.left('a');
  assert.deepEqual(forgotten, [], 'nothing it was drawn from is freed while the board is open');
  assert.equal(queue.ask('a', url('a'), true), 'blob:a', 'back on the stage it is drawn from the same bytes');
  assert.equal(queue.inFlight, 0, 'and holds no place');
  assert.deepEqual(probes, ['a'], 'nor is it downloaded again');
  queue.clear();
  assert.deepEqual(forgotten, ['blob:a'], 'leaving the board frees them');
});

test('bytes read for a picture that left before it was drawn are drawn from when it comes back', async () => {
  const { queue, settle, forgotten, probes } = queueWith(() => ({ kind: 'bytes', url: 'blob:a' }));
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await settle();
  queue.left('a');
  assert.equal(queue.ask('a', url('a'), true), 'blob:a');
  queue.loaded('a');
  assert.equal(queue.drawnFrom('a'), 'blob:a');
  assert.deepEqual(probes, ['a']);
  assert.deepEqual(forgotten, []);
});

test('leaving frees the place of the picture it names, and only that one', () => {
  const { queue } = queueWith(() => ({ kind: 'failed' }));
  fill(queue, ['old', 'b', 'c', 'd']);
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

test('a read started before the picture left and came back is dropped, though its address is the same', async () => {
  const answers: ((probe: Probe) => void)[] = [];
  const { queue, settle, forgotten } = queueWith(() => new Promise<Probe>((done) => answers.push(done)));
  queue.ask('a', url('a'), true);
  queue.failed('a');
  await settle();
  queue.left('a');
  // Back on the stage, its address is read again rather than given to a new element (below).
  assert.equal(queue.ask('a', url('a'), true), undefined);
  await settle();
  assert.equal(answers.length, 2);
  answers[1]?.({ kind: 'bytes', url: 'blob:second' });
  await settle();
  answers[0]?.({ kind: 'bytes', url: 'blob:first' });
  await settle();
  assert.deepEqual(forgotten, ['blob:first'], 'the earlier read\'s bytes are freed');
  assert.equal(queue.ask('a', url('a'), true), 'blob:second', 'drawn from the read of its present place');
});

// A new element given an address an earlier element was given may be answered from what the
// browser holds, a refusal too, with no load or error event: its place was never freed, and in the
// careful mode after a refusal every picture of the board waited behind it.
test('an address given to a picture element before is read when the picture comes back, never given to a new element', async () => {
  const { queue, settle, probes } = queueWith(() => ({ kind: 'bytes', url: 'blob:fresh' }));
  assert.equal(queue.ask('a', url('a'), true), url('a'));
  queue.left('a');
  assert.equal(queue.ask('a', url('a'), true), undefined, 'not given to a new element');
  await settle();
  assert.deepEqual(probes, ['a']);
  assert.equal(queue.ask('a', url('a'), true), 'blob:fresh');
  queue.loaded('a');
  assert.equal(queue.inFlight, 0);
  // Its record read again to the same address: read too.
  queue.left('b');
  assert.equal(queue.ask('b', undefined, true), undefined);
  queue.arrived('b', url('b'));
  assert.equal(queue.ask('b', url('b'), true), url('b'), 'an address never given is given');
  queue.left('b');
  assert.equal(queue.ask('b', undefined, true), undefined);
  queue.arrived('b', url('b'));
  await settle();
  assert.deepEqual(probes, ['a', 'b']);
});

test('a picture frees the place of the file it loaded, read before its object names another', async () => {
  const { readFileSync } = await import('node:fs');
  const source = readFileSync(new URL('../stage/render/Picture.svelte', import.meta.url), 'utf8');
  assert.match(source, /\$effect\(\(\) => \{\s*const id = e\.media_id;\s*return \(\) => ctx\.coverLoaded\(id, 'left'\);\s*\}\);/u);
  assert.doesNotMatch(source, /=> \(\) => ctx\.coverLoaded\(e\.media_id/u, 'a cleanup that reads the object reads the next file\'s id');
});

test(`record reads go at once until one is refused, then wait its time and go one per ${READ_PACE_MS} ms`, () => {
  const pace = new ReadPace();
  assert.deepEqual([pace.wait(0), pace.wait(0), pace.wait(0)], [0, 0, 0]);
  pace.refused(0, 1, 1000);
  assert.deepEqual([pace.wait(0), pace.wait(0), pace.wait(500)], [1000, 1000 + READ_PACE_MS, 500 + 2 * READ_PACE_MS]);
  assert.equal(pace.wait(10_000), 0, 'a read long after the last waits nothing');
  assert.equal(pace.wait(10_000), READ_PACE_MS);
  pace.reset();
  assert.deepEqual([pace.wait(20_000), pace.wait(20_000)], [0, 0]);
});

test('what boards share is given up when the last board drawn is left, once', () => {
  let given = 0;
  const hold = boardHolders(() => { given += 1; });
  const stage = hold();
  const embedded = hold();
  embedded();
  assert.equal(given, 0, 'one leaving takes nothing another still draws');
  embedded();
  assert.equal(given, 0, 'leaving twice is leaving once');
  stage();
  assert.equal(given, 1);
  hold()();
  assert.equal(given, 2, 'a board drawn again is left again');
});

test('every board that draws pictures holds the queue while it is drawn, and nothing else gives it up', async () => {
  const { readFileSync } = await import('node:fs');
  const read = (path: string) => readFileSync(new URL(path, import.meta.url), 'utf8');
  for (const path of ['../stage/Stage.svelte', '../BoardView.svelte']) {
    assert.match(read(path), /onDestroy\(media\.openBoard\(\)\)/u, path);
  }
  const store = read('../../data/media.svelte.ts');
  assert.doesNotMatch(store, /^ {2}leaveBoard\(/mu, 'no board gives the queue up by itself');
});

test('reads started for a board end when it is left: a record on its way is read no more, a refused one asked no more', async () => {
  const { readFileSync } = await import('node:fs');
  const store = readFileSync(new URL('../../data/media.svelte.ts', import.meta.url), 'utf8');
  assert.match(store, /#left\(\): void \{[^}]*this\.#board \+= 1;/u, 'leaving starts a new board');
  assert.match(store, /const board = this\.#board;\s*\n\s*if \(attempt < HELD_READS\) setTimeout\(\(\) => \{ if \(board === this\.#board/u, 'a record on its way is read again only for the board that read it');
  assert.match(store, /if \(board !== this\.#board \|\| !this\.#asking\.has\(mediaId\)\) return;/u, 'a refused read is asked again only for the board that asked');
});

test('only the types a board\'s picture is stored as are drawn from bytes read', () => {
  for (const type of ['image/png', 'image/jpeg', 'image/gif', 'image/webp', 'image/svg+xml', 'image/svg+xml; charset=utf-8', 'IMAGE/PNG']) assert.equal(isPictureType(type), true, type);
  for (const type of ['text/html', 'application/octet-stream', '', 'image/heic', 'image/png-ish']) assert.equal(isPictureType(type), false, type);
});
