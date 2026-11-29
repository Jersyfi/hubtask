-- Goals, dashboards, sprints, releases and time records go to a trash (specification "levels",
-- application §4; concept §7.3, trash and restore as a base function of every object): a row whose
-- deleted_at is set is trashed, restored by clearing it, and deleted for good after the
-- workspace's trash period. Who trashed it stays in the audit trail, so no new personal column.
--
-- Additive and safe for a rolling update (rule 12): a nullable column without a default is a
-- catalogue change only, and an older process neither reads nor writes it - it keeps deleting for
-- good until it is replaced. The trash indexes are partial on deleted_at IS NOT NULL, so they stay
-- empty until the first row is trashed; built CONCURRENTLY without a transaction, a leftover
-- invalid index from a killed run is dropped first.

-- +goose NO TRANSACTION

-- +goose Up
SET lock_timeout = '5s';

ALTER TABLE goal ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
ALTER TABLE dashboard ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
ALTER TABLE sprint ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
ALTER TABLE release ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
ALTER TABLE time_record ADD COLUMN IF NOT EXISTS deleted_at timestamptz;

-- +goose StatementBegin
DO $leftover$
DECLARE leftover text;
BEGIN
  FOR leftover IN
    SELECT c.relname FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
     WHERE NOT i.indisvalid
       AND c.relname IN ('goal_trashed_idx', 'dashboard_trashed_idx', 'sprint_trashed_idx',
                         'release_trashed_idx', 'time_record_trashed_idx')
  LOOP
    EXECUTE format('DROP INDEX IF EXISTS %I', leftover);
  END LOOP;
END
$leftover$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS goal_trashed_idx
  ON goal (tenant_id, deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS dashboard_trashed_idx
  ON dashboard (tenant_id, deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS sprint_trashed_idx
  ON sprint (tenant_id, deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS release_trashed_idx
  ON release (tenant_id, deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS time_record_trashed_idx
  ON time_record (tenant_id, deleted_at) WHERE deleted_at IS NOT NULL;

RESET lock_timeout;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
