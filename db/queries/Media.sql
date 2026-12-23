-- The media objects and what references them (domain-model.md §3.5).
--
-- The tenant is never a parameter: it comes from the transaction's own context through
-- current_tenant_id(), the same value row level security compares against (ADR-0010).

-- name: InsertMediaObject :exec
-- copied_from names the file a copy was made of, and is NULL for every other object (0501).
INSERT INTO media_object (
  id, tenant_id, storage_key, file_name, mime_type, byte_size, usage, status,
  ref_count, created_by, created_at, copied_from
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.arg('storage_key'), sqlc.narg('file_name'),
  sqlc.arg('mime_type'), sqlc.arg('byte_size'), sqlc.arg('usage'), sqlc.arg('status'),
  0, sqlc.arg('created_by'), sqlc.arg('created_at'), sqlc.narg('copied_from')
);

-- name: FindMediaObject :one
SELECT id, tenant_id, storage_key, file_name, mime_type, byte_size, checksum, usage, status,
       ref_count, created_by, created_at, deleted_at
FROM media_object
WHERE id = $1;

-- name: FindMediaObjects :many
-- Several objects at once, for a board's save that places the saver's own; at most a board's 500.
SELECT id, tenant_id, storage_key, file_name, mime_type, byte_size, checksum, usage, status,
       ref_count, created_by, created_at, deleted_at
FROM media_object
WHERE tenant_id = current_tenant_id() AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: SealMediaObject :execrows
-- The confirmation's write: PENDING becomes READY - or PENDING_SCAN, held for a scanner that could
-- not answer - carrying the judged type and the measured size. Matches only a live PENDING row,
-- so a double confirmation and a confirmation racing the reconciliation job both come back as zero
-- rows - the caller reads the row again and answers from what it finds.
UPDATE media_object SET
  status    = sqlc.arg('status'),
  mime_type = sqlc.arg('mime_type'),
  byte_size = sqlc.arg('byte_size')
WHERE id = sqlc.arg('id')::uuid AND status = 'PENDING' AND deleted_at IS NULL;

-- name: ListHeldMediaObjects :many
-- The files held for a scan, oldest first: what the scan job takes up while the scanner answers
-- again. media_object_reconcile_idx leads with (tenant_id, status).
SELECT id, tenant_id, storage_key, file_name, mime_type, byte_size, checksum, usage, status,
       ref_count, created_by, created_at, deleted_at
FROM media_object
WHERE status = 'PENDING_SCAN' AND deleted_at IS NULL
ORDER BY created_at, id
LIMIT sqlc.arg('batch');

-- name: SettleMediaScan :execrows
-- A scan's verdict on a held file: READY, or INFECTED. Matches only a live held row, so two
-- scans of one file settle it once.
UPDATE media_object SET status = sqlc.arg('status')
WHERE id = sqlc.arg('id')::uuid AND status = 'PENDING_SCAN' AND deleted_at IS NULL;

-- name: ClaimMediaObject :execrows
-- A placement claims the object in its own transaction: zero rows is an object marked for
-- deletion, which the caller answers media.not_found (UC-MED-03). Clearing the stamp is what keeps
-- a recount that waited on this row from marking it in the same pass. A placement names its holder,
-- which becomes the object's first place where it has none (migration 0494); other claims pass NULL.
UPDATE media_object SET ref_count = ref_count + 1, unreferenced_since = NULL,
  first_holder = COALESCE(first_holder, sqlc.narg('holder')::text)
WHERE id = sqlc.arg('id')::uuid AND deleted_at IS NULL;

-- name: AdjustMediaRefCount :execrows
-- The fast half of reference counting for a dropped reference: the use case that drops one moves
-- the counter in its own transaction; one that adds a reference claims (ClaimMediaObject).
-- The reconciliation job recomputes the counter from the actual references, because a purge's
-- cascade drops attachment rows without passing through here - the counter is a cache, and the
-- recount is what makes it honest (data-protection.md §5).
UPDATE media_object SET
  ref_count = GREATEST(ref_count + sqlc.arg('delta')::int, 0)
WHERE id = sqlc.arg('id')::uuid;

