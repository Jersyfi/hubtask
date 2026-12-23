// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The engine, headless: a fake Transport and a clock that does not move (ADR-0033 §2).
//
// Nothing here renders anything, and that is the acceptance criterion rather than a convenience.
// The engine has to be exercisable without a browser because it is the first-party counterpart to
// `hubctl sync-conformance`, and a suite that needed a DOM could not be one.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { SyncEngine, matchesPath, type ResourceState } from '../src/SyncEngine.ts';
import { TransportError } from '../src/errors.ts';
import { FakeTransport, FixedClock } from './fakes.ts';

const ME = { path: '/accounts/me' };

/** Lets every scheduled microtask and timer run before the assertions read the result. */
async function settle(turns = 6): Promise<void> {
  for (let i = 0; i < turns; i += 1) await new Promise((resolve) => setTimeout(resolve, 0));
}

/** Collects every state a subscriber is told about, in order. */
function record<T>(engine: SyncEngine, path: string) {
  const seen: ResourceState<T>[] = [];
  const stop = engine.subscribe<T>({ path }, (state) => seen.push(state));
  return { seen, stop };
}

test('a subscriber is told idle, then loading, then ready', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1', locale: 'de' });
  const clock = new FixedClock();
  const engine = new SyncEngine({ transport, clock });

  const { seen } = record<{ id: string; locale: string }>(engine, ME.path);

  // Called at once with the current state, so a caller never has to ask what it missed.
  assert.deepEqual(seen[0], { status: 'idle' });
  assert.deepEqual(seen[1], { status: 'loading' });

  await engine.refresh(ME);

  const ready = seen.at(-1);
  assert.equal(ready?.status, 'ready');
  assert.deepEqual(ready?.status === 'ready' ? ready.data : undefined, { id: 'a1', locale: 'de' });
  // Stamped by the injected clock and not by the machine's, which is the whole reason it is a port.
  assert.equal(ready?.status === 'ready' ? ready.at : 0, clock.now());
});

test('a reload keeps what the reader has until the new answer arrives', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1', locale: 'de' });
  const engine = new SyncEngine({ transport });

  const { seen } = record<{ id: string; locale: string }>(engine, ME.path);
  await engine.refresh(ME);
  const before = seen.length;

  // A list torn down to its skeleton on every write is a list that drops the keyboard's focus:
  // the second read publishes nothing until it has something to say.
  transport.answer('/accounts/me', { id: 'a1', locale: 'fr' });
  await engine.refresh(ME);

  const after = seen.slice(before);
  assert.deepEqual(after.map((state) => state.status), ['ready']);
  assert.deepEqual(after[0]?.status === 'ready' ? after[0].data : undefined, { id: 'a1', locale: 'fr' });
});

test('a second subscriber is handed what the first already loaded', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1' });
  const engine = new SyncEngine({ transport });

  record(engine, ME.path);
  await engine.refresh(ME);

  const { seen } = record(engine, ME.path);
  assert.equal(seen[0]?.status, 'ready', 'the second subscriber started from idle and loaded again');
  // Two subscribers, and the resource was not fetched twice on subscribe.
  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 2);
});

test('a failure reaches the subscriber as a TransportError rather than as a throw', async () => {
  const transport = new FakeTransport().fail('/accounts/me',
    new TransportError('problem', { status: 403, code: 'access.insufficient_scope' }));
  const engine = new SyncEngine({ transport });

  const { seen } = record(engine, ME.path);
  await engine.refresh(ME);

  const failed = seen.at(-1);
  assert.equal(failed?.status, 'failed');
  const error = failed?.status === 'failed' ? failed.error : undefined;
  // The code, not a sentence: the renderer resolves it against the catalogue (ADR-0011).
  assert.equal(error?.code, 'access.insufficient_scope');
  assert.equal(error?.status, 403);
});

test('anything that is not a TransportError becomes one', async () => {
  // A caller has one shape to render. A failure that escaped as something else would be a failure
  // the UI cannot name.
  const transport = new FakeTransport().fail('/accounts/me', new Error('a wire came loose'));
  const engine = new SyncEngine({ transport });

  const { seen } = record(engine, ME.path);
  await engine.refresh(ME);

  const failed = seen.at(-1);
  assert.equal(failed?.status, 'failed');
  assert.ok(failed?.status === 'failed' && failed.error instanceof TransportError);
});

test('the bearer is asked for per call, never held', async () => {
  const transport = new FakeTransport().answer('/accounts/me', {});
  let token: string | undefined = 'first';
  const engine = new SyncEngine({ transport, token: () => token });

  await engine.refresh(ME);
  // A sign-out, then a sign-in as somebody else. A token copied at construction would still be
  // the first one - which is the bug this shape exists to prevent.
  token = 'second';
  await engine.refresh(ME);

  assert.equal(transport.calls[0]?.options.token, 'first');
  assert.equal(transport.calls[1]?.options.token, 'second');
});

test('every call carries a deadline', async () => {
  const transport = new FakeTransport().answer('/accounts/me', {});
  const engine = new SyncEngine({ transport });

  await engine.refresh(ME);
  await engine.mutate('POST', '/items', { title: 'x' });

  for (const call of transport.calls) {
    assert.ok(
      Number.isFinite(call.options.timeoutMs) && call.options.timeoutMs > 0,
      `${call.method} ${call.path} was made without a deadline`,
    );
  }
});

test('an idempotency key is passed through and never minted here', async () => {
  const transport = new FakeTransport().answer('/items', { id: 'i1' });
  const engine = new SyncEngine({ transport });

  await engine.mutate('POST', '/items', { title: 'x' }, { idempotencyKey: 'k-1' });
  await engine.mutate('POST', '/items', { title: 'y' });

  assert.equal(transport.calls[0]?.options.idempotencyKey, 'k-1');
  // Absent where the caller sent none: an intent is the caller's to delimit, and a key minted per
  // attempt would make a retry a second operation.
  assert.equal(transport.calls[1]?.options.idempotencyKey, undefined);
});

test('a write invalidates what was read', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1' }).answer('/items', {});
  const engine = new SyncEngine({ transport });

  await engine.refresh(ME);
  assert.equal(engine.peek(ME).status, 'ready');

  await engine.mutate('POST', '/items', {});
  assert.equal(engine.peek(ME).status, 'idle', 'a stale read survived a write');
});

test('a name covers a path as a prefix, exactly with $, and one segment at a time with *', () => {
  // The prefix, as it always was.
  assert.equal(matchesPath('/items', '/items:query'), true);
  assert.equal(matchesPath('/items', '/items/i-1/comments'), true);
  assert.equal(matchesPath('/containers/c-1', '/containers/c-1/labels'), true);
  assert.equal(matchesPath('/items', '/itemsets'), true, 'a prefix is a string prefix, not a segment');
  // `$`: the path itself, with or without its query string, and nothing under it.
  assert.equal(matchesPath('/items/i-1$', '/items/i-1'), true);
  assert.equal(matchesPath('/items/i-1$', '/items/i-1?expand=labels'), true);
  assert.equal(matchesPath('/items/i-1$', '/items/i-1/comments'), false);
  assert.equal(matchesPath('/items/i-1$', '/items/i-10'), false);
  assert.equal(matchesPath('/containers$', '/containers?type=HUB'), true);
  assert.equal(matchesPath('/containers$', '/containers/c-1'), false);
  // `*`: exactly one segment.
  assert.equal(matchesPath('/items/*/comments', '/items/i-1/comments'), true);
  assert.equal(matchesPath('/items/*/comments', '/items/i-1/comments?cursor=x'), true);
  assert.equal(matchesPath('/items/*/comments', '/items/i-1/reminders'), false);
  assert.equal(matchesPath('/items/*/comments', '/items/comments'), false);
  assert.equal(matchesPath('/items/*$', '/items/i-1?expand=labels'), true);
  assert.equal(matchesPath('/items/*$', '/items/i-1/activity'), false);
  assert.equal(matchesPath('/items/*$', '/items:query'), false);
});

test('a write re-reads only what it names, and what hangs under a named document stays', async () => {
  const transport = new FakeTransport()
    .answer('/items/i-1?expand=labels', { id: 'i-1' })
    .answer('/items/i-1/comments', { data: [] })
    .answer('/items:query', { data: [] })
    .answer('/items/i-1', { id: 'i-1' });
  const engine = new SyncEngine({ transport });
  engine.subscribe({ path: '/items/i-1?expand=labels' }, () => {});
  engine.subscribe({ path: '/items/i-1/comments' }, () => {});
  engine.subscribe({ path: '/items:query', body: { scope: {} } }, () => {});
  await settle();
  const before = transport.calls.length;

  await engine.mutate('PATCH', '/items/i-1', { title: 'x' }, { invalidates: ['/items/i-1$', '/items:query'] });
  await settle();
  const reads = transport.calls.slice(before).filter((call) => call.method !== 'PATCH').map((call) => call.path).sort();
  assert.deepEqual(reads, ['/items/i-1?expand=labels', '/items:query'], 'the thread was re-read for a title');
});

