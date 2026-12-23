<!-- SPDX-License-Identifier: Apache-2.0 -->
# RB-A34 — Audit entries are stuck in the default partition

**Alert:** `HubtaskAuditDefaultPartitionAged` · **Severity:** ticket · **Catalogue:** A-34

## The symptom

For six hours the trail's default partition has held entries past their retention period
(`hubtask_audit_default_partition_aged_rows`, sampled by the scheduler's leader). Retention drops
whole monthly partitions; an entry in the default partition is in none of them, so it is kept
beyond its period. Entries land there when they were written for a month whose partition did not
exist yet - after a clock jump, or while the leader's partition maintenance did not run.

## Immediate action

See which months the rows are for:

```sql
SELECT date_trunc('month', occurred_at) AS month, count(*)
FROM audit_log_default GROUP BY 1 ORDER BY 1;
```

PostgreSQL refuses to create a month's partition while the default partition holds rows of that
month. The leader moves them itself, one month an hour (`move_audit_default_month`, the owner's
function): it detaches the default partition, creates the month's partition, moves each
workspace's rows of the month into it, as that workspace, and attaches the default again. While a
month moves, every audit write and every read of the trail waits; for 10,000 entries that is about
80 ms, with 1,000 workspaces about 100 ms. If an open transaction holds the trail, the move waits
a second at most, and the writes and reads queued behind it with it; it then fails with
`lock_not_available`, they go on, and the leader tries again the next hour. If an open
transaction reads the default partition by its name, as the queries below do, the move fails with
the same error at once. A write is so held back at most that second and the move's own length.
The instance journal records each move (`retention.default_month_moved`, with the month and the
count).

An alert that stays up past a few hours means the move cannot take a month by itself: the
default partition holds a row of a workspace that no longer exists, so attaching it again fails
and the move undoes itself, deleting nothing. The journal records that month as
`retention.default_month_left_over`, and the leader skips it from then on and moves the later
months. To see the workspaces of the month, as the database owner:

```sql
SELECT tenant_id, count(*) FROM audit_log_default
WHERE occurred_at >= '<month>-01' AND occurred_at < '<month>-01'::date + interval '1 month'
GROUP BY 1;
```

On a database whose owner is neither superuser nor `BYPASSRLS` (a managed database), row level
security shows the owner only the rows of the workspace `app.tenant_id` names, so a gone
workspace's rows are invisible: the gauge does not count them, the move does not find their month,
and the query above does not show them. To find them, the owner gives itself a read policy for the
length of one transaction, as migration 0483 does, and the rollback takes it away again:

```sql
BEGIN;
CREATE POLICY rb_a34_read ON audit_log_default FOR SELECT TO CURRENT_USER USING (true);
SELECT tenant_id, date_trunc('month', occurred_at) AS month, count(*)
FROM audit_log_default WHERE tenant_id NOT IN (SELECT id FROM tenant)
GROUP BY 1, 2 ORDER BY 2;
ROLLBACK;
```

Creating the policy takes an exclusive lock on the default partition until the rollback: every
read of the trail, every audit write (each reads the chain's tail through the trail first) and the
leader's move wait meanwhile. Run it in a quiet moment and roll back at once.
Run the policy only inside that transaction; afterwards
`SELECT polname FROM pg_policy WHERE polname = 'rb_a34_read'` finds nothing.

Rows of a workspace that has no `tenant` row any more are a purge that did not finish: its trail
should have gone with it (UC-AUD-07 check 6). Decide with the owner of the installation whether
they go, as the purge would have done, in one transaction as the database owner - the setting
lets the workspace's own policy admit its rows on a database whose owner is not a superuser:

```sql
BEGIN;
SELECT set_config('app.tenant_id', '<workspace>', true);
SELECT purge_tenant_trail('<workspace>');
COMMIT;
```

Then move the month by naming it, which ignores the journal's record:

```sql
SELECT * FROM move_audit_default_month('<month>-01');
```

## Afterwards

Once the rows are in their months, the next retention pass removes those past their period and the
gauge drops to zero; an aged month the leader moved is dropped in the same pass. The months a legal hold keeps whole (`hubtask_audit_partitions_held`) are the
hold working and raise no alert.
