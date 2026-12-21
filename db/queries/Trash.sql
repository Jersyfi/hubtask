-- The trash and the archive: the statements that move rows between the two lifecycle stamps, and
-- the ones that read and finally remove what is in the trash.
--
-- Their own file rather than more of Work.sql, because they are one subject with one invariant
-- running through all of them - the batch identifier every row of one deletion shares (I-C2) - and
-- because the file that holds the live tree's reads should not be where somebody looks for a delete.
--
-- The tenant is never a parameter here either: it comes from the transaction's own context through
-- current_tenant_id(), which is the value row level security compares against.

-- name: SetWorkItemArchived :execrows
-- The archive stamp on one item, set or cleared. One statement for both directions, because they
-- differ in the value and in nothing else.
--
-- Only this row. Archiving is a decision about one entry and does not descend: a work package under
-- an archived task stays writable, unlike a collection under an archived hub, because an item's
-- children are entries in their own right rather than a level of the structure (I-C3 is about
-- containers). Optimistic locking in the WHERE clause, as everywhere.
UPDATE work_item SET
  archived_at = sqlc.narg('archived_at'),
  updated_at  = sqlc.arg('updated_at'),
  version     = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: SetWorkItemTrashed :execrows
-- The deletion stamp on the row the caller actually read, set or cleared, with the batch it belongs
-- to. Both columns move together: a stamp without a batch could not be restored as part of anything,
-- and a batch without a stamp is a row that is not in the trash claiming to be part of a deletion.
--
-- This row alone, and it is excluded from the two statements below for the reason
-- SetWorkItemPlacement is excluded from MoveWorkItemSubtree: one deletion moves one version on the
-- row the optimistic lock is on, and writing it twice would be an artefact of splitting the work in
-- two rather than a design.
UPDATE work_item SET
  deleted_at      = sqlc.narg('deleted_at'),
  trash_batch_id  = sqlc.narg('trash_batch_id'),
  -- Set and cleared with the stamp, like the batch beside it: an actor without a deletion is a row
  -- claiming somebody deleted something that is not deleted.
  deleted_by_type = sqlc.narg('deleted_by_type'),
  deleted_by_id   = sqlc.narg('deleted_by_id'),
  updated_at      = sqlc.arg('updated_at'),
  version         = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: TrashWorkItemDescendants :execrows
-- Everything below one item goes into the trash with it, under the same batch.
--
-- `LIKE prefix || '%'` rather than starts_with, because that is the form wi_path_idx
-- (tenant_id, path text_pattern_ops) serves as an index scan. A path is built from UUIDs and
-- separators, so there is nothing in the data for a `%` or a `_` to do.
--
-- `deleted_at IS NULL` is the whole of invariant I-C2's second half: a descendant already in the
-- trash from an earlier, separate deletion keeps that deletion. Adopting it into this batch would
-- restart its retention period and make a restore of this batch bring back something nobody deleted
-- this time.
UPDATE work_item SET
  deleted_at      = sqlc.arg('deleted_at'),
  trash_batch_id  = sqlc.arg('trash_batch_id')::uuid,
  -- The batch's actor, on every row of it: one person deleted one thing, and the subtree that went
  -- with it was not deleted by somebody else.
  deleted_by_type = sqlc.narg('deleted_by_type'),
  deleted_by_id   = sqlc.narg('deleted_by_id'),
  updated_at      = sqlc.arg('updated_at'),
  version         = version + 1
WHERE path LIKE sqlc.arg('prefix')::text || '%'
  AND id <> sqlc.arg('item_id')::uuid
  AND deleted_at IS NULL;

-- name: RestoreWorkItemBatch :execrows
-- The way back: every item of one deletion, taken out of the trash together.
--
-- Keyed on the batch and not on a path, which is what makes a restore exactly reverse the deletion it
-- undoes. A subtree that has grown a younger, separate deletion inside it since would otherwise come
-- back whole, and a subtree that has been moved apart in the meantime would not come back at all.
--
-- It serves a container's deletion as well as an item's: the items of a trashed collection carry the
-- container batch, so this is the statement that gives them back too.
UPDATE work_item SET
  deleted_at      = NULL,
  trash_batch_id  = NULL,
  deleted_by_type = NULL,
  deleted_by_id   = NULL,
  updated_at      = sqlc.arg('updated_at'),
  version         = version + 1