test('invalidations that arrive while a read is on its way become one read after it, not one each', async () => {
  const transport = new FakeTransport().answer('/items/i-1', { id: 'i-1', title: 'one' }).answer('/items', {});
  const engine = new SyncEngine({ transport });
  const { seen } = record<{ title: string }>(engine, '/items/i-1');
  await settle();
  assert.equal(transport.calls.filter((c) => c.path === '/items/i-1').length, 1);

  // The write answers, and three stream records for it land while the re-read is on its way.
  transport.hold('/items/i-1');
  await engine.mutate('PATCH', '/items', {}, { invalidates: ['/items/i-1$'] });
  await engine.mutate('PATCH', '/items', {}, { invalidates: ['/items/i-1$'] });
  await engine.mutate('PATCH', '/items', {}, { invalidates: ['/items/i-1$'] });
  await engine.mutate('PATCH', '/items', {}, { invalidates: ['/items/i-1$'] });
  assert.equal(transport.calls.filter((c) => c.path === '/items/i-1').length, 2, 'a second read went out while the first was in flight');
  transport.answer('/items/i-1', { id: 'i-1', title: 'two' });
  transport.release('/items/i-1');
  await settle();
  // One follow-up, because the read in flight may have been served before the change landed.
  assert.equal(transport.calls.filter((c) => c.path === '/items/i-1').length, 3, 'the four invalidations were not folded into one follow-up');
  const last = seen.at(-1);
  assert.equal(last?.status === 'ready' && last.data.title, 'two');
  // Quiet afterwards: nothing left marked stale.
  await settle();
  assert.equal(transport.calls.filter((c) => c.path === '/items/i-1').length, 3);
});

test('unsubscribing stops the listener and leaves the state', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1' });
  const engine = new SyncEngine({ transport });

  const { seen, stop } = record(engine, ME.path);
  await engine.refresh(ME);
  const before = seen.length;

  stop();
  await engine.refresh(ME);

  assert.equal(seen.length, before, 'a listener was called after it unsubscribed');
  // A component that unmounts and remounts finds what it had.
  assert.equal(engine.peek(ME).status, 'ready');
});

test('a refused credential is reported once, from wherever it was refused', async () => {
  // The engine is the only place that sees every 401. A client that noticed a dead token on one
  // screen and not on another would keep making requests with a credential it already knows about.
  const refused = new TransportError('problem', { status: 401, code: 'unauthenticated' });
  const transport = new FakeTransport().fail('/accounts/me', refused).fail('/items', refused);
  let refusals = 0;
  const engine = new SyncEngine({ transport, onUnauthorized: () => (refusals += 1) });

  await engine.refresh(ME);
  assert.equal(refusals, 1, 'a read that was refused');

  await assert.rejects(() => engine.mutate('POST', '/items', {}));
  assert.equal(refusals, 2, 'and a write, which never reaches a resource state');
});

test('a failure that is not a refusal says nothing about the credential', async () => {
  const transport = new FakeTransport().fail('/accounts/me', new TransportError('problem', { status: 500 }));
  let refusals = 0;
  const engine = new SyncEngine({ transport, onUnauthorized: () => (refusals += 1) });
  await engine.refresh(ME);
  assert.equal(refusals, 0);
});

test('reset forgets everything, which is what sign-out means', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1' });
  const engine = new SyncEngine({ transport });

  const { seen, stop } = record(engine, ME.path);
  await engine.refresh(ME);
  stop();

  engine.reset();
  assert.equal(engine.peek(ME).status, 'idle');
  assert.equal(seen.length > 0, true);
});

test('an expired access token is exchanged once and the request is retried', async () => {
  // What a person never sees: fifteen minutes pass, the next read is refused, the pair is
  // exchanged behind the screen, and the read succeeds.
  const refused = new TransportError('problem', { status: 401, code: 'unauthenticated' });
  const transport = new FakeTransport().failOnce('/accounts/me', refused).answer('/accounts/me', { id: 'a' });
  let exchanges = 0;
  let refusals = 0;
  const engine = new SyncEngine({
    transport,
    onUnauthorized: () => (refusals += 1),
    onRefresh: async () => {
      exchanges += 1;
      return true;
    },
  });

  const state = await engine.refresh<{ id: string }>(ME);

  assert.equal(state.status, 'ready');
  assert.equal(exchanges, 1, 'one exchange');
  assert.equal(refusals, 0, 'and the session did not end');
  assert.equal(transport.calls.length, 2, 'the refused call and its retry');
});

test('the retry after an exchange presents the new access token, not the one refused', async () => {
  // The exchange replaced the bearer; a retry that carried the refused one would be refused again,
  // and a second refusal ends the session - a reader signed out by the refresh meant to keep them in.
  const refused = new TransportError('problem', { status: 401, code: 'unauthenticated' });
  const transport = new FakeTransport().failOnce('/accounts/me', refused).answer('/accounts/me', { id: 'a' });
  let bearer = 'access-1';
  const engine = new SyncEngine({
    transport,
    token: () => bearer,
    onRefresh: async () => {
      bearer = 'access-2';
      return true;
    },
  });

  const state = await engine.refresh<{ id: string }>(ME);

  assert.equal(state.status, 'ready');
  assert.deepEqual(transport.calls.map((call) => call.options.token), ['access-1', 'access-2']);
});

test('ten concurrent refusals share one exchange', async () => {
  // Presenting a retired refresh token is theft as far as the server is concerned and costs the
  // whole family (security.md §5). Ten requests meeting one expired token must not present it ten
  // times.
  const refused = new TransportError('problem', { status: 401, code: 'unauthenticated' });
  const transport = new FakeTransport();
  const paths = Array.from({ length: 10 }, (_, index) => `/items/${index}`);
  for (const path of paths) transport.failOnce(path, refused).answer(path, { id: path });

  let exchanges = 0;
  const engine = new SyncEngine({
    transport,
    onRefresh: async () => {
      exchanges += 1;
      // The exchange is a request of its own, so it does not settle in the same microtask the
      // refusals arrive in - which is the situation the single-flight has to survive.
      await new Promise((resolve) => setTimeout(resolve, 5));
      return true;
    },
  });

  const states = await Promise.all(paths.map((path) => engine.refresh<{ id: string }>({ path })));

  assert.equal(exchanges, 1, 'one exchange for ten refusals');
  for (const state of states) assert.equal(state.status, 'ready');
});

test('a second refusal after a fresh credential ends the session', async () => {
  // Not an expiry: the account, the scope, or the session itself. Arguing past a server that has
  // answered twice is not a client's job.
  const refused = new TransportError('problem', { status: 401, code: 'unauthenticated' });
  const transport = new FakeTransport().fail('/accounts/me', refused);
  let exchanges = 0;
  let refusals = 0;
  const engine = new SyncEngine({
    transport,
    onUnauthorized: () => (refusals += 1),
    onRefresh: async () => {
      exchanges += 1;
      return true;
    },
  });

  await engine.refresh(ME);

  assert.equal(exchanges, 1, 'exchanged once');
  assert.equal(refusals, 1, 'and then gave up');
  assert.equal(transport.calls.length, 2, 'without a third attempt');
});

test('a refused exchange ends the session at once', async () => {
  const refused = new TransportError('problem', { status: 401, code: 'unauthenticated' });
  const transport = new FakeTransport().fail('/accounts/me', refused);
  let refusals = 0;
  const engine = new SyncEngine({
    transport,
    onUnauthorized: () => (refusals += 1),
    onRefresh: async () => false,
  });

  await engine.refresh(ME);

  assert.equal(refusals, 1);
  assert.equal(transport.calls.length, 1, 'nothing was retried with a credential nobody replaced');
});

test('an exchange that could not be made fails the call and keeps the session', async () => {
  // Shed for load or not reached: the refresh token was never spent, so nothing ended. The call
  // fails with what the exchange met, and the next refusal exchanges again.
  const refused = new TransportError('problem', { status: 401, code: 'unauthenticated' });
  const shed = new TransportError('problem', { status: 429, code: 'rate_limited' });
  const transport = new FakeTransport().failOnce('/accounts/me', refused).answer('/accounts/me', { id: 'a' });
  let exchanges = 0;
  let refusals = 0;
  const engine = new SyncEngine({
    transport,
    onUnauthorized: () => (refusals += 1),
    onRefresh: async () => {
      exchanges += 1;
      if (exchanges === 1) throw shed;
      return true;
    },
  });

  // Paced, so the shed exchange is told at once rather than asked again after a wait.
  const first = await engine.refresh<{ id: string }>(ME, { paced: true });
  assert.equal(first.status, 'failed');
  assert.equal(first.status === 'failed' ? (first.error as TransportError).status : undefined, 429);
  assert.equal(refusals, 0, 'the session ended on an exchange that never happened');

  transport.failOnce('/accounts/me', refused);
  const second = await engine.refresh<{ id: string }>(ME);
  assert.equal(second.status, 'ready');
  assert.equal(exchanges, 2);
  assert.equal(refusals, 0);
});

