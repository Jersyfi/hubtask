# Open items, stage 3 — the audit trail, the managed database, restore, and the recovery doors on the server's command line

Read-only analysis on `main` at 05ba18b48 (2026-12-17). Nothing was run: no test, no gate, no
database, no `EXPLAIN`. Every statement about today names the file and line where it was read.
Repository root below: `/Users/jeromewinkel/Dev/hubtask-repo/.claude/worktrees/repo-concept-review-scope-f9848d`.
The newest migration is `db/migrations/0475_whiteboard_background_color.sql`; the build takes its
numbers from `origin/main` immediately before writing each one.

Issues: #1513, #1534, #1928, #1902, #1583, #1505, #1616, #1507, #1407, #1396, #1134, #1584, #1577.

---

## 1. Items

### #1513 — Audit entries in the default partition are never removed by retention. PARTLY, one step (after #1534's decision for the managed half)

True today:
- The default partition exists: `db/schema.sql:3433` (`audit_log_default PARTITION OF audit_log DEFAULT`).
- `ensure_audit_partition` gives up when the default holds rows of the month and returns NULL
  (`db/schema.sql:4443-4451`). Rows stay in the default.
- `drop_audit_partition` only counts the default's aged rows and answers `default_aged`
  (`db/schema.sql:5686-5690`). The leader passes the count to a gauge
  (`presentation/worker/Scheduler.go:457-488`, `Signals.AuditDefaultAgedRows`).
- Alert and runbook exist: `deploy/observability/alerts/prometheus-rules-provider.yaml:550`,
  `deploy/observability/runbooks/RB-A34-audit-default-partition.md`. The runbook asks an operator
  for hand-written SQL in a maintenance window: detach the default, `ensure_audit_partition`, insert
  the month's rows through `audit_log`, delete them from the detached default, attach it again.
- `docs/architecture/data-retention.md:101` and `docs/architecture/audit.md:96-97` say the default's
  entries are counted, not dropped. `docs/archive/ready/CP-10.md` D5 rejected a trigger exception to
  delete rows one by one (UC-AUD-07 check 3, "never one by one").

Premises the issue states wrongly or incompletely:
- The issue proposes detaching a *new month table*. The runbook detaches the *default* instead. The
  runbook's way is the only one PostgreSQL allows: a month's partition cannot be created while the
  default holds rows of it (`db/schema.sql:4447-4450`). The design below follows the runbook.
- The runbook's SQL does nothing on a managed database. The default partition carries its own
  `tenant_isolation` policy under `FORCE` (0043's comment, `db/migrations/0043_audit_partition_duty.sql:3-14`:
  policies are per relation). An owner that is neither superuser nor `BYPASSRLS` sees no row of it.
  This is #1534's cause, so the two share one design.

Left to do: a function that moves one month out of the default; the leader calls it; a test proves
the move and the next drop; the runbook rewritten; the two documents' sentences rewritten.

### #1534 — Managed database: `drop_audit_partition` answers `unreadable`. VALID, one step plus the owner's decision

True today:
- The guard: `db/schema.sql:5621-5628` returns `unreadable` and drops nothing unless the owner is
  superuser or `BYPASSRLS`. Only `db/migrations/0153_audit_partition_drop.sql` defines it; its
  reasoning at `:13-15` ("a hold it cannot see must not be read as no hold").
- Why the read is needed: the hold check reads each candidate month across tenants
  (`db/schema.sql:5658-5659`), and the evidence counts per tenant (`:5667-5676`). The leader turns
  each count into a trail entry in that workspace (`presentation/worker/Scheduler.go:431-446`,
  `KindAuditTrailRemoved`). On `unreadable` it only logs (`:466-467`).
- `test/integration/managed_postgres_test.go` asserts `unreadable` (validity-core.md names
  `:302-317`; not re-read here).
- `docs/architecture/support-matrix.md:49` lists the managed database as `supported` and does not
  name the unenforced period.
- Decision #1494 (closed, owner, 2026-10-15) gave the owner standing `TO CURRENT_USER` read policies
  on exactly the tables the cross-workspace functions read (`db/migrations/0159_doors_read_across_tenants.sql:16-21,27-46`).
  It did not cover `audit_log`.
- `legal_hold` and `tenant` already carry `doors_read` for the owner (0159:31-38). The period tables
  have the marker policy (`db/schema.sql:5529-5532`).

Left to do: the owner chooses how the owner may read the trail's months (Open point O1); then one
migration replaces the guard.

Found beside it (same cause, not in the issue): `drop_stream_partition` counts `SELECT count(*) FROM
<partition>` under the same `FORCE` (`db/schema.sql:5584`). On a managed database it drops the month
but reports 0 rows to the instance journal. Evidence only, no data kept too long. Fixed in the same
step if O1 takes option B (recommended); otherwise named as a finding.

### #1928 — Migration 0336 did nothing on a managed database. VALID, one step

True today:
- `db/migrations/0336_stable_keys_backfill.sql:21-74` walks `container`, `saved_view`,
  `automation_rule` with no `_backfill` policy. Under a non-superuser owner the tenant policy hides
  every row; the walk ends at once and reports success.
- The pattern to copy: `db/migrations/0459_structure_views_backfill.sql:24-33` (drops leftover
  policies, creates `views_backfill … TO CURRENT_USER USING (true) WITH CHECK (true)` only when the
  owner is unrestricted=false, commits).
- The triggers 0336 relies on read only the same tables: `saved_view_assign_key` reads `saved_view`
  (`db/migrations/0293_stable_keys.sql:48-72`), `automation_rule_assign_key` reads `automation_rule`
  (`:74-98`), `container_assign_handle` and `container_free_handle` read `container`
  (`0293:100-116`, `0204_collection_handle_and_entry_number.sql:57,124`). So policies on these three
  tables suffice.
- `test/integration/managed_postgres_test.go:124-170` migrates an empty database and checks only
  seed rows of 0002 and 0185. `test/dbtest/Postgres.go:232` offers `MigrateTo(ctx, dsn, version)`,
  so a test can stop at 0292, seed, and go on.
