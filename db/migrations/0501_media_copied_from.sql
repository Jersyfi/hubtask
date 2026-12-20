-- The file an office file was copied from (UC-MED-06, UC-CNV-08): an attach of somebody else's
-- office file to an entry that already holds a copy of it answers that copy, so a retried attach
-- or a replayed push makes no second copy. Written once, by the copy; empty for every other file
-- and for a copy made before this migration.
--
-- Additive and safe for a rolling update (rule 12): a nullable column without a default is a
-- catalogue change only, and a process of the previous release neither reads nor writes it. No
-- foreign key: the source may go before its copy, and the copy stays. No index: the attach reads
-- it through the entry's own attachments.

-- +goose Up
ALTER TABLE media_object ADD COLUMN IF NOT EXISTS copied_from uuid;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
