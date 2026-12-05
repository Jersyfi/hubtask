-- Planning (migration 0251, M2): a plan's entries as the scheduler reads them, a dependency's
-- timing, an entry's scheduling mode and a plan's baselines. A plan is a collection, or a hub with
-- the collections in it.

-- name: ListPlanEntries :many
-- The entries of a plan that are neither trashed nor archived, with their mode, in a stable order,
-- bounded.
SELECT wi.id, wi.parent_id, wi.collection_id, c.parent_id AS hub_id, wi.assignee_id, wi.title,
  wi.start_at, wi.due_at, wi.due_date_only, wi.due_time_zone, wi.is_completed, wi.version,
  coalesce(es.mode, 'MANUAL')::text AS mode, coalesce(es.milestone, false)::boolean AS milestone,
  wi.type, CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END::text AS level
FROM work_item wi
JOIN container c ON c.tenant_id = wi.tenant_id AND c.id = wi.collection_id
LEFT JOIN entry_schedule es ON es.tenant_id = wi.tenant_id AND es.entry_id = wi.id
WHERE wi.tenant_id = current_tenant_id() AND wi.deleted_at IS NULL AND wi.archived_at IS NULL
  AND c.deleted_at IS NULL
  AND (wi.collection_id = sqlc.arg('plan_id')::uuid OR c.parent_id = sqlc.arg('plan_id')::uuid)
ORDER BY wi.collection_id, wi.depth, wi.order_key, wi.id
LIMIT sqlc.arg('max')::int;

-- name: ListEntrySchedules :many
SELECT entry_id, mode, milestone, updated_at, version
FROM entry_schedule
WHERE tenant_id = current_tenant_id() AND entry_id = ANY(sqlc.arg('entry_ids')::uuid[]);

-- name: UpsertEntrySchedule :exec
INSERT INTO entry_schedule (tenant_id, entry_id, mode, milestone, updated_at, version)
VALUES (current_tenant_id(), sqlc.arg('entry_id'), sqlc.arg('mode'), sqlc.arg('milestone'),
  sqlc.arg('updated_at'), 1)
ON CONFLICT (tenant_id, entry_id) DO UPDATE SET
  mode = EXCLUDED.mode, milestone = EXCLUDED.milestone, updated_at = EXCLUDED.updated_at,
  version = entry_schedule.version + 1;

-- name: SetEntryLinkTiming :execrows
UPDATE entry_link SET dependency_kind = sqlc.arg('dependency_kind'), lag_days = sqlc.arg('lag_days')
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid;

-- name: ListEntryLinkTimings :many
SELECT id, dependency_kind, lag_days
FROM entry_link
WHERE tenant_id = current_tenant_id() AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: LockPlanBaselines :exec
-- Taken before a plan's baselines are counted against their ceiling, for the rest of the
-- transaction: two baselines taken at once count in turn.
SELECT pg_advisory_xact_lock(hashtextextended('plan_baselines/' || sqlc.arg('plan_id')::uuid::text, 0));

-- name: CountPlanBaselines :one
SELECT count(*)::int AS baselines
FROM plan_baseline
WHERE tenant_id = current_tenant_id() AND plan_id = sqlc.arg('plan_id')::uuid;

-- name: InsertPlanBaseline :exec
INSERT INTO plan_baseline (id, tenant_id, plan_id, name, taken_at, taken_by, entry_count)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.arg('plan_id'), normalize(sqlc.arg('name')::text, NFC),
  sqlc.arg('taken_at'), sqlc.narg('taken_by'), 0);

-- name: CopyPlanIntoBaseline :execrows
-- The plan's entries at this moment, the same set ListPlanEntries reads, bounded.
INSERT INTO plan_baseline_entry (tenant_id, baseline_id, entry_id, start_at, due_at)
SELECT current_tenant_id(), sqlc.arg('baseline_id')::uuid, wi.id, wi.start_at, wi.due_at
FROM work_item wi
JOIN container c ON c.tenant_id = wi.tenant_id AND c.id = wi.collection_id
WHERE wi.tenant_id = current_tenant_id() AND wi.deleted_at IS NULL AND wi.archived_at IS NULL
  AND c.deleted_at IS NULL
  AND (wi.collection_id = sqlc.arg('plan_id')::uuid OR c.parent_id = sqlc.arg('plan_id')::uuid)
ORDER BY wi.id
LIMIT sqlc.arg('max')::int;

-- name: SetPlanBaselineCount :exec
UPDATE plan_baseline SET entry_count = sqlc.arg('entry_count')
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid;

-- name: ListPlanBaselines :many
SELECT id, plan_id, name, taken_at, taken_by, entry_count
FROM plan_baseline
WHERE tenant_id = current_tenant_id() AND plan_id = sqlc.arg('plan_id')::uuid
ORDER BY taken_at DESC, id;

-- name: FindPlanBaseline :one
SELECT id, plan_id, name, taken_at, taken_by, entry_count
FROM plan_baseline
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid;

-- name: ListPlanBaselineEntries :many
SELECT entry_id, start_at, due_at
FROM plan_baseline_entry
WHERE tenant_id = current_tenant_id() AND baseline_id = sqlc.arg('baseline_id')::uuid
ORDER BY entry_id;

-- name: NoticePlanBaselineException :execrows
-- The first finding of a plan in exception against the baseline; a later one changes no row.
UPDATE plan_baseline SET exception_noticed_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND exception_noticed_at IS NULL;

-- name: DeletePlanBaseline :execrows
DELETE FROM plan_baseline WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid;

-- name: CountBaselinesReach :one
-- What leaving Baselines and tolerances out hides at the workspace, or at one hub: the baselines
-- of its plans, the hub's own and its collections'. A tolerance is a setting and is not counted.
SELECT count(*)::int AS baselines FROM plan_baseline b
WHERE b.tenant_id = current_tenant_id()
  AND (sqlc.narg('hub_id')::uuid IS NULL OR b.plan_id = sqlc.narg('hub_id')::uuid OR b.plan_id IN (
    SELECT c.id FROM container c
    WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid));
