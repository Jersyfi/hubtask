// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The seam every component reads through, and the subscription API a framework binds to.
//
// Behind it sit the replica - the store, the device, the clock, the initial synchronisation and
// the delta, the stream applied to the copy - and the queue, and a component sees none of them: it
// subscribes to a resource and is told about every state it can be in, and it never learns that a
// Transport or a Storage exists. Without a store attached the engine is online-only: a call goes
// straight to the Transport.
//
// No Svelte, and nothing framework-shaped. The subscription is a function that takes a listener
// and returns an unsubscribe - the smallest thing runes, signals or a React hook can all wrap, and
// the reason this package can be exercised headlessly at all (ADR-0033 §2).

import { TransportError } from './errors.ts';
import type { ByteReceive, ByteTransfer, Clock, RequestOptions, Response, Storage, Transport } from './ports.ts';
import { systemClock } from './ports.ts';
import type { ChangeRecord } from './schema.ts';
import { META, Replica, collectionOf } from './replica.ts';
import { boundedIdentity, mintUuidV7, type DeviceIdentity } from './device.ts';
import { HybridClock, formatHlc } from './hlc.ts';
import { Queue, mutationOf, namesElement, placeOf, rewriteOf, subjectOf } from './queue.ts';
import type { PendingMutation, QueueState, QueuedWrite, SyncMutationResult } from './schema.ts';

/** How long a read may take before it is abandoned. A number, because "no deadline" is not one. */
export const DEFAULT_TIMEOUT_MS = 10_000;

/** How long the stream may take to answer with its headers. The body is meant never to end. */
export const DEFAULT_CONNECT_TIMEOUT_MS = 15_000;
/**
 * How long the stream may stay silent before the connection is treated as dead.
 *
 * Comfortably longer than the server's heartbeat, so an idle workspace is not a reconnect loop,
 * and short enough that a proxy which dropped the connection without saying so is noticed in under
 * a minute rather than never.
 */
export const DEFAULT_IDLE_TIMEOUT_MS = 45_000;
/** The first wait after a failed connection, doubling up to the ceiling. */
export const RECONNECT_BASE_MS = 1_000;
/** The longest the engine waits between attempts. A tab left open overnight still comes back. */
export const RECONNECT_MAX_MS = 30_000;
/** How many refusals by the limiter in a row a read or a write meets before its caller is told. */
const REFUSED_TRIES = 6;
/** The longest wait the server may name for a refusal the engine still asks again by itself. */
const REFUSED_LONGEST_WAIT_MS = 5_000;
/** The wait a refusal by the limiter names, at least a second: none named counts as one. */
const refusedWait = (error: TransportError): number => Math.max(error.retryAfterMs ?? 0, 1_000);
/**
 * The wait, before its spread, after which a refusal is asked again - or nothing: a longer wait is
 * the caller's to say, and so is the sixth refusal in a row.
 */
const askAgainAfter = (error: TransportError, refusals: number): number | undefined => {
  const named = refusedWait(error);
  return named > REFUSED_LONGEST_WAIT_MS || refusals >= REFUSED_TRIES ? undefined : named;
};
/**
 * What a request of a session that ended fails with: the failure of a stopped request. After
 * `reset` or `release` the token may be the next person's, so nothing the last one asked goes out.
 */
const sessionEnded = (session: AbortSignal): TransportError => new TransportError('timeout', { cause: session.reason });
/** The caller's signal and its session's, as one. */
const stopOf = (signal: AbortSignal | undefined, session: AbortSignal): AbortSignal =>
  signal ? AbortSignal.any([signal, session]) : session;
/** The limiter's levels that count a signed-in caller: its token, its workspace's ceiling, its workspace. */
const SIGNED_IN_LEVELS: ReadonlySet<string> = new Set(['credential', 'token', 'tenant']);
/**
 * A write the rate limiter refused on a signed-in caller's budget. The limiter answers before
 * anything reads or stores the request, the idempotency guard included, so it never ran and may be
 * sent again unchanged (RFC 9110 §9.2.2, offline-sync.md §1). A use case's own 429 carries its own
 * code; a request without a bearer - a sign-in, a public form - spends the address's budget against
 * guessing, which is not asked again.
 */
const refusedByLimiter = (cause: unknown, bearer: string | undefined): cause is TransportError =>
  cause instanceof TransportError && cause.status === 429 && cause.detailCode === 'access.rate_limit_exceeded' &&
  bearer !== undefined && SIGNED_IN_LEVELS.has(cause.params?.['level'] ?? '');
/** The server's code for a stream refused at a cap: the server is up and busy. */
const STREAM_REFUSED = 'sync.stream_unavailable';
/** Why the stream is not attached, where it is known: refused at the server's cap. */
export type ConnectionPause = 'refused';
/** How many records one delta page asks for. The contract's default, and well under its maximum. */
export const PULL_PAGE_SIZE = 500;
/** How many mutations one push carries at most: the contract's `maxItems`. */
export const PUSH_BATCH = 500;

/**
 * How far a copy may grow before it holds less than everything (offline-sync.md §1): past
 * `records` counted records, the copy holds the containers `containers` names instead, most wanted
 * first, and reads the rest from the server. The application's, like `pathsFor`: which records
 * count and which containers a person wants are what the engine does not know. A copy of one
 * container is never narrowed further.
 */
export interface ReplicaBound {
  readonly records: number;
  readonly counts: (record: ChangeRecord) => boolean;
  readonly containers: () => Promise<readonly string[]>;
}

/** What a narrowed copy holds: the containers, and how many of them the bound let fit. */
interface HeldScope {
  readonly containers: readonly string[];
  readonly fit?: number;
}

const SCOPE = 'scope';
const OUTGROWN = Symbol('outgrown');

/**
 * A captured file's upload deadline, sized by its bytes: a floor of 32 kB/s - slower than that
 * has stopped rather than slowed - over a base for the round trip.
 */
const CAPTURE_BASE_MS = 30_000;

/**
 * How many pushes a restaging refused for quota waits while a staging of the same file the server
 * would not delete may hold that quota: a guess, since only the day's sweep frees it.
 */
const QUOTA_WAITS = 3;

/** The server's refusal of a staging past the workspace's storage (`quota.Exceeded`). */
const QUOTA_REFUSAL = 'capacity.media_bytes';

const CAPTURE_FLOOR_BYTES_PER_SECOND = 32 * 1000;
/** The snapshot's silence between lines: the server writes rows as it reads them. */
export const DEFAULT_SNAPSHOT_IDLE_MS = 60_000;
/**
 * How many times a snapshot may end without its cursor line before the engine walks the pages
 * instead. A stream cut short once is a network; twice is a response this connection cannot carry
 * whole, and a thousand small requests is what the page walk exists for.
 */
export const SNAPSHOT_ATTEMPTS = 2;

/**
 * Every state a resource can be in, as one union rather than three booleans.
 *
 * Three booleans have eight combinations and four of them are nonsense - loading *and* failed,
 * neither loading nor loaded nor failed. A union has exactly the states that exist, and a caller
 * that forgets one does not compile.
 */
export type ResourceState<T> =
  | { readonly status: 'idle' }
  | { readonly status: 'loading' }
  | {
      readonly status: 'ready';
      readonly data: T;
      readonly at: number;
      /**
       * Where the data came from: the server, or the replica while the server could not be
       * reached. Two values rather than an optional that means two things - a screen
       * marks a replica state as of the store's last synchronisation, and a write against a
       * replica state has no `etag` to state. The first server answer after a reconnect replaces
       * a replica state.
       */
      readonly source: 'server' | 'replica';
      /**
       * The `ETag` the server sent with this read, where it sent one.
       *
       * It is handed to the caller rather than applied behind their back: a write goes to a path,
       * a read came from a path, and the two are usually but not always the same one. The engine
       * attaching the tag it happens to hold would be right until the first operation where they
       * differ, and wrong silently.
       */
      readonly etag?: string;
    }
  | { readonly status: 'failed'; readonly error: TransportError };

export type Listener<T> = (state: ResourceState<T>) => void;
export type Unsubscribe = () => void;

/** What a resource is: where to read it, and how long that may take. */
export interface ResourceRequest {
  /** The path under the API base, query already encoded. */
  readonly path: string;
  readonly timeoutMs?: number;
  /**
   * The request document, for the two reads of this API that are `POST`s.
   *
   * `/items:query` and `/search` read - nothing is written and the same request may be repeated -
   * and they are `POST` deliberately: a query is a document rather than a set of parameters, and
   * what somebody is searching for is their content, which a query string would carry through
   * access logs, proxies and browser history (`security.md` §9, ADR-0018).
   *
   * Present means the read is a `POST`; absent means it is a `GET`. It changes nothing else: such
   * a resource is subscribed to, refreshed, paged and cached exactly like any other, and it
   * invalidates nothing, because it wrote nothing.
   */
  readonly body?: unknown;
  /**
   * Ask again with the held copy's tag in `If-None-Match`, and keep that copy on a `304`.
   *
   * Only a copy this engine read from the server and still holds is named: none after a reset,
   * none from the replica, none over more than one page. A `304` to a read that named none is a
   * failure, never an answer.
   */
  readonly revalidate?: boolean;
}

/**
 * The envelope every paged read of this API answers with (`api-guidelines.md` §5).
 *
 * The engine knows this shape and only this one. That is not a merge rule - merging is the
 * server's (ADR-0021) - it is the contract's pagination envelope, and concatenating a page onto
 * the page before it is what "load more" means rather than a resolution of anything.
 */
interface Paged {
  readonly data: readonly unknown[];
  readonly page?: { readonly next_cursor?: string | null; readonly has_more?: boolean };
}

/**
 * stableKey turns a request into the string two callers asking the same question share.
 *
 * Keys are sorted, because `{a, b}` and `{b, a}` are one query and two `JSON.stringify` results -
 * and a board that subscribed twice to one column would load it twice and show whichever answer
 * arrived last.
 */
function stableKey(value: unknown): string {
  if (value === null || typeof value !== 'object') return JSON.stringify(value) ?? 'null';
  if (Array.isArray(value)) return `[${value.map(stableKey).join(',')}]`;
  const entries = Object.entries(value as Record<string, unknown>)
    .filter(([, v]) => v !== undefined)
    .sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0));
  return `{${entries.map(([k, v]) => `${JSON.stringify(k)}:${stableKey(v)}`).join(',')}}`;
}

/** What a write takes beyond its method, path and body. */
export interface MutateOptions {
  readonly idempotencyKey?: string;
  readonly timeoutMs?: number;
  /** The version the caller read. A stale one is refused rather than silently overwriting. */
  readonly ifMatch?: string;
  /**
   * The proof a privileged action demanded (identity.md §16), consumed by the one action it is presented to.
   *
   * Per call and never held: a second privileged action needs a second proof, and an engine that
   * kept one would be an engine quietly answering the second demand with the first answer.
   */
  readonly stepUpToken?: string;
  /**
   * Which held reads this write makes stale, as path prefixes.
   *
   * Omitted means all of them, and that is the safe default rather than the lazy one: a write
   * whose effects nobody declared is a write whose effects nobody knows, and showing a stale row
   * is worse than reloading one that did not change. Naming the prefixes turns a correct-but-broad
   * default into a precise one - which is what a board of five columns needs, because a drag that
   * reordered one row must not reload the other four.
   *
   * A prefix matches a path, so `/containers` covers `/containers?cursor=…` and
   * `/containers/{id}` alike; the document half of a query key is not matched against, because a
   * write does not know which questions it changed the answer to.
   *
   * Two marks make a name precise where a prefix is too wide - a retitled entry must not re-read
   * its comments, reminders, attachments and series, none of which moved:
   * a trailing `$` names the path itself and not what hangs under it - `/items/{id}$` is the
   * entry's document, with or without a query string, and not `/items/{id}/comments` - and `*`
   * stands for one segment, so a star in place of the id under `/items/` names every thread a
   * screen holds open. See `matchesPath`.
   */
  readonly invalidates?: readonly string[];
  /**
   * Lets the caller stop waiting: a person pressed *Stop* on a request they are watching. Passed
   * to the transport, which ends the request; the server's context ends with it. A write that was
   * queued rather than sent is not stopped by it - it is no longer this call's to stop.
   */
  readonly signal?: AbortSignal;
  /**
   * The call is a read sent as a `POST` - a search, a preview, an evaluation: it changes nothing,
   * so it is never queued and makes nothing stale, and a refusal by the limiter (`429`) is asked
   * again by the rule of a read while the caller awaits it and its `signal` has not stopped it.
   * Never set on a call that changes anything: a write is sent again after the limiter's own
   * refusal only, never after a 429 a use case answered.
   * Taken on a `POST` only; any other method with it is refused before it is sent.
   */
  readonly read?: boolean;
}

/** What `refresh` takes beyond the request. */
export interface RefreshOptions {
  /**
   * The caller paces the limiter's refusals itself, as the board's pictures do: a `429` is answered
   * at once instead of being asked again here.
   */
  readonly paced?: boolean;
}

/**
 * How the change stream is listened to, and what a record means to this application.
 *
 * `pathsFor` is the whole reason this is a parameter rather than a table inside the engine: the
 * engine must not learn what a hub is (ADR-0033 §2). It is handed a record and answers with the
 * path prefixes that record makes stale — `/items/{id}` for an entry, the container's subtree for
 * a container, nothing at all for an entity this client does not read.
 */
