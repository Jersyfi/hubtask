-- Finds one entity's records in the change log, so that a deletion removes its earlier records
-- (Sync.sql, ForgetEarlierChanges; data-protection.md §5). Without it the statement reads every
-- record of the workspace's offline window. The index is created ON ONLY the parent, so this file
-- builds nothing and holds no partition: the migrator builds it on every partition already there
-- CONCURRENTLY and attaches it (cmd/migrate attachPartitionIndexes). Expand only (rule 12).

-- +goose Up

CREATE INDEX IF NOT EXISTS change_log_entity_idx ON ONLY change_log (tenant_id, entity_id);

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
