# Levels — the data

The database part of the concept [`../README.md`](../README.md) (§4, §5, §7, §10, §15), for the
worker who writes the migrations, the sqlc queries and the repositories. Read at `8212b2061`
(`origin/main`, 2026-11-25). Every statement about today names the file and line it was read at.
Nothing here ran against a database; what was not measured says in which stage it is measured.
The index is [`README.md`](./README.md); the operations that use these queries are in
[`contract.md`](./contract.md) and [`application.md`](./application.md).

## 1. Conventions every new object follows

- Every business table has `tenant_id uuid NOT NULL` and the policy
  `tenant_isolation USING/WITH CHECK (tenant_id = current_tenant_id())`, `ENABLE` and `FORCE`
  (`db/schema.sql:4085-4120`; `domain-model.md` §6).
- A referenced table carries `UNIQUE (tenant_id, id)`. Every reference between tenant tables is
  composite and `MATCH SIMPLE`; `ON DELETE SET NULL` names its column (`schema.sql:1-9`;
  `multi-tenancy.md` §2.1.2; ADR-0024). A gate fails on a single-column reference.
- A cascading reference needs an index on the referencing side
  (`TestEveryCascadingForeignKeyHasAnIndex`; `known-traps.md`, "A cascade without an index").
- Rank keys are compared `COLLATE "C"` (`known-traps.md`, "Rank keys need byte order").
- The pools run with `plan_cache_mode = force_custom_plan` (`known-traps.md`, "A generic plan keeps
  every branch"). `IS NOT DISTINCT FROM` is still not indexable.
- Migrations after the last release (`lastReleasedMigration = 445`) are held by
  `test/architecture/migrationlocks_test.go:20, 84-135, 181-207`: an index on a released table is
  built `CONCURRENTLY`; a CHECK or FOREIGN KEY is added `NOT VALID` and validated outside the
  transaction that added it; a new column carries no inline `CHECK` or `REFERENCES`; a transaction
  that `ALTER`s a released table does not `UPDATE` one. Nothing inspects a `DROP CONSTRAINT`, and
  the test reads only the first `ADD CONSTRAINT` of one `ALTER TABLE` and the text inside a `DO`
  block not at all (`migrationlocks_test.go:31, 71, 127-133`). So every `ADD CONSTRAINT` of this
  concept stands in plain SQL, each clause with its own `NOT VALID`, and a migration test asserts
  `convalidated = false` for each after its file.
- **One `ALTER TABLE` per file and table** (decided): each transactional file alters at most one
  released table, in one statement, so it takes one brief `ACCESS EXCLUSIVE` lock and no file
  holds two released tables at once.
- A batched backfill runs in a `NO TRANSACTION` file and records its position in
  `migration_cursor` in each batch's transaction (`versioning-release.md` §4, lines 21-25;
  `schema.sql:5568-5577`; pattern `0336_stable_keys_backfill.sql`).
- **Forced row security binds the migrator.** `container`, `tenant`, `saved_view`,
  `setting_value` and `structure_preset` carry `FORCE ROW LEVEL SECURITY`
  (`schema.sql:4085-4120, 4124-4128`). A backfill by a migrator that is neither superuser nor
  `BYPASSRLS` updates nothing on them and reports success. Two patterns hold it, by the kind of
  file:
  - **A transactional backfill** takes 0444's (`0444_module_posts_backfill.sql:18-35`): one `DO`
    block reads `rolsuper OR rolbypassrls` for `current_user`; where neither, it creates a policy
    `<name>_backfill ON <table> TO CURRENT_USER USING (true) WITH CHECK (true)`, runs its
    statements and drops the policy again — all in the one transaction, so no policy outlives it.
  - **A `NO TRANSACTION` batched backfill** cannot drop in the same transaction, so it writes the
    safeguard anew, as 0235 does (`0235_work_item_side_tables_backfill.sql:22-64`): the `DO` block
    creates the policy before its loop, `COMMIT`s each batch, and drops the policy after the last.
    A run killed between batches leaves the policy behind; `database.isolation_bypassed` reports it
    (`multi-tenancy.md:42-46`), and the migrator's next run drops every `%_backfill` policy before
    any pending file (`cmd/migrate/main.go:336-354`), so the file's own `CREATE POLICY` succeeds.
    The policy's name therefore ends in `_backfill`.
- The highest migration on `main` is 0450 (`db/migrations/0450_workspace_branding_validate.sql`).
  The branch numbers from 0451 (§3).

## 2. The tables as they stand

