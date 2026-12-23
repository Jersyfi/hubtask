-- The trail's period on every database (UC-AUD-07 checks 3 and 4): the drop asks each partition
-- one workspace at a time, as that workspace, so the partition's own policy admits the rows under
-- FORCE, where the owner is neither superuser nor BYPASSRLS. No standing read across workspaces is
-- added. The stream drop counts its evidence the same way. Every read also names the workspace in
-- its predicate, which is what bounds it on a superuser database, where the setting binds nothing.
-- Where the owner may read across workspaces (superuser or BYPASSRLS), the default's aged count
-- also takes the rows of workspaces no longer in tenant; on a managed database it cannot see them.
-- Every count is made before the first detach, so the exclusive lock a detach takes on the trail
-- is not held while the function reads one workspace after another.
--
-- These functions set app.tenant_id themselves, one workspace at a time, and restore the caller's
-- value before they return: the exception to rule 3's wrapper that multi-tenancy.md §2.1 bounds.
--
-- Forward-only and safe for a rolling update: the same signatures and result columns; a pod of the
-- previous release gets real drops where it got `unreadable`, which its leader already handles.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION drop_audit_partition(default_days integer) RETURNS TABLE (
  part text, part_month date, workspace uuid, entries bigint, outcome text
)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  caller    text := coalesce(current_setting('app.tenant_id', true), '');
  across    boolean;
  horizon   integer;
  cutoff    timestamptz;
  everyone  uuid[];
  held      uuid[];
  one       uuid;
  n         bigint;
  aged      bigint := 0;
  candidate record;
  doomed    text[] := '{}';
  name      text;
  is_held   boolean;
  any_rows  boolean;
BEGIN
  IF default_days <= 0 THEN
    RETURN;
  END IF;

  PERFORM set_config('hubtask.retention_scan', 'on', true);
  SELECT GREATEST(
    default_days,
    coalesce((SELECT max(p.retain_days) FROM retention_policy p WHERE p.data_kind = 'AUDIT'), 0),
    coalesce((SELECT max(r.retain_days + coalesce(r.then_after_days, 0) + r.grace_days)
              FROM retention_rule r WHERE r.data_kind = 'AUDIT' AND r.enabled), 0)
  ) INTO horizon;
  PERFORM set_config('hubtask.retention_scan', '', true);
  cutoff := now() - make_interval(days => horizon);

  -- Read once, before any workspace setting changes: tenant and legal_hold are read through the
  -- owner's doors_read (0159) on a managed database.
  SELECT r.rolsuper OR r.rolbypassrls INTO across FROM pg_roles r WHERE r.rolname = current_user;
  SELECT coalesce(array_agg(t.id ORDER BY t.id), '{}') INTO everyone FROM tenant t;
  SELECT coalesce(array_agg(DISTINCT h.tenant_id), '{}') INTO held
  FROM legal_hold h WHERE h.scope_kind = 'TENANT' AND h.released_at IS NULL;

  FOR candidate IN
    SELECT c.relname AS name,
           (regexp_match(pg_get_expr(c.relpartbound, c.oid),
                         'FROM \(''([^'')]+)''\)'))[1] AS lower_bound,
           (regexp_match(pg_get_expr(c.relpartbound, c.oid),
                         'TO \(''([^'')]+)''\)'))[1] AS upper_bound
    FROM pg_class c
    JOIN pg_inherits i ON i.inhrelid = c.oid
    JOIN pg_class p ON p.oid = i.inhparent
    WHERE p.relname = 'audit_log'
      AND pg_get_expr(c.relpartbound, c.oid) NOT LIKE 'DEFAULT%'
    ORDER BY c.relname
  LOOP
    IF candidate.upper_bound IS NULL OR candidate.upper_bound::timestamptz > cutoff THEN
      CONTINUE;
    END IF;

    is_held := false;
    FOREACH one IN ARRAY held LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      EXECUTE format('SELECT EXISTS (SELECT 1 FROM %I WHERE tenant_id = $1)', candidate.name)
        INTO is_held USING one;
      EXIT WHEN is_held;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    IF is_held THEN
      part := candidate.name; part_month := candidate.lower_bound::date;
      workspace := NULL; entries := NULL; outcome := 'held';
      RETURN NEXT;
      CONTINUE;
    END IF;

    any_rows := false;
    FOREACH one IN ARRAY everyone LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      EXECUTE format('SELECT count(*) FROM %I WHERE tenant_id = $1', candidate.name)
        INTO n USING one;
      IF n > 0 THEN
        any_rows := true;
        part := candidate.name; part_month := candidate.lower_bound::date;
        workspace := one; entries := n; outcome := 'dropped';
        RETURN NEXT;
      END IF;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    IF NOT any_rows THEN
      part := candidate.name; part_month := candidate.lower_bound::date;
      workspace := NULL; entries := 0; outcome := 'dropped';
      RETURN NEXT;
    END IF;

    doomed := doomed || candidate.name::text;
  END LOOP;

  IF to_regclass('public.audit_log_default') IS NOT NULL THEN
    FOREACH one IN ARRAY everyone LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      SELECT count(*) INTO n FROM audit_log_default d
      WHERE d.tenant_id = one AND d.occurred_at < cutoff;
      aged := aged + n;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    IF across THEN
      SELECT count(*) INTO n FROM audit_log_default d
      WHERE NOT (d.tenant_id = ANY (everyone)) AND d.occurred_at < cutoff;
      aged := aged + n;
    END IF;
    part := 'audit_log_default'; part_month := NULL; workspace := NULL;
    entries := aged; outcome := 'default_aged';
    RETURN NEXT;
  END IF;

  FOREACH name IN ARRAY doomed LOOP
    EXECUTE format('ALTER TABLE audit_log DETACH PARTITION %I', name);
    EXECUTE format('DROP TABLE %I', name);
  END LOOP;
  RETURN;
