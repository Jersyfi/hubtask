// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The one file in the client that calls `fetch`, and therefore the one place three promises can be
// checked rather than reviewed: every request carries its bearer, its idempotency key where it has
// one, and a deadline.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { FetchTransport } from '../src/FetchTransport.ts';
import { TransportError } from '../src/errors.ts';

/** A `fetch` that records the request and answers what the test says. */
function recordingFetch(answer: () => globalThis.Response | Promise<globalThis.Response>) {
  const calls: { url: string; init: RequestInit }[] = [];
  const fetch = (async (url: string | URL | Request, init: RequestInit = {}) => {
    calls.push({ url: String(url), init });
    return answer();
  }) as unknown as typeof globalThis.fetch;
  return { fetch, calls };
}

const ok = (body: unknown, init: ResponseInit = {}) =>
  new Response(JSON.stringify(body), { status: 200, ...init });

test('a request carries the bearer, the key and the content type', async () => {
  const { fetch, calls } = recordingFetch(() => ok({ id: 'i1' }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });

  await transport.send('POST', '/items', { title: 'x' }, {
    token: 'tok', idempotencyKey: 'k-1', timeoutMs: 1000,
  });

  const headers = new Headers(calls[0]?.init.headers);
  assert.equal(headers.get('Authorization'), 'Bearer tok');
  assert.equal(headers.get('Idempotency-Key'), 'k-1');
  assert.equal(headers.get('Content-Type'), 'application/json');
  assert.equal(calls[0]?.url, '/api/v1/items');
});

test('a read sends no content type and no body', async () => {
  const { fetch, calls } = recordingFetch(() => ok({}));
  await new FetchTransport({ baseUrl: '/api/v1', fetch }).get('/accounts/me', { timeoutMs: 1000 });

  assert.equal(calls[0]?.init.body, undefined);
  assert.equal(new Headers(calls[0]?.init.headers).get('Content-Type'), null);
});

test('a PATCH is announced as a merge patch, and nothing else is', async () => {
  for (const [method, mediaType] of [
    ['PATCH', 'application/merge-patch+json'],
    ['POST', 'application/json'],
    ['PUT', 'application/json'],
    ['DELETE', 'application/json'],
  ] as const) {
    const { fetch, calls } = recordingFetch(() => ok({}));
    const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });

    await transport.send(method, '/items/i1', { title: 'x' }, { timeoutMs: 1000 });

    assert.equal(new Headers(calls[0]?.init.headers).get('Content-Type'), mediaType, method);
  }
});

test('a call without a deadline is refused before it is made', async () => {
  const { fetch, calls } = recordingFetch(() => ok({}));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });

  // Not a default of "forever": a call with no deadline is a connection nobody is waiting for any
  // more, which is the same defect on this side of the wire as on the other.
  for (const timeoutMs of [0, -1, Number.NaN, Number.POSITIVE_INFINITY]) {
    await assert.rejects(
      () => transport.get('/accounts/me', { timeoutMs }),
      TypeError,
      `timeoutMs ${timeoutMs} was accepted`,
    );
  }
  assert.equal(calls.length, 0, 'a request without a deadline reached the network');
});

test('a base URL with a trailing slash does not produce a double one', async () => {
  const { fetch, calls } = recordingFetch(() => ok({}));
  await new FetchTransport({ baseUrl: 'https://example.org/api/v1/', fetch })
    .get('/accounts/me', { timeoutMs: 1000 });

  assert.equal(calls[0]?.url, 'https://example.org/api/v1/accounts/me');
});

test('a base URL of many slashes is trimmed in the time its length takes', async () => {
  const { fetch, calls } = recordingFetch(() => ok({}));
  const slashes = '/'.repeat(200_000);
  const start = performance.now();
  const transport = new FetchTransport({ baseUrl: `${slashes}x${slashes}`, fetch });
  assert.ok(performance.now() - start < 2000, 'trimming retried every start of the run of slashes');
  await transport.get('/accounts/me', { timeoutMs: 1000 });

  assert.equal(calls[0]?.url, `${slashes}x/accounts/me`);
});

test('a problem document becomes a TransportError carrying its code', async () => {
  const body = { code: 'errors.forbidden', params: { scope: 'items:write' }, request_id: 'r-9' };
  const { fetch } = recordingFetch(() => new Response(JSON.stringify(body), { status: 403 }));

  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).get('/items', { timeoutMs: 1000 }),
    (error: unknown) => {
      // `assert.ok` narrows at runtime but not for the compiler, so the guard is explicit.
      if (!(error instanceof TransportError)) throw error;
      assert.equal(error.kind, 'problem');
      assert.equal(error.status, 403);
      // The code and its params travel; no sentence is invented here (ADR-0011).
      assert.equal(error.code, 'errors.forbidden');
      assert.equal(error.params?.scope, 'items:write');
      assert.equal(error.requestId, 'r-9');
      return true;
    },
  );
});