| Table | What matters | Constraints and indexes | Row security | Load |
|---|---|---|---|---|
| `work_item` (`schema.sql:1240-1381`) | `type item_type`, `parent_id`, `path` (`/<uuid>/…/`, own id last; `Compiler.go:835-842`), `depth`, `bucket_id`, `status`, `entry_type` (null is the shape's system type, `schema.sql:1310-1311`), `is_completed`, `due_at`, `order_key`, `deleted_at`, `archived_at`, `collection_id` | Unnamed CHECKs: `is_completed = (completed_at IS NOT NULL)`; **`(type='TASK') = (parent_id IS NULL)`** (1292); **`bucket_id IS NULL OR type='TASK'`** (1293). `work_item_parent_id_fkey` CASCADE; `work_item_entry_type_fkey (tenant_id, entry_type) → entry_type (tenant_id, key)`. 25 indexes, among them `wi_board_bucket_idx` and `wi_board_status_idx` (partial `deleted_at IS NULL AND parent_id IS NULL`, 1329-1332), `wi_figure_open_idx` (1337), `wi_parent_idx (tenant_id, parent_id, order_key)` (1350), `wi_level_order_idx (tenant_id, collection_id, parent_id, order_key C, id)` (1355; "level" here means one rung of the tree), `wi_query_order_idx` (1361), `wi_path_idx (tenant_id, path text_pattern_ops)` (1363), `wi_due_idx` (1333), `wi_due_open_idx` (0442, missing from `schema.sql`) | FORCE | The hottest table. 1.2 GB per 10⁶ entries, 70 % indexes. Largest measured workspace 1 222 737 entries, about 400 000 per collection (`test/load/seed/main.go:53`) |
| `entry_type` (`1154-1195`) | `key`, `level text CHECK IN ('TASK','WORK_PACKAGE','ACTIVITY')` (the **shape**), `system`, `hub_id`, `allowed_children text[]`, `icon` CHECK `^[a-z][a-z0-9-]{0,39}$` | `entry_type_key_uq UNIQUE (tenant_id, key)` (1187); `entry_type_system_uq (tenant_id, level) WHERE system` (1194); `entry_type_hub_fkey` CASCADE | FORCE (`0216_entry_type.sql:56-60`) | Small, read per request |
| `item_capability_profile` (`1122-1130`) | `tenant_id` nullable (null is the system's), `type`, `capabilities`, `allowed_child_types`, `max_depth` | `icp_uq` | ENABLE, no FORCE (`0002_capability_profiles.sql:29`) | After the build only `capabilities` is read |
| `setting_value` (`1136-1151`) | `level IN (WORKSPACE, HUB, COLLECTION, PERSON)`, `scope_id`, `key ~ '^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$'`, `value jsonb`, `hold IN (SET, LOCK, RESTRICT)` | `UNIQUE (tenant_id, level, scope_id, key)` | FORCE | The module gate reads `module.%` for workspace and hub (`setting/Modules.go:146-155`; `SettingValue.sql:4-12`) |
| `instance_setting` (`4394-4400`), `plan_setting` (`4420-4426`) | free keys, `lock_origin` / `locked` | keys `key` / `(plan_id, key)` | none | Read with the module area |
| `tenant` (`125-176`) | `settings jsonb` (structure layer under `structure`, `Settings.sql:56-76`), `version`, `sync_epoch` | | FORCE, `tenant_self` | Read per request |
| `container` (`1003-1060`) | `policies jsonb` (`structure` = the layer), `version` | `container_tenant_id_uq` | FORCE | One row per hub and collection |
| `structure_preset` (`2114-2130`), `installation_preset` (`4430-4448`) | `settings jsonb` with `views` at the top | | FORCE / none | Small |
| `entry_link` (`1988-2016`), `link_type` (`1964-1985`) | `own_type` is a stored generated column over the six system keys (`1992-1994`) with `entry_link_type_fkey` on it (`2009-2010`) | | FORCE | Not changed by this concept |
| `label` (`1102-1115`), `item_label` (`1383-1394`) | labels per collection | `item_label_reverse_idx (tenant_id, label_id, item_id)` | FORCE | No ceiling per collection |
| `saved_view` (`2468-2484`) | `query jsonb`, `grouping jsonb`, `layout text`, `sharing` | `saved_view_key_uq` | FORCE | A view's level is a `level` leaf of `query`; no column |
| `page` (`1600-1645`), `post` (`8237-8256`), `whiteboard` (`1857-1884`) | `page.hub_id NOT NULL`, `page.parent_id` | `page_tree_idx (tenant_id, hub_id, parent_id, order_key)` | FORCE | The base note is a `page` row; no schema change |
| `change_log` (`3733-3753`), `audit_log` (`3258-3290`), `activity_entry` (`2138-2188`) | | partitioned | | One record per write |
| `migration_cursor` (`5572-5577`) | `name ~ '^[0-9]{4}_[a-z0-9_]{1,80}$'`, `position ≤ 200` | | app role has no access | Backfill ledger |

**Why `part_of` is not a link.** `entry_link.own_type` is a generated column whose `CASE` lists
exactly the six system keys; any other key becomes `own_type` and must satisfy
`entry_link_type_fkey (tenant_id, own_type) → link_type (tenant_id, key)` (`schema.sql:1964-1968,
1992-1994, 2009-2010`; `0220_entry_link.sql:7-9`). PostgreSQL 15 is the floor
(`multi-tenancy.md:164`) and 16 runs in CI (`ci-cd.md:62`); neither changes a generated expression
in place (`SET EXPRESSION` exists from 17 and rewrites the table). A workspace may own a link type
`part_of` today, since `link_type.key` reserves only the six. The parent in another place is
therefore the column `work_item.part_of_id` (§4.3). Nothing a person sees changes.

## 3. The migrations, in order

Each server stage of [`build.md`](./build.md) lands its own files: S1 (levels and hierarchy) 0451
to 0457, S2 (views and grouping) 0459, S3 (products and options) 0460; 0458 is S1's rebuild of the board's level indexes (§5). A migration merged to `main`
first moves the numbers up; the release gate reads its number from the file name (§7).

| File | Stage | Kind | Content | Lock, and why it is safe (rule 12) |
|---|---|---|---|---|
| `0451_level.sql` | S1 | transaction, `SET LOCAL lock_timeout = '5s'` | `CREATE TABLE level` with row security and grants (§4.1); the helper `work_item_path_ids` (§8.3); one `ALTER TABLE work_item ADD COLUMN IF NOT EXISTS level text, ADD COLUMN IF NOT EXISTS part_of_id uuid` — no constraint | The new table locks nothing released. The two columns without a default are one catalogue change under one brief `ACCESS EXCLUSIVE` on `work_item`, with no scan; `lock_timeout` bounds the wait. An old binary names neither column |
| `0452_entry_type_level_key.sql` | S1 | transaction, `lock_timeout` | one `ALTER TABLE entry_type ADD COLUMN IF NOT EXISTS level_key text, ADD CONSTRAINT entry_type_level_key_check … NOT VALID, ADD CONSTRAINT entry_type_level_fkey … NOT VALID` (§4.4) | One brief `ACCESS EXCLUSIVE` on the small `entry_type`; no scan |
| `0453_level_indexes.sql` | S1 | `NO TRANSACTION` | `CREATE INDEX CONCURRENTLY IF NOT EXISTS` for the five indexes of §5, `wi_part_of_idx` and `wi_level_key_idx` first: the references of 0455 need them, the cascading one by `TestEveryCascadingForeignKeyHasAnIndex` (decided) | `SHARE UPDATE EXCLUSIVE`: writes pass. Duration on 10⁶ and 10⁷ entries measured in stage S1 |
| `0454_work_item_root_check_drop.sql` | S1 | transaction | drops the CHECK "a root is a task", found by its columns, and fails if one remains (§4.2) | Catalogue change, brief `ACCESS EXCLUSIVE`. It widens: every row an old binary writes still passes. A file of its own: its `ALTER` is built inside a `DO` block, which the lock test cannot read, so no constraint is added there |
| `0455_work_item_level_constraints.sql` | S1 | transaction, `lock_timeout` | one `ALTER TABLE work_item` with the five `ADD CONSTRAINT … NOT VALID` of §4.2 and §4.3 | One brief `ACCESS EXCLUSIVE`; `NOT VALID` scans nothing |
| `0456_level_validate.sql` | S1 | `NO TRANSACTION` | `VALIDATE CONSTRAINT` for `work_item_level_own_check`, `work_item_level_fkey`, `work_item_part_of_fkey`, `work_item_part_of_not_self_check`, `entry_type_level_key_check`, `entry_type_level_fkey` | `SHARE UPDATE EXCLUSIVE`; the `work_item` validations scan once (measured in S1; estimate 12 GB at 10⁷) |
| `0457_work_item_part_of_validate.sql` | S1 | `NO TRANSACTION` | `VALIDATE CONSTRAINT work_item_part_of_or_parent_check` — in its own file, as decided | as above |
| `0459_structure_views_backfill.sql` | S2 | `NO TRANSACTION`, batched, `migration_cursor` | the views rewrite in four places (§6.3) | row locks per batch of 500; no table lock |
| `0460_module_options_backfill.sql` | S3 | transaction, one idempotent statement per table | the options `ON` where a module is on; *Types and forms* where a structure layer names entry types; `module.insight` from `module.goals` (§6.1, §6.2) | `INSERT … ON CONFLICT DO NOTHING`: `ROW EXCLUSIVE` only. Where the migrator is neither superuser nor `BYPASSRLS` (a managed database), the `_backfill` safeguard's `CREATE POLICY` on `setting_value`, `tenant` and `container` takes `ACCESS EXCLUSIVE` on each, held until the transaction commits, so their readers wait for the whole backfill: 0.3 s at 10⁶ with 200 workspaces and 2 199 hubs ([evidence](../../../evidence/levels-s3-1000000-2026-11-29.md)) |
| `0463_verification_option_backfill.sql` | S4 | transaction, one idempotent statement per table | the Wiki's *Verification* `ON` where the Wiki is on, and at every hub that stores *Drafts* true (§6.1) | as 0460; the safeguard's `ACCESS EXCLUSIVE` holds `setting_value` alone |

`db/schema.sql` is changed in the same commit as each file and held to the migrations by
`test/integration/schema_reference_test.go`. It gains `wi_due_open_idx`, which 0442 creates and the
reference file lacks (`grep -c wi_due_open_idx db/schema.sql` = 0;
`0442_work_item_due_open_index.sql:30-32`) — a finding fixed on the branch.

**No contract step in this release.** The **following** release opens the release gate on an
existing installation (§7): its first migration (numbered then) runs the statements of 0460, 0463 and the
walk of 0459 again — both idempotent, the walk under cursor names of its own — so that whatever a
binary of this release's predecessor wrote during the rollout (a module switched on at a hub without
its options, a structure stored with the old *List* views) is carried over, and then raises
`schema_compatibility_floor()` to at least 451: to 451 where the function answers less, never
lower, because a new installation of this release starts with its floor at its newest migration
(§7). `0445_work_item_slim_entry_drop.sql:114-120` replaced the function with 442 outright; that
pattern would lower a new installation's floor here. `make gate-upgrade` of that release (this release's binary on its schema) proves both. That
migration is not on this branch; stage S1 writes it into `versioning-release.md` §4, *Scheduled
contract steps*, and the release notes name it. A later release drops `wi_board_bucket_idx`,
`wi_board_status_idx` once no binary reads by `parent_id IS NULL` on the board;
`wi_figure_open_idx` stays, because the collection's figure keeps counting roots (Q-10 of the data
analysis, decided).

## 4. The target schema

### 4.1 The table `level`

The Go type is `work.LevelDefinition`; the table is `level` (decided). A comment on
`entry_type.level` and on `setting_value.level` says what "level" means there (the shape; a
settings level).

```sql
CREATE TABLE IF NOT EXISTS level (
  id            uuid PRIMARY KEY,
  tenant_id     uuid NOT NULL REFERENCES tenant(id) ON DELETE CASCADE,
  -- The hub it is defined at; null is the whole workspace (as entry_type.hub_id).
  hub_id        uuid,
  key           text NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]{0,49}$'),
  system        boolean NOT NULL DEFAULT false,
  -- The shape, spelled as entry_type.level spells it.
  shape         text NOT NULL CHECK (shape IN ('TASK', 'WORK_PACKAGE', 'ACTIVITY')),
  -- A person's content (rule 10); empty only on a system level nobody named.
  name          text NOT NULL CHECK (char_length(name) <= 60 AND (system OR btrim(name) <> '')),
  plural_name   text NOT NULL DEFAULT '' CHECK (char_length(plural_name) <= 60),
  translations  jsonb NOT NULL DEFAULT '{}'::jsonb
                  CHECK (jsonb_typeof(translations) = 'object' AND pg_column_size(translations) <= 65536),
  icon          text NOT NULL CHECK (icon ~ '^[a-z][a-z0-9-]{0,39}$'),
  -- The workspace's one rank order over every level, hubs' levels included: a fractional order
  -- key, as work_item.order_key (service.OrderKeyBetween); the position is computed at read.
  rank_key      text NOT NULL CHECK (char_length(rank_key) BETWEEN 1 AND 64),
  children      text[] NOT NULL DEFAULT '{}' CHECK (cardinality(children) <= 30),
  standalone    boolean NOT NULL DEFAULT false,
  nests         smallint NOT NULL DEFAULT 0 CHECK (nests BETWEEN 0 AND 11),
  board         boolean NOT NULL DEFAULT false,
  archived_at   timestamptz,
  created_at    timestamptz NOT NULL,
  updated_at    timestamptz NOT NULL,
  version       integer NOT NULL DEFAULT 1,
  UNIQUE (tenant_id, id),
  CONSTRAINT level_key_uq UNIQUE (tenant_id, key),
  -- The target of entry_type's reference, which holds a type's shape to its level's.
  CONSTRAINT level_key_shape_uq UNIQUE (tenant_id, key, shape),
  CONSTRAINT level_hub_fkey FOREIGN KEY (tenant_id, hub_id)
    REFERENCES container (tenant_id, id) ON DELETE CASCADE,
  CONSTRAINT level_system_check
    CHECK (NOT system OR (key = lower(shape) AND hub_id IS NULL AND archived_at IS NULL)),
  CONSTRAINT level_board_shape_check CHECK (NOT board OR shape = 'TASK'),
  CONSTRAINT level_step_childless_check CHECK (shape <> 'ACTIVITY' OR cardinality(children) = 0)
);
CREATE UNIQUE INDEX IF NOT EXISTS level_system_uq ON level (tenant_id, shape) WHERE system;
CREATE INDEX IF NOT EXISTS level_hub_idx ON level (tenant_id, hub_id) WHERE hub_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS level_rank_idx ON level (tenant_id, rank_key COLLATE "C");
ALTER TABLE level ENABLE ROW LEVEL SECURITY;
ALTER TABLE level FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON level
  USING (tenant_id = current_tenant_id()) WITH CHECK (tenant_id = current_tenant_id());
GRANT SELECT, INSERT, UPDATE, DELETE ON level TO hubtask_app;
```

