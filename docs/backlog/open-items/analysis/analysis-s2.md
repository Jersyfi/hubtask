# Stage 2 — Files, erasure and privacy: analysis

Read-only analysis at `main` `05ba18b48`. Every statement about today carries the file and line it
was read at. Nothing was run: no test, no query, no build. Where a statement rests on reasoning about
PostgreSQL's locking and not on a reproduction, it says so.

The erasure part takes over the prior draft
a scratch folder outside the repository (README.md,
specification/, mockups.html) where it holds. Its facts T-1 to T-15 were checked again at the lines
below. One part of it is **not** taken over: its "owner's requirements R1–R6" came from the test
extract, not from the owner, and are not cited as requirements here.

---

## 1. Items

| # | Verdict | Size | Structural | Owner |
|---|---|---|---|---|
| #2030 reclaim discards bytes an entry holds | VALID, and wider than stated | 3–4 steps | yes (a changed port) | sees the design (irrecoverable deletion) |
| #1615 refused erasure stays *in progress* | VALID | 4–5 steps | yes (migration, contract) | no (only the use-case wording via the release) |
| #1545 anonymising erasure leaves 2FA, codes, history | VALID, and wider | 1–2 steps | no | yes (what an erasure deletes; §4.1) |
| #1882 earlier text stays in the change log | PARTLY (path wrong; part documented) | 1 step (docs) or 2–3 (scrub) | scrub: yes | yes (retention safeguards) |
| #1515 PITR loses data subject cases | VALID | bigger (≈ CP-06) | yes (new door) | check change via the release |
| #1962 erasure leaves `covered_by` | VALID; the catalogue already says so | 0 (keep) or 2 steps | clear: yes | yes (decision issue) |
| #1903 no pixel bound on pictures | PARTLY (premise "decodes no image" false) | 1 step | port field added | no (no dependency needed) |
| #1904 avatar and desk logo accept video/audio | VALID; code contradicts UC-SVC-05/9 and the message | 1 step | no | no |
| #1956 media link answers on any host | VALID as described | 0–1 step (a sentence) | no | yes (decision issue) |
| #1959 byte route on the API origin | VALID; proposal's documentation already exists | 0 (keep) | route: yes | route: yes (deviates from arc42 §8.4) |
| #1963 reader copies an office file and may edit it | VALID | 2 steps | yes (authorisation) | yes (decision issue; adds to UC-CNV-08) |

### #2030 — the reclaim can discard the bytes of a file something still holds

**True today.**
- The pass is three parts: recount+mark+take in one transaction, bytes outside, journal+rows in a
  second (`core/application/service/media/ReconcileMedia.go:132-168`, `:175-195`, `:203-224`).
- `RecountMediaReferences` is one `UPDATE … FROM (subquery)` over every live row
  (`db/queries/Media.sql:91-123`). It keeps the old `unreferenced_since` by `COALESCE` (`:94`).
- `MarkMediaOrphans` marks `ref_count = 0` rows whose stamp is older than the grace (`Media.sql:135-143`).
- `AdjustMediaRefCount` has no `deleted_at` condition and nobody reads its row count
  (`Media.sql:61-64`; `infrastructure/postgres/MediaRepository.go:179-197`).
- `AttachMedia` checks the file with a plain `Find` before the write (`core/application/service/work/AttachMedia.go:203`, `:269-275`),
  then inserts and adds 1 (`:257-261`).
- `DeleteMedia` marks through `DeleteMediaObjectRow … WHERE ref_count = 0 AND deleted_at IS NULL`
  (`Media.sql:66-70`; `core/application/service/media/DeleteMedia.go:83-101`).
- `TakeMediaOrphans` takes the oldest marked rows first and checks no reference (`Media.sql:148-152`).
- `discard` deletes the bytes before `forget` removes the rows (`ReconcileMedia.go:99-110`); a
  `forget` error returns before `report` (`:103-107`, `:115`), so `MediaReclaimFailed` does not count it.
- `RemoveMediaObjectRows` is `DELETE … WHERE id = ANY($ids)` (`Media.sql:157`).

**The issue's two races hold by reading** (not reproduced):
1. Recount against attach. Whichever takes the media row's lock first, a recount whose snapshot
   predates the attach's commit writes `ref_count = 0` with the old stamp, and the mark in the same
   transaction marks the row; or the recount holds the row, the attach's +1 waits, and the attach
   then adds 1 to a row already marked. The insert's foreign-key check takes `KEY SHARE`, which no
   non-key update blocks.
2. Hand deletion against attach: the `Find` at `AttachMedia.go:270` takes no lock.

**Corrections and additions to the issue's premise** (found here, read in the schema):
- **The consequence differs by reference.** Only `item_attachment` (`db/schema.sql:2560-2563`) and a
  cover (`schema.sql:2324-2325`) are `ON DELETE RESTRICT`, which makes `forget` fail and stalls the
  workspace as the issue says. Boards, templates, pages, inventory files, versions and workspace
  pictures are `ON DELETE CASCADE` (`schema.sql:2335-2336`, `:2380-2381`, `:2445-2446`, `:8588-8589`,
  `:2426-2429`, `:3127-3128`); avatars and desk logos `SET NULL` (`:2545-2551`); a jumble entry's
  attachments are an array without a key (`Media.sql:103`). There the same race **silently deletes
  the bytes and the reference**: nothing fails and nothing is counted.