test('the whole problem document travels: detail code and field errors included', async () => {
  // What the frame needs to put a message under the field it belongs to rather than at the top of
  // the form (ADR-0025). None of it is interpreted here - `path` is the server's, and so is the
  // choice between `code` and the more specific `detail_code`.
  const body = {
    code: 'validation_failed',
    detail_code: 'items.title_too_long',
    params: { maximum: '200' },
    field_errors: [
      { path: 'title', code: 'usecase.field_required' },
      { path: 'due_date', code: 'items.due_date_in_past', params: { at: '2026-01-01' } },
    ],
    request_id: 'r-11',
  };
  const { fetch } = recordingFetch(() => new Response(JSON.stringify(body), { status: 422 }));

  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).get('/items', { timeoutMs: 1000 }),
    (error: unknown) => {
      if (!(error instanceof TransportError)) throw error;
      assert.equal(error.code, 'validation_failed');
      assert.equal(error.detailCode, 'items.title_too_long');
      assert.equal(error.fieldErrors.length, 2);
      assert.equal(error.fieldErrors[1]?.path, 'due_date');
      assert.equal(error.fieldErrors[1]?.params?.at, '2026-01-01');
      return true;
    },
  );
});

test('a problem with no field errors carries an empty list rather than nothing', async () => {
  // So that a caller never has to guard twice. `field_errors` is optional in the contract and a
  // `?? []` at every call site is a `??` somebody eventually forgets.
  const { fetch } = recordingFetch(() => new Response(JSON.stringify({ code: 'errors.not_found' }), { status: 404 }));
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).get('/items/x', { timeoutMs: 1000 }),
    (error: unknown) => {
      if (!(error instanceof TransportError)) throw error;
      assert.deepEqual(error.fieldErrors, []);
      assert.equal(error.detailCode, undefined);
      return true;
    },
  );
});

test('an empty answer is not an error', async () => {
  // 204 is what a delete answers, and parsing an empty body as JSON would turn a success into a
  // failure.
  const { fetch } = recordingFetch(() => new Response(null, { status: 204 }));
  const answer = await new FetchTransport({ baseUrl: '/api/v1', fetch })
    .send('DELETE', '/items/i1', undefined, { timeoutMs: 1000 });

  assert.equal(answer.status, 204);
  assert.equal(answer.body, undefined);
});

test('an answer that is not JSON is malformed rather than a crash', async () => {
  const { fetch } = recordingFetch(() => new Response('<html>a proxy said no</html>', { status: 200 }));

  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).get('/items', { timeoutMs: 1000 }),
    (error: unknown) => error instanceof TransportError && error.kind === 'malformed',
  );
});

test('a network that does not answer is offline, and a deadline is a timeout', async () => {
  // The two are different to a caller: one is worth retrying at once, the other after a wait.
  const refused = recordingFetch(() => {
    throw new TypeError('failed to fetch');
  });
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch: refused.fetch }).get('/i', { timeoutMs: 1000 }),
    (error: unknown) => error instanceof TransportError && error.kind === 'offline' && error.isRetryable,
  );

  const slow = recordingFetch(() => {
    const aborted = new Error('the deadline passed');
    aborted.name = 'TimeoutError';
    throw aborted;
  });
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch: slow.fetch }).get('/i', { timeoutMs: 1 }),
    (error: unknown) => error instanceof TransportError && error.kind === 'timeout' && error.isRetryable,
  );
});

test('the ETag is handed back, because the next write compares against it', async () => {
  const { fetch } = recordingFetch(() => ok({ id: 'i1' }, { headers: { ETag: '"7"' } }));
  const answer = await new FetchTransport({ baseUrl: '/api/v1', fetch })
    .get('/items/i1', { timeoutMs: 1000 });

  assert.equal(answer.etag, '"7"');
});

test('a refusal the server cannot explain is still retryable when it is a 5xx', async () => {
  const { fetch } = recordingFetch(() => new Response('', { status: 503 }));
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).get('/i', { timeoutMs: 1000 }),
    (error: unknown) => error instanceof TransportError && error.isRetryable && error.code === undefined,
  );
});

// ---- The stream: a response that does not end, read from the body and never through
// `EventSource`, which cannot carry a bearer.

