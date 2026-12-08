-- The entry's level and its parent in another place, held by the database (UC-WRK-47, UC-WRK-48):
-- a stored level is a level of the workspace's own (a system level is null, one spelling per
-- level), it exists, a parent in another place exists in the same workspace, an entry has one parent
-- of either kind, and never itself.
--
-- One ALTER, every clause NOT VALID, so it scans nothing under its brief lock; 0456 and 0457
-- validate outside a transaction. The parent reference is deferrable, as page_parent_fkey: a
-- restore writes in identifier order and may write a part before its parent. Its ON DELETE SET NULL
-- is the net under the purge, which clears the parts itself and writes their history first.

-- +goose Up
SET LOCAL lock_timeout = '5s';

ALTER TABLE work_item
  ADD CONSTRAINT work_item_level_own_check
    CHECK (level IS NULL OR (level ~ '^[a-z][a-z0-9_]{0,49}$'
                             AND level NOT IN ('task', 'work_package', 'activity'))) NOT VALID,
  ADD CONSTRAINT work_item_level_fkey
    FOREIGN KEY (tenant_id, level) REFERENCES level (tenant_id, key) NOT VALID,
  ADD CONSTRAINT work_item_part_of_fkey
    FOREIGN KEY (tenant_id, part_of_id) REFERENCES work_item (tenant_id, id)
    ON DELETE SET NULL (part_of_id) DEFERRABLE INITIALLY DEFERRED NOT VALID,
  ADD CONSTRAINT work_item_part_of_or_parent_check
    CHECK (parent_id IS NULL OR part_of_id IS NULL) NOT VALID,
  ADD CONSTRAINT work_item_part_of_not_self_check
    CHECK (part_of_id IS DISTINCT FROM id) NOT VALID;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
