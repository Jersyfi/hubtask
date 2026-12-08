-- The views List and Tasks offer now, given to the structure layers that stored the old ones
-- (specification "levels", data §6.3; C-4): a layer holds a copy of its preset's values, so a
-- collection made from List or Tasks before this release would otherwise never offer a board.
-- Only exactly the old values change - jsonb equality, where array order counts - so a value a
-- person chose, a reordered one included, stays. work.ViewsUpgrade holds the same match, and
-- TestTheViewsBackfillMatchesViewsUpgrade holds the literals below to it.
--
-- Outside a transaction and committed every 500 rows, each walk recording its position in
-- migration_cursor, so a killed run resumes after its last batch (versioning-release.md §4). A
-- migrator that is neither superuser nor BYPASSRLS gives itself a policy for the length of the
-- walk, as 0235 does; a killed run's policies are dropped before the next run starts. The version
-- rises with each rewrite, so a client that read the old structure gets a 409 instead of saving
-- the old value back.

-- +goose NO TRANSACTION

-- +goose Up

-- +goose StatementBegin
DO $backfill$
DECLARE
  old_list     constant jsonb := '{"offered": ["LIST_COLLAPSED"], "default": "LIST_COLLAPSED"}';
  old_tasks    constant jsonb := '{"offered": ["LIST_COLLAPSED", "LIST_EXPANDED"], "default": "LIST_COLLAPSED"}';
  every_layout constant jsonb := '{"offered": ["LIST_COLLAPSED", "LIST_EXPANDED", "KANBAN", "TIMELINE", "CALENDAR"], "default": "LIST_COLLAPSED"}';
  unrestricted boolean;
  saved        text;
  batch        uuid[];
  after_ts     timestamptz;
  last_id      uuid;
BEGIN
  DROP POLICY IF EXISTS views_backfill ON container;
  DROP POLICY IF EXISTS views_backfill ON tenant;
  DROP POLICY IF EXISTS views_backfill ON structure_preset;
  SELECT rolsuper OR rolbypassrls INTO unrestricted FROM pg_roles WHERE rolname = current_user;
  IF NOT unrestricted THEN
    EXECUTE 'CREATE POLICY views_backfill ON container TO CURRENT_USER USING (true) WITH CHECK (true)';
    EXECUTE 'CREATE POLICY views_backfill ON tenant TO CURRENT_USER USING (true) WITH CHECK (true)';
    EXECUTE 'CREATE POLICY views_backfill ON structure_preset TO CURRENT_USER USING (true) WITH CHECK (true)';
  END IF;
  COMMIT;

  -- Hubs and collections, oldest first.
  SELECT position INTO saved FROM migration_cursor WHERE name = '0459_views_containers';
  after_ts := coalesce(split_part(saved, '|', 1)::timestamptz, '-infinity');
  last_id := coalesce(split_part(saved, '|', 2)::uuid, '00000000-0000-0000-0000-000000000000');
  LOOP
    SELECT array_agg(id ORDER BY created_at, id), max(created_at) INTO batch, after_ts
      FROM (SELECT id, created_at FROM container
            WHERE (created_at, id) > (after_ts, last_id)
              AND policies #> '{structure,settings,views}' IN (old_list, old_tasks)
            ORDER BY created_at, id LIMIT 500) AS page;
    EXIT WHEN batch IS NULL;
    last_id := batch[array_upper(batch, 1)];
    UPDATE container
       SET policies = jsonb_set(policies, '{structure,settings,views}', every_layout),
           version = version + 1, updated_at = now()
     WHERE id = ANY(batch) AND policies #> '{structure,settings,views}' IN (old_list, old_tasks);
    INSERT INTO migration_cursor (name, position, updated_at)
    VALUES ('0459_views_containers', after_ts::text || '|' || last_id::text, clock_timestamp())
    ON CONFLICT (name) DO UPDATE SET position = EXCLUDED.position, updated_at = EXCLUDED.updated_at;
    COMMIT;
  END LOOP;

  -- The workspaces' own layers, by id.
  SELECT position INTO saved FROM migration_cursor WHERE name = '0459_views_workspaces';
  last_id := coalesce(saved::uuid, '00000000-0000-0000-0000-000000000000');
  LOOP
    SELECT array_agg(id ORDER BY id) INTO batch
      FROM (SELECT id FROM tenant
            WHERE id > last_id AND settings #> '{structure,settings,views}' IN (old_list, old_tasks)
            ORDER BY id LIMIT 500) AS page;
    EXIT WHEN batch IS NULL;
    last_id := batch[array_upper(batch, 1)];
    UPDATE tenant
       SET settings = jsonb_set(settings, '{structure,settings,views}', every_layout),
           version = version + 1, updated_at = now()
     WHERE id = ANY(batch) AND settings #> '{structure,settings,views}' IN (old_list, old_tasks);
    INSERT INTO migration_cursor (name, position, updated_at)
    VALUES ('0459_views_workspaces', last_id::text, clock_timestamp())
    ON CONFLICT (name) DO UPDATE SET position = EXCLUDED.position, updated_at = EXCLUDED.updated_at;
    COMMIT;
  END LOOP;

  -- Saved presets of the workspaces and of the installation: few rows, one statement each.
  UPDATE structure_preset
     SET settings = jsonb_set(settings, '{views}', every_layout), version = version + 1
   WHERE settings -> 'views' IN (old_list, old_tasks);
  UPDATE installation_preset
     SET settings = jsonb_set(settings, '{views}', every_layout), version = version + 1, updated_at = now()
   WHERE settings -> 'views' IN (old_list, old_tasks);

  DELETE FROM migration_cursor WHERE name IN ('0459_views_containers', '0459_views_workspaces');
  DROP POLICY IF EXISTS views_backfill ON container;
  DROP POLICY IF EXISTS views_backfill ON tenant;
  DROP POLICY IF EXISTS views_backfill ON structure_preset;
  COMMIT;
END $backfill$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (AGENTS.md rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
