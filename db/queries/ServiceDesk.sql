-- Business calendars, SLA policies and an entry's SLA record (migration 0247, M5). Every statement
-- runs under the tenant's context (rule 3); row level security keeps them to it.

-- name: InsertBusinessCalendar :exec
INSERT INTO business_calendar (id, tenant_id, key, name, spec, created_at, updated_at, version)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('key'), sqlc.arg('name'), sqlc.arg('spec'),
        sqlc.arg('now'), sqlc.arg('now'), 1);

-- name: UpdateBusinessCalendar :execrows
UPDATE business_calendar SET
  name = sqlc.arg('name'), spec = sqlc.arg('spec'), updated_at = sqlc.arg('now'), version = version + 1
WHERE key = sqlc.arg('key') AND version = sqlc.arg('expected_version');

-- name: FindBusinessCalendar :one
SELECT id, tenant_id, key, name, spec, created_at, updated_at, version
FROM business_calendar WHERE key = sqlc.arg('key');

-- name: ListBusinessCalendars :many
SELECT id, tenant_id, key, name, spec, created_at, updated_at, version
FROM business_calendar ORDER BY key;

-- name: DeleteBusinessCalendar :execrows
DELETE FROM business_calendar WHERE key = sqlc.arg('key');

-- name: InsertSlaPolicy :exec
INSERT INTO sla_policy (
  id, tenant_id, key, name, calendar_key, entry_types, organisations, priority_field, goals, position,
  enabled, created_at, updated_at, version, assignee_group_id, hub_id, copied_from
) VALUES (
  sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('key'), sqlc.arg('name'), sqlc.narg('calendar_key'),
  sqlc.arg('entry_types')::text[], sqlc.arg('organisations')::text[], sqlc.arg('priority_field'),
  sqlc.arg('goals'), sqlc.arg('position'), sqlc.arg('enabled'), sqlc.arg('now'), sqlc.arg('now'), 1,
  sqlc.narg('assignee_group_id'), sqlc.narg('hub_id')::uuid, sqlc.narg('copied_from')::text
);

-- name: UpdateSlaPolicy :execrows
-- A policy's hub and source never change.
UPDATE sla_policy SET
  name = sqlc.arg('name'), calendar_key = sqlc.narg('calendar_key'),
  entry_types = sqlc.arg('entry_types')::text[], organisations = sqlc.arg('organisations')::text[],
  priority_field = sqlc.arg('priority_field'),
  goals = sqlc.arg('goals'), position = sqlc.arg('position'), enabled = sqlc.arg('enabled'),
  assignee_group_id = sqlc.narg('assignee_group_id'),
  updated_at = sqlc.arg('now'), version = version + 1
WHERE key = sqlc.arg('key') AND version = sqlc.arg('expected_version');

-- name: FindSlaPolicy :one
SELECT id, tenant_id, key, name, calendar_key, entry_types, priority_field, goals, position, enabled,
       created_at, updated_at, version, organisations, assignee_group_id, hub_id, copied_from
FROM sla_policy WHERE key = sqlc.arg('key');

-- name: ListSlaPolicies :many
SELECT id, tenant_id, key, name, calendar_key, entry_types, priority_field, goals, position, enabled,
       created_at, updated_at, version, organisations, assignee_group_id, hub_id, copied_from
FROM sla_policy ORDER BY position, key;

-- name: DeleteSlaPolicy :execrows
DELETE FROM sla_policy WHERE key = sqlc.arg('key');

