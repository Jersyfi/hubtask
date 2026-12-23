// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The fakes ADR-0033 requires the engine to be exercisable against.
//
// They live in the package rather than in a test file because they are the first-party counterpart
// to `hubctl sync-conformance` (offline-sync.md §9): the same fakes drive the conformance run, and a
// fake that only one test file can reach is a fake that gets rewritten.

import { TransportError } from '../src/errors.ts';
import type {
  ByteReceive,
  ByteTransfer,
  TransportDocument,
  TransportDocumentHead,
  Clock,
  RequestOptions,
  Response,
  SnapshotLine,
  SnapshotOptions,
  StreamConnection,
  StreamEvent,
  StreamOptions,
  Transport,
} from '../src/ports.ts';

/** One call, as it was made. What a test asserts the headers and the deadline on. */
export interface Call {
  readonly method: string;
  readonly path: string;
  readonly body: unknown;
  readonly options: RequestOptions;
}

/**
 * FakeTransport answers from a table and records what it was asked.
 *
 * It answers *asynchronously* even though it has the answer to hand: a fake that resolves
 * synchronously hides every ordering bug a real network would expose, and the `loading` state
 * would never be observed by a test.
 */
/**
 * One scripted stream connection: either a refusal, or the events the server sends before it
 * closes the connection. `open` keeps the connection up after the last event until the engine
 * aborts it, which is what a live stream looks like between changes.
 */
export interface StreamSession {
  readonly refuse?: TransportError;
  readonly events?: readonly StreamEvent[];
  readonly open?: boolean;
}

/**
 * One scripted snapshot: the records the server writes, and whether the cursor line follows them
 * - a snapshot without one was cut short (offline-sync.md §3.1).
 */
export interface SnapshotSession {
  readonly refuse?: TransportError;
  readonly records?: readonly unknown[];
  readonly cursor?: string;
  /** Thrown by the body after its records, before any cursor: the connection lost mid-answer. */
  readonly breaks?: TransportError;
}

export class FakeTransport implements Transport {
  readonly calls: Call[] = [];
  /** Every snapshot asked for, with the body it was asked with. */
  readonly snapshots: { readonly body: unknown; readonly token?: string }[] = [];
  #snapshotSessions: SnapshotSession[] = [];

  /** Scripts the snapshots, consumed one per request. The last one repeats. */
  snapshotSessions(...sessions: SnapshotSession[]): this {
    this.#snapshotSessions = [...sessions];
    return this;
  }

  async snapshot(_path: string, body: unknown, options: SnapshotOptions): Promise<AsyncIterable<SnapshotLine>> {
    this.snapshots.push({ body, token: options.token });
    await Promise.resolve();
    const session = this.#snapshotSessions.length > 1 ? this.#snapshotSessions.shift() : this.#snapshotSessions[0];
    if (!session) throw new TransportError('offline');
    if (session.refuse) throw session.refuse;
    const records = session.records ?? [];
    const cursor = session.cursor;
    const breaks = session.breaks;
    return (async function* () {
      for (const record of records) {
        await Promise.resolve();
        yield { kind: 'record', record } as SnapshotLine;
      }
      if (breaks) throw breaks;
      if (cursor !== undefined) yield { kind: 'cursor', cursor } as SnapshotLine;
    })();
  }

  /** Every stream opened, with the cursor it was opened with - what a reconnect test asserts. */
  readonly streams: { readonly lastEventId?: string; readonly token?: string }[] = [];
  /** Every byte transfer, as it was asked for. */
  readonly transfers: ByteTransfer[] = [];
  #answers = new Map<string, unknown>();
  #etags = new Map<string, string>();
  #sequences = new Map<string, unknown[]>();
  #failures = new Map<string, Error>();
  #oneTimeFailures = new Map<string, Error>();
  #sessions: StreamSession[] = [];

  /** Sets what a path answers with, and the `ETag` it answers with where one matters. */
  answer(path: string, body: unknown, etag?: string): this {
    this.#answers.set(path, body);
    if (etag !== undefined) this.#etags.set(path, etag);
    return this;
  }

  /**
   * Sets a series of answers for one path, consumed one per call.
   *
   * Paging is the reason: a second page is the same path answering something else, and a fake
   * whose answer never changes cannot express that. The last entry repeats once the series is
   * exhausted, so a test that calls one time too many gets a stable answer rather than undefined.
   * An `Error` in the series is thrown instead of answered: the connection gone mid-walk.
   */
  answerEach(path: string, bodies: readonly unknown[]): this {
    this.#sequences.set(path, [...bodies]);
    return this;
  }

  #notModified = new Set<string>();

  /** The path answers 304 whatever the read holds: a server that answers what nobody asked. */
  notModified(path: string): this {
    this.#notModified.add(path);
    return this;
  }

  /** Sets what a path fails with. */
  fail(path: string, error: Error): this {
    this.#failures.set(path, error);
    return this;
  }

  /** The path answers again: the server came back. */
  recover(path: string): this {
    this.#failures.delete(path);
    return this;
  }

  #holds = new Map<string, { until: Promise<void>; release: () => void }>();

  /**
   * Holds a path's answers back until `release` - a slow server, so that a test can see what the
   * engine does with a second ask while the first is still on its way.
   */
  hold(path: string): this {
    let release = () => {};
    const until = new Promise<void>((resolve) => {
      release = resolve;
    });
    this.#holds.set(path, { until, release });
    return this;
  }

