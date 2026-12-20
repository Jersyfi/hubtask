-- A board's background (UC-CNV-01 check 32; whiteboard specification §13.3): DOTS, LINES or NONE,
-- the same for everyone, dots by default.
--
-- Additive and safe for a rolling update (rule 12): a constant default is a catalogue change only,
-- without a rewrite of the table. An older process's insert takes the default and its update
-- leaves the column alone. No inline CHECK on a released table (versioning-release.md, the
-- migration rules): every path that sets it takes the value from the domain's ParseBackground or
-- its constants.

-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE whiteboard ADD COLUMN IF NOT EXISTS background text NOT NULL DEFAULT 'DOTS';
RESET lock_timeout;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