-- One goal's record on an entry, written whole: armed, moved, met or breached.
-- name: UpsertEntrySla :exec
INSERT INTO entry_sla (
  id, tenant_id, item_id, goal, policy_key, target_seconds, standing, armed_at, due_at,
  at_risk_at, met_at, breached_at, consumed_seconds, updated_at, version
) VALUES (
  sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('item_id'), sqlc.arg('goal'), sqlc.arg('policy_key'),
  sqlc.arg('target_seconds'), sqlc.arg('standing'), sqlc.arg('armed_at'), sqlc.narg('due_at'),
  sqlc.narg('at_risk_at'), sqlc.narg('met_at'), sqlc.narg('breached_at'), sqlc.arg('consumed_seconds'),
  sqlc.arg('now'), 1
)
ON CONFLICT (tenant_id, item_id, goal) DO UPDATE SET
  policy_key = EXCLUDED.policy_key, target_seconds = EXCLUDED.target_seconds,
  standing = EXCLUDED.standing, armed_at = EXCLUDED.armed_at, due_at = EXCLUDED.due_at,
  at_risk_at = EXCLUDED.at_risk_at, met_at = EXCLUDED.met_at, breached_at = EXCLUDED.breached_at,
  consumed_seconds = EXCLUDED.consumed_seconds,
  updated_at = EXCLUDED.updated_at, version = entry_sla.version + 1;

-- name: ListEntrySla :many
SELECT id, tenant_id, item_id, goal, policy_key, target_seconds, standing, armed_at, due_at,
       at_risk_at, met_at, breached_at, updated_at, version, consumed_seconds
FROM entry_sla WHERE item_id = sqlc.arg('item_id') ORDER BY goal;

-- The workspace's live goals after one id, for the pass that re-arms their clocks after a restore.
-- name: ListLiveEntrySla :many
SELECT id, tenant_id, item_id, goal, policy_key, target_seconds, standing, armed_at, due_at,
       at_risk_at, met_at, breached_at, updated_at, version, consumed_seconds
FROM entry_sla
WHERE standing IN ('RUNNING', 'PAUSED') AND id > sqlc.arg('after_id')::uuid
ORDER BY id LIMIT sqlc.arg('max_rows');

-- One goal of one OLA on an entry (migration 0310), written whole like an SLA goal's.
-- name: UpsertEntryOla :exec
INSERT INTO entry_ola (
  id, tenant_id, item_id, policy_key, group_id, goal, target_seconds, standing, armed_at, due_at,
  at_risk_at, met_at, breached_at, consumed_seconds, updated_at, version
) VALUES (
  sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('item_id'), sqlc.arg('policy_key'), sqlc.arg('group_id'),
  sqlc.arg('goal'), sqlc.arg('target_seconds'), sqlc.arg('standing'), sqlc.arg('armed_at'), sqlc.narg('due_at'),
  sqlc.narg('at_risk_at'), sqlc.narg('met_at'), sqlc.narg('breached_at'), sqlc.arg('consumed_seconds'),
  sqlc.arg('now'), 1
)
ON CONFLICT (tenant_id, item_id, policy_key, goal) DO UPDATE SET
  group_id = EXCLUDED.group_id, target_seconds = EXCLUDED.target_seconds,
  standing = EXCLUDED.standing, armed_at = EXCLUDED.armed_at, due_at = EXCLUDED.due_at,
  at_risk_at = EXCLUDED.at_risk_at, met_at = EXCLUDED.met_at, breached_at = EXCLUDED.breached_at,
  consumed_seconds = EXCLUDED.consumed_seconds,
  updated_at = EXCLUDED.updated_at, version = entry_ola.version + 1;

-- name: ListEntryOla :many
SELECT id, tenant_id, item_id, policy_key, group_id, goal, target_seconds, standing, armed_at, due_at,
       at_risk_at, met_at, breached_at, updated_at, version, consumed_seconds
FROM entry_ola WHERE item_id = sqlc.arg('item_id') ORDER BY policy_key, goal;

-- name: FindEntryOla :one
SELECT id, tenant_id, item_id, policy_key, group_id, goal, target_seconds, standing, armed_at, due_at,
       at_risk_at, met_at, breached_at, updated_at, version, consumed_seconds
FROM entry_ola WHERE id = sqlc.arg('id');

-- The workspace's live team goals after one id, beside ListLiveEntrySla.
-- name: ListLiveEntryOla :many
SELECT id, tenant_id, item_id, policy_key, group_id, goal, target_seconds, standing, armed_at, due_at,
       at_risk_at, met_at, breached_at, updated_at, version, consumed_seconds