test('a permission refusal is not a session refusal', async () => {
  // A 403 is an answer, not an expiry. Exchanging on one would be a client asking for a better
  // answer to a question it already got right.
  const transport = new FakeTransport().fail('/accounts/me',
    new TransportError('problem', { status: 403, code: 'forbidden' }));
  let exchanges = 0;
  const engine = new SyncEngine({ transport, onRefresh: async () => (exchanges += 1) > 0 });

  await engine.refresh(ME);

  assert.equal(exchanges, 0);
});

const SELF = { path: '/meta/capabilities', revalidate: true } as const;

test('a revalidated read sends the held tag and keeps the held copy on a 304', async () => {
  const transport = new FakeTransport().answer(SELF.path, { version: '1' }, '"m1"');
  const clock = new FixedClock();
  const engine = new SyncEngine({ transport, clock });
  const seen: ResourceState<{ version: string }>[] = [];
  engine.subscribe<{ version: string }>(SELF, (state) => seen.push(state));
  await engine.refresh(SELF);
  const held = seen.at(-1);

  clock.advance(5_000);
  await engine.refresh(SELF);

  assert.equal(transport.calls[0]?.options.ifNoneMatch, undefined, 'the first read holds nothing to name');
  assert.equal(transport.calls.at(-1)?.options.ifNoneMatch, '"m1"');
  const ready = seen.at(-1);
  assert.equal(ready?.status, 'ready');
  if (ready?.status !== 'ready' || held?.status !== 'ready') return;
  assert.equal(ready.data, held.data, 'the copy held is the copy published');
  assert.equal(ready.at, clock.now());
  assert.equal(ready.source, 'server');
  assert.equal(ready.etag, '"m1"');
});

test('a read without the option names no tag', async () => {
  const transport = new FakeTransport().answer(ME.path, { id: 'a1' }, '"v1"');
  const engine = new SyncEngine({ transport });
  engine.subscribe(ME, () => {});
  await engine.refresh(ME);
  await engine.refresh(ME);

  assert.ok(transport.calls.every((call) => call.options.ifNoneMatch === undefined));
});

test('no tag is named after a reset: sign-out keeps no copy to revalidate', async () => {
  const transport = new FakeTransport().answer(SELF.path, { version: '1' }, '"m1"');
  const engine = new SyncEngine({ transport });
  engine.subscribe(SELF, () => {});
  await engine.refresh(SELF);

  await engine.reset();
  const seen: ResourceState<{ version: string }>[] = [];
  engine.subscribe<{ version: string }>(SELF, (state) => seen.push(state));
  await settle();

  assert.equal(transport.calls.at(-1)?.options.ifNoneMatch, undefined);
  const ready = seen.at(-1);
  assert.deepEqual(ready?.status === 'ready' ? ready.data : undefined, { version: '1' });
});

test('a 304 to a read that holds no copy is a failure, never an answer', async () => {
  const transport = new FakeTransport().answer(SELF.path, { version: '1' }, '"m1"').notModified(SELF.path);
  const engine = new SyncEngine({ transport });
  const seen: ResourceState<unknown>[] = [];
  engine.subscribe(SELF, (state) => seen.push(state));
  await settle();

  const last = seen.at(-1);
  assert.equal(last?.status, 'failed');
  assert.equal(last?.status === 'failed' ? last.error.status : undefined, 304);
});

// A read the limiter refused is asked again after the server's Retry-After while a screen listens;
// the waits are recorded rather than spent.
function limited(retryAfterMs?: number): TransportError {
  return new TransportError('problem', { status: 429, code: 'rate_limited', retryAfterMs });
}

function patient() {
  const waits: number[] = [];
  return { waits, wait: async (ms: number) => void waits.push(ms), random: () => 0.5 };
}

test('a read the limiter refused is asked again after Retry-After, and the screen sees no failure', async () => {
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(1_000), { id: 'a1' }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const { seen } = record<{ id: string }>(engine, ME.path);
  await settle();

  assert.deepEqual(seen.map((state) => state.status), ['idle', 'loading', 'ready']);
  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 2);
  // The server's second, spread above it by the injected number.
  assert.deepEqual(waits, [1_500]);
});

test('a refusal without Retry-After waits a second at least', async () => {
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(), limited(200), { id: 'a1' }]);
  const { waits, wait } = patient();
  const engine = new SyncEngine({ transport, wait, random: () => 0 });

  record(engine, ME.path);
  await settle();

  assert.deepEqual(waits, [1_000, 1_000]);
});

test('a refusal naming a wait of five seconds is still asked again', async () => {
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(5_000), { id: 'a1' }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const { seen } = record(engine, ME.path);
  await settle();

  assert.deepEqual(waits, [7_500]);
  assert.equal(seen.at(-1)?.status, 'ready');
});

test('a refusal naming a longer wait fails at once, so the screen can say the time', async () => {
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(5_001), { id: 'a1' }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const { seen } = record(engine, ME.path);
  await settle();

  assert.deepEqual(waits, []);
  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 1);
  assert.deepEqual(seen.map((state) => state.status), ['idle', 'loading', 'failed']);
  const failed = seen.at(-1);
  assert.equal(failed?.status === 'failed' ? failed.error.retryAfterMs : undefined, 5_001);
});

test('six refusals in a row fail the read with the refusal', async () => {
  const transport = new FakeTransport().fail('/accounts/me', limited(1_000));
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const { seen } = record(engine, ME.path);
  await settle(20);

  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 6);
  assert.equal(waits.length, 5);
  assert.deepEqual(seen.map((state) => state.status), ['idle', 'loading', 'failed']);
  const failed = seen.at(-1);
  assert.equal(failed?.status === 'failed' ? failed.error.status : undefined, 429);
});

test('a refused read nobody listens to any more is not asked again', async () => {
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(1_000), { id: 'a1' }]);
  let stop = () => {};
  const engine = new SyncEngine({
    transport,
    random: () => 0,
    // The screen closes during the wait.
    wait: async () => stop(),
  });

  stop = record(engine, ME.path).stop;
  await settle();

  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 1);
});

test('a refused read whose screen closed during the wait is left for the next screen to ask', async () => {
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(1_000), { id: 'a1' }]);
  let stop = () => {};
  const engine = new SyncEngine({ transport, random: () => 0, wait: async () => stop() });

  stop = record(engine, ME.path).stop;
  await settle();

  // Not the refusal: a screen opened later would show it without asking.
  assert.equal(engine.peek(ME).status, 'idle');

  const { seen } = record<{ id: string }>(engine, ME.path);
  await settle();

  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 2);
  assert.deepEqual(seen.map((state) => state.status), ['idle', 'loading', 'ready']);
});

test('a refused reload whose screen closed during the wait keeps the data and is asked by the next screen', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1', locale: 'de' });
  let stop = () => {};
  let closes = false;
  const engine = new SyncEngine({ transport, random: () => 0, wait: async () => void (closes && stop()) });

  stop = record(engine, ME.path).stop;
  await settle();
  transport.answerEach('/accounts/me', [limited(1_000), { id: 'a1', locale: 'fr' }]);
  closes = true;
  // A reload nobody awaits: what a change naming the path starts.
  engine.landed([ME.path]);
  await settle();

  const kept = engine.peek<{ locale: string }>(ME);
  assert.equal(kept.status === 'ready' ? kept.data.locale : undefined, 'de');
  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 2);

  const { seen } = record<{ id: string; locale: string }>(engine, ME.path);
  await settle();

  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 3);
  const last = seen.at(-1);
  assert.equal(last?.status === 'ready' ? last.data.locale : undefined, 'fr');
});

test('a refused read its caller awaits is asked again, as a screen\'s is', async () => {
  // A one-off refresh with no screen still has somebody waiting for it: the caller.
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(1_000), { id: 'a1' }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const state = await engine.refresh(ME);

  assert.equal(state.status, 'ready');
  assert.deepEqual(waits, [1_500]);
  assert.equal(transport.calls.length, 2);
});

test('a refused read whose caller paces itself is answered at once', async () => {
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(1_000), { id: 'a1' }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const state = await engine.refresh(ME, { paced: true });

  assert.equal(state.status, 'failed');
  assert.deepEqual(waits, []);
  assert.equal(transport.calls.length, 1);
});

