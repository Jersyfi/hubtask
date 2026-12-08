-- The products a person has seen, orders and hides in the sidebar may name every module: Insight
-- has a home of its own, so ten homes stand beside Workflows, and the bound of nine that 0383 and
-- 0387 set refused the tenth. The bound becomes the number of modules, eleven.
--
-- Expand only (rule 12): the looser bounds are added NOT VALID, so they take no scan under the
-- lock, and the old ones dropped; 0467 validates the new ones. A pod of the previous release
-- writes at most nine, which both bounds take.
-- +goose Up
SET lock_timeout = '5s';

-- +goose StatementBegin
DO $bound$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'account_products_seen_modules') THEN
    ALTER TABLE account ADD CONSTRAINT account_products_seen_modules
      CHECK (cardinality(products_seen) <= 11) NOT VALID;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'account_nav_modules') THEN
    ALTER TABLE account ADD CONSTRAINT account_nav_modules CHECK (
      cardinality(nav_products) <= 11 AND cardinality(nav_products_hidden) <= 11
      AND (nav_hubs_order IS NULL OR nav_hubs_order IN ('MANUAL', 'RECENT', 'NAME'))
      AND (nav_contents_mode IS NULL OR nav_contents_mode IN ('TREE', 'RECENT', 'NAME'))
    ) NOT VALID;
  END IF;
END
$bound$;
-- +goose StatementEnd
ALTER TABLE account DROP CONSTRAINT IF EXISTS account_products_seen_bound;
ALTER TABLE account DROP CONSTRAINT IF EXISTS account_nav_bound;

RESET lock_timeout;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