- `key = lower(shape)` gives `task`, `work_package`, `activity` for the system rows.
- **System rows are written lazily** (decided). A workspace without an own level has no `level`
  row; its three system levels are read from `work.SystemLevels()` in the order *task*,
  *work package*, *activity*. The first `CreateLevel` of a workspace writes the three system rows
  in its own transaction, under the vocabulary lock below, before the new row; from then on every
  level of the workspace has a row, so the order is never half implicit.
- **The rank is a fractional order key.** `rank_key` is compared `COLLATE "C"` and made by
  `service.OrderKeyBetween` (`core/domain/service/Ordering.go:52`), as `order_key` is. An insert
  or a move writes only the row that moves: its key between its new neighbours'. No other row
  changes, so no churn of versions, sync records or audit entries. The position the API answers
  (`Level.rank`) is computed at read, counting only the levels the reader may read
  ([`contract.md`](./contract.md) §2), so a hub's own level the reader cannot see leaves no gap.
- `level_hub_fkey` cascades; `level_hub_idx` serves it.
- No actor column. `level` stays out of PG-7's set of tables that hold a person
  (`test/privacy/PG7_catalogue_test.go:36-60`), as `entry_type` does. The audit trail records who
  changed a level.
- **A key unique against entry types as well** (`levels.key_taken`) is a rule over two tables; no
  constraint holds it, and a check-then-insert in two transactions lets both pass (`known-traps.md`,
  "A read-then-write without a lock"). `CreateLevel` and `CreateEntryType` both take
  `SELECT 1 FROM tenant WHERE id = current_tenant_id() FOR UPDATE` before the check. The same lock
  holds the bounds: at most thirty levels in a workspace **not archived** (an archived level does
  not count, decided) and at most ten own levels a hub (`levels.hub_full`, decided). Structure
  writes take that row `FOR SHARE` (`Settings.sql:60-63`) and wait for one vocabulary write at
  most.
- **Keys are unique across the workspace**, a hub's own levels included, as entry types' keys are
  (`entry_type_key_uq`, `schema.sql:1187`). A person who may not read a hub learns from
  `levels.key_taken` that a key exists there — the disclosure entry types already make, accepted
  and named in [`security-performance.md`](./security-performance.md) §3.

### 4.2 `work_item.level` and the dropped CHECK

```sql
-- in 0451, the work_item part: one ALTER, no constraint
ALTER TABLE work_item ADD COLUMN IF NOT EXISTS level text, ADD COLUMN IF NOT EXISTS part_of_id uuid;

-- 0455: one ALTER, every clause NOT VALID; 0453 built the indexes the references need
ALTER TABLE work_item
  -- Only a workspace's own level is stored: a system level is null, as entry_type is (one spelling).
  ADD CONSTRAINT work_item_level_own_check
    CHECK (level IS NULL OR (level ~ '^[a-z][a-z0-9_]{0,49}$'
                             AND level NOT IN ('task', 'work_package', 'activity'))) NOT VALID,
  ADD CONSTRAINT work_item_level_fkey
    FOREIGN KEY (tenant_id, level) REFERENCES level (tenant_id, key) NOT VALID,
  ADD CONSTRAINT work_item_part_of_fkey
    FOREIGN KEY (tenant_id, part_of_id) REFERENCES work_item (tenant_id, id)
    ON DELETE SET NULL (part_of_id) DEFERRABLE INITIALLY DEFERRED NOT VALID,
  -- One parent of either kind: a tree parent or a parent in another place, never both.
  ADD CONSTRAINT work_item_part_of_or_parent_check
    CHECK (parent_id IS NULL OR part_of_id IS NULL) NOT VALID,
  ADD CONSTRAINT work_item_part_of_not_self_check
    CHECK (part_of_id IS DISTINCT FROM id) NOT VALID;
```

- **One spelling per level.** A system level is `NULL`; a level of the workspace's own is its key.
  A ladder's name for its place (*task* read as "Story") writes nothing on the entry.
  `ChangeEntryLevel` to a system level writes `NULL`. This matches "an entry without one stands on
  the system level of its shape" (concept §4.1).
- **The level's shape is held by the application.** `work_item.type` is the enum `item_type` and
  `level.shape` is text, so no composite reference compares them. `Hierarchy` checks it, and a
  repository test asserts after every door that `level.shape = work_item.type` for every row with a
  level.
- **`ON DELETE NO ACTION`.** A level in use cannot be deleted; it is archived, as an entry type is
  (`EntryType.sql:57-64`). The tenant purge deletes `level` and `work_item` in one cascade, and
  `NO ACTION` checks at the end of that statement (`Admin.sql:254-275`).
- **A change of shape resets the level.** An entry changing its `type` (a shape change, as today)
  is written with `level = NULL`. A repository test asserts it.

```sql
-- 0454: the CHECK has no name (0001_init.sql:267-269). It is found by the columns it names,
-- exactly type and parent_id, not by its text, which differs between server versions.
-- +goose StatementBegin
DO $root_is_a_task$
DECLARE found text;
BEGIN
  SET LOCAL lock_timeout = '5s';
  FOR found IN
    SELECT c.conname FROM pg_constraint c
     WHERE c.conrelid = 'work_item'::regclass AND c.contype = 'c'
       AND (SELECT array_agg(a.attname::text ORDER BY a.attname) FROM pg_attribute a
             WHERE a.attrelid = c.conrelid AND a.attnum = ANY (c.conkey)) = ARRAY['parent_id', 'type']
  LOOP
    EXECUTE format('ALTER TABLE work_item DROP CONSTRAINT %I', found);
  END LOOP;
  IF EXISTS (SELECT 1 FROM pg_constraint c
              WHERE c.conrelid = 'work_item'::regclass AND c.contype = 'c'
                AND (SELECT array_agg(a.attname::text ORDER BY a.attname) FROM pg_attribute a
                      WHERE a.attrelid = c.conrelid AND a.attnum = ANY (c.conkey)) = ARRAY['parent_id', 'type']) THEN
    RAISE EXCEPTION 'work_item still holds a CHECK over type and parent_id';
  END IF;
END $root_is_a_task$;
-- +goose StatementEnd
```

Matched by `conkey` (decided), so the text `pg_get_constraintdef` prints, which may differ between
PostgreSQL 15 and 16, does not matter; a CHECK that survives fails the migration instead of leaving
a database where every new ladder is refused. A migration test on PostgreSQL 15 and 16 asserts
afterwards that no CHECK on `work_item` names exactly `type` and `parent_id`, and that the CHECK
`bucket_id IS NULL OR type = 'TASK'` (`bucket_id`, `type`) is still there (concept §10.1: it stays).
`schema.sql:1292` loses its line in the same commit.

### 4.3 `work_item.part_of_id`

The column comes with 0451 and its three constraints with 0455 (§4.2).

- **One parent in another place per entry** holds by construction (one column).
- **Deferrable**, as `page_parent_fkey` is (`schema.sql:1635-1638`): a restore writes in
  identifier order and may write a part before its parent.
- **The hard delete of the parent.** `PurgeWorkItems` deletes by identifiers read and journaled
  before (`Trash.sql:265-272`). A new statement `ClearPartsOfPurged` runs first, in the same
  transaction:
  `UPDATE work_item SET part_of_id = NULL, version = version + 1, updated_at = $now WHERE tenant_id = current_tenant_id() AND part_of_id = ANY($ids) RETURNING id, version, collection_id`.
  Its rows write the history line `item.parent_removed` on each part (UC-WRK-48 check 4) and each
  part's change record. `ON DELETE SET NULL` stays as the net for a path that forgets. The
  retention purge ends in `PurgeWorkItems` too (`db/queries/Retention.sql`), so it takes the same
  path; stage S1 confirms that by a test.
