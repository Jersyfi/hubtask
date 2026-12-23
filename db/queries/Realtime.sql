-- Live documents (migration 0237, F-8). The tenant is the transaction's in every statement
-- (ADR-0010).

-- name: OpenRealtimeDocument :exec
-- The head of a document, created on its first update.
INSERT INTO realtime_document (tenant_id, kind, document_id, created_at, updated_at)
VALUES (current_tenant_id(), sqlc.arg('kind'), sqlc.arg('document_id'), sqlc.arg('at'), sqlc.arg('at'))
ON CONFLICT (tenant_id, kind, document_id) DO NOTHING;

-- name: AdvanceRealtimeHead :one
-- Takes the next place; the row lock orders two writers of one document.
UPDATE realtime_document SET head_seq = head_seq + 1, updated_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id')
RETURNING head_seq;

-- name: AdvanceHeldRealtimeHead :one
-- As AdvanceRealtimeHead, for a writer of the document's own generation only; no row is a
-- generation that moved, or one that still owes its seed.
UPDATE realtime_document SET head_seq = head_seq + 1, updated_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id')
  AND generation = sqlc.arg('held') AND NOT seed_owed
RETURNING head_seq;

-- name: SeedRealtimeDocument :one
-- Takes the generation's first place for its seed, once: a second seed finds none owed.
UPDATE realtime_document SET head_seq = head_seq + 1, snapshot_seq = head_seq + 1, seed_owed = false,
  updated_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id')
  AND generation = sqlc.arg('held') AND seed_owed AND head_seq = base_seq
RETURNING head_seq;

-- name: ResetRealtimeDocument :one
-- Starts a new generation after everything the log holds; no row is the generation drawn being the
-- one held.
INSERT INTO realtime_document (tenant_id, kind, document_id, generation, seed_owed, based_at, generation_cause,
  created_at, updated_at)
VALUES (current_tenant_id(), sqlc.arg('kind'), sqlc.arg('document_id'), sqlc.arg('generation'), sqlc.arg('owed'),
  sqlc.arg('at'), sqlc.arg('cause')::text, sqlc.arg('at'), sqlc.arg('at'))
ON CONFLICT (tenant_id, kind, document_id) DO UPDATE SET
  generation = EXCLUDED.generation, base_seq = realtime_document.head_seq, seed_owed = EXCLUDED.seed_owed,
  based_at = EXCLUDED.based_at, generation_cause = EXCLUDED.generation_cause, updated_at = EXCLUDED.updated_at
WHERE realtime_document.generation <> EXCLUDED.generation
RETURNING base_seq;

-- name: EraseRealtimeUpdates :exec
-- The log of the generations before the base, where an erasure may leave nothing for retention.
DELETE FROM realtime_update
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id')
  AND seq <= sqlc.arg('base');

-- name: EraseRealtimeSnapshots :exec
DELETE FROM realtime_snapshot
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id')
  AND up_to_seq <= sqlc.arg('base');

-- name: InsertRealtimeUpdate :exec
INSERT INTO realtime_update (tenant_id, kind, document_id, seq, data, author_id, created_at)
VALUES (current_tenant_id(), sqlc.arg('kind'), sqlc.arg('document_id'), sqlc.arg('seq'), sqlc.arg('data'),
  sqlc.narg('author_id'), sqlc.arg('at'));

-- name: RealtimeHead :one
SELECT head_seq, snapshot_seq, generation, base_seq, seed_owed, generation_cause FROM realtime_document
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id');

-- name: MaterializeRealtimeDocument :exec
-- The head of a document at a drawn generation, before its first update (migration 0489).
INSERT INTO realtime_document (tenant_id, kind, document_id, generation, seed_owed, created_at, updated_at)
VALUES (current_tenant_id(), sqlc.arg('kind'), sqlc.arg('document_id'), sqlc.arg('generation'), sqlc.arg('owed'),
  sqlc.arg('at'), sqlc.arg('at'))
ON CONFLICT (tenant_id, kind, document_id) DO NOTHING;

-- name: LatestRealtimeSnapshot :one
-- Of the generation: a snapshot at or below the base is an earlier one's.
SELECT up_to_seq, state, created_at FROM realtime_snapshot
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id')
  AND up_to_seq > sqlc.arg('base')
ORDER BY up_to_seq DESC
LIMIT 1;

-- name: RealtimeUpdatesSince :many
SELECT seq, data, author_id, created_at FROM realtime_update
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id')
  AND seq > sqlc.arg('after')
ORDER BY seq
LIMIT sqlc.arg('batch');

