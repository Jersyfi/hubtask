-- A root need no longer be a task (UC-WRK-47 checks 3 and 5): the ladder decides which levels stand
-- alone. The CHECK "(type = 'TASK') = (parent_id IS NULL)" has no name (0001_init.sql), so it is
-- found by the columns it names - exactly type and parent_id -, not by its text, which may differ
-- between server versions. A CHECK that survives fails the migration rather than leave a database
-- that refuses every new ladder. The CHECK "bucket_id IS NULL OR type = 'TASK'" names bucket_id as
-- well and stays.
--
-- It only widens: every row a process of the previous release writes still passes (rule 12). A file
-- of its own, because its ALTER is built inside a DO block, which the lock test cannot read.

-- +goose Up
-- +goose StatementBegin
DO $root_is_a_task$
DECLARE found text;
BEGIN
  SET LOCAL lock_timeout = '5s';
  FOR found IN
    SELECT c.conname FROM pg_constraint c
     WHERE c.conrelid = 'work_item'::regclass AND c.contype = 'c'
       AND (SELECT array_agg(a.attname::text ORDER BY a.attname) FROM pg_attribute a
             WHERE a.attrelid = c.conrelid AND a.attnum = ANY (c.conkey)) = ARRAY['parent_id', 'type']
  LOOP
    EXECUTE format('ALTER TABLE work_item DROP CONSTRAINT %I', found);
  END LOOP;
  IF EXISTS (SELECT 1 FROM pg_constraint c
              WHERE c.conrelid = 'work_item'::regclass AND c.contype = 'c'
                AND (SELECT array_agg(a.attname::text ORDER BY a.attname) FROM pg_attribute a
                      WHERE a.attrelid = c.conrelid AND a.attnum = ANY (c.conkey)) = ARRAY['parent_id', 'type']) THEN
    RAISE EXCEPTION 'work_item still holds a CHECK over type and parent_id';
  END IF;
END $root_is_a_task$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
