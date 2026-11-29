-- Sprints and estimates (migration 0252, M2, PLN-06, PLN-07).

-- name: InsertSprint :exec
INSERT INTO sprint (id, tenant_id, collection_id, name, goal, start_on, end_on, state, unit,
  created_at, created_by, updated_at, version)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.arg('collection_id'),
  normalize(sqlc.arg('name')::text, NFC), normalize(sqlc.arg('goal')::text, NFC),
  sqlc.arg('start_on'), sqlc.arg('end_on'), 'PLANNED', sqlc.arg('unit'),
  sqlc.arg('created_at'), sqlc.narg('created_by'), sqlc.arg('created_at'), 1);

-- name: UpdateSprint :execrows
-- Every field a person or a start or close changes, held to the version the caller read.
UPDATE sprint SET
  name = normalize(sqlc.arg('name')::text, NFC), goal = normalize(sqlc.arg('goal')::text, NFC),
  start_on = sqlc.arg('start_on'), end_on = sqlc.arg('end_on'), state = sqlc.arg('state'),
  unit = sqlc.arg('unit'),
  committed_value = sqlc.arg('committed_value'), committed_count = sqlc.arg('committed_count'),
  completed_value = sqlc.arg('completed_value'), completed_count = sqlc.arg('completed_count'),
  started_at = sqlc.narg('started_at'), closed_at = sqlc.narg('closed_at'),
  updated_at = sqlc.arg('updated_at'), version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL
  AND version = sqlc.arg('expected_version')::int;

-- name: FindSprint :one
SELECT id, collection_id, name, goal, start_on, end_on, state, unit, committed_value,
  committed_count, completed_value, completed_count, started_at, closed_at, created_at,
  created_by, updated_at, version
FROM sprint
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL;

-- name: FindTrashedSprint :one
-- A sprint in the trash, read for its restore.
SELECT id, collection_id, name, goal, start_on, end_on, state, unit, committed_value,
  committed_count, completed_value, completed_count, started_at, closed_at, created_at,
  created_by, updated_at, version
FROM sprint
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NOT NULL;

-- name: LockSprint :one
-- A sprint read under its row lock, so that a change of its entries or state waits for a start,
-- close or delete running meanwhile and then sees what it left.
SELECT id, collection_id, name, goal, start_on, end_on, state, unit, committed_value,
  committed_count, completed_value, completed_count, started_at, closed_at, created_at,
  created_by, updated_at, version
FROM sprint
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL
FOR UPDATE;

-- name: CountSprintEntries :one
-- Every membership row of a sprint, open and past, trashed entries' among them.
SELECT count(*)::int FROM sprint_entry
WHERE tenant_id = current_tenant_id() AND sprint_id = sqlc.arg('sprint_id')::uuid;

-- name: ReturnOpenSprintEntries :exec
-- At a close, the memberships no outcome reached - a trashed entry's, which the close does not
-- read - go back to the backlog, so that no closed sprint holds an entry open.
UPDATE sprint_entry SET outcome = 'RETURNED'
WHERE tenant_id = current_tenant_id() AND sprint_id = sqlc.arg('sprint_id')::uuid
  AND removed_at IS NULL AND outcome IS NULL;

-- name: ListSprints :many
-- A collection's sprints, the latest first, bounded.
SELECT id, collection_id, name, goal, start_on, end_on, state, unit, committed_value,
  committed_count, completed_value, completed_count, started_at, closed_at, created_at,
  created_by, updated_at, version
FROM sprint
WHERE tenant_id = current_tenant_id() AND collection_id = sqlc.arg('collection_id')::uuid
  AND deleted_at IS NULL
  AND (sqlc.arg('state')::text = '' OR state = sqlc.arg('state')::text)
ORDER BY start_on DESC, id
LIMIT sqlc.arg('max')::int;

