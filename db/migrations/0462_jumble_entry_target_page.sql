-- A captured line filed as a note (specification "levels", application §2.8, contract §9): the
-- jumble entry names the page it became in target_page_id, as target_item_id names the item a
-- conversion produced. Like target_item_id it carries no foreign key: the entry is the provenance
-- of a settlement, and a page purged from the trash later leaves the record of what it became.
--
-- Additive and safe for a rolling update (rule 12): a nullable column without a default is a
-- catalogue change only, and an older process neither reads nor writes it.

-- +goose Up
SET lock_timeout = '5s';
ALTER TABLE jumble_entry ADD COLUMN IF NOT EXISTS target_page_id uuid;
RESET lock_timeout;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
