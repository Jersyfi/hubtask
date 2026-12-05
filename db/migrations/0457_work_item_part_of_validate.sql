-- Validates 0455's "one parent of either kind" CHECK, in a file of its own. Without a transaction,
-- so writes pass while it scans.

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE work_item VALIDATE CONSTRAINT work_item_part_of_or_parent_check;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
