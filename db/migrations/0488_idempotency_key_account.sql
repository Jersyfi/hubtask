-- The account a request key was reserved for: another account's record is refused, never
-- replayed (api-guidelines.md §5). Nullable and without a default: a pod of the previous release
-- inserts NULL and never reads it, and a new pod serves such a record as before, for its day. The
-- primary key stays, so nothing is rewritten. Expand only (rule 12).

-- +goose Up

ALTER TABLE idempotency_key ADD COLUMN IF NOT EXISTS account_id uuid;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
