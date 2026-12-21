// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The three ports of ADR-0033 §2, and nothing else.
//
// They are narrow on purpose. A port is what the engine needs, not what an implementation offers:
// `Storage` says "put, get, delete, clear" rather than exposing IndexedDB's cursors, because the
// SQLite implementation the shells bring (ADR-0031) has none, and a port shaped by its first
// implementation is a port that has to be rewritten by its second.
//
// What is *not* here is as decided as what is. There is no `merge`, and there never will be:
// merging is the server's (ADR-0021, offline-sync.md §4), and a merge rule in this package is a
// bug against that decision rather than a feature. The engine queues, pushes, applies what the
// server answers, and surfaces the conflict for the UI to render.

/** How a request identifies itself to the server, and how long it may take. */
export interface RequestOptions {
  /**
   * The bearer the platform seam holds. It is passed per call rather than held here,
   * because a token that lives in the transport is a token that outlives a sign-out.
   */
  readonly token?: string;
  /**
   * The `Idempotency-Key` for an operation that takes one. Absent where the operation does not:
   * sending one to an endpoint that ignores it teaches a client a habit the server does not keep.
   */
  readonly idempotencyKey?: string;
  /**
   * How long the call may take, in milliseconds. **Required, with no default of "forever":** a
   * client call without a deadline is the same defect as a server one, and the failure is the same
   * - a request nobody is waiting for any more, still holding a connection.
   */
  readonly timeoutMs: number;
  /**
   * The proof of a fresh re-authentication, where a privileged operation demanded one
   * (identity.md §16).
   *
   * It travels as `X-Hubtask-Step-Up` and is consumed by the one action it is presented to, which
   * is why it is per call rather than held: a second privileged action needs a second proof. The
   * one exception the contract carves is the restore, which takes it in the request body instead —
   * an ordinary field, and nothing this option has to know about.
   */
  readonly stepUpToken?: string;
  /**
   * The `If-Match` for a write against a version the caller has read.
   *
   * Absent where the operation does not declare one, for the reason `idempotencyKey` is: a header
   * an endpoint ignores teaches a client a habit the server does not keep. A failed precondition
   * comes back as `409 version_conflict` and not as `412` - that is
   * [ADR-0025](../../../docs/adr/ADR-0025-precondition-failures.md)'s decision, taken because both
   * branches of the recovery are the same one (re-read, reapply) and a second status leading to
   * the same action is a second thing to document, translate and support for no behavioural gain.
   */
  readonly ifMatch?: string;
  /**
   * The `If-None-Match` of a read that holds a copy: the tag of that copy. A `304` is then an
   * answer - status `304`, no body - and only then; without it a `304` is a failure.
   */
  readonly ifNoneMatch?: string;
  /**
   * The media type a `document` asks for, where one operation answers several files - the time
   * export's CSV or spreadsheet. Absent, the default list stands; the other calls ignore it.
   */
  readonly accept?: string;
  /** Lets a caller abandon the call for its own reasons, on top of the deadline. */
  readonly signal?: AbortSignal;
}

/** What came back: the status, the parsed body, and the entity tag if the server sent one. */
export interface Response<T> {
  readonly status: number;
  readonly body: T;
  readonly etag?: string;
}

/**
 * One server-sent event, as the stream framed it: the cursor, the entity, and one change record -
 * or the server's `retry` alone, with empty data.
 */
export interface StreamEvent {
  /** The `id` field: the cursor after this record. What a reconnect sends back as `Last-Event-ID`. */
  readonly id?: string;
  /** The `event` field: the entity the record is about. */
  readonly event?: string;
  /** The `data` lines, joined: one change record, as JSON text, or empty. Parsing it is the engine's. */
  readonly data: string;
  /** The `retry` field, when the server suggested a reconnect delay, in milliseconds. */
  readonly retryMs?: number;
}

/** How a stream is opened. */
export interface StreamOptions {
  readonly token?: string;
  /** The cursor to resume from, sent as `Last-Event-ID`. Absent means "from now". */
  readonly lastEventId?: string;
  /**
   * How long establishing the connection may take - the headers, not the body. A stream is a
   * response that does not end, so the deadline every other call has would kill every stream;
   * what it bounds instead is the wait for the server to answer at all.
   */
  readonly connectTimeoutMs: number;
  /**
   * How long the body may stay silent before the connection is treated as dead. The server sends
   * a heartbeat comment well inside this, so silence for longer is a proxy that dropped the
   * connection without saying so.
   */
  readonly idleTimeoutMs: number;
  /** How the caller ends the stream. */
  readonly signal?: AbortSignal;
}

