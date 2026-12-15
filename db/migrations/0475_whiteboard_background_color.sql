-- A board's colour (UC-CNV-01 check 36; whiteboard specification §14.3): DEFAULT, AMBER, BLUE,
-- GREEN or VIOLET, the same for everyone, each person seeing its light or dark tone.
--
-- Additive and safe for a rolling update (rule 12): a constant default is a catalogue change only.
-- An older process's insert takes the default and its update leaves the column alone. No inline
-- CHECK on a released table: every path that sets it takes the value from the domain's
-- ParseBackgroundColor or its constants.

-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE whiteboard ADD COLUMN IF NOT EXISTS background_color text NOT NULL DEFAULT 'DEFAULT';
RESET lock_timeout;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