FROM entry_ola
WHERE standing IN ('RUNNING', 'PAUSED') AND id > sqlc.arg('after_id')::uuid
ORDER BY id LIMIT sqlc.arg('max_rows');

-- How the OLA goals armed in a period stand, per policy and goal, beside ReportEntrySla.
-- name: ReportEntryOla :many
SELECT policy_key, goal, standing, count(*)::bigint AS entries
FROM entry_ola
WHERE armed_at >= sqlc.arg('from') AND armed_at < sqlc.arg('to')
GROUP BY policy_key, goal, standing
ORDER BY policy_key, goal, standing;

-- How the goals armed in a period stand, per policy and goal: met, breached, running, paused.
-- name: ReportEntrySla :many
SELECT policy_key, goal, standing, count(*)::bigint AS entries
FROM entry_sla
WHERE armed_at >= sqlc.arg('from') AND armed_at < sqlc.arg('to')
GROUP BY policy_key, goal, standing
ORDER BY policy_key, goal, standing;

-- The next running goal's due moment of each of a page's entries: the cursor's key of a queue
-- sorted by sla_due (the query compiler's slaDue, written the same way).
-- name: SlaDueOf :many
SELECT item_id, min(due_at)::timestamptz AS due_at
FROM entry_sla
WHERE item_id = ANY(sqlc.arg('item_ids')::uuid[]) AND standing = 'RUNNING'
GROUP BY item_id;

-- How a page of requests moves for their requesters (UC-SVC-05 check 3): the team's last public
-- reply - what PublicComments keeps, by anybody but whoever raised it - and the requester's next
-- deadline, the earliest running SLA goal; entry_ola, the teams' own promises, is never read.
-- name: RequestPaceOf :many
SELECT w.id AS item_id,
       (SELECT max(c.created_at) FROM comment c
         WHERE c.tenant_id = w.tenant_id AND c.item_id = w.id AND c.kind = 'USER' AND NOT c.internal AND c.deleted_at IS NULL
           AND c.author_id <> w.created_by)::timestamptz AS last_reply_at,
       (SELECT min(s.due_at) FROM entry_sla s
         WHERE s.tenant_id = w.tenant_id AND s.item_id = w.id AND s.standing = 'RUNNING')::timestamptz AS next_due_at
FROM work_item w
WHERE w.id = ANY(sqlc.arg('item_ids')::uuid[]);

-- name: InsertReplyTemplate :exec
INSERT INTO reply_template (id, tenant_id, key, name, body, created_at, updated_at, version)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('key'), sqlc.arg('name'), sqlc.arg('body'),
        sqlc.arg('now'), sqlc.arg('now'), 1);

-- name: UpdateReplyTemplate :execrows
UPDATE reply_template SET
  name = sqlc.arg('name'), body = sqlc.arg('body'), updated_at = sqlc.arg('now'), version = version + 1
WHERE key = sqlc.arg('key') AND version = sqlc.arg('expected_version');

-- name: FindReplyTemplate :one
SELECT id, tenant_id, key, name, body, created_at, updated_at, version
FROM reply_template WHERE key = sqlc.arg('key');

-- name: ListReplyTemplates :many
SELECT id, tenant_id, key, name, body, created_at, updated_at, version
FROM reply_template ORDER BY key;

-- name: DeleteReplyTemplate :execrows
DELETE FROM reply_template WHERE key = sqlc.arg('key');

-- name: SaveSatisfactionRating :one
-- One per request: rating again replaces the score and moves the version on.
INSERT INTO satisfaction_rating (id, tenant_id, item_id, score, rated_at, version)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('item_id'), sqlc.arg('score'), sqlc.arg('rated_at'), 1)
ON CONFLICT (tenant_id, item_id) DO UPDATE SET
  score = EXCLUDED.score, rated_at = EXCLUDED.rated_at, version = satisfaction_rating.version + 1
RETURNING id, tenant_id, item_id, score, rated_at, version;

