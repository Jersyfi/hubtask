# Open items — the specification: index and ledger

This file is the ledger of the concept [Open items](../README.md). Every name and number the build
uses stands here once: migrations, operations, fields, feature keys, problem codes, ports,
queries, events, audit entries, sync kinds, realtime messages and close codes, locale keys and
design-system changes. The other files of this folder take their names and numbers from here. A
builder who needs a new name adds it here in the same commit.

All of it was read on `main` at `05ba18b48` (2026-12-17). The newest migration there is
`db/migrations/0475_whiteboard_background_color.sql`. `data.md`, `contract.md`, `application.md`,
`security-performance.md` and `page-restore.md` each end with a section "For the ledger", and every
line of those five sections stands below.

## 1. The files

- `README.md` (this file) — holds: the ledger, the premises, the choices, the traceability.
- [`build.md`](./build.md) — holds: the stages in order, their steps, proofs and checkpoints;
  section per stage: §0 to §8.
- [`data.md`](./data.md) — holds: each table today and targeted, the DDL, rolling-update argument,
  budgets; section per stage: §1 to §8.
- [`contract.md`](./contract.md) — holds: each operation, field and code with its OpenAPI excerpt
  and words; section per stage: §1 to §8.
- [`application.md`](./application.md) — holds: domain types, use cases, ports, authorisation,
  findings in the code; section per stage: §1 to §8.
- [`clients.md`](./clients.md) — holds: components against their scenes, stores, locale keys,
  walks; section per stage: §1 to §8.
- [`security-performance.md`](./security-performance.md) — holds: each leak and its defence, each
  budget and its measurement; section per stage: §1 to §8.