- `docs/architecture/known-traps.md:43` says "none runs as the migrator role yet". That is false:
  `managed_postgres_test.go` runs every migration as `hubtask_migrator` (`:124-147`). Corrected in
  this stage.

Left to do: a new batched migration; a seeded managed test; the known-traps row corrected and a row
added for the trap itself.

### #1902 — Acknowledging address notices declares a required audit entry and writes none. VALID, one step

True today:
- `core/application/service/identity/AddressNotices.go:57-71`: `AcknowledgeAddressNotices` holds no
  audit sink and no clock; `Execute` only calls `Notices.Acknowledge`.
- The descriptor declares `Required: true` (`AddressNotices.go:125-128`).
- `docs/audit/event-matrix.md:38` says "Every time". `docs/architecture/audit.md` §7
  (`:258-266`) requires an entry on success.
- The query already answers a count: `db/queries/WorkspaceAddress.sql:60-61` is `:execrows`; the
  repository throws it away (`infrastructure/postgres/WorkspaceAddressRepository.go:202-215`), and
  the port answers only `error` (`core/application/repository/identity/Workspace.go:80-81`).
- The precedent: `core/application/service/identity/ClearOwnMailUndeliverable.go:41-63` — the
  same kind of self-only write, one `Audit.Append` in the change's transaction, no address in the
  entry, written every time.
- Wiring: `cmd/server/main.go:4275-4277` builds it without a sink.
- The web app acknowledges through the sync engine's `mutate`
  (`apps/webapp/src/lib/data/addressnotices.svelte.ts:31-33`), so a replay can send it twice.

Premise corrected: the issue counts a port change among the work. It is not needed when the entry is
written every time, as the event matrix already says (Open point O7, orchestrator's).

Left to do: a sink and a clock on the type, the entry, the wiring, a unit test.

### #1583 — A restore in place can move a workspace's version backwards. VALID, one to two steps

True today:
- `db/queries/BackupImport.sql:23-70`: `ImportTenant` upserts the tenant row with
  `ON CONFLICT (id) DO UPDATE SET … slug = EXCLUDED.slug … status = EXCLUDED.status … version =
  EXCLUDED.version WHERE overwrite` (`:57-70`).
- `core/application/service/backup/Apply.go:1263-1278` rewrites only the row's `id` (and, for
  `NEW_TENANT`, the slug via `RestoredSlug`).
- `core/application/service/backup/` holds no reference to the platform recorder (searched:
  `Recorder|Platform` in non-test files finds nothing).
- `succeed` (`Apply.go:510-530`) closes the restore and advances the epoch in the workspace's own
  transaction, except for a dry run and `NEW_TENANT`.
- The recorder: `core/application/service/platform/Recorder.go` writes inside the caller's
  transaction, reads the row through `Workspaces.Find`, and writes nothing in single mode
  (`On()`). The event types are `core/domain/event/Installation.go:17-33`; each has a schema under
  `api/events/installation/`, held to the list by `test/contract/installation_events_test.go:53-60`.
  The schemas say "Fields may be added; removing or reinterpreting one requires a .v2".
- `docs/archive/ready/PL-07.md:31,50` (D13) records the gap and defers it here.
- The comment on the issue (2026-10-17): `NEW_TENANT` brings a workspace into being in multi mode
  without `created`. Still true: nothing in `Apply.go` writes an event.
- UC-INS-14 check 2 (`docs/usecases/admin/UC-INS-14-tell-a-platform-what-happened.md:32-35`)
  promises "a version that only grows".

