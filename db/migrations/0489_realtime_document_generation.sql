-- A restore reaches the live document (UC-DOC-06, UC-DOC-15, UC-PRV-01): every door that replaces a
-- page's text starts a new generation of its live document. The rows at or below base_seq are the
-- earlier generations' history and are never handed out again; a page's new generation owes its
-- seed until a writer's is stored as its snapshot.
--
-- Expand only (rule 12): constant defaults are a catalogue change and rewrite nothing, and an older
-- binary reads none of the columns. No generation but 0 is written until the compatibility floor
-- has reached this migration. The check is added NOT VALID, and 0495 validates it.

-- +goose Up
ALTER TABLE realtime_document
  ADD COLUMN IF NOT EXISTS generation       bigint      NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS base_seq         bigint      NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS seed_owed        boolean     NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS based_at         timestamptz,
  ADD COLUMN IF NOT EXISTS generation_cause text;

-- +goose StatementBegin
DO $bound$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint
                 WHERE conname = 'realtime_document_generation_check') THEN
    ALTER TABLE realtime_document ADD CONSTRAINT realtime_document_generation_check CHECK (
      generation BETWEEN 0 AND 9007199254740991
      AND base_seq BETWEEN 0 AND head_seq
      AND (NOT seed_owed OR head_seq = base_seq)
      AND (generation_cause IS NULL
           OR generation_cause IN ('restore', 'discard', 'import', 'erasure'))
    ) NOT VALID;
  END IF;
END
$bound$;
-- +goose StatementEnd

-- A generation for a row the archive's import writes; 0 is never drawn.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION hubtask_realtime_generation() RETURNS bigint LANGUAGE sql VOLATILE AS
$$ SELECT (floor(random() * 9007199254740990))::bigint + 1 $$;
-- +goose StatementEnd

-- A new generation and a stored seed ring the document's channel at COMMIT, as an update does
-- (0303).
DROP TRIGGER IF EXISTS realtime_document_notify_generation ON realtime_document;
CREATE TRIGGER realtime_document_notify_generation
  AFTER UPDATE OF generation ON realtime_document
  FOR EACH ROW WHEN (NEW.generation IS DISTINCT FROM OLD.generation)
  EXECUTE FUNCTION hubtask_notify_document();
DROP TRIGGER IF EXISTS realtime_document_notify_generation_insert ON realtime_document;
CREATE TRIGGER realtime_document_notify_generation_insert
  AFTER INSERT ON realtime_document
  FOR EACH ROW WHEN (NEW.generation <> 0)
  EXECUTE FUNCTION hubtask_notify_document();
DROP TRIGGER IF EXISTS realtime_document_notify_seed ON realtime_document;
CREATE TRIGGER realtime_document_notify_seed
  AFTER UPDATE OF seed_owed ON realtime_document
  FOR EACH ROW WHEN (OLD.seed_owed AND NOT NEW.seed_owed)
  EXECUTE FUNCTION hubtask_notify_document();

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
