-- The words of every board written before 0452's trigger, then the index they are found through.
-- The backfill is a keyset walk over the primary key, one transaction per batch, as 0219's: no
-- lock on the board table outlives a batch, a run killed between batches resumes after the last
-- one it committed (migration_cursor), and a migrator without BYPASSRLS gives itself a policy for
-- the walk; a killed run leaves that policy committed, so a rerun drops it before making it again.
-- Neither scene nor title is written, so no other trigger fires and no version moves.
-- The index is built CONCURRENTLY, so the table is never locked against writes; an interrupted
-- build leaves an invalid index that IF NOT EXISTS would skip - drop it and run again.

-- +goose NO TRANSACTION

-- +goose Up
-- +goose StatementBegin
DO $backfill$
DECLARE
  unrestricted boolean;
  batch        uuid[];
  cursor_id    uuid;
BEGIN
  SELECT position::uuid INTO cursor_id FROM migration_cursor WHERE name = '0453_whiteboard_search_index';
  cursor_id := coalesce(cursor_id, '00000000-0000-0000-0000-000000000000');
  SELECT rolsuper OR rolbypassrls INTO unrestricted FROM pg_roles WHERE rolname = current_user;
  IF NOT unrestricted THEN
    EXECUTE 'DROP POLICY IF EXISTS search_words_backfill ON whiteboard';
    EXECUTE 'CREATE POLICY search_words_backfill ON whiteboard TO CURRENT_USER USING (true) WITH CHECK (true)';
  END IF;

  LOOP
    SELECT array_agg(id ORDER BY id) INTO batch
      FROM (SELECT id FROM whiteboard WHERE id > cursor_id ORDER BY id LIMIT 200) AS page;
    EXIT WHEN batch IS NULL;

    UPDATE whiteboard SET
      search_words = whiteboard_words_of(scene),
      search_document = setweight(to_tsvector('simple', title), 'A')
                     || setweight(to_tsvector('simple', whiteboard_words_of(scene)), 'B')
     WHERE id = ANY(batch);

    cursor_id := batch[array_upper(batch, 1)];
    INSERT INTO migration_cursor (name, position, updated_at)
    VALUES ('0453_whiteboard_search_index', cursor_id::text, clock_timestamp())
    ON CONFLICT (name) DO UPDATE SET position = EXCLUDED.position, updated_at = EXCLUDED.updated_at;
    COMMIT;
  END LOOP;
  DELETE FROM migration_cursor WHERE name = '0453_whiteboard_search_index';

  IF NOT unrestricted THEN
    EXECUTE 'DROP POLICY search_words_backfill ON whiteboard';
  END IF;
END $backfill$;
-- +goose StatementEnd

CREATE INDEX CONCURRENTLY IF NOT EXISTS whiteboard_search_idx
  ON whiteboard USING gin (search_document) WHERE deleted_at IS NULL;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
