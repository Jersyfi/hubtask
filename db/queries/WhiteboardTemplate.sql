-- A workspace's own whiteboard templates (UC-CNV-12, migration 0468). Every statement names the
-- tenant; which of them the caller may run is the use case's question (rule 2).

-- name: CountWhiteboardTemplates :one
-- The living templates, counted before an insert. Two creates at once may pass the count
-- together; a 201st template harms nothing, so no lock is taken.
SELECT count(*) FROM whiteboard_template WHERE tenant_id = current_tenant_id() AND deleted_at IS NULL;

-- name: InsertWhiteboardTemplate :exec
INSERT INTO whiteboard_template (id, tenant_id, name, description, scene, created_by, created_at, updated_by, updated_at)
VALUES (sqlc.arg('id'), current_tenant_id(), sqlc.arg('name'), sqlc.arg('description'), sqlc.arg('scene'),
        sqlc.arg('created_by'), sqlc.arg('created_at'), sqlc.arg('created_by'), sqlc.arg('created_at'));

-- name: FindWhiteboardTemplate :one
SELECT * FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL;

-- name: FindWhiteboardTemplateForUpdate :one
SELECT * FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid AND deleted_at IS NULL
FOR UPDATE;

-- name: ListWhiteboardTemplates :many
-- One page by name in the people's order (hubtask_name, i18n-l10n.md §5), then id; the cursor
-- names the last row's (lower(name), id) as the database lowers it, so that the cursor and the
-- order never disagree. At most 200 rows a workspace, so the sort needs no index of its own.
SELECT id, name, lower(name)::text AS sort_name, description, jsonb_array_length(scene)::int AS element_count,
       created_by, created_at, updated_by, updated_at, version
FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND deleted_at IS NULL
  AND (sqlc.narg('after_name')::text IS NULL
       OR (lower(name) COLLATE hubtask_name, id)
          > (sqlc.narg('after_name')::text COLLATE hubtask_name, sqlc.narg('after_id')::uuid))
ORDER BY lower(name) COLLATE hubtask_name, id
LIMIT sqlc.arg('size');

-- name: UpdateWhiteboardTemplate :execrows
UPDATE whiteboard_template SET name = sqlc.arg('name'), description = sqlc.arg('description'),
  updated_by = sqlc.arg('updated_by'), updated_at = sqlc.arg('updated_at'), version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid
  AND version = sqlc.arg('expected_version') AND deleted_at IS NULL;

-- name: SetWhiteboardTemplateDeleted :execrows
UPDATE whiteboard_template SET deleted_at = sqlc.arg('deleted_at'), version = version + 1
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid
  AND version = sqlc.arg('expected_version') AND deleted_at IS NULL;

-- name: RemoveWhiteboardTemplate :execrows
DELETE FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND id = sqlc.arg('id')::uuid
  AND version = sqlc.arg('expected_version') AND deleted_at IS NULL;

-- name: DeletedWhiteboardTemplates :many
SELECT id FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND deleted_at IS NOT NULL AND id > sqlc.arg('after')::uuid
ORDER BY id LIMIT sqlc.arg('batch');

-- name: RemoveDeletedWhiteboardTemplates :many
DELETE FROM whiteboard_template
WHERE tenant_id = current_tenant_id() AND deleted_at IS NOT NULL AND id = ANY(sqlc.arg('ids')::uuid[])
RETURNING id;

-- name: AttachWhiteboardTemplateMedia :exec
INSERT INTO whiteboard_template_media (tenant_id, template_id, media_id)
VALUES (current_tenant_id(), sqlc.arg('template_id'), sqlc.arg('media_id'))
ON CONFLICT DO NOTHING;

-- name: WhiteboardTemplateMedia :many
SELECT media_id FROM whiteboard_template_media
WHERE tenant_id = current_tenant_id() AND template_id = sqlc.arg('template_id')::uuid;