  /** Lets every held answer of the path through, and stops holding it. */
  release(path: string): this {
    this.#holds.get(path)?.release();
    this.#holds.delete(path);
    return this;
  }

  /**
   * Fails a path once and answers normally afterwards - which is exactly the shape of an expired
   * access token: the first call is refused, the exchange happens, the retry succeeds.
   */
  failOnce(path: string, error: Error): this {
    this.#oneTimeFailures.set(path, error);
    return this;
  }

  /** Scripts the stream connections, consumed one per open. The last one repeats. */
  streamSessions(...sessions: StreamSession[]): this {
    this.#sessions = [...sessions];
    return this;
  }

  async stream(_path: string, options: StreamOptions): Promise<StreamConnection> {
    this.streams.push({ lastEventId: options.lastEventId, token: options.token });
    await Promise.resolve();

    const session = this.#sessions.length > 1 ? this.#sessions.shift() : this.#sessions[0];
    if (!session) throw new TransportError('offline');
    if (session.refuse) throw session.refuse;

    const events = session.events ?? [];
    const signal = options.signal;
    return {
      events: (async function* () {
        for (const event of events) {
          if (signal?.aborted) return;
          await Promise.resolve();
          yield event;
        }
        if (session.open && signal && !signal.aborted) {
          await new Promise<void>((resolve) => signal.addEventListener('abort', () => resolve(), { once: true }));
        }
      })(),
    };
  }

  async transfer(transfer: ByteTransfer): Promise<void> {
    this.transfers.push(transfer);
    await Promise.resolve();
    const failure = this.#failures.get(transfer.url);
    if (failure) throw failure;
    const total = transfer.body instanceof Blob ? transfer.body.size : transfer.body.byteLength;
    transfer.onProgress?.(total, total);
  }

  /** Bytes a `receive` answers, by URL. */
  readonly received = new Map<string, Blob>();

  async receive(request: ByteReceive): Promise<Blob> {
    await Promise.resolve();
    const failure = this.#failures.get(request.url);
    if (failure) throw failure;
    const bytes = this.received.get(request.url);
    if (!bytes) throw new TransportError('problem', { status: 404 });
    return bytes;
  }

  /** Every document asked for, and what was handed back for it. */
  readonly documents: { path: string; body: unknown }[] = [];
  #documentAnswers = new Map<string, TransportDocument>();

  /** Registers what a `document` call answers for a path. */
  answerDocument(path: string, answer: TransportDocument): this {
    this.#documentAnswers.set(path, answer);
    return this;
  }

  async documentTo(path: string, body: unknown, sink: WritableStream<Uint8Array>, options: RequestOptions): Promise<TransportDocumentHead> {
    const { body: bytes, ...head } = await this.document(path, body, options);
    await new Response(bytes).body?.pipeTo(sink);
    return head;
  }

  async document(path: string, body: unknown, options: RequestOptions): Promise<TransportDocument> {
    this.documents.push({ path, body });
    await Promise.resolve();
    const failure = this.#failures.get(path);
    if (failure) throw failure;
    void options;
    return (
      this.#documentAnswers.get(path) ?? {
        body: new Blob(['']),
        contentType: 'text/csv',
        headers: new Map<string, string>(),
      }
    );
  }

  async get<T>(path: string, options: RequestOptions): Promise<Response<T>> {
    return this.#respond<T>('GET', path, undefined, options);
  }

  async send<T>(
    method: 'POST' | 'PATCH' | 'PUT' | 'DELETE',
    path: string,
    body: unknown,
    options: RequestOptions,
  ): Promise<Response<T>> {
    return this.#respond<T>(method, path, body, options);
  }

  async #respond<T>(
    method: string,
    path: string,
    body: unknown,
    options: RequestOptions,
  ): Promise<Response<T>> {
    this.calls.push({ method, path, body, options });
    // A turn of the microtask queue, so `loading` is a state a test can observe.
    await Promise.resolve();
    await this.#holds.get(path)?.until;

    const once = this.#oneTimeFailures.get(path);
    if (once) {
      this.#oneTimeFailures.delete(path);
      throw once;
    }
    const failure = this.#failures.get(path);
    if (failure) throw failure;

    // The server's revalidation: the tag the read holds is still the path's, or a 304 was scripted.
    const etag = this.#etags.get(path);
    if (this.#notModified.has(path) || (options.ifNoneMatch !== undefined && options.ifNoneMatch === etag)) {
      return { status: 304, body: undefined as T, etag };
    }

    const sequence = this.#sequences.get(path);
    if (sequence && sequence.length > 0) {
      const next = sequence.length > 1 ? sequence.shift() : sequence[0];
      if (next instanceof Error) throw next;
      return { status: 200, body: next as T, etag: this.#etags.get(path) };
    }
    return { status: 200, body: this.#answers.get(path) as T, etag: this.#etags.get(path) };
  }
}

/** A clock that does not move unless a test moves it (rule 4). */
export class FixedClock implements Clock {
  #at: number;

  constructor(at = 1_700_000_000_000) {
    this.#at = at;
  }

  now(): number {
    return this.#at;
  }

  advance(ms: number): void {
    this.#at += ms;
  }
}
