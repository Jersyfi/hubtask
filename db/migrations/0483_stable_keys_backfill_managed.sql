-- 0336's walk again: on a managed database its owner is neither superuser nor BYPASSRLS,
-- FORCE hid every row from it, and the walk found nothing. The owner gives itself a policy on the
-- three tables for the walk's length, as 0459 does; a killed run's policies are dropped first.
-- On a database where 0336 did its work the walk finds no row. 0336 gives a hub its handle
-- itself and lets the triggers of 0293 draw the keys of views and rules.
--
-- Outside a transaction and committed every 500 rows, each walk recording its place in
-- migration_cursor (versioning-release.md §4). No version rises: 0336 raised none.

-- +goose NO TRANSACTION

-- +goose Up

-- +goose StatementBegin
DO $backfill$
DECLARE
  unrestricted boolean;
  walk         text;
  saved        text;
  batch        uuid[];
  one          uuid;
  after_ts     timestamptz;
  last_id      uuid;
BEGIN
  DROP POLICY IF EXISTS keys_backfill ON container;
  DROP POLICY IF EXISTS keys_backfill ON saved_view;
  DROP POLICY IF EXISTS keys_backfill ON automation_rule;
  SELECT rolsuper OR rolbypassrls INTO unrestricted FROM pg_roles WHERE rolname = current_user;
  IF NOT unrestricted THEN
    EXECUTE 'CREATE POLICY keys_backfill ON container TO CURRENT_USER '
         || 'USING (true) WITH CHECK (true)';
    EXECUTE 'CREATE POLICY keys_backfill ON saved_view TO CURRENT_USER '
         || 'USING (true) WITH CHECK (true)';
    EXECUTE 'CREATE POLICY keys_backfill ON automation_rule TO CURRENT_USER '
         || 'USING (true) WITH CHECK (true)';
  END IF;
  COMMIT;

  FOREACH walk IN ARRAY ARRAY['0483_stable_keys_hubs', '0483_stable_keys_views',
                              '0483_stable_keys_rules'] LOOP
    SELECT position INTO saved FROM migration_cursor WHERE name = walk;
    after_ts := coalesce(split_part(saved, '|', 1)::timestamptz, '-infinity');
    last_id := coalesce(split_part(saved, '|', 2)::uuid, '00000000-0000-0000-0000-000000000000');
    LOOP
      IF walk = '0483_stable_keys_hubs' THEN
        SELECT array_agg(id ORDER BY created_at, id), max(created_at) INTO batch, after_ts
          FROM (SELECT id, created_at FROM container
                WHERE type = 'HUB' AND handle IS NULL AND (created_at, id) > (after_ts, last_id)
                ORDER BY created_at, id LIMIT 500) AS page;
      ELSIF walk = '0483_stable_keys_views' THEN
        SELECT array_agg(id ORDER BY created_at, id), max(created_at) INTO batch, after_ts
          FROM (SELECT id, created_at FROM saved_view
                WHERE key IS NULL AND (created_at, id) > (after_ts, last_id)
                ORDER BY created_at, id LIMIT 500) AS page;
      ELSE
        SELECT array_agg(id ORDER BY created_at, id), max(created_at) INTO batch, after_ts
          FROM (SELECT id, created_at FROM automation_rule
                WHERE key IS NULL AND (created_at, id) > (after_ts, last_id)
                ORDER BY created_at, id LIMIT 500) AS page;
      END IF;
      EXIT WHEN batch IS NULL;
      last_id := batch[array_upper(batch, 1)];

      FOREACH one IN ARRAY batch LOOP
        IF walk = '0483_stable_keys_hubs' THEN
          UPDATE container
             SET handle = container_free_handle(tenant_id, container_handle_base(name), id)
          WHERE id = one AND handle IS NULL;
        ELSIF walk = '0483_stable_keys_views' THEN
          -- Setting the key to NULL draws it through 0293's trigger.
          UPDATE saved_view SET key = NULL WHERE id = one AND key IS NULL;
        ELSE
          UPDATE automation_rule SET key = NULL WHERE id = one AND key IS NULL;
        END IF;
      END LOOP;

      INSERT INTO migration_cursor (name, position, updated_at)
      VALUES (walk, after_ts::text || '|' || last_id::text, clock_timestamp())
      ON CONFLICT (name) DO UPDATE
        SET position = EXCLUDED.position, updated_at = EXCLUDED.updated_at;
      COMMIT;
    END LOOP;
    DELETE FROM migration_cursor WHERE name = walk;
    COMMIT;
  END LOOP;

  DROP POLICY IF EXISTS keys_backfill ON container;
  DROP POLICY IF EXISTS keys_backfill ON saved_view;
  DROP POLICY IF EXISTS keys_backfill ON automation_rule;
  COMMIT;
END $backfill$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