test('once an awaited refresh is answered, a later refusal nobody listens to is answered at once', async () => {
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(1_000), { id: 'a1' }, limited(1_000), { id: 'a2' }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });
  assert.equal((await engine.refresh(ME)).status, 'ready');

  const later = await engine.refresh(ME, { paced: true });

  assert.equal(later.status, 'failed', 'the first caller still counted as awaiting the read');
  assert.deepEqual(waits, [1_500]);
  assert.equal(transport.calls.length, 3);
});

test('a refusal naming a longer wait that nobody shows is kept for the next screen, not asked at once', async () => {
  // The server named more than the engine waits by itself: the next screen says the time instead
  // of asking again before it.
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(30_000), { id: 'a1' }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const state = await engine.refresh(ME);
  assert.equal(state.status, 'failed');

  const { seen } = record(engine, ME.path);
  await settle();

  assert.deepEqual(waits, []);
  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 1);
  const last = seen.at(-1);
  assert.equal(last?.status === 'failed' ? last.error.retryAfterMs : undefined, 30_000);
});

test('a screen that opens on a refusal nobody saw is handed loading, never the refusal, while the read is asked again', async () => {
  const transport = new FakeTransport().answerEach(ME.path, [limited(1_000), limited(1_000), limited(1_000), { id: 'a1' }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const paced = await engine.refresh(ME, { paced: true });
  assert.equal(paced.status, 'failed');

  const { seen } = record<{ id: string }>(engine, ME.path);
  await settle();

  assert.equal(seen[0]?.status, 'loading', 'the screen was handed the refusal nobody saw');
  assert.ok(!seen.some((state) => state.status === 'failed'), 'the screen was shown a refusal being asked again');
  assert.equal(seen.at(-1)?.status, 'ready');
  assert.equal(waits.length, 2);
});

test('a refused reload keeps the data on screen until the answer', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1', locale: 'de' });
  const { wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const { seen } = record<{ id: string; locale: string }>(engine, ME.path);
  await settle();
  const before = seen.length;

  transport.answerEach('/accounts/me', [limited(1_000), { id: 'a1', locale: 'fr' }]);
  await engine.refresh(ME);

  const after = seen.slice(before);
  assert.deepEqual(after.map((state) => state.status), ['ready']);
  assert.deepEqual(after[0]?.status === 'ready' ? after[0].data : undefined, { id: 'a1', locale: 'fr' });
});

test('a failure other than the limiter\'s reaches the screen in the same turn', async () => {
  // Nothing waits before a refusal the server answered is published, as the limiter's wait does.
  const transport = new FakeTransport().fail('/accounts/me', new TransportError('problem', { status: 404, code: 'not_found' }));
  const engine = new SyncEngine({ transport });
  const seen: string[] = [];
  let soon: string[] | undefined;
  engine.subscribe(ME, (state) => {
    seen.push(state.status);
    // The next timer: a wait of any length comes after it.
    if (state.status === 'loading') setTimeout(() => void (soon = [...seen]), 0);
  });
  await settle();

  assert.deepEqual(soon, ['idle', 'loading', 'failed']);
});

test('a refusal that lands after its screen closed fails the read and is asked by the next screen', async () => {
  const transport = new FakeTransport().answerEach('/accounts/me', [limited(1_000), { id: 'a1' }]).hold('/accounts/me');
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const { stop } = record(engine, ME.path);
  await settle();
  stop();
  transport.release('/accounts/me');
  await settle();

  assert.equal(engine.peek(ME).status, 'failed');
  assert.deepEqual(waits, []);
  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 1);

  const { seen } = record<{ id: string }>(engine, ME.path);
  await settle();

  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 2);
  assert.equal(seen.at(-1)?.status, 'ready');
});

test('only the limiter\'s refusal is asked again, not a permission', async () => {
  const transport = new FakeTransport().fail('/accounts/me', new TransportError('problem', { status: 403, code: 'forbidden' }));
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  const { seen } = record(engine, ME.path);
  await settle();

  assert.equal(seen.at(-1)?.status, 'failed');
  assert.deepEqual(waits, []);
  assert.equal(transport.calls.length, 1);
});

test('a read refused five times whose screen closed before the sixth answer is shown failed by the next screen, which asks nothing', async () => {
  const transport = new FakeTransport().fail('/accounts/me', limited(1_000));
  let waited = 0;
  const engine = new SyncEngine({
    transport,
    random: () => 0,
    // After the fifth wait the sixth answer is held, so the screen closes while it is on its way.
    wait: async () => void ((waited += 1) === 5 && transport.hold('/accounts/me')),
  });

  const { stop } = record(engine, ME.path);
  await settle(20);
  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 6);
  stop();
  transport.release('/accounts/me');
  await settle();

  const { seen } = record(engine, ME.path);
  await settle();

  assert.deepEqual(seen.map((state) => state.status), ['failed']);
  assert.equal(transport.calls.filter((c) => c.path === '/accounts/me').length, 6, 'the next screen asked again');
});

// A read sent as a POST (a search, a preview, an evaluation) is declared one, and asked again by
// the rule of a read; anything else sent through `mutate` is a write, sent again only after the
// limiter's own refusal (below).
const SEARCH = '/search:all';

test('a declared read the limiter refused is asked again after Retry-After and answered, and makes nothing stale', async () => {
  const transport = new FakeTransport().answer(ME.path, { id: 'a1' }).answerEach(SEARCH, [limited(1_000), { data: ['found'] }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });
  record(engine, ME.path);
  await settle();

  const answer = await engine.mutate<{ data: string[] }>('POST', SEARCH, { q: 'x' }, { read: true });
  await settle();

  assert.deepEqual(answer, { data: ['found'] });
  assert.deepEqual(waits, [1_500]);
  assert.equal(transport.calls.filter((c) => c.path === SEARCH).length, 2);
  assert.equal(transport.calls.filter((c) => c.path === ME.path).length, 1, 'a read made the screen read again');
});

test('six refusals of a declared read fail it with the refusal', async () => {
  const transport = new FakeTransport().fail(SEARCH, limited(1_000));
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  await assert.rejects(engine.mutate('POST', SEARCH, { q: 'x' }, { read: true }), (error: TransportError) => error.status === 429);

  assert.equal(transport.calls.filter((c) => c.path === SEARCH).length, 6);
  assert.equal(waits.length, 5);
});

test('a declared read refused with a wait longer than the engine\'s fails at once', async () => {
  const transport = new FakeTransport().answerEach(SEARCH, [limited(5_001), { data: [] }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  await assert.rejects(engine.mutate('POST', SEARCH, { q: 'x' }, { read: true }), (error: TransportError) => error.retryAfterMs === 5_001);

  assert.deepEqual(waits, []);
  assert.equal(transport.calls.length, 1);
});

test('only a POST is taken as a declared read: any other method is refused before it is sent', async () => {
  const transport = new FakeTransport().answer(SEARCH, { data: [] });
  const engine = new SyncEngine({ transport, wait: async () => {}, random: () => 0 });

  for (const method of ['PATCH', 'PUT', 'DELETE'] as const) {
    await assert.rejects(engine.mutate(method, SEARCH, {}, { read: true }), TypeError, method);
  }
  assert.equal(transport.calls.length, 0);
});

test('a declared read refused with a 503 is thrown at once, with no wait', async () => {
  const unavailable = new TransportError('problem', { status: 503, code: 'route.unavailable' });
  const transport = new FakeTransport().answerEach(SEARCH, [unavailable, { data: [] }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, wait, random });

  await assert.rejects(engine.mutate('POST', SEARCH, { q: 'x' }, { read: true }), (error: TransportError) => error.status === 503);

  assert.deepEqual(waits, []);
  assert.equal(transport.calls.length, 1);
});

test('a declared read its caller stopped during the wait is not asked again', async () => {
  const transport = new FakeTransport().answerEach(SEARCH, [limited(1_000), { data: [] }]);
  const stopped = new AbortController();
  const engine = new SyncEngine({ transport, random: () => 0, wait: async () => stopped.abort() });

  // Stopped, as a request its caller stopped ends: not with the refusal before the stop.
  await assert.rejects(engine.mutate('POST', SEARCH, { q: 'x' }, { read: true, signal: stopped.signal }), (error: TransportError) => error.kind === 'timeout');

  assert.equal(transport.calls.length, 1);
});

test('a declared read stopped during the wait ends at once, not when the wait is over', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().answerEach(SEARCH, [limited(5_000), { data: [] }]);
  const stopped = new AbortController();
  let waiting = 0;
  // A wait that does not end by itself: only the stop can end the read.
  const engine = new SyncEngine({ transport, random: () => 0.999, wait: () => new Promise(() => void (waiting += 1)) });

  const asked = engine.mutate('POST', SEARCH, { q: 'x' }, { read: true, signal: stopped.signal });
  await settle();
  assert.equal(waiting, 1);
  stopped.abort();

  await assert.rejects(asked, (error: TransportError) => error instanceof TransportError && error.kind === 'timeout');
  assert.equal(transport.calls.length, 1);
});

// A write is sent again only after the limiter refused a signed-in caller's budget: the server
// answers that refusal before anything reads or stores the request (D-41).
const BEARER = 'access-1';
const KEY = '0192f000-0000-7000-8000-00000000a001';

/** The limiter's own refusal, as `Limited` answers it: its code and the level that refused. */
function limiter(retryAfterMs = 1_000, level = 'credential'): TransportError {
  return new TransportError('problem', {
    status: 429, code: 'rate_limited', detailCode: 'access.rate_limit_exceeded', params: { level }, retryAfterMs,
  });
}

test('a write refused with a 429 that is not the limiter\'s is thrown at once, though it is a POST like a declared read', async () => {
  const transport = new FakeTransport().answerEach('/items:duplicates', [limited(1_000), { items: [] }]);
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, token: () => BEARER, wait, random });

  await assert.rejects(engine.mutate('POST', '/items:duplicates', { title: 'x' }, { invalidates: [] }), (error: TransportError) => error.status === 429);

  assert.deepEqual(waits, []);
  assert.equal(transport.calls.length, 1);
});

