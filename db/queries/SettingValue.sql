-- The settings catalogue's one storage shape (migration 0215): a workspace's, a hub's, a
-- collection's and a person's entries, read for the places a resolution walks through.

-- name: ListSettingValues :many
-- Every entry under a key prefix at the given places, `levels[i]` pairing with `scopes[i]`.
SELECT sv.level, sv.scope_id, sv.key, sv.value, sv.hold, sv.allowed, sv.set_by, sv.updated_at
FROM setting_value sv
WHERE (sv.level, sv.scope_id) IN (
    SELECT unnest(sqlc.arg('levels')::text[]), unnest(sqlc.arg('scopes')::uuid[])
  )
  AND sv.key LIKE sqlc.arg('prefix')::text || '%'
ORDER BY sv.key;

-- name: UpsertSettingValue :exec
INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, allowed, set_by, updated_at)
VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.arg('level'), sqlc.arg('scope_id'), sqlc.arg('key'),
  sqlc.narg('value'), sqlc.arg('hold'), sqlc.narg('allowed'), sqlc.narg('set_by'), sqlc.arg('updated_at')
)
ON CONFLICT (tenant_id, level, scope_id, key) DO UPDATE
  SET value = excluded.value, hold = excluded.hold, allowed = excluded.allowed,
      set_by = excluded.set_by, updated_at = excluded.updated_at;

-- name: ListHubsWithoutSetting :many
-- Every hub of the workspace that stores nothing under the key - archived and trashed hubs too,
-- or restoring one would change what it has.
SELECT c.id
FROM container c
WHERE c.tenant_id = current_tenant_id() AND c.type = 'HUB'
  AND NOT EXISTS (
    SELECT 1 FROM setting_value held
    WHERE held.tenant_id = current_tenant_id() AND held.level = 'HUB' AND held.scope_id = c.id
      AND held.key = sqlc.arg('key')::text
  )
ORDER BY c.id;

-- name: CountHubsUsingModules :many
-- Per key, how many of the workspace's live hubs store true, how many false, and how many hubs
-- there are; the caller resolves a hub storing nothing through the levels above. Archived and
-- trashed hubs use nothing. The stored rows are narrowed to the keys before they meet the hubs:
-- a hub's options outnumber its switches, and hubs times keys is never built.
SELECT k.key::text AS key,
  coalesce(s.stored_on, 0)::bigint AS stored_on,
  coalesce(s.stored_off, 0)::bigint AS stored_off,
  (SELECT count(*) FROM container h
    WHERE h.tenant_id = current_tenant_id() AND h.type = 'HUB'
      AND h.deleted_at IS NULL AND h.archived_at IS NULL)::bigint AS hubs
FROM unnest(sqlc.arg('keys')::text[]) AS k(key)
LEFT JOIN (
  SELECT sv.key,
    count(*) FILTER (WHERE sv.value = 'true'::jsonb) AS stored_on,
    count(*) FILTER (WHERE sv.value = 'false'::jsonb) AS stored_off
  FROM setting_value sv
  JOIN container c ON c.id = sv.scope_id
  WHERE sv.tenant_id = current_tenant_id() AND sv.level = 'HUB' AND sv.key = ANY(sqlc.arg('keys')::text[])
    AND c.tenant_id = current_tenant_id() AND c.type = 'HUB'
    AND c.deleted_at IS NULL AND c.archived_at IS NULL
  GROUP BY sv.key
) s ON s.key = k.key
ORDER BY k.key;

-- name: ListCollectionsStoringSetting :many
-- The workspace's live collections that store the value as their own under the key; a trashed or
-- archived collection is left out.
SELECT c.id
FROM setting_value sv
JOIN container c ON c.id = sv.scope_id
WHERE sv.tenant_id = current_tenant_id() AND sv.level = 'COLLECTION' AND sv.key = sqlc.arg('key')::text
  AND sv.value = to_jsonb(sqlc.arg('value')::text)
  AND c.tenant_id = current_tenant_id() AND c.type = 'COLLECTION'
  AND c.deleted_at IS NULL AND c.archived_at IS NULL
ORDER BY c.id;

-- name: PinHubSettingValues :many
-- A value written at each hub named that stores none under the key, `ids[i]` being the new row's
-- id for `hubs[i]`, answering the hubs written: a module's flag, or an option's ON or OFF. A hub
-- that stores on under one of `on_where` gets true whatever `value` says. The join keeps the write
-- to the workspace's own hubs whatever is named; the conflict target is the workspace's own row,
-- and DO NOTHING leaves it as it is.
INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, hold, updated_at)
SELECT pin.id, current_tenant_id(), 'HUB', c.id, sqlc.arg('key')::text,
  CASE WHEN EXISTS (
    SELECT 1 FROM setting_value held
    WHERE held.tenant_id = current_tenant_id() AND held.level = 'HUB' AND held.scope_id = c.id
      AND held.key = ANY(sqlc.arg('on_where')::text[]) AND held.value = 'true'::jsonb
  ) THEN 'true'::jsonb ELSE sqlc.arg('value')::jsonb END,
  'SET', sqlc.arg('updated_at')
FROM (
  SELECT unnest(sqlc.arg('ids')::uuid[]) AS id, unnest(sqlc.arg('hubs')::uuid[]) AS hub_id
) pin
JOIN container c ON c.id = pin.hub_id
WHERE c.tenant_id = current_tenant_id() AND c.type = 'HUB'
ON CONFLICT (tenant_id, level, scope_id, key) DO NOTHING
RETURNING scope_id;

-- name: DeleteSettingValue :execrows
DELETE FROM setting_value
WHERE level = sqlc.arg('level') AND scope_id = sqlc.arg('scope_id') AND key = sqlc.arg('key');

-- name: InstanceSettingsUnder :many
-- The installation's entries under a key prefix: instance_setting has no row level security, and
-- every workspace reads the installation's level.
SELECT key, value, lock_origin FROM instance_setting
WHERE key LIKE sqlc.arg('prefix')::text || '%'
ORDER BY key;

-- name: PlanSettingsOfWorkspaceUnder :many
-- The transaction's own workspace's plan's entries under a key prefix, empty where it is on none.
SELECT ps.key, ps.value, ps.locked
FROM tenant t
JOIN plan_setting ps ON ps.plan_id = t.plan_id
WHERE t.id = current_tenant_id() AND t.deleted_at IS NULL AND ps.key LIKE sqlc.arg('prefix')::text || '%'
ORDER BY ps.key;
