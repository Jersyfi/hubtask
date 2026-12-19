-- The index the media clean-up reads a workspace's intake attachments through (data-protection.md
-- §5): an intake entry names its files in an array, and seven statements ask whether an entry names
-- a file. Under row level security no array operator is an index condition (known-traps.md, "A
-- function under row-level security"), so a GIN index on the array is never entered by the
-- application; each statement reads the entries that carry files once, through this partial index,
-- and matches the files against what it read. Built CONCURRENTLY without a transaction, so intake
-- passes; a leftover invalid index from a killed run is dropped first.

-- +goose NO TRANSACTION

-- +goose Up

-- +goose StatementBegin
DO $leftover$
BEGIN
  SET LOCAL lock_timeout = '5s';
  IF EXISTS (SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
              WHERE NOT i.indisvalid AND c.relname = 'jumble_entry_attachments_idx') THEN
    DROP INDEX IF EXISTS jumble_entry_attachments_idx;
  END IF;
END
$leftover$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS jumble_entry_attachments_idx
  ON jumble_entry (tenant_id)
  WHERE attachments <> '{}';

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
