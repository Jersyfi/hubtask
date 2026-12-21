-- What the retention pass removes of the knowledge and whiteboard modules (data-retention.md §3):
-- trashed pages and boards past the trash period (TRASH), with goals, dashboards, sprints,
-- releases and time records trashed on their own, and page versions thinned out
-- (PAGE_VERSION). The tenant is the transaction's in every statement (ADR-0010).
--
-- A page is removed from the bottom up: one with a page under it - trashed or not, due or not -
-- waits, so the cascade of `page_parent_fkey` never takes a page this pass did not judge and
-- journal. Every delete repeats its read's conditions, so a page restored or given a child in
-- between stays.

-- name: ExpiredTrashedPages :many
-- The trashed pages without a page under them whose period is up, oldest first, each with the
-- accounts whose own words go with it: its creator and the authors of its versions and comments.
SELECT p.id, p.hub_id, p.deleted_at,
       ARRAY(
         SELECT DISTINCT who FROM (
           SELECT p.created_by AS who
           UNION ALL
           SELECT v.author_id FROM page_version v
            WHERE v.tenant_id = p.tenant_id AND v.page_id = p.id AND v.author_id IS NOT NULL
           UNION ALL
           SELECT c.author_id FROM page_comment c
            WHERE c.tenant_id = p.tenant_id AND c.page_id = p.id AND c.author_id IS NOT NULL
         ) AS contributed
       )::uuid[] AS contributors
FROM page p
WHERE p.tenant_id = current_tenant_id()
  AND p.deleted_at IS NOT NULL AND p.deleted_at < sqlc.arg('cutoff')::timestamptz
  AND NOT (p.id = ANY(coalesce(sqlc.narg('passed')::uuid[], '{}')))
  AND NOT EXISTS (SELECT 1 FROM page c WHERE c.tenant_id = p.tenant_id AND c.parent_id = p.id)
ORDER BY p.deleted_at, p.id
LIMIT sqlc.arg('batch')::int
FOR UPDATE OF p SKIP LOCKED;

