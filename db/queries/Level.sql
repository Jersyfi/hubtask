-- A workspace's levels (migration 0451, UC-WRK-47). Every statement runs inside the transaction
-- the unit of work opened, so row level security decides the tenant (rule 3).

-- name: ListLevels :many
-- Every level row of the workspace in rank order, byte by byte; at most thirty in use plus the
-- archived ones, which the use case pages.
SELECT id, tenant_id, hub_id, key, system, shape, name, plural_name, translations, icon, rank_key,
  children, standalone, nests, board, archived_at, created_at, updated_at, version
FROM level
WHERE tenant_id = current_tenant_id()
ORDER BY rank_key COLLATE "C", id;

-- name: FindLevel :one
SELECT id, tenant_id, hub_id, key, system, shape, name, plural_name, translations, icon, rank_key,
  children, standalone, nests, board, archived_at, created_at, updated_at, version
FROM level
WHERE tenant_id = current_tenant_id() AND key = sqlc.arg('key')::text;

-- name: LockWorkspaceVocabulary :exec
-- The vocabulary lock (specification "levels", data §4.1): a key unique across levels and entry
-- types and the bounds on levels are rules over rows no constraint holds, so every write of a
-- level or a type takes the workspace's row first.
SELECT 1 FROM tenant WHERE id = current_tenant_id() FOR UPDATE;

-- name: VocabularyKeyTaken :one
-- Whether a level or an entry type of the workspace holds the key, a hub's own included.
SELECT (EXISTS (SELECT 1 FROM level l WHERE l.tenant_id = current_tenant_id() AND l.key = sqlc.arg('key')::text)
     OR EXISTS (SELECT 1 FROM entry_type t WHERE t.tenant_id = current_tenant_id() AND t.key = sqlc.arg('key')::text)
)::boolean AS taken;

-- name: InsertLevel :exec
INSERT INTO level (
  id, tenant_id, hub_id, key, system, shape, name, plural_name, translations, icon, rank_key,
  children, standalone, nests, board, archived_at, created_at, updated_at, version
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.narg('hub_id')::uuid, sqlc.arg('key'), sqlc.arg('system'),
  sqlc.arg('shape'), normalize(sqlc.arg('name')::text, NFC), normalize(sqlc.arg('plural_name')::text, NFC),
  sqlc.arg('translations')::jsonb, sqlc.arg('icon'), sqlc.arg('rank_key'), sqlc.arg('children')::text[],
  sqlc.arg('standalone'), sqlc.arg('nests'), sqlc.arg('board'), sqlc.narg('archived_at'),
  sqlc.arg('created_at'), sqlc.arg('created_at'), 1
);

-- name: InsertSystemLevel :exec
-- A system row, written with the two others by a workspace's first level of its own in that
-- create's transaction; a row already there stays as it is.
INSERT INTO level (
  id, tenant_id, key, system, shape, name, icon, rank_key, children, standalone, board,
  created_at, updated_at, version
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.arg('key'), true, sqlc.arg('shape'), '', sqlc.arg('icon'),
  sqlc.arg('rank_key'), sqlc.arg('children')::text[], sqlc.arg('standalone'), sqlc.arg('board'),
  sqlc.arg('created_at'), sqlc.arg('created_at'), 1
)
ON CONFLICT (tenant_id, key) DO NOTHING;

-- name: UpdateLevel :execrows
-- The whole row as the application decided it, under the optimistic lock (api-guidelines.md §5).
-- The key, the shape, the hub and whether it is a system level never change.
UPDATE level SET
  name         = normalize(sqlc.arg('name')::text, NFC),
  plural_name  = normalize(sqlc.arg('plural_name')::text, NFC),
  translations = sqlc.arg('translations')::jsonb,
  icon         = sqlc.arg('icon'),
  rank_key     = sqlc.arg('rank_key'),
  children     = sqlc.arg('children')::text[],
  standalone   = sqlc.arg('standalone'),
  nests        = sqlc.arg('nests'),
  board        = sqlc.arg('board'),
  archived_at  = sqlc.narg('archived_at'),
  updated_at   = sqlc.arg('updated_at'),
  version      = version + 1