WHERE trash_batch_id = sqlc.arg('trash_batch_id')::uuid
  AND id <> sqlc.arg('item_id')::uuid;

-- name: SetContainerTrashed :execrows
-- The deletion stamp on the hub or collection the caller read, set or cleared, with its batch.
UPDATE container SET
  deleted_at      = sqlc.narg('deleted_at'),
  trash_batch_id  = sqlc.narg('trash_batch_id'),
  -- Set and cleared with the stamp, like the batch beside it: an actor without a deletion is a row
  -- claiming somebody deleted something that is not deleted.
  deleted_by_type = sqlc.narg('deleted_by_type'),
  deleted_by_id   = sqlc.narg('deleted_by_id'),
  updated_at      = sqlc.arg('updated_at'),
  version         = version + 1
WHERE id = sqlc.arg('id')::uuid AND version = sqlc.arg('expected_version');

-- name: TrashCollectionsOfHub :many
-- A hub's collections go into the trash with it, under the same batch (I-C2).
--
-- It returns the identifiers rather than a count, because they are needed twice afterwards: the items
-- of those collections are the next statement's argument, and each collection is announced separately
-- to offline clients - a device that subscribes to one collection rather than to the hub would
-- otherwise never learn that its collection is gone (offline-sync.md §3.1).
--
-- `deleted_at IS NULL` for the reason it is on the item statement: a collection already in the trash
-- keeps its own deletion, and is therefore not in this batch and not in this answer.
UPDATE container SET
  deleted_at      = sqlc.arg('deleted_at'),
  trash_batch_id  = sqlc.arg('trash_batch_id')::uuid,
  -- The batch's actor, on every row of it: one person deleted one thing, and the subtree that went
  -- with it was not deleted by somebody else.
  deleted_by_type = sqlc.narg('deleted_by_type'),
  deleted_by_id   = sqlc.narg('deleted_by_id'),
  updated_at      = sqlc.arg('updated_at'),
  version         = version + 1
WHERE parent_id = sqlc.arg('hub_id')::uuid
  AND deleted_at IS NULL
RETURNING id;

-- name: TrashItemsOfCollections :execrows
-- Every item of the collections a container's deletion covers, under the same batch.
--
-- The whole of each collection in one statement, at every level: an item's collection is denormalised
-- onto every row of its subtree (domain-model.md §3.4), so there is no walk to do here - which is
-- what keeps deleting a hub a fixed number of statements rather than one per level.
UPDATE work_item SET
  deleted_at      = sqlc.arg('deleted_at'),
  trash_batch_id  = sqlc.arg('trash_batch_id')::uuid,
  -- The batch's actor, on every row of it: one person deleted one thing, and the subtree that went
  -- with it was not deleted by somebody else.
  deleted_by_type = sqlc.narg('deleted_by_type'),
  deleted_by_id   = sqlc.narg('deleted_by_id'),
  updated_at      = sqlc.arg('updated_at'),
  version         = version + 1
WHERE collection_id = ANY(sqlc.arg('collection_ids')::uuid[])
  AND deleted_at IS NULL;

-- name: RestoreContainerBatch :many
-- The containers of one deletion, taken out of the trash together. Returns what came back, for the
-- same reason the trashing statement does: each one is announced separately.
UPDATE container SET
  deleted_at      = NULL,
  trash_batch_id  = NULL,
  deleted_by_type = NULL,
  deleted_by_id   = NULL,
  updated_at      = sqlc.arg('updated_at'),
  version         = version + 1
WHERE trash_batch_id = sqlc.arg('trash_batch_id')::uuid
  AND id <> sqlc.arg('container_id')::uuid