-- name: DeleteTrashedPages :execrows
-- Takes its versions, comments, references, media rows, articles and live document with it
-- (cascades and migration 0267's trigger).
DELETE FROM page p
WHERE p.tenant_id = current_tenant_id() AND p.id = ANY(sqlc.arg('ids')::uuid[])
  AND p.deleted_at IS NOT NULL AND p.deleted_at < sqlc.arg('cutoff')::timestamptz
  AND NOT EXISTS (SELECT 1 FROM page c WHERE c.tenant_id = p.tenant_id AND c.parent_id = p.id);

-- name: PurgeClocksOfDeletedPages :exec
-- After DeleteTrashedPages, in its transaction: the clocks of the pages that went (a move stamps a
-- page's parent with the device's reading). A page the delete kept keeps its clocks.
DELETE FROM field_clock f
WHERE f.tenant_id = current_tenant_id() AND f.entity = 'page' AND f.entity_id = ANY(sqlc.arg('ids')::uuid[])
  AND NOT EXISTS (SELECT 1 FROM page p WHERE p.tenant_id = f.tenant_id AND p.id = f.entity_id);

-- name: ExpiredTrashedWhiteboards :many
SELECT w.id, w.hub_id, w.deleted_at,
       ARRAY(
         SELECT DISTINCT who FROM (
           SELECT w.created_by AS who
           UNION ALL
           SELECT v.author_id FROM whiteboard_version v
            WHERE v.tenant_id = w.tenant_id AND v.whiteboard_id = w.id AND v.author_id IS NOT NULL
           UNION ALL
           SELECT c.author_id FROM whiteboard_comment c
            WHERE c.tenant_id = w.tenant_id AND c.whiteboard_id = w.id AND c.author_id IS NOT NULL
         ) AS contributed
       )::uuid[] AS contributors
FROM whiteboard w
WHERE w.tenant_id = current_tenant_id()
  AND w.deleted_at IS NOT NULL AND w.deleted_at < sqlc.arg('cutoff')::timestamptz
  AND NOT (w.id = ANY(coalesce(sqlc.narg('passed')::uuid[], '{}')))
ORDER BY w.deleted_at, w.id
LIMIT sqlc.arg('batch')::int
FOR UPDATE OF w SKIP LOCKED;

-- name: DeleteTrashedWhiteboards :execrows
DELETE FROM whiteboard w
WHERE w.tenant_id = current_tenant_id() AND w.id = ANY(sqlc.arg('ids')::uuid[])
  AND w.deleted_at IS NOT NULL AND w.deleted_at < sqlc.arg('cutoff')::timestamptz;

-- name: PurgeClocksOfDeletedWhiteboards :exec
-- After DeleteTrashedWhiteboards, as PurgeClocksOfDeletedPages.
DELETE FROM field_clock f
WHERE f.tenant_id = current_tenant_id() AND f.entity = 'whiteboard' AND f.entity_id = ANY(sqlc.arg('ids')::uuid[])
  AND NOT EXISTS (SELECT 1 FROM whiteboard w WHERE w.tenant_id = f.tenant_id AND w.id = f.entity_id);

-- The five kinds trashed on their own beside pages and boards (concept §7.3): each read with the
-- hub, and a sprint's or a time record's collection, that a hold names it by; the delete repeats the
-- read's conditions, so one restored meanwhile stays.

-- name: ExpiredTrashedGoals :many
SELECT g.id, g.hub_id
FROM goal g
WHERE g.tenant_id = current_tenant_id()
  AND g.deleted_at IS NOT NULL AND g.deleted_at < sqlc.arg('cutoff')::timestamptz
  AND NOT (g.id = ANY(coalesce(sqlc.narg('passed')::uuid[], '{}')))
ORDER BY g.deleted_at, g.id
LIMIT sqlc.arg('batch')::int
FOR UPDATE OF g SKIP LOCKED;

-- name: DeleteTrashedGoals :execrows
-- Takes its check-ins and its links to entries with it (cascades).
DELETE FROM goal g
WHERE g.tenant_id = current_tenant_id() AND g.id = ANY(sqlc.arg('ids')::uuid[])
  AND g.deleted_at IS NOT NULL AND g.deleted_at < sqlc.arg('cutoff')::timestamptz;

-- name: ExpiredTrashedDashboards :many
-- One not shared with its place is its owner's alone, who alone empties it from the trash.
SELECT d.id, d.hub_id, (CASE WHEN d.sharing = 'SCOPE' THEN NULL ELSE d.owner_id END)::uuid AS owner_id
FROM dashboard d
WHERE d.tenant_id = current_tenant_id()
  AND d.deleted_at IS NOT NULL AND d.deleted_at < sqlc.arg('cutoff')::timestamptz
  AND NOT (d.id = ANY(coalesce(sqlc.narg('passed')::uuid[], '{}')))
ORDER BY d.deleted_at, d.id
LIMIT sqlc.arg('batch')::int
FOR UPDATE OF d SKIP LOCKED;

-- name: DeleteTrashedDashboards :execrows
-- Takes its digests with it (cascade).
DELETE FROM dashboard d
WHERE d.tenant_id = current_tenant_id() AND d.id = ANY(sqlc.arg('ids')::uuid[])
  AND d.deleted_at IS NOT NULL AND d.deleted_at < sqlc.arg('cutoff')::timestamptz;

-- name: ExpiredTrashedSprints :many
SELECT s.id, c.parent_id AS hub_id, s.collection_id
FROM sprint s
JOIN container c ON c.tenant_id = s.tenant_id AND c.id = s.collection_id
WHERE s.tenant_id = current_tenant_id()
  AND s.deleted_at IS NOT NULL AND s.deleted_at < sqlc.arg('cutoff')::timestamptz
  AND NOT (s.id = ANY(coalesce(sqlc.narg('passed')::uuid[], '{}')))
ORDER BY s.deleted_at, s.id
LIMIT sqlc.arg('batch')::int
FOR UPDATE OF s SKIP LOCKED;

-- name: DeleteTrashedSprints :execrows
-- Takes its ended memberships with it (cascade).
DELETE FROM sprint s
WHERE s.tenant_id = current_tenant_id() AND s.id = ANY(sqlc.arg('ids')::uuid[])
  AND s.deleted_at IS NOT NULL AND s.deleted_at < sqlc.arg('cutoff')::timestamptz;

-- name: ExpiredTrashedReleases :many
SELECT r.id, r.hub_id
FROM release r
WHERE r.tenant_id = current_tenant_id()
  AND r.deleted_at IS NOT NULL AND r.deleted_at < sqlc.arg('cutoff')::timestamptz
  AND NOT (r.id = ANY(coalesce(sqlc.narg('passed')::uuid[], '{}')))
ORDER BY r.deleted_at, r.id
LIMIT sqlc.arg('batch')::int
FOR UPDATE OF r SKIP LOCKED;

-- name: DeleteTrashedReleases :execrows
DELETE FROM release r
WHERE r.tenant_id = current_tenant_id() AND r.id = ANY(sqlc.arg('ids')::uuid[])
  AND r.deleted_at IS NOT NULL AND r.deleted_at < sqlc.arg('cutoff')::timestamptz;

-- name: ExpiredTrashedTimeRecords :many
-- A record is its person's own words, and lies where its entry lies.
SELECT t.id, t.account_id, tc.parent_id AS hub_id, ti.collection_id
FROM time_record t
LEFT JOIN work_item ti ON ti.tenant_id = t.tenant_id AND ti.id = t.entry_id
LEFT JOIN container tc ON tc.tenant_id = ti.tenant_id AND tc.id = ti.collection_id
WHERE t.tenant_id = current_tenant_id()
  AND t.deleted_at IS NOT NULL AND t.deleted_at < sqlc.arg('cutoff')::timestamptz
  AND NOT (t.id = ANY(coalesce(sqlc.narg('passed')::uuid[], '{}')))
ORDER BY t.deleted_at, t.id
LIMIT sqlc.arg('batch')::int
FOR UPDATE OF t SKIP LOCKED;

-- name: DeleteTrashedTimeRecords :execrows
DELETE FROM time_record t
WHERE t.tenant_id = current_tenant_id() AND t.id = ANY(sqlc.arg('ids')::uuid[])
  AND t.deleted_at IS NOT NULL AND t.deleted_at < sqlc.arg('cutoff')::timestamptz;

-- name: DeleteThinnedPageVersions :execrows
-- Page versions past the period that are neither named nor the newest of their day (UTC), oldest
-- first; a version in a held hub or by a held or restricted author stays.
DELETE FROM page_version v
WHERE (v.tenant_id, v.page_id, v.seq) IN (
  SELECT d.tenant_id, d.page_id, d.seq FROM page_version d
  JOIN page p ON p.tenant_id = d.tenant_id AND p.id = d.page_id
  WHERE d.tenant_id = current_tenant_id() AND d.name = ''
    AND d.created_at < sqlc.arg('cutoff')::timestamptz
    AND NOT (p.hub_id = ANY(coalesce(sqlc.narg('held_hubs')::uuid[], '{}')))
    AND (d.author_id IS NULL OR NOT (d.author_id = ANY(coalesce(sqlc.narg('held_accounts')::uuid[], '{}'))))
    AND EXISTS (
      SELECT 1 FROM page_version n
       WHERE n.tenant_id = d.tenant_id AND n.page_id = d.page_id AND n.seq > d.seq
         AND (n.created_at AT TIME ZONE 'UTC')::date = (d.created_at AT TIME ZONE 'UTC')::date)
  ORDER BY d.created_at
  LIMIT sqlc.arg('batch')::int
);

-- name: CountThinnedPageVersions :one
SELECT count(*) FROM (
  SELECT 1 FROM page_version d
  JOIN page p ON p.tenant_id = d.tenant_id AND p.id = d.page_id
  WHERE d.tenant_id = current_tenant_id() AND d.name = ''
    AND d.created_at < sqlc.arg('cutoff')::timestamptz
    AND NOT (p.hub_id = ANY(coalesce(sqlc.narg('held_hubs')::uuid[], '{}')))
    AND (d.author_id IS NULL OR NOT (d.author_id = ANY(coalesce(sqlc.narg('held_accounts')::uuid[], '{}'))))
    AND EXISTS (
      SELECT 1 FROM page_version n
       WHERE n.tenant_id = d.tenant_id AND n.page_id = d.page_id AND n.seq > d.seq
         AND (n.created_at AT TIME ZONE 'UTC')::date = (d.created_at AT TIME ZONE 'UTC')::date)
  LIMIT sqlc.arg('ceiling')::int
) AS due;

-- A whiteboard's history past the WHITEBOARD_HISTORY period (UC-CNV-06, UC-CNV-09): unnamed
-- versions not kept before a restore that are not the newest of their day (UTC), oldest first,
-- as a page's are thinned, and threads resolved before the cutoff, whose replies go by the
-- parent's cascade. A board in a held hub stays, and so does a version by a held or restricted
-- author or a thread one of them wrote in.

-- name: DeleteAgedWhiteboardVersions :execrows
DELETE FROM whiteboard_version v
WHERE (v.tenant_id, v.whiteboard_id, v.seq) IN (
  SELECT d.tenant_id, d.whiteboard_id, d.seq FROM whiteboard_version d
  JOIN whiteboard b ON b.tenant_id = d.tenant_id AND b.id = d.whiteboard_id
  WHERE d.tenant_id = current_tenant_id() AND d.name = '' AND d.before_restore_of = 0
    AND d.created_at < sqlc.arg('cutoff')::timestamptz
    AND NOT (b.hub_id = ANY(coalesce(sqlc.narg('held_hubs')::uuid[], '{}')))
    AND (d.author_id IS NULL OR NOT (d.author_id = ANY(coalesce(sqlc.narg('held_accounts')::uuid[], '{}'))))
    AND EXISTS (
      SELECT 1 FROM whiteboard_version n
       WHERE n.tenant_id = d.tenant_id AND n.whiteboard_id = d.whiteboard_id AND n.seq > d.seq
         AND (n.created_at AT TIME ZONE 'UTC')::date = (d.created_at AT TIME ZONE 'UTC')::date)
  ORDER BY d.created_at
  LIMIT sqlc.arg('batch')::int
);

-- name: CountAgedWhiteboardVersions :one
SELECT count(*) FROM (
  SELECT 1 FROM whiteboard_version d
  JOIN whiteboard b ON b.tenant_id = d.tenant_id AND b.id = d.whiteboard_id
  WHERE d.tenant_id = current_tenant_id() AND d.name = '' AND d.before_restore_of = 0
    AND d.created_at < sqlc.arg('cutoff')::timestamptz
    AND NOT (b.hub_id = ANY(coalesce(sqlc.narg('held_hubs')::uuid[], '{}')))
    AND (d.author_id IS NULL OR NOT (d.author_id = ANY(coalesce(sqlc.narg('held_accounts')::uuid[], '{}'))))
    AND EXISTS (
      SELECT 1 FROM whiteboard_version n
       WHERE n.tenant_id = d.tenant_id AND n.whiteboard_id = d.whiteboard_id AND n.seq > d.seq
         AND (n.created_at AT TIME ZONE 'UTC')::date = (d.created_at AT TIME ZONE 'UTC')::date)
  LIMIT sqlc.arg('ceiling')::int
) AS due;

-- name: DeleteAgedWhiteboardThreads :execrows
DELETE FROM whiteboard_comment c
WHERE (c.tenant_id, c.id) IN (
  SELECT t.tenant_id, t.id FROM whiteboard_comment t
  JOIN whiteboard b ON b.tenant_id = t.tenant_id AND b.id = t.whiteboard_id
  WHERE t.tenant_id = current_tenant_id() AND t.parent_id IS NULL
    AND t.resolved_at IS NOT NULL AND t.resolved_at < sqlc.arg('cutoff')::timestamptz
    AND NOT (b.hub_id = ANY(coalesce(sqlc.narg('held_hubs')::uuid[], '{}')))
    AND NOT EXISTS (
      SELECT 1 FROM whiteboard_comment w
       WHERE w.tenant_id = t.tenant_id AND (w.id = t.id OR w.parent_id = t.id)
         AND w.author_id = ANY(coalesce(sqlc.narg('held_accounts')::uuid[], '{}')))
  ORDER BY t.resolved_at
  LIMIT sqlc.arg('batch')::int
);

-- name: CountAgedWhiteboardThreads :one
SELECT count(*) FROM (
  SELECT 1 FROM whiteboard_comment t
  JOIN whiteboard b ON b.tenant_id = t.tenant_id AND b.id = t.whiteboard_id
  WHERE t.tenant_id = current_tenant_id() AND t.parent_id IS NULL
    AND t.resolved_at IS NOT NULL AND t.resolved_at < sqlc.arg('cutoff')::timestamptz
    AND NOT (b.hub_id = ANY(coalesce(sqlc.narg('held_hubs')::uuid[], '{}')))
    AND NOT EXISTS (
      SELECT 1 FROM whiteboard_comment w
       WHERE w.tenant_id = t.tenant_id AND (w.id = t.id OR w.parent_id = t.id)
         AND w.author_id = ANY(coalesce(sqlc.narg('held_accounts')::uuid[], '{}')))
  LIMIT sqlc.arg('ceiling')::int
) AS due;