/** A body that a test feeds line by line, the way a server's chunks arrive. */
function feed() {
  let push: (chunk: Uint8Array) => void = () => {};
  let close: () => void = () => {};
  const encoder = new TextEncoder();
  const body = new ReadableStream<Uint8Array>({
    start(controller) {
      push = (chunk) => controller.enqueue(chunk);
      close = () => controller.close();
    },
  });
  return { body, write: (text: string) => push(encoder.encode(text)), close: () => close() };
}

const STREAM = { connectTimeoutMs: 1000, idleTimeoutMs: 1000 };

test('a stream carries the bearer and the cursor, and reads events as they arrive', async () => {
  const { body, write, close } = feed();
  const { fetch, calls } = recordingFetch(() => new Response(body, {
    status: 200, headers: { 'Content-Type': 'text/event-stream' },
  }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });

  const connection = await transport.stream('/stream', { ...STREAM, token: 'tok', lastEventId: 'c-41' });
  const headers = new Headers(calls[0]?.init.headers);
  assert.equal(headers.get('Authorization'), 'Bearer tok');
  assert.equal(headers.get('Last-Event-ID'), 'c-41');
  assert.equal(headers.get('Accept'), 'text/event-stream');
  assert.equal(calls[0]?.url, '/api/v1/stream');

  // A heartbeat comment, a retry hint, an event whose data spans two lines and arrives in two
  // chunks, and CRLF line endings: the framing, not the happy path.
  write(': heartbeat\n\nretry: 250\n\nid: c-42\r\nevent: work_item\r\ndata: {"op":"UPSERT",\n');
  write('data: "entity":"work_item"}\n\nid: c-43\nevent: container\ndata: {"op":"DELETE"}\n\n');
  close();

  const events = [];
  for await (const event of connection.events) events.push(event);

  assert.deepEqual(events, [
    { id: undefined, event: undefined, data: '', retryMs: 250 },
    { id: 'c-42', event: 'work_item', data: '{"op":"UPSERT",\n"entity":"work_item"}', retryMs: 250 },
    { id: 'c-43', event: 'container', data: '{"op":"DELETE"}', retryMs: 250 },
  ]);
});

test('a retry hint the server sends alone reaches the engine, though no record follows it', async () => {
  // The server's first frame is its `retry:` alone (StreamController); a stream that ends before
  // any record must still say when to come back, or the engine reconnects at its own base wait.
  const { body, write, close } = feed();
  const { fetch } = recordingFetch(() => new Response(body, { status: 200, headers: { 'Content-Type': 'text/event-stream' } }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });

  const connection = await transport.stream('/stream', { ...STREAM, token: 'tok' });
  write('retry: 3600000\n\n: heartbeat\n\n');
  close();

  const events = [];
  for await (const event of connection.events) events.push(event);

  assert.deepEqual(events, [{ id: undefined, event: undefined, data: '', retryMs: 3_600_000 }]);
});

test('a refused stream is a TransportError carrying the status, the code and Retry-After', async () => {
  const body = { code: 'unavailable', detail_code: 'sync.stream_unavailable', params: { reason: 'tenant_cap' } };
  const { fetch } = recordingFetch(() => new Response(JSON.stringify(body), {
    status: 503, headers: { 'Retry-After': '7', 'Content-Type': 'application/problem+json' },
  }));

  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).stream('/stream', STREAM),
    (error: unknown) => {
      assert.ok(error instanceof TransportError);
      assert.equal(error.status, 503);
      assert.equal(error.detailCode, 'sync.stream_unavailable');
      assert.equal(error.retryAfterMs, 7000);
      return true;
    },
  );
});

test('a cursor too old is a refusal the engine can tell apart', async () => {
  const body = { code: 'gone', detail_code: 'sync.cursor_too_old', params: { window_days: '90' } };
  const { fetch } = recordingFetch(() => new Response(JSON.stringify(body), { status: 410 }));

  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).stream('/stream', { ...STREAM, lastEventId: 'old' }),
    (error: unknown) => error instanceof TransportError && error.isCursorTooOld && !error.isCursorInvalid,
  );
});

test('a stream without deadlines is refused before it is opened', async () => {
  const { fetch, calls } = recordingFetch(() => ok({}));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });

  await assert.rejects(() => transport.stream('/stream', { connectTimeoutMs: 0, idleTimeoutMs: 1000 }), TypeError);
  await assert.rejects(() => transport.stream('/stream', { connectTimeoutMs: 1000, idleTimeoutMs: Number.NaN }), TypeError);
  assert.equal(calls.length, 0);
});