test('a write the limiter refused is sent again unchanged - its body, key and version - and answered', async () => {
  const transport = new FakeTransport().failOnce('/items/i1', limiter()).answer('/items/i1', { id: 'i1', version: 4 });
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, token: () => BEARER, wait, random });

  const answer = await engine.mutate('PATCH', '/items/i1', { title: 'Renamed' }, { idempotencyKey: KEY, ifMatch: '"3"' });

  assert.deepEqual(answer, { id: 'i1', version: 4 });
  assert.deepEqual(waits, [1_500]);
  assert.deepEqual(
    transport.calls.map((c) => [c.method, c.path, JSON.stringify(c.body), c.options.idempotencyKey, c.options.ifMatch]),
    [['PATCH', '/items/i1', '{"title":"Renamed"}', KEY, '"3"'], ['PATCH', '/items/i1', '{"title":"Renamed"}', KEY, '"3"']],
  );
});

test('every level of a signed-in caller\'s budget is sent again: the token, its ceiling and the workspace', async () => {
  for (const level of ['credential', 'token', 'tenant']) {
    const transport = new FakeTransport().failOnce('/items', limiter(1_000, level)).answer('/items', { id: 'i1' });
    const engine = new SyncEngine({ transport, token: () => BEARER, wait: async () => {}, random: () => 0 });

    assert.deepEqual(await engine.mutate('POST', '/items', { title: 'x' }), { id: 'i1' }, level);
    assert.equal(transport.calls.length, 2, level);
  }
});

test('a 429 a use case answered is thrown at once, whatever wait it names', async () => {
  const own = ['auth.sign_in_locked', 'accounts.address_requested_recently', 'public_forms.requester_limit', 'backup.download_window', 'agents.budget_spent'];
  for (const code of own) {
    // With a bearer and a signed-in caller's level, so that only the code decides.
    const refused = new TransportError('problem', { status: 429, code: 'rate_limited', detailCode: code, params: { level: 'credential' }, retryAfterMs: 1_000 });
    const transport = new FakeTransport().failOnce('/act', refused).answer('/act', {});
    const { waits, wait, random } = patient();
    const engine = new SyncEngine({ transport, token: () => BEARER, wait, random });

    await assert.rejects(engine.mutate('POST', '/act', {}), (error: TransportError) => error.detailCode === code);

    assert.deepEqual(waits, [], code);
    assert.equal(transport.calls.length, 1, code);
  }
});

test('the sign-in\'s limit, and the limiter\'s refusal of a request without a bearer, are thrown at once', async () => {
  // The sign-in's own bucket, and the address's, which counts a sign-in, a reset or a public form.
  for (const [level, token] of [['auth', undefined], ['credential', undefined], ['public_form', undefined]] as const) {
    const transport = new FakeTransport().failOnce('/auth/sessions', limiter(1_000, level)).answer('/auth/sessions', {});
    const { waits, wait, random } = patient();
    const engine = new SyncEngine({ transport, token: () => token, wait, random });

    await assert.rejects(engine.mutate('POST', '/auth/sessions', { identifier: 'a' }), (error: TransportError) => error.params?.level === level);

    assert.deepEqual(waits, [], level);
    assert.equal(transport.calls.length, 1, level);
  }
});

test('the limiter\'s refusal at an anonymous level is thrown at once, though the request carried a bearer', async () => {
  for (const level of ['auth', 'public_form', 'public_network']) {
    const transport = new FakeTransport().failOnce('/items', limiter(1_000, level)).answer('/items', {});
    const { waits, wait, random } = patient();
    const engine = new SyncEngine({ transport, token: () => BEARER, wait, random });

    await assert.rejects(engine.mutate('POST', '/items', {}), (error: TransportError) => error.params?.level === level);

    assert.deepEqual(waits, [], level);
    assert.equal(transport.calls.length, 1, level);
  }
});

test('a write refused with a 503 is thrown at once, with no wait', async () => {
  const shed = new TransportError('problem', { status: 503, code: 'unavailable', detailCode: 'capacity.shed', retryAfterMs: 1_000 });
  const transport = new FakeTransport().failOnce('/items', shed).answer('/items', {});
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, token: () => BEARER, wait, random });

  await assert.rejects(engine.mutate('POST', '/items', {}), (error: TransportError) => error.status === 503);

  assert.deepEqual(waits, []);
  assert.equal(transport.calls.length, 1);
});

test('a write the limiter refused with a wait longer than 5 s is thrown at once', async () => {
  const transport = new FakeTransport().failOnce('/items', limiter(5_001)).answer('/items', {});
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, token: () => BEARER, wait, random });

  await assert.rejects(engine.mutate('POST', '/items', {}), (error: TransportError) => error.retryAfterMs === 5_001);

  assert.deepEqual(waits, []);
  assert.equal(transport.calls.length, 1);
});

test('six refusals of a write in a row are thrown with the refusal, after five waits', async () => {
  const transport = new FakeTransport().fail('/items', limiter());
  const { waits, wait, random } = patient();
  const engine = new SyncEngine({ transport, token: () => BEARER, wait, random });

  await assert.rejects(engine.mutate('POST', '/items', {}, { idempotencyKey: KEY }), (error: TransportError) => error.detailCode === 'access.rate_limit_exceeded');

  assert.equal(transport.calls.length, 6);
  assert.deepEqual(waits, [1_500, 1_500, 1_500, 1_500, 1_500]);
  assert.ok(transport.calls.every((c) => c.options.idempotencyKey === KEY));
});

test('writes made while an earlier one waits are sent after it, in the order they were made', async () => {
  const transport = new FakeTransport().failOnce('/whiteboards/b', limiter()).answer('/whiteboards/b', {});
  let release = () => {};
  const held = new Promise<void>((resolve) => { release = resolve; });
  const engine = new SyncEngine({ transport, token: () => BEARER, wait: () => held, random: () => 0 });
  const scenes = () => transport.calls.map((c) => (c.body as { scene: string }).scene);

  const older = engine.mutate('PATCH', '/whiteboards/b', { scene: 'older' });
  await settle();
  const newer = engine.mutate('PATCH', '/whiteboards/b', { scene: 'newer' });
  const newest = engine.mutate('PATCH', '/whiteboards/b', { scene: 'newest' });
  await settle();
  assert.deepEqual(scenes(), ['older'], 'a later write overtook the one that waits');

  release();
  await Promise.all([older, newer, newest]);
  assert.deepEqual(scenes(), ['older', 'older', 'newer', 'newest']);

  // Once nothing waits, a write goes out at once again.
  transport.hold('/whiteboards/b');
  void engine.mutate('PATCH', '/whiteboards/b', { scene: 'later' });
  await settle();
  assert.deepEqual(scenes().at(-1), 'later');
  transport.release('/whiteboards/b');
});

test('a write stopped during its wait ends at once, and is not sent again', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().failOnce('/items', limiter(5_000)).answer('/items', {});
  const stopped = new AbortController();
  // A wait that does not end by itself: only the stop can end the write.
  const engine = new SyncEngine({ transport, token: () => BEARER, wait: () => new Promise(() => {}), random: () => 0.999 });

  const write = engine.mutate('POST', '/items', {}, { signal: stopped.signal });
  await settle();
  stopped.abort();

  await assert.rejects(write, (error: TransportError) => error instanceof TransportError && error.kind === 'timeout');
  assert.equal(transport.calls.length, 1);
});