-- name: DeleteMediaObjectRow :execrows
-- The record's removal, by hand (DeleteMedia): only an unreferenced, live object matches. The
-- bytes are the reconciliation job's to remove - a request has no business waiting on a bucket.
-- The counter alone is not asked: a recount that waited on a placement's claim writes the count it
-- read before the placement, and the next pass corrects it - so every source is asked too,
-- and a person's Delete never marks a file something shows (UC-MED-03 check 3).
WITH covers AS MATERIALIZED (
  -- A page's image cover, trashed pages included: read once through page_image_cover_idx,
  -- because under row level security ->> is no index condition.
  SELECT pc.cover->>'key' AS key FROM page pc
  WHERE pc.tenant_id = current_tenant_id() AND pc.cover->>'source' = 'IMAGE'
    AND pc.cover->>'key' = sqlc.arg('id')::uuid::text
), intake AS MATERIALIZED (
  -- An intake entry's attachments: read once through jumble_entry_attachments_idx, because
  -- under row level security no array operator is an index condition.
  SELECT e.id FROM (
    SELECT unnest(j.attachments) AS id FROM jumble_entry j
    WHERE j.tenant_id = current_tenant_id() AND j.attachments <> '{}'
  ) e
  WHERE e.id = sqlc.arg('id')::uuid
)
UPDATE media_object m SET deleted_at = sqlc.arg('deleted_at')
WHERE m.id = sqlc.arg('id')::uuid AND m.ref_count = 0 AND m.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM item_attachment a WHERE a.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM work_item w WHERE w.cover_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM intake ji WHERE ji.id = m.id)
  AND NOT EXISTS (SELECT 1 FROM account p WHERE p.avatar_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM container d WHERE d.logo_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM workspace_picture w WHERE w.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_media b WHERE b.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_template_media t WHERE t.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM page_media g WHERE g.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM cmdb_ci_media c WHERE c.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM media_version v WHERE v.earlier_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM import_run r
                  WHERE r.media_id = m.id AND r.status IN ('PENDING', 'RUNNING'))
  AND NOT EXISTS (SELECT 1 FROM covers ic WHERE ic.key = m.id::text);

-- name: LockMediaBatch :many
-- A pass's batch: the workspace's next rows after the last one, live and marked, locked in
-- ascending id order - the order every use case that claims or releases several files keeps
-- (ClaimInOrder) - so a batch and a save never wait on each other in a circle. The batch's every
-- later statement touches only these rows. NO KEY UPDATE, as the recount's own update takes, leaves
-- a holding's foreign key check free to proceed.
SELECT id FROM media_object
WHERE tenant_id = current_tenant_id() AND id > sqlc.arg('after')::uuid
ORDER BY id
LIMIT sqlc.arg('size')
FOR NO KEY UPDATE;

-- name: RecountMediaReferences :exec
-- The recount of a batch's live rows (LockMediaBatch): the counter becomes what the references say,
-- and a row that nothing points at learns since when. Every row is recounted on every pass, batch
-- by batch - a recount that tried to be incremental would be a second bookkeeping to get wrong.
--
-- The stamp is maintained here rather than beside every AdjustRefCount, because this is already
-- the statement that rewrites the counter for every live row: six call sites moving a counter are
-- six places to forget, and this one cannot drift from the count it sets in the same breath.
-- COALESCE keeps the first zero rather than the latest one - a row unreferenced for a week must
-- not have its grace restarted by every pass that walks past it - and a row that gained a
-- reference has its stamp cleared, which is what makes the grace start again when it next loses
-- one.
--
-- READY only, and that is not tidiness. A staging points at nothing by definition, and a stamp it
-- collected while it was PENDING would be an hour old by the time somebody confirmed it late -
-- which would hand the confirmation an object already past its grace. A PENDING row is bounded by
-- its own clock, which runs from the staging; this one starts at the confirmation, where the
-- object first becomes something anything can point at.
WITH covers AS MATERIALIZED (
  -- A page's image cover, trashed pages included: read once through page_image_cover_idx,
  -- because under row level security ->> is no index condition.
  SELECT pc.cover->>'key' AS key FROM page pc
  WHERE pc.tenant_id = current_tenant_id() AND pc.cover->>'source' = 'IMAGE'
    AND pc.cover->>'key' = ANY(sqlc.arg('ids')::uuid[]::text[])
), intake AS MATERIALIZED (
  -- An intake entry's attachments: read once through jumble_entry_attachments_idx, because
  -- under row level security no array operator is an index condition.
  SELECT e.entry, e.id FROM (
    SELECT j.id AS entry, unnest(j.attachments) AS id FROM jumble_entry j
    WHERE j.tenant_id = current_tenant_id() AND j.attachments <> '{}'
  ) e
  WHERE e.id = ANY(sqlc.arg('ids')::uuid[])
)
UPDATE media_object m SET
  ref_count = c.total,
  unreferenced_since = CASE
    WHEN c.total = 0 AND m.status = 'READY' THEN COALESCE(m.unreferenced_since, sqlc.arg('now'))
    ELSE NULL
  END