test('silence for longer than the idle deadline ends the stream rather than hanging it', async () => {
  const { body, write } = feed();
  const { fetch } = recordingFetch(() => new Response(body, { status: 200 }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });

  const connection = await transport.stream('/stream', { connectTimeoutMs: 1000, idleTimeoutMs: 20 });
  write('id: c-1\ndata: {}\n\n');

  const events = [];
  for await (const event of connection.events) events.push(event);
  // The one event arrived; then nothing did, and the iteration ended on its own. Reconnecting
  // with the cursor is the engine's, and it needs the loop to end to do it.
  assert.equal(events.length, 1);
});

test('the caller ends the stream through its signal', async () => {
  const { body } = feed();
  const { fetch } = recordingFetch(() => new Response(body, { status: 200 }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });
  const stop = new AbortController();

  const connection = await transport.stream('/stream', { ...STREAM, signal: stop.signal });
  const drained = (async () => {
    const events = [];
    for await (const event of connection.events) events.push(event);
    return events;
  })();
  stop.abort();

  assert.deepEqual(await drained, []);
});

// ---- The bytes: the one request that leaves for an address the engine did not compose.

test('a snapshot is a POST that reads ndjson as it arrives, and ends on the cursor line', async () => {
  const { body, write, close } = feed();
  const { fetch, calls } = recordingFetch(() => new Response(body, {
    status: 200, headers: { 'Content-Type': 'application/x-ndjson' },
  }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });

  const lines = await transport.snapshot('/sync:snapshot', { device_id: 'd-1' }, { ...STREAM, token: 'tok' });
  const headers = new Headers(calls[0]?.init.headers);
  assert.equal(calls[0]?.init.method, 'POST');
  assert.equal(calls[0]?.url, '/api/v1/sync:snapshot');
  assert.equal(headers.get('Authorization'), 'Bearer tok');
  assert.equal(headers.get('Accept'), 'application/x-ndjson');
  assert.equal(calls[0]?.init.body, '{"device_id":"d-1"}');

  // A record split across two chunks, a blank line, an unreadable line, CRLF, then the cursor -
  // and a line after it the server never writes, which the reader must not read.
  write('{"op":"UPSERT","entity":"item","entity_id":"i-1",');
  write('"payload":{"id":"i-1"}}\r\n\n');
  write('not json\n{"op":"DELETE","entity":"item","entity_id":"i-2"}\n{"cursor":"c-9"}\n{"op":"UPSERT","entity":"item","entity_id":"never"}\n');
  close();

  const seen = [];
  for await (const line of lines) seen.push(line);
  assert.deepEqual(seen, [
    { kind: 'record', record: { op: 'UPSERT', entity: 'item', entity_id: 'i-1', payload: { id: 'i-1' } } },
    { kind: 'record', record: { op: 'DELETE', entity: 'item', entity_id: 'i-2' } },
    { kind: 'cursor', cursor: 'c-9' },
  ]);
});

// A reader that stops at the cursor line and cancels the body ends a finished answer as a cancelled
// request whenever the body's end has not yet arrived - a browser records it as aborted. So the
// rest is read to its end, and only the idle deadline cancels a body that never ends.
test('a snapshot read to its cursor line lets its answer end, and the idle deadline ends one that does not', async () => {
  const answered = (idleTimeoutMs: number) => {
    let push: (text: string) => void = () => {};
    let end: () => void = () => {};
    let cancelled = false;
    let onCancel: () => void = () => {};
    const whenCancelled = new Promise<void>((resolve) => { onCancel = resolve; });
    const body = new ReadableStream<Uint8Array>({
      start(controller) {
        push = (text) => controller.enqueue(new TextEncoder().encode(text));
        end = () => { if (!cancelled) controller.close(); };
      },
      cancel() {
        cancelled = true;
        onCancel();
      },
    });
    const { fetch, calls } = recordingFetch(() => new Response(body, { status: 200 }));
    const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });
    return { transport, calls, push, end: () => end(), cancelled: () => cancelled, whenCancelled, options: { connectTimeoutMs: 1000, idleTimeoutMs } };
  };
  // As the engine reads it: up to the cursor, and no further.
  const cursorOf = async (lines: AsyncIterable<{ kind: string; cursor?: string }>) => {
    for await (const line of lines) if (line.kind === 'cursor') return line.cursor;
    return undefined;
  };

  const ending = answered(1000);
  const lines = await ending.transport.snapshot('/sync:snapshot', {}, ending.options);
  ending.push('{"op":"UPSERT","entity":"item","entity_id":"i-1"}\n{"cursor":"c-9"}\n');
  assert.equal(await cursorOf(lines), 'c-9');
  ending.end();
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(ending.cancelled(), false, 'an answer that ends was cancelled after its cursor line');
  assert.equal(ending.calls[0]?.init.signal?.aborted, false, 'the request was aborted after its cursor line');

  const silent = answered(20);
  const held = await silent.transport.snapshot('/sync:snapshot', {}, silent.options);
  silent.push('{"cursor":"c-10"}\n');
  assert.equal(await cursorOf(held), 'c-10', 'the cursor waits for the end of the answer');
  // Bounded, so a drain without a deadline fails here instead of holding the run.
  const timedOut = Symbol('timed out');
  let bound;
  const outcome = await Promise.race([silent.whenCancelled, new Promise((resolve) => (bound = setTimeout(resolve, 1000, timedOut)))]);
  clearTimeout(bound);
  assert.notEqual(outcome, timedOut, 'an answer that never ends was not cancelled by the idle deadline');
  assert.ok(silent.cancelled());
});