Found beside it (same statement, not in the issue): the upsert also writes the archive's `slug`,
`status`, `status_before_deletion` and `deleted_at` over the live row (`BackupImport.sql:57-69`).
These are the installation's state of the workspace, not its content: an archive taken before an
address change (UC-INS-19) brings the old slug back without any of UC-INS-19's notices, and an
archive taken while suspended would suspend the live workspace. Whether a restore in place can run
on a workspace that is not ACTIVE was not checked. Design: keep these columns (Open point O6,
orchestrator's).

Left to do: the version rises; the live control-plane columns stay; one installation event per
restore that writes the tenant row; `created` for `NEW_TENANT`.

### #1505 — Leftover workaround after the slug fix. PARTLY (code fixed, test workaround left), one small step

True today:
- `core/domain/model/backup/Restore.go:443-449`: `RestoredSlug` now builds
  `restored-<first12>-<last12>`; the comment at `:436-442` explains why.
- `test/integration/restore_lost_database_test.go:72-76` still defines `mintedWorkspace`, and the
  comment at `:84-85` ("derived from the first twelve digits … freshID keeps the same") is now
  false. Its only use is `:86`.
- `freshID` (`test/integration/container_test.go:47-50`) puts the counter in the last twelve digits,
  so two `freshID` workspaces now get different slugs.

Left to do: `mintedWorkspace` and its comment removed; `freshID(t)` used at `:86`.

### #1616 — No door gives a workspace an owner once it has none who counts. VALID, one step after the owner's decision

True today:
- The server's subcommands: `operator`, `instance`, `workspace resume|cancel-deletion`, `account
  reset-link`, `storage` (`cmd/server/main.go:191-210`). No grant-owner, no route.
- "An owner who counts": a `USER`, `ACTIVE` or `RESTRICTED` (`core/application/service/identity/LastOwner.go:74-78`).
  A workspace without one is acknowledged and not refused (`:39-40`).
- How it arises today: an erasure re-applied after a point-in-time recovery
  (`docs/archive/ready/CP-17.md` D3 and its table row "Re-application after a recovery").
- The precedents for a machine door: `core/application/service/admin/RecoverWorkspace.go` (an
  `ActorSystem` with `admin:tenants` for one workspace, label `machine`, no Descriptor, no route)
  and `core/application/service/admin/IssueResetLink.go` (journals `instance.reset_link_issued`
  with account and workspace, never the address). Command shapes: `cmd/server/Workspace.go`,
  `cmd/server/Account.go`.
- The owner lock and the owner paths exist: `Owners.LockOwners`, `Owners.OwnerPaths`
  (`core/application/repository/identity/Port.go:473-482`). The `owner_changed` event exists
  (`platform/Recorder.go`, `OwnersChanged`).
- The vision: an operator never sees a workspace's content (`docs/vision/non-goals.md:10`,
  `docs/vision/deployments.md:69`). So the door may only name an existing member; it must not let
  the machine's user make an account of their own the owner.
- No use case describes it. UC-INS-03 (`docs/usecases/admin/UC-INS-03-get-back-into-a-locked-installation.md`)
  is the nearest: the machine's way back, server binary, no route.

Premise corrected: the issue's "beside the reset #1396 proposes" is now `hubtask account reset-link`
(`cmd/server/Account.go`).

Left to do: the owner's word on the door and its use case (O2); then the command, the use case in
the application layer, the test.

### #1507 — UC-ID-10 names an administrator's disconnect tool that does not exist. VALID, wording only (recommended)

True today:
- `docs/usecases/identity/UC-ID-10-connect-a-provider-to-my-existing-account.md:59-60`: "Disconnecting
  a provider from an account is an administrator's tool today and is not required here."
- The only unlink is `UnlinkAll` (`core/application/repository/identity/IdentityProvider.go:136-140`),
  for an invited account being activated. The only delete: `db/queries/IdentityProvider.sql:288`.
- Removing a provider disconnects everybody and tells each
  (`core/application/service/identity/IdentityProviderConfig.go:106-131`, `WayInProviderDisconnected`).

Left to do: the sentence corrected on the owner's word (O3). Building a disconnect is a new door and a
new use case; not recommended in this concept.

### #1407 — UC-INS-12 and UC-INS-09 speak of an operator where D1 has none. VALID, wording plus locale, on the owner's word

True today:
- UC-INS-12 check 2 (`docs/usecases/admin/UC-INS-12-see-the-installation-at-a-glance.md:30-31`):
  "you are the operator because this installation has one workspace".
- UC-INS-09 check 5 (`docs/usecases/admin/UC-INS-09-set-defaults-and-locks-for-every-workspace.md:36-37`):
  "set by the installation".
- `docs/vision/deployments.md:26-28`: D1 "never has to learn the words *installation*, *operator*,
  *tenant* or *plan*", and the installation level is "labelled for what it does ('applies to every
  workspace you create later')".
- The screens today: `locales/en.json:5106` `app.instance.digest_operators_sole` "You run this
  installation because it has one workspace and nobody is registered." (drawn by
  `apps/webapp/src/views/InstanceOverviewView.svelte:92-96`); `locales/en.json:2844, 3445, 3454,
  3457, 6353` "Set by the installation …" (used by `apps/webapp/src/lib/data/source.ts`,
  `apps/webapp/src/lib/settings/control.ts:80`, `PolicySwitch.svelte`, `QuotasView.svelte`,
  `SignInSettingsView.svelte`).

Premise corrected: the issue's proposed words "this installation's defaults" use a word D1 forbids
too. The recommendation below avoids both words.

Left to do: the owner's word (O4); then the two checks, the locale sentences in single mode, tests.

### #1396 — A person without mail gets back in (D1). PARTLY (built; the use case still false), wording only

True today:
- Decided by the owner as "fifth answers" 5 and 6 (`docs/backlog/suite/accepted.md:241-249`), built
  as `hubtask account reset-link` (`cmd/server/Account.go`, `core/application/service/admin/IssueResetLink.go`)
  and as an administrator's *Reset second factor* (`core/application/service/identity/ResetSecondFactor.go`;
  `docs/backlog/suite/README.md` rows "Fifth answers"). Documented in `docs/architecture/identity.md:894`.
- UC-ID-04 *Where it ends* (`docs/usecases/identity/UC-ID-04-reset-a-forgotten-password.md:56-64`)
  is false in three of four bullets: "an administrator removes and re-invites" (no route removes an
  account); "needs an administrator to re-invite them" (an administrator now resets the factor);
  "a separate use case for local recovery" (none exists; the machine command is it). Line 32 points
  to *Where it ends* for "a local recovery".
- The web app's *Send a new way in* is only for an `INVITED` account
  (`apps/webapp/src/lib/people/MembersDialog.svelte:141-147`); the owner's decision named only the
  machine command, so nothing is missing in the app.

Left to do: UC-ID-04 *Where it ends* rewritten as `decision #1396` (text in §3); the issue closed.

### #1134 — SC-30: drop the stored offer count. PARTLY (the "when" is met), one step

True today:
- Still there: `identity_provider.offered_workspaces` (`db/schema.sql:828-831`, with its comment);
  `move_provider_offer` with its grant (`db/schema.sql:5292-5300`).
- Unread since SC-26: every provider query computes `count_provider_offers(id) AS
  offered_workspaces` (`db/queries/IdentityProvider.sql:20,33,75,113,131`). Already so at `v0.2.0`
  (`git grep` at the tag: the same five lines). Every tag since (v0.9.x, v0.10.x) is later. So the
  rolling-update condition of the issue holds now.
- 0159 created `doors_write ON identity_provider FOR UPDATE TO CURRENT_USER` only for
  `move_provider_offer` (`db/migrations/0159_doors_read_across_tenants.sql:16-18,42-45`). It is not
  mirrored in `db/schema.sql` (no `doors_read`/`doors_write` on identity_provider there).
- `docs/architecture/identity.md:925` (I-8) promises the drop.
- `test/integration/managed_doors_test.go:172-189` calls `move_provider_offer` and reads the column.

Premises the issue states wrongly:
- "`make generate` then produces no diff": false. sqlc reads the migrations (`sqlc.yaml:11`), and
  `infrastructure/postgres/sqlc/models.go:2041` carries `OfferedWorkspaces int32` in the table's
  model. The regenerated `models.go` loses it and is committed. (The query rows' own
  `OfferedWorkspaces` at `IdentityProvider.sql.go:389,542` come from the computed alias and stay.)
- "CLAUDE.md rule 12" is now AGENTS.md rule 12.
- Missing from the list: the `doors_write` policy, the managed-doors subtest, identity.md I-8.

The contract keeps `offered_workspaces` (`api/openapi.yaml:31235`): it is the computed count. The web
app reads it (`apps/webapp/src/lib/instance/withdrawal.ts:74-78`,
`InstanceProvidersView.svelte:152`). Nothing changes there.

### #1584 — The retention sweep's candidate reads have no index. PARTLY, one step: measure first

True today:
- The reads: `db/queries/Retention.sql:78-92` (by `completed_at`), `:94-110` (by `archived_at`),
  `:112-125` (by `deleted_at`), each ordered by `(anchor, id)` with a keyset continuation;
  `RetentionMarkedItemsDue` (`:173-187`) reads from `work_item_retention` and is served by
  `work_item_retention_due_idx` (`db/schema.sql:1608`) — the issue's fourth statement needs nothing.
- Indexes today: `wi_trash_idx (tenant_id, deleted_at) WHERE deleted_at IS NOT NULL`
  (`db/schema.sql:1469`); `wi_figure_done_idx (tenant_id, collection_id, completed_at)` (`:1430`,
  leads with the collection); nothing on `archived_at`.
- The statements run as `hubtask_app` with the tenant set; known-traps.md:51 says to read the plan
  as that role, as `test/integration/board_level_plan_test.go` does.
- The issue's numbers were measured before `work_item` changed (0443/0445 side rows); they are not
  current.

Left to do: a plan test, a measurement at 100 000 and 1 000 000 entries, and only then the indexes
the plan asks for.

### #1577 — Two integration tests fail when the host sleeps. PARTLY, one step

True today:
- Fan-out: `test/integration/sync_fanout_test.go:51` `wall := time.Now().Add(-4*time.Minute)`; the
  window check at `:101-105`. The push bounds each reading against `p.Stream.Clock.Now()`
  (`core/application/service/sync/PushChanges.go:368-385`), and the test's stream uses the system
  clock (`test/integration/change_stream_test.go:363`; `push_test.go:32-43`). A jump between `:51`
  and the push moves the bound, not the readings.
- Fairness: `test/integration/queue_test.go:430` sets `moment := time.Now()-1m`, enqueues with
  explicit `RunAt` (`:432-443`), and claims at `time.Now()` (`:447`). The claim orders by
  `(place, priority, run_at, id)` (`db/queries/Job.sql:85-97`) and takes only jobs with
  `run_at <= now` (`:76`). The validity note's open question is answered: it orders by `run_at`.
  A backward jump of about a minute between enqueue and claim leaves the modest tenant's jobs
  (`moment+1s`) not yet due.
- `docs/architecture/known-traps.md:110-127` lists neither test.

Left to do: both tests made independent of the wall clock; no known-traps entry needed once they are.

---

## 2. The design

Four families. Each structural change carries a brief (design-brief) in the pull request.

### 2.1 The trail's months on every database (#1513, #1534, and the stream evidence)

One cause: the trail's partition functions read across tenants, which `FORCE` forbids the owner on a
managed database. One design for both the drop and the move out of the default.

**Recommended (option B of O1): read each workspace as that workspace, inside the definer function.**
No new policy. Inside `drop_audit_partition` and the new move function, the function sets
`app.tenant_id` to one workspace at a time with `set_config('app.tenant_id', <id>, true)` and asks
the partition under the existing `tenant_isolation` policy, then restores the caller's value before
it returns. Workspaces come from `tenant` (owner's `doors_read`, 0159:28-29); held workspaces from
`legal_hold` (0159:37-38).
- The hold check: for each workspace under a tenant-wide hold, `EXISTS (SELECT 1 FROM <month> WHERE
  tenant_id = $1)` as that workspace. Exact, because a held workspace has a `tenant` row.
- The counts: for each workspace in `tenant`, `count(*)` of the month as that workspace, served by
  `audit_time_idx (tenant_id, occurred_at DESC)` (`db/schema.sql:3441`). Rows of a workspace whose
  row is gone are not counted; they cannot exist after a purge (`purge_tenant_trail`, UC-AUD-07
  check 6) — checked in the build by a test, not assumed.
- The guard (`db/schema.sql:5621-5628`) is removed: one path on every database. `TrailUnreadable`
  stays in the port and the scheduler for one release, because a pod of the previous release may
  still answer it; it is removed in the release after (expand/contract on a code path, not data).
- The same loop gives `drop_stream_partition` true counts (`:5584`).

Option A (the issue's): a standing `doors_read ON <partition> FOR SELECT TO CURRENT_USER USING
(true)` on every audit partition and the default, added by `ensure_audit_partition` and by one
migration for the existing ones. Simpler SQL, the #1494 pattern; but it puts a standing
cross-workspace read on the trail, the most sensitive cross-tenant table, and needs one more policy
per month forever. Option C: accept and write it into `support-matrix.md:49`. Recommendation: B.

**The move out of the default (#1513).** A new `SECURITY DEFINER` function, `search_path` pinned, one
`date` parameter (the 0043 discipline, `db/migrations/0043_audit_partition_duty.sql:22-27`):

```sql
-- returns the rows moved; NULL when the month needs nothing
CREATE FUNCTION move_audit_default_month(month date) RETURNS bigint
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$ … $$;
REVOKE ALL ON FUNCTION move_audit_default_month(date) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION move_audit_default_month(date) TO hubtask_app;
```

Its steps, in the caller's one transaction: `ALTER TABLE audit_log DETACH PARTITION
audit_log_default`; `ensure_audit_partition(month)`; per workspace (as above), `INSERT INTO
audit_log SELECT * FROM audit_log_default WHERE tenant_id = $1 AND occurred_at in the month`, then
`DELETE` the same rows from the detached table; `ALTER TABLE audit_log ATTACH PARTITION
audit_log_default DEFAULT`. The hash chain is untouched: rows move whole, `seq` and `hash` included.
- Unknown U1: whether the immutability trigger (`db/schema.sql:3446-3467`, cloned onto every
  partition) still fires on the detached default. If it does, the delete runs under the existing
  purge marker per workspace (`hubtask.trail_purge`, `:3453-3455`), which names exactly one tenant.
  Resolved by the first test, before the function is written.
- Unknown U2: the lock. `DETACH`/`ATTACH` take an `ACCESS EXCLUSIVE` lock on `audit_log`, so every
  audit write waits for the move. Measured in the test with 10 000 default rows; if it is more than
  about a second, the function moves at most one month per pass (it does anyway).
- Who calls it: the leader's hourly audit pass, before `drop_audit_partition`
  (`presentation/worker/Scheduler.go:415`), for the oldest month the default holds whose month has
  a missing partition, one month per pass. The instance journal records month and count
  (`StreamEvidence` as for a drop). Why the leader and not a command: the promise "and no longer"
  then holds without an operator, and D1 never learns the word (deployments.md:26-28). The gauge and
  alert stay as the safety net; RB-A34 is rewritten to "the leader moves them; if the alert stays,
  read the leader's log line".
- Port: `TrailRetention` (`core/application/repository/audit/Port.go:209-213`) gains
  `MoveDefaultMonth(ctx) (TrailMove, error)` — a new method on an existing port, so structural; one
  adapter, one caller.

DDL and rolling update: one migration `CREATE OR REPLACE FUNCTION drop_audit_partition` (option B),
`drop_stream_partition` (counts), and `CREATE FUNCTION move_audit_default_month`. Functions only, no
table change. A pod of the previous release calls `drop_audit_partition` with the same signature and
gets real drops instead of `unreadable` — which it already handles (`Scheduler.go:458-470`). It never
calls the new function. Safe.

Authorisation (rule 2): no person acts; the leader's system scope, as today. Audit: each workspace
that lost a month gets `audit.trail_removed` as today; a move writes no workspace entry (nothing left
the trail), only the instance journal's line. Privacy: `docs/privacy/data-catalog.md:213` gains
"entries a missing month put in the default partition are moved into their month by the leader".
Retention: the period is now enforced on every database; `data-retention.md:101` and
`audit.md:96-97` rewritten; `support-matrix.md:49` unchanged (it becomes true). Budgets: the drop's
per-workspace loop is T index probes per aged month, once a month; not measured at 10 000
workspaces — measured in the test at 1 000.

### 2.2 Managed-database data migrations (#1928) and the trap

A new migration `NNNN_stable_keys_backfill_managed.sql`, `-- +goose NO TRANSACTION`, 0459's shape:
drop leftover `keys_backfill` policies; if the owner is neither superuser nor `BYPASSRLS`, create
`keys_backfill ON container|saved_view|automation_rule TO CURRENT_USER USING (true) WITH CHECK
(true)`; `COMMIT`; walk the three tables exactly as 0336 does, cursors named `NNNN_keys_*` in
`migration_cursor`; drop the policies; `COMMIT`. On Compose it finds nothing (0336 did it) and costs
three index-free scans of the rows with a NULL key; no version bump, as 0336 did none.
Rolling update: the old binary reads `handle`/`key` and treats NULL as today; filling them changes
nothing for it. Each batch commits; no lock outlives 500 rows.

Test (`test/integration/managed_postgres_test.go`, new function): migrate a managed database to 0292
(`dbtest.MigrateTo`), seed one workspace, one hub, one saved view, one rule as the owner with
`app.tenant_id` set, migrate to the version before the new migration and assert the three keys are
still NULL (the bug, seen red), migrate to the end and assert all three are set.

Known traps: row 43 corrected ("`managed_postgres_test.go` migrates as the migrator role; a data
migration it does not seed rows for is not tested"), and a row: "**A data migration under `FORCE`
sees no row on a managed database.** … give the owner a `_backfill` policy for the walk (0459) and
seed the managed test before the migration".

### 2.3 Restore and the installation's events (#1583, #1505)

Query (no migration): `ImportTenant`'s update keeps the live control-plane columns and raises the
version.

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
-- slug, status, status_before_deletion and deleted_at stay the live row's (O6)
```

Events: a new type `de.hubtask.installation.workspace.restored.v1` (`core/domain/event/Installation.go`,
its schema under `api/events/installation/`, the contract test lists it), written by the restore in
`succeed`'s transaction (`Apply.go:510-530`) through `platform.Recorder.RecordOnce` with the
restore's id as the key, for every mode that wrote the tenant row in place (`MERGE`,
`REPLACE_TENANT`, a `SELECTIVE` that took the tenant row — decided by whether `ImportTenant` wrote
a row, which `state.settled()` reports). `NEW_TENANT` writes the existing `created.v1` with the new
workspace's state. Single mode writes nothing (`Recorder.On`). The `Applier` gains a `Platform
platform.Recorder` field, wired in `cmd/server/main.go` where the worker builds it.
- Older receivers: CloudEvents with an unknown type; the schema says types may be added; every
  installation subscription gets every event (`core/application/service/platform/Fanout.go`
  `Queue`). A receiver keeping the newest version keeps the restored state.
- `INSTANCE` mode (the whole installation) restores the event tables themselves; it writes nothing
  here. Stated in `multi-tenancy.md` §4.3, not built (#1515 is that side).
- UC-BAK-05 check 6 ("no webhook is sent for the restored changes") concerns the workspace's
  webhooks; installation events are not those. The sentence in multi-tenancy.md §4.3 says so.

#1505: `mintedWorkspace` removed, `freshID(t)` at `restore_lost_database_test.go:86`; the run of
`TestAnEncryptedArchiveRestoresAfterTheDatabaseIsLost` together with
`TestAnOperatorRestoresAnExportFromAnotherInstallationAsANewWorkspace` proves it (it failed before
`RestoredSlug` changed).

### 2.4 The machine's recovery doors and the use-case wording (#1616, #1396, #1507, #1407)

#1616, on the owner's word (O2): `hubtask workspace grant-owner --workspace <short name> --email
<address>` (and `--sign-in <name>` for a member without an address, D2), in `cmd/server/Workspace.go`
beside `resume|cancel-deletion`. The use case `admin.GrantOwnerFromMachine` (no Descriptor, no route,
like `IssueResetLink`):
1. resolves the workspace through `RecoverWorkspace.machine` (`RecoverWorkspace.go:59-91`);
2. in the workspace's transaction: `Owners.LockOwners`, `Owners.OwnerPaths`; any path whose account
   counts → refused `admin.workspace_has_owner` (the decision, in the application layer, rule 2);
3. finds the account in that workspace by address or sign-in name; absent → `admin.operator_unknown_account`;
   not a person who counts (`countsAsOwner`, `LastOwner.go:74-78`) → `admin.owner_cannot_act`;
4. upserts the `OWNER` grant at the workspace scope through the membership repository; writes
   `membership.granted` into the workspace's trail with actor `SYSTEM`, label `machine`
   (as `ResumeTenant` does for the machine); `Recorder.OwnersChanged` in multi mode;
5. journals `instance.owner_granted` with account and workspace ids, never the address.
Locale: `cli.workspace_usage` extended, `cli.workspace_owner_granted`, the two new codes in `en` and
`de` where the `cli.*` family has `de`. No screen.

#1396, #1507, #1407: wording in §3; locale changes for #1407 only after O4.

### 2.5 Small server items (#1902, #1134, #1584, #1577)

- #1902: `AcknowledgeAddressNotices` gains `Audit audit.Sink` and `Clock clock.Clock`; one
  `Audit.Append` after `Acknowledge` in the same transaction, `TargetType: account`, `TargetID:
  actor.AccountID`, no hosts in the entry (rule 10), every time (O7). Wired at
  `cmd/server/main.go:4275-4277`. Not structural.
- #1134: migration `NNNN_drop_provider_offer_count.sql`: `DROP POLICY IF EXISTS doors_write ON
  identity_provider; DROP FUNCTION IF EXISTS move_provider_offer(uuid, integer); ALTER TABLE
  identity_provider DROP COLUMN IF EXISTS offered_workspaces;` Rolling update: no binary since
  v0.2.0 selects the column or calls the function (checked at the tag). `ALTER TABLE … DROP COLUMN`
  takes a brief `ACCESS EXCLUSIVE` lock on a table of a handful of rows. `db/schema.sql:828-831` and
  `:5292-5300` lose their lines; `make generate` regenerates `models.go`; the managed-doors subtest
  keeps `count_provider_offers` and loses the move (named in *Premises*: the behaviour was removed on
  purpose); identity.md I-8 (`:925`) deleted. ADR-0076 §1 is history and stays.
- #1584: see §5 step 12. Candidate indexes, only if the plan asks for them, each in its own
  `NO TRANSACTION` migration, `CREATE INDEX CONCURRENTLY IF NOT EXISTS` (known-traps.md:47):
  `wi_retention_done_idx ON work_item (tenant_id, completed_at, id) WHERE completed_at IS NOT NULL
  AND deleted_at IS NULL AND archived_at IS NULL`; `wi_retention_archived_idx ON work_item
  (tenant_id, archived_at, id) WHERE archived_at IS NOT NULL AND deleted_at IS NULL`. The trash read
  may be served by `wi_trash_idx` already; the plan decides. Writes: partial indexes cost only on
  completed or archived entries. A failed concurrent build leaves an INVALID index; the migration
  drops an invalid one before it builds (0453's way, to be read in the build).
- #1577: the fan-out test anchors on one instant: `anchor := time.Now()`, the push's stream clock
  `portclock.Fixed(anchor)`, `wall := anchor.Add(-4*time.Minute)`. The fairness test claims at
  `moment.Add(2*time.Second)` instead of `time.Now()`. No product code changes.

---

## 3. Use cases

| Item | Checks made true or touched | Change to Goal / How to check / Where it ends |
|---|---|---|
| #1513 | UC-AUD-07 check 3 (whole periods, now also the default's months), check 4 (an entry per removal) | none |
| #1534 | UC-AUD-07 checks 3, 4 on a managed database | none |
| #1928 | none directly; the stable keys of hubs, views, rules (the levels concept's) on a managed database | none |
| #1902 | UC-INS-19 check 8 (the notice at the next sign-in) — its acknowledgement now audited | none |
| #1583 | UC-INS-14 check 2 (a version that only grows); UC-BAK-05 checks 5, 6 read, unchanged | none. Goal's list of events is not changed; `restored` is described in multi-tenancy.md §4.3. If the owner wants it named in the Goal, that is his (low urgency). |
| #1505 | none | none |
| #1616 | UC-INS-03 | **Needs the owner's decision (O2).** How to check, a new check 6: "6. Where a workspace has no owner who counts, `hubtask workspace grant-owner --workspace <short name> --email <address>` makes one of its active members its owner, records it in the workspace's trail and the instance journal as the machine's, and refuses while the workspace still has an owner who counts." Where it ends, a new bullet: "* The machine names an owner only among the workspace's own active members, never an account of another workspace or a new one, and never while an owner who counts remains." |
| #1507 | UC-ID-10 | **Needs the owner's decision (O3).** Where it ends, line 60-61, from "Disconnecting a provider from an account is an administrator's tool today and is not required here." to "Disconnecting one provider from one account is not offered; removing the provider disconnects everybody connected through it, and each is told (UC-ID-04 check 9)." |
| #1407 | UC-INS-12 check 2, UC-INS-09 check 5 | **Needs the owner's decision (O4).** UC-INS-12 check 2, from "including "you are the operator because this installation has one workspace" when the register is empty" to "including, when the register is empty, a sentence that the workspace's owner runs it; in single mode the sentence names neither an installation nor an operator". UC-INS-09 check 5, from "as "set by the installation" where locked" to "as set for every workspace where locked — in single mode as "applies to every workspace", never naming an installation —" |
| #1396 | UC-ID-04 | **Decided by the owner (fifth answers 5 and 6, `accepted.md:241-249`); marked `decision #1396`.** Where it ends, bullets 1, 2 and 4 become: "* No reset by an administrator in the web app. Where no mail goes out, `hubtask account reset-link --workspace <short name> --email <address>` on the server's machine prints the reset link the mail would carry." / "* No reset that skips the second factor: somebody who lost both the authenticator and the recovery codes asks an administrator to reset their second factor, and enrols again." / bullet 4 deleted (the command above is the local recovery). Story line 32 "(see *Where it ends*)" stays true. |
| #1134 | UC-INS-11 check 5 unchanged (the count is computed) | none |
| #1584 | UC-LIF-04 (retention rules) — the sweep's cost, no check text | none |
| #1577 | none | none |

`checked_by:` gains the new tests where a check above is proven (UC-AUD-07, UC-INS-14, UC-INS-03
once decided). UC-AUD-07 stays `partial` (its *Today* names check 5, another item).

---

## 4. Open points

| # | Question | Whose | Options | Recommendation and reason | Urgency |
|---|---|---|---|---|---|
| O1 | How may the owner read the trail's months on a managed database, so its period holds there? | **Owner** — a retention safeguard and the tenant-boundary guard (AGENTS.md "What you do not decide": security gates, retention safeguards); #1494 did not cover `audit_log`; the issue names it a decision. Searched: no answer in closed `decision` issues, `docs/backlog/*`, `docs/vision/`. | A: standing `doors_read TO CURRENT_USER` on every audit partition (#1494's pattern). B: the definer function reads one workspace at a time as that workspace; no new policy. C: accept; say so in support-matrix.md §3. | **B.** It adds no standing cross-workspace read on the trail, needs no policy per month forever, leaves the boundary test as it is, and runs one code path on Compose and managed alike, so CI's superuser runs prove the managed path too. | Blocks #1534 and the managed half of #1513; ask at the stage's start. Compose half builds meanwhile. |
| O2 | May the server's command line make an existing member a workspace's owner when none counts, and may UC-INS-03 say so (text in §3)? | **Owner** — a new check and *Where it ends* in a use case; an operator power over a workspace's roles, near NG-operator-reads-content. | a: the door, members only, only with no owner who counts. b: also any account of the installation. c: no door; a runbook with SQL. | **a.** It closes the only state nobody can leave without SQL (CP-17 D3), touches no content, and cannot be used while an owner who counts exists. b lets the machine's user enter a workspace (P-01). c is "tasks that need SQL", PE-operator's named pain (`personas.md:35`). | Low; nothing else waits. |
| O3 | UC-ID-10 *Where it ends*: correct the sentence (text in §3) or build a disconnect? | **Owner** — *Where it ends*. | correct; build for administrator and person (new use case, endpoint, button). | **Correct.** The rest of the product already tells everybody when a provider goes; a disconnect is a new door and its own concept. | Low. |
| O4 | UC-INS-12 check 2 and UC-INS-09 check 5 in single mode (text in §3)? | **Owner** — How to check, and docs/vision/deployments.md D1. | the §3 text; the issue's text ("this installation's defaults"); change D1 instead. | **The §3 text.** The issue's own wording keeps the word D1 forbids. | Low; #1398 already avoids "operator". |
| O5 | Drop `TrailUnreadable` now or one release later? | Orchestrator | now; one release later | **One release later**: a pod of the previous release may meet a new function answer during the roll; harmless either way, but the code path stays until no binary can see it. | Low |
| O6 | A restore in place: keep the live slug, status, status_before_deletion, deleted_at, or write the archive's? | Orchestrator — a correction of what UC-BAK-05 check 5 means by "what the archive held" (content); no use-case text changes. | keep live; write archive's (today) and emit the status change | **Keep live.** Status and address are the installation's state; the archive's would suspend, unsuspend or re-address a live workspace without UC-INS-08's or UC-INS-19's guards and notices. Named under *Premises*. | Decided in the build. |
| O7 | #1902: entry every time, or only when a notice was removed? | Orchestrator | every time (no port change); only on removal (port answers a count) | **Every time.** The event matrix already says so (`event-matrix.md:38`), the precedent does so (`ClearOwnMailUndeliverable.go`), and it needs no port change. | Decided in the build. |
| O8 | #1513: the leader moves the default's months, or a command does? | Orchestrator | leader (automatic); `hubtask audit move-default --month`; runbook only | **Leader**, one month per pass, with the lock measured (U2). If U2 shows a long lock, fall back to the command. | Decided after U2. |

---

## 5. The build

Inside out, contract first. Each step one commit (or two where a migration and its code split).
"Red" names what fails before the step.

1. **#1505** — remove `mintedWorkspace`, use `freshID`. Proof: the two restore tests in one run
   (they shared a slug before #1793; now green without the workaround). No red possible (already
   fixed); the step removes what the fix made unused.
2. **#1577** — the two tests anchored on fixed instants. Proof: each test with a fake jump — set the
   anchor 20 minutes behind `time.Now()` — passes; before the change the same shift fails
   (`122 of 400`-style). The jump is a temporary local edit, not committed.
3. **#1902** — test first: `AddressNotices_test.go` with a fake sink asserts one `SUCCESS` entry,
   `account.address_notices_acknowledged`, target the account, no host in `changes`; red today. Then
   sink, clock, wiring. `make check`.
4. **#1134** — migration and `db/schema.sql` in one commit; `make generate` (models.go changes);
   managed-doors subtest narrowed; identity.md I-8 removed. Proof: `schema_reference_test.go`
   (columns compared, `:29-81`) red if schema.sql lags; `managed_doors_test` red while it still
   calls the dropped function.
5. **#1928** — test first in `managed_postgres_test.go` (§2.2), red at the end of today's
   migrations; then the migration; then the known-traps rows.
6. **#1513/#1534, U1 and U2 first** — an integration test that puts rows in the default (insert
   with `occurred_at` in a month that has no partition, as `hubtask_app` with the tenant set),
   detaches, tries the delete, measures the lock with 10 000 rows. Its answers fix the function's
   delete (marker or not) and O8.
