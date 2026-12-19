# Open items — the data

The data of the concept [Open items](../README.md): each table the concept touches, today and as
targeted; the DDL of every migration; why an older server keeps working at every step of a rolling
update; backfills; the index behind every new query; the sqlc statements that change; budgets;
what the data catalogue, retention and erasure owe; and the stores on the device. Names and numbers
come from the ledger, [`README.md`](./README.md). What the ledger lacks is listed under "For the
ledger" at the end.

Everything here was read on `main` at `05ba18b48`. Line numbers of `db/schema.sql` are that
commit's. Nothing was run: no migration, no query plan, no test.

## How to read this file

- Sections are numbered by stage (ledger C-2). Inside a stage the tables follow the ledger's
  migration order (§2 of the ledger).
- Every migration follows `versioning-release.md` §4. Four of its rules decide most of the DDL
  below:
  1. a new column carries no inline `CHECK` or `REFERENCES`;
  2. a constraint on a released table is added `NOT VALID` and validated later, in a
     `-- +goose NO TRANSACTION` file or a file of its own;
  3. an index on a released table is built `CONCURRENTLY`;
  4. a backfill walks in batches, one transaction each, recording its place in `migration_cursor`.
- `test/architecture/migrationlocks_test.go` holds every migration above `lastReleasedMigration`
  (445 at `05ba18b48`; 475 once v0.11.0 is released) to rules 1 to 3 on the tables released before
  it. Every table in this file is such a table.
- Every migration ends with the forward-only `Down` block the repository uses
  (`0262_import_kinds.sql:10-17`). It is not repeated below.
- The migrator runs as the database owner; the application connects as `hubtask_app`, without
  `SUPERUSER` or `BYPASSRLS` (`versioning-release.md` §4, last rule). On a managed database the
  owner is neither superuser nor `BYPASSRLS` either, and `FORCE ROW LEVEL SECURITY` binds it
  (`db/migrations/0159_doors_read_across_tenants.sql:3-7`).
- `make gate-upgrade` runs the last release's binary and client on this build's schema, during the
  migration and after a rollback (`versioning-release.md` §4). The arguments below are what that
  gate proves.

## The migrations at a glance

| Number | Stage | Table or object | Kind | Section |
|---|---|---|---|---|
| 0476 | 7, built first | `import_run` | check widened, `NOT VALID` | §7.1 |
| 0477 | 7, built first | `import_run` | `VALIDATE` | §7.1 |
| 0478 | 2 | `data_subject_request` | columns, checks, open index | §2.2 |
| 0479 | 3 | `identity_provider` | column, function and policy dropped | §3.1 |
| 0480 | 3 | `container`, `saved_view`, `automation_rule` | backfill on a managed database | §3.2 |
| 0481 | 3 | `audit_log`, the four streams | two functions replaced | §3.3 |
| 0482 | 3 | `audit_log` | function added | §3.4 |
| 0483 | 3, conditional | `work_item` | concurrent index | §3.5 |
| 0484 | 3, conditional | `work_item` | concurrent index | §3.5 |
| 0485 | 5 | `idempotency_key` | nullable column | §5.1 |
| 0486 | 5, point 73 Part 1 | `realtime_document` | columns, check, function, triggers | §5.2 |
| 0487 | 5 | `whiteboard_version` | column, check | §5.3 |
| 0488 | 6 | `saved_view` | nullable column, check `NOT VALID` | §6.1 |
| 0489 | 6 | `saved_view` | `VALIDATE` | §6.1 |
| 0490 | 7, conditional | new tables for the inventory | decided by #1795's measurement | §7.4 |
| 0491 | 2, after 0478 | `media_object` | nullable column, check | §2.5 |
| 0492 | 5, point 73 Part 1 | `realtime_document` | `VALIDATE` | §5.2 |
| 0493 | 5, Part 1, conditional | `realtime_snapshot` | wider size check `NOT VALID` | §5.2 |
| 0494 | 5, Part 1, conditional | `realtime_snapshot` | `VALIDATE` | §5.2 |
| 0495 | 5, point 73 Part 2 | `page` | column `live_erasures`, check `NOT VALID` | §5.2 |
| 0496 | 5, point 73 Part 2 | `page` | `VALIDATE` | §5.2 |