export interface ListenOptions {
  /**
   * What a record makes stale, as path prefixes - with `$` and `*` as `MutateOptions.invalidates`
   * takes them. Empty means "this record changes nothing here".
   */
  readonly pathsFor: (record: ChangeRecord) => readonly string[];
  /** The stream's path. The contract's is `/stream`, and there is no reason to name another. */
  readonly path?: string;
  readonly connectTimeoutMs?: number;
  readonly idleTimeoutMs?: number;
  /**
   * Every record, before it is acted on. For a client that wants to show "somebody changed this"
   * rather than only re-read it. It is a notification and not a hook: what it returns is ignored,
   * because a listener that could veto an invalidation would be a merge rule in another shape.
   */
  readonly onRecord?: (record: ChangeRecord) => void;
  /**
   * Whether a record cannot change a read's answer though `pathsFor` names its path - the
   * application's, like `pathsFor`, and asked only of a read that holds an answer. One person's
   * bulk move in one collection then reloads that collection's board, not every board open in the
   * workspace. A read it is not sure of is stale.
   */
  readonly unaffected?: (record: ChangeRecord, request: ResourceRequest, data: unknown) => boolean;
  /**
   * How long the records of a burst are gathered before the reads they make stale are reloaded,
   * once each. Zero, the default, reloads on each record.
   */
  readonly batchMs?: number;
  /**
   * Whether the stream is attached, called when that changes and not otherwise.
   *
   * `true` the moment the server accepts the connection, `false` when an attempt fails and the
   * engine is about to wait and try again. A clean close the engine reconnects through is not a
   * change: what the caller is being told is whether the connection is *working*, and a
   * deployment closing a stream that is straight back up never stopped working.
   *
   * The alternative - turning "reconnecting" into "live" **when the first record arrives** - is
   * wrong. A record arriving proves the stream delivers; it is not the definition of being
   * connected, so an open and idle stream - the normal state of a workspace nobody else is writing
   * in - would read *Reconnecting…* for as long as nobody changed anything. Only this loop knows
   * the connection's state, so this loop says it.
   *
   * `reason` is `'refused'` when the server refused the stream at its cap (`503`
   * `sync.stream_unavailable`): the server is up and every turn still pulls the changes, so the
   * caller can say "live updates paused" rather than "reconnecting".
   */
  readonly onConnection?: (isOpen: boolean, reason?: ConnectionPause) => void;
  /**
   * A number in [0, 1) that spreads the waits before a reconnection - after a drain, a failure or
   * a refusal at the server's stream cap - injected so a test can fix it. The default is `Math.random`: it schedules, it identifies nothing.
   */
  readonly random?: () => number;
  /**
   * How the engine waits between attempts, injected so a test does not spend the wait.
   *
   * The default is a timer that ends early when the listener is stopped — a tab closing must not
   * be held open by a thirty-second backoff nobody is waiting for any more. `reconnect` ends either
   * early too, unless the server named the wait in `Retry-After`.
   */
  readonly wait?: (ms: number) => Promise<void>;
}

/**
 * A refused credential, as this package recognises one: `401`, and nothing else. A `403` is a
 * permission and not a session - refreshing on one would be a client asking for a better answer
 * to a question it already got right.
 */
function isRefusal(cause: unknown): boolean {
  return cause instanceof TransportError && cause.status === 401;
}

export interface SyncEngineOptions {
  readonly transport: Transport;
  /** Injected, so a test can fix the time a `ready` state is stamped with (rule 4). */
  readonly clock?: Clock;
  /**
   * How the bearer is obtained, asked for per call rather than held.
   *
   * A function rather than a string, and that is the whole point: the token is the platform seam's,
   * it is refreshed behind this package's back, and a copy taken at construction is a
   * copy that keeps working after a sign-out.
   */
  readonly token?: () => string | undefined;
  /**
   * Called when the server refuses the credential - any request, any resource.
   *
   * This is the only place that sees every `401`, which is why the hook is here rather than in a
   * caller: a client that noticed a rejected token on one screen and not on another would keep
   * making requests with a credential it already knows is dead. It is a callback and not a
   * policy - what happens next (clear the token, remember the path, show the sign-in screen) is
   * the application's, and this package holds no opinion about screens.
   */
  readonly onUnauthorized?: () => void;
  /**
   * How a read is answered from the replica while the server cannot be reached.
   *
   * The application's, like `pathsFor`: the engine does not learn which path is a list of what.
   * Handed the request and the store, it answers the document the path would have answered - the
   * tree, one node, a level's entries in the server's order - or `undefined` for a path the
   * replica cannot answer, which is then `failed` as before. Asked only for a read that failed to
   * *reach* the server; a refusal the server answered is the server's answer.
   */
  readonly storeFor?: (request: ResourceRequest, storage: Storage) => Promise<unknown>;
  /**
   * What a write becomes when it has to be queued: the mutation `:push` takes, without its
   * clocks, or nothing for a write that cannot be made offline - which is then performed directly
   * as before, and fails in front of the person if the server cannot be reached. The
   * application's, like `pathsFor`: it knows that `PATCH /items/{id}` is an `ITEM_PATCH` and the
   * engine does not. Handed the store for a write that needs the copy - a reorder minting its
   * rank between two neighbours - and a way to mint an identifier.
   */
  readonly mutationFor?: (
    method: 'POST' | 'PATCH' | 'PUT' | 'DELETE',
    path: string,
    body: unknown,
    helpers: { readonly storage: Storage; readonly mintId: () => string },
  ) => Promise<QueuedWrite | undefined>;
  /**
   * Called when a request meets a `401`, to exchange the refresh token for the next pair.
   *
   * `true` means a new credential is held and the request is retried **once**; `false` means the
   * session is over and `onUnauthorized` follows; a rejection means the exchange did not happen
   * (shed for load, not reached) - the request fails with it and the session stays. The exchange itself is the application's - this
   * package knows there is one and never what it presents - and it happens here rather than in
   * every store for a reason that is not tidiness: presenting a retired refresh token is theft as
   * far as the server is concerned and costs the whole family (`security.md` §5, T-01), so ten
   * concurrent requests meeting one expired access token have to share **one** exchange. That is
   * what the single-flight below is for.
   */
  readonly onRefresh?: () => Promise<boolean>;
  /**
   * Where a listener's throw goes. Each listener is called in its own guard, so one screen's
   * failure leaves the others told; by default the throw is thrown again in a microtask, where the
   * application's crash logging sees it.
   */
  readonly onListenerError?: (error: unknown) => void;
  /**
   * Opens a live document's WebSocket (offline-sync.md §13) at a path under the API, with the
   * protocols given. The application's, because the address is the page's origin; the bearer is
   * added here, as the subprotocol a browser can carry it in, and nowhere else.
   */
  readonly socket?: (path: string, protocols: string[]) => unknown;
  /** Where a copy stops holding everything. None: the copy holds everything the caller may read. */
  readonly bound?: ReplicaBound;
  /**
   * Whether the store is the installed apps' encrypted copy, which may hold a file captured
   * offline until it can be uploaded (offline-sync.md §1). The browser's copy is not encrypted
   * and holds no file: there a capture without the server is refused, `sync.needs_connection`.
   */
  readonly holdsFiles?: boolean;
  /**
   * How a store without a cursor is filled. `snapshot` (the default) reads one response, which a
   * connection ending early leaves with no cursor - the next start begins again. `pages` walks
   * `:pull` from nothing and holds each page's cursor, so a walk cut short - the network, the
   * app closed - resumes after the last page it held (offline-sync.md §3.1, SY-B). The installed
   * apps walk pages: their copy is the offline promise, and a phone is cut short more often.
   */
  readonly firstSynchronisation?: 'snapshot' | 'pages';
  /**
   * A number in [0, 1) that spreads the wait before a read the limiter refused is asked again,
   * injected so a test can fix it. The default is `Math.random`: it schedules, it identifies nothing.
   */
  readonly random?: () => number;
  /** How the engine waits before asking a refused read again, injected so a test does not spend the wait. */
  readonly wait?: (ms: number) => Promise<void>;
}

/** The subprotocol the server answers a live document with, and the prefix that carries a bearer. */
export const LIVE_SUBPROTOCOL = 'hubtask.v1';
export const LIVE_BEARER_PREFIX = 'hubtask.bearer.';
const LIVE_GENERATION_PREFIX = 'hubtask.generation.';

/** The close code the server ends a live connection with once its credential no longer holds. */
export const LIVE_CLOSE_UNAUTHENTICATED = 4401;

/**
 * SyncEngine is the client's only door to a server.
 *
 * It **never merges**. Merging is the server's (ADR-0021, `offline-sync.md` §4): this applies what
 * the server answers and surfaces a conflict for the UI to render. A merge rule appearing in this
 * package is a bug against that decision rather than a feature, which is why there is no seam
 * here one could be added behind.
 */
export class SyncEngine {
  readonly #transport: Transport;
  readonly #clock: Clock;
  readonly #token: () => string | undefined;
  /** One entry per path, so two components asking for the same thing share one state. */
  readonly #resources = new Map<string, ResourceEntry<unknown>>();
  /** The reads a batch of stream records made stale, and the batch's end (`batchMs`). */
  readonly #due = new Set<string>();
  #dueTimer: ReturnType<typeof setTimeout> | undefined;
  readonly #onUnauthorized: () => void;
  readonly #onListenerError: (error: unknown) => void;
  /** The writes on their way, direct or pushed, by what they invalidate: `undefined` covers everything. */
  readonly #writing = new Set<{ readonly invalidates: readonly string[] | undefined }>();
  /** The `refresh` calls awaiting a first read held behind a write. */
  readonly #heldBack = new Set<() => void>();
  /** The resources a write that timed out covered: it may have been applied, so they are read again once a call is answered. */
  readonly #owed = new Set<string>();
  readonly #onRefresh: () => Promise<boolean>;
  readonly #storeFor: ((request: ResourceRequest, storage: Storage) => Promise<unknown>) | undefined;
  readonly #mutationFor: SyncEngineOptions['mutationFor'];
  readonly #socket: SyncEngineOptions['socket'];
  readonly #bound: ReplicaBound | undefined;
  /** The containers a narrowed copy holds; none held means everything. */
  #scope: HeldScope | undefined;
  readonly #holdsFiles: boolean;
  readonly #snapshotFirst: boolean;
  readonly #random: () => number;
  readonly #wait: (ms: number) => Promise<void>;
  /** The queue, once a store is attached. */
  #queue: Queue | undefined;
  /** Whether the last call reached the server: the other half of offline-sync.md §1's write rule. */
  #reachable = true;
  /** The direct writes made while an earlier one waits after the limiter's refusal (`#write`). */
  #chain: WriteChain | undefined;
  /** Stopped at `reset` and `release`: what the session that ended still waits to send ends with it. */
  #session = new AbortController();
  /**
   * The push in flight with its session, so that a second trigger of the same session joins it
   * rather than racing it, and the next session's never joins the last one's.
   */
  #pushing: { readonly session: AbortSignal; readonly done: Promise<void> } | undefined;
  /** What the queue's subscribers were last told, and who they are. */
  #queueState: QueueState = { count: 0, pushing: false, rejected: [], conflicts: [] };
  readonly #queueListeners = new Set<(state: QueueState) => void>();

  /** The exchange in flight, so that concurrent refusals share one rather than racing. */
  #renewal: Promise<boolean> | undefined;
  /** The replica, once a store is attached. Absent means online-only. */
  #replica: Replica | undefined;
  #device: DeviceIdentity | undefined;
  #hlc: HybridClock | undefined;
  /** Ends the stream connection of each running listen loop, so its next turn catches up at once. */
  readonly #turns = new Set<() => void>();
  /** Ends the wait of each listen loop waiting to reconnect, where the network returning may end it. */
  readonly #waits = new Set<() => void>();

