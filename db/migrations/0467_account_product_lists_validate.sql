-- Validates 0466's bounds on the products a person has seen, orders and hides: every row holds a
-- list the old bound of nine took. Without a transaction, under a lock writes pass.

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE account VALIDATE CONSTRAINT account_products_seen_modules;
ALTER TABLE account VALIDATE CONSTRAINT account_nav_modules;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
