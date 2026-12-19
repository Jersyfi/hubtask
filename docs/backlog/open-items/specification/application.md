# Open items — the application

The server side of the concept [Open items](../README.md): the domain types and their rules, the
use cases that are new or change, the ports, how each gate and each authorisation resolves, what
runs in which transaction, the clock, random and id ports, the background jobs, and the findings
in today's code that each stage corrects. Every name and number comes from the ledger,
[`README.md`](./README.md); the steps and their proofs are in [`build.md`](./build.md).

Everything below was read on `main` at `05ba18b48`. A line marked *unknown* was not read or not
run; its step settles it first.

## How every stage holds the rules

- **Rule 2.** Every decision whether an actor may act is taken in `core/application`, by the
  use case's authoriser call or by the service it asks (`Authorizer.Authorize`, `authorizeWrite`,
  the catalogue's handler). An adapter authenticates, relays and refuses by admission control; it
  never answers "may". Where this file names an adapter, it names what the adapter passes on.
- **Rule 3.** Every new query runs inside `UnitOfWork.Within(ctx, actor.PersistenceScope(), …)`,
  which sets `app.tenant_id`. The reader of the temporary cluster (§2) reads under the workspace's
  scope. The one exception is the trail's definer functions: the two drop functions with owner's
  point 3's option B, and the move of a month with point 48's option (1) or (2), whatever point 3
  chooses (§3). They are the first code that sets `app.tenant_id` itself, against the rule-3
  gate's premise that the wrapper is the only place that does
  (`test/architecture/layers_test.go:159-161`, ADR-0010). Their bound is in `data.md` §3.3.
- **Rule 4.** Time comes from the `Clock` port, identifiers from `IDGenerator`, chance from
  `RandomSource`. Each stage names where a new rule needs one.
- **Rule 5.** No new concurrency is needed except the single flight of §7, which runs through
  `core/shared/concurrency.SafeGo` where it starts work of its own.
- **Rule 8.** Every refusal is a code with parameters; the words are in `contract.md` and
  `clients.md`.
- **Rule 10.** No new log line, metric label or audit field carries a title, a note, a comment, a
  name or an address. `security-performance.md` names what each stage logs.

---

## §1 Stage 1 — Supply chain and CI

### Domain: the view query (#1825)

Today, in `core/domain/model/view`:
- A quoted text holding one backslash reads as the free-word piece `phrase("\")`
  (`Query.go:423,432,438`); `freeWord` lets it through (`Query.go:1165-1169`); `FormatQuery` writes
  it raw; `lexQuery` then reads `\"` as an escaped quote (`Query.go:180-184`), so the written query
  is unclosed and refused `query.line_malformed`.
- `FormatLine` (`Line.go:469`) can write a line longer than `MaxLineLength`, 4000
  (`Line.go:22,32`), which reading then refuses.
- `FormatQuery` has one caller that reaches a person: the query from words,
  `core/application/service/work/AskQuery.go:171`. `FormatLine` has no caller outside tests.