  constructor(options: SyncEngineOptions) {
    this.#transport = options.transport;
    this.#clock = options.clock ?? systemClock;
    this.#token = options.token ?? (() => undefined);
    this.#onUnauthorized = options.onUnauthorized ?? (() => {});
    this.#onListenerError = options.onListenerError ?? ((error) => queueMicrotask(() => {
      throw error;
    }));
    // No refresher: a `401` ends the session at once, which is what a
    // client holding a credential somebody typed can honestly do.
    this.#onRefresh = options.onRefresh ?? (async () => false);
    this.#storeFor = options.storeFor;
    this.#mutationFor = options.mutationFor;
    this.#socket = options.socket;
    this.#bound = options.bound;
    this.#holdsFiles = options.holdsFiles === true;
    this.#snapshotFirst = options.firstSynchronisation !== 'pages';
    this.#random = options.random ?? Math.random;
    this.#wait = options.wait ?? ((ms) => new Promise((resolve) => setTimeout(resolve, ms)));
  }

  /**
   * A live document's socket, its bearer asked for now and carried as the subprotocol - never in
   * the address (security.md §9). A refreshed token reaches the next connection, since the editor
   * asks for a new socket on every reconnect. Refused with `sync.needs_connection` where the
   * application gave no way to open one.
   *
   * The server closes a held connection with 4401 once its credential no longer holds; the pair
   * is then renewed, as a refused call's is, so the editor's reconnect carries a fresh bearer -
   * and a pair that cannot be renewed ends the session rather than leaving a page retrying a
   * dead token unseen.
   *
   * `stated` is what the document holds - `none`, `legacy` or its generation's digits - offered as
   * a further subprotocol. A caller that leaves it out is an older client to the server and may
   * only read a document of a drawn generation (page-restore.md §3.5).
   */
  liveSocket<T>(path: string, stated?: string): T {
    if (!this.#socket) throw new TransportError('offline', { code: 'sync.needs_connection' });
    const token = this.#token();
    const protocols = [LIVE_SUBPROTOCOL, ...(token ? [LIVE_BEARER_PREFIX + token] : []), ...(stated ? [LIVE_GENERATION_PREFIX + stated] : [])];
    const socket = this.#socket(path, protocols);
    const events = socket as { addEventListener?: (type: string, listener: (event: { code?: number }) => void) => void };
    events.addEventListener?.('close', (event) => {
      if (event.code !== LIVE_CLOSE_UNAUTHENTICATED) return;
      void this.#renew().then((renewed) => {
        if (!renewed) this.#onUnauthorized();
      });
    });
    return socket as T;
  }


  /** Whether a file captured offline waits in this copy (`holdsFiles`). */
  get holdsFiles(): boolean {
    return this.#holdsFiles && this.#queue !== undefined;
  }

  /**
   * Runs a call, and on a refused credential exchanges the pair once and runs it again.
   *
   * Once, and only once. A second `401` after a fresh access token is not an expiry - it is the
   * account, the scope or the session itself - and retrying past it would be a client arguing with
   * a server that has already answered twice.
   */
  async #attempt<T>(call: () => Promise<T>, signal?: AbortSignal): Promise<T> {
    try {
      const answer = await call();
      this.#reachable = true;
      this.#askOwed();
      return answer;
    } catch (cause) {
      // A call its caller stopped says nothing about the server: it was not the server that did
      // not answer, and taking it for an outage would queue every write after it.
      if (cause instanceof TransportError && unreachable(cause) && !signal?.aborted) this.#reachable = false;
      if (!isRefusal(cause)) throw cause;
      if (!(await this.#renew())) {
        this.#onUnauthorized();
        throw cause;
      }
      try {
        return await call();
      } catch (again) {
        this.#noticeRefusal(again);
        throw again;
      }
    }
  }

  /**
   * The exchange, at most one at a time.
   *
   * The promise is published before it is awaited and cleared when it settles, so every caller
   * that arrives while one is running joins it. Without this, a screen making six reads on a
   * stale access token would present the same refresh token six times - and the server would read
   * the second presentation as a stolen one and end every session the account has.
   */
  #renew(): Promise<boolean> {
    this.#renewal ??= this.#onRefresh().finally(() => {
      this.#renewal = undefined;
    });
    return this.#renewal;
  }

  /**
   * attach gives the engine its store: the replica, the device, the clock.
   *
   * Called once the account is known, because the store is one database per API origin and
   * account (ADR-0033 §4) and the engine does not learn what an account is - the application
   * opens the store and hands it over. The device identifier is minted on the first attach of a
   * fresh store and read back on every later one; it goes with the store at `reset`, so a new
   * sign-in is a new device.
   */
  async attach(storage: Storage, identity: { platform: string; displayName: string }): Promise<DeviceIdentity> {
    const replica = new Replica(storage, this.#clock);
    let device = await replica.device();
    if (!device || device.platform !== identity.platform || device.displayName !== identity.displayName) {
      device = boundedIdentity(device?.id ?? mintUuidV7(this.#clock), identity.platform, identity.displayName);
      await replica.holdDevice(device);
    }
    this.#replica = replica;
    this.#device = device;
    this.#scope = await storage.get<HeldScope & { id: string }>(META, SCOPE);
    this.#hlc = new HybridClock(this.#clock, device.id, await replica.hlc());
    this.#queue = new Queue(replica);
    await this.#publishQueue();
    // A screen that asked before the store was attached and could not reach the server is
    // asked again, now that the copy can answer it: a tab reloading offline subscribes
    // to its tree before it knows which account's store to open.
    for (const entry of this.#resources.values()) {
      if (entry.state.status === 'failed' && unreachable(entry.state.error) && entry.listeners.size > 0) {
        void this.#load(entry.request, entry);
      }
    }
    return device;
  }

  /** The device this store is, or nothing while no store is attached. */
  get device(): DeviceIdentity | undefined {
    return this.#device;
  }

  /** The store beneath the replica, for a caller that reads the copy - or nothing while online-only. */
  get storage(): Storage | undefined {
    return this.#replica?.store;
  }

  /**
   * The next clock reading, formatted as a mutation carries it, and kept in the store so a
   * reload does not stamp backwards. Only with a store attached: an online-only engine has no
   * device to stamp for.
   */
  async stamp(): Promise<string | undefined> {
    if (!this.#hlc || !this.#replica) return undefined;
    const reading = this.#hlc.next();
    await this.#replica.holdHlc(reading);
    return `${String(reading.physical).padStart(13, '0')}:${String(reading.counter).padStart(5, '0')}:${reading.device}`;
  }

  /**
   * subscribe registers a listener for a resource and starts loading it.
   *
   * The listener is called at once with the current state - `idle` on the first subscriber,
   * whatever is already known on the second, `loading` for a refusal nobody saw - so a caller
   * never has to ask separately what it missed. It returns the unsubscribe, and the last
   * unsubscriber leaves the entry in place: a component that unmounts and remounts finds what it had.
   */
  subscribe<T>(request: ResourceRequest, listener: Listener<T>): Unsubscribe {
    const entry = this.#entryFor<T>(request);
    entry.listeners.add(listener as Listener<unknown>);
    // A refusal nobody saw is asked again below: the screen waits for that answer rather than show it.
    this.#tell(listener, (entry.unasked && entry.state.status === 'failed' ? { status: 'loading' } : entry.state) as ResourceState<T>);

    if (entry.state.status === 'idle' || entry.unasked) void this.#load(request, entry);

    return () => {
      entry.listeners.delete(listener as Listener<unknown>);
    };
  }

  /**
   * Reads the resource again, whatever state it is in. What a "retry" button calls. Its caller
   * awaits the answer, so it listens as a screen does: a read the limiter refused is asked again
   * until it is answered, unless the caller paces itself. A first read held behind a write is
   * answered once the write has ended, never as `loading`, which a caller would take for no answer.
   */
  async refresh<T>(request: ResourceRequest, options: RefreshOptions = {}): Promise<ResourceState<T>> {
    const session = this.#session.signal;
    const entry = this.#entryFor<T>(request);
    const awaits = options.paced ? 0 : 1;
    entry.awaited = (entry.awaited ?? 0) + awaits;
    try {
      await this.#load(request, entry);
      while (this.#isHeldBack(entry)) {
        if (session.aborted) return { status: 'failed', error: sessionEnded(session) };
        // Nobody showed it, so the write's invalidation forgot it: asked anew.
        if (this.#resources.get(entry.key) !== entry) return await this.refresh(request, options);
        await (entry.loading ?? new Promise<void>((wake) => this.#heldBack.add(wake)));
      }
    } finally {
      entry.awaited -= awaits;
    }
    return entry.state as ResourceState<T>;
  }

  /** Whether a first read has nothing to show yet: its answer is held behind a write, or it is read again. */
  #isHeldBack<T>(entry: ResourceEntry<T>): boolean {
    return entry.state.status === 'loading' && (entry.held !== undefined || entry.loading !== undefined);
  }

  /** Tells the callers awaiting a held read that a write or the session ended. */
  #wakeHeldBack(): void {
    const waiting = [...this.#heldBack];
    this.#heldBack.clear();
    for (const wake of waiting) wake();
  }

  /**
   * A write a server job made after the request that started it had been answered - an import -
   * reads again what the caller names, as the write would have had it been the request's own.
   * Named prefixes only, never everything: the caller knows where the job wrote, and a job writes
   * without change log entries, so the stream will not say.
   */
  landed(prefixes: readonly string[]): void {
    if (prefixes.length > 0) this.#invalidate(prefixes);
  }

  /** The current state without subscribing. For a caller that wants one look. */
  peek<T>(request: ResourceRequest): ResourceState<T> {
    return (this.#resources.get(this.#keyFor(request))?.state ?? { status: 'idle' }) as ResourceState<T>;
  }

  /**
   * The `ETag` currently held for a plain path, for a caller that has to write against a version
   * it did not keep. A caller holding the `ready` state should read `state.etag` instead - this
   * exists so that a component which only has an id is not forced to subscribe to get a tag.
   */
  etagFor(path: string): string | undefined {
    return this.#resources.get(path)?.etag;
  }

  /**
   * mutate performs a write and returns what the server answered.
   *
   * Direct while nothing is queued and the last call reached the server; queued otherwise, where
   * the application says how a write is queued (offline-sync.md §1). A write that cannot be queued
   * either succeeds or fails in front of the person who made it.
   *
   * `idempotencyKey` is passed through rather than minted here, because it belongs to the
   * *intent* - a retry of the same intent is the same key, and only the caller knows where one
   * intent ends. A direct write the limiter refused is sent again under it by `#write`. `ifMatch` is the version the caller read, and a stale one comes back as
   * `version_conflict` (ADR-0025), which `TransportError.isVersionConflict` answers.
   */
  async mutate<T>(
    method: 'POST' | 'PATCH' | 'PUT' | 'DELETE',
    path: string,
    body: unknown,
    options: MutateOptions = {},
  ): Promise<T> {
    const session = this.#session.signal;
    if (options.read) {
      // A PATCH, PUT or DELETE changes something by its method: taken as a read, it would be asked
      // again after a 429 a use case answered.
      if (method !== 'POST') throw new TypeError(`read: true is taken on a POST only, not on a ${method}`);
      return this.#ask<T>(path, body, options, session);
    }
    // offline-sync.md §1: direct while the queue is empty and the last call reached the server, queued
    // otherwise - and a direct write that fails to reach the server is queued too, where the
    // application knows how. Order is what decides it: a write made behind a queued one has to
    // arrive behind it, so once anything is queued everything queueable is.
    const queue = this.#queue;
    if (queue && this.#mutationFor) {
      const waiting = this.#queueState.count > 0 || !this.#reachable;
      if (waiting) {
        const queued = await this.#enqueue(method, path, body, options);
        if (queued) return queued.prediction as T;
      }
    }
    // A read of what the write names, answered while it is on its way, may predate it: it is not
    // published, and the write's own invalidation reads again once it ended, either way.
    const flight = { invalidates: options.invalidates };
    this.#hold(flight);
    let answer: Response<T>;
    try {
      answer = await this.#write<T>(method, path, body, options, session);
    } catch (cause) {
      this.#writing.delete(flight);
      if (session.aborted) throw cause;
      // Stopped by its caller: nothing to queue - nobody wants it sent any more. A write that did
      // not reach the server reads nothing again: offline, the read fails, and the screen loses
      // what it shows, the words the person typed with it.
      if (options.signal?.aborted || !(cause instanceof TransportError) || !unreachable(cause)) {
        this.#invalidate(options.invalidates);
        throw cause;
      }
      // Neither sent nor queued: the reads it held back are the truth as far as anyone knows, and
      // one that timed out may have been applied, so what it names is asked once more.
      const release = () => this.#unhold(flight, cause.kind === 'timeout' ? 'owed' : 'shown');
      let queued: { prediction: unknown } | undefined;
      try {
        queued = queue && this.#mutationFor ? await this.#enqueue(method, path, body, options) : undefined;
      } catch (unkept) {
        // A store that would not keep it, full or failing.
        release();
        throw unkept;
      }
      if (queued) return queued.prediction as T;
      release();
      // Not kept on the device: named so, where the person made it (offline-sync.md §1).
      throw queue && this.#mutationFor ? this.#needsConnection(cause) : cause;
    }
    this.#writing.delete(flight);
    this.#invalidate(options.invalidates);
    return answer.body;
  }

  /**
   * A read sent through `mutate`: sent at once, never queued, invalidating nothing, and asked again
   * after the limiter's refusal by the rule `#asksAgain` keeps for a resource, its caller standing
   * in for the screen until its `signal` stops it.
   */
  async #ask<T>(path: string, body: unknown, options: MutateOptions, session: AbortSignal): Promise<T> {
    const answer = await this.#sendWhileRefused(
      () => this.#transport.send<T>('POST', path, body, this.#options(options)),
      (cause) => cause instanceof TransportError && cause.status === 429,
      options.signal,
      session,
    );
    return answer.body;
  }

  /**
   * A direct write, sent again unchanged - its body, key and `If-Match` - after the limiter's own
   * refusal by the rule of a read. While it waits, a direct write made after it joins its chain and
   * waits for it to be answered or thrown, so changes reach the server in the order they were made.
   * The chain spends one budget: a write thrown for the limiter's refusal throws the writes held
   * behind it with the same refusal, since the bucket that refused it refuses them too, and a write
   * made after that starts a chain of its own. A write already on its way when an earlier one is
   * refused is not held back: it left within one round trip of the other, and a caller whose writes
   * depend on each other awaits the first.
   */
  async #write<T>(
    method: 'POST' | 'PATCH' | 'PUT' | 'DELETE', path: string, body: unknown, options: MutateOptions, session: AbortSignal,
  ): Promise<Response<T>> {
    let answered = () => {};
    const own = new Promise<void>((resolve) => { answered = resolve; });
    let chain: WriteChain | undefined;
    // Later writes wait for this one and for every write held before it, even when this one's caller
    // stopped it before its turn.
    const join = (to: WriteChain) => {
      chain = to;
      const turn = to.last.then(() => own);
      to.last = turn;
      void turn.then(() => {
        if (this.#chain === to && to.last === turn) this.#chain = undefined;
      });
    };
    const stop = stopOf(options.signal, session);
    let bearer: string | undefined;
    try {
      const held = this.#chain;
      if (held) {
        const before = held.last;
        join(held);
        await this.#untilStopped(() => before, stop);
        if (held.refusal) throw held.refusal;
      }
      return await this.#sendWhileRefused(
        () => {
          const sent = this.#options(options);
          bearer = sent.token;
          return this.#transport.send<T>(method, path, body, sent);
        },
        (cause) => refusedByLimiter(cause, bearer),
        options.signal,
        session,
        () => {
          if (!chain) join(this.#chain ??= { last: Promise.resolve() });
        },
      );
    } catch (cause) {
      if (chain && !chain.refusal && !stop.aborted && refusedByLimiter(cause, bearer)) {
        chain.refusal = cause;
        if (this.#chain === chain) this.#chain = undefined;
      }
      throw cause;
    } finally {
      answered();
    }
  }

  /**
   * Sends a request and, after a refusal `again` names, sends it again while its caller awaits it:
   * after the wait the server names, at least a second, spread up to twice that, and up to six
   * refusals in a row; a longer wait or the sixth refusal is thrown. `refused` is told before each wait.
   * Nothing is sent once `session` ended, and its end ends the wait at once.
   */
  async #sendWhileRefused<T>(
    send: () => Promise<Response<T>>,
    again: (cause: unknown) => boolean,
    signal: AbortSignal | undefined,
    session: AbortSignal,
    refused?: () => void,
  ): Promise<Response<T>> {
    const stop = stopOf(signal, session);
    const sendInSession = () => {
      if (session.aborted) throw sessionEnded(session);
      return send();
    };
    for (let refusals = 1; ; refusals += 1) {
      try {
        return await this.#attempt(sendInSession, stop);
      } catch (cause) {
        if (!again(cause) || stop.aborted) throw cause;
        const named = askAgainAfter(cause as TransportError, refusals);
        if (named === undefined) throw cause;
        refused?.();
        await this.#untilStopped(() => this.#wait(named * (1 + this.#random())), stop);
      }
    }
  }

  /**
   * Waits for what `settles` answers, ended at once by the caller's `signal` with the failure a
   * stopped request has (`timeout`): the injected `wait` does not know the signal.
   */
  async #untilStopped(settles: () => Promise<void>, signal: AbortSignal | undefined): Promise<void> {
    const failure = () => new TransportError('timeout', { cause: signal?.reason });
    if (!signal) return settles();
    if (signal.aborted) throw failure();
    let stop = () => {};
    const stopped = new Promise<never>((_, reject) => {
      stop = () => reject(failure());
      signal.addEventListener('abort', stop, { once: true });
    });
    try {
      await Promise.race([settles(), stopped]);
    } finally {
      signal.removeEventListener('abort', stop);
    }
    if (signal.aborted) throw failure();
  }

  /**
   * Queues a write the application knows how to queue, applies its prediction to the replica,
   * tells the screens that show it, and pushes at once where the server answers. Answers the
   * prediction as the write's result, or `undefined` for a write that cannot be queued. A queued
   * deletion predicts no document, which is why the answer is wrapped: an empty prediction is
   * still a queued write and must not be sent a second time.
   */
  async #enqueue(
    method: 'POST' | 'PATCH' | 'PUT' | 'DELETE',
    path: string,
    body: unknown,
    options: MutateOptions,
  ): Promise<{ prediction: unknown } | undefined> {
    const queue = this.#queue;
    const replica = this.#replica;
    if (!queue || !replica || !this.#mutationFor) return undefined;
    const answered = await this.#mutationFor(method, path, body, {
      storage: replica.store,
      mintId: () => mintUuidV7(this.#clock),
    });
    if (!answered) return undefined;
    // As it will travel: plain JSON. A body a screen built from its reactive state can hold
    // proxies, which a store's structured clone refuses - and the write would vanish unqueued.
    const write = JSON.parse(JSON.stringify(answered)) as QueuedWrite;
    const mutation = mutationOf(
      { ...write, invalidates: write.invalidates ?? options.invalidates },
      mintUuidV7(this.#clock),
      () => this.#stampNow(),
    );
    await queue.enqueue({ ...write, invalidates: write.invalidates ?? options.invalidates }, mutation, this.#clock.now());
    await this.#publishQueue();
    // The screens that show the entry read again: from the copy while the server is away, which
    // is where the prediction is, and from the server once the push has landed.
    this.#invalidate(write.invalidates ?? options.invalidates);
    if (this.#reachable) void this.push();
    // A deletion's prediction is the object gone, and a template applied predicts nothing.
    const subject = subjectOf(write, String(mutation.op_id));
    const held = await replica.store.get<{ document: unknown }>(collectionOf(subject.entity), subject.id);
    return { prediction: held?.document };
  }

  /**
   * Keeps a file captured while the server cannot be reached (offline-sync.md §1, the installed
   * apps only): its bytes wait in the encrypted copy, and on the next push they are uploaded,
   * confirmed and attached to the entry, in the order the person worked. A refusal at upload -
   * the size, the type, the quota - is shown on the change like any refused mutation (§9.5). In a
   * browser, and before a store is attached, it is refused with `sync.needs_connection`.
   */
  async capture(file: {
    readonly itemId: string;
    readonly fileName?: string | null;
    readonly contentType?: string | null;
    readonly size: number;
    readonly bytes: Blob | ArrayBuffer | Uint8Array;
    readonly invalidates?: readonly string[];
  }): Promise<void> {
    const queue = this.#queue;
    if (!this.#holdsFiles || !queue) {
      throw new TransportError('offline', { detailCode: 'sync.needs_connection' });
    }
    await queue.capture({
      itemId: file.itemId, fileName: file.fileName ?? null, contentType: file.contentType ?? null,
      size: file.size, bytes: file.bytes, ...(file.invalidates ? { invalidates: file.invalidates } : {}),
    }, mintUuidV7(this.#clock), this.#clock.now());
    await this.#publishQueue();
    this.#invalidate(file.invalidates);
    if (this.#reachable) void this.push();
  }

  /**
   * A captured file's upload: staged, its bytes put where the server says, confirmed, and the
   * step turned into the `SET_ADD` that attaches it. False when the server could not be reached,
   * which leaves the step where it was; a refusal of the file is recorded on the change and the
   * push goes on.
   */
  async #upload(queue: Queue, pending: PendingMutation, session: AbortSignal): Promise<boolean> {
    let step = pending;
    const file = pending.file;
    const restaged = () => step.file?.stagedKey !== undefined;
    // Whether a staging of this file the server would not delete may still hold the quota.
    let left = (file?.quotaWaits ?? 0) > 0;
    const bytes = await queue.bytesOf(pending);
    // Each request asks the token anew, and after a release it is the next person's: the session
    // is checked inside each call, the renewed retry included, so nothing goes out under it.
    const inSession = <T>(call: () => Promise<T>) => () => {
      if (session.aborted) throw sessionEnded(session);
      return call();
    };
    try {
      if (!file || bytes === undefined) throw new TransportError('problem', { detailCode: 'sync.capture_lost' });
      const stage = async (key: string) => {
        const staged = (await this.#attempt(inSession(() => this.#transport.send<{ id: string; upload?: { url?: string } }>('POST', '/media', {
          file_name: file.fileName, content_type: file.contentType, size: file.size, usage: 'ATTACHMENT',
        }, this.#options({ idempotencyKey: key }))), session)).body;
        const url = staged.upload?.url;
        if (!url) throw new TransportError('problem', { detailCode: 'media.upload_target_missing' });
        return { id: staged.id, url };
      };
      const put = (url: string) => inSession(() => this.#transport.transfer({
        url, method: 'PUT', body: bytes as Blob | ArrayBuffer | Uint8Array,
        ...(file.contentType ? { contentType: file.contentType } : {}),
        timeoutMs: CAPTURE_BASE_MS + Math.ceil((file.size / CAPTURE_FLOOR_BYTES_PER_SECOND) * 1000),
        signal: session,
      }))();
      let key = file.stagedKey ?? pending.id;
      let staged = await stage(key);
      try {
        await put(staged.url);
      } catch (cause) {
        if (session.aborted || !(cause instanceof TransportError) || notNow(cause)) throw cause;
        // A step repeated after a release is staged from its key's record, with the first address:
        // a file the server sealed then is confirmed under the same key, and an address past its
        // window is staged once more under a new key, kept on the step. A refusal of the new
        // address is the server's (offline-sync.md §1).
        if (cause.detailCode !== 'media.already_confirmed') {
          // Left staged, the first object counts against the quota until the day's sweep.
          if (await this.#unstage(staged.id, inSession, session)) left = true;
          key = mintUuidV7(this.#clock);
          step = await queue.restaged(step, key);
          staged = await stage(key);
          await put(staged.url);
        }
      }
      const sealed = (await this.#attempt(inSession(() => this.#transport.send<{ id: string }>(
        'POST', `/media/${staged.id}:confirm`, undefined, this.#options({ idempotencyKey: key }),
      )), session)).body;
      // The step stays queued: the same account's next push repeats it under the same key.
      if (session.aborted) return false;
      await queue.uploaded(step, sealed.id, this.#stampNow());
      return true;
    } catch (cause) {
      // An ended session is neither a failed attempt nor the server's refusal.
      if (session.aborted) return false;
      if (cause instanceof TransportError && notNow(cause)) {
        await queue.failed([step]);
        return false;
      }
      // A staging the server would not delete holds the quota until the day's sweep: a restaging
      // refused for quota then waits a few pushes, and is the quota's word after them. Waiting
      // longer would hold back everything made after the file. The guard replays a refusal to
      // its key, so the next push asks under a new one.
      if (cause instanceof TransportError && restaged() && left && cause.detailCode === QUOTA_REFUSAL
        && (step.file?.quotaWaits ?? 0) < QUOTA_WAITS) {
        await queue.waitedForQuota(step, mintUuidV7(this.#clock));
        return false;
      }
      const error = cause instanceof TransportError ? cause : undefined;
      await queue.refusedUpload(step, {
        code: error?.code ?? error?.detailCode ?? 'rejected',
        ...(error?.detailCode ? { messageCode: error.detailCode } : {}),
        ...(error?.params ? { params: error.params } : {}),
        // Space freed lets the file through: its bytes stay with the refusal (offline-sync.md §1).
        keep: error?.detailCode === QUOTA_REFUSAL,
      }, this.#clock.now());
      this.#invalidate(pending.invalidates);
      return true;
    }
  }

  /**
   * Deletes a staged object this step leaves behind; true where the server will not delete it,
   * which leaves it to the reconciliation job. One already gone is false; one that cannot be
   * reached now ends the attempt.
   */
  async #unstage(id: string, inSession: <T>(call: () => Promise<T>) => () => Promise<T>, session: AbortSignal): Promise<boolean> {
    try {
      await this.#attempt(inSession(() => this.#transport.send('DELETE', `/media/${id}`, undefined, this.#options({}))), session);
      return false;
    } catch (cause) {
      if (!(cause instanceof TransportError) || notNow(cause)) throw cause;
      return cause.status !== 404;
    }
  }

  /** The next clock reading, formatted; the store is told afterwards without being waited for. */
  #stampNow(): string {
    if (!this.#hlc) throw new TypeError('no clock: attach a store first');
    const reading = this.#hlc.next();
    void this.#replica?.holdHlc(reading);
    return formatHlc(reading);
  }

  /**
   * Pushes the queue: batches of at most `PUSH_BATCH`, in order, every result applied as the
   * server's word (`Queue.settle`), the push's cursor advancing the store's. Runs on every
   * reconnect, when the network returns and at once when a mutation is queued while the server
   * answers; a second trigger while one push is on its way joins it. A push that fails to reach
   * the server leaves the queue as it was.
   */
  push(): Promise<void> {
    const session = this.#session.signal;
    if (this.#pushing?.session !== session) {
      const run = {
        session,
        done: this.#push(session).finally(() => {
          if (this.#pushing === run) this.#pushing = undefined;
        }),
      };
      this.#pushing = run;
    }
    return this.#pushing.done;
  }

  async #push(session: AbortSignal): Promise<void> {
    const queue = this.#queue;
    const replica = this.#replica;
    // The queue and the replica are the session's; the token is asked per batch and may be the next one's.
    if (!queue || !replica) return;
    for (;;) {
      if (session.aborted) return this.#pushEnded();
      const waiting = await queue.pending();
      if (waiting.length === 0) {
        // A refused file leaves the loop here when nothing followed it: it is shown now, not at the next change.
        if (this.#queueState.pushing) await this.#publishQueue({ pushing: false }, session);
        break;
      }
      await this.#publishQueue({ pushing: true }, session);
      if (waiting[0]?.kind === 'ATTACHMENT_CAPTURE') {
        // A file first: its bytes go up before anything made after it is pushed.
        if (!(await this.#upload(queue, waiting[0], session))) {
          if (session.aborted) return this.#pushEnded();
          await this.#publishQueue({ pushing: false }, session);
          return;
        }
        continue;
      }
      const capture = waiting.findIndex((each) => each.kind === 'ATTACHMENT_CAPTURE');
      const pending = waiting.slice(0, settledBefore(waiting, capture < 0 ? PUSH_BATCH : Math.min(capture, PUSH_BATCH)));
      // Held as a direct write's reads are, by what the push's own invalidation below reads again.
      const named = pending.flatMap((mutation) => mutation.invalidates ?? []);
      const flight = { invalidates: named.length > 0 ? named : undefined };
      this.#hold(flight);
      let answer: { results?: readonly SyncMutationResult[]; cursor?: string | null };
      try {
        answer = (await this.#attempt(() => {
          if (session.aborted) throw sessionEnded(session);
          return this.#transport.send<{ results?: readonly SyncMutationResult[]; cursor?: string | null }>(
            'POST', '/sync:push', { ...this.#deviceBody(), mutations: pending.map((p) => p.mutation) }, this.#options({}),
          );
        }, session)).body;
      } catch (cause) {
        this.#unhold(flight, 'kept');
        if (session.aborted) return this.#pushEnded();
        const error = cause instanceof TransportError ? cause : undefined;
        if (error?.detailCode === 'sync.device_revoked') {
          // This device was forgotten: nothing it holds may be pushed under its name, and
          // a copy it synchronised under it is not a copy the server will resume. The copy goes
          // and the next attach mints a new device; what the queue held is kept as refused,
          // under the code, for the person to look at (§9.5) - it was theirs, and a forgotten
          // device is not a reason to lose it silently.
          await queue.revoked(pending, this.#clock.now());
          await replica.empty();
          await replica.store.delete('meta', 'device');
          this.#device = undefined;
          this.#invalidate(undefined);
        } else {
          await queue.failed(pending);
        }
        await this.#publishQueue({ pushing: false }, session);
        return;
      }
      this.#writing.delete(flight);
      const results = new Map((answer.results ?? []).map((result) => [String(result.op_id), result]));
      const at = this.#clock.now();
      const stale: string[] = [];
      try {
        for (const mutation of pending) {
          const result = results.get(mutation.id);
          // A mutation the server did not answer stays queued: the contract answers every one,
          // so this is a truncated answer, and the next push asks again under the same op_id.
          if (!result) continue;
          await queue.settle(mutation, result, at);
          stale.push(...(mutation.invalidates ?? []));
          // An older server in a rolling update never moved the place and names no state; no pull
          // brings it back, so the copy is read again whole.
          // An ended session's answer asks nothing of the copy the next session holds.
          if (result.result === 'REJECTED' && placeOf(mutation.kind) && unknownKind(result) && !session.aborted) {
            await this.#askSnapshot('place', true);
          }
        }
        // After a release the store holds no copy: a cursor alone would make the next sign-in
        // pull only a delta.
        if (answer.cursor && !session.aborted) await replica.hold({ ...(await replica.position()), cursor: answer.cursor });
      } catch (cause) {
        // The server has the writes and the store failed on their answers: what they name is read
        // again all the same, or a read held behind the push would wait for good.
        if (!session.aborted) this.#invalidate(flight.invalidates);
        throw cause;
      }
      // The answer is the ended session's: its resources and its queue are no longer the ones shown.
      if (session.aborted) return this.#pushEnded();
      await this.#publishQueue({ pushing: false }, session);
      this.#invalidate(stale.length > 0 ? [...new Set(stale)] : undefined);
    }
  }

  /**
   * A push whose session ended shows no push: a release may land while it publishes that it is
   * pushing, and that state would otherwise outlive the session and carry into the next attach.
   */
  async #pushEnded(): Promise<void> {
    // The next session's own push says for itself whether it pushes.
    if (this.#pushing && !this.#pushing.session.aborted) return;
    await this.#publishQueue({ pushing: false });
  }

  /**
   * The queue as a subscription, like `subscribe`: the count, the oldest moment, what was
   * rejected and what conflicted - what `SyncStatus` renders. The listener is told at once.
   */
  queue(listener: (state: QueueState) => void): Unsubscribe {
    this.#queueListeners.add(listener);
    this.#tell(listener, this.#queueState);
    return () => {
      this.#queueListeners.delete(listener);
    };
  }

  /** The queue as it stands, for a caller that wants one look. */
  get queueState(): QueueState {
    return this.#queueState;
  }

  /** Takes a rejected mutation off the list: the person has seen it (§9.5). */
  async dismissRejected(id: string): Promise<void> {
    await this.#queue?.dismiss(id);
    await this.#publishQueue();
  }

  /**
   * Sends a refused change again as its draft says (user-experience.md §5.11): the same write with
   * the values the person changed, a new operation queued and predicted as any write is, and the
   * refusal taken off the list only once the new one is queued. False where the record holds no
   * mutation to send.
   */
  async resendRejected(id: string, values: Readonly<Record<string, unknown>>): Promise<boolean> {
    const queue = this.#queue;
    if (!queue) return false;
    const rejected = (await queue.rejected()).find((each) => each.id === id);
    const write = rejected ? rewriteOf(rejected, values) : undefined;
    if (!write) return false;
    const mutation = mutationOf(write, mintUuidV7(this.#clock), () => this.#stampNow());
    await queue.enqueue(write, mutation, this.#clock.now());
    await queue.dismiss(id);
    await this.#publishQueue();
    this.#invalidate(write.invalidates);
    if (this.#reachable) void this.push();
    return true;
  }

  /**
   * Sends a file refused for quota again, after the person freed space: captured anew at the end
   * of the queue, staged under a new key, and the refusal taken off the list. False where the
   * refusal keeps no file.
   */
  sendFileAgain(id: string): Promise<boolean> {
    // One at a time: a second press while the first captures finds the refusal gone (a double click).
    const run = this.#sendingAgain.then(() => this.#sendFileAgain(id));
    this.#sendingAgain = run.catch(() => false);
    return run;
  }

  #sendingAgain: Promise<unknown> = Promise.resolve();

  async #sendFileAgain(id: string): Promise<boolean> {
    const queue = this.#queue;
    if (!queue) return false;
    const pending = await queue.captureAgain(id, mintUuidV7(this.#clock), this.#clock.now());
    if (!pending) return false;
    await this.#publishQueue();
    this.#invalidate(pending.invalidates);
    if (this.#reachable) void this.push();
    return true;
  }

  /** Takes a conflict off the list: the person has seen both values. */
  async dismissConflict(id: string): Promise<void> {
    await this.#queue?.dismissConflict(id);
    await this.#publishQueue();
  }

  /** Publishes the queue; with a `session`, only while that session lasts. */
  async #publishQueue(override: { pushing?: boolean } = {}, session?: AbortSignal): Promise<void> {
    if (session?.aborted) return;
    const queue = this.#queue;
    const pending = queue ? await queue.pending() : [];
    const state: QueueState = {
      count: pending.length,
      ...(pending[0] ? { oldestAt: pending[0].queuedAt } : {}),
      pushing: override.pushing ?? this.#queueState.pushing,
      rejected: queue ? await queue.rejected() : [],
      conflicts: queue ? await queue.conflicts() : [],
    };
    if (session?.aborted) return;
    this.#queueState = state;
    for (const listener of this.#queueListeners) this.#tell(listener, state);
  }

  /**
   * transfer sends bytes to a URL the server handed over, and invalidates what they changed.
   *
   * It is a pass-through and deliberately little else. The engine has nothing to add to a byte
   * transfer - there is no cursor in it, no entity to cache, no version to carry - and it is here
   * only so that an application holds one seam rather than two: `apps/webapp` constructs the
   * transport once, in one file, and everything after that goes through the engine.
   *
   * **No bearer, and no `invalidates` by default.** The URL is its own credential (`ByteTransfer`),
   * and putting bytes in a bucket changes nothing the client is holding - the object becomes usable
   * at confirmation, which is an ordinary `mutate`. A caller that does want a re-read after the
   * bytes may name the prefixes.
   */
  async transfer(bytes: ByteTransfer, options: { invalidates?: readonly string[] } = {}): Promise<void> {
    await this.#transport.transfer(bytes);
    // Named prefixes only. `#invalidate(undefined)` means "everything", which is the right default
    // for a write and the wrong one here: the bytes changed nothing the client is holding.
    if (options.invalidates) this.#invalidate(options.invalidates);
  }

  /**
   * receive fetches the bytes behind a download URL the server handed over - for a viewer that
   * draws a file itself. A pass-through like `transfer`, and it invalidates nothing.
   */
  async receive(request: ByteReceive): Promise<Blob> {
    return this.#transport.receive(request);
  }

  /**
   * document performs a read whose answer is a file rather than data.
   *
   * A pass-through like `transfer`, and it invalidates **nothing**: an export is a read, whatever
   * its verb. It is a `POST` because what a view selects is the caller's content and a query string
   * travels through access logs — the same reason `/search` is one — and the engine already knows
   * that a `POST` can be a read.
   */
  async document(path: string, body: unknown, options: { timeoutMs?: number; idempotencyKey?: string; accept?: string; stepUpToken?: string } = {}) {
    return this.#attempt(() => this.#transport.document(path, body, { ...this.#options(options), accept: options.accept }));
  }

  /**
   * documentTo is `document` with the bytes written into `sink` as they arrive (ports.ts). The
   * sink stays the caller's until the server answered: a renewal repeats the call into it.
   */
  async documentTo(
    path: string,
    body: unknown,
    sink: WritableStream<Uint8Array>,
    options: { timeoutMs?: number; idempotencyKey?: string; accept?: string; stepUpToken?: string } = {},
  ) {
    return this.#attempt(() => this.#transport.documentTo(path, body, sink, { ...this.#options(options), accept: options.accept }));
  }

  /**
   * loadMore appends the next page of a paged resource to the one already held.
   *
   * Appending rather than replacing is the whole point: `LoadMore` is a control a person presses
   * and what they had must still be on screen afterwards. The cursor is the server's, opaque and
   * signed, and is sent back exactly as it came - never parsed, never constructed.
   *
   * A **grouped** result is not paged here, and that is the contract's design rather than a gap:
   * each group carries its own cursor and is continued by asking for that group again - its key as
   * a filter, its cursor as the cursor. That is a different question, so it is a different
   * subscription, and a board pages one column without the others noticing.
   *
   * Does nothing when there is no next page, so a caller may bind it to a button without guarding.
   */
  async loadMore<T>(request: ResourceRequest): Promise<ResourceState<T>> {
    const entry = this.#entryFor<T>(request);
    const current = entry.state;
    if (current.status !== 'ready') return current;

    const held = current.data as Paged;
    const cursor = held?.page?.next_cursor;
    if (!cursor) return current;

    try {
      const options = this.#options(request);
      // Where the cursor goes is what separates the two kinds of read: a query carries it in the
      // document it already is, a list carries it in the query string.
      const answer = request.body === undefined
        ? await this.#transport.get<T>(withCursor(request.path, cursor), options)
        : await this.#transport.send<T>('POST', request.path, nextPage(request.body, cursor), options);

      const arrived = answer.body as Paged;
      const combined = {
        ...(answer.body as object),
        data: [...(held.data ?? []), ...(arrived?.data ?? [])],
      } as T;
      entry.etag = answer.etag;
      entry.pages = (entry.pages ?? 1) + 1;
      this.#publish(entry, { status: 'ready', data: combined, at: this.#clock.now(), source: 'server', etag: answer.etag });
    } catch (cause) {
      // The page that failed does not take the pages that succeeded with it: the reader keeps what
      // they had and is told the next one did not arrive. Replacing the state with `failed` here
      // would empty a list because its fourth page timed out.
      const error = cause instanceof TransportError ? cause : new TransportError('malformed', { cause });
      this.#noticeRefusal(error);
      throw error;
    }
    return entry.state;
  }

  /**
   * listen opens the change stream and keeps it open, re-reading what a record names.
   *
   * One connection per tab, and one for every resource the tab holds: the stream carries
   * everything the caller may read and has no subscription filter, because what a client wants to
   * see is a question about its own screen and the authorisation already answers who may see what.
   *
   * A record is the server's decision, transcribed to the replica where one is attached, and
   * **a signal to re-read**: it invalidates prefixes exactly as a write does, watched entries are
   * read again and unwatched ones are forgotten. Nothing in it is merged with anything - merging
   * is the server's (ADR-0021).
   *
   * The stream is an accelerator and not a second source of truth. Every way it can end - the
   * server closing it, a proxy dropping it, a `503`, a cursor the server will not resume from - is
   * recovered by reconnecting or by re-reading, and never by replaying anything from memory.
   *
   * Returns the stop. Calling it ends the connection and the loop; the engine keeps everything it
   * has read, because stopping the stream is not signing out.
   */
  listen(options: ListenOptions): Unsubscribe {
    const controller = new AbortController();
    void this.#listen(options, controller.signal);
    return () => controller.abort();
  }

  /**
   * The connection loop: open, read until it ends, decide what ending it was, come back.
   *
   * The four refusals are four different recoveries and that is why they are told apart here
   * rather than by a component:
   *
   * * `401` ends it. The credential is dead, the hook is told, and a loop that kept reconnecting
   *   with it would hammer a server that has already said no.
   * * `sync.cursor_too_old` means the gap is wider than the tombstone window, so a delta would be
   *   silently wrong (`offline-sync.md` §7). Everything held is dropped and the stream restarts
   *   with no cursor - a full resynchronisation is the only safe answer.
   * * `sync.cursor_invalid` is a cursor this installation never minted. Start again without one;
   *   nothing held is known to be wrong.
   * * `503` carries `Retry-After`, and it is a number the server chose. Waiting less would be
   *   hammering a server that is already shedding load.
   */
  async #listen(options: ListenOptions, signal: AbortSignal): Promise<void> {
    const path = options.path ?? '/stream';
    /**
     * The last cursor seen. With a store attached it is the store's, read here and written on
     * every frame, so a reload continues where the tab was; without one it lives in memory for the
     * tab's lifetime.
     */
    let cursor: string | undefined = (await this.#replica?.position())?.cursor;
    /** The server's own reconnect suggestion, from the `retry:` field it sends on connect. */
    let suggested: number | undefined;
    let attempt = 0;

    while (!signal.aborted) {
      let pause: number;
      /** Whether the network returning ends the wait: not one the server named in `Retry-After`. */
      let isWakeable = true;
      // This turn's connection, which `resynchronise` ends early so that the next turn catches up
      // at once. Made before the catch-up, so that an end asked for during it is not lost.
      const turn = new AbortController();
      const follow = () => turn.abort();
      signal.addEventListener('abort', follow, { once: true });
      this.#turns.add(follow);
      try {
        if (this.#replica) {
          // On start and on every reconnect: the initial synchronisation where the store holds
          // no cursor, the delta from the held one otherwise (offline-sync.md §3.1, §3.3). The
          // stream then resumes from where the pull left the store.
          cursor = await this.#catchUp(options, signal);
          if (signal.aborted) return;
          // The server answered: what the queue holds is pushed, and whatever a screen is
          // showing from the copy, or could not show at all, is read again.
          await this.push();
          this.#recover();
          if (turn.signal.aborted) continue;
        }
        const connection = await this.#transport.stream(path, {
          token: this.#token(),
          lastEventId: cursor,
          connectTimeoutMs: options.connectTimeoutMs ?? DEFAULT_CONNECT_TIMEOUT_MS,
          idleTimeoutMs: options.idleTimeoutMs ?? DEFAULT_IDLE_TIMEOUT_MS,
          signal: turn.signal,
        });
        // The connection was accepted, so whatever went wrong before is over - and without a
        // store this is the first moment the engine knows it, so what failed is read again here.
        attempt = 0;
        options.onConnection?.(true);
        if (!this.#replica) this.#recover();

        for await (const event of connection.events) {
          if (event.retryMs !== undefined) suggested = event.retryMs;
          // The cursor advances on the frame rather than on the record: an event this client has
          // no mapping for still moves the position, and a reconnect that asked for it again
          // would be asking for a record it has already been given.
          if (event.id) cursor = event.id;
          const record = recordOf(event.data);
          if (record) {
            // Applied to the replica before anything is re-read: the store is what a
            // screen reads while offline, and a record it has not been given is a change it
            // shows nobody. The cursor advances in the store on the frame, not on the record.
            const replica = this.#replica;
            if (replica && (await this.#admits(replica, record))) await replica.apply(record);
            options.onRecord?.(record);
            // The empty list is not the absent one: `#invalidate(undefined)` means everything,
            // and an application that maps a record to no path means the opposite. The list
            // travels as it is, and a record that names nothing here invalidates nothing.
            this.#invalidateFor(record, options);
          }
          if (event.id && this.#replica) await this.#replica.hold({ ...(await this.#replica.position()), cursor: event.id });
        }
        // The server closed the stream: a deployment, a drain, an idle proxy. Come back when it
        // asked to be come back to.
        if (turn.signal.aborted) continue;
        // Spread around the server's word: a drain ends every stream of a pod at once, and the
        // tabs must not reach the surviving pods in the same second.
        pause = spread(suggested ?? RECONNECT_BASE_MS, options.random ?? Math.random);
      } catch (cause) {
        // Ended here rather than by the server: not a failure, and nothing to wait for.
        if (turn.signal.aborted && !signal.aborted) continue;
        const error = cause instanceof TransportError ? cause : new TransportError('offline', { cause });
        if (error.status === 401) {
          // A stream outlives an access token by design - it is open for as long as the tab is.
          // So a refused connection is an expiry until the exchange says otherwise, and only then
          // is it the end of the session.
          if (await this.#renew()) continue;
          this.#onUnauthorized();
          return;
        }
        if (error.isCursorTooOld) {
          // The gap is wider than the window, or the workspace was restored under a new epoch
          // (§7, §8): everything held is stale in a way no delta can repair. The store is
          // emptied - the device kept - and the next turn of the loop takes the initial
          // synchronisation again (§9.4).
          this.#invalidate(undefined);
          await this.#replica?.empty();
        } else if (error.isCursorInvalid && this.#replica) {
          // A cursor this installation never minted: forget it and keep the copy. The next turn
          // synchronises from nothing into what is held, which is what a snapshot does anyway.
          await this.#replica.hold({ ...(await this.#replica.position()), cursor: undefined });
        }
        if ((error.isCursorTooOld || error.isCursorInvalid) && cursor !== undefined) {
          // A refused cursor is not a busy server. Drop it and reconnect at once - and only once,
          // because the branch needs a cursor to drop and there is now none.
          cursor = undefined;
          continue;
        }
        attempt += 1;
        const refused = error.status === 503 && (error.detailCode ?? error.code) === STREAM_REFUSED;
        pause = refused
          ? // The server's word is the floor; past it the wait grows and spreads, so a full pod is
            // not asked again by every refused tab at the same second, each with a catch-up pull.
            spreadAbove(Math.max(error.retryAfterMs ?? 0, backoff(attempt - 1)), options.random ?? Math.random)
          : spread(error.retryAfterMs ?? backoff(attempt - 1), options.random ?? Math.random);
        isWakeable = error.retryAfterMs === undefined;
        // An attempt failed and the next one is a wait away: the caller is told, once per change,
        // so that what it draws says what is true rather than what last arrived through it.
        options.onConnection?.(false, refused ? 'refused' : undefined);
      } finally {
        signal.removeEventListener('abort', follow);
        this.#turns.delete(follow);
      }

      if (signal.aborted) return;
      if (pause > 0) await this.#pause(pause, isWakeable, options.wait, signal);
    }
  }

  /** The wait before the next turn; `reconnect` ends a wakeable one early. */
  async #pause(ms: number, isWakeable: boolean, wait: ListenOptions['wait'], signal: AbortSignal): Promise<void> {
    const woken = new AbortController();
    const wake = () => woken.abort();
    if (isWakeable) this.#waits.add(wake);
    try {
      if (!wait) return await sleeper(AbortSignal.any([signal, woken.signal]))(ms);
      await Promise.race([
        wait(ms),
        new Promise<void>((resolve) => woken.signal.addEventListener('abort', () => resolve(), { once: true })),
      ]);
    } finally {
      this.#waits.delete(wake);
    }
  }

  /**
   * The network is back - a browser's `online` event: what waited for it goes now. The queue is
   * pushed at once, whether or not a stream runs, and a listen loop waiting to reconnect stops
   * waiting, so its next turn catches up, pushes and reads again what failed. A stream's `retry`
   * hint was the server asking for calm while it was reachable; it does not hold back a device
   * that was away. A wait the server named in `Retry-After` is kept (offline-sync.md §3.3).
   */
  reconnect(): void {
    void this.push().catch(() => {});
    for (const wake of this.#waits) wake();
  }

  /**
   * Forgets everything held: the resources in memory, and the store beneath the replica - the
   * copy, the device, the cursor, all of it, deleted rather than emptied. Sign-out
   * (`offline-sync.md` §9.6).
   */
  async reset(): Promise<void> {
    this.#endSession();
    for (const entry of this.#resources.values()) entry.listeners.clear();
    this.#resources.clear();
    const replica = this.#replica;
    this.#replica = undefined;
    this.#device = undefined;
    this.#scope = undefined;
    this.#hlc = undefined;
    this.#queue = undefined;
    this.#queueState = { count: 0, pushing: false, rejected: [], conflicts: [] };
    await replica?.store.clear();
  }

  /**
   * Forgets what was read and keeps what was done: an end of the session nobody chose - expired,
   * ended by an administrator, a credential refused. The copy and the cursor go as at `reset`; the
   * queue, what was refused and the device stay in the account's store, so that the same account
   * signing in again pushes them under the same device (`offline-sync.md` §9.6). With nothing owed
   * the store is deleted whole, as at sign-out. Answers how many changes - queued or refused - were
   * kept.
   */
  async release(): Promise<number> {
    this.#endSession();
    const { count, rejected, conflicts } = this.#queueState;
    const owed = count + rejected.length + conflicts.length;
    const replica = this.#replica;
    if (owed === 0 || !replica) {
      await this.reset();
      return 0;
    }
    for (const entry of this.#resources.values()) entry.listeners.clear();
    this.#resources.clear();
    this.#replica = undefined;
    this.#device = undefined;
    this.#scope = undefined;
    this.#hlc = undefined;
    this.#queue = undefined;
    this.#queueState = { count: 0, pushing: false, rejected: [], conflicts: [] };
    await replica.empty();
    return owed;
  }

  /**
   * Ends what the session still waits to send: a write or a read waiting after the limiter's
   * refusal, and every write held behind one, fail at once and are never sent under the next token.
   */
  #endSession(): void {
    this.#session.abort();
    this.#session = new AbortController();
    this.#chain = undefined;
    this.#owed.clear();
    this.#wakeHeldBack();
  }

  /**
   * The containers the copy holds where the bound narrowed it, or nothing where it holds
   * everything the caller may read.
   */
  get heldContainers(): readonly string[] | undefined {
    return this.#scope?.containers;
  }

  /**
   * Asks the application again which containers a narrowed copy should hold - opened lately, say -
   * and where the answer differs, empties the copy (the queue kept) and takes it afresh: a running
   * listen loop reconnects to do it now. Answers whether it did. A copy holding everything stays.
   */
  async renarrow(): Promise<boolean> {
    const replica = this.#replica;
    const held = this.#scope;
    if (!replica || !this.#bound || !held) return false;
    const wanted = await this.#bound.containers();
    const next = wanted.slice(0, held.fit ?? wanted.length);
    if (next.length === held.containers.length && next.every((id, i) => id === held.containers[i])) return false;
    await this.#holdScope(replica, { containers: next, fit: held.fit });
    for (const end of this.#turns) end();
    return true;
  }

  async #holdScope(replica: Replica, scope: HeldScope): Promise<void> {
    await replica.store.put(META, SCOPE, { id: SCOPE, ...scope });
    this.#scope = scope;
    await replica.empty();
  }

  /**
   * The copy outgrew the bound: it holds the application's containers instead, or, where it held
   * some already, the first half of them. Answers whether anything is left to walk.
   */
  async #narrow(replica: Replica): Promise<boolean> {
    const held = this.#scope;
    const bound = this.#bound;
    if (!bound) return false;
    if (held) {
      const fit = Math.max(1, Math.ceil(held.containers.length / 2));
      await this.#holdScope(replica, { containers: held.containers.slice(0, fit), fit });
    } else {
      await this.#holdScope(replica, { containers: [...(await bound.containers())] });
    }
    return (this.#scope?.containers.length ?? 0) > 0;
  }

  /** Whether the walk is to stop past the bound: never for a copy of one container. */
  #bounded(): ReplicaBound | undefined {
    if (!this.#bound) return undefined;
    if (this.#scope && this.#scope.containers.length <= 1) return undefined;
    return this.#bound;
  }

  /**
   * Whether a stream record belongs in a narrowed copy: one filed under no container, under a held
   * container or under one the copy holds below it. A removal is always applied, since it can only
   * take away. What is left out is still made stale on the screens that read it from the server.
   */
  async #admits(replica: Replica, record: ChangeRecord): Promise<boolean> {
    const held = this.#scope;
    if (!held || record.op !== 'UPSERT' || !record.container_id) return true;
    if (held.containers.includes(record.container_id) || held.containers.includes(record.entity_id)) return true;
    return (await replica.store.get(collectionOf('container'), record.container_id)) !== undefined;
  }

  /** The scopes a pull and a snapshot ask with: none for a copy of everything. */
  #scopes(): { scopes?: { container_id: string; depth: 'SUBTREE' }[] } {
    if (!this.#scope) return {};
    return { scopes: this.#scope.containers.map((id) => ({ container_id: id, depth: 'SUBTREE' })) };
  }

  /**
   * The delta since the held cursor, page by page until the server says there is no more - or
   * the initial synchronisation where the store holds no cursor. What the loop runs on start and
   * on every reconnect, and what a push runs after itself. Answers the cursor the store
   * now holds.
   */
  async catchUp(options: Pick<ListenOptions, 'pathsFor' | 'onRecord' | 'connectTimeoutMs' | 'idleTimeoutMs'>): Promise<string | undefined> {
    if (!this.#replica) return undefined;
    return this.#catchUp(options, new AbortController().signal);
  }

  async #catchUp(
    options: Pick<ListenOptions, 'pathsFor' | 'onRecord' | 'connectTimeoutMs' | 'idleTimeoutMs'>,
    signal: AbortSignal,
  ): Promise<string | undefined> {
    const replica = this.#replica;
    if (!replica) return undefined;
    // A bound that left no container to hold: every read is the server's.
    if (this.#scope?.containers.length === 0) return undefined;
    let cursor = (await replica.position())?.cursor;
    if (cursor !== undefined && Object.values(await replica.resynchronisations()).includes('pending')) {
      // The delta first: a deletion since the held cursor travels only there, and a snapshot
      // written over the copy would leave the deleted record standing.
      await this.#delta(cursor, options);
      cursor = undefined;
    }
    if (cursor === undefined) {
      cursor = await this.#initial(options, signal);
      if (cursor === undefined) return undefined;
    }
    return this.#delta(cursor, options);
  }

  /** The fresh snapshots asked for, by reason: `pending` until one is read whole, then `done`. */
  async resynchronisations(): Promise<Readonly<Record<string, 'pending' | 'done'>>> {
    return (await this.#replica?.resynchronisations()) ?? {};
  }

  /**
   * Takes a fresh snapshot over the copy, once per device for each `reason`: the next catch-up
   * walks the delta from the held cursor and then reads the snapshot whole, and a running listen
   * loop reconnects to do it now. Offline, the request waits in the store until a catch-up
   * succeeds. Answers whether this call asked: `false` without a store, and for a reason
   * already asked under - a snapshot that left the copy as it was is not taken twice.
   *
   * The application judges when one is due, from what it reads in the copy (offline-sync.md
   * §4.2, a container held without its structure). The engine asks one itself only for a place
   * moved offline that an older server refused as an unknown kind.
   */
  async resynchronise(reason: string): Promise<boolean> {
    return this.#askSnapshot(reason, false);
  }

  /**
   * Holds `reason` as pending and ends the running turns. `again` asks once more under a reason
   * already taken: every refused move asks under the one reason `place`, so the keys stay one.
   */
  async #askSnapshot(reason: string, again: boolean): Promise<boolean> {
    const replica = this.#replica;
    if (!replica) return false;
    const held = await replica.resynchronisations();
    if (held[reason] === 'pending' || (held[reason] === 'done' && !again)) return false;
    await replica.holdResynchronisations({ ...held, [reason]: 'pending' });
    for (const end of this.#turns) end();
    return true;
  }

  /**
   * The initial synchronisation: the snapshot, read line by line into the replica, and its
   * cursor kept. A snapshot that ends without its cursor line was cut short and is taken again;
   * after `SNAPSHOT_ATTEMPTS` such endings - or at once, where `firstSynchronisation` is `pages` -
   * the engine walks `:pull` from nothing, page by page, holding each page's cursor
   * (offline-sync.md §3.1). The records of a cut-short
   * snapshot stay in the store: they are the server's, and the next attempt writes them again.
   *
   * What follows the synchronisation is `#recover`, not an invalidation of everything: the reads
   * a screen made from the server while the snapshot ran are as fresh as the snapshot, and
   * reading every one of them again would double a first page load. What the copy
   * answered meanwhile, and what could not be answered at all, is read again.
   */
  async #initial(
    options: Pick<ListenOptions, 'pathsFor' | 'onRecord' | 'connectTimeoutMs' | 'idleTimeoutMs'>,
    signal: AbortSignal,
  ): Promise<string | undefined> {
    const replica = this.#replica;
    if (!replica) return undefined;
    for (;;) {
      const walked = await this.#walk(replica, options, signal);
      if (walked !== OUTGROWN) return walked;
      if (!(await this.#narrow(replica))) return undefined;
    }
  }

  /** One initial synchronisation, ended early as `OUTGROWN` once the copy passes the bound. */
  async #walk(
    replica: Replica,
    options: Pick<ListenOptions, 'pathsFor' | 'onRecord' | 'connectTimeoutMs' | 'idleTimeoutMs'>,
    signal: AbortSignal,
  ): Promise<string | undefined | typeof OUTGROWN> {
    const body = { ...this.#deviceBody(), ...this.#scopes() };
    const bound = this.#bounded();
    let counted = 0;
    const outgrown = (record: ChangeRecord) => bound !== undefined && bound.counts(record) && ++counted > bound.records;

    for (let attempt = 0; this.#snapshotFirst && attempt < SNAPSHOT_ATTEMPTS && !signal.aborted; attempt += 1) {
      const lines = await this.#attempt(() => this.#transport.snapshot('/sync:snapshot', body, {
        token: this.#token(),
        connectTimeoutMs: options.connectTimeoutMs ?? DEFAULT_CONNECT_TIMEOUT_MS,
        idleTimeoutMs: options.idleTimeoutMs ?? DEFAULT_SNAPSHOT_IDLE_MS,
        signal,
      }));
      for await (const line of lines) {
        if (line.kind === 'cursor') {
          await replica.hold({ ...(await replica.position()), cursor: line.cursor });
          await this.#sweep(replica);
          await this.#resynchronised(replica);
          this.#recover();
          return line.cursor;
        }
        const record = recordOf(JSON.stringify(line.record));
        if (!record) continue;
        if (outgrown(record)) return OUTGROWN;
        await replica.apply(record);
        options.onRecord?.(record);
      }
      counted = 0;
    }
    if (signal.aborted) return undefined;

    // The page walk: `:pull` with no cursor, until the server says the walk is over. The cursor
    // a page in the middle carries names the kind and the key it resumes after, and the last
    // page's is the delta cursor - the same one the snapshot would have ended on. `#pull` holds
    // each one, so a walk cut short is continued by the next catch-up's delta, not begun again.
    let cursor: string | undefined;
    let over = false;
    const counting = { ...options, onRecord: (record: ChangeRecord) => {
      if (outgrown(record)) over = true;
      options.onRecord?.(record);
    } };
    for (;;) {
      const page = await this.#pull(cursor ?? null, counting);
      if (over) return OUTGROWN;
      cursor = page.cursor;
      if (!page.has_more) break;
    }
    await replica.hold({ ...(await replica.position()), cursor });
    await this.#sweep(replica);
    await this.#resynchronised(replica);
    this.#recover();
    return cursor;
  }

  /**
   * The filing's sweep (`offline-sync.md` §6), where the copy just read whole was asked for under
   * `filing`: before the request is marked taken, so a sweep a reload cut short runs again with
   * the next snapshot. What the queue still names is spared.
   */
  async #sweep(replica: Replica): Promise<void> {
    if ((await replica.resynchronisations()).filing !== 'pending') return;
    const spared = new Set<string>();
    for (const pending of (await this.#queue?.pending()) ?? []) {
      const subject = subjectOf({
        ...pending, entity: pending.mutation.entity, payload: pending.mutation.payload as Record<string, unknown> | undefined,
      }, pending.id);
      spared.add(`${collectionOf(subject.entity)}\u0000${subject.id}`);
      if (pending.itemId) spared.add(`${collectionOf('item')}\u0000${pending.itemId}`);
    }
    await replica.sweepUnfiled(spared);
  }

  /** Every fresh snapshot asked for is now taken: a copy read whole answers each of them. */
  async #resynchronised(replica: Replica): Promise<void> {
    const held = await replica.resynchronisations();
    if (!Object.values(held).includes('pending')) return;
    await replica.holdResynchronisations(Object.fromEntries(Object.keys(held).map((reason) => [reason, 'done'])));
  }

  /** `:pull` from the cursor until `has_more` is false, applying every page. */
  async #delta(
    from: string,
    options: Pick<ListenOptions, 'pathsFor' | 'onRecord'>,
  ): Promise<string> {
    let cursor = from;
    for (;;) {
      const page = await this.#pull(cursor, options);
      cursor = page.cursor;
      if (!page.has_more) return cursor;
    }
  }

  /** One page of `:pull`, applied to the replica, the position kept, the paths invalidated. */
  async #pull(
    cursor: string | null,
    options: Pick<ListenOptions, 'pathsFor' | 'onRecord'>,
  ): Promise<{ cursor: string; has_more: boolean }> {
    const replica = this.#replica;
    if (!replica) throw new TypeError('no store is attached');
    const answer = await this.#attempt(() => this.#transport.send<PullPage>('POST', '/sync:pull', {
      ...this.#deviceBody(),
      ...this.#scopes(),
      cursor,
      limit: PULL_PAGE_SIZE,
    }, this.#options({})));
    const page = answer.body;
    const stale: string[] = [];
    for (const raw of page.changes ?? []) {
      const record = recordOf(JSON.stringify(raw));
      if (!record) continue;
      await replica.apply(record);
      options.onRecord?.(record);
      stale.push(...options.pathsFor(record));
    }
    await replica.hold({
      cursor: page.cursor,
      tombstoneWindowDays: page.tombstone_window_days ?? (await replica.position())?.tombstoneWindowDays,
      serverTime: page.server_time ?? (await replica.position())?.serverTime,
    });
    if (stale.length > 0) this.#invalidate([...new Set(stale)]);
    return { cursor: page.cursor, has_more: page.has_more === true };
  }

  /** How the device introduces itself on every pull and push. */
  #deviceBody(): { device_id: string; platform: string; display_name: string } {
    const device = this.#device;
    if (!device) throw new TypeError('no device: attach a store first');
    return { device_id: device.id, platform: device.platform, display_name: device.displayName };
  }

  /**
   * The key a request is held under: the path, plus the document where there is one.
   *
   * Two components asking the same question share one entry and therefore one load. Two asking
   * different questions of the same path - two columns of a board, both `POST /items:query` - do
   * not, which is the whole reason the key is not the path alone.
   */
  #keyFor(request: ResourceRequest): string {
    return request.body === undefined ? request.path : `${request.path} ${stableKey(request.body)}`;
  }

  #entryFor<T>(request: ResourceRequest): ResourceEntry<T> {
    const key = this.#keyFor(request);
    let entry = this.#resources.get(key) as ResourceEntry<T> | undefined;
    if (!entry) {
      entry = {
        key,
        path: request.path,
        request,
        state: { status: 'idle' },
        listeners: new Set(),
      };
      this.#resources.set(key, entry as ResourceEntry<unknown>);
    }
    return entry;
  }

  /**
   * Reads the entry - once at a time. An ask that arrives while a read is on its way does not
   * start a second one: it marks the entry stale and joins the read in flight, and when that one
   * lands, one more read follows for everything that arrived meanwhile. A write answers, its
   * stream records land a moment later, and each names the same paths; were every one of them a
   * request of its own, a title saved once would be an entry read three times. The follow-up is not skipped, because the read in flight may have been served before
   * the change was committed - what is skipped is the second and third of the same question.
   * The promise answered is the follow-up's, so `refresh` resolves on a read that began after it
   * was called.
   */
  #load<T>(request: ResourceRequest, entry: ResourceEntry<T>): Promise<void> {
    if (entry.loading) {
      // One follow-up, shared by every ask that arrives during the flight; it starts when the
      // read in flight lands, and an ask that arrives during the follow-up queues the next one.
      // `#read` never rejects, so there is nothing to catch on the way.
      entry.next ??= entry.loading.then(() => {
        entry.next = undefined;
        return this.#load(request, entry);
      });
      return entry.next;
    }
    entry.loading = this.#read(request, entry).finally(() => {
      entry.loading = undefined;
    });
    return entry.loading;
  }

  async #read<T>(request: ResourceRequest, entry: ResourceEntry<T>, refusals = 0, session = this.#session.signal): Promise<void> {
    // A screen that holds data keeps it while the next answer is on its way. Publishing
    // `loading` over a `ready` state tore every list down to its skeleton after every write - and
    // took the keyboard's focus to `body` with it, so a reorder by menu cost the reader the whole
    // tab order back to the row. Only the first read, and a retry after a failure, show `loading`;
    // a reload is invisible until it lands, and lands as `ready` like the first.
    if (refusals === 0) entry.unasked = false;
    entry.overtaken = [...this.#writing].some((write) => covers(write.invalidates, entry.path));
    entry.held = undefined;
    if (entry.state.status !== 'ready' && refusals === 0) this.#publish(entry, { status: 'loading' });
    const held = request.revalidate && entry.state.status === 'ready' && entry.state.source === 'server' &&
      entry.state.etag !== undefined && (entry.pages ?? 1) === 1
      ? entry.state
      : undefined;
    try {
      // A document makes it a `POST`, and nothing else about it changes. It still reads: no cache
      // is dropped here, because a read that invalidated would make a board reload itself. The
      // options are taken inside the call, so the retry after an exchange carries the new bearer.
      const answer = await this.#attempt(() => {
        // A read asked again after `reset` would answer the last session's caller with the next one's data.
        if (session.aborted) throw sessionEnded(session);
        const options = { ...this.#options(request), ifNoneMatch: held?.etag };
        return request.body === undefined
          ? this.#transport.get<T>(request.path, options)
          : this.#transport.send<T>('POST', request.path, request.body, options);
      }, session);
      // Answered from before a write it covers: held until that write ends (`#unhold`).
      if (answer.status === 304) {
        if (!held) throw new TransportError('malformed', { status: 304 });
        const etag = answer.etag ?? held.etag;
        entry.etag = etag;
        this.#answer(entry, { status: 'ready', data: held.data, at: this.#clock.now(), source: 'server', etag });
        return;
      }
      entry.etag = answer.etag;
      const data = (entry.pages ?? 1) > 1 ? await this.#pagesAfter(request, entry, answer.body, session) : answer.body;
      this.#answer(entry, {
        status: 'ready',
        data,
        at: this.#clock.now(),
        source: 'server',
        etag: answer.etag,
      });
    } catch (cause) {
      // Everything that reaches a listener is a TransportError, so a caller has one shape to
      // render. A failure that escaped as something else would be a failure the UI cannot name.
      const error = cause instanceof TransportError
        ? cause
        : new TransportError('malformed', { cause });
      if (session.aborted) {
        // Neither the next session's copy nor a wait: the caller still awaiting it is the last session's.
        this.#publish(entry, { status: 'failed', error: sessionEnded(session) });
        return;
      }
      // A read that did not reach the server is answered from the replica where one is attached
      // and can answer it: `ready` as of the store's last synchronisation, with no etag.
      // A refusal the server answered is the server's answer and is never replaced by the copy.
      if (unreachable(error)) {
        const copy = await this.#fromReplica<T>(request);
        if (copy) {
          this.#publish(entry, copy);
          return;
        }
      }
      // Awaited only for the limiter's refusal: any other failure is published in this turn.
      const again = error.status === 429 ? await this.#asksAgain(error, entry, refusals + 1, session) : 'no';
      if (again === 'ended') {
        this.#publish(entry, { status: 'failed', error: sessionEnded(session) });
        return;
      }
      if (again === 'asked') return this.#read(request, entry, refusals + 1, session);
      if (again === 'unheard') {
        // The refusal would greet the next screen without a question asked; it asks instead.
        if (entry.state.status === 'ready') entry.unasked = true;
        else entry.state = { status: 'idle' };
        return;
      }
      // Nobody shows it - a paced refresh, or a screen closed while the read was on its way: the
      // caller is told at once, and the next screen asks rather than greet with the refusal.
      if (again === 'unshown') entry.unasked = true;
      // The refusal itself was already reported by `#attempt`, which is the one place that sees
      // a 401 - here it only becomes a state a screen can render.
      this.#publish(entry, { status: 'failed', error: this.#needsConnection(error) });
    }
  }

  /**
   * Whether a read the limiter refused (`429`) is asked again: after the server's `Retry-After`,
   * at least a second, spread up to twice that so reads refused together do not return together,
   * and only while a screen listens or a `refresh` awaits it - before and after the wait. Nothing is published meanwhile,
   * so the screen keeps `loading` or its data. A longer wait is the screen's to say, so the read
   * fails at once with it, listened to or not. A screen that closed during the wait leaves the read
   * `unheard`; any other refusal nobody listens to is `unshown`. The end of `session` ends the
   * wait at once, as `ended`.
   */
  async #asksAgain<T>(
    error: TransportError, entry: ResourceEntry<T>, refusals: number, session: AbortSignal,
  ): Promise<'asked' | 'unheard' | 'unshown' | 'ended' | 'no'> {
    const named = askAgainAfter(error, refusals);
    if (named === undefined) return 'no';
    const listened = () => entry.listeners.size > 0 || (entry.awaited ?? 0) > 0;
    if (!listened()) return 'unshown';
    try {
      await this.#untilStopped(() => this.#wait(named * (1 + this.#random())), session);
    } catch (cause) {
      if (session.aborted) return 'ended';
      throw cause;
    }
    return listened() ? 'asked' : 'unheard';
  }

  /**
   * A reload of a list the reader had paged through reads as many pages again, following the
   * fresh first page's cursor: re-reading the first alone dropped every row loadMore had appended
   * at the next change anybody made. A page that does not arrive ends the walk there, with the
   * rows that did - fewer rows rather than none. The end of `session` ends the read: no page is
   * asked under the next session's token.
   */
  async #pagesAfter<T>(request: ResourceRequest, entry: ResourceEntry<T>, first: T, session: AbortSignal): Promise<T> {
    let combined = first as Paged;
    let read = 1;
    for (; read < (entry.pages ?? 1); read += 1) {
      const cursor = combined?.page?.next_cursor;
      if (!cursor) break;
      if (session.aborted) throw sessionEnded(session);
      try {
        const options = this.#options(request);
        const answer = request.body === undefined
          ? await this.#transport.get<T>(withCursor(request.path, cursor), options)
          : await this.#transport.send<T>('POST', request.path, nextPage(request.body, cursor), options);
        const arrived = answer.body as Paged;
        combined = { ...arrived, data: [...(combined.data ?? []), ...(arrived?.data ?? [])] };
      } catch {
        break;
      }
    }
    entry.pages = read;
    return combined as T;
  }

  /** The replica's answer to a request, as a state, or nothing where it cannot answer. */
  async #fromReplica<T>(request: ResourceRequest): Promise<ResourceState<T> | undefined> {
    const replica = this.#replica;
    if (!replica || !this.#storeFor) return undefined;
    try {
      const data = await this.#storeFor(request, replica.store);
      if (data === undefined) return undefined;
      const position = await replica.position();
      return { status: 'ready', data: data as T, at: position?.at ?? this.#clock.now(), source: 'replica' };
    } catch {
      // A store that cannot be read is no store: the failure the screen sees is the network's.
      return undefined;
    }
  }

  /**
   * An unreachable server with a replica attached, for a path the replica cannot answer: the
   * failure is named so - `sync.needs_connection` - rather than as a generic outage, because a
   * screen beside it is showing the copy and this one is what the copy does not hold.
   */
  #needsConnection(error: TransportError): TransportError {
    if (!this.#replica || !unreachable(error) || error.detailCode) return error;
    return new TransportError(error.kind, {
      status: error.status, code: error.code, detailCode: 'sync.needs_connection',
      params: error.params, fieldErrors: error.fieldErrors, requestId: error.requestId, cause: error,
    });
  }

  /**
   * Every entry a screen is showing from the replica, and every one the server could not answer,
   * read from the server again: what the loop runs once the server answered after a reconnect,
   * so a replica state is replaced by the first server answer rather than retried on every
   * render - and a read that failed while the server was away is not left failed until the tab
   * reloads - the account, read once at start, would stay "You" after every reconnect.
   *
   * A failure the server *answered* - a 403, a 404 - is the server's answer and stays: retrying
   * it would be asking for a better one. Only what could plausibly succeed now is asked again.
   */
  #recover(): void {
    for (const entry of this.#resources.values()) {
      if (entry.listeners.size === 0) continue;
      const isCopy = entry.state.status === 'ready' && entry.state.source === 'replica';
      const isUnanswered = entry.state.status === 'failed' && entry.state.error.isRetryable;
      if (isCopy || isUnanswered) void this.#load(entry.request, entry);
    }
  }

  /** A refused credential, told once to whoever asked to be told. */
  #noticeRefusal(cause: unknown): void {
    if (isRefusal(cause)) this.#onUnauthorized();
  }

  /** A server's answer to a read: published, or held while a write it covers is on its way. */
  #answer<T>(entry: ResourceEntry<T>, state: ResourceState<T>): void {
    if (entry.overtaken) entry.held = state;
    else this.#publish(entry, state);
  }

  /** A write on its way: the reads of what it names in flight now, and those asked meanwhile, are held. */
  #hold(flight: { readonly invalidates: readonly string[] | undefined }): void {
    this.#writing.add(flight);
    for (const entry of this.#resources.values()) if (entry.loading && covers(flight.invalidates, entry.path)) entry.overtaken = true;
  }

  /**
   * A write that ended without the server having it: each read it held, no other write still
   * holding it, is `shown`; `owed` also reads it again once a call is answered; `kept` shows it only
   * where the screen has nothing yet, since a queued write's prediction stands over it.
   */
  #unhold(flight: { readonly invalidates: readonly string[] | undefined }, then: 'shown' | 'owed' | 'kept'): void {
    this.#writing.delete(flight);
    for (const [key, entry] of this.#resources) {
      if (!covers(flight.invalidates, entry.path) || [...this.#writing].some((write) => covers(write.invalidates, entry.path))) continue;
      entry.overtaken = false;
      const held = entry.held;
      entry.held = undefined;
      if (held && (then !== 'kept' || entry.state.status !== 'ready')) this.#publish(entry, held);
      if (then === 'owed') this.#owed.add(key);
    }
    if (this.#reachable) this.#askOwed();
    this.#wakeHeldBack();
  }

  #askOwed(): void {
    if (this.#owed.size === 0) return;
    const owed = [...this.#owed];
    this.#owed.clear();
    this.#reload(owed.flatMap((key) => {
      const entry = this.#resources.get(key);
      return entry ? [[key, entry] as [string, ResourceEntry<unknown>]] : [];
    }));
  }

  #publish<T>(entry: ResourceEntry<T>, state: ResourceState<T>): void {
    entry.state = state;
    for (const listener of entry.listeners) this.#tell(listener, state);
  }

  /** A listener's throw is the screen's: it reaches `onListenerError`, never the write that published. */
  #tell<S>(listener: (state: S) => void, state: S): void {
    try {
      listener(state);
    } catch (error) {
      this.#onListenerError(error);
    }
  }

  #options(given: {
    idempotencyKey?: string;
    timeoutMs?: number;
    ifMatch?: string;
    stepUpToken?: string;
    signal?: AbortSignal;
  }): RequestOptions {
    return {
      token: this.#token(),
      idempotencyKey: given.idempotencyKey,
      ifMatch: given.ifMatch,
      stepUpToken: given.stepUpToken,
      timeoutMs: given.timeoutMs ?? DEFAULT_TIMEOUT_MS,
      signal: given.signal,
    };
  }

  /**
   * Drops what a write made stale. Everything, when the write did not say.
   *
   * The two halves of that are not the same, and treating them alike was a defect: an entry with
   * **listeners** is a screen somebody is looking at, and dropping it takes the listeners with it —
   * so the component that made the write is never told, and the change it just performed does not
   * appear. An entry with **no** listeners is a cache nobody is watching, and removing it is right:
   * reloading it on the spot would turn one write into a burst of requests for screens nobody has
   * open.
   *
   * So: watched entries are read again, unwatched ones are forgotten. The reload is not awaited —
   * a write returns what the server answered and does not wait for the screens around it to catch
   * up — and a reload that fails reaches its subscribers as a `failed` state like any other.
   */
  /**
   * A stream record's invalidation: narrowed by `scopeOf`, and gathered for `batchMs` so that a
   * burst reloads each stale read once. The reads are chosen when the record arrives; whether one
   * is still watched is asked when the batch ends.
   */
  #invalidateFor(record: ChangeRecord, options: ListenOptions): void {
    const prefixes = options.pathsFor(record);
    if (prefixes.length === 0) return;
    const stale = [...this.#resources].filter(([, entry]) =>
      prefixes.some((prefix) => matchesPath(prefix, entry.path)) && !unaffectedBy(record, entry, options.unaffected));
    const batchMs = options.batchMs ?? 0;
    if (batchMs <= 0) {
      this.#reload(stale);
      return;
    }
    for (const [key] of stale) this.#due.add(key);
    this.#dueTimer ??= setTimeout(() => {
      this.#dueTimer = undefined;
      const due = [...this.#due];
      this.#due.clear();
      this.#reload(due.flatMap((key) => {
        const entry = this.#resources.get(key);
        return entry ? [[key, entry] as [string, ResourceEntry<unknown>]] : [];
      }));
    }, batchMs);
  }

  #invalidate(prefixes: readonly string[] | undefined): void {
    const stale = [...this.#resources].filter(([, entry]) => covers(prefixes, entry.path));
    this.#reload(stale);
  }

  #reload(stale: readonly (readonly [string, ResourceEntry<unknown>])[]): void {
    for (const [key, entry] of stale) {
      if (entry.listeners.size === 0) {
        this.#resources.delete(key);
        continue;
      }
      // Somebody asked to be told about this one, so tell them. The request is the entry's own, so
      // a query keeps its document and a page keeps its cursor.
      void this.#load(entry.request, entry);
    }
    this.#wakeHeldBack();
  }
}

