# Stage 4 — The copy on the device and the offline queue

Read-only analysis at `main` `05ba18b48`, 2026-12-17. Nothing was built, run or walked. Every
statement about today names where it was read. Paths under `engine/` are
`packages/sync-engine/src/`, under `webapp/` are `apps/webapp/src/lib/`.

Inputs: the six issues (bodies and comments read whole), `validity-clients.md`, `today-issues.md`,
the draft `skilltest/out/baseline-case-2/` (README, specification, not the mockups' HTML), and the
code and documents cited below.

---

## 1. Items

| # | Issue | Verdict | Size |
|---|---|---|---|
| I-1 | #1897 revoked hub leaves pages, boards, board comments | valid, wider than stated | bigger |
| I-2 | #1810 offline move of page / board / container refused | valid | bigger |
| I-3 | #1796 page opened offline cannot be edited | valid | bigger, with I-4 |
| I-4 | #1973 (D-30) device keeps boards' live documents | valid; owner's budget first | bigger, with I-3 |
| I-5 | #1794 stale offline timer stop stays refused | valid, wording nuance | one step |
| I-6 | #1894 offline patch to an entry the copy lacks shows a partial entry | valid | one step |
| I-7 | finding: emptying the copy deletes a captured file's bytes | valid, wider than stated | one step |

### I-1 — #1897: a revoked hub's pages, boards and board comments stay on the device

**True today.**
- `engine/replica.ts:225-229` applies `ACCESS_REVOKED` as `#deleteSubtree(root)`.
  `#deleteSubtree` (`:308-338`) builds the gone set from `containers` by `parent_id`, then deletes a
  record only where its *document* carries `collection_id` or `container_id` in that set
  (`:328-333`). It skips the device's own collections (`:326`, `OWN_COLLECTIONS` at `:35`).
- `#upsert` (`:237-282`) never stores the change record's envelope `container_id`; the stored
  record (`engine/schema.ts:25-53`) has no place for it.
- Pages and boards name their hub as `hub_id` (`engine/schema.ts:262`; the page record at
  `core/application/service/knowledge/Space.go:353-354`). Board comments go only with a board's own
  `DELETE` (`replica.ts:284-301`).
- **Wider than the issue says.** The walk files every record under a container in the envelope
  (`core/application/service/sync/InitialSync.go:267`): pages (`:933`), boards (`:946`), board
  comments (`:959`), but also a hub's entry types (`:867`), levels (`:880`), workflows (`:906`),
  templates (`:853`, by scope), configuration items (`:972`) and module settings (`:473`). Whether
  each of those documents also carries `collection_id`/`container_id` was not checked one by one;
  any that does not stays after a revocation the same way. The stream's records carry the same
  envelope (pages `Space.go:172`, boards `whiteboard/Studio.go:204`, comments
  `whiteboard/Comments.go:154-156`).
- The conflicts store keeps, after a revocation, a notes conflict's `theirs` - another person's
  text (`engine/queue.ts:280-290`); conflicts are an own collection and are never touched by the
  deletion (`replica.ts:35`, `:326`).
- The test that claims the rule, `packages/sync-engine/test/replica.test.ts:326-344` ("leaves
  nothing of the hub"), checks containers, an item, a label and a comment only; its fixture holds
  no page or board. UC-SYN-04 is `state: built` and cites that test
  (`docs/usecases/sync/UC-SYN-04-…md:8-10`); its check 1 ("remove everything under it") is not met
  for pages, boards, comments and the hub-filed records above.
- Rule: `offline-sync.md` §6 (`:518`) "the client **must** delete the affected objects", §9
  rule 3 (`:560`).

**Premise corrected.** The issue cites "§9.3" as "holds nothing of a place the person can no longer
read"; §9 rule 3 says "After `ACCESS_REVOKED` or `sync.gone`, local data is deleted." Same intent.

**Left to do.** File every replica record by the envelope's container and remove by it; remove a
revoked hub's conflicts; bring existing copies to the new filing once; a test that holds a page, a
board, a board comment, a hub's entry type and a conflict. Design in §2.1.

**What the draft got wrong here.** It made "unsent changes discarded with a count" (its R4) a
requirement. No owner request for it was found (no `decision` issue, nothing in the use cases or
`docs/vision/`); it came from the flawed extract. It contradicts §9 rule 6 (`offline-sync.md:563`)
and UC-SYN-04 story and check 4 (`UC-SYN-04-…md:25-27`, `:37-38`). Today's behaviour already meets
check 4 and leaks nothing of another person (§2.1 "Unsent changes"). The draft's `containerIds` on
every queued change, its store format 2 and its read-before-push order (its C-7, C-8) exist only to
serve that discard and fall away with it.

### I-2 — #1810: a move of a page, a board or a container made offline is refused

**True today.**
- `webapp/data/replica.ts:1270-1400` `mutationFor` maps no `POST /pages/{id}:move`,
  `/whiteboards/{id}:move`, `/containers/{id}:move` or `:reorder`; its comment says a container's
  place stays online (`:1233-1236`).
- A write the frame cannot carry is sent directly; offline it fails and is not queued
  (`engine/SyncEngine.ts:742-765`, `#enqueue` `:903-933` returns `undefined`).
- The sidebar writes the moves at `webapp/data/pages.svelte.ts:97`, `whiteboards.svelte.ts:74`,
  `containers.svelte.ts:388-419` (a hub only by `:reorder`, a collection to another hub by `:move`),
  and says `app.nav.move_offline` (`webapp/frame/WorkspaceNav.svelte:659-663`,
  `locales/en.json:2762`). The walk `apps/webapp/e2e/kompassmove.test.mjs:354-370` asserts the
  refusal.
- The push's kinds are a closed enum (`api/openapi.yaml:45550-45559`); an unknown one is
  `sync.kind_unknown` and one not applied `sync.kind_unavailable`, neither recorded
  (`core/application/service/sync/PushChanges.go:247-250`, `:277-282`).
- A page move records one whole-object `UPSERT` under the hub
  (`knowledge/Space.go:150-180`, `MovePage` `knowledge/Pages.go:725-797`, input `page_id`,
  `parent_id`, `after_id` at `:844-846`). The record carries no `Field`, so no `field_clock` row is
  stamped (`infrastructure/postgres/ChangeLog.go:106-117` stamps only when `change.Field` is set).
- The entry's own `MOVE` is LWW on the parent's clock: a stale move is answered `MERGED` with the
  server's state; a winning one goes through `MoveWorkItem` under the device's reading
  (`core/application/service/sync/Move.go:15-21`, `:60-65`, `:89`). §4.2's hierarchy row says
  "LWW with server-side cycle detection" (`offline-sync.md:348`), ordering "fractional indexing"
  (`:347`). `field_clock` is keyed by entity and field (`db/migrations/0083_field_clock.sql:24-31`),
  so pages, boards and containers can be clocked without a migration.
- A push answers `server_state` only on `APPLIED`/`MERGED` (`PushChanges.go:87-89`); on `REJECTED`
  the device only unmarks the prediction (`engine/queue.ts:316-318`).
- UC-WRK-38 check 8 (`docs/usecases/work/UC-WRK-38-…md:49-50`) asks only: offline a move shows at
  once with *waiting*; a refusal returns the row and says why. Its *Today* (`:64`) says met in part.

**Premises corrected.** The issue proposes `CONTAINER_MOVE` and "the protocol's version". The
sidebar orders hubs and collections by `:reorder`; a collection to another hub needs the preview
of UC-WRK-39 and stays online; there is no protocol version (`offline-sync.md` §3.2 "A new kind is
an additive enum value", §9 rule 7). The draft's "first move to reach the server stands" (its R2,
C-4) also came from the extract and contradicts §4.2's hierarchy row; it is not taken (§4, OP-4).

**Left to do.** Three kinds `PAGE_MOVE`, `WHITEBOARD_MOVE`, `CONTAINER_REORDER`, applied through
the online use cases under LWW, a feature flag in the manifest, the prediction, the words. §2.2.

### I-3 — #1796: a page opened offline cannot be edited

**True today.**
- `offline-sync.md:742-749`: the device keeps only a live document's unsent words (`live_unsent`);
  `:755-761`: a page from the copy is "not writable: writing is the live document's, which needs the
  server". `webapp/data/replica.ts:734` answers a page from the copy with `writable: false`.
- `packages/editor/src/live.ts:144-156` `#restore` applies only the kept unsent updates;
  `webapp/pages/PageEditor.svelte:690-730` builds a read-only editor and replaces it with a writable
  one at `onSynced`, i.e. after the server's state arrived.
- UC-DOC-02 check 3 (`docs/usecases/knowledge/UC-DOC-02-…md:27`) covers "an open page" only;
  UC-DOC-19 check 7 says "offline a note is read, not written, and says so" and *Where it ends*
  calls offline writing "a following concept" (`UC-DOC-19-…md:46-54`). The levels concept's O-10
  decided exactly that (`docs/backlog/levels/README.md:1309`).

**Left to do.** With I-4: keep the live document's last state for documents this device opened,
start the writer's editor from it offline. Owner's points OP-1, OP-2.

### I-4 — #1973 (D-30): a device keeps the live document of boards it opened

**True today.** `docs/backlog/whiteboard/decisions.md:2505-2590` (D-30): a writer's board takes no
change until the live document arrives (`webapp/whiteboards/store/BoardStore.svelte.ts:188-209`,
`:261`, `:274`); the live document is 1.87-1.93 times the saved scene (5,000 notes: 1,278 KiB);
a probe on the real `LiveDocument` showed a kept copy merges correctly in four cases and that
editing without a copy loses one side. The follow-up plan is written there (keeper `loadState`/
`saveState`, collection `live_state`, bound by count and bytes, dropped with the record).
D-30 says the storage budget "is set nowhere and needs a cap" and that offline writability of a
kept board is the owner's (UC-CNV-01 *Where it ends*, `offline-sync.md` §13). A board from the copy
is `writable: false` (`webapp/data/replica.ts:986`). UC-CNV-01 check 9 and *Where it ends*
(`docs/usecases/whiteboard/UC-CNV-01-…md:33`, `:120`).

**Left to do.** One design with I-3 (§2.3), after OP-1 and OP-2.

### I-5 — #1794: a stale offline timer stop stays refused

**True today.** The stop travels as `ENTITY_PATCH` of `time_timer` with the device's `stopped_at`
(`webapp/data/replica.ts:1424-1426`), applied through `StopTimer`
(`core/application/service/sync/Entity.go:64-67`). `StopTimer.ExecuteAt`
(`core/application/service/timekeeping/Timers.go:169-210`) stops whatever timer runs now; with none
it answers `timers.not_running` (`:186-188`); with one started after the stop's moment,
`Timer.Stop` answers `timers.not_started` (`core/domain/model/timekeeping/Timesheet.go:222-231`).
One timer per person (`Timers.go` descriptor "timers.running"). The device files the refusal in
`rejected` until dismissed (`engine/queue.ts:292-318`).

**Premise corrected.** Not "stays in the queue": it is listed as refused until dismissed. And the
same stale stop also arrives when no timer runs any more (stopped on the other device, none
started): `timers.not_running`, equally unresolvable. Both are the case.

**Left to do.** A queued stop whose moment lies before the running timer's start, or that finds
none running, is answered `MERGED` and changes nothing. §2.4.

### I-6 — #1894: an offline change to an entry the copy does not hold shows a partial entry

**True today.** `mutationFor` queues `ITEM_PATCH` without asking whether the copy holds the entry
(`webapp/data/replica.ts:1283-1287`). The prediction upserts only the written fields
(`engine/queue.ts:197-215`), and `#upsert` merges them into `existing?.document ?? { id }`
(`engine/replica.ts:272`); `SET_ADD`/`SET_REMOVE` and `MOVE` do the same (`queue.ts:217-225`,
`replica.ts:262`). Offline, the entry's screen reads the copy again after the write
(`SyncEngine.ts:925-927`) and gets that partial document. The walk is `apps/webapp/e2e/meanwhile.test.mjs`
(stubbed server). A precedent: §4.4 already says "A change of an entity the copy does not hold goes
online" for the vocabulary, the timer and time records (`offline-sync.md:459`, `:461-469`, `:477`), and
`timerOf` does it in code (`webapp/data/replica.ts:1403-1430`).

**Left to do.** The same rule for an entry's kinds. §2.5.

### I-7 — finding: emptying the copy deletes a captured file's bytes

**True today.** Bytes wait in collection `files` (`engine/queue.ts:27`, `:382`), which is not in
`OWN_COLLECTIONS` (`engine/replica.ts:35`), so `empty()` (`:359-365`) deletes them while the queue
keeps the step. `empty()` runs on `sync.cursor_too_old` (`SyncEngine.ts:1400`), on a session that
ended unasked (`release()`, `:1488-1505`) and on a re-narrowed copy (`#holdScope`, `:1544-1547`,
called at `:1539`, `:1560-1562`). The upload then fails `sync.capture_lost` (`SyncEngine.ts:974`),
which has no text in `locales/en.json` or `de.json` (searched). Only the installed apps hold files
(`webapp/platform/shell.ts:270`; browser `browser.ts:148`). It breaks the owner's answer on #1765
(bytes kept in the encrypted copy until upload) and SLO-8 (`observability-reliability.md:37`).

**Draft corrected.** The draft found only the resynchronisation; `release()` and the re-narrowing
are the other two triggers.

**Left to do.** `files` joins `OWN_COLLECTIONS`; text for `sync.capture_lost`. Test first, own
commit (fix where found).

---

## 2. The design

The stage's shared cause: the device's copy does not know where a record is filed (I-1, I-4's
dropping), and the queue's edge cases leave the person with something wrong or unresolvable
(I-2, I-5, I-6, I-7). Three designs: filing (§2.1, serves I-1, I-3/I-4's drop, I-7), offline moves
(§2.2), kept live documents (§2.3); two small rules (§2.4, §2.5). No server table changes; no
migration in this stage.

### 2.1 Filing by the envelope, and what a revocation removes (I-1, I-7) — structural (sync)

**Data on the device.**
- Today `StoredRecord` = `id, document, version, seenAt, sets?, hlc?, pending?, tombstone?`
  (`engine/schema.ts:25-53`).
- Targeted: adds `containerId?: string | null` - the change record's `container_id` as the server
  filed it. `#upsert` writes it from `record.container_id` when the record names one, and keeps the
  held one when a record (a prediction, `queue.ts:444`, or a per-field delta without it) carries
  `null`. A key that is absent means "filed before this build".
- `files` joins `OWN_COLLECTIONS` (I-7).

**The removal.** `#deleteSubtree(root)`:
1. the gone set from `containers` by `parent_id`, as today;
2. every non-own record whose `containerId` is in the gone set; a record without the key falls
   back to today's `collection_id`/`container_id` test;
3. today's `#deleteUnderItems` and the comments of each removed board (both now also covered by
   step 2, kept for records without the key);
4. own collections: `conflicts` whose `itemId` was removed in step 2 (their `theirs` is another
   person's text; the displaced version is on the server, `offline-sync.md` §5); `live_state`
   records whose document was removed (§2.3);
5. the queue, `rejected`, `files` and `live_unsent` stay - see "Unsent changes".

No product knowledge enters the engine: it reads the envelope, not `hub_id`
(`packages/sync-engine/AGENTS.md` "No product knowledge").

**Unsent changes of a revoked hub (no rule change).** A queued change is pushed as today and the
server refuses it `forbidden` (§6, `offline-sync.md:526`); the device lists it as refused until
dismissed (`queue.ts:292-318`), meeting UC-SYN-04 check 4. What it lists is the person's own
values (`local`, `mutation`, `queue.ts:300-305`) and, for *where*, the title from the copy or the
identifier when the copy no longer holds it (`webapp/data/queue.svelte.ts:46-50`) - nothing of
another person. The order of push and read on reconnect (`SyncEngine.ts:1456-1459`) does not
matter for this. A page's unsent words (`live_unsent`) stay until sign-out, as §13 already says of
a tab never opened again (`offline-sync.md:742-749`); they are the person's own and cannot be sent
(the realtime door refuses, `4403`). The refused-list's *where* for a subject the copy lost reads
"no longer available to you" instead of an identifier (one locale key). The owner may choose to
discard instead - OP-3, not recommended.

**Existing copies.** A held record without the `containerId` key was filed before this build. The
application asks once `engine.resynchronise('filing')` when the store holds such a record (the
precedent `fetchStructureAfresh`, `webapp/data/replica.ts:160-182`; engine `SyncEngine.ts:1635-1643`
keeps "once per device" and waits offline). The walk carries the envelope for every record
(`InitialSync.go:267`), so the snapshot over the copy fills the key. A record the snapshot did not
rewrite still lacks the key after it: the person can no longer read it (an older revocation applied
by the old rule) - the engine deletes every non-own record without the key when a `filing`
snapshot completes. Cost: one walk, 6-11 s for 60 MB (`offline-sync.md` §12 SY-B); the copy stays
usable meanwhile. Alternative (orchestrator's, OP-8): `empty()` and walk, simpler, copy empty for
the walk.

**Older and newer.** An older app opening a store with the new field keeps it (§9 rule 7). An older
server sends the same envelope; nothing changes on the server.

**Contract, ports, application, authorisation.** None. The server already decides and files.

**Audit, privacy, retention.** Nothing new is stored; less stays. `docs/privacy/data-catalog.md`
has no row for the device's copy, `live_unsent` or the queue (searched: `:77`, `:82` cover the
device row and the browser's workspace list only); a row for "the device's copy and what a device
keeps unsent" is added (documentation, the same pull request). `offline-sync.md` §6 gains "the
records the server filed under the root, wherever their own fields point".

**Budget.** The removal walks every collection once, as today (`replica.ts:323-335`); the key is
read in the same pass. Not measured on a 60 MB copy; measured at the build's checkpoint.

### 2.2 Offline moves (I-2) — structural (sync protocol, contract change to an existing operation)

**Kinds.** `SyncMutation.kind` gains `PAGE_MOVE`, `WHITEBOARD_MOVE`, `CONTAINER_REORDER` (additive
enum values, `api/openapi.yaml:45550-45559`; `core/domain/model/sync/Mutation.go:49-75`).
`entity_id` names the subject; `payload` is the online body: `{parent_id?, after_id?}` for a page
(`Pages.go:844-846`), `{parent_page_id?, after_id?}` for a board (`whiteboard/Boards.go:177`,
`Place.go`), `{before_container_id?}` for `reorder` (as `containers.svelte.ts:401` sends it; field
names verified against `ReorderContainer.go` at the build). An unknown payload field is
`sync.field_unknown`, as `Move.go:44-51`. No `CONTAINER_MOVE`: a collection to another hub stays
online (UC-WRK-39).

**Merge rule: LWW on the placement's clock** (`offline-sync.md` §4.2 hierarchy row, the precedent
`Move.go`). The applier reads the subject's `parent_id` clock (`FieldClocks.Of`,
`core/application/repository/sync/Port.go:407-411`); a server reading later than the device's
answers `MERGED` with the subject as it stands and applies nothing; otherwise it calls `MovePage`,
`MoveWhiteboard` or `ReorderContainer` as the pushing person under the device's reading
(`appshared.ContextWithReadings`, `core/application/shared/ActorContext.go:287-292`). For the clock
to exist, the three online moves record their change with `Field: parent_id` (a reorder:
`order_key`) so `ChangeLog.Record` stamps it (`ChangeLog.go:106-117`) - the wire record stays the
whole-object `UPSERT` an older client applies. Rows are not backfilled (§4.2 "A field with no row
loses to any reading"). A cycle, twelve levels, a page under a board, another hub, a missing
sibling: the online codes (`pages.parent_cycle` etc.), as `REJECTED`. A missing *target* is never
`sync.gone` (that would delete the subject, `queue.ts:311-314`).

**Refusal state.** On `REJECTED` of a move kind the applier asks `GetPage` / `GetWhiteboard` /
`GetContainer` through the catalogue as the person; where that answers, its output is
`server_state` (rule 2: the catalogue's handler authorises). The device adopts it
(`queue.ts:316-317`), so the copy's row returns, not only the screen's. Description of
`SyncPushResult.server_state` grows "and on a move's REJECTED where the person still reads it".

**Old and new.** `Capabilities.features` gains the key `offline_moves: true` (keys are open,
`additionalProperties: boolean`, `openapi.yaml:46196-46250`; the precedent `sign_in_rules`,
`search_filter` describe a version "for a client that also talks to an older server"). The web app
queues a move only when it reads `true`; otherwise `mutationFor` answers `undefined` and today's
`app.nav.move_offline` stays. An older app never sends the kinds. Not built: a *held* state for a
server rolled back after a move was queued (the draft's) - nothing shows the case (AGENTS.md
"Style"); it would be listed as refused with `sync.kind_unknown`.

**Client.** `mutationFor` maps the three paths (the `:move` of a container stays `undefined`). The
prediction writes the subject's place (page: `parent_id`, `position` - `Space.go:353-354`; board:
`parent_page_id` and its rank; container: `order_key`) with a key minted between the neighbours
the copy holds (`engine/ordering.ts`), marked `pending` - the row shows *Waiting to be sent*
(`app.nav.waiting`, `locales/en.json:2764`). The engine's `familyOf`/`subjectOf` (`queue.ts:35-49`)
learn the three kinds' entity (`page`, `whiteboard`, `container`). `whatOf` and `whereOf`
(`webapp/data/queue.svelte.ts:17-85`) learn the kinds and read a page's, board's or container's
title (today `titleOf` reads `items` only, `:47-50`). *Undo* after an offline move queues the
opposite move, in order (§3.2 ordering).

**Rule document.** `offline-sync.md` §1 (`:94-100`): the moves join the list; "a container's
… place" narrows to "a collection's move to another hub". §3.2 (`:288-298`): the three kinds.
§4.2 hierarchy row: "an entry's, a page's and a board's parent, a hub's and a collection's order".
§4.2 "Definitions beside the entries" (`:354`): "its policies and place … not in the frame yet"
becomes "its policies and its move to another hub".

**Audit, privacy.** The online use cases write today's audit entries; no log line, no metric label
is added (rule 10); `field_clock` rows for pages/boards/containers fall under the existing catalogue
row (`data-catalog.md:137`, "with the entity"). Whether the purge of a page, board or container
deletes its `field_clock` rows: `TrashRepository.go:434-446` purges clocks for keys it is given;
which entities it passes was not checked (§7).

**Budget.** SLO-3 (P95 writes < 300 ms, `observability-reliability.md:32`): one clock read, one
use-case call, one read for the state per move, as an entry's `MOVE`. Not measured.

### 2.3 Kept live documents (I-3, I-4) — structural (sync, live documents)

D-30's plan (`decisions.md`, "The kept live board") serves pages as well: one `LiveDocument`
(`packages/editor/src/live.ts`) for both.

- **Keeper.** `UpdateKeeper` (`live.ts:95-99`) gains `loadState()`/`saveState(state)`. `#restore`
  (`:144-156`) applies a kept state with the server's origin (not counted unsent), then the unsent
  words as today. The state is saved on `pagehide`, on `destroy` and at most once a minute. A
  document the server hands out empty (`handedEmpty`, `:180-185`) drops the kept state and keeps
  today's seed.
- **Store.** Collection `live_state` beside `live_unsent` (`engine/replica.ts:27`), record
  `{ id: '<kind>:<id>', containerId, state, bytes, openedAt, writable }`. Not an own collection: a
  stale copy's `empty()` drops it (it is server content); a revocation drops it by `containerId`
  (§2.1); a `DELETE` of its page or board drops it (`replica.ts:284-293`). Bounded by OP-1; the app's
  keeper (`webapp/data/unsentdocs.ts`) evicts the least recently opened. Sign-out deletes the store
  (`SyncEngine.ts` `reset`).
- **Writable offline.** `webapp/data/replica.ts:734` and `:986` answer `writable` from the kept
  record's `writable` (as the person last opened it) where a state is kept, `false` otherwise.
  `PageEditor.svelte:690-730` starts the writable editor when a kept state was applied, not only
  `onSynced`; `BoardStore.isConnecting` is false once a kept state is applied. Rights taken
  meanwhile: the reconnect is refused `4403` and the words stay unsent with the status *refused*
  (`PageEditor.svelte:855-861`), as today for an open page.
- **Protocol.** Unchanged on the wire: the writer answers the server's empty vector with the
  difference to the state it holds (SY-F, `offline-sync.md` §13). Older server: same protocol.
- **Rules.** §13 *Read offline* (`offline-sync.md:755-762`) "never writable" and "the page not
  writable" become "writable where this device kept the document's last state; read-only otherwise";
  §13 *Unsent words* gains the kept state. Owner: OP-2.
- **Privacy.** A device holds a document's content, as the copy already holds a page's body and a
  board's scene; in the browser unencrypted by ADR-0033 §4, in the shells encrypted. New
  data-catalogue row (device, `PERSONAL_CONTENT`, until eviction, revocation, deletion or sign-out).
- **Budget.** A 5,000-note board's live document is about 1.28 MiB (D-30); applying it before the
  first draw is not measured against the board's 500 ms opening; measured at the checkpoint.

### 2.4 The stale timer stop (I-5) — structural (a merge rule)

`StopTimer.ExecuteAt` with a device moment (`at` non-zero): no running timer, or one whose
`StartedAt` is after `at`, returns a typed "settled" outcome; the push maps it to `MERGED`, records
the `op_id`, changes nothing and never ends the other timer. Online stops (`at` zero) unchanged.
The client's `MERGED` unmarks the prediction (`queue.ts:274-276`, `:322-334`); the stream brings the
other device's record and timer. No new code, no notice (an entry's stale move is merged silently
too, `Move.go:60-65`). `offline-sync.md` §4.4 (`:461-468`) gains the sentence. Authorisation
unchanged (the person's own timer).

### 2.5 A change to an entry the copy does not hold (I-6) — not structural

`mutationFor` answers `undefined` for `ITEM_PATCH`, `MOVE`, `SET_ADD`, `SET_REMOVE` (and the
reminder's, container's, label's and bucket's `*_PATCH`, which take the same `?? { id }` path,
`replica.ts:272`) when the copy holds no record of the subject - as `timerOf` does
(`replica.ts:1403-1430`). Online it goes direct (`SyncEngine.ts:744-752`, the write path when
`#enqueue` declines); offline it is refused where it is made with `sync.needs_connection`. An entry
the copy does not hold sits in a hub the copy leaves to the server, already *Online only*
(`offline-sync.md:28-38`). `offline-sync.md` §1 gains "A change to something the copy does not
hold goes online". The engine is not changed.

---

## 3. Use cases

| Item | Check | Effect |
|---|---|---|
| I-1 | UC-SYN-04 checks 1, 3, 4 | check 1 made true for pages, boards, comments and hub-filed records; 4 kept as today; *Today* gains a line on the filing; `checked_by` keeps `replica.test.ts` with the new test |
| I-2 | UC-WRK-38 check 8 | made true without a change of words; *Today* (`:64`) rewritten; `state` judged at the end (other checks not in this stage) |
| I-2 | UC-WRK-38 check 7 | touched: hubs' order is in scope (check 8 says "a move") |
| I-3 | UC-DOC-02 check 3 | **owner (concept release):** "3. Words typed offline join the page when the device is back - in a page open when the connection went, and in one opened offline that this device kept from an earlier opening." |
| I-3 | UC-DOC-19 check 7 | **owner:** "… a portal requester reads only help articles; offline a note this device opened before is written and joins when the device is back, and one it never opened is read, not written, and says so." |
| I-3 | UC-DOC-19 *Where it ends* | **owner:** "* A note this device never opened is written online; offline it says that it waits for a connection." (replaces `:53-54`) |
| I-4 | UC-CNV-01 check 9 | **owner:** "… a board they never opened included, draws on one this device opened and kept, and draws nothing on one read from the copy only; a board in a hub they may not read never reaches their device." |
| I-4 | UC-CNV-01 *Where it ends* | **owner:** "* Offline, an open board, and one this device opened and kept, keeps being drawn on and merges when the connection is back; a board read from the copy only is read only, and the trash is read online." (replaces `:120`) |
| I-5 | UC-TIM-01 check 9 | touched, no change of words (`UC-TIM-01-…md:45-48`) |
| I-6 | UC-SYN-01 check 3 | touched, no change of words; the rule sentence goes to `offline-sync.md` §1 |
| I-7 | UC-SYN-01 check 6 | made true across a resync, a session end and a re-narrowing |

The draft's rewrites of UC-WRK-38 check 8, its new check 10, UC-SYN-04 story/check 4/new check 7
and the eleventh check of UC-SYN-01 are not needed by this design and are dropped.

---

## 4. Open points

Searched first: closed `decision` issues (#1765 capture offline - answered; nothing on revocation,
moves or storage), `docs/backlog/whiteboard/decisions.md` D-30, `docs/backlog/levels/README.md`
O-10, the use cases above, `docs/vision/` (no hit for device storage).

| # | Point | Whose | Options | Recommendation and reason | Urgency |
|---|---|---|---|---|---|
| OP-1 | Device storage for kept live documents | **owner** (D-30 names it the owner's first; #1973) | (a) count only; (b) bytes only; (c) both | (c): the 20 most recently opened pages and boards per account and at most 32 MiB together; a document over 8 MiB is not kept; least recently opened leaves first. 32 MiB is about half the 60 MB a 66,867-entry copy takes (§12 SY-B); a 5,000-note board's state is ~1.3 MiB, a page ~0.1 MiB | blocks build step 8 |
| OP-2 | A page or board opened offline from a kept state is writable | **owner** - *How to check* / *Where it ends* (UC-DOC-02, UC-DOC-19, UC-CNV-01) and §13; in concept mode decided by releasing the concept that names §3's words | (a) writable where kept; (b) kept for reading speed only | (a): it is what O-10 left for "a following concept"; D-30's probe shows the merge holds with a kept copy; never-opened documents stay read-only, where the probe shows a loss | blocks step 9 |
| OP-3 | Unsent changes of a revoked hub | **owner only if (b)** - a deviation from §9 rule 6 and UC-SYN-04 check 4 | (a) as today: pushed, refused, listed with the person's own words; unsent page words until sign-out; (b) discarded with a count (the draft) | (a): changes no rule, meets UC-SYN-04/4, leaks nothing of others (§2.1); nobody asked for (b) | none; no question needed unless the owner wants (b) |
| OP-4 | Merge rule for offline moves | orchestrator (owner if (b)) | (a) LWW on the placement's clock; (b) first arrival via base placement (draft) | (a): §4.2's hierarchy row and `Move.go` already say it; (b) deviates from the rule | before step 3 |
| OP-5 | How a new app knows the server takes moves | orchestrator | (a) `features.offline_moves`; (b) new `Capabilities.sync_kinds` field | (a): the open features map exists for exactly this | step 1 |
| OP-6 | `server_state` on a move's refusal | orchestrator | (a) yes, after the catalogue's read; (b) no, the screen reads the server | (a): the copy is otherwise left wrong until a delta | step 3 |
| OP-7 | #1894 | orchestrator | (a) refuse offline what the copy does not hold; (b) mark the prediction partial and give every screen a skeleton | (a): the §4.4 precedent, one function, no screen audit | step 6 |
| OP-8 | Bringing existing copies to the filing | orchestrator | (a) one `filing` snapshot over the copy and a sweep of what it did not rewrite; (b) `empty()` and walk | (a): the copy stays usable during the walk | step 5 |
| OP-9 | Stale stop notice | orchestrator | (a) `MERGED`, no notice; (b) a notice | (a): the merge precedent; the stream shows what stands | step 4 |

---

## 5. The build

Inside out; each step's proof can be seen red first. Commits by concern; `make check` per step.

1. **Fix where found, I-7** (own commit, test first): `beyond.test.ts` - a captured file's bytes
   survive `empty()` after `release()`, `cursor_too_old` and `renarrow` (red today); `files` in
   `OWN_COLLECTIONS`; `sync.capture_lost` text in en/de; `make locales`.
2. **Contract**: three kinds, `server_state` description, `features.offline_moves` in the
   description; `make generate`, `make api-client`; `Mutation.go` table test of `Valid()` and
   `MutationKinds()`. `api-compat` additive.
3. **Server moves**: appliers in `core/application/service/sync/` beside `Move.go`; the online
   moves record with `Field` so the clock is stamped. `test/sync`: applied; stale clock → `MERGED`
   (red until clocks stamped); each refusal code with and without `server_state` (none after the
   read is gone); cross-tenant negative per kind; a log-content test (rule 10); an online move still
   writes a whole `UPSERT` an older client applies.
4. **Timer** (I-5): `Timers_test.go` - stale stop with a later timer and with none → settled,
   other timer untouched; `Entity_test.go` → `MERGED`, op recorded; `offline-sync.md` §4.4.
5. **Filing** (I-1): `replica.test.ts` - a revocation removes a page, a board, a board comment, a
   hub's entry type and a notes conflict, keeps the queue and `rejected` (red today); `containerId`
   kept over a prediction; the `filing` snapshot fills it and sweeps a leftover page; both stores
   (`STORES`); `conformance.test.ts` with `fakeServer.ts` holding a page; measured on a 60 MB copy.
6. **Client queue** (I-6): `webapp/data/replica.test.ts` - a patch, move or set change to an entry
   the copy lacks answers `undefined`; the walk in `meanwhile.test.mjs` no longer gets a partial
   entry.
7. **Client moves** (I-2): `mutationFor` with the flag; prediction; `whatOf`/`whereOf`; locale keys
   `app.sync.what.page_move`, `…whiteboard_move`, `…container_reorder`,
   `app.sync.where.unavailable`. `kompassmove.test.mjs:354` rewritten: offline `Alt+→` stands with
   *waiting*, nothing sent, reload keeps it, online sends once, mark goes; a refused move returns
   and says why; without the flag today's sentence.
8. **Kept state** (I-3/I-4, after OP-1): `packages/editor/test/live.test.ts` - D-30's merge cases
   for a page and a board, empty server drops the state; keeper eviction by count and bytes;
   revocation and `DELETE` drop it.
9. **Writable offline** (after OP-2): `PageEditor`/`BoardStore` start from a kept state; walks: a
   page opened, closed, reopened offline takes words and they arrive once; a never-opened page says
   it waits; a board likewise (`whiteboardsession`).
10. **Documents**: `offline-sync.md` §1, §3.2, §4.2, §4.4, §6, §13; `data-catalog.md` rows; use
    cases' `checked_by`, *Today*, `state`; `known-traps.md` if a trap passed the gates.

**Not built** (nothing shows the case): the *held* state for a rolled-back server; a protocol
version; `containerIds` on queued changes and a store format number; reading before pushing on
reconnect; a notice for a stale timer stop; a skeleton for partial entries; keeping live documents
of pages never opened on the device.

---

## 6. Screens

| Screen | Component today | Change | States to draw |
|---|---|---|---|
| Sidebar move offline | `webapp/frame/WorkspaceNav.svelte:659-663`, navtree in design system | move stands with *Waiting to be sent*; refusal line returns the row | waiting, sent, refused, older server (today's sentence); desktop and 390x844 drawer |
| Sync line panel | `webapp/frame/SyncLine.svelte`, `webapp/data/queue.svelte.ts` | new *what* words; *where* "no longer available to you" for a lost subject; capture lost text | waiting move, refused move, refused change after revocation, capture lost; offline; empty |
| Page editor | `webapp/pages/PageEditor.svelte:690-730`, status `:855-861` | offline from a kept state: writable, status "unsent"; never kept: read-only, waits | kept offline, kept then refused (4403), never kept offline; 390x844 compact |
| Note (UC-DOC-19) | same editor | as the page | same |
| Board | `webapp/whiteboards/store/BoardStore.svelte.ts`, `chrome/BoardNotes.svelte:33` | kept board offline drawable, no wait note; never kept keeps `wait_offline` | kept offline, never kept offline, connecting; phone |
| Entry write offline, entry not held | `apps/webapp/src/views/ItemView.svelte` (fields' failure place) | the generic `sync.needs_connection` at the field instead of a partial entry | offline refused |
| Revoked hub | sidebar empty state, page/board views | pages and boards leave with the hub | only hub revoked (empty sidebar), open page of a revoked hub |

No new screen or dialog.

---

## 7. Not checked

- Nothing was run: no test, gate, walk or measurement. The removal's time on 60 MB, a kept state's
  apply time and the push's latency are unmeasured.
- Which hub-filed documents (entry types, levels, workflows, templates, CIs, settings) carry
  `collection_id`/`container_id` themselves - only their envelope filing was read.
- `ReorderContainer`'s and `MoveWhiteboard`'s exact input names and whether their change records
  can carry `Field` without other effects; whether the purge removes `field_clock` rows of pages,
  boards and containers (`TrashRepository.go:434-446`, keys not traced).
- Whether a confirmed `POST /media` whose `SET_ADD` is then refused (a revoked hub) leaves an
  orphan object, and what sweeps it.
- `packages/sync-engine/AGENTS.md` says a refused prediction's copy "is otherwise read again";
  `queue.ts:316-318` only unmarks - whether something else re-reads was not traced.
- The draft's `mockups.html` was not opened; its screens table was read in its README only.
- Whether the browser's storage quota or eviction (no `navigator.storage` use found in `apps/` or
  `packages/`) interacts with OP-1's cap.
