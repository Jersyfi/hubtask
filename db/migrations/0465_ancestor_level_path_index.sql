-- The index the grouping by ancestor asks for each head (specification "levels", data §5): whether
-- the head's subtree holds another entry on the level, read by the level and the path range.
--
-- The level leads after the tenant and the entry's type is left out: under row-level security an
-- enum's equality is not leakproof, so `type = $1::item_type` is a filter behind the tenant policy
-- and never narrows an index (known-traps.md, "A function under row-level security"). The level is
-- keyed as a CASE, as wi_by_level_idx is. Built CONCURRENTLY without a transaction, so writes
-- pass; a leftover invalid index from a killed run is dropped first.

-- +goose NO TRANSACTION

-- +goose Up

-- +goose StatementBegin
DO $leftover$
BEGIN
  SET LOCAL lock_timeout = '5s';
  IF EXISTS (SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
              WHERE NOT i.indisvalid AND c.relname = 'wi_by_level_path_idx') THEN
    DROP INDEX IF EXISTS wi_by_level_path_idx;
  END IF;
END
$leftover$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS wi_by_level_path_idx
  ON work_item (tenant_id, (CASE WHEN level IS NULL THEN '' ELSE level END), path text_pattern_ops)
  INCLUDE (type, id)
  WHERE deleted_at IS NULL;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