-- name: FindSatisfactionRating :one
SELECT id, tenant_id, item_id, score, rated_at, version
FROM satisfaction_rating WHERE item_id = sqlc.arg('item_id');

-- name: InsertApproval :exec
INSERT INTO approval (id, tenant_id, item_id, workflow_key, step_key, item_version, levels, decline_to,
                      due_hours, current_level, state, requested_by, requested_at, level_since, version)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('item_id'), sqlc.arg('workflow_key'), sqlc.arg('step_key'),
        sqlc.arg('item_version'), sqlc.arg('levels'), sqlc.arg('decline_to'), sqlc.arg('due_hours'), 0, 'PENDING',
        sqlc.arg('requested_by'), sqlc.arg('requested_at'), sqlc.arg('requested_at'), 1);

-- name: UpdateApproval :execrows
UPDATE approval SET
  current_level = sqlc.arg('current_level'), state = sqlc.arg('state'), level_since = sqlc.arg('level_since'),
  decided_at = sqlc.narg('decided_at'), version = version + 1
WHERE id = sqlc.arg('id') AND version = sqlc.arg('expected_version');

-- name: FindApproval :one
SELECT id, tenant_id, item_id, workflow_key, step_key, item_version, levels, decline_to, due_hours,
       current_level, state, requested_by, requested_at, level_since, decided_at, version
FROM approval WHERE id = sqlc.arg('id');

-- name: PendingApprovalOfItem :one
SELECT id, tenant_id, item_id, workflow_key, step_key, item_version, levels, decline_to, due_hours,
       current_level, state, requested_by, requested_at, level_since, decided_at, version
FROM approval WHERE item_id = sqlc.arg('item_id') AND state = 'PENDING';

-- name: ListApprovalsOfItem :many
SELECT id, tenant_id, item_id, workflow_key, step_key, item_version, levels, decline_to, due_hours,
       current_level, state, requested_by, requested_at, level_since, decided_at, version
FROM approval WHERE item_id = sqlc.arg('item_id') ORDER BY requested_at DESC, id DESC LIMIT 50;

-- name: ListPendingApprovalsFor :many
-- The waiting approvals that may be a reader's, oldest first after a (requested_at, id) cursor:
-- those whose current level counts one of the people - the reader and whoever they decide for
-- now - and those whose current level names a role, which the application checks along the path.
SELECT id, tenant_id, item_id, workflow_key, step_key, item_version, levels, decline_to, due_hours,
       current_level, state, requested_by, requested_at, level_since, decided_at, version
FROM approval
WHERE state = 'PENDING'
  AND (requested_at, id) > (sqlc.arg('after_requested_at')::timestamptz, sqlc.arg('after_id')::uuid)
  AND (
    EXISTS (SELECT 1 FROM jsonb_array_elements_text(levels -> current_level -> 'counted') AS counted (person)
            WHERE counted.person = ANY (sqlc.arg('people')::text[]))
    OR jsonb_array_length(COALESCE(levels -> current_level -> 'level' -> 'roles', '[]'::jsonb)) > 0
  )
ORDER BY requested_at, id LIMIT sqlc.arg('max_rows');

-- The pending approvals whose levels count hours, after one id: the pass that re-arms their clocks
-- after a restore.
-- name: ListTimedPendingApprovals :many
SELECT id, tenant_id, item_id, workflow_key, step_key, item_version, levels, decline_to, due_hours,
       current_level, state, requested_by, requested_at, level_since, decided_at, version
FROM approval
WHERE state = 'PENDING' AND due_hours > 0 AND id > sqlc.arg('after_id')::uuid
ORDER BY id LIMIT sqlc.arg('max_rows');

-- name: InsertApprovalDecision :exec
INSERT INTO approval_decision (id, tenant_id, approval_id, level, approver_id, on_behalf_of, verdict, reason,
                               item_version, decided_at)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('approval_id'), sqlc.arg('level'), sqlc.arg('approver_id'),
        sqlc.narg('on_behalf_of'), sqlc.arg('verdict'), sqlc.arg('reason'), sqlc.arg('item_version'), sqlc.arg('decided_at'));