/** Whether a write invalidating `prefixes` covers `path`: `undefined` covers everything. */
function covers(prefixes: readonly string[] | undefined, path: string): boolean {
  return prefixes === undefined || prefixes.some((prefix) => matchesPath(prefix, path));
}

/**
 * Whether a name an invalidation carries covers a path an entry was read from.
 *
 * A plain name is a prefix, as it always was: `/items` covers `/items:query`, `/items/{id}` and
 * `/items/{id}/comments` alike. Two marks narrow it. A trailing `$` ends the name at the path
 * itself - the query string does not count, so `/items/{id}$` covers `/items/{id}?expand=labels`
 * and not `/items/{id}/comments`. A `*` stands for exactly one segment - a star in place of the
 * id under `/items/`, followed by `/reminders`, covers every entry's reminders, which is what a
 * record that names the reminder and not the entry needs. Nothing else is special: a path of
 * this API carries no `*` and no `$`.
 */
export function matchesPath(name: string, path: string): boolean {
  const isExact = name.endsWith('$');
  const pattern = isExact ? name.slice(0, -1) : name;
  if (!isExact && !pattern.includes('*')) return path.startsWith(pattern);
  const source = pattern
    .split('*')
    .map((part) => part.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
    .join('[^/?]+');
  return new RegExp(`^${source}${isExact ? '(?:\\?.*)?$' : ''}`).test(path);
}

function unaffectedBy(
  record: ChangeRecord,
  entry: ResourceEntry<unknown>,
  unaffected: ListenOptions['unaffected'],
): boolean {
  return unaffected !== undefined && entry.state.status === 'ready' && unaffected(record, entry.request, entry.state.data);
}

/**
 * How many of the waiting mutations the next push carries, at most `limit`: the batch ends after an
 * attachment's `SET_ADD` that a later mutation of the same entry, set and element follows, so that
 * the answer's placed element reaches that mutation before it is sent (`Queue.settle`). Only an
 * attachment can be placed differently; other sets stay one batch.
 */
function settledBefore(waiting: readonly PendingMutation[], limit: number): number {
  for (let i = 0; i < Math.min(limit, waiting.length); i += 1) {
    const add = waiting[i];
    if (add?.kind !== 'SET_ADD' || add.mutation.set !== 'attachments') continue;
    if (waiting.slice(i + 1).some((later) => namesElement(later, add.itemId, add.mutation.set, add.mutation.element))) return i + 1;
  }
  return limit;
}

/** A failure that never reached the server: no answer at all, or none in time. */
function unreachable(error: TransportError): boolean {
  return error.kind === 'offline' || error.kind === 'timeout';
}

/**
 * An answer that refuses an upload for now and not for good: unreachable, a busy server, a
 * sign-in that could not be renewed. The file stays queued with its bytes; only a refusal of
 * the file itself lets them go.
 */
function notNow(error: TransportError): boolean {
  return error.isRetryable || isRefusal(error);
}

/** What `:pull` answers, narrowed to what the engine reads of it. */
interface PullPage {
  readonly changes?: readonly unknown[];
  readonly cursor: string;
  readonly has_more?: boolean;
  readonly server_time?: string;
  readonly tombstone_window_days?: number;
}

/**
 * One change record out of the `data` of an event, or nothing.
 *
 * A frame this client cannot read is skipped rather than thrown: the stream is an accelerator, the
 * cursor has already moved past it, and a client that tore down its connection over one unreadable
 * frame would lose the ninety-nine readable ones behind it. A newer server sending an entity this
 * client has never heard of is the ordinary case of that, not a defect.
 */
function recordOf(data: string): ChangeRecord | undefined {
  let parsed: unknown;
  try {
    parsed = JSON.parse(data);
  } catch {
    return undefined;
  }
  if (parsed === null || typeof parsed !== 'object') return undefined;
  const record = parsed as Partial<ChangeRecord>;
  if (typeof record.entity !== 'string' || typeof record.entity_id !== 'string') return undefined;
  return record as ChangeRecord;
}

/** A wait spread over half to one and a half of itself, so waits begun together end apart. */
function spread(ms: number, random: () => number): number {
  return ms * (0.5 + random());
}

/**
 * A wait of at least `ms`, spread over one to one and a half of it: where `ms` is the server's word,
 * refused callers do not all ask again at the same second, and none asks before it.
 */
export function spreadAbove(ms: number, random: () => number): number {
  return ms * (1 + 0.5 * random());
}

/** Doubling, to a ceiling. Deterministic, because a test that cannot predict the wait cannot assert it. */
function backoff(attempt: number): number {
  return Math.min(RECONNECT_BASE_MS * 2 ** attempt, RECONNECT_MAX_MS);
}

/** The default wait: a timer that ends early when the listener is stopped. */
function sleeper(signal: AbortSignal): (ms: number) => Promise<void> {
  return (ms: number) =>
    new Promise<void>((resolve) => {
      const done = () => {
        clearTimeout(timer);
        signal.removeEventListener('abort', done);
        resolve();
      };
      const timer = setTimeout(done, ms);
      signal.addEventListener('abort', done, { once: true });
    });
}

/**
 * Puts the cursor in the query string of a `GET`, replacing one that is already there.
 *
 * A `URL` needs an absolute one to parse, so a base is supplied and then discarded - the path this
 * package deals in is relative to the API root by design (ADR-0028), and building it by hand is
 * how a path with an existing query acquires a second `?`.
 */
function withCursor(path: string, cursor: string): string {
  const url = new URL(path, 'http://localhost');
  url.searchParams.set('cursor', cursor);
  return `${url.pathname}${url.search}`;
}

/** Puts the cursor in the `page` of a query document, leaving the rest of the question alone. */
function nextPage(body: unknown, cursor: string): unknown {
  const document = (body ?? {}) as Record<string, unknown>;
  const page = (document.page ?? {}) as Record<string, unknown>;
  return { ...document, page: { ...page, cursor } };
}

/** Direct writes made while an earlier one waits after the limiter's refusal (`SyncEngine.#write`). */
interface WriteChain {
  /** Settles once the last write of the chain is answered or thrown. */
  last: Promise<void>;
  /** The limiter's refusal a write of the chain was thrown with: the writes held behind it end with it. */
  refusal?: TransportError;
}

interface ResourceEntry<T> {
  /** What the map holds it under: the path, plus the document where there is one. */
  readonly key: string;
  /** The path alone, which is what invalidation matches against. */
  readonly path: string;
  /**
   * The request it was loaded with, so that a reload repeats the same question.
   *
   * A query's document and a paged read's cursor both live here. Without it an invalidation could
   * only re-fetch a path, which for `POST /items:query` is not a question at all.
   */
  readonly request: ResourceRequest;
  state: ResourceState<T>;
  listeners: Set<Listener<T>>;
  /** The read on its way, while one is - so a second ask joins it rather than racing it. */
  loading?: Promise<void>;
  /** The one read promised after it, when something changed while it was on its way. */
  next?: Promise<void>;
  /** The tag the last successful read carried, so a write can state the version it saw. */
  etag?: string;
  /** How many pages the reader holds, loadMore's included, which a reload reads again. */
  pages?: number;
  /** A refused read the next screen asks again: `unshown` published the failure over any data, `unheard` kept the data. */
  unasked?: boolean;
  /** How many `refresh` calls await the read: each listens as a screen does until it is answered. */
  awaited?: number;
  /** Whether a write covering the entry was on its way while the read in flight was: its answer is not published. */
  overtaken?: boolean;
  /** The answer held back while such a write is on its way, shown if the write ends without the server having it. */
  held?: ResourceState<T>;
}

/** Whether a push's refusal says the server does not know the mutation's kind. */
function unknownKind(result: SyncMutationResult): boolean {
  return result.error?.message_code === 'sync.kind_unknown' || result.error?.code === 'sync.kind_unknown';
}