test('a snapshot cut short before its cursor line simply ends, and a refusal is a problem', async () => {
  const { body, write, close } = feed();
  const { fetch } = recordingFetch(() => new Response(body, { status: 200 }));
  const lines = await new FetchTransport({ baseUrl: '/api/v1', fetch }).snapshot('/sync:snapshot', {}, STREAM);
  write('{"op":"UPSERT","entity":"item","entity_id":"i-1","payload":{"id":"i-1"}}\n{"op":"UPSERT","entity":"item","entity_id":"i-2"');
  close();
  const seen = [];
  for await (const line of lines) seen.push(line.kind);
  assert.deepEqual(seen, ['record'], 'the half line at the end is not a record, and there is no cursor');

  const refusing = recordingFetch(() => new Response(JSON.stringify({ code: 'forbidden', detail_code: 'sync.stream_unavailable' }), {
    status: 503, headers: { 'Retry-After': '7' },
  }));
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch: refusing.fetch }).snapshot('/sync:snapshot', {}, STREAM),
    (error: unknown) => error instanceof TransportError && error.status === 503 && error.retryAfterMs === 7_000,
  );
});

test('a refusal\'s Retry-After is read in seconds or as a date, and followed for at most a minute', async () => {
  const now = Date.parse('2026-12-03T12:00:00Z');
  const cases: [string, number | undefined][] = [
    ['7', 7_000], ['0', 0], ['86400', 60_000], ['Thu, 03 Dec 2026 12:00:30 GMT', 30_000],
    ['Thu, 03 Dec 2026 11:59:00 GMT', 0], ['Fri, 04 Dec 2026 12:00:00 GMT', 60_000], ['soon', undefined], ['-3', undefined],
  ];
  for (const [header, want] of cases) {
    const { fetch } = recordingFetch(() => new Response(null, { status: 429, headers: { 'Retry-After': header } }));
    const transport = new FetchTransport({ baseUrl: '/api/v1', fetch, clock: { now: () => now } });
    await assert.rejects(
      () => transport.receive({ url: 'https://files.example/a', timeoutMs: 1_000 }),
      (error: unknown) => error instanceof TransportError && error.retryAfterMs === want,
      `Retry-After: ${header}`,
    );
  }
});

test('a byte transfer sends no bearer, honours its deadline and reports progress', async () => {
  const { fetch, calls } = recordingFetch(() => new Response(null, { status: 204 }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });
  const bytes = new Uint8Array(200_000);
  const progress: [number, number][] = [];

  await transport.transfer({
    url: 'https://bucket.example.org/objects/o1?X-Amz-Signature=abc',
    method: 'PUT', body: bytes, contentType: 'image/png', timeoutMs: 5000,
    onProgress: (sent, total) => progress.push([sent, total]),
  });

  const call = calls[0];
  assert.equal(call?.url, 'https://bucket.example.org/objects/o1?X-Amz-Signature=abc');
  assert.equal(call?.init.method, 'PUT');
  const headers = new Headers(call?.init.headers);
  assert.equal(headers.get('Authorization'), null, 'a bearer left for a bucket');
  assert.equal(headers.get('Content-Type'), 'image/png');
  assert.equal(call?.init.credentials, 'omit');
  assert.ok(call?.init.signal instanceof AbortSignal, 'no deadline travelled with the bytes');

  assert.ok(progress.length >= 1);
  assert.deepEqual(progress.at(-1), [200_000, 200_000]);
  for (const [sent, total] of progress) assert.ok(sent <= total);
});

test('a byte transfer never carries a bearer even when the caller has one to hand', async () => {
  // The port has no `token` on a transfer at all, which is the stronger guarantee: there is no
  // field through which one could travel. This test pins the absence of the header regardless.
  const { fetch, calls } = recordingFetch(() => new Response(null, { status: 200 }));
  await new FetchTransport({ baseUrl: '/api/v1', fetch }).transfer({
    url: 'http://localhost/api/v1/media/m1:content?token=t', method: 'PUT',
    body: new Blob(['hello']), timeoutMs: 1000,
  });
  assert.equal(new Headers(calls[0]?.init.headers).has('Authorization'), false);
});