END $$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION drop_audit_partition(integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION drop_audit_partition(integer) TO hubtask_app;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION drop_stream_partition(parent text, default_days integer) RETURNS TABLE (
  dropped text, rows_removed bigint
)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
  caller    text := coalesce(current_setting('app.tenant_id', true), '');
  kind      text;
  horizon   integer;
  cutoff    timestamptz;
  everyone  uuid[];
  one       uuid;
  n         bigint;
  candidate record;
  removed   bigint;
BEGIN
  kind := CASE parent
    WHEN 'activity_entry' THEN 'ACTIVITY_ENTRY'
    WHEN 'outbox_event'   THEN 'OUTBOX_EVENT'
    WHEN 'rule_run'       THEN 'RULE_RUN'
    WHEN 'change_log'     THEN 'SYNC_LOG'
    ELSE NULL
  END;
  IF kind IS NULL THEN
    RAISE EXCEPTION 'drop_stream_partition: % is not a partitioned stream', parent
      USING ERRCODE = 'invalid_parameter_value';
  END IF;
  IF default_days <= 0 THEN
    -- A stream with no bound has no aged-out month; nothing may fall.
    RETURN;
  END IF;

  PERFORM set_config('hubtask.retention_scan', 'on', true);
  SELECT GREATEST(
    default_days,
    coalesce((SELECT max(retain_days) FROM retention_policy WHERE data_kind = kind), 0),
    coalesce((SELECT max(retain_days + coalesce(then_after_days, 0) + grace_days)
              FROM retention_rule WHERE data_kind = kind AND enabled), 0)
  ) INTO horizon;
  PERFORM set_config('hubtask.retention_scan', '', true);

  cutoff := now() - make_interval(days => horizon);
  SELECT coalesce(array_agg(t.id ORDER BY t.id), '{}') INTO everyone FROM tenant t;

  FOR candidate IN
    SELECT c.relname AS name,
           (regexp_match(pg_get_expr(c.relpartbound, c.oid), 'TO \(''([^'')]+)''\)'))[1] AS upper_bound
    FROM pg_class c
    JOIN pg_inherits i ON i.inhrelid = c.oid
    JOIN pg_class p ON p.oid = i.inhparent
    WHERE p.relname = parent
      AND pg_get_expr(c.relpartbound, c.oid) NOT LIKE 'DEFAULT%'
    ORDER BY c.relname
  LOOP
    IF candidate.upper_bound IS NULL OR candidate.upper_bound::timestamptz > cutoff THEN
      CONTINUE;
    END IF;
    removed := 0;
    FOREACH one IN ARRAY everyone LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      EXECUTE format('SELECT count(*) FROM %I WHERE tenant_id = $1', candidate.name)
        INTO n USING one;
      removed := removed + n;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    EXECUTE format('ALTER TABLE %I DETACH PARTITION %I', parent, candidate.name);
    EXECUTE format('DROP TABLE %I', candidate.name);
    dropped := candidate.name;
    rows_removed := removed;
    RETURN NEXT;
  END LOOP;
  RETURN;
END $$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION drop_stream_partition(text, integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION drop_stream_partition(text, integer) TO hubtask_app;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
