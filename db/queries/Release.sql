-- Releases and their entries (migration 0279, M2, PLN-08).

-- name: InsertRelease :exec
INSERT INTO release (id, tenant_id, hub_id, name, description, release_on, state, created_at,
  created_by, updated_at, version)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.arg('hub_id'),
  normalize(sqlc.arg('name')::text, NFC), normalize(sqlc.arg('description')::text, NFC),
  sqlc.arg('release_on'), 'PLANNED', sqlc.arg('created_at'), sqlc.narg('created_by'),
  sqlc.arg('created_at'), 1);

-- name: UpdateRelease :execrows
-- Every field a person or a release changes, held to the version the caller read.
UPDATE release SET
  name = normalize(sqlc.arg('name')::text, NFC),
  description = normalize(sqlc.arg('description')::text, NFC),
  release_on = sqlc.arg('release_on'), state = sqlc.arg('state'),
  released_at = sqlc.narg('released_at'), notes_page_id = sqlc.narg('notes_page_id'),
  updated_at = sqlc.arg('updated_at'), version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL
  AND version = sqlc.arg('expected_version')::int;

-- name: FindRelease :one
SELECT id, hub_id, name, description, release_on, state, released_at, notes_page_id, created_at,
  created_by, updated_at, version
FROM release
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL;

-- name: FindTrashedRelease :one
-- A release in the trash, read for its restore.
SELECT id, hub_id, name, description, release_on, state, released_at, notes_page_id, created_at,
  created_by, updated_at, version
FROM release
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NOT NULL;

-- name: LockRelease :one
-- A release read under its row lock, so that a change of its entries or state waits for a publish
-- or delete running meanwhile and then sees what it left.
SELECT id, hub_id, name, description, release_on, state, released_at, notes_page_id, created_at,
  created_by, updated_at, version
FROM release
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL
FOR UPDATE;

-- name: ListReleases :many
-- A hub's releases, the latest day first, of one state or all, bounded.
SELECT id, hub_id, name, description, release_on, state, released_at, notes_page_id, created_at,
  created_by, updated_at, version
FROM release
WHERE tenant_id = current_tenant_id() AND hub_id = sqlc.arg('hub_id')::uuid AND deleted_at IS NULL
  AND (sqlc.arg('state')::text = '' OR state = sqlc.arg('state')::text)
ORDER BY release_on DESC, id
LIMIT sqlc.arg('max')::int;

-- name: TrashRelease :execrows
-- Puts a planned release in the trash; a released one is the hub's record and stays.
UPDATE release SET deleted_at = sqlc.arg('at'), updated_at = sqlc.arg('at'), version = version + 1,
  deleted_by_type = NULLIF(sqlc.arg('by_type')::text, ''), deleted_by_id = sqlc.narg('by')::uuid
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL
  AND state = 'PLANNED';

-- name: RemoveAllReleaseEntries :exec
-- A trashed release holds no entry, so each is free to join another release at once and a restore
-- brings the release back without them.
DELETE FROM release_entry
WHERE tenant_id = current_tenant_id() AND release_id = sqlc.arg('release_id')::uuid;

-- name: RestoreRelease :execrows
UPDATE release SET deleted_at = NULL, updated_at = sqlc.arg('at'), version = version + 1,
  deleted_by_type = NULL, deleted_by_id = NULL
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NOT NULL;

-- name: ListReleaseEntries :many
-- A release's entries with what its notes and a reader's view need: the title, the type's name,
-- the completion and where the entry lives; a trashed entry is left out.
SELECT re.entry_id, re.added_at, wi.title, wi.is_completed, wi.collection_id, c.parent_id AS hub_id,
  coalesce(et.name, '')::text AS type_name
FROM release_entry re
JOIN work_item wi ON wi.tenant_id = re.tenant_id AND wi.id = re.entry_id
JOIN container c ON c.tenant_id = wi.tenant_id AND c.id = wi.collection_id
LEFT JOIN entry_type et ON et.tenant_id = wi.tenant_id AND et.key = wi.entry_type
WHERE re.tenant_id = current_tenant_id() AND re.release_id = sqlc.arg('release_id')::uuid
  AND wi.deleted_at IS NULL
ORDER BY re.added_at, re.entry_id
LIMIT sqlc.arg('max')::int;

-- name: ListReleaseMemberStates :many
-- The entries of several releases, each done or open with where it lives, for the counts a list of
-- releases shows its reader; a trashed entry is left out.
SELECT re.release_id, re.entry_id, wi.is_completed, wi.collection_id, c.parent_id AS hub_id
FROM release_entry re
JOIN work_item wi ON wi.tenant_id = re.tenant_id AND wi.id = re.entry_id
JOIN container c ON c.tenant_id = wi.tenant_id AND c.id = wi.collection_id
WHERE re.tenant_id = current_tenant_id() AND re.release_id = ANY(sqlc.arg('release_ids')::uuid[])
  AND wi.deleted_at IS NULL
ORDER BY re.release_id, re.entry_id
LIMIT sqlc.arg('max')::int;

-- name: CountReleaseEntries :one
SELECT count(*)::int FROM release_entry
WHERE tenant_id = current_tenant_id() AND release_id = sqlc.arg('release_id')::uuid;

-- name: ListEntryReleases :many
-- Which release each of the entries is in.
SELECT entry_id, release_id
FROM release_entry
WHERE tenant_id = current_tenant_id() AND entry_id = ANY(sqlc.arg('entry_ids')::uuid[]);

-- name: AddReleaseEntry :exec
INSERT INTO release_entry (tenant_id, release_id, entry_id, added_at)
VALUES (current_tenant_id(), sqlc.arg('release_id'), sqlc.arg('entry_id'), sqlc.arg('added_at'))
ON CONFLICT (tenant_id, release_id, entry_id) DO NOTHING;

-- name: RemoveReleaseEntry :execrows
DELETE FROM release_entry
WHERE tenant_id = current_tenant_id() AND release_id = sqlc.arg('release_id')::uuid
  AND entry_id = sqlc.arg('entry_id')::uuid;

-- name: CountReleasesReach :one
-- What leaving Releases out hides at the workspace, or at one hub: its releases, and the entries
-- outside the trash in them.
SELECT
  (SELECT count(*) FROM release r
    WHERE r.tenant_id = current_tenant_id() AND r.deleted_at IS NULL
      AND (sqlc.narg('hub_id')::uuid IS NULL OR r.hub_id = sqlc.narg('hub_id')::uuid))::int AS releases,
  (SELECT count(*) FROM release_entry e
    JOIN release r ON r.tenant_id = e.tenant_id AND r.id = e.release_id
    JOIN work_item wi ON wi.tenant_id = e.tenant_id AND wi.id = e.entry_id
    WHERE e.tenant_id = current_tenant_id() AND wi.deleted_at IS NULL
      AND (sqlc.narg('hub_id')::uuid IS NULL OR r.hub_id = sqlc.narg('hub_id')::uuid))::int AS entries;
