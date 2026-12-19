# Stage 5 — Live documents, the realtime protocol and the sync engine

Read-only analysis at `05ba18b48` (main's HEAD) in the worktree
`/Users/jeromewinkel/Dev/hubtask-repo/.claude/worktrees/repo-concept-review-scope-f9848d`. Every
statement about today carries `file:line`. Nothing was run: no make, go, pnpm or test. Issue bodies
read whole with `gh issue view` (none has a comment). Paths below are relative to the worktree.

The stage holds 24 issues in four groups that share a cause:

| Group | Issues | The shared place |
|---|---|---|
| A. The live-document protocol | #1819, #1950, #1958, #1972, (#1961, #1953, #1954 as decisions) | `presentation/realtime/Handler.go`, `Protocol.go`, `Relay.go`; `packages/editor/src/live.ts` |
| B. Whiteboard sessions and versions (client and awareness) | #1987, #1991, #2006, #2017, #1965 (D-08), #1964 (D-07) | `apps/webapp/src/lib/whiteboards/store/`, `packages/whiteboard/src/saver.ts`, `core/application/service/whiteboard/History.go`, `core/application/service/work/Links.go` |
| C. The sync engine's reads | #1873, #1980, #2015, #2028, #1974 (D-40), #2021, #1976 | `packages/sync-engine/src/SyncEngine.ts` `#read`/`#publish`, `apps/webapp/src/lib/frame/WorkspaceNav.svelte` |
| D. Push, account change, idempotency | #2009, #2010, #2011, #2016 | `SyncEngine.ts` `#push`/`#upload`, `core/application/service/idempotency/Guard.go`, `presentation/rest/Idempotency.go` |

---

## 1. Items

Verdicts: **valid** (true today as stated), **corrected** (true, but a premise is wrong or narrower),
**decided** (a decision issue: the owner's or the orchestrator's answer, see §4), **not to build**
(nothing shows the case). Size: S one step, M a few steps, L a design of its own.

### Group A — the protocol

**#1819 A restore by another client leaves a page's live document stale — valid, corrected, L.**
- Today: `RestorePageVersion.restore` writes the page's title and body and a version and announces
  the change, and touches no live document (`core/application/service/knowledge/History.go:219-286`;
  the draft path `:248-256`, the published path `:257-285`). The live document (`realtime_document`,
  `db/migrations/0237_realtime_document.sql:20-36`) keeps its log. A writer's editor seeds from the
  body only when the document is empty (`packages/editor/src/editor.ts:612-616`,
  `apps/webapp/src/lib/pages/PageEditor.svelte:725-728`) and saves the body from the live document
  without `If-Match` (`apps/webapp/src/lib/data/pages.svelte.ts:68-74`). The web app's own restore
  writes the version into the live document (`PageEditor.svelte:268-276`, `replaceFromMarkdown`,
  `packages/editor/src/editor.ts:622-626`) and is not affected.
- Premise corrected (wider than stated): the restore is undone not only by a writer who has the page
  open, but by the **next writer who opens it later**: the log is handed out, the document is not
  empty, the restored body is never drawn, and the first keystroke saves the old text over it. The
  same gap holds for a draft-space restore (`History.go:248-256`): the writer edits the draft through
  the same live document. The same gap holds for a script's `PATCH /pages/{id}` of the body; that is
  named here and not built (§2.A.3, why).
- Whiteboard parity (the issue's question): **no gap for a restore.** No server operation brings a
  board version back: `/whiteboards/{id}/versions` has list, read and name only
  (`api/openapi.yaml:27758`, `:27792`, `:27811`; handlers `core/application/service/whiteboard/History.go:62-194`).
  The app's *Bring this back* writes the version's objects into the live document
  (`apps/webapp/src/lib/whiteboards/restore.ts:32-40`, D-28). The board's analogous gap is a script's
  scene or background write, which is #1961.
- Left: a document epoch, the server's own messages that make one writer write the saved body into
  the live document, the restore bumping the epoch (design §2.A.3).

**#1950 A reader is not told by a message when private mode goes on — valid, decided (protocol), S–M.**
- Today: `start` hands out the snapshot and the log and sends the empty state vector (sync step 1) to
  a writer only (`presentation/realtime/Handler.go:355-380`, the reader returns at `:370-372`). The
  client marks the hand-out's end only on that vector (`packages/editor/src/live.ts:194-200`,
  `:359-374`); a reader's `isHandedOut` stays false. The session says a switch made elsewhere only
  after the hand-out (`apps/webapp/src/lib/whiteboards/store/sessionstate.svelte.ts:126-140`, the test
  at `:139`; wired at `apps/webapp/src/lib/whiteboards/BoardCanvas.svelte:271`).
- Left: message `102 HANDED_OUT` to every connection (§2.A.2). The client's session needs no new
  rule: once `isHandedOut` turns true for a reader, `changed` already says `private_started`.

**#1958 Two live-document messages a writer sends whole can pass the 1 MiB update bound — valid, decided, M.**
- Today: the answer to the server's vector is one sync step 2 of everything the server lacks
  (`live.ts:359-378`). The server stores step 2 and update alike (`Handler.go:427-451`); the bound is
  `MaxUpdateBytes = 1 << 20` (`core/domain/model/realtime/Document.go:54-56`, `CheckUpdate` `:83-93`)
  and the column's check (`db/migrations/0237_realtime_document.sql:36`). The refusal is
  `ErrValidation` and closes 1008 with `realtime.update_too_large` (`Handler.go:567-568`); the client
  reconnects on every close but 4403 and 4429 (`live.ts:281-299`) and sends the same answer again: an
  endless loop. Unsent changes are merged into one update (`live.ts:393-396`), so a reconnect mid-seed
  or after much offline work answers with one large update.
- Left: client only — unsent updates kept as parts under the bound and sent as parts; an indivisible
  update past the bound stops the loop and is said (§2.A.4).

**#1972 The live-document relay owns each awareness client id (D-20) — valid, M.**
- Today: awareness is relayed byte for byte after a size check (`Handler.go:452-461`,
  `Documents.Relayable` → `domain.CheckAwareness`, `core/domain/model/realtime/Document.go:155-161`;
  `Relay.Publish`, `presentation/realtime/Relay.go:77-89`). `writes` decides the saver
  (`packages/whiteboard/src/saver.ts:26-52`) and who may summon or reveal
  (`apps/webapp/src/lib/whiteboards/peers.ts:184-214`). Plan and tests in
  `docs/backlog/whiteboard/decisions.md:1421-1548` (D-20 with J3's correction).
- Left: `Awareness.go` (decode, stamp, encode), the relay's owner table, the `Handler` case; the cap
  on `writes` that J3's correction left as a proposal (§4, O-7).

**#1961 A background or colour set through the API holds only where the app never chose one — decided (owner's), nothing to build if kept.**
- Today as the issue says: the board draws the live document's `board` map before the read and the
  saver writes it back (`docs/architecture/offline-sync.md` §13, the whiteboard bullet). The server
  cannot write into a live document (it holds no CRDT, `core/domain/model/realtime/Document.go:8-13`).
- Left: the owner's answer (§4, O-3). If (2) is chosen later, it rides on #1819's epoch (§2.A.3).

**#1953 An undo after *Reveal* covers a note again for everyone — decided (owner's), nothing to build if kept.**
- Today: covers are held on undo (`packages/whiteboard/src/scene.ts:964-972`, `#holdCovers`); a
  restore, undo or redo that leaves a covered object switches private mode on (`scene.ts:914`).

**#1954 A covered note that crosses a *Reveal* is shown to everyone — decided (owner's), nothing to build if kept.**
- Today: `Facilitation.startPrivate` and `reveal` (`packages/whiteboard/src/facilitation.ts:265`,
  `:287`); the cover's merge across a *Reveal* is as the issue says (read, not run).

### Group B — sessions and versions

**#1987 Two versions saved in one minute cannot be told apart — valid, S.**
- Today: the others' restore message reads the version's name by its time
  (`apps/webapp/src/lib/whiteboards/store/presence.svelte.ts:126-139`, `#versionName(at)`), and
  awareness carries `restore: { seq, at }` where `seq` is this device's count of restores, not the
  version (`presence.svelte.ts:179-183`; parsed `peers.ts:47-50`). The history row shows the time to
  the minute (`apps/webapp/src/lib/whiteboards/chrome/panes/HistoryPane.svelte:63`).
- Left: `restore.version` (the brought-back version's `seq`) in awareness; rows of one minute shown
  with seconds (§2.B).

**#1991 Following outlasts the end of presenting — valid, S.**
- Today: following ends silently when the person leaves (`presence.svelte.ts:115`); a presenter's end
  clears only its own state (`apps/webapp/src/lib/whiteboards/store/presenting.svelte.ts:98-115`,
  `presence.present(undefined)` `presence.svelte.ts:195-205`); nothing ends a follow then.
- Left: a follow begun while the followed view presented ends with the presentation, and both ends
  are said (§2.B).

**#2006 A rename is refused as changed meanwhile after another writer saved — valid (read, not reproduced), S.**
- Today: `UpdateWhiteboard` counts `version` up on every save (`db/queries/Whiteboard.sql:33-38`);
  `saveScene` invalidates only the hub's list (`apps/webapp/src/lib/data/whiteboards.svelte.ts:55-65`);
  `rename` sends the newest version this screen saw (`:48-54`, `BoardVersions`
  `apps/webapp/src/lib/data/whiteboards.ts:41-53`), which misses another writer's saves.
- Left: on `version_conflict` read the board again and send once more where the title still is the
  one the screen read (§2.B).

**#2017 Two held writers of one release both keep trying to save — valid (read in code), S.**
- Today: a silenced writer saves "while no other writer takes part"
  (`packages/whiteboard/src/saver.ts:41-44`); two silenced writers each find no other that takes part,
  so both save. A writer held by a newer object is silenced at once (D-29, `heldbynewer.ts:14-25`).
- Left: among silenced writers only the one of the highest version, then the lowest id, saves.

**#1965 The version kept before a restore carries a marker (D-08) — valid, M.**
- Today: the client names the kept version in the restorer's language (`restore.ts:32-36`, the name
  passed by `BoardStore.bringBack`); the fold rule reads the name only
  (`core/domain/model/whiteboard/Version.go:44`); retention thins `d.name = ''`
  (`db/queries/DocumentRetention.sql:163`, `:179`, `:200`, `:216`). Plan in `decisions.md:448-527`.
- Left: as D-08's plan; migration number now **0477** (0475 is the last, `db/migrations/0475_whiteboard_background_color.sql`;
  0476 goes to #1819 here).

**#1964 A card of something in the trash says *In the trash* (D-07) — valid, corrected, M.**
- Today: `ResolveReferences` answers `available: false` alike (`core/application/service/work/Links.go:905`,
  `unavailable` `:188-190`, `:1022`). Plan in `decisions.md:366-447`.
- Premise corrected (D-07's open point, now read): pages and boards of a trashed hub get **no**
  `deleted_at` of their own — only collections and entries are trashed with a hub
  (`db/queries/Trash.sql:101` `TrashCollectionsOfHub`, `:124` `TrashItemsOfCollections`; no page or
  whiteboard query there). The trash lists the hub, not its pages (`Trash.sql:156-` `ListTrash`, page
  rows only where `p.deleted_at IS NOT NULL`). So D-07's query `deleted_at IS NOT NULL` alone misses a
  page or board whose hub is in the trash; the query must also take a target whose hub (or, for an
  entry, collection) is trashed, and the reader's READ is asked on that trashed place as `trashEntryPath`
  does (`core/application/service/work/ReadTrash.go:371`).

### Group C — reads

**#1873 A read begun before a save can be published after it — valid, M.**
- Today: `#load` holds one read and one follow-up (`packages/sync-engine/src/SyncEngine.ts:1823-1838`);
  `#read` publishes every answer `ready` (`:1840-1880`) with no regard to a write that began after
  the read did. A write invalidates after it is answered (`mutate`, `:755-757`), which joins the read
  in flight as its follow-up, so the pre-save answer is published first. The structure panel
  compensates with `answered`/`seen` (`apps/webapp/src/lib/workspace/structureDraft.ts:40-41`, `:66`,
  `:74-99`).
- Left: the engine drops an answer to a read that overlapped a write covering its path (§2.C.1); the
  panel's bookkeeping goes.

**#1980 A listener that throws inside publish is a failed read — valid, S.**
- Today: `#publish` calls each listener without a guard (`SyncEngine.ts:2029-2032`), inside `#read`'s
  `try` (`:1873`), so a throw becomes `failed` for every listener (`:1881-1918`); `subscribe` calls the
  first listener unguarded too (`:667`). `docs/architecture/known-traps.md:74` names the trap.
- Left: each listener isolated and its throw reported; the trap row removed.

**#2015 No pending state while refused reads are asked again — valid, corrected, S after #1974.**
- Today: a refused read is asked again after `Retry-After` × (1 + random), up to six refusals,
  publishing nothing meanwhile (`SyncEngine.ts:1902-1907`, `#asksAgain` `:1931-1945`). With
  `Retry-After: 1` five waits of 1–2 s give the measured 8–10 s. A hub's collections show no skeleton
  while their level loads (the tree's skeleton covers only the hub list, `WorkspaceNav.svelte:1349`,
  `:1384-1385`, `:1619-1620`; `containers.isLevelLoading` exists, `apps/webapp/src/lib/data/containers.svelte.ts:89-92`,
  and the hub level does not use it — not every use read).
- Premise corrected: the cause is the per-hub fan-out (#1974); the pending state is owed only for what
  still waits after #1974. Left: measure after #1974, then a skeleton where a piece is still bare.

**#2028 An embedded board's header stays at "…" after a refused resolve read — valid (cause read, not reproduced), S.**
- Today: `resolveAll` takes an `onFailed` (`apps/webapp/src/lib/data/links.svelte.ts:50-62`); the page
  editor passes none (`PageEditor.svelte:186-199`), nor does `RichText` (`apps/webapp/src/lib/entries/RichText.svelte:75-82`).
  The embed's head reads `drawing.label`, undefined until a target arrives, so the editor's fallback
  `app.pages.reference_loading` "…" stands (`apps/webapp/src/lib/pages/LiveEmbed.svelte:38`,
  `packages/editor/src/editor.ts:69-70`, `locales/en.json:12566`) until the next `resolve` (each save,
  `PageEditor.svelte:254`).
- Left: `onFailed` in both callers marks the chunk failed; the head says it could not be read, with
  *Try again*.

**#1974 Fewer reads for each hub on a page load (D-40) — valid, L.**
- Today, per hub at every load: its collections (`WorkspaceNav.svelte:246-252` → `containers.openLevel`,
  `containers.svelte.ts:145-149`), its memberships (`WorkspaceNav.svelte:254-257`, again
  `apps/webapp/src/lib/frame/AppFrame.svelte:467`), its modules (`apps/webapp/src/lib/data/reviews.svelte.ts:26`,
  `apps/webapp/src/lib/data/optionsanywhere.svelte.ts:29`, `apps/webapp/src/lib/palette/Palette.svelte:174`)
  and, where the Wiki is on, its pages (`reviews.svelte.ts:29`) — the review count of
  `WorkspaceNav.svelte:189-195`. The role is read from memberships (`WorkspaceNav.svelte:600-601`).
  Plan sketched in `decisions.md:3540-3720`, step 8; J1 counted 4 per hub, 94–108 at 14 hubs, 189–224
  at 40.
- Left: a design (§2.C.2) with an additive read of the reader's view of every hub.

**#2021 Comment pins took 7.6–8.9 s on a third reload — not to build until measured.**
- Today: cause not read; the issue suspects refused reads. The comments are read in one list
  (`BoardStore.svelte.ts:1677`). Left: the measurement after #1974 (a board of 113 threads, third
  reload, production limits); build only what it shows.

**#1976 A plate's read can overlap a picture's download after a refusal — not to build.**
- The issue itself says build only once a run shows it (`apps/webapp/src/lib/whiteboards/media/pictures.ts:143`).
  Nothing shows it. Left: nothing; the issue stays open.

### Group D — push, account, idempotency

**#2009 The upload step inside a push has no session check — valid, S.**
- Today: `#push` checks the session before each batch (`SyncEngine.ts:1027-1053`) but calls `#upload`
  without it (`:1032-1038`); `#upload`'s staging, transfer and confirmation run under `#attempt`
  without a signal and ask the token per call (`:970-999`, `#options` `:2034-2048`), so after a
  sign-out and a sign-in they carry the **next account's bearer**: the last account's file is staged
  and confirmed as the next account's object.
- Left: the session into `#upload`, checked before each request, its signal on the transfer.

**#2010 A push the next account starts can join the last account's — valid, S.**
- Today: `push()` joins any push in flight (`SyncEngine.ts:1016-1020`); `#endSession` does not let it
  go (`:1513-1517`). The next account's push returns the last one's promise and pushes nothing until
  the next trigger; the last push's `#pushEnded` publishes `pushing: false` onto the next account's
  queue state (`:1094-1097`, `#publishQueue` reads `this.#queue`).
- Left: the push held per session.

**#2011 The idempotency key is stored by workspace, not by account — valid, M.**
- Today: primary key `(tenant_id, key, endpoint)` (`db/migrations/0001_init.sql:576-585`; queries
  `db/queries/Idempotency.sql`); the hash holds method, route and body only
  (`presentation/rest/Idempotency.go:163-174`). A second account of the workspace that sends the same
  key with the same body is **answered the first account's stored answer** (`Guard.go:64-77`,
  `writeReplay` `Idempotency.go:147-160`); with another body it is refused `idempotency.key_reused`.
- Left: the record names its account; another account's record is never replayed (§2.D).

**#2016 An import whose first request timed out is refused on *Try again* — valid, corrected, S.**
- Today: the first staging under key K gets no answer; nothing is `passed`, so *Try again* keeps K
  (`apps/webapp/src/lib/whiteboards/import/flow.ts:302-307`); the server still runs the first attempt
  and answers `idempotency.in_progress` 409 (`core/application/service/idempotency/Guard.go:67-71`),
  which is not `passes` (`flow.ts:65-76`), so only *Choose another file* is offered.
- Premise corrected: "the server still works on it" is the only case the client can tell; a server
  process that died leaves the reservation for a day (`Guard.go` keeps it, retention 24 h,
  `db/queries/Idempotency.sql` sweep). Left: `idempotency.in_progress` passes, with its own words, the
  key kept (§2.D).

---

## 2. The design

### 2.A One protocol brief: every change to the realtime messages

The connection stays `hubtask.v1` (`Handler.go:26`, `SyncEngine.ts:446`). Both sides ignore a message
type they do not speak: the server (`Protocol.go:62-66`, `Handler.go:484`) and the client
(`live.ts:349-351`); the server's own types start at 100 (`Protocol.go:19-26`). Every change below is
therefore additive inside `hubtask.v1`: **no version bump**, and an older peer behaves as today.

| # | Change | Direction | Older client | Older server | Issue |
|---|---|---|---|---|---|
| P1 | `102 HANDED_OUT` + varuint head (last place handed out) after the snapshot, the log, the catch-up and (writer) sync step 1 | server → every connection | ignores it; reader as today | never sent; new reader's `isHandedOut` stays false, as today | #1950 |
| P2 | `103 APPLY_SAVED` + varuint epoch: "write the saved state into the document" | server → one writer that said P3 | never chosen (it never says P3) | never sent; the restore gap as today | #1819 |
| P3 | `104 EPOCH` + varuint epoch: `0` = "I can apply" at open; `n` = "I applied epoch n" | client → server | never sent | `Decode` returns the type, `receive` ignores it | #1819 |
| P4 | The relay owns a client id per connection, stamps `writes` (kept only for a writable connection, capped at the server's scene version) and `account` | server, awareness relay | unchanged frames; a reader's forged `writes` no longer arrives | no stamping, as today; during a rolling update a bus message from an older process passes unstamped | #1972 |
| P5 | Step 2 answered in parts, each an ordinary update under 1 MiB | client → server | sends one step 2, as today | accepts parts (step 2 and update are stored alike, `Handler.go:427`) | #1958 |
| P6 | Close 1008 `realtime.update_too_large` ends reconnecting | client behaviour | loops, as today | already sends this close (`Handler.go:567`) | #1958 |
| P7 | Awareness JSON gains `restore.version` | client ↔ client | ignores the member; falls back to time | relayed unchanged | #1987 |

The page's and board's awareness fields are the clients' JSON (`offline-sync.md` §13); P7 needs no
server change. The contract's description of `openRealtimeDocument` (`api/openapi.yaml:24822-24871`)
gains one paragraph naming 102, 103 and 104 and the relay's stamp; no parameter changes.

#### 2.A.2 P1 — the end of the hand-out (#1950)
- `Protocol.go`: `messageHandedOut = 102`, `HandedOut(head int64) []byte`.
- `Handler.go` `start` (`:355-380`): after `send` and the catch-up, before the writer's `SyncStep1`,
  write `HandedOut(c.last)` to every connection. For a writer it stays redundant with step 1; one
  rule for both keeps the client simple.
- `live.ts`: `MESSAGE_HANDED_OUT = 102`; on it set `#handedOut = true` and, for a reader, `#synced`
  and `onSynced` (the reader's `onSynced` fires today on its first sync message, `live.ts:323-326`,
  before the log is replayed). `isHandedOut`'s comment (`:194-200`) loses "a reader's stays false".
- `sessionstate.svelte.ts:121-125`: the comment loses "a reader's has no end"; no rule changes.
- Tests: `presentation/realtime/Handler_test.go` (a reader receives snapshot, log, 102 in that order;
  red today: no 102), `packages/editor/test/live.test.ts` (a reader's `isHandedOut` turns true on 102
  and not before), a webapp unit test of `SessionState` with a reader handed out (the toast once).

#### 2.A.3 P2/P3 — the saved state written into the live document (#1819)
Recommended over the issue's "reset and refuse a stale epoch" (§4, O-6): a reset drops a writer's
unsent and offline words, which the restore never asked for; writing the saved body into the
document is what the web app's own restore does (`PageEditor.svelte:268-276`) and merges as any edit.

**Data (migration 0476, `db/migrations/0476_realtime_document_epoch.sql`):**
```sql
ALTER TABLE realtime_document
  ADD COLUMN IF NOT EXISTS epoch               bigint NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS applied_epoch       bigint NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS apply_claimed_until timestamptz;
-- guarded by a DO block on pg_constraint, as earlier migrations do
ALTER TABLE realtime_document ADD CONSTRAINT realtime_document_epoch_check
  CHECK (epoch >= 0 AND applied_epoch >= 0 AND applied_epoch <= epoch);
CREATE TRIGGER realtime_document_notify_epoch
  AFTER UPDATE OF epoch ON realtime_document
  FOR EACH ROW WHEN (NEW.epoch > OLD.epoch) EXECUTE FUNCTION hubtask_notify_document();
```
Rolling update (rule 12): expand only. Constant defaults add no rewrite; the table has one row per
document. An older server never reads or writes the columns, its `OpenRealtimeDocument` insert takes
the defaults (`db/queries/Realtime.sql:4-8`). The trigger reuses `hubtask_notify_document`
(`db/migrations/0303_realtime_document_wake.sql`), which reads `tenant_id`, `kind`, `document_id`,
all columns of `realtime_document`; an older server ignores a ring it does not expect (it catches up
and finds nothing). An older server's restore bumps nothing: the gap stays for the minutes of the
window.

**Queries (`db/queries/Realtime.sql`):** `SupersedeRealtimeDocument :one` (epoch + 1, claim cleared,
RETURNING epoch; no row = no live document, nothing to do); `ClaimRealtimeApply :one`
(`SET apply_claimed_until = @until WHERE applied_epoch < epoch AND (apply_claimed_until IS NULL OR
apply_claimed_until < @at) RETURNING epoch`); `MarkRealtimeApplied :execrows`
(`SET applied_epoch = @epoch, apply_claimed_until = NULL WHERE applied_epoch < @epoch AND epoch >= @epoch`);
`RealtimeHead` answers `epoch, applied_epoch`. All through `current_tenant_id()` (rule 3).

**Port** (`core/application/repository/realtime/Port.go:17-41`, `Documents`): `Supersede(ctx, ref) (epoch int64, found bool, err)`,
`ClaimApply(ctx, ref, at, until time.Time) (int64, bool, error)`, `Applied(ctx, ref, epoch int64) error`;
`realtime.Head` gains `Epoch`, `AppliedEpoch` (`core/domain/model/realtime/Document.go:122-126`).
A changed port: structural.

**Application:**
- `core/application/service/knowledge/History.go` `RestorePageVersion.restore`: in both paths, inside
  the unit of work, `Supersede(page ref)` — precedent of a knowledge-side call on the documents port:
  `core/application/service/privacy/IntakeLines.go:171`. Authorisation is the restore's own
  (`History.go:225-227`, rule 2). The audit entry stays the restore's.
- `core/application/service/realtime/Documents.go`: `Opened` (`:96-103`) answers the head with its
  epochs; `ClaimApply(ctx, actor, ref)` authorises **write** (`authorizeWrite`, `:294`) and claims for
  30 s through the `Clock` port (rule 4); `Applied(ctx, actor, ref, epoch)` authorises write.
- `presentation/realtime/Handler.go`: the connection keeps `applies bool` (set by `104 EPOCH 0`).
  After the hand-out (and on every catch-up, which reads the head again) a writable connection that
  `applies` and sees `applied_epoch < epoch` calls `ClaimApply`; the winner writes
  `ApplySaved(epoch)`. On `104 EPOCH n>0` it calls `Applied`. The adapter decides nothing: the
  service authorises, the store's conditional update picks one connection across processes.

**Client:** `live.ts` gains `onApply?: (epoch: number) => Promise<boolean>` in `LiveDocumentOptions`
(`:71-93`). A writer with `onApply` sends `104 EPOCH 0` after answering the vector; on `103` it calls
`onApply` and sends `104 EPOCH epoch` only when it answered true **on the same open connection**
(an apply made offline and merged later beside another writer's would duplicate the body).
`PageEditor.svelte` passes `onApply`: read the page again (`pages` store), take `writtenBody` as the
editor does at `:684`, `replaceFromMarkdown` (`:268-276`'s path), set `lastSaved`. A board passes no
`onApply`, so a board never says P3 and is never chosen.

**Not built, named:** the same gap for a script's `PATCH /pages/{id}` of the body. Telling a script's
body write from the editor's own (`pages.svelte.ts:68-74`, the same operation) needs a member the
editor sends; while an older release's tabs save without it, every one of their saves would count as
a script's and rewrite the document under the people typing. Left as a `finding` issue with that
reason, or folded in when the owner answers #1961 with (2).

**Privacy, retention, erasure:** no personal data added (two counters and a time); the document goes
with its owner as today (`db/migrations/0267_realtime_document_erased_with_owner.sql`). The data
catalog's `realtime_document` row (`docs/privacy/data-catalog.md`) gains the columns.

**Budgets:** one conditional `UPDATE` per opening of a writer that applies, and one per catch-up while
an apply is owed; the restore adds one `UPDATE` to its transaction (SLO-3, 300 ms P95). SLO-8 (no
confirmed write lost) is the reason for the change.

#### 2.A.4 P5/P6 — step 2 in parts, and a final refusal (#1958)
Client only (`packages/editor/src/live.ts`):
- `#unsent` (`:125`, `:393-396`) becomes a list of parts: an update is merged into the last part while
  the merge stays under `MAX_PART = MaxUpdateBytes − framing` (1 MiB less 16 bytes), else it starts a
  new part. `UpdateKeeper.save` already stores a list (`:96-99`), so the device's `live_unsent` format
  does not change (`apps/webapp/src/lib/data/unsentdocs.ts`).
- `#answerStep1` (`:359-389`): the difference as today where it fits; else the kept parts in order as
  sync updates, then what the difference holds beyond them (`Y.diffUpdate` against the vector of the
  held log and the parts), if it fits; else P6.
- P6: on close 1008 with reason `realtime.update_too_large`, no reconnect; status `refused` with
  `refusedFor: 'too_large'` (a getter beside `status`, `:168-170`) and a public `retry()` that
  reconnects. A single change past 1 MiB that cannot be cut (one pasted text, one object) ends here.
- Hosts say it: the page's status line (`PageEditor.svelte`, `status`/`failedAttempts` `:701-704`) and
  the board's (`BoardStore.svelte.ts:739` wiring) with `app.live.too_large` and *Try again*.
- Older server: parts are ordinary updates; the close it sends is the same. Older client: as today.
- Tests: `packages/editor/test/live.test.ts` — a writer that kept 3 MiB offline in 300 KiB updates
  answers with parts each ≤ 1 MiB and the fake server holds the whole document (red today: one
  message of 3 MiB); a close 1008 `realtime.update_too_large` schedules no reconnect (red today:
  `#retry`). A whiteboard seed interrupted mid-way reconnects under the bound
  (`packages/whiteboard` seeding test, where the seeding test lives).

#### 2.A.5 P4 — the relay owns client ids (#1972, D-20)
As `decisions.md:1452-1488` plans it, with these settled:
- `presentation/realtime/Awareness.go` (new): decode/encode the awareness update (varuint count;
  per entry varuint client, varuint clock, varstring JSON); malformed → `realtime.awareness_invalid`
  (the existing code, `Document.go:157-160`). `stamp(state, writable, account, maxWrites)`.
- `Relay.go`: per `relayKey` an owner table `map[clientID]{conn int64, clock uint64}`; `Admit(...)`;
  at most 32 ids per connection; leaving releases them; a bus message (`Relay.Deliver`, `Relay.go:35-38`)
  notes remote owners and stamps nothing.
- `Handler.go:452-461`: publish `Relay.Admit(...)`'s result when non-empty; `c.writable` is the
  service's answer (`Documents.Open`, rule 2).
- The cap (§4, O-7): `writes` kept only up to the scene version the server saves
  (`whiteboards.scene_version_old`'s version, 2 today), from a constant the domain already names.
- Every kind: `account` stamped on page, board and entry-presence states alike; `writes` deleted for
  a reader of every kind (a page has no reader connected; entry presence does not read `writes`).
- Budgets: one decode/encode per awareness message (≤ 16 KiB, about 20 a second per moving pointer);
  measured by a benchmark in `Awareness_test.go`, not guessed.
- Tests: as D-20 lists (`Awareness_test.go`, `Handler_test.go` reader/writer, cross-tenant owners).

### 2.B Sessions and versions (client and awareness; no server change except D-07/D-08)
- **#1987:** `Presence.restored(at, version)` sets `restore: { seq, at, version }`; `peersOf` parses
  `version` when a whole number (`peers.ts:47-50`); the message reads that version by `seq`
  (`whiteboards.version(boardId, seq)`, `whiteboards.svelte.ts:126-129`) and falls back to the time
  for a peer that sends none. `HistoryPane.svelte:63` and the message's `{when}` show seconds where two
  listed versions share a minute (one helper beside `formatDateTime`, also used by D-08's
  `before_restore` words).
- **#1991:** `Presence` remembers whether the follow began while the followed view presented; when
  that view's `presenting` ends, following ends and `app.whiteboards.follow_presenting_ended` is said;
  when the followed person leaves (`presence.svelte.ts:115`), `app.whiteboards.follow_left` is said.
  A follow begun before presenting stays (UC-CNV-05 check 3: "until they move the board themselves").
- **#2006:** `whiteboards.rename` (and any other `ifMatch` write of the board) on `version_conflict`
  reads the board again; where the server's title is still the one the screen read, it sends once
  more with the fresh version; else today's "changed meanwhile". Client only.
- **#2017:** `isSaver` (`saver.ts:41-44`): a silenced writer saves only where no writer takes part
  **and** it is, among the silenced writers, of the highest version and then the lowest id.
- **#1965 (D-08):** as planned (`decisions.md:477-503`), migration 0477:
  `ALTER TABLE whiteboard_version ADD COLUMN IF NOT EXISTS before_restore_of integer NOT NULL DEFAULT 0 CHECK (before_restore_of >= 0);`
  — expand only; an older server ignores the column, and an older client names the version as today
  (the name still blocks folding). Contract: `WhiteboardVersion.before_restore_of` and the new
  `WhiteboardVersionName` body (additive; `PageVersionName` unchanged). Backup export/import carry the
  column. Authorisation unchanged (WRITE_ITEMS in `NameWhiteboardVersion`, `History.go:163-194`).
- **#1964 (D-07):** as planned (`decisions.md:395-428`) with the corrected query: a target is
  `TRASHED` where its own `deleted_at` is set **or** its hub's (for an entry also its collection's),
  and the reader holds READ on the trashed place by `trashEntryPath`'s rules; a restricted page asks
  admission. Authorisation in `ResolveReferences` only (rule 2). Contract: `ReferenceTarget.unavailable_reason`
  (`api/openapi.yaml:35665`), additive.

### 2.C The engine's reads
#### 2.C.1 Order against writes (#1873) and isolated listeners (#1980)
- The engine keeps the writes in flight with the prefixes they will invalidate (`options.invalidates`;
  undefined means every entry, as `#invalidate(undefined)` does, `SyncEngine.ts:2092-2097`) and a
  count of write starts. `#read` notes, at its start, the count and whether a write in flight covers
  its path. Its answer is **not published** where a write covering the path was in flight at its
  start or began before it was answered; the entry keeps its state (data or `loading`) and the write's
  own invalidation — on success (`:757`) and, new, on failure — reads it again. This adds no request:
  the invalidation already follows every write. It applies to direct writes and to push batches
  (`:1069-1087`); a `read: true` call changes nothing and is not a write.
- `#publish` (`:2029-2032`) and `subscribe`'s first call (`:667`) call each listener inside its own
  `try`; a throw is handed to `SyncEngineOptions.onListenerError`, by default thrown again in a
  microtask so the app's crash logging sees it (`apps/webapp/src/lib/frame/crash.ts`). The read stays
  `ready` for the other listeners.
- `structureDraft.ts` drops `answered` and `seen` (`:40-41`, `:66`, `:74-99`): after a save it starts
  from the structure in force.
- Tests (`packages/sync-engine/test/engine.test.ts`, fake transport): a read answered while a covering
  write is pending is not published, the read after the write is (red today); a write that fails
  still reads again; a read of another path is published at once; a listener that throws leaves the
  other listener `ready` (red today). `structureDraft.test.ts` loses the cases of the removed
  bookkeeping (named in the description as changed on purpose).

#### 2.C.2 Reads that do not grow with the workspace (#1974, D-40 step 8)
- **Contract (additive, an existing operation):** `GET /containers` takes `expand=viewer`; each hub
  row answers `viewer: { role, modules_on, pages_to_review }` — the reader's role there as the access
  service decides it, the hub's modules as the reader sees them (`ModulesOn`, `api/openapi.yaml:37256`),
  and how many pages there the reader owns that are due for review (`pagesToReview`'s rule,
  `apps/webapp/src/lib/product/home.ts:344-350`, where the Wiki is on). Nothing renamed or removed.
- **Application:** the hub list's use case fills `viewer` only when asked; role and modules through
  the existing authoriser and module service (rule 2), the count by one grouped query over `page`
  (an index on `(tenant_id, owner_id)` where `due_for_review`, if the plan shows a scan — the builder
  measures before adding one).
- **Client:** `containers` reads hubs with `expand=viewer`; `WorkspaceNav` reads its role
  (`:600-601`), its review count (`:189-195`) and the modules of `optionsanywhere`, `Palette` and
  `reviews.svelte.ts` from it; `people.open({hubId})` per hub (`WorkspaceNav.svelte:254-257`,
  `AppFrame.svelte:467`) goes; a hub's collections are read for the hub shown, an expanded one, a
  starred collection (by `/collections/{id}`, bounded by the stars) and a deep link (`containers.find`
  already reads by id, `containers.svelte.ts:94-`).
- **Proof:** the walk `apps/webapp/e2e/pageload.test.mjs` asserts that the signed-in request count of
  each screen's first load is the same at 10 and at 60 hubs (red today: four more per hub), and keeps
  its bound of 200.
- **Budget:** the fixed frame reads (18 today, J1's count) stay; the per-hub growth (4–5 a hub) goes.

### 2.D Push, account, idempotency
- **#2009:** `#upload(queue, pending, session)`: `if (session.aborted) throw sessionEnded(session)`
  before each of the three requests, `#attempt(fn, session)`, `signal: session` on the transfer; an
  ended session leaves the queue as it was (neither `failed` nor `refusedUpload`).
- **#2010:** `#pushing` holds `{ session, promise }`; `push()` joins only a push of the current
  session; `#pushEnded` publishes only for the current session.
- **#2011 (migration 0478):** `ALTER TABLE idempotency_key ADD COLUMN IF NOT EXISTS account_id uuid;`
  — nullable, no default: an older server inserts NULL and never reads it. `ReserveIdempotencyKey`
  writes it; `FindIdempotencyRecord` answers it; `Guard.Begin` refuses a record whose `account_id` is
  set and is not the actor's with `idempotency.key_reused` (409), never a replay. The primary key
  stays (no rewrite, nothing to contract). A record written by an older server (NULL) is served as
  today for at most its day (the sweep, `db/queries/Idempotency.sql`). Port: `Key` gains `Account`
  (`core/application/repository/idempotency/Port.go:14-17`). Actor kinds without an account (an
  automation's own run, `core/application/archive/Writer.go:145`) keep NULL — the builder checks
  which actors reach `Idempotent` (`presentation/rest/Idempotency.go:85-100` admits authenticated
  actors only). Data catalog: the `idempotency_key` row (`docs/privacy/data-catalog.md:233`) names the
  account id; retention unchanged (24 h).
- **#2016:** `flow.ts` `passes` counts `idempotency.in_progress` as passing with its own words
  (`app.whiteboards.import_still_working`); *Try again* keeps the key, so a finished first attempt is
  replayed. A dead process's reservation is not taken over (nobody showed one; §5).

---

## 3. Use cases

No *Goal*, *How to check* or *Where it ends* changes. Nothing below needs the owner's decision.

| Item | Use case check | Effect |
|---|---|---|
| #1819 | UC-DOC-06 check 4 (`docs/usecases/knowledge/UC-DOC-06-…md`); UC-DOC-02 | Made true for a restore through REST, MCP and `hubctl` while or after a writer edits; a new integration test joins `checked_by` |
| #1950 | UC-CNV-05 check 7 | Touched (a reader told); the check does not ask for it |
| #1953, #1954 | UC-CNV-05 check 7, UC-CNV-06 check 3 | Untouched if kept |
| #1958 | UC-CNV-01 check 4; UC-DOC-02 | Kept true for a large board or page after a reconnect |
| #1961 | UC-CNV-01 checks 32 and 36 ("reading the board back answers `background`") | Untouched if kept; the contract's field text stays |
| #1972 | UC-CNV-05 checks 3, 7, 9 | Touched: a reader can no longer summon, reveal or stop saving |
| #1987, #1965 | UC-CNV-06 checks 2, 3 | Touched (the kept version's words, the moment) |
| #1991 | UC-CNV-05 checks 3, 8, 9 | Touched |
| #2006 | UC-CNV-01 (rename) | Touched |
| #2017 | UC-CNV-01 check 4 | Touched |
| #1964 | UC-PLN-01 check 4 | Unchanged for readers who may not see; its *Today* if it names the sentence |
| #1873, #1980, #2015, #2028, #1974 | none by number; `pageload` walk says `// No use case check:` | — |
| #2009–#2011 | UC-SYN checks of the offline queue (`docs/usecases/sync/`) | Touched; not read check by check |
| #2016 | UC-CNV-08 (pictures and files) import | Touched |

---

## 4. Open points

| # | Question | Whose | Options | Recommendation and why | Urgency |
|---|---|---|---|---|---|
| O-1 | #1953: does (a) stand — an undo after *Reveal* brings the note back covered? | Owner's (labelled `decision`; a person's words; UC-CNV-05/06 silent). Not an item of the list strictly, since keeping changes no check | (a) keep; (b) a cover counts only while private mode is on | (a): a person's words are not shown by an undo they did not make; nothing to build | Low; nothing waits |
| O-2 | #1954: keep, or *Reveal* records the state it acted on? | Owner's (labelled `decision`) | keep; the alternative | Keep: nobody showed an act crossing a *Reveal*; the alternative changes how covers merge | Low |
| O-3 | #1961: an API background stays overwritten by the live document? | Owner's (labelled `decision`; a script's observable result) | (1) keep; (2) the server writes it into the document | (1) now. If (2) is wanted later it rides on #1819's epoch (one more trigger of `Supersede` in the board's update, and a board `onApply` for the two keys) | Low |
| O-4 | #1950: is the protocol given an end-of-hand-out message? | Orchestrator's (protocol, not on the list); the issue asks the owner, who may overrule | yes (P1); keep the bar as the reader's only sign | Yes: additive, both sides ignore it when old, two small changes | Medium (one brief with the rest) |
| O-5 | #1958: split step 2, or make the refusal final? | Orchestrator's; the owner may overrule | split; final refusal; both | Both: split for the shown cases (reconnect mid-seed, offline work), final refusal for one indivisible change, so no endless loop either way | Medium |
| O-6 | #1819: write the saved body into the document (P2/P3), or the issue's reset with a stale-epoch refusal? | Orchestrator's **if** P2/P3; the reset would be the **owner's** ("anything that could irrecoverably delete user data": it drops unsent and offline words) | apply; reset | Apply: no data lost, the same merge as the web app's own restore, older clients unaffected | High: it decides the migration |
| O-7 | D-20's cap on `writes` (left as "a proposal, not built", `decisions.md:1538-1548`) | Orchestrator's (narrows a decided risk) | cap at the server's scene version; no cap | Cap: during a rolling update an older process caps a newer writer to 2, and D-29's step-aside (`heldbynewer.ts`) hands the save on, so nothing is lost | Medium |
| O-8 | #1974's contract shape | Orchestrator's (additive) | `expand=viewer` on `GET /containers`; a new operation | `expand=viewer`: one read the hub list already makes, invalidated with it | Medium |
| O-9 | #2011: per-account primary key, or refuse another account's record? | Orchestrator's | change the key (expand/contract over two releases); refuse | Refuse with `idempotency.key_reused`: no key rewrite, closes the leak at once | Medium (a leak inside a workspace) |
| O-10 | #1991: does every follow end with the presentation, or only one begun while presenting? | Orchestrator's | every; only begun while presenting | Only begun while presenting: UC-CNV-05 check 3 ends a follow by the follower's own move | Low |

Searched first: closed `decision` issues (none on realtime, awareness, epoch or idempotency),
`docs/backlog/whiteboard/decisions.md` (D-07, D-08, D-20, D-29, D-40), the use cases above,
`docs/vision/` (not opened for this stage; not checked).

---

## 5. The build

Inside out, contract first. Each step names the test that is red before it.

1. **The brief** in the draft pull request: §2.A as the one protocol brief (P1–P7, older peers),
   with the engine's ordering (§2.C.1) and the migrations 0476–0478.
2. **Contract** (`api/openapi.yaml`, one commit): `openRealtimeDocument`'s description (P1–P4);
   `ReferenceTarget.unavailable_reason`; `WhiteboardVersion.before_restore_of` and `WhiteboardVersionName`;
   `GET /containers` `expand=viewer` and the `viewer` member; `make generate`, `make api-client`.
   Proof: `make generate` leaves no diff; the contract test.
3. **Migrations and queries:** 0476 (epoch), 0477 (`before_restore_of`, retention and backup queries),
   0478 (`idempotency_key.account_id`); sqlc. Proof: Testcontainers tests with a cross-tenant negative
   each: `Supersede`/`ClaimApply` (one claim of two), `Applied`; a marked version survives thinning;
   another account's key is not replayed (red: today it is).
4. **Domain:** `realtime.Head` epochs; `whiteboard.Version.BeforeRestoreOf` and the fold rule
   (`Version_test.go`, red: a marked unnamed version is folded today).
5. **Application:** `RestorePageVersion` supersedes (table test, red: no call); `Documents.ClaimApply`/`Applied`
   authorise write (a reader refused); `NameWhiteboardVersion` marker; `ResolveReferences` `TRASHED`
   incl. a trashed hub's page (`Links_test.go`, red); `Guard` refuses another account's record
   (`Guard_test.go`, red); the hub list's `viewer` (role, modules, count; a hub the reader may not read
   is not listed).
6. **Realtime adapter:** P1 (`Handler_test.go`, red: no 102); P2/P3 (a writer that said 104 0 gets
   103 after a restore and the store marks it applied; a second connection does not get it; red);
   P4 (`Awareness_test.go`, `Handler_test.go` per D-20; red: a reader's `writes` arrives).
7. **Sync engine:** #1980, #1873, #2009, #2010 (engine tests in §2.C.1 and: an upload after the
   session ended sends nothing under the next bearer, red; a push after a new session does not join
   the old one, red).
8. **Editor `live.ts`:** P1, P3 hello and `onApply`, P5 parts, P6 stop (`live.test.ts`, each red).
9. **Web app:** `PageEditor` `onApply`, `onFailed` (#2028) in `PageEditor` and `RichText` (unit test
   on the drawing's label after a failed chunk, red); presence #1987/#1991; `saver.ts` #2017
   (`saver.test.ts`, red: two silenced writers both true); rename retry #2006; import #2016
   (`flow.test.ts`, red: `in_progress` not passing); HistoryPane marker and seconds (D-08's
   `restore.test.ts` changed on purpose); the four "Not available" places (D-07); `WorkspaceNav` and
   the readers of `viewer` (#1974); the status lines for P6.
10. **Walks:** `pageload` constant at 10 and 60 hubs (red); a page restored through the API while a
    writer has it open shows the restored body and keeps it after the next keystroke (new walk or
    integration test against the realtime handler; red); a reader of a board told "Private mode is on"
    (`whiteboardsession`); following ends with presenting (`whiteboardpeers`).
11. **Measure, then decide:** #2015 and #2021 on `make dev` with production limits after step 9
    (a burst of full reloads; a board of 113 threads reloaded three times). Build a skeleton only for
    a piece still drawn bare; build nothing for #2021 unless a cause beyond #1974 shows.
12. **Documents:** `offline-sync.md` §13 (hand-out end, apply, relay stamp, parts); `specification-client.md`
    §3.7 (`writes`, `account` set by the server), §10.2–10.4; `packages/sync-engine/README.md`
    ("Reading": order against writes, listeners isolated); `known-traps.md:74` removed; data catalog
    rows (`realtime_document`, `idempotency_key`); `decisions.md` D-07, D-08, D-20, D-40 marked built;
    `build-plan.md` §11 rows; UC *Today* lines.

**Not built (nothing shows the case):** #1976; #2021 beyond the measurement; #1953, #1954 and #1961 if
kept; the takeover of a dead process's idempotency reservation; the apply for a script's page `PATCH`
(§2.A.3, named); a pending state for a piece #1974 already fixed.

---

## 6. Screens

States to draw for each: full, empty, refused, offline; desktop 1280 and 390×844.

| Screen or message | Today's component | What changes |
|---|---|---|
| A page's live status line: a change too large | `apps/webapp/src/lib/pages/PageEditor.svelte` (status `:701-704`) | New refused state `app.live.too_large` with *Try again* (en, de) |
| A board's status / title island: a change too large | `apps/webapp/src/lib/whiteboards/chrome/TitleIsland.svelte`, `BoardStore.svelte.ts:739` | The same words and *Try again* |
| A reader's board: "Private mode is on" toast | `sessionstate.svelte.ts:139` (`app.whiteboards.private_started`) | Shown to a reader too; no new key |
| The follow bar ending | `apps/webapp/src/lib/whiteboards/chrome/FollowNote.svelte` | Two sentences said: `app.whiteboards.follow_presenting_ended`, `app.whiteboards.follow_left` |
| The others' restore message | `presence.svelte.ts:134-138` | Names the exact version; time with seconds where needed |
| History pane rows | `apps/webapp/src/lib/whiteboards/chrome/panes/HistoryPane.svelte:63` | Seconds where two rows share a minute; the D-08 marker's words (`before_restore`, `before_restore_earlier`) |
| A board card, a chip, the links list, a page's embedded card in the trash | `stage/render/Card.svelte`, `entries/ReferenceChip.svelte`, `entries/LinksSection.svelte`, `pages/PageEditor.svelte` | `app.whiteboards.card_trashed`, `app.links.trashed` |
| An embedded board's head after a refused resolve | `apps/webapp/src/lib/pages/LiveEmbed.svelte` | "Could not be read" with *Try again* instead of "…" (`app.pages.reference_failed`, en, de) |
| The import dialog while the server still works | `apps/webapp/src/lib/whiteboards/chrome/dialogs/ImportDialog.svelte` | `app.whiteboards.import_still_working` with *Try again* |
| The sidebar during refused reads | `apps/webapp/src/lib/frame/WorkspaceNav.svelte` | After #1974, a skeleton only where the measurement still shows a bare section |

---

## 7. Not checked

- No command, test, walk or app was run. #2006, #2017 and #2028 are causes read in code, not reproduced.
- Whether Yjs's public API covers §2.A.4's "what the difference holds beyond the parts" exactly
  (`Y.diffUpdate` against a vector keeps the whole delete set): no `node_modules` here to read the
  installed `yjs` 13.6; the builder proves it with the test named.
- Whether the web app's own page restore tells other writers in words (parity for §2.A.3's apply):
  not read; the apply says nothing beyond the change unless it does.
- `docs/vision/` was not opened; the use cases of `docs/usecases/sync/` were not read check by check.
- Whether starred collections carry their names in the stars list (§2.C.2): not read.
- Where the board's background or colour is written with `If-Match` (#2006's "a change of background
  or colour does the same"): not read.
- Which actor kinds reach `Idempotent` without an account id: not read beyond `Idempotency.go:85-100`.
- The cost of decoding every awareness message on the server (D-20's open point): not measured.
- #2021's cause and #2015's remaining bare pieces: not measured; §5 step 11 does it.