0486 and 0492 to 0496 belong to the page-restore proposal, which the owner releases or defers on
its own (the concept's point 73): 0486 and 0492 to its Part 1, 0493 and 0494 to Part 1 only with
trial T-2's third outcome, 0495 and 0496 to its Part 2. A number whose part is deferred stays
unused. Stages 1, 4 and 8 have no migration. Stage 2's #2030, #1545 and #1515, stage 3's #1583 and
#1902, stage 5's #1964 and #1974, and stage 7's #2008 and #2023 change queries only.

---

## 1. Stage 1 — Supply chain and CI

Nothing in this stage.

#1762's memory of refused bearers is held in the server process for the length of a refusal's
`Retry-After` and is never written to the database (`analysis-s178.md`, D-1.1).

---

## 2. Stage 2 — Files, erasure and privacy

### 2.1 `media_object` and the reference tables (#2030) — no migration

**Today** (`db/schema.sql:2289-2319`): `ref_count integer NOT NULL DEFAULT 0`, `deleted_at`,
`unreferenced_since`; indexes `media_object_tenant_id_uq (tenant_id, id)` and
`media_object_reconcile_idx (tenant_id, status, ref_count, created_at)`; row-level security from the
tenant list (`:4234`). The trigger `media_object_keeps_workspace_picture` (`:3134-3153`) keeps a
workspace picture's object counted and unmarked.

Twelve places name an object. The recount reads the first eleven (`db/queries/Media.sql:99-119`);
the twelfth, an import's file, it does not read today:

| Source | Index on the media column | Delete rule |
|---|---|---|
| `item_attachment.media_id` | `item_attachment_media_idx` (`:2564`) | `RESTRICT` |
| `work_item.cover_media_id` | `wi_cover_media_idx` (`:1442`) | `RESTRICT` |
| `jumble_entry.attachments` (an array) | none | no key |
| `account.avatar_media_id` | none | `SET NULL` (`:2547-2548`) |
| `container.logo_media_id` | none | `SET NULL` (`:2551-2552`) |
| `workspace_picture.media_id` | `workspace_picture_media_idx` (`:3130`) | `CASCADE` |
| `whiteboard_media.media_id` | `whiteboard_media_object_idx` (`:2338`) | `CASCADE` |
| `whiteboard_template_media` | `whiteboard_template_media_object_idx` (`:2383`) | `CASCADE` |
| `page_media.media_id` | `page_media_object_idx` (`:2448`) | `CASCADE` |
| `cmdb_ci_media.media_id` | `cmdb_ci_media_object_idx` (`:8591`) | `CASCADE` |
| `media_version.earlier_media_id` | `media_version_earlier_idx` (`:2431`) | `CASCADE` |
| `import_run.media_id`, while the run is `PENDING` or `RUNNING` | none | no key (`:4037`) |

**The twelfth source.** An import names its file in `import_run.media_id` (`db/schema.sql:4037`)
with no foreign key, and no statement of the clean-up reads it. A confirmed import file has the
unreferenced grace of one hour (`ReconcileMedia.go:254-259`) and then the orphan grace; an import
still waiting in the queue after both loses its file, and `ImportEntries` refuses it
(`importer/ImportEntries.go:286`). Targeted: a run that is `PENDING` or `RUNNING` holds its file
in all four statements. A finished run holds nothing: its file is the sweep's, as
`backup-restore.md:685-691` says, a dry run's included, so a dry run confirmed after the grace is
refused as today. Two columns that name a file are not sources: `media_lock.media_id`
(`:2406-2411`), a lock on the file that goes with it by cascade, and
`data_subject_request.result_media_id`, unused (`:3514`).

**Targeted.** No column changes. Two statements are new and three change: `ClaimMediaObject` and
the revival of point 2 are new; `RecountMediaReferences` gains the twelfth source;
`TakeMediaOrphans` and `MediaUploadedBy` ask all twelve; and the two false comments are rewritten.
One list of the twelve sources serves the recount, the take, the revival and the erasure's own
file removal.

`ClaimMediaObject :execrows` (new, `db/queries/Media.sql`), the placement's guarded claim:

```sql
-- name: ClaimMediaObject :execrows
-- A placement claims the object in its own transaction: zero rows is an object marked for
-- deletion, which the caller answers media.not_found (UC-MED-03). Clearing the stamp is what keeps
-- a recount that waited on this row from marking it in the same pass.
UPDATE media_object SET ref_count = ref_count + 1, unreferenced_since = NULL
WHERE id = sqlc.arg('id')::uuid AND deleted_at IS NULL;
```

Every positive adjustment becomes this claim: the eight callers of `AdjustRefCount(+1)` and the
board, template and page placements (`application.md` §2.1). `AdjustMediaRefCount`
(`Media.sql:61-64`) keeps its text and serves only negative deltas. An `AdjustRefCount` that
refuses a marked row is not an alternative: it leaves `unreferenced_since` as it was, and a recount
that waited on the row then keeps the old stamp (`COALESCE`, `Media.sql:88-93`), so
`MarkMediaOrphans` marks the just-placed file in the same transaction.

**Boards, pages and templates count their files.** Today their placements insert the holding and
never move the counter (`WhiteboardRepository.go:628`, `WhiteboardTemplateRepository.go:247`,
`PageRepository.go:1219`), so between two recounts a file only a board shows has `ref_count = 0`
and `DeleteMediaObjectRow` (`Media.sql:66-70`) marks it on a person's *Delete*. With the claim at
every placement, the counter counts the holding from the moment it is written. No statement in
`db/queries/` removes a single holding of a board, a page or a template (only the backup import
empties the three tables); a holding goes with its board, page or template by cascade when that is
purged, and the next recount lowers the counter. A marked row that a reference still names can
then come only from the race the claim closes, from a placement of a pod of the previous release
during the update, or from a row marked before this build.

What a person sees: deleting by hand a file a board, a page or a template shows, a trashed one
included, is refused with `media.still_referenced`, as an attachment's file is today
(`DeleteMedia.go:89-96`). The file goes once nothing shows it: after the board, page or template is
purged and the next recount. The words of the code change to say so (`contract.md` §2.3).

`TakeMediaOrphans` (`Media.sql:145-152`) leaves out every marked row that a reference still names:

```sql
-- name: TakeMediaOrphans :many
-- Marked rows past their grace that nothing names any more. The bytes go before the rows, in the
-- same pass (ReconcileMedia); a row something still names is never taken.
SELECT m.id, m.storage_key
FROM media_object m
WHERE m.deleted_at IS NOT NULL AND m.deleted_at <= sqlc.arg('marked_before')
  AND NOT EXISTS (SELECT 1 FROM item_attachment a WHERE a.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM work_item w WHERE w.cover_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM jumble_entry j WHERE m.id = ANY(j.attachments))
  AND NOT EXISTS (SELECT 1 FROM account p WHERE p.avatar_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM container d WHERE d.logo_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM workspace_picture w WHERE w.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_media b WHERE b.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_template_media t WHERE t.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM page_media g WHERE g.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM cmdb_ci_media c WHERE c.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM media_version v WHERE v.earlier_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM import_run r
                  WHERE r.media_id = m.id AND r.status IN ('PENDING', 'RUNNING'))
ORDER BY m.deleted_at
LIMIT sqlc.arg('batch');
```

The revival of owner's point 2, option (1), is one statement in the plan's transaction. Its name is
not in the ledger; `ReviveReferencedMediaObjects` is proposed:

```sql
-- name: ReviveReferencedMediaObjects :execrows
-- A row marked after every server counted boards, pages and templates, that something still
-- names, is wanted: it comes back, and the next recount sets its count. A row marked before that
-- moment may be a person's Delete and stays marked (owner's point 2).
UPDATE media_object m SET deleted_at = NULL
WHERE m.deleted_at IS NOT NULL
  AND m.deleted_at > sqlc.arg('counted_everywhere')::timestamptz
  AND (EXISTS (SELECT 1 FROM item_attachment a WHERE a.media_id = m.id)
    OR EXISTS (SELECT 1 FROM work_item w WHERE w.cover_media_id = m.id)
    -- ... the other ten sources, as in TakeMediaOrphans
  );
```

**The moment the revival starts from.** Once every server counts boards, pages and templates, a
person's *Delete* of a file something shows is refused and never marks it. Before that, it can:
a *Delete* before the build marks a file a board placed since the last recount (the board's
holding is not counted, `Media.sql:66-70`), and so does a *Delete* through a server of the
previous release during the update. Nothing in the row tells such a mark from the race's or a
clean-up's. So the revival takes only rows marked after a moment at which no older server is
left:
- No table names the running servers, and a server's pool names only its role
  (`infrastructure/postgres/Pool.go:176`), so no server can see when the last older one stopped.
- The leader's clean-up writes one record in the instance journal at its first recount of each
  release: action `media.references_counted`, details `{release}`, the server's product version.
- A release runs only beside the one before it (`versioning-release.md` §4, where a contract step
  waits for release n+1 for the same reason). So the first record of the release after the one
  that brought the counting marks a moment at which every server counts. The revival passes that
  record's time as `counted_everywhere`.
- Until that record exists, the revival brings nothing back. A row marked before the moment stays
  marked under both options; the take never removes it while something names it (above).

After the moment no known path marks a shown file, so the revival is a safety net, and it never
brings back a file a person deleted by hand. An erasure's removal is a hard delete
(`Privacy.sql:510`), not a mark, so no revival reaches it. Both options count every marked row
that something still names, for the operator; with option (2) nothing is revived. The count is
logged with identifiers only (rule 10).

**The erasure's own file removal.** `MediaUploadedBy` (`db/queries/Privacy.sql:470-506`) answers
the files the erased person uploaded that nothing names, and `DiscardMedium` hard-deletes each row
after its bytes (`PrivacyRepository.go:937-951`, `Erasure.go:575-600`). Today it skips eight
sources and not `jumble_entry.attachments` or `media_version.earlier_media_id`. In the anonymising
mode the person's intake entries stay (`ReleaseIntakeOf`, `Privacy.sql:254-264`), and the files the
person attached to them lose their bytes and their row; a version the person saved of a colleague's
file goes, and its `media_version` row with it by cascade (`db/schema.sql:2428-2429`). Targeted:
the statement asks the same twelve sources as the recount, with one difference: the person's own
picture does not hold the file, because the erasure clears it in the same transaction
(`Privacy.sql:236`).

```sql
-- name: MediaUploadedBy :many
-- The files the person uploaded that nothing kept names: the recount's twelve sources, the
-- person's own picture excepted, which the erasure clears. A file a kept entry or a colleague's
-- version holds stays, under an uploader's identifier that names a former user or nobody.
SELECT m.id, m.storage_key
FROM media_object m
WHERE m.tenant_id = current_tenant_id()
  AND m.created_by = sqlc.arg('created_by')
  AND NOT EXISTS (SELECT 1 FROM item_attachment a WHERE a.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM work_item w WHERE w.cover_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM jumble_entry j WHERE m.id = ANY(j.attachments))
  AND NOT EXISTS (SELECT 1 FROM account p
                  WHERE p.avatar_media_id = m.id AND p.id <> sqlc.arg('created_by'))
  AND NOT EXISTS (SELECT 1 FROM container d WHERE d.logo_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM workspace_picture w WHERE w.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_media b WHERE b.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_template_media t WHERE t.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM page_media g WHERE g.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM cmdb_ci_media c WHERE c.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM media_version v WHERE v.earlier_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM import_run r
                  WHERE r.media_id = m.id AND r.status IN ('PENDING', 'RUNNING'));
```

The recount adds the same source to its sum (`Media.sql:99-119`):
`+ (SELECT count(*) FROM import_run r WHERE r.media_id = o.id AND r.status IN ('PENDING',
'RUNNING'))`.

The statement runs after the comments and writings go and before the account is anonymised or
removed (`Erasure.go:344-358`), so an entry the full deletion removes (`DiscardIntakeOf`) no longer
holds a file, and one the anonymisation keeps still does. UC-PRV-03's *Story* already says "media
nobody else uses is removed"; the code is corrected to it, and no sentence of the use case changes.

**One list of sources.** sqlc has no shared fragment, and a SQL function for the list would need a
migration the ledger has not reserved. A test holds the lists equal instead, and takes its list
from the schema, not from a list of its own: `test/architecture/media_reference_sources_test.go`
(new) reads `db/schema.sql` and collects every column that names a file — every column with a
foreign key to `media_object`, every `uuid` or `uuid[]` column whose name ends in `media_id`, and
`jumble_entry.attachments`, the one array that names files under another name. From that set it
takes out only the columns of a short list in the test, each with its reason (today
`media_lock.media_id` and `data_subject_request.result_media_id`). It then reads
`RecountMediaReferences`, `TakeMediaOrphans`, `ReviveReferencedMediaObjects` and `MediaUploadedBy`
and fails unless each names exactly the remaining pairs. A thirteenth column with a key or such a
name therefore fails the test until a statement or the list of exceptions names it.

The two false comments of `Media.sql:146-147` and `:155-156` are rewritten in the same step
(build.md §U.2 step 5).

**Rolling update.** No schema change, so nothing for an older server to meet. An older server's
attach still adds 1 without a guard, and its board, page and template placements still count
nothing; the new take never removes a row that a reference names, and the revival never brings back
a row an older server marked, because it takes only rows marked after the moment above. An older
server's reconciliation can still stall on a restricting key, and its erasure still removes a file a
kept entry holds, until the last older pod is gone (`analysis-s2.md` §2.1).

**Indexes.** Eight of the twelve sources have an index on the media column. Four have none:
`account.avatar_media_id`, `container.logo_media_id`, `jumble_entry.attachments` and
`import_run.media_id`. The analysis
called all of them indexed; that is corrected here. The take decides at most `BatchSize` (100)
marked rows a pass, and PostgreSQL can answer each `NOT EXISTS` over the four unindexed sources as
one anti-join over the workspace's rows of that table, the scan the recount already makes of the
first three tables every pass (`Media.sql:91-123`); `import_run` is one more such scan, of a
workspace's imports. `MediaUploadedBy` reads the person's uploads
once per erasure, in a job. No index is added before the race test's plan shows the take as the
pass's cost (AGENTS.md, "Style").

**Budget.** One indexed `UPDATE` per placement (one row by primary key). The take adds at most one
scan each of `account`, `container`, `jumble_entry` and `import_run` per pass for the workspace; the
erasure adds two more anti-joins per erased account. Not measured.

**Retention and erasure.** Unchanged in rule. `data-protection.md` §5's sentence "marking cannot be
undone" becomes false with option (1) and is rewritten in the step (owner's point 2). The storage
usage trigger `media_object_usage_updated` (`db/schema.sql:5863-5865`) counts a revived row's bytes
again, which is what the workspace holds. The catalogue's row for `media_version`
(`data-catalog.md:198`) already says the earlier version is kept while the file lives; the erasure
now keeps it too.

### 2.2 `data_subject_request` — migration 0478 (#1615)

**Today** (`db/schema.sql:3499-3529`):
- columns `id`, `tenant_id`, `subject_account_id`, `subject_email`, `kind`, `status`,
  `erasure_mode`, `received_at`, `due_at`, `completed_at`, `handled_by`, `rejection_reason`,
  `result_media_id`, `scope`, `target_id`, `result_archive`, `notes`, `original_due_at`,
  `extension_reason`, `informed_on`;
- `status text NOT NULL DEFAULT 'RECEIVED' CHECK (status IN ('RECEIVED','IN_PROGRESS','COMPLETED',
  'REJECTED'))` (`:3506-3507`), an inline column check from `0001_init.sql:696-697`;
- `dsr_extension_whole_check` (`:3525-3526`);
- indexes `dsr_open_idx (tenant_id, status, due_at) WHERE status IN ('RECEIVED','IN_PROGRESS')`
  (`:3528-3529`) and `dsr_tenant_id_uq (tenant_id, id)` (`:3534`);
- row-level security from the tenant list (`:4241`), the standard `tenant_isolation` policy.

The inline check carries PostgreSQL's default name for a column constraint,
`data_subject_request_status_check`. No migration names it, so the name was not read in the
repository; it follows the same rule as `media_object_status_check`, which `0308` and `0343`
replace by that name (`0343_media_unscannable.sql:14`). The migration's test proves it: a
`BLOCKED` insert fails while the old check stands (build.md §2 step 1). This settles the ledger's
open item on the name (ledger §8) by precedent; the test confirms it.

**Targeted.** Three nullable columns for the refusal, the widened status check, two checks on the
refusal, and an open index that counts a waiting case as open.

```sql
-- 0478_data_subject_request_blocked.sql
-- A case the job cannot carry on waits with its reason (#1615, UC-PRV-03 check 5): the state
-- BLOCKED, and the refusal as a code, its parameters (counts only) and its moment.
--
-- Expand only (rule 12): three nullable columns the previous release neither reads nor writes;
-- the checks added NOT VALID and validated outside the transaction that added them, so neither
-- holds a lock through a scan. A pod of the previous release never writes BLOCKED or a refusal.

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE data_subject_request
  ADD COLUMN IF NOT EXISTS refusal_code   text,
  ADD COLUMN IF NOT EXISTS refusal_params jsonb,
  ADD COLUMN IF NOT EXISTS refused_at     timestamptz;

-- +goose StatementBegin
DO $checks$
BEGIN
  ALTER TABLE data_subject_request DROP CONSTRAINT IF EXISTS data_subject_request_status_check;
  ALTER TABLE data_subject_request ADD CONSTRAINT data_subject_request_status_check
    CHECK (status IN ('RECEIVED','IN_PROGRESS','BLOCKED','COMPLETED','REJECTED')) NOT VALID;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'dsr_refusal_whole_check') THEN
    ALTER TABLE data_subject_request ADD CONSTRAINT dsr_refusal_whole_check
      CHECK (num_nulls(refusal_code, refusal_params, refused_at) IN (0, 3)) NOT VALID;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'dsr_refusal_state_check') THEN
    ALTER TABLE data_subject_request ADD CONSTRAINT dsr_refusal_state_check
      CHECK (refusal_code IS NULL OR status IN ('BLOCKED','REJECTED')) NOT VALID;
  END IF;
END
$checks$;
-- +goose StatementEnd

ALTER TABLE data_subject_request VALIDATE CONSTRAINT data_subject_request_status_check;
ALTER TABLE data_subject_request VALIDATE CONSTRAINT dsr_refusal_whole_check;
ALTER TABLE data_subject_request VALIDATE CONSTRAINT dsr_refusal_state_check;

CREATE INDEX CONCURRENTLY IF NOT EXISTS dsr_open_v2_idx
  ON data_subject_request (tenant_id, status, due_at)
  WHERE status IN ('RECEIVED','IN_PROGRESS','BLOCKED');
DROP INDEX CONCURRENTLY IF EXISTS dsr_open_idx;
```

The drop and the re-add of the status check sit in one `DO` block, so they commit together: no
moment exists in which the column has no check. The block's lock is momentary, because both
constraints are `NOT VALID`.

**The refusal's one shape,** the same in `contract.md` §2.1 and `application.md` §2.2:
- it is present while a case is `BLOCKED`, and it stays on a case rejected from `BLOCKED`, so the
  rejected case still says why it waited; a case rejected from any other state has none;
- *Start again* (`BLOCKED → IN_PROGRESS`) clears it;
- `refusal_params` is a JSON object whose values are whole numbers, the counts the code names
  (`{"rules": 2}`); the domain holds them as integers, and the wire carries each as a string, as
  every problem parameter is carried (rule 8; `Erasure.go:156`, `:223` write them with
  `strconv.Itoa`);
- `dsr_refusal_state_check` admits a refusal on `BLOCKED` and `REJECTED` only, which is exactly
  this rule.

**Rolling update, step by step.**

1. *0478 applied, every pod old.* The old binary never writes the new columns or `BLOCKED`
   (`statusKnown`, `core/application/service/privacy/Requests.go:561-568`). Every row it writes
   passes the wider check. Its open-state queries name `('RECEIVED','IN_PROGRESS')`
   (`db/queries/Privacy.sql:61`, `:79`, `:102`); the planner proves that predicate implies the new
   index's, so `dsr_open_v2_idx` serves them as `dsr_open_idx` did. The table holds a few rows per
   workspace, so even a sequential scan answers in time.
2. *Old and new pods side by side.* A new pod writes `BLOCKED` with its refusal. An old pod reads
   the state as text; its list and the alert count (`OverdueRequestCount`) leave a waiting case out
   for the minutes of the update, and its `PATCH` from `BLOCKED` is refused by `CanMoveTo` with
   `privacy.transition_refused`. Decided as acceptable: open point 43.
3. *Every pod new.* Nothing further; no contract step follows.

The ledger's choice C-5 lists only 0476/0477 and 0488/0489 as widened checks; 0478 widens one too
and keeps both halves in one file, in 0343's shape. See "For the ledger".

**Queries** (`db/queries/Privacy.sql`):
- `BlockDataSubjectRequest :execrows` (new, ledger §4.1): sets `status = 'BLOCKED'` and the three
  refusal columns, `WHERE id = $id AND tenant_id = current_tenant_id() AND status = 'IN_PROGRESS'`;
  zero rows is a case another writer moved.
- `ListDataSubjectRequests` (`:79`), `OverdueRequestCount` (`:102`) and `ExtendDataSubjectRequest`
  (`:61`) name `('RECEIVED','IN_PROGRESS','BLOCKED')`.
- `CompleteReappliedErasure` (`:773`) names the same three states. Not in the analysis: a case
  blocked before the recovery point and completed after it must still be completable by
  `reapplyErasures`. Named for the builder to confirm in the step's brief.
- `FindDataSubjectRequest` and `ListDataSubjectRequests` select the three refusal columns.
- `UpdateDataSubjectRequest` (`:33-43`) clears the refusal on *Start again*
  (`BLOCKED → IN_PROGRESS`) and keeps it on a rejection from `BLOCKED`: `refusal_code`,
  `refusal_params` and `refused_at` become arguments of the statement, so the whole case is still
  written back in one statement.

**Indexes.** `dsr_open_v2_idx` serves every open-state read. `BlockDataSubjectRequest` reads by
primary key.

**Backfill.** None: existing cases keep their states.

**Backup.** `data_subject_request` is in no export statement (`db/queries/BackupExport.sql`, read:
no match), so the archive is unchanged. #1515 is what brings cases back after a recovery (§2.4).

**Data catalogue.** A new row for the case's reason: `data_subject_request.refusal_code`,
`refusal_params`, `refused_at`, `NON_PERSONAL` (a message code, counts and a moment; the person is
the case's own row 214). Retention and erasure follow the case.

**Budget.** One small-table migration. The analysis counts eight indexed statements more per erased
account for the sign-in step; with the file stores and the calendar's pending authorisations it is
eleven (§2.3).

### 2.3 The erasure's sign-in step (#1545) — no migration

**Today.** `RevokeCredentials` (`infrastructure/postgres/PrivacyRepository.go:610-640`) deletes
access tokens, calendar feeds, sync devices and passkeys, and ends the invitation. It runs before
the plan's kept check (`Erasure.go:267-275`). `account_mfa`, `account_recovery_code`,
`account_password_history`, `account_identity`, open sessions and `oauth_grant` stay after an
anonymising erasure (`analysis-s2.md`, #1545). So do `file_store_connection` (the person's login on
their file server and the sealed app password or refresh token) and `file_store_authorization`
(`db/schema.sql:7976-8008`): both go only by `ON DELETE CASCADE` with the account, and an
anonymising erasure keeps the account row. No statement in `db/queries/Privacy.sql` and nothing in
`core/application/service/privacy/` names them. The same holds for `calendar_push_authorization`
(`db/schema.sql:7942-7954`): a pending authorisation of the person's calendar, holding a sealed
verifier, which goes only by cascade with the account; its `feed_id` has no key, so deleting the
feed leaves it. Its own sweep removes it only after `expires_at`
(`DeleteExpiredCalendarPushAuthorizations`, `db/queries/CalendarPush.sql:78-79`).

**Targeted.** The step `EndSignIn` (ledger §4.2) runs inside the erasure's transaction, after the
refusals. Two of its parts run for every erasure, a kept account's included, for the reason
`Erasure.go:267-269` gives for tokens (no evidence, and no hold reaches them): the file store
connections and the pending file store and calendar authorisations act for the person on another
server. The rest runs for an account anonymised or deleted. It reuses these statements, all under
the tenant's row-level security:
- `DisableMfa` (`db/queries/Session.sql:457`), `DeleteRecoveryCodes` (`:471`);
- `RevokeAllSessionsForAccount` (`:181`);
- `UnlinkAccountIdentities` (`db/queries/IdentityProvider.sql:284-288`);
- the passkeys' and tokens' statements `RevokeCredentials` runs today.

Five statements are new. Their names are not in the ledger; proposed:
- `DeletePasswordHistoryOfAccount :execrows` —
  `DELETE FROM account_password_history WHERE account_id = $1`. `TrimPasswordHistory`
  (`db/queries/Password.sql:45`) removes only what lies beyond the newest ten.
- `RevokeOauthGrantsOfAccount :execrows` —
  `UPDATE oauth_grant SET revoked_at = $at WHERE account_id = $1 AND revoked_at IS NULL`;
  `RevokeOauthGrant` (`db/queries/Oauth.sql:66-69`) revokes one grant by its identifier.
- `DeleteFileStoreConnectionsOfAccount :execrows` —
  `DELETE FROM file_store_connection WHERE tenant_id = current_tenant_id() AND account_id = $1`;
  `DeleteFileStoreConnection` (`db/queries/FileStoreConnection.sql:34`) removes one by its
  identifier. Served by `file_store_connection_account_idx` (`db/schema.sql:7992`).
- `DeleteFileStoreAuthorizationsOfAccount :execrows` — the same for `file_store_authorization`, to
  which `hubtask_app` holds `DELETE` (`:8020`). The table has no index by account; it holds only
  authorisations that have not expired, which its sweep removes.
- `DeleteCalendarPushAuthorizationsOfAccount :execrows` —
  `DELETE FROM calendar_push_authorization WHERE tenant_id = current_tenant_id() AND account_id =
  $1`; `TakeCalendarPushAuthorization` (`CalendarPush.sql:66-69`) removes one by its state. No
  index by account; the table holds only authorisations that have not expired.

What a legal hold's kept account keeps is owner's point 4; with option (1) the passkeys stay and
the step skips `DeletePasskeysOfAccount` for a kept account. The file stores go either way.

`dsr.erased` gains seven counts: second factors, recovery codes, earlier passwords, provider links,
sessions, app grants, and the connections to other services: file store connections with their
pending authorisations, and pending calendar authorisations.

**Indexes.** Each statement filters `account_id` within the tenant. The indexes of these tables
were not read one by one, except the two named above; each table holds few rows per account. Read
in the step's plan test.

**Data catalogue.** Rows `data-catalog.md:47`, `:48`, `:49`, `:51`, `:58`, `:60`, `:63` gain
"removed (revoked) by an erasure in either mode", with point 4's answer for a kept account (ledger
§6, stage 2). The row of the file store connections (`data-catalog.md:200`) gains "removed by an
erasure in either mode, a kept account's included" in its erasure column.

**Test.** `PG2_deletion_test.go`'s sweep of the anonymising mode names both file store tables, and
the repository test of `EndSignIn` seeds a connection, a file store authorisation and a calendar
authorisation and finds none after an anonymisation, another workspace's untouched.

### 2.4 Cases after a point-in-time recovery (#1515) — no migration

**Today.** `RecoveredErasureCases` (`db/queries/Privacy.sql:782-800`) reads, from the temporary
cluster, the erasure cases completed after the recovery point; `InsertRecoveredErasureCase`
(`:747-761`) writes one back; `CompleteReappliedErasure` (`:763-773`) completes it. `hubctl` reads
the temporary cluster through `postgres.ReadRecoveredErasures`
(`cmd/hubctl/ErasureReapply.go:28-32`).

**Targeted** (after owner's point 12, option (1)). The insert names existing columns, the refusal
columns of 0478 included, so 0478 is built first (`analysis-s2.md` §2.3). New statements, names not
in the ledger, proposed:
- `RecoveredDataSubjectRequests :many` — on the temporary cluster, the workspace's cases received
  after the point, completed after it, or named by a `dsr.*` trail entry after it (`audit_log`
  read through `audit_action_idx (tenant_id, action, occurred_at DESC)`, `db/schema.sql:3444`). The
  workspace is named in the statement as well as by row-level security, for
  `RecoveredErasureCases`' reason (the operator may connect with a role that bypasses the policy).
- `InsertRecoveredCase :execrows` — every kind, with its own identifier, state, deadline and
  extension, `ON CONFLICT (id) DO NOTHING`.
- `AdvanceRecoveredCase :execrows` — moves a held case to the later state only where the held one
  is earlier.

A completed restriction sets the account `RESTRICTED` again through the statement the restriction
uses today; that statement's name was not read.

**Indexes.** By primary key on the recovered database. The temporary cluster's read scans the
workspace's cases, a few rows.

**Budget.** Batches of 1000, as `reapplyBatch` (`cmd/hubctl/ErasureReapply.go:24`). Nothing runs
during a rolling update: the procedure runs with traffic closed (`backup-restore.md` §8.5).

### 2.5 Pictures (#1903, #1904), the board's own copy and the first place (#1963) — migration 0491

`storage.Inspection` gains `Width` and `Height` in memory (ledger §4.1); nothing is stored for
pictures. Pictures already stored as video or audio are left as they are (`analysis-s2.md` §2.4).
#1963's copy is a new `media_object` row through the existing copy path (D-42) and counts against
the workspace's storage ceiling.

**The first place.** An office file edited without a named holder asks the right only at the place
it was first put (`application.md` §2.6). No column records that place today: the holding tables
`item_attachment`, `whiteboard_media` and `page_media` hold no time and no placer
(`db/schema.sql:2328-2337`, `:2436-2446`, `:2553-2563`), and the upload names no target
(`MediaUploadRequest`, `api/openapi.yaml:42280-42306`). The smallest addition is one nullable
column:

```sql
-- 0491_media_first_holder.sql
-- The place an object was first put (#1963): an office file edited without a named holder is
-- asked there only. Written once, by the first placement's claim; empty for an object placed before
-- this migration. Additive and nullable: a pod of the previous release neither reads nor writes it.

-- +goose Up
ALTER TABLE media_object ADD COLUMN first_holder text
  CONSTRAINT media_object_first_holder_check
  CHECK (first_holder ~ '^(item|whiteboard|page|ci):[0-9a-f-]{36}$');
```

`ClaimMediaObject` (§2.1) writes it at an entry's, a board's, a page's and an inventory object's
placement: `first_holder = COALESCE(first_holder, sqlc.narg('holder'))`; the other claims pass
`NULL`. No backfill: for an object placed before the build the place is its one holder where it
has one, and none where it has several (§2.1's sources, read at the edit). Nothing is copied or
deleted. The check is new on a new column, so it holds from the start without `NOT VALID`.
Number: 0491 is built in stage 2 and keeps the last number, so that no other number moves; the
migrator applies files out of order (`cmd/migrate/main.go:231`).

### 2.6 #1882 and #1962

#1962: nothing, unless owner's point 15 chooses to clear `covered_by`.

#1882 with owner's point 14, option (2): a statement that removes the earlier change records of a
deleted text-bearing record. `change_log` is partitioned (`db/schema.sql:3879-3897`) and has no
index by entity: `change_log_pull_idx (tenant_id, seq) INCLUDE (entity, entity_id, op)` (`:3898`)
and `change_log_container_idx (tenant_id, container_id, seq)` (`:4001`). Removing one entity's
records would scan the workspace's log of the offline window. Such an index needs a migration on a
partitioned table (`ON ONLY` the parent, then built on each partition by the migrator,
`versioning-release.md` §4), and the ledger reserves no number for it. See "For the ledger". With
options (1) and (3) nothing changes here.

---

## 3. Stage 3 — The audit trail, the managed database, restore and the recovery doors

### 3.1 `identity_provider` — migration 0479 (#1134)

**Today** (`db/schema.sql:805-853`): the column `offered_workspaces integer NOT NULL DEFAULT 0`
with its comment (`:828-831`); the function `move_provider_offer(uuid, integer)` (`:5290-5300`); the
policy `doors_write ON identity_provider FOR UPDATE TO CURRENT_USER USING (tenant_id IS NULL)`,
created by `0159_doors_read_across_tenants.sql:44-46` and not mirrored in `db/schema.sql` (P-30).
Row-level security: `tenant_read`, `tenant_write`, `installation_write` (`:4289-4298`), and
`doors_read` from 0159, which stays.

Nothing reads the column: every provider query computes `count_provider_offers(id) AS
offered_workspaces` (`db/queries/IdentityProvider.sql:20`, `:33`, `:75`, `:113`, `:131`). The same
five lines stand at the tag `v0.10.2` (read with `git grep v0.10.2`), and no statement there names
the column or the function otherwise. The Go field `OfferedWorkspaces` of the provider rows comes
from the computed alias and stays; the table model's field
(`infrastructure/postgres/sqlc/models.go:2041`) goes with `make generate`.

**Targeted.**

```sql
-- 0479_drop_provider_offer_count.sql
-- The stored count of an offered provider (ADR-0076 §1), unread since 0115 counts it where it is
-- read (ADR-0077 §1): the column, the function that moved it and the owner's write policy that
-- only the function needed (0159). No binary of v0.10.2 or later names any of them.

-- +goose Up
DROP POLICY IF EXISTS doors_write ON identity_provider;
DROP FUNCTION IF EXISTS move_provider_offer(uuid, integer);
ALTER TABLE identity_provider DROP COLUMN IF EXISTS offered_workspaces;
```

`db/schema.sql` loses `:828-831` and the function's block in the same commit (build.md §3 step 4).

**Rolling update.** This is a contract step. `versioning-release.md` §4 allows a drop once no binary
that can still run names the object. The previous release names none of the three: read at the tag
`v0.10.2`, the last one tagged, and at `05ba18b48`, whose v0.11.0 notes (`docs/releases/v0.11.0.md`)
point 6 recommends releasing first; at both, the only use is the computed alias
(`db/queries/IdentityProvider.sql:20`, `:33`, `:75`, `:113`, `:131`). Once v0.11.0 is released,
`lastReleasedMigration` in `migrationlocks_test.go` becomes 475, and the argument still holds.
`DROP COLUMN` takes a brief `ACCESS EXCLUSIVE` lock on a table of a handful of rows and rewrites
nothing. An old pod's provider queries keep answering, because the alias is
computed by `count_provider_offers`.

**Other effects.** `test/integration/managed_doors_test.go:172-189` calls the dropped function and
loses that part on purpose (build.md §3 step 4). The data catalogue's row (`data-catalog.md:52`)
does not name the count; nothing changes there.

### 3.2 `container`, `saved_view`, `automation_rule` — migration 0480 (#1928)

**Today.** `0336_stable_keys_backfill.sql:21-74` walks hubs without a handle and saved views and
rules without a key, and lets the triggers of 0293 draw them. It created no policy, so on a
managed database the walk saw no row and reported success (P-23). The triggers read only the same
three tables (`analysis-s3.md` §1, #1928). Columns: `container.handle`, `saved_view.key`
(`db/schema.sql:2627`), `automation_rule.key`. Row-level security: the tenant list
(`:4231`, `:4235`, `:4236`).

**Targeted.** The same walk again, with the policies of 0459 for its length.

```sql
-- 0480_stable_keys_backfill_managed.sql
-- 0336's walk again (#1928): on a managed database its owner is neither superuser nor BYPASSRLS,
-- FORCE hid every row from it, and the walk found nothing. The owner gives itself a policy on the
-- three tables for the walk's length, as 0459 does; a killed run's policies are dropped first.
-- On a database where 0336 did its work the walk finds no row.
--
-- Outside a transaction and committed every 500 rows, each walk recording its place in
-- migration_cursor (versioning-release.md §4). No version rises: 0336 raised none.

-- +goose NO TRANSACTION

-- +goose Up

-- +goose StatementBegin
DO $backfill$
DECLARE
  unrestricted boolean;
  walk         text;
  saved        text;
  batch        uuid[];
  one          uuid;
  after_ts     timestamptz;
  last_id      uuid;
BEGIN
  DROP POLICY IF EXISTS keys_backfill ON container;
  DROP POLICY IF EXISTS keys_backfill ON saved_view;
  DROP POLICY IF EXISTS keys_backfill ON automation_rule;
  SELECT rolsuper OR rolbypassrls INTO unrestricted FROM pg_roles WHERE rolname = current_user;
  IF NOT unrestricted THEN
    EXECUTE 'CREATE POLICY keys_backfill ON container TO CURRENT_USER '
         || 'USING (true) WITH CHECK (true)';
    EXECUTE 'CREATE POLICY keys_backfill ON saved_view TO CURRENT_USER '
         || 'USING (true) WITH CHECK (true)';
    EXECUTE 'CREATE POLICY keys_backfill ON automation_rule TO CURRENT_USER '
         || 'USING (true) WITH CHECK (true)';
  END IF;
  COMMIT;

  FOREACH walk IN ARRAY ARRAY['0480_stable_keys_hubs', '0480_stable_keys_views',
                              '0480_stable_keys_rules'] LOOP
    SELECT position INTO saved FROM migration_cursor WHERE name = walk;
    after_ts := coalesce(split_part(saved, '|', 1)::timestamptz, '-infinity');
    last_id := coalesce(split_part(saved, '|', 2)::uuid, '00000000-0000-0000-0000-000000000000');
    LOOP
      IF walk = '0480_stable_keys_hubs' THEN
        SELECT array_agg(id ORDER BY created_at, id), max(created_at) INTO batch, after_ts
          FROM (SELECT id, created_at FROM container
                WHERE type = 'HUB' AND handle IS NULL AND (created_at, id) > (after_ts, last_id)
                ORDER BY created_at, id LIMIT 500) AS page;
      ELSIF walk = '0480_stable_keys_views' THEN
        SELECT array_agg(id ORDER BY created_at, id), max(created_at) INTO batch, after_ts
          FROM (SELECT id, created_at FROM saved_view
                WHERE key IS NULL AND (created_at, id) > (after_ts, last_id)
                ORDER BY created_at, id LIMIT 500) AS page;
      ELSE
        SELECT array_agg(id ORDER BY created_at, id), max(created_at) INTO batch, after_ts
          FROM (SELECT id, created_at FROM automation_rule
                WHERE key IS NULL AND (created_at, id) > (after_ts, last_id)
                ORDER BY created_at, id LIMIT 500) AS page;
      END IF;
      EXIT WHEN batch IS NULL;
      last_id := batch[array_upper(batch, 1)];

      FOREACH one IN ARRAY batch LOOP
        IF walk = '0480_stable_keys_hubs' THEN
          UPDATE container
             SET handle = container_free_handle(tenant_id, container_handle_base(name), id)
          WHERE id = one AND handle IS NULL;
        ELSIF walk = '0480_stable_keys_views' THEN
          -- Setting the key to NULL draws it through 0293's trigger.
          UPDATE saved_view SET key = NULL WHERE id = one AND key IS NULL;
        ELSE
          UPDATE automation_rule SET key = NULL WHERE id = one AND key IS NULL;
        END IF;
      END LOOP;

      INSERT INTO migration_cursor (name, position, updated_at)
      VALUES (walk, after_ts::text || '|' || last_id::text, clock_timestamp())
      ON CONFLICT (name) DO UPDATE
        SET position = EXCLUDED.position, updated_at = EXCLUDED.updated_at;
      COMMIT;
    END LOOP;
    DELETE FROM migration_cursor WHERE name = walk;
    COMMIT;
  END LOOP;

  DROP POLICY IF EXISTS keys_backfill ON container;
  DROP POLICY IF EXISTS keys_backfill ON saved_view;
  DROP POLICY IF EXISTS keys_backfill ON automation_rule;
  COMMIT;
END $backfill$;
-- +goose StatementEnd
```

**How it runs on a managed database.** The owner holds no superuser right and no `BYPASSRLS`. It
owns the three tables, so it may create a policy on them; the policy names `CURRENT_USER`, the
owner, and nobody else. `hubtask_app` is not named, and its policies, grants and `FORCE` stay as
they are. The policies live from the first `COMMIT` to the last; a run killed between them leaves
them, and the next run drops them first (0459's discipline).

**Rolling update.** The old binary reads `handle` and `key` and treats `NULL` as it does today;
filling them changes nothing for it. Each batch commits, so no row lock outlives 500 rows. Writers
of the three tables proceed between batches. A hub or view created meanwhile gets its key from the
trigger and is not in the walk (`key IS NULL` is false).

**Indexes.** The walk reads by `(created_at, id)` with a `NULL` filter. On a database where 0336
worked it reads each table once and finds nothing; on a managed one it touches each row once. No
index is added for a one-time walk.

**Budget.** One pass over three tables. Not measured; the test of build.md §3 step 5 runs it as the
migrator role at 0292 with a seeded workspace.

### 3.3 `audit_log` and the streams — migration 0481 (#1534)

**Today.**
- `audit_log` (`db/schema.sql:3403-3427`), partitioned by `occurred_at`, primary key
  `(tenant_id, occurred_at, seq)`; the default partition `audit_log_default` (`:3433`); indexes
  `audit_id_uq`, `audit_seq_uq`, `audit_seq_idx`, `audit_time_idx (tenant_id, occurred_at DESC)`,
  `audit_action_idx`, `audit_actor_idx`, `audit_target_idx` (`:3435-3446`); the immutability
  triggers, which let a row fall only while `hubtask.trail_purge` names its workspace
  (`:3452-3467`).
- Row-level security on the parent (`:4276-4282`) and on every partition, the default included,
  under `FORCE` (`:4358-4377`). The application role may only insert and read (`:4395-4396`).
- `drop_audit_partition(integer)` (`:5606-5695`): returns `unreadable` and drops nothing unless the
  owner is superuser or `BYPASSRLS` (`:5621-5628`); reads the hold check and the per-workspace
  counts across workspaces (`:5658-5676`); counts the default's aged rows (`:5686-5690`).
- `drop_stream_partition(text, integer)` (`:5537-5599`): counts a month's rows with
  `SELECT count(*) FROM <partition>` (`:5588`), which `FORCE` hides from a managed database's owner
  (P-22), so it reports zero there.
- The owner reads `tenant` and `legal_hold` across workspaces through `doors_read`
  (`0159_doors_read_across_tenants.sql:29-40`).

**Targeted.** The content depends on owner's point 3 (ledger §2, note on 0481).

- **Option B (recommended).** Both functions read one workspace at a time, as that workspace: inside
  the definer function, `set_config('app.tenant_id', <workspace>, true)` before each read of a
  partition, so the partition's own `tenant_isolation` policy admits that workspace's rows on every
  database; the caller's value is restored before the function returns. No policy is added. The
  `unreadable` guard is removed.
- **Option A.** No function change; a read policy per month instead: `doors_read ON <partition> FOR
  SELECT TO CURRENT_USER USING (true)` on every existing partition and the default, added by
  `ensure_audit_partition` for every new one. The DDL is written only if the owner chooses A.
- **Option C.** 0481 is not written; the number stays unused.

The DDL for option B:

```sql
-- 0481_audit_trail_read_per_workspace.sql
-- The trail's period on every database (#1534, UC-AUD-07 checks 3 and 4): the drop asks each
-- partition one workspace at a time, as that workspace, so the partition's own policy admits the
-- rows under FORCE, where the owner is neither superuser nor BYPASSRLS. No standing read across
-- workspaces is added (owner's point 3, option B). The stream drop counts its evidence the same
-- way (P-22). The caller's workspace setting is restored before each function returns.
--
-- Forward-only and safe for a rolling update: the same signatures; a pod of the previous release
-- gets real drops where it got `unreadable`, which its leader already handles.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION drop_audit_partition(default_days integer) RETURNS TABLE (
  part text, part_month date, workspace uuid, entries bigint, outcome text
)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  caller    text := coalesce(current_setting('app.tenant_id', true), '');
  horizon   integer;
  cutoff    timestamptz;
  everyone  uuid[];
  held      uuid[];
  one       uuid;
  n         bigint;
  aged      bigint := 0;
  candidate record;
  is_held   boolean;
  any_rows  boolean;
BEGIN
  IF default_days <= 0 THEN
    RETURN;
  END IF;

  PERFORM set_config('hubtask.retention_scan', 'on', true);
  SELECT GREATEST(
    default_days,
    coalesce((SELECT max(p.retain_days) FROM retention_policy p WHERE p.data_kind = 'AUDIT'), 0),
    coalesce((SELECT max(r.retain_days + coalesce(r.then_after_days, 0) + r.grace_days)
              FROM retention_rule r WHERE r.data_kind = 'AUDIT' AND r.enabled), 0)
  ) INTO horizon;
  PERFORM set_config('hubtask.retention_scan', '', true);
  cutoff := now() - make_interval(days => horizon);

  -- Read once, before any workspace setting changes: tenant and legal_hold are read through the
  -- owner's doors_read (0159) on a managed database.
  SELECT coalesce(array_agg(t.id ORDER BY t.id), '{}') INTO everyone FROM tenant t;
  SELECT coalesce(array_agg(DISTINCT h.tenant_id), '{}') INTO held
  FROM legal_hold h WHERE h.scope_kind = 'TENANT' AND h.released_at IS NULL;

  FOR candidate IN
    SELECT c.relname AS name,
           (regexp_match(pg_get_expr(c.relpartbound, c.oid),
                         'FROM \(''([^'')]+)''\)'))[1] AS lower_bound,
           (regexp_match(pg_get_expr(c.relpartbound, c.oid),
                         'TO \(''([^'')]+)''\)'))[1] AS upper_bound
    FROM pg_class c
    JOIN pg_inherits i ON i.inhrelid = c.oid
    JOIN pg_class p ON p.oid = i.inhparent
    WHERE p.relname = 'audit_log'
      AND pg_get_expr(c.relpartbound, c.oid) NOT LIKE 'DEFAULT%'
    ORDER BY c.relname
  LOOP
    IF candidate.upper_bound IS NULL OR candidate.upper_bound::timestamptz > cutoff THEN
      CONTINUE;
    END IF;

    is_held := false;
    FOREACH one IN ARRAY held LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      EXECUTE format('SELECT EXISTS (SELECT 1 FROM %I WHERE tenant_id = $1)', candidate.name)
        INTO is_held USING one;
      EXIT WHEN is_held;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    IF is_held THEN
      part := candidate.name; part_month := candidate.lower_bound::date;
      workspace := NULL; entries := NULL; outcome := 'held';
      RETURN NEXT;
      CONTINUE;
    END IF;

    any_rows := false;
    FOREACH one IN ARRAY everyone LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      EXECUTE format('SELECT count(*) FROM %I WHERE tenant_id = $1', candidate.name)
        INTO n USING one;
      IF n > 0 THEN
        any_rows := true;
        part := candidate.name; part_month := candidate.lower_bound::date;
        workspace := one; entries := n; outcome := 'dropped';
        RETURN NEXT;
      END IF;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    IF NOT any_rows THEN
      part := candidate.name; part_month := candidate.lower_bound::date;
      workspace := NULL; entries := 0; outcome := 'dropped';
      RETURN NEXT;
    END IF;

    EXECUTE format('ALTER TABLE audit_log DETACH PARTITION %I', candidate.name);
    EXECUTE format('DROP TABLE %I', candidate.name);
  END LOOP;

  IF to_regclass('public.audit_log_default') IS NOT NULL THEN
    FOREACH one IN ARRAY everyone LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      SELECT count(*) INTO n FROM audit_log_default d
      WHERE d.tenant_id = one AND d.occurred_at < cutoff;
      aged := aged + n;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    part := 'audit_log_default'; part_month := NULL; workspace := NULL;
    entries := aged; outcome := 'default_aged';
    RETURN NEXT;
  END IF;
  RETURN;
END $$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION drop_audit_partition(integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION drop_audit_partition(integer) TO hubtask_app;
```

`drop_stream_partition(text, integer)` keeps its body (`db/schema.sql:5537-5597`) with one change:
the evidence count at `:5588` becomes the same loop over `everyone`, summing
`SELECT count(*) FROM <partition> WHERE tenant_id = $1` as each workspace. The array is read once
before the candidate loop; the caller's setting is restored after each count. Its `REVOKE` and
`GRANT` are repeated as above.

**Why every statement names the workspace twice.** On a superuser database (Compose) row-level
security does not bind the owner, so the setting changes nothing there; the `tenant_id = $1`
predicate is what keeps each count to its workspace. On a managed database the setting is what
admits the rows. One body serves both, so CI's superuser runs prove the managed path's logic too
(`analysis-s3.md` O1).

**Rolling update.** Functions only, same signatures and the same result columns. A pod of the
previous release calls `drop_audit_partition(integer)` and receives real `dropped` and `held` rows
where it received `unreadable`; its scheduler already handles both
(`presentation/worker/Scheduler.go:458-470`). The new binary keeps `TrailUnreadable` for one release
(ledger C-10), so a new pod that meets an old function body during the migration window still
understands it.

**What is not settled.** Rows of a workspace whose `tenant` row is gone are not counted on a
managed database. `purge_tenant_trail` removes a purged workspace's trail (UC-AUD-07 check 6), so
none should exist; build.md §3 step 6 checks it by a test, not by assumption.

**An exception to rule 3's wrapper.** 0481 and 0482 are the first functions that set
`app.tenant_id` themselves (searched `db/` for `set_config('app.tenant_id'`: no match). The rule-3
gate's premise is that the wrapper "is the only place that sets `SET LOCAL app.tenant_id`
(ADR-0010)" (`test/architecture/layers_test.go:159-161`). Option B of owner's point 3 is therefore
an exception to a rule that does not bend, and so is 0482's `move_audit_default_month` (§3.4) with
point 48's option (1) or (2), whatever point 3 chooses; both points say so. Its bound: an owner's
definer function, executed by the leader's system scope (or by an operator's command, point 48's
option (2)); one workspace at a time; the caller's value restored before the function returns;
every read also names the workspace in its predicate. When built, the exception is recorded in
`multi-tenancy.md` beside rule 3's wrapper, and the gate's comment names each function that ships:
the two drop functions, 0482's move, or all three.

**Indexes.** Each per-workspace count and existence test runs on `audit_time_idx (tenant_id,
occurred_at DESC)`, present on every partition.

**Budget.** Per aged month, one index probe per workspace, once a month; per stream likewise.
Not measured at 10,000 workspaces; build.md §3 step 6 measures at 1,000. The leader's pass has a
bookkeeping timeout (`analysis-s3.md` §7); whether the loop stays inside it at 10,000 workspaces is
open.

**Data catalogue, retention, audit.** `data-retention.md:101` and `audit.md:96-97` are rewritten:
the period now holds on every database. `support-matrix.md:49` becomes true as it stands. Each
workspace that lost a month still gets `audit.trail_removed` (ledger §4.3).

### 3.4 `audit_log` — migration 0482 (#1513)

**Today.** `ensure_audit_partition(date)` (`db/schema.sql:4434-4485`) gives up and returns `NULL`
when the default holds rows of the month (`:4443-4451`), so the month's rows stay in the default.
RB-A34 asks an operator for hand-written SQL; on a managed database that SQL sees no row (P-21).

**Whose.** Who calls the function is owner's point 48, because it changes a retention and
immutability safeguard: an application-role function deletes audit rows and becomes a second
writer of the purge marker, and its detach holds the lock every audit write waits on. The options:
(1) the leader calls it, one month per pass; (2) an operator's command calls it, RB-A34's procedure
on every database; (3) RB-A34's manual procedure stays and only its managed-database half is fixed.
The body below serves (1) and (2) alike; with (3) 0482 is not written and the number stays unused.

**Targeted.** A definer function that moves one month out of the default, in the caller's one
transaction. Two unknowns are tried by build.md §3 step 6 before the function is written, each
with the design for either outcome:
- *U1, whether the immutability trigger fires on the detached default.* If it fires, the delete
  passes because the purge marker names the workspace. If it does not, the delete passes anyway.
  The body deletes under the marker in both cases, so it does not change.
- *U2, how long the detach and the attach hold their lock* with 10,000 rows in the default. Up to
  about a second: option (1) stands as the recommendation of point 48. Longer: option (2) becomes
  the recommendation, and the operator runs it in a quiet hour.
- *Rows of a workspace whose `tenant` row is gone.* The loop runs over `tenant`, so such rows are
  neither copied nor deleted, and `ATTACH PARTITION … DEFAULT` then refuses, because a row of the
  default belongs to the month just made. The function deletes nothing in that case: the move
  runs inside a block of its own, a refused attach undoes the block (detach, partition, copies and
  deletes), and the function answers `left_over` with nothing moved. The leader logs the outcome
  and the month by code; the gauge and alert A-34 stay up; RB-A34 names the case for an operator.
  The test seeds such a row on the self-hosted database (build.md §3 step 6); which error code the
  refused attach raises is read there, `check_violation` assumed below.
- *A left-over month is not tried again.* The caller records a `left_over` answer in the instance
  journal, `instance_event` (`db/schema.sql:4685-4701`), in its own transaction after the call:
  action `retention.default_month_left_over`, details `{table: "audit_log", month}`. A move writes
  `retention.default_month_moved` with `{table, month, rows}` beside today's
  `retention.partition_dropped` (`cmd/server/main.go:6994-7005`). With no month given, the
  function leaves out every month whose latest record is `left_over`, so a later pass takes no lock
  for it again, and the next month moves. The rows stay in the default; the gauge
  `AuditDefaultAgedRows` still counts them, alert A-34 stays up, and RB-A34 tells the operator how
  to handle the month and then move it by naming it, which ignores the record. No table is added:
  the journal is append-only for the application (`:4697-4700`), and the function reads it as
  the definer. Nothing is deleted.

```sql
-- 0482_audit_default_month_move.sql
-- Entries that landed in the catch-all partition move into their month (#1513, UC-AUD-07 check 3):
-- the default is detached, the month's partition made, each workspace's rows of the month copied
-- whole (seq and hash included, so the chain is untouched) and deleted from the detached default
-- under the purge marker naming that workspace, and the default attached again. PostgreSQL will not
-- create a month's partition while the default holds rows of it; this is the only order that works.
-- Each workspace is read as itself, as 0481's drop does, so it works under FORCE on a managed
-- database. With no month given, it takes the oldest month the default holds that the instance
-- journal does not record as left over. Rows of a workspace that no longer exists make the attach
-- refuse; the move is then undone whole, nothing deleted, and the answer says left_over.
--
-- Forward-only and safe for a rolling update: a new function, which a pod of the previous release
-- never calls.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION move_audit_default_month(month date)
RETURNS TABLE (moved_month date, moved bigint, outcome text)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  caller   text := coalesce(current_setting('app.tenant_id', true), '');
  everyone uuid[];
  skipped  date[];
  one      uuid;
  oldest   timestamptz;
  first    timestamptz;
  starts   timestamptz;
  ends     timestamptz;
  n        bigint;
  total    bigint := 0;
BEGIN
  IF to_regclass('public.audit_log_default') IS NULL THEN
    RETURN;
  END IF;
  SELECT coalesce(array_agg(t.id ORDER BY t.id), '{}') INTO everyone FROM tenant t;

  IF month IS NULL THEN
    -- A month whose latest journal record is left_over waits for an operator (RB-A34).
    SELECT coalesce(array_agg(l.month), '{}') INTO skipped
    FROM (
      SELECT DISTINCT ON (e.details->>'month') (e.details->>'month')::date AS month, e.action
      FROM instance_event e
      WHERE e.action IN ('retention.default_month_left_over', 'retention.default_month_moved')
        AND e.details->>'table' = 'audit_log'
      ORDER BY e.details->>'month', e.occurred_at DESC
    ) l
    WHERE l.action = 'retention.default_month_left_over';
    FOREACH one IN ARRAY everyone LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      SELECT min(d.occurred_at) INTO first FROM audit_log_default d
      WHERE d.tenant_id = one
        AND NOT (date_trunc('month', d.occurred_at)::date = ANY (skipped));
      IF first IS NOT NULL AND (oldest IS NULL OR first < oldest) THEN
        oldest := first;
      END IF;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    IF oldest IS NULL THEN
      RETURN;
    END IF;
    starts := date_trunc('month', oldest);
  ELSE
    starts := date_trunc('month', month);
  END IF;
  ends := starts + interval '1 month';

  -- A month that has its partition holds nothing in the default: PostgreSQL routes it there.
  IF to_regclass(format('public.%I', 'audit_log_' || to_char(starts, 'YYYY_MM'))) IS NOT NULL THEN
    RETURN;
  END IF;

  BEGIN
    ALTER TABLE audit_log DETACH PARTITION audit_log_default;
    PERFORM ensure_audit_partition(starts::date);

    FOREACH one IN ARRAY everyone LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      INSERT INTO audit_log
      SELECT d.* FROM audit_log_default d
      WHERE d.tenant_id = one AND d.occurred_at >= starts AND d.occurred_at < ends;
      GET DIAGNOSTICS n = ROW_COUNT;
      IF n > 0 THEN
        PERFORM set_config('hubtask.trail_purge', one::text, true);
        DELETE FROM audit_log_default d
        WHERE d.tenant_id = one AND d.occurred_at >= starts AND d.occurred_at < ends;
        PERFORM set_config('hubtask.trail_purge', '', true);
        total := total + n;
      END IF;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);

    ALTER TABLE audit_log ATTACH PARTITION audit_log_default DEFAULT;
  EXCEPTION WHEN check_violation THEN
    -- A row of the month the loop did not reach: a workspace no longer in tenant. Everything in
    -- the block is undone, the default attached as it was; nothing is deleted.
    PERFORM set_config('app.tenant_id', caller, true);
    PERFORM set_config('hubtask.trail_purge', '', true);
    moved_month := starts::date; moved := 0; outcome := 'left_over';
    RETURN NEXT;
    RETURN;
  END;
  moved_month := starts::date; moved := total; outcome := 'moved';
  RETURN NEXT;
END $$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION move_audit_default_month(date) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION move_audit_default_month(date) TO hubtask_app;
```

`SELECT d.*` keeps the column order, because the default was created as a partition of
`audit_log` and holds its columns in the parent's order.

The return type is a table of one row, so the caller learns the month and the outcome for the
instance journal (ledger §4.3: "month and count"): `moved` with the count, `left_over` with zero; no
row means nothing to move. The caller writes the journal record of either outcome; the function
only reads the journal. The ledger names only the signature `move_audit_default_month(date)`;
the result columns, the outcomes and the meaning of a `NULL` month are this file's and are listed
under "For the ledger". Ledger §2 allows 0482 to join 0481 when both are ready in one step.

**Locks.** `DETACH PARTITION` without `CONCURRENTLY` takes `ACCESS EXCLUSIVE` on `audit_log`, so
every audit write of every workspace waits until the caller's transaction commits (U2).
`DETACH ... CONCURRENTLY` cannot run inside a transaction block or on a default partition, so it is
not an option. `ATTACH PARTITION ... DEFAULT` scans the default to prove that no row belongs to an
existing month. The test measures the whole with 10,000 default rows; the outcome decides point
48's recommendation as written above (`analysis-s3.md` O8).

**The purge marker.** `db/schema.sql:3448-3452` says the only writer of `hubtask.trail_purge` is
`purge_tenant_trail`. This function becomes the second; that comment, `audit.md` §3 and the
known-traps row are rewritten in the step.

**Rolling update.** A new function; a pod of the previous release never calls it. While the new
leader moves a month, an old pod's audit writes wait for the lock like the new pod's.

**Indexes.** The per-workspace reads and the delete run on `audit_time_idx`, present on the default.

**Budget.** One month per leader pass; the moved rows are copied once and deleted once. The gauge
`Signals.AuditDefaultAgedRows` and alert A-34 stay as the safety net (`analysis-s3.md` §2.1).

**Data catalogue.** `data-catalog.md:213` gains: entries a missing month put into the default
partition are moved into their month by the leader. RB-A34 is rewritten.

### 3.5 `work_item` — migrations 0483 and 0484, conditional (#1584)

**Today.** The retention sweep's candidate reads (`db/queries/Retention.sql:78-125`) each order by
`(anchor, id)` with a keyset continuation. Indexes that could serve them: `wi_trash_idx (tenant_id,
deleted_at) WHERE deleted_at IS NOT NULL` (`db/schema.sql:1469`) for the trash read;
`wi_figure_done_idx (tenant_id, collection_id, completed_at)` (`:1430`), which leads with the
collection; nothing on `archived_at`. The fourth read, `RetentionMarkedItemsDue`, is served by
`work_item_retention_due_idx` (`:1608`).

**What decides.** `test/integration/retention_plan_test.go` reads each candidate query's plan as
`hubtask_app` with `app.tenant_id` set, at 100,000 entries, and times it per 1,000 at 100,000 and
1,000,000 (build.md §3 step 12). A migration is written only where the plan shows a sort over the
workspace's entries. If the time stays far under the pass's 60 seconds, no index is built and the
numbers close the issue.

**Targeted, if the plan asks.** Each file in 0453's shape (`0453_level_indexes.sql:12-29`). The
index names are the analysis's, not the ledger's; see "For the ledger".

```sql
-- 0483_work_item_retention_done_idx.sql
-- The retention sweep's read by completion (#1584), measured to sort over the workspace's entries
-- (retention_plan_test). Built CONCURRENTLY without a transaction, so writes pass; a leftover
-- invalid index of a killed run is dropped first.

-- +goose NO TRANSACTION

-- +goose Up

-- +goose StatementBegin
DO $leftover$
BEGIN
  SET LOCAL lock_timeout = '5s';
  IF EXISTS (SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
             WHERE NOT i.indisvalid AND c.relname = 'wi_retention_done_idx') THEN
    DROP INDEX IF EXISTS wi_retention_done_idx;
  END IF;
END
$leftover$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS wi_retention_done_idx
  ON work_item (tenant_id, completed_at, id)
  WHERE completed_at IS NOT NULL AND deleted_at IS NULL AND archived_at IS NULL;
```

```sql
-- 0484_work_item_retention_archived_idx.sql (same shape)
CREATE INDEX CONCURRENTLY IF NOT EXISTS wi_retention_archived_idx
  ON work_item (tenant_id, archived_at, id)
  WHERE archived_at IS NOT NULL AND deleted_at IS NULL;
```

The trash read is left to `wi_trash_idx` unless the plan shows otherwise.

**Rolling update.** An index is invisible to both binaries except through plans. `CONCURRENTLY`
lets writes pass. The migrator also drops and rebuilds an invalid index a `NO TRANSACTION` file
builds (`versioning-release.md` §4); the `DO` block keeps 0453's discipline, as the ledger asks.

**Writes.** Both are partial: only completed or archived entries pay for them.

### 3.6 `tenant` — a restore in place (#1583), no migration

**Today.** `ImportTenant` (`db/queries/BackupImport.sql:23-70`) writes the archive's `slug`,
`status`, `status_before_deletion`, `deleted_at` and `version` over the live row on an overwrite
(`:57-69`), so a restore in place can lower the version and change the address and state (P-25).

**Targeted** (`analysis-s3.md` §2.3, point 46):

```sql
ON CONFLICT (id) DO UPDATE SET
  starter_answered_at = EXCLUDED.starter_answered_at,
  display_name = EXCLUDED.display_name,
  default_locale = EXCLUDED.default_locale,
  default_time_zone = EXCLUDED.default_time_zone,
  settings = EXCLUDED.settings,
  created_at = EXCLUDED.created_at,
  updated_at = EXCLUDED.updated_at,
  version = GREATEST(tenant.version, EXCLUDED.version) + 1
WHERE sqlc.arg('overwrite')::boolean;
```

`slug`, `status`, `status_before_deletion` and `deleted_at` stay the live row's. The insert half is
unchanged, so a restore into a new workspace writes the archive's values as today.

**A restore in place into a workspace that is not active.** Keeping the live status would leave a
scheduled purge in place, and the hard delete runs on any workspace in `PENDING_DELETION`
(`core/application/service/admin/HardDelete.go:113`). The code already refuses such a restore at
its start: a restore in place must name the caller's own workspace (`Restore.go:390-395`), and
authentication refuses every credential of a workspace that is `SUSPENDED` or `PENDING_DELETION`
before any use case runs (`AuthenticateToken.go:136-140`, `:256-259`;
`core/domain/model/identity/Tenant.go:31-43`). So a restore in place starts only in an active
workspace; a person who wants one in a workspace pending deletion cancels the deletion first
(`CancelTenantDeletion`). Nothing is added. A deletion requested while a restore already runs
proceeds as requested: the person asked for it after the restore began. The restore integration
test pins the start's refusal with a workspace pending deletion.

**Rolling update.** A query change only. A restore runs on one worker; an old worker's restore
writes as today during the window.

### 3.7 #1902, #1616, #1505, #1577

No table and no statement changes for #1902: `AcknowledgeAddressNotices` writes one audit entry
through the existing sink. #1616's grant writes a `membership` row through the existing membership
repository and an `instance` journal record through the existing journal. #1505 and #1577 change
tests only.

---

## 4. Stage 4 — The copy on the device and the offline queue

No server table changes and no migration (ledger §2). The device's collection `live_state` of
§4.2, for the kept live documents (#1796, #1973), is built at the end of stage 5 (build.md §5e),
because a kept state states the generation of its live document, which Part 1 of the page-restore
proposal brings (`page-restore.md` §3.5); it waits with that part and is described here with the
device's other stores.

### 4.1 `field_clock` on the server (#1810)

**Today** (`db/schema.sql:4020-4027`): primary key `(tenant_id, entity, entity_id, field)`, `hlc`.
A row exists only where a change was recorded with a `Field` (`infrastructure/postgres/
ChangeLog.go:106-117`). A page's, a board's and a container's online moves record one whole-object
`UPSERT` without a field, so no clock exists for their place (`analysis-s4.md` I-2).

**Targeted.** The three online moves record their change with `Field: parent_id` (a reorder:
`order_key`), so `ChangeLog.Record` stamps a clock row. No backfill: a field with no row loses to
any reading (`offline-sync.md` §4.2). Rows fall under the catalogue's existing row
(`data-catalog.md:137`, "with the entity"). Whether the purge of a page, board or container removes
its clock rows was not traced (`TrashRepository.go:434-446` purges the keys it is given;
`analysis-s4.md` §7).

**Index.** The applier reads one row by primary key (`FieldClocks.Of`).

### 4.2 The device's stores

**Today.**
- *The browser:* one IndexedDB database per API origin and account, one object store `records`
  keyed `[collection, id]` with an index on the collection, database version 1
  (`packages/sync-engine/src/storage/IndexedDbStorage.ts:26-28`, `:72-79`). A new collection needs
  no version bump: the key holds any collection name (`:6-11`).
- *The installed apps:* the same records as JSON in the shell's SQLite store, by collection and
  identifier (`packages/sync-engine/src/storage/SqliteStorage.ts:66-80`), encrypted by the
  platform's keystore (ADR-0031, ADR-0033 §4).
- *A record* (`packages/sync-engine/src/schema.ts:25-53`): `id`, `document`, `version`, `seenAt`,
  `sets?`, `hlc?`, `pending?`, `tombstone?`.
- *Own collections* (`packages/sync-engine/src/replica.ts:35`): `meta`, `queue`, `rejected`,
  `conflicts`, `live_unsent`. They survive `empty()` (`:359-365`) and a revocation (`:326`).
  `files` (the captured bytes, `queue.ts:27`, `:382`) is not among them (P-37).

**Targeted** (ledger §4.4):
- `StoredRecord.containerId?: string | null` — how the server filed the record, with three
  meanings that never mix:
  - a string: the change record's `container_id`, the hub or collection it is filed under;
  - `null`: filed under no container. Workspace-wide records name none: entry types, link types,
    workflows, the workflow scheme, custom roles, portfolios, the inventory's catalogue and the
    agent registry's rows (`core/application/service/sync/InitialSync.go:78-137`; `container_id` is
    optional in the change log, `infrastructure/postgres/ChangeLog.go:57`);
  - absent: written before this build, not yet filed.

  `#upsert` writes the key on every record a pull or a snapshot delivers: the string where the
  envelope names a container, `null` where it names none. A prediction or a field delta that
  carries no envelope keeps the held value.
- `files` joins `OWN_COLLECTIONS` (P-37, its own commit, build.md §4 step 2).
- Stage 5, its last group: a new collection `live_state`, not an own collection, one record per
  kept live document:

  ```ts
  // collection 'live_state'
  interface KeptLiveState {
    readonly id: string;            // '<kind>:<id>', e.g. 'page:0192...' or 'whiteboard:0192...'
    readonly containerId: string;   // the hub, for removal on a revocation
    readonly generation: number;    // the live document's generation (page-restore.md §3.1)
    readonly erasures?: number;     // the page's erasure count, with Part 2 (page-restore.md §12.2)
    readonly state: Uint8Array;     // the live document's last state
    readonly bytes: number;         // its size, for the bound
    readonly openedAt: number;      // the injected clock's reading, for eviction
    readonly writable: boolean;     // as the person last opened it
  }
  ```

  A state is kept only with a generation a `103` named, and the client states that generation when
  it opens; a server that finds the document at another generation closes the connection before it
  hands anything out, and the kept state is deleted unseen (`page-restore.md` §3.5). With Part 2 it
  also carries the page's erasure count and is deleted unseen when the count differs (§12.2).
- The kept unsent words' record (`{generation, updates}` with Part 1; per tab, with the erasure
  count and the text, with Part 2) and the draft's collection `live_draft` (Part 2) are the
  page-restore proposal's (`page-restore.md` §3.5, §12).
- The resynchronisation reason `'filing'`.

**The upgrade, on a device with today's copy.** No store version changes, in either store. The
application asks once per device `engine.resynchronise('filing')` when the copy holds a record
without the `containerId` key (precedent `fetchStructureAfresh`, `apps/webapp/src/lib/data/
replica.ts:160-182`; the engine keeps "once per device" and waits offline,
`SyncEngine.ts:1635-1643`). The snapshot carries the envelope for every record
(`core/application/service/sync/InitialSync.go:267`), so every record it delivers gets the key: a
container or `null`. When it completes, the engine deletes exactly the non-own records whose key is
still absent: the snapshot should have rewritten them and did not, so the person can no longer read
them. A record whose key is `null` is never deleted by this sweep. The copy stays usable throughout
(point 54). Until the snapshot ends, a revocation falls back to today's `collection_id` and
`container_id` test for records without the key.

**Test** (`packages/sync-engine/test/replica.test.ts`): a copy holding an entry type, a workflow and
a page, all without the key; the filing snapshot delivers the three, the page under its hub and the
two others under no container, and leaves out a fourth record of a hub the person lost; after it,
the entry type, the workflow and the page stand with their keys, and only the fourth is gone. Red
first against a sweep that deletes "every record without a container".

**An older app on a store the new app wrote.** It keeps the unknown field on records it does not
rewrite (`offline-sync.md` §9 rule 7). A record it rewrites loses the key; after the new app is
installed again, that record falls back to today's test until the next snapshot rewrites it. The
`filing` request runs once per device, so such a record is not swept by it. Named as a known
limit; nothing shows the case.

**What a revocation removes** (`analysis-s4.md` §2.1): every non-own record whose `containerId` is
in the gone set; records without the key by today's test; the `conflicts` of a removed record; and,
from stage 5 on, the `live_state` records of the gone hub. A record whose key is `null` stays. The
`queue`, `rejected`, `files` and `live_unsent` stay (point 49); with Part 2 of point 73, the drafts
and kept records filed under the gone hub go too (`page-restore.md` §12.3).

**An answer that arrives after a revocation.** A push's answer carries `server_state` on `APPLIED`
and `MERGED`, and the engine adopts it into the copy (`packages/sync-engine/src/queue.ts:279-282`,
`#adopt` `:324-332`). If a revocation removed the record while the push was on its way, adopting
the answer would write it back, unfiled, where no later revocation finds it. Targeted: an answer is
adopted only into a record the copy still holds, as a prediction or as the earlier state; a record
the copy no longer holds is not brought back by an answer. The refused list keeps the mutation's
outcome as today. Test (`packages/sync-engine/test/engine.test.ts`): a push of an entry's change is
sent, a revocation of its hub is applied, then the answer `APPLIED` with `server_state` arrives;
the entry is not in the copy. Red first against today's `#adopt`.

**Bounds** (owner's point 8): the 20 most recently opened pages and boards per account, at most 32
MiB together, nothing over 8 MiB kept, the least recently opened leaves first. These numbers are a
proposal until the first step of stage 5's kept documents measures them (build.md §5e step 17): the
time to apply a kept state of a 5,000-note board, about 1.3 MiB (D-30), before the first draw,
against QS-32's opening of 3 seconds; and the browser's storage quota against 32 MiB, which no code
reads today (no `navigator.storage` use in `apps/` or `packages/`, `analysis-s4.md` §7). The bound
that ships is the measured one.

**Budget.** The removal walks every collection once, as today. Not measured on a 60 MB copy;
stage 4's first step measures it (build.md §4 step 1) against the browser's long-task threshold
of 50 ms. Within it, one walk; over it, the removal and the filing snapshot's sweep run in slices
that yield between them, and the lost hub's containers still go first.

**Data catalogue.** Two rows, the device as the place (ledger §6; the first in stage 4, the second
in stage 5):
- the device's copy and what it keeps unsent (`live_unsent`, the queue, `files`, and with Part 2
  of point 73 the drafts `live_draft`):
  `PERSONAL_CONTENT`; until sign-out, a revocation or the server's deletion; unencrypted in the
  browser by ADR-0033 §4, encrypted in the installed apps;
- kept live documents (`live_state`): `PERSONAL_CONTENT`; until eviction, a revocation, the
  document's deletion or sign-out.

**Erasure.** A device is not reached by the server's erasure except through the copy's own rules:
a revocation or a deletion the device pulls, and `sync.gone`. Unchanged by this concept.

---

## 5. Stage 5 — Live documents and the sync engine

### 5.1 `idempotency_key` — migration 0485 (#2011)

**Today** (`db/schema.sql:3374-3384`): `tenant_id`, `key`, `endpoint`, `request_hash`,
`response_code`, `response_body`, `created_at`; primary key `(tenant_id, key, endpoint)`; index
`idempotency_gc_idx (created_at)`; no foreign key; row-level security from the tenant list
(`:4238`). A second account of the workspace that sends the same key and body is answered the
first account's stored answer (P-42).

**Targeted.**

```sql
-- 0485_idempotency_key_account.sql
-- The account a key was reserved for (#2011): another account's record is refused, never replayed.
-- Nullable and without a default: a pod of the previous release inserts NULL and never reads it.
-- The primary key stays, so nothing is rewritten and nothing waits for a contract step.

-- +goose Up
ALTER TABLE idempotency_key ADD COLUMN IF NOT EXISTS account_id uuid;
```

**Rolling update.** A nullable column without a default changes no row and takes a momentary lock.
An old pod inserts `NULL` and replays as today. A new pod refuses a record whose `account_id` is set
and is not the actor's with `idempotency.key_reused`; a record an old pod wrote (`NULL`) is served
as today for at most its day, until the sweep removes it (`DeleteExpiredIdempotencyKeys`,
`db/queries/Idempotency.sql`).

**Queries** (`db/queries/Idempotency.sql`): `ReserveIdempotencyKey` writes `account_id`
(`sqlc.narg`, null for an actor without an account); `FindIdempotencyRecord` answers it. Every other
statement is unchanged.

**Index.** Reads stay by primary key.

**Backup.** `idempotency_key` is not in the archive: no statement of `db/queries/BackupExport.sql`
reads it. A key is a day's memory of requests already answered, and a restore must not answer a
request again from an archive's memory. The new column changes nothing there.

**Data catalogue, retention, erasure.** The row `data-catalog.md:233` names the account's
identifier.
Retention stays 24 hours (`IDEMPOTENCY_KEY`). No foreign key, so an erased account's identifier
stays on its keys until the next sweep, at most a day; it names nobody once the account is erased.

### 5.2 `realtime_document` and `page` — migrations 0486, 0492 to 0496, point 73 (#1819)

The live document's generation (Part 1) and the page's erasure count (Part 2) are the page-restore
proposal's, which the owner releases or defers on its own (the concept's point 73). Part 1's
columns, check, function, triggers, queries, retention, archive import and rolling-update argument
stand in `page-restore.md` §3.1 and §3.7, in 0486 and 0492; the wider snapshot check of trial T-2's
third outcome takes 0493 and 0494 (§10). Part 2's `page.live_erasures` and its check stand in §12.4,
in 0495 (its C) and 0496 (its D). A deferred part changes no table.

### 5.3 `whiteboard_version` — migration 0487 (#1965)

**Today** (`db/schema.sql:2041-2060`): `tenant_id`, `whiteboard_id`, `seq`, `title`, `scene`,
`author_id`, `name`, `created_at`; primary key `(tenant_id, whiteboard_id, seq)`; own
`tenant_isolation` policy under `FORCE` (`:2055-2059`). Retention thins unnamed versions only
(`db/queries/DocumentRetention.sql:196-225`, `d.name = ''`).

**Targeted.**

```sql
-- 0487_whiteboard_version_before_restore.sql
-- The version kept before a restore carries the version brought back (#1965, D-08), so every
-- reader's app words it in their own language, and neither the fold nor retention takes it. Zero
-- for every other version.
--
-- Expand only (rule 12): a constant default rewrites nothing; the bound is added NOT VALID and
-- validated outside the transaction; a pod of the previous release neither reads nor writes the
-- column, and its inserts take the default.

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE whiteboard_version
  ADD COLUMN IF NOT EXISTS before_restore_of integer NOT NULL DEFAULT 0;

-- +goose StatementBegin
DO $bound$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint
                 WHERE conname = 'whiteboard_version_before_restore_check') THEN
    ALTER TABLE whiteboard_version ADD CONSTRAINT whiteboard_version_before_restore_check
      CHECK (before_restore_of >= 0) NOT VALID;
  END IF;
END
$bound$;
-- +goose StatementEnd

ALTER TABLE whiteboard_version VALIDATE CONSTRAINT whiteboard_version_before_restore_check;
```

D-08's plan wrote the check inline (`docs/backlog/whiteboard/decisions.md`, D-08, plan item 2); the
rule of `versioning-release.md` §4 moves it out. The constraint's name is this file's.

**Rolling update.** An old pod inserts versions with the default 0 and names versions as today: the
name still blocks the fold. An old pod refuses a request body member it does not declare with
`422 usecase.field_unknown` (`core/application/usecase/Input.go:284-300`;
`presentation/rest/ContainerController.go:36-45`), so a new client sends `before_restore_of` only
where `Capabilities.features.whiteboard_restore_marker` is true (`contract.md` §5.4). A request
that still reaches an old pod in the window is answered 422, and the client names the kept version
as today instead. A new pod marks instead of naming. An old pod's retention thins only unnamed
versions, and it does not read the marker, so during the window an old pod's pass could thin a
marked, unnamed version that is not the newest of its day. Owner-visible only as a lost "before
the restore" version on a board restored during the update window; named, not prevented.

**Queries:**
- `db/queries/Whiteboard.sql`: `ListWhiteboardVersions` (`:121-126`), `FindWhiteboardVersion`
  (`:128-130`) and `LastWhiteboardVersion` (`:102-105`) select `before_restore_of`.
  `NameWhiteboardVersion` (`:117-119`) sets the name and the marker each only when given:
  `name = coalesce(sqlc.narg('name'), name)`,
  `before_restore_of = coalesce(sqlc.narg('before_restore_of')::int, before_restore_of)`.
  D-08 asks that setting the marker leaves the name alone.
- `db/queries/DocumentRetention.sql`: `DeleteAgedWhiteboardVersions` and
  `CountAgedWhiteboardVersions` gain `AND d.before_restore_of = 0`.
- `db/queries/BackupImport.sql`: `ImportWhiteboardVersion` (`:2741-2752`) inserts
  `coalesce(r.before_restore_of, 0)`, because an archive written before 0487 carries no key and
  `jsonb_populate_record` gives `NULL`; its update half sets it too. `ExportWhiteboardVersions`
  writes `to_jsonb(v)` and carries the column without a change.

**Indexes.** Reads by primary key; the retention filter adds a column to rows the statement already
reads.

**Data catalogue.** The row `data-catalog.md:127` covers versions; the marker is a sequence number,
nothing personal.

### 5.4 `page` — the hub list's review count (#1974), no migration

The hub list with `expand=viewer` answers each hub's `pages_to_review`: the pages there the reader
owns whose verification ran out (the rule of `apps/webapp/src/lib/product/home.ts:344-350`). One
grouped statement over `page`, name not in the ledger, proposed `CountPagesToReviewByHub :many`:
`WHERE owner_id = $reader AND verified_until < $now AND deleted_at IS NULL AND hub_id = ANY($hubs)
GROUP BY hub_id`, plus the content conditions `isContent` applies (read in the step).

**Index.** `page_verified_until_idx (tenant_id, verified_until) WHERE verified_until IS NOT NULL
AND deleted_at IS NULL` (`db/schema.sql:1743-1744`) serves the range. The analysis named an index on
`(tenant_id, owner_id)` only if the plan shows a scan; the builder measures before adding one, and a
migration for it would need a number the ledger has not reserved.

### 5.5 #1964 — trashed reference targets, no migration

D-07's query `TrashedReferenceTargets` (`docs/backlog/whiteboard/decisions.md`, D-07, plan item 3)
with the correction of P-39: a target is trashed where its own `deleted_at` is set or its hub's (an
entry's: its collection's). Pages and whiteboards of a trashed hub carry no `deleted_at` of their
own (`db/queries/Trash.sql:101`, `:124`). The name is D-07's and not in the ledger. Each part reads
by primary key within the tenant.

---

## 6. Stage 6 — The design system, accessibility, the phone, messages and the tour

### 6.1 `saved_view` — migrations 0488 and 0489 (#1811)

**Today** (`db/schema.sql:2612-2632`, `:8391-8395`): `id`, `tenant_id`, `scope_type`, `scope_id`,
`owner_id`, `name`, `layout`, `query`, `grouping`, `visible_fields`, `sharing`, `created_at`,
`version`, `key`, `queue_position`; checks on `scope_type`, `sharing`, `key` and
`saved_view_queue_check`; indexes `saved_view_tenant_id_uq (tenant_id, id)`, `saved_view_key_uq`,
`saved_view_queue_idx (tenant_id, scope_id, queue_position) WHERE queue_position IS NOT NULL`;
row-level security from the tenant list (`:4235`). Lists order by `created_at, id`
(`db/queries/View.sql:44`, `:60`); no order is stored (P-48).

**Targeted.** A nullable `position`, 1 to 1000, in 0391/0392's shape.

```sql
-- 0488_saved_view_position.sql
-- A view's place among the views of its place, for the view bar's order (#1811): lowest first,
-- null for a view never moved, which stands after the placed ones by creation.
--
-- Expand only (rule 12): a nullable column the previous release neither reads nor writes, and its
-- bound added NOT VALID, so it takes no scan under the lock; 0489 validates it.

-- +goose Up
ALTER TABLE saved_view ADD COLUMN IF NOT EXISTS position integer;

-- +goose StatementBegin
DO $bound$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'saved_view_position_check') THEN
    ALTER TABLE saved_view ADD CONSTRAINT saved_view_position_check
      CHECK (position IS NULL OR position BETWEEN 1 AND 1000) NOT VALID;
  END IF;
END
$bound$;
-- +goose StatementEnd
```

```sql
-- 0489_saved_view_position_validate.sql
-- Validates 0488's bound. Without a transaction, under a lock writes pass.

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE saved_view VALIDATE CONSTRAINT saved_view_position_check;
```

**Rolling update.** The previous release lists by `created_at, id` and writes views without the
column. A view an old pod creates has no position and stands after the placed ones. An old pod's
`SetSavedViewAttributes` does not name the column, so a rename through an old pod keeps the place.
An old pod refuses `position` in a request body with `422 usecase.field_unknown`, so a new client
sends it only where `Capabilities.features.saved_view_order` is true (`contract.md` §6.1); a move
that still reaches an old pod in the window is answered 422, and the client keeps the order it
shows and asks again after the next capabilities read.

**Offline.** Saved views do not go through the offline queue: the web app's `mutationFor` answers
none for `/views` (`apps/webapp/src/lib/data/replica.ts:1233-1236`, "views stay online"). A move
of a view offline is refused with `sync.needs_connection` where the person made it, like every other
view change; no sync kind is added.

**Queries** (`db/queries/View.sql`):
- `FindSavedView`, `ListSavedViewsOwned`, `ListSavedViewsReachable`, `ListHubQueueViews` select
  `position`; the two list statements order by `position NULLS LAST, created_at, id`.
- `InsertSavedView` writes `position` (`sqlc.narg`).
- `SetSavedViewAttributes` keeps the place unless one is named:
  `position = coalesce(sqlc.narg('position')::int, saved_view.position)`.
- The order of a whole place: the analysis says the server renumbers the place's shared views in
  the same transaction, "as queue placement does". `View.sql` shows that queue placement does not
  renumber; it takes `max + 1` or the named place (`:23-25`, `:85-89`). A move among views that have
  no position yet needs every view of the place placed, or the moved one stands before all unplaced
  ones. So one statement places the place's shared views in the order the client sends, name not in
  the ledger, proposed `PlaceSavedViews :execrows`:

  ```sql
  UPDATE saved_view v SET position = o.n, version = v.version + 1
  FROM unnest(sqlc.arg('ids')::uuid[]) WITH ORDINALITY AS o(id, n)
  WHERE v.id = o.id AND v.scope_type = sqlc.arg('scope_type')
    AND v.scope_id IS NOT DISTINCT FROM sqlc.narg('scope_id')::uuid AND v.sharing = 'SCOPE';
  ```

  Whether the others' versions rise (so a stale rename elsewhere meets `409`) is the step's design
  brief's (build.md §6 step 31). Personal views are left out until the brief confirms the rule
  (`analysis-s6.md` D10).
- `db/queries/BackupImport.sql`: `ImportSavedView` (`:1141-1196`) names its columns, so `position`
  is added to the insert and the update. An archive written before 0488 gives `NULL`, a view never
  moved. `ExportSavedViews` writes `to_jsonb(v)` and carries it without a change.

**Indexes.** None added. The place's views are read today by the tenant's rows and a filter
(`View.sql:52-60`; no index leads with `scope_id` except the queues' partial one), and a place holds
few views. A plan test reads the renumbering at the step; an index would need a reserved number.

**Data catalogue.** The row `data-catalog.md:116` covers saved views; a place is not personal.

### 6.2 Mentions in entry comments (#1970) — no migration

Nothing stored new: the body stays Markdown and a person is a Markdown link to `hubtask:person/<id>`
(`analysis-s6.md` D8). The `CommentCreated` payload carries the mentioned account identifiers (see
`contract.md` §6). The notification row's purpose in the catalogue is checked for "people on the
entry or named in it".

---

## 7. Stage 7 — Search, import and the inventory's speed

### 7.1 `import_run` — migrations 0476 and 0477, built first (#1982)

**Today** (`db/schema.sql:4032-4056`, `:8310`): `kind text NOT NULL` with the check
`import_run_kind_check CHECK (kind IN ('CSV','TRELLO','GOOGLE_TASKS','MICROSOFT_TODO','JIRA',
'CONFLUENCE'))` (`:4036`), named by `0262_import_kinds.sql:6-8` and validated by
`0335_released_table_indexes_and_validation.sql:94`; index `import_run_tenant_idx (tenant_id,
created_at DESC)`; row-level security from the tenant list (`:4247`). The domain and the contract
know ten kinds (`core/domain/model/importer/Import.go:33-41`; `api/openapi.yaml:44899`), so every
run of `MARKDOWN`, `HTML`, `DOCX` or `XLSX` fails at the insert (P-55).

**Targeted.**

```sql
-- 0476_import_run_kinds.sql
-- The four file kinds an import already takes (#1982, UC-IMP-05 checks 6 and 7): every run of
-- MARKDOWN, HTML, DOCX or XLSX failed at the insert since they were added to the domain.
--
-- Expand only (rule 12): the CHECK widens, added NOT VALID and validated in 0477, so the ALTER's
-- lock is momentary. Every row an old pod writes passes the wider check.

-- +goose Up
ALTER TABLE import_run DROP CONSTRAINT IF EXISTS import_run_kind_check;
ALTER TABLE import_run ADD CONSTRAINT import_run_kind_check
  CHECK (kind IN ('CSV','TRELLO','GOOGLE_TASKS','MICROSOFT_TODO','JIRA','CONFLUENCE',
                  'MARKDOWN','HTML','DOCX','XLSX')) NOT VALID;
```

```sql
-- 0477_import_run_kinds_validate.sql
-- Validates 0476's check: a read of the table under a lock writes pass.

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE import_run VALIDATE CONSTRAINT import_run_kind_check;
```

0476 is transactional: the drop and the add commit together, so the column is never without its
check. 0477 runs outside a transaction, as 0392 does, which `migrationlocks_test.go` accepts for a
constraint added in another file.

**Rolling update.** An old pod (v0.10.x) already writes the four kinds and now succeeds; nothing it
wrote before is refused. No contract step follows.

**Queries.** None change. `make generate` leaves no diff (build.md §U.1 step 2).

**Backup.** `import_run` is not in the archive: no statement of `db/queries/BackupExport.sql`
reads it, so a restore brings back no run and meets no row of the four kinds. A run is the record
of an import that happened on this installation, and `backup-restore.md` names no reason for
leaving it out; nothing in this concept changes that.

### 7.2 `whiteboard` — the passage window (#2023), no migration

`WhiteboardWordPassages` (`db/queries/SearchKinds.sql:34-40`) gives `ts_headline` a window of
`search_words` round the first place a term starts a word, and the whole text where none is found
(`analysis-s178.md` D-7.2: `substr(search_words, greatest(p - 300, 1), 900)` with `p` from
`regexp_instr`, PostgreSQL 15 or later; the supported versions are 16 and 17). A query change and
`make generate`. Bound: the search test's third case at 200 ms. The cost of `regexp_instr` on 60,000
characters is not measured.

### 7.3 `page` — the nearest readable page (#2008), no migration

`Contents.ReadableAncestors` (ledger §4.1) reads through `PageChainRestrictions`
(`db/queries/Page.sql:292-307`, one call for every distinct parent) and `PageAncestors`
(`:74-84`, one per parent whose chain holds a restriction that does not admit the reader). Both walk
`page` by `(tenant_id, id)` through its unique key, at most 16 levels. A statement of its own is
written only if the measurement of build.md §7 step 7 asks; its name then enters the ledger. The
cross-tenant negative test is the loop's (AGENTS.md, step 5).

### 7.4 The inventory's inputs — migration 0490, conditional (#1795)

**What decides.** The measurement of build.md §7 step 1: the C1 load run extended to record each
phase's time, the answer's size, allocations and the live heap, at eight callers and at one; the
report in `docs/evidence/`. 0490 is written only if the judgement dominates (ledger §2).

**Targeted, if written** (`analysis-s178.md` D-7.7): each hub's inputs (objects, relations,
duplicates, runs) kept between requests, keyed by a per-hub change number that a trigger writes in
the writing transaction, in the shape of `0299_collection_figure_kept.sql:1-25` (a row per
transaction, folded by a job). New tables only, additive. The DDL is written in the step's own
design brief after the measurement; it is not written here, because its shape depends on which
inputs the measurement shows to dominate.

**Rolling update, if written.** New tables and triggers that a pod of the previous release writes
through like any other (0299's argument).

---

## 8. Stage 8 — Convergence

Nothing in this stage.

---

## For the ledger

The complete list of what the ledger (`README.md`, `specification/README.md`, `build.md`,
`clients.md`) must say or change because of this file.

**Migrations (ledger §2).**
1. 0478: index `dsr_open_v2_idx`, checks `dsr_refusal_whole_check` and `dsr_refusal_state_check`
   (the analysis's names, `analysis-s2.md` §2.2). C-5 gains 0478: it widens a check and keeps
   `NOT VALID` and `VALIDATE` in one `NO TRANSACTION` file, in 0343's shape. The status check's
   name (ledger §8) is `data_subject_request_status_check`, by PostgreSQL's rule and the precedent
   `media_object_status_check` (0308, 0343); the migration's test confirms it, and the open item
   of ledger §8 closes.
2. 0482: `RETURNS TABLE (moved_month date, moved bigint, outcome text)`, outcomes `moved` and
   `left_over`, no row for nothing to move; a `NULL` month means the oldest month the default
   holds. Its note in ledger §2 gains: written only if owner's point 48 chooses option (1) or (2);
   with (3) the number stays unused.
3. 0483 and 0484: index names `wi_retention_done_idx` and `wi_retention_archived_idx` (the
   analysis's, `analysis-s3.md` §2.5).
4. 0486 and 0492, the conditional 0493 and 0494, and 0495 and 0496: the page-restore proposal's,
   named in `page-restore.md`, "For the ledger", Part 1 and Part 2.
5. 0487: check `whiteboard_version_before_restore_check`. The 0487 check moves out of the column
   definition (`versioning-release.md` §4).

**Queries and port methods (ledger §4.1).**
6. #2030: `Claim` is chosen; the alternative "`AdjustRefCount` refusing a marked row" is removed,
   because only the claim clears `unreferenced_since`. Every positive adjustment becomes the claim;
   `AdjustRefCount` serves negative deltas only.
7. #2030, new or changed: `ReviveReferencedMediaObjects` (point 2, option 1); `MediaUploadedBy`
   changed to the recount's twelve sources (the erasure's own file removal);
   `RecountMediaReferences` and `TakeMediaOrphans` gain the twelfth, `import_run.media_id` while
   the run is `PENDING` or `RUNNING` (§2.1).
8. #1545, new: `DeletePasswordHistoryOfAccount`, `RevokeOauthGrantsOfAccount`,
   `DeleteFileStoreConnectionsOfAccount`, `DeleteFileStoreAuthorizationsOfAccount`,
   `DeleteCalendarPushAuthorizationsOfAccount`.
9. #1515, new: `RecoveredDataSubjectRequests`, `InsertRecoveredCase`, `AdvanceRecoveredCase`.
10. #1615: `CompleteReappliedErasure` admits `BLOCKED` (read in `Privacy.sql:773`; in no analysis);
    `UpdateDataSubjectRequest` writes the three refusal columns.
11. #1819: the queries are the page-restore proposal's (`page-restore.md`, "For the ledger"); Part 2
    changes `ImportPage`.
12. Stage 5 and 6, new: `CountPagesToReviewByHub` (#1974), `TrashedReferenceTargets` (#1964,
    D-07's name), `PlaceSavedViews` (#1811).

**Audit (ledger §4.3).** 13. `dsr.erased` gains seven counts, not six: the file store connections
with their pending authorisations are the seventh.

**The device's store (ledger §4.4).** 14. `StoredRecord.containerId` has three meanings: a
container, `null` for filed under no container, absent for not yet filed; the filing sweep deletes
only absent ones. `live_state` records carry the generation of their live document
(`page-restore.md` §3.5) and, with Part 2, the erasure count (§12.2).

**Tests marked new (ledger §9, build.md).** 15. `test/architecture/media_reference_sources_test.go`
(new): the four statements name the same twelve sources, taken from the schema, and no column
that names a file is missing. 16. `media_reconcile_race_test.go` gains (f), a claim on a row whose
stamp is older than the grace, (g), a person's *Delete* of a file only a board shows, refused, and
(h), an import waiting in the queue past both graces keeps its file. The revival's test: a row
marked before the journal's moment stays marked, one marked after it comes back. 17. An erasure test
(`Erasure_test.go` or the integration test of the anonymising mode): a file the person attached to a
kept intake entry, and a version the person saved of a colleague's file, both stay. 18. The filing
test and the adopted-answer test of §4.2 (`replica.test.ts`, `engine.test.ts`). 19. The 0482 test
seeds a row of a gone workspace and expects `left_over` with nothing deleted; after the left-over
record, a pass with no month skips that month and moves the next one. 20. The restore
integration test pins that a restore in place cannot start in a workspace pending deletion.

**Premises corrected (ledger §5.1).** 21. P-14 gains the erasure's path: `MediaUploadedBy`
(`Privacy.sql:470-506`) skips neither `jumble_entry.attachments` nor `media_version`. 22. P-15
gains `file_store_connection` and `file_store_authorization` (`db/schema.sql:7976-8008`), which an
anonymising erasure leaves. 23. P-22's count stands at `:5588`. 24. The analysis's
index claim for #2030 is partly wrong: `account.avatar_media_id`, `container.logo_media_id` and
`jumble_entry.attachments` have no index. 25. The analysis's "as queue placement does" for #1811 is
wrong (`View.sql:23-25`, `:85-89`). 26. README §11's unknown "whether a restore in place can start
on a workspace that is not active" is settled: it cannot (§3.6). 27. "Whether saved views go
through the offline queue" is settled: they do not (§6.1). 28. `import_run` and `idempotency_key`
are not in the archive (no statement of `BackupExport.sql` reads either).

**Owner's points.**
29. *Point 2.* Boards, pages and templates count their files by the claim, so a person's *Delete*
    of a file something shows is refused with `media.still_referenced`, and the file goes once
    nothing shows it (after the purge and the next recount). Until every server counts so, a
    marked row that a reference names can be a person's *Delete*, so the revival takes only rows
    marked after the moment of §2.1. Options: (1) revive those; (2) leave every marked row marked,
    skip it and count it for an operator. Recommendation (1): it undoes no person's choice and is a
    safety net for a path nobody knows. Option (2) needs the claim to clear the stamp, which it
    does. What a person notices with either: a file shown on a board can no longer be deleted by
    hand while the board exists.
30. *Point 3.* Option B makes 0481's two functions the first to set `app.tenant_id` themselves,
    against ADR-0010 as `test/architecture/layers_test.go:159-161` quotes it: an exception to rule
    3's wrapper, with the bound named in §3.3. 0482's function carries the same exception with
    point 48's option (1) or (2), whatever point 3 chooses. Both points say so plainly.
31. *Point 48, moved to the owner's list.* The function deletes audit rows from the application
    role, becomes the purge marker's second writer, and its detach holds the lock every audit write
    of every workspace waits on. Options (1) the leader, (2) an operator's command, (3) RB-A34's
    manual procedure with only its managed half fixed. Recommendation (1) if the measured lock
    stays under about a second, else (2). Urgency: can wait; the gauge and A-34 stay the safety
    net meanwhile.
32. *Point 8.* Its numbers are a proposal until the first step of stage 5's kept documents
    measures the apply time of a 1.3 MiB kept state and the browser's quota.

**Use cases.** 33. No sentence changes from this file. UC-PRV-03's *Story* already says "media
nobody else uses is removed"; its *Today* records that the code now does so.