test('a write stopped while it waits behind another ends at once; the one after it still waits its turn', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().failOnce('/whiteboards/b', limiter()).answer('/whiteboards/b', {});
  let release = () => {};
  const held = new Promise<void>((resolve) => { release = resolve; });
  const engine = new SyncEngine({ transport, token: () => BEARER, wait: () => held, random: () => 0 });
  const stopped = new AbortController();

  const first = engine.mutate('PATCH', '/whiteboards/b', { scene: 'first' });
  await settle();
  const second = engine.mutate('PATCH', '/whiteboards/b', { scene: 'second' }, { signal: stopped.signal });
  const third = engine.mutate('PATCH', '/whiteboards/b', { scene: 'third' });
  await settle();
  stopped.abort();

  await assert.rejects(second, (error: TransportError) => error instanceof TransportError && error.kind === 'timeout');
  await settle();
  assert.deepEqual(transport.calls.map((c) => (c.body as { scene: string }).scene), ['first'], 'the third went before the first was answered');

  release();
  await Promise.all([first, third]);
  assert.deepEqual(transport.calls.map((c) => (c.body as { scene: string }).scene), ['first', 'first', 'third']);
});

// A chain - the writes made while an earlier one waits after the limiter's refusal - spends one
// budget: the write thrown past the rule throws the writes held behind it with the same refusal.

test('writes held behind one the limiter keeps refusing are thrown with it, within one bound and in order; a write made then goes out at once', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().fail('/whiteboards/b', limiter(5_000, 'tenant')).answer('/items/i1', { id: 'i1' });
  let waited = 0;
  const engine = new SyncEngine({ transport, token: () => BEARER, wait: async (ms) => { waited += ms; await settle(1); }, random: () => 0.999 });
  const thrown: string[] = [];
  const write = (scene: string) => engine.mutate('PATCH', '/whiteboards/b', { scene }).catch((error: TransportError) => {
    thrown.push(`${scene} ${error.detailCode} after ${Math.round(waited / 1_000)} s`);
  });

  let after: Promise<unknown> | undefined;
  const first = engine.mutate('PATCH', '/whiteboards/b', { scene: 'first' }).catch((error: TransportError) => {
    thrown.push(`first ${error.detailCode} after ${Math.round(waited / 1_000)} s`);
    // Made as the chain ends: it starts afresh, neither held nor thrown with it.
    after = engine.mutate('PATCH', '/items/i1', { title: 'after' });
  });
  await settle(2);
  await Promise.all([first, write('second'), write('third')]);

  assert.deepEqual(thrown, [
    'first access.rate_limit_exceeded after 50 s',
    'second access.rate_limit_exceeded after 50 s',
    'third access.rate_limit_exceeded after 50 s',
  ]);
  assert.equal(transport.calls.filter((c) => c.path === '/whiteboards/b').length, 6, 'a held write spent tries of its own');
  assert.deepEqual(await after, { id: 'i1' });
  assert.equal(Math.round(waited / 1_000), 50, 'the write made after the chain waited');
});

test('a write made while a held write waits after its own refusal waits for it', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().answerEach('/whiteboards/b', [limiter(), {}, limiter(), {}, {}]);
  const waits: (() => void)[] = [];
  const engine = new SyncEngine({ transport, token: () => BEARER, wait: () => new Promise<void>((resolve) => { waits.push(resolve); }), random: () => 0 });
  const scenes = () => transport.calls.map((c) => (c.body as { scene: string }).scene);

  const first = engine.mutate('PATCH', '/whiteboards/b', { scene: 'first' });
  await settle();
  const second = engine.mutate('PATCH', '/whiteboards/b', { scene: 'second' });
  await settle();
  waits.shift()?.();
  await settle();
  assert.deepEqual(scenes(), ['first', 'first', 'second'], 'the second was not refused and waiting');
  const third = engine.mutate('PATCH', '/whiteboards/b', { scene: 'third' });
  await settle();
  assert.deepEqual(scenes(), ['first', 'first', 'second'], 'the third overtook the second');

  waits.shift()?.();
  await Promise.all([first, second, third]);
  assert.deepEqual(scenes(), ['first', 'first', 'second', 'second', 'third']);
});

test('the write held behind one thrown for another failure goes out', { timeout: 2_000 }, async () => {
  const shed = new TransportError('problem', { status: 503, code: 'unavailable', detailCode: 'capacity.shed' });
  const transport = new FakeTransport().answerEach('/whiteboards/b', [limiter(), shed, {}]);
  let release = () => {};
  const held = new Promise<void>((resolve) => { release = resolve; });
  const engine = new SyncEngine({ transport, token: () => BEARER, wait: () => held, random: () => 0 });

  const first = engine.mutate('PATCH', '/whiteboards/b', { scene: 'first' });
  await settle();
  const second = engine.mutate('PATCH', '/whiteboards/b', { scene: 'second' });
  await settle();
  release();

  await assert.rejects(first, (error: TransportError) => error.status === 503);
  await second;
  assert.deepEqual(transport.calls.map((c) => (c.body as { scene: string }).scene), ['first', 'first', 'second']);
});

// A session's waiting requests end with it: after `reset` or `release` the token may be the next
// person's, and what the last one asked must never go out under it.

/** An engine whose waits end only when released, and whose token the test changes as a sign-in would. */
function signedIn(transport: FakeTransport) {
  let release = () => {};
  const held = new Promise<void>((resolve) => { release = resolve; });
  const session = { token: 'alice' as string | undefined };
  const engine = new SyncEngine({ transport, token: () => session.token, wait: () => held, random: () => 0 });
  const sent = () => transport.calls.map((c) => [c.path, c.options.token]);
  return { engine, session, release: () => release(), sent };
}

const ended = (error: unknown) => error instanceof TransportError && error.kind === 'timeout';

test('a write the limiter refused that waits at reset ends at once and is never sent under the next session', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().failOnce('/items/i1', limiter()).answer('/items/i1', {}).answer('/items/i2', {});
  const { engine, session, release, sent } = signedIn(transport);

  const alice = engine.mutate('PATCH', '/items/i1', { title: 'alice wrote' });
  await settle();
  const reset = engine.reset();
  await assert.rejects(alice, ended);
  await reset;

  session.token = 'bob';
  const bob = engine.mutate('PATCH', '/items/i2', { title: 'bob wrote' });
  await settle();
  // Bob's write is not held behind Alice's.
  assert.deepEqual(sent(), [['/items/i1', 'alice'], ['/items/i2', 'bob']]);
  release();
  await bob;
  await settle();
  assert.deepEqual(sent(), [['/items/i1', 'alice'], ['/items/i2', 'bob']]);
});

test('a write held behind a refused one at reset ends at once and is never sent', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().failOnce('/whiteboards/b', limiter()).answer('/whiteboards/b', {});
  const { engine, session, release, sent } = signedIn(transport);

  const first = engine.mutate('PATCH', '/whiteboards/b', { scene: 'first' });
  await settle();
  const second = engine.mutate('PATCH', '/whiteboards/b', { scene: 'second' });
  await settle();
  void engine.reset();
  await assert.rejects(first, ended);
  await assert.rejects(second, ended);

  session.token = 'bob';
  release();
  await settle();
  assert.deepEqual(sent(), [['/whiteboards/b', 'alice']]);
});

test('a write the limiter refused that waits at release ends too: the kept queue is the account\'s, not the waiting write', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().failOnce('/items/i1', limiter()).answer('/items/i1', {});
  const { engine, session, release, sent } = signedIn(transport);

  const alice = engine.mutate('PATCH', '/items/i1', { title: 'alice wrote' });
  await settle();
  void engine.release();
  await assert.rejects(alice, ended);

  session.token = 'bob';
  release();
  await settle();
  assert.deepEqual(sent(), [['/items/i1', 'alice']]);
});

test('a declared read waiting at reset ends at once and is never asked under the next session', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().answerEach(SEARCH, [limited(1_000), { data: [] }]);
  const { engine, session, release, sent } = signedIn(transport);

  const asked = engine.mutate('POST', SEARCH, { q: 'x' }, { read: true });
  await settle();
  void engine.reset();
  await assert.rejects(asked, ended);

  session.token = 'bob';
  release();
  await settle();
  assert.deepEqual(sent(), [[SEARCH, 'alice']]);
});

test('a resource read awaited at reset is not asked again under the next session', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().answerEach(ME.path, [limited(1_000), { id: 'bob' }]);
  const { engine, session, release, sent } = signedIn(transport);

  const read = engine.refresh<{ id: string }>(ME);
  await settle();
  void engine.reset();
  session.token = 'bob';
  release();
  const state = await read;
  await settle();

  assert.deepEqual(sent(), [[ME.path, 'alice']]);
  assert.equal(state.status, 'failed');
  assert.ok(state.status === 'failed' && ended(state.error));
});

