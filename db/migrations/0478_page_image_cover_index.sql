-- The index the media clean-up reads a workspace's image covers through (data-protection.md §5): a
-- page's image cover names a file in its document, and seven statements ask whether a cover names a
-- file. Under row level security `->>` is no index condition (known-traps.md, "A function under
-- row-level security"), so each statement reads the workspace's image covers once, through this
-- partial index, and matches the files against what it read. Built CONCURRENTLY without a
-- transaction, so writes to pages pass; a leftover invalid index from a killed run is dropped first.

-- +goose NO TRANSACTION

-- +goose Up

-- +goose StatementBegin
DO $leftover$
BEGIN
  SET LOCAL lock_timeout = '5s';
  IF EXISTS (SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
              WHERE NOT i.indisvalid AND c.relname = 'page_image_cover_idx') THEN
    DROP INDEX IF EXISTS page_image_cover_idx;
  END IF;
END
$leftover$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS page_image_cover_idx
  ON page (tenant_id, (cover->>'key'))
  WHERE cover->>'source' = 'IMAGE';

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
