-- The board's level indexes take in the trash (specification "levels", data §5). The six board
-- statements move and count trashed entries with the board, so they carry no `deleted_at IS NULL`;
-- these indexes, partial on the shape alone, serve them.
-- The level is keyed as a CASE, not a COALESCE: under row-level security PostgreSQL counts a
-- COALESCE as leaky and filters it behind the tenant policy, so it never narrows the index
-- (known-traps.md, "A COALESCE under row-level security").
--
-- Built CONCURRENTLY without a transaction, so writes pass; a leftover invalid index from a killed
-- run is dropped first. The two drops at the end remove indexes that only a development database
-- built from an earlier draft of 0453 holds; everywhere else they find nothing.

-- +goose NO TRANSACTION

-- +goose Up

-- +goose StatementBegin
DO $leftover$
DECLARE leftover text;
BEGIN
  SET LOCAL lock_timeout = '5s';
  FOR leftover IN
    SELECT c.relname FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
     WHERE NOT i.indisvalid
       AND c.relname IN ('wi_board_on_level_bucket_idx', 'wi_board_on_level_status_idx')
  LOOP
    EXECUTE format('DROP INDEX IF EXISTS %I', leftover);
  END LOOP;
END
$leftover$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS wi_board_on_level_bucket_idx
  ON work_item (tenant_id, collection_id, (CASE WHEN level IS NULL THEN '' ELSE level END), bucket_id, order_key COLLATE "C", id)
  WHERE type = 'TASK';

CREATE INDEX CONCURRENTLY IF NOT EXISTS wi_board_on_level_status_idx
  ON work_item (tenant_id, collection_id, (CASE WHEN level IS NULL THEN '' ELSE level END), status, order_key COLLATE "C", id)
  WHERE type = 'TASK';

-- The planner takes an expression's statistics only from a non-partial index, and every index on
-- the level is partial: without these it reckons any level at 0.5 % of a collection and reads a
-- level of thousands by a plain index scan. ANALYZE (autovacuum) fills them.
CREATE STATISTICS IF NOT EXISTS wi_level_key_stat
  ON (CASE WHEN level IS NULL THEN '' ELSE level END) FROM work_item;

DROP INDEX CONCURRENTLY IF EXISTS wi_board_level_bucket_idx;

DROP INDEX CONCURRENTLY IF EXISTS wi_board_level_status_idx;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