test('a byte transfer without a deadline is refused, and an aborted one is a timeout', async () => {
  const { fetch, calls } = recordingFetch(() => new Response(null, { status: 204 }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });
  await assert.rejects(
    () => transport.transfer({ url: 'https://b/o', method: 'PUT', body: new Uint8Array(1), timeoutMs: 0 }),
    TypeError,
  );
  assert.equal(calls.length, 0);

  const aborting = recordingFetch(() => Promise.reject(Object.assign(new Error('aborted'), { name: 'AbortError' })));
  const stop = new AbortController();
  stop.abort();
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch: aborting.fetch }).transfer({
      url: 'https://b/o', method: 'PUT', body: new Uint8Array(1), timeoutMs: 1000, signal: stop.signal,
    }),
    (error: unknown) => error instanceof TransportError && error.kind === 'timeout',
  );
});

test('a receive fetches bytes with no bearer and no cookie, and needs a deadline', async () => {
  const { fetch, calls } = recordingFetch(() => new Response('%PDF-1.7', { status: 200 }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });
  const bytes = await transport.receive({ url: 'http://localhost/api/v1/media/m1:content?token=t', timeoutMs: 1000 });
  assert.equal(await bytes.text(), '%PDF-1.7');
  assert.equal(new Headers(calls[0]?.init.headers).has('Authorization'), false);
  assert.equal(calls[0]?.init.credentials, 'omit');
  await assert.rejects(() => transport.receive({ url: 'https://b/o', timeoutMs: 0 }), TypeError);

  const refusing = recordingFetch(() => new Response(null, { status: 403 }));
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch: refusing.fetch }).receive({ url: 'https://b/o', timeoutMs: 1000 }),
    (error: unknown) => error instanceof TransportError && error.status === 403,
  );
});

test('a streamed transfer the connection refuses is sent once more, whole; to a plain-HTTP address it is sent whole at once', async () => {
  // Chromium streams a request body over HTTP/2 only and fails the fetch over HTTP/1.1 before a
  // byte leaves; the feature test cannot see the connection. The first attempt here is whatever
  // the runtime does, and a fake that refuses a streamed body once is the connection saying no.
  const calls: RequestInit[] = [];
  const fetch = (async (_url: string | URL | Request, init: RequestInit = {}) => {
    calls.push(init);
    if (init.body instanceof ReadableStream) throw new TypeError('Failed to fetch');
    return new Response(null, { status: 200 });
  }) as unknown as typeof globalThis.fetch;
  const progress: [number, number][] = [];

  await new FetchTransport({ baseUrl: '/api/v1', fetch }).transfer({
    url: 'https://bucket.example:9000/b/o?X-Amz-Signature=abc', method: 'PUT',
    body: new Uint8Array(3), contentType: 'image/png', timeoutMs: 1000,
    onProgress: (sent, total) => progress.push([sent, total]),
  });

  // Over https a runtime that streams tries the stream first; one that does not sends it whole.
  if (streamsRequestBodies()) {
    assert.equal(calls.length, 2, 'no stream was tried over https, or no retry followed its refusal');
    assert.ok(calls[0]?.body instanceof ReadableStream, 'the first attempt over https did not stream');
  } else {
    assert.equal(calls.length, 1);
  }
  const last = calls.at(-1);
  assert.ok(last && !(last.body instanceof ReadableStream), 'the retry still streamed');
  assert.equal(new Headers(last?.headers).get('Content-Type'), 'image/png');
  assert.deepEqual(progress.at(-1), [3, 3]);

  // A browser streams over HTTP/2 only, which it speaks over TLS only: no stream is tried to http.
  calls.length = 0;
  await new FetchTransport({ baseUrl: '/api/v1', fetch }).transfer({
    url: 'http://minio.internal:9000/b/o?X-Amz-Signature=abc', method: 'PUT', body: new Uint8Array(3), timeoutMs: 1000,
  });
  assert.equal(calls.length, 1, 'a stream was tried to a plain-HTTP address');
  assert.ok(!(calls[0]?.body instanceof ReadableStream));

  // And a refusal that is not about streaming is what it was: offline, once - the stream refused,
  // then the whole bytes refused too.
  const refused: RequestInit[] = [];
  const always = (async (_url: string | URL | Request, init: RequestInit = {}) => {
    refused.push(init);
    throw new TypeError('Failed to fetch');
  }) as unknown as typeof globalThis.fetch;
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch: always }).transfer({
      url: 'https://bucket.example:9000/b/o', method: 'PUT', body: new Uint8Array(3), timeoutMs: 1000,
    }),
    (error: unknown) => error instanceof TransportError && error.kind === 'offline',
  );
  assert.equal(refused.length, streamsRequestBodies() ? 2 : 1);
});

