-- The tenant is never a parameter here: it comes from the transaction's own context through
-- current_tenant_id(), which is the same value row level security compares against. A row can
-- therefore not be written into the wrong tenant even by a caller that wanted to, and a read
-- cannot reach one belonging to somebody else.

-- name: FindContainer :one
-- Trashed and archived containers are returned rather than filtered out. The repository reports
-- what is stored and judges none of it: whether a container may take children is a question the
-- domain answers, and a query that hid a trashed parent would turn "it is in the trash" into
-- "it does not exist" (I-C2, I-C3).
--
-- One key of `policies` is read out, not the column: the completion policy has a reader and the
-- keys without a use case do not, and selecting a value nothing consumes is a promise nothing keeps.
-- `->>` yields NULL for a collection that has never been configured, and coalesce turns that into the
-- empty string - which the domain reads as the default. Coalescing here rather than mapping a nil
-- pointer in the adapter keeps the generated field a plain string, and "unset" one concept instead of
-- two.
--
-- The auto_assign key of the same document lives in its own row (see Assignment.sql), and the
-- second LEFT JOIN is how it travels with the container: NULL columns for a container without a
-- policy, which the adapter reads as the key being absent. The join lands on migration 0011's unique
-- index, so it costs an index lookup - the same price as the parent join beside it.
--
-- The hub's own archive stamp travels with the row as `parent_archived_at`, which is invariant I-C3's
-- second half: a collection in an archived hub is read-only without being archived itself. Read here
-- rather than stored on the collection, so that archiving a hub writes one row and unarchiving it
-- restores exactly what it covered - a collection archived in its own right stays archived. The join
-- is a primary key lookup, and it is NULL for a hub, which sits under nothing.
SELECT
  c.id, c.tenant_id, c.type, c.parent_id, c.name, c.description, c.icon, c.color_token, c.order_key,
  coalesce(c.policies->>'completion_policy', '')::text AS completion_policy,
  coalesce(c.policies->'structure', '{}'::jsonb)::text AS structure,
  aap.strategy AS auto_assign_strategy,
  aap.candidates AS auto_assign_candidates,
  aap.enabled AS auto_assign_enabled,
  c.archived_at, parent.archived_at AS parent_archived_at,
  c.deleted_at, c.trash_batch_id, c.created_by, c.created_at, c.updated_at, c.version,
  c.private, c.handle, c.key_prefix
FROM container c
LEFT JOIN container parent ON parent.id = c.parent_id
LEFT JOIN auto_assign_policy aap ON aap.scope_type = 'COLLECTION' AND aap.scope_id = c.id
WHERE c.id = $1;

-- name: LastContainerOrderKey :one
-- The highest rank directly under a parent, or no row when the level is empty. A NULL parent is
-- the hub level, which is why the comparison is IS NOT DISTINCT FROM rather than `=`: `NULL = NULL`
-- is unknown, and the hubs would come back as no rows at all.
--
-- Trashed containers count. Their rank is still occupied - a restore has to land where it was.
--
-- COLLATE "C" for the reason migration 0007 gives: a rank key is a fractional index that rests on
-- byte order, and under a linguistic collation "Zz" would sort above "a0".
SELECT order_key
FROM container
WHERE parent_id IS NOT DISTINCT FROM sqlc.narg('parent_id')::uuid
ORDER BY order_key COLLATE "C" DESC
LIMIT 1;

-- name: InsertContainer :one
-- The name arrives in Unicode normal form C - the constructor brings it there, behind the
-- Normalizer port, and the description with it (i18n-l10n.md §5): "Übersicht" typed with
-- a combining diaeresis and the same word composed are one name to a person, and the unique
-- index has to see them as one name too. normalize() stays here and on the update as the row's
-- own guarantee for a writer that reaches it without the constructor; it is idempotent, so the
-- two cannot disagree.
INSERT INTO container (
  id, tenant_id, type, parent_id, name, description, icon, color_token, order_key,
  created_by, created_at, updated_at, version, private, policies
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.arg('type'), sqlc.narg('parent_id'),
  normalize(sqlc.arg('name')::text, NFC),
  sqlc.narg('description'), sqlc.narg('icon'), sqlc.narg('color_token'), sqlc.arg('order_key'),
  sqlc.arg('created_by'), sqlc.arg('created_at'), sqlc.arg('created_at'), 1,
  sqlc.arg('private')::boolean,
  -- A new container's own structure layer, and a collection's own completion beside it, where its
  -- creator chose a preset: written with the row, so the container starts at version 1 like any
  -- other. Bound as parameters (rule 9).
  CASE WHEN sqlc.arg('completion_policy')::text = '' THEN
    jsonb_build_object('structure', sqlc.arg('structure')::jsonb)
  ELSE
    jsonb_build_object('structure', sqlc.arg('structure')::jsonb,
                       'completion_policy', sqlc.arg('completion_policy')::text)
  END
)
-- The handle and the key prefix the store gave a collection (migrations 0204, 0363), so the create
-- answers them.
RETURNING handle, key_prefix;

-- name: ListContainers :many
-- One level of the container tree, in its manual order: the hubs when no parent is named, that
-- hub's collections when one is. IS NOT DISTINCT FROM is what makes the absent parent mean the hub
-- level rather than "no filter" - `parent_id = NULL` is unknown, and the hubs would come back as no
-- rows at all.
--
-- The type filter composes with it rather than replacing it, which means the two impossible
-- combinations return an empty page: a collection always has a parent, and a hub never does. That is
-- the filters agreeing, not a special case worth coding.
--
-- Trashed rows are never here - the trash is its own view. Archived ones are, when the caller
-- asks: an archived collection is still a collection, and hiding it would make it unreachable. The
-- filter reads the row's own stamp rather than the effective one on purpose - a collection is not
-- hidden from the level because the hub above it was archived, since the client asking for that hub's
-- collections has just been told the hub is archived.
--
-- The keyset is (order_key, id) rather than an offset, so a page boundary survives a concurrent
-- insert (api-guidelines.md §4). `id` is the tiebreak the guidelines require, and it is what makes
-- the boundary unambiguous should two siblings ever share a rank.
--
-- COLLATE "C" on both the comparison and the order, for the reason migration 0007 gives: a rank key
-- is a fractional index whose scheme rests on byte order, and a database created en_US.utf8 on glibc
-- would order it differently from the domain that produced it.
--
-- One row more than the page size is read, and the caller reports has_more from it: asking whether
-- there is a next page is otherwise a second query, and a COUNT over the level is the expensive
-- thing this endpoint exists to avoid.
SELECT
  c.id, c.tenant_id, c.type, c.parent_id, c.name, c.description, c.icon, c.color_token, c.order_key,
  coalesce(c.policies->>'completion_policy', '')::text AS completion_policy,
  coalesce(c.policies->'structure', '{}'::jsonb)::text AS structure,
  aap.strategy AS auto_assign_strategy,
  aap.candidates AS auto_assign_candidates,
  aap.enabled AS auto_assign_enabled,
  c.archived_at, parent.archived_at AS parent_archived_at,
  c.deleted_at, c.trash_batch_id, c.created_by, c.created_at, c.updated_at, c.version,
  c.private, c.handle, c.key_prefix
FROM container c
LEFT JOIN container parent ON parent.id = c.parent_id
LEFT JOIN auto_assign_policy aap ON aap.scope_type = 'COLLECTION' AND aap.scope_id = c.id
WHERE c.parent_id IS NOT DISTINCT FROM sqlc.narg('parent_id')::uuid
  AND c.deleted_at IS NULL
  AND (sqlc.narg('type')::container_type IS NULL OR c.type = sqlc.narg('type')::container_type)
  AND (sqlc.arg('include_archived')::boolean OR c.archived_at IS NULL)
  AND (
    sqlc.narg('cursor_order_key')::text IS NULL
    OR (c.order_key COLLATE "C", c.id)
       > (sqlc.narg('cursor_order_key')::text COLLATE "C", sqlc.narg('cursor_id')::uuid)
  )
ORDER BY c.order_key COLLATE "C", c.id
LIMIT sqlc.arg('page_size');

-- name: ListHubCollections :many
-- The collections a hub's figure counts (UC-WRK-29), for a page of hubs in one statement: neither
-- trashed nor archived - what the tree shows under each - and at most `per_hub` of each, in its
-- manual order, so that a hub of very many collections costs one bounded read and the caller can
-- tell from one more row that it holds more than it counts. The same columns as ListContainers,
-- because each one's structure is resolved from them.
WITH ranked AS (
  SELECT c.id,
         row_number() OVER (PARTITION BY c.parent_id ORDER BY c.order_key COLLATE "C", c.id) AS place
    FROM container c
   WHERE c.parent_id = ANY (sqlc.arg('hub_ids')::uuid[])
     AND c.type = 'COLLECTION' AND c.deleted_at IS NULL AND c.archived_at IS NULL
)
SELECT
  c.id, c.tenant_id, c.type, c.parent_id, c.name, c.description, c.icon, c.color_token, c.order_key,
  coalesce(c.policies->>'completion_policy', '')::text AS completion_policy,
  coalesce(c.policies->'structure', '{}'::jsonb)::text AS structure,
  aap.strategy AS auto_assign_strategy,
  aap.candidates AS auto_assign_candidates,
  aap.enabled AS auto_assign_enabled,
  c.archived_at, parent.archived_at AS parent_archived_at,
  c.deleted_at, c.trash_batch_id, c.created_by, c.created_at, c.updated_at, c.version,
  c.private, c.handle, c.key_prefix
FROM ranked r
JOIN container c ON c.id = r.id
LEFT JOIN container parent ON parent.id = c.parent_id
LEFT JOIN auto_assign_policy aap ON aap.scope_type = 'COLLECTION' AND aap.scope_id = c.id
WHERE r.place <= sqlc.arg('per_hub')::int
ORDER BY c.parent_id, c.order_key COLLATE "C", c.id;