-- name: AdvanceRealtimeSnapshot :execrows
-- Moves the head's snapshot mark forward only, within the generation the snapshot was made under;
-- zero rows is a snapshot at or past this one stored meanwhile, or a generation that moved.
UPDATE realtime_document SET snapshot_seq = sqlc.arg('up_to_seq'), updated_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id')
  AND generation = sqlc.arg('held') AND base_seq < sqlc.arg('up_to_seq')
  AND snapshot_seq < sqlc.arg('up_to_seq') AND head_seq >= sqlc.arg('up_to_seq');

-- name: InsertRealtimeSnapshot :exec
INSERT INTO realtime_snapshot (tenant_id, kind, document_id, up_to_seq, state, created_at)
VALUES (current_tenant_id(), sqlc.arg('kind'), sqlc.arg('document_id'), sqlc.arg('up_to_seq'), sqlc.arg('state'),
  sqlc.arg('at'));

-- name: SupersedeRealtimeSnapshots :exec
UPDATE realtime_snapshot SET superseded_at = sqlc.arg('at')
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id')
  AND up_to_seq < sqlc.arg('up_to_seq') AND superseded_at IS NULL;

-- name: EraseRealtimeDocument :exec
-- The log and the snapshots go with the head (ON DELETE CASCADE).
DELETE FROM realtime_document
WHERE tenant_id = current_tenant_id() AND kind = sqlc.arg('kind') AND document_id = sqlc.arg('document_id');

-- name: CountExpiredRealtimeUpdates :one
-- What retention may remove: the updates a snapshot older than the cutoff covers, and those of the
-- generations a reset ended before it, counted up to a ceiling (migration 0361: compacted by range,
-- never marked).
SELECT count(*)::int FROM (
  SELECT 1 FROM realtime_update u
  JOIN (
    SELECT c.kind, c.document_id, max(c.up_to)::bigint AS up_to_seq FROM (
      SELECT s.kind, s.document_id, s.up_to_seq AS up_to FROM realtime_snapshot s
      WHERE s.tenant_id = current_tenant_id() AND s.created_at < sqlc.arg('cutoff')
      UNION ALL
      SELECT d.kind, d.document_id, d.base_seq FROM realtime_document d
      WHERE d.tenant_id = current_tenant_id() AND d.based_at < sqlc.arg('cutoff')
    ) c GROUP BY c.kind, c.document_id
  ) covered ON u.kind = covered.kind AND u.document_id = covered.document_id AND u.seq <= covered.up_to_seq
  WHERE u.tenant_id = current_tenant_id()
  LIMIT sqlc.arg('ceiling')
) expired;

-- name: CountExpiredRealtimeSnapshots :one
SELECT count(*)::int FROM (
  SELECT 1 FROM realtime_snapshot
  WHERE tenant_id = current_tenant_id() AND superseded_at < sqlc.arg('cutoff')
  LIMIT sqlc.arg('ceiling')
) expired;

-- name: DeleteExpiredRealtimeUpdates :execrows
DELETE FROM realtime_update u
WHERE u.tenant_id = current_tenant_id() AND (u.kind, u.document_id, u.seq) IN (
  SELECT e.kind, e.document_id, e.seq FROM realtime_update e
  JOIN (
    SELECT c.kind, c.document_id, max(c.up_to)::bigint AS up_to_seq FROM (
      SELECT s.kind, s.document_id, s.up_to_seq AS up_to FROM realtime_snapshot s
      WHERE s.tenant_id = current_tenant_id() AND s.created_at < sqlc.arg('cutoff')
      UNION ALL
      SELECT d.kind, d.document_id, d.base_seq FROM realtime_document d
      WHERE d.tenant_id = current_tenant_id() AND d.based_at < sqlc.arg('cutoff')
    ) c GROUP BY c.kind, c.document_id
  ) covered ON e.kind = covered.kind AND e.document_id = covered.document_id AND e.seq <= covered.up_to_seq
  WHERE e.tenant_id = current_tenant_id()
  LIMIT sqlc.arg('batch'));

-- name: DeleteExpiredRealtimeSnapshots :execrows
DELETE FROM realtime_snapshot s
WHERE s.tenant_id = current_tenant_id() AND (s.kind, s.document_id, s.up_to_seq) IN (
  SELECT e.kind, e.document_id, e.up_to_seq FROM realtime_snapshot e
  WHERE e.tenant_id = current_tenant_id() AND e.superseded_at < sqlc.arg('cutoff')
  LIMIT sqlc.arg('batch'));

-- name: NotifyAwareness :exec
-- A cursor or a presence for the document's connections on the other processes (offline-sync.md
-- §13): delivered at COMMIT on `hubtask_awareness`, never stored. The payload is the adapter's
-- bounded framing; PostgreSQL refuses one of 8000 bytes or more.
SELECT pg_notify('hubtask_awareness', sqlc.arg('payload')::text);