-- name: ListDecisionsOfApprovals :many
SELECT id, tenant_id, approval_id, level, approver_id, on_behalf_of, verdict, reason, item_version, decided_at
FROM approval_decision WHERE approval_id = ANY (sqlc.arg('approval_ids')::uuid[]) ORDER BY decided_at, id;

-- name: ListApprovalDecisions :many
SELECT id, tenant_id, approval_id, level, approver_id, on_behalf_of, verdict, reason, item_version, decided_at
FROM approval_decision WHERE approval_id = sqlc.arg('approval_id') ORDER BY decided_at, id;

-- name: SaveApprovalDelegation :exec
INSERT INTO approval_delegation (tenant_id, account_id, delegate_id, starts_at, ends_at)
VALUES (sqlc.arg('tenant_id'), sqlc.arg('account_id'), sqlc.arg('delegate_id'), sqlc.arg('starts_at'), sqlc.arg('ends_at'))
ON CONFLICT (tenant_id, account_id) DO UPDATE SET
  delegate_id = EXCLUDED.delegate_id, starts_at = EXCLUDED.starts_at, ends_at = EXCLUDED.ends_at;

-- name: FindApprovalDelegation :one
SELECT tenant_id, account_id, delegate_id, starts_at, ends_at
FROM approval_delegation WHERE account_id = sqlc.arg('account_id');

-- name: DelegationsTo :many
-- The people who handed their approvals to one delegate, in force or not; the application keeps
-- those in force at the moment.
SELECT tenant_id, account_id, delegate_id, starts_at, ends_at
FROM approval_delegation WHERE delegate_id = sqlc.arg('delegate_id');

-- name: DeleteApprovalDelegation :execrows
DELETE FROM approval_delegation WHERE account_id = sqlc.arg('account_id');

-- name: InsertHubCalendar :exec
INSERT INTO hub_business_calendar (id, tenant_id, hub_id, key, name, spec, created_at, updated_at, version)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('hub_id'), sqlc.arg('key'), sqlc.arg('name'), sqlc.arg('spec'),
        sqlc.arg('now'), sqlc.arg('now'), 1);

-- name: UpdateHubCalendar :execrows
UPDATE hub_business_calendar SET
  name = sqlc.arg('name'), spec = sqlc.arg('spec'), updated_at = sqlc.arg('now'), version = version + 1
WHERE hub_id = sqlc.arg('hub_id') AND key = sqlc.arg('key') AND version = sqlc.arg('expected_version');

-- name: FindHubCalendar :one
SELECT id, tenant_id, hub_id, key, name, spec, created_at, updated_at, version
FROM hub_business_calendar WHERE hub_id = sqlc.arg('hub_id') AND key = sqlc.arg('key');

-- name: ListHubCalendars :many
SELECT id, tenant_id, hub_id, key, name, spec, created_at, updated_at, version
FROM hub_business_calendar WHERE hub_id = sqlc.arg('hub_id') ORDER BY key;

-- name: HubCalendarKeyHeld :one
-- Whether any hub keeps its own version of the key; served by hub_business_calendar_key_idx.
SELECT EXISTS (
  SELECT 1 FROM hub_business_calendar WHERE tenant_id = current_tenant_id() AND key = sqlc.arg('key')
) AS held;

-- name: DeleteHubCalendar :execrows
DELETE FROM hub_business_calendar WHERE hub_id = sqlc.arg('hub_id') AND key = sqlc.arg('key');

-- name: InsertRequesterOrganisation :exec
INSERT INTO requester_organisation (id, tenant_id, key, name, domains, shares_requests, created_at, updated_at, version)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('key'), sqlc.arg('name'), sqlc.arg('domains')::text[],
        sqlc.arg('shares_requests'), sqlc.arg('now'), sqlc.arg('now'), 1);

-- name: UpdateRequesterOrganisation :execrows
UPDATE requester_organisation SET
  name = sqlc.arg('name'), domains = sqlc.arg('domains')::text[], shares_requests = sqlc.arg('shares_requests'),
  updated_at = sqlc.arg('now'), version = version + 1