-- name: ListCollectionsInOrder :many
-- Every collection a conversion could land in, across the hubs, in the order a person reads the
-- tree: the hubs' manual order, then each hub's collections in theirs. Trashed ones are never here,
-- archived ones only when asked (a workspace summary over archived entries), and neither is a
-- collection under an archived hub otherwise - it is archived too (I-C3), and a create there is
-- refused. A private hub's collections only when the caller asks for them: the
-- shared set a model chooses from leaves them out, a person's own picker keeps them and has them
-- narrowed to what that person may create in.
--
-- The keyset is the whole sort, (hub's rank, hub, rank, id), in byte order for the reason
-- ListContainers gives. It is a filter, not a permission: who may create where is the application
-- layer's to decide.
SELECT
  c.id, c.tenant_id, c.type, c.parent_id, c.name, c.description, c.icon, c.color_token, c.order_key,
  coalesce(c.policies->>'completion_policy', '')::text AS completion_policy,
  aap.strategy AS auto_assign_strategy,
  aap.candidates AS auto_assign_candidates,
  aap.enabled AS auto_assign_enabled,
  c.archived_at, hub.archived_at AS parent_archived_at,
  c.deleted_at, c.trash_batch_id, c.created_by, c.created_at, c.updated_at, c.version,
  c.private, c.handle, c.key_prefix,
  hub.name AS hub_name, hub.order_key AS hub_order_key, hub.private AS hub_private
FROM container c
JOIN container hub ON hub.id = c.parent_id
LEFT JOIN auto_assign_policy aap ON aap.scope_type = 'COLLECTION' AND aap.scope_id = c.id
WHERE c.type = 'COLLECTION'
  AND c.deleted_at IS NULL AND hub.deleted_at IS NULL
  AND (sqlc.arg('include_archived')::boolean OR (c.archived_at IS NULL AND hub.archived_at IS NULL))
  AND (sqlc.arg('include_private')::boolean OR NOT hub.private)
  AND (
    sqlc.narg('cursor_hub_order_key')::text IS NULL
    OR (hub.order_key COLLATE "C", hub.id, c.order_key COLLATE "C", c.id)
       > (sqlc.narg('cursor_hub_order_key')::text COLLATE "C", sqlc.narg('cursor_hub_id')::uuid,
          sqlc.narg('cursor_order_key')::text COLLATE "C", sqlc.narg('cursor_id')::uuid)
  )
ORDER BY hub.order_key COLLATE "C", hub.id, c.order_key COLLATE "C", c.id
LIMIT sqlc.arg('page_size');

-- name: SetContainerAttributes :execrows
-- A container's own descriptive fields: what RenameContainer may change.
--
-- Every column is written on every call, not only the ones that moved. The application has already
-- decided what the row should say - it read the container, applied the update and refused what the
-- lifecycle does not allow - so this writes that decision whole. `description = COALESCE($1,
-- description)` would additionally make clearing a description unexpressible.
--
-- The name is normalised here for the reason InsertContainer normalises it: the unique index has to
-- see two spellings of the same word as one name, and the domain may not import a Unicode library
-- (ADR-0001). A rename into a name already taken at this level therefore fails on `container_name_uq`
-- exactly as an insert does, which is what keeps one answer for one condition.
--
-- Optimistic locking in the WHERE clause, as everywhere: the update matches nothing when somebody
-- else has moved the row on, and the caller learns that rather than overwriting them
-- (api-guidelines.md §5).
UPDATE container SET
  name        = normalize(sqlc.arg('name')::text, NFC),
  description = sqlc.narg('description'),
  icon        = sqlc.narg('icon'),
  color_token = sqlc.narg('color_token'),
  -- A collection's key prefix; one another collection holds is refused by 0363's trigger as a
  -- unique violation on container_key_prefix_uq.
  key_prefix  = sqlc.narg('key_prefix'),
  updated_at  = sqlc.arg('updated_at'),
  version     = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: SetContainerPolicies :execrows
-- One key of the policies document, set in place.
--
-- `jsonb_set` rather than replacing the column, because the column holds other keys and this use
-- case owns one of them. Overwriting the whole document would silently discard the container's
-- structure layer (Settings.sql) - a data loss nobody would see until the collection lost its shape.
--
-- The value is a parameter of the jsonb constructor rather than concatenated text: `to_jsonb` on a
-- bound parameter is what keeps this a parameterised statement, which rule 9 requires of every query
-- including the ones that build a document.
UPDATE container SET
  policies   = jsonb_set(policies, '{completion_policy}',
               to_jsonb(sqlc.arg('completion_policy')::text), true),
  updated_at = sqlc.arg('updated_at'),
  version    = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: SetContainerPrivate :execrows
-- Whether a hub is private (ADR-0073 §1). The column's CHECK refuses it on a collection whatever
-- the caller did.
UPDATE container SET
  private    = sqlc.arg('private')::boolean,
  updated_at = sqlc.arg('updated_at'),
  version    = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: SetContainerArchived :execrows
-- The archive stamp, set or cleared. One statement for both directions, because they differ in the
-- value and in nothing else.
--
-- Only this row. A collection under an archived hub inherits the state through FindContainer's join
-- rather than through a stamp of its own, so archiving a hub writes one row here however many
-- collections sit in it - and unarchiving it restores exactly what it covered, leaving a collection
-- that was archived in its own right archived (I-C3).
UPDATE container SET
  archived_at = sqlc.narg('archived_at'),
  updated_at  = sqlc.arg('updated_at'),
  version     = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: SetContainerPlacement :execrows
-- Where a collection sits and how it ranks there: the whole of what a move changes.
--
-- No subtree statement beside it, unlike the item move. A container tree is two levels deep (I-C1), so
-- a collection has no containers below it whose path would have to follow - and the items it holds
-- reference their collection rather than a path through the hubs.
--
-- A name already taken in the destination fails on `container_name_uq`, which is the same index that
-- decides an insert. Checking beforehand would be two statements with a gap, and two moves arriving
-- inside that gap would both pass the check (multi-tenancy.md §2.1).
UPDATE container SET
  parent_id  = sqlc.arg('parent_id')::uuid,
  order_key  = sqlc.arg('order_key'),
  updated_at = sqlc.arg('updated_at'),
  version    = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: SetContainerRank :execrows
-- The rank alone, which is the whole of what a reorder changes.
--
-- Beside SetContainerPlacement rather than reusing it, and the difference is not stylistic. That one
-- writes `parent_id` because a move changes it, and it is a required argument because a collection
-- always has one. A **hub** has none: it sits in the tenant and in nothing else (I-C1), so a reorder
-- of a hub through the placement statement passes an identifier that does not exist and fails before
-- it reaches the database.
--
-- The narrower statement is also the truer one. A reorder does not move anything, so writing the
-- parent at all would be a statement claiming to change something it must not.
UPDATE container SET
  order_key  = sqlc.arg('order_key'),
  updated_at = sqlc.arg('updated_at'),
  version    = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: ContainerOrderKeyNeighbours :one
-- The two ranks a position sits between at one container level: the rank of the container to go
-- before, and the greatest rank below it.
--
-- The counterpart of OrderKeyNeighbours for items, and the same shape for the same reasons: both
-- bounds in one row so that they are consistent as of the moment they are asked, the empty string for
-- "nothing there", and COLLATE "C" wherever two ranks are compared - a fractional index rests on byte
-- order, and a database created en_US.utf8 on glibc would order it differently from the domain that
-- produced it.
--
-- The level is the parent, compared with IS NOT DISTINCT FROM so that an absent one means the hubs
-- rather than no filter at all. The moving container is excluded from its own level: a reorder would
-- otherwise measure a position against the rank it is leaving.
WITH level AS (
  SELECT id, order_key
  FROM container
  WHERE parent_id IS NOT DISTINCT FROM sqlc.narg('parent_id')::uuid
    AND deleted_at IS NULL
    AND id IS DISTINCT FROM sqlc.narg('moving_id')::uuid
), anchor AS (
  SELECT order_key FROM level WHERE id = sqlc.narg('before_id')::uuid
)
SELECT
  coalesce((SELECT order_key FROM anchor), '')::text AS next_key,
  coalesce((
    SELECT max(order_key COLLATE "C")
    FROM level
    WHERE (SELECT order_key FROM anchor) IS NULL
       OR order_key COLLATE "C" < (SELECT order_key FROM anchor) COLLATE "C"
  ), '')::text AS previous_key;

-- name: FindWorkItem :one
-- Trashed and archived items are returned rather than filtered out, for the reason FindContainer
-- returns them: the repository reports what is stored and judges none of it (I-W4).
SELECT
  wi.id, wi.tenant_id, wi.collection_id, wi.type, wi.parent_id, wi.path, wi.depth, wi.title,
  wi.amount, wi.notes, wi.is_completed, wi.completed_at, wi.completed_by, wi.completion_count,
  wi.bucket_id, wi.order_key,
  wi.assignee_id, wi.start_at, wi.due_at, wi.due_date_only, wi.due_time_zone,
  wi.cover_kind, wi.cover_color_token, wi.cover_media_id,
  -- The visible custom fields: only the values whose own definition still lives. The hiding
  -- happens here rather than in Go, so that every read of an entry - the find, the list, the
  -- query endpoint - hides a deleted definition's values identically. Identity rather than key,
  -- because a definition recreated under the same key must not resurrect what the old one held:
  -- each value's ref names the definition it was written under (migration 0018), and a
  -- recreated key is a new definition standing behind nothing it did not write. The values
  -- themselves stay in the row untouched, which is the whole shape of the soft delete.
  (SELECT coalesce(jsonb_object_agg(kv.key, kv.value), '{}'::jsonb)
     FROM jsonb_each(wi.custom_fields) AS kv
    WHERE EXISTS (
      SELECT 1 FROM custom_field_definition cfd
       WHERE cfd.deleted_at IS NULL
         AND cfd.id = (wi.custom_field_refs ->> kv.key)::uuid
         AND (cfd.collection_id IS NULL OR cfd.collection_id = wi.collection_id
              OR cfd.collection_id = (SELECT hub.parent_id FROM container hub WHERE hub.id = wi.collection_id))
    ))::jsonb AS custom_fields,
  wi.content_language, wi.calendar_uid, wi.recurrence_rule_id, wi.recurrence_source_id,
  wi.origin_jumble_id,
  -- What a retention rule has announced about this entry, for as long as one applies to it
  -- (data-retention.md §6). Read here rather than assembled by a second query, because §6's
  -- point is that the object itself says what is coming; read from the side table (F-10, 0234),
  -- which the trigger keeps equal to the columns every writer still writes.
  rt.pending_until AS retention_pending_until, rt.rule_id AS retention_rule_id,
  rt.action AS retention_action, rt.blocked_by AS retention_blocked_by,
  wi.archived_at, wi.deleted_at, wi.trash_batch_id, wi.created_by, wi.created_at, wi.updated_at,
  wi.version, wi.number, wi.entry_type, wi.status, wi.level, wi.part_of_id
FROM work_item wi
LEFT JOIN work_item_retention rt ON rt.tenant_id = wi.tenant_id AND rt.item_id = wi.id
WHERE wi.id = $1;

-- name: FindWorkItems :many
-- FindWorkItem for many entries in one statement: the retention sweep reads a page's entries at
-- once when a rule's condition names `item`, rather than one statement per candidate. The same
-- columns and the same hiding of a deleted definition's values, so a condition sees what Find
-- would have shown it. An identifier of another tenant is simply absent (row level security).
SELECT
  wi.id, wi.tenant_id, wi.collection_id, wi.type, wi.parent_id, wi.path, wi.depth, wi.title,
  wi.amount, wi.notes, wi.is_completed, wi.completed_at, wi.completed_by, wi.completion_count,
  wi.bucket_id, wi.order_key,
  wi.assignee_id, wi.start_at, wi.due_at, wi.due_date_only, wi.due_time_zone,
  wi.cover_kind, wi.cover_color_token, wi.cover_media_id,
  (SELECT coalesce(jsonb_object_agg(kv.key, kv.value), '{}'::jsonb)
     FROM jsonb_each(wi.custom_fields) AS kv
    WHERE EXISTS (
      SELECT 1 FROM custom_field_definition cfd
       WHERE cfd.deleted_at IS NULL
         AND cfd.id = (wi.custom_field_refs ->> kv.key)::uuid
         AND (cfd.collection_id IS NULL OR cfd.collection_id = wi.collection_id
              OR cfd.collection_id = (SELECT hub.parent_id FROM container hub WHERE hub.id = wi.collection_id))
    ))::jsonb AS custom_fields,
  wi.content_language, wi.calendar_uid, wi.recurrence_rule_id, wi.recurrence_source_id,
  wi.origin_jumble_id,
  rt.pending_until AS retention_pending_until, rt.rule_id AS retention_rule_id,
  rt.action AS retention_action, rt.blocked_by AS retention_blocked_by,
  wi.archived_at, wi.deleted_at, wi.trash_batch_id, wi.created_by, wi.created_at, wi.updated_at,
  wi.version, wi.number, wi.entry_type, wi.status, wi.level, wi.part_of_id
FROM work_item wi
LEFT JOIN work_item_retention rt ON rt.tenant_id = wi.tenant_id AND rt.item_id = wi.id
WHERE wi.id = ANY(sqlc.arg('ids')::uuid[]);

-- name: EntryIDsAfter :many
-- One page of the live entries of a collection, of a hub's collections, or of the whole workspace
-- for neither, in
-- identifier order after a cursor: the walk that fills a new CALCULATED field on the entries
-- defined before it (domain-model.md §3.5). Another tenant's rows are absent (row level security).
SELECT wi.id
FROM work_item wi
WHERE wi.deleted_at IS NULL
  AND (sqlc.narg('collection_id')::uuid IS NULL OR wi.collection_id = sqlc.narg('collection_id')::uuid
       OR wi.collection_id IN (SELECT c.id FROM container c WHERE c.parent_id = sqlc.narg('collection_id')::uuid))
  AND wi.id > sqlc.arg('after')::uuid
ORDER BY wi.id
LIMIT sqlc.arg('page_size')::int;

-- name: WorkItemTypes :many
-- The type of each entry among ids, and nothing else: what a collection hides of an entry depends on
-- the levels above it (domain-model.md §2), and a page of entries asks for every ancestor on it in
-- this one statement rather than reading whole rows. An identifier of another tenant is absent, by
-- the predicate and by row level security.
SELECT wi.id, wi.type
FROM work_item wi
WHERE wi.tenant_id = current_tenant_id()
  AND wi.id = ANY(sqlc.arg('ids')::uuid[]);

-- name: EntriesHiddenBelow :many
-- What a collection hides under each shown entry among ids (UC-WRK-24 check 4): every live entry
-- below one, grouped by the types met from just under it down to it. Which of those types the
-- collection hides is the domain's question (domain-model.md §2), so the statement needs no
-- structure: a type met anywhere on the way hides the entry with it. Live means neither trashed
-- nor archived, as a list shows them.
WITH RECURSIVE below AS (
  SELECT wi.parent_id AS root_id, wi.id, ARRAY[wi.type::text] AS seen
  FROM work_item wi
  WHERE wi.tenant_id = current_tenant_id()
    AND wi.parent_id = ANY(sqlc.arg('ids')::uuid[])
    AND wi.deleted_at IS NULL
    AND wi.archived_at IS NULL
  UNION ALL
  SELECT b.root_id, wi.id,
    CASE WHEN wi.type::text = ANY(b.seen) THEN b.seen ELSE b.seen || wi.type::text END
  FROM below b
  JOIN work_item wi ON wi.parent_id = b.id
  WHERE wi.tenant_id = current_tenant_id()
    AND wi.deleted_at IS NULL
    AND wi.archived_at IS NULL
)
SELECT b.root_id::uuid AS root_id, b.seen::text[] AS seen, count(*)::bigint AS entries
FROM below b
GROUP BY b.root_id, b.seen;

-- name: CollectionEntryShapes :many
-- What a preview of a structure change counts (UC-WRK-24 check 2): every live entry of the
-- collections, its type, level (empty for its shape's system level) and path, and whether it
-- holds a value of each capability - never the value. Bounded by the caller; ordered so that a
-- bound cuts the same entries every time.
SELECT
  wi.id, wi.collection_id, wi.type, coalesce(wi.level, '')::text AS level, wi.path,
  (wi.due_at IS NOT NULL OR wi.start_at IS NOT NULL)::boolean AS has_due_date,
  (wi.assignee_id IS NOT NULL)::boolean AS has_assignment,
  (wi.bucket_id IS NOT NULL)::boolean AS has_bucket,
  (coalesce(wi.notes, '') <> '')::boolean AS has_notes,
  (wi.cover_kind IS NOT NULL)::boolean AS has_cover,
  (wi.amount IS NOT NULL)::boolean AS has_amount,
  (wi.recurrence_rule_id IS NOT NULL)::boolean AS has_recurrence,
  (wi.custom_fields <> '{}'::jsonb)::boolean AS has_custom_fields,
  EXISTS (SELECT 1 FROM item_label il WHERE il.item_id = wi.id)::boolean AS has_labels,
  EXISTS (SELECT 1 FROM item_member im WHERE im.item_id = wi.id)::boolean AS has_members,
  EXISTS (SELECT 1 FROM comment c WHERE c.item_id = wi.id AND c.deleted_at IS NULL)::boolean AS has_comments,
  EXISTS (SELECT 1 FROM item_attachment ia WHERE ia.item_id = wi.id)::boolean AS has_attachments,
  EXISTS (SELECT 1 FROM reminder r WHERE r.item_id = wi.id AND r.state = 'PENDING')::boolean AS has_reminder
FROM work_item wi
WHERE wi.tenant_id = current_tenant_id()
  AND wi.collection_id = ANY(sqlc.arg('collection_ids')::uuid[])
  AND wi.deleted_at IS NULL
ORDER BY wi.collection_id, wi.depth, wi.id
LIMIT sqlc.arg('max_rows');

-- name: LastWorkItemOrderKey :one
-- The highest rank among the siblings of a new item: same collection, same parent. A NULL parent
-- is the level directly under the collection, which is why the comparison is IS NOT DISTINCT FROM
-- rather than `=` - `NULL = NULL` is unknown, and the tasks would come back as no rows at all.
--
-- Trashed items count. Their rank is still occupied; a restore has to land where it was.
--
-- COLLATE "C" for the reason migration 0007 gives: a rank key is a fractional index that rests on
-- byte order, and under a linguistic collation "Zz" would sort above "a0".
--
-- The parent is spelled `= OR IS NULL` rather than IS NOT DISTINCT FROM, which no index answers:
-- the planner folds the absent parent into `parent_id IS NULL`, and the live siblings are read
-- backwards from wi_level_order_idx's end, the trashed ones from wi_trash_idx. Spelled as one
-- comparison, every create read its whole level - tens of milliseconds at tens of thousands of
-- entries (observability-reliability.md §13.2).
SELECT order_key FROM (
  (SELECT wi.order_key
     FROM work_item wi
    WHERE wi.collection_id = sqlc.arg('collection_id')::uuid
      AND (wi.parent_id = sqlc.narg('parent_id')::uuid
           OR (sqlc.narg('parent_id')::uuid IS NULL AND wi.parent_id IS NULL))
      AND wi.deleted_at IS NULL
    ORDER BY wi.order_key COLLATE "C" DESC, wi.id DESC
    LIMIT 1)
  UNION ALL
  (SELECT wi.order_key
     FROM work_item wi
    WHERE wi.collection_id = sqlc.arg('collection_id')::uuid
      AND (wi.parent_id = sqlc.narg('parent_id')::uuid
           OR (sqlc.narg('parent_id')::uuid IS NULL AND wi.parent_id IS NULL))
      AND wi.deleted_at IS NOT NULL
    ORDER BY wi.order_key COLLATE "C" DESC
    LIMIT 1)
) siblings
ORDER BY order_key COLLATE "C" DESC
LIMIT 1;

-- name: InsertWorkItem :one
-- The title arrives in Unicode normal form C: the constructor brings it there, behind the
-- Normalizer port, so that what the domain answers, the change set records and the row holds are
-- one string (i18n-l10n.md §5). normalize() stays on the insert as the row's own guarantee
-- for a writer that reaches it without the constructor - a restore, a copy of a row written
-- before the form was applied. It is idempotent, so the two cannot disagree.
--
-- The fields this use case does not own are absent rather than defaulted: labels, members,
-- assignee, due date, cover, custom fields and the recurrence rule are written by the use cases
-- that own them, and their columns carry NULL until then. The due date a create declares reaches
-- the row through that writer in the same transaction, exactly as an assignee does; the
-- start is the create's own, a plain attribute beside the notes.
--
-- The calendar UID is the create's own too, and only the create's: it is the address a calendar
-- client chose for the entry, set once here and by no other statement.
INSERT INTO work_item (
  id, tenant_id, collection_id, type, parent_id, path, depth, title, amount, notes,
  bucket_id, order_key, start_at, content_language, calendar_uid, created_by, created_at,
  updated_at, version, entry_type, status, level
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.arg('collection_id'), sqlc.arg('type'),
  sqlc.narg('parent_id'), sqlc.arg('path'), sqlc.arg('depth'),
  normalize(sqlc.arg('title')::text, NFC), sqlc.narg('amount'),
  sqlc.narg('notes'), sqlc.narg('bucket_id'), sqlc.arg('order_key'),
  sqlc.narg('start_at'), sqlc.narg('content_language'), sqlc.narg('calendar_uid'),
  sqlc.arg('created_by'), sqlc.arg('created_at'), sqlc.arg('created_at'), 1,
  -- The entry's type, null for its level's system type (migration 0216).
  sqlc.narg('entry_type')::text,
  -- Its status in the workflow in force where it is created, null where none runs (0223).
  sqlc.narg('status')::text,
  -- Its level, null for its shape's system level (data.md §4.2: one spelling per level).
  sqlc.narg('level')::text
)
-- The number the store drew in the collection (migration 0204), so the create answers it.
RETURNING number;

-- name: FindWorkItemByCalendarUID :one
-- The entry a calendar client's UID names. The same columns as FindWorkItem,
-- so the adapter maps both through one function; the same rule about the trash, for the same
-- reason. The tenant is the transaction's, through row level security and through the partial
-- unique index the lookup uses - one UID is one entry per workspace and nothing across two.
SELECT
  wi.id, wi.tenant_id, wi.collection_id, wi.type, wi.parent_id, wi.path, wi.depth, wi.title,
  wi.amount, wi.notes, wi.is_completed, wi.completed_at, wi.completed_by, wi.completion_count,
  wi.bucket_id, wi.order_key,
  wi.assignee_id, wi.start_at, wi.due_at, wi.due_date_only, wi.due_time_zone,
  wi.cover_kind, wi.cover_color_token, wi.cover_media_id,
  (SELECT coalesce(jsonb_object_agg(kv.key, kv.value), '{}'::jsonb)
     FROM jsonb_each(wi.custom_fields) AS kv
    WHERE EXISTS (
      SELECT 1 FROM custom_field_definition cfd
       WHERE cfd.deleted_at IS NULL
         AND cfd.id = (wi.custom_field_refs ->> kv.key)::uuid
         AND (cfd.collection_id IS NULL OR cfd.collection_id = wi.collection_id
              OR cfd.collection_id = (SELECT hub.parent_id FROM container hub WHERE hub.id = wi.collection_id))
    ))::jsonb AS custom_fields,
  wi.content_language, wi.calendar_uid, wi.recurrence_rule_id, wi.recurrence_source_id,
  wi.origin_jumble_id,
  rt.pending_until AS retention_pending_until, rt.rule_id AS retention_rule_id,
  rt.action AS retention_action, rt.blocked_by AS retention_blocked_by,
  wi.archived_at, wi.deleted_at, wi.trash_batch_id, wi.created_by, wi.created_at, wi.updated_at,
  wi.version, wi.number, wi.entry_type, wi.status, wi.level, wi.part_of_id
FROM work_item wi
LEFT JOIN work_item_retention rt ON rt.tenant_id = wi.tenant_id AND rt.item_id = wi.id
WHERE wi.tenant_id = current_tenant_id() AND wi.calendar_uid = sqlc.arg('calendar_uid')::text;

-- name: SubtreeOfWorkItem :many
-- Everything below one entry, the entry itself excluded: what a copy of a subtree reads before it
-- writes anything.
--
-- The prefix match is MoveWorkItemSubtree's, and for the same reasons: every descendant's path
-- begins with the entry's own, `LIKE prefix || '%'` is the form wi_path_idx
-- (tenant_id, path text_pattern_ops) serves as an index scan, and a path built from UUIDs and
-- separators can hold no LIKE metacharacter. The entry itself matches its own prefix and is
-- excluded, because the caller already holds it and copies it under rules of its own.
--
-- Trashed rows are left out. They are on their way out of the system, and a copy that carried them
-- would put back what somebody deleted; an archived one is copied, because it is a place rather
-- than a deletion and the copy keeps it.
--
-- Ordered by depth first, so that a caller walking the rows always meets a parent before its
-- children and can carry the mapping from old identifier to new one forwards in one pass. The rank
-- decides within a level, in byte order, exactly as every other ordered read of this table
-- (ADR-0022): a rank is a fractional index and the database's collation would compare it as words.
--
-- The limit is the caller's bound rather than a page: a copy is one transaction, and a subtree
-- larger than the caller allows is refused rather than copied halfway. One row beyond the bound is
-- read on purpose, so that "too large" is distinguishable from "exactly at the bound".
SELECT
  wi.id, wi.tenant_id, wi.collection_id, wi.type, wi.parent_id, wi.path, wi.depth, wi.title,
  wi.amount, wi.notes, wi.is_completed, wi.completed_at, wi.completed_by, wi.completion_count,
  wi.bucket_id, wi.order_key,
  wi.assignee_id, wi.start_at, wi.due_at, wi.due_date_only, wi.due_time_zone,
  wi.cover_kind, wi.cover_color_token, wi.cover_media_id,
  -- The visible custom fields, exactly as FindWorkItem computes them and for the same reason.
  (SELECT coalesce(jsonb_object_agg(kv.key, kv.value), '{}'::jsonb)
     FROM jsonb_each(wi.custom_fields) AS kv
    WHERE EXISTS (
      SELECT 1 FROM custom_field_definition cfd
       WHERE cfd.deleted_at IS NULL
         AND cfd.id = (wi.custom_field_refs ->> kv.key)::uuid
         AND (cfd.collection_id IS NULL OR cfd.collection_id = wi.collection_id
              OR cfd.collection_id = (SELECT hub.parent_id FROM container hub WHERE hub.id = wi.collection_id))
    ))::jsonb AS custom_fields,
  wi.content_language, wi.calendar_uid, wi.recurrence_rule_id, wi.recurrence_source_id,
  wi.origin_jumble_id,
  rt.pending_until AS retention_pending_until, rt.rule_id AS retention_rule_id,
  rt.action AS retention_action, rt.blocked_by AS retention_blocked_by,
  wi.archived_at, wi.deleted_at, wi.trash_batch_id, wi.created_by, wi.created_at, wi.updated_at,
  wi.version, wi.number, wi.entry_type, wi.status, wi.level, wi.part_of_id
FROM work_item wi
LEFT JOIN work_item_retention rt ON rt.tenant_id = wi.tenant_id AND rt.item_id = wi.id
WHERE wi.path LIKE sqlc.arg('path_prefix')::text || '%'
  AND wi.id <> sqlc.arg('item_id')::uuid
  AND wi.deleted_at IS NULL
ORDER BY wi.depth, wi.order_key COLLATE "C", wi.id
LIMIT sqlc.arg('row_limit');

-- name: InsertWorkItemCopy :exec
-- A copy of an entry: a new row that carries the description of another one.
--
-- Its own statement rather than more columns on InsertWorkItem, because the two write different
-- things. A create writes what its use case owns and leaves every other column NULL, deliberately,
-- so that a field arrives through the use case that owns it; a copy writes the fields another row
-- already carries, all at once, because there is nothing to decide about them a second time and
-- writing them through five more statements would spend five versions on an entry that was born a
-- moment ago.
--
-- What is not here is what a copy does not carry: the completion, which names a person and a moment
-- and would be a false record on an entry that person never touched, the deletion stamps, and the
-- trash batch. The archive stamp is here, because an entry that was put away below the copied one
-- stays put away in the copy rather than being silently brought back.
--
-- The workspace's entry type and the status travel: the use case has already settled the status in
-- the destination's workflow (DuplicateWorkItem.openStatus), and a copy without them would come
-- back its level's system type, standing nowhere on a board by status.
--
-- The custom field document and its definition references arrive together and already resolved
-- against the destination: which definition a value belongs to is decided where the losses are
-- reported (I-W6), not here.
--
-- The jumble provenance is absent because no use case writes it yet: it is NULL on every row this
-- installation has, so carrying it would be copying a value nothing can have set. A change that
-- gives it a writer gives it a line here - a copy that silently lost somebody's due date would be
-- worse than the one it lost. The schedule has writers, which is why its four columns are here.
--
-- recurrence_rule_id has a writer and is deliberately *not* carried. It says
-- which series an entry belongs to, and a copy belongs to no series: duplicating a recurring task
-- gives somebody a task like it, not a second template producing the same occurrences. The
-- materialisation writes the pointer itself, through the statement that owns it, precisely because
-- an occurrence is the one copy that does belong to a series.
--
-- recurrence_source_id is absent for the same reason and one more: it says which entry this one was
-- copied from *as an occurrence*, and somebody duplicating an occurrence gets a task like it rather
-- than a second occurrence of a series they did not touch.
INSERT INTO work_item (
  id, tenant_id, collection_id, type, parent_id, path, depth, title, amount, notes,
  bucket_id, order_key, assignee_id,
  start_at, due_at, due_date_only, due_time_zone,
  cover_kind, cover_color_token, cover_media_id, custom_fields, custom_field_refs,
  content_language, archived_at, entry_type, status, level, created_by, created_at, updated_at, version
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.arg('collection_id'), sqlc.arg('type'),
  sqlc.narg('parent_id'), sqlc.arg('path'), sqlc.arg('depth'),
  normalize(sqlc.arg('title')::text, NFC), sqlc.narg('amount'),
  sqlc.narg('notes'), sqlc.narg('bucket_id'), sqlc.arg('order_key'),
  sqlc.narg('assignee_id'),
  sqlc.narg('start_at'), sqlc.narg('due_at'), coalesce(sqlc.narg('due_date_only'), false),
  sqlc.narg('due_time_zone'),
  sqlc.narg('cover_kind'), sqlc.narg('cover_color_token'), sqlc.narg('cover_media_id'),
  sqlc.arg('custom_fields')::jsonb, sqlc.arg('custom_field_refs')::jsonb,
  sqlc.narg('content_language'), sqlc.narg('archived_at'), sqlc.narg('entry_type'),
  sqlc.narg('status'), sqlc.narg('level')::text, sqlc.arg('created_by'),
  sqlc.arg('created_at'), sqlc.arg('created_at'), 1
);

-- name: ListWorkItems :many
-- One level of one collection, in its manual order: the items directly in the collection when no
-- parent is named, that item's children when one is. Anchored to a collection because an unanchored
-- list of every item in a tenant is an unindexed scan, and every filter beyond one level is what
-- POST /items:query exists for.
--
-- The collection is compared as well as the parent, even when the parent decides the level on its
-- own: it is the leading column of wi_level_order_idx, and a query that dropped it would fall back to
-- wi_parent_idx and scan the whole tenant's tasks for the parent-IS-NULL case.
--
-- Everything else - the keyset, the collation, the row read beyond the page - is as ListContainers,
-- and for the same reasons.
SELECT
  wi.id, wi.tenant_id, wi.collection_id, wi.type, wi.parent_id, wi.path, wi.depth, wi.title,
  wi.amount, wi.notes, wi.is_completed, wi.completed_at, wi.completed_by, wi.completion_count,
  wi.bucket_id, wi.order_key,
  wi.assignee_id, wi.start_at, wi.due_at, wi.due_date_only, wi.due_time_zone,
  wi.cover_kind, wi.cover_color_token, wi.cover_media_id,
  -- The visible custom fields, exactly as FindWorkItem computes them and for the same reason.
  (SELECT coalesce(jsonb_object_agg(kv.key, kv.value), '{}'::jsonb)
     FROM jsonb_each(wi.custom_fields) AS kv
    WHERE EXISTS (
      SELECT 1 FROM custom_field_definition cfd
       WHERE cfd.deleted_at IS NULL
         AND cfd.id = (wi.custom_field_refs ->> kv.key)::uuid
         AND (cfd.collection_id IS NULL OR cfd.collection_id = wi.collection_id
              OR cfd.collection_id = (SELECT hub.parent_id FROM container hub WHERE hub.id = wi.collection_id))
    ))::jsonb AS custom_fields,
  wi.content_language, wi.calendar_uid, wi.recurrence_rule_id, wi.recurrence_source_id,
  wi.origin_jumble_id,
  rt.pending_until AS retention_pending_until, rt.rule_id AS retention_rule_id,
  rt.action AS retention_action, rt.blocked_by AS retention_blocked_by,
  wi.archived_at, wi.deleted_at, wi.trash_batch_id, wi.created_by, wi.created_at, wi.updated_at,
  wi.version, wi.number, wi.entry_type, wi.status, wi.level, wi.part_of_id
FROM work_item wi
LEFT JOIN work_item_retention rt ON rt.tenant_id = wi.tenant_id AND rt.item_id = wi.id
WHERE wi.collection_id = sqlc.arg('collection_id')::uuid
  -- `= OR IS NULL` rather than IS NOT DISTINCT FROM, as LastWorkItemOrderKey: the page is then
  -- read in order from the index instead of sorting the whole level for fifty rows.
  AND (wi.parent_id = sqlc.narg('parent_id')::uuid
       OR (sqlc.narg('parent_id')::uuid IS NULL AND wi.parent_id IS NULL))
  AND wi.deleted_at IS NULL
  AND (sqlc.arg('include_archived')::boolean OR wi.archived_at IS NULL)
  -- The entries the caller may see, when that is fewer than the level: null is no restriction at
  -- all, which is what every caller holding a role on the collection passes.
  AND (
    sqlc.narg('restrict_to')::uuid[] IS NULL
    OR wi.id = ANY(sqlc.narg('restrict_to')::uuid[])
  )
  AND (
    sqlc.narg('cursor_order_key')::text IS NULL
    OR (wi.order_key COLLATE "C", wi.id)
       > (sqlc.narg('cursor_order_key')::text COLLATE "C", sqlc.narg('cursor_id')::uuid)
  )
ORDER BY wi.order_key COLLATE "C", wi.id
LIMIT sqlc.arg('page_size');
-- name: ChildCompletion :one
-- How many children an item has, and how many of them are done. The two numbers the roll-up decides
-- from (I-W5), as counts rather than as rows: the question is "is anything still open down there", and
-- reading a subtree to answer one boolean is the shape this avoids.
--
-- Trashed children are excluded outright. They are deletions waiting out their retention period, and a
-- work package whose last activity was deleted must not become done because of it. Archived children are
-- counted as they stand - archiving is a decision to keep something quietly, not to disown it.
--
-- Served by wi_parent_idx (tenant_id, parent_id, order_key): the tenant comes from row level security, so
-- the leading column is satisfied without appearing here.
SELECT
  count(*)::int AS total,
  (count(*) FILTER (WHERE is_completed))::int AS completed
FROM work_item
WHERE parent_id = sqlc.arg('parent_id')::uuid
  AND deleted_at IS NULL;

-- name: SetWorkItemCompletion :execrows
-- Optimistic locking in the WHERE clause: the update matches nothing when somebody else has moved the row
-- on, and the caller learns that rather than overwriting them (api-guidelines.md §5).
--
-- Both completion columns are written together, always. The table's own CHECK insists that
-- `is_completed = (completed_at IS NOT NULL)`, so a statement that set one without the other would be
-- refused by the database - which is the right place for that rule and the reason this query has no
-- branch in it.
--
-- The count moves in the same statement, and only with a move from open to done: the old row's
-- `is_completed` is what the CASE reads, so a repeat counts nothing and nothing reads the count to
-- write it back (migration 0189).
UPDATE work_item SET
  completion_count = completion_count +
    CASE WHEN sqlc.arg('is_completed')::boolean AND NOT is_completed THEN 1 ELSE 0 END,
  is_completed = sqlc.arg('is_completed'),
  completed_at = sqlc.narg('completed_at'),
  completed_by = sqlc.narg('completed_by'),
  -- The status moves with the completion it decides in a workflow collection (UC-FLW-03 check 4), and stays
  -- what it was - null in every other collection - where a completion writes no step.
  status       = sqlc.narg('status')::text,
  -- The column moves with completion on a board without a workflow, and with the status under
  -- one (domain-model.md §3.5a); elsewhere it is written back as it was read.
  bucket_id    = sqlc.narg('bucket_id')::uuid,
  updated_at   = sqlc.arg('updated_at'),
  version      = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');
-- name: SetWorkItemAssignee :execrows
-- The one person an entry is on, set or cleared, under the same optimistic lock every write to
-- this row takes: the update matches nothing when somebody else has moved the row on, and the
-- caller learns that rather than overwriting them (api-guidelines.md §5).
--
-- Its own statement rather than a column added to SetWorkItemAttributes. An assignment is one
-- decision about one field, and a statement that wrote the title alongside it would make handing
-- an entry to somebody spend the version of a rename nobody asked for - which is the same reason
-- the completion has a statement of its own.
--
-- Whether that account may be assigned at all is not asked here. It is a question about a
-- membership somewhere above the entry, decided in the application layer before this runs
-- (ADR-0005); the tenant-scoped foreign key is what stops the identifier pointing outside the
-- tenant, and it is the database's rather than this statement's (ADR-0024).
UPDATE work_item SET
  assignee_id = sqlc.narg('assignee_id'),
  updated_at  = sqlc.arg('updated_at'),
  version     = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: SetWorkItemAttributes :execrows
-- The item's own fields: what UpdateWorkItem may change.
--
-- Every column is written on every call, not only the ones that moved. The application has already
-- decided what the row should say - it read the item, applied the update and refused what the capability
-- profile does not allow - so this writes that decision whole. A statement that switched on which fields
-- were sent would be the second place deciding it, in the layer that is not allowed to decide anything
-- (ADR-0005), and `notes = COALESCE($1, notes)` would additionally make clearing the notes unexpressible.
--
-- Optimistic locking in the WHERE clause, as everywhere: the update matches nothing when somebody else has
-- moved the row on, and the caller learns that rather than overwriting them (api-guidelines.md §5).
--
-- `search_document` follows by itself, through the trigger migration 0019 puts on this table. The
-- index behind full text search therefore cannot fall behind a rename, and it cannot fall behind a
-- change of language either - which is what the trigger buys over the generated column it replaces
-- (ADR-0034): a generated column can only be a function of the row, and the configuration a
-- document is built under is not one PostgreSQL will let a generated column choose.
UPDATE work_item SET
  title            = sqlc.arg('title'),
  amount           = sqlc.narg('amount'),
  notes            = sqlc.narg('notes'),
  bucket_id        = sqlc.narg('bucket_id'),
  start_at         = sqlc.narg('start_at'),
  content_language = sqlc.narg('content_language'),
  updated_at       = sqlc.arg('updated_at'),
  version          = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: SetWorkItemDueDate :one
-- The due trio, set or cleared whole, under the same optimistic lock every write to this row
-- takes (api-guidelines.md §5).
--
-- Its own statement rather than columns added to SetWorkItemAttributes, for the reason the
-- assignee has one: a due date is one decision about one date, and a statement that wrote the
-- title alongside it would make moving a deadline spend the version of a rename nobody asked
-- for. The three columns travel together because none of them means anything alone
-- (i18n-l10n.md §4) - which fields *moved* is the application's answer, recorded in the change
-- log per field; the row simply says what is now true.
--
-- The announcement stamps (the side row, F-10) go with it: a date that moves is a new deadline,
-- which may be approached and missed again, and a stamp left standing would silence the
-- announcement for it. Cleared here rather than by the caller, because they are bookkeeping about
-- this column and nothing outside this statement and the claims writes them. The entry is written
-- before the side row, as the claims lock it before they stamp: a claim and a new date wait for
-- each other instead of deadlocking. Answers 1, or 0 for a version conflict.
WITH dated AS (
  UPDATE work_item SET
    due_at        = sqlc.narg('due_at'),
    due_date_only = coalesce(sqlc.narg('due_date_only'), false),
    due_time_zone = sqlc.narg('due_time_zone'),
    updated_at    = sqlc.arg('updated_at'),
    version       = version + 1
  WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version')
  RETURNING tenant_id, id
), unannounced AS (
  DELETE FROM work_item_announcement a
  USING dated d
  WHERE a.tenant_id = d.tenant_id AND a.item_id = d.id
  RETURNING a.item_id
)
SELECT count(*) FROM dated;

-- name: FlattenWorkItem :execrows
-- Makes an entry a top-level entry of another type (UC-WRK-24 check 6): the one statement that
-- changes an entry's type, which a move never does. The parent goes, the path and the depth are
-- the top level's, the rank is the caller's; under the optimistic lock every write to the row
-- takes. Whatever still lies under it - only trashed entries, since a flatten moves the deepest
-- first - follows through MoveWorkItemSubtree.
UPDATE work_item SET
  type       = sqlc.arg('type'),
  parent_id  = NULL,
  path       = sqlc.arg('path'),
  depth      = 1,
  order_key  = sqlc.arg('order_key'),
  updated_at = sqlc.arg('updated_at'),
  version    = version + 1
WHERE tenant_id = current_tenant_id()
  AND id = sqlc.arg('id')::uuid
  AND version = sqlc.arg('expected_version');

-- name: MoveWorkItemSubtree :execrows
-- Rewrites the materialised path, the depth and the collection of an item and everything below it, in one
-- statement (I-W2: the path and the depth stay consistent, and changes go through a move that updates the
-- subtree within one transaction).
--
-- The prefix swap is what makes this one statement rather than a walk: every descendant's new path is its old
-- path with the old prefix replaced, and `substring(path from length(prefix) + 1)` is that suffix. The depth
-- moves by a constant, because every row in a subtree shifts by the same number of levels.
--
-- `LIKE prefix || '%'` rather than starts_with, because that is the form wi_path_idx
-- (tenant_id, path text_pattern_ops) serves as an index scan. A path is built from UUIDs and separators, so
-- it can contain no LIKE metacharacter - there is nothing here for a `%` or a `_` in the data to do.
--
-- Trashed rows in the subtree are rewritten too, deliberately. Their path still has to describe where they
-- would be restored to; leaving them behind would point a restore at an ancestor that has moved.
--
-- The version moves on every row, because a descendant's path is part of its state and a client caching the
-- subtree has to be able to tell that it changed.
--
-- The moved item itself is excluded. Its own path begins with its own prefix, so it would match - and it is
-- SetWorkItemPlacement that owns its row, which is where the optimistic lock is. Without the exclusion the
-- moved item would have its version bumped twice by one move, which is not a design but an artefact of
-- writing it in two statements.
UPDATE work_item SET
  collection_id = sqlc.arg('collection_id')::uuid,
  path          = sqlc.arg('new_prefix')::text
                  || substring(path from length(sqlc.arg('old_prefix')::text) + 1),
  depth         = depth + sqlc.arg('depth_delta')::int,
  updated_at    = sqlc.arg('updated_at'),
  version       = version + 1
WHERE path LIKE sqlc.arg('old_prefix')::text || '%'
  AND id <> sqlc.arg('item_id')::uuid;

-- name: SetWorkItemPlacement :execrows
-- The moved item's own row: the parent it now sits under and the rank it takes among its new siblings.
--
-- This row is written here in full and excluded from the subtree statement, so that one move moves one
-- version. Only this row's parent changes - a descendant keeps the parent it had - and the optimistic lock
-- belongs on the row the caller actually read, which is this one.
UPDATE work_item SET
  parent_id     = sqlc.narg('parent_id')::uuid,
  collection_id = sqlc.arg('collection_id')::uuid,
  path          = sqlc.arg('path'),
  depth         = sqlc.arg('depth'),
  order_key     = sqlc.arg('order_key'),
  bucket_id     = sqlc.narg('bucket_id')::uuid,
  -- The level the moved root stands on where it arrives (moveWorkItem.target_level).
  level         = sqlc.narg('level')::text,
  updated_at    = sqlc.arg('updated_at'),
  version       = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: SetWorkItemLevel :execrows
-- An entry's level and the column it stands in with it (changeEntryLevel, §3.5a); a null level
-- is its shape's system level.
UPDATE work_item SET
  level      = sqlc.narg('level')::text,
  bucket_id  = sqlc.narg('bucket_id')::uuid,
  updated_at = sqlc.arg('updated_at'),
  version    = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: ChildLevels :many
-- The levels an entry's children stand on, trashed ones included (a restore brings them back
-- under it), each once: what a change of the entry's level is judged against (D-7). The empty
-- text is a child on its shape's system level.
SELECT DISTINCT wi.type, coalesce(wi.level, '')::text AS level
FROM work_item wi
WHERE wi.tenant_id = current_tenant_id() AND wi.parent_id = sqlc.arg('parent_id')::uuid;

-- name: SubtreeShape :many
-- The shape below one entry, trashed entries included, the entry standing on root_level: per kind
-- of parent-child link (the effective levels, whether the parent is the entry, whether a run of
-- one level reaches up to the entry) the longest run of that level and the deepest depth. What a
-- move judges the subtree by (L-3 to L-5); the walk is at most twelve steps deep (L-3), the rows
-- at most the ladder's links.
WITH RECURSIVE below (id, level, parent_level, direct, run, from_root, depth) AS (
  SELECT c.id, e.level, sqlc.arg('root_level')::text, true,
         CASE WHEN e.level = sqlc.arg('root_level')::text THEN 1 ELSE 0 END,
         e.level = sqlc.arg('root_level')::text, c.depth
  FROM work_item c
  CROSS JOIN LATERAL (SELECT coalesce(nullif(c.level, ''), lower(c.type::text)) AS level) e
  WHERE c.tenant_id = current_tenant_id() AND c.parent_id = sqlc.arg('item_id')::uuid
  UNION ALL
  SELECT c.id, e.level, b.level, false,
         CASE WHEN e.level = b.level THEN b.run + 1 ELSE 0 END,
         b.from_root AND e.level = b.level, c.depth
  FROM below b
  JOIN work_item c ON c.tenant_id = current_tenant_id() AND c.parent_id = b.id
  CROSS JOIN LATERAL (SELECT coalesce(nullif(c.level, ''), lower(c.type::text)) AS level) e
)
SELECT b.parent_level::text AS parent_level, b.level::text AS level, b.direct::boolean AS direct,
       b.from_root::boolean AS from_root, max(b.run)::int AS run, max(b.depth)::int AS depth
FROM below b
GROUP BY b.parent_level, b.level, b.direct, b.from_root;

-- name: PartLevels :many
-- The levels a change of an entry's level is ranked against, both ways (links.part_of_level): its
-- parent in another place's, marked parent, and the levels of the parts naming it, each once.
SELECT true AS parent, p.type, coalesce(p.level, '')::text AS level
FROM work_item c
JOIN work_item p ON p.id = c.part_of_id
WHERE c.id = sqlc.arg('item_id')::uuid
UNION
SELECT false AS parent, wi.type, coalesce(wi.level, '')::text AS level
FROM work_item wi
WHERE wi.part_of_id = sqlc.arg('item_id')::uuid;

-- name: CountLevelInCollection :many
-- Per shape and stored level, the live entries of one collection and how many of them have a live
-- entry below: what a ladder change that leaves a level out reaches (L-8). The empty text is the
-- shape's system level.
SELECT wi.type, coalesce(wi.level, '')::text AS level, count(*)::bigint AS entries,
  count(*) FILTER (WHERE EXISTS (
    SELECT 1 FROM work_item c
    WHERE c.tenant_id = wi.tenant_id AND c.parent_id = wi.id AND c.deleted_at IS NULL
  ))::bigint AS with_children
FROM work_item wi
WHERE wi.tenant_id = current_tenant_id() AND wi.collection_id = sqlc.arg('collection_id')::uuid
  AND wi.deleted_at IS NULL
GROUP BY 1, 2;

-- name: LevelLinksInCollection :many
-- What the live entries of one level in one collection are linked to, each kind and level once:
-- their children (CHILD), their tree parents (PARENT), themselves where one stands without a
-- parent (ROOT), their parents in other places (PART_OF) and the parts naming them (PART). What
-- Move to of L-8 is judged against before an entry moves.
WITH moved AS (
  SELECT wi.id, wi.type, wi.parent_id, wi.part_of_id FROM work_item wi
  WHERE wi.tenant_id = current_tenant_id() AND wi.collection_id = sqlc.arg('collection_id')::uuid
    AND wi.type = sqlc.arg('shape')::item_type AND CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END = sqlc.arg('from_level')::text
    AND wi.deleted_at IS NULL
)
SELECT 'CHILD'::text AS kind, c.type, coalesce(c.level, '')::text AS level
FROM moved m JOIN work_item c ON c.tenant_id = current_tenant_id() AND c.parent_id = m.id AND c.deleted_at IS NULL
UNION
SELECT 'PARENT'::text, p.type, coalesce(p.level, '')::text
FROM moved m JOIN work_item p ON p.tenant_id = current_tenant_id() AND p.id = m.parent_id
UNION
SELECT 'ROOT'::text, m.type, ''::text FROM moved m WHERE m.parent_id IS NULL
UNION
SELECT 'PART_OF'::text, p.type, coalesce(p.level, '')::text
FROM moved m JOIN work_item p ON p.tenant_id = current_tenant_id() AND p.id = m.part_of_id
UNION
SELECT 'PART'::text, c.type, coalesce(c.level, '')::text
FROM moved m JOIN work_item c ON c.tenant_id = current_tenant_id() AND c.part_of_id = m.id AND c.deleted_at IS NULL;

-- name: LevelRunInCollection :one
-- L-5 for Move to of L-8: the longest chain of live entries of one shape in one collection, parent
-- to child, that stands on the target level once the change moved them (stored levels in landing),
-- counting only chains that hold a moved entry (stored levels in moving). The walk starts at each
-- chain's top and is at most twelve steps deep (L-3).
WITH RECURSIVE landing AS (
  SELECT wi.id, wi.parent_id, coalesce(wi.level, '') = ANY(sqlc.arg('moving')::text[]) AS moved
  FROM work_item wi
  WHERE wi.tenant_id = current_tenant_id() AND wi.collection_id = sqlc.arg('collection_id')::uuid
    AND wi.type = sqlc.arg('shape')::item_type
    AND CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END = ANY(sqlc.arg('landing')::text[])
    AND wi.deleted_at IS NULL
), run (id, length, moved) AS (
  SELECT l.id, 1, l.moved FROM landing l
  WHERE NOT EXISTS (SELECT 1 FROM landing p WHERE p.id = l.parent_id)
  UNION ALL
  SELECT l.id, r.length + 1, r.moved OR l.moved
  FROM run r JOIN landing l ON l.parent_id = r.id
)
SELECT coalesce(max(length) FILTER (WHERE moved), 0)::int AS run FROM run;

-- name: MoveLevelEntries :many
-- Move to of L-8, one batch: at most batch_size live entries of one level in one collection take
-- another level of their shape (null is the shape's system level). What a batch moved no longer
-- matches, so the next batch - or one retried after a failure - takes up where the last committed
-- one ended. Trashed entries keep their level and come back hidden. The level is a CASE, as
-- wi_by_level_idx keys it: a COALESCE is no index condition under row-level security.
UPDATE work_item SET level = sqlc.narg('to_level')::text, version = version + 1,
  updated_at = sqlc.arg('updated_at')::timestamptz
WHERE tenant_id = current_tenant_id() AND collection_id = sqlc.arg('collection_id')::uuid
  AND type = sqlc.arg('shape')::item_type AND CASE WHEN level IS NULL THEN '' ELSE level END = sqlc.arg('from_level')::text
  AND deleted_at IS NULL
  AND id IN (
    SELECT id FROM work_item
    WHERE tenant_id = current_tenant_id() AND collection_id = sqlc.arg('collection_id')::uuid
      AND type = sqlc.arg('shape')::item_type AND CASE WHEN level IS NULL THEN '' ELSE level END = sqlc.arg('from_level')::text
      AND deleted_at IS NULL
    ORDER BY id LIMIT sqlc.arg('batch_size')::int
  )
RETURNING id, version;

-- name: LockWorkItem :one
-- Holds one entry's row until the transaction ends: a parent in another place is judged against the
-- walk upwards (PartOfChain) under this lock, so two writes cannot close a loop between them.
SELECT wi.id FROM work_item wi WHERE wi.id = sqlc.arg('id')::uuid FOR UPDATE;

-- name: PartOfChain :many
-- The walk upwards from one entry, each step to its tree parent or else its parent in another place,
-- the entry itself first: a loop can run through both kinds (links.cycle). At most 30 rows; a last
-- row that is not the top tells the caller the walk did not end.
WITH RECURSIVE chain (id, up, step) AS (
  SELECT wi.id, coalesce(wi.parent_id, wi.part_of_id), 1
  FROM work_item wi WHERE wi.id = sqlc.arg('start_id')::uuid
  UNION ALL
  SELECT wi.id, coalesce(wi.parent_id, wi.part_of_id), c.step + 1
  FROM chain c JOIN work_item wi ON wi.id = c.up
  WHERE c.step < 30
)
SELECT chain.id, (chain.up IS NULL)::boolean AS top FROM chain ORDER BY chain.step;

-- name: SetWorkItemPartOf :execrows
-- An entry's parent in another place and nothing else; null clears it. An entry with a tree parent
-- is not written (the CHECK would refuse it), so the caller reads that as a conflict.
UPDATE work_item SET
  part_of_id = sqlc.narg('part_of_id')::uuid,
  updated_at = sqlc.arg('updated_at'),
  version    = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version')
  AND (parent_id IS NULL OR sqlc.narg('part_of_id')::uuid IS NULL);

-- name: ChildProgress :many
-- How many of each entry's children are, and how many are done, neither archived nor trashed: the
-- tree half of an entry's progress. readable bounds the children for a reader who sees only entries
-- shared with them; null is every child.
SELECT wi.parent_id::uuid AS parent_id, count(*)::int AS total,
       (count(*) FILTER (WHERE wi.is_completed))::int AS done
FROM work_item wi
WHERE wi.parent_id = ANY(sqlc.arg('ids')::uuid[])
  AND wi.deleted_at IS NULL AND wi.archived_at IS NULL
  AND (sqlc.narg('readable')::uuid[] IS NULL OR wi.id = ANY(sqlc.narg('readable')::uuid[]))
GROUP BY wi.parent_id;

-- name: PartProgress :many
-- The parts naming each entry, by the collection they live in, neither archived nor trashed: the
-- other half of an entry's progress. Per collection, so that the caller drops what the reader may
-- not read before it sums.
SELECT wi.part_of_id::uuid AS part_of_id, wi.collection_id, count(*)::int AS total,
       (count(*) FILTER (WHERE wi.is_completed))::int AS done
FROM work_item wi
WHERE wi.part_of_id = ANY(sqlc.arg('ids')::uuid[])
  AND wi.deleted_at IS NULL AND wi.archived_at IS NULL
GROUP BY wi.part_of_id, wi.collection_id;

-- name: DescendantFigures :many
-- What lies below each entry of a page in the tree, neither archived nor trashed, that the reader
-- may read - inside the whole collections or among readable (data.md §8.2): the path range, which
-- wi_path_idx serves where a LIKE on a computed prefix could not. The first 10 000 in tree order
-- are added up; below counts up to 10 001, so more says the figure was cut. keys are the custom
-- fields added up, under the read projection's visibility, all in the one pass over the subtree:
-- per entry one row of the dates (whole) and one row per key something below holds.
-- The range's top is a column of the page: computed in the condition, left() and || are no
-- index condition under row-level security, and the range would run to the workspace's last
-- path (known-traps.md, "A function under row-level security").
WITH a AS MATERIALIZED (
  SELECT p.id, p.collection_id, p.path, left(p.path, -1) || '0' AS path_end
  FROM work_item p
  WHERE p.tenant_id = current_tenant_id() AND p.id = ANY(sqlc.arg('ids')::uuid[])
)
SELECT a.id::uuid AS id, f.whole::boolean AS whole, coalesce(f.key, '')::text AS key,
       f.below::int AS below, f.valued::int AS valued,
       -- Zero where valued is: sqlc reads a cast as never null. Numeric to the end, so that an
       -- amount keeps its digits as aggregateItems keeps them.
       coalesce(f.sum_num, 0)::numeric AS sum_num, coalesce(f.min_num, 0)::numeric AS min_num,
       coalesce(f.max_num, 0)::numeric AS max_num,
       f.min_start::timestamptz AS min_start, f.max_start::timestamptz AS max_start,
       f.min_due::timestamptz AS min_due, f.max_due::timestamptz AS max_due
FROM a
CROSS JOIN LATERAL (
  -- A row below holding several keys stands once per key: the whole row's max and min do not
  -- change by it, and each key's row counts its own values alone.
  SELECT grouping(v.key) = 1 AS whole, v.key,
         max(s.n) AS below,
         count(v.num) FILTER (WHERE s.n <= 10000) AS valued,
         sum(v.num) FILTER (WHERE s.n <= 10000) AS sum_num,
         min(v.num) FILTER (WHERE s.n <= 10000) AS min_num,
         max(v.num) FILTER (WHERE s.n <= 10000) AS max_num,
         min(s.start_at) FILTER (WHERE s.n <= 10000) AS min_start,
         max(s.start_at) FILTER (WHERE s.n <= 10000) AS max_start,
         min(s.due_at) FILTER (WHERE s.n <= 10000) AS min_due,
         max(s.due_at) FILTER (WHERE s.n <= 10000) AS max_due
  FROM (
    -- Numbered after the limit, so the window never runs over more than 10 001 rows. Tree
    -- order is the paths' bytes, in which an entry stands before its subtree.
    SELECT x.id, x.collection_id, x.start_at, x.due_at, row_number() OVER (ORDER BY x.path COLLATE "C") AS n
    FROM (
      SELECT d.id, d.collection_id, d.path, d.start_at, d.due_at
      FROM work_item d
      WHERE d.tenant_id = current_tenant_id()
        AND d.path ~>=~ a.path AND d.path ~<~ a.path_end
        AND d.id <> a.id AND d.deleted_at IS NULL AND d.archived_at IS NULL
        -- An entry's subtree lies in its own collection, so the collection is asked of a: no
        -- index on d serves the bound, and the path range stays the one way in.
        AND (a.collection_id = ANY(sqlc.arg('whole')::uuid[]) OR d.id = ANY(sqlc.arg('readable')::uuid[]))
      ORDER BY d.path COLLATE "C"
      LIMIT 10001
    ) x
  ) s
  LEFT JOIN LATERAL (
    SELECT cfd.key, efv.num
    FROM entry_field_value efv
    JOIN custom_field_definition cfd ON cfd.tenant_id = efv.tenant_id AND cfd.id = efv.definition_id
    WHERE cardinality(sqlc.arg('keys')::text[]) > 0
      AND efv.tenant_id = current_tenant_id() AND efv.entry_id = s.id AND efv.num IS NOT NULL
      AND cfd.key = ANY(sqlc.arg('keys')::text[]) AND cfd.deleted_at IS NULL
      AND (cfd.collection_id = s.collection_id OR cfd.collection_id IS NULL)
  ) v ON true
  GROUP BY GROUPING SETS ((), (v.key))
) f
WHERE f.below IS NOT NULL AND (f.whole OR f.key IS NOT NULL);

-- name: ListWorkItemParts :many
-- The parts naming one entry in the collections the reader may read, neither archived nor trashed,
-- in their order: the same keyset as ListWorkItems.
SELECT
  wi.id, wi.tenant_id, wi.collection_id, wi.type, wi.parent_id, wi.path, wi.depth, wi.title,
  wi.amount, wi.notes, wi.is_completed, wi.completed_at, wi.completed_by, wi.completion_count,
  wi.bucket_id, wi.order_key,
  wi.assignee_id, wi.start_at, wi.due_at, wi.due_date_only, wi.due_time_zone,
  wi.cover_kind, wi.cover_color_token, wi.cover_media_id,
  -- The visible custom fields, exactly as FindWorkItem computes them and for the same reason.
  (SELECT coalesce(jsonb_object_agg(kv.key, kv.value), '{}'::jsonb)
     FROM jsonb_each(wi.custom_fields) AS kv
    WHERE EXISTS (
      SELECT 1 FROM custom_field_definition cfd
       WHERE cfd.deleted_at IS NULL
         AND cfd.id = (wi.custom_field_refs ->> kv.key)::uuid
         AND (cfd.collection_id IS NULL OR cfd.collection_id = wi.collection_id
              OR cfd.collection_id = (SELECT hub.parent_id FROM container hub WHERE hub.id = wi.collection_id))
    ))::jsonb AS custom_fields,
  wi.content_language, wi.calendar_uid, wi.recurrence_rule_id, wi.recurrence_source_id,
  wi.origin_jumble_id,
  rt.pending_until AS retention_pending_until, rt.rule_id AS retention_rule_id,
  rt.action AS retention_action, rt.blocked_by AS retention_blocked_by,
  wi.archived_at, wi.deleted_at, wi.trash_batch_id, wi.created_by, wi.created_at, wi.updated_at,
  wi.version, wi.number, wi.entry_type, wi.status, wi.level, wi.part_of_id
FROM work_item wi
LEFT JOIN work_item_retention rt ON rt.tenant_id = wi.tenant_id AND rt.item_id = wi.id
WHERE wi.part_of_id = sqlc.arg('part_of_id')::uuid
  AND wi.collection_id = ANY(sqlc.arg('collections')::uuid[])
  AND wi.deleted_at IS NULL AND wi.archived_at IS NULL
  AND (
    sqlc.narg('cursor_order_key')::text IS NULL
    OR (wi.order_key COLLATE "C", wi.id)
       > (sqlc.narg('cursor_order_key')::text COLLATE "C", sqlc.narg('cursor_id')::uuid)
  )
ORDER BY wi.order_key COLLATE "C", wi.id
LIMIT sqlc.arg('page_size');

-- name: SetWorkItemOrderKey :execrows
-- A reorder within one level: the rank and the column, which is the whole of what drag and drop
-- changes. The column is written although a plain reorder keeps it: a card dragged to another column
-- of the same board stays on its level, and a statement that left the column out would drop that half
-- of the move.
UPDATE work_item SET
  order_key  = sqlc.arg('order_key'),
  bucket_id  = sqlc.narg('bucket_id')::uuid,
  updated_at = sqlc.arg('updated_at'),
  version    = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: OrderKeyNeighbours :one
-- The two ranks a new position sits between: the rank of the item to go before, and the greatest rank below
-- it in the same level.
--
-- Both come back as the empty string when there is nothing there, which is what the ordering service reads as
-- "no bound" - before everything, or after everything. Asking the database for both in one row rather than
-- computing one from a list keeps the answer consistent with what is stored at the moment it is asked.
--
-- COLLATE "C" on the comparison and nowhere else it could disagree: a rank key is a fractional index whose
-- scheme rests on byte order, and a database created en_US.utf8 on glibc would order it differently from the
-- domain that produced it.
--
-- The level is (collection, parent), and the parent is compared with IS NOT DISTINCT FROM so that an absent
-- one means the items directly in the collection rather than no filter at all.
--
-- "Exclude nothing" has to be expressible, because a create has no row to leave out: the parameter is
-- nullable and the comparison is IS DISTINCT FROM. With `<>` a NULL there is a predicate that is NULL
-- for every row, which empties this list and reports an anchor that is present as missing.
-- The greatest rank below is the first row read backwards from wi_level_order_idx, bounded by the
-- anchor - or by a bound above every rank, chr(1114111), when there is none - rather than a max over
-- the whole level; the parent is spelled as LastWorkItemOrderKey spells it, for the same reason.
WITH anchor AS (
  SELECT wi.order_key
  FROM work_item wi
  WHERE wi.id = sqlc.narg('before_id')::uuid
    AND wi.collection_id = sqlc.arg('collection_id')::uuid
    AND (wi.parent_id = sqlc.narg('parent_id')::uuid
         OR (sqlc.narg('parent_id')::uuid IS NULL AND wi.parent_id IS NULL))
    AND wi.deleted_at IS NULL
    AND wi.id IS DISTINCT FROM sqlc.narg('moving_id')::uuid
)
SELECT
  coalesce((SELECT order_key FROM anchor), '')::text AS next_key,
  coalesce((
    SELECT wi.order_key
    FROM work_item wi
    WHERE wi.collection_id = sqlc.arg('collection_id')::uuid
      AND (wi.parent_id = sqlc.narg('parent_id')::uuid
           OR (sqlc.narg('parent_id')::uuid IS NULL AND wi.parent_id IS NULL))
      AND wi.deleted_at IS NULL
      AND wi.id IS DISTINCT FROM sqlc.narg('moving_id')::uuid
      AND wi.order_key COLLATE "C"
          < coalesce((SELECT order_key FROM anchor), chr(1114111)) COLLATE "C"
    ORDER BY wi.order_key COLLATE "C" DESC, wi.id DESC
    LIMIT 1
  ), '')::text AS previous_key;

-- name: CountOpenItemsByAssignee :many
-- LEAST_LOADED's material: how many open entries each candidate carries, tenant-wide,
-- because a person's load does not stop at a collection's edge. Open means not completed, not in
-- the trash, and not archived by its own stamp - the inherited archive of an ancestor is not
-- consulted, which overcounts a dormant subtree's entries rather than paying a recursive walk on
-- every create. Candidates with no open entry are simply absent from the answer; the caller reads
-- an absent key as zero.
SELECT assignee_id, COUNT(*) AS open_items
FROM work_item
WHERE assignee_id = ANY(sqlc.arg('account_ids')::uuid[])
  AND is_completed = false
  AND deleted_at IS NULL
  AND archived_at IS NULL
GROUP BY assignee_id;

-- name: SetWorkItemCover :execrows
-- The cover, set or cleared, under the same optimistic lock every write to this row takes. Its
-- own statement for the reason the assignee has one: a cover is one decision about one field,
-- and spending a rename's version on it would be a version nobody asked for. The consistency of
-- the three columns is the table's CHECK (migration 0013), so a statement that half-set a cover
-- would be refused by the database.
UPDATE work_item SET
  cover_kind        = sqlc.narg('cover_kind'),
  cover_color_token = sqlc.narg('cover_color_token'),
  cover_media_id    = sqlc.narg('cover_media_id'),
  updated_at        = sqlc.arg('updated_at'),
  version           = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: SetWorkItemCustomField :execrows
-- One key of the entry's custom field document, under the same optimistic lock every write to this
-- row takes. One key rather than the whole document, and that is a data-safety decision as much as
-- a merge one: the row may hold values whose definitions were deleted - visible to no read, but
-- kept - and a write that replaced the document with what a read answered would erase them. The
-- ref travels in the same statement, because a value and the identity of the definition it was
-- written under are one fact: written apart, a crash between the two would leave a value no read
-- can ever judge. A NULL value removes the key and its ref - "cleared" has one spelling, since the
-- reads cannot tell a stored null from an absent key. The version predicate is what makes two
-- devices writing two different keys resolve rather than overwrite.
UPDATE work_item SET
  custom_fields = CASE
    WHEN sqlc.narg('value')::jsonb IS NULL THEN custom_fields - sqlc.arg('key')::text
    ELSE jsonb_set(custom_fields, ARRAY[sqlc.arg('key')::text], sqlc.narg('value')::jsonb, true)
  END,
  custom_field_refs = CASE
    WHEN sqlc.narg('value')::jsonb IS NULL THEN custom_field_refs - sqlc.arg('key')::text
    ELSE jsonb_set(custom_field_refs, ARRAY[sqlc.arg('key')::text],
                   to_jsonb(sqlc.arg('definition_id')::uuid::text), true)
  END,
  updated_at = sqlc.arg('updated_at'),
  version    = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: ClaimDueSoonItems :many
-- The entries whose deadline has come within the lead and have not been announced yet, claimed and
-- stamped in one statement.
--
-- The stamp is the side row (F-10), and writing it is what makes the announcement exactly-once:
-- the insert either creates the row, or meets one and stamps it only while it is still unstamped -
-- ON CONFLICT locks the row it meets and judges its latest version, so of two passes over the
-- same entry (another leader, a retried job) one stamps and the other gets nothing back. An entry
-- whose overdue announcement came first already has a row, which is why this is DO UPDATE ... WHERE
-- and not DO NOTHING. The entry is locked as before, so a new due date (SetWorkItemDueDate) waits
-- for the claim or is skipped by it, never stamped for the deadline it replaced.
--
-- Only open entries: something completed, trashed or archived is not approaching anything, which
-- is also what the index this runs on (wi_due_open_idx) is partial over.
WITH due AS (
  SELECT wi.id, wi.tenant_id, wi.collection_id, wi.due_at, wi.due_date_only, wi.due_time_zone
  FROM work_item wi
  WHERE wi.due_at IS NOT NULL
    AND wi.due_at <= sqlc.arg('threshold')
    AND wi.deleted_at IS NULL AND wi.archived_at IS NULL AND wi.is_completed = false
    AND NOT EXISTS (
      SELECT 1 FROM work_item_announcement a
      WHERE a.tenant_id = wi.tenant_id AND a.item_id = wi.id AND a.due_soon_announced_at IS NOT NULL)
  ORDER BY wi.due_at
  LIMIT sqlc.arg('batch_size')
  FOR UPDATE OF wi SKIP LOCKED
), stamped AS (
  INSERT INTO work_item_announcement AS a (tenant_id, item_id, due_soon_announced_at)
  SELECT due.tenant_id, due.id, sqlc.arg('now')::timestamptz FROM due
  ON CONFLICT (tenant_id, item_id) DO UPDATE SET due_soon_announced_at = EXCLUDED.due_soon_announced_at
  WHERE a.due_soon_announced_at IS NULL
  RETURNING a.item_id
)
SELECT due.id, due.tenant_id, due.collection_id, due.due_at, due.due_date_only, due.due_time_zone
FROM due
JOIN stamped ON stamped.item_id = due.id;

-- name: ClaimOverdueItems :many
-- The same scan for the deadline itself: entries whose date has passed with the work not done.
WITH due AS (
  SELECT wi.id, wi.tenant_id, wi.collection_id, wi.due_at, wi.due_date_only, wi.due_time_zone
  FROM work_item wi
  WHERE wi.due_at IS NOT NULL
    AND wi.due_at <= sqlc.arg('now')
    AND wi.deleted_at IS NULL AND wi.archived_at IS NULL AND wi.is_completed = false
    AND NOT EXISTS (
      SELECT 1 FROM work_item_announcement a
      WHERE a.tenant_id = wi.tenant_id AND a.item_id = wi.id AND a.overdue_announced_at IS NOT NULL)
  ORDER BY wi.due_at
  LIMIT sqlc.arg('batch_size')
  FOR UPDATE OF wi SKIP LOCKED
), stamped AS (
  INSERT INTO work_item_announcement AS a (tenant_id, item_id, overdue_announced_at)
  SELECT due.tenant_id, due.id, sqlc.arg('now')::timestamptz FROM due
  ON CONFLICT (tenant_id, item_id) DO UPDATE SET overdue_announced_at = EXCLUDED.overdue_announced_at
  WHERE a.overdue_announced_at IS NULL
  RETURNING a.item_id
)
SELECT due.id, due.tenant_id, due.collection_id, due.due_at, due.due_date_only, due.due_time_zone
FROM due
JOIN stamped ON stamped.item_id = due.id;

-- name: NextDueAnnouncement :one
-- When this tenant next owes an announcement: the lead before a deadline that has not been
-- announced as approaching, or the deadline itself where only the overdue announcement is left.
-- NULL when it owes none, which is half of what lets the firing job finish.
SELECT min(
  CASE WHEN a.due_soon_announced_at IS NULL
       THEN wi.due_at - make_interval(secs => sqlc.arg('lead_seconds')::double precision)
       ELSE wi.due_at
  END
)::timestamptz AS next_at
FROM work_item wi
LEFT JOIN work_item_announcement a ON a.tenant_id = wi.tenant_id AND a.item_id = wi.id
WHERE wi.due_at IS NOT NULL
  AND wi.deleted_at IS NULL AND wi.archived_at IS NULL AND wi.is_completed = false
  AND (a.due_soon_announced_at IS NULL OR a.overdue_announced_at IS NULL);

-- name: SetWorkItemOrigin :execrows
-- The provenance a conversion records: which jumble entry this item came from. Set exactly
-- once - the guard is in the WHERE, so a second writer changes nothing - and never cleared: where
-- an item came from does not stop being true.
UPDATE work_item
SET origin_jumble_id = sqlc.arg('origin_jumble_id')
WHERE id = sqlc.arg('id') AND origin_jumble_id IS NULL AND deleted_at IS NULL;

-- name: ListPrivateHubs :many
-- The workspace's private hubs as an administrator may see them (ADR-0073 §3): whose - the
-- accounts holding OWNER on the hub itself - and how much, never a name. Trashed ones included,
-- with their stamp, because "a person left and the hub is going" is what the list is for.
SELECT
  h.id, h.created_at, h.deleted_at,
  coalesce((
    SELECT array_agg(m.account_id ORDER BY m.account_id)
    FROM membership m
    WHERE m.scope_type = 'HUB' AND m.scope_id = h.id AND m.role = 'OWNER' AND m.account_id IS NOT NULL
  ), '{}')::uuid[] AS owners,
  (SELECT count(*) FROM container c WHERE c.parent_id = h.id) AS collections,
  (SELECT count(*) FROM work_item w JOIN container c ON c.id = w.collection_id
    WHERE c.parent_id = h.id) AS entries,
  coalesce((
    SELECT sum(mo.byte_size)
    FROM item_attachment a
    JOIN media_object mo ON mo.id = a.media_id
    JOIN work_item w ON w.id = a.item_id
    JOIN container c ON c.id = w.collection_id
    WHERE c.parent_id = h.id
  ), 0)::bigint AS attachment_bytes
FROM container h
WHERE h.type = 'HUB' AND h.private
ORDER BY h.created_at, h.id;

-- name: OrphanedPrivateHubs :many
-- The private hubs, not in the trash, that no member is left in (ADR-0073 §5): no account that is
-- neither anonymised nor deleted holds a role on the hub, on a collection in it, or on an entry in
-- one. Groups are not asked - none may hold a role there (identity.md §22). `named` narrows it to
-- the hubs the named hubs, collections or entries sit under; null asks about every private hub,
-- which is the retention pass's catch-all.
SELECT h.id
FROM container h
WHERE h.type = 'HUB' AND h.private AND h.deleted_at IS NULL
  AND (
    sqlc.narg('named')::uuid[] IS NULL
    OR h.id IN (
      SELECT CASE WHEN c.type = 'HUB' THEN c.id ELSE c.parent_id END
      FROM container c WHERE c.id = ANY(sqlc.narg('named')::uuid[])
      UNION ALL
      SELECT col.parent_id
      FROM work_item w JOIN container col ON col.id = w.collection_id
      WHERE w.id = ANY(sqlc.narg('named')::uuid[])
    )
  )
  AND NOT EXISTS (
    SELECT 1
    FROM membership m
    JOIN account a ON a.id = m.account_id
    WHERE a.status <> 'ANONYMIZED' AND a.deleted_at IS NULL
      AND (
        (m.scope_type = 'HUB' AND m.scope_id = h.id)
        OR (m.scope_type = 'COLLECTION'
            AND m.scope_id IN (SELECT c.id FROM container c WHERE c.parent_id = h.id))
        OR (m.scope_type = 'ITEM'
            AND m.scope_id IN (
              SELECT w.id FROM work_item w JOIN container c ON c.id = w.collection_id
              WHERE c.parent_id = h.id))
      )
  )
ORDER BY h.id;

-- name: LockContainers :exec
-- Takes the named containers' rows for the rest of the transaction. A grant on a hub or below it
-- takes the same row (LockHubOf), so "no member is left", asked again after this, sees a grant that
-- committed meanwhile.
SELECT id FROM container WHERE id = ANY(sqlc.arg('ids')::uuid[]) ORDER BY id FOR UPDATE;

-- name: PrivateHubsHeldBy :many
-- The private hubs, not in the trash, the account holds a role on, on a collection in, or on an
-- entry in: what an erasure asks before the account's memberships go with it.
SELECT DISTINCT h.id
FROM membership m
JOIN container h ON h.type = 'HUB' AND h.private AND h.deleted_at IS NULL
WHERE m.account_id = sqlc.arg('account_id')::uuid
  AND (
    (m.scope_type = 'HUB' AND m.scope_id = h.id)
    OR (m.scope_type = 'COLLECTION'
        AND m.scope_id IN (SELECT c.id FROM container c WHERE c.parent_id = h.id))
    OR (m.scope_type = 'ITEM'
        AND m.scope_id IN (
          SELECT w.id FROM work_item w JOIN container c ON c.id = w.collection_id
          WHERE c.parent_id = h.id))
  )
ORDER BY h.id;

-- name: WorkspaceOwners :many
-- The persons holding OWNER on the workspace itself, directly or through a group, who can still be
-- told something: told when a private hub lost its last member (ADR-0073 §5).
SELECT a.id
FROM account a
WHERE a.kind = 'USER' AND a.status <> 'ANONYMIZED' AND a.deleted_at IS NULL
  AND (
    EXISTS (
      SELECT 1 FROM membership m
      WHERE m.account_id = a.id AND m.scope_type = 'TENANT' AND m.role = 'OWNER'
    )
    OR EXISTS (
      SELECT 1 FROM membership m
      JOIN account_group_member g ON g.group_id = m.group_id
      WHERE g.account_id = a.id AND m.scope_type = 'TENANT' AND m.role = 'OWNER'
    )
  )
ORDER BY a.id;

-- name: InsertPrivateHubAccess :exec
-- The workspace owner's emergency access to a private hub (ADR-0073 §4): who, why, and the hour.
INSERT INTO private_hub_access (id, tenant_id, hub_id, opened_by, reason, opened_at, ends_at)
VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.arg('hub_id'), sqlc.arg('opened_by'),
  sqlc.arg('reason'), sqlc.arg('opened_at'), sqlc.arg('ends_at')
);

-- name: RunningPrivateHubAccess :many
-- The access this person opened on this hub that has not ended. At most one: a second is refused
-- while the first runs, under the hub's row (LockHubOf).
SELECT id, tenant_id, hub_id, opened_by, reason, opened_at, ends_at
FROM private_hub_access
WHERE hub_id = sqlc.arg('hub_id')::uuid
  AND opened_by = sqlc.arg('opened_by')::uuid
  AND ends_at > sqlc.arg('now')::timestamptz
ORDER BY opened_at DESC
LIMIT 1;

-- name: HubsOpenedFor :many
-- Of the named hubs, those the account holds a running emergency access to: what the authoriser
-- asks once a private hub is on a path (identity.md §22).
SELECT DISTINCT hub_id
FROM private_hub_access
WHERE opened_by = sqlc.arg('account_id')::uuid
  AND hub_id = ANY(sqlc.arg('hub_ids')::uuid[])
  AND ends_at > sqlc.arg('now')::timestamptz;

-- name: ListPrivateHubAccesses :many
-- Every emergency access to one hub, newest first: the members' record of who opened it and why.
SELECT id, tenant_id, hub_id, opened_by, reason, opened_at, ends_at
FROM private_hub_access
WHERE hub_id = sqlc.arg('hub_id')::uuid
ORDER BY opened_at DESC, id DESC
LIMIT sqlc.arg('page_size');

-- name: PrivateHubMembers :many
-- The members of a private hub as ADR-0073 §5 counts them: accounts, neither anonymised nor
-- deleted, holding a role on the hub, on a collection in it, or on an entry in one. Groups are not
-- asked - none may hold a role there (identity.md §22).
SELECT DISTINCT a.id
FROM membership m
JOIN account a ON a.id = m.account_id
WHERE a.status <> 'ANONYMIZED' AND a.deleted_at IS NULL
  AND (
    (m.scope_type = 'HUB' AND m.scope_id = sqlc.arg('hub_id')::uuid)
    OR (m.scope_type = 'COLLECTION'
        AND m.scope_id IN (SELECT c.id FROM container c WHERE c.parent_id = sqlc.arg('hub_id')::uuid))
    OR (m.scope_type = 'ITEM'
        AND m.scope_id IN (
          SELECT w.id FROM work_item w JOIN container c ON c.id = w.collection_id
          WHERE c.parent_id = sqlc.arg('hub_id')::uuid))
  )
ORDER BY a.id;

-- name: EmergencyNoticesFor :many
-- The emergency accesses a person was told of since a moment, from their own notification
-- records, whatever the mail did: what the web app shows a person without a mailbox (ADR-0073 §4).
-- Each with the person's own confirmation, if any; nobody else's.
SELECT x.id, x.tenant_id, x.hub_id, x.opened_by, x.reason, x.opened_at, x.ends_at,
       k.acknowledged_at
FROM notification n
JOIN private_hub_access x ON x.id = n.private_hub_access_id
LEFT JOIN private_hub_access_acknowledgement k
  ON k.tenant_id = x.tenant_id AND k.access_id = x.id AND k.account_id = n.recipient_id
WHERE n.recipient_id = sqlc.arg('recipient_id')::uuid
  AND n.category = 'EMERGENCY_ACCESS'
  AND x.opened_at >= sqlc.arg('since')::timestamptz
ORDER BY x.opened_at DESC, x.id DESC;

-- name: AcknowledgePrivateHubAccess :execrows
-- A member's confirmation of an access they were told of, written once: a second finds the row and
-- writes nothing, so the caller knows whether this was the first.
INSERT INTO private_hub_access_acknowledgement (tenant_id, access_id, account_id, acknowledged_at)
VALUES (current_tenant_id(), sqlc.arg('access_id')::uuid, sqlc.arg('account_id')::uuid,
        sqlc.arg('acknowledged_at')::timestamptz)
ON CONFLICT (tenant_id, access_id, account_id) DO NOTHING;

-- name: FindPrivateHubAccess :one
-- One emergency access with its hub's name: what the members' mail says at delivery.
SELECT x.id, x.tenant_id, x.hub_id, x.opened_by, x.reason, x.opened_at, x.ends_at, h.name AS hub_name
FROM private_hub_access x
JOIN container h ON h.id = x.hub_id
WHERE x.id = sqlc.arg('id')::uuid;
