-- An entry type may sit on one level (UC-WRK-47 check 13): entry_type.level_key, null for a type
-- usable on every level of its shape. A system level has no stored key, so a type names only a
-- level of the workspace's own. The reference names the level by key alone: that the level's shape
-- is the type's is held by the application, as for work_item.level, because an archive names a row
-- by one key column and the shape alone names none.
--
-- One brief lock on the small entry_type; both constraints NOT VALID, validated in 0456. An older
-- process neither reads nor writes the column (rule 12).

-- +goose Up
SET LOCAL lock_timeout = '5s';

ALTER TABLE entry_type
  ADD COLUMN IF NOT EXISTS level_key text,
  ADD CONSTRAINT entry_type_level_key_check
    CHECK (level_key IS NULL OR level_key NOT IN ('task', 'work_package', 'activity')) NOT VALID,
  ADD CONSTRAINT entry_type_level_fkey
    FOREIGN KEY (tenant_id, level_key) REFERENCES level (tenant_id, key) NOT VALID;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