- [`page-restore.md`](./page-restore.md) — holds: the page-restore proposal whole (#1819 and the
  four defects beside it, R-1 to R-4), in two parts the owner releases or defers on their own (the
  concept's point 73): Part 1, the server core (§1–§10), and Part 2, drafts and kept words on the
  device and the erasure count (§11–§18); sections by subject, not by stage; the other files point
  to it.
- [`../mockups.html`](../mockups.html) — holds: the scenes of the concept's §7; section per stage:
  by scene id.

Every file but `page-restore.md` numbers its sections by stage: §2 is stage 2 in each of them. A
stage with nothing for that file holds the line "Nothing in this stage." The traceability list
(§9) cites them so.

## 2. The migrations, in build order

Numbers are assigned in the order of the build, not of the stages. A migration marked
*conditional* keeps its number; when the condition says no, the number stays unused, as earlier
gaps in `db/migrations/` do (0123, 0125, 0126 and others). The builder confirms the next free
number on `origin/main` before writing each file; if `main` has moved past one, every later number
here shifts by the same amount in one commit of this file. If the owner ships #1982 as a task pull
request of its own first (owner's point 72), 0476 and 0477 land on `main` with it and every later
number stays as below. The file fix (#2035) took 0478 to 0480 on `main`, so every number from
0481 on below is the plan's first number shifted by three (2026-12-20).

- 0476 — file: `0476_import_run_kinds.sql`; stage: 7, first; item: #1982; what it does: the kind
  check admits ten kinds, `NOT VALID`.
- 0477 — file: `0477_import_run_kinds_validate.sql`; stage: 7, first; item: #1982; what it does:
  `VALIDATE CONSTRAINT import_run_kind_check`.
- 0481 — file: `0478_data_subject_request_blocked.sql`; stage: 2; item: #1615; what it does: the
  `BLOCKED` state in `data_subject_request_status_check`; the columns `refusal_code`,
  `refusal_params`, `refused_at`; the checks `dsr_refusal_whole_check` and
  `dsr_refusal_state_check`; the open index `dsr_open_v2_idx`.
- 0482 — file: `0479_drop_provider_offer_count.sql`; stage: 3; item: #1134; what it does: the one
  contract step of the concept: drops the column, its function `move_provider_offer` and its
  policy.
- 0483 — file: `0480_stable_keys_backfill_managed.sql`; stage: 3; item: #1928; what it does: 0336's
  walk again, with policies, batched.
- 0484 — file: `0481_audit_trail_read_per_workspace.sql`; stage: 3; item: #1534; what it does:
  conditional on point 3: the two drop functions read per workspace.
- 0485 — file: `0482_audit_default_month_move.sql`; stage: 3; item: #1513; what it does:
  conditional on point 48: function `move_audit_default_month(date)`.
- 0486 — file: `0483_work_item_retention_done_idx.sql`; stage: 3; item: #1584; what it does:
  conditional on the measurement: index `wi_retention_done_idx` on `completed_at`.
- 0487 — file: `0484_work_item_retention_archived_idx.sql`; stage: 3; item: #1584; what it does:
  conditional on the measurement: index `wi_retention_archived_idx` on `archived_at`.
- 0488 — file: `0485_idempotency_key_account.sql`; stage: 5; item: #2011; what it does: nullable
  `account_id` on `idempotency_key`.
- 0489 — file: `0486_realtime_document_generation.sql`; stage: 5, block 5p1; item: #1819; what it
  does: the columns `generation`, `base_seq`, `seed_owed`, `based_at`, `generation_cause`; the
  check `realtime_document_generation_check` `NOT VALID`; the function
  `hubtask_realtime_generation()`; the triggers `realtime_document_notify_generation`,
  `realtime_document_notify_generation_insert` and `realtime_document_notify_seed`. Part 1's
  release gate migration. Conditional on point 73, Part 1.
- 0490 — file: `0487_whiteboard_version_before_restore.sql`; stage: 5; item: #1965; what it does:
  `before_restore_of` on `whiteboard_version`, the check `whiteboard_version_before_restore_check`.
- 0491 — file: `0488_saved_view_position.sql`; stage: 6; item: #1811; what it does: nullable
  `position`, its check `NOT VALID`.
- 0492 — file: `0489_saved_view_position_validate.sql`; stage: 6; item: #1811; what it does:
  `VALIDATE CONSTRAINT saved_view_position_check`.
- 0493 — file: `0490_cmdb_hub_inputs.sql`; stage: 7; item: #1795; what it does: conditional on the
  measurement: kept inputs per hub.
- 0494 — file: `0491_media_first_holder.sql`; stage: 2, after 0481; item: #1963; what it does:
  the nullable column `media_object.first_holder` and its check, the place an object was first
  put; conditional on point 13's option (1).
- 0495 — file: `0492_realtime_document_generation_valid.sql`; stage: 5, block 5p1, after 0489;
  item: #1819; what it does: `-- +goose NO TRANSACTION`, `VALIDATE CONSTRAINT
  realtime_document_generation_check`. Conditional on point 73, Part 1.
- 0496 — file: `0493_realtime_snapshot_state_wider.sql`; stage: 5, block 5p1; item: #1819; what it
  does: the snapshot's wider size check `NOT VALID`. Conditional on Part 1 and on trial T-2's third
  outcome (`page-restore.md` §10).
- 0497 — file: `0494_realtime_snapshot_state_wider_validate.sql`; stage: 5, block 5p1; item:
  #1819; what it does: `NO TRANSACTION`, validates 0496's check. Conditional as 0496.
- 0498 — file: `0495_page_live_erasures.sql`; stage: 5, block 5p2; item: #1819 (R-3 on the
  device); what it does: the column `page.live_erasures` and the check `page_live_erasures_check`
  `NOT VALID`. Part 2's gate migration (its C). Conditional on point 73, Part 2.
- 0499 — file: `0496_page_live_erasures_valid.sql`; stage: 5, block 5p2, after 0498; item: #1819;
  what it does: `NO TRANSACTION`, validates the check (its D). Conditional as 0498.
- Not numbered here, the release after this one: its first migration raises the compatibility
  floor to at least 0489 (a scheduled contract step, `versioning-release.md`), and with T-2's third
  outcome a migration drops the narrower snapshot check.

Notes on each:
- **0481** widens a check and adds two; it keeps `NOT VALID` and `VALIDATE` in one
  `-- +goose NO TRANSACTION` file, in 0343's shape (C-5). The status check's name follows
  PostgreSQL's rule and the precedent `media_object_status_check` (0308, 0343); the migration's test
  confirms it.
- **0482** is the only contract step. No release since v0.9.0 names the dropped objects; the only
  remaining use at `HEAD` is the computed alias
  (`db/queries/IdentityProvider.sql:20,33,75,113,131`).
- **0484** takes its content from the owner's point 3. With option B it replaces
  `drop_audit_partition` and `drop_stream_partition` and adds no policy; these functions are then
  the first to set `app.tenant_id` themselves, an exception to rule 3's wrapper with its bound
  (`data.md` §3.3). With option A it adds a read policy per month instead. With option C it is not
  written and the number stays unused.
- **0485** is written only if point 48 chooses option (1) or (2); with (3) the number stays unused.
  Its function sets `app.tenant_id` itself, one workspace at a time, as 0484's do with option B:
  the same exception to rule 3's wrapper, whatever point 3 chooses (`data.md` §3.4).
  It returns `TABLE (moved_month date, moved bigint, outcome text)`, outcomes `moved` and
  `left_over`, no row when nothing is to move; a `NULL` month means the oldest month the default
  holds. It may join 0484 when both are ready in one step; the number 0485 then stays unused.
- **0486, 0487** are written only where the query plan of `test/integration/retention_plan_test.go`
  (new) shows a sort over the workspace's entries. Each is `-- +goose NO TRANSACTION` with `CREATE
  INDEX CONCURRENTLY IF NOT EXISTS`, and drops an invalid index of the same name first.
- **0483** is `-- +goose NO TRANSACTION`, in the shape of 0459.
- **0490** adds a column with a constant default and a check `NOT VALID`, validated in the same
  `NO TRANSACTION` file; the check stands outside the column definition (`versioning-release.md`
  §4).
- **0489, 0495 to 0499** are the page-restore proposal's (`page-restore.md` §3.1, §10, §12.4) and
  are written only for the part the owner releases by point 73: 0489 and 0495 for Part 1, 0496 and
  0497 for Part 1 only with T-2's third outcome, 0498 and 0499 for Part 2. A number whose part or
  outcome does not come stays unused. 0489 and 0498 are gate migrations, so their checks are
  validated by 0495 and 0499, `NO TRANSACTION` files of their own. 0495 to 0499 take the next free
  numbers after 0494, so no number between moves.
- **0493** is written only if the measurement of #1795 shows that the judgement dominates.
- **0494** is built in stage 2, after 0481, and takes a number after the stage 7 ones so that no
  number above moves; it is written only if point 13 chooses option (1).
- **No migration** in stages 1 and 4, and none for #2030 (0494 is #1963's), #1545, #1515, #1583,
  #1902, #1964, #1970, #1974, #2008, #2023.

## 3. The contract

Every change is an addition. Nothing in `api/openapi.yaml` is renamed or removed; the request body
of `nameWhiteboardVersion` moves from `PageVersionName` to `WhiteboardVersionName`, which holds
`name` with the same type and bound, so every body valid before stays valid.

An older peer ignores an unknown realtime message, an unknown member of an answer and an
undeclared query parameter. It refuses an unknown member of a request body with `422
usecase.field_unknown` (`presentation/rest/ContainerController.go:36-45`;
`core/application/usecase/Input.go:284-300`). So every new request member is guarded by a key
under `Capabilities.features`, and a client sends the member only where the server announces the
key (`api-guidelines.md` §1 item 4). One member needs no key: `live_generation` of point 73, which a
client sends only after the server's realtime message `103`, and a server sends `103` only once
every server runs that release (`page-restore.md` §3.5).

### 3.1 Operations

- `replaceCases`, `POST /admin/tenants/{tenantId}:replace-cases` — door: REST, `hubctl admin tenant
  replace-cases`; stage: 2; item: #1515. Its case item is inline; no schema names one case.
- `attachPageMedia` gains the answer member `placed_media_id` — door: REST, the web app; stage: 2;
  item: #1963.
- `startMediaEditing` gains the optional query parameter `holder` — door: REST, the web app; stage:
  2; item: #1963.
- `hubtask workspace grant-owner --workspace <short name> --email <address>` (no route, no
  descriptor) — door: the server's command line; stage: 3; item: #1616. No `--sign-in` option.
- `listContainers` (`GET /containers`) takes the shared `Expand` parameter with
  `x-hubtask-rest-expand: { viewer: expand_viewer }`, not a parameter of its own; the use case input
  is `expand_viewer` — door: REST, the web app; stage: 5; item: #1974.
- `openRealtimeDocument`: description names message `102` and the relay's stamp — door: realtime;
  stage: 5; item: #1950, #1972. With Part 1 of point 73 it also names the offered subprotocols,
  `103` to `106`, `4409` and `4403` with their reason, and with Part 2 the erasure count `103` and
  the reason append — item: #1819.
- `updatePage` and `updateWhiteboard`, with Part 1 of point 73: `PageChange` and `WhiteboardChange`
  gain `live_generation`; both add `client_build` to the existing extension
  `x-hubtask-rest-request` (the door generator learns the value) and declare the `409`; with Part 2
  the `409` gains the parameter `erasures` — door: REST, the web app; stage: 5, blocks 5p1 and 5p2;
  item: #1819.
- `nameWhiteboardVersion`: request body `WhiteboardVersionName` — door: REST; stage: 5; item:
  #1965.
- `updateSavedView`: `SavedViewUpdate` gains `position` — door: REST, the web app; stage: 6; item:
  #1811.

### 3.2 Schemas, fields, enum values and feature keys

- `DataSubjectRequestStatus.BLOCKED` — kind: enum value; stage: 2; item: #1615.
- `DataSubjectRequest.refusal` (`code`, `params`, `at`) — kind: optional object, present on
  `BLOCKED` and kept on a case rejected from `BLOCKED`; `params` are counts as strings on the
  wire; stage: 2; item: #1615.
- `CaseReplaceRequest`, `CaseReplaceResult` — kind: schemas; stage: 2; item: #1515.
- `CaseReplaceResult` outcomes `REPLACED`, `ALREADY_PRESENT`, `ADVANCED` — kind: enum; stage: 2;
  item: #1515.
- … and `RESTRICTION_REAPPLIED`, `SUBJECT_ABSENT`, `CASE_MISMATCH` — kind: enum; stage: 2; item:
  #1515.
- `WhiteboardMediaPlacement.placed_media_id`: description widens to an office file the placer may
  not write — kind: description; stage: 2; item: #1963.
- `PageMediaAttachment.placed_media_id` — kind: uuid, read only, new; stage: 2; item: #1963.
- `startMediaEditing` query `holder` — kind: optional uuid; stage: 2; item: #1963.
- `SyncMutation.kind` `PAGE_MOVE`, `WHITEBOARD_MOVE`, `CONTAINER_REORDER` — kind: enum values;
  stage: 4; item: #1810.
- `SyncMutationResult.server_state`: on a move's `MERGED` and `REJECTED`, read through the
  catalogue as the pushing person — kind: description; stage: 4; item: #1810.
- `Capabilities.features.offline_moves` — kind: feature key; stage: 4; item: #1810.
- `Capabilities.features.whiteboard_restore_marker` — kind: feature key, guards
  `before_restore_of` in a request; stage: 5; item: #1965.
- `Capabilities.features.saved_view_order` — kind: feature key, guards `SavedViewUpdate.position`;
  stage: 6; item: #1811.
- `PageChange.live_generation`, `WhiteboardChange.live_generation` — kind: optional integer, 0 to
  9007199254740991; stage: 5, block 5p1, with point 73; item: #1819.
- `Container.viewer` (`role` a `MembershipRole` or null, `modules_on`, `pages_to_review`) — kind:
  optional object on the hub row; stage: 5; item: #1974.
- `ReferenceTarget.unavailable_reason` — kind: new optional member with the one value `TRASHED`;
  stage: 5; item: #1964.
- `WhiteboardVersion.before_restore_of` — kind: integer, read only; stage: 5; item: #1965.
- `WhiteboardVersionName` (`name`, optional `before_restore_of`) — kind: request body; stage: 5;
  item: #1965.
- `SavedView.position`, `SavedViewUpdate.position` (1 to 1000) — kind: optional integer; stage: 6;
  item: #1811.
- `CommentCreated.mentioned_account_ids` — kind: optional event member; stage: 6; item: #1970.
- `Whiteboard.shown_under_page_id` — kind: uuid, nullable, read only; stage: 7; item: #2008.

### 3.3 Problem codes

New codes, each with words in English and German in `contract.md`, the page-restore proposal's in
`page-restore.md` §6:

| Code | Parameters | Stage | Item |
|---|---|---|---|
| `privacy.erasure_gave_up` | `attempts` | 2 | #1615 |
| `media.picture_too_large` | `max_side`, `max_pixels` | 2 | #1903 |
| `admin.workspace_has_owner` | — | 3 | #1616 |
| `admin.owner_cannot_act` | — | 3 | #1616 |
| `realtime.generation_moved` | `cause` (Part 2: `erasures`) | 5, block 5p1, with point 73 | #1819 |

`realtime.generation_moved` takes `cause` (`restore`, `discard`, `import`, `erasure`); it is the
`409` of a page's or a board's save, and the close reason `realtime.generation_moved:<cause>` of
`4409` and of `4403` to a client of an earlier release. Part 2 adds the parameter `erasures` to the
`409` and appends `:<erasures>` to the close reason.

Existing codes whose words change, en and de: `media.still_referenced` names an entry, a board and
a page and no longer advises a removal no door offers (stage 2); `sync.capture_lost` gets its
first words (stage 4); `whiteboards.convert_too_large` says "{maximum} bytes" (stage 7).

Existing codes this concept uses in a new place, words unchanged: `privacy.erasure_blocked_by_rule`,
`privacy.erasure_blocked_by_integration`, `memberships.last_owner`, `privacy.transition_refused`
(stage 2); `media.not_found` for a claim on a marked file, `media.edit_forbidden` for a `holder`
that does not hold the file, `media.avatar_not_an_image`, `media.logo_not_an_image` and
`media.workspace_logo_not_an_image` for a picture whose size cannot be read,
`privacy.erasure_record_mismatch` behind `CASE_MISMATCH` (stage 2);
`admin.operator_unknown_account` (stage 3); `sync.field_unknown`, `sync.needs_connection`,
`pages.parent_cycle` and the other online move refusals as `REJECTED` (stage 4);
`realtime.update_too_large`, `realtime.awareness_invalid`, `idempotency.key_reused` for another
account's key, `idempotency.in_progress` (stage 5); `module.option_off` (stage 6);
`usecase.field_unknown` from a pod of the previous release in a rolling update (stages 5 and 6).

Still to name (§8): a code for an invalid case record in `replaceCases`, because
`privacy.erasure_record_invalid` speaks of an erasure case only (a new code, or its words widen);
a code for `position` on a view that is not shared, if #1811's brief refuses one.

## 4. Everything else by name

### 4.1 Ports, repository methods and queries

- media repository `Claim(ctx, id)` — change: new, the one way a placement counts; a marked row
  answers `media.not_found`, otherwise the count rises and `unreferenced_since` is cleared.
  `AdjustRefCount` serves negative deltas only. With point 13's option (1) it takes an optional
  holder that fills `first_holder` once (0494); stage: 2; item: #2030, #1963.
- whiteboard `Studio.Media` and the knowledge side's media port — change: gain the claim; stage: 2;
  item: #2030.
- query `ClaimMediaObject :execrows` — change: new; with point 13's option (1) it also writes
  `first_holder` once from an optional holder (0494); stage: 2; item: #2030, #1963.
- query `TakeMediaOrphans` — change: leaves out every marked row one of the twelve reference
  sources names; stage: 2; item: #2030.
- query `RecountMediaReferences` — change: gains the twelfth source, `import_run.media_id` while
  the run is `PENDING` or `RUNNING`; stage: 2; item: #2030.
- query `ReviveReferencedMediaObjects :execrows` — change: new, only with point 2's option (1);
  stage: 2; item: #2030.
- query `MediaUploadedBy` and the privacy repository's `OrphanedMedia` — change: ask the recount's
  twelve sources, the erased person's own picture excepted; stage: 2; item: #2030.
- query `BlockDataSubjectRequest` and the privacy cases repository's `Block` — change: new; stage:
  2; item: #1615.
- query `UpdateDataSubjectRequest` — change: writes the three refusal columns; stage: 2; item:
  #1615.
- query `CompleteReappliedErasure` — change: admits `BLOCKED`; stage: 2; item: #1615.
- `queue.Releaser` port comment — change: widens: blocks a case at the dead letter; stage: 2; item:
  #1615.
- queries `DeletePasswordHistoryOfAccount`, `RevokeOauthGrantsOfAccount`,
  `DeleteFileStoreConnectionsOfAccount`, `DeleteFileStoreAuthorizationsOfAccount`,
  `DeleteCalendarPushAuthorizationsOfAccount` — change: new; stage: 2; item: #1545.
- queries `RecoveredDataSubjectRequests`, `InsertRecoveredCase`, `AdvanceRecoveredCase` — change:
  new; stage: 2; item: #1515.
- `storage.Guard.Measure(ctx context.Context, content io.Reader, limit int64) (storage.Dimensions,
  bool, error)` — change: new method, bound by the context's deadline (rule 7), called by
  `ConfirmMediaUpload.judge` for the three picture usages only; `storage.Inspection` does not
  change; stage: 2; item: #1903.
- one "may write a holder of this file" function in the media service, called by `Studio`,
  `AttachPageMedia` and `WopiHost`; `WopiHost.StartEditing` takes the optional holder and the
  editing grant records it — change: new; stage: 2; item: #1963.
- `TrailRetention.MoveDefaultMonth(ctx) (TrailMove, error)` — change: new method answering month,
  count and outcome (`moved`, `left_over`); stage: 3; item: #1513 (point 48).
- `Applier.Platform platform.Recorder` — change: new field; stage: 3; item: #1583.
- With Part 1 of point 73 (stage 5, block 5p1; item #1819), the port `core/application/repository/
  realtime.Documents` — new: `Materialize`, `AppendHeld`, `Seed`, `Reset` (answers the base),
  `EraseHistory`, `StoreSnapshotHeld`; changed: `Head`, `Snapshot`.
- With Part 1, queries — new: `MaterializeRealtimeDocument`, `AdvanceHeldRealtimeHead`,
  `SeedRealtimeDocument`, `ResetRealtimeDocument`, `EraseRealtimeHistory`; changed:
  `RealtimeHead`, `LatestRealtimeSnapshot`, `AdvanceRealtimeSnapshot`,
  `CountExpiredRealtimeUpdates`, `DeleteExpiredRealtimeUpdates`, `ImportRealtimeDocument`.
- With Part 1, the service `core/application/service/realtime.Documents`: `Open(…, stated)`,
  `Since` answering the head, `Append(…, held)`, `Seed`, `Compact(…, held)`, `Reset(ctx, ref,
  cause)`, `Generation`; the interface `Seeder`; the fields `Random`, `Floor`, `GateMigration`
  (0489). The knowledge port `LiveDocuments{Reset, Generation}`; `UpdateWhiteboard`'s rule;
  privacy's `StripIntakeLines` takes the reset; backup's entity flag `RestoredWhole` and the
  owner's reset in `state.write`.
- With Part 2 (block 5p2): query `ImportPage` changed (`live_erasures`: the archive's on insert,
  `GREATEST` on overwrite); the strip's page write raises `live_erasures`; the page reads answer it
  to the locator; `realtime.Place.Erasures`.
- `idempotency.Key.Account` — change: new field; stage: 5; item: #2011.
- query `CountPagesToReviewByHub` and its repository method of the hub list — change: new; stage:
  5; item: #1974.
- query `TrashedReferenceTargets` — change: new; stage: 5; item: #1964.
- query `PlaceSavedViews` — change: new; stage: 6; item: #1811.
- whiteboard `Contents.ReadableAncestors(ctx, actor, pages)` — change: new method; stage: 7; item:
  #2008.

### 4.2 Use cases and functions

- `ReplaceCases` (stage 2, #1515).
- The erasure's sign-in step `EndSignIn` (stage 2, #1545), in two parts: the file store
  connections and their pending authorisations, and the pending calendar authorisations, for every
  erasure, a kept account's included; the
  rest (second factor, recovery codes, password history, provider links, open sessions, app
  grants, passkeys, access tokens) for an anonymised or deleted account.
- `GrantOwnerFromMachine` (stage 3, #1616), `--email` only.
- With Part 1 of point 73, the page's and the board's update use cases take `live_generation` and
  the fact `first_party` (stage 5, block 5p1, #1819).
- SQL functions: `move_audit_default_month(date)` (0485); `drop_audit_partition` and
  `drop_stream_partition` replaced (0484); `move_provider_offer(uuid, integer)` dropped (0482).
- Domain: `drawablePicture` for the three picture usages (#1903, #1904); `storage.Dimensions`;
  `privacy.Refusal{Code, Params map[string]int, At}`, whose `Block` reads string counts back as
  integers and refuses anything else (#1615); a shared person-link parser in
  `core/domain/model/shared` (#1970); a drawn-runes helper for node heights (#1984);
  `whiteboard.Version.BeforeRestoreOf` (#1965). With point 73 (#1819): `realtime.Head`'s fields
  `Exists`, `Generation`, `BaseSeq`, `SeedOwed`, `Cause`; `Stated` with `None`, `Known`, `Legacy`,
  `Unannounced`; `Head.Admits` (`Known` only with no seed owed); `Cause`; `CheckSeed`;
  `IsEmptyUpdate`.

### 4.3 Events, audit entries and the instance journal

- `de.hubtask.installation.workspace.restored.v1` — kind: installation event, new, schema in
  `api/events/installation/`; stage: 3; item: #1583.
- `de.hubtask.installation.workspace.created.v1` — kind: existing, now also for a restore into a new
  workspace; stage: 3; item: #1583.
- `de.hubtask.work.comment.created.v1` (`CommentCreated`) gains `mentioned_account_ids`; a rewrite's
  newly named people travel in `de.hubtask.work.comment.updated.v1` — kind: additive; stage: 6;
  item: #1970.
- `dsr.blocked` — kind: audit, new, warning; stage: 2; item: #1615.
- `dsr.erased` — kind: audit, gains seven counts (the six sign-in kinds and the connections to
  other services: file store connections with their pending authorisations, and pending calendar
  authorisations); their keys are named at the step, here; stage:
  2; item: #1545.
- `dsr.started` — kind: audit, again on *Start again*; stage: 2; item: #1615.
- `dsr.case_replaced` — kind: audit, new; stage: 2; item: #1515.
- `account.address_notices_acknowledged` — kind: audit, declared, now written; stage: 3; item:
  #1902.
- `membership.granted` — kind: audit, actor `SYSTEM`, label `machine`; stage: 3; item: #1616.
- `audit.trail_removed` — kind: audit, existing, now on every database; stage: 3; item: #1534.
- `instance.owner_granted` — kind: instance journal, new; stage: 3; item: #1616.
- `media.references_counted` — kind: instance journal, new, details the release; written by the
  leader at its first recount of each release; the revival of point 2 starts from the first record
  of the release after the one that brought the counting; stage: 2; item: #2030.

The move of a month (point 48, options 1 and 2) writes the instance journal as a drop does today
(`StreamEvidence`, beside `retention.partition_dropped`) and no workspace entry:
- `retention.default_month_moved` — kind: instance journal, new, details table, month and count;
  stage: 3; item: #1513.
- `retention.default_month_left_over` — kind: instance journal, new, details table and month; the
  function `move_audit_default_month` skips a month whose latest record is this one; stage: 3;
  item: #1513.

### 4.4 Sync and the realtime protocol

- **Sync kinds** (stage 4, #1810): `PAGE_MOVE`, `WHITEBOARD_MOVE`, `CONTAINER_REORDER`. No
  `CONTAINER_MOVE`.
- **Merge rules** (stage 4): the three moves under "the latest wins" on the `parent_id` clock (a
  reorder: `order_key`); every move applier first reads `GetPage`, `GetWhiteboard` or
  `GetContainer` through the catalogue as the pushing person and answers `MERGED` from that read; a
  stale timer stop answered `MERGED` (#1794).
- **The device's store** (stage 4, except the two items marked stage 5):
  - `StoredRecord.containerId?: string | null` — a string: the container the server filed it
    under; `null`: filed under no container (entry types, link types, workflows, the workflow
    scheme, custom roles, portfolios, the inventory's catalogue, the agent registry); absent: not
    yet filed. The filing sweep deletes only records whose key is absent.
  - collection `files` joins the own collections (P-37).
  - stage 5, its last group (#1796, #1973), with Part 1 of point 73: collection `live_state`,
    record `{ id: '<kind>:<id>', containerId, generation, state, bytes, openedAt, writable }`, not
    an own collection; with Part 2 it also carries `erasures`.
  - stage 5, block 5p1: the kept record of the unsent words `{generation, updates}`.
  - stage 5, block 5p2: the kept record `{generation, erasures, updates, text, containerId}` keyed
    `<kind>:<id>:<tab>`, and the option `describe()`; collection `live_draft`, an own collection,
    keyed `<kind>:<id>:<tab>`; the tab key in session storage with its lock.
  - resynchronisation reason `'filing'`.
  - `settle` adopts an answer's `server_state` only into a record the copy still holds.
- **Realtime messages** (stage 5), all inside `hubtask.v1`, no version change:
  - `102 HANDED_OUT` + one varuint, the last place handed out, server to every connection (#1950);
  - with Part 1 of point 73 (#1819, block 5p1): `103 GENERATION`, `104 SEED`, `105 SEEDED`,
    `106 SEED_TOO_LARGE` (counted once per connection and generation); close `4409`; close `4403`
    with the reason `realtime.generation_moved:<cause>`; the offered subprotocols
    `hubtask.generation.none`, `hubtask.generation.<n>`, `hubtask.generation.legacy`
    (`page-restore.md` §3.5);
  - with Part 2 (block 5p2): `103` appends the erasure count; the reason becomes
    `realtime.generation_moved:<cause>:<erasures>` (§12.4).
- **Awareness** (stage 5): the relay stamps `writes` (only for a writable connection, capped at the
  saved scene version) and `account`, at most 32 client ids per connection (#1972); clients add
  `restore.version` (#1987).
- **Client options** (stage 5): `SyncEngineOptions.onListenerError`; a live document's `refusedFor:
  'too_large'` and `retry()`. With Part 1 of point 73: `LiveDocumentOptions.onMoved(cause)` and
  `onSeed(text)`; `LiveDocument.seed(apply)`; a seed never carried across a connection;
  `pages.saveBody(page, body, generation)` and `whiteboards.saveScene(…, generation)`; the
  `PageEditor`'s restart and too-large state; the `BoardStore`'s restart without a teardown save,
  reading its scene from the server; the starts of `PagesView` and `PostView` through the live
  editor only. With Part 2: `onMoved(cause, erasures, text?)`, `onErasures(count)`; the copy
  deleting a document's drafts and kept records with its record and a revoked root; the reads at
  sign-in for documents not in the copy; the count of drafts before an end nobody chose; the draft
  banner, *Kept texts* in the account menu, the sign-out dialog's line.
- **Metrics** (stage 5, block 5p1, with point 73): `hubtask_realtime_closes_total{code}`,
  `hubtask_realtime_seeds_total{outcome}` (`stored`, `refused`, `too_large`; an alert on
  `too_large`), `hubtask_realtime_resets_total{cause}`.

### 4.5 Locale keys, by prefix

English and German for every new key; the words stand in `clients.md` and, for problem codes, in
`contract.md`.

- `app.privacy.` — new: `status_blocked`, `blocked_rule`, `blocked_integration`, `blocked_owner`,
  `blocked_gave_up`, `blocked_since`, `restart`, `restart_owner_only`, `kept_waits_integration`,
  `chip_state`, `integration_connectors`, `integration_hooks`, `integration_agents` (plural forms;
  a count of zero is left out of the list); changed: `confirm_erase_anonymize`,
  `confirm_erase_full_delete`; stage: 2.
- `app.audit.verb.` — new: `blocked`, so that `dsr.blocked` reads "Privacy request stopped"; stage:
  2.
- `cli.` — `workspace_usage` extended; new: `workspace_owner_granted`; stage: 3.
- `app.instance.` — new: `digest_operators_single`; stage: 3, waits for point 17.
- `app.source.` — new: `label_single`, `locked_single`, `sentence_single`,
  `locked_sentence_single`, `ask_yourself_single`, `ask_yourself_plan_single`; stage: 3, waits for
  point 17.
- `app.signin_settings.` — new: `locked_single`; `app.quotas.` — new: `locked_single`; stage: 3,
  waits for point 17.
- `app.sync.what.` — new: `page_move`, `whiteboard_move`, `container_reorder`; stage: 4.
- `app.sync.where.` — new: `unavailable`; stage: 4.
- `app.pages.` — new: `offline_not_kept` (stage 5, a page or a note never opened on the device);
  `reference_failed` (stage 5). With Part 1 of point 73 (block 5p1): `status_reopening`,
  `live_moved_restore`, `live_moved_discard`, `live_moved_import`, `live_moved_erasure`,
  `live_moved_lost`, `status_too_large`; their words in `page-restore.md` §6.
- `app.live.` — new: `too_large`; stage: 5. With Part 2 of point 73 (block 5p2): `draft_title`,
  `draft_body`, `draft_from`, `draft_show`, `draft_copy`, `draft_keep_page`, `draft_keep_board`,
  `draft_kept_title`, `draft_discard`, `draft_discard_confirm`, `draft_unplaced`,
  `drafts_waiting`, `drafts_removed_access`, `drafts_removed_session`, `drafts_kept_hint`; their
  words in `page-restore.md` §14.
- `app.whiteboards.` — new: `follow_presenting_ended`, `follow_left` (`{name}` the first name),
  `card_trashed`, `import_still_working`, `before_restore_earlier`; stage: 5; with Part 1 of point
  73 `status_reopening`. `before_restore` exists (`locales/en.json:16705`) and is kept.
- `app.links.` — new: `trashed`; stage: 5.
- `app.toast.` — new: `more`; stage: 6.
- `app.whiteboards.` — new: `removed_named`, `removed_kind`, `kind_covered_note`,
  `timer_sound_waits`, `card_board_changed`, `comment_field_reply`, `comment_field_rewrite`;
  removed: `undone`; stage: 6.
- `app.people.` — new: `picker_second_line`; stage: 6.
- `app.views.` — new: `move_left`, `move_right`, `move_to_start`, `move_to_end`, `first_fixed`,
  `moved_to`; stage: 6.
- `app.nav.` — new: `contents_search_pages_boards`, `contents_search_notes_boards`,
  `contents_found`, `contents_no_board_labels`; stage: 7.

The emptied title of #2025 needs no key: it shows `app.whiteboards.default_name`, the name the
board gets.

### 4.6 Design system and tokens (stage 6)

- Tokens: `primitive.breakpoint.low` (500px); semantic `text.disabled`; each label colour's `from`
  hue; `make tokens` regenerates `LabelHues.gen.go`.
- Components: `Toast` (act below the sentence under 600px); `Dialog` (low window, late field, Tab
  wrap); `Sheet` and `Drawer` (Tab wrap); `focus.ts` (`wrapTarget`, `tabbables`); `ProgressBar`
  (no live region); `Button`, `IconButton` (unavailable quiet without a box); `Menu`,
  `ContextMenu`, `Sheet` (`onselect(id, how)`, mark at the start per point 11); `NavLevel` (focus
  from inside only); `Avatar` (`isUnnamed`); `CanvasPane` (low); `ViewBar` (`onreorder` wired, the
  tab's move menu); `navtree.ts` (peek alignment).
- Frame modules: `apps/webapp/src/lib/announce.ts` (`Utterances`, new); `toasts.ts` (`shown`,
  `folded`); `apps/webapp/src/lib/frame/modality.ts` (new); `viewport.isLow`.
- Outside the design system: `apps/webapp/src/lib/product/CreateDialog.svelte` gains an optional
  `namePlaceholder` (#2025).

### 4.7 Commands, CI and supply chain (stage 1)

- `pnpm-workspace.yaml` overrides `dompurify@<3.5.0: ^3.5.0` and `minimatch@>=11.0.0 <11.0.10:
  ^11.0.10`; `apps/webapp/src-tauri/Cargo.lock` serde_json 1.0.157 or later;
  `.github/dependabot.yml` ecosystem `cargo`, directory `/apps/webapp/src-tauri`, weekly, group
  `patch-and-minor`.
- `nightly.yml`: the macOS leg's runner, and the reporter treating `cancelled` as not proven.
- `scripts/check.sh`: `CGO_ENABLED=1 go test -race`.
- `presentation/rest`: a memory of refused bearers, consulted in front of authentication for
  deferrable routes, swept lazily under its lock as `RateLimiter.sweep` (#1762).
- Not built: an address bucket charged for a bearer that fails authentication (#1957). Before
  authentication only the credential bucket, keyed by the bearer's own fingerprint, counts a
  bearer request (`presentation/rest/RateLimit.go:225-228`), so such a charge would refuse nothing
  and its test could not fail. Owner's point 37 decides.

## 5. Premises corrected, and contradictions settled

### 5.1 Premises

The numbers match the concept's §2.4. The numbers 60 to 63 and 65 are not used.

- **P-1** #1955: `05ba18b48` merged the whiteboard; `CheckScene` refuses a whole save.
- **P-2** #1975: `go.mod:24` `toolchain go1.27.5`; `go.mod:56` x/net v0.64.0.
- **P-3** #1413: branch protection requires a pull request and enforces administrators; ADR-0083's
  line is history (`docs/adr/README.md`, not edited); `ci-cd.md` states the current rule.
- **P-4** #1491: `core/application/service/work/MeaningMemo.go:34-36`, wired in `SearchMeaning`.
- **P-5** #1546: `db/schema.sql:605-680`; `test/integration/schema_reference_test.go:29-81`.
- **P-6** #1812: `calmlist.test.mjs:198`, `move_test.go:295`, `Hierarchy_test.go:124,195`.
- **P-7** #1825: `core/domain/model/view/Query.go:180-184,423-438,1165-1169`; `Line.go:22,32,469`;
  `AskQuery.go:171` is the person's way in. The nightly reporter reopened #1825; it is open on
  2026-12-19, with failed runs 50247868699 and 50457876618 on `05ba18b48`.
- **P-8** #1878, #1879: run 47795612055's selftest hit its limit; #1933 cut it.
  Not confirmed on 2026-12-19: the November causes fixed, December's causes, and the run's failed
  first attempt.
- **P-9** #1695: `after-ci.yml:20` cron; `ci-cd.md:28,316`. Measured on 2026-12-19: the last 12
  scheduled after-CI runs started 3 to 7 hours apart, and the nightly started between 07:05 and
  20:55 UTC.
- **P-10**: `nightly.yml:221-222` `macos-14`; annotation "not supported"; `nightly.yml:422,458-460`
  skip `cancelled`.
- **P-11** #1762: `cmd/server/main.go:4930-4946` puts `TenantShedding` behind authentication;
  `AuthenticateToken.go:118-175`; `presentation/rest/LoadShed.go:65-67` states the rule it breaks.
  Not confirmed on 2026-12-19: about 470 a second in the test.
- **P-12** #1941 keeps dompurify 3.4.17; #1939 adds `github.com/pandatix/go-abnf`; #1941 adds a
  win32-only package.
- **P-13** #1940: floating `pgvector/pgvector:pg16` in `test/dbtest/Postgres.go:77` and others; no
  `ALTER EXTENSION vector UPDATE` in any migration. Not confirmed on 2026-12-19: that a fresh
  database runs pgvector 1.0.
- **P-14** #2030: `ON DELETE CASCADE` at `db/schema.sql:2335-2336` (a board's files),
  `:2380-2381,2445-2446,8588-8589,2426-2429,3127-3128`; `RESTRICT` only at `:2324-2325` (an
  entry's cover) and `:2560-2563` (an entry's attachment); boards, templates and pages insert
  without `AdjustRefCount`; false comments at `db/queries/Media.sql:146-147,155-156`. The
  erasure's own file removal is a path of its own: `MediaUploadedBy` (`db/queries/Privacy.sql:
  470-506`) skips neither `jumble_entry.attachments` nor `media_version.earlier_media_id`, and
  `DiscardMedium` hard-deletes each row it returns (`Privacy.sql:510`). The analysis's index claim
  is partly wrong: `account.avatar_media_id`, `container.logo_media_id` and
  `jumble_entry.attachments` have no index.
- **P-15** #1545: `PrivacyRepository.go:610-640`; `Erasure.go:267-275` runs before the kept check.
  `file_store_connection` and `file_store_authorization` (`db/schema.sql:7976-8008`) go only by
  cascade with the account row, which an anonymising erasure keeps, so they stay.
- **P-16** #1882: `docs/privacy/data-catalog.md:127,173`.
- **P-17** #1903: `infrastructure/boardfile/Picture.go:9-11,33-36`. The size is not readable from
  the 512-byte sniffing head (`infrastructure/storage/UploadGuard.go:50-58`): a JPEG's size marker
  follows its EXIF segment, up to 64 KiB.
- **P-18** #1904: `core/domain/model/media/Object.go:277-285`; `Delivery.go:38-50`;
  `locales/en.json:903-905`.
- **P-19** #1959: `deployment.md:344-346`; `infrastructure/storage/BucketCORS.go:192-198`.
- **P-20** #1962: `docs/privacy/data-catalog.md:127` (read again for this ledger).
- **P-21** #1513: `db/schema.sql:4443-4451`; `db/migrations/0043_audit_partition_duty.sql:3-14`.
  Not confirmed on 2026-12-19: that the runbook's way works only for a database owner.
- **P-22** #1534: `db/schema.sql:5588` counts under `FORCE`. That the count reads zero rows on a
  managed database is inferred from the code, not run.
- **P-23** #1928: `docs/architecture/known-traps.md:43` against `managed_postgres_test.go:124-147`.
- **P-24** #1902: `docs/audit/event-matrix.md:38` "Every time" (read again for this ledger).
- **P-25** #1583: `db/queries/BackupImport.sql:57-69`; `Apply.go:1263-1278`. A restore in place
  cannot start in a workspace that is not active: it names the caller's own workspace
  (`core/application/service/backup/Restore.go:390-395`), and authentication refuses every
  credential of a suspended workspace or one pending deletion
  (`core/application/service/identity/AuthenticateToken.go:136-140`). Not confirmed on 2026-12-19:
  that a restore into a new workspace sends no created event.
- **P-26** #1505: `test/integration/restore_lost_database_test.go:72-76,84-86`. Not confirmed on
  2026-12-19 beyond the test's comment: that the code itself is fixed.
- **P-27** #1616: `cmd/server/Account.go`.
- **P-28** #1407: `docs/vision/deployments.md:26-28`.
- **P-29** #1396: `docs/backlog/suite/accepted.md:241-249`; `UC-ID-04`, *Where it ends*. Not
  confirmed on 2026-12-19: three of its four bullets false.
- **P-30** #1134: `db/sqlc.yaml:11`; `infrastructure/postgres/sqlc/models.go:2041`;
  `0159_doors_read_across_tenants.sql:16-18,42-45`; `identity.md:925`;
  `managed_doors_test.go:172-189`.
- **P-31** #1584: `work_item_retention_due_idx` at `db/schema.sql:1608`. Not confirmed on
  2026-12-19: that its numbers were measured before the entry table changed.
- **P-32** #1577: `db/queries/Job.sql:76,85-97`.
- **P-33** #1897: `packages/sync-engine/src/replica.ts:225-229,308-338`;
  `core/application/service/sync/InitialSync.go:267` and the filings at `:473-972`;
  `packages/sync-engine/test/replica.test.ts:326-344`; `offline-sync.md` §9 rule 6.
  Workspace-wide records name no container (`InitialSync.go:78-137`; `container_id` is optional in
  `infrastructure/postgres/ChangeLog.go:57`). A push's answer is adopted whether or not a
  revocation came first (`packages/sync-engine/src/queue.ts:279-282`, `#adopt` `:324-332`). Not
  confirmed one by one on 2026-12-19: the kinds left behind, and the stored conflict's text.
- **P-34** #1810: `offline-sync.md:297` "A new kind is an additive enum value"; §4.2's hierarchy
  row.
- **P-35** #1794: `packages/sync-engine/src/queue.ts:292-318`;
  `core/application/service/timekeeping/Timers.go:186-188`.
- **P-36** #1796, #1973: `docs/backlog/whiteboard/decisions.md:2505-2590` (D-30). `#restore` applies
  a kept state before the connection (`packages/editor/src/live.ts:144-156`), and `#answerStep1`
  answers an empty server vector with the whole document (`:359-378`).
- **P-37**: `packages/sync-engine/src/replica.ts:35,359-365`; `SyncEngine.ts:974,1400,1488-1505,
  1544-1547`.
- **P-38** #1819: `core/application/service/knowledge/History.go:219-286`;
  `packages/editor/src/editor.ts:612-624`; no board restore in `api/openapi.yaml:27758-27811`. A
  writer's editor saves its body on every change with no `If-Match`
  (`apps/webapp/src/lib/pages/PageEditor.svelte:232-262`;
  `apps/webapp/src/lib/data/pages.svelte.ts:68-73`), so an editor that has not learned of a
  restore writes its older text over it.
- **P-39** #1964: `db/queries/Trash.sql:101,124`; `ReadTrash.go:371`.
- **P-40** #2015: `SyncEngine.ts:1902-1907,1931-1945`; the reads per hub at
  `apps/webapp/src/lib/frame/WorkspaceNav.svelte:244-257` (each hub's level and its people).
- **P-41** #2016: `core/application/service/idempotency/Guard.go:67-71`.
- **P-42** #2011: `db/migrations/0001_init.sql:576-585`; `Guard.go:64-77`.
- **P-43** #1989: `docs/backlog/whiteboard/mockups/scenes-together.js:65-66` (read again).
- **P-44** #1990: `apps/webapp/src/lib/whiteboards/stage/render/Sticky.svelte:23-24`. Not
  confirmed on 2026-12-19: the others' covered sign missing on a phone.
- **P-45** #1969: `BoardCanvas.svelte:436`; `viewport.svelte.ts:45,89`.
- **P-46** #1997: `Palette.svelte:755`; `docs/design/design-system.md:1364`; `BarSearch.svelte` no
  longer exists (checked). Not confirmed on 2026-12-19: two more screens break the rule.
- **P-47** #1999: `docs/backlog/whiteboard/specification.md:160-161` (read again).
- **P-48** #1811: `packages/design-system/src/ViewBar.svelte:27,54,208-241`;
  `packages/design-system/src/reorder.ts:49-50` (read again). Saved views do not go through the
  offline queue (`apps/webapp/src/lib/data/replica.ts:1233-1236`). Queue placement does not renumber
  (`db/queries/View.sql:23-25`, `:85-89`); the analysis's "as queue placement does" was wrong.
- **P-49** #1898: `packages/design-system/src/navtree.ts:333-373`. Not confirmed on 2026-12-19:
  the rows standing lower than their marks, and the cancelling press fixed.
- **P-50** #1861: `apps/webapp/src/lib/frame/crash.ts:84`; `ItemView.svelte:1921`. Not confirmed
  on 2026-12-19: the owner's finding on the cause, and that the code has moved.
- **P-51** #1981: `producttour.ts:37-40`; `producttour.test.mjs:95`.
- **P-52** #1908: `tourclick.test.mjs:87-88`. Not confirmed on 2026-12-19: no failed run since
  2026-11-24.
- **P-53** #1998: `apps/webapp/src/views/ContentsView.svelte:164-181,357-361`.
- **P-54** #2000: `find.ts:26-28`; `0469_whiteboard_words.sql:45`.
- **P-55** #1982: `0262_import_kinds.sql:6-8`; `0335_…sql:94`; `Import.go:33-41`;
  `api/openapi.yaml:44899`.
- **P-56** #1795: `docs/evidence/cmdb-ceiling-2026-11-05.md`;
  `docs/evidence/second-round-2026-11-05.md:64-68`; `core/application/service/cmdb/Views.go:136`.
- **P-57** #1353: `gh release view v0.10.2` assets; `apps/website/src/routes/download/+page.svelte:
  25,74,90,95,104-107`; `UC-SYN-07` *Today* `:68-69`; `apps/website/AGENTS.md:8-9` ("No API call",
  its open case "a request made at build time").
- **P-58** #1362: tags v0.9.1, v0.10.0 to v0.10.2.
- **P-59** #1818: `docs/adr/ADR-0080-hubtask-is-apache-2-0.md:40`.
- **P-64** #1943 names §8 for both sentences; one stands in §7 (`security.md:196-198`), the other
  in §8 (`security.md:273`); #1945 D-78 at
  `decisions.md:4480-4494`; #1946 `build-plan.md:8`.
- **P-66** #1963: `api/openapi.yaml:47325-47331`; `apps/webapp/src/lib/data/whiteboards.ts:127-156`.
  Pages share the gap: `core/application/service/knowledge/Media.go:83-91`;
  `core/application/service/media/Wopi.go:418-450`.
- **P-67** #2008: `core/application/service/whiteboard/Boards.go:307-341`;
  `apps/webapp/src/lib/sidebar.ts:258-263,278-281`.

The premises of the page-restore proposal (point 73) are read in `page-restore.md` §1 and §11. The
four defects found beside #1819, read in the code and not reproduced (the names are R-, because the
whiteboard concept's decisions use D-):
- **R-1**, an archive restored with `MERGE` and *overwrite*: `db/queries/BackupImport.sql:
  2637-2650,2662-2671,2684-2693`; the next append collides on the primary key
  (`db/queries/Realtime.sql:16-19`), and the client reconnects for ever
  (`packages/editor/src/live.ts:298`). Closed by Part 1.
- **R-2**, an archive restored with `MERGE` and *skip*: `core/application/service/backup/
  Apply.go:1305-1349`; `Since` hands the archive's rows out (`db/queries/Realtime.sql:31-36`).
  Closed by Part 1.
- **R-3**, a writer connected during a personal-data erasure:
  `core/application/service/privacy/IntakeLines.go:170`;
  `infrastructure/postgres/RealtimeRepository.go:144-154`;
  `apps/webapp/src/lib/data/pages.svelte.ts:68-73`. Closed by Part 1 once its gate opens.
- **R-4**, two tabs overwrite each other's kept words: `apps/webapp/src/lib/data/
  unsentdocs.ts:13-21`. Closed by Part 2, without a gate.

Further premises the rework corrected, without a P-number of the concept:
- "An older server ignores an unknown member" is false for request bodies:
  `presentation/rest/ContainerController.go:36-45`; `core/application/usecase/Input.go:284-300`.
- "The recount writes its stale count with a fresh stamp" holds only because the claim clears the
  stamp; without that the recount keeps the old stamp (`db/queries/Media.sql:88-93`).
- Today's reach check for notifications answers only a private hub's question
  (`core/application/service/access/PrivateHub.go:116-121`), so a mentioned guest without `READ`
  on a shared hub's entry passes it; mentions need the entry's read check.
- The board's single flight (point 70) shares inputs only, never a judged answer, because the
  judgement reads `Clock.Now().In(zoneOf(actor))` (`core/application/service/cmdb/Views.go:136`).
- `import_run` and `idempotency_key` are not in the backup archive: no statement of
  `db/queries/BackupExport.sql` reads either.
- The retention pass's 60 seconds come from `docs/architecture/data-retention.md:195`
  (`HUBTASK_JOB_TIMEOUT`), not from `build.md`.
- The stage analyses gave the board's opening as "500 ms" without a source; the bound is QS-32's 3
  seconds (`arc42.md:612`).
- #2025's dialog is `apps/webapp/src/lib/product/CreateDialog.svelte` as
  `apps/webapp/src/views/ContentsView.svelte:392-423` opens it for a board under a page; an empty
  title becomes `emptyBoardName()` on making (`ContentsView.svelte:293`), and the field shows no
  placeholder (`CreateDialog.svelte:46`).
- The web app sends no `DELETE /media/{id}` (`apps/webapp/src/lib/data/media.svelte.ts:15`): a
  person meets `media.still_referenced` through the API, `hubctl` or an agent.

### 5.2 Contradictions between the analyses, and how they were settled

1. **Migration numbers.** Three analyses each started at 0476 and collided (#1615, #1819,
   #1811); two left the number open (#1982 and stage 3). Settled by §2: one sequence in build
   order.
2. **#1902, a port change.** One check counted a port change; the stage analysis did not. Settled:
   the event matrix says "Every time" (read again), so the entry needs no count and no port change.
3. **#1903, WebP.** One check called WebP a possible new dependency, the owner's. Settled: the size
   stands in the first 30 bytes; a reader of our own needs no dependency.
4. **#1810, a protocol version.** One check expected one; `offline-sync.md:297` says a new kind is
   an additive enum value (read again). No version.
5. **#1810, the merge rule.** The latest move wins, not the first: §4.2's hierarchy row and
   `Move.go` say so.
6. **#1897, discarding unsent changes.** Not a requirement: no owner's word asks for it, and it
   contradicts `offline-sync.md` §9 rule 6 and UC-SYN-04 check 4.
7. **#1962, the recommendation.** The issue recommends clearing; the stage analysis recommends
   keeping. Settled for "keep" as the recommendation: the catalogue already says the identifier
   stays (read again); the owner decides (point 15).
8. **#1413, ADR-0083.** One check called its line false; settled: an ADR is history and is not
   edited.
9. **#1353, the web row.** One check called the whole sentence false. Settled:
   `offline-sync.md:30` calls the browser's copy a best-effort cache (read again); only "needs the
   network today" is false.
10. **#1577, the queue's order.** One check left it open; settled by `Job.sql:85-97`: by planned
    time.
11. **#1811, the keys.** The stage analysis proposed `Alt+Left` and `Alt+Right`; the design study
    and `reorder.ts:49-50` (read again) say they are the browser's back and forward. Settled:
    the tab's move menu (point 63).
12. **#1985, the phone's message place.** The design study proposed the block end and a queue; the
    stage analysis folded and kept today's place. Settled for the fold and today's place (point
    62): it keeps every *Undo* reachable and needs no second placement rule.
13. **#1997, the component.** One check named `BarSearch.svelte`; it no longer exists (checked).
    The palette's field is the place.
14. **#1953, #1954, #1956, #1959, #1961, whose.** The analyses called them the owner's because the
    issues ask the owner. Settled: keeping changes no rule, so they are decided here (points 27 to
    31), and the owner may overrule at the release.
15. **#2004, whose.** One note called it possibly the owner's; settled: it moves the as-built text
    towards the rule above it ("once per person"), no deviation (point 58).
16. **The count of older issues.** The list read on 2026-12-17 gives 53 older issues in the scope:
    44 still open, #64 and #246 closed on the evening of 2026-12-15, six closed that afternoon by
    #1947 (#1905, #1910, #1919 to #1922), and #1825 closed on 2026-12-17 (concept §2.2).
17. **#1513 and #1957, whose.** Both are the owner's (points 48 and 37): #1513's function deletes
    audit rows from the application role and becomes a second writer of the purge marker, a
    retention and immutability safeguard; #1957's defence touches a security control, and a
    charge per address after the sign-in check would refuse nothing.
18. **The instance journal's records of a month's move.** The function reads the left-over record
    to skip a month, so both names are fixed here (§4.3), not at the step.
19. **UC-DOC-02 check 3, changed by two points.** Point 9 and point 73 each give the check new
    words. Settled: `page-restore.md` §7 and §16 give one sentence for each combination of Part 1,
    Part 2 and point 9, and the concept's §5.2 quotes the one each choice takes.

## 6. Subject documents and use cases that change

- 1 — document and section: `ci-cd.md` §2, §3.5, §9; `known-traps.md:89` (race).
- 2 — document and section: `data-protection.md` §4, §4.1, §5 (media reconciliation, point-in-time
  restore); `data-catalog.md` rows `:47-63`, `:200` (the file stores' erasure path), a row for the
  case's reason; `backup-restore.md` §8.5; `security.md` beside `:210`.
- 3 — document and section: `data-retention.md:101`; `audit.md` §3 and `:96-97` (the purge
  marker's second writer, with point 48); `db/schema.sql:3448-3452`'s comment;
  `data-catalog.md:213`; RB-A34; `known-traps.md:43` and a new row; `identity.md:894,925`;
  `multi-tenancy.md` §4.3 (rule 3's exception, with point 3's option B or point 48's (1) or
  (2)); `deployment.md` command list.
- 4 — document and section: `offline-sync.md` §1, §3.2, §4.2, §4.4, §6; `data-catalog.md` row for
  the device's copy.
- 5 — document and section: `offline-sync.md` §13, with the kept live documents;
  `specification-client.md` §3.7, §10.2 to §10.4; `packages/sync-engine/README.md`;
  `known-traps.md:74` removed; `data-catalog.md` rows `idempotency_key` and the kept documents.
  With point 73: `offline-sync.md` §13 (the generation's rule), `privacy.md` (the erasure's reset),
  `backup-restore.md` §8 (what `MERGE` and `SELECTIVE` bring back), `versioning-release.md`
  ("Scheduled contract steps"), a new ADR (`page-restore.md` §8), and `data-catalog.md` row
  `realtime_document`; with Part 2 also `offline-sync.md` §9.6 and `data-catalog.md` rows for the
  device's drafts and `page.live_erasures`.
- 6 — document and section: `design-system.md` §4, §6, §10; `user-experience.md` §3.4;
  `specification-client.md` §3.6; `decisions.md` D-33 premise.
- 7 — document and section: `specification-client.md` §12.4; `support-matrix.md:165`; a new
  `docs/evidence/` report for #1795.
- 8 — document and section: `docs/roadmap.md`; `versioning-release.md:348`;
  `apps/website/AGENTS.md:43-45` (owner); ADR-0084's `Rule lives in` line.

The use cases are in the concept's §5.

## 7. The choices made

The decided open points of the concept's §6.2 are choices and keep their numbers there. The
choices below are the specification's own.

- **C-1** One migration sequence in build order; conditional numbers stay reserved (§2).
- **C-2** Each specification file numbers its sections by stage (§1).
- **C-3** Stage 5 is built by group (account and request, protocol, sessions and versions, reads,
  then the page-restore proposal's Part 1 and Part 2 as the owner releases them by point 73, then
  the kept live documents, which build on Part 1's generation), each inside out, and not by layer
  across the groups (`docs/backlog/README.md`: a concept is never split by a cross-cutting theme).
- **C-4** Stage 4 builds the filing (#1897) before the moves, because it closes a privacy leak and
  needs no contract.
- **C-5** A widened check is `NOT VALID` and then validated: in a separate migration for 0476 and
  0477, 0491 and 0492; in one `NO TRANSACTION` file in 0343's shape for 0481; the new column's
  check of 0490 likewise in its own file; 0489's check validated by 0495 and 0496's by 0497.
- **C-6** The Dependabot pull requests are fixed on their own branches; nothing of them lands on the
  concept's branch.
- **C-7** The owner's own drafts #2031 and #2032 are the owner's to finish; the concept only names
  what v0.11.0's notes must carry if a part of this concept lands first.
- **C-8** A measurement or a trial is a step of its own, the first of its stage or before the step
  it decides, with its result written into the pull request or `docs/evidence/` and the design for
  each outcome written beforehand (`build.md`).
- **C-9** The two findings without an issue (P-10, P-37) are fixed where found, each in its own
  commit, test first.
- **C-10** `TrailUnreadable` stays in the port for one release and is removed in the next (point
  45); the removal is not part of this concept.
- **C-11** A new request member is sent only where its feature key is announced (§3); its fallback
  on a `422 usecase.field_unknown` from an older pod: a version is named as today without
  `before_restore_of`; the view bar keeps its local order and tries again. `live_generation` has
  neither a key nor a fallback (§3).
- **C-12** The repository tests of the privacy cases stand in `test/integration/privacy_test.go`
  (it exists), not in a new `PrivacyRepository_test.go`.
- **C-13** The page-restore proposal is two blocks, 5p1 (Part 1) and 5p2 (Part 2), each built whole
  or left out whole by point 73; 5p2 needs 5p1. Their names and numbers stand here marked "with
  point 73" and their part; a part left out uses none of them, and the kept live documents (#1796,
  #1973) wait with Part 1.

## 8. Open items of the specification

- The owner's points 1 to 26, 37, 48, 72 and 73 of the concept.
- With point 73, the trials T-1 to T-7 before Part 1 is built and T-6b, T-9 and T-10 before Part 2
  (`page-restore.md` §10, §18; `build.md` §5p1, §5p2).
- The keys of `dsr.erased`'s seven counts are named at the step (§4.3).
- A code for an invalid case record in `replaceCases` (§3.3).
- A code for `position` on a view that is not shared, if #1811's brief refuses one (§3.3).
- `admin.operator_unknown_account` exists; whether its words fit `grant-owner` is read at the step.
- Whether personal views stand in the bar's shared order is the brief of #1811's step.
- `hubctl` for #1965 and the MCP exposure of `replaceCases` are not traced (`contract.md`).
- Whether a statement that revokes an app grant exists already is read at #1545's step.

## 9. Traceability

From the concept's section and the use-case check, to the specification, the stage and the test
that proves it. "§n" in a specification file is its stage section. "(new)" marks a test file that
does not exist on `main` at `05ba18b48`.

- §4.7, UC-IMP-05 checks 6, 7; UC-IMP-01 check 10 — specification: data.md §7, build.md §U; stage:
  7, first; test: `test/integration/import_test.go`, every kind of the enum.
- §4.2, UC-MED-03 *Goal*, checks 2, 3, 7 — specification: application.md §2, data.md §2; stage: 2,
  first; test: `test/integration/media_reconcile_race_test.go` (new) (a) to (h);
  `test/architecture/media_reference_sources_test.go` (new): the four statements name the same
  twelve sources, the list taken from `db/schema.sql` (every column that names a file) less the
  test's reasoned exceptions.
- §4.2, UC-MED-01 checks 5, 8 — specification: application.md §2; stage: 2; test:
  `test/integration/media_test.go`, the claim refused across workspaces.
- §4.2, UC-PRV-03 *Story* (media nobody else uses) — specification: data.md §2, application.md §2;
  stage: 2; test: `core/application/service/privacy/Erasure_test.go` and
  `test/integration/privacy_test.go`: a file the person attached to a kept intake entry, and a
  version the person saved of a colleague's file, both stay.
- §4.1 (#1825) — specification: application.md §1; stage: 1; test: fuzz corpus `FuzzParseQuery`
  (`core/domain/model/view/Query_test.go`), `TestAPhraseWithABackslashReadsBack` (new).
- §4.1 (#1762) — specification: security-performance.md §1; stage: 1; test:
  `presentation/rest/LoadShed_test.go`, the refused-bearer case (new); nightly storm
  (`test/load/storm_test.go`).
- §4.1 (#2029, P-10) — specification: build.md §1; stage: 1; test: `make check` before and after;
  nightly dispatch.
- §4.2, UC-PRV-03's checks 5, 14 and new 15; UC-PRV-01 checks 3 to 5, 9 — specification: data.md §2,
  contract.md §2, clients.md §2; stage: 2; test: `core/domain/model/privacy/Request_test.go`,
  `core/application/service/privacy/Perform_test.go`, `presentation/worker/Runner_test.go`,
  `presentation/worker/PrivacyRequest_test.go` (new), `presentation/rest/PrivacyController_test.go`,
  `test/integration/data_subject_request_blocked_migration_test.go` (new),
  `apps/webapp/e2e/privacy.test.mjs`.
- §4.2, UC-PRV-03 checks 3, 9, 13 — specification: application.md §2; stage: 2; test:
  `test/integration/privacy_test.go` (the rows and the file stores gone, another workspace
  untouched), `core/application/service/privacy/Erasure_test.go`,
  `test/privacy/PG2_deletion_test.go`.
- §4.2, UC-INS-22 check 2; UC-SVC-05 check 9 — specification: application.md §2; stage: 2; test:
  `infrastructure/storage/UploadGuard_test.go` (a JPEG with an EXIF block, a JPEG without a size
  marker), `core/domain/model/media/Object_test.go`,
  `core/application/service/media/ConfirmMediaUpload_test.go` (new).
- §4.2, UC-BAK-08 check 3 — specification: contract.md §2, application.md §2; stage: 2; test:
  `core/application/service/privacy/ReplaceCases_test.go` (new), a second-database Testcontainers
  test (new).
- §4.2, UC-CNV-08 check 2; UC-DOC-14 new check 5 — specification: application.md §2, clients.md §2;
  stage: 2; test: `core/application/service/whiteboard/Files_test.go`,
  `core/application/service/knowledge/Media_test.go`, `core/application/service/media/Wopi_test.go`
  (the page and the `holder` cases); `apps/webapp/src/lib/data/whiteboards.test.ts`.
- §4.3, UC-AUD-07 checks 3, 4 — specification: data.md §3; stage: 3; test:
  `test/integration/managed_postgres_test.go`, `test/integration/audit_period_test.go`; with point
  48, the move's test seeding a row of a gone workspace and expecting `left_over` with nothing
  deleted.
- §4.3 (#1928) — specification: data.md §3; stage: 3; test: `managed_postgres_test.go`, seeded at
  0292.
- §4.3, UC-INS-19 check 8 — specification: application.md §3; stage: 3; test:
  `core/application/service/identity/AddressNotices_test.go` (new).
- §4.3, UC-INS-14 check 2 — specification: data.md §3, contract.md §3; stage: 3; test:
  `core/application/service/backup/Apply_test.go`; `test/contract/installation_events_test.go`;
  `test/integration/restore_pending_deletion_test.go` (new): a restore in place cannot start in a
  workspace pending deletion.
- §4.3, UC-INS-03's new check 6 — specification: application.md §3; stage: 3; test:
  `core/application/service/admin/GrantOwnerFromMachine_test.go` (new),
  `cmd/server/Workspace_test.go`.
- §4.3 (#1584) — specification: security-performance.md §3; stage: 3; test:
  `test/integration/retention_plan_test.go` (new).
- §4.3, UC-INS-12 check 2; UC-INS-09 check 5 — specification: clients.md §3; stage: 3; test:
  `apps/webapp/src/lib/data/source.test.ts`, `apps/webapp/src/lib/settings/control.test.ts`;
  walks `instanceoverview`, `instancesettings`.
- §4.4, UC-SYN-04 check 1 — specification: data.md §4, clients.md §4; stage: 4; test:
  `packages/sync-engine/test/replica.test.ts` (the filing, records filed under no container kept),
  `packages/sync-engine/test/engine.test.ts` (an answer after a revocation),
  `packages/sync-engine/test/conformance.test.ts`; no walk: no screen shows more than the copy
  holds (`clients.md`, "How a check is walked").
- §4.4, UC-SYN-01 check 6 — specification: clients.md §4; stage: 4; test:
  `packages/sync-engine/test/beyond.test.ts`.
- §4.4, UC-SYN-01 check 3 — specification: clients.md §4; stage: 4; test:
  `apps/webapp/src/lib/data/replica.test.ts`; walk `meanwhile`.
- §4.4, UC-WRK-38 check 8 — specification: contract.md §4, application.md §4, clients.md §4; stage:
  4; test: `core/application/service/sync/Move_test.go` and `test/integration/move_test.go` (the
  three kinds, `MERGED` read as the person, lost access); `core/domain/model/sync/Mutation_test.go`
  (new); walk `kompassmove`.
- §4.4, UC-TIM-01 check 9 — specification: application.md §4; stage: 4; test:
  `core/application/service/timekeeping/Timers_test.go`,
  `core/application/service/sync/Entity_test.go`.
- §4.5, UC-DOC-02 check 3; UC-DOC-19 check 7; UC-CNV-01 check 9 — specification: data.md §4,
  clients.md §5; stage: 5, its last group, with point 73; test: `packages/editor/test/live.test.ts`
  (the kept-state generation cases); walks `pageopen`, `notesbase`, `whiteboardsession`.
- §4.5 (#2009, #2010) — specification: clients.md §5; stage: 5; test:
  `packages/sync-engine/test/engine.test.ts`.
- §4.5 (#2011) — specification: data.md §5, application.md §5; stage: 5; test:
  `core/application/service/idempotency/Guard_test.go`, `test/integration/idempotency_test.go`.
- §4.5 (#2016) — specification: clients.md §5; stage: 5; test:
  `apps/webapp/src/lib/whiteboards/import/flow.test.ts`.
- §4.5 and point 73, UC-DOC-06 *Goal* and check 4; UC-DOC-02 *Goal* and check 3 — specification:
  page-restore.md §3, §9 (Part 1) and §12, §17 (Part 2); stage: 5, blocks 5p1 and 5p2; test:
  `test/integration/live_restore_test.go` (new), `presentation/realtime/Handler_test.go`,
  `core/application/service/realtime/Documents_test.go`,
  `core/application/service/knowledge/History_test.go`,
  `core/domain/model/realtime/Document_test.go`, `packages/editor/test/live.test.ts`,
  `apps/webapp/src/lib/pages/PageEditor.test.ts`,
  `apps/webapp/src/lib/whiteboards/store/BoardStore.test.ts`; with Part 2
  `apps/webapp/src/lib/data/livedraft.test.ts` (new), `apps/webapp/src/lib/data/unsentdocs.test.ts`
  (R-4), `packages/sync-engine/test/replica.test.ts`; walk `pagehistory`.
- §4.5 and point 73, UC-DOC-15 check 3 — specification: page-restore.md §3.4, §9; stage: 5, block
  5p1; test: `core/application/service/knowledge/Drafts_test.go`, `Pages_test.go` (the discard and
  the save interleaved).
- §4.5 and point 73, UC-PRV-01 check 13 (R-3) — specification: page-restore.md §3.4, §9 (T-PRV),
  and with Part 2 §12.4, §17 (the erasure count); stage: 5, blocks 5p1 and 5p2; test:
  `core/application/service/privacy/IntakeLines_test.go`, `test/integration/intake_page_test.go`;
  with Part 2 `core/application/service/backup/Apply_test.go` (the count on overwrite).
- §4.5 and point 73, UC-BAK-06 *Where it ends* (R-1, R-2) — specification: page-restore.md §3.6,
  §9; stage: 5, block 5p1; test: `core/application/service/backup/Apply_test.go`,
  `test/integration/restore_merge_live_test.go` (new),
  `core/application/service/whiteboard/Boards_test.go`.
- §4.5, UC-CNV-01 check 4 (#1958) — specification: clients.md §5; stage: 5; test:
  `packages/editor/test/live.test.ts`.
- §4.5, UC-CNV-05 checks 3, 7, 9 (#1972, #1950) — specification: security-performance.md §5; stage:
  5; test: `presentation/realtime/Awareness_test.go` (new) with `BenchmarkTheRelaysStamp` (new),
  `presentation/realtime/Handler_test.go`; walk `whiteboardsession`.
- §4.5, UC-CNV-06 checks 2, 3 — specification: data.md §5, clients.md §5; stage: 5; test:
  `core/domain/model/whiteboard/Version_test.go`; `apps/webapp/src/lib/whiteboards/restore.test.ts`.
- §4.5 (#1964) — specification: application.md §5; stage: 5; test:
  `core/application/service/work/Links_test.go`; the cross-tenant case of `TrashedReferenceTargets`
  in `test/integration/trash_test.go`.
- §4.5 (#1873, #1980) — specification: clients.md §5; stage: 5; test: `engine.test.ts`;
  `apps/webapp/src/lib/workspace/structureDraft.test.ts`.
- §4.5 (#1974) — specification: contract.md §5, clients.md §5; stage: 5; test:
  `apps/webapp/e2e/pageload.test.mjs` at 10 and 60 hubs; the cross-tenant case of
  `CountPagesToReviewByHub` in `test/integration/container_test.go`.
- §4.6, UC-CNV-09 check 7 — specification: clients.md §6; stage: 6; test: walk `whiteboardcards`
  without and with *Comments*.
- §4.6, UC-WRK-19 *Where it ends* — specification: application.md §6; stage: 6; test:
  `core/application/service/notification/RecordNotifications_test.go` (a mentioned guest and a
  requester without `READ` are not told), `core/application/service/work/AddComment_test.go`.
- §4.6 (DS foundation) — specification: clients.md §6; stage: 6; test:
  `packages/design-system/test/focus.test.js`, walk `dialogtab` (new), story tests.
- §4.6 (messages, announcer) — specification: clients.md §6; stage: 6; test:
  `apps/webapp/src/lib/frame/toasts.test.ts`, `apps/webapp/src/lib/announce.test.ts` (new), walks
  `whiteboardsession` and `shell` at 390 and 1280.
- §4.6 (#1811) — specification: data.md §6, contract.md §6; stage: 6; test:
  `test/integration/saved_view_test.go` (the order, its cross-tenant negative); walk `views`.
- §4.7, UC-CNV-10 check 7 — specification: contract.md §7, application.md §7; stage: 7; test:
  `core/application/service/whiteboard/Boards_test.go` with a restricted parent;
  `apps/webapp/src/lib/navigation.test.ts`; walk `kompassscreens`.
- §4.7, UC-CNV-01 check 25 (#2023, #1998) — specification: data.md §7, clients.md §7; stage: 7;
  test: `test/integration/whiteboard_search_words_test.go` at 200 ms; walk `kompassscreens`.
- §4.7, UC-CNV-11 (#1983, #1984, #2013, #2012) — specification: application.md §7; stage: 7; test:
  `infrastructure/boardfile/Memory_test.go`, the `Tree` table test, the rich-text test, `hubctl`'s
  problem test.
- §4.7, UC-AST-06, UC-AST-11 — specification: security-performance.md §7; stage: 7; test: C1 load
  run, extended; a single-flight test with two readers in two time zones, only if point 70 is built.
- §4.8, UC-SYN-07 checks 1, 2 — specification: clients.md §8; stage: 8; test: the website's test
  that the page names each file pattern and its checksum from the site's content.