- **Boards, templates and pages never move the counter.** `AdjustRefCount` is called from avatar,
  branding, desk logo, jumble, cover, attachment, duplicate and inventory paths only
  (`OwnAvatar.go:93`, `WorkspaceBranding.go:278`, `DeskLogo.go:87`, `jumble/Entries.go:176`,
  `SetCover.go:371`, `AttachMedia.go:261`, `DuplicateWorkItem.go:1031`, `cmdb/Files.go:145`). The
  board, template and page placements only insert (`WhiteboardRepository.go:628`,
  `WhiteboardTemplateRepository.go:247`, `PageRepository.go:1219`). So until the next recount a
  file held only by a board or a page has `ref_count = 0`, and `DeleteMedia` (`DeleteMedia.go:83`)
  marks it: its uploader or an administrator can remove a file a board shows, and the cascade then
  takes it off the board. Read in code; not reproduced.
- Only the workspace pictures are guarded by the database (trigger, `schema.sql:3132-3155`).
- Two comments are false: `RemoveMediaObjectRows` says "the bytes follow through the purge job"
  (`Media.sql:155-156`) and `TakeMediaOrphans` says the keys "travel in the job's payload"
  (`Media.sql:146-147`); the bytes go before the rows, in the same pass. Fixed where found.

**Left to do:** the design in §2.1; the two races and the board case reproduced as integration
tests first.

### #1615 — a refused erasure leaves the case in progress with no reason

**True today** (the draft's T-1 to T-7, T-12, T-13, T-15 checked again):
- The worker returns `Perform`'s error to the queue (`presentation/worker/PrivacyRequest.go:51-54`);
  the queue retries, then dead-letters (`presentation/worker/Runner.go:524-583`).
- The erasure refuses inside its transaction before it removes anything: rules and integrations only
  in a full deletion (`core/application/service/privacy/Erasure.go:205-254`), the last owner in every
  erasure that ends the account (`Erasure.go:256-265`).
- The queue already knows a refusal that ends a job without retry (`core/port/queue/Port.go:767-781`;
  `Runner.go:484-498`), and a clean-up at the dead letter (`Port.go:843-862`; `Runner.go:546-553`).
- A case has four states in the domain and the table (`db/schema.sql:3506-3507`), and no column for a
  refusal (`schema.sql:3499-3527`). Open states are named explicitly in SQL, the descriptors and the
  case page (`db/queries/Privacy.sql:45-61`; `schema.sql:3528-3529`; `Requests.go:561-568`;
  `apps/webapp/src/views/PrivacyCaseView.svelte:88`).
- Only the remainder records a refusal, on the kept parts, for rule and last owner, not for
  integrations (`core/application/service/privacy/Remainder.go:127-133`).
- A case being answered offers *Mark it answered* (`PrivacyCaseView.svelte:104-110`).
- A job of a case that is no longer `IN_PROGRESS` is left alone (`Perform.go:59-64`).

**Left to do:** §2.2.

### #1545 — the anonymising erasure leaves the second factor, recovery codes, password history

**True today:**
- `RevokeCredentials` removes access tokens, feeds, devices and passkeys and ends the invitation
  (`infrastructure/postgres/PrivacyRepository.go:610-640`). The issue's line numbers (578-598) moved.
- It runs **before** the plan's kept check, so also for an account a hold keeps (`Erasure.go:267-275`);
  the comment there says a kept account "still signs in" by its password — a person who signs in by
  passkey only cannot. `data-protection.md` §4.1 says credentials go "in every case"
  (`docs/architecture/data-protection.md:208-212`), while UC-PRV-03 check 13 says a hold stops the
  erasure "not its sign-in" (`docs/usecases/privacy/UC-PRV-03-erase-a-person-on-request.md`, check 13).
- After anonymising, `account_mfa`, `account_recovery_code`, `account_password_history`, the
  provider links (`account_identity`), open sessions and app grants (`oauth_grant`) stay (draft T-8,
  T-10; delete statements exist: `db/queries/Session.sql:181`, `:460`, `:472`; `IdentityProvider.sql:288`;
  `Password.sql:45-52` removes only beyond the newest ten).
- The catalogue gives `CASCADE` as the only path (`docs/privacy/data-catalog.md:47`, `:49`).
- PG-2 sweeps only `FULL_DELETE` (issue; `test/privacy/PG2_deletion_test.go:79-110`, not re-read).

**Left to do:** §2.2, "Ending sign-in".

### #1882 — an earlier version of a text stays in the change log

**True today:**
- The issue's path is wrong: the catalogue is `docs/privacy/data-catalog.md`, not `docs/architecture/`.
- The whiteboard row now says a board comment's earlier record keeps its words for the change log's
  period (`data-catalog.md:127`). The `change_log` row says nothing of earlier versions (`:173`).
- `change_log.payload` mirrors the changed fields (`schema.sql:3879-3893`); records are kept for
  `SYNC_LOG`, 90 days (`docs/architecture/data-retention.md:99`).
- No erasure code reads or writes `change_log` (no match in `core/application/service/privacy`,
  `PrivacyRepository.go`, `Privacy.sql`). A full deletion writes the deletion journal and a
  tombstone, not a change record (`Erasure.go:556-562`).
- The cursor tolerates gaps: `ReadChangesAfter` reads `seq > $1`, and a gap is "somebody else's row"
  (`db/queries/Sync.sql:18-30`). So removing a record does not break a device's cursor.

**Left to do:** decide (§4 O-4), then document or scrub.

### #1615/#1545 neighbour, #1515 — a point-in-time recovery loses data subject cases

**True today:**
- §8.5 step 5 re-places holds and re-applies **completed erasures** only
  (`docs/architecture/backup-restore.md:393-470`); its "Step 5's erasures, by hand" reads erasure
  cases completed after the point (`cmd/hubctl/ErasureReapply.go:41-60`; operation
  `reapplyErasures`, `api/openapi.yaml:13854-13887`; `core/application/service/privacy/ReapplyErasures.go`).
- Open cases of any kind, completed restrictions (the account's `RESTRICTED` is rewound too),
  answered access and portability cases, and workspace deletions of the rewound period are neither
  restored nor named as lost in §8.5. `tenant.status` holds `PENDING_DELETION` (`schema.sql:123`).
- UC-BAK-08 check 3 names holds and completed erasures only
  (`docs/usecases/backup/UC-BAK-08-recover-the-whole-installation.md`, check 3).
- Precedents: decisions #1247 and #1262 (holds), CP-06 (erasures).

**Left to do:** §2.3.

### #1962 — an erasure reaches no `covered_by` in a saved scene or its versions

**True today:** the catalogue already states it: the scene and each version name an account in
`covered_by`, "an erasure changes neither, so the erased account's bare identifier stays there,
naming nobody once the account is erased" (`data-catalog.md:127`). The same pattern is accepted for
templates' `created_by`/`updated_by` (`data-catalog.md:129`), and an anonymised account keeps its
identifier wherever it authored (`data-protection.md:56-66`, `ANONYMIZE`). So the issue's
alternative ("keep, and say so in the catalogue") is already in place.

**Left to do:** the owner's answer (§4 O-5). With "keep": close the issue, nothing to build.

### #1903 and #1904 — pictures: pixel bound and media types

**True today:**
- Avatar and desk logo use `drawable` only (`core/domain/model/media/Object.go:277-285`), which
  accepts any inline type, video and audio included (`core/domain/model/media/Delivery.go:38-50`).
  Only the workspace picture narrows to PNG, JPEG, GIF, WebP (`Object.go:287-317`).
- The messages already promise the four types for all three (`locales/en.json:903-905`); UC-SVC-05
  check 9 does for the desk logo (`docs/usecases/servicedesk/UC-SVC-05-ask-the-service-desk-for-help.md:34`);
  the pickers already offer only the four (`apps/webapp/src/lib/profile/PictureField.svelte:88`,
  `apps/webapp/src/lib/servicedesk/DeskLogoPanel.svelte:80`). So #1904 is a defect against a check
  and a message, not a new rule.
- #1903's premise "the server decodes no image anywhere" is false now: `infrastructure/boardfile/Picture.go:9-11`, `:36`
  reads PNG, JPEG, GIF sizes with the standard library. WebP is read nowhere (`Picture.go:33-34`).
- Confirmation reads only the head, through `storage.Guard.Inspect` (`core/port/storage/Port.go:79`;
  `infrastructure/storage/UploadGuard.go:39-50`; `core/application/service/media/ConfirmMediaUpload.go:144-185`).
- The picture usages are one predicate already (`Object.go:84`).
- No pixel bound exists in UC-INS-22 check 2 (`docs/usecases/admin/UC-INS-22-show-the-workspace-under-its-own-name-and-logo.md:33-34`).

**Left to do:** §2.4. No new dependency: WebP's size is in its first 30 bytes (VP8, VP8L, VP8X
headers), a reader of about forty lines.

### #1956 — a media link answers on any workspace's host

**True today:** the token signs purpose, workspace, object and expiry, no host
(`infrastructure/security/MediaToken.go:58-75`, `:114-118`); `security.md:210` lists media tokens
without saying a host is not part of them.

**Left to do:** the owner's answer (§4 O-6). With "keep": one sentence in `security.md` beside `:210`.

### #1959 — a route for a picture's bytes on the API's origin

**True today:** the documentation the issue proposes exists already: `deployment.md:344-346` says the
bucket needs a CORS rule allowing `PUT` **and `GET`** "(a document's first page, a board's pictures in
an export)", and `hubtask storage cors apply` writes both methods (`infrastructure/storage/BucketCORS.go:192-198`).
The health check asks only the `PUT` preflight (`BucketCORS.go:95`), so a bucket with an upload-only
rule of its own passes it while exports name their pictures. `arc42.md` §8.4 says the server never
carries a client's bytes on object storage (`docs/architecture/arc42.md:437-442`).