/** The transport's own feature test: whether this runtime streams a request body. */
function streamsRequestBodies(): boolean {
  let asked = false;
  const request = new Request('data:,', {
    body: new ReadableStream(), method: 'POST',
    get duplex() { asked = true; return 'half'; },
  } as RequestInit);
  return asked && !request.headers.has('Content-Type');
}

test('a bucket refusing the bytes is a problem with its status, readable body or not', async () => {
  const { fetch } = recordingFetch(() => new Response('<Error><Code>AccessDenied</Code></Error>', { status: 403 }));
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).transfer({
      url: 'https://b/o', method: 'PUT', body: new Uint8Array(3), timeoutMs: 1000,
    }),
    (error: unknown) => error instanceof TransportError && error.kind === 'problem' && error.status === 403,
  );
});

test('a document asks for the file its caller names, else the default list', async () => {
  const sheet = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet';
  const { fetch, calls } = recordingFetch(() => new Response(new Uint8Array([0x50, 0x4b]), {
    status: 200, headers: { 'Content-Type': sheet, 'Content-Disposition': 'attachment; filename="time.xlsx"' },
  }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });

  const file = await transport.document('/time-records:export', { from: '2026-10-01', to: '2026-10-31' }, { timeoutMs: 1000, accept: sheet });
  await transport.document('/views/v1:export', { format: 'CSV' }, { timeoutMs: 1000 });

  assert.equal(new Headers(calls[0]?.init.headers).get('Accept'), sheet);
  assert.equal(new Headers(calls[1]?.init.headers).get('Accept'), 'text/csv, application/json, text/calendar');
  assert.equal(file.contentType, sheet);
  assert.equal(file.fileName, 'time.xlsx');
});

// A document a privileged act answers - the workspace's whole archive - carries the step-up proof.
test('a document carries the step-up proof it is asked with', async () => {
  const { fetch, calls } = recordingFetch(() => new Response(new Uint8Array([0x50, 0x4b]), {
    status: 200, headers: { 'Content-Type': 'application/zip' },
  }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });
  await transport.document('/backups:download-workspace', {}, { timeoutMs: 1000, accept: 'application/zip', stepUpToken: 'proof' });
  await transport.document('/views/v1:export', { format: 'CSV' }, { timeoutMs: 1000 });
  assert.equal(new Headers(calls[0]?.init.headers).get('X-Hubtask-Step-Up'), 'proof');
  assert.equal(new Headers(calls[1]?.init.headers).get('X-Hubtask-Step-Up'), null);
});

/** A sink that keeps what reached it and how it ended. */
function recordingSink() {
  const chunks: Uint8Array[] = [];
  const ended: string[] = [];
  const sink = new WritableStream<Uint8Array>({
    write: (chunk) => { chunks.push(chunk); },
    close: () => { ended.push('closed'); },
    abort: () => { ended.push('aborted'); },
  });
  return { sink, chunks, ended };
}

// A whole workspace does not fit in a tab: its bytes go to the disk as they come.
test('a document handed a sink writes the bytes into it and closes it', async () => {
  const { fetch } = recordingFetch(() => new Response(new Uint8Array([0x50, 0x4b, 0x05, 0x06]), {
    status: 200, headers: { 'Content-Type': 'application/zip', 'Content-Disposition': 'attachment; filename="w.zip"' },
  }));
  const { sink, chunks, ended } = recordingSink();
  const head = await new FetchTransport({ baseUrl: '/api/v1', fetch })
    .documentTo('/backups:download-workspace', {}, sink, { timeoutMs: 1000, accept: 'application/zip' });
  assert.deepEqual([...chunks.flatMap((chunk) => [...chunk])], [0x50, 0x4b, 0x05, 0x06]);
  assert.deepEqual(ended, ['closed']);
  assert.equal(head.fileName, 'w.zip');
  assert.equal('body' in head, false);
});

// The step-up prompt repeats the call with the proof, into the same file.
test('a refused document leaves its sink untouched for the repeat', async () => {
  const { fetch } = recordingFetch(() => new Response(JSON.stringify({ code: 'forbidden', detail_code: 'auth.step_up_required' }), { status: 403 }));
  const { sink, chunks, ended } = recordingSink();
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).documentTo('/backups:download-workspace', {}, sink, { timeoutMs: 1000 }),
    (error: unknown) => error instanceof TransportError && error.status === 403 && error.detailCode === 'auth.step_up_required',
  );
  assert.equal(chunks.length, 0);
  assert.deepEqual(ended, []);
  assert.equal(sink.locked, false);
});

