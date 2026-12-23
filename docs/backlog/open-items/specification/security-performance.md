# Open items — security and performance

Every leak or abuse the concept [Open items](../README.md) closes or could open, with its defence
and the test that proves it; what each stage logs; and each budget against the service objectives,
with the measurement that proves it. Names and numbers come from the ledger,
[`README.md`](./README.md); the steps are in [`build.md`](./build.md), the server's rules in
[`application.md`](./application.md).

Read on `main` at `05ba18b48`. Nothing was run for this file: every "measured" below names a
measurement a step makes, not one that was made.

## The yardsticks

The service objectives are `docs/architecture/observability-reliability.md` §2:
- **SLO-1** availability ≥ 99.9 %; **SLO-2** read latency, P95 of `GET` and `:query` < 200 ms;
  **SLO-3** write latency, P95 of a mutating operation < 300 ms; **SLO-4** outbox lag P99 < 30 s;
  **SLO-8** confirmed writes lost: 0.

Other bounds the concept is held to, each from its own place:
- the storm test: the quiet workspace's P95 during the storm at most twice its P95 before, with a
  floor of 50 ms (`fairnessFactor` in `test/load/storm_test.go`); no subject document names the
  factor, and `observability-reliability.md` §6 says what shedding keeps from the neighbour;
- the inventory: health and map at 20,000 configuration items under SLO-2, the server's peak under
  `GOMEMLIMIT` 768 MiB with eight callers (`docs/evidence/cmdb-ceiling-2026-11-05.md`);
- QS-32 (`docs/architecture/arc42.md:612`): a board of 5,000 objects opens in under 3 seconds and
  keeps 50 frames a second;
- QS-17: every repository method has a cross-tenant negative test (gate SG-3);
- the retention sweep's pass budget: the job's deadline `HUBTASK_JOB_TIMEOUT`, 60 seconds, has to
  hold every read's budget of one pass (`docs/architecture/data-retention.md:195`).

## How every stage holds the rules on data

- **Tenant isolation.** Every new repository method gets a Testcontainers test in which a second
  workspace sees and changes nothing. They are listed per stage under "Cross-tenant tests".
- **Rule 10.** No log line, metric label, trace attribute or audit field carries a title, a note, a
  comment's words, a person's name, an address or a credential. Each stage lists what it logs.
- **Input from outside the process** is defended where it enters, whether or not a case has been
  shown (`AGENTS.md`, "Style").

---

## §1 Stage 1 — Supply chain and CI

### Leaks and abuse

