-- The version kept right before a restore carries the version brought back (UC-CNV-06 check 3,
-- D-08), so every reader's app words it in their own language, and neither the fold nor retention
-- takes it. Zero for every other version.
--
-- Expand only (rule 12): a constant default is a catalogue change and rewrites nothing; the bound
-- is added NOT VALID and validated in its own statement, so no write waits on a scan
-- (versioning-release.md §4). A process of the previous release neither reads nor writes the
-- column, and its inserts take the default.

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE whiteboard_version
  ADD COLUMN IF NOT EXISTS before_restore_of integer NOT NULL DEFAULT 0;

-- +goose StatementBegin
DO $bound$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint
                 WHERE conname = 'whiteboard_version_before_restore_check') THEN
    ALTER TABLE whiteboard_version ADD CONSTRAINT whiteboard_version_before_restore_check
      CHECK (before_restore_of >= 0) NOT VALID;
  END IF;
END
$bound$;
-- +goose StatementEnd

ALTER TABLE whiteboard_version VALIDATE CONSTRAINT whiteboard_version_before_restore_check;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
