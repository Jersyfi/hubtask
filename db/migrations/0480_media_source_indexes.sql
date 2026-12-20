-- Two sources the media clean-up asks once per file (data-protection.md §5) had no index on the
-- file: a person's picture and an import's file. Each ask read every account or every import run of
-- the workspace, so a pass slowed with the workspace's people and its finished imports. Partial, as
-- the statements ask: a picture that is set, a run that waits or runs. The avatar's index serves its
-- foreign key's ON DELETE SET NULL as well. Built CONCURRENTLY without a transaction, so writes
-- pass; a leftover invalid index from a killed run is dropped first.

-- +goose NO TRANSACTION

-- +goose Up

-- +goose StatementBegin
DO $leftover$
BEGIN
  SET LOCAL lock_timeout = '5s';
  IF EXISTS (SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
              WHERE NOT i.indisvalid AND c.relname = 'account_avatar_media_idx') THEN
    DROP INDEX IF EXISTS account_avatar_media_idx;
  END IF;
  IF EXISTS (SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
              WHERE NOT i.indisvalid AND c.relname = 'import_run_waiting_media_idx') THEN
    DROP INDEX IF EXISTS import_run_waiting_media_idx;
  END IF;
END
$leftover$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS account_avatar_media_idx
  ON account (tenant_id, avatar_media_id)
  WHERE avatar_media_id IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS import_run_waiting_media_idx
  ON import_run (tenant_id, media_id)
  WHERE status IN ('PENDING', 'RUNNING');

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
