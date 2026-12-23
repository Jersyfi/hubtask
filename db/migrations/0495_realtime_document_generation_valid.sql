-- Validates 0489's check on a live document's generation. Without a transaction, under a lock
-- writes pass.

-- +goose NO TRANSACTION

-- +goose Up
ALTER TABLE realtime_document VALIDATE CONSTRAINT realtime_document_generation_check;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