/**
 * An open stream: the events as they arrive, until the server closes the connection, the caller
 * aborts, or the idle deadline passes. Ending is not an error; the engine reconnects with the last
 * cursor it saw.
 */
export interface StreamConnection {
  readonly events: AsyncIterable<StreamEvent>;
}

/**
 * The bytes of an upload, and where they go.
 *
 * The URL is absolute and is the server's - a presigned bucket URL, or this server's content
 * route - and this is the one request that may leave for an address the engine did not compose.
 * It carries **no bearer**: the URL is its own credential, and a bearer sent to a bucket would be
 * a bearer leaked to a third party.
 */
export interface ByteTransfer {
  readonly url: string;
  readonly method: 'PUT';
  readonly body: Blob | ArrayBuffer | Uint8Array;
  readonly contentType?: string;
  /** Sized by the bytes rather than by the API's deadline: a large file takes as long as it takes. */
  readonly timeoutMs: number;
  readonly signal?: AbortSignal;
  /** Called as bytes leave, and once more at the end with `sent === total`. */
  readonly onProgress?: (sent: number, total: number) => void;
}

/**
 * Bytes fetched from an absolute URL the server handed over - a media object's download target -
 * for a viewer that draws them itself. The URL is its own credential, like a transfer's: no bearer.
 */
export interface ByteReceive {
  readonly url: string;
  /** Sized by the expected bytes, like a transfer's. */
  readonly timeoutMs: number;
  readonly signal?: AbortSignal;
}

/** One line of the initial synchronisation: a change record, or the cursor line that ends it. */
export type SnapshotLine =
  | { readonly kind: 'record'; readonly record: unknown }
  | { readonly kind: 'cursor'; readonly cursor: string };

/** How the initial synchronisation is asked for: the device, and how long the whole may take. */
export interface SnapshotOptions {
  readonly token?: string;
  /** The wait for the headers, as on a stream. */
  readonly connectTimeoutMs: number;
  /** The silence between lines the response may leave, as on a stream. */
  readonly idleTimeoutMs: number;
  readonly signal?: AbortSignal;
}

/**
 * Transport is the seam between the engine and a server. `@hubtask/api-client` supplies the types
 * it is parameterised with; an in-memory fake supplies it in tests, which is what makes the engine
 * exercisable headlessly - the hard requirement ADR-0033 places on it, and the first-party
 * counterpart to `hubctl sync-conformance`.
 */
export interface Transport {
  /** A read. The path is relative to the API base; the query is already encoded into it. */
  get<T>(path: string, options: RequestOptions): Promise<Response<T>>;
  /** A write. `method` is the verb the contract declares for the operation. */
  send<T>(
    method: 'POST' | 'PATCH' | 'PUT' | 'DELETE',
    path: string,
    body: unknown,
    options: RequestOptions,
  ): Promise<Response<T>>;
  /**
   * A response that does not end: `GET /stream` as `text/event-stream`, read from the body as it
   * arrives. Resolves once the server has accepted the connection; a refusal - `503` with
   * `Retry-After`, `410 sync.cursor_too_old`, `401` - rejects with a `TransportError` like any
   * other call, so the engine has one shape to decide on.
   */
  stream(path: string, options: StreamOptions): Promise<StreamConnection>;
  /**
   * The initial synchronisation as one response: `POST /sync:snapshot`, `application/x-ndjson`,
   * read line by line as it arrives and handed over one line at a time - the records in the
   * walk's order, and the cursor as the last line (`offline-sync.md` §3.1). A response that ends
   * without a cursor line was cut short, and the iterable simply ends; deciding what that means
   * is the engine's. A refusal rejects with a `TransportError` like any other call.
   */
  snapshot(path: string, body: unknown, options: SnapshotOptions): Promise<AsyncIterable<SnapshotLine>>;
  /**
   * A body that is bytes, to an absolute URL the server handed over. Resolves when the bytes
   * are stored; rejects with a `TransportError` otherwise.
   */
  transfer(transfer: ByteTransfer): Promise<void>;
  /**
   * The bytes behind a download URL the server handed over, with no bearer and no cookie. Rejects
   * with a `TransportError` when they do not arrive.
   */
  receive(request: ByteReceive): Promise<Blob>;
  /**
   * A response that is a **document rather than data**: `POST /views/{id}:export`, which answers
   * CSV, JSON or an iCalendar file for a person to keep.
   *
   * It is a `POST` for the reason `/search` is — what a view selects is the caller's content, and a
   * query string travels through access logs, proxies and browser history — so it cannot be a
   * navigation, and a navigation is what a browser downloads by. Hence a request that carries a
   * bearer like every other and hands back bytes.
   *
   * The headers come back with them because one of them is the answer: `Export-Truncated` says the
   * file is the first page of a larger result, and a client that dropped it would hand somebody a
   * file that looks complete. They are handed over as a map rather than interpreted here — what
   * `Export-Truncated` means is the application's business, not the transport's.
   */
  document(path: string, body: unknown, options: RequestOptions): Promise<TransportDocument>;
  /**
   * `document`, with the bytes written into `sink` as they arrive rather than held: a whole
   * workspace does not fit in a tab's memory. The sink is touched only once the server answered
   * `2xx`, so a refusal - a step-up asked for, a renewal - leaves it for the repeat; a body that
   * breaks off aborts it. Closing it after the last byte is the transport's.
   */
  documentTo(path: string, body: unknown, sink: WritableStream<Uint8Array>, options: RequestOptions): Promise<TransportDocumentHead>;
}