-- name: TrashSprint :execrows
-- Puts a planned sprint in the trash; a running or closed one is the team's record and stays.
UPDATE sprint SET deleted_at = sqlc.arg('at'), updated_at = sqlc.arg('at'), version = version + 1,
  deleted_by_type = NULLIF(sqlc.arg('by_type')::text, ''), deleted_by_id = sqlc.narg('by')::uuid
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL
  AND state = 'PLANNED';

-- name: EndOpenSprintEntries :exec
-- A trashed sprint's open memberships end at its trash, so its entries are back in the backlog at
-- once and a restore brings the sprint back without them.
UPDATE sprint_entry SET removed_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND sprint_id = sqlc.arg('sprint_id')::uuid
  AND removed_at IS NULL AND outcome IS NULL;

-- name: RestoreSprint :execrows
UPDATE sprint SET deleted_at = NULL, updated_at = sqlc.arg('at'), version = version + 1,
  deleted_by_type = NULL, deleted_by_id = NULL
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NOT NULL;

-- name: ListSprintEntries :many
-- A sprint's memberships with each entry's completion, the open ones and its history; a trashed
-- entry is left out.
SELECT se.entry_id, se.added_at, se.removed_at, se.committed, se.outcome,
  wi.is_completed, wi.completed_at, wi.collection_id, c.parent_id AS hub_id
FROM sprint_entry se
JOIN work_item wi ON wi.tenant_id = se.tenant_id AND wi.id = se.entry_id
JOIN container c ON c.tenant_id = wi.tenant_id AND c.id = wi.collection_id
WHERE se.tenant_id = current_tenant_id() AND se.sprint_id = sqlc.arg('sprint_id')::uuid
  AND wi.deleted_at IS NULL
ORDER BY se.added_at, se.entry_id
LIMIT sqlc.arg('max')::int;

-- name: ListOpenSprintMemberships :many
-- Which open sprint each of the entries is in.
SELECT entry_id, sprint_id
FROM sprint_entry
WHERE tenant_id = current_tenant_id() AND entry_id = ANY(sqlc.arg('entry_ids')::uuid[])
  AND removed_at IS NULL AND outcome IS NULL;

-- name: AddSprintEntry :exec
-- An entry that left the sprint and joins it again joins it anew.
INSERT INTO sprint_entry (tenant_id, sprint_id, entry_id, added_at, committed)
VALUES (current_tenant_id(), sqlc.arg('sprint_id'), sqlc.arg('entry_id'), sqlc.arg('added_at'),
  sqlc.arg('committed'))
ON CONFLICT (tenant_id, sprint_id, entry_id) DO UPDATE SET
  added_at = EXCLUDED.added_at, removed_at = NULL, outcome = NULL, committed = EXCLUDED.committed;

-- name: RemoveSprintEntry :execrows
UPDATE sprint_entry SET removed_at = sqlc.arg('removed_at')
WHERE tenant_id = current_tenant_id() AND sprint_id = sqlc.arg('sprint_id')::uuid
  AND entry_id = sqlc.arg('entry_id')::uuid AND removed_at IS NULL AND outcome IS NULL;

-- name: CommitSprintEntries :exec
UPDATE sprint_entry SET committed = true
WHERE tenant_id = current_tenant_id() AND sprint_id = sqlc.arg('sprint_id')::uuid
  AND removed_at IS NULL AND outcome IS NULL;

-- name: SetSprintEntryOutcomes :exec
UPDATE sprint_entry SET outcome = sqlc.arg('outcome')
WHERE tenant_id = current_tenant_id() AND sprint_id = sqlc.arg('sprint_id')::uuid
  AND entry_id = ANY(sqlc.arg('entry_ids')::uuid[]) AND removed_at IS NULL AND outcome IS NULL;

-- name: UpsertEntryEstimate :exec
INSERT INTO entry_estimate (tenant_id, entry_id, unit, value, size, updated_at, updated_by, version)
VALUES (current_tenant_id(), sqlc.arg('entry_id'), sqlc.arg('unit'), sqlc.arg('value'),
  sqlc.narg('size'), sqlc.arg('updated_at'), sqlc.narg('updated_by'), 1)
