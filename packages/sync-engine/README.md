# @hubtask/sync-engine

The data seam of the first-party clients: framework-agnostic TypeScript that owns every call to a
Hubtask server, so that no component ever talks to a transport. It implements the client half of
the synchronisation protocol in [`offline-sync.md`](../../docs/architecture/offline-sync.md)
against three ports — `Transport`, `Storage`, `Clock`
([ADR-0033](../../docs/adr/ADR-0033-shared-client-architecture.md) §2). The rules for changing it
are in [`AGENTS.md`](./AGENTS.md).

```ts
import { FetchTransport, SyncEngine } from '@hubtask/sync-engine';

const engine = new SyncEngine({
  transport: new FetchTransport({ baseUrl: '/api/v1' }),
  token: () => platform.bearer(),
});

const stop = engine.subscribe<Account>({ path: '/accounts/me' }, (state) => {
  // 'idle' | 'loading' | 'ready' | 'failed' — one union, so a caller that forgets a state does
  // not compile.
});
```

## Reading

* **A resource** is subscribed to, refreshed and paged. A resource that already holds data keeps
  publishing it while the next answer is on its way: `loading` is published for the first read and
  for a retry after a failure, never over `ready`, so a reload neither collapses a list to its
  skeleton nor takes the keyboard focus with it.