FROM (
  SELECT o.id,
    (SELECT count(*) FROM item_attachment a WHERE a.media_id = o.id)
    + (SELECT count(*) FROM work_item w WHERE w.cover_media_id = o.id)
    -- A jumble entry's attachments are references too: an object a mail brought in must
    -- not be reclaimed while the entry that carries it is still readable.
    + (SELECT count(DISTINCT ji.entry) FROM intake ji WHERE ji.id = o.id)
    -- A person's picture: reclaimed only once nobody shows it any more.
    + (SELECT count(*) FROM account p WHERE p.avatar_media_id = o.id)
    -- A desk's logo, a trashed collection's included: it may come back.
    + (SELECT count(*) FROM container d WHERE d.logo_media_id = o.id)
    -- The workspace's own pictures: one reference per picture that names it.
    + (SELECT count(*) FROM workspace_picture w WHERE w.media_id = o.id)
    -- A board's pictures and files, trashed boards included: they may come back.
    + (SELECT count(*) FROM whiteboard_media b WHERE b.media_id = o.id)
    -- A workspace template's pictures and files, deleted templates under a hold included.
    + (SELECT count(*) FROM whiteboard_template_media t WHERE t.media_id = o.id)
    -- A page's pictures and files, trashed pages included, for the same reason.
    + (SELECT count(*) FROM page_media g WHERE g.media_id = o.id)
    -- An inventory object's files, until the object goes.
    + (SELECT count(*) FROM cmdb_ci_media c WHERE c.media_id = o.id)
    -- A file's earlier version is kept while the file lives (UC-MED-06).
    + (SELECT count(*) FROM media_version v WHERE v.earlier_media_id = o.id)
    -- An import's file, while the run waits in the queue or runs; a finished run holds nothing.
    + (SELECT count(*) FROM import_run r
       WHERE r.media_id = o.id AND r.status IN ('PENDING', 'RUNNING'))
    -- A page's image cover, named in its document (covers).
    + (SELECT count(*) FROM covers ic WHERE ic.key = o.id::text) AS total
  FROM media_object o
  WHERE o.id = ANY(sqlc.arg('ids')::uuid[]) AND o.deleted_at IS NULL
) c
WHERE m.id = c.id AND m.id = ANY(sqlc.arg('ids')::uuid[]) AND m.deleted_at IS NULL;

-- name: MarkMediaOrphans :execrows
-- The batch's second statement, on the rows its recount just counted under the batch's lock: what
-- nothing references is marked, not yet removed. Both kinds wait, and they
-- wait on different clocks. A READY object is garbage once nothing has pointed at it for the
-- unreferenced grace - never merely because a pass caught it between its confirmation and the
-- first thing that uses it, which is a window every upload passes through and every detach opens
-- again. A PENDING row is a staging nobody confirmed, and its clock runs from the staging.
--
-- The grace sits here rather than after it: a marked object is refused by every read path and
-- every placement, so nothing can attach it; only a row something still names comes back, and only
-- one marked after every server counts (ReviveReferencedMediaObjects).
UPDATE media_object SET deleted_at = sqlc.arg('now')
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND deleted_at IS NULL
  AND ref_count = 0
  AND (
    (status IN ('READY', 'PENDING_SCAN', 'INFECTED')
      AND unreferenced_since IS NOT NULL
      AND unreferenced_since < sqlc.arg('unreferenced_before'))
    OR (status = 'PENDING' AND created_at < sqlc.arg('pending_before'))
  );

