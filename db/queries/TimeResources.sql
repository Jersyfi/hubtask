-- A person's capacity and absences, cost rates and budgets (migration 0254, M7).

-- name: ListTimeCapacities :many
-- The capacities of the people named, or of everybody where none is named, by person and day.
SELECT id, account_id, from_day, week_minutes, version
FROM time_capacity
WHERE tenant_id = current_tenant_id()
  AND (cardinality(sqlc.arg('account_ids')::uuid[]) = 0 OR account_id = ANY(sqlc.arg('account_ids')::uuid[]))
ORDER BY account_id, from_day
LIMIT sqlc.arg('max')::int;

-- name: UpsertTimeCapacity :exec
INSERT INTO time_capacity (id, tenant_id, account_id, from_day, week_minutes, updated_at, updated_by, version)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.arg('account_id'), sqlc.arg('from_day'),
  sqlc.arg('week_minutes')::int[], sqlc.arg('at'), sqlc.narg('updated_by'), 1)
ON CONFLICT (tenant_id, account_id, from_day) DO UPDATE SET
  week_minutes = EXCLUDED.week_minutes, updated_at = EXCLUDED.updated_at,
  updated_by = EXCLUDED.updated_by, version = time_capacity.version + 1;

-- name: DeleteTimeCapacity :execrows
DELETE FROM time_capacity
WHERE tenant_id = current_tenant_id() AND account_id = sqlc.arg('account_id')::uuid
  AND from_day = sqlc.arg('from_day')::date;

-- name: ListTimeAbsences :many
-- The absences that share a day with a range, of one person or everybody, the earliest first.
SELECT id, account_id, from_day, to_day, kind, half, version
FROM time_absence
WHERE tenant_id = current_tenant_id()
  AND from_day <= sqlc.arg('to_day')::date AND to_day >= sqlc.arg('from_day')::date
  AND (sqlc.narg('account_id')::uuid IS NULL OR account_id = sqlc.narg('account_id')::uuid)
ORDER BY from_day, account_id, id
LIMIT sqlc.arg('max')::int;

-- name: FindTimeAbsence :one
SELECT id, account_id, from_day, to_day, kind, half, version
FROM time_absence
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid;

-- name: InsertTimeAbsence :exec
INSERT INTO time_absence (id, tenant_id, account_id, from_day, to_day, kind, half, created_at, created_by, updated_at, version)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.arg('account_id'), sqlc.arg('from_day'),
  sqlc.arg('to_day'), sqlc.arg('kind'), sqlc.arg('half'), sqlc.arg('at'), sqlc.narg('created_by'),
  sqlc.arg('at'), 1);

-- name: UpdateTimeAbsence :execrows
UPDATE time_absence SET
  from_day = sqlc.arg('from_day'), to_day = sqlc.arg('to_day'), kind = sqlc.arg('kind'),
  half = sqlc.arg('half'), updated_at = sqlc.arg('at'), version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid
  AND version = sqlc.arg('expected_version')::int;

-- name: DeleteTimeAbsence :execrows
DELETE FROM time_absence
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid
  AND version = sqlc.arg('expected_version')::int;

-- name: ListTimeCostRates :many
SELECT id, account_id, role, hour_minor, currency, from_day, to_day, version
FROM time_cost_rate
WHERE tenant_id = current_tenant_id() AND plan_id IS NULL
ORDER BY account_id NULLS LAST, role, from_day
LIMIT sqlc.arg('max')::int;

-- name: FindTimeCostRate :one
SELECT id, account_id, role, hour_minor, currency, from_day, to_day, version
FROM time_cost_rate
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND plan_id IS NULL;

-- name: InsertTimeCostRate :exec
INSERT INTO time_cost_rate (id, tenant_id, account_id, role, hour_minor, currency, from_day, to_day, updated_at, updated_by, version)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.narg('account_id'), sqlc.narg('role'),
  sqlc.arg('hour_minor'), sqlc.arg('currency'), sqlc.arg('from_day'), sqlc.narg('to_day'),
  sqlc.arg('at'), sqlc.narg('updated_by'), 1);

-- name: UpdateTimeCostRate :execrows
UPDATE time_cost_rate SET
  hour_minor = sqlc.arg('hour_minor'), currency = sqlc.arg('currency'), from_day = sqlc.arg('from_day'),
  to_day = sqlc.narg('to_day'), updated_at = sqlc.arg('at'), updated_by = sqlc.narg('updated_by'),
  version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND plan_id IS NULL
  AND version = sqlc.arg('expected_version')::int;

-- name: DeleteTimeCostRate :execrows
DELETE FROM time_cost_rate
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND plan_id IS NULL
  AND version = sqlc.arg('expected_version')::int;