RETURNING id;

-- name: ListTrash :many
-- What is in the trash, newest deletion first.
--
-- One row per deletion rather than one per deleted row: a hub with two hundred entries under it went
-- into the trash as one act and comes back as one act, so listing its subtree would be two hundred
-- lines describing one decision. The row this returns is the batch's root - the thing a person
-- deleted - and the batch identifier beside it is what restores the rest.
--
-- The root is found by asking each row whether its parent is in the same batch. It is not, exactly
-- when the row is where the deletion started: a collection whose hub was deleted with it carries the
-- hub's batch, an item whose collection or parent item was deleted with it carries theirs, and both
-- are therefore dropped. `IS DISTINCT FROM` rather than `<>`, so that a row whose parent is not in
-- the trash at all - a NULL on the joined side - counts as a root rather than as unknown.
--
-- `hub_id` is the level the permission question is asked at. A membership held at a hub applies
-- downwards (domain-model.md §3.2), so an entry that named only its collection could not be shown to
-- somebody whose right sits on the hub above it - and the trash is the one view that spans hubs, so
-- there is no path parameter to read it from. For a hub it is null: the hub is its own level.
--
-- Every branch reads through its table's partial trash index, and the joins are primary key
-- lookups.
--
-- The keyset is (deleted_at, id) descending, which is the order the page is in. A UNION of several
-- tables cannot be walked by an index alone, so the sort is real - bounded by the size of the trash,
-- which is bounded in turn by the retention period that empties it.
SELECT kind, id, trash_batch_id, deleted_at, deleted_by_type, deleted_by_id, title, subtype,
       hub_id, collection_id, parent_id, version