7. **#1534 (after O1 = B)** — test first: the managed test's "the trail drops nothing it cannot read"
   rewritten to "the trail drops an aged month and counts each workspace" — seeds two workspaces in
   an aged month as the owner per tenant, one under a tenant-wide hold in another month; asserts
   `dropped` per workspace and `held`; red today (`unreadable`). Same assertions run on the superuser
   database (`audit_period_test.go`). Then the migration (both drop functions). Test rewritten, not
   weakened: the behaviour changed on purpose (named in the description).
8. **#1513** — test first: rows in the default for an aged month; one leader pass moves them into a
   month partition; the next pass drops the month and writes `audit.trail_removed` per workspace;
   the chain verifies (`:verify` walk) afterwards; on both databases. Red today (rows stay,
   `default_aged`). Then the function (same or next migration), the port method, the scheduler call,
   the journal line. Then RB-A34, data-retention.md:101, audit.md:96-97, data-catalog.md:213.
9. **#1583, the version** — test first in the restore integration tests: a workspace at version N,
   an archive at version M < N, restore in place → version > N, slug and status unchanged; red
   today. Then the query, `make generate`.
10. **#1583, the event** — the schema file, the type in `Installation.go`, contract test green; then
    `Applier.Platform`, the write in `succeed`, the wiring; tests: multi mode writes one `restored`
    per restore in place (with the key, twice is once) and one `created` per `NEW_TENANT`; single
    mode writes none. Red: the feed holds no event today. multi-tenancy.md §4.3 names the event and
    that `INSTANCE` writes none.