-- A billing rate is a row of time_cost_rate whose subject is a hub or a collection (migration
-- 0297); the statements above never touch one, these touch nothing else.

-- name: ListTimeBillingRates :many
SELECT id, plan_id, hour_minor, currency, from_day, to_day, version
FROM time_cost_rate
WHERE tenant_id = current_tenant_id() AND plan_id = ANY(sqlc.arg('plans')::uuid[])
ORDER BY plan_id, from_day
LIMIT sqlc.arg('max')::int;

-- name: FindTimeBillingRate :one
SELECT id, plan_id, hour_minor, currency, from_day, to_day, version
FROM time_cost_rate
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND plan_id IS NOT NULL;

-- name: InsertTimeBillingRate :exec
INSERT INTO time_cost_rate (id, tenant_id, plan_id, hour_minor, currency, from_day, to_day, updated_at, updated_by, version)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.arg('plan_id'), sqlc.arg('hour_minor'), sqlc.arg('currency'),
  sqlc.arg('from_day'), sqlc.narg('to_day'), sqlc.arg('at'), sqlc.narg('updated_by'), 1);

-- name: UpdateTimeBillingRate :execrows
UPDATE time_cost_rate SET
  hour_minor = sqlc.arg('hour_minor'), currency = sqlc.arg('currency'), from_day = sqlc.arg('from_day'),
  to_day = sqlc.narg('to_day'), updated_at = sqlc.arg('at'), updated_by = sqlc.narg('updated_by'),
  version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND plan_id IS NOT NULL
  AND version = sqlc.arg('expected_version')::int;

-- name: DeleteTimeBillingRate :execrows
DELETE FROM time_cost_rate
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND plan_id IS NOT NULL
  AND version = sqlc.arg('expected_version')::int;

-- name: FindTimeBudget :one
SELECT id, plan_id, minutes, amount_minor, currency, version
FROM time_budget
WHERE tenant_id = current_tenant_id() AND plan_id = sqlc.arg('plan_id')::uuid;

-- name: InsertTimeBudget :exec
INSERT INTO time_budget (id, tenant_id, plan_id, minutes, amount_minor, currency, updated_at, updated_by, version)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.arg('plan_id'), sqlc.arg('minutes'),
  sqlc.arg('amount_minor'), sqlc.arg('currency'), sqlc.arg('at'), sqlc.narg('updated_by'), 1);

-- name: UpdateTimeBudget :execrows
UPDATE time_budget SET
  minutes = sqlc.arg('minutes'), amount_minor = sqlc.arg('amount_minor'), currency = sqlc.arg('currency'),
  updated_at = sqlc.arg('at'), updated_by = sqlc.narg('updated_by'), version = version + 1
WHERE tenant_id = current_tenant_id() AND plan_id = sqlc.arg('plan_id')::uuid
  AND version = sqlc.arg('expected_version')::int;

-- name: DeleteTimeBudget :execrows
DELETE FROM time_budget
WHERE tenant_id = current_tenant_id() AND plan_id = sqlc.arg('plan_id')::uuid
  AND version = sqlc.arg('expected_version')::int;

-- name: CountCapacityReach :one
-- What leaving Time's Capacity and absences out hides: the workspace's capacities and absences, at
-- the workspace and at a hub alike, as a person's are in no hub.
SELECT
  (SELECT count(*) FROM time_capacity c WHERE c.tenant_id = current_tenant_id())::int AS capacities,
  (SELECT count(*) FROM time_absence a WHERE a.tenant_id = current_tenant_id())::int AS absences;

-- name: CountRatesBudgetsReach :one
-- What leaving Time's Rates and budgets out hides at the workspace: every cost rate, billing rate
-- and budget; at one hub the billing rates and budgets of its plans, the hub's own and its
-- collections', the cost rates being the workspace's.
SELECT
  (SELECT count(*) FROM time_cost_rate r
    WHERE r.tenant_id = current_tenant_id() AND r.plan_id IS NULL
      AND sqlc.narg('hub_id')::uuid IS NULL)::int AS cost_rates,
  (SELECT count(*) FROM time_cost_rate r
    WHERE r.tenant_id = current_tenant_id() AND r.plan_id IS NOT NULL
      AND (sqlc.narg('hub_id')::uuid IS NULL OR r.plan_id = sqlc.narg('hub_id')::uuid OR r.plan_id IN (
        SELECT c.id FROM container c
        WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid)))::int AS billing_rates,
  (SELECT count(*) FROM time_budget b
    WHERE b.tenant_id = current_tenant_id()
      AND (sqlc.narg('hub_id')::uuid IS NULL OR b.plan_id = sqlc.narg('hub_id')::uuid OR b.plan_id IN (
        SELECT c.id FROM container c
        WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid)))::int AS budgets;
