# Open items — the build

The stages of the concept [Open items](../README.md) in the order they are built, each with its
steps, what each delivers, the test or walk that proves it and is seen red first, and the stage's
checkpoint. Names and numbers come from the ledger, [`README.md`](./README.md).

Every test file, suite and benchmark named below was looked up in the tree at `05ba18b48`. One that
does not exist there is marked **(new)** with its directory. A walk is a suite
`apps/webapp/e2e/<suite>.test.mjs`, run with `make e2e SUITES="<suite>"`.

## How every stage runs

- **Inside out, the contract first:** `api/openapi.yaml`, then the migration and its queries, then
  `make generate` (and `make api-client` where the contract changed), then domain, application,
  ports, adapters, presentation, clients.
- **Red first:** each step's test is written and seen failing on the branch before the change.
  A step whose proof cannot fail today (a removal of what a fix made unused) says so.
- **One concern per commit**, pushed when `make check` is green. A migration and the code that
  needs it may be two commits of one step.
- **A design brief** stands in the draft pull request before a structural step is built
  (`.agents/skills/design-brief/SKILL.md`). The stages that need one of their own are named below.
- **Tried or measured first.** Where an unknown steers the design, the stage's first step (or the
  step before the one it decides) tries or measures it, and the design for each outcome is written
  below before the step runs, so no question arises during the build. Its numbers go into the pull
  request's description, or into `docs/evidence/` where the ledger says so (C-8).
- **The checkpoint** closes a stage. Its parts:
  1. `make check` green on the pushed head;
  2. the stage's walks: `make e2e SUITES="<suites>"`;
  3. `make gate-upgrade` at every checkpoint of a stage that changes the server;
  4. the independent review of the stage's diff (`.agents/skills/review-change/SKILL.md`), every
     finding fixed with a test seen red first;
  5. one CI run by hand on the pushed branch (`build-concept`, "The checkpoint's CI run"), unless
     the owner chose another way for the run.
- **The order**: stage 0; the urgent start (#1982, #2030, by owner's point 72); stages 1 to 8.
- **One branch, one pull request.** The concept is built whole on one branch and reaches `main`
  only when its one pull request merges on the owner's word, after stage 8, the close and the
  owner's look at the demo. Nothing of it reaches `main` or a release earlier, except what point
  72 takes out as task pull requests of their own.

- Stage 0 — own design brief: no; server change, `gate-upgrade`: no.
- Urgent start — own design brief: yes for #2030 (a changed media port); #1982 is a widened
  check; server change, `gate-upgrade`: yes.
- Stage 1 — own design brief: no; server change, `gate-upgrade`: yes; measured after it is built:
  #1762 (the storm).
- Stage 2 — own design brief: yes: the case state and contract, `replaceCases`, the copy's
  authorisation for boards and pages; server change, `gate-upgrade`: yes.
- Stage 3 — own design brief: yes: the trail's functions, the event, `grant-owner`, the dropped
  column; server change, `gate-upgrade`: yes; tried or measured first: U1 and U2 (the detached
  partition, the lock time), #1584.
- Stage 4 — own design brief: yes: three sync kinds, two merge rules, the device's filing; server
  change, `gate-upgrade`: yes; measured first: the removal on a 60 MB copy.
- Stage 5 — own design brief: yes: one protocol brief (`102`, the relay, parts, the feature key
  `whiteboard_restore_marker`), migrations 0488 and 0490, `expand=viewer`; the page-restore
  proposal (5p1 and 5p2, point 73) has briefs of its own, `page-restore.md` Part 1 with migrations
  0489 and 0495 and Part 2 with 0498 and 0499; server change, `gate-upgrade`: yes; tried first: the
  merge library's split of an update, in 5p1 the trials T-1 to T-7, in 5p2 T-6b, T-9 and T-10;
  measured after #1974: #2015 and #2021; measured first in 5e: the kept-document budget.
- Stage 6 — own design brief: yes for #1970's entry part and #1811; server change, `gate-upgrade`:
  yes (#1970, #1811); measured first: #1993.
- Stage 7 — own design brief: yes: `shown_under_page_id` and its port; server change,
  `gate-upgrade`: yes; measured first: #1795; #2023's bound.
- Stage 8 — own design brief: no; server change, `gate-upgrade`: no.

---

## §0 Stage 0 — Housekeeping

No code. Every step is a comment or a closure on GitHub, done after the owner's release.

1. Close #1491, #1546, #1812, #1975, #1413 with the place on `main` that shows each done (P-2 to
   P-6). #64 and #246, and #1905, #1910, #1919, #1920, #1921, #1922 (closed by #1947 on
   2026-12-15), are closed already; #1905's remainder (a file a kept intake entry or a colleague's
   version holds) is built with #2030.
2. Close the records #1942, #1943, #1944, #1946, each naming where it stands on `main`; #1943's
   comment corrects its section number. #1945 closes on the owner's line (point 26).
3. Answer #1949 with point 34 and close it.
4. Ask the owner for #1955's count (point 1).
5. Write the correction of §2.4 onto each issue that stays open (P-7 to P-67), one comment each.
6. #1877 stays open as the weekly record.

**Delivers:** an open list that holds only what is open, and issue texts that no longer mislead.
**Checkpoint:** a list read with `gh issue list` against the concept's §2.3.

**Done on 2026-12-19.** Steps 1 to 3 and 5 ran against `main` at `05ba18b48`. Closed: #1413,
#1491, #1546, #1812, #1975, #1942 to #1946 (#1945 on the owner's release, point 26), #1949, and by
their decided points #1951, #1953, #1954, #1959, #1960, #1961, #1989. 52 correction comments are
posted. #1956, #1999, #2000 and #2014 close with the commit that brings their change. #1878, #2015
and #1990 got no comment, because their correction did not hold. #1825 is open again. Step 4 is
open: point 1's count is still asked of the owner.

---

## §U The urgent start — #1982 and #2030

The owner decides how they ship (point 72).

**Route A, recommended: two task pull requests before the concept's branch.** Each is a task of its
own on `main`'s loop (`AGENTS.md`, "The loop for every task"): a draft pull request that closes its
issue, the design brief for #2030, the steps below, `make check`, the independent review, *Ready*,
the merge on the owner's word. #1982 takes migrations 0476 and 0477 on `main`; #2030 needs none.
Point 2's answer goes into #2030's pull request; if it has not come, the revival (step U.2.5) is
left out of that pull request and becomes the first step of the concept's stage 2. The concept's
branch then starts from `main` with both merged: §U is not built on it, its migrations start at
0481, and v0.11.0 or a patch release carries the two fixes (point 6).

**Route B: the first steps of the concept's branch.** The same steps, on the branch, before stage
1. Then the two fixes reach `main` only with the whole concept.