-- name: ReviveReferencedMediaObjects :many
-- The batch's marked rows that something still names, before its recount. One marked after every
-- server counted boards, pages and templates is wanted: it comes back, and the recount after it
-- sets its count. One marked before that moment may be a person's Delete and stays marked, as every
-- row does while the moment is unknown (a NULL counted_everywhere). Each row is answered with
-- whether it came back, so the pass can count the ones that stay (data-protection.md §5).
WITH covers AS MATERIALIZED (
  -- A page's image cover, trashed pages included: read once through page_image_cover_idx,
  -- because under row level security ->> is no index condition.
  SELECT pc.cover->>'key' AS key FROM page pc
  WHERE pc.tenant_id = current_tenant_id() AND pc.cover->>'source' = 'IMAGE'
    AND pc.cover->>'key' = ANY(sqlc.arg('ids')::uuid[]::text[])
), intake AS MATERIALIZED (
  -- An intake entry's attachments: read once through jumble_entry_attachments_idx, because
  -- under row level security no array operator is an index condition.
  SELECT e.id FROM (
    SELECT unnest(j.attachments) AS id FROM jumble_entry j
    WHERE j.tenant_id = current_tenant_id() AND j.attachments <> '{}'
  ) e
  WHERE e.id = ANY(sqlc.arg('ids')::uuid[])
), named AS (
  SELECT m.id,
    COALESCE(m.deleted_at > sqlc.narg('counted_everywhere')::timestamptz, false) AS revived
  FROM media_object m
  WHERE m.id = ANY(sqlc.arg('ids')::uuid[]) AND m.deleted_at IS NOT NULL
    AND (EXISTS (SELECT 1 FROM item_attachment a WHERE a.media_id = m.id)
      OR EXISTS (SELECT 1 FROM work_item w WHERE w.cover_media_id = m.id)
      OR EXISTS (SELECT 1 FROM intake ji WHERE ji.id = m.id)
      OR EXISTS (SELECT 1 FROM account p WHERE p.avatar_media_id = m.id)
      OR EXISTS (SELECT 1 FROM container d WHERE d.logo_media_id = m.id)
      OR EXISTS (SELECT 1 FROM workspace_picture w WHERE w.media_id = m.id)
      OR EXISTS (SELECT 1 FROM whiteboard_media b WHERE b.media_id = m.id)
      OR EXISTS (SELECT 1 FROM whiteboard_template_media t WHERE t.media_id = m.id)
      OR EXISTS (SELECT 1 FROM page_media g WHERE g.media_id = m.id)
      OR EXISTS (SELECT 1 FROM cmdb_ci_media c WHERE c.media_id = m.id)
      OR EXISTS (SELECT 1 FROM media_version v WHERE v.earlier_media_id = m.id)
      OR EXISTS (SELECT 1 FROM import_run r
                 WHERE r.media_id = m.id AND r.status IN ('PENDING', 'RUNNING'))
      OR EXISTS (SELECT 1 FROM covers ic WHERE ic.key = m.id::text))
), revival AS (
  UPDATE media_object o SET deleted_at = NULL
  FROM named n
  WHERE o.id = n.id AND n.revived
  RETURNING o.id
)
SELECT n.id, n.revived::boolean AS revived FROM named n;

-- name: RecordMediaReferencesCounted :execrows
-- A server of this release recounted: written once per release into the instance journal, which no
-- tenant owns, because no table names the running servers. The first record of the release after
-- the one that brought the counting is the moment every server counts (ReconcileMedia).
INSERT INTO instance_event (id, occurred_at, action, details)
SELECT sqlc.arg('id')::uuid, sqlc.arg('at')::timestamptz, 'media.references_counted',
       jsonb_build_object('release', sqlc.arg('release')::text)
WHERE NOT EXISTS (SELECT 1 FROM instance_event e
                  WHERE e.action = 'media.references_counted'
                    AND e.details->>'release' = sqlc.arg('release')::text);

