-- The place an object was first put (UC-MED-06, UC-CNV-08, UC-DOC-14): an office file edited
-- without a named holder is asked the right to change it there only. Written once, by the first
-- placement's claim; empty for an object placed before this migration, where the file's one holder
-- stands in for it. Numbered after the migrations reserved for later stages so that no other
-- number moves; the migrator applies files out of order.
--
-- Additive and safe for a rolling update (rule 12): a nullable column without a default is a
-- catalogue change only, and a process of the previous release neither reads nor writes it. The
-- check is added NOT VALID and validated in its own statement, so no write waits on a scan of the
-- released table (versioning-release.md §4).

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE media_object ADD COLUMN IF NOT EXISTS first_holder text;

-- +goose StatementBegin
DO $check$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'media_object_first_holder_check') THEN
    ALTER TABLE media_object ADD CONSTRAINT media_object_first_holder_check
      CHECK (first_holder ~ '^(item|whiteboard|page|ci):[0-9a-f-]{36}$') NOT VALID;
  END IF;
END
$check$;
-- +goose StatementEnd

ALTER TABLE media_object VALIDATE CONSTRAINT media_object_first_holder_check;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