test('a resource read awaited at reset ends at once, not when its wait ends', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().answerEach(ME.path, [limited(1_000), { id: 'bob' }]);
  const { engine, release, sent } = signedIn(transport);

  const read = engine.refresh<{ id: string }>(ME);
  await settle();
  void engine.reset();
  // The wait is never released before the read is looked at.
  const state = await Promise.race([read, settle(30).then(() => undefined)]);
  release();

  assert.ok(state, 'the read ended before its wait did');
  assert.ok(state.status === 'failed' && ended(state.error));
  assert.deepEqual(sent(), [[ME.path, 'alice']]);
});

test('a declared read waiting at release ends at once and is never asked under the next session', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().answerEach(SEARCH, [limited(1_000), { data: [] }]);
  const { engine, session, release, sent } = signedIn(transport);

  const asked = engine.mutate('POST', SEARCH, { q: 'x' }, { read: true });
  await settle();
  void engine.release();
  await assert.rejects(asked, ended);

  session.token = 'bob';
  release();
  await settle();
  assert.deepEqual(sent(), [[SEARCH, 'alice']]);
});

test('a reload of several pages on its way at reset asks no further page under the next session', { timeout: 2_000 }, async () => {
  const request = { path: '/items:query', body: { q: 'alice words' } };
  const transport = new FakeTransport().answerEach(request.path, [
    { data: [1], page: { next_cursor: 'c1' } },
    { data: [2], page: {} },
    { data: [1], page: { next_cursor: 'c1' } },
    { data: ['bob-2'], page: {} },
  ]);
  const { engine, session } = signedIn(transport);
  engine.subscribe(request, () => {});
  await settle();
  await engine.loadMore(request);

  transport.hold(request.path);
  const read = engine.refresh(request);
  await settle();
  void engine.reset();
  session.token = 'bob';
  transport.release(request.path);
  const state = await read;
  await settle();

  assert.deepEqual(transport.calls.filter((c) => c.options.token === 'bob'), [], 'nothing of Alice\'s asked under Bob\'s bearer');
  assert.ok(state.status === 'failed' && ended(state.error), 'the old caller is not handed the next page');
});

test('a write whose exchange ends after reset is not sent again under the next session\'s token', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().failOnce('/items/i1', new TransportError('problem', { status: 401, code: 'unauthenticated' })).answer('/items/i1', {});
  const session = { token: 'alice' as string | undefined };
  const engine: SyncEngine = new SyncEngine({
    transport, token: () => session.token,
    // The exchange answers only after a sign-out and the next sign-in.
    onRefresh: async () => { await engine.reset(); session.token = 'bob'; return true; },
  });

  await assert.rejects(engine.mutate('PATCH', '/items/i1', { title: 'alice wrote' }), ended);
  assert.deepEqual(transport.calls.map((c) => c.options.token), ['alice']);
});

test('the next session\'s write is not held behind the last one\'s write still on its way', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().failOnce('/whiteboards/b', limiter()).answer('/whiteboards/b', {}).answer('/items/i2', {});
  const { engine, session, release, sent } = signedIn(transport);

  const first = engine.mutate('PATCH', '/whiteboards/b', { scene: 'first' });
  await settle();
  transport.hold('/whiteboards/b');
  release();
  await settle();
  // Alice's write is on its way again when she signs out.
  void engine.reset();
  session.token = 'bob';
  const bob = engine.mutate('PATCH', '/items/i2', { title: 'bob wrote' });
  await settle();

  assert.deepEqual(sent(), [['/whiteboards/b', 'alice'], ['/whiteboards/b', 'alice'], ['/items/i2', 'bob']]);
  await bob;
  transport.release('/whiteboards/b');
  await first;
});

test('writes held behind one go one at a time: the third waits while the second is on its way', { timeout: 2_000 }, async () => {
  const transport = new FakeTransport().failOnce('/whiteboards/a', limiter()).answer('/whiteboards/a', {}).answer('/whiteboards/b', {}).answer('/whiteboards/c', {});
  let release = () => {};
  const held = new Promise<void>((resolve) => { release = resolve; });
  const engine = new SyncEngine({ transport, token: () => BEARER, wait: () => held, random: () => 0 });
  const paths = () => transport.calls.map((c) => c.path);

  const first = engine.mutate('PATCH', '/whiteboards/a', {});
  await settle();
  const second = engine.mutate('PATCH', '/whiteboards/b', {});
  const third = engine.mutate('PATCH', '/whiteboards/c', {});
  transport.hold('/whiteboards/b');
  release();
  await settle();
  assert.deepEqual(paths(), ['/whiteboards/a', '/whiteboards/a', '/whiteboards/b'], 'the third went while the second was on its way');

  transport.release('/whiteboards/b');
  await Promise.all([first, second, third]);
  assert.equal(paths().at(-1), '/whiteboards/c');
});

test('a read answered while a covering write is on its way is not published; the read after the write is', async () => {
  const transport = new FakeTransport().answer('/items/i-1', { title: 'one' }).answer('/items/i-1/title', {});
  const engine = new SyncEngine({ transport });
  const { seen } = record<{ title: string }>(engine, '/items/i-1');
  await settle();

  // The save is on its way; a stream record asks the entry again, and the server answers it from
  // before the save was committed.
  transport.hold('/items/i-1/title');
  const saved = engine.mutate('PATCH', '/items/i-1/title', { title: 'two' }, { invalidates: ['/items/i-1$'] });
  await settle();
  transport.answer('/items/i-1', { title: 'stale' });
  await engine.refresh({ path: '/items/i-1' });
  assert.ok(!seen.some((state) => state.status === 'ready' && state.data.title === 'stale'), 'an answer older than the save in flight was published');

  transport.answer('/items/i-1', { title: 'two' });
  transport.release('/items/i-1/title');
  await saved;
  await settle();
  const last = seen.at(-1);
  assert.equal(last?.status === 'ready' && last.data.title, 'two', 'the read after the save was not published');
});

// A caller that awaits a first read takes `loading` for no answer: the workspace's symbol was given
// up for the session because a write naming every read was on its way as its record came in.
for (const [how, invalidates] of [['every read', undefined], ['the read', ['/media/m-1$']]] as const) {
  test(`a first read awaited while a write that names ${how} is on its way answers once the write has ended`, async () => {
    const transport = new FakeTransport().answer('/media/m-1', { id: 'old' }).answer('/checks', {});
    const engine = new SyncEngine({ transport });
    transport.hold('/checks');
    const written = engine.mutate('POST', '/checks', {}, { invalidates });
    const read = engine.refresh<{ id: string }>({ path: '/media/m-1' });
    await settle();
    transport.answer('/media/m-1', { id: 'new' });
    transport.release('/checks');
    await written;
    const state = await read;
    assert.equal(state.status === 'ready' && state.data.id, 'new', `the caller was answered ${state.status}`);
  });
}

for (const kind of ['offline', 'timeout'] as const) {
  test(`a first read awaited behind a write is answered with what it held when that write ends: ${kind}`, async () => {
    const transport = new FakeTransport().answer('/media/m-1', { id: 'one' }).hold('/checks').fail('/checks', new TransportError(kind));
    const engine = new SyncEngine({ transport });
    const written = assert.rejects(engine.mutate('POST', '/checks', {}));
    let answered: string | undefined;
    void engine.refresh<{ id: string }>({ path: '/media/m-1' }).then((state) => {
      answered = state.status === 'ready' ? state.data.id : state.status;
    });
    await settle();
    assert.equal(answered, undefined, 'the caller was answered before the write ended');
    transport.release('/checks');
    await written;
    await settle();
    assert.equal(answered, 'one', 'the caller was left waiting');
  });
}

test('a first read awaited behind a write is answered as ended when the session ends', async () => {
  const transport = new FakeTransport().answer('/media/m-1', { id: 'old' }).answer('/checks', {});
  const engine = new SyncEngine({ transport });
  transport.hold('/checks');
  const written = engine.mutate('POST', '/checks', {}).catch(() => {});
  const read = engine.refresh({ path: '/media/m-1' });
  await settle();
  await engine.reset();
  assert.equal((await read).status, 'failed');
  transport.release('/checks');
  await written;
});

