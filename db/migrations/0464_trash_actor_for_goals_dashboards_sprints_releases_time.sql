-- Who trashed a goal, a dashboard, a sprint, a release or a time record, so that the one trash names
-- the person for them as it does for pages and boards (0378) - the owner's word, replacing 0461's
-- "it stays in the audit trail". The same pair as 0070 and 0378 and for the same reasons: a kind
-- and a nullable identifier, nullable for good, since a row trashed before this migration never
-- learns who did it. No CHECK naming the kinds (0070).
--
-- Expand only (rule 12): two nullable columns without a default on each table are a catalogue
-- change; the previous version neither writes nor reads them, and a restore it performs leaves
-- them on a row no longer trashed, which the trash listing never reads.

-- +goose Up
SET lock_timeout = '5s';

ALTER TABLE goal ADD COLUMN IF NOT EXISTS deleted_by_type text, ADD COLUMN IF NOT EXISTS deleted_by_id uuid;
ALTER TABLE dashboard ADD COLUMN IF NOT EXISTS deleted_by_type text, ADD COLUMN IF NOT EXISTS deleted_by_id uuid;
ALTER TABLE sprint ADD COLUMN IF NOT EXISTS deleted_by_type text, ADD COLUMN IF NOT EXISTS deleted_by_id uuid;
ALTER TABLE release ADD COLUMN IF NOT EXISTS deleted_by_type text, ADD COLUMN IF NOT EXISTS deleted_by_id uuid;
ALTER TABLE time_record ADD COLUMN IF NOT EXISTS deleted_by_type text, ADD COLUMN IF NOT EXISTS deleted_by_id uuid;

RESET lock_timeout;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