11. **#1616 (after O2 = a)** — test first: `GrantOwnerFromMachine_test.go` (refused with an owner
    who counts; refused for a non-member or a disabled account; granted, trail entry, journal entry,
    `owner_changed` in multi mode); an integration test that a reapplied erasure's ownerless
    workspace gets its owner; `cmd/server/Workspace_test.go` for usage, exit codes, output. Then the
    use case, the command, locale keys, identity.md:894 and deployment.md's command list, UC-INS-03.
12. **#1584** — first a plan test (`test/integration/retention_plan_test.go`, the shape of
    `board_level_plan_test.go`): as `hubtask_app` with `app.tenant_id` set, 100 000 entries,
    `EXPLAIN (ANALYZE, BUFFERS)` of each candidate read; record the time per 1 000 at 100 000 and
    1 000 000 in the pull request. Only where the plan shows a sort over the workspace's entries: the
    index migration(s), then the same test asserting an index scan on the named index and the times
    again. If the measured time per 1 000 at 1 000 000 stays far under the 60 s pass budget, no index
    is built and the issue closes with the numbers.
13. **Wording (#1396 now; #1507, #1407 after O3, O4)** — UC-ID-04 *Where it ends* (`decision #1396`);
    UC-ID-10; UC-INS-12 check 2 and UC-INS-09 check 5; for #1407 the locale sentences in single mode
    (`app.instance.digest_operators_sole`, the `app.source.*_instance` family where the tenancy is
    single), with `source.test.ts`/`control.test.ts` cases red first and an e2e walk of the instance
    overview in single mode. `make gate-docs`.

Not to be built, because nothing shows the case (AGENTS.md "Style"):
- a disconnect of one provider (#1507) — unless O3 says otherwise;
- an operator SQL helper beside the leader's move (#1513) — unless U2 forces O8's fallback;
- events for `INSTANCE` restores;
- indexes for `RetentionMarkedItemsDue` (served today) or any index the plan does not ask for;
- a gate that every `Required` audit declaration writes an entry (one instance found, fixed);
- a `de` text for the `cli.*` family where it has none today.

---

## 6. Screens

No screen, dialog or message of the web app changes, except under #1407 after O4:

| Screen | Component | States | Change |
|---|---|---|---|
| Instance overview, *Operators* tile, single mode, empty register | `apps/webapp/src/views/InstanceOverviewView.svelte:92-96,275-276`, key `app.instance.digest_operators_sole` (`locales/en.json:5106`) | full (registered operators: unchanged), empty (the sole sentence), refused (no operator: unchanged), offline (as today); desktop and 390x844 | The sentence in single mode names neither installation nor operator, e.g. "You run this because nobody else is registered." (final words in the build). |
| Every source chip and locked sentence, single mode | `apps/webapp/src/lib/data/source.ts`, `lib/settings/control.ts:80`, `lib/workspace/PolicySwitch.svelte`, `views/QuotasView.svelte`, `views/SignInSettingsView.svelte`; keys at `locales/en.json:2844,3445,3454,3457,6353` | locked, unlocked, no source (older server); desktop and 390x844 | In single mode "Applies to every workspace" instead of "Set by the installation"; multi mode unchanged. |

The server's command line (#1616): `hubtask workspace grant-owner` usage text, the success line, the
three refusals — terminal output only, rendered from `locales/en.json` `cli.*`.

---

## 7. Not checked

- Nothing ran: no test, no gate, no migration, no `EXPLAIN`.
- U1: whether the cloned immutability trigger fires on a detached default partition (PostgreSQL 16/17).
- U2: how long `DETACH`/`ATTACH` of the default hold the lock on `audit_log` with N rows.
- Whether audit rows of a workspace without a `tenant` row can exist (option B's counts rely on none).
- The managed test's exact lines for "the trail drops nothing it cannot read" (validity-core.md's
  `:302-317`, not re-read).
- Whether a restore in place can start while the workspace is not ACTIVE (O6's risk size).
- Whether option B's per-workspace loop stays inside `bookkeepingTimeout` at 10 000 workspaces.
- `INSTANCE`-mode restore and the platform event tables.
- The current cost of the retention reads (#1584); the issue's numbers predate 0443/0445.
- Whether any installation today holds rows in `audit_log_default` (the gauge's values were not read).
- The `de` locale family for the new `cli.*` keys.