FROM (
  SELECT
    'CONTAINER'::text AS kind,
    c.id              AS id,
    c.trash_batch_id  AS trash_batch_id,
    c.deleted_at      AS deleted_at,
    c.deleted_by_type AS deleted_by_type,
    c.deleted_by_id   AS deleted_by_id,
    c.name            AS title,
    c.type::text      AS subtype,
    c.parent_id       AS hub_id,
    NULL::uuid        AS collection_id,
    c.parent_id       AS parent_id,
    c.version         AS version
  FROM container c
  LEFT JOIN container cp ON cp.id = c.parent_id
  WHERE c.deleted_at IS NOT NULL
    AND cp.trash_batch_id IS DISTINCT FROM c.trash_batch_id

  UNION ALL

  SELECT
    'ITEM'::text, i.id, i.trash_batch_id, i.deleted_at, i.deleted_by_type, i.deleted_by_id,
    i.title, i.type::text,
    col.parent_id, i.collection_id, i.parent_id, i.version
  FROM work_item i
  JOIN container col ON col.id = i.collection_id
  LEFT JOIN work_item ip ON ip.id = i.parent_id
  WHERE i.deleted_at IS NOT NULL
    AND col.trash_batch_id IS DISTINCT FROM i.trash_batch_id
    AND ip.trash_batch_id IS DISTINCT FROM i.trash_batch_id

  UNION ALL

  -- A page goes with the pages under it trashed at the same moment (TrashPageSubtree), so the
  -- root is a page whose parent was not trashed at that moment. Its deletion is keyed on the page
  -- itself, which is what its restore takes.
  SELECT
    'PAGE'::text, p.id, p.id, p.deleted_at, p.deleted_by_type, p.deleted_by_id,
    p.title, 'PAGE'::text,
    p.hub_id, NULL::uuid, p.parent_id, p.version
  FROM page p
  LEFT JOIN page pp ON pp.tenant_id = p.tenant_id AND pp.id = p.parent_id
  WHERE p.tenant_id = current_tenant_id()
    AND p.deleted_at IS NOT NULL
    AND pp.deleted_at IS DISTINCT FROM p.deleted_at

  UNION ALL

  SELECT
    'WHITEBOARD'::text, w.id, w.id, w.deleted_at, w.deleted_by_type, w.deleted_by_id,
    w.title, 'WHITEBOARD'::text,
    w.hub_id, NULL::uuid, NULL::uuid, w.version
  FROM whiteboard w
  WHERE w.tenant_id = current_tenant_id()
    AND w.deleted_at IS NOT NULL

  UNION ALL

  -- A goal goes alone, its goals moving up to its parent, so each trashed goal is a root keyed on
  -- itself.
  SELECT
    'GOAL'::text, g.id, g.id, g.deleted_at, g.deleted_by_type, g.deleted_by_id,
    g.title, 'GOAL'::text,
    g.hub_id, NULL::uuid, g.parent_id, g.version
  FROM goal g
  WHERE g.tenant_id = current_tenant_id()
    AND g.deleted_at IS NOT NULL

  UNION ALL

  -- A dashboard goes alone. One that is not shared with its place is listed to its owner alone,
  -- as it is seen outside the trash; one shared with groups too, since who is in them is not
  -- this list's to read.
  SELECT
    'DASHBOARD'::text, d.id, d.id, d.deleted_at, d.deleted_by_type, d.deleted_by_id,
    d.name, 'DASHBOARD'::text,
    d.hub_id, NULL::uuid, NULL::uuid, d.version
  FROM dashboard d
  WHERE d.tenant_id = current_tenant_id()
    AND d.deleted_at IS NOT NULL
    AND (d.sharing = 'SCOPE' OR d.owner_id = sqlc.narg('reader_id')::uuid)

  UNION ALL

  -- A sprint goes alone, only while planned, and sits in its collection; its hub is the
  -- collection's.
  SELECT
    'SPRINT'::text, s.id, s.id, s.deleted_at, s.deleted_by_type, s.deleted_by_id,
    s.name, 'SPRINT'::text,
    sc.parent_id, s.collection_id, NULL::uuid, s.version
  FROM sprint s
  JOIN container sc ON sc.tenant_id = s.tenant_id AND sc.id = s.collection_id
  WHERE s.tenant_id = current_tenant_id()
    AND s.deleted_at IS NOT NULL

  UNION ALL

  SELECT
    'RELEASE'::text, r.id, r.id, r.deleted_at, r.deleted_by_type, r.deleted_by_id,
    r.name, 'RELEASE'::text,
    r.hub_id, NULL::uuid, NULL::uuid, r.version
  FROM release r
  WHERE r.tenant_id = current_tenant_id()
    AND r.deleted_at IS NOT NULL

  UNION ALL

  -- A time record is its person's alone (T-04): listed to them, judged at no place as its own
  -- endpoints are, and named by its note rather than its entry, whose place the person may no
  -- longer read.
  SELECT
    'TIME_RECORD'::text, t.id, t.id, t.deleted_at, t.deleted_by_type, t.deleted_by_id,
    t.note, 'TIME_RECORD'::text,
    NULL::uuid, NULL::uuid, NULL::uuid, t.version
  FROM time_record t
  WHERE t.tenant_id = current_tenant_id()
    AND t.deleted_at IS NOT NULL
    AND t.account_id = sqlc.narg('reader_id')::uuid
) entries
WHERE (
  sqlc.narg('cursor_deleted_at')::timestamptz IS NULL
  OR (deleted_at, id) < (sqlc.narg('cursor_deleted_at')::timestamptz, sqlc.narg('cursor_id')::uuid)
)
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind')::text)
ORDER BY deleted_at DESC, id DESC
LIMIT sqlc.arg('page_size');

-- name: WorkItemSubtreeIDs :many
-- Every identifier in one item's subtree, the item included, oldest path first.
--
-- Read before a hard delete rather than derived from it: each row that goes needs a tombstone and a
-- journal entry of its own (offline-sync.md §7, data-retention.md §5), and a cascade that removed
-- them silently would leave a device free to recreate a purged entry on its next push.
SELECT id
FROM work_item
WHERE path LIKE sqlc.arg('prefix')::text || '%'
ORDER BY path;