* **A read the limiter refused** (`429`) is asked again after `Retry-After`, at least a second,
  spread up to twice that, while a screen listens or a `refresh` awaits it: up to six refusals in a
  row before the screen is told, so at most five waits of up to 10 s each, about 50 s besides the
  asks themselves, before a read is reported failed. Meanwhile the screen keeps `loading` or its
  data. A refusal that names a wait longer than five seconds fails at once, so the screen can say
  the time. Such a refusal, or the sixth, is published even when nobody listens: the next screen
  shows it and does not ask by itself. Any other refusal nobody listens to - a `refresh` whose
  caller paces itself (`{ paced: true }`, as the board's pictures do), or a read whose screen closed
  while it was on its way - is published at once and asked again by the next screen; one whose
  screen closed during the wait publishes nothing and is asked again by the next screen, which finds
  `idle` or the data it had. A screen that subscribes to a refusal nobody saw is handed `loading`,
  never the refusal, and the read is asked again. Any other failure is published in the turn it
  arrives.
* **A read sent as a `POST`** goes through `mutate` with `read: true` - in the web app the searches,
  a query line's count, an entry form's evaluation, the previews of a structure, a policy, a
  workflow's publishing and the workflow scheme, a step tried and the instance settings' plan, and
  no request to the AI provider. Another method with `read: true` is refused before it is sent. Such
  a read is never queued, makes nothing stale, and a `429` is asked again by the same rule while its
  caller awaits it and its `signal` has not stopped it - a stop ends a wait at once, thrown as a
  stopped request is (`timeout`); the sixth refusal or a longer wait is thrown. No such read of the
  web app passes a `signal` today: a search overtaken by a newer one is asked again until answered or
  failed, and its answer dropped. Anything else sent through `mutate` is a write, sent again only
  after the limiter's own refusal ("Writing"). `SyncEngineOptions.wait` and `random` let a test
  hold the wait.
* **`If-Match`.** The engine holds the `ETag` each read carried and hands it to the caller as
  `state.etag`; the caller passes it back through `mutate`'s `ifMatch`. It is not applied behind
  the caller's back, because a write's path and a read's path are only usually the same. A stale
  version is `409 version_conflict`, never `412`
  ([ADR-0025](../../docs/adr/ADR-0025-precondition-failures.md)); `TransportError.isVersionConflict`
  reads the code, because a taken container name is a `409` too.
* **`If-None-Match`.** `ResourceRequest.revalidate` asks again with the tag of the copy the entry
  holds from the server, and a `304` publishes that copy as `ready` again. No tag is named for a
  copy from the replica, over more than one page, or after `reset`, which holds none; a `304` to a
  read that named none fails as `malformed`.
* **A read that is a `POST`.** `ResourceRequest.body` makes one: `/items:query` and `/search` take
  a document, because a search term in a query string travels through access logs (`security.md`
  §9). Such a resource is keyed on the path *and* the document, with its keys sorted, so two board
  columns are two subscriptions and `{a, b}` and `{b, a}` are one.
* **A page appended.** `loadMore` concatenates rather than replaces. The cursor is the server's —
  opaque, never parsed or built — and goes in the query string of a `GET` and in the `page` of a
  query document. A grouped result is not paged here: each group is continued by asking for that
  group again, which is a different subscription. A page that fails leaves the pages that arrived.
* **Invalidation.** `mutate`'s `invalidates` is a list of path names; omitting it invalidates
  everything. A trailing `$` names the path itself and not what hangs under it (`/items/{id}$` is
  the entry, with or without its query string, and not its comments); `*` stands for one segment.
  `matchesPath` is the one place that reads them, and the webapp keeps its names in
  `apps/webapp/src/lib/data/touches.ts`. A watched entry is read again with the request it was
  loaded with; an unwatched one is forgotten. An invalidation that arrives while the same entry is
  being read shares one follow-up read with everything else that arrives meanwhile, and the
  follow-up is never skipped, because the read in flight may predate the change.
* **A read answered while a write is on its way** is not published where the write names its path:
  it may predate the change. The answer is held. Once the write is answered or refused, or its caller
  stops it, the path is read again and the held answer dropped. A write that did not reach the
  server and was not queued shows the held answer and reads nothing again; one that timed out may
  have been applied, so what it names is read once more when a call is answered. A push of queued
  writes holds reads the same way; a byte transfer holds none. A `refresh` that awaits a first read
  held so answers once the write has ended, never `loading`.
* **A listener that throws** harms nobody else: each is called in its own guard, the other
  listeners and the write that published are untouched, and the throw reaches
  `SyncEngineOptions.onListenerError`, by default thrown again in a microtask.

## The replica

`attach(storage, identity)` gives the engine a store — one database per API origin and account,
opened by the platform seam — and mints the device (a UUIDv7 held in the store, §9.1) and the
hybrid logical clock (`hlc.ts`: the server's textual form, physical time from the `Clock`, a
counter, the device; the physical part never moves backwards). `IndexedDbStorage`,
`SqliteStorage` and `MemoryStorage` are held to one contract by `test/storage.test.ts`; nothing
under `apps/` touches IndexedDB. `Storage.deleteIf(collection, id, same)` deletes a record only
where `same` accepts what is held then, in one step no other write of that record comes between:
the web app's kept live words use it, so a tab never deletes what another tab saved since.
There is no encryption in the browser store: what must not sit unencrypted on a shared machine does not go there at all (ADR-0033 §4), and `clear()` deletes the
database rather than emptying it (§9.6). `SqliteStorage` is the installed apps' copy: the shell
keeps it in SQLite encrypted under a key in the platform's keystore (`apps/webapp/src-tauri/src/copy.rs`),
called through a function the platform seam hands in, so this package needs no shell's library;
a record travels as JSON with its bytes as base64, `clear()` deletes the database and keeps the
key, and `forget()` - sign-out - removes both.

`listen` takes the **initial synchronisation** when the store holds no cursor (`POST
/sync:snapshot`, read line by line, its cursor kept from the last line; after a second snapshot
that ends without one, the engine walks `:pull` from nothing) and the **delta** from the held
cursor otherwise — on start, on every reconnect and after every push. The cursor advances in the
store on the frame, so a reload continues where the tab was. With `firstSynchronisation: 'pages'`
— the installed apps' choice — the engine skips the snapshot and walks the pages from the start;
each page's cursor is held, so a first synchronisation cut short is continued by the next
catch-up after the last page held rather than begun again (SY-B).

**Applying a record** transcribes a decision the server already took: a whole object replaces the
stored document, a field updates that field, a set record adds or removes an element in the set
held beside the document, a `DELETE` removes the entity and everything under a container, and
`ACCESS_REVOKED` does what a subtree deletion does (§6). Each record the server sends is filed
under the container its envelope names (`containerId`, `null` for a record of the whole
workspace), and a revocation takes every record filed under the lost containers, the conflicts of
its entries with them; the device's own writes keep the filing they found. An answer to a push is
transcribed only into a record the copy still holds. After a fresh snapshot asked for under
`filing`, a record still held without a filing, that no queued change names, is swept: the
snapshot no longer delivers it. An unknown field or entity is stored as it came (§9.7). Every record is applied and then invalidates what the application's `pathsFor` names
— the engine does not learn what a hub is. `sync.cursor_too_old` empties the store, keeps the
device and synchronises again (§9.4); `sync.cursor_invalid` forgets the cursor and keeps the copy;
`reset()` deletes the store, which is what sign-out means (§9.6). `resynchronise(reason)` asks for a
fresh snapshot over the copy, once per device and reason: the next catch-up walks the delta from
the held cursor and then reads the snapshot whole, an open stream reconnects to do it now, and
offline the request waits in the store. When one is due is the application's to say (§4.2), with
one exception the engine takes itself: a move offline that the server refuses as
`sync.kind_unknown` (an older server in a rolling update) asks for one under the reason `place`,
asked again whenever a refusal comes after the last snapshot under it was taken.

**A bound** (`bound: ReplicaBound`, the browser's alone, offline-sync.md §1) stops an initial
synchronisation once more records than `records` that `counts` accepts have arrived, empties the
copy (the queue kept) and walks again with the containers `containers()` names as scopes, held in
the store; past the bound again it keeps the first half, and a copy of one container is held whole.
The stream's records outside the held containers are not written to the copy and still invalidate.
`heldContainers` says what is held, `renarrow()` asks `containers()` again and takes the copy afresh
where the answer changed. The engine still learns no product: which records count and which
containers are wanted are the application's.

## Writing

`mutate` writes directly while the queue is empty and the server answers. Otherwise — and when a
direct write fails to reach the server — the application's `mutationFor` — the counterpart of `pathsFor` — maps the write to the mutation
`:push` takes, or answers nothing for a write the frame cannot carry. A queued mutation gets an
`op_id` (UUIDv7, once per intent, §9.2) and a clock per field, is written to the store's `queue` in
order, and its **prediction** is applied to the replica marked `pending`. `push()` sends batches of
at most 500 in order, on every reconnect, at `reconnect()` and at once when something is queued
while the server answers, and applies each result as the server's word: `APPLIED` and `MERGED`
write `server_state` over the prediction (a `SET_ADD`'s `placed_element` takes the pushed
element's place in the set and in the queued mutations of that entry and set that name it; a batch
ends after an attachment's `SET_ADD` such a mutation follows, and other sets stay one batch), `CONFLICT` writes the server's state and keeps both values in `conflicts`,
`REJECTED` keeps the mutation with its code in `rejected` until dismissed. A push that does not
reach the server leaves the queue as it was; `sync.device_revoked` empties the copy, forgets the
device and keeps what the queue held as refused. `queue()` publishes the count, the oldest moment,
the rejected and the conflicts — what the `SyncStatus` component renders. `ordering.ts` mints the
order keys a reorder needs offline, with the server's cases as its test.

**A direct write the limiter refused** is sent again by the read's rule while its caller awaits
it and its `signal` has not stopped it: after `Retry-After`, at least a second and at most five,
spread up to twice that, up to six refusals in a row; a longer wait or the sixth refusal is thrown.
It is sent unchanged, its body, `Idempotency-Key` and `If-Match` included. Only the limiter's own
refusal of a signed-in caller counts: a 429 with the detail code `access.rate_limit_exceeded` at
the level `credential`, `token` or `tenant`, for a request that carried a bearer. The limiter
answers it before anything reads or stores the request, the idempotency guard included, so the
write never ran. Every other 429 - a use case's own code, a sign-in's or a public form's limit,
which spend the address's budget against guessing - and every other failure are thrown at once.
While one write waits, a direct write made after it waits for it to be answered or thrown, so
changes reach the server in the order they were made; one whose caller stops it meanwhile ends at
once and still holds the writes after it behind the first. A write already on its way when an
earlier one is refused is not held back: the two left within one round trip, and a caller whose
writes depend on each other awaits the first. The writes held so form a chain and spend one
budget: when a write of the chain is thrown for the limiter's refusal - the sixth, or a wait over
five seconds - the writes held behind it are thrown at once with the same refusal, so a chain behind
a bucket that keeps refusing ends within one bound of about 50 s. A write answered lets the next go
out as usual, and a write made after the chain ended starts afresh. A queued write is not sent again
by this rule: a push the limiter refused stays queued, as after any failed push, until the next
trigger.

**A session's waiting requests end with it.** The token is asked for on every send, and after
`reset` or `release` it may be the next person's. Both end the session: a write or a declared read
waiting after the limiter's refusal, every write held behind one, and a resource read waiting to be
asked again fail at once as a stopped request does (`timeout`). None is sent again or queued, and a
resource read answers the caller still awaiting it with that failure, never with the next session's
data or copy. A write on its way that then fails to reach the server is thrown, not queued into the
next account's store. A reload of several pages asks no further page, and fails so too. A push
sends no further batch of the queue it started with; `release` keeps that queue for the same
account's next sign-in.

The kinds beyond the entry (a reminder, a series, a container, a label, a bucket) predict into
their own collections under the identifier the application minted — whole on creation, the moved
fields on a patch, gone on a deletion — and a template applied predicts nothing: its entries arrive
with the next pull.

**A file captured offline** (`capture`) is the installed apps' alone: an engine built with
`holdsFiles` keeps its bytes in the store's `files` under the operation's identifier and queues a
step in order. The push uploads it first (`POST /media`, the bytes through `transfer`,
`:confirm`, all under the operation as `Idempotency-Key`), turns the step into the `SET_ADD` that
attaches the object, and only then pushes what was made after it. A step repeated after a
release is staged from its key's record with the first address: a file already sealed is
confirmed under the same key, an address the content route refuses is staged once more under a new
key. A refusal of the file itself is kept in `rejected` with its code, and the bytes leave the
store; a refusal for the workspace's storage (`capacity.media_bytes`) keeps them with the record
(`file`) until `sendFileAgain` captures the file anew under a new key or `dismissRejected` deletes
them. A busy server or a sign-in that lapsed keeps the step and its bytes for the next push. Until
then the bytes are the device's own: emptying the copy keeps them. Without `holdsFiles` — the
browser, whose store is not encrypted — `capture` is refused with `sync.needs_connection`.

## The network primitives

* **`Transport.stream`** reads `GET /stream` from the response body; `engine.listen` keeps one
  connection per tab. `connectTimeoutMs` bounds the wait for the headers, `idleTimeoutMs` the
  silence between chunks. `401` ends the session through the one hook, the two cursor refusals
  recover as above, and a `503` waits the `Retry-After` the server named; a stream refused at the server's cap
  (`sync.stream_unavailable`) waits at least that, growing and spread with each refusal, and
  `onConnection` says `'refused'` so the client can say "live updates paused". A stream the
  server closed is opened again after the `retry` it suggested. `reconnect()` is the client
  telling the engine its network returned: the queue is pushed at once, and a loop waiting out a
  `retry` or a backoff opens the stream now; a wait the server named in `Retry-After` is kept.
* **`Transport.transfer`** is the middle step of the three-step upload (arc42 §8.4): the bytes go
  to a presigned URL with no bearer and `credentials: 'omit'`, under a deadline sized by the bytes,
  with progress reported as they leave. `engine.transfer` invalidates only what the caller names.
* **`Transport.document`** is a `POST` whose answer is a file — `POST /views/{id}:export`. The
  response headers come back uninterpreted beside the bytes (`Export-Truncated` is the
  application's to read), and it invalidates nothing.
* **`engine.landed`** is a write a server job made after its request was answered - an import -
  read again under the prefixes the caller names, never everything: the job writes no change log
  entries, so the stream does not say.

## Testing

`test/fakes.ts` holds the fake `Transport` and fixed `Clock` every test drives the engine with. The
conformance run plays §9's eight points through the engine's own API against a real instance:

```bash
pnpm --filter @hubtask/sync-engine conformance --base-url … --token …
```

`test/conformance.test.ts` holds it to its claims against `test/fakeServer.ts`, and CI runs it
against the Compose stack (`engine-session`).