test('a read begun before a covering write and answered after its start is not published', async () => {
  const transport = new FakeTransport().answer('/items/i-1', { title: 'one' }).answer('/items/i-1/title', {});
  const engine = new SyncEngine({ transport });
  const { seen } = record<{ title: string }>(engine, '/items/i-1');
  await settle();

  transport.hold('/items/i-1');
  transport.answer('/items/i-1', { title: 'stale' });
  const read = engine.refresh({ path: '/items/i-1' });
  await settle();
  transport.hold('/items/i-1/title');
  const saved = engine.mutate('PATCH', '/items/i-1/title', { title: 'two' }, { invalidates: ['/items/i-1$'] });
  await settle();
  transport.release('/items/i-1');
  await settle();
  assert.ok(!seen.some((state) => state.status === 'ready' && state.data.title === 'stale'), 'a read answered after a covering write began was published');

  transport.answer('/items/i-1', { title: 'two' });
  transport.release('/items/i-1/title');
  await Promise.all([saved, read]);
  await settle();
  const last = seen.at(-1);
  assert.equal(last?.status === 'ready' && last.data.title, 'two');
});

test('a read of a path the write in flight does not name is published at once', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1' }).answer('/items/i-1/title', {});
  const engine = new SyncEngine({ transport });
  transport.hold('/items/i-1/title');
  const saved = engine.mutate('PATCH', '/items/i-1/title', {}, { invalidates: ['/items/i-1$'] });
  await settle();
  const { seen } = record<{ id: string }>(engine, ME.path);
  await settle();
  assert.equal(seen.at(-1)?.status, 'ready', 'a read the write does not cover waited for it');
  transport.release('/items/i-1/title');
  await saved;
});

test('a write the server refused still reads again what it names', async () => {
  // As a stale `If-Match` on an entry's patch is answered (ADR-0025).
  const refused = new TransportError('problem', { status: 409, code: 'version_conflict', detailCode: 'items.version_conflict' });
  const transport = new FakeTransport().answer('/items/i-1', { title: 'one' }).fail('/items/i-1/title', refused);
  const engine = new SyncEngine({ transport });
  record<{ title: string }>(engine, '/items/i-1');
  await settle();
  const reads = () => transport.calls.filter((call) => call.path === '/items/i-1').length;
  const before = reads();

  await assert.rejects(engine.mutate('PATCH', '/items/i-1/title', { title: 'two' }, { invalidates: ['/items/i-1$'] }), (error: TransportError) => error.isVersionConflict);
  await settle();
  assert.equal(reads(), before + 1, 'a refused write left the entry unread');
});

// A write that never reached the server changed nothing there; read again offline, the screen
// would lose what it shows, and with it the words the person typed (offline-sync.md §1).
test('a write that did not reach the server reads nothing again', async () => {
  const unreachableWrite = new TransportError('offline');
  const transport = new FakeTransport().answer('/items/i-1', { title: 'one' }).fail('/items/i-1/title', unreachableWrite);
  const engine = new SyncEngine({ transport });
  const { seen } = record<{ title: string }>(engine, '/items/i-1');
  await settle();
  const reads = () => transport.calls.filter((call) => call.path === '/items/i-1').length;
  const before = reads();

  await assert.rejects(engine.mutate('PATCH', '/items/i-1/title', { title: 'two' }, { invalidates: ['/items/i-1$'] }));
  await settle();
  assert.equal(reads(), before, 'a write that never left read the entry again');
  assert.equal(seen.at(-1)?.status, 'ready');
});

// A write that ends without the server having it changed nothing there, so the read it held back is
// the truth as far as anyone knows; one that timed out may have been applied, so it is asked once
// more when the server answers again.
test('a first read held behind a write that never left is shown, and nothing is read again', async () => {
  const transport = new FakeTransport().answer('/items/i-1', { title: 'one' }).fail('/items/i-1/title', new TransportError('offline'));
  const engine = new SyncEngine({ transport });
  transport.hold('/items/i-1');
  const { seen } = record<{ title: string }>(engine, '/items/i-1');
  await settle();

  await assert.rejects(engine.mutate('PATCH', '/items/i-1/title', { title: 'two' }, { invalidates: ['/items/i-1$'] }));
  transport.release('/items/i-1');
  await settle(20);
  const last = seen.at(-1);
  assert.equal(last?.status === 'ready' && last.data.title, 'one', 'the screen was left at loading');
  assert.equal(transport.calls.filter((call) => call.path === '/items/i-1').length, 1, 'a write that never left read the entry again');
});

test('a first read held behind a write that timed out is shown, and asked again once the server answers', async () => {
  const transport = new FakeTransport().answer('/items/i-1', { title: 'one' }).fail('/items/i-1/title', new TransportError('timeout'));
  const engine = new SyncEngine({ transport });
  transport.hold('/items/i-1');
  const { seen } = record<{ title: string }>(engine, '/items/i-1');
  await settle();

  await assert.rejects(engine.mutate('PATCH', '/items/i-1/title', { title: 'two' }, { invalidates: ['/items/i-1$'] }));
  transport.release('/items/i-1');
  await settle(20);
  assert.ok(seen.some((state) => state.status === 'ready' && state.data.title === 'one'), 'the screen was left at loading');
  assert.equal(transport.calls.filter((call) => call.path === '/items/i-1').length, 2, 'the entry was not asked again, once');
  assert.equal(seen.at(-1)?.status, 'ready');
});

// The read answered while the write is still on its way, and only then the write fails: the answer
// was held, not dropped, or the screen would wait for good.
for (const kind of ['offline', 'timeout'] as const) {
  test(`a first read answered while a write is on its way is shown when that write ends: ${kind}`, async () => {
    const transport = new FakeTransport().answer('/items/i-1', { title: 'one' });
    const engine = new SyncEngine({ transport });
    transport.hold('/items/i-1/title').fail('/items/i-1/title', new TransportError(kind));
    const writing = assert.rejects(engine.mutate('PATCH', '/items/i-1/title', { title: 'two' }, { invalidates: ['/items/i-1$'] }));
    await settle();
    const { seen } = record<{ title: string }>(engine, '/items/i-1');
    await settle(20);
    assert.equal(transport.calls.filter((call) => call.path === '/items/i-1').length, 1, 'the entry was not read');
    assert.equal(seen.at(-1)?.status, 'loading', 'an answer from before the write was shown');

    transport.release('/items/i-1/title');
    await writing;
    await settle(20);
    const last = seen.at(-1);
    assert.equal(last?.status === 'ready' && last.data.title, 'one', 'the screen was left at loading');
  });
}

test('data held behind a write that timed out is replaced by the answer held back', async () => {
  const transport = new FakeTransport().answer('/items/i-1', { title: 'one' }).fail('/items/i-1/title', new TransportError('timeout'));
  const engine = new SyncEngine({ transport });
  const { seen } = record<{ title: string }>(engine, '/items/i-1');
  await settle();

  transport.hold('/items/i-1');
  transport.answer('/items/i-1', { title: 'renamed by somebody else' });
  const read = engine.refresh({ path: '/items/i-1' });
  await settle();
  await assert.rejects(engine.mutate('PATCH', '/items/i-1/title', { title: 'two' }, { invalidates: ['/items/i-1$'] }));
  transport.release('/items/i-1');
  await read;
  await settle(20);
  const last = seen.at(-1);
  assert.equal(last?.status === 'ready' && last.data.title, 'renamed by somebody else', 'the screen kept the older data');
});

test('a throwing listener leaves the others served and reaches onListenerError', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1' });
  const thrown: unknown[] = [];
  const engine = new SyncEngine({ transport, onListenerError: (error) => thrown.push(error) });
  const broken = new Error('a screen failed');
  // The first call is `subscribe`'s own.
  engine.subscribe(ME, () => {
    throw broken;
  });
  const { seen } = record<{ id: string }>(engine, ME.path);
  await engine.refresh(ME);

  assert.equal(seen.at(-1)?.status, 'ready', 'a listener after the throwing one was not told');
  assert.ok(thrown.length >= 2 && thrown.every((each) => each === broken), 'the throws of subscribe\'s call and of a publication did not reach onListenerError');
});

test('a listener\'s throw is thrown again in a microtask when no handler is named', async () => {
  const transport = new FakeTransport().answer('/accounts/me', { id: 'a1' });
  const engine = new SyncEngine({ transport });
  const broken = new Error('a screen failed');
  const reported: unknown[] = [];
  const onUncaught = (error: unknown) => void reported.push(error);
  process.prependListener('uncaughtException', onUncaught);
  const mocha = process.listeners('uncaughtException').filter((each) => each !== onUncaught);
  for (const each of mocha) process.removeListener('uncaughtException', each);
  try {
    assert.doesNotThrow(() => engine.subscribe(ME, () => {
      throw broken;
    }), 'subscribe threw the listener\'s error at its caller');
    await settle();
  } finally {
    process.removeListener('uncaughtException', onUncaught);
    for (const each of mocha) process.on('uncaughtException', each);
  }
  assert.ok(reported.includes(broken), 'the throw was swallowed');
});