-- name: PurgeFieldClocks :exec
-- The merge's bookkeeping goes with the entity it is about: a purged entry's clocks would
-- otherwise decide a merge over an identifier that a tombstone refuses anyway.
DELETE FROM field_clock
WHERE tenant_id = current_tenant_id() AND entity_id = ANY(sqlc.arg('ids')::uuid[]);

-- name: PurgeFieldClocksUnderContainers :exec
-- Before the containers go: a hub's pages and boards and a collection's labels and buckets go with
-- them by cascade, and their clocks with no cascade (each is stamped when it changes). Entries are
-- not here: the purge hands every entry below over by identifier.
DELETE FROM field_clock f
WHERE f.tenant_id = current_tenant_id()
  AND ((f.entity = 'page' AND f.entity_id IN (
         SELECT p.id FROM page p
          WHERE p.tenant_id = current_tenant_id() AND p.hub_id = ANY(sqlc.arg('ids')::uuid[])))
    OR (f.entity = 'whiteboard' AND f.entity_id IN (
         SELECT w.id FROM whiteboard w
          WHERE w.tenant_id = current_tenant_id() AND w.hub_id = ANY(sqlc.arg('ids')::uuid[])))
    OR (f.entity = 'label' AND f.entity_id IN (
         SELECT l.id FROM label l
          WHERE l.tenant_id = current_tenant_id() AND l.collection_id = ANY(sqlc.arg('ids')::uuid[])))
    OR (f.entity = 'bucket' AND f.entity_id IN (
         SELECT b.id FROM bucket b
          WHERE b.tenant_id = current_tenant_id() AND b.collection_id = ANY(sqlc.arg('ids')::uuid[]))));

-- name: PurgeFieldClocksUnderItems :exec
-- Before the entries go: their reminders and series go with them by cascade, and their clocks
-- with no cascade (each is stamped when it changes).
DELETE FROM field_clock f
WHERE f.tenant_id = current_tenant_id()
  AND ((f.entity = 'reminder' AND f.entity_id IN (
         SELECT r.id FROM reminder r
          WHERE r.tenant_id = current_tenant_id() AND r.item_id = ANY(sqlc.arg('ids')::uuid[])))
    OR (f.entity = 'recurrence_rule' AND f.entity_id IN (
         SELECT s.id FROM recurrence_rule s
          WHERE s.tenant_id = current_tenant_id() AND s.source_item_id = ANY(sqlc.arg('ids')::uuid[]))));

-- name: ClearPartsOfPurged :many
-- The parts naming entries about to be removed for good lose that parent first, in the same
-- transaction, so each part's history and change record can say so (data.md §4.3); the reference's
-- ON DELETE SET NULL is only the net for a path that forgets. The self-join answers the parent each
-- part had: it reads the row as it was before this statement.
UPDATE work_item w SET
  part_of_id = NULL,
  updated_at = sqlc.arg('updated_at'),
  version    = w.version + 1
FROM work_item was
WHERE was.tenant_id = w.tenant_id AND was.id = w.id
  AND w.tenant_id = current_tenant_id() AND w.part_of_id = ANY(sqlc.arg('ids')::uuid[])
  AND NOT (w.id = ANY(sqlc.arg('ids')::uuid[]))
RETURNING w.id, was.part_of_id::uuid AS was_part_of_id;