-- name: MediaCountedEverywhere :many
-- The first record of the second release that recounted; none while only one release has. A
-- rolling update runs a release beside the one deployed before it, whichever releases it skipped
-- (versioning-release.md §4, §5), and only a counting release records, so by then no server that
-- does not count is left (the one rollback window that remains: ReconcileMedia's Counting).
SELECT r.first_at::timestamptz AS counted_everywhere
FROM (
  SELECT details->>'release' AS release, min(occurred_at) AS first_at
  FROM instance_event
  WHERE action = 'media.references_counted'
  GROUP BY 1
  ORDER BY 2
  OFFSET 1 LIMIT 1
) r;

-- name: TakeMediaOrphans :many
-- The third pass: marked rows past their grace that nothing names any more. The bytes go before
-- the rows, in the same pass (ReconcileMedia); a row something still names is never taken, so its
-- bytes stay and a restricting key never stalls the removal.
WITH covers AS MATERIALIZED (
  -- A page's image cover, trashed pages included: read once through page_image_cover_idx,
  -- because under row level security ->> is no index condition.
  SELECT pc.cover->>'key' AS key FROM page pc
  WHERE pc.tenant_id = current_tenant_id() AND pc.cover->>'source' = 'IMAGE'
), intake AS MATERIALIZED (
  -- An intake entry's attachments: read once through jumble_entry_attachments_idx, because
  -- under row level security no array operator is an index condition.
  SELECT unnest(j.attachments) AS id FROM jumble_entry j
  WHERE j.tenant_id = current_tenant_id() AND j.attachments <> '{}'
)
SELECT m.id, m.storage_key
FROM media_object m
WHERE m.deleted_at IS NOT NULL AND m.deleted_at <= sqlc.arg('marked_before')
  AND NOT EXISTS (SELECT 1 FROM item_attachment a WHERE a.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM work_item w WHERE w.cover_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM intake ji WHERE ji.id = m.id)
  AND NOT EXISTS (SELECT 1 FROM account p WHERE p.avatar_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM container d WHERE d.logo_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM workspace_picture w WHERE w.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_media b WHERE b.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM whiteboard_template_media t WHERE t.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM page_media g WHERE g.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM cmdb_ci_media c WHERE c.media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM media_version v WHERE v.earlier_media_id = m.id)
  AND NOT EXISTS (SELECT 1 FROM import_run r
                  WHERE r.media_id = m.id AND r.status IN ('PENDING', 'RUNNING'))
  AND NOT EXISTS (SELECT 1 FROM covers ic WHERE ic.key = m.id::text)
ORDER BY m.deleted_at
LIMIT sqlc.arg('batch');

-- name: RemoveMediaObjectRows :many
-- The rows go with the journal entries in one transaction, after their bytes went in the same
-- pass; a pass that fails here takes the same rows again, and deleting bytes that are gone
-- succeeds at the store (core/port/storage). Only a row still marked goes, and the statement
-- answers which went, so the journal names no row that stays.
DELETE FROM media_object
WHERE tenant_id = current_tenant_id() AND id = ANY(sqlc.arg('ids')::uuid[]) AND deleted_at IS NOT NULL
RETURNING id;

-- name: ListMediaReferencingItems :many
-- The items an object serves, for GetMedia's authorisation: whoever may read one of them may
-- read the object's record. Bounded - the question is "may this actor see it", and fifty items
-- answer it or nothing will.
SELECT id, collection_id FROM work_item WHERE cover_media_id = sqlc.arg('media_id')::uuid
UNION
SELECT w.id, w.collection_id
FROM item_attachment a JOIN work_item w ON w.id = a.item_id
WHERE a.media_id = sqlc.arg('media_id')::uuid
LIMIT 50;

-- name: ListMediaReferencingBoards :many
-- The hubs of the boards that draw an object, for GetMedia's authorisation: whoever may read one
-- of those boards may read the object. A trashed board serves nothing until it is restored.
SELECT DISTINCT w.hub_id
FROM whiteboard_media b JOIN whiteboard w ON w.tenant_id = b.tenant_id AND w.id = b.whiteboard_id
WHERE b.media_id = sqlc.arg('media_id')::uuid AND w.deleted_at IS NULL
LIMIT 50;

-- name: MediaHeldByWhiteboardTemplate :one
-- Whether a living template of the workspace holds an object: any member may then read and place it.
SELECT EXISTS (SELECT 1 FROM whiteboard_template_media t
                JOIN whiteboard_template w ON w.tenant_id = t.tenant_id AND w.id = t.template_id
               WHERE t.tenant_id = current_tenant_id() AND t.media_id = sqlc.arg('media_id')::uuid
                 AND w.deleted_at IS NULL);

-- name: MediaHeldByJumble :one
-- Whether a jumble entry of the workspace lists an object: it is then read at the workspace, as the
-- jumble is (Placing).
SELECT EXISTS (SELECT 1 FROM jumble_entry j
               WHERE j.tenant_id = current_tenant_id() AND j.attachments <> '{}'
                 AND sqlc.arg('media_id')::uuid = ANY (j.attachments));

-- name: ListMediaReferencingPages :many
-- The pages that hold an object, for GetMedia's authorisation: whoever may read one of those pages
-- may read the object, which the Knowledge context decides. A trashed page serves nothing until it
-- is restored.
SELECT DISTINCT g.page_id
FROM page_media g JOIN page p ON p.tenant_id = g.tenant_id AND p.id = g.page_id
WHERE g.media_id = sqlc.arg('media_id')::uuid AND p.deleted_at IS NULL
LIMIT 50;

-- name: ListMediaReferencingCis :many
-- The hubs of the inventory objects that hold an object, for GetMedia's authorisation: whoever may
-- read one of those hubs may read the object, as they read the inventory object itself.
SELECT DISTINCT c.hub_id
FROM cmdb_ci_media m JOIN cmdb_ci c ON c.tenant_id = m.tenant_id AND c.id = m.ci_id
WHERE m.media_id = sqlc.arg('media_id')::uuid
LIMIT 50;

-- name: ListMediaHolders :many
-- Every place that holds an object, each with the scope its right to change it is asked at - an
-- entry's collection, the hub of a board, a page or an inventory object - for the editing door's
-- question at one named place or at the first place (UC-MED-06). Bounded as the other sources are.
SELECT 'item'::text AS kind, w.id, w.collection_id AS scope_id
FROM work_item w WHERE w.cover_media_id = sqlc.arg('media_id')::uuid
UNION
SELECT 'item'::text, w.id, w.collection_id
FROM item_attachment a JOIN work_item w ON w.id = a.item_id
WHERE a.media_id = sqlc.arg('media_id')::uuid
UNION
SELECT 'whiteboard'::text, w.id, w.hub_id
FROM whiteboard_media b JOIN whiteboard w ON w.tenant_id = b.tenant_id AND w.id = b.whiteboard_id
WHERE b.media_id = sqlc.arg('media_id')::uuid AND w.deleted_at IS NULL
UNION
SELECT 'page'::text, p.id, p.hub_id
FROM page_media g JOIN page p ON p.tenant_id = g.tenant_id AND p.id = g.page_id
WHERE g.media_id = sqlc.arg('media_id')::uuid AND p.deleted_at IS NULL
UNION
SELECT 'ci'::text, c.id, c.hub_id
FROM cmdb_ci_media m JOIN cmdb_ci c ON c.tenant_id = m.tenant_id AND c.id = m.ci_id
WHERE m.media_id = sqlc.arg('media_id')::uuid
LIMIT 200;

-- name: MediaFirstHolder :one
-- The place an object was first put, NULL where no placement after migration 0494 claimed it.
SELECT first_holder FROM media_object WHERE id = sqlc.arg('media_id')::uuid;

-- name: MediaServesAvatar :one
-- Whether somebody shows the object as their picture, for GetMedia's authorisation: a picture is
-- read by every member, as the name beside it is.
SELECT EXISTS (
  SELECT 1 FROM account WHERE avatar_media_id = sqlc.arg('media_id')::uuid AND deleted_at IS NULL
)::boolean AS serves;

-- name: MediaServesWorkspace :one
-- Whether the workspace shows the object as one of its own pictures, for GetMedia's authorisation:
-- the header draws it for every member, as a person's picture is drawn beside their name.
SELECT EXISTS (
  SELECT 1 FROM workspace_picture WHERE media_id = sqlc.arg('media_id')::uuid
)::boolean AS serves;

-- name: ListMediaServedDesks :many
-- The collections that show an object as their desk's logo, for GetMedia's authorisation: whoever
-- may raise a request at one of them may read it, as the portal draws it. A trashed collection
-- serves nothing until it is restored.
SELECT id FROM container
WHERE logo_media_id = sqlc.arg('media_id')::uuid AND deleted_at IS NULL
LIMIT 50;

-- name: InsertItemAttachment :execrows
-- ON CONFLICT DO NOTHING, for the reason AddItemMember gives: attaching what is already attached
-- is the state the caller asked for, and zero rows is how the caller knows not to raise the
-- reference count twice.
INSERT INTO item_attachment (tenant_id, item_id, media_id)
VALUES (current_tenant_id(), sqlc.arg('item_id'), sqlc.arg('media_id'))
ON CONFLICT DO NOTHING;

-- name: DeleteItemAttachment :execrows
DELETE FROM item_attachment
WHERE item_id = sqlc.arg('item_id')::uuid AND media_id = sqlc.arg('media_id')::uuid;

-- name: ItemCopyOf :one
-- The copy of a file an entry already holds, so that an attach of the file again copies nothing
-- (migration 0501). Read through the entry's own attachments; a marked copy is none.
SELECT m.id FROM item_attachment a
JOIN media_object m ON m.id = a.media_id
WHERE a.item_id = sqlc.arg('item_id')::uuid
  AND m.copied_from = sqlc.arg('source_id')::uuid
  AND m.deleted_at IS NULL
ORDER BY m.id
LIMIT 1;

-- name: ListItemAttachmentIDs :many
-- The identifiers alone, ordered stably: what the attach and detach answers carry.
SELECT media_id FROM item_attachment
WHERE item_id = sqlc.arg('item_id')::uuid
ORDER BY media_id;

-- name: ListItemAttachments :many
-- One page of an entry's attachments as media objects, oldest upload first. The keyset is
-- (created_at, id) over the media object, for the reason every list here pages that way
-- (api-guidelines.md §4).
SELECT m.id, m.tenant_id, m.storage_key, m.file_name, m.mime_type, m.byte_size, m.checksum,
       m.usage, m.status, m.ref_count, m.created_by, m.created_at, m.deleted_at
FROM item_attachment a
JOIN media_object m ON m.id = a.media_id
WHERE a.item_id = sqlc.arg('item_id')::uuid
  AND (
    sqlc.narg('cursor_created_at')::timestamptz IS NULL
    OR (m.created_at, m.id) > (sqlc.narg('cursor_created_at')::timestamptz, sqlc.narg('cursor_id')::uuid)
  )
ORDER BY m.created_at, m.id
LIMIT sqlc.arg('page_size');

-- name: FindDocumentServer :one
-- The workspace's document server; no row is none (UC-MED-06).
SELECT kind, url FROM document_server WHERE tenant_id = current_tenant_id();

-- name: UpsertDocumentServer :exec
INSERT INTO document_server (tenant_id, kind, url, set_by, updated_at)
VALUES (current_tenant_id(), sqlc.arg('kind'), sqlc.arg('url'), sqlc.narg('set_by'), sqlc.arg('updated_at'))
ON CONFLICT (tenant_id) DO UPDATE
  SET kind = excluded.kind, url = excluded.url, set_by = excluded.set_by, updated_at = excluded.updated_at;

-- name: DeleteDocumentServer :execrows
DELETE FROM document_server WHERE tenant_id = current_tenant_id();

-- name: FindMediaLock :one
-- The lock a document server holds on a file, expired or not: the domain decides whether it holds.
SELECT lock_id, expires_at FROM media_lock WHERE media_id = sqlc.arg('media_id');

-- name: UpsertMediaLock :exec
INSERT INTO media_lock (tenant_id, media_id, lock_id, expires_at)
VALUES (current_tenant_id(), sqlc.arg('media_id'), sqlc.arg('lock_id'), sqlc.arg('expires_at'))
ON CONFLICT (tenant_id, media_id) DO UPDATE
  SET lock_id = excluded.lock_id, expires_at = excluded.expires_at;

-- name: DeleteMediaLock :execrows
DELETE FROM media_lock WHERE media_id = sqlc.arg('media_id');

-- name: LockMediaObjectForSave :one
-- A save's first statement: the row is held until the transaction ends, so two saves of one file
-- number their versions one after the other.
SELECT id FROM media_object WHERE id = sqlc.arg('id') AND deleted_at IS NULL FOR UPDATE;

-- name: NextMediaVersionNumber :one
SELECT COALESCE(max(number), 0)::int + 1 AS next FROM media_version WHERE media_id = sqlc.arg('media_id');

-- name: InsertMediaVersion :exec
INSERT INTO media_version (tenant_id, media_id, number, earlier_media_id, saved_by, saved_at)
VALUES (current_tenant_id(), sqlc.arg('media_id'), sqlc.arg('number'), sqlc.arg('earlier_media_id'),
        sqlc.narg('saved_by'), sqlc.arg('saved_at'));

-- name: ReplaceMediaContent :execrows
-- A save's last write: the file keeps its id and takes the new bytes; the bytes it had are the
-- earlier version's object, written before this in the same transaction.
UPDATE media_object SET storage_key = sqlc.arg('storage_key'), mime_type = sqlc.arg('mime_type'),
  byte_size = sqlc.arg('byte_size')
WHERE id = sqlc.arg('id') AND deleted_at IS NULL AND status = 'READY';

-- name: InsertReadyMediaObject :exec
-- An earlier version's object: the bytes the file had, READY because they were judged when they
-- arrived.
INSERT INTO media_object (
  id, tenant_id, storage_key, file_name, mime_type, byte_size, usage, status,
  ref_count, created_by, created_at
) VALUES (
  sqlc.arg('id'), current_tenant_id(), sqlc.arg('storage_key'), sqlc.narg('file_name'),
  sqlc.arg('mime_type'), sqlc.arg('byte_size'), sqlc.arg('usage'), 'READY',
  1, sqlc.narg('created_by'), sqlc.arg('created_at')
);

-- name: ListMediaVersions :many
SELECT number, earlier_media_id, saved_by, saved_at FROM media_version
WHERE media_id = sqlc.arg('media_id') ORDER BY number DESC LIMIT 100;

-- name: InsertCiMedia :execrows
-- ON CONFLICT DO NOTHING, for the reason InsertItemAttachment gives: zero rows is how the caller
-- knows not to raise the reference count twice.
INSERT INTO cmdb_ci_media (tenant_id, ci_id, media_id)
VALUES (current_tenant_id(), sqlc.arg('ci_id'), sqlc.arg('media_id'))
ON CONFLICT DO NOTHING;

-- name: DeleteCiMedia :execrows
DELETE FROM cmdb_ci_media
WHERE ci_id = sqlc.arg('ci_id')::uuid AND media_id = sqlc.arg('media_id')::uuid;

-- name: ListCiMediaIDs :many
SELECT media_id FROM cmdb_ci_media
WHERE ci_id = sqlc.arg('ci_id')::uuid
ORDER BY media_id;

-- name: CountCiMedia :one
SELECT count(*)::int AS total FROM cmdb_ci_media WHERE ci_id = sqlc.arg('ci_id')::uuid;

-- name: ListCiMedia :many
-- One page of an object's files as media objects, oldest upload first, keyed as
-- ListItemAttachments is (api-guidelines.md §4).
SELECT m.id, m.tenant_id, m.storage_key, m.file_name, m.mime_type, m.byte_size, m.checksum,
       m.usage, m.status, m.ref_count, m.created_by, m.created_at, m.deleted_at
FROM cmdb_ci_media a
JOIN media_object m ON m.id = a.media_id
WHERE a.ci_id = sqlc.arg('ci_id')::uuid
  AND (
    sqlc.narg('cursor_created_at')::timestamptz IS NULL
    OR (m.created_at, m.id) > (sqlc.narg('cursor_created_at')::timestamptz, sqlc.narg('cursor_id')::uuid)
  )
ORDER BY m.created_at, m.id
LIMIT sqlc.arg('page_size');