**Left to do:** the owner's answer (§4 O-7). With "keep": close; nothing to build. The `GET` probe is
not built (nobody has shown such a bucket; `apply` writes both methods).

### #1963 — a reader who copies an office file onto a board may edit it

**True today:**
- `AttachWhiteboardMedia` places an object a board the placer may read holds
  (`core/application/service/whiteboard/Files.go:66-95`); it copies an office file only when a
  template holds it (`Files.go:101-110`).
- `WopiHost.mayWrite` says yes when the person writes any holder's hub (`core/application/service/media/Wopi.go:414-442`).
- D-42 closed it for templates only (`docs/backlog/whiteboard/decisions.md:3959-4040`, *Open*).
- The response already carries `placed_media_id` (`api/openapi.yaml:47325-47331`). The client honours
  it only when putting a template (`apps/webapp/src/lib/data/whiteboards.ts:139-156`); a paste, a copy
  to a new board and an import use `placeCarried`, which ignores it
  (`whiteboards.ts:127-131`; `Stage.svelte:640`; `BoardStore.svelte.ts:2623`; `ContentsView.svelte:305`).

**Left to do:** §2.5, after the owner's answer.

---

## 2. The designs

### 2.1 One reference rule for files (#2030)

**Cause.** A reference is written without holding the object, and the reclaim acts on a reference
count it can overwrite. One rule serves both races and the board case:

**A placement claims the object.** Every write that adds a reference runs, in its own transaction,
a guarded claim on the object's row:

```sql
-- name: ClaimMediaObject :execrows
UPDATE media_object SET ref_count = ref_count + 1, unreferenced_since = NULL
WHERE id = sqlc.arg('id')::uuid AND deleted_at IS NULL;
```