**U.1 #1982 — the import kinds.** Built on 2026-12-19 in its own pull request.
1. Red: `test/integration/import_test.go` holds the contract's enum, the domain's list
   `importer.Kinds()` and the kinds the database's check admits equal in both directions, then
   writes a run of every kind. The contract's enum is read from `api/openapi.yaml`, because the
   generated type holds no list of its values. Before the migration four kinds fail at the insert.
2. Migration 0476 (`NOT VALID`), then 0477 (`VALIDATE`). `make generate` leaves no diff.
3. A second test lands a Markdown, an HTML, a Word and an Excel import through the database.
4. UC-IMP-05's `checked_by` gains the test file; UC-IMP-01 names it already. UC-IMP-05 is
   `verified` and has no *Today* to correct.
5. `hubctl import` takes the three kinds it refused by name, and claims the content type the web
   app claims.
**Delivers:** every import kind can be written again, from the app, the tool door and `hubctl`.

**U.2 #2030 — the files.**
1. Red: `test/integration/media_reconcile_race_test.go` (new): (a) a marked object an attachment
   still names stalls the pass; (b) the same with a board's file loses bytes and row; (c) deleting
   a file only a board holds marks it; (d) the recount and an attach interleaved by advisory-lock
   barriers mark an attached file; (e) a hand deletion and an attach interleaved the same way; (f)
   a claim on a row whose stamp is older than the grace, in the same pass as the mark; (g) a
   person's *Delete* of a file only a board shows is refused with `media.still_referenced`.
   `test/architecture/media_reference_sources_test.go` (new): `TakeMediaOrphans`, the recount,
   `MediaUploadedBy` and the revival name the same twelve sources, the list taken from
   `db/schema.sql` (every column that names a file, less the test's reasoned exceptions), so a
   thirteenth column fails it. Red as well: an import waiting in the queue past both graces keeps
   its file (`media_reconcile_race_test.go`, a case (h)).
2. The claim: query `ClaimMediaObject`; the repository's `Claim`, which refuses a marked row with
   `media.not_found` and clears `unreferenced_since`; every positive adjustment becomes the claim
   (the eight callers of `AdjustRefCount(+1)`), and the board, template and page placements claim
   through their media ports. Green: (c) to (g). `test/integration/media_test.go`: the claim
   refused across workspaces.
3. The clean-up: the take leaves out referenced rows; a failed forget is reported. Green: (a), (b).
   `core/application/service/media/ReconcileMedia_test.go`: a failing forget is counted.
4. The erasure's own file removal: `MediaUploadedBy` asks the twelve sources. Red:
   `core/application/service/privacy/Erasure_test.go` and `test/integration/privacy_test.go` — a
   file the person attached to a kept intake entry, and a version the person saved of a colleague's
   file, both stay. UC-PRV-03 *Today* records that media nobody else uses is removed.
5. After point 2: the leader's `media.references_counted` record at the first recount of each
   release; with option (1), `ReviveReferencedMediaObjects` from the moment that record names
   (`data.md` §2.1), counted and logged by identifier only; with option (2), the count for an
   operator. Red (`media_reconcile_race_test.go`): a row marked by a *Delete* before the moment
   stays marked while a board shows it; with option (1), a row marked after it comes back.
6. Documents: `data-protection.md` §5; the two false comments of `db/queries/Media.sql`;
   `media.still_referenced`'s words in en and de (`contract.md` §2.3); UC-MED-03 `checked_by`.
**Delivers:** no file that something shows is deleted, by the clean-up or by an erasure; the
clean-up never stalls on a reference.

**Checkpoint U:** `make check`; walks `make e2e SUITES="fileviewer whiteboardmedia"`; `make
gate-upgrade`; the independent review; one CI run. On route A each pull request has its own.

---

## §1 Stage 1 — Supply chain and CI

1. **Overrides.** `pnpm-workspace.yaml` overrides for dompurify and minimatch; `pnpm install`; the
   lockfile. Proof: `pnpm why dompurify` shows 3.5.0 or later; the editor's diagram rendering walk
   stays green. Alerts #28, #29, #30 close.
2. **Rust.** `cargo update -p serde_json` in `apps/webapp/src-tauri`; a `cargo` entry in
   `.github/dependabot.yml`. Proof: the shell lane (cargo-deny, Rust tests) green; Scorecard #81
   re-analysed.
3. **The nightly** (P-10). The macOS leg's runner; the reporter files a cancelled job like a
   failure; `ci-cd.md` §9 gains the sentence. Red: the last nightly runs show the leg cancelled
   with the runner annotation. Proof: `gh workflow run nightly.yml --ref <branch>`, the leg green.
4. **`make check` with the race detector** (#2029). `scripts/check.sh`; the known-traps row
   rewritten. Red: the trap's case, a memory test green without `-race`. The time it adds is
   written into the description.
5. **The view query** (#1825). Red: the corpus entry for `FuzzParseQuery`
   (`core/domain/model/view/Query_test.go`) with `"\\"`, and `TestAPhraseWithABackslashReadsBack`
   (new, in the same file); a line just under 4000 characters whose canonical form is longer
   (`core/domain/model/view/Line_test.go`). Then the doubled backslashes in a phrase, and
   `FormatLine` refusing a line it would write too long. The fuzz property changes on purpose; the
   description names it.
6. **Refused bearers** (#1762). Red: a case in `presentation/rest/LoadShed_test.go` where a refused
   deferrable call is followed by the same bearer: today authentication runs twice, after the fix
   once, and the second answer carries the remaining `Retry-After`; an interactive call of the same
   bearer passes. Then the memory in front of authentication, swept lazily under its lock as
   `RateLimiter.sweep`. Measured after: the nightly storm (`test/load/storm_test.go`) by dispatch.
   Within its bound: done. Above it: point 25 goes to the owner with the measured pool wait.
7. **A failed bearer** (#1957) is not built: owner's point 37. With option (a), `security.md`
   records why, in the documents step. With option (b), a step of its own: a bucket of failed
   bearers per address, its own key, read for every bearer request from that address before the
   credential lookup. Red: a case in `presentation/rest/RateLimit_test.go` — the (N+1)th invented
   bearer from one address is refused with `429` before a counting authenticator runs.
8. **Documents** (#1695): `ci-cd.md` §2 and §3.5 say what GitHub does with the schedule.
9. **Outside the branch:** the Dependabot pull requests on their own branches (#1941's icon, #1939's
   licence file, #1929's rebase, #1940's volume test on the image that keeps the operating system),
   each merged on the owner's word (point 5).

**Checkpoint 1:** `make check`; walks `make e2e SUITES="entry fileviewer"` for the diagram and file
paths; `make gate-upgrade`; the independent review; one CI run; one nightly by dispatch.

---

## §2 Stage 2 — Files, erasure and privacy

#2030 is built in §U. The rest:

1. **Migration and queries** (#1615): 0481; `BlockDataSubjectRequest`; `UpdateDataSubjectRequest`
   writes the refusal columns; `CompleteReappliedErasure` and the open-state queries admit
   `BLOCKED`; the two descriptors admit it; `make generate`. Red:
   `test/integration/data_subject_request_blocked_migration_test.go` (new) — `BLOCKED` admitted, a
   reason without a moment refused, a refusal kept on a case rejected from `BLOCKED`, the old
   open-state queries still answer, the status check's name confirmed.
2. **Domain:** `BLOCKED`, `Refusal` (counts as integers, read from strings), `Block`, *Start again*
   and *Reject* from `BLOCKED`, `privacy.erasure_gave_up`. Red:
   `core/domain/model/privacy/Request_test.go`, a table of every state pair, and a parameter that
   is not a whole number refused.
3. **The job:** the performer blocks on the three refusals; the worker returns a refusal, no retry;
   the dead letter blocks with `privacy.erasure_gave_up`. Red:
   `core/application/service/privacy/Perform_test.go`, `presentation/worker/PrivacyRequest_test.go`
   (new), `presentation/worker/Runner_test.go`.
4. **Ending sign-in** (#1545), after point 4: `EndSignIn` with its two parts and the four new
   queries. Red: `test/integration/privacy_test.go` (the rows and the file store connections and
   authorisations gone, another workspace untouched; a kept account loses its file stores);
   `core/application/service/privacy/Erasure_test.go` (a kept account signs in as point 4 says; a
   refused erasure leaves every row; seven counts); `test/privacy/PG2_deletion_test.go` sweeps
   anonymising too and names `file_store_connection` and `file_store_authorization`.
5. **Contract and doors:** `BLOCKED`, `refusal`; `make generate`; *Start again*; the remainder's
   integration refusal. Red: `presentation/rest/PrivacyController_test.go` — `refusal` on a waiting
   case and on one rejected from waiting, its counts as strings; member, guest and auditor refused
   the list; `status=BLOCKED` from a client refused.
6. **Web app:** the list, the case, the confirmation, the words. Red:
   `apps/webapp/src/lib/data/privacy.test.ts` (the integration list leaves out a count of zero);
   walk `privacy` (a full deletion of a rule runner waits, the owner starts it again; an
   administrator sees no button; gave up after one attempt; the trail reads "Privacy request
   stopped").
7. **Pictures** (#1903, #1904). Red: `infrastructure/storage/UploadGuard_test.go` (a VP8, VP8L and
   VP8X header each; a PNG declaring 100,000 x 100,000 refused; a JPEG with a 600-byte EXIF block
   declaring 100,000 x 100,000 refused; a JPEG without a size marker refused);
   `core/domain/model/media/Object_test.go` (`video/mp4` refused for a person's picture and a desk
   logo); `core/application/service/media/ConfirmMediaUpload_test.go` (new): a picture whose size
   cannot be read is refused with its usage's not-a-picture code, and `Measure` is not called for
   any other usage. Then `storage.Guard.Measure`, `drawablePicture`, the new code's words; `make
   gate-architecture`.
8. **Cases after a recovery** (#1515), after point 12. Contract `replaceCases`, `make generate`;
   `ReplaceCases`; the `hubctl` reader. Red: `core/application/service/privacy/ReplaceCases_test.go`
   (new) (each outcome; a restriction re-applied; another workspace's case refused); a
   Testcontainers test (new, in `test/integration/`) that reads a second database as the temporary
   cluster. `backup-restore.md` §8.5.
9. **The own copy of an office file** (#1963), after point 13. Contract: `placed_media_id` on
   `PageMediaAttachment`, `holder` on `startMediaEditing`; `make generate`. The one "may write a
   holder" function. Red: `core/application/service/whiteboard/Files_test.go` and
   `core/application/service/knowledge/Media_test.go` — a reader of hub P places P's office file on
   a board, and on a page, of hub Q and can edit the original today; after, a copy is placed;
   `core/application/service/media/Wopi_test.go` — with `holder` named, the right is asked there
   alone, a holder that does not hold the file is refused `media.edit_forbidden`, and a save asks
   there again; without `holder`, the right is asked only at `first_holder`, or at the one holder of
   a file placed before the build, and a file with several holders and no first place opens read
   only (red: today any holder is asked); migration 0494 and the claim's holder first, with
   `test/integration/media_test.go` — the first placement writes `first_holder`, a later one does
   not change it, across workspaces refused; `apps/webapp/src/lib/data/whiteboards.test.ts`:
   `placeCarried` rewrites to `placed_media_id`.
10. **Documents:** the use cases' words of the concept's §5.2 as released (UC-CNV-08 check 2,
    UC-DOC-14 new check 5); catalogue rows, the file stores' erasure path at `data-catalog.md:200`;
    `data-protection.md` §4, §4.1; #1882 per point 14 (with option (2): the statement that removes
    earlier records on a deletion, and a test that a device behind the cursor pulls only the
    deletion); the sentence in `security.md` (point 27); `make gate-docs`.

**Checkpoint 2:** `make check`; walks `make e2e SUITES="privacy whiteboardmedia fileviewer"`; `make
gate-upgrade`; the independent review; one CI run.

---

## §3 Stage 3 — The audit trail, the managed database, restore and the recovery doors

1. **Tried first: U1 and U2** (before point 48's step and before 0484). A test (new, in
   `test/integration/`, on the self-hosted and the managed database) puts 10,000 rows into the
   catch-all partition as the application role, a row of a workspace whose `tenant` row is gone
   among them on the self-hosted database, detaches the partition, tries the delete, and measures
   how long the detach and the attach hold their lock. The design for each outcome:
   - U1, the immutability trigger fires on the detached partition: the delete passes under the
     purge marker. It does not fire: the delete passes anyway. 0485's body is the same in both.
   - U2, the lock is held up to about a second: point 48's option (1) stays the recommendation.
     Longer: option (2) becomes the recommendation, run by an operator in a quiet hour; the
     description says so to the owner before step 9.
   - The refused attach's error code is read; `check_violation` is assumed in 0485.
2. **#1505:** remove the test workaround and its false comment. No red is possible: the step removes
   what the fix made unused. Proof: the two restore tests pass in one run.
3. **#1577:** both tests (`test/integration/sync_fanout_test.go`, `test/integration/queue_test.go`)
   anchored on fixed instants. Proof: shift the anchor twenty minutes by a local edit, not
   committed; the old test fails, the new one passes.
4. **#1902:** red — `core/application/service/identity/AddressNotices_test.go` (new) with a fake
   sink expects one entry, target the account, no host in it. Then the sink, the clock and the
   wiring.
5. **#1134:** migration 0482 and `db/schema.sql` in one commit; `make generate` (the model loses its
   field); the managed-doors subtest narrowed on purpose; `identity.md` I-8 removed. Red:
   `test/integration/schema_reference_test.go` while `schema.sql` lags;
   `test/integration/managed_doors_test.go` while it calls the dropped function.
6. **#1928:** red — `test/integration/managed_postgres_test.go` migrates to 0292, seeds a
   workspace, a hub, a saved view and a rule, migrates on and finds the keys empty. Then 0483; the
   known-traps rows.
7. **#1534**, after point 3. Red: the managed test's "drops nothing it cannot read" becomes "drops
   an aged month and counts each workspace" (two workspaces, one under a hold); the same on the
   self-hosted database (`test/integration/audit_period_test.go`). Then 0484. The test is rewritten
   because the behaviour changes on purpose. With option B, `multi-tenancy.md` §4.3 names the
   exception to rule 3's wrapper and its bound; with point 48's option (1) or (2) it names 0485's
   function as well, whatever point 3 chose.
8. **#1583, the version.** Red: a workspace at version N, an archive at M below N, a restore in
   place gives a version above N with address and state unchanged. Then the query. Red as well:
   `test/integration/restore_pending_deletion_test.go` (new) — a restore in place cannot start in a
   workspace pending deletion, which pins today's refusal (`Restore.go:390-395`,
   `AuthenticateToken.go:136-140`).
9. **#1513**, after point 48 and step 1. With option (1) or (2): red — rows in the catch-all
   partition for an aged month; one call moves them; the next drop removes the month and writes
   `audit.trail_removed` per workspace; the chain verifies; a row of a gone workspace makes the
   move answer `left_over` with nothing deleted. Then 0485, the port method, the leader's call
   (option 1) or the operator's command (option 2), the journal record (named in the ledger at
   this step); the purge marker's comment in `db/schema.sql:3448-3452`, `audit.md` §3, RB-A34 and
   the known-traps row. With option (3): RB-A34's managed-database half only; 0485 is not written.
10. **#1583, the event.** The schema file, the type, the contract test
    (`test/contract/installation_events_test.go`); the recorder in the applier. Red
    (`core/application/service/backup/Apply_test.go`): in multi mode one `restored` per restore in
    place (twice with one key is once) and one `created` per new workspace; in single mode none.
11. **#1616**, after point 16. Red: `core/application/service/admin/GrantOwnerFromMachine_test.go`
    (new) (refused with an owner who counts, for a non-member, for a disabled account; granted with
    the trail entry, the journal entry and `owner_changed`); an integration test (new, in
    `test/integration/`) that a re-applied erasure's ownerless workspace gets its owner;
    `cmd/server/Workspace_test.go`.
12. **#1584, measured first** (before any index). `test/integration/retention_plan_test.go` (new)
    reads each candidate query's plan as the app role at 100,000 entries and times it per 1,000 at
    100,000 and 1,000,000. The outcomes: a plan that sorts over the workspace's entries gets 0486 or
    0487, and the same test asserts the index; a time far under the pass's 60 seconds
    (`data-retention.md:195`) builds no index, and the issue closes with the numbers.
13. **Wording:** UC-ID-04 (`decision #1396`); UC-ID-10, UC-INS-12, UC-INS-09 after points 18 and
    17; for #1407 the single-mode words, red first in `apps/webapp/src/lib/data/source.test.ts` and
    `apps/webapp/src/lib/settings/control.test.ts`, and the walks of the installation overview and
    settings in single mode. `make gate-docs`.

**Checkpoint 3:** `make check`; `make gate-quick`; the managed-database tests; walks `make e2e
SUITES="instanceoverview instancesettings"` after step 13; `make gate-upgrade`; the independent
review; one CI run.

---

## §4 Stage 4 — The copy on the device and the offline queue

1. **Measured first: the removal on a 60 MB copy** (#1897). A revocation's removal as the filing
   designs it (`clients.md` §4), on a copy of 66,867 entries (`offline-sync.md` SY-B), in the
   browsers the support matrix names, on both stores: the whole time, and the longest single task
   on the main thread. The budget: the screen keeps answering, that is no task longer than 50 ms,
   the browser's own threshold for a long task. The design for each outcome: within the budget,
   the removal runs as one walk, as designed. Over it, the removal runs in slices of records, sized
   by the measured rate to stay under 50 ms, and yields between slices; the containers of the lost
   hub still go first, as today (`packages/sync-engine/src/replica.ts:309-320`), so the hub and its
   pages leave the sidebar at once, and the filing snapshot of existing copies sweeps in the same
   slices. The description names the numbers and the outcome; they go into `docs/evidence/` (C-8).
2. **The captured bytes** (P-37), its own commit. Red: `packages/sync-engine/test/beyond.test.ts` —
   a captured file's bytes survive emptying after a session end, an old cursor and a narrowed copy.
   Then `files` among the own collections and the words of `sync.capture_lost`; `make locales`.
3. **The filing** (#1897), in the shape step 1's outcome chose. Red:
   `packages/sync-engine/test/replica.test.ts` — a revocation removes a page, a board, a board
   comment, a hub's entry type and a notes conflict, and keeps the queue and the refused list; the
   key kept over a prediction; a copy holding an entry type, a workflow and a page without the key:
   the filing snapshot files the page under its hub and the two others under no container, and
   sweeps only a fourth record of a hub the person lost (red against a sweep of "every record
   without a container"); both stores; `packages/sync-engine/test/conformance.test.ts` with a page
   on the fake server. `packages/sync-engine/test/engine.test.ts`: a push's answer `APPLIED` that
   arrives after the revocation of its hub does not bring the entry back.
4. **The entry the copy lacks** (#1894). Red: `apps/webapp/src/lib/data/replica.test.ts` — a patch,
   move or set change to an entry the copy lacks is not queued; walk `meanwhile` no longer shows a
   partial entry.
5. **Contract:** the three kinds, the `server_state` description, the feature key; `make generate`,
   `make api-client`; `core/domain/model/sync/Mutation_test.go` (new), the kinds' table.
6. **Server moves:** appliers beside `Move.go`; each first reads `GetPage`, `GetWhiteboard` or
   `GetContainer` through the catalogue as the pushing person; the online moves record their field
   so the clock is stamped. Red (`core/application/service/sync/Move_test.go`,
   `test/integration/move_test.go`): applied; a stale clock answers `MERGED` with the state read as
   the person (red until stamped); a person who lost read access gets `REJECTED` with no state; each
   refusal with and without `server_state`; a cross-tenant negative per kind; a log-content test
   (rule 10); an online move still writes the whole record an older client applies.
7. **The timer** (#1794). Red: `core/application/service/timekeeping/Timers_test.go` — a stale stop
   with a later timer and with none is settled and the other timer untouched;
   `core/application/service/sync/Entity_test.go` answers `MERGED`.
8. **Client moves** (#1810): the mapping with the feature key; the prediction; the queue's words.
   Red: walk `kompassmove` rewritten on purpose — offline the move stands with *waiting*, a reload
   keeps it, online it is sent once; a refused move returns and says why; without the key, today's
   sentence.
9. **Documents:** `offline-sync.md` §1, §3.2, §4.2, §4.4, §6; the catalogue row of the device's
   copy; the use cases' words as released, `checked_by`, *Today*, `state`. The kept live
   documents (#1796, #1973) are built at the end of stage 5 (§5e), because a kept state states the
   generation of its live document, which Part 1 of the page-restore proposal (§5p1) brings.

**Checkpoint 4:** `make check`; `pnpm -r build && pnpm -r lint && pnpm -r typecheck && pnpm -r
test`; walks `make e2e SUITES="kompassmove meanwhile"`; `make gate-upgrade`; the independent
review; one CI run.

---

## §5 Stage 5 — Live documents and the sync engine

The stage is built by group, each inside out (ledger C-3). The protocol brief covers 5b. The
page-restore proposal is two blocks, 5p1 (Part 1) and 5p2 (Part 2), each built whole after 5d or
left out whole, as the owner decides point 73; 5e waits for 5p1.

**5a. Accounts and requests**
1. #2009 and #2010. Red (`packages/sync-engine/test/engine.test.ts`): an upload after the session
   ended sends nothing under the next bearer; a push of a new session does not join the old one.
2. #2011. Migration 0488; the port's `Account`; the guard refuses another account's record. Red:
   `core/application/service/idempotency/Guard_test.go`; `test/integration/idempotency_test.go`,
   another account's key is not replayed, across workspaces too. The description names both halves
   of the update window (point 41).
3. #2016. Red: `apps/webapp/src/lib/whiteboards/import/flow.test.ts` — `idempotency.in_progress`
   passes with its own words.

**5b. The live-document protocol** (brief first): #1958, #1950, #1972
4. **Tried first: the merge library's split of an update** (`yjs` 13.6, not installed in the tree
   the specification was written from). A trial in `packages/editor/test/live.test.ts` encodes a
   difference against a target vector that names every other writer's identifier at its current
   clock. The design for each outcome (`contract.md` §5.2): it yields one identifier's changes at a
   time — each part is one identifier's changes, and a part over the bound falls to the next
   outcome; it cannot cut one identifier's changes — the client sends the person's unsent updates
   as they were recorded, one by one, without merging them first.
5. Contract: `openRealtimeDocument`'s description (`102` with the last place handed out, the
   relay's stamp); `make generate`.
6. The realtime adapter: `102` with its one number (red: a reader receives the snapshot, the log
   and `102` in order); the relay's stamp (#1972; red: `presentation/realtime/Awareness_test.go`
   (new), a reader's `writes` arrives today), with the benchmark `BenchmarkTheRelaysStamp` (new, in
   the same file) for the stamp's cost per awareness update.
7. The editor: `102`; step 2 in parts by step 4's outcome; the stop on a final refusal (#1958).
   Red: `packages/editor/test/live.test.ts` — 3 MiB kept offline in 300 KiB updates answers in
   parts under 1 MiB; a close `realtime.update_too_large` schedules no reconnect.
8. The web app: the status lines' `too_large` and *Try again*. Red: the page's and the board's
   status tests.

**5c. Sessions and versions**
9. #1965: migration 0490, its retention and backup queries; the contract's field, body and
   `features.whiteboard_restore_marker`; the fold rule. Red:
   `core/domain/model/whiteboard/Version_test.go`, a marked unnamed version folded today; a marked
   version survives thinning; the history pane sends the marker only with the key.
10. #1964: the contract's `unavailable_reason`; `ResolveReferences` with a trashed hub's page; the
    query `TrashedReferenceTargets`. Red: `core/application/service/work/Links_test.go`; its
    cross-tenant case in `test/integration/trash_test.go`.
11. #1987, #1991, #2006, #2017 in the web app and `packages/whiteboard`. Red:
    `packages/whiteboard/test/saver.test.ts` (two silenced writers both save today); the presence
    tests; the rename retry; walk `whiteboardpeers` (following ends with presenting);
    `apps/webapp/src/lib/whiteboards/restore.test.ts` changed on purpose.

**5d. The reads**
12. #1980 and #1873. Red (`packages/sync-engine/test/engine.test.ts`): a read answered while a
    covering write waits is not published, the next is; a failed write still reads again; a
    throwing listener leaves the others ready.
    `apps/webapp/src/lib/workspace/structureDraft.test.ts` loses its bookkeeping cases on purpose;
    `known-traps.md:74` removed.
13. #2028. Red: a unit test of the embed's label after a failed chunk (new, beside
    `apps/webapp/src/lib/pages/LiveEmbed.svelte`).
14. #1974: the contract's `expand=viewer` with the shared `Expand` parameter; the hub list fills it;
    `CountPagesToReviewByHub` with its cross-tenant case in `test/integration/container_test.go`;
    the sidebar and the other readers use it. Red: walk `pageload` — the same request count at 10
    and 60 hubs.
15. **Measured after step 14**, on `make dev` with production limits: #2015 (a burst of reloads)
    and #2021 (a board of 113 threads, three reloads). The outcomes: a sidebar section still drawn
    bare gets a waiting state, and scene `live-sidebar-loading` is drawn; none, nothing is built and
    #2015 closes with the numbers. Pins within the opening's budget: #2021 closes with the numbers;
    still slow: the measured cause is written as a `finding` issue and nothing is built here.
16. Documents: `offline-sync.md` §13; `specification-client.md` §3.7, §10.2 to §10.4;
    `packages/sync-engine/README.md`; the catalogue rows; `decisions.md` D-07, D-08, D-20, D-40
    marked built; a `finding` issue for a script's page body write, which does not reach an open
    live document.

**5p1. The page-restore proposal, Part 1: the server core** (#1819, and the defects R-1 to R-3 of
`page-restore.md` §1.3), only if the owner releases Part 1 by point 73: built whole after 5d, or
left out whole. Its design brief is `page-restore.md` Part 1, which stands in the draft pull
request before p1. Left out, nothing of 5p1 and 5p2 is built, 0489 and 0495 to 0499 stay unused,
and 5e waits with it.

*Tried first* (`page-restore.md` §10), each in a test or a trial of its own, its numbers in the
description (C-8), the design for each outcome written here:
- **p1. T-1, the empty encodings.** An empty document's state and the difference of two equal
  documents are encoded. Both the two bytes `00 00`: `IsEmptyUpdate` compares with them, and the
  empty seed is those bytes. Other bytes: the check compares with what was measured. An empty state
  of zero bytes: the client seeds an empty page with one empty paragraph instead.
- **p2. T-2, the size of a seed.** The whole state of a 1 MiB body, built through the editor, in
  five shapes: prose; one-word paragraphs; 2,000 blocks of a handbook; dense links and marks; one
  large table. Every shape at most 12 MiB: as designed, and a test pins the largest shape below the
  bound. A shape between 12 and 16 MiB: as designed, and the counter `too_large` with its alert
  watches the margin. A shape above 16 MiB: the snapshot bound rises to the measured largest state
  rounded up to the next power of two, by step p19. A state above the bound at run time is never
  sent: the client sends `106` and the page shows `app.pages.status_too_large`.
- **p3. T-3, seeding is synchronous.** Whether the editor's `setContent` writes into the document
  within the call. Yes: `seed(apply)` as designed. No: `#onUpdate` stays suppressed until the first
  document update after `apply`, with a 2-second deadline, then the state is encoded.
- **p4. T-4, seeding a read-only editor.** Whether `setContent` applies while the editor is not
  editable. Yes: as designed. No: the editor is made editable for the seed while the read-only
  overlay holds input until `105`.
- **p5. T-5, the offered subprotocol.** That the server's accept answers `hubtask.v1` while
  `hubtask.generation.*` is offered too, and that browsers send it beside the bearer. Not so: the
  client states its generation in its first message, and the server holds every hand-out until it
  arrives, under the handler's write deadline.
- **p6. T-6, the restart.** Editor, connection and document torn down and built 50 times: no
  listener, socket or awareness state left, the caret back in its block. A leak: fixed before
  anything builds on it.
- **p7. T-7, varuints.** The client's decoder reads a varuint up to 2^53 − 1 exactly. Not so: the
  generation is drawn below 2^31.

*Built*, in `page-restore.md`'s order ("For the ledger", Part 1, steps for `build.md`):
- **p8. Contract:** `live_generation` on `PageChange` and `WhiteboardChange`, `client_build` in
  `x-hubtask-rest-request` and the door generator, `openRealtimeDocument`'s description,
  `realtime.generation_moved` and its words; `make generate`.
- **p9. Migrations 0489 and 0495 and the queries;** `make generate`. Red:
  `test/integration/live_restore_test.go` (new), the repository tests and their cross-tenant
  negatives.
- **p10. Domain:** `Head`, `Stated`, `Admits` (`Known` only with no seed owed), `Cause`,
  `CheckSeed`, `IsEmptyUpdate`. Red: the table tests of
  `core/domain/model/realtime/Document_test.go`.
- **p11. Service:** `Open`, `Since`, `Append`, `Seed`, `Compact`, `Reset` (answering the base),
  `Generation`, the release gate, the page's `Seeder`. Red:
  `core/application/service/realtime/Documents_test.go`.
- **p12. Doors:** `RestorePageVersion`, `DiscardPageDraft` with its lock, `UpdatePage`'s and
  `UpdateWhiteboard`'s rule. Red: the discard race, the save tests and the board's save test
  (`core/application/service/knowledge/History_test.go`, `Drafts_test.go`, `Pages_test.go`;
  `core/application/service/whiteboard/Boards_test.go`).
- **p13. The erasure:** `stripPage` resets. Red: T-PRV
  (`core/application/service/privacy/IntakeLines_test.go`, `test/integration/intake_page_test.go`).
- **p14. The archive:** `RestoredWhole`, the owner's reset in the batch, the import's generation.
  Red: R-1, R-2 and the order tests for a page and a board
  (`core/application/service/backup/Apply_test.go`, `test/integration/restore_merge_live_test.go`
  (new)).
- **p15. Retention** by `based_at`. Red: the retention test.
- **p16. The adapter:** the opening's subprotocol, `103` first (a refused opening too), `c.last` at
  the base, the snapshot sent to a connection at the base, `104` to `106`, the closes, the
  catch-up's head first. Red: `presentation/realtime/Handler_test.go`, the seed's ring, exactly once
  across a drop.
- **p17. The client:** the opening's statement (kept whole states included), `4409`, the seed and
  its wait, a seed never carried across a connection, `106`, no empty answer, kept records with
  their generation. Red: `packages/editor/test/live.test.ts`.
- **p18. The page editor and the board:** the restart, `app.pages.live_moved_lost`, the too-large
  state, saves naming the generation, the starts through the live editor only, the board's teardown
  and its scene read again. Red: `apps/webapp/src/lib/pages/PageEditor.test.ts`,
  `apps/webapp/src/lib/whiteboards/store/BoardStore.test.ts`.
- **p19. Only after p2's third outcome:** 0496 adds the wider snapshot check `NOT VALID`, 0497
  validates it; `MaxSnapshotBytes` and the read limit follow; the narrower check is dropped in the
  release after, as a scheduled contract step. Red: a seed of the measured largest state is stored.
  Without that outcome, 0496 and 0497 stay unused.
- **p20. Documents:** `offline-sync.md` §13, `privacy.md`, `backup-restore.md` §8,
  `versioning-release.md` ("Scheduled contract steps": the next release's first migration raises
  the floor to at least 0489, held by a test in the style of
  `TestTheSlimEntrysContractStepsAreDueOnTime`), the ADR; the use-case sentences of
  `page-restore.md` §7 as the owner decides them, `checked_by`, *Today*, `state`.
- **p21. The walk** `pagehistory`: two writers type, a restore through `hubctl`, both end on the
  restored text and the one with unsaved text is told `app.pages.live_moved_lost`; then a discard;
  then an erasure on a page with an intake line. Then checkpoint 5p1.

**5p2. The page-restore proposal, Part 2: drafts and kept words on the device, and the erasure
count** (R-4), only if the owner releases Part 2 by point 73: after 5p1, in the same branch when the
owner releases both together, else as a step of its own with its own independent review. Its brief
is `page-restore.md` Part 2. Left out, 0498 and 0499 stay unused.

*Tried first* (`page-restore.md` §18):
- **q1. T-6b, the board's mirror.** A 4 MiB scene written into the store every 10 s for ten
  minutes. Under 50 ms a write and no growth: as designed. Above: the board mirrors only the
  objects changed since its last save.
- **q2. T-9, a deleted store opened again.** Whether a mirror write at a teardown after the store
  was deleted recreates it. It does: every mirror and kept-word write first checks that the session
  still stands.
- **q3. T-10, the tab lock.** That the browser's lock named after a tab key is held by a live tab
  and free after it closes, in every supported browser. Not so: a duplicated tab is told apart by a
  load counter kept in session storage and the local store together.

*Built* ("For the ledger", Part 2, steps for `build.md`):
- **q4. The erasure count:** migrations 0498 and 0499; `ImportPage`; the strip raising the count;
  the locator's `Erasures`; `103`, the close reason and the `409` carrying it. Red: the count's
  tests and the overwrite test. Part 2's server pieces read the count only once the floor reaches
  0498.
- **q5. Per-tab kept records** (R-4), the tab key and its lock. Red: the two-tab and
  duplicated-tab tests. Before it: q3.
- **q6. `live_draft`:** the mirror, the banner, its acts, *Kept texts*, leftovers dropped at the
  same generation, the erasure count's deletion of drafts, kept records and kept whole states. Red:
  the draft tests (`apps/webapp/src/lib/data/livedraft.test.ts` (new)). Before it: q1, q2.
- **q7. Removal** with the record, the revoked root, the reads at sign-in, an end of a session
  nobody chose and its words. Red: the removal tests (`packages/sync-engine/test/replica.test.ts`,
  `apps/webapp/src/lib/data/unsentdocs.test.ts`).
- **q8. Documents:** `offline-sync.md` §13 and §9.6, `privacy.md`; the use-case sentences of
  `page-restore.md` §16 as the owner decides them.
- **q9. The walk** `pagehistory` with the drafts: the writer with unsaved text gets the draft
  banner; then checkpoint 5p2.

**5e. The kept live documents** (#1796, #1973), after points 8 and 9 and after 5p1: a kept state
is kept only with a generation a `103` named and states it at opening (`page-restore.md` §3.5,
client step 1). They depend on Part 1 of point 73 and wait while it is deferred. With Part 2, a
kept state also carries the page's erasure count (§12.2): where 5p2 is built in the same branch, 5e
follows it; where it comes later, its step q6 adds the count to kept states. Nothing of the server
changes.
17. **Measured first: the kept-document budget** (point 8). The time to apply a kept state of a
    5,000-note board, about 1.3 MiB, before the first draw, against QS-32's 3 seconds, and the
    browser's storage quota against 32 MiB, in the browsers the support matrix names. The design
    for each outcome: within both, the proposed bound ships (20 documents, 32 MiB, 8 MiB each); an
    apply over the budget lowers the per-document cap to the largest state applied within it; a
    quota below 32 MiB lowers the total to what the quota leaves beside the copy. The description
    names the shipped numbers to the owner.
18. **Kept state**, after point 8 and step 17. Red: `packages/editor/test/live.test.ts` — D-30's
    merge cases for a page and a board; a revocation and a deletion drop it, and the filing's
    removal drops the `live_state` records of a lost hub; eviction by count and bytes; a kept state
    stated at the document's generation merges; one of a moved generation is closed before
    anything is handed out or sent and is deleted unseen; a state is kept only with a generation a
    `103` named.
19. **Writable offline**, after point 9. Red: walks `pageopen` and `notesbase` — a page opened,
    closed and reopened offline takes words that arrive once; a never-opened page shows
    `app.pages.offline_not_kept`; a board likewise in `whiteboardsession`.
20. **Documents:** `offline-sync.md` §13 and the offline column of the capability matrix; the
    catalogue row of the kept documents; the use cases' words as released (UC-DOC-02 check 3,
    UC-DOC-19 check 7, UC-CNV-01 check 9 and *Where it ends*), `checked_by`, *Today*, `state`.

**Checkpoint 5:** after 5a, after 5d, after 5p1, after 5p2 and again at the end of 5e: `make
check`; `pnpm -r` lanes; walks `make e2e SUITES="pageload pagehistory whiteboardsession
whiteboardpeers whiteboardimport"`, after 5p1 with the case of step p21 and after 5p2 with that of
step q9 in `pagehistory`, and at the end of 5e also `pageopen notesbase`; `make gate-upgrade`,
after 5p1 and 5p2 with this release beside the previous one and both gates closed
(`page-restore.md` §3.7, §12.4); the independent review, for 5p2 a review of its own; one CI run.
A part point 73 leaves out has no checkpoint, and without Part 1 the checkpoint of 5e does not run
either.

---

## §6 Stage 6 — The design system, accessibility, the phone, messages and the tour

Released by points 10 and 11 first. The inventory of every screen in scope is captured on `main`
before anything changes.

**6a. Design-system foundation** (each a design-system task; `pnpm --filter
@hubtask/design-system test`; a workbench story)
1. Tokens `text.disabled`, `low`, the label hues. Red: `packages/design-system/test/
   contrast.test.js`; `packages/design-system/test/tokens.test.js` for the formats output;
   `infrastructure/boardfile/Colour_test.go` "every hue has exactly one label". `make tokens`.
2. Quiet unavailable buttons. Red: `packages/design-system/test/conventions.test.js`.
3. Tab wrap in `Dialog`, `Sheet`, `Drawer`. Red: `packages/design-system/test/focus.test.js`; walk
   `dialogtab` (new, `apps/webapp/e2e/dialogtab.test.mjs`).
4. `Dialog`'s late field and low window. Red: a story whose field arrives after 300 ms; a walk at
   720 x 450 with one whole row of cards (`whiteboardnew`).
5. `ProgressBar` silent. Red: the conventions check "no `aria-live`".
6. Menus tell a press from a key; the mark per point 11. Red: a unit test of the pressed flag; a
   story of a checked row.
7. `NavLevel`. Red: a story test — a change while the focus is outside leaves it there.
8. `Toast`'s act below the sentence. Red: a layout walk at 390 (`shell`).
9. `Avatar` unnamed. Red: a story test.
10. `CanvasPane` low. Red: a story at 667 x 375.
11. `ViewBar`'s move menu (point 63) with its unavailable reasons. Red:
    `packages/design-system/test/reorder.test.js`, each move and the first tab fixed.
12. The peek's alignment. Red: `packages/design-system/test/navtree.test.js`, and a walk at 905 —
    rest on a hub's mark, press, the hub opens (`shell`).

**6b. The frame**
13. The announcer. Red: `apps/webapp/src/lib/announce.test.ts` (new), two sentences in one tick both
    present.
14. The message stack. Red: `apps/webapp/src/lib/frame/toasts.test.ts` (four offering messages:
    three shown and one folded at 600 and wider, one shown below); walks at 390 and 1280 with the
    history pane open (`whiteboardsession`, `shell`).
15. The palette. Red: walk `palette` — Tab onto the field leaves the palette closed.
16. The board's opening focus. Red: walk `whiteboardfocus` — sign in with Enter, open a board by
    mouse, no ring.

**6c. The board on small screens**
17. Fits by reach and room (#1986, #2002, #2022). Red: walks at 820 with the import pane, at 1280
    after the customer journey, and a pin at the top left (`whiteboardsession`, `whiteboardtable`).
18. The covered sign at fitted zoom (#1990). Red: `whiteboardsession` at 390.
19. **Measured first** (#1993): D-37's ten taps beside an entry card's key, on a phone. The
    outcomes: a tap that opens the entry gives the key the open mark's rule; none closes #1993 with
    the numbers.
20. The list view stacked (#1995). Red: a walk at 390 (`whiteboardscreen`).
21. The low window (#1969). Red: D-33's walk at 844 x 390 and 667 x 375.
22. The status lozenge (#2019). Red: a case in `packages/whiteboard/test/svg-cover.test.ts` or a new
    `svg-card.test.ts` beside it, and a reader's walk.
23. The card dialog (#1994), the timer bell (#2005), "Undone." (#2007, the walk at
    `whiteboardsession.test.mjs:1634` changed first, on purpose); the removal named (#1985 family).

**6d. Comments**
24. The comments gate (#1979). Red: `whiteboardcards` in a hub without *Comments*.
25. One field with person chips (#1970, client part). Red: `packages/editor/test/markdown.test.ts`;
    the five `whiteboardcards` walks rewritten first.
26. Mentions in entry comments (#1970, entry part), after its brief. The reach check does not
    refuse a mentioned non-reader of a shared hub (settled by reading), so the entry's read check is
    built. Red: `core/application/service/notification/RecordNotifications_test.go` (a named reader
    is told; a named guest, a member of another hub and a requester without `READ` are not; across
    workspaces too); `core/application/service/work/AddComment_test.go`.

**6e. Tours and small items**
27. Seen when shown (#2004). Red: walk `producttour` with a fresh context.
28. The administrator's tour at 1280 (#1981); close if green.
29. Templates in their own section (#2024). The emptied title (#2025): `CreateDialog`'s
    `namePlaceholder` from *Contents*. Red: a walk in `kompassscreens` — the title emptied, the
    field shows "Whiteboard, {day}", the board is made under that name.
30. Reproduce first: #2026, #2027, #1908; a fix and its test only after.

**6f. The view order** (#1811)
31. Contract `position` on `SavedViewUpdate`, `features.saved_view_order`; `make generate`;
    migrations 0491 and 0492; `PlaceSavedViews`; the application; `onreorder` wired; a move offline
    refused with `sync.needs_connection` (saved views do not go through the offline queue). Red:
    `test/integration/saved_view_test.go` (the order; a cross-tenant negative for the update path);
    walk `views` (a drag and the tab's menu; without the key, the local order kept).

**Checkpoint 6:** after 6a, after 6c and at the end: `make check`; `pnpm -r` lanes; walks `make e2e
SUITES="dialogtab whiteboardsession whiteboardcards producttour shell views"`; `make gate-upgrade`
after steps 26 and 31; the independent review, with every screen compared beside its scene; one CI
run. A coherence pass over the inventory closes the stage.

---

## §7 Stage 7 — Search, import and the inventory's speed

#1982 is built in §U.

1. **Measured first** (#1795): the C1 run extended to record each phase's time, the answer's size,
   allocations and the live heap at eight callers and at one; the report in `docs/evidence/`. The
   outcomes: the reads dominate — one read of the inputs in flight per hub (point 70), sharing the
   inputs only, each reader judged in its own time zone; the judgement dominates — 0493's kept
   inputs; neither — nothing is built, and the numbers and the cause go into a `finding` issue.
2. #1983. Red: `infrastructure/boardfile/Memory_test.go` past the doubling for the two shapes.
3. #2013. Red: an imported board file's text whose list mark is split over two runs reads back as a
   list (`infrastructure/boardfile/`).
4. #1984. Red: a table test of the node height for twenty-one drawn letters in bold
   (`core/domain/model/whiteboard/`).
5. #2012. Red: `cmd/hubctl`'s problem test asserting "bytes"; then en and de.
6. #2023. Red: `test/integration/whiteboard_search_words_test.go`'s third case bound at 200 ms; then
   the passage window.
7. #2008, brief first. Contract `shown_under_page_id`; the port method with its cross-tenant test;
   the list and the read fill it. Red: `core/application/service/whiteboard/Boards_test.go` with a
   restricted parent two levels up; `apps/webapp/src/lib/navigation.test.ts` (its assertion of the
   top changes on purpose); walk `kompassscreens`.
8. #1998. Red: walk `kompassscreens` on *Contents* under *Show: Whiteboards* with a board's words.
9. #2000: the sentence in `specification-client.md` §12.4; close.
10. #1795 by step 1's outcome; C1 again; `support-matrix.md:165`. Point 70's flight only if step 1
    shows the reads as the cost; then a single-flight test with two readers in two time zones, each
    with its own judgement.

**Checkpoint 7:** `make check`; walks `make e2e SUITES="whiteboardimport entry kompassscreens"`;
`make gate-upgrade`; the independent review; one CI run.

---

## §8 Stage 8 — Convergence

1. **Corrections that need no owner** (one documentation commit): UC-SYN-07 check 1 *Today*; the
   roadmap's sentences that are false and hold no rule; the website roadmap's "Next" rail;
   `build-plan.md`'s state line (#1946). Proof: `make gate-docs`; the website builds.
2. **After point 7:** the download page, `apps/website/AGENTS.md`, `roadmap.md:105,146`,
   `versioning-release.md:348`, UC-SYN-07 check 2's *Today* and `checked_by`. Red: the site's test
   asserts the page names each file pattern with its checksum, the keys and the no-store sentence,
   and no longer says "being built". With option (d): a data file in the site's content, read at
   build without a request, a unit test of its reader against a fixture, and the release workflow's
   step that opens the pull request writing it after a release.
3. **After point 22:** the milestone renamed on GitHub; the roadmap's phase 4; the website's rail;
   the cut as a pull request of its own.
4. **After point 23 adopts:** a new ADR and the documents; the measurement as a concept of its own.

**Checkpoint 8:** `make gate-docs`; the website's test lane; the independent review.

---

## The close

After stage 8: the concept's coverage row by row; role reviews (architecture, security,
operations); the load runs; every finding fixed; the full local chain once; the local demo for the
owner (`run-concept`, phase 4). The pull request leaves draft only on the owner's word, and it
reaches `main` only when the owner merges it.
