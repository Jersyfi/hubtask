-- The stored count of an offered provider (ADR-0076 §1), unread since 0115 counts it where it is
-- read (ADR-0077 §1): the column, the function that moved it, and the owner's write policy that
-- only the function needed (0159). No binary of v0.10.2 or later names any of them; their provider
-- queries compute `count_provider_offers(id) AS offered_workspaces`.
--
-- A contract step (versioning-release.md §4). DROP COLUMN takes a brief lock on a table of a
-- handful of rows and rewrites nothing.

-- +goose Up
DROP POLICY IF EXISTS doors_write ON identity_provider;
DROP FUNCTION IF EXISTS move_provider_offer(uuid, integer);
ALTER TABLE identity_provider DROP COLUMN IF EXISTS offered_workspaces;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