WHERE key = sqlc.arg('key') AND version = sqlc.arg('expected_version');

-- name: FindRequesterOrganisation :one
SELECT id, tenant_id, key, name, domains, shares_requests, created_at, updated_at, version
FROM requester_organisation WHERE key = sqlc.arg('key');

-- name: ListRequesterOrganisations :many
SELECT id, tenant_id, key, name, domains, shares_requests, created_at, updated_at, version
FROM requester_organisation ORDER BY key LIMIT sqlc.arg('max')::int;

-- name: CountRequesterOrganisations :one
SELECT count(*)::int AS held FROM requester_organisation;

-- name: DeleteRequesterOrganisation :execrows
DELETE FROM requester_organisation WHERE key = sqlc.arg('key');

-- name: RequesterOrganisationOfDomain :one
-- The organisation a mail domain belongs to; a domain is in at most one (migration 0294).
SELECT id, tenant_id, key, name, domains, shares_requests, created_at, updated_at, version
FROM requester_organisation WHERE domains @> ARRAY[sqlc.arg('domain')::text] LIMIT 1;

-- name: PutPublicForm :exec
-- One link per collection: a new token replaces the old, which stops answering (UC-SVC-13).
INSERT INTO public_form (tenant_id, collection_id, token_hash, created_by, created_at)
VALUES (current_tenant_id(), sqlc.arg('collection_id'), sqlc.arg('token_hash'), sqlc.arg('created_by'), sqlc.arg('at'))
ON CONFLICT (tenant_id, collection_id) DO UPDATE SET
  token_hash = EXCLUDED.token_hash, created_by = EXCLUDED.created_by, created_at = EXCLUDED.created_at;

-- name: FindPublicForm :one
SELECT collection_id, created_by, created_at FROM public_form
WHERE tenant_id = current_tenant_id() AND collection_id = sqlc.arg('collection_id');

-- name: FindPublicFormByHash :one
-- The unauthenticated route's lookup: bounded to the token's tenant by row level security.
SELECT collection_id, created_by, created_at FROM public_form
WHERE token_hash = sqlc.arg('token_hash');

-- name: DeletePublicForm :execrows
DELETE FROM public_form WHERE tenant_id = current_tenant_id() AND collection_id = sqlc.arg('collection_id');

-- name: FindDeskLogo :one
-- A collection's logo as its portal draws it (migration 0320); NULL for none.
SELECT logo_media_id FROM container
WHERE id = sqlc.arg('collection_id')::uuid AND type = 'COLLECTION' AND deleted_at IS NULL;

-- name: SetDeskLogo :execrows
-- The logo and no other column: it is not part of the collection as the replica holds it, so the
-- row's version and its updated_at stay. NULL takes it away.
UPDATE container SET logo_media_id = sqlc.narg('logo_media_id')
WHERE id = sqlc.arg('collection_id')::uuid AND type = 'COLLECTION' AND deleted_at IS NULL;

-- The requester's goals on the entries assigned to one person that ended - met or breached - in a
-- window, per goal, and how many were kept (UC-SVC-02 check 15).
-- name: MyDeadlinesKeptSla :many
SELECT s.goal, count(*)::bigint AS ended,
       count(*) FILTER (WHERE s.standing = 'MET' AND s.breached_at IS NULL)::bigint AS kept
FROM entry_sla s
JOIN work_item w ON w.tenant_id = s.tenant_id AND w.id = s.item_id
WHERE w.assignee_id = sqlc.arg('account_id') AND w.deleted_at IS NULL
  AND s.standing IN ('MET', 'BREACHED')
  AND coalesce(s.breached_at, s.met_at) >= sqlc.arg('from')
  AND coalesce(s.breached_at, s.met_at) < sqlc.arg('to')
GROUP BY s.goal
ORDER BY s.goal;