WHERE tenant_id = current_tenant_id() AND key = sqlc.arg('key')::text
  AND version = sqlc.arg('expected_version');

-- name: DeleteLevel :execrows
-- Only a level of the workspace's own that nothing names; LevelInUse answers why not first.
DELETE FROM level
WHERE tenant_id = current_tenant_id() AND key = sqlc.arg('key')::text AND NOT system;

-- name: LevelInUse :one
-- Whether an entry (trashed ones included), an entry type, a stored ladder or a saved view names
-- the level (levels.in_use). The key is bound, never spliced (rule 9).
SELECT (
  EXISTS (SELECT 1 FROM work_item wi WHERE wi.tenant_id = current_tenant_id() AND wi.level = sqlc.arg('key')::text)
  OR EXISTS (SELECT 1 FROM entry_type t WHERE t.tenant_id = current_tenant_id() AND t.level_key = sqlc.arg('key')::text)
  OR EXISTS (SELECT 1 FROM tenant tn WHERE tn.id = current_tenant_id()
               AND tn.settings #> '{structure,settings,levels}' @> jsonb_build_array(jsonb_build_object('key', sqlc.arg('key')::text)))
  OR EXISTS (SELECT 1 FROM container c WHERE c.tenant_id = current_tenant_id()
               AND c.policies #> '{structure,settings,levels}' @> jsonb_build_array(jsonb_build_object('key', sqlc.arg('key')::text)))
  OR EXISTS (SELECT 1 FROM structure_preset p WHERE p.tenant_id = current_tenant_id()
               AND p.settings #> '{levels}' @> jsonb_build_array(jsonb_build_object('key', sqlc.arg('key')::text)))
  OR EXISTS (SELECT 1 FROM saved_view v WHERE v.tenant_id = current_tenant_id()
               AND (jsonb_path_exists(v.query, 'lax $.** ? (@.field == "level" && (@.value == $k || @.values[*] == $k))', jsonb_build_object('k', sqlc.arg('key')::text), true)
                    OR jsonb_path_exists(v.grouping, 'lax $.** ? (@ == $f)', jsonb_build_object('f', 'ancestor.' || sqlc.arg('key')::text), true)))
)::boolean AS in_use;

-- name: LevelInLadder :one
-- Whether a stored ladder names the level (levels.in_ladder): the workspace's structure, a
-- container's and a preset's.
SELECT (
  EXISTS (SELECT 1 FROM tenant tn WHERE tn.id = current_tenant_id()
            AND tn.settings #> '{structure,settings,levels}' @> jsonb_build_array(jsonb_build_object('key', sqlc.arg('key')::text)))
  OR EXISTS (SELECT 1 FROM container c WHERE c.tenant_id = current_tenant_id()
            AND c.policies #> '{structure,settings,levels}' @> jsonb_build_array(jsonb_build_object('key', sqlc.arg('key')::text)))
  OR EXISTS (SELECT 1 FROM structure_preset p WHERE p.tenant_id = current_tenant_id()
            AND p.settings #> '{levels}' @> jsonb_build_array(jsonb_build_object('key', sqlc.arg('key')::text)))
)::boolean AS in_ladder;

-- name: LevelOfHubInCollection :one
-- Whether an entry of the collection, trashed ones included, or the collection's own ladder names
-- a level of the hub's own: a collection moving out of the hub would take a level the other hub
-- does not have (levels.hub_bound).
SELECT (
  EXISTS (SELECT 1 FROM work_item wi
           JOIN level l ON l.tenant_id = wi.tenant_id AND l.key = wi.level
          WHERE wi.tenant_id = current_tenant_id() AND wi.collection_id = sqlc.arg('collection_id')::uuid
            AND l.hub_id = sqlc.arg('hub_id')::uuid)
  OR EXISTS (SELECT 1 FROM container c
           CROSS JOIN LATERAL jsonb_array_elements(
             CASE WHEN jsonb_typeof(c.policies #> '{structure,settings,levels}') = 'array'
                  THEN c.policies #> '{structure,settings,levels}' ELSE '[]'::jsonb END) AS rung
           JOIN level l ON l.tenant_id = c.tenant_id AND l.key = rung ->> 'key'
          WHERE c.tenant_id = current_tenant_id() AND c.id = sqlc.arg('collection_id')::uuid
            AND l.hub_id = sqlc.arg('hub_id')::uuid)
)::boolean AS bound;

-- name: ListLadders :many
-- Every stored ladder of the workspace - its structure's, each container's and each preset's - for
-- the check of a change of rank (previewLevelChange), with the container that holds it, so the
-- preview counts only the ladders of places its caller reads. Bound by the workspace's containers.
SELECT (tn.settings #> '{structure,settings,levels}')::jsonb AS ladder,
       NULL::uuid AS container_id, NULL::uuid AS parent_id, ''::text AS container_type
FROM tenant tn
WHERE tn.id = current_tenant_id() AND jsonb_typeof(tn.settings #> '{structure,settings,levels}') = 'array'
UNION ALL
SELECT (c.policies #> '{structure,settings,levels}')::jsonb, c.id, c.parent_id, c.type::text
FROM container c
WHERE c.tenant_id = current_tenant_id() AND jsonb_typeof(c.policies #> '{structure,settings,levels}') = 'array'
UNION ALL
SELECT (p.settings #> '{levels}')::jsonb, NULL::uuid, NULL::uuid, ''::text
FROM structure_preset p
WHERE p.tenant_id = current_tenant_id() AND jsonb_typeof(p.settings #> '{levels}') = 'array';

-- name: CountPartsBrokenByRank :many
-- How many living entries, per collection and its hub, have a parent in another place on a pair
-- of levels a change of rank inverts (levels.rank_breaks_parents), so the use case counts only the
-- collections the caller may read. Each pair is bound as `type:level>type:level`, the child's
-- first, an empty level being the shape's system level; never spliced (rule 9).
SELECT c.collection_id, col.parent_id AS hub_id, count(*)::integer AS broken
FROM work_item c
JOIN work_item p ON p.tenant_id = c.tenant_id AND p.id = c.part_of_id
JOIN container col ON col.tenant_id = c.tenant_id AND col.id = c.collection_id
WHERE c.tenant_id = current_tenant_id() AND c.part_of_id IS NOT NULL AND c.deleted_at IS NULL
  AND (c.type::text || ':' || coalesce(c.level, '') || '>' || p.type::text || ':' || coalesce(p.level, ''))
      = ANY(sqlc.arg('pairs')::text[])
GROUP BY c.collection_id, col.parent_id;

-- name: CountOwnLevelReach :one
-- What leaving own levels out hides at the workspace, or at one hub: the own levels there that are
-- not archived - at a hub, the hub's own - and the entries outside the trash at an own level in
-- force there, the workspace's or, at a hub, the hub's, in the hub's collections.
WITH own AS MATERIALIZED (
  SELECT l.key, l.hub_id, l.archived_at FROM level l
  WHERE l.tenant_id = current_tenant_id() AND NOT l.system
    AND (sqlc.narg('hub_id')::uuid IS NULL OR l.hub_id IS NULL OR l.hub_id = sqlc.narg('hub_id')::uuid)
)
SELECT
  (SELECT count(*) FROM own o
    WHERE o.archived_at IS NULL
      AND (sqlc.narg('hub_id')::uuid IS NULL OR o.hub_id = sqlc.narg('hub_id')::uuid))::int AS levels,
  (SELECT count(*) FROM work_item wi
    WHERE wi.tenant_id = current_tenant_id() AND wi.level IN (SELECT o.key FROM own o)
      AND wi.deleted_at IS NULL
      AND (sqlc.narg('hub_id')::uuid IS NULL OR wi.collection_id IN (
        SELECT c.id FROM container c
        WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.narg('hub_id')::uuid)))::int AS entries;
