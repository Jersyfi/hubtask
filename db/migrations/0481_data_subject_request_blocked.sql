-- A case the job cannot carry on waits with its reason (data-protection.md §4, UC-PRV-03 check 5):
-- the state BLOCKED, and the refusal as a code, its parameters (counts only) and its moment.
--
-- Expand only (rule 12): three nullable columns the previous release neither reads nor writes;
-- the checks added NOT VALID and validated outside the transaction that added them, so neither
-- holds a lock through a scan. A pod of the previous release never writes BLOCKED or a refusal.
-- The drop and the re-add of the status check sit in one block, so no moment exists in which the
-- column has no check.

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE data_subject_request
  ADD COLUMN IF NOT EXISTS refusal_code   text,
  ADD COLUMN IF NOT EXISTS refusal_params jsonb,
  ADD COLUMN IF NOT EXISTS refused_at     timestamptz;

-- +goose StatementBegin
DO $checks$
BEGIN
  ALTER TABLE data_subject_request DROP CONSTRAINT IF EXISTS data_subject_request_status_check;
  ALTER TABLE data_subject_request ADD CONSTRAINT data_subject_request_status_check
    CHECK (status IN ('RECEIVED','IN_PROGRESS','BLOCKED','COMPLETED','REJECTED')) NOT VALID;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'dsr_refusal_whole_check') THEN
    ALTER TABLE data_subject_request ADD CONSTRAINT dsr_refusal_whole_check
      CHECK (num_nulls(refusal_code, refusal_params, refused_at) IN (0, 3)) NOT VALID;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'dsr_refusal_state_check') THEN
    ALTER TABLE data_subject_request ADD CONSTRAINT dsr_refusal_state_check
      CHECK (refusal_code IS NULL OR status IN ('BLOCKED','REJECTED')) NOT VALID;
  END IF;
END
$checks$;
-- +goose StatementEnd

ALTER TABLE data_subject_request VALIDATE CONSTRAINT data_subject_request_status_check;
ALTER TABLE data_subject_request VALIDATE CONSTRAINT dsr_refusal_whole_check;
ALTER TABLE data_subject_request VALIDATE CONSTRAINT dsr_refusal_state_check;

-- A waiting case is open: the list, the overdue count and the extension read it with the others.
-- The old index's predicate implies this one's, so a pod of the previous release is served too.
-- An index a failed earlier run left invalid is dropped first, as 0480 does.
-- +goose StatementBegin
DO $leftover$
BEGIN
  SET LOCAL lock_timeout = '5s';
  IF EXISTS (SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
              WHERE NOT i.indisvalid AND c.relname = 'dsr_open_v2_idx') THEN
    DROP INDEX IF EXISTS dsr_open_v2_idx;
  END IF;
END
$leftover$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS dsr_open_v2_idx
  ON data_subject_request (tenant_id, status, due_at)
  WHERE status IN ('RECEIVED','IN_PROGRESS','BLOCKED');
DROP INDEX CONCURRENTLY IF EXISTS dsr_open_idx;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (AGENTS.md rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