/** What the answer said about a document whose bytes went into a sink. */
export interface TransportDocumentHead {
  readonly contentType?: string;
  /** From `Content-Disposition`, where the server named one. */
  readonly fileName?: string;
  /** Lower-cased header names to values, for the few a caller has to read. */
  readonly headers: ReadonlyMap<string, string>;
}

/** Bytes, what they are, what they should be called, and what the answer said about them. */
export interface TransportDocument {
  readonly body: Blob;
  readonly contentType?: string;
  /** From `Content-Disposition`, where the server named one. */
  readonly fileName?: string;
  /** Lower-cased header names to values, for the few a caller has to read. */
  readonly headers: ReadonlyMap<string, string>;
}

/**
 * Storage is the local store. Typed as a key-value store over the record shapes in `schema.ts`,
 * because that is the intersection of IndexedDB and SQLite - and the intersection is the honest
 * port when two implementations are already known.
 *
 * Three implementations ship with the package: `IndexedDbStorage`, one database per API
 * origin and account, which the browser platform seam supplies; `SqliteStorage`, the shells'
 * encrypted copy behind their commands, which the desktop seam supplies; and `MemoryStorage`,
 * which the tests and the conformance runner use. `test/storage.test.ts` holds all three to the
 * same promises.
 */
export interface Storage {
  get<T>(collection: string, id: string): Promise<T | undefined>;
  put<T>(collection: string, id: string, value: T): Promise<void>;
  delete(collection: string, id: string): Promise<void>;
  /**
   * Deletes the record only where `same` answers yes for what is held, in one step that no other
   * write of the record comes between - so a record another tab rewrote since it was read is
   * never deleted. Answers whether it deleted. `same` reads; it must not write, and it answers at
   * once: an awaited promise would end IndexedDB's transaction before the delete.
   */
  deleteIf<T>(collection: string, id: string, same: (held: T) => boolean): Promise<boolean>;
  /** Everything in one collection. The engine reads whole collections, never ranges. */
  all<T>(collection: string): Promise<readonly T[]>;
  /**
   * The collections that hold at least one record. A subtree deletion and an access revocation
   * walk every collection for what points under the root (`offline-sync.md` §6), and the engine
   * does not know which entities a newer server has sent it (§9.7).
   */
  collections(): Promise<readonly string[]>;
  /**
   * Removes everything. Sign-out deletes the store completely on every platform
   * (`offline-sync.md` §9.6, ADR-0033 §4), so this is a promise rather than a convenience: the
   * IndexedDB store deletes its database rather than emptying it.
   */
  clear(): Promise<void>;
}

/**
 * Clock is the port rule 4 exists for, on this side of the wire too. A test that cannot fix the
 * time is a test that will flake, and a deadline is exactly the kind of thing that flakes.
 */
export interface Clock {
  /** Milliseconds since the epoch. */
  now(): number;
}

/** The clock production uses. The only place in this package that reads the machine's time. */
export const systemClock: Clock = { now: () => Date.now() };