-- name: PurgeWorkItems :execrows
-- The hard delete, by identifier.
--
-- By identifier rather than by predicate, because the identifiers have already been read, written to
-- the journal and given tombstones - deleting a different set here than the one that was recorded is
-- exactly the orphan the completeness rule forbids (ADR-0020 §6).
DELETE FROM work_item
WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: PurgeContainers :execrows
-- The hard delete for hubs and collections.
--
-- Called for the collections before the hubs that hold them: `container.parent_id` is
-- ON DELETE RESTRICT, so a hub whose collections are still there refuses to go - which is the
-- database insisting on the order rather than a rule this code could forget.
DELETE FROM container
WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: TrashBatchMembers :many
-- Every row still in the trash that one of these deletions took, the root included, with the
-- levels a legal hold could name it by: an entry's hub, collection and path, a container's hub, a
-- page's or a whiteboard's hub and the accounts whose own words are in it.
--
-- Read for the trash list, which says whether a hold keeps a deletion by judging each of its rows
-- as the retention pass does (`lifecycle.Holds.Blocking`). The tenant is the transaction's, as row
-- level security has it; naming it again keeps the partial trash indices in play.
--
-- A page's deletion is keyed on the page: its members are it and every trashed page below it,
-- since the pass removes a page only once nothing is left under it (DocumentRetention.sql). The
-- contributors are the pass's own: the creator and the authors of its versions and comments.
WITH RECURSIVE down (batch_id, id, depth) AS (
  SELECT p.id, p.id, 0 FROM page p
   WHERE p.tenant_id = current_tenant_id() AND p.deleted_at IS NOT NULL
     AND p.id = ANY(sqlc.arg('batch_ids')::uuid[])
  UNION ALL
  SELECT down.batch_id, p.id, down.depth + 1 FROM page p JOIN down ON p.parent_id = down.id
   WHERE p.tenant_id = current_tenant_id() AND p.deleted_at IS NOT NULL AND down.depth < 16
)
SELECT 'ITEM'::text      AS kind,
       i.id              AS id,
       i.trash_batch_id  AS trash_batch_id,
       col.parent_id     AS hub_id,
       i.collection_id   AS collection_id,
       i.path            AS path,
       '{}'::uuid[]      AS contributors
FROM work_item i
JOIN container col ON col.id = i.collection_id
WHERE i.tenant_id = current_tenant_id()
  AND i.deleted_at IS NOT NULL
  AND i.trash_batch_id = ANY(sqlc.arg('batch_ids')::uuid[])
UNION ALL
SELECT 'CONTAINER'::text, c.id, c.trash_batch_id, c.parent_id, NULL::uuid, ''::text, '{}'::uuid[]
FROM container c
WHERE c.tenant_id = current_tenant_id()
  AND c.deleted_at IS NOT NULL
  AND c.trash_batch_id = ANY(sqlc.arg('batch_ids')::uuid[])
UNION ALL
SELECT 'PAGE'::text, p.id, down.batch_id, p.hub_id, NULL::uuid, ''::text,
       ARRAY(
         SELECT DISTINCT who FROM (
           SELECT p.created_by AS who
           UNION ALL
           SELECT v.author_id FROM page_version v
            WHERE v.tenant_id = p.tenant_id AND v.page_id = p.id AND v.author_id IS NOT NULL
           UNION ALL
           SELECT pc.author_id FROM page_comment pc
            WHERE pc.tenant_id = p.tenant_id AND pc.page_id = p.id AND pc.author_id IS NOT NULL
         ) AS contributed
       )::uuid[]
FROM down
JOIN page p ON p.tenant_id = current_tenant_id() AND p.id = down.id
UNION ALL
SELECT 'WHITEBOARD'::text, w.id, w.id, w.hub_id, NULL::uuid, ''::text,
       ARRAY(
         SELECT DISTINCT who FROM (
           SELECT w.created_by AS who
           UNION ALL
           SELECT v.author_id FROM whiteboard_version v
            WHERE v.tenant_id = w.tenant_id AND v.whiteboard_id = w.id AND v.author_id IS NOT NULL
           UNION ALL
           SELECT wc.author_id FROM whiteboard_comment wc
            WHERE wc.tenant_id = w.tenant_id AND wc.whiteboard_id = w.id AND wc.author_id IS NOT NULL
         ) AS contributed
       )::uuid[]
FROM whiteboard w
WHERE w.tenant_id = current_tenant_id()
  AND w.deleted_at IS NOT NULL
  AND w.id = ANY(sqlc.arg('batch_ids')::uuid[])
UNION ALL
SELECT 'GOAL'::text, g.id, g.id, g.hub_id, NULL::uuid, ''::text, '{}'::uuid[]
FROM goal g
WHERE g.tenant_id = current_tenant_id()
  AND g.deleted_at IS NOT NULL
  AND g.id = ANY(sqlc.arg('batch_ids')::uuid[])