Target:
- One helper doubles every backslash of a phrase piece where `freeWord` admits a phrase and where
  `FormatQuery` joins the pieces. The lexer reads `\\` as `\`, so `phrase()` gives the same piece
  back.
- `FormatLine` answers `ok = false` when what it would write is longer than `MaxLineLength`, as its
  own contract says (`Line.go:466-468`). The fuzz property becomes "written back, or longer than
  the bound when written"; the change is on purpose and named in the description.

No port, no use case and no authorisation change. No clock, random or id.

### The adapter of the stage (#1762)

The refused-bearer memory is admission control in `presentation/rest` and decides no
authorisation (rule 2). Its defence and tests are in `security-performance.md` §1. #1957 changes
nothing in this concept: its planned defence is withdrawn, and owner's point 37 decides
(`security-performance.md` §1). Two facts of today the application side must keep:
- `AuthenticateToken.Execute` is a read-write transaction with the token lookup, the account, the
  workspace's state and the host check (`core/application/service/identity/AuthenticateToken.go:
  118-175`). It stays exactly as it is: the fix moves a repeated refusal in front of it, it adds
  no cache of its answer.
- `rest.TenantShedding` stands behind `rest.Authenticated` (`cmd/server/main.go:4930-4946`), while
  `LoadShed.go:65-67` says a refusal must cost nothing. The refused-bearer memory is held by the
  composition root and written by `TenantShedding`; the first-stage `Shedding` reads it.

The memory's expiry needs a time source. It lives in `presentation/`, where rule 4 does not reach;
it takes the server's clock as a constructor argument anyway, so its test sets the time.

### Findings the stage corrects

- `core/domain/model/view/Query.go:180-184,423-438,1165-1169` — a phrase with a backslash does not
  read back.
- `core/domain/model/view/Line.go:469` — `FormatLine` writes a line the reader refuses.
- `cmd/server/main.go:4930-4946` against `presentation/rest/LoadShed.go:65-67` — a refusal behind
  authentication costs a transaction per request.

---

## §2 Stage 2 — Files, erasure and privacy

### 2.1 Files: a placement claims its object (#2030)

**Today.**
- The reconciliation pass is three parts: recount, mark and take in one transaction; the bytes
  outside it; the journal and the rows in a second (`core/application/service/media/
  ReconcileMedia.go:132-168`, `:175-195`, `:203-224`).
- `AdjustMediaRefCount` has no `deleted_at` condition, and nobody reads its row count
  (`db/queries/Media.sql:61-64`; `infrastructure/postgres/MediaRepository.go:179-197`).
- `AttachMedia` checks the object with a plain `Find` that takes no lock
  (`core/application/service/work/AttachMedia.go:203,269-275`), then inserts and adds one
  (`:257-261`).
- Boards, templates and pages insert their reference and never move the counter
  (`WhiteboardRepository.go:628`, `WhiteboardTemplateRepository.go:247`, `PageRepository.go:1219`).
  Until the next recount a file only a board holds has `ref_count = 0`, so `DeleteMedia`
  (`core/application/service/media/DeleteMedia.go:83-101`) marks it.
- `TakeMediaOrphans` takes marked rows by age and asks for no reference (`Media.sql:148-152`).
- `discard` deletes the bytes before `forget` removes the rows (`ReconcileMedia.go:99-110`); a
  `forget` error returns before `report` (`:103-107`, `:115`), so `MediaReclaimFailed` never
  counts it.

**Domain.** No new type. `Object.Attachable` keeps answering `media.not_found` for a marked object
(`core/domain/model/media/Object.go:254-256`).

**Ports.**
- The media repository's `Claim(ctx, id) error` (ledger §4.1): a row with `deleted_at` set changes
  nothing and answers `media.not_found`; otherwise the count rises by one and `unreferenced_since`
  is cleared. Backed by the query `ClaimMediaObject :execrows`: zero rows answered means refused.
  With point 13's option (1) it takes an optional holder, which fills `first_holder` once (§2.6).
  `AdjustRefCount` keeps serving negative deltas only. A variant of `AdjustRefCount` that refuses a
  marked row is not built: it would leave the stamp, and the race below would then mark a
  just-placed file.
- The whiteboard `Studio.Media` port (`core/application/service/whiteboard/Files.go:24-38`) and the
  knowledge side's media port (`core/application/service/knowledge/Media.go:105`) gain the claim.
- `TakeMediaOrphans` leaves out every marked row that any of the twelve reference sources of the
  recount still names (`Media.sql:99-119`, and `import_run.media_id` while the run is `PENDING` or
  `RUNNING`, which the recount gains, `data.md` §2.1).
- The privacy repository's `OrphanedMedia` asks the same twelve sources (`MediaUploadedBy`,
  `data.md` §2.1), the erased person's own picture excepted.

**Use cases that change.** Each claims in the transaction that writes its reference, so the
reference and the claim commit together or not at all:
- the eight callers of `AdjustRefCount(+1)`: `OwnAvatar.go:93`, `WorkspaceBranding.go:278`,
  `DeskLogo.go:87`, `jumble/Entries.go:176`, `SetCover.go:371`, `AttachMedia.go:261`,
  `DuplicateWorkItem.go:1031`, `cmdb/Files.go:145`;
- the board, template and page placements, beside `Boards.AttachMedia`, `Templates.AttachMedia`
  and `Pages.AttachMedia`. With them, boards, pages and templates count their files as an entry's
  attachments do. No door removes a single file from a board, a page or a template; a holding goes
  only by cascade with what holds it, and the recount lowers the counter.
- `DeleteMedia` is unchanged in code. Its `DeleteMediaObjectRow … WHERE ref_count = 0` now meets a
  claimed row, a board's, page's or template's file included, and answers `media.still_referenced`
  as it does for an attachment today (`DeleteMedia.go:89-96`). A person's *Delete* therefore never
  marks a file something shows.
- `ReconcileMedia`: the take leaves out referenced rows; a `forget` error is reported with the
  batch's size before the pass returns; the order bytes-before-rows stays
  (`ReconcileMedia.go:170-174` gives the reason).
- The erasure (`core/application/service/privacy/Erasure.go:344-347`): `OrphanedMedia` no longer
  answers a file that a kept intake entry or an earlier version of a colleague's file holds. Such
  a file stays under an uploader's identifier that names a former user or nobody, as an
  attachment's does today (`Media.sql`'s comment above `AdjustMediaRefCount`). UC-PRV-03's *Story*
  already promises it: "media nobody else uses is removed".

**Why it closes the races** (reasoning on read committed, proven by
`test/integration/media_reconcile_race_test.go` (a) to (g)):
- Mark first: the claim waits on the row, reads it again, finds `deleted_at` set and refuses.
- Claim first: the recount waits on the claimed row. PostgreSQL then evaluates the recount's
  `SET` against the row as the claim left it, so `COALESCE(m.unreferenced_since, now)`
  (`Media.sql:88-93`) finds the stamp the claim cleared and writes `now`, while the count it writes
  is the stale zero of its snapshot. `MarkMediaOrphans` in the same transaction asks for a stamp
  older than the grace and leaves the row; the next recount sees the reference. This holds only
  because the claim clears the stamp; case (f) holds a row whose stamp is older than the grace.
- Hand deletion: the claimed row no longer has `ref_count = 0`; case (g) holds a board's file.

**After point 2.** Option (1): the plan's transaction sets `deleted_at = NULL` on a marked row
something still references and marked after the moment every server counts boards, pages and
templates: the time of the first `media.references_counted` record of the release after the one
that brought the counting (`data.md` §2.1). Until that record exists, nothing is revived. A row
marked before the moment can be a person's *Delete*, made before the build or through an older
server, and stays marked; the take never removes it while something names it. The recount then
sets a revived row's count; the pass counts every marked referenced row and logs identifiers
only. Option (2): every such row is left marked, skipped and counted for an operator; it needs the
claim to clear the stamp, which it does.

**Authorisation.** Unchanged. The claim is bookkeeping inside a transaction the use case already
authorised.

**Clock, random, ids.** The claim takes no time. The recount and the mark keep reading `now` from
the job's `Clock` as today.

**Background job: media reconciliation, every outcome.**
- Nothing marked past its grace: the pass reports zero, as today.
- A marked row still referenced: not taken, and counted. With point 2's option (1) it is revived
  only if it was marked after the moment the instance journal names (`data.md` §2.1); otherwise,
  and with option (2), it is skipped.
- The first recount of a release: the leader writes `media.references_counted` with its release
  into the instance journal, once per release.
- A byte deletion fails: counted in `Failed`, the row stays for the next pass, as today.
- `forget` fails: `MediaReclaimFailed` counts the batch, the pass returns the error; the next pass
  takes the same rows, finds no bytes, which storage reports as success, and finishes.

### 2.2 A privacy case that cannot go on (#1615)

**Domain** (`core/domain/model/privacy/Request.go`). Today four states (`:74-77`), the transitions
at `:90-93`, `Closed()` at `:83`. Targeted:
- `StatusBlocked Status = "BLOCKED"`, worded *Waiting for you*. `Closed()` is unchanged, so
  `Overdue` (`:381-382`) and the extension treat a waiting case as open.
- `Refusal{Code string; Params map[string]int; At time.Time}` — a code and counts only, never a
  name (rules 8 and 10). The erasure's refusals carry their counts as strings today, as every
  problem parameter (`Erasure.go:156`, `:223`, `strconv.Itoa`); `Block` reads each back as a whole
  number and refuses a parameter that is not one, which is what keeps a name out of the type. The
  read model writes each count as a string again, so the wire carries what a problem carries. The
  refusal stays on a case rejected from `BLOCKED` and is cleared by *Start again* (`data.md` §2.2).
- `Request.Block(refusal Refusal) (Request, error)`; `Start` and `Reject` admit `BLOCKED`;
  `Complete` refuses it.
- The new code `privacy.erasure_gave_up` with the parameter `attempts`.

**The case's moves.** Only an erasure ever waits. "Job" is the erasure job's system actor.

| From | By whom | With which right | To |
|---|---|---|---|
| `RECEIVED` | an owner, for an erasure | `DELETE_CONTAINER` | `IN_PROGRESS` |
| `RECEIVED` | an owner or administrator, other kinds | `MANAGE_MEMBERS` | `IN_PROGRESS` |
| `RECEIVED` | an owner or administrator | `MANAGE_MEMBERS` | `REJECTED` |
| `IN_PROGRESS` | the job; *Mark it answered* | job's scope; `MANAGE_MEMBERS` | `COMPLETED` |
| `IN_PROGRESS` | an owner or administrator | `MANAGE_MEMBERS` | `REJECTED` |
| `IN_PROGRESS` | the job only, on a refusal or at the dead letter | the job's scope | `BLOCKED` |
| `BLOCKED` | an owner, *Start again* | `DELETE_CONTAINER` | `IN_PROGRESS` |
| `BLOCKED` | an owner or administrator | `MANAGE_MEMBERS` | `REJECTED` |
| `BLOCKED` | nobody | none | `COMPLETED` is refused |
| any | a client asking `status=BLOCKED` | none | refused `privacy.transition_refused` |

The rights are those `core/application/service/privacy/Requests.go:382-395` already picks: an
erasure's start needs `DELETE_CONTAINER`, every other move `MANAGE_MEMBERS`. *Start again* is a
start and takes the start's branch. An auditor holds neither and reads `dsr.blocked` in the trail.

**Use cases.**
- The erasure's performer (`core/application/service/privacy/Perform.go`) blocks the case on the
  three refusals the erasure already raises before it removes anything: rules and integrations in a
  full deletion (`Erasure.go:205-254`), the last owner in every erasure that ends the account
  (`Erasure.go:256-265`). It blocks in a transaction of its own, writes `dsr.blocked` (warning, code
  and counts) there, and the worker returns `queue.Result{Refusal}`: no retry, no dead letter
  (`core/port/queue/Port.go:767-781`; `presentation/worker/Runner.go:484-498`).
- At the dead letter the queue's clean-up (`queue.Releaser`, `Port.go:843-862`;
  `Runner.go:546-553`) blocks the case with `privacy.erasure_gave_up` and the attempts counted. The
  port's comment widens from "a handler that holds a lock outside the job table" to name this use.
- *Start again* is the existing start on a `BLOCKED` case and writes `dsr.started` again.
- The remainder (`core/application/service/privacy/Remainder.go:127-133`) records the integration
  refusal on the kept parts as it already records the rule and the last owner.
- The list, the overdue count and the extension admit `BLOCKED`: `ListDataSubjectRequests`,
  `OverdueRequestCount`, `ExtendDataSubjectRequest` (`db/queries/Privacy.sql:45-102`), `statusKnown`
  and the two descriptors' enums (`Requests.go:561-568`, `:741-745`, `:816-819`).

**Port.** The privacy cases repository gains `Block`, backed by the query
`BlockDataSubjectRequest` (it sets the state and the three refusal columns of migration 0478 in one
statement, only from `IN_PROGRESS`).

**Transactions.** The block is its own unit of work, so the erasure's rolled-back transaction does
not take the block with it. `dsr.blocked` is appended in the block's transaction.

**Clock.** `Refusal.At` comes from the job's `Clock`.

**Background job: the erasure, every outcome.**
- Success: `COMPLETED`, `dsr.erased` with its counts, as today.
- A refusal (rule, integration, last owner): `BLOCKED` with the reason, `dsr.blocked`, no retry.
- Any other error: retried by the queue as today.
- The attempts used up: dead letter; the releaser blocks with `privacy.erasure_gave_up`.
- The case no longer `IN_PROGRESS` when the job runs: left alone, as today (`Perform.go:59-64`).

**Rolling update** (point 43). A pod of the previous release lists no waiting case and refuses a
`PATCH` from `BLOCKED` with `privacy.transition_refused`, for the minutes of the update.

### 2.3 Ending sign-in (#1545), after point 4

**Today.** `RevokeCredentials` removes access tokens, feeds, devices and passkeys and ends the
invitation (`infrastructure/postgres/PrivacyRepository.go:610-640`). It runs before the plan's kept
check (`Erasure.go:267-275`), so also for an account a hold keeps; the comment there says a kept
account still signs in by its password, which a person who signs in by passkey only cannot.
`account_mfa`, `account_recovery_code`, `account_password_history`, `account_identity`, open
sessions and `oauth_grant` stay after an anonymisation, and so do `file_store_connection` (the
person's login on their file server, with the sealed app password or refresh token) and
`file_store_authorization`, which go only by cascade with the account row an anonymisation keeps
(`db/schema.sql:7976-8008`), and `calendar_push_authorization`, a pending calendar authorisation
with a sealed verifier, likewise (`:7942-7954`).

**Target.** The erasure's sign-in step `EndSignIn`, inside the erasure's transaction, after the
refusals:
- for every erasure, a kept account's included: the file store connections and the pending file
  store and calendar authorisations, which act for the person on another server and which no hold
  reaches, the reason `Erasure.go:267-269` gives for tokens;
- only for an account that is anonymised or deleted: the second factor, the recovery codes, every
  row of the password history, the provider links, the open sessions, the app grants, the passkeys
  and the access tokens.

Its seven counts go into `dsr.erased`. `RevokeCredentials` keeps feeds, devices and the invitation.
What a kept account keeps is point 4; with the recommended option (1) its passkeys stay and its
tokens, feeds, devices and file stores go.

*Unknown:* whether a statement that revokes an app grant exists already; read at the step.

### 2.4 Cases after a point-in-time recovery: `ReplaceCases` (#1515), after point 12

**Use case** `ReplaceCases`, behind `replaceCases` (`POST /admin/tenants/{tenantId}:replace-cases`)
and `hubctl admin tenant replace-cases`. Authorisation: `admin:tenants` in the application
service, as `reapplyErasures` (`core/application/service/privacy/ReapplyErasures.go`). No step-up:
it deletes nothing.

What `hubctl` sends: every `data_subject_request` of the workspace received after the recovery
point or whose state changed after it, read from the temporary cluster under the workspace's scope,
with its `erasure_kept` rows. What the service writes, per case, in the workspace's transaction:
- a case the recovered workspace lacks: inserted with its own identifier, state, deadline and
  extension — `REPLACED`;
- a case it holds in the same state — `ALREADY_PRESENT`; in an earlier state: moved on —
  `ADVANCED`;
- a completed restriction: the account set `RESTRICTED` again where it is `ACTIVE` —
  `RESTRICTION_REAPPLIED`; where the account is gone — `SUBJECT_ABSENT`;
- a case whose identifier names another person or kind than the recovered row — `CASE_MISMATCH`;
- an `IN_PROGRESS` access or portability case: written `IN_PROGRESS` and its job queued again with
  the dedupe key `dsr:<id>`; an `IN_PROGRESS` erasure: written, and queued after the holds.
- one trail entry `dsr.case_replaced` per case, with code and identifiers only.

A case of another workspace than the path names is refused. Workspace deletions of the rewound
period are not redone: `hubctl` compares the two clusters' workspace lists and prints each.
Batches of 1000, as `reapplyBatch` (`cmd/hubctl/ErasureReapply.go:24`).

**Clock, ids.** No identifier is minted: each case keeps its own. The written moments are the
cases' own; the trail entry's moment comes from `Clock`.

### 2.5 One picture rule (#1903, #1904)

**Today.** `Portrayable` and `Emblem` use `drawable` only (`core/domain/model/media/Object.go:
277-285`), which admits any inline type, video and audio included (`Delivery.go:38-50`); only the
workspace picture narrows to PNG, JPEG, GIF and WebP (`Object.go:287-317`). The upload guard reads
the size of PNG, JPEG and GIF elsewhere (`infrastructure/boardfile/Picture.go:9-11,33-36`), and
WebP nowhere.

**Target.**
- Domain: `drawablePicture`, one function for the three picture usages (`Object.go:84`), narrowing
  each to the four types.
- Port: `storage.Guard` gains `Measure(ctx context.Context, content io.Reader, limit int64)
  (storage.Dimensions, bool, error)` (`core/port/storage/Port.go:70-79`), answering the width and
  the height, and false where it could not read them. It stops reading when `ctx` ends; the deadline
  is the confirmation's own (rule 7), because the stream comes again from object storage.
  `storage.Inspection` does not change. `Inspect` reads only the 512-byte sniffing head
  (`infrastructure/storage/UploadGuard.go:50-58`) and serves every download (`MediaContent.go:66`),
  the document server (`Wopi.go:317`) and the ingest (`IngestMedia.go:236`); a JPEG's size marker
  follows its EXIF segment, up to 64 KiB, so a size read inside `Inspect` would fail open on the
  head and cost every read. `Measure` reads from the stream as far as the size marker and never past
  `limit`: PNG, JPEG and GIF through the standard library's configuration readers, WebP by a header
  reader of its own (VP8, VP8L, VP8X, the first 30 bytes). Rule 1 does not reach `infrastructure/`;
  no dependency is added.
- Use case: `ConfirmMediaUpload.judge` (`core/application/service/media/ConfirmMediaUpload.go:
  148-185`), for the three picture usages only, reads the object again from the store and calls
  `Measure` with the usage's limit of 5 MB. It runs once, at the confirmation; no read path pays for
  it. Size not read: refused with the usage's not-a-picture code (`media.avatar_not_an_image`,
  `media.logo_not_an_image`, `media.workspace_logo_not_an_image`). Over 10,000 pixels a side or 50
  million pixels: `media.picture_too_large` (`max_side`, `max_pixels`). The bound fails closed.

Already stored video or audio pictures are not touched (§2 of `security-performance.md`).

### 2.6 A reader's office file becomes the board's or the page's own copy (#1963), after point 13

**Today.** `AttachWhiteboardMedia` places an object that a board the placer may read holds
(`core/application/service/whiteboard/Files.go:84-93`), and copies an office file only when a
template holds it (`:101-110`). `WopiHost.mayWrite` answers yes when the person writes any
holder's hub (`core/application/service/media/Wopi.go:418-450`).

Pages have the same gap: `AttachPageMedia` admits a file the placer did not upload when they read
any page that holds it (`core/application/service/knowledge/Media.go:83-91`), and
`WopiHost.mayWrite` answers yes when the person writes any holding page (`Wopi.go:418-450`,
`writesPage` → `WritesAny`). So a reader of a page in hub P can attach P's office file to a page
of hub Q and edit the original.

**Target, placing.** After the read check, on a board and on a page alike: when the placer did not
upload the file, no template holds it, it is an office file (`media.IsOfficeFile`), and the placer
may write none of the file's holders, the board or the page gets its own copy and the answer names
it (`placed_media_id`). "May write a holder" is one question for both places and for the editing
door: the predicate `WopiHost.mayWrite` asks (an entry's path, a board, a page), lifted into one
function of the media service that `Studio`, `AttachPageMedia` and `WopiHost` call, so that a copy
is made exactly when the placer could not edit the original. The board's copy goes through
`Studio.copyOffice` (`Studio.go:116-120`); the page's through the same copy path in the media
service. Pictures stay shared. The copy counts against the storage ceiling, whose existing code
refuses a full workspace.

**Target, editing.** `WopiHost.StartEditing` (`Wopi.go:99-142`) takes the optional holder the
person opened the file from (`contract.md` §2.6). Named, `mayWrite` asks the write right at that
holder alone, refuses `media.edit_forbidden` when it does not hold the file, and the grant records
the holder, so `requireWrite` asks there again on every save. Not named (an older client,
`hubctl`), it no longer asks at any holder: it asks only at the place the file was first put,
`media_object.first_holder` (migration 0491, `data.md` §2.5). For a file placed before the build
that column is empty; then the place is the file's one holder of an entry, a board, a page or an
inventory object, and where there are several, no place is known and the file opens read only.
Elsewhere an older client opens the file read only, until it is updated and names the holder;
the web app is updated at its next load after the release. The decision stays in the application
layer (rule 2).

**Files a reader placed before the build.** Nothing is copied or deleted by a migration. Such a
file has at least two holders, so an older client opens it read only from every place. Through a
named holder it is edited by whoever writes that board or page, as for every file the rule "may
write a place that holds it" admits; a reader of the first place who placed it on a board or page
they write keeps that right there. The `holder` names the place, it does not by itself stop a
writer of a holding place (`security-performance.md` §2).

### 2.7 Nothing to build in the application

#1882 is documentation, and with point 14's option (2) one statement that removes a deleted
record's earlier change records (the cursor tolerates gaps, `db/queries/Sync.sql:18-30`). #1956,
#1959 and #1962 are decided to keep (points 27, 28, 15).

### Findings the stage corrects

- `db/queries/Media.sql:146-147` and `:155-156` — the comments say the keys travel in the job's
  payload and the bytes follow through a purge job; the bytes go first, in the same pass.
- `db/queries/Media.sql:61-64` — a positive adjustment of a marked row succeeds.
- `core/application/service/media/ReconcileMedia.go:103-107` — a failed `forget` is never counted.
- `core/application/service/work/AttachMedia.go:270` — the check before an attach takes no lock.
- `WhiteboardRepository.go:628`, `WhiteboardTemplateRepository.go:247`, `PageRepository.go:1219`
  — placements that never count their file.
- `core/application/service/privacy/Erasure.go:267-275` — credentials go before the kept check,
  and its comment is false for an account that signs in by passkey only.
- `core/domain/model/media/Object.go:277-285` — a person's picture and a desk logo admit video and
  audio, against `locales/en.json:903-905` and UC-SVC-05 check 9.
- `core/application/service/media/Wopi.go:418-450` with `whiteboard/Files.go:84-110` and
  `knowledge/Media.go:83-91` — a reader edits an office file placed from another hub, on a board
  or a page.
- `db/queries/Privacy.sql:470-506` — the erasure removes a file a kept intake entry or an earlier
  version of a colleague's file still holds.
- `infrastructure/postgres/PrivacyRepository.go:610-640` and `db/schema.sql:7976-8008` — an
  anonymising erasure leaves the person's file store connections and their sealed credentials.

---

## §3 Stage 3 — The audit trail, the managed database, restore and the recovery doors

### 3.1 The trail's months on every database (#1534, #1513)

**Today.** `drop_audit_partition` answers `unreadable` and drops nothing unless the database owner
is superuser or `BYPASSRLS` (`db/schema.sql:5621-5628`); `drop_stream_partition` counts under
`FORCE` and reports zero rows on a managed database (`db/schema.sql:5588`).
`ensure_audit_partition` gives up when the catch-all partition holds rows of the month
(`db/schema.sql:4443-4451`), and the leader only counts the aged rows there
(`presentation/worker/Scheduler.go:457-488`).

**Port.** `TrailRetention` (`core/application/repository/audit/Port.go:208-210`) gains
`MoveDefaultMonth(ctx) (TrailMove, error)`: the oldest month the catch-all partition holds whose
partition is missing and which the instance journal does not record as left over, moved by
`move_audit_default_month(date)` (0482), answering the month, the count and the outcome (`moved`, or
`left_over` when rows of a workspace that no longer exists made the move undo itself), or nothing to
do. `TrailUnreadable` stays one release (C-10, point 45).

**Who calls it** is owner's point 48 (`data.md` §3.4): the function deletes audit rows from the
application role, becomes the second writer of the purge marker, and its detach makes every audit
write of every workspace wait. With option (1), the leader's hourly audit pass calls it before
`DropAged` (`Scheduler.go:415`), one month per pass; with option (2), an operator's command calls
it; with option (3) nothing does. No person acts in (1); the leader's system scope as today, so no
authorisation is asked. With point 3's option B the drop reads each workspace as that workspace
inside the definer function; no standing read across workspaces exists.

**Transactions.** The function runs in the caller's one transaction: detach the catch-all, ensure
the month, per workspace insert and delete, attach again. The hash chain is untouched: rows move
whole.

**Background job: the leader's audit pass, every outcome.**
- No month to move: nothing written.
- A month moved: the instance journal records `retention.default_month_moved` with the month and
  the count (through `StreamEvidence`, as a drop does). No workspace entry: nothing left the trail.
- `left_over`: nothing moved and nothing deleted; the pass logs the month and the outcome code and
  records `retention.default_month_left_over` with the month in the instance journal. The next
  pass skips that month and takes the next one, so it holds no lock for it again. The gauge
  `AuditDefaultAgedRows` still counts its rows, RB-A34's alert stays up, and the operator moves
  the month by naming it once its rows are handled (`data.md` §3.4).
- The move fails: the error is logged with its code; the gauge `AuditDefaultAgedRows` and the alert
  of RB-A34 stay the safety net.
- The drop drops an aged month: `audit.trail_removed` in each workspace that lost entries, as today
  (`Scheduler.go:431-446`); a held month is kept.
- A pod of the previous release meets the new `drop_audit_partition`: it gets real drops, which it
  handles (`Scheduler.go:458-470`).

### 3.2 The acknowledgement leaves an entry (#1902)

**Today.** `AcknowledgeAddressNotices` holds no audit sink and no clock
(`core/application/service/identity/AddressNotices.go:57-71`), while its descriptor declares the
entry required (`:125-128`) and the event matrix says "Every time"
(`docs/audit/event-matrix.md:38`). Wired without a sink at `cmd/server/main.go:4275-4277`.

**Target.** The type gains `Audit audit.Sink` and `Clock clock.Clock`; one `Audit.Append` of
`account.address_notices_acknowledged` after `Acknowledge`, in the same transaction, target the
account, every time (point 47), no host in the entry. The precedent is
`ClearOwnMailUndeliverable.go:41-63`. No port change (contradiction 2 of the ledger).

### 3.3 Restores keep the version rising and tell the platform (#1583)

**Today.** `ImportTenant` writes the archive's `slug`, `status`, `status_before_deletion`,
`deleted_at` and `version` over the live row (`db/queries/BackupImport.sql:57-69`); `Apply.go:
1263-1278` rewrites only the identifier; nothing in `core/application/service/backup/` writes an
installation event.

**Target.**
- The query keeps the live `slug`, `status`, `status_before_deletion` and `deleted_at` (point 46)
  and writes `version = GREATEST(tenant.version, EXCLUDED.version) + 1`.
- `Applier.Platform platform.Recorder`, a new field, wired in `cmd/server/main.go` where the worker
  builds the applier. In `succeed`'s transaction (`Apply.go:510-530`), a restore that wrote the
  tenant row in place writes `de.hubtask.installation.workspace.restored.v1` through
  `Recorder.RecordOnce` keyed by the restore's identifier; a restore into a new workspace writes
  the existing `de.hubtask.installation.workspace.created.v1`. Single mode writes nothing
  (`Recorder.On`). A whole-installation restore writes nothing.
- No person acts beyond the restore's own authorisation, which is unchanged.
- A restore in place starts only in an active workspace, and nothing is added for it: it must name
  the caller's own workspace (`core/application/service/backup/Restore.go:390-395`), and
  authentication refuses every credential of a workspace that is suspended or pending deletion
  before any use case runs (`core/application/service/identity/AuthenticateToken.go:136-140`,
  `:256-259`). So the live status point 46 keeps is `ACTIVE` when the restore starts, and no
  scheduled purge meets restored data; a person who wants such a restore cancels the deletion
  first. The restore's integration test pins the refusal. This settles the concept's open question
  of stage 3 on it.

**Background job: the restore, every outcome.** Success: the event once per restore key, twice
with one key is once. A dry run: no event. A failure: the restore's transaction rolls back and
takes the event with it.

### 3.4 The machine names an owner: `GrantOwnerFromMachine` (#1616), after point 16

**Use case** `GrantOwnerFromMachine`, no descriptor and no route, like `IssueResetLink`; the door is
`hubtask workspace grant-owner --workspace <short name> --email <address>` in
`cmd/server/Workspace.go`.
1. Resolve the workspace as `RecoverWorkspace.machine` does (`core/application/service/admin/
   RecoverWorkspace.go:59-91`): an `ActorSystem` with `admin:tenants` for that one workspace,
   label `machine`.
2. In the workspace's transaction: `Owners.LockOwners`, `Owners.OwnerPaths`
   (`core/application/repository/identity/Port.go:473-482`). Any path whose account counts
   (`USER`, `ACTIVE` or `RESTRICTED`, `LastOwner.go:74-78`) refuses `admin.workspace_has_owner`.
3. Find the account among the workspace's members by address. None: `admin.operator_unknown_account`
   (whether its words fit is read at the step, ledger §8). Not a person who counts:
   `admin.owner_cannot_act`.
4. Upsert the `OWNER` grant at the workspace scope; `membership.granted` in the workspace's trail,
   actor `SYSTEM`, label `machine`; `Recorder.OwnersChanged` in multi mode.
5. Journal `instance.owner_granted` with the account's and the workspace's identifiers, never the
   address.

The decision is in the application layer (rule 2). The grant's identifier comes from
`IDGenerator`, its moment from `Clock`.

### 3.5 Nothing in the application

#1134 (a dropped column and function, migration 0479), #1928 (a data migration, 0480), #1584 (a
measurement, then 0483 or 0484 only if the plan asks), #1505 and #1577 (tests), #1396, #1507 and
#1407 (words).

### Findings the stage corrects

- `db/schema.sql:5621-5628` and `:5588` — the trail is never dropped, and the stream's drop counts
  zero, on a managed database.
- `db/schema.sql:4443-4451` — rows in the catch-all partition stay for ever.
- `core/application/service/identity/AddressNotices.go:57-71`, `cmd/server/main.go:4275-4277` — a
  required entry never written.
- `db/queries/BackupImport.sql:57-69` — a restore lowers the version and rewrites address and
  state.
- `db/migrations/0336_stable_keys_backfill.sql:21-74` — the walk finds no row under `FORCE`.
- `docs/architecture/known-traps.md:43` — "none runs as the migrator role yet" is false
  (`test/integration/managed_postgres_test.go:124-147`).
- `test/integration/restore_lost_database_test.go:72-76,84-86` — a workaround and a false comment
  after the slug fix.
- `test/integration/sync_fanout_test.go:51` and `test/integration/queue_test.go:430-447` — two
  tests read the wall clock between two moments they compare.

---

## §4 Stage 4 — The copy on the device and the offline queue

The filing (#1897), the entry the copy lacks (#1894) and the captured bytes (P-37) change only the
clients (`clients.md` §4). The server changes for the moves and the timer.

### 4.1 Three sync kinds (#1810)

**Domain** (`core/domain/model/sync/Mutation.go:49-75`). `PAGE_MOVE`, `WHITEBOARD_MOVE`,
`CONTAINER_REORDER` join the kinds; `Valid()` and `MutationKinds()` know them. No
`CONTAINER_MOVE`: a collection's move to another hub stays online. The payload is the online body:
`{parent_id, after_id}` for a page (`core/application/service/knowledge/Pages.go:844-846`),
`{parent_page_id, after_id}` for a board, `{before_container_id}` for a reorder. The board's
and the reorder's input names are read in `whiteboard/Boards.go:177` and
`work/ReorderContainer.go` at the step (*unknown* today). An unknown payload field is
`sync.field_unknown`, as `Move.go:44-51`.

**Merge rule** (point 50). The latest change wins on the place's own clock, as the entry's `MOVE`
does (`core/application/service/sync/Move.go:15-21,60-65,89`):
- the applier reads the subject's `parent_id` clock (a reorder: `order_key`) through
  `FieldClocks.Of` (`core/application/repository/sync/Port.go:407-411`);
- a server reading later than the device's answers `MERGED` with the subject as it stands and
  applies nothing;
- otherwise it calls `MovePage`, `MoveWhiteboard` or `ReorderContainer` as the pushing person under
  the device's reading (`appshared.ContextWithReadings`, `core/application/shared/
  ActorContext.go:287-292`).

For the clock to exist, the three online moves record their change with `Field: parent_id` (a
reorder: `order_key`), so `ChangeLog.Record` stamps it (`infrastructure/postgres/ChangeLog.go:
106-117`). The wire record stays the whole-object `UPSERT` an older client applies. Rows are not
backfilled: a field without a row loses to any reading (`offline-sync.md` §4.2).

**Refusals.** A cycle, the depth bound, a page under a board, another hub, a missing sibling: the
online codes (`pages.parent_cycle` and the others) as `REJECTED`. A missing target is never
`sync.gone`, which would delete the subject on the device.

**Every answered state is an authorised read.** Each move applier first invokes `GetPage`,
`GetWhiteboard` or `GetContainer` through the catalogue as the pushing person, as the entry's
`MOVE` invokes `GetWorkItem` before it reads a clock (`core/application/service/sync/
Move.go:52-62`). A refusal of that read is the mutation's `REJECTED` with its code and no state.
The output is the `server_state` of `MERGED` (the subject as it stands); on `REJECTED`, the
applier reads it once more after the refusal (point 52). `FieldClocks.Of` reads only a clock and
never answers a state.

**Authorisation.** The online use case's own, called as the person (rule 2). The applier decides
only the clock.

**Transactions.** Each mutation of a push in the unit of work the push gives it, as `Move.go`.

**Capabilities.** `Capabilities.features.offline_moves: true`, in the open feature map (point 51;
precedent `sign_in_rules`).

### 4.2 A stale timer stop is settled (#1794)

**Today.** A stop with a device moment runs `StopTimer.ExecuteAt`; with no timer running it answers
`timers.not_running` (`core/application/service/timekeeping/Timers.go:186-188`); with a timer
started after the moment, `Timer.Stop` answers `timers.not_started`
(`core/domain/model/timekeeping/Timesheet.go:222-231`). The device lists both as refused.

**Target** (point 55). With a device moment (`at` not zero): no timer running, or one whose
`StartedAt` is after `at`, returns a typed "settled" outcome; `Entity.go` (`:64-67`) maps it to
`MERGED`, records the `op_id`, changes nothing and never ends the other timer. An online stop
(`at` zero) is unchanged. The person's own timer: authorisation unchanged.

### Findings the stage corrects

- `infrastructure/postgres/ChangeLog.go:106-117` with `knowledge/Space.go:150-180` — an online
  move stamps no clock, so an offline move could not be merged.
- `core/application/service/sync/PushChanges.go:87-89` — no `server_state` on a refusal.
- `core/application/service/timekeeping/Timers.go:186-188` — a stale stop stands refused.

---

## §5 Stage 5 — Live documents and the sync engine

Built by group (C-3). #2009, #2010, #2016, #1873, #1980, #2028, #1958 (client part), #1987,
#1991, #2006 and #2017 change only the clients (`clients.md` §5). So do the kept live documents,
#1796 and #1973, built last in the stage on the generation of §5b (`build.md` §5e).

### 5a The request key names its account (#2011)

**Today.** The key's primary key is `(tenant_id, key, endpoint)` (`db/migrations/0001_init.sql:
576-585`); the hash holds method, route and body (`presentation/rest/Idempotency.go:163-174`). A
second account sending the same key and body is answered the first account's stored answer
(`core/application/service/idempotency/Guard.go:64-77`).

**Target** (point 41). `idempotency.Key.Account`, a new field (`core/application/repository/
idempotency/Port.go:14-17`), written on reservation and answered on reading. `Guard.Begin` refuses
a record whose account is set and is not the actor's with `idempotency.key_reused`, never a
replay. A record without an account (written by an older server, or an actor without an account)
is served as today for its day. The table's key stays.

**The update window, both ways.** A new pod serves a record an old pod wrote (no account) as today,
to any account of the workspace, for at most its day. An old pod's guard does not read the column
(`core/application/service/idempotency/Guard.go:64-77`), so it replays a record a new pod wrote,
with its account, to another account that sends the same key and body. Both are gaps of the minutes
of the update, beside point 41, and neither is prevented.

*Unknown:* which actor kinds reach `Idempotent` without an account
(`presentation/rest/Idempotency.go:85-100` admits authenticated actors only).

### 5b The restore reaches the live document (#1819) — the page-restore proposal

The domain, the port, the realtime service, the doors that start a new generation (the board's
save included), the erasure's reset and the archive's rule are Part 1 of the page-restore proposal,
which the owner releases or defers on its own (the concept's point 73). Their single place is
`page-restore.md` §3.2 to §3.4 and §3.6, and what happens in every case is its §4 and §5. Part 2
adds the page's erasure count to the page locator and the strip (§12.4).

### 5c The relay's stamp (#1972) and the hand-out's end (#1950)

Both are in the realtime adapter. The writable flag the relay stamps from is the service's answer
at opening (`Documents.Open`), so the decision stays in the application layer. `writes` is capped
at the scene version the server saves (point 39). The hand-out's end, `102 HANDED_OUT`, carries the
last place handed out and no decision.

### 5d Versions and trashed cards (#1965, #1964)

- **#1965.** `whiteboard.Version.BeforeRestoreOf` (`core/domain/model/whiteboard/Version.go`);
  `Snapshot` folds only a version with neither a name nor a marker (today it reads the name only,
  `Version.go:44`). `NameWhiteboardVersion` (`core/application/service/whiteboard/History.go:
  163-194`) takes the optional marker, which must name a version of the same board, else the
  operation's existing not-found refusal; authorisation unchanged (`WRITE_ITEMS`).
- **#1964.** `ResolveReferences` answers `unavailable_reason: TRASHED` where the target's own
  `deleted_at` is set, or its hub's (for an entry also its collection's), and the reader holds READ
  on the trashed place by `trashEntryPath`'s rules (`core/application/service/work/ReadTrash.go:
  371`); a restricted page asks admission. Today every unavailable target is answered alike
  (`core/application/service/work/Links.go:188-190,905,1022`). Pages and boards of a trashed hub
  carry no trash mark of their own (`db/queries/Trash.sql:101,124`), which is why the hub is asked.

### 5e The hub list's viewer (#1974)

`GET /containers` with `expand=viewer` fills, per hub row: `role` (the reader's role there, as the
access service decides it), `modules_on` (the hub's modules as the reader sees them, through the
module service) and `pages_to_review` (how many pages there the reader owns that are due for
review, where the Wiki is on). The hub list's use case fills it only when asked; a hub the reader
may not read is not listed, as today. The count is one grouped query over `page`; an index only if
its plan shows a scan.

### Findings the stage corrects

- `core/application/service/idempotency/Guard.go:64-77` — another account's stored answer is
  replayed.
- With point 73 Part 1 (`page-restore.md` §1.2, §1.3; R-1 to R-3):
  `core/application/service/knowledge/History.go:219-286` — a restore through any door but the web
  app is undone by the next writer; `apps/webapp/src/lib/data/pages.svelte.ts:68-73` with
  `PageEditor.svelte:232-262` — an editor that has not learned of a restore saves its older text
  over the restored body; `core/application/service/knowledge/Drafts.go:269-290` — a discard locks
  nothing and reaches no live document; `core/application/service/privacy/IntakeLines.go:170` — a
  connected writer writes an erased line back; `db/queries/BackupImport.sql:2637-2650` with
  `core/application/service/backup/Apply.go:1305-1349` — an archive restored with `MERGE` locks a
  live document. With Part 2: `apps/webapp/src/lib/data/unsentdocs.ts:13-21` — two tabs overwrite
  each other's kept words (R-4).
- `core/application/service/idempotency/Guard.go:64-77`, in the update window — an old pod replays
  a new pod's record to another account (named, not prevented).
- `core/application/service/work/Links.go:905` — a trashed target reads as "not available".
- `core/domain/model/whiteboard/Version.go:44` — the fold reads the name only.

---

## §6 Stage 6 — The design system, accessibility, the phone, messages and the tour

Everything but #1970's entry part and #1811 is in the clients (`clients.md` §6). #1979 needs no
server change: the server already refuses with `module.option_off`.

### 6.1 Mentions in entry comments (#1970, entry part), after its brief

**Today.** The person-link parser is the board's (`whiteboard.Mentions`,
`core/domain/model/whiteboard/Comment.go:131-140`). Entry comments tell everybody on the entry for
`CommentCreated` (`core/application/service/notification/RecordNotifications.go:168-172,208-227`),
and its comment says no authorisation is asked because every recipient comes from a membership of
the entry (`:209-213`). A mentioned person breaks that premise.

**Target.**
- Domain: the parser moves to one pure function in `core/domain/model/shared`, read by both
  contexts (rule 1 holds). A person is a Markdown link to `hubtask:person/<id>`.
- `AddComment` and `ChangeComment` (`core/application/service/work/`) put the mentioned account
  identifiers into the `CommentCreated` payload, ids only (rule 10); for a rewrite only the newly
  named.
- `RecordNotifications.recipients` adds them, each checked by the work context's read
  authorisation for that entry before a record is written (rule 2): the authoriser's `Permitted`
  with `READ` on the entry's path, asked as the mentioned account. The recipients' comment is
  rewritten: the premise no longer holds for mentions.
- Today's reach check does not already do this, so the read check is built: `reachable`
  (`RecordNotifications.go:119-138`) drops only a recipient a private hub hides, and
  `access.Service.Hidden` answers only the private hub's question; "a path the actor simply holds
  no role on is not hidden" (`core/application/service/access/PrivateHub.go:116-121`). A mentioned
  guest, a member of another hub or a requester without `READ` on a shared hub's entry would pass
  it. Settled by reading; no question is left to the brief.

**Background job: the notification dispatcher.** A mentioned reader: a record written. A mentioned
non-reader: none, and nothing logged beyond today's counts. An older dispatcher during an update:
ignores the payload field; mentioned people are not told until it is replaced.

### 6.2 The view order (#1811)

`SavedView.position` (1 to 1000). `ChangeSavedView` judges `STRUCTURE` on the place (rule 2)
and, in the same transaction, places the place's shared views in the order the move gives, through
`PlaceSavedViews` (`data.md` §6.1; `core/application/service/work/ChangeSavedView.go:96-102,493`).
Queue placement does not renumber (`db/queries/View.sql:23-25`, `:85-89`), so this is a statement
of its own. The list orders by `position`, then `created_at`, then id. Whether a personal view
stands in the bar's shared order is the step's brief's (`analysis-s6.md` D10). Saved views do not
go through the offline queue (`apps/webapp/src/lib/data/replica.ts:1233-1236`), so no sync kind
and no applier is added; a move offline is refused with `sync.needs_connection`. A client sends
`position` only where the server announces `features.saved_view_order` (`contract.md` §6.1).

### Findings the stage corrects

- `core/application/service/notification/RecordNotifications.go:209-213` — the premise holds only
  without mentions.
- `db/queries/View.sql:44,60` — views ordered by creation only.

---

## §7 Stage 7 — Search, import and the inventory's speed

### 7.1 Import kinds (#1982)

`core/domain/model/importer/Import.go:33-41` already knows the ten kinds and the contract names them
(`api/openapi.yaml:44899`); only the table's check refuses four (`0262_import_kinds.sql:6-8`,
validated by `0335`). Migrations 0476 and 0477; no application change.

### 7.2 The board under the nearest readable page (#2008)

**Today.** `ListWhiteboards` answers the stored `parent_page_id` to every reader
(`core/application/service/whiteboard/Boards.go:307-341`). A restriction reaches every page below
it (`PageChainRestrictions`, `db/queries/Page.sql:292-307`), so only the server knows the nearest
page a reader may read.

**Port.** The whiteboard `Contents` port (`Studio.go:69-71`) gains `ReadableAncestors(ctx, actor,
pages)`, answering per page the nearest page at or above it that the actor may read, or none. Its
adapter uses the chain read and the ancestors (`PageAncestors`, `Page.sql:74-86`), under the
workspace's scope.

**Use cases.** `ListWhiteboards` and `GetWhiteboard` fill `Whiteboard.shown_under_page_id` per
reader, with one call for the distinct parents of the answer. The decision which page the reader
may read is the application's (rule 2). `parent_page_id` keeps its meaning (point 68). Offline
the board stands at the top (point 66).

### 7.3 Board files and the search (#1983, #1984, #2013, #2012, #2023)

- **#1983.** Detection walks the top level of a JSON board file without decoding member values
  (`infrastructure/boardfile/Converter.go:195-231`; the decode at `:228`), bounded by
  `domain.MaxNesting`.
- **#1984.** A drawn-runes helper in the domain: the node height counts the letters drawn, not the
  marks written (`core/domain/model/whiteboard/Tree.go:149-153` counts the written runes).
- **#2013.** The rich-text reader escapes each line whole with `domain.PlainWordsAmong`
  (`core/domain/model/whiteboard/Conversion.go:305-309`) instead of each run
  (`infrastructure/boardfile/RichText.go:193,198`).
- **#2012.** Words only: `whiteboards.convert_too_large` says "{maximum} bytes".
- **#2023.** `WhiteboardWordPassages` gives the passage function a window round the first term
  instead of the whole text (`db/queries/SearchKinds.sql:34-40`).

### 7.4 The inventory's views (#1795)

Measured first (`build.md` §7 step 1); nothing below is built before the measurement shows the
reads as the cost (ledger C-8). Point 70: one read of the inputs in flight per hub, the others
waiting for it, in `core/application/service/cmdb/Views.go`; any work it starts runs through
`SafeGo` (rule 5). What the flight shares is the inputs only: the configuration items, the
relations and the runs, read under the workspace's scope. Each reader then judges them on its own,
because the judgement reads `Clock.Now().In(zoneOf(actor))` (`Views.go:134`): a judged answer
shared across readers would hand one reader's time zone to another. For the same reason no judged
result is kept. A reader's own authorisation is asked before it joins a flight, as before it reads
alone. The rest follows the measurement; 0490 only if the judgement dominates.

### Findings the stage corrects

- `db/migrations/0262_import_kinds.sql:6-8` — four import kinds refused since 2026-11-07.
- `core/application/service/whiteboard/Boards.go:307-341` — a restricted page's board stands at
  the top for its readers.
- `infrastructure/boardfile/Converter.go:228`, `RichText.go:193,198`,
  `core/domain/model/whiteboard/Tree.go:149-153` — memory, escaping and height.
- `core/application/service/cmdb/Views.go:27-36,62-79` — every view reads the whole inventory and
  21 queries per request.

---

## §8 Stage 8 — Convergence

Nothing in this stage.

---

## For the ledger

The complete list of what the ledger (`README.md`, `specification/README.md`, `build.md`,
`clients.md`) must say or change because of this file.

**Ports and methods (ledger §4.1).**
1. Media: `Claim(ctx, id)` is the one way; "or `AdjustRefCount` refusing a marked row" is removed.
   The privacy repository's `OrphanedMedia` asks the twelve sources.
2. `storage.Inspection.Width`, `Height` are replaced by `storage.Guard.Measure(ctx, content, limit)
   (storage.Dimensions, bool, error)`, called by `ConfirmMediaUpload.judge` for the three picture
   usages only.
3. Realtime: the page-restore proposal's (`page-restore.md`, "For the ledger", Part 1 and Part
   2).
4. `TrailRetention.MoveDefaultMonth` answers an outcome (`moved`, `left_over`) beside month and
   count.
5. The privacy cases repository's `Block`, beside the query `BlockDataSubjectRequest`.
6. The grouped count behind `viewer.pages_to_review` (#1974): a repository method of the hub list
   with its cross-tenant test; its query is `CountPagesToReviewByHub` (`data.md` §5.4).
7. One "may write a holder of this file" function in the media service, called by `Studio`,
   `AttachPageMedia` and `WopiHost`; `WopiHost.StartEditing` takes the optional holder, and the
   editing grant records it.

**Use cases (ledger §4.2).** 8. `EndSignIn` has two parts: the file stores for every erasure, the
rest for an anonymised or deleted account. 9. With point 73, the page's and the board's update use
cases take `live_generation` and the fact `first_party` (`page-restore.md` §3.4).
10. `GrantOwnerFromMachine` keeps `--email` only, as the ledger has it; the analysis's `--sign-in
<name>` (D2) is not carried, and UC-INS-03's new check 6 names `--email` only.

**Domain.** 11. `privacy.Refusal.Params` is `map[string]int`; `Block` reads string counts back as
integers and refuses anything else.

**Tests marked new.** 12. `media_reconcile_race_test.go` (f) and (g) (`data.md`, "For the ledger").
13. The realtime tests of #1819 are the page-restore proposal's (`page-restore.md` §9, §17). 14. A
mention test: a mentioned guest without `READ` on a shared hub's entry is not told. 15. A
single-flight test, only if point 70 is built: two readers in different time zones join one flight
and each gets its own judgement.

**Premises corrected (ledger §5.1, the concept's §10.5 and §11).** 16. "The recount writes its
stale count with a fresh stamp" holds only because the claim clears the stamp; without that the
recount keeps the old stamp (`Media.sql:88-93`). 17. A restore in place cannot start in a workspace
that is not active (`Restore.go:390-395`, `AuthenticateToken.go:136-140`); the stage 3 unknown
closes. 18. The reach check does not refuse a mentioned non-reader of a shared hub
(`PrivateHub.go:116-121`); the stage 6 unknown closes. 19. Saved views do not go through the
offline queue; the stage 6 unknown closes. 20. The board's single flight shares inputs only, never
a judged answer; and it waits for #1795's measurement like the rest of point 70.

**Owner's points.**
21. *Point 13 (#1963), widened.* Pages have the board's gap. Options: (1) the board's or the
    page's own copy when the placer may write no holder of an office file, and the edit right asked
    at the holder the person opened the file from, or, where none is named, only at the place the
    file was first put (0491); (2) keep; (3) refuse placing. Recommendation
    (1): the copy path exists for both, and the question "may write a holder" becomes one function
    for placing and editing. Urgency: before stage 2 is built.
22. *Point 37 (#1957), moved to the owner's list.* The planned defence is withdrawn: before
    authentication only the credential bucket counts a bearer request, keyed by the bearer's own
    fingerprint (`presentation/rest/RateLimit.go:225-228`), so charging the address after a failed
    authentication refuses nothing, and its test could not fail. Options: (a) keep today's
    behaviour and record why in `security.md`: an invented bearer costs one lookup transaction, and
    #1762's memory already makes a refused bearer cheap where it was measured; (b) a bucket of
    failed bearers per address, its own key, consulted for every bearer request from that address
    before the credential lookup: it caps invented bearers per address, and it refuses everybody
    behind a shared address (an office, a carrier's address translation) once one of them, or one
    attacker among them, has failed that many times. Recommendation (a) until a measurement shows
    the lookup's cost matters. Urgency: can wait; it has its decision issue.
23. *Point 41 (#2011).* It gains the other half of the update window: an old pod replays a new
    pod's record to another account (§5a).
24. *Point 2, point 48.* As `data.md`, "For the ledger".

**Use cases, word for word.**
25. UC-CNV-08 check 2 (point 13), the appended sentence becomes: "An office file placed on a board
    by a person who may write none of the places that hold it becomes the board's own copy; an edit
    of it reaches no other board or page."
26. UC-DOC-14 (`docs/usecases/knowledge/UC-DOC-14-put-pictures-and-files-on-a-page.md`, the use
    case `AttachPageMedia` names) gains, by point 13, a check: "An office file placed on a page by a
    person who may write none of the places that hold it becomes the page's own copy; an edit of it
    reaches no other page or board." Its existing checks were not read; the check's number is the
    next free one.