**A flood of refused bulk requests slows the workspace next door (#1762).**
- Today: `rest.TenantShedding` stands behind `rest.Authenticated` (`cmd/server/main.go:4930-4946`).
  Every refused deferrable call first runs `AuthenticateToken.Execute`, a read-write transaction
  (`AuthenticateToken.go:118-175`), about 470 a second in the storm test, against the pool the quiet
  workspace uses. Since 2026-11-07 every nightly `deep` run fails the storm's bound.
- Defence: when `TenantShedding` refuses, the bearer's fingerprint is remembered for the refusal's
  `Retry-After`; a request bearing it on a deferrable route is refused in front of authentication by
  the same 503 with the remaining `Retry-After`. The fingerprint is the one the credential bucket
  keys a bearer by (`presentation/rest/RateLimit.go:225-228`).
- What it could open, and why it does not:
  - *Refusing somebody else.* The key is the token's own fingerprint, so only requests bearing
    that token are refused. The cause can be another member's flood: the workspace's share of the
    threshold is shared, so a token refused while a colleague floods waits out its `Retry-After`
    on every deferrable route, also when the share frees sooner (choice C-7 of `stages/s1.md`).
  - *An interactive call refused.* The memory is consulted for deferrable routes only;
    interactive work is never shed (`LoadShed.go:20-25`).
  - *Memory growth.* Entries expire with their refusal, seconds, but are dropped only by a
    sweep, at most once a minute: the map holds at most the distinct bearers refused in the last
    minute and their refusals' seconds. Expired entries are swept lazily under the map's lock,
    at most once per interval, as `RateLimiter.sweep` does (`presentation/rest/RateLimit.go:
    120-131`); no goroutine of its own is started (rule 5).
  - *A revoked token outliving its revocation.* Nothing is cached about a token's validity: the
    memory only refuses earlier, never admits (point 25 keeps a sign-in cache out, §4.1 "Leaves
    out").
- Test: in `presentation/rest`, a refused deferrable call followed by the same bearer: today the
  authenticator (a counting fake) runs twice, after the fix once, and the second answer carries the
  remaining `Retry-After`; an interactive call of the same bearer passes.

**A random string as a bearer gets a bucket of its own (#1957).** Not built in this concept; owner's
point 37 decides.
- Today: `CredentialBucket` keys any bearer by its fingerprint before it is verified
  (`RateLimit.go:225-228`; wired at `cmd/server/main.go:4870-4880`), so every invented token starts
  with a full bucket and reaches `AuthenticateToken.Execute`, a transaction for any well-formed
  token (`AuthenticateToken.go:106-125`).
- Why the planned defence is withdrawn: charging the address's bucket after authentication failed
  refuses nothing. Before authentication the only level that counts a bearer request is the
  credential bucket, keyed by the bearer's own fingerprint, so the next invented bearer gets a fresh
  bucket again and still costs a lookup. Its test ("charged to its address's bucket") would pass
  while the hole stays.
- Option (a): keep today's behaviour and record why in `security.md`: one lookup transaction per
  invented bearer; #1762's memory already makes a refused bearer cheap where the storm measured it.
  What else bounds invented bearers per address was not read.
- Option (b): a bucket of failed bearers per address, under a key of its own, consulted for every
  bearer request from that address before the credential lookup, and charged when authentication
  fails. Red test: the (N+1)th invented bearer from one address is refused with `429` before a
  counting authenticator runs. Its cost: everybody behind one address (an office, a carrier's
  address translation) is refused once N bearers from that address failed, an attacker's included,
  until the bucket refills; a valid person there gets `429` for a request that would have passed.
- Recommendation: (a) until a measurement shows the lookup's cost matters. It has its decision
  issue; urgency: can wait.

**Known vulnerable packages.**
- dompurify 3.4.17 (alerts #28, #29) enters only through the diagram library the editor pins and
  loads lazily with its strict level (`packages/editor/src/code.ts:85,96`); minimatch 11.0.9 (#30)
  is build time only; serde_json 1.0.154 in the desktop shell (Scorecard #81).
- Defence: the overrides of ledger §4.7, the shell's lock raised, a `cargo` entry in
  `.github/dependabot.yml`.
- Proof: `pnpm why dompurify` shows 3.5.0 or later and the editor's diagram walk stays green; the
  shell lane (licence, ban and source checks, Rust tests) green.
- Not built: a Rust advisory check in the security gates (a change to the gates is the owner's).

**A nightly job that did not run is reported as nothing (P-10).** Not a leak, but a blind spot of
the proof chain: the macOS leg of `nightly.yml` is cancelled at its start, and the reporter skips
`cancelled` (`nightly.yml:422,458-460`). The defence and its proof are `build.md` §1 step 3.

### Logged

The refused-bearer memory logs nothing per request; the 503 is counted by the existing shedding
metric. The fingerprint never reaches a log, a metric label or a heap dump in clear (it is already
a hash, `RateLimit.go:223-224`).

### Budgets

- **The storm.** Target: the storm test's own bound. Measured after the fix: the nightly by
  dispatch on the branch. If it stays above the bound, the next measurement is the database pool's
  wait and the database's processor time during the storm (the load evidence holds only latencies
  today), and point 25 goes to the owner with those numbers. The bound is never loosened in this
  concept.
- **`make check` with the race detector (#2029).** The time it adds is measured before and after
  and written into the description. No bound exists; it is reported.

---

## §2 Stage 2 — Files, erasure and privacy

### Leaks and abuse

**A file something shows is deleted (#2030).** A loss of data, against SLO-8 and UC-MED-03's
*Goal*.
- Today: the recount can overwrite a reference written beside it; a hand deletion's check takes no
  lock; boards, templates and pages never count their file; for every place but an attachment and a
  cover the cascade silently takes the reference with the bytes (P-14).
- Today, beside: the erasure removes a file the erased person uploaded that a kept intake entry or a
  colleague's file version still holds (`db/queries/Privacy.sql:470-506`), bytes and row.
- Defence: a placement claims its object in the transaction that writes the reference, and clears
  its stamp; boards, pages and templates count their files, so a person's *Delete* of a file
  something shows is refused with `media.still_referenced`; the clean-up's take and the erasure's
  file removal leave out every referenced row, by one list of thirteen sources, a page's image
  cover among them (`application.md` §2.1, `data.md` §2.1). Built with the file fix (#2035).
- Tests: `test/integration/media_reconcile_race_test.go` (a) to (e) — the stall, the board's lost
  bytes, a board's file deleted by hand, recount against attach, deletion against attach, each
  interleaved by advisory-lock barriers; (f) a claim on a row whose stamp is older than the grace,
  in the pass that marks: the row is not marked; (g) a person's *Delete* of a file only a board
  shows: refused, not marked. `ReconcileMedia_test` — a failing `forget` is counted. An erasure
  test in the anonymising mode: a file the person attached to a kept intake entry, and a version
  the person saved of a colleague's file, both stay with their rows and bytes.
  `test/architecture/media_reference_sources_test.go` (new) holds the four statements to one list.
- Rolling update: an old pod's attach does not claim, and its board placements count nothing; the
  new take covers its writes, and the revival never brings back what it marked, because it takes
  only rows marked after every server counts (`data.md` §2.1). An old clean-up beside a new
  attach can still stall on an old race, and an old pod's erasure still removes a referenced file,
  until the last old pod goes.

**A privacy case says nothing while it cannot go on (#1615).**
- Authorisation: the list and the reason need `MANAGE_MEMBERS`; *Start again* needs
  `DELETE_CONTAINER`; an auditor reads `dsr.blocked` in the trail only. A client cannot set
  `BLOCKED`.
- The reason holds a code and counts, never a name (rules 8 and 10).
- Tests: `Request_test.go` (every state pair); `Perform_test.go`, `PrivacyRequest_test.go`
  (new, `presentation/worker`), `Runner_test.go`; a REST test — `refusal` answered exactly on a
  waiting case, member, guest and auditor refused the list, `status=BLOCKED` from a client refused.

**After an erasure, ways to sign in remain (#1545).** A person's data, and a way back into an
erased account.
- Today: after an anonymisation the second factor, the recovery codes, the password history, the
  provider links, the open sessions and the app grants stay; so do the person's file store
  connections, with their login and the sealed app password or refresh token for the person's own
  file server, and the pending file store authorisations (`db/schema.sql:7976-8008`); and a kept
  account loses its passkeys (P-15).
- Defence: the erasure's sign-in step `EndSignIn` (`application.md` §2.3), point 4 for a kept
  account. The file stores go in every erasure, a kept account's included.
- Tests: `test/integration/privacy_test.go` (it exists; ledger C-12) — the rows gone, the file
  store connection and authorisation and the pending calendar authorisation among them, another
  workspace's untouched; `Erasure_test.go`
  — a kept account signs in as point 4 says and keeps no file store connection, a refused erasure
  leaves every row, seven counts; `PG2_deletion_test.go` sweeps anonymising too and names both
  file store tables.

**A point-in-time recovery silently undoes privacy cases (#1515).** A restriction that stops
holding breaks P-03.
- Defence: `replaceCases`, after point 12. Authorisation `admin:tenants`, in the application
  service.
- Abuse it could open: writing cases into another workspace. The path names the workspace; a case
  whose workspace differs is refused; the reader reads the temporary cluster under the workspace's
  scope.
- Tests: `ReplaceCases_test.go` — each outcome, a restriction re-applied, another workspace's case
  refused; a Testcontainers test reading a second database as the temporary cluster.

**A picture as a weapon (#1903, #1904).** Input from outside.
- Today: no pixel bound, so a small file declaring 100,000 × 100,000 pixels reaches every browser
  that draws it; a person's picture and a desk logo admit video and audio (P-18), which every
  requester's browser then loads as a picture.
- Defence: the size read at the confirmation and only there, by `Guard.Measure` from the stored
  stream, as far as the size marker and never past the usage's 5 MB; refused above 10,000 a side or
  50 million pixels with `media.picture_too_large` (point 44); one rule for the three picture
  usages.
- It fails closed: a size not read is refused with the usage's not-a-picture code, never taken for
  a small one. The sniffing head of 512 bytes is not enough, because a JPEG's size marker follows
  its EXIF segment, up to 64 KiB (`infrastructure/storage/UploadGuard.go:50-58`); and `Inspect`
  serves every download, the document server and the ingest, so it does not measure.
- The WebP header reader is our own code reading outside input: it reads at most the first 30
  bytes, answers "not read" for anything it does not know, and never allocates by a declared size.
- Tests: `UploadGuard_test.go` — a VP8, a VP8L and a VP8X header each; a PNG declaring 100,000 ×
  100,000 refused; a JPEG with a 600-byte EXIF block before a size marker declaring 100,000 ×
  100,000, refused (red first against a reader of the head); a JPEG whose size marker is missing,
  refused as not a picture; `Object_test.go` — `video/mp4` refused for a person's picture and a
  desk logo; a download test that `Inspect` does not measure.
- Not built: a clean-up of pictures already stored as video (nobody has shown one; the count is in
  the concept's §11).

**A reader edits an office file of a hub they may only read (#1963).** Authorisation.
- Today: `WopiHost.mayWrite` answers yes when the person writes any holder's hub
  (`core/application/service/media/Wopi.go:418-450`), so placing the file onto their own board
  makes the original editable. Pages have the same gap: `AttachPageMedia` admits a file a page the
  placer reads holds (`core/application/service/knowledge/Media.go:83-91`), and `mayWrite` answers
  yes for any page the person writes.
- Defence (point 13): the board's or the page's own copy when the placer may write no holder of
  the office file, asked by the same function the editing door asks; and the editing door asks the
  write right at the holder the person opened the file from. Without a named holder it asks only at
  the place the file was first put (`media_object.first_holder`, 0494), and where that place is not
  known the file opens read only; leaving `holder` out never means "any holder". The original
  keeps refusing.
- What stays: `holder` narrows an honest client; it does not stop a writer of a place that holds
  the file. A reader of P who placed P's office file on a board or page of Q before the build edits
  the original through that holder, because they write a place that holds it, the rule point 13
  states. Such placements are not counted, copied or deleted by a migration; an older client opens
  them read only, because the file has more than one holder and no recorded first place.
- Tests: a reader of hub P places P's office file on a board of hub Q, and on a page of hub Q:
  today the original is placed and editable; after, a copy is placed each time and the original
  refuses `media.edit_forbidden`. A person who writes Q and reads P opens a shared file from P's
  page with `holder=page:<id>`: refused; from Q's: allowed; without `holder`: allowed only where
  the first place is one they write, read only where the file has several holders and no first
  place (red first: today any holder is asked).

**Decided to keep, with a sentence.** #1956: a media link opens on any workspace's address, but
only what it was made for; one sentence in `security.md` (point 27). #1959: no byte route; the
documentation exists (point 28). #1962: `covered_by` keeps the erased account's bare identifier, as
the catalogue says (point 15, the owner's). #1882: an earlier version of a text stays in the change
log for its period; point 14 decides what goes with a deletion; with option (2), a test that a
device behind the cursor pulls only the deletion.

### Cross-tenant tests

- The media claim: refused across workspaces (`MediaRepository_test` in the ledger; today the
  repository's integration tests are `test/integration/media_test.go`, see "For the ledger").
- `BlockDataSubjectRequest`: a case of another workspace is not blocked.
- `EndSignIn`'s statements, the two file store statements included: another workspace's rows
  untouched.
- `MediaUploadedBy`: a file another workspace's entry holds does not keep this workspace's file,
  and the reverse.
- `ReplaceCases`: another workspace's case refused.
- The copy on placing: a holder of another workspace is never asked and never counts as one the
  placer may write.

### Logged

- The clean-up: counts per pass, as today; a revived or skipped row by its identifier only.
- `dsr.blocked`, `dsr.case_replaced`: code, counts and identifiers. `dsr.erased` gains seven counts.
- No name, address, file name or picture size per person in a log line.

### Budgets

- The claim: one indexed `UPDATE` per placement, inside the placement's write (SLO-3).
- The pass, as built with the file fix: a batch and a placement at most 1 s, a pass over 100,000
  files and 10,000 pages at most 10 s (`TestMediaPassAtScale`); measured 4.3 s and 4.7 s, the
  longest batch 79 ms, with migrations 0478 to 0480 indexing the covers, the intake entries, the
  avatars and the waiting imports (`data.md` §2.1).
- The erasure: about ten indexed statements more per erased account, and two more anti-joins in
  its file removal, in a job.
- The picture: the confirmation reads the stored object again, as far as the size marker and never
  past the usage's 5 MB; no download, document-server read or ingest pays for it.
- None of these is measured; none reaches a read path.

---

## §3 Stage 3 — The audit trail, the managed database, restore and the recovery doors

### Leaks and abuse

**The trail is kept past its period on a managed database (#1534, #1513).** The retention
safeguards.
- Defence: point 3. With option B the definer function reads each workspace as that workspace, one
  after another, and adds no policy; no standing read across workspaces is created on the most
  sensitive table. Option A would add one per month, which is why it is not recommended.
- Test: the managed test's "drops nothing it cannot read" becomes "drops an aged month and counts
  each workspace" with two workspaces, one under a hold; the same on the self-hosted database
  (`audit_period_test.go`). The move: rows in the catch-all partition for an aged month, one leader
  pass moves them, the next drops the month, the chain verifies; a row of a workspace that no longer
  exists makes the move answer `left_over` and delete nothing.
- U1 and U2 are tried first (`build.md` §3 step 6), each with its design written (`data.md` §3.4).
- What the move changes in the safeguards, and why it is owner's point 48: an application-role
  function deletes audit rows, the purge marker gets a second writer beside `purge_tenant_trail`
  (`db/schema.sql:3448-3452`), and `DETACH` holds `ACCESS EXCLUSIVE` on `audit_log`, so every
  audit write of every workspace waits until the move commits.
- Option B of point 3 is an exception to rule 3's wrapper: 0484's two functions set
  `app.tenant_id` themselves. Point 48's option (1) or (2) is the same exception for 0485's
  function, whatever point 3 chooses (`data.md` §3.3).

**A data migration's walk reads every workspace (#1928).** The backfill policies are `TO
CURRENT_USER`, created only for an owner without `BYPASSRLS`, and dropped in the same migration, in
the shape of 0459. Test: `managed_postgres_test.go`, seeded at 0292.

**The machine makes somebody an owner (#1616).** An operator's power over roles, near the rule that
an operator never sees a workspace's content.
- Defence: members only, only while no owner counts; never a new account or one of another
  workspace; the address is used to find the member and never written to the journal.
- Tests: `GrantOwnerFromMachine_test.go` — refused with an owner who counts, for a non-member, for a
  disabled account; granted with the trail entry, the journal entry and `owner_changed`;
  `cmd/server/Workspace_test.go`.

**A restore rewrites a live workspace's address and state (#1583).** An archive taken before an
address change brings the old address back without the notices UC-INS-19 promises; one taken while
suspended suspends the live workspace. Defence: the live address, state and deletion marks stay
(point 46). Keeping a live state could keep a scheduled purge, but a restore in place starts only
in an active workspace: it must name the caller's own workspace, and authentication refuses every
credential of a workspace suspended or pending deletion (`core/application/service/backup/
Restore.go:390-395`; `core/application/service/identity/AuthenticateToken.go:136-140`). Tests: a
restore in place keeps address and state and raises the version; a restore in place cannot start
in a workspace pending deletion.

**A cross-workspace write path that nobody uses (#1134).** Migration 0482 drops the function
`move_provider_offer` with its `doors_write` policy, a standing write across workspaces on
`identity_provider`. Test: `managed_doors_test` narrowed on purpose; `schema_reference_test.go`.

**The acknowledgement leaves no trace (#1902).** Defence: the entry every time, target the
account, no host in it. Test: `AddressNotices_test.go` (new) with a fake sink.

### Cross-tenant tests

- The new function `move_audit_default_month`: moving one workspace's rows leaves another's where
  they were, and each workspace's count is its own.
- `GrantOwnerFromMachine`: an account of another workspace is refused.
- The restore query: unchanged in scope; the restore integration tests run with two workspaces.

### Logged

The instance journal: the month moved and its count (`StreamEvidence`); `instance.owner_granted`
with identifiers only. The trail: `audit.trail_removed` per workspace, `membership.granted` with
actor `SYSTEM`, `account.address_notices_acknowledged`.

### Budgets

- **The retention sweep (#1584).** Measured before anything is built:
  `test/integration/retention_plan_test.go` reads each candidate query's plan as the app role at
  100,000 entries and times it per 1,000 at 100,000 and 1,000,000. An index (0486, 0487) only where
  the plan shows a sort over the workspace's entries; none if the time stays far under the pass's
  60 seconds.
- **The move's lock (U2).** `DETACH` and `ATTACH` hold an exclusive lock on the trail, so every
  audit write of every workspace waits. Measured with 10,000 rows; up to about a second, point
  48's recommendation is the leader; above it, an operator's command.
- **The per-workspace loop.** Measured at 1,000 workspaces; at 10,000 *unknown* (concept §11).
- **The installation event (#1583).** One more outbox row per restore, under SLO-4.

---

## §4 Stage 4 — The copy on the device and the offline queue

### Leaks and abuse

**A hub the person lost stays on their device (#1897).** A privacy leak on a shared or lost device,
against QS-26 and `offline-sync.md` §9 rule 3.
- Today: a revocation removes only records whose own document names the hub's collection
  (`packages/sync-engine/src/replica.ts:308-338`), so pages, boards, board comments, a hub's entry
  types and other hub-filed records stay, and a stored conflict keeps another person's words
  (P-33).
- Defence: every record filed by the envelope's container and removed by it; the conflicts of a
  removed record removed (`clients.md` §4). A record filed under no container is marked so
  (`containerId: null`) and is never removed by the filing's sweep, which removes only records the
  filing snapshot should have rewritten and did not (`data.md` §4.2). Workspace-wide records, an
  entry type, a workflow, a custom role, stay.
- An answer that arrives after a revocation is not written back: `settle` adopts `server_state`
  only into a record the copy still holds (`packages/sync-engine/src/queue.ts:279-282`, `#adopt`
  `:324-332` today adopt it whatever happened meanwhile).
- Tests: `packages/sync-engine/test/replica.test.ts` — a revocation removes a page, a board, a board
  comment, a hub's entry type and a notes conflict, and keeps the queue and the refused list; both
  stores; the filing snapshot keeps a workspace entry type, a workflow and a page and removes only
  the record of a lost hub; `engine.test.ts` — a revocation, then the push's answer: the entry is
  not in the copy; `conformance.test.ts` with a page on the fake server.
- What stays, on purpose (point 49): the person's own unsent changes, sent and refused as today and
  listed with their own words; nothing of another person.

**A move offline reaches a place the person may not write.** The applier calls the online use case
as the person, so the same authorisation decides (rule 2). Every state it answers, on `MERGED` and
on `REJECTED`, is read through `GetPage`, `GetWhiteboard` or `GetContainer` invoked through the
catalogue as the person, as the entry's `MOVE` reads `GetWorkItem` first
(`core/application/service/sync/Move.go:52-62`); a refused read answers no state.
- Tests (`test/sync`): applied; a stale clock answers `MERGED` with the state; a person who lost
  read access meanwhile gets `REJECTED` without a state; each refusal with and without
  `server_state`; a cross-tenant negative per kind; a log-content test (rule 10); an online move
  still writes the whole record an older client applies.

**A captured file's bytes are deleted (P-37).** A loss against SLO-8. Test: `beyond.test.ts`.

### Cross-tenant tests

The three move appliers: a subject of another workspace is refused, per kind. No new repository
method: the appliers read clocks through the existing port.

### Logged

The appliers add no log line and no metric label (rule 10); the online use cases write today's
audit entries.

### Budgets

- **The removal** on a 60 MB copy (66,867 entries, `offline-sync.md` SY-B) is measured first
  (`build.md` §4 step 1), against the browser's long-task threshold of 50 ms. Within it, one walk;
  over it, slices that yield between them, the lost hub's containers first. *Unknown* today.
- **A move**: one clock read, one use-case call, one read for the state on a refusal — under SLO-3.
  Not measured.
- **The filing snapshot**: one walk over the copy, 6 to 11 seconds for 60 MB, the copy usable
  meanwhile.

---

## §5 Stage 5 — Live documents and the sync engine

### Leaks and abuse

**One account's file uploaded as the next account's (#2009).** On a shared device, after a
sign-out and a sign-in, the upload step of a push asks the token per call and carries the next
account's bearer (`SyncEngine.ts:970-999`). Defence: the session checked before each of the three
requests, its signal on the transfer. Test: `engine.test.ts` — an upload after the session ended
sends nothing under the next bearer.

**The next account's push joins the last one's (#2010).** Defence: the push held per session. Test:
`engine.test.ts`.

**Another account's stored answer replayed (#2011).** Inside one workspace, a second account sending
the same key and body is answered the first account's stored response (P-42). Defence: the record
names its account; another account's record is refused `idempotency.key_reused` (point 41).
- Tests: `Guard_test.go`; a Testcontainers test that another account's key is not replayed, across
  workspaces too.

**A reader pretends to be a writer (#1972).** Today awareness is relayed byte for byte, so a
reader's `writes` reaches the savers and the controls that call everybody or reveal.
- Defence: the relay owns each client id per connection, at most 32, stamps `writes` only for a
  writable connection and caps it at the saved scene version (point 39), and stamps `account`.
- Abuse it could open: a malformed awareness message is refused `realtime.awareness_invalid`; a
  connection claiming more than 32 ids gets no more. During an update a bus message from an older
  process passes unstamped.
- Tests: `Awareness_test.go` (new) — a reader's `writes` no longer arrives; `Handler_test.go` reader
  and writer; owners across workspaces never meet.

**A restore undone by the next writer (#1819), and four defects beside it.** A loss against
SLO-8. Its defence, the abuse it could open and its tests are the page-restore proposal's, which
the owner releases or defers on its own (the concept's point 73): Part 1 in `page-restore.md` §3
and §9, Part 2 in §12 and §17. One of the defects is a privacy leak of today's code: a writer
connected while a personal-data erasure strips an intake line from a page writes the line back
(R-3, §1.3). Part 1 closes it once its release gate opens, proven by T-PRV; deferred, it stays
open. With Part 2, no device shows or offers text of a page written before an erasure (§12.4, O-5),
and drafts and kept words leave the device with the person's access (§12.3).

**A message that loops for ever (#1958).** A writer's own client sends a step past 1 MiB, is closed
with `realtime.update_too_large` and reconnects without end. Defence (point 36): parts under the
bound, and no reconnect after that close. Test: `packages/editor/test/live.test.ts`.

**A reader is not told that private mode is on (#1950).** Not a leak of others' words: covering is a
courtesy of the screen. Defence: `102 HANDED_OUT`.

**Kept as decided.** #1953, #1954, #1961 (points 29 to 31).

**Kept live documents (#1796, #1973), after points 8 and 9, built last in the stage.** A device
keeps a document's content, as the copy already keeps a page's body. In the browser it is
unencrypted (ADR-0033 §4), in the shells encrypted. It is dropped on revocation, on deletion, on
eviction and at sign-out. A new catalogue row names it. A kept state states the generation of its
live document when it opens, and the server refuses a moved generation before it hands anything
out, so a kept state never uploads other people's older words into a restored document
(`page-restore.md` §3.5; today `packages/editor/src/live.ts:144-156` applies kept updates before
the connection, and `:359-378` answers an empty vector with the whole document). It waits with
Part 1 of point 73; with Part 2 it also carries the page's erasure count and is deleted unseen when
the count differs (§12.2).
- Test: `packages/editor/test/live.test.ts` — a revocation and a deletion drop it; eviction by count
  and bytes; a kept state of a moved generation sends nothing and is deleted unseen
  (`page-restore.md` §9, "Moved"; §17, "Kept state").

### Cross-tenant tests

With point 73, every new realtime port method of `page-restore.md` §3.3; the idempotency key with
its account; the relay's owner table; the hub list's `viewer` fill (a hub of another workspace never
listed); the marked version's retention query.

### Logged

The relay logs a refused awareness message by its code; no awareness content, cursor or name is
logged. With point 73, closes, seeds and resets are counted as `page-restore.md` §3.5 says, and
nothing of a message's content is logged.

### Budgets

- **The awareness relay.** One decode and encode per message, at most 16 KiB, about 20 a second per
  moving pointer. Measured by a benchmark in `Awareness_test.go` (new) before the stage's
  checkpoint.
- **The restore, with point 73.** The reset is one statement in the door's transaction, under
  SLO-3; the seed's size is trial T-2 (`page-restore.md` §3.1 and §10); a board's draft mirror is
  trial T-6b (§18).
- **Every page load (#1974).** `apps/webapp/e2e/pageload.test.mjs` asserts the same request count at
  10 and at 60 hubs, and keeps its bound of 200 requests. Today four or five reads more per hub.
- **#2015 and #2021.** Measured after #1974 on `make dev` with production limits: a burst of
  reloads, and a board of 113 threads reloaded three times. A waiting state only for a section still
  drawn bare; nothing for #2021 unless a cause beyond #1974 shows.
- **Kept documents**: point 8 proposes the 20 most recently opened per account, at most 32 MiB
  together, none over 8 MiB. These numbers are a proposal until the first step of the stage's kept
  documents (`build.md` §5e step 17) measures two things, before any bound ships: the time to apply
  a 1.3 MiB kept state (a 5,000-note board, D-30) before the first draw, against QS-32's opening of
  3 seconds; and the browser's storage quota on the supported browsers against 32 MiB. The bound
  that ships is the measured one, and point 8 says so. Both are *unknown* today.

---

## §6 Stage 6 — The design system, accessibility, the phone, messages and the tour

### Leaks and abuse

**A mention tells somebody about an entry they may not read (#1970).** Defence: each mentioned
account is checked by the entry's read authorisation before a record is written; the payload holds
identifiers only. Today's reach check is not that check: it drops only a recipient a private hub
hides (`core/application/service/notification/RecordNotifications.go:119-138`), and a person who
simply holds no role on a shared hub is not hidden (`core/application/service/access/
PrivateHub.go:116-121`). So the read check is built for mentions; it is not left to a brief.
- Tests: `RecordNotifications_test.go` — a named reader is told; a named non-reader of a private
  hub, a named guest without `READ` on a shared hub's entry and a named requester are not; across
  workspaces too; `AddComment_test.go` — the payload.

**The view order written by somebody who may not shape the place (#1811).** Defence: `STRUCTURE` on
the place, in `ChangeSavedView`. Test: the saved-view order integration test with a cross-tenant
negative for the update path.

**Comments offered where the hub does not use them (#1979).** The server already refuses with
`module.option_off`; the client stops offering. No data leaves.

**The tour's state** is the account's (`products_seen`), as today; the change only writes it
earlier (#2004).

### Cross-tenant tests

The saved view's position update; the mention's recipients.

### Logged

Nothing new. The dispatcher counts records as today; a skipped non-reader is not logged by name.

### Budgets

- **#1993** is measured first: D-37's ten taps on an entry card; the rule only if a tap opens the
  entry.
- The announcer adds one microtask a tick; a fit adds one pass over the pins. Neither is measured;
  QS-32's opening is the bound they must not move.

---

## §7 Stage 7 — Search, import and the inventory's speed

### Leaks and abuse

**A restricted page's place leaks through a board (#2008).** Today the client places a board by its
stored parent; the new field names only pages the reader may read.
- The stored `parent_page_id` of a restricted page keeps reaching readers it is hidden from, as an
  identifier without a title (point 68); nothing new is said of it.
- Tests: the port method with its cross-tenant test; an application test with a restricted parent
  two levels up, a reader admitted and one not.

**A board file exhausts memory (#1983).** Input from outside. Defence: detection walks the top
level without decoding member values, bounded by `domain.MaxNesting`. Test: `Memory_test.go` past
the doubling for the two shapes.

**A split list mark escapes into Markdown (#2013).** Input from outside. Defence: each line escaped
whole. Test: a rich text whose list mark is split over two runs reads back as a list.

**Import kinds refused (#1982).** Not a leak; every import of four kinds fails. Test:
`test/integration/import_test.go`, every kind of the contract's enum.

### Cross-tenant tests

`ReadableAncestors`.

### Logged

Nothing new. The search logs no words.

### Budgets

- **The board search (#2023).** A page of 25 boards found by their words within SLO-2's 200 ms:
  the third case of `whiteboard_search_words_test.go` bound at 200 ms, red first at 231 ms on the
  machine that measured it.
- **The inventory (#1795).** Measured first: the C1 run extended to record each phase's time, the
  answer's size, allocations and the live heap, at eight callers and at one; the report in
  `docs/evidence/`. Targets: health and map under SLO-2 at 20,000 configuration items, the peak
  under 768 MiB with eight callers. Today's two runs: P95 health 257 and 248 ms, software 171 and
  152 ms, map 583 and 390 ms; peak 753 and 796 MiB. Then C1 again after the design.
- **One read in flight (point 70)**, only if the measurement shows the reads as the cost. It
  shares the inputs (configuration items, relations, runs) between readers of one hub, never a
  judged answer: the judgement reads the clock in each reader's time zone
  (`core/application/service/cmdb/Views.go:134`). Each reader's authorisation is asked before it
  joins. Test: two readers in different zones join one flight and each gets the judgement of its
  own zone.
- **`shown_under_page_id`.** One more query per list read, for the distinct parents; the list stays
  under SLO-2, measured with the existing integration fixtures.

---

## §8 Stage 8 — Convergence

### Leaks and abuse

- **The download page's file names and checksums** (point 7). `apps/website/AGENTS.md` holds "No
  API call", a request at build time included. With the option that needs no request, the release
  workflow writes the file names and checksums into the site's content, committed with the release
  notes, and nothing outside the process enters the website's build. With option (a), the build
  reads the release's checksum file: the reader takes only lines of a hash and a file name, refuses
  anything else, and the build fails rather than publish a page without a checksum; a unit test of
  the reader against a fixture file proves it, and the website's rule decides whether it may.
- **No counting of active accounts** (point 23): nothing new about a person is kept.

### Logged

Nothing.

### Budgets

None.

---

## For the ledger

The complete list of what the ledger (`README.md`, `specification/README.md`, `build.md`,
`clients.md`) must say or change because of this file.

**Removed from the plan.** 1. #1957's defence (ledger §4.7: "the address bucket charged for a
bearer that fails authentication") and its test (ledger §9: `RateLimit_test`, "failed bearer charged
to the address"; build.md §1 step 7) are withdrawn. contract.md:39's sentence is rewritten (done in
`contract.md` §1).

**Owner's points.** 2. Point 37 (#1957) moves to the owner's list with options (a) keep today's
behaviour and record why, (b) a bucket of failed bearers per address read before the credential
lookup, with its cost for people who share an address; recommendation (a); as worked out in §1.
3. Point 13 (#1963) covers pages and the holder the file was opened from (`application.md`, "For
the ledger"). 4. Point 48 (#1513): the safeguards it changes, named in §3. 5. Point 8: its numbers
are a proposal until the first step of stage 5's kept documents measures (§5).

**Tests, named or marked new (ledger §9, build.md).** 6. `MediaRepository_test` names no file that
exists; the media repository's integration tests are `test/integration/media_test.go` and
`media_acceptance_test.go`, and the claim's cross-tenant test goes into one of them. 7. New or
widened: `media_reconcile_race_test.go` (f) and (g); `media_reference_sources_test.go` (new); the
erasure's kept-file test; `test/integration/privacy_test.go` with the file stores (C-12);
`UploadGuard_test.go`'s JPEG with an EXIF block and its JPEG without a size marker; the page and
the `holder` cases of #1963; the filing and adopted-answer tests (`replica.test.ts`,
`engine.test.ts`); the move's `MERGED` read and lost-access cases (`test/sync`); the kept-state
generation cases (`live.test.ts`); with point 73 the tests of `page-restore.md` §9 and §17; the
mention cases with a guest and a requester; the single-flight zone test if point 70 is built; the
restore-in-place refusal for a workspace pending deletion; `Awareness_test.go` (new).
8. Measurements before a bound ships: the kept-state apply time and the browser's quota (stage 5,
the first step of its kept documents).

**Premises corrected.** 9. The retention pass's 60 seconds is cited from
`docs/architecture/data-retention.md:195` (`HUBTASK_JOB_TIMEOUT`), not from build.md. 10. The
stage analyses give the board's opening as "500 ms" without a source; the bound found is QS-32's 3
seconds, which this file uses. 11. The picture's size is not readable from the 512-byte head
(`UploadGuard.go:50-58`); `storage.Inspection.Width`, `Height` are replaced by `Guard.Measure`.
12. The refused-bearer memory is swept lazily under its lock, as `RateLimiter.sweep`.