ON CONFLICT (tenant_id, entry_id) DO UPDATE SET
  unit = EXCLUDED.unit, value = EXCLUDED.value, size = EXCLUDED.size,
  updated_at = EXCLUDED.updated_at, updated_by = EXCLUDED.updated_by,
  version = entry_estimate.version + 1;

-- name: DeleteEntryEstimate :execrows
DELETE FROM entry_estimate WHERE tenant_id = current_tenant_id() AND entry_id = sqlc.arg('entry_id')::uuid;

-- name: ListEntryEstimates :many
SELECT entry_id, unit, value, size, updated_at, updated_by, version
FROM entry_estimate
WHERE tenant_id = current_tenant_id() AND entry_id = ANY(sqlc.arg('entry_ids')::uuid[]);

-- name: ListMyRunningSprints :many
-- The running sprints holding an entry assigned to the account, the soonest to end first, each
-- with its hub, the first of the account's entries in it - the one its reading is judged on - and
-- how many it holds; a trashed entry or collection is left out.
SELECT s.id, s.collection_id, s.name, s.goal, s.start_on, s.end_on, s.state, s.unit,
  s.committed_value, s.committed_count, s.completed_value, s.completed_count, s.started_at,
  s.closed_at, s.created_at, s.created_by, s.updated_at, s.version,
  c.parent_id AS hub_id, (array_agg(se.entry_id ORDER BY se.entry_id))[1]::uuid AS entry_id,
  count(*)::int AS mine
FROM sprint s
JOIN container c ON c.tenant_id = s.tenant_id AND c.id = s.collection_id
JOIN sprint_entry se ON se.tenant_id = s.tenant_id AND se.sprint_id = s.id
  AND se.removed_at IS NULL AND se.outcome IS NULL
JOIN work_item wi ON wi.tenant_id = se.tenant_id AND wi.id = se.entry_id
WHERE s.tenant_id = current_tenant_id() AND s.state = 'ACTIVE'
  AND wi.assignee_id = sqlc.arg('account_id')::uuid AND wi.deleted_at IS NULL
  AND c.deleted_at IS NULL
GROUP BY s.id, c.parent_id
ORDER BY s.end_on, s.id
LIMIT sqlc.arg('max')::int;

-- name: CountEstimatesReach :one
-- What leaving Estimates out hides at the workspace, or at one hub: the estimates of entries
-- outside the trash, at a hub those in its collections.
SELECT count(*)::int AS estimates FROM entry_estimate x
JOIN work_item wi ON wi.tenant_id = x.tenant_id AND wi.id = x.entry_id
WHERE x.tenant_id = current_tenant_id() AND wi.deleted_at IS NULL
  AND (sqlc.narg('hub_id')::uuid IS NULL OR wi.collection_id IN (
    SELECT c.id FROM container c
    WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid));

-- name: CountSprintsReach :one
-- What leaving Sprints out hides at the workspace, or at one hub: the sprints of its collections,
-- and the entries outside the trash in them now.
WITH sprints AS MATERIALIZED (
  SELECT sp.id FROM sprint sp
  WHERE sp.tenant_id = current_tenant_id() AND sp.deleted_at IS NULL
    AND (sqlc.narg('hub_id')::uuid IS NULL OR sp.collection_id IN (
      SELECT c.id FROM container c
      WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid))
)
SELECT
  (SELECT count(*) FROM sprints)::int AS sprints,
  (SELECT count(*) FROM sprint_entry e
    JOIN work_item wi ON wi.tenant_id = e.tenant_id AND wi.id = e.entry_id
    WHERE e.tenant_id = current_tenant_id() AND e.removed_at IS NULL AND wi.deleted_at IS NULL
      AND e.sprint_id IN (SELECT s.id FROM sprints s))::int AS entries;