Zero rows answer `media.not_found` (the code `Object.Attachable` gives a marked object, `Object.go:254-256`)
and the transaction rolls back. Why it closes the races (reasoning about READ COMMITTED, to be proven
by the tests below):
- Mark first: the claim waits on the row, re-reads it, finds `deleted_at` set, refuses. Nothing is
  attached to a marked file.
- Claim first: the recount waits, then writes its stale count but `COALESCE(NULL, now)` — a fresh
  stamp — so the mark's grace (`now − 1 h`) does not reach it; the next recount sees the reference.
- Hand deletion: `DeleteMediaObjectRow`'s `ref_count = 0` is re-checked on the claimed row and fails,
  answering `media.still_referenced` as today (`DeleteMedia.go:89-96`).

Where: `AdjustRefCount(+1)` becomes the claim for the eight callers above (the repository returns
`media.not_found` on zero rows for a positive delta; a negative delta stays as it is). Boards, templates
and pages gain the claim through the media port they already hold (the whiteboard `Studio.Media` port,
`Files.go:24-38`; the knowledge context's media port at `knowledge/Media.go:105`), called beside
`Boards.AttachMedia`, `Templates.AttachMedia` and `Pages.AttachMedia` at the eight call sites listed
in §1. Removals on boards and pages do not move the counter: the recount is authoritative and corrects it.

**The reclaim holds to what nothing references.**
- `TakeMediaOrphans` leaves out a marked row any reference table still names (the eleven sources of
  the recount, `Media.sql:99-119`), so `discard` never deletes the bytes of a held file and `forget`
  never meets the restricting key. The indexes exist (`item_attachment_media_idx`, `schema.sql:2564`;
  `wi_cover_media_idx`, `:1442`; the others' `*_object_idx`).
- A marked row something still references is **revived** in the plan's transaction:
  `deleted_at = NULL` (the recount then sets its count). Counted and logged with its identifier only.
  This changes the sentence "marking cannot be undone" (`data-protection.md` §5, media reconciliation,
  step 1) — open point O-1.
- A `forget` error is reported (`MediaReclaimFailed` with the batch's size) before it returns.
- Order kept: bytes before rows (`ReconcileMedia.go:170-174` gives the reason, and it holds).

**Data.** No migration. Query changes only.
**Contract.** None: the same refusals with existing codes.
**Ports.** `media` repository port gains `Claim` (or `AdjustRefCount` changes its promise); the
whiteboard and knowledge ports that carry media gain it. Structural (a changed port): brief needed.
**Authorisation.** Unchanged; the claim is bookkeeping in the transaction that was already authorised.
**Rolling update.** An old server's attach does not claim; the new reclaim's take-and-revive covers its
writes. An old reclaim beside a new attach: the claim still refuses a marked row; the old reclaim can
still stall on an old race until the last old pod goes.
**Audit, privacy.** No new entry. `data-protection.md` §5 media reconciliation: the claim and the
revive described; UC-MED-03 *Goal* becomes true.
**Budgets.** One indexed `UPDATE` per placement; the take's `NOT EXISTS` over eleven indexed tables per
marked row, at most `BatchSize` (100) rows. The recount already scans all live rows; unchanged.

### 2.2 An erasure that says what happened (#1615, #1545)

Taken over from the draft, verified as in §1, with two changes: no "R" requirements, and the hold
question (draft O-1) is the owner's (§4 O-2).

**States.** `BLOCKED` added (*Waiting for you*), open: `RECEIVED → IN_PROGRESS | REJECTED`;
`IN_PROGRESS → COMPLETED | REJECTED | BLOCKED` (job only); `BLOCKED → IN_PROGRESS` (*Start again*,
`DELETE_CONTAINER`) `| REJECTED`. `Closed()` unchanged, so `Overdue` and the extension treat it as open.
*Mark it answered* is not offered on a waiting case.

**Reasons** (code + counts, rule 8): `privacy.erasure_blocked_by_rule`,
`privacy.erasure_blocked_by_integration`, `memberships.last_owner`, and a new
`privacy.erasure_gave_up` (attempts) set through the queue's dead-letter clean-up (`queue.Releaser`;
its port comment, "a handler that holds a lock outside the job table", `Port.go:843`, widens to say so).

**Job.** A refusal: the case is blocked in its own transaction with `dsr.blocked`, and the worker
returns `queue.Result{Refusal}` — no retry, no dead letter. Any other error: retried as today. The
remainder also catches the integration refusal (`Remainder.go:129`).

**Ending sign-in.** A new step inside the erasure's transaction, after the refusals, only for an
account anonymised or deleted: `account_mfa`, `account_recovery_code`, every
`account_password_history` row (new statement), `account_identity`, sessions revoked, `oauth_grant`
revoked (new statement unless one exists), passkeys and access tokens. Counts in `dsr.erased`.
`RevokeCredentials` keeps feeds, devices and the invitation. What a kept account keeps is O-2.

**Data** (migration, next free number; 0476 at `05ba18b48`, last is `0475_whiteboard_background_color.sql`):

```sql
ALTER TABLE data_subject_request
  ADD COLUMN refusal_code text, ADD COLUMN refusal_params jsonb, ADD COLUMN refused_at timestamptz;
ALTER TABLE data_subject_request
  ADD CONSTRAINT dsr_refusal_whole_check CHECK (num_nulls(refusal_code, refusal_params, refused_at) IN (0, 3)),
  ADD CONSTRAINT dsr_refusal_state_check CHECK (refusal_code IS NULL OR status IN ('BLOCKED','REJECTED'));
ALTER TABLE data_subject_request DROP CONSTRAINT data_subject_request_status_check,
  ADD CONSTRAINT data_subject_request_status_check
    CHECK (status IN ('RECEIVED','IN_PROGRESS','BLOCKED','COMPLETED','REJECTED'));
CREATE INDEX dsr_open_v2_idx ON data_subject_request (tenant_id, status, due_at)
  WHERE status IN ('RECEIVED','IN_PROGRESS','BLOCKED');
DROP INDEX dsr_open_idx;
```

Safe on a rolling update: only additions; an old server never writes the new columns or `BLOCKED`;
its reads pass the state as text; its `PATCH` from `BLOCKED` is refused by `CanMoveTo` with
`privacy.transition_refused`; its extension matches no row; its list and alert count miss a waiting
case until it is replaced (O-3). The draft's `NOT VALID` + `VALIDATE` in one migration gains nothing
inside one transaction and is dropped; the table holds a few rows per workspace. The constraint name
`data_subject_request_status_check` is PostgreSQL's default for the inline check at `schema.sql:3507`
— confirm it in `schema.sql`'s constraint list at build time (not checked).

Queries: `BlockDataSubjectRequest` new; `ListDataSubjectRequests` default, `OverdueRequestCount`,
`ExtendDataSubjectRequest` (`Privacy.sql:45-102`) admit `BLOCKED`; `statusKnown` and the two
descriptors' enums (`Requests.go:561-568`, `:741-745`, `:816-819`).

**Contract** (nothing renamed or removed): `DataSubjectRequestStatus` gains `BLOCKED`;
`DataSubjectRequest.refusal` optional (`code`, `params`, `at`); `status=BLOCKED` from a client is
refused `privacy.transition_refused`. An older generated client (an older `hubctl`) meets an unknown
enum value; the web app and `hubctl` ship in the same release.

**Authorisation** (rule 2, application layer, unchanged): list and reason `MANAGE_MEMBERS`; start and
start again `DELETE_CONTAINER`; auditor none (reads `dsr.blocked` in the trail).

**Audit.** `dsr.blocked` (warning, code and counts, `audit.Open`); `dsr.erased` gains six counts;
`dsr.started` again on *Start again*. No name or address (rule 10); pseudonyms untouched.

**Privacy catalogue.** Rows `data-catalog.md:47`, `:48`, `:49`, `:51`, `:58`, `:60`, `:63` gain "removed
(revoked) by an erasure in either mode", with O-2's answer for a kept account; a new row for the
case's reason (`NON_PERSONAL`). `data-protection.md` §4 names five states; §4.1 per O-2.

**Clients** (web app; cases are online only, `apps/webapp/src/lib/data/privacy.svelte.ts:117`, `:165-166`):
`privacy.ts` (`refusalPhrase`, the integration line in `keptPhrase`), `privacy/words.svelte.ts`
(`statusTone('BLOCKED') = warning`), `PrivacyView.svelte` (reason line, *State* filter),
`PrivacyCaseView.svelte` (`isOpenCase` with `BLOCKED`, banner, *Start again* or the owner-only
sentence), `ConfirmEraseDialog.svelte` (sentences). Locale keys as the draft's `specification/contract.md` §3
(`app.privacy.status_blocked`, `blocked_rule`, `blocked_integration`, `blocked_owner`, `blocked_gave_up`,
`blocked_since`, `restart`, `restart_owner_only`, `kept_waits_integration`, `chip_state`, and the two
changed confirmations), English and German.

**Budgets.** Eight indexed statements more per erased account; one small-table migration.

### 2.3 Cases come back after a point-in-time recovery (#1515)

**Shape of CP-06, one level wider.** A new step in §8.5 step 5, between the holds and the erasures:

1. `hubctl admin tenant replace-cases <workspace> --recovery-point <t> --from-cluster <dsn>` reads,
   from the temporary cluster, every `data_subject_request` of the workspace received after the point
   or whose state changed after it (`received_at`, `completed_at`, and the trail's `dsr.*` entries for
   a move without a moment of its own), with `erasure_kept` rows, read only, under the workspace's scope.
2. A new operation `POST /admin/tenants/{tenantId}:replace-cases` (`admin:tenants`, no step-up — it
   deletes nothing) writes each case again with its own identifier, state, deadline and extension:
   (Decided 2026-12-20: `replaceCases` demands a fresh step-up, as `reapplyErasures` does.)
   - a case the recovered workspace lacks: inserted as it was;
   - a case it holds in an earlier state: moved to the later one;
   - a completed `RESTRICTION`: the account is set `RESTRICTED` again if it is `ACTIVE`
     (`data-protection.md:96-105` rules apply), else reported;
   - an `IN_PROGRESS` access or portability case: written `IN_PROGRESS` and its job queued again
     (dedupe `dsr:<id>`); an `IN_PROGRESS` erasure: written `IN_PROGRESS`, its job queued after the
     holds — or left to `reapply-erasures` when it completed;
   - outcomes per case: `REPLACED`, `ALREADY_PRESENT`, `ADVANCED`, `RESTRICTION_REAPPLIED`,
     `SUBJECT_ABSENT`, `CASE_MISMATCH` (as `reapplyErasures`' outcomes, `backup-restore.md` table).
   - One trail entry per case, `dsr.case_replaced`, code and identifiers only.
3. **Workspace deletions** are reported, not redone: `hubctl` compares `tenant.status` and the tenant
   list of the temporary cluster with the recovered one and prints each workspace requested for
   deletion, or gone, after the point; the operator requests again (installation level, the
   operator's own `workspace` commands).

**Data.** No migration (the insert names existing columns; the reason columns of §2.2 included when
both land in this concept — build §2.2 first).
**Contract.** One operation, two schemas (`CaseReplaceRequest`, `CaseReplaceResult`), additive.
**Authorisation.** `admin:tenants` in the application service, as `reapplyErasures`.
**Rolling update.** None of it runs during an update; the procedure runs with traffic closed.
**Documents.** `backup-restore.md` §8.5 step 5 and a section "Step 5's cases, by hand";
`data-protection.md` §5 the bullet on point-in-time restore; UC-BAK-08 check 3 (§3).
**Budgets.** Cases are a few per workspace; batch 1000 as `reapplyBatch` (`ErasureReapply.go:24`).

### 2.4 One picture rule (#1903, #1904)

- `Portrayable` and `Emblem` take the workspace's raster list (`Object.go:287-301`) as
  `WorkspaceLogo` does: one function `drawablePicture` for the three picture usages (`Object.go:84`).
- `storage.Inspection` gains `Width` and `Height` (zero where not read); `UploadGuard.Inspect` reads
  them for PNG, JPEG, GIF with `image.DecodeConfig` (standard library; rule 1 forbids third-party
  only, and this is `infrastructure/`) and for WebP by a header reader of its own. For a picture usage
  confirmation reads until the size is known, bounded by the 5 MB the usage allows.
- A picture over the bound is refused at confirmation with a new code `media.picture_too_large`
  (params `max_side`, `max_pixels`), English and German.
- Bound: at most 10,000 pixels a side and 50 million pixels (O-8; a 48-megapixel phone photo passes,
  a "bomb" declaring 100,000 × 100,000 does not).
- Already stored video or audio avatars and logos: not touched (nobody has shown one exists; the
  check is at setting time). The count is in "Not checked".
- No migration, no contract change beyond the new code in the problem list; the clients render it
  through `renderProblem` (existing).

### 2.5 A placed office file the placer cannot edit becomes the board's own copy (#1963, if O-9 = 1)

In `AttachWhiteboardMedia`, after the read check (`Files.go:86-95`): when the placer did not upload
the file, no template holds it, it is an office file (`media.IsOfficeFile`), and `Studio.mayWrite`
(`Studio.go:229-234`) answers no for every holder board's hub, the board gets a copy through
`Studio.copyOffice` (`Studio.go:116-120`) and `placed_media_id` names it — the D-42 path. Pictures
stay shared. No migration, no contract shape change (the field exists; its description widens). The
client's `placeCarried` adopts `placeTemplateFiles`' rewriting so the objects name the copy
(`whiteboards.ts:127-156`). An older client keeps naming the original: its object draws the original
as long as the placer may read it elsewhere, and the next save does not place it (save places the
saver's own only, UC-CNV-08 check 8). Storage: a copy counts against the ceiling; a full workspace
refuses the placing with the ceiling's existing code.

---

## 3. Use cases

| Item | Use case and check | Effect |
|---|---|---|
| #2030 | UC-MED-03 *Goal* ("without a file ever vanishing from an entry that still shows it"), checks 2, 3, 7 | made true; checks 2 and 3 proven against races. No wording change |
| #2030 | UC-MED-01 checks 5, 8 | touched (attach refused for a marked file with the existing code) |
| #2030 | UC-CNV-08 checks 2, 8; UC-MED-06 check 6 | touched (a board's file is no longer removable by hand while held) |
| #1615 | UC-PRV-03 checks 5, 14; UC-PRV-01 checks 3, 4, 5, 9 | made true / extended |
| #1545 | UC-PRV-03 checks 3, 9, 13 | made true |
| #1515 | UC-BAK-08 check 3 | extended |
| #1903/#1904 | UC-INS-22 check 2; UC-SVC-05 check 9 | UC-SVC-05/9 made true; UC-INS-22/2 extended |
| #1963 | UC-CNV-08 check 2; UC-MED-06 check 2 | UC-CNV-08 extended |

**Changes to *How to check*, word for word — each needs the owner's decision (through the concept's
release, or the named decision issue):**

- UC-PRV-03 check 3, after "their sessions and tokens are ended": "; nothing they signed in with is
  left — no earlier password, second factor, recovery code, passkey, single-sign-on link or app they
  allowed;"
- UC-PRV-03 check 5: "*Delete in full* for a person who still runs automation rules is refused with
  `privacy.erasure_blocked_by_rule`, naming what to do first; the case waits with that reason, nothing
  is erased, and the owner starts it again on the same case."
- UC-PRV-03 check 14, appended: "; the case waits with that reason."
- UC-PRV-03 new check 15: "An erasure that failed until the system stopped trying waits with that
  reason; it is not shown as being answered and cannot be marked answered."
- UC-PRV-03 check 13 — only if O-2 is answered "keep sign-in": appended "the account keeps its
  password and passkeys."
- UC-PRV-01 check 3: the moves gain "in progress → waiting (by the job only), waiting → in progress or
  rejected". Checks 4, 5, 9: "a waiting case counts as open".
- UC-BAK-08 check 3: "Before traffic is admitted after a point-in-time recovery, the legal holds placed
  after the restore point are placed again, then the data subject cases of the rewound period are
  written again in their latest state — a completed restriction restricts the account again —, and
  then the erasures completed after it are re-applied; a workspace whose deletion was requested in the
  rewound period is named to the operator; a hold released after the restore point stays in force
  until its owner releases it again."
- UC-INS-22 check 2: "A file that is not a PNG, JPEG, GIF or WebP image - an SVG included -, that is
  larger than 5 MB, or that is wider or higher than 10,000 pixels or larger than 50 million pixels, is
  refused with a stated reason, and the workspace's pictures stay as they were."
- UC-CNV-08 check 2, appended (decision #1963): "An office file placed from a board whose hub the
  placer may only read becomes the board's own copy; an edit of it reaches no other board."

`data-protection.md` §4 (states), §4.1 (O-2), §5 (media reconciliation, O-1; point-in-time recovery)
change with them; they are subject documents, not use cases.

---

## 4. Open points

Searched first: closed `decision` issues (#1478, #1607, #1262, #1247, #1234 — none answers these),
`docs/backlog/whiteboard/decisions.md` D-42, D-43, the use cases above, `data-protection.md`.

| # | Question | Whose | Options | Recommendation and reason | Urgency |
|---|---|---|---|---|---|
| O-1 | #2030: a marked file something still references — revive it, or keep it marked and report it? | Owner: irrecoverable deletion; also changes `data-protection.md` §5's "marking cannot be undone" | (1) revive in the pass, count it; (2) keep marked, skip it, count it for an operator | **(1).** The reference proves the file is wanted; no journal entry exists for it (forget rolled back), and the bytes are kept until nothing references it. (2) leaves an entry showing a file nobody can open. | **Urgent**: the most serious finding; the design should be seen before stage 2 is built |
| O-2 | #1545: under a legal hold, do passkeys (and access tokens) stay? Today they go, against UC-PRV-03 check 13 | Owner: deviation from `data-protection.md` §4.1, a subject document rule | (1) passkeys stay, tokens, feeds, devices go; (2) passkeys and tokens stay (the draft); (3) keep §4.1, change check 13 | **(1).** Check 13 promises sign-in to a kept account; a passkey is a way to sign in, a token is a machine's credential §4.1 rightly removes. | Before stage 2's erasure step |
| O-3 | #1615: during the rollout an old server neither lists nor refuses or extends a waiting case. Accept? | Orchestrator | (1) accept; (2) ship the state one release before the job uses it | **(1).** Old servers refuse by name and change nothing; the window is the rollout. | Low |
| O-4 | #1882: earlier texts in the change log | Owner: retention safeguards | (1) document: catalogue and `data-retention.md` say an earlier version stays for `SYNC_LOG`; (2) (1) and, on any `DELETE` record of a text-carrying entity, remove that entity's earlier records (cursor tolerates gaps, `Sync.sql:21-25`); (3) (1) and an erasure removes the records of what it deletes | **(2).** It covers a taken-back comment and a full deletion with one rule and no protocol change. Erasure writes no change record today (`Erasure.go:556-562`), so (3) alone would need one first. | Can wait; documentation part (1) is built regardless |
| O-5 | #1962: does an erasure clear `covered_by`? | Owner (decision issue; retention safeguards) | (1) clear it (scene and versions jsonb, live document); (2) keep, as the catalogue already says | **(2).** It is a bare identifier like every anonymised authorship and a template's `created_by`; clearing it changes what private mode covers. | Can wait |
| O-6 | #1956: is a workspace's host a boundary for media links? | Owner (decision issue, security) | (1) keep; (2) sign the host; (3) refuse where the host names another workspace | **(1)**, one sentence in `security.md` beside `:210`. The link opens only what it was minted for. | Can wait |
| O-7 | #1959: a byte route on the API origin? | Owner for (2): deviates from `arc42.md` §8.4 and is a new door | (1) keep (documentation exists, `deployment.md:344-346`); (2) the route | **(1)**; close the issue. | Can wait |
| O-8 | #1903: the pixel bound | Orchestrator (no dependency); the wording of UC-INS-22/2 goes through the release | 4096 a side; 10,000 a side and 50 MP; pixels only | **10,000 a side and 50 MP**: phone photos pass, bombs do not. | Low |
| O-9 | #1963: a placed office file the placer may only read | Owner (decision issue; adds to UC-CNV-08 check 2; authorisation) | (1) the board's own copy; (2) keep; (3) refuse placing | **(1)**, as D-42; the field and the copy path exist. | Can wait; build only after the answer |
| O-10 | #1515: build the case replacement, or accept and document the loss in §8.5? | Owner only for accepting (a rule change in §8.5); building extends UC-BAK-08/3 through the release | (1) build §2.3; (2) document the loss | **(1)**: a restriction that silently stops holding breaks P-03. | Can wait; largest item of the stage |

---

## 5. The build

Inside out, contract first, each step's test seen red first. Checkpoints after steps 4, 9 and 13
(independent review, `make check`, `make gate-upgrade`).

1. **#2030 red tests.** `test/integration/media_reconcile_race_test.go`: (a) plain-SQL state of a
   marked object with an `item_attachment` row — the pass today fails and stops (shows the stall);
   (b) the same with a `whiteboard_media` row — today bytes and row go; (c) `DeleteMedia` of a file
   only a board holds — today marked; (d) two transactions, recount and attach, interleaved with
   advisory-lock barriers — today marked; (e) `DeleteMedia` against `AttachMedia` the same way.
2. **#2030 claim.** `ClaimMediaObject` query; `AdjustRefCount(+1)` refuses a marked row; the claim on
   the board, template and page paths through the media ports. Tests 1(c)–(e) green;
   `MediaRepository_test` cross-tenant negative for the claim.
3. **#2030 reclaim.** Take leaves out referenced rows; revive (per O-1); `forget` error reported.
   Tests 1(a)–(b) green; `ReconcileMedia_test`: a failing `forget` counts.
4. **#2030 documents.** `data-protection.md` §5; the two false comments (`Media.sql:146-147`, `:155-156`);
   UC-MED-03 `checked_by`.
5. **#1615/#1545 migration and queries** (§2.2), `make generate`. `test/migrations`: `BLOCKED` admitted,
   a reason without a moment refused, the old open-state queries still answer.
6. **Domain.** `BLOCKED`, `Refusal`, `Block`, `Start` and `Reject` from `BLOCKED`, `CodeErasureGaveUp`.
   `Request_test.go`: table of every state pair.
7. **Job.** Performer blocks on the three refusals; worker returns `Result.Refusal`; `Release` blocks
   with `privacy.erasure_gave_up`. `Perform_test.go`, `PrivacyRequest_test.go`, `Runner_test.go`.
8. **Ending sign-in.** New statements; `EndSignIn`; `RevokeCredentials` narrowed per O-2.
   `PrivacyRepository_test.go` (rows gone; second tenant untouched); `Erasure_test.go` (a kept account
   signs in by password and passkey; a refused erasure leaves every row; six counts);
   `PG2_deletion_test.go` sweeps `ANONYMIZE` too, its seed gaining a factor, codes, history, a link, a
   session, a grant.
9. **Contract and doors.** `api/openapi.yaml` (`BLOCKED`, `refusal`), `make generate`, descriptors,
   start again, the remainder's integration refusal. REST test: `refusal` exactly on a waiting case;
   member, guest, auditor refused the list; `status=BLOCKED` from a client refused.
10. **Web app.** Components of §2.2; `privacy.test.ts`; e2e `apps/webapp/e2e/privacy.test.mjs` (a full
    deletion of a rule runner waits, owner starts again; administrator sees no button; gave-up with
    one attempt).
11. **Pictures.** `Inspection.Width/Height`, WebP reader (`UploadGuard_test.go`: a VP8, VP8L, VP8X
    header each; a PNG declaring 100,000 × 100,000 refused), `drawablePicture`
    (`Object_test.go`: `video/mp4` refused for avatar and desk logo — red today), the new code's
    locale keys; `make gate-architecture`.
12. **#1515.** Contract (`replaceCases`), `make generate`; service `ReplaceCases`
    (`ReplaceCases_test.go`: each outcome; a restriction re-applied; a case of another workspace
    refused); `hubctl` reader (`ReplaceCases_test.go` with a fake reader, as `ErasureReapply`'s tests);
    Testcontainers test reading a second database as the temporary cluster; `backup-restore.md` §8.5.
13. **#1963** (after O-9 = 1). `Templates_test.go`-style test: a reader of hub P places P's office file
    on a board of hub Q — today the original is placed and editable (red), then a copy is placed and
    the original stays refused `media.edit_forbidden`; `whiteboards.test.ts`: `placeCarried` rewrites
    to `placed_media_id`.
14. **Documents and use cases.** §3's changes as released; catalogue rows; `data-protection.md` §4,
    §4.1; #1882's documentation (and step for O-4 (2): `Sync.sql` statement removing earlier records on
    a `DELETE`, test that a device behind the cursor pulls only the `DELETE`); `security.md` sentence
    (O-6); `make gate-docs`.

**Not built, because nothing shows the case:** a `GET` preflight in the CORS health check (#1959); a
clean-up of already stored video avatars or logos (#1904); a byte route (#1959); clearing
`covered_by` (#1962, unless O-5 = 1); host-bound media tokens (#1956); retry of a refused remainder by
the owner (it retries itself).

---

## 6. Screens

| Screen | Component today | States to draw | What changes |
|---|---|---|---|
| Privacy case list | `apps/webapp/src/views/PrivacyView.svelte` | full with a waiting case; empty ("Nothing is open."); refused (member, auditor); offline (today's failure note); desktop and 390×844 | state *Waiting for you* with icon; reason line under the person; *State* filter |
| Privacy case, owner | `apps/webapp/src/views/PrivacyCaseView.svelte` | one per reason (rule, integration, last owner, gave up); offline | warning banner, *Start again*, no *Mark it answered* |
| Privacy case, administrator | same | waiting | banner with "Only an owner can start it again."; no button |
| Start again | `apps/webapp/src/lib/privacy/ConfirmEraseDialog.svelte` | confirm; refused at once (last owner); offline ("Starting needs a connection.") | changed sentences naming second factor, codes, sign-in links |
| A remainder's waiting line | `apps/webapp/src/lib/data/privacy.ts:112-118` | integration refusal | new sentence |
| Trail entry *Erasure stopped* | the audit view (existing rendering of entries) | entry with code and counts | new action label |
| Own picture | `apps/webapp/src/lib/profile/PictureField.svelte` | refused (type, pixels) | message for `media.picture_too_large` |
| Desk logo | `apps/webapp/src/lib/servicedesk/DeskLogoPanel.svelte` | refused | same |
| Workspace pictures | `apps/webapp/src/lib/workspace/BrandingPicture.svelte` | refused | same |
| Placing a file on a board | `apps/webapp/src/lib/whiteboards/stage/Stage.svelte:640` | placed as a copy; storage full | the object names the copy; no new words |

The privacy scenes are drawn in the draft's `mockups.html` (scenes A–E). The pictures' refusal uses
the existing problem rendering; no mockup needed beyond one refused state per picker. #2030, #1515,
#1882 have no screen (attach refusal uses the existing `media.not_found` text).

---

## 7. Not checked

- No race reproduced; §2.1's argument about READ COMMITTED, row locks and the recount's re-check is
  reasoning, to be proven by step 1's tests.
- Whether an installation already holds a marked row an entry still references (the stall), or a
  video avatar or logo (#1904). A count query on the owner's installation would tell.
- The PostgreSQL name of the inline status check on `data_subject_request` (`schema.sql:3507`).
- Whether a `oauth_grant` revoke statement exists already (draft says new unless one exists).
- PG-2's lines (`PG2_deletion_test.go:79-110`) and the draft's `Session.sql`/`Password.sql` line
  numbers were not re-read.
- Whether pages share #1963's gap (a page placing a file another page holds): `knowledge/Media.go:231`
  not read.
- Whether a `comment` entity's records reach devices through `change_log` today (one `Entity: "comment"`
  in `core/application`, not followed).
- Whether the hard delete of a workspace in the rewound period can be told from the temporary
  cluster's `tenant` table alone (#1515, step 3).
- The draft's mockups were not opened in a browser.