-- The teams' OLA goals likewise, per group and goal.
-- name: MyDeadlinesKeptOla :many
SELECT o.group_id, o.goal, count(*)::bigint AS ended,
       count(*) FILTER (WHERE o.standing = 'MET' AND o.breached_at IS NULL)::bigint AS kept
FROM entry_ola o
JOIN work_item w ON w.tenant_id = o.tenant_id AND w.id = o.item_id
WHERE w.assignee_id = sqlc.arg('account_id') AND w.deleted_at IS NULL
  AND o.standing IN ('MET', 'BREACHED')
  AND coalesce(o.breached_at, o.met_at) >= sqlc.arg('from')
  AND coalesce(o.breached_at, o.met_at) < sqlc.arg('to')
GROUP BY o.group_id, o.goal
ORDER BY o.group_id, o.goal;

-- name: CountPromisesReach :one
-- What leaving the desk's Promises out hides at the workspace, or at one hub: its SLA policies - at
-- a hub the hub's own - and the entries outside the trash with a goal armed, each counted once, at
-- a hub those in its collections.
SELECT
  (SELECT count(*) FROM sla_policy p
    WHERE p.tenant_id = current_tenant_id()
      AND (sqlc.narg('hub_id')::uuid IS NULL OR p.hub_id = sqlc.narg('hub_id')::uuid))::int AS policies,
  (SELECT count(DISTINCT s.item_id) FROM entry_sla s
    JOIN work_item wi ON wi.tenant_id = s.tenant_id AND wi.id = s.item_id
    WHERE s.tenant_id = current_tenant_id() AND wi.deleted_at IS NULL
      AND (sqlc.narg('hub_id')::uuid IS NULL OR wi.collection_id IN (
        SELECT c.id FROM container c
        WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid)))::int AS entries;

-- name: CountReplyTemplatesReach :one
-- What leaving the desk's Reply templates out hides at the workspace or at a hub: the workspace's
-- canned replies, as no hub has templates of its own.
SELECT count(*)::int AS templates FROM reply_template WHERE tenant_id = current_tenant_id();

-- name: CountSatisfactionReach :one
-- What leaving the desk's Satisfaction out hides at the workspace, or at one hub: the requesters'
-- ratings of entries outside the trash, at a hub those in its collections.
SELECT count(*)::int AS ratings FROM satisfaction_rating r
JOIN work_item wi ON wi.tenant_id = r.tenant_id AND wi.id = r.item_id
WHERE r.tenant_id = current_tenant_id() AND wi.deleted_at IS NULL
  AND (sqlc.narg('hub_id')::uuid IS NULL OR wi.collection_id IN (
    SELECT c.id FROM container c
    WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid));

-- name: CountPublicFormsReach :one
-- What leaving the desk's Public forms out hides at the workspace, or at one hub: the collections'
-- public forms, at a hub those of its collections.
SELECT count(*)::int AS forms FROM public_form f
WHERE f.tenant_id = current_tenant_id()
  AND (sqlc.narg('hub_id')::uuid IS NULL OR f.collection_id IN (
    SELECT c.id FROM container c
    WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid));

-- name: CountRequesterOrganisationsReach :one
-- What leaving the desk's Requester organisations out hides at the workspace or at a hub: the
-- workspace's organisations, as no hub has organisations of its own.
SELECT count(*)::int AS organisations FROM requester_organisation WHERE tenant_id = current_tenant_id();

-- name: CountApprovalsReach :one
-- What leaving Workflows' Approvals out hides at the workspace, or at one hub: the approvals of
-- entries outside the trash, and those among them still waiting, at a hub those in its
-- collections.
SELECT count(*)::int AS approvals,
       count(*) FILTER (WHERE a.state = 'PENDING')::int AS pending
FROM approval a
JOIN work_item wi ON wi.tenant_id = a.tenant_id AND wi.id = a.item_id AND wi.deleted_at IS NULL
WHERE a.tenant_id = current_tenant_id()
  AND (sqlc.narg('hub_id')::uuid IS NULL OR wi.collection_id IN (
    SELECT c.id FROM container c
    WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid));