- **Rank, loops, collections and rights** are the application's (`application.md` §2.4): the
  parent ranks strictly higher, lives in another collection, the child has no tree parent, and the
  write takes `SELECT … FOR UPDATE` on the child and walks its ancestors upwards under that lock —
  the tree parent and the parent in another place together, at most 30 steps (`PartOfChain`,
  §8.2), because a loop can run through both kinds. Every path that changes an entry's level
  checks the rank both ways (`links.part_of_level`): the entry's new level still ranks below its
  parent in another place, and still above every part that names it (decided).

### 4.4 `entry_type.level_key`

```sql
-- 0452: one ALTER of the released table entry_type
ALTER TABLE entry_type
  ADD COLUMN IF NOT EXISTS level_key text,
  ADD CONSTRAINT entry_type_level_key_check
    CHECK (level_key IS NULL OR level_key NOT IN ('task', 'work_package', 'activity')) NOT VALID,
  -- The type's shape is its level's: entry_type.level and level.shape are both text.
  ADD CONSTRAINT entry_type_level_fkey
    FOREIGN KEY (tenant_id, level_key, level) REFERENCES level (tenant_id, key, shape) NOT VALID;
```

`entry_type.level` keeps the shape and its CHECK; `entry_type_system_uq` stays (concept §10.1). A
type with `level_key IS NULL` sits on every level of its shape; a system type always has it null.
An old binary reads `level` as before.

### 4.5 What does not change

`item_type`, `work_item.type`, `item_capability_profile` (its `allowed_child_types` and
`max_depth` stay and are no longer read for placement), `entry_link`, `link_type`, `saved_view`,
`template`, `page`, `post`, `sprint_entry`, `goal_entry`, `custom_field_definition.applies_to`
(fields keep applying by shape, concept §12). Options are rows of `setting_value`,
`plan_setting` and `instance_setting`; no column.

## 5. Indexes on `work_item` (`0453`, all `CONCURRENTLY`)

Each index costs every write of the largest table, whose bytes are 70 % indexes already
(`observability-reliability.md` §13.2). Each one below names the read it serves. Two further
indexes are built only if the measurement of stage S2 shows the read over its budget (§9).
`wi_part_of_idx` and `wi_level_key_idx` are built first: the references 0455 adds need them.

| Index | Definition | Serves |
|---|---|---|
| `wi_level_key_idx` | `(tenant_id, level) WHERE level IS NOT NULL` | the reference check when a level row is deleted; `LevelInUse`; `LevelOfHubInCollection` (as `EntryTypeOfHubInCollection`, `EntryType.sql:81-100`) |
| `wi_by_level_idx` | `(tenant_id, collection_id, type, (CASE WHEN level IS NULL THEN '' ELSE level END), order_key COLLATE "C", id) WHERE deleted_at IS NULL` | a view listing one level in manual order (keyset over `order_key, id`, `api-guidelines.md` §4); the counts per level of the ladder previews |
| `wi_board_on_level_bucket_idx` | `(tenant_id, collection_id, (CASE WHEN level IS NULL THEN '' ELSE level END), bucket_id, order_key COLLATE "C", id) WHERE type = 'TASK'` (0458) | the board's columns on its level, children of the same level included (L-6); the six board statements, which move and count trashed entries too |
| `wi_board_on_level_status_idx` | as above with `status` in place of `bucket_id` | the board by status under a workflow |
| `wi_part_of_idx` | `(tenant_id, part_of_id) WHERE part_of_id IS NOT NULL` | the parts of a parent; progress; the index `ON DELETE SET NULL` needs |

Measured first, built only on need: a covering progress index
`(tenant_id, parent_id) INCLUDE (is_completed) WHERE deleted_at IS NULL AND archived_at IS NULL AND parent_id IS NOT NULL`
(`wi_parent_idx` serves the same lookup with heap fetches); a parent grouping index
`(tenant_id, collection_id, (coalesce(parent_id, part_of_id)), order_key COLLATE "C", id) WHERE deleted_at IS NULL`
(`wi_level_order_idx` serves a tree parent alone).

The names avoid the prefix `wi_level_` for the new meaning: `wi_level_order_idx` already means
"one rung of the tree" (`schema.sql:1352-1356`).

The level is keyed as `CASE WHEN level IS NULL THEN '' ELSE level END`, immutable and indexable. Not as
`coalesce(level, '')`: under row-level security PostgreSQL counts a COALESCE as leaky and filters it
behind the tenant policy, so it is never an index condition (`known-traps.md`, "A COALESCE under
row-level security"). `lower(type::text)`, which `Builder.go:200-202` uses for `entry_type`, goes
through the enum's text output and is not used in an index. The use case turns a level key into the
pair (shape, stored key or `''`) before the statement is built; the compiler emits
`wi.type = $s AND CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END = $k`, which matches the
index exactly. Every index on the level is partial, and the planner takes an expression's statistics
only from a non-partial index, so `wi_level_key_stat` (0458, `CREATE STATISTICS` on the CASE) gives
it the levels' frequencies; without it a level of thousands is reckoned at 0.5 % of its collection
and read by a plain index scan.

## 6. Backfills

### 6.1 Options `ON` where a module is on (`0460`)

- **Rule** (concept §10.1; UC-WRK-50 check 13): every option of a product is written `"ON"` where
  its module is stored on, so nothing a hub has today disappears — except Agents' *Every act
  approved*, below. A key that already holds a value keeps it (`ON CONFLICT DO NOTHING`).
- **Copy the stored rows; resolve nothing in SQL.** For each stored `module.<m>` whose value is
  `true` — in `setting_value` at `WORKSPACE` and `HUB`, in `plan_setting`, in `instance_setting`
  (`Module.go:73-91`) — insert `module.<m>.<option>` = `"ON"` at the same level and scope with the
  same `hold`, `allowed`, `set_by` and `updated_at` (in `plan_setting` `locked`; in
  `instance_setting` `lock_origin`, `updated_by`, `updated_at`), exactly the columns 0444 copies
  (`0444_module_posts_backfill.sql:27-47`). A hub that stores nothing inherits its workspace's
  row, which is today's behaviour. A stored `false` writes nothing: the option is off with its
  product. Resolving the effective state in SQL would copy `setting.Resolve`
  (`setting/Resolve.go:21-50`) into a migration that then drifts.
- **The option keys written** are the `module.*` keys of the catalogue in `application.md` §3.1,
  for every module stored on: Workflows `types_forms`, `approvals`, `own_levels`; Planning
  `estimates`, `sprints`, `releases`, `baselines`; Wiki (`knowledge`) `comments`, `translations`;
  Whiteboards (`whiteboard`) `comments`, `sessions`; Service desk (`service_desk`) `promises`,
  `reply_templates`, `satisfaction`, `organisations`; Assets `discovery`, `attestation`,
  `register`, `software`; Time `timesheets`, `capacity`, `rates_budgets`; Goals `portfolios`.
- **The Wiki's *Verification*** (`module.knowledge.verification`, the owner's word of 2026-11-29):
  it left *Drafts and verification*, so 0463 writes it as this rule writes the Wiki's other options,
  and also `"ON"` with the hold `SET` at every `HUB` that stores `knowledge.drafts` true, so a hub
  that held the joined option keeps both. The drafts flag keeps its stored value.
- **Agents' `approve_every_act`** (decided): written `"AVAILABLE"` — allowed, not in the standard
  set — at each `WORKSPACE` that stores `module.agents` true or has a `HUB` that does, and at a
  `plan_setting` or `instance_setting` row that stores it true; never at a hub. No hub then resolves
  it in use (application §3.2 step 5), so each workspace's agent policies keep deciding as before
  (UC-WRK-50 check 13). A workspace that stores nothing — every new one — falls back to Hubtask's
  default ●, so its hubs get the option with Agents.
- **Help articles** (`module.knowledge.help_articles`): written at each place that stores
  `module.knowledge` true **and** where the desk resolves on for that place, computed in SQL for
  that one pair (decided): at a `HUB` row, the desk is on when the hub stores `module.service_desk`
  true, or stores nothing and its workspace stores it true; at a `WORKSPACE` row, when the
  workspace stores it true; at `plan_setting` and `instance_setting`, when the same plan or the
  installation stores it true.
- ***Types and forms* where entry types are configured** (decided): besides the rule above,
  `module.workflows.types_forms` = `"ON"` is written at each place whose stored structure layer
  names entry types — `tenant.settings #> '{structure,settings,entry_types}'` at its `WORKSPACE`,
  `container.policies #> '{structure,settings,entry_types}'` at its `HUB` or `COLLECTION` — with
  the hold `SET`, `ON CONFLICT DO NOTHING`. Reading `tenant` and `container` needs their backfill
  policies as well (§1). A system type's key is never gated ([`application.md`](./application.md)
  §3.1), so an entry made on a system type passes wherever the option stands.
