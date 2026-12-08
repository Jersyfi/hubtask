-- Validates the constraints 0452 and 0455 added NOT VALID. Without a transaction, so writes pass
-- while each scans. No row can fail: nothing wrote a level or a parent in another place before 0451.
-- The CHECK of one parent of either kind is validated in 0457, in a file of its own.

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE work_item VALIDATE CONSTRAINT work_item_level_own_check;
ALTER TABLE work_item VALIDATE CONSTRAINT work_item_level_fkey;
ALTER TABLE work_item VALIDATE CONSTRAINT work_item_part_of_fkey;
ALTER TABLE work_item VALIDATE CONSTRAINT work_item_part_of_not_self_check;
ALTER TABLE entry_type VALIDATE CONSTRAINT entry_type_level_key_check;
ALTER TABLE entry_type VALIDATE CONSTRAINT entry_type_level_fkey;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