UNION ALL
SELECT 'DASHBOARD'::text, d.id, d.id, d.hub_id, NULL::uuid, ''::text, '{}'::uuid[]
FROM dashboard d
WHERE d.tenant_id = current_tenant_id()
  AND d.deleted_at IS NOT NULL
  AND d.id = ANY(sqlc.arg('batch_ids')::uuid[])
UNION ALL
SELECT 'SPRINT'::text, s.id, s.id, sc.parent_id, s.collection_id, ''::text, '{}'::uuid[]
FROM sprint s
JOIN container sc ON sc.tenant_id = s.tenant_id AND sc.id = s.collection_id
WHERE s.tenant_id = current_tenant_id()
  AND s.deleted_at IS NOT NULL
  AND s.id = ANY(sqlc.arg('batch_ids')::uuid[])
UNION ALL
SELECT 'RELEASE'::text, r.id, r.id, r.hub_id, NULL::uuid, ''::text, '{}'::uuid[]
FROM release r
WHERE r.tenant_id = current_tenant_id()
  AND r.deleted_at IS NOT NULL
  AND r.id = ANY(sqlc.arg('batch_ids')::uuid[])
UNION ALL
-- A time record is held by its entry's place and by its person.
SELECT 'TIME_RECORD'::text, t.id, t.id, tc.parent_id, ti.collection_id, ''::text, ARRAY[t.account_id]::uuid[]
FROM time_record t
LEFT JOIN work_item ti ON ti.tenant_id = t.tenant_id AND ti.id = t.entry_id
LEFT JOIN container tc ON tc.tenant_id = ti.tenant_id AND tc.id = ti.collection_id
WHERE t.tenant_id = current_tenant_id()
  AND t.deleted_at IS NOT NULL
  AND t.id = ANY(sqlc.arg('batch_ids')::uuid[]);

-- name: TrashKeptBelow :many
-- What stays below each of these when a purge removes only the rows it was handed
-- (data-retention.md §4 item 6): an entry's descendants, a collection's entries, a hub's
-- collections and their entries - each one that is not in `going`.
--
-- Asked before the rows go, because both cascades would otherwise take what stays:
-- `work_item.parent_id` and `work_item.collection_id` are ON DELETE CASCADE, so a parent or a
-- collection removed while a held child is still there takes the child with it, uncounted and
-- unrecorded. One row per kind of thing below; the caller adds them up.
SELECT parent.id, count(child.id)::bigint AS kept
FROM work_item parent
JOIN work_item child
  ON child.tenant_id = parent.tenant_id
 AND child.path LIKE parent.path || '%'
 AND child.id <> parent.id
 AND NOT (child.id = ANY(sqlc.arg('going')::uuid[]))
WHERE parent.tenant_id = current_tenant_id() AND parent.id = ANY(sqlc.arg('ids')::uuid[])
GROUP BY parent.id
UNION ALL
SELECT c.id, count(w.id)::bigint
FROM container c
JOIN container holder
  ON holder.tenant_id = c.tenant_id AND (holder.id = c.id OR holder.parent_id = c.id)
JOIN work_item w
  ON w.tenant_id = holder.tenant_id AND w.collection_id = holder.id
 AND NOT (w.id = ANY(sqlc.arg('going')::uuid[]))
WHERE c.tenant_id = current_tenant_id() AND c.id = ANY(sqlc.arg('ids')::uuid[])
GROUP BY c.id
UNION ALL
SELECT c.id, count(k.id)::bigint
FROM container c
JOIN container k
  ON k.tenant_id = c.tenant_id AND k.parent_id = c.id
 AND NOT (k.id = ANY(sqlc.arg('going')::uuid[]))
WHERE c.tenant_id = current_tenant_id() AND c.id = ANY(sqlc.arg('ids')::uuid[])
GROUP BY c.id;
