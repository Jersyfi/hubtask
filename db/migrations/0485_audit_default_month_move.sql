-- Entries that landed in the catch-all partition move into their month (UC-AUD-07 check 3):
-- the default is detached, the month's partition made, each workspace's rows of the month copied
-- whole (seq and hash included, so the chain is untouched) and deleted from the detached default
-- under the purge marker naming that workspace, and the default attached again. PostgreSQL will not
-- create a month's partition while the default holds rows of it; this is the only order that works.
-- Each workspace is read as itself, as 0484's drop does, so it works under FORCE on a managed
-- database. With no month given, it takes the oldest month the default holds that the instance
-- journal does not record as left over; where the owner may read across workspaces, a month only
-- rows of a workspace no longer in tenant hold is found too. Such rows make the attach refuse; the
-- move is then undone whole, nothing deleted, and the answer says left_over.
-- The default is held in SHARE mode first, which stops only writes into the default: the
-- workspaces with rows of the month are then found before the detach, and the exclusive lock's
-- length grows with them, not with every workspace. While a lock is awaited, every audit write
-- queues behind it: it waits a second at most and the call fails with lock_not_available; the
-- leader tries again the next hour.
--
-- Forward-only and safe for a rolling update: a new function, which a pod of the previous release
-- never calls.

-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION move_audit_default_month(month date)
RETURNS TABLE (moved_month date, moved bigint, outcome text)
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp SET lock_timeout = '1s' AS $$
DECLARE
  caller   text := coalesce(current_setting('app.tenant_id', true), '');
  across   boolean;
  everyone uuid[];
  present  uuid[] := '{}';
  has_rows boolean;
  skipped  date[];
  one      uuid;
  oldest   timestamptz;
  first    timestamptz;
  starts   timestamptz;
  ends     timestamptz;
  n        bigint;
  total    bigint := 0;
BEGIN
  IF to_regclass('public.audit_log_default') IS NULL THEN
    RETURN;
  END IF;
  LOCK TABLE audit_log_default IN SHARE MODE;
  SELECT r.rolsuper OR r.rolbypassrls INTO across FROM pg_roles r WHERE r.rolname = current_user;
  SELECT coalesce(array_agg(t.id ORDER BY t.id), '{}') INTO everyone FROM tenant t;

  IF month IS NULL THEN
    -- A month whose latest journal record is left_over waits for an operator (RB-A34).
    SELECT coalesce(array_agg(l.month), '{}') INTO skipped
    FROM (
      SELECT DISTINCT ON (e.details->>'month') (e.details->>'month')::date AS month, e.action
      FROM instance_event e
      WHERE e.action IN ('retention.default_month_left_over', 'retention.default_month_moved')
        AND e.details->>'table' = 'audit_log'
      ORDER BY e.details->>'month', e.occurred_at DESC
    ) l
    WHERE l.action = 'retention.default_month_left_over';
    FOREACH one IN ARRAY everyone LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      SELECT min(d.occurred_at) INTO first FROM audit_log_default d
      WHERE d.tenant_id = one
        AND NOT (date_trunc('month', d.occurred_at)::date = ANY (skipped));
      IF first IS NOT NULL AND (oldest IS NULL OR first < oldest) THEN
        oldest := first;
      END IF;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);
    IF across THEN
      SELECT min(d.occurred_at) INTO first FROM audit_log_default d
      WHERE NOT (d.tenant_id = ANY (everyone))
        AND NOT (date_trunc('month', d.occurred_at)::date = ANY (skipped));
      IF first IS NOT NULL AND (oldest IS NULL OR first < oldest) THEN
        oldest := first;
      END IF;
    END IF;
    IF oldest IS NULL THEN
      RETURN;
    END IF;
    starts := date_trunc('month', oldest);
  ELSE
    starts := date_trunc('month', month);
  END IF;
  ends := starts + interval '1 month';

  -- A month that has its partition holds nothing in the default: PostgreSQL routes it there.
  IF to_regclass(format('public.%I', 'audit_log_' || to_char(starts, 'YYYY_MM'))) IS NOT NULL THEN
    RETURN;
  END IF;

  FOREACH one IN ARRAY everyone LOOP
    PERFORM set_config('app.tenant_id', one::text, true);
    SELECT EXISTS (SELECT 1 FROM audit_log_default d
                   WHERE d.tenant_id = one AND d.occurred_at >= starts AND d.occurred_at < ends)
      INTO has_rows;
    IF has_rows THEN
      present := present || one;
    END IF;
  END LOOP;
  PERFORM set_config('app.tenant_id', caller, true);

  BEGIN
    ALTER TABLE audit_log DETACH PARTITION audit_log_default;
    PERFORM ensure_audit_partition(starts::date);

    FOREACH one IN ARRAY present LOOP
      PERFORM set_config('app.tenant_id', one::text, true);
      INSERT INTO audit_log
      SELECT d.* FROM audit_log_default d
      WHERE d.tenant_id = one AND d.occurred_at >= starts AND d.occurred_at < ends;
      GET DIAGNOSTICS n = ROW_COUNT;
      IF n > 0 THEN
        PERFORM set_config('hubtask.trail_purge', one::text, true);
        DELETE FROM audit_log_default d
        WHERE d.tenant_id = one AND d.occurred_at >= starts AND d.occurred_at < ends;
        PERFORM set_config('hubtask.trail_purge', '', true);
        total := total + n;
      END IF;
    END LOOP;
    PERFORM set_config('app.tenant_id', caller, true);

    ALTER TABLE audit_log ATTACH PARTITION audit_log_default DEFAULT;
  EXCEPTION WHEN check_violation THEN
    -- A row of the month the loop did not reach: a workspace no longer in tenant. Everything in
    -- the block is undone, the default attached as it was; nothing is deleted.
    PERFORM set_config('app.tenant_id', caller, true);
    PERFORM set_config('hubtask.trail_purge', '', true);
    moved_month := starts::date; moved := 0; outcome := 'left_over';
    RETURN NEXT;
    RETURN;
  END;
  moved_month := starts::date; moved := total; outcome := 'moved';
  RETURN NEXT;
END $$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION move_audit_default_month(date) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION move_audit_default_month(date) TO hubtask_app;

-- +goose Down
-- +goose StatementBegin
DO $forward_only$
BEGIN
  RAISE EXCEPTION 'migrations are forward-only (rule 12); recovery is a restore, not a down migration'
    USING ERRCODE = 'feature_not_supported';
END $forward_only$;
-- +goose StatementEnd
