-- The indexes the levels read by (specification "levels", data §5). wi_part_of_idx and
-- wi_level_key_idx come first: 0455's references need them, the cascading one by
-- TestEveryCascadingForeignKeyHasAnIndex.
--
-- Built CONCURRENTLY without a transaction, so writes pass; a leftover invalid index from a killed
-- run is dropped first. The names avoid the prefix wi_level_: wi_level_order_idx already means one
-- rung of the tree. wi_by_level_idx keys the level as a CASE, not a COALESCE: under row-level
-- security a COALESCE is filtered behind the tenant policy and never narrows the index
-- (known-traps.md, "A COALESCE under row-level security").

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
       AND c.relname IN ('wi_part_of_idx', 'wi_level_key_idx', 'wi_by_level_idx',
                         'wi_board_level_bucket_idx', 'wi_board_level_status_idx')
  LOOP
    EXECUTE format('DROP INDEX IF EXISTS %I', leftover);
  END LOOP;
END
$leftover$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS wi_part_of_idx
  ON work_item (tenant_id, part_of_id) WHERE part_of_id IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS wi_level_key_idx
  ON work_item (tenant_id, level) WHERE level IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS wi_by_level_idx
  ON work_item (tenant_id, collection_id, type, (CASE WHEN level IS NULL THEN '' ELSE level END), order_key COLLATE "C", id)
  WHERE deleted_at IS NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS wi_board_level_bucket_idx
  ON work_item (tenant_id, collection_id, (coalesce(level, '')), bucket_id, order_key COLLATE "C", id)
  WHERE deleted_at IS NULL AND type = 'TASK';

CREATE INDEX CONCURRENTLY IF NOT EXISTS wi_board_level_status_idx
  ON work_item (tenant_id, collection_id, (coalesce(level, '')), status, order_key COLLATE "C", id)
  WHERE deleted_at IS NULL AND type = 'TASK';

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