- **The flag options are not written.** `knowledge.public_links`, `knowledge.drafts`,
  `servicedesk.public_forms` and `goals.public_roadmaps` keep their stored values and their
  defaults; a value stored before this release is in force afterwards (UC-WRK-50 check 17).
- **Values** are the jsonb text `"ON"`. The kinds (`ON`/`AVAILABLE`/`OFF` above a hub, `ON`/`OFF`
  at a hub and a collection) are the catalogue's; the migration writes only `"ON"`, and
  `"AVAILABLE"` for `approve_every_act` with the hold `SET` whatever Agents' own hold is.
- **Stable hubs later.** When the workspace changes a standard set, the application pins the
  effective value on every hub that uses the product and stores nothing for the option, as
  `PinHubSettingValues` (`SettingValue.sql:37-57`) and `keepHubs` (`setting/Modules.go:373-405`)
  pin today. The backfill does not write every hub.
- **Idempotent, one statement per table and source**, as 0444, inside one `DO` block that creates
  the policies `module_options_backfill` on `setting_value`, `tenant` and `container` where the
  migrator is bound, and drops them before it ends (§1, the transactional pattern): a rerun writes
  nothing new, so no cursor. The file bumps `instance_setting 'level.version'` as 0444 does
  (`0444_module_posts_backfill.sql:8-11, 49-51`), so a module screen opened before the update
  cannot save its area over the new keys. Its runtime on the largest installation is measured in
  S3; if one statement exceeds five seconds, it becomes a walk by `tenant_id` with a cursor.
- **The following release runs it again** (§3), so a hub an old binary switched on during the
  rollout gets its options too.
- **An old binary** reads `module.%` by prefix (`SettingValue.sql:11`) and resolves only the ten
  known keys (`Module.go:154-160`); `OfSettingKey` answers false for an option key
  (`Module.go:61-69`). Whether the configuration export and the admin settings reader
  (`admin/InstanceValues.go`) ignore the new keys is proven in S3 by `make gate-upgrade` with the
  rows present.

### 6.2 `module.insight` where `module.goals` is stored (`0460`)

Exactly 0444 with `module.goals` → `module.insight`: every stored row at every level, with
`value`, `hold`, `allowed`, `set_by`, `updated_at` (and `locked`, `lock_origin`, `updated_by`)
copied, `ON CONFLICT DO NOTHING`. An old binary does not know `INSIGHT`
(`Module.go:37`).

### 6.3 The views rewrite (`0459`)

- **The match is jsonb equality.** Key order does not matter in jsonb; **array order does**, which
  is what "exactly" means.
  - old *List*: `{"offered": ["LIST_COLLAPSED"], "default": "LIST_COLLAPSED"}` (`Presets.go:120-123`)
  - old *Tasks*: `{"offered": ["LIST_COLLAPSED", "LIST_EXPANDED"], "default": "LIST_COLLAPSED"}` (`Presets.go:139-142`)
  - new for both: `{"offered": ["LIST_COLLAPSED", "LIST_EXPANDED", "KANBAN", "TIMELINE", "CALENDAR"], "default": "LIST_COLLAPSED"}` (the five layouts, `StructureSettings.go:63-71`)
- **Why a rewrite at all.** A stored structure layer holds a copy of the preset's values, not only
  its key: `layerDocument` stores `preset` and `settings.views`, and a read takes the stored
  `settings` (`infrastructure/postgres/StructureDocument.go:17-58, 113-137, 145-177`;
  `PresetRepository.go:186-190`; `InstallationPresetRepository.go:21`; `db/queries/Settings.sql:1-6`).
- **Four places:**

| Place | Path | Row security | Batch |
|---|---|---|---|
| `container.policies` | `{structure,settings,views}` | FORCE → backfill policy `views_backfill` | 500 rows by `(created_at, id)`, cursor `0459_views_containers` |
| `tenant.settings` | `{structure,settings,views}` | FORCE (`tenant_self`) → backfill policy | 500 by `id`, cursor `0459_views_workspaces` |
| `structure_preset.settings` | `{views}` | FORCE → backfill policy | one statement |
| `installation_preset.settings` | `{views}` | none | one statement |

- **The safeguard** is the batched pattern of §1: one `DO` block creates `views_backfill` on
  `container`, `tenant` and `structure_preset` where the migrator is bound, `COMMIT`s each batch
  with its cursor row, and drops the three policies after the last; a killed run's policies are
  dropped by the migrator's next run before the file starts again.
- **The statement per batch:**
  `UPDATE container SET policies = jsonb_set(policies, '{structure,settings,views}', $new), version = version + 1, updated_at = now() WHERE id = ANY($batch) AND policies #> '{structure,settings,views}' IN ($old_list, $old_tasks)`.
  `version + 1` makes a client that read the old structure get a `409` instead of saving the old
  value back (`Settings.sql:8-23`).
- **Not rewritten:** `config_revision`, `config_draft`, `config_template` (history and drafts) and
  the shipped templates (code). A draft holding the old value still applies a valid value.
- **Devices** learn on their next online open (decided): the client reads the container's
  structure online when it opens a collection, and the copy fills in only offline. No
  `sync_epoch` advance: that would walk every device of almost every workspace (2 451 pages for the
  largest). Offline, the board tab is missing until the container's next record.
- **An old binary** reads a wider `offered` list of values it knows (`ViewLayouts`,
  `StructureSettings.go:71`).
- The Go function `work.ViewsUpgrade(old) (new, changed bool)` (`application.md` §1, D-5) holds the
  same match; a test asserts the SQL literals equal its two inputs and its output.

### 6.4 The seed's note

Code, not a migration: `admin/Provision.go` writes one `page` in the seeded hub inside the
provisioning transaction (concept §7.9; UC-WRK-50 check 1). Existing workspaces get none.

## 7. The release gate

**What it holds.** `levels.release_incomplete` refuses the writes an older binary cannot read right
([`application.md`](./application.md) §2.2) while `schema_compatibility_floor() < N`, where `N` is
the number of the file `*_level.sql` (0451 unless a merge takes it; decided). A port
`core/port/persistence.CompatibilityFloor` answers `Reached(ctx, migration int64) (bool, error)`;
its postgres adapter compares the number with `SchemaLedger.Floor`
(`infrastructure/postgres/SchemaLedger.go:57-79`, the query `SchemaCompatibilityFloor`,
`db/queries/Instance.sql:6-8`). `N` is read once at start from the embedded migrations
directory; a unit test asserts that exactly one file matches `^[0-9]{4}_level\.sql$`.

**A new installation has it open from its first start** (decided). The floor is a function a
migration replaces with a constant (`0344_schema_compatibility_floor.sql:17-22`; `0445` raised it to
442, `0445_work_item_slim_entry_drop.sql:114-120`). On a database that had no migration before the
run, no older binary can exist. So the migrator, not a migration file, raises it there:

- `cmd/migrate/main.go` `up` (lines 205-270) already reads `before` from goose's ledger and treats
  zero as a new installation (`refuseSkippedMajor`, lines 356-367). After the pending files and the
  partition and index steps, where `before == 0`, it replaces `schema_compatibility_floor()` with
  `after`, the newest migration it applied — the same `CREATE OR REPLACE FUNCTION … LANGUAGE sql
  IMMUTABLE SET search_path = pg_catalog, pg_temp AS $$ SELECT <after>::bigint $$` as 0344, which
  keeps the function's grants. The number is formatted from the ledger's `int64`, never from input
  (rule 9). It never lowers the floor: it replaces only where `after` is above what the function
  answers. An existing database (`before > 0`) keeps the floor its migrations set. A first run
  marks the new installation (`hubtask_new_installation`) before its first migration and drops the
  mark after raising the floor, so a run repeated after a failed first one still raises it.
- `test/dbtest/Postgres.go:156-165` `Migrate` runs `goose up` and then `cmd/migrate up`, so the
  migrator sees `before > 0` on every test database. It changes to run `cmd/migrate up` alone on the
  fresh database: the harness then starts as production's first run does, and the comment of
  `TestTheShippedMigratorAppliesNothingToAMigratedDatabase` (`test/integration/migration_test.go:75-78`)
  is rewritten to say so. `MigrateTo` (lines 228-235) keeps goose: a test that stops at a version
  is an existing installation, and takes the migrator afterwards as an upgrade.
- `make dev` runs `cmd/migrate up` on its own database (`scripts/dev.sh:188-193`), so a database
  made by `make dev-down` and `make dev` has the gate open, and so has every walk and `make demo`
  against it. A development database migrated before this branch is an existing installation and
  keeps the gate closed; S14 starts from a fresh one.