test('a document body that breaks off aborts its sink rather than closing it', async () => {
  const body = new ReadableStream<Uint8Array>({
    start(controller) {
      controller.enqueue(new Uint8Array([0x50, 0x4b]));
      controller.error(new TypeError('network'));
    },
  });
  const { fetch } = recordingFetch(() => new Response(body, { status: 200 }));
  const { sink, ended } = recordingSink();
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).documentTo('/backups:download-workspace', {}, sink, { timeoutMs: 1000 }),
    (error: unknown) => error instanceof TransportError && error.kind === 'offline',
  );
  assert.deepEqual(ended, ['aborted']);
});

const buildMismatch = () =>
  new Response(JSON.stringify({ code: 'dependency_unavailable', detail_code: 'route.build_mismatch' }), {
    status: 503, headers: { 'Retry-After': '0' },
  });

test('a client names its build, and a route unknown to a server of another build is tried again', async () => {
  const answers = [buildMismatch(), ok({ id: 'i1' }, { headers: { 'X-Hubtask-Build': '/assets/index-NEW.js' } })];
  const { fetch, calls } = recordingFetch(() => answers.shift() ?? ok({}));
  const seen: string[] = [];
  const transport = new FetchTransport({
    baseUrl: '/api/v1', fetch, clientBuild: '/assets/index-NEW.js', onServerBuild: (build) => seen.push(build),
  });

  const answer = await transport.send('POST', '/new-thing', { title: 'x' }, { timeoutMs: 1000 });

  assert.equal(answer.status, 200);
  assert.equal(calls.length, 2, 'nothing ran on the first server, so the write is sent again');
  assert.equal(new Headers(calls[0]?.init.headers).get('X-Hubtask-Client-Build'), '/assets/index-NEW.js');
  assert.deepEqual(seen, ['/assets/index-NEW.js']);
});

test('a build mismatch is tried a bounded number of times, then surfaces', async () => {
  const { fetch, calls } = recordingFetch(buildMismatch);
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch, clientBuild: '/assets/index-NEW.js' });

  await assert.rejects(transport.get('/new-thing', { timeoutMs: 1000 }), (error: unknown) =>
    error instanceof TransportError && error.detailCode === 'route.build_mismatch');
  assert.equal(calls.length, 3);
});

test('without a build of its own the client sends none, and another 503 is not retried', async () => {
  const { fetch, calls } = recordingFetch(() => new Response('{}', { status: 503 }));
  await assert.rejects(new FetchTransport({ baseUrl: '/api/v1', fetch }).get('/x', { timeoutMs: 1000 }));
  assert.equal(calls.length, 1);
  assert.equal(new Headers(calls[0]?.init.headers).get('X-Hubtask-Client-Build'), null);
});

test('a read that names its copy sends If-None-Match, and its 304 is an answer without a body', async () => {
  const { fetch, calls } = recordingFetch(() => new Response(null, { status: 304, headers: { ETag: '"m1"' } }));
  const transport = new FetchTransport({ baseUrl: '/api/v1', fetch });

  const answer = await transport.get('/meta/capabilities', { timeoutMs: 1000, ifNoneMatch: '"m1"' });

  assert.equal(new Headers(calls[0]?.init.headers).get('If-None-Match'), '"m1"');
  assert.deepEqual(answer, { status: 304, body: undefined, etag: '"m1"' });
});

test('a 304 to a read that named no copy is a failure, not an answer', async () => {
  const { fetch, calls } = recordingFetch(() => new Response(null, { status: 304 }));
  await assert.rejects(
    new FetchTransport({ baseUrl: '/api/v1', fetch }).get('/meta/capabilities', { timeoutMs: 1000 }),
    (error: unknown) => error instanceof TransportError && error.status === 304,
  );
  assert.equal(new Headers(calls[0]?.init.headers).get('If-None-Match'), null);
});

test('a refused download is a TransportError carrying the status and Retry-After', async () => {
  const { fetch } = recordingFetch(() => new Response('', { status: 429, headers: { 'Retry-After': '3' } }));
  await assert.rejects(
    () => new FetchTransport({ baseUrl: '/api/v1', fetch }).receive({ url: '/api/v1/media/m-1:content?token=t', timeoutMs: 1_000 }),
    (error: unknown) => error instanceof TransportError && error.status === 429 && error.retryAfterMs === 3_000,
  );
});