- **Tests** (stage S1): `cmd/migrate/up_test.go` gains `TestANewInstallationStartsAtItsNewestMigration`
  (an empty database after `up`: the floor equals the newest file's number) and
  `TestAnUpgradeKeepsTheFloorItsMigrationsSet` (`goose.UpToContext` to 450, then `up`: the floor
  answers 442). `test/integration/schema_ledger_test.go:76-88` keeps holding the floor at or below
  the newest migration. `test/integration/release_gate_test.go`: on `dbtest.Start` an own level is
  made; after `MigrateTo(450)` and `Migrate` it is refused `levels.release_incomplete`, and the
  system levels and presets work.

**An existing installation opens it with the following release**, whose first migration raises the
floor to at least 451 (never lowers it) and runs this release's backfills again (§3). From then on
no binary below this release starts (`migration:too_old`, `versioning-release.md` §4).

**Templates wait for it too** (decided). A reworked shipped template (stage S11) names levels of
its own, so applying it before the floor would be refused part by part. Each reworked template's
file gains `"requires_floor": 451` and a new `version`; its version from `main` stays shipped,
unchanged, under `core/application/service/config/shipped/previous/`. The loader
(`config/Shipped.go:73-125`) reads both; `domain.Template` gains `RequiresFloor int`. The
gallery's read offers, per key, the newest version whose floor `CompatibilityFloor.Reached`
answers, and otherwise the previous one with `ConfigTemplate.update_waiting: true`, which the
gallery says as *The new version arrives with the next update* ([`contract.md`](./contract.md)
§10). The template lint (S11) holds every file with `requires_floor` to a previous version
beside it.

## 8. Queries

### 8.1 The rule-9 bound for `level:` and `ancestor.<level>`

`api-guidelines.md` §3.1 sets it: the vocabulary is closed and parsed into Go types
(`core/domain/model/view`); the compiler emits only constant fragments chosen by a `switch` and
does not import `fmt`; every value is a parameter; `FuzzCompile` proves it
(`infrastructure/postgres/query/Fuzz_test.go`). The precedent is `custom_fields.<key>`
(`Compiler.go:121-186`, `customValue`).

- `level` is a catalogue field (`view/Field.go`) of `KindString` with `EQ, NEQ, IN, NOT_IN` and
  grouping, as `entry_type` is (`Field.go:230-237`). Its output and grouping column is the constant
  fragment
  `coalesce(wi.level, CASE wi.type WHEN 'TASK' THEN 'task' WHEN 'WORK_PACKAGE' THEN 'work_package' ELSE 'activity' END)`.
  For a filter, the use case resolves each key against the reader's workspace's levels into
  (shape, stored key or `''`); the compiler emits `(wi.type = $n AND CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END = $m)`,
  which matches `wi_by_level_idx`. A key no level has compiles to `false`: it matches nothing
  (concept §5).
- `ancestor.<key>` is recognised by the shape `ancestor\.[a-z][a-z0-9_]{0,49}`; the key is bound,
  never spliced. `FuzzCompile` gains seeds with both shapes and asserts that no input byte appears
  in the SQL.
- Cost (`api-guidelines.md` §3, row "Cost"): a `level` comparison costs 1; grouping by `parent` or
  `ancestor.<key>` costs 2 (`query.filter_too_expensive` as today above the bound).

### 8.2 New and changed sqlc queries

All run through the transaction wrapper that sets `app.tenant_id` (rule 3).

| Query | Shape | Index, expected plan |
|---|---|---|
| `ListLevels`, `FindLevel`, `InsertLevel`, `UpdateLevel` (version-guarded), `ArchiveLevel`, `DeleteLevel` (only where `LevelInUse` answers false, as `DeleteEntryType`, `EntryType.sql:57-64`) | as `EntryType.sql`; `ListLevels` ordered by `rank_key COLLATE "C"`, keyset `(rank_key, id)` with `include_archived` | `level_key_uq`, `level_rank_idx`; thirty rows in use, archived ones paged |
| `InsertSystemLevels` | the three system rows, `ON CONFLICT (tenant_id, key) DO NOTHING`, in the first `CreateLevel`'s transaction (§4.1) | `level_key_uq` |
| `LevelRankNeighbours` | the `rank_key` of the levels just above and below a position | `level_rank_idx`, two rows |
| `CountLevelsInUse` | `count(*) FILTER (WHERE archived_at IS NULL)` for the workspace and `… AND hub_id = $h` for a hub, under the vocabulary lock | `level_key_uq` over at most thirty plus the archived; budget ≤ 2 ms |
| `LockWorkspaceVocabulary` | `SELECT 1 FROM tenant WHERE id = current_tenant_id() FOR UPDATE` | PK |
| `LevelInUse` (answers `levels.in_use`) | `EXISTS` over `work_item.level` (trashed included), over `entry_type.level_key`, over the stored ladders (`LevelInLadder`) and over the saved views: a `level` leaf naming the key in `saved_view.query`, or `ancestor.<key>` in `grouping`, each a `jsonb_path_exists` with the key bound as a jsonpath variable (decided) | `wi_level_key_idx` one probe; `entry_type` small; the saved views of the workspace through `saved_view_tenant_id_uq` (`schema.sql:2485`), no index of their own — bound: the workspace's saved views, read only on a delete; budget ≤ 50 ms at the largest workspace, measured in S1 |
| `LevelInLadder` (answers `levels.in_ladder`) | `EXISTS` over `tenant.settings #> '{structure,settings,levels}'`, `container.policies #> '{structure,settings,levels}'` and `structure_preset.settings #> '{levels}'`, each `@> jsonb_build_array(jsonb_build_object('key', $k::text))` | the workspace's containers through `container_tenant_id_uq`, one row per hub and collection — bound: the workspace's containers; budget ≤ 50 ms, measured in S1 |
| `ListLadders` (answers `ladders_broken` of `previewLevelChange`) | the same three sources, returning each stored ladder's rung keys and children for the Go check under the proposed rank | as `LevelInLadder`; budget ≤ 80 ms, measured in S1 |
| `CountPartsBrokenByRank` (answers `parents_broken`) | `SELECT c.collection_id, col.parent_id, count(*) FROM work_item c JOIN work_item p ON p.tenant_id = c.tenant_id AND p.id = c.part_of_id JOIN container col ON col.id = c.collection_id WHERE c.tenant_id = current_tenant_id() AND c.part_of_id IS NOT NULL AND c.deleted_at IS NULL AND (c.type, coalesce(c.level, ''), p.type, coalesce(p.level, '')) = ANY(…) GROUP BY 1, 2` — the pairs the proposed rank inverts, bound by the use case as arrays; per collection, so the use case counts only the collections the caller may read (T-36) | `wi_part_of_idx` over the workspace's parts, PK for each parent — bound: the workspace's parts; budget ≤ 100 ms, measured in S1 on the seed (a third of the epics have one) |
| `LevelOfHubInCollection`, `LevelOfHubUnder` | as `EntryType.sql:81-100` with `level` | `wi_level_key_idx`, `level_key_uq` |
| `SetWorkItemLevel` | `UPDATE work_item SET level = $l, updated_at = $now, version = version + 1 WHERE id = $id AND version = $v RETURNING …` | PK |
| `CountLevelInCollection` | `SELECT type, coalesce(level,''), count(*), count(*) FILTER (WHERE EXISTS child) … GROUP BY 1,2` over one collection | `wi_by_level_idx`; plan read with `HUBTASK_LOAD_EXPLAIN=1` in S1 |
| `MoveLevelEntries` | `UPDATE … SET level = $to, version = version + 1 WHERE tenant_id = current_tenant_id() AND collection_id = $c AND type = $s AND CASE WHEN level IS NULL THEN '' ELSE level END = $from AND id IN (SELECT id … ORDER BY id LIMIT 500) RETURNING id, version` | `wi_by_level_idx`; batches of 500, each its own transaction, change records per batch |
| The six board statements of `Structure.sql:382-459` | `wi.type = 'TASK' AND wi.parent_id IS NULL` becomes `wi.type = 'TASK' AND CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END = $board_level` | `wi_board_on_level_bucket_idx` / `_status_idx`, the level in the index condition |
| `ClearBoardColumns` | `UPDATE … SET bucket_id = NULL … WHERE collection_id = $c AND type = 'TASK' AND CASE WHEN level IS NULL THEN '' ELSE level END <> $board_level AND bucket_id IS NOT NULL … LIMIT 500 RETURNING id, version, the column left`, batched; what a batch moved drops out of the predicate, so the next batch and a retried one start where the last committed one ended. `PlaceByStatusBatch` and `PlaceUnplacedBatch` are the two placements bounded the same way | `wi_board_on_level_bucket_idx` |
| `ChildProgress` | `SELECT parent_id, count(*), count(*) FILTER (WHERE is_completed) FROM work_item WHERE tenant_id = current_tenant_id() AND parent_id = ANY($ids) AND deleted_at IS NULL AND archived_at IS NULL [AND id = ANY($readable)] GROUP BY 1` | `wi_parent_idx`; ≤ 200 ids |
| `PartProgress` | `SELECT part_of_id, collection_id, count(*), count(*) FILTER (WHERE is_completed) … WHERE part_of_id = ANY($ids) AND deleted_at IS NULL AND archived_at IS NULL GROUP BY 1, 2` | `wi_part_of_idx`; the use case drops each `(parent, collection)` row the reader may not read, then sums |
| `ParentSummaries` | `SELECT id, collection_id, type, level, entry_type, status, is_completed, title, deleted_at FROM work_item WHERE id = ANY($ids)` | PK |
| `ListParts` | parts of one parent, keyset `(order_key, id)` | `wi_part_of_idx` |
| `SetPartOf`, `ClearPartOf` | `UPDATE … SET part_of_id = $p, version = version + 1 WHERE id = $id AND version = $v AND parent_id IS NULL RETURNING …` | PK; the CHECK holds the rest |
| `PartOfChain` | recursive walk upwards from a candidate parent, each step to `coalesce(parent_id, part_of_id)` — the tree and the parent in another place together, since a loop may run through both — at most 30 steps, under the child's row lock; a walk that has not ended after 30 steps refuses as a loop (`links.cycle`) | PK per step |
| `PartsRankCheck` (every path that changes a level, decided) | for the entries being re-levelled: their own `part_of_id` parent's `(type, level)` and every part naming them (`part_of_id = ANY($ids)`), so the use case checks `links.part_of_level` both ways | PK for the parents; `wi_part_of_idx` for the parts; per batch of 500 |
| `ClearPartsOfPurged` | §4.3 | `wi_part_of_idx` |
| `DescendantFigures` | per page id, its path and the range's top `left(a.path, -1) \|\| '0'` read first in a `MATERIALIZED` CTE `a`, then `LATERAL (SELECT sum(efv.num), min(d.start_at), max(d.due_at), count(*) > 10000 AS truncated FROM (SELECT … FROM work_item d WHERE d.tenant_id = current_tenant_id() AND d.path ~>=~ a.path AND d.path ~<~ a.path_end AND d.id <> a.id AND d.deleted_at IS NULL AND d.archived_at IS NULL AND (a.collection_id = ANY($whole) OR d.id = ANY($readable)) ORDER BY d.path COLLATE "C" LIMIT 10001) d LEFT JOIN LATERAL (entry_field_value efv under the key's live definition in the entry's collection or workspace-wide) …)`, numbered by path after the limit, the sums over the first 10 000 only (decided); neither archived nor trashed, as progress counts. The anchor predicate is the reader's bound per collection of the page as progress reads it (`PartsReading.readableChildren`: the whole collection, else the entries shared with them, as `AnchorCollections` compiles it), so a guest of one entry sums only what their list shows (decided; `progress_reader_test.go`). One statement a page for the dates and every custom key asked: the subtree read once, grouped by `GROUPING SETS ((), (key))` into one row of the dates and one per key | `wi_path_idx`. A `LIKE a.path \|\| '%'` cannot use it, the pattern not being a constant; the `~>=~ / ~<~` range can. `'0'` is the byte after `'/'`. The top is a column, not computed in the condition: `left()` and `\|\|` are not leakproof, so under row-level security the range would have no top as an index condition (`known-traps.md`). Tree order is the paths' bytes (`COLLATE "C"`). Plan checked as `hubtask_app` (`TestDescendantFiguresStopAtTenThousand`) |
| `CountHubsUsingModules` (answers `ModuleState.hubs_using`, decided) | one statement over the workspace's hubs left-joined to their stored `module.%` rows at `HUB`: per module the hubs that store `true`, plus, where the workspace resolves the module on, the hubs that store nothing | `container_tenant_id_uq` for the hubs, `setting_value`'s unique `(tenant_id, level, scope_id, key)` per hub — bound: the workspace's hubs; budget ≤ 20 ms, measured in S3 |
| `CountOptionReach` (answers `previewModuleOptionReach`) | one count per object kind the option holds (§3.1 of [`application.md`](./application.md), the operations it gates: sprints, estimates, releases, open approvals, …) over the place's collections | each kind's table by its `(tenant_id, collection_id …)` index, named with its plan in S3 — bound: one hub's collections, or one collection; budget ≤ 100 ms, measured in S3 |

### 8.3 Grouping (`Compiler.go`, `Groups`, lines 121-186)

| Group by | Key | Strategy |
|---|---|---|
| `level` | the constant fragment of §8.1 | `columns` with the ladder's levels bound as known values (≤ 8); `wi_by_level_idx` reads one ordered page per level |
| `parent` | `coalesce(wi.parent_id, wi.part_of_id)` | `numbered`; `skipped` through `wi_level_order_idx` for a tree parent alone. Bounded by `MaxGroups` |
| `ancestor.<key>` | the nearest ancestor on that level (decided: with a nesting level, the nearest decides) | two phases: (1) the ancestors `A` = the entries on that level in the scope (`wi_by_level_idx`), bounded by `MaxGroups`; (2) one `LATERAL` page per ancestor over its subtree (the `path` range of `DescendantFigures`), `ORDER BY order_key, id LIMIT probe`, the nearest ancestor chosen by the longest path prefix; *Without <level>* = rows with **no ancestor on that level at all** (decided), not rows outside this page's `A`: `NOT EXISTS (SELECT 1 FROM work_item a WHERE a.tenant_id = current_tenant_id() AND a.id = ANY(work_item_path_ids(wi.path)) AND a.id <> wi.id AND a.type = $s AND CASE WHEN a.level IS NULL THEN '' ELSE a.level END = $k AND a.deleted_at IS NULL)`, the level's predicate that of `wi_by_level_idx`, the plan read in S2; for a part, the same probe over its parent's path. A part follows its `part_of_id` one hop: its ancestor is the parent's ancestor on that level, or the parent itself when the parent is on it |
| `labels` | multi-valued | `columns` over the collection's labels bound by the use case: each branch `wi.id IN (SELECT item_id FROM item_label WHERE tenant_id = current_tenant_id() AND label_id = $l)`, ordered and limited; *No label* is `NOT EXISTS`. A hub scope groups by label id. `Groups` today assumes one value per row (window `PARTITION BY`), so this is a new strategy |
| due buckets | `CASE WHEN due_at IS NULL THEN 'NONE' WHEN due_at < $today THEN 'OVERDUE' WHEN due_at < $tomorrow THEN 'TODAY' WHEN due_at < $week_end THEN 'THIS_WEEK' ELSE 'LATER' END`, the moments bound as parameters in the reader's zone; completion plays no part, so a completed entry due before today is `OVERDUE` (decided) | `columns` with five known values, each a `due_at` range; `wi_due_idx` or `wi_query_order_idx` |
| `SELECT`, `MULTI_SELECT` fields | `entry_field_value.text` | as `custom_fields.<key>` today; `MULTI_SELECT` as labels; `efv_text_idx` |

A helper `work_item_path_ids(path text) RETURNS uuid[] LANGUAGE sql IMMUTABLE AS 'SELECT string_to_array(btrim($1, ''/''), ''/'')::uuid[]'`
is created in `0451`.

**The bound on groups.** No bound on the number of groups exists today: `MaxGroupSize = 200` bounds
a group's rows only (`core/domain/model/view/QuerySpec.go:122-124, 270-287`). Grouped by `parent`,
`ancestor.<key>` or `labels`, the number of groups is the number of parents, up to 10⁵ in a
collection of 400 000. `MaxGroups = 200` per response for those three; the response's
`groups_page` carries a cursor over the group keys in their order, which the next request sends as
`group_by.groups_cursor` (decided; contract in [`contract.md`](./contract.md) §5).

**The group cursor's meaning.** Keyed groups come in a fixed order: grouped by `parent` or
`ancestor.<key>`, the head's position (`order_key COLLATE "C"`, `id`) in its collection, heads of
another collection after those of the scope's own by `(collection_id, order_key, id)`; grouped by
labels, the labels' order in the collection. The cursor is opaque and holds the last answered
group's position; the next request answers the groups after it. A page holds at most 200 keyed
groups, each with at most `limit_per_group` rows (≤ `MaxGroupSize`, `QuerySpec.go:122-124, 268-289`), as
today. *Not
available* and *Without <level>* (or *No label*) come once, after the last keyed group, on the page
whose `groups_page.next` is null. No snapshot is promised: an entry moved between two requests may
be answered in its old and its new group, as with keyset pages today (`api-guidelines.md` §4).

### 8.4 No N+1

1. A parent chip on every card: one `ParentSummaries` per page over the distinct ids and one
   batched authorisation, as `goal/Progress.go:122-160` reads.
2. Progress on every card and group head: one `ChildProgress` and one `PartProgress` per page.
3. Group heads: the group keys of one response are read together by `ParentSummaries` and the two
   progress queries.
4. `ancestor.<key>`: phase 1 is one statement, phase 2 one statement with one `LATERAL` per
   ancestor.
5. `MoveLevelEntries` and the board change: batched statements returning `(id, version)` for the
   change records.
6. The option gate: one prefix read of `module.%` for workspace, hub and collection returns the
   options beside the modules (`Modules.go:146-155`); never one read per option.

## 9. Performance

The SLOs (`observability-reliability.md` §2, lines 31-32): SLO-2 read P95 under 200 ms for `GET`
and `:query`; SLO-3 write P95 under 300 ms. The baseline (§13.2): a collection's page 7-8 ms P95,
the web app's board 47 ms, the count over a hub 119-128 ms, eight callers.

Sizes (`support-matrix.md` §9; `multi-tenancy.md` §4): no ceiling on entries; measured up to
1 222 737 entries in one workspace, about 400 000 in one collection; eight levels a ladder, thirty
a workspace, depth twelve; 200 entries a group, 200 groups a response; 500 operations a bulk;
5 000 rows an export.

| Read or write | Budget (database time, P95, eight callers, 1.2 M workspace, 400 000 collection) | Compared with |
|---|---|---|
| A view listing one level, page of 50 | ≤ 15 ms | a collection's page, 7-8 ms |
| The board on its level | ≤ 60 ms | the web app's board, 47 ms |
| Grouped by `parent`, 50 groups × 20 | ≤ 120 ms | board by completion before 0325, 430 ms |
| Grouped by `ancestor.<key>` | ≤ 150 ms | — |
| Grouped by labels or due date | ≤ 120 ms | — |
| Progress and parent chips for a page of 50 | ≤ 15 ms added | — |
| Sums and dates for a page of 50 | ≤ 40 ms added | — |
| `ChangeEntryLevel`, `SetPartOf` | ≤ 30 ms | writes 21-24 ms |
| Twelve-deep completion roll-up | ≤ 150 ms | SLO-3 |
| `MoveLevelEntries`, one batch of 500 | ≤ 250 ms | — |
| A board level change of up to 2 500 entries, run inline (decided; 2 500 by measurement) | within SLO-3, < 300 ms | — |
| Sums and dates over a parent with more than 10 000 descendants | the first 10 000, `truncated: true` | — |
| `LevelInUse`, `LevelInLadder`, `ListLadders`, `CountPartsBrokenByRank` | ≤ 50, 50, 80, 100 ms | read on a level's change or delete only |
| `CountHubsUsingModules`, `CountOptionReach` | ≤ 20, 100 ms | — |
| The option gate, one gated call | ≤ 2 ms added | one pool acquisition today (`Modules.go:860-879`) |

A read over its budget gets the measured-first index of §5, or is bounded; nothing else is built
before a run shows the need (`AGENTS.md`, "Style").

**How it is measured.** Each server stage measures its own paths: S1 the hierarchy's — the board on
its level, the board level change inline, `MoveLevelEntries`, the twelve-deep completion, the
level reads above and `gated_call`; S2 the views' — every grouping, progress, parent chips, sums
and dates — **before stage S5 builds and S7 draws the group heads** (concept §15 point 5); S3
`CountHubsUsingModules` and `CountOptionReach`.

- `make capacity ITEMS=1000000 TENANTS=200` (`Makefile:1155-1169`) runs `TestCapacityAtScale`
  (`test/load/capacity_test.go:141`) over `capacityPaths` (`capacity_test.go:52-90`);
  `HUBTASK_LOAD_EXPLAIN=1` records the plans; the 10⁷ run is `ITEMS=10000000 TENANTS=2000`. The
  nightly baseline is `test/load/baselines/steady-state.json`.
- The seed gains a ladder (`test/load/seed/main.go:316-353` writes only `TASK` with one
  `WORK_PACKAGE` in five today): in one collection of the largest workspace, Epic → Story →
  Sub-task with about 1 % epics, 20 % stories, the rest sub-tasks to depth 4; a nesting phase level
  to depth 6; `part_of_id` from a third of the epics to initiatives in another collection; labels
  on 30 % of entries.
- New `capacityPaths`: `list_level`, `board_on_level`, `board_level_change`, `group_by_parent`,
  `group_by_ancestor`, `group_by_labels`, `group_by_due`, `progress_page`, `rollup_page`,
  `move_level_batch`, `complete_twelve_deep`, `level_in_use`, `parts_broken_by_rank`,
  `hubs_using`, `option_reach`, `gated_call`, each with its EXPLAIN. The figures go under
  `docs/evidence/` and into `observability-reliability.md` §13.2.
- Migrations on the 10⁶ database: in S1 the duration of `0453`, `0456` and `0457`; in S2 of `0459`
  over all containers; in S3 of `0460`.
- Rolling update: `make gate-upgrade` (`versioning-release.md` §4) — the last release's binary on
  this schema — in each server stage, in S3 with option and Insight rows present.

## 10. Row security and cross-tenant tests

`level` gets the standard policy, `FORCE` and the grants (§4.1). Every new reference is composite
on `(tenant_id, …)`: `work_item_level_fkey`, `entry_type_level_fkey`, `level_hub_fkey`,
`work_item_part_of_fkey`. A row in workspace A can never name a level or a parent in workspace B,
although the database checks references with the owner's rights (ADR-0024). The composite-key gate
covers them.

**One cross-tenant negative test per repository method** (Testcontainers, `test/integration`
pattern), each asserting that a row of workspace A is neither read, written nor counted from
workspace B: `ListLevels`, `FindLevel`, `InsertLevel` (a key held in another workspace is free
here), `UpdateLevel`, `ArchiveLevel`, `DeleteLevel`, `LevelInUse`, `LevelOfHubInCollection`,
`LevelOfHubUnder`, `InsertSystemLevels`, `LevelRankNeighbours`, `CountLevelsInUse`,
`LevelInLadder`, `ListLadders`, `CountPartsBrokenByRank`, `PartsRankCheck`, `SetWorkItemLevel`,
`CountLevelInCollection`, `MoveLevelEntries`, the six board statements, `ClearBoardColumns`, `ChildProgress`, `PartProgress`, `ParentSummaries`, `ListParts`,
`SetPartOf` (a parent id of another workspace is refused by the reference; the test asserts the
refusal is `items.not_found`, not a 500), `ClearPartOf`, `PartOfChain`, `ClearPartsOfPurged`,
`DescendantFigures`, `CountHubsUsingModules`, `CountOptionReach`, the grouped compilations (a parent or ancestor id of another workspace never
appears as a group key), and each backfill (the `INSERT … SELECT` keeps `tenant_id`; a row of A
never produces a row in B).

## 11. Retention, backup, export, erasure

| Data | Backup and restore | Tenant export (archive) | Retention | Erasure | Data catalogue |
|---|---|---|---|---|---|
| `level` rows | Export: an entry in `BackupExportTables.go` (`to_jsonb(row) - 'tenant_id'`, as `ExportEntryTypes`, `BackupExport.sql:685-695`). Import: `ImportLevel` with every column listed, `HoldsLevel`, `ClearLevel` in `BackupImportTables.go`; `BackupImportColumns_test.go` fails on a column left out. Order: `level` before `entry_type` and `work_item` | entity `levels` in `core/application/archive/Record.go` before `entry_types` (`Record.go:442-451`), `Whole: true, Later: true, Unmarked: true`, `Unique: key UniqueSkip`, `References: hub_id → container` | with its workspace or hub (`level_hub_fkey` cascade) | no personal data, no actor column | a row "Levels" in `docs/privacy/data-catalog.md`: key, shape, rank `NON_PERSONAL`; the name configuration text |
| `work_item.level` | in the entry's `to_jsonb`; `ImportWorkItem` lists it; an archive before 0451 has none, which reads as the system level | `ByKey: {Field: "level", Table: "level", Key: "key"}` on `work_items` (`Record.go:454-457`), as `entry_type` has | with the entry | with the entry | a cell in the `work_item` row (`data-catalog.md:91`): `NON_PERSONAL` |
| `work_item.part_of_id` | as `level`; the deferrable reference admits a part before its parent | `References: {Field: "part_of_id", Table: "work_item", Clearable: true}`: a duplicate into another workspace whose parent did not come along clears it | trash keeps it; a hard delete or retention purge clears it with a history line (§4.3) | — | `NON_PERSONAL` |
| `entry_type.level_key` | `ImportEntryType` (`BackupImport.sql:2008-2020`) lists it | `ByKey` on `entry_types` | — | — | — |
| options, `module.insight` | already exported and imported as setting rows | as today | — | place rows, not a person's | catalogued (`data-catalog.md:152`) |

The data catalogue also lacks rows for `entry_type` and `link_type`; both are added in the same
commit as the `level` row (a finding fixed on the branch).

**P-03, nothing is lost.** A level in use cannot be deleted (`NO ACTION`, `DeleteLevel` guarded).
A hidden level keeps its entries. *Move to <level>* rewrites `level` only. No backfill deletes or
overwrites a stored value: every insert is `ON CONFLICT DO NOTHING`, and the views rewrite touches
exact matches only.

**A restore during a rollout.** An old pod's import lists the old columns and would drop `level`
and `part_of_id`. `backup-restore.md` says nothing about this today (read at `8212b2061`); §8.4
gains the sentence that a restore waits for a rollout to end.

**Migration 0336 on a managed database.** `0336_stable_keys_backfill.sql:52-60` updates
`container` and `saved_view` without the backfill policy and may have done nothing where the
migrator is bound by forced row security. Stage S0 checks it with
`test/integration/managed_postgres_test.go`; if it did nothing, a `finding` issue outside this
concept (decided).
